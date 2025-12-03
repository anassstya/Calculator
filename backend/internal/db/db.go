package db

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func Connect() *sql.DB {
	var db *sql.DB
	dsn := "host=localhost user=postgres password=12345 dbname=postgres port=5434 sslmode=disable"

	db, err := sql.Open("pgx", dsn)
	if err != nil {
		log.Fatalf("Cannot connect to db: %v", err)
	}

	if err := db.Ping(); err != nil {
		log.Fatalf("Cannot ping: %v", err)
	}

	fmt.Println("db connected")
	return db
}
