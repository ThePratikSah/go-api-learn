package database

import (
	"database/sql"
	"fmt"
	"log"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type Sql struct {
	DB    *gorm.DB
	SQLDB *sql.DB
}

func NewSql() *Sql {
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

	return &Sql{
		DB:    db,
		SQLDB: sqlDB,
	}
}

func (s *Sql) Close() error {
	return s.SQLDB.Close()
}
