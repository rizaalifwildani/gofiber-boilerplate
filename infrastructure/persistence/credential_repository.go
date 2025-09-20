package persistence

import (
	"context"

	"github.com/rizaalifwildani/gofiber-boilerplate/configs/databases"
	"github.com/rizaalifwildani/gofiber-boilerplate/domain/models"
	domainrepositories "github.com/rizaalifwildani/gofiber-boilerplate/domain/repositories"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type credentialRepository struct {
	DB *databases.Postgres
}

func NewCredentialRepository(db *databases.Postgres) domainrepositories.ICredentialRepository {
	return &credentialRepository{
		DB: db,
	}
}

func (r *credentialRepository) Save(ctx context.Context, req *models.CredentialModel, tx ...*gorm.DB) error {
	q := r.DB.WithContext(ctx)
	if tx != nil {
		q = tx[0]
	}

	return q.Clauses(clause.OnConflict{
		Columns: []clause.Column{
			{Name: "partner_code"},
		},
		DoUpdates: clause.AssignmentColumns([]string{"public_key", "updated_at"}),
	}).Create(&req).Error
}
