package response

import (
	"time"

	"github.com/google/uuid"
)

type CreatePartnerResponse struct {
	ID uuid.UUID `json:"id"`
}

type PartnerResponse struct {
	ID         uuid.UUID           `json:"id"`
	Name       string              `json:"name"`
	Code       string              `json:"code"`
	Email      string              `json:"email"`
	Address    string              `json:"address"`
	Status     string              `json:"status"`
	Credential *CredentialResponse `json:"credential,omitempty"`
	CreatedAt  time.Time           `json:"createdAt"`
	UpdatedAt  *time.Time          `json:"updatedAt"`
}
