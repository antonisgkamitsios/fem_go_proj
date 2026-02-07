package data

import (
	"database/sql"
	"fmt"
	"strings"
	"testing"
)

func SetupTestDB(t *testing.T) *sql.DB {
	db, err := openDB("postgres://postgres:postgres@localhost:5433/postgres?sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}

	err = truncateTables(db)
	if err != nil {
		t.Fatal(err)
	}

	err = Migrate(db, "../../migrations")
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		defer db.Close()
	})

	return db
}

func truncateTables(db *sql.DB) error {
	rows, err := db.Query(`
		SELECT tablename from pg_tables WHERE schemaname = 'public' AND NOT tablename = 'goose_db_version'	
	`)

	if err != nil {
		return err
	}
	defer rows.Close()

	var tables []string

	for rows.Next() {
		var table string
		err = rows.Scan(&table)
		if err != nil {
			return err
		}
		tables = append(tables, table)
	}

	if rows.Err() != nil {
		return err
	}

	_, err = db.Exec(fmt.Sprintf(`TRUNCATE %s CASCADE`, strings.Join(tables, ", ")))
	if err != nil {
		return err
	}

	return nil
}

func IntPtr(i int) *int {
	return &i
}

func FloatPtr(f float64) *float64 {
	return &f
}

func StringPtr(s string) *string {
	return &s
}
