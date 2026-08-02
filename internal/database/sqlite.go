package database

import (
	"database/sql"
	"fmt"
	"log"

	_ "modernc.org/sqlite"
)

type Sqlite3 struct {
	DB *sql.DB
}

func NewSqlite() *Sqlite3 {
	db, err := sql.Open("sqlite", "go.db")
	if err != nil {
		log.Fatal(err)
	}

	// Verify connection
	if err := db.Ping(); err != nil {
		log.Fatal(err)
	}
	fmt.Println("Successfully connected to SQLite without CGO!")

	return &Sqlite3{
		DB: db,
	}
}

func (s *Sqlite3) Close() error {
	return s.DB.Close()
}
