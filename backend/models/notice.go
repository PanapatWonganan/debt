package models

import (
	"time"
)

type Notice struct {
	ID               uint       `gorm:"primarykey" json:"id"`
	DebtorID         uint       `json:"debtor_id"`
	UserID           uint       `json:"user_id"`
	Status           string     `gorm:"type:varchar(100);not null" json:"status"`
	Note             string     `gorm:"type:text" json:"note"`
	NextFollowUpDate *time.Time `json:"next_follow_up_date"`
	CreatedAt        time.Time  `json:"created_at"`

	// Relationships
	Debtor *Debtor `gorm:"foreignKey:DebtorID" json:"debtor,omitempty"`
	User   *User   `gorm:"foreignKey:UserID" json:"user,omitempty"`
}
