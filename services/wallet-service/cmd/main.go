package main

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	_ "github.com/lib/pq"
	amqp "github.com/rabbitmq/amqp091-go"
)

var (
	db        *sql.DB
	jwtSecret []byte
	rabbitCh  *amqp.Channel
)

type Wallet struct {
	ID        int       `json:"id"`
	UserID    int       `json:"user_id"`
	Balance   int64     `json:"balance"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Transaction struct {
	ID         int       `json:"id"`
	Type       string    `json:"type"`
	FromUserId *int      `json:"from_user_id,omitempty"`
	ToUserId   int       `json:"to_user_id"`
	Amount     int64     `json:"amount"`
	CreatedAt  time.Time `json:"created_at"`
}

type TopUpRequest struct {
	Amount int64 `json:"amount" binding:"required,gt=0"`
}

type TransferRequest struct {
	ToUserId int   `json:"to_user_id" binding:"required"`
	Amount   int64 `json:"amount" binding:"required,gt=0"`
}

type TransactionEvent struct {
	Type       string    `json:"type"`
	FromUserId int       `json:"from_user_id,omitempty"`
	ToUserId   int       `json:"to_user_id"`
	Amount     int64     `json:"amount"`
	Timestamp  time.Time `json:"timestamp"`
}

func getEnv(key string) string {
	val := os.Getenv(key)
	if val == "" {
		log.Fatalf("environment variable %s is required", key)
	}
	return val
}

func initDB() {
	dsn := getEnv("DATABASE_URL")
	var err error
	db, err = sql.Open("postgres", dsn)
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
}

func initRabbitMQ() {
	url := getEnv("RABBITMQ_URL")
	var conn *amqp.Connection
	var err error

	for i := 1; i <= 10; i++ {
		conn, err = amqp.Dial(url)
		if err == nil {
			break
		}
		log.Printf("RabbitMQ not ready (attempt %d/10): %v. Retrying in 2 seconds...", i, err)
		time.Sleep(2 * time.Second)
	}
	if err != nil {
		log.Printf("warning: failed to connect to rabbitmq after 10 attempts (%v) - service running without events", err)
		return
	}

	ch, err := conn.Channel()
	if err != nil {
		log.Printf("warning: failed to open rabbitmq channel: %v", err)
		return
	}

	_, err = ch.QueueDeclare("wallet_events", true, false, false, false, nil)
	if err != nil {
		log.Printf("warning: failed to declare queue: %v", err)
		return
	}

	rabbitCh = ch
	log.Println("RabbitMQ connected & wallet_events queue is ready.")
}

func publishEvent(event TransactionEvent) {
	if rabbitCh == nil {
		return
	}

	body, err := json.Marshal(event)
	if err != nil {
		return
	}

	_ = rabbitCh.Publish("", "wallet_events", false, false, amqp.Publishing{
		ContentType: "application/json",
		Body:        body,
	})
}

func authMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if !strings.HasPrefix(authHeader, "Bearer ") {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "token not found"})
			c.Abort()
			return
		}

		tokenStr := strings.TrimPrefix(authHeader, "Bearer ")
		token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
			return jwtSecret, nil
		})

		if err != nil || !token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
			c.Abort()
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid claims"})
			c.Abort()
			return
		}

		c.Set("user_id", int(claims["user_id"].(float64)))
		c.Next()
	}
}

func getOrCreateWallet(c *gin.Context) {
	userID := c.GetInt("user_id")
	_, err := db.Exec(
		`INSERT INTO wallets (user_id, balance) VALUES ($1, 0) ON CONFLICT (user_id) DO NOTHING`,
		userID,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to initialize wallet"})
		return
	}

	var w Wallet
	err = db.QueryRow(
		`SELECT id, user_id, balance, created_at, updated_at FROM wallets WHERE user_id = $1`,
		userID,
	).Scan(&w.ID, &w.UserID, &w.Balance, &w.CreatedAt, &w.UpdatedAt)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to retrieve wallet"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"wallet": w})
}

func TopUpHandler(c *gin.Context) {
	userID := c.GetInt("user_id")
	var req TopUpRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	tx, err := db.Begin()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to start transaction"})
		return
	}
	defer tx.Rollback()

	_, err = tx.Exec(
		`INSERT INTO wallets (user_id, balance) VALUES ($1, 0) ON CONFLICT (user_id) DO NOTHING`,
		userID,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to initialize wallet"})
		return
	}

	var newBalance int64
	err = tx.QueryRow(
		`UPDATE wallets SET balance = balance + $1, updated_at = CURRENT_TIMESTAMP WHERE user_id = $2 RETURNING balance`,
		req.Amount, userID,
	).Scan(&newBalance)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update balance"})
		return
	}

	_, err = tx.Exec(
		`INSERT INTO transactions (type, to_user_id, amount) VALUES ('TOPUP', $1, $2)`,
		userID, req.Amount,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to record transaction"})
		return
	}

	if err := tx.Commit(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to commit transaction"})
		return
	}

	publishEvent(TransactionEvent{
		Type:      "TOPUP",
		ToUserId:  userID,
		Amount:    req.Amount,
		Timestamp: time.Now(),
	})
	c.JSON(http.StatusOK, gin.H{"message": "top-up successful", "balance": newBalance})
}

func transferHandler(c *gin.Context) {
	fromUserID := c.GetInt("user_id")
	var req TransferRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.ToUserId == fromUserID {
		c.JSON(http.StatusBadRequest, gin.H{"error": "cannot transfer to yourself"})
		return
	}

	tx, err := db.Begin()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to start transaction"})
		return
	}
	defer tx.Rollback()

	// row-level locking: lock sender row to prevent race conditions
	var fromBalance int64
	err = tx.QueryRow(
		`SELECT balance FROM wallets WHERE user_id = $1 FOR UPDATE`,
		fromUserID,
	).Scan(&fromBalance)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "sender wallet not found"})
		return
	}

	if fromBalance < req.Amount {
		c.JSON(http.StatusBadRequest, gin.H{"error": "insufficient balance"})
		return
	}

	// lock recipient row
	var toID int
	err = tx.QueryRow(
		`SELECT id FROM wallets WHERE user_id = $1 FOR UPDATE`,
		req.ToUserId,
	).Scan(&toID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "recipient wallet not found"})
		return
	}

	_, err = tx.Exec(
		`UPDATE wallets SET balance = balance - $1, updated_at = CURRENT_TIMESTAMP WHERE user_id = $2`,
		req.Amount, fromUserID,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to deduct sender balance"})
		return
	}

	_, err = tx.Exec(
		`UPDATE wallets SET balance = balance + $1, updated_at = CURRENT_TIMESTAMP WHERE user_id = $2`,
		req.Amount, req.ToUserId,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to credit recipient balance"})
		return
	}

	_, err = tx.Exec(
		`INSERT INTO transactions (type, from_user_id, to_user_id, amount) VALUES ('TRANSFER', $1, $2, $3)`,
		fromUserID, req.ToUserId, req.Amount,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to record transaction"})
		return
	}

	if err := tx.Commit(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to commit transaction"})
		return
	}

	publishEvent(TransactionEvent{
		Type:       "TRANSFER",
		FromUserId: fromUserID,
		ToUserId:   req.ToUserId,
		Amount:     req.Amount,
		Timestamp:  time.Now(),
	})

	c.JSON(http.StatusOK, gin.H{"message": "transfer successful", "amount": req.Amount})
}

func getTransactionHandler(c *gin.Context) {
	userID := c.GetInt("user_id")

	pageStr := c.DefaultQuery("page", "1")
	limitStr := c.DefaultQuery("limit", "10")
	txType := strings.ToUpper(strings.TrimSpace(c.Query("type")))

	page, err := strconv.Atoi(pageStr)
	if err != nil || page < 1 {
		page = 1
	}

	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit < 1 || limit > 100 {
		limit = 10
	}

	offset := (page - 1) * limit

	if txType != "" && txType != "TOPUP" && txType != "TRANSFER" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "type parameter must be TOPUP or TRANSFER"})
		return
	}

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
	if err := db.QueryRow(countQuery, whereArgs...).Scan(&totalData); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to count total transactions"})
		return
	}

	dataQuery := `SELECT id, type, from_user_id, to_user_id, amount, created_at
		FROM transactions` + whereClause + `
		ORDER BY created_at DESC LIMIT $` + strconv.Itoa(argIdx) + ` OFFSET $` + strconv.Itoa(argIdx+1)
	dataArgs := append(append([]interface{}{}, whereArgs...), limit, offset)

	rows, err := db.Query(dataQuery, dataArgs...)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch transaction history"})
		return
	}
	defer rows.Close()

	transactions := make([]Transaction, 0)
	for rows.Next() {
		var t Transaction
		var fromUser sql.NullInt64

		if err := rows.Scan(&t.ID, &t.Type, &fromUser, &t.ToUserId, &t.Amount, &t.CreatedAt); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to scan transaction data"})
			return
		}

		if fromUser.Valid {
			id := int(fromUser.Int64)
			t.FromUserId = &id
		}

		transactions = append(transactions, t)
	}

	if err := rows.Err(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "error occurred while reading transaction history"})
		return
	}

	totalPages := (totalData + limit - 1) / limit
	hasNext := page < totalPages
	hasPrev := page > 1 && totalPages > 0

	c.JSON(http.StatusOK, gin.H{
		"total_data":   totalData,
		"total_pages":  totalPages,
		"limit":        limit,
		"page":         page,
		"has_next":     hasNext,
		"has_prev":     hasPrev,
		"filter_type":  txType,
		"transactions": transactions,
	})
}

func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "http://localhost:3000")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}

func main() {
	jwtSecret = []byte(getEnv("JWT_SECRET"))
	initDB()
	initRabbitMQ()

	r := gin.Default()
	r.Use(corsMiddleware())

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"service": "wallet-service", "status": "ok"})
	})

	protected := r.Group("/wallet", authMiddleware())
	protected.GET("", getOrCreateWallet)
	protected.POST("/topup", TopUpHandler)
	protected.POST("/transfer", transferHandler)
	protected.GET("/transactions", getTransactionHandler)

	port := getEnv("PORT")
	log.Printf("wallet-service running on port: %s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("failed to start wallet-service: %v", err)
	}
}
