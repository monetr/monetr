package round

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/getsentry/sentry-go"
	"github.com/monetr/monetr/server/crumbs"
)

var (
	_ http.RoundTripper = &ObservabilityRoundTripper{}
)

type Handler func(
	ctx context.Context,
	request *http.Request,
	response *http.Response,
	err error,
	duration time.Duration,
)

type ObservabilityRoundTripper struct {
	handler Handler
	inner   http.RoundTripper
}

func (o *ObservabilityRoundTripper) RoundTrip(
	request *http.Request,
) (*http.Response, error) {
	span := sentry.StartSpan(request.Context(), "http.client")
	defer span.Finish()
	span.Description = fmt.Sprintf(
		"%s %s",
		strings.ToUpper(request.Method),
		request.URL.String(),
	)
	span.SetTag("http.url", request.URL.String())
	span.SetData("http.url", request.URL.String())
	if request.URL.RawQuery != "" {
		span.SetTag("http.query", "?"+request.URL.RawQuery)
		span.SetData("http.query", "?"+request.URL.RawQuery)
	}
	span.SetTag("http.request.method", request.Method)
	span.SetData("http.request.method", request.Method)
	span.SetTag("server.address", request.URL.Hostname())
	span.SetData("server.address", request.URL.Hostname())
	span.SetTag("url.full", request.URL.String())
	span.SetData("url.full", request.URL.String())
	span.SetTag("net.peer.name", request.URL.Host)
	span.SetData("net.peer.name", request.URL.Host)

	start := time.Now()
	response, err := o.inner.RoundTrip(request)
	duration := time.Since(start)
	if response != nil {
		span.SetTag(
			"http.response.status_code",
			fmt.Sprint(response.StatusCode),
		)
		span.SetData(
			"http.response.status_code",
			fmt.Sprint(response.StatusCode),
		)
		// Both of these are the same, one is for opentelemetry, one is for sentry.
		span.SetData("http.response.body.size", response.ContentLength)
		span.SetData("http.response_content_length", response.ContentLength)
		span.SetTag(
			"http.response.body.size",
			fmt.Sprint(response.ContentLength),
		)
		span.SetTag(
			"http.response_content_length",
			fmt.Sprint(response.ContentLength),
		)

		span.Status = sentry.HTTPtoSpanStatus(response.StatusCode)

		if err != nil || response.StatusCode > http.StatusPermanentRedirect {
			span.Status = sentry.SpanStatusInternalError
		} else {
			span.Status = sentry.SpanStatusOK
		}
	} else {
		if !errors.Is(err, context.Canceled) {
			span.Status = sentry.SpanStatusInternalError
			crumbs.ReportError(
				span.Context(),
				err,
				"Unknown round tripper error",
				"http",
				map[string]any{},
			)
		} else {
			span.Status = sentry.SpanStatusCanceled
		}
	}

	o.handler(request.Context(), request, response, err, duration)

	return response, err
}

func NewObservabilityRoundTripper(
	inner http.RoundTripper,
	handler Handler,
) http.RoundTripper {
	return &ObservabilityRoundTripper{
		handler: handler,
		inner:   inner,
	}
}
