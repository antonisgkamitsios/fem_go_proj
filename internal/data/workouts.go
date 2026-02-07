package data

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

type WorkoutModelInterface interface {
	CreateWorkout(*Workout) (*Workout, error)
	GetWorkoutById(id int64) (*Workout, error)
	UpdateWorkout(*Workout) error
	DeleteWorkout(id int64) error
	GetWorkoutOwner(workoutID int64) (int64, error)
}

type WorkoutModel struct {
	db *sql.DB
}

type Workout struct {
	ID              int64          `json:"id"`
	UserID          int64          `json:"user_id"`
	Title           string         `json:"title"`
	Description     string         `json:"description"`
	DurationMinutes int            `json:"duration_minutes"`
	CaloriesBurned  int            `json:"calories_burned"`
	Entries         []WorkoutEntry `json:"entries"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
}

type WorkoutEntry struct {
	ID              int64     `json:"id"`
	ExerciseName    string    `json:"exercise_name"`
	Sets            int       `json:"sets"`
	Reps            *int      `json:"reps"`
	DurationSeconds *int      `json:"duration_seconds"`
	Weight          *float64  `json:"weight"`
	Notes           string    `json:"notes"`
	OrderIndex      int       `json:"order_index"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

func (m WorkoutModel) GetWorkoutById(id int64) (*Workout, error) {
	var workout Workout

	query := `
		SELECT id, user_id, title, description, duration_minutes, calories_burned, created_at, updated_at
		FROM workouts
		WHERE id = $1
	`
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := m.db.QueryRowContext(ctx, query, id).Scan(
		&workout.ID,
		&workout.UserID,
		&workout.Title,
		&workout.Description,
		&workout.DurationMinutes,
		&workout.CaloriesBurned,
		&workout.CreatedAt,
		&workout.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrRecordNotFound
		}

		return nil, err
	}

	entryQuery := `
		SELECT id, exercise_name, sets, reps, duration_seconds, weight, notes, order_index, created_at
		FROM workout_entries
		WHERE workout_id = $1
		ORDER BY order_index
	`
	rows, err := m.db.QueryContext(ctx, entryQuery, id)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	for rows.Next() {
		var entry WorkoutEntry
		err := rows.Scan(
			&entry.ID,
			&entry.ExerciseName,
			&entry.Sets,
			&entry.Reps,
			&entry.DurationSeconds,
			&entry.Weight,
			&entry.Notes,
			&entry.OrderIndex,
			&entry.CreatedAt,
		)

		if err != nil {
			return nil, err
		}

		workout.Entries = append(workout.Entries, entry)
	}

	if rows.Err() != nil {
		return nil, err
	}

	return &workout, nil
}

func (m WorkoutModel) CreateWorkout(workout *Workout) (*Workout, error) {
	tx, err := m.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	query := `
	INSERT INTO workouts (title, description, duration_minutes, calories_burned, user_id)
	VALUES ($1, $2, $3, $4, $5)
	RETURNING id, created_at, updated_at
	`

	args := []any{workout.Title, workout.Description, workout.DurationMinutes, workout.CaloriesBurned, workout.UserID}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err = tx.QueryRowContext(ctx, query, args...).Scan(&workout.ID, &workout.CreatedAt, &workout.UpdatedAt)
	if err != nil {
		return nil, err
	}

	for i := range workout.Entries {
		entry := &workout.Entries[i]
		err = m.CreateWorkoutEntry(workout.ID, entry, tx)
		if err != nil {
			return nil, err
		}
	}

	err = tx.Commit()
	if err != nil {
		return nil, err
	}

	return workout, nil
}

func (m WorkoutModel) CreateWorkoutEntry(workoutID int64, entry *WorkoutEntry, tx *sql.Tx) error {
	query := `
		INSERT INTO workout_entries (workout_id, exercise_name, sets, reps, duration_seconds, weight, notes, order_index)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, created_at
		`
	args := []any{
		workoutID,
		entry.ExerciseName,
		entry.Sets,
		entry.Reps,
		entry.DurationSeconds,
		entry.Weight,
		entry.Notes,
		entry.OrderIndex,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	return tx.QueryRowContext(ctx, query, args...).Scan(&entry.ID, &entry.CreatedAt)
}

func (m WorkoutModel) UpdateWorkout(workout *Workout) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	query := `
		UPDATE workouts
		SET title = $1, description = $2, duration_minutes = $3, calories_burned = $4, updated_at = CURRENT_TIMESTAMP
		WHERE id = $6
		RETURNING updated_at
	`

	args := []any{workout.Title, workout.Description, workout.DurationMinutes, workout.CaloriesBurned, workout.ID}

	res, err := m.db.ExecContext(ctx, query, args...)
	if err != nil {
		return err
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrRecordNotFound
	}

	return nil
}

func (m WorkoutModel) DeleteWorkout(id int64) error {

	query := `
		DELETE FROM workouts
		WHERE id = $1
	`

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	res, err := m.db.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrRecordNotFound
	}

	return nil
}

func (m WorkoutModel) GetWorkoutOwner(workoutID int64) (int64, error) {
	query := `
		SELECT user_id
		FROM workouts
		WHERE id = $1;
	`

	var userID int64

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := m.db.QueryRowContext(ctx, query, workoutID).Scan(&userID)
	if err != nil {
		switch {
		case errors.Is(err, sql.ErrNoRows):
			return 0, ErrRecordNotFound
		default:
			return 0, err
		}
	}

	return userID, nil
}
