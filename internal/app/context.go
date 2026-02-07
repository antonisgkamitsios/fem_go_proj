package app

import (
	"context"
	"net/http"
	"panagia/internal/data"
)

type contextKey string

const userContextKey = contextKey("user")

func (app *Application) ContextSetUser(r *http.Request, user *data.User) *http.Request {
	ctx := context.WithValue(r.Context(), userContextKey, user)

	return r.WithContext(ctx)
}

func (app *Application) ContextGetUser(ctx context.Context) *data.User {
	user, ok := ctx.Value(userContextKey).(*data.User)
	if !ok {
		panic("missing user value in request context")
	}

	return user
}
