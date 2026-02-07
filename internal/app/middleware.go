package app

import (
	"errors"
	"fmt"
	"net/http"
	"panagia/internal/data"
	"strings"
)

func (app *Application) Authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Header.Add("Vary", "Authorization")
		fmt.Println("Authenticate called")

		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			next.ServeHTTP(w, app.ContextSetUser(r, data.AnonymousUser))
			return
		}

		headerParts := strings.Split(authHeader, " ")
		if len(headerParts) != 2 || headerParts[0] != "Bearer" {
			w.Header().Set("WWW-Authenticate", "Bearer")
			app.WriteJSON(w, http.StatusUnauthorized, Envelope{"error": "invalid or missing authentication token"})
			return
		}

		tokenPlainText := headerParts[1]
		user, err := app.Models.Users.GetForToken(data.ScopeAuthentication, tokenPlainText)

		if err != nil {
			switch {
			case errors.Is(err, data.ErrRecordNotFound):
				w.Header().Set("WWW-Authenticate", "Bearer")
				app.WriteJSON(w, http.StatusUnauthorized, Envelope{"error": "invalid or missing authentication token"})
			default:
				app.Logger.Printf("ERROR: %v", err)
				app.WriteJSON(w, http.StatusInternalServerError, Envelope{"error": "something went wrong"})
			}
			return
		}

		next.ServeHTTP(w, app.ContextSetUser(r, user))
	})
}

func (app *Application) RequireAuthenticatedUser(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("RequireAuthenticatedUser called")
		user := app.ContextGetUser(r.Context())
		if user.IsAnonymous() {
			app.WriteJSON(w, http.StatusForbidden, Envelope{"error": "your account must be authenticated to access this resource"})
			return
		}

		next.ServeHTTP(w, r)
	})
}

func (app *Application) RequireWorkoutOwner(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		workoutID, err := app.ReadIdParam(r)
		if err != nil {
			app.WriteJSON(w, http.StatusNotFound, Envelope{"error": "workout not found"})
			return
		}

		userID, err := app.Models.Workouts.GetWorkoutOwner(workoutID)
		if err != nil {
			switch {
			case errors.Is(err, data.ErrRecordNotFound):
				app.WriteJSON(w, http.StatusNotFound, Envelope{"error": "workout not found"})
			default:
				app.Logger.Printf("ERROR: %v", err)
				app.WriteJSON(w, http.StatusInternalServerError, Envelope{"error": "something went wrong"})
			}
			return
		}

		user := app.ContextGetUser(r.Context())
		if userID != user.ID {
			app.WriteJSON(w, http.StatusForbidden, Envelope{"error": "you don't have permission to perform this action"})
			return
		}

		next.ServeHTTP(w, r)

	})
}
