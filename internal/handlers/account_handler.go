package handlers

import (
	"net/http"
	"strconv"

	"fingo/internal/dto"
	"fingo/internal/models"
	"fingo/internal/services"

	"github.com/gin-gonic/gin"
)

type AccountHandler struct {
    accountService *services.AccountService
}

func NewAccountHandler(accountService *services.AccountService) *AccountHandler {
    return &AccountHandler{accountService: accountService}
}

func (h *AccountHandler) CreateAccount(c *gin.Context) {
    var req dto.CreateAccountRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    acctType := models.AccountType(req.AccountType)
    accountResp, err := h.accountService.CreateAccount(req.UserID, acctType, req.Balance)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusCreated, accountResp)
}

func (h *AccountHandler) GetBalance(c *gin.Context) {
    idStr := c.Param("id")
    id, err := strconv.ParseUint(idStr, 10, 64)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "invalid account id"})
        return
    }
    balance, err := h.accountService.GetAccountBalance(uint(id))
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusOK, gin.H{"balance": balance})
}

func (h *AccountHandler) GetAccounts(c *gin.Context) {
    userID := c.GetUint("user_id") // from JWT middleware
    accountsResp, err := h.accountService.GetUserAccountsDTO(userID)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get accounts"})
        return
    }
    c.JSON(http.StatusOK, accountsResp)
}

func (h *AccountHandler) GetAccount(c *gin.Context) {
    idStr := c.Param("id")
    id, err := strconv.ParseUint(idStr, 10, 64)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "invalid account id"})
        return
    }

    // Load raw model to verify ownership
    accountModel, err := h.accountService.GetAccount(uint(id))
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    userID := c.GetUint("user_id")
    if accountModel.UserID != userID {
        c.JSON(http.StatusForbidden, gin.H{"error": "unauthorized access"})
        return
    }
    // Map to DTO
    accountResp, err := h.accountService.GetAccountDTO(uint(id))
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusOK, accountResp)
}

func (h *AccountHandler) UpdateAccount(c *gin.Context) {
    idStr := c.Param("id")
    id, err := strconv.ParseUint(idStr, 10, 64)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "invalid account id"})
        return
    }

    var req dto.UpdateAccountRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    // Verify account ownership
    accountModel, err := h.accountService.GetAccount(uint(id))
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    userID := c.GetUint("user_id")
    if accountModel.UserID != userID {
        c.JSON(http.StatusForbidden, gin.H{"error": "unauthorized access"})
        return
    }

    // Update via service which returns DTO
    updatedResp, err := h.accountService.UpdateAccountDTO(uint(id), models.AccountType(req.AccountType))
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update account"})
        return
    }

    c.JSON(http.StatusOK, updatedResp)
}

func (h *AccountHandler) DeleteAccount(c *gin.Context) {
    idStr := c.Param("id")
    id, err := strconv.ParseUint(idStr, 10, 64)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "invalid account id"})
        return
    }

    // Verify account ownership
    account, err := h.accountService.GetAccount(uint(id))
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    userID := c.GetUint("user_id")
    if account.UserID != userID {
        c.JSON(http.StatusForbidden, gin.H{"error": "unauthorized access"})
        return
    }

    if err := h.accountService.DeleteAccount(uint(id)); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete account"})
        return
    }

    c.JSON(http.StatusOK, gin.H{"message": "Account deleted successfully"})
}