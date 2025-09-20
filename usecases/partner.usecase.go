package usecases

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jinzhu/copier"
	"github.com/rizaalifwildani/gofiber-boilerplate/configs/databases"
	"github.com/rizaalifwildani/gofiber-boilerplate/constants"
	"github.com/rizaalifwildani/gofiber-boilerplate/domain/models"
	domainrepositories "github.com/rizaalifwildani/gofiber-boilerplate/domain/repositories"
	"github.com/rizaalifwildani/gofiber-boilerplate/dto/request"
	"github.com/rizaalifwildani/gofiber-boilerplate/dto/response"
	"github.com/rizaalifwildani/gofiber-boilerplate/utils"
	responseutils "github.com/rizaalifwildani/gofiber-boilerplate/utils/response"
)

type partnerUsecase struct {
	DB                   *databases.Postgres
	PartnerRepository    domainrepositories.IPartnerRepository
	CredentialRepository domainrepositories.ICredentialRepository
}

type IPartnerUsecase interface {
	Create(ctx context.Context, req *request.CreatePartnerRequest, traceID string) (*response.CreatePartnerResponse, *responseutils.ErrorResponse)
	Update(ctx context.Context, partnerID string, req *request.UpdatePartnerRequest, traceID string) *responseutils.ErrorResponse
}

func NewPartnerUsecase(db *databases.Postgres, partnerRepository domainrepositories.IPartnerRepository, credentialRepository domainrepositories.ICredentialRepository) IPartnerUsecase {
	return &partnerUsecase{
		DB:                   db,
		PartnerRepository:    partnerRepository,
		CredentialRepository: credentialRepository,
	}
}

func (u *partnerUsecase) Create(ctx context.Context, req *request.CreatePartnerRequest, traceID string) (*response.CreatePartnerResponse, *responseutils.ErrorResponse) {
	// request validation
	if codeValidation := utils.RequiredValidation(req.Code, "partner code", 1, 10); codeValidation != nil {
		return nil, codeValidation
	}
	if emailValidation := utils.EmailValidation(req.Email); emailValidation != nil {
		return nil, emailValidation
	}
	if nameValidation := utils.RequiredValidation(req.Name, "partner name", 1, 50); nameValidation != nil {
		return nil, nameValidation
	}
	if req.Status == constants.STATUS_ACTIVE && req.Credential.PublicKey == "" {
		return nil, &responseutils.ErrorResponse{
			HttpCode: responseutils.HC_422.INVALID_REQUEST_DATA.HttpCode,
			Suffix:   responseutils.HC_422.INVALID_REQUEST_DATA.Suffix,
			Message:  responseutils.HC_422.INVALID_REQUEST_DATA.Message,
			Data:     constants.ERR_MSG_PARTNER_STATUS_PUBLIC_KEY,
		}
	}

	// unique validation
	existCodeValidation, err := u.PartnerRepository.ExistCode(ctx, req.Code)
	if err != nil {
		utils.ErrorLog(ctx, constants.ERR_MSG_CHECK_PARTNER_CODE, err, traceID)
		return nil, &responseutils.ErrorResponse{
			HttpCode: responseutils.HC_500.FAILED_FIND_DATA.HttpCode,
			Suffix:   responseutils.HC_500.FAILED_FIND_DATA.Suffix,
			Message:  responseutils.HC_500.FAILED_FIND_DATA.Message,
			Data:     constants.ERR_MSG_CHECK_PARTNER_CODE,
		}
	}
	if existCodeValidation {
		return nil, &responseutils.ErrorResponse{
			HttpCode: responseutils.HC_409.DATA_CONFLICT.HttpCode,
			Suffix:   responseutils.HC_409.DATA_CONFLICT.Suffix,
			Message:  responseutils.HC_409.DATA_CONFLICT.Message,
			Data:     constants.ERR_MSG_UNIQUE_PARTNER_CODE,
		}
	}
	existEmailValidation, err := u.PartnerRepository.ExistEmail(ctx, req.Email)
	if err != nil {
		utils.ErrorLog(ctx, constants.ERR_MSG_CHECK_EMAIL, err, traceID)
		return nil, &responseutils.ErrorResponse{
			HttpCode: responseutils.HC_500.FAILED_FIND_DATA.HttpCode,
			Suffix:   responseutils.HC_500.FAILED_FIND_DATA.Suffix,
			Message:  responseutils.HC_500.FAILED_FIND_DATA.Message,
			Data:     constants.ERR_MSG_CHECK_EMAIL,
		}
	}
	if existEmailValidation {
		return nil, &responseutils.ErrorResponse{
			HttpCode: responseutils.HC_409.DATA_CONFLICT.HttpCode,
			Suffix:   responseutils.HC_409.DATA_CONFLICT.Suffix,
			Message:  responseutils.HC_409.DATA_CONFLICT.Message,
			Data:     constants.ERR_MSG_UNIQUE_EMAIL,
		}
	}

	data := models.PartnerModel{}
	copier.Copy(&data, &req)

	// process
	if err := u.PartnerRepository.Create(ctx, &data); err != nil {
		utils.ErrorLog(ctx, constants.ERR_MSG_CREATE_PARTNER, err, traceID)
		return nil, &responseutils.ErrorResponse{
			HttpCode: responseutils.HC_500.FAILED_CREATE_DATA.HttpCode,
			Suffix:   responseutils.HC_500.FAILED_CREATE_DATA.Suffix,
			Message:  responseutils.HC_500.FAILED_CREATE_DATA.Message,
			Data:     constants.ERR_MSG_CREATE_PARTNER,
		}
	}

	// result
	res := response.CreatePartnerResponse{}
	copier.Copy(&res, &data)
	return &res, nil
}

