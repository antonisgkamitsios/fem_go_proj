package app

import (
	"database/sql"
	"io"
	"log"
	"panagia/internal/data"
	"testing"
)

func NewTestApplication(t *testing.T) (*Application, *sql.DB) {
	testCfg := Config{
		Port: 6969,
		Env:  Testing,
	}
	logger := log.New(io.Discard, "", log.Ldate|log.Ltime)

	testDb := data.SetupTestDB(t)

	app := &Application{
		Logger: logger,
		Config: testCfg,
		Models: data.NewModels(testDb),
	}

	return app, testDb
}
