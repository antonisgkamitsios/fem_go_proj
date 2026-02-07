package main

import (
	"flag"
	"fmt"
	"net/http"
	"panagia/internal/app"
	"panagia/internal/handler"
	"time"
)

func main() {
	var cfg app.Config
	cfg.Env = app.Development

	flag.IntVar(&cfg.Port, "port", 42069, "The port of the server")
	flag.Func("environment", "The operating environment", func(flagValue string) error {
		for _, allowedValue := range app.ValidEnvironments {
			if flagValue == allowedValue {
				cfg.Env = allowedValue
				return nil
			}
		}

		return fmt.Errorf("must be one of: %v", app.ValidEnvironments)
	})

	flag.Parse()

	// db, err := data.OpenDB()
	// if err != nil {
	// 	panic(err)
	// }
	// defer db.Close()

	// err = data.MigrateFS(db, migrations.FS, ".")
	// if err != nil {
	// 	panic(err)
	// }

	application, close := app.NewApplication(cfg)
	defer close()

	server := &http.Server{
		Addr:         fmt.Sprintf(":%d", application.Config.Port),
		IdleTimeout:  time.Minute,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
		Handler:      handler.SetupRoutes(application),
	}

	application.Logger.Printf("Server is running on port :%d\n and on %s environment", application.Config.Port, application.Config.Env)
	err := server.ListenAndServe()
	if err != nil {
		application.Logger.Fatal(err)
	}
}
