package handlers

import (
	"fingo/internal/dto"
	"fingo/internal/services"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type TransactionHandler struct {
    transactionService *services.TransactionService
}

func NewTransactionHandler(transactionService *services.TransactionService) *TransactionHandler {
    return &TransactionHandler{
        transactionService: transactionService,
    }
}

func (h *TransactionHandler) CreateDeposit(c *gin.Context) {
    var req dto.DepositRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    transaction, err := h.transactionService.CreateDeposit(req.AccountID, req.Amount, req.Description)
    if err != nil {
        switch err {
        case services.ErrAccountNotFound:
            c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
            return
        case services.ErrInvalidAmount:
            c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
            return
        default:
            c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
            return
        }
    }

    c.JSON(http.StatusCreated, transaction)
}

func (h *TransactionHandler) CreateTransfer(c *gin.Context) {
    var req dto.TransferRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    transaction, err := h.transactionService.CreateTransfer(
        req.FromAccountID,
        req.ToAccountID,
        req.Amount,
        req.Description,
    )
    if err != nil {
        switch err {
        case services.ErrAccountNotFound:
            c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
            return
        case services.ErrInvalidAmount, services.ErrInvalidTransferToSelf:
            c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
            return
        case services.ErrInsufficientBalance:
            c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
            return
        default:
            c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
            return
        }
    }

    c.JSON(http.StatusCreated, transaction)
}

// GetTransactions returns list of transactions with optional filtering
func (h *TransactionHandler) GetTransactions(c *gin.Context) {
    // Get query parameters for filtering
    accountID := c.Query("account_id")
    var accID uint
    if accountID != "" {
        id, err := strconv.ParseUint(accountID, 10, 32)
        if err != nil {
            c.JSON(http.StatusBadRequest, gin.H{"error": "invalid account_id"})
            return
        }
        accID = uint(id)
    }

    transactions, err := h.transactionService.GetTransactions(accID)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusOK, transactions)
}

// GetTransaction returns details of a specific transaction
func (h *TransactionHandler) GetTransaction(c *gin.Context) {
    id := c.Param("id")
    transID, err := strconv.ParseUint(id, 10, 32)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "invalid transaction id"})
        return
    }

    transaction, err := h.transactionService.GetTransaction(uint(transID))
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    c.JSON(http.StatusOK, transaction)
}