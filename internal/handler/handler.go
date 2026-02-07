package handler

import "panagia/internal/app"

type Handlers struct {
	HealthCheckHandler HealthCheckHandler
	WorkoutHandler     WorkoutHandler
	UserHandler        UserHandler
	TokenHandler       TokenHandler
}

func New(app *app.Application) *Handlers {

	return &Handlers{
		HealthCheckHandler: HealthCheckHandler{app},
		WorkoutHandler:     WorkoutHandler{app},
		UserHandler:        UserHandler{app},
		TokenHandler:       TokenHandler{app: app},
	}

}
