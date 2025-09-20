package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// PartnerModel represents the structure of the partners.partners table in database.
type PartnerModel struct {
	ID        uuid.UUID `gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	Name      string    `gorm:"size:50;NOT NULL"`
	Code      string    `gorm:"unique;size:10;NOT NULL"`
	Email     string    `gorm:"unique;size:50;NOT NULL"`
	Address   string    `gorm:"type:text;NOT NULL"`
	Status    string    `gorm:"size:10;default:inactive"`
	CreatedAt time.Time `gorm:"autoCreateTime"`
	UpdatedAt time.Time `gorm:"autoUpdateTime"`

	Credential *CredentialModel `gorm:"foreignKey:PartnerCode;references:Code;constraint:OnDelete:SET NULL:OnUpdate:CASCADE"`
}

// TableName returns the name of the table for the PartnerModel struct.
func (PartnerModel) TableName() string {
	return "partners.partners"
}

// BeforeCreate GORM hook to set specific default value
func (m *PartnerModel) BeforeCreate(tx *gorm.DB) (err error) {
	m.ID = uuid.New()
	return
}
