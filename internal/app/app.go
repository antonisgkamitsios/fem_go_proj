package app

import (
	"log"
	"os"
	"panagia/internal/data"
	"panagia/migrations"
)

type Environment string

type Config struct {
	Port int
	Env  string
}

type Application struct {
	Config Config
	Logger *log.Logger
	Models data.Models
}

func NewApplication(cfg Config) (*Application, func() error) {
	logger := log.New(os.Stdout, "", log.Ldate|log.Ltime)
	db, err := data.OpenDB()

	if err != nil {
		panic(err)
	}

	err = data.MigrateFS(db, migrations.FS, ".")
	if err != nil {
		panic(err)
	}

	app := &Application{
		Logger: logger,
		Config: cfg,
		Models: data.NewModels(db),
	}

	return app, db.Close
}
