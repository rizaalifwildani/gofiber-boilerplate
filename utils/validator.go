package utils

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/google/uuid"
	responseutils "github.com/rizaalifwildani/gofiber-boilerplate/utils/response"
)

func RequiredValidation(value string, key string, min int, max ...int) *responseutils.ErrorResponse {
	res := responseutils.ErrorResponse{
		HttpCode: responseutils.HC_422.INVALID_REQUEST_DATA.HttpCode,
		Suffix:   responseutils.HC_422.INVALID_REQUEST_DATA.Suffix,
		Message:  responseutils.HC_422.INVALID_REQUEST_DATA.Message,
	}

	if len(value) < min {
		res.Data = fmt.Sprintf("%v is required and must be at least %v characters long.", strings.ToLower(key), min)
		return &res
	}

	if max != nil && len(value) > max[0] {
		res.Data = fmt.Sprintf("%v is required and must be at least %v characters long.", strings.ToLower(key), min)
		return &res
	}

	return nil
}

func EmailValidation(value string) *responseutils.ErrorResponse {
	regex := regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
	res := responseutils.ErrorResponse{
		HttpCode: responseutils.HC_422.INVALID_REQUEST_DATA.HttpCode,
		Suffix:   responseutils.HC_422.INVALID_REQUEST_DATA.Suffix,
		Message:  responseutils.HC_422.INVALID_REQUEST_DATA.Message,
	}

	if len(value) == 0 {
		res.Data = "email is required"
		return &res
	}

	if len(value) > 50 {
		res.Data = "email cannot be longer than 50 characters."
		return &res
	}

	if !regex.MatchString(value) {
		res.Data = "invalid email"
		return &res
	}

	return nil
}

func UuidValidation(value uuid.UUID, idName string) *responseutils.ErrorResponse {
	res := responseutils.ErrorResponse{
		HttpCode: responseutils.HC_422.INVALID_REQUEST_DATA.HttpCode,
		Suffix:   responseutils.HC_422.INVALID_REQUEST_DATA.Suffix,
		Message:  responseutils.HC_422.INVALID_REQUEST_DATA.Message,
	}

	if value == uuid.Nil || len(value.String()) < 36 {
		res.Data = fmt.Sprintf("invalid %v.", strings.ToLower(idName))
		return &res
	}

	return nil
}
