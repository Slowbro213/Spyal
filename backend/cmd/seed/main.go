package main

import (
	"embed"
	"errors"
	"log"
	"os"
	"path/filepath"
	"sort"

	"github.com/jmoiron/sqlx"
	"spyal/db"
)

//go:embed seeds/*.sql
var seedsFS embed.FS

const seedsTable = `CREATE TABLE IF NOT EXISTS _seeds_applied (
	name TEXT PRIMARY KEY,
	applied_at TIMESTAMP NOT NULL DEFAULT NOW()
)`

func main() {
	// All the work happens in run() so that deferred cleanup actually executes;
	// log.Fatal in main would skip every pending defer.
	if err := run(); err != nil {
		log.Fatal(err)
	}
	log.Println("Seeding complete")
}

func run() error {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		return errors.New("DATABASE_URL not set")
	}

	database, err := db.Connect(db.Config{DSN: dsn})
	if err != nil {
		return err
	}
	defer database.Close()

	return seed(database.DB)
}

func seed(db *sqlx.DB) error {
	if _, err := db.Exec(seedsTable); err != nil {
		return err
	}

	toRun, err := pending(db)
	if err != nil {
		return err
	}

	for _, name := range toRun {
		log.Printf("applying seed %s", name)

		sqlBytes, err := seedsFS.ReadFile(filepath.Join("seeds", name))
		if err != nil {
			return err
		}

		if _, err := db.Exec(string(sqlBytes)); err != nil {
			return err
		}
		if _, err := db.Exec(`INSERT INTO _seeds_applied (name) VALUES ($1)`, name); err != nil {
			return err
		}
	}
	return nil
}

// pending lists the embedded seed files that have not been applied yet, in
// filename order.
func pending(db *sqlx.DB) ([]string, error) {
	applied := make(map[string]bool)
	var names []string
	if err := db.Select(&names, `SELECT name FROM _seeds_applied`); err == nil {
		for _, n := range names {
			applied[n] = true
		}
	}

	entries, err := seedsFS.ReadDir("seeds")
	if err != nil {
		return nil, err
	}

	var toRun []string
	for _, e := range entries {
		name := e.Name()
		if filepath.Ext(name) == ".sql" && !applied[name] {
			toRun = append(toRun, name)
		}
	}
	sort.Strings(toRun)
	return toRun, nil
}
