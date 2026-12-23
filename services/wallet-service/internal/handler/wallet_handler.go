package handler

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"payflow/wallet-service/internal/broker"
	"payflow/wallet-service/internal/model"
	"payflow/wallet-service/internal/repository"
)

type WalletHandler struct {
	repo      *repository.WalletRepository
	publisher *broker.Publisher
}

func NewWalletHandler(repo *repository.WalletRepository, publisher *broker.Publisher) *WalletHandler {
	return &WalletHandler{
		repo:      repo,
		publisher: publisher,
	}
}

func (h *WalletHandler) GetOrCreateWallet(c *gin.Context) {
	userID := c.GetInt("user_id")
	wallet, err := h.repo.GetOrCreateWallet(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to retrieve wallet"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"wallet": wallet})
}

func (h *WalletHandler) TopUp(c *gin.Context) {
	userID := c.GetInt("user_id")
	var req model.TopUpRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	newBalance, err := h.repo.TopUp(userID, req.Amount)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to process top-up"})
		return
	}

	h.publisher.PublishEvent(model.TransactionEvent{
		Type:      "TOPUP",
		ToUserId:  userID,
		Amount:    req.Amount,
		Timestamp: time.Now(),
	})

	c.JSON(http.StatusOK, gin.H{"message": "top-up successful", "balance": newBalance})
}

func (h *WalletHandler) Transfer(c *gin.Context) {
	fromUserID := c.GetInt("user_id")
	var req model.TransferRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.ToUserId == fromUserID {
		c.JSON(http.StatusBadRequest, gin.H{"error": "cannot transfer to yourself"})
		return
	}

	err := h.repo.Transfer(fromUserID, req.ToUserId, req.Amount)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrSenderWalletNotFound):
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		case errors.Is(err, repository.ErrRecipientWalletNotFound):
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		case errors.Is(err, repository.ErrInsufficientBalance):
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to process transfer"})
		}
		return
	}

	h.publisher.PublishEvent(model.TransactionEvent{
		Type:       "TRANSFER",
		FromUserId: fromUserID,
		ToUserId:   req.ToUserId,
		Amount:     req.Amount,
		Timestamp:  time.Now(),
	})

	c.JSON(http.StatusOK, gin.H{"message": "transfer successful", "amount": req.Amount})
}

func (h *WalletHandler) GetTransactions(c *gin.Context) {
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

	if txType != "" && txType != "TOPUP" && txType != "TRANSFER" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "type parameter must be TOPUP or TRANSFER"})
		return
	}

	transactions, totalData, err := h.repo.GetTransactions(userID, page, limit, txType)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch transaction history"})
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
