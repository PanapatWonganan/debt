package models

import (
	"time"

	"gorm.io/gorm"
)

type Branch struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	Name      string         `gorm:"type:varchar(255);not null" json:"name"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	// Relationships
	Debtors []Debtor `gorm:"foreignKey:BranchID" json:"debtors,omitempty"`
	Users   []User   `gorm:"foreignKey:BranchID" json:"users,omitempty"`
}
