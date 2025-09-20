package models

import (
	"time"

	"github.com/google/uuid"
	"github.com/rizaalifwildani/gofiber-boilerplate/utils"
	"gorm.io/gorm"
)

// CredentialModel represents the structure of the partners.partner_credentials table in database.
type CredentialModel struct {
	ID           uuid.UUID `gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	PartnerCode  string    `gorm:"size:20;NOT NULL"`
	ClientID     uuid.UUID `gorm:"type:uuid;unique;default:NULL"`
	ClientSecret string    `gorm:"size:32;unique;default:NULL"`
	PublicKey    string    `gorm:"type:text;unique;default:NULL"`
	CreatedAt    time.Time `gorm:"autoCreateTime"`
	UpdatedAt    time.Time `gorm:"autoUpdateTime"`

	Partner *PartnerModel `gorm:"foreignKey:PartnerCode;references:Code;constraint:OnDelete:SET NULL:OnUpdate:CASCADE"`
}

// TableName returns the name of the table for the CredentialModel struct.
func (CredentialModel) TableName() string {
	return "partners.credentials"
}

// BeforeCreate GORM hook to set specific default value
func (m *CredentialModel) BeforeCreate(tx *gorm.DB) (err error) {
	m.ID = uuid.New()
	m.ClientID = uuid.New()

	secret, errSecret := utils.GenerateClientSecret()
	if errSecret != nil {
		return errSecret
	}
	m.ClientSecret = secret
	return
}
