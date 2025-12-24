package main

import (
	"database/sql"
	"log"
	"os"

	"github.com/golang-migrate/migrate"
	"github.com/golang-migrate/migrate/database/sqlite3"
	"github.com/golang-migrate/migrate/source/file"
)

func main() {
	if len(os.Args) < 2 {
		log.Fatal("Please provide a migration direction: migrate up or migrate down")
	}

	migrationDirection := os.Args[1]

	if migrationDirection != "up" && migrationDirection != "down" {
		log.Fatal("Please provide a migration direction: migrate up or migrate down")
	}

	db, err := sql.Open("sqlite3", "./data.db")
	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()

	instance, err := sqlite3.WithInstance(db, &sqlite3.Config{})
	if err != nil {
		log.Fatal(err)
	}

	fSrc, err := (&file.File{}).Open("cmd/migrate/migrations")
	if err != nil {
		log.Fatal(err)
	}
	m, err := migrate.NewWithInstance("file", fSrc, "sqlite3", instance)
	if err != nil {
		log.Fatal(err)				
	}

	defer m.Close()	


	if migrationDirection == "up" {
		if err := m.Up(); err != nil && err!=migrate.ErrNoChange {
			log.Fatal(err)
		}
	} else {
		if err := m.Down(); err != nil && err!=migrate.ErrNoChange {
			log.Fatal(err)
		}		
	}				
}		
