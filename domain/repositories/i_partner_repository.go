package domainrepositories

import (
	"context"

	"github.com/google/uuid"
	"github.com/rizaalifwildani/gofiber-boilerplate/domain/models"
	"gorm.io/gorm"
)

type IPartnerRepository interface {
	ExistCode(ctx context.Context, code string, ID ...uuid.UUID) (bool, error)
	ExistEmail(ctx context.Context, email string, ID ...uuid.UUID) (bool, error)
	Create(ctx context.Context, model *models.PartnerModel, tx ...*gorm.DB) error
	Update(ctx context.Context, model *models.PartnerModel, tx ...*gorm.DB) error
	FindOne(ctx context.Context, model *models.PartnerModel) error
}
