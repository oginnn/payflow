package database

import (
	"database/sql"
	"log"

	_ "github.com/lib/pq"
)

func InitDB(dsn string) *sql.DB {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatalf("failed to open db connection: %v", err)
	}

	if err = db.Ping(); err != nil {
		log.Fatalf("failed to ping auth_db: %v", err)
	}

	query := `
	CREATE TABLE IF NOT EXISTS users (
		id SERIAL PRIMARY KEY,
		name VARCHAR(100) NOT NULL,
		email VARCHAR(150) UNIQUE NOT NULL,
		password_hash TEXT NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);`

	if _, err = db.Exec(query); err != nil {
		log.Fatalf("failed to create users table: %v", err)
	}

	log.Println("auth_db connected & users table is ready.")
	return db
}
