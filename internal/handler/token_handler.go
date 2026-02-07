package handler

import (
	"errors"
	"net/http"
	"panagia/internal/app"
	"panagia/internal/data"
	"time"
)

type TokenHandler struct {
	app *app.Application
}

func (h TokenHandler) HandleCreateAuthenticationToken(w http.ResponseWriter, r *http.Request) {

	var input struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}

	err := h.app.ReadJSON(w, r, &input)
	if err != nil {
		h.app.WriteJSON(w, http.StatusBadRequest, app.Envelope{"error": err})
	}

	user, err := h.app.Models.Users.GetUserByUserName(input.Username)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			h.app.WriteJSON(w, http.StatusUnauthorized, app.Envelope{"error": "invalid authentication credentials"})
		default:
			h.app.Logger.Printf("Error: %v", err)
			h.app.WriteJSON(w, http.StatusInternalServerError, app.Envelope{"error": "something went wrong"})
		}
		return
	}

	passwordMatches, err := user.Password.Matches(input.Password)
	if err != nil {
		h.app.Logger.Printf("Error: %v", err)
		h.app.WriteJSON(w, http.StatusInternalServerError, app.Envelope{"error": "something went wrong"})
		return
	}

	if !passwordMatches {
		h.app.WriteJSON(w, http.StatusUnauthorized, app.Envelope{"error": "invalid authentication credentials"})
		return
	}

	// first we need to delete all activation tokens for user so no more than two are active at the same time
	err = h.app.Models.Tokens.DeleteAllForUser(user.ID, data.ScopeAuthentication)
	if err != nil {
		h.app.Logger.Printf("Error: %v", err)
		h.app.WriteJSON(w, http.StatusInternalServerError, app.Envelope{"error": "something went wrong"})
		return
	}

	token, err := h.app.Models.Tokens.CreateNewToken(user.ID, 24*time.Hour, data.ScopeAuthentication)
	if err != nil {
		h.app.Logger.Printf("Error: %v", err)
		h.app.WriteJSON(w, http.StatusInternalServerError, app.Envelope{"error": "something went wrong"})
		return
	}

	h.app.WriteJSON(w, http.StatusCreated, app.Envelope{"token": token})

}