func (u *partnerUsecase) Update(ctx context.Context, partnerID string, req *request.UpdatePartnerRequest, traceID string) *responseutils.ErrorResponse {
	// parameter validation
	ID, err := uuid.Parse(partnerID)
	if err != nil {
		utils.ErrorLog(ctx, constants.ERR_MSG_INVALID_PARTNER_ID, err, traceID)
		return &responseutils.ErrorResponse{
			HttpCode: responseutils.HC_422.INVALID_PARAM_USAGE.HttpCode,
			Suffix:   responseutils.HC_422.INVALID_PARAM_USAGE.Suffix,
			Message:  responseutils.HC_422.INVALID_PARAM_USAGE.Message,
			Data:     constants.ERR_MSG_INVALID_PARTNER_ID,
		}
	}

	// request validation
	if partnerIDValidation := utils.UuidValidation(ID, "partner id"); partnerIDValidation != nil {
		return partnerIDValidation
	}
	if emailValidation := utils.EmailValidation(req.Email); emailValidation != nil {
		return emailValidation
	}
	if nameValidation := utils.RequiredValidation(req.Name, "partner name", 1, 50); nameValidation != nil {
		return nameValidation
	}
	if req.Status == constants.STATUS_ACTIVE && req.Credential.PublicKey == "" {
		return &responseutils.ErrorResponse{
			HttpCode: responseutils.HC_422.INVALID_REQUEST_DATA.HttpCode,
			Suffix:   responseutils.HC_422.INVALID_REQUEST_DATA.Suffix,
			Message:  responseutils.HC_422.INVALID_REQUEST_DATA.Message,
			Data:     constants.ERR_MSG_PARTNER_STATUS_PUBLIC_KEY,
		}
	}

	// unique validation
	existEmailValidation, err := u.PartnerRepository.ExistEmail(ctx, req.Email, ID)
	if err != nil {
		utils.ErrorLog(ctx, constants.ERR_MSG_CHECK_EMAIL, err, traceID)
		return &responseutils.ErrorResponse{
			HttpCode: responseutils.HC_500.FAILED_FIND_DATA.HttpCode,
			Suffix:   responseutils.HC_500.FAILED_FIND_DATA.Suffix,
			Message:  responseutils.HC_500.FAILED_FIND_DATA.Message,
			Data:     constants.ERR_MSG_CHECK_EMAIL,
		}
	}
	if existEmailValidation {
		return &responseutils.ErrorResponse{
			HttpCode: responseutils.HC_422.INVALID_REQUEST_DATA.HttpCode,
			Suffix:   responseutils.HC_422.INVALID_REQUEST_DATA.Suffix,
			Message:  responseutils.HC_422.INVALID_REQUEST_DATA.Message,
			Data:     constants.ERR_MSG_UNIQUE_EMAIL,
		}
	}

	// process
	data := models.PartnerModel{
		ID: ID,
	}
	copier.Copy(&data, &req)

	tx := u.DB.WithContext(ctx).Begin()
	defer func() {
		if r := recover(); r != nil {
			utils.ErrorLog(ctx, "recovered update partner from panic", fmt.Errorf("%v", r), traceID)
			tx.Rollback()
		}
	}()

	if err := u.PartnerRepository.Update(ctx, &data, tx); err != nil {
		utils.ErrorLog(ctx, constants.ERR_MSG_UPDATE_PARTNER, err, traceID)
		tx.Rollback()
		return &responseutils.ErrorResponse{
			HttpCode: responseutils.HC_500.FAILED_UPDATE_DATA.HttpCode,
			Suffix:   responseutils.HC_500.FAILED_UPDATE_DATA.Suffix,
			Message:  responseutils.HC_500.FAILED_UPDATE_DATA.Message,
			Data:     constants.ERR_MSG_UPDATE_PARTNER,
		}
	}

	if req.Credential != nil {
		// Find Partner
		if err := u.PartnerRepository.FindOne(ctx, &data); err != nil {
			utils.ErrorLog(ctx, constants.ERR_MSG_UPDATE_CREDENTIAL, err, traceID)
			tx.Rollback()
			return &responseutils.ErrorResponse{
				HttpCode: responseutils.HC_500.FAILED_UPDATE_DATA.HttpCode,
				Suffix:   responseutils.HC_500.FAILED_UPDATE_DATA.Suffix,
				Message:  responseutils.HC_500.FAILED_UPDATE_DATA.Message,
				Data:     constants.ERR_MSG_UPDATE_CREDENTIAL,
			}
		}
		// Save Credential
		credential := models.CredentialModel{
			PartnerCode: data.Code,
			PublicKey:   req.Credential.PublicKey,
		}
		if err := u.CredentialRepository.Save(ctx, &credential, tx); err != nil {
			utils.ErrorLog(ctx, constants.ERR_MSG_UPDATE_CREDENTIAL, err, traceID)
			tx.Rollback()
			return &responseutils.ErrorResponse{
				HttpCode: responseutils.HC_500.FAILED_UPDATE_DATA.HttpCode,
				Suffix:   responseutils.HC_500.FAILED_UPDATE_DATA.Suffix,
				Message:  responseutils.HC_500.FAILED_UPDATE_DATA.Message,
				Data:     constants.ERR_MSG_UPDATE_CREDENTIAL,
			}
		}
	}

	if err := tx.Commit().Error; err != nil {
		utils.ErrorLog(ctx, constants.ERR_MSG_UPDATE_PARTNER, err, traceID)
		return &responseutils.ErrorResponse{
			HttpCode: responseutils.HC_500.FAILED_UPDATE_DATA.HttpCode,
			Suffix:   responseutils.HC_500.FAILED_UPDATE_DATA.Suffix,
			Message:  responseutils.HC_500.FAILED_UPDATE_DATA.Message,
			Data:     constants.ERR_MSG_UPDATE_PARTNER,
		}
	}

	return nil
}
