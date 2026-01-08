package services

import (
	"fingo/internal/database"
	"fingo/internal/models"
	dto "fingo/internal/dto"
	"fmt"
	"time"

	"gorm.io/gorm"
)

type AccountService struct {
	db *gorm.DB
}

func NewAccountService() *AccountService {
	return &AccountService{db: database.DB}
}

// CreateAccount creates a new account and returns a full AccountResponse DTO
func (s *AccountService) CreateAccount(userID uint, accountType models.AccountType, balance float64) (*dto.AccountResponse, error) {
	account := &models.Account{
		UserID:    userID,
		AccountNo: generateAccountNumber(),
		Type:      accountType,
		Status:    models.AccountStatusActive,
		Balance:   balance,
	}

	if err := s.db.Create(account).Error; err != nil {
		return nil, err
	}

	return mapToAccountResponse(account), nil
}

func (s *AccountService) GetAccountBalance(accountID uint) (float64, error) {
	var account models.Account
	if err := s.db.First(&account, accountID).Error; err != nil {
		return 0, err
	}
	return account.Balance, nil
}

func (s *AccountService) GetAccountByID(accountID uint) (*models.Account, error) {
	var account models.Account
	if err := s.db.First(&account, accountID).Error; err != nil {
		return nil, err
	}
	return &account, nil
}

func (s *AccountService) GetAccount(id uint) (*models.Account, error) {
	return s.GetAccountByID(id)
}

func (s *AccountService) GetUserAccounts(userID uint) ([]models.Account, error) {
	var accounts []models.Account
	if err := s.db.Where("user_id = ?", userID).Find(&accounts).Error; err != nil {
		return nil, err
	}
	return accounts, nil
}

func (s *AccountService) GetAccountDTO(accountID uint) (*dto.AccountResponse, error) {
	account, err := s.GetAccountByID(accountID)
	if err != nil {
		return nil, err
	}
	return mapToAccountResponse(account), nil
}

func (s *AccountService) GetUserAccountsDTO(userID uint) ([]dto.AccountResponse, error) {
	accounts, err := s.GetUserAccounts(userID)
	if err != nil {
		return nil, err
	}
	res := make([]dto.AccountResponse, 0, len(accounts))
	for _, a := range accounts {
		res = append(res, *mapToAccountResponse(&a))
	}
	return res, nil
}

func (s *AccountService) UpdateAccount(account *models.Account) error {
	return s.db.Model(account).Updates(map[string]interface{}{"type": account.Type}).Error
}

func (s *AccountService) UpdateAccountDTO(accountID uint, newType models.AccountType) (*dto.AccountResponse, error) {
	account, err := s.GetAccountByID(accountID)
	if err != nil {
		return nil, err
	}

	if err := s.db.Model(&models.Account{}).Where("id = ?", accountID).Update("type", newType).Error; err != nil {
		return nil, err
	}

	if err := s.db.First(account, accountID).Error; err != nil {
		return nil, err
	}

	return mapToAccountResponse(account), nil
}

func (s *AccountService) DeleteAccount(id uint) error {
	account, err := s.GetAccountByID(id)
	if err != nil {
		return err
	}
	if account.Balance > 0 {
		return fmt.Errorf("cannot delete account with non-zero balance")
	}
	return s.db.Delete(&models.Account{}, id).Error
}

func generateAccountNumber() string {
	return fmt.Sprintf("ACC-%010d", time.Now().UnixNano()%10000000000)
}

func mapToAccountResponse(a *models.Account) *dto.AccountResponse {
	if a == nil {
		return &dto.AccountResponse{}
	}
	return &dto.AccountResponse{
		ID:        a.ID,
		UserID:    a.UserID,
		AccountNo: a.AccountNo,
		Balance:   a.Balance,
		Type:      string(a.Type),
		Status:    string(a.Status),
		CreatedAt: a.CreatedAt,
		UpdatedAt: a.UpdatedAt,
	}
}
