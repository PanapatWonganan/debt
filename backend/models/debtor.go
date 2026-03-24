package models

import (
	"time"

	"gorm.io/gorm"
)

type Debtor struct {
	ID                uint           `gorm:"primarykey" json:"id"`
	FullName          string         `gorm:"type:varchar(255);not null" json:"full_name"`
	Agency            string         `gorm:"type:varchar(255)" json:"agency"`
	BranchID          uint           `gorm:"not null" json:"branch_id"`
	OutstandingAmount      float64        `gorm:"type:decimal(15,2);not null" json:"outstanding_amount"`
	OutstandingInstallments int         `gorm:"type:int;default:0" json:"outstanding_installments"`
	PhoneNumber            string         `gorm:"type:varchar(50)" json:"phone_number"`
	FollowUpDate      time.Time      `gorm:"type:date;not null" json:"follow_up_date"`
	Status            string         `gorm:"type:varchar(255);default:'ค้าง 1 เดือน'" json:"status"`
	CreatedAt         time.Time      `json:"created_at"`
	UpdatedAt         time.Time      `json:"updated_at"`
	DeletedAt         gorm.DeletedAt `gorm:"index" json:"-"`

	// Relationships
	Branch  Branch   `gorm:"foreignKey:BranchID" json:"branch"`
	Notices []Notice `gorm:"foreignKey:DebtorID" json:"notices,omitempty"`
}
