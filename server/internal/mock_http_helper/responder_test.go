package mock_http_helper

import (
	"encoding/json"
	"io"
	"net/http"
	"testing"

	"github.com/jarcoal/httpmock"
	"github.com/stretchr/testify/assert"
)

//nolint:paralleltest // httpmock.Activate swaps http.DefaultTransport
func TestNewHttpMockJsonResponder(t *testing.T) {
	httpmock.Activate()
	defer httpmock.DeactivateAndReset()

	url := "https://monetr.test/thing"
	NewHttpMockJsonResponder(
		t,
		"GET",
		url,
		func(_ *testing.T, _ *http.Request) (any, int) {
			return map[string]any{
				"value": 123,
			}, http.StatusOK
		},
		func(_ *testing.T, _ *http.Request, _ any, _ int) map[string][]string {
			return nil
		},
	)

	response, err := http.Get(url)
	assert.NoError(t, err, "http get request must succeed")
	assert.Equal(
		t,
		http.StatusOK,
		response.StatusCode,
		"status code must be 200",
	)
	assert.Equal(
		t,
		"application/json",
		response.Header.Get("Content-Type"),
		"content type should always be json",
	)

	body, err := io.ReadAll(response.Body)
	assert.NoError(t, err, "must be able to read the response body")
	assert.NotEmpty(t, body, "body must not be empty")

	var result map[string]any
	err = json.Unmarshal(body, &result)
	assert.NoError(t, err, "must be able to unmarshal response")

	assert.EqualValues(t, 123, result["value"], "value must match")
	assert.Len(t, result, 1, "must only have one key")

}
