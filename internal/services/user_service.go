package services

import (
	"errors"
	"fingo/internal/database"
	dto "fingo/internal/dto"
	"fingo/internal/models"
	"fingo/internal/utils"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type UserService struct {
	db *gorm.DB
}

func NewUserService() *UserService {
	return &UserService{
		db: database.DB,
	}
}

func (s *UserService) CreateUser(user *models.User) error {
	// Hash the password before saving
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err !=nil {
		return err
	}
	user.Password = string(hashedPassword)

	return database.DB.Create(user).Error
}

func (s *UserService) GetUserByEmail(email string) (*models.User, error) {
	var user models.User
	if err := database.DB.Where("email = ?", email).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (s *UserService) ValidateCredentials(email, password string) (uint, error) {
	user, err := s.GetUserByEmail(email)
	if err != nil {
		return 0, errors.New("invalid credentials")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return 0, errors.New("invalid credentials")
	}
	return user.ID, nil
}

// GetUserByID returns the raw user model for internal service use
func (s *UserService) GetUserByID(id uint) (*models.User, error) {
	var user models.User
	if err := s.db.First(&user, id).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

// GetUserProfile returns a secure DTO suitable for responses
func (s *UserService) GetUserProfile(id uint) (*dto.SecureUserResponse, error) {
	user, err := s.GetUserByID(id)
	if err != nil {
		return nil, err
	}
	resp := &dto.SecureUserResponse{
		ID:          user.ID,
		Name:        user.FullName,
		PhoneMasked: utils.MaskPhone(user.Phone),
	}
	return resp, nil
}

func (s *UserService) UpdateUser(user *models.User) error {
	return s.db.Model(&models.User{}).Where("id = ?", user.ID).
		Updates(map[string]interface{}{
			"full_name": user.FullName,
			"phone":     user.Phone,
		}).Error
}

func (s *UserService) UpdatePassword(userID uint, oldPassword, newPassword string) error {
	user, err := s.GetUserByID(userID)
	if err != nil {
		return err
	}

	// Verify old password
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(oldPassword)); err != nil {
		return errors.New("invalid old password")
	}

	// Hash new password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	return s.db.Model(&models.User{}).Where("id = ?", userID).
		Update("password", string(hashedPassword)).Error
}
