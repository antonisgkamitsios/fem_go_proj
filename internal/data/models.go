package data

import (
	"database/sql"
	"errors"
)

var (
	ErrRecordNotFound = errors.New("record not found")
	ErrEditConflict   = errors.New("edit conflict")
)

type Models struct {
	Users    UserModelInterface
	Tokens   TokenModelInterface
	Workouts WorkoutModelInterface
}

func NewModels(db *sql.DB) Models {

	return Models{
		Users:    UserModel{db: db},
		Tokens:   TokenModel{db: db},
		Workouts: WorkoutModel{db: db},
	}
}
