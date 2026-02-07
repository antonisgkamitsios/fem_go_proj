package data

import (
	"testing"
)

func (f *ModelsFactory) CreateFakeUser(t *testing.T, username, password string) *User {
	user := &User{

		Username: username,
		Email:    username,
	}
	user.Password.Set(password)
	err := f.model.Users.CreateUser(user)
	if err != nil {
		t.Fatal(err)
	}

	return user
}
