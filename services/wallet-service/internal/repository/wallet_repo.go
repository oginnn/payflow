package repository

import (
	"database/sql"
	"errors"
	"strconv"

	"payflow/wallet-service/internal/model"
)

var (
	ErrSenderWalletNotFound    = errors.New("sender wallet not found")
	ErrRecipientWalletNotFound = errors.New("recipient wallet not found")
	ErrInsufficientBalance     = errors.New("insufficient balance")
)

type WalletRepository struct {
	db *sql.DB
}

func NewWalletRepository(db *sql.DB) *WalletRepository {
	return &WalletRepository{db: db}
}

func (r *WalletRepository) GetOrCreateWallet(userID int) (*model.Wallet, error) {
	_, err := r.db.Exec(
		`INSERT INTO wallets (user_id, balance) VALUES ($1, 0) ON CONFLICT (user_id) DO NOTHING`,
		userID,
	)
	if err != nil {
		return nil, err
	}

	var w model.Wallet
	err = r.db.QueryRow(
		`SELECT id, user_id, balance, created_at, updated_at FROM wallets WHERE user_id = $1`,
		userID,
	).Scan(&w.ID, &w.UserID, &w.Balance, &w.CreatedAt, &w.UpdatedAt)
	if err != nil {
		return nil, err
	}

	return &w, nil
}

func (r *WalletRepository) TopUp(userID int, amount int64) (int64, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	_, err = tx.Exec(
		`INSERT INTO wallets (user_id, balance) VALUES ($1, 0) ON CONFLICT (user_id) DO NOTHING`,
		userID,
	)
	if err != nil {
		return 0, err
	}

	var newBalance int64
	err = tx.QueryRow(
		`UPDATE wallets SET balance = balance + $1, updated_at = CURRENT_TIMESTAMP WHERE user_id = $2 RETURNING balance`,
		amount, userID,
	).Scan(&newBalance)
	if err != nil {
		return 0, err
	}

	_, err = tx.Exec(
		`INSERT INTO transactions (type, to_user_id, amount) VALUES ('TOPUP', $1, $2)`,
		userID, amount,
	)
	if err != nil {
		return 0, err
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}

	return newBalance, nil
}

func (r *WalletRepository) Transfer(fromUserID, toUserID int, amount int64) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// row-level locking: lock sender row to prevent race conditions
	var fromBalance int64
	err = tx.QueryRow(
		`SELECT balance FROM wallets WHERE user_id = $1 FOR UPDATE`,
		fromUserID,
	).Scan(&fromBalance)
	if err != nil {
		return ErrSenderWalletNotFound
	}

	if fromBalance < amount {
		return ErrInsufficientBalance
	}

	// lock recipient row
	var toID int
	err = tx.QueryRow(
		`SELECT id FROM wallets WHERE user_id = $1 FOR UPDATE`,
		toUserID,
	).Scan(&toID)
	if err != nil {
		return ErrRecipientWalletNotFound
	}

	_, err = tx.Exec(
		`UPDATE wallets SET balance = balance - $1, updated_at = CURRENT_TIMESTAMP WHERE user_id = $2`,
		amount, fromUserID,
	)
	if err != nil {
		return err
	}

	_, err = tx.Exec(
		`UPDATE wallets SET balance = balance + $1, updated_at = CURRENT_TIMESTAMP WHERE user_id = $2`,
		amount, toUserID,
	)
	if err != nil {
		return err
	}

	_, err = tx.Exec(
		`INSERT INTO transactions (type, from_user_id, to_user_id, amount) VALUES ('TRANSFER', $1, $2, $3)`,
		fromUserID, toUserID, amount,
	)
	if err != nil {
		return err
	}

	return tx.Commit()
}

func (r *WalletRepository) GetTransactions(userID, page, limit int, txType string) ([]model.Transaction, int, error) {
	offset := (page - 1) * limit

	whereClause := ` WHERE (from_user_id = $1 OR to_user_id = $1)`
	whereArgs := []interface{}{userID}
	argIdx := 2

	if txType != "" {
		whereClause += ` AND type = $` + strconv.Itoa(argIdx)
		whereArgs = append(whereArgs, txType)
		argIdx++
	}

	var totalData int
	countQuery := `SELECT COUNT(*) FROM transactions` + whereClause
	if err := r.db.QueryRow(countQuery, whereArgs...).Scan(&totalData); err != nil {
		return nil, 0, err
	}

	dataQuery := `SELECT id, type, from_user_id, to_user_id, amount, created_at
		FROM transactions` + whereClause + `
		ORDER BY created_at DESC LIMIT $` + strconv.Itoa(argIdx) + ` OFFSET $` + strconv.Itoa(argIdx+1)
	dataArgs := append(append([]interface{}{}, whereArgs...), limit, offset)

	rows, err := r.db.Query(dataQuery, dataArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	transactions := make([]model.Transaction, 0)
	for rows.Next() {
		var t model.Transaction
		var fromUser sql.NullInt64

		if err := rows.Scan(&t.ID, &t.Type, &fromUser, &t.ToUserId, &t.Amount, &t.CreatedAt); err != nil {
			return nil, 0, err
		}

		if fromUser.Valid {
			id := int(fromUser.Int64)
			t.FromUserId = &id
		}

		transactions = append(transactions, t)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return transactions, totalData, nil
}
