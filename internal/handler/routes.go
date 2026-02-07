package handler

import (
	"net/http"
	"panagia/internal/app"

	"github.com/go-chi/chi/v5"
)

func SetupRoutes(app *app.Application) http.Handler {
	r := chi.NewRouter()

	handlers := New(app)

	r.Get("/health", handlers.HealthCheckHandler.HandleHealthCheck)

	r.Group(func(r chi.Router) {
		r.Use(app.Authenticate, app.RequireAuthenticatedUser)

		r.Post("/workouts", handlers.WorkoutHandler.HandleCreateWorkout)
		r.Group(func(r chi.Router) {
			r.Use(app.RequireWorkoutOwner)

			r.Get("/workouts/{id}", handlers.WorkoutHandler.HandleGetWorkOutByID)
			r.Patch("/workouts/{id}", handlers.WorkoutHandler.HandleUpdateWorkout)
			r.Delete("/workouts/{id}", handlers.WorkoutHandler.HandleDeleteWorkout)
		})
	})

	r.Post("/users", handlers.UserHandler.HandleRegisterUser)
	r.Post("/tokens/authentication", handlers.TokenHandler.HandleCreateAuthenticationToken)

	return r
}
