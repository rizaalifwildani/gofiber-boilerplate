package request

type CreatePartnerRequest struct {
	Name       string             `json:"name"`
	Code       string             `json:"code"`
	Email      string             `json:"email"`
	Address    string             `json:"address"`
	Status     string             `json:"status"`
	Credential *CredentialRequest `json:"credential,omitempty"`
}

type UpdatePartnerRequest struct {
	Name       string             `json:"name"`
	Email      string             `json:"email"`
	Address    string             `json:"address"`
	Status     string             `json:"status"`
	Credential *CredentialRequest `json:"credential,omitempty"`
}
