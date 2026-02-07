package data

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCreateWorkout(t *testing.T) {
	db := SetupTestDB(t)
	m := WorkoutModel{db}

	factory := NewModelsFactory(db)

	user := factory.CreateFakeUser(t, "test", "test")

	tests := []struct {
		name    string
		workout *Workout
		wantErr bool
	}{
		{
			name: "valid workout",
			workout: &Workout{
				UserID:          user.ID,
				Title:           "push day",
				Description:     "sexy day",
				DurationMinutes: 60,
				CaloriesBurned:  69,
				Entries: []WorkoutEntry{
					{
						ExerciseName: "bench",
						Sets:         3,
						Reps:         IntPtr(10),
						Weight:       FloatPtr(4.2),
						Notes:        "warm up ",
						OrderIndex:   1,
					},
				},
			},
			wantErr: false,
		},
		{
			name: "workout with invalid entries",
			workout: &Workout{
				UserID:          user.ID,
				Title:           "full body",
				Description:     "sexy day",
				DurationMinutes: 90,
				CaloriesBurned:  69,
				Entries: []WorkoutEntry{
					{
						ExerciseName: "bench",
						Sets:         3,
						Reps:         IntPtr(10),
						Notes:        "warm up ",
						OrderIndex:   1,
					},
					{
						ExerciseName:    "squats",
						Sets:            4,
						Reps:            IntPtr(12),
						DurationSeconds: IntPtr(40),
						Weight:          FloatPtr(124.2),
						Notes:           "warm up ",
						OrderIndex:      2,
					},
				},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			workout, err := m.CreateWorkout(tt.workout)

			if tt.wantErr {
				assert.Error(t, err)
				return
			}

			require.NoError(t, err)

			assert.Equal(t, tt.workout.Title, workout.Title)
			assert.Equal(t, tt.workout.Description, workout.Description)
			assert.Equal(t, tt.workout.DurationMinutes, workout.DurationMinutes)
			assert.Equal(t, tt.workout.CaloriesBurned, workout.CaloriesBurned)

			retrieved, err := m.GetWorkoutById(workout.ID)

			require.NoError(t, err)

			assert.Equal(t, workout.ID, retrieved.ID)
			assert.Equal(t, len(tt.workout.Entries), len(retrieved.Entries))
			assert.Equal(t, tt.workout.Title, retrieved.Title)

			for i, entry := range retrieved.Entries {
				assert.Equal(t, tt.workout.Entries[i].ExerciseName, entry.ExerciseName)
				assert.Equal(t, tt.workout.Entries[i].Sets, entry.Sets)
				assert.Equal(t, tt.workout.Entries[i].Reps, entry.Reps)
				assert.Equal(t, tt.workout.Entries[i].DurationSeconds, entry.DurationSeconds)
				assert.Equal(t, tt.workout.Entries[i].Weight, entry.Weight)
				assert.Equal(t, tt.workout.Entries[i].Notes, entry.Notes)
				assert.Equal(t, tt.workout.Entries[i].OrderIndex, entry.OrderIndex)

			}
		})

	}
}
