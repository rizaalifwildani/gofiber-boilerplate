package persistence

import (
	"context"

	"github.com/google/uuid"
	"github.com/rizaalifwildani/gofiber-boilerplate/configs/databases"
	"github.com/rizaalifwildani/gofiber-boilerplate/domain/models"
	domainrepositories "github.com/rizaalifwildani/gofiber-boilerplate/domain/repositories"
	"gorm.io/gorm"
)

type partnerRepository struct {
	DB *databases.Postgres
}

func NewPartnerRepository(db *databases.Postgres) domainrepositories.IPartnerRepository {
	return &partnerRepository{
		DB: db,
	}
}

func (r *partnerRepository) ExistCode(ctx context.Context, code string, ID ...uuid.UUID) (bool, error) {
	exists := false
	query := "SELECT EXISTS(SELECT 1 FROM partners.partners WHERE code = ?"
	args := []any{code}

	if ID != nil {
		query += " AND id != ?)"
		args = append(args, ID[0])
	} else {
		query += ")"
	}

	if err := r.DB.WithContext(ctx).Raw(query, args...).Scan(&exists).Error; err != nil {
		return false, err
	}
	return exists, nil
}

func (r *partnerRepository) ExistEmail(ctx context.Context, email string, ID ...uuid.UUID) (bool, error) {
	exists := false
	query := "SELECT EXISTS(SELECT 1 FROM partners.partners WHERE email = ?"
	args := []any{email}

	if ID != nil {
		query += " AND id != ?)"
		args = append(args, ID[0])
	} else {
		query += ")"
	}

	if err := r.DB.WithContext(ctx).Raw(query, args...).Scan(&exists).Error; err != nil {
		return false, err
	}
	return exists, nil
}

func (r *partnerRepository) Create(ctx context.Context, req *models.PartnerModel, tx ...*gorm.DB) error {
	q := r.DB.WithContext(ctx)
	if tx != nil {
		q = tx[0]
	}

	return q.Create(req).Error
}

func (r *partnerRepository) Update(ctx context.Context, req *models.PartnerModel, tx ...*gorm.DB) error {
	q := r.DB.WithContext(ctx)
	if tx != nil {
		q = tx[0]
	}

	return q.Omit("Credential").Updates(req).Error
}

func (r *partnerRepository) FindOne(ctx context.Context, req *models.PartnerModel) error {
	query := r.DB.WithContext(ctx).Where(&models.PartnerModel{ID: req.ID}).First(req)

	if query.Error != nil {
		return query.Error
	}

	if query.RowsAffected < 1 {
		return gorm.ErrRecordNotFound
	}

	return nil
}
