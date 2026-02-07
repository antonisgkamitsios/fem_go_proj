package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"panagia/internal/app"
	"panagia/internal/data"
)

type WorkoutHandler struct {
	app *app.Application
}

func (h WorkoutHandler) HandleGetWorkOutByID(w http.ResponseWriter, r *http.Request) {
	workoutID, err := h.app.ReadIdParam(r)

	if err != nil {
		h.app.WriteJSON(w, http.StatusNotFound, app.Envelope{"error": "workout not found"})
		return
	}

	workout, err := h.app.Models.Workouts.GetWorkoutById(workoutID)
	if err != nil {
		if errors.Is(err, data.ErrRecordNotFound) {
			h.app.WriteJSON(w, http.StatusNotFound, app.Envelope{"error": "workout not found"})
			return
		}

		h.app.Logger.Printf("ERROR: HandleGetWorkOutByID: %v", err)
		h.app.WriteJSON(w, http.StatusInternalServerError, app.Envelope{"error": "something went wrong"})
		return
	}

	err = h.app.WriteJSON(w, http.StatusOK, app.Envelope{"workout": workout})
	if err != nil {
		h.app.Logger.Printf("ERROR: writeJSON: %v", err)
		h.app.WriteJSON(w, http.StatusInternalServerError, app.Envelope{"error": "something went wrong"})
	}
}

func (h WorkoutHandler) HandleCreateWorkout(w http.ResponseWriter, r *http.Request) {
	var input data.Workout

	user := h.app.ContextGetUser(r.Context())
	input.UserID = user.ID

	err := json.NewDecoder(r.Body).Decode(&input)
	if err != nil {
		h.app.Logger.Printf("ERROR: HandleCreateWorkout decoding: %v", err)
		h.app.WriteJSON(w, http.StatusBadRequest, app.Envelope{"error": "you put something wrong"})
		return
	}

	workout, err := h.app.Models.Workouts.CreateWorkout(&input)

	if err != nil {
		h.app.Logger.Printf("ERROR: HandleCreateWorkout creating workout: %v", err)
		h.app.WriteJSON(w, http.StatusBadRequest, app.Envelope{"error": "something went wrong"})
		return
	}

	err = h.app.WriteJSON(w, http.StatusOK, app.Envelope{"workout": workout})
	if err != nil {
		h.app.Logger.Printf("ERROR: HandleCreateWorkout writeJSON: %v", err)
		h.app.WriteJSON(w, http.StatusInternalServerError, app.Envelope{"error": "something went wrong"})
	}
}

func (h WorkoutHandler) HandleUpdateWorkout(w http.ResponseWriter, r *http.Request) {
	workoutID, err := h.app.ReadIdParam(r)
	if err != nil {
		h.app.WriteJSON(w, http.StatusNotFound, app.Envelope{"error": "workout not found"})
		return
	}

	workout, err := h.app.Models.Workouts.GetWorkoutById(workoutID)
	if err != nil {
		if errors.Is(err, data.ErrRecordNotFound) {
			h.app.WriteJSON(w, http.StatusNotFound, app.Envelope{"error": "workout not found"})
			return
		}

		h.app.Logger.Printf("ERROR: HandleUpdateWorkout get workout: %v", err)
		h.app.WriteJSON(w, http.StatusInternalServerError, app.Envelope{"error": "something went wrong"})
		return
	}

	var input struct {
		Title           *string `json:"title"`
		Description     *string `json:"description"`
		DurationMinutes *int    `json:"duration_minutes"`
		CaloriesBurned  *int    `json:"calories_burned"`
	}

	err = json.NewDecoder(r.Body).Decode(&input)
	if err != nil {
		h.app.Logger.Printf("ERROR: HandleUpdateWorkout decoding: %v", err)
		h.app.WriteJSON(w, http.StatusBadRequest, app.Envelope{"error": err})
		return
	}

	if input.Title != nil {
		workout.Title = *input.Title
	}
	if input.Description != nil {
		workout.Description = *input.Description
	}
	if input.DurationMinutes != nil {
		workout.DurationMinutes = *input.DurationMinutes
	}
	if input.CaloriesBurned != nil {
		workout.CaloriesBurned = *input.CaloriesBurned
	}

	err = h.app.Models.Workouts.UpdateWorkout(workout)
	if err != nil {
		h.app.Logger.Printf("ERROR: HandleUpdateWorkout update workout: %v", err)
		h.app.WriteJSON(w, http.StatusInternalServerError, app.Envelope{"error": "something went wrong"})
		return
	}

	err = h.app.WriteJSON(w, http.StatusOK, app.Envelope{"workout": workout})
	if err != nil {
		h.app.Logger.Printf("ERROR: HandleCreateWorkout writeJSON: %v", err)
		h.app.WriteJSON(w, http.StatusInternalServerError, app.Envelope{"error": "something went wrong"})
	}
}

func (h WorkoutHandler) HandleDeleteWorkout(w http.ResponseWriter, r *http.Request) {
	workoutID, err := h.app.ReadIdParam(r)
	if err != nil {
		h.app.WriteJSON(w, http.StatusNotFound, app.Envelope{"error": "workout not found"})
		return
	}

	err = h.app.Models.Workouts.DeleteWorkout(workoutID)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			h.app.WriteJSON(w, http.StatusNotFound, app.Envelope{"error": "workout not found"})
		default:
			h.app.Logger.Printf("ERROR: HandleDeleteWorkout delete workout: %v", err)
			h.app.WriteJSON(w, http.StatusBadRequest, app.Envelope{"error": "something went wrong"})
		}
		return
	}

	err = h.app.WriteJSON(w, http.StatusOK, app.Envelope{"status": "ok"})
	if err != nil {
		h.app.Logger.Printf("ERROR: HandleDeleteWorkout writeJSON: %v", err)
		h.app.WriteJSON(w, http.StatusInternalServerError, app.Envelope{"error": "something went wrong"})
	}
}
