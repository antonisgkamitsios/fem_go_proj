package handler

import (
	"net/http"
	"panagia/internal/app"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestHandleHealthCheck(t *testing.T) {
	app, _ := app.NewTestApplication(t)
	ts := NewTestServer(t, SetupRoutes(app))

	res := ts.Get(t, "/health", nil)

	assert.Equal(t, http.StatusOK, res.Status)
	assert.Equal(t, "Status is available", res.Body)

	res = ts.Delete(t, "/health", nil, nil)

	assert.Equal(t, http.StatusMethodNotAllowed, res.Status)
}
