package responseutils

import (
	"fmt"
	"os"

	"github.com/rizaalifwildani/gofiber-boilerplate/constants"
)

type Response struct {
	Meta ResponseMeta `json:"meta"`
	Data any          `json:"data"`
}

type ResponseMeta struct {
	ResponseCode    string              `json:"responseCode"`
	ResponseMessage string              `json:"responseMessage"`
	Pagination      *PaginationResponse `json:"pagination,omitempty" extensions:"x-nullable"`
}

type PaginationResponse struct {
	CurrentPage int `json:"currentPage"`
	PerPage     int `json:"perPage"`
	TotalPages  int `json:"totalPages"`
	TotalItems  int `json:"totalItems"`
}

type ErrorResponse struct {
	HttpCode int    `json:"httpCode"`
	Suffix   string `json:"suffix"`
	Message  string `json:"message"`
	Data     any    `json:"data,omitempty"`
}

type HealthCheckResponse struct {
	Database  string `json:"database,omitempty"`
	Kafka     string `json:"kafka,omitempty"`
	ZEUserSVC string `json:"ze-user-svc,omitempty"`
}

func getProjectCode() string {
	return os.Getenv(constants.ENV_APP_PROJECT_CODE)
}

func getServiceCode() string {
	return os.Getenv(constants.ENV_APP_SERVICE_CODE)
}

func GetResponseCode(httpCode int, suffix string) string {
	return fmt.Sprintf("%v%v%v%v", httpCode, getProjectCode(), getServiceCode(), suffix)
}

func NewResponseSuccess(data ...any) Response {
	var dt any
	if data != nil {
		dt = data[0]
	}
	return Response{
		Meta: ResponseMeta{
			ResponseCode:    GetResponseCode(HC_200.SUCCESSFUL.HttpCode, HC_200.SUCCESSFUL.Suffix),
			ResponseMessage: HC_200.SUCCESSFUL.Message,
		},
		Data: dt,
	}
}

func NewResponseGeneralError(err error) Response {
	return Response{
		Meta: ResponseMeta{
			ResponseCode:    GetResponseCode(HC_500.GENERAL_ERROR.HttpCode, HC_500.GENERAL_ERROR.Suffix),
			ResponseMessage: HC_500.GENERAL_ERROR.Message,
		},
		Data: map[string]any{
			"errors": err.Error(),
		},
	}
}

func NewResponseError(err *ErrorResponse) Response {
	if err == nil {
		return NewResponseGeneralError(fmt.Errorf("error when parsing response parameter"))
	}
	return Response{
		Meta: ResponseMeta{
			ResponseCode:    GetResponseCode(err.HttpCode, err.Suffix),
			ResponseMessage: err.Message,
		},
		Data: map[string]any{
			"errors": err.Data,
		},
	}
}

func NewErrorGeneral(err error) ErrorResponse {
	return ErrorResponse{
		HttpCode: HC_500.GENERAL_ERROR.HttpCode,
		Suffix:   HC_500.GENERAL_ERROR.Suffix,
		Message:  HC_500.GENERAL_ERROR.Message,
		Data: map[string]any{
			"errors": err.Error(),
		},
	}
}
