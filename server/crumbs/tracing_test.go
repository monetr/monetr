package crumbs

import (
	"context"
	"testing"

	"github.com/getsentry/sentry-go"
	"github.com/stretchr/testify/assert"
)

type structTest struct {
}

func (*structTest) Foo(ctx context.Context) *sentry.Span {
	span := StartFnTrace(ctx)
	defer span.Finish()
	return span
}

func TestStartFnTrace(t *testing.T) {
	t.Parallel()

	span := (&structTest{}).Foo(t.Context())
	assert.NotEmpty(t, span.Description)
}
