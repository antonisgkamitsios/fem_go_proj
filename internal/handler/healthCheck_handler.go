package handler

import (
	"fmt"
	"net/http"
	"panagia/internal/app"
)

type HealthCheckHandler struct {
	app *app.Application
}

func (h *HealthCheckHandler) HandleHealthCheck(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Status is available\n")
}
