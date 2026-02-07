package handler

import (
	"fmt"
	"net/http"
	"panagia/internal/app"
	"panagia/internal/data"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestHandleGetWorkOutByID(t *testing.T) {
	app, db := app.NewTestApplication(t)
	ts := NewTestServer(t, SetupRoutes(app))

	factory := data.NewModelsFactory(db)
	userName := "test"
	password := "test"
	user := factory.CreateFakeUser(t, userName, password)
	_ = factory.CreateFakeUser(t, "test1", "test1")
	existingWorkout := factory.CreateFakeWorkout(t, user)
	tokenPlainText := ts.LoginUser(t, userName, password)

	tests := []struct {
		name     string
		urlPath  string
		wantCode int
		wantBody map[string]any
	}{
		{
			name:     "Valid ID",
			urlPath:  fmt.Sprintf("/workouts/%d", existingWorkout.ID),
			wantCode: http.StatusOK,
			wantBody: map[string]any{
				"workout": existingWorkout,
			},
		},
		{
			name:     "Non-existent ID",
			urlPath:  fmt.Sprintf("/workouts/%d", existingWorkout.ID+1),
			wantCode: http.StatusNotFound,
			wantBody: map[string]any{
				"error": "workout not found",
			},
		},
		{
			name:     "String id",
			urlPath:  "/workouts/test",
			wantCode: http.StatusNotFound,
			wantBody: map[string]any{
				"error": "workout not found",
			},
		},
		{
			name:     "Negative id",
			urlPath:  "/workouts/-1",
			wantCode: http.StatusNotFound,
			wantBody: map[string]any{
				"error": "workout not found",
			},
		},
		{
			name:     "Non integer id",
			urlPath:  "/workouts/1.2",
			wantCode: http.StatusNotFound,
			wantBody: map[string]any{
				"error": "workout not found",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res := ts.Get(t, tt.urlPath, http.Header{
				"Authorization": []string{fmt.Sprintf("Bearer %s", tokenPlainText)},
			})
			assert.Equal(t, tt.wantCode, res.Status)

			if tt.wantCode == http.StatusOK {
				var responseWorkout data.Workout
				ParseBody(t, []byte(res.Body), "workout", &responseWorkout)

				ttWorkout := tt.wantBody["workout"].(*data.Workout)
				assert.Equal(t, ttWorkout.Title, responseWorkout.Title)
				assert.Equal(t, ttWorkout.Description, responseWorkout.Description)
				assert.Equal(t, ttWorkout.DurationMinutes, responseWorkout.DurationMinutes)
				assert.Equal(t, ttWorkout.CaloriesBurned, responseWorkout.CaloriesBurned)

				for i, entry := range ttWorkout.Entries {
					assert.Equal(t, entry.ExerciseName, responseWorkout.Entries[i].ExerciseName)
				}
			}

			if tt.wantCode != http.StatusOK {
				var responseMessage string
				ParseBody(t, []byte(res.Body), "error", &responseMessage)
				ttMessage := tt.wantBody["error"].(string)
				assert.Equal(t, ttMessage, responseMessage)
			}
		})
	}

}
