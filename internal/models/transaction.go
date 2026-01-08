package models

import (
	"time"

	"gorm.io/gorm"
)

type TransactionType string
type TransactionStatus string

const (
    DepositTransaction  TransactionType = "deposit"
    WithdrawTransaction TransactionType = "withdraw"
    TransferTransaction TransactionType = "transfer"

    TransactionStatusPending   TransactionStatus = "pending"
    TransactionStatusCompleted TransactionStatus = "completed"
    TransactionStatusFailed    TransactionStatus = "failed"
)

type Transaction struct {
    ID            uint              `gorm:"primaryKey"`
    FromAccountID uint              `gorm:"not null"`
    FromAccount   Account           `gorm:"foreignKey:FromAccountID"`
    ToAccountID   *uint             `gorm:"default:null"`
    ToAccount     *Account          `gorm:"foreignKey:ToAccountID"`
    Amount        float64           `gorm:"not null"`
    BalanceAfter  float64           `gorm:"not null;default:0" json:"balance_after"`
    Type          TransactionType   `gorm:"not null;type:varchar(20)"`
    Status        TransactionStatus `gorm:"not null;type:varchar(20);default:'pending'"`
    Reference     string           `gorm:"not null"`
    Description   string
    CreatedAt     time.Time
    UpdatedAt     time.Time
    DeletedAt     gorm.DeletedAt    `gorm:"index"`
}