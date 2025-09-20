package response

import (
	"time"

	"github.com/google/uuid"
)

type CredentialResponse struct {
	ID           uuid.UUID  `json:"id"`
	PartnerCode  string     `json:"partnerCode"`
	ClientID     string     `json:"clientId"`
	ClientSecret string     `json:"clientSecret"`
	PublicKey    string     `json:"publicKey"`
	CreatedAt    time.Time  `json:"createdAt"`
	UpdatedAt    *time.Time `json:"updatedAt"`
}
