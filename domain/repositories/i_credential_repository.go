package domainrepositories

import (
	"context"

	"github.com/rizaalifwildani/gofiber-boilerplate/domain/models"
	"gorm.io/gorm"
)

type ICredentialRepository interface {
	Save(ctx context.Context, model *models.CredentialModel, tx ...*gorm.DB) error
}
