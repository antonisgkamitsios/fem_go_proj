package handler

import (
	"net/http"
	"panagia/internal/app"
	"panagia/internal/data"
)

type UserHandler struct {
	app *app.Application
}

func (h UserHandler) HandleRegisterUser(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Username string `json:"username"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	err := h.app.ReadJSON(w, r, &input)

	if err != nil {
		h.app.WriteJSON(w, http.StatusBadRequest, app.Envelope{"error": err.Error()})
		return
	}

	user := &data.User{
		Username: input.Username,
		Email:    input.Email,
	}

	err = user.Password.Set(input.Password)
	if err != nil {
		h.app.Logger.Printf("ERROR: password set: %v", err)
		h.app.WriteJSON(w, http.StatusInternalServerError, app.Envelope{"error": "something went wrong"})
		return
	}

	err = h.app.Models.Users.CreateUser(user)

	if err != nil {
		h.app.Logger.Printf("ERROR: creating user: %v", err)
		h.app.WriteJSON(w, http.StatusInternalServerError, app.Envelope{"error": "something went wrong"})
		return
	}

	h.app.WriteJSON(w, http.StatusCreated, app.Envelope{"user": user})

}
