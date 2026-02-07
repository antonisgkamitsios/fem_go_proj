package data

import "testing"

func (f *ModelsFactory) CreateFakeWorkout(t *testing.T, user *User) *Workout {
	workout := &Workout{
		UserID:          user.ID,
		Title:           "Test",
		Description:     "Test",
		DurationMinutes: 5,
		CaloriesBurned:  5,
		Entries: []WorkoutEntry{
			{
				ExerciseName: "Testt",
				Sets:         4,
				Reps:         IntPtr(5),
				Notes:        "test",
				OrderIndex:   1,
			},
		},
	}

	workout, err := f.model.Workouts.CreateWorkout(workout)
	if err != nil {
		t.Fatal(err)
	}

	return workout
}
