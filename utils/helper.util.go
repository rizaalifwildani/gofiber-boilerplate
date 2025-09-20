package utils

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
)

// GenerateClientSecret generates a secure random client secret
func GenerateClientSecret() (string, error) {
	// length is the number of bytes before encoding
	bytes := make([]byte, 16)
	_, err := rand.Read(bytes)
	if err != nil {
		return "", fmt.Errorf("failed to generate random bytes: %w", err)
	}

	// Base64 encode (URL safe, no padding)
	secret := base64.RawURLEncoding.EncodeToString(bytes)
	return secret, nil
}
