package models

import (
	"time"
	"gorm.io/gorm"
)

type AccountType string
type AccountStatus string

const (
	SavingsAccount AccountType = "savings"
	CheckingAccount AccountType = "checking"

	AccountStatusActive   AccountStatus = "active"
	AccountStatusFrozen   AccountStatus = "frozen"
	AccountStatusClosed   AccountStatus = "closed"
)

type Account struct {
	ID          uint           `gorm:"primaryKey"`
	UserID      uint           `gorm:"not null"`
	User        User           `gorm:"foreignKey:UserID"`
	AccountNo   string         `gorm:"unique;not null"`
	Balance     float64        `gorm:"not null;default:0"`
	Type        AccountType    `gorm:"type:varchar(20);not null"`
	Status      AccountStatus  `gorm:"type:varchar(20);not null;default:'active'"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   gorm.DeletedAt `gorm:"index"`
}