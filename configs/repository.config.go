package configs

import (
	"github.com/rizaalifwildani/gofiber-boilerplate/configs/databases"
	domainrepositories "github.com/rizaalifwildani/gofiber-boilerplate/domain/repositories"
	"github.com/rizaalifwildani/gofiber-boilerplate/infrastructure/persistence"
)

type Repositories struct {
	IPartnerRepository    domainrepositories.IPartnerRepository
	ICredentialRepository domainrepositories.ICredentialRepository
}

func NewRepositories(postgre *databases.Postgres) *Repositories {
	return &Repositories{
		IPartnerRepository:    persistence.NewPartnerRepository(postgre),
		ICredentialRepository: persistence.NewCredentialRepository(postgre),
	}
}
