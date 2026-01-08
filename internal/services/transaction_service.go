package services

import (
	"errors"
	"fingo/internal/database"
	dto "fingo/internal/dto"
	"fingo/internal/models"
	"fmt"
	"time"

	"gorm.io/gorm"
)

var (
	ErrAccountNotFound        = errors.New("account not found")
	ErrInsufficientBalance    = errors.New("insufficient balance")
	ErrInvalidTransferToSelf  = errors.New("cannot transfer to the same account")
	ErrInvalidAmount          = errors.New("amount must be greater than zero")
)

type TransactionService struct {
	db *gorm.DB
}

func NewTransactionService() *TransactionService {
	return &TransactionService{
		db: database.DB,
	}
}

func (s *TransactionService) CreateDeposit(accountID uint, amount float64, description string) (*dto.TransactionResponse, error){
	tx := s.db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()
	if amount <= 0 {
		tx.Rollback()
		return nil, ErrInvalidAmount
	}

	// ensure account exists
	var acctCheck models.Account
	if err := tx.First(&acctCheck, accountID).Error; err != nil {
		tx.Rollback()
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrAccountNotFound
		}
		return nil, err
	}

	//Create transaction record
	transaction := &models.Transaction{
		FromAccountID: accountID,
		Amount: 	  amount,
		Type:		  models.DepositTransaction,
		Status:		  models.TransactionStatusPending,
		Description:   description,
		Reference:     generateTransactionReference(),
	}
	if err := tx.Create(transaction).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	//Update account balance
	if err := tx.Model(&models.Account{}).Where("id = ?", accountID).
		UpdateColumn("balance", gorm.Expr("balance + ?", amount)).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	// Fetch updated balance inside the transaction and persist it on the transaction
	var acct models.Account
	if err := tx.First(&acct, accountID).Error; err != nil {
		tx.Rollback()
		return nil, err
	}
	transaction.BalanceAfter = acct.Balance

	// Update transaction status and save transaction (with balance_after)
	transaction.Status = models.TransactionStatusCompleted
	if err := tx.Save(transaction).Error; err != nil {
		tx.Rollback()
		return nil, err
	}
	if err := tx.Commit().Error; err != nil {
		return nil, err
	}

	resp := &dto.TransactionResponse{
		ID:           transaction.ID,
		Type:         string(transaction.Type),
		Amount:       transaction.Amount,
		BalanceAfter: transaction.BalanceAfter,
		CreatedAt:    transaction.CreatedAt.Format(time.RFC3339),
	}
	return resp, nil
}


func (s *TransactionService) CreateTransfer(fromAccountID, toAccountID uint, amount float64, description string) (*dto.TransactionResponse, error) {
	tx := s.db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()
	// validate input
	if amount <= 0 {
		tx.Rollback()
		return nil, ErrInvalidAmount
	}
	if fromAccountID == toAccountID {
		tx.Rollback()
		return nil, ErrInvalidTransferToSelf
	}

	// check sender exists
	var fromAccount models.Account
	if err := tx.First(&fromAccount, fromAccountID).Error; err != nil {
		tx.Rollback()
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrAccountNotFound
		}
		return nil, err
	}

	// check receiver exists
	var toAccount models.Account
	if err := tx.First(&toAccount, toAccountID).Error; err != nil {
		tx.Rollback()
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrAccountNotFound
		}
		return nil, err
	}

	// check sufficient balance
	if fromAccount.Balance < amount {
		tx.Rollback()
		return nil, ErrInsufficientBalance
	}
	//Create transaction record
	transaction := &models.Transaction{
		FromAccountID: fromAccountID,
		ToAccountID:   &toAccountID,
		Amount:        amount,
		Type:          models.TransferTransaction,
		Status:        models.TransactionStatusPending,
		Description:   description,
		Reference:     generateTransactionReference(),
	}
	if err := tx.Create(transaction).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	//Deduct from sender
	if err := tx.Model(&models.Account{}).Where("id = ?", fromAccountID).
		UpdateColumn("balance", gorm.Expr("balance - ?", amount)).Error; err != nil {
		tx.Rollback()
		return nil, err	
	}

	//Add to receiver
	if err := tx.Model(&models.Account{}).Where("id = ?", toAccountID).
		UpdateColumn("balance", gorm.Expr("balance + ?", amount)).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	// Fetch sender balance inside tx and persist it on transaction
	var acct models.Account
	if err := tx.First(&acct, fromAccountID).Error; err != nil {
		tx.Rollback()
		return nil, err
	}
	transaction.BalanceAfter = acct.Balance

	//Update transaction status
	transaction.Status = models.TransactionStatusCompleted
	if err := tx.Save(transaction).Error; err != nil {
		tx.Rollback()
		return nil, err
	}
	if err := tx.Commit().Error; err != nil {
		return nil, err
	}

	resp := &dto.TransactionResponse{
		ID:           transaction.ID,
		Type:         string(transaction.Type),
		Amount:       transaction.Amount,
		BalanceAfter: transaction.BalanceAfter,
		CreatedAt:    transaction.CreatedAt.Format(time.RFC3339),
	}
	return resp, nil
}

func (s *TransactionService) GetTransactions(accountID uint) ([]dto.TransactionResponse, error) {
	var transactions []models.Transaction
	query := s.db.Order("created_at desc")
	if accountID != 0 {
		query = query.Where("from_account_id = ? OR to_account_id = ?", accountID, accountID)
	}
	if err := query.Find(&transactions).Error; err != nil {
		return nil, err
	}
	res := make([]dto.TransactionResponse, 0, len(transactions))
	for _, t := range transactions {
		res = append(res, dto.TransactionResponse{
			ID:           t.ID,
			Type:         string(t.Type),
			Amount:       t.Amount,
			BalanceAfter: t.BalanceAfter,
			CreatedAt:    t.CreatedAt.Format(time.RFC3339),
		})
	}
	return res, nil
}

func (s *TransactionService) GetTransaction(id uint) (*dto.TransactionResponse, error) {
	var transaction models.Transaction
	if err := s.db.First(&transaction, id).Error; err != nil {
		return nil, err
	}
	return &dto.TransactionResponse{
		ID:           transaction.ID,
		Type:         string(transaction.Type),
		Amount:       transaction.Amount,
		BalanceAfter: transaction.BalanceAfter,
		CreatedAt:    transaction.CreatedAt.Format(time.RFC3339),
	}, nil
}

func generateTransactionReference() string {
	return fmt.Sprintf("TXN-%d", time.Now().UnixNano())
}