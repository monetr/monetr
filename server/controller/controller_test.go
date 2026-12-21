package controller_test

import (
	"net/http"
	"testing"
)

func TestGetHealth(t *testing.T) {
	t.Parallel()

	_, e := NewTestApplication(t)
	response := e.GET("/api/health").Expect()

	response.Status(http.StatusOK)
	response.JSON().Path("$.dbHealthy").Boolean().IsTrue()
	response.JSON().Path("$.apiHealthy").Boolean().IsTrue()
}
