package database

import (
	"database/sql"
	"log"

	_ "github.com/lib/pq"
)

func InitDB(dsn string) *sql.DB {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatalf("failed to open wallet_db connection: %v", err)
	}

	if err = db.Ping(); err != nil {
		log.Fatalf("failed to ping wallet_db: %v", err)
	}

	query := `
	CREATE TABLE IF NOT EXISTS wallets (
		id SERIAL PRIMARY KEY,
		user_id INT UNIQUE NOT NULL,
		balance BIGINT NOT NULL DEFAULT 0 CHECK (balance >= 0),
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);
	CREATE TABLE IF NOT EXISTS transactions (
		id SERIAL PRIMARY KEY,
		type VARCHAR(20) NOT NULL,
		from_user_id INT,
		to_user_id INT NOT NULL,
		amount BIGINT NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);
	CREATE INDEX IF NOT EXISTS idx_transactions_from_user_created 
	ON transactions (from_user_id, created_at DESC);

	CREATE INDEX IF NOT EXISTS idx_transactions_to_user_created 
	ON transactions (to_user_id, created_at DESC);`

	if _, err = db.Exec(query); err != nil {
		log.Fatalf("failed to create wallet/transaction tables: %v", err)
	}

	log.Println("wallet_db connected and tables are ready.")
	return db
}
