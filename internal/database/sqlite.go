package database

import (
	"database/sql"
	"fmt"
	"log"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type Sqlite3 struct {
	DB    *gorm.DB
	SQLDB *sql.DB
}

func NewSqlite() *Sqlite3 {
	db, err := gorm.Open(sqlite.Open("go.db"), &gorm.Config{})
	if err != nil {
		log.Fatal(err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		log.Fatal(err)
	}

	// Verify connection
	if err := sqlDB.Ping(); err != nil {
		log.Fatal(err)
	}
	fmt.Println("Successfully connected to SQLite without CGO!")

	return &Sqlite3{
		DB:    db,
		SQLDB: sqlDB,
	}
}

func (s *Sqlite3) Close() error {
	return s.SQLDB.Close()
}
