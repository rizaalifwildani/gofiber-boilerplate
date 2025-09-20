package partnerhandler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/rizaalifwildani/gofiber-boilerplate/constants"
	"github.com/rizaalifwildani/gofiber-boilerplate/dto/request"
	"github.com/rizaalifwildani/gofiber-boilerplate/usecases"
	"github.com/rizaalifwildani/gofiber-boilerplate/utils"
	responseutils "github.com/rizaalifwildani/gofiber-boilerplate/utils/response"
)

// Handler handles product-related HTTP requests.
type partnerHandlerV1 struct {
	UC usecases.IPartnerUsecase
}

// NewHandler creates a new instance of Handler.
func NewPartnerHandlerV1_0(
	uc usecases.IPartnerUsecase,
) *partnerHandlerV1 {
	return &partnerHandlerV1{
		UC: uc,
	}
}

// CreatePartner godoc
// @Summary      Add New Partner
// @Description  Create a new partner
// @Tags         Partner v1.0
// @Accept       json
// @Produce      json
// @Param        X-Trace-ID header string false "Trace ID"
// @Param        request body request.CreatePartnerRequest true "Partner Request"
// @Success      200 {object} object{meta=object{responseCode=string,responseMessage=string},data=object{id=string}} "Success"
// @Success      401 {object} object{meta=object{responseCode=string,responseMessage=string},data=object{errors=string}} "Failed"
// @Failure      422
// @Failure      409
// @Failure      500
// @Security     ApiKeyAuth
// @Router       /v1.0/partners [post]
func (h *partnerHandlerV1) CreatePartner(ctx *fiber.Ctx) error {
	traceID := ctx.Get(constants.HEADER_TRACE_ID)
	// === BODY PARSER === //
	req := request.CreatePartnerRequest{}
	if err := ctx.BodyParser(&req); err != nil {
		utils.ErrorLog(
			ctx.UserContext(),
			constants.ERR_MSG_INVALID_BODY_REQUEST,
			err,
			traceID,
		)
		return ctx.Status(
			responseutils.HC_422.INVALID_REQUEST_DATA.HttpCode,
		).JSON(responseutils.NewResponseError(&responseutils.ErrorResponse{
			HttpCode: responseutils.HC_422.INVALID_REQUEST_DATA.HttpCode,
			Suffix:   responseutils.HC_422.INVALID_REQUEST_DATA.Suffix,
			Message:  responseutils.HC_422.INVALID_REQUEST_DATA.Message,
			Data:     err.Error(),
		}))
	}

	// === PROCESS === //
	res, errResponse := h.UC.Create(ctx.UserContext(), &req, ctx.Get(constants.HEADER_TRACE_ID))
	if errResponse != nil {
		return ctx.Status(errResponse.HttpCode).JSON(responseutils.NewResponseError(errResponse))
	}

	return ctx.Status(responseutils.HC_200.SUCCESSFUL.HttpCode).JSON(responseutils.NewResponseSuccess(res))
}

// UpdatePartner godoc
// @Summary      Edit Partner
// @Description  Update a partner
// @Tags         Partner v1.0
// @Accept       json
// @Produce      json
// @Param        id path string true "Partner ID"
// @Param        X-Trace-ID header string false "Trace ID"
// @Param        request body request.UpdatePartnerRequest true "Partner Request"
// @Success      200 {object} object{meta=object{responseCode=string,responseMessage=string},data=object{id=string}} "Success"
// @Success      401 {object} object{meta=object{responseCode=string,responseMessage=string},data=object{errors=string}} "Failed"
// @Failure      422
// @Failure      409
// @Failure      500
// @Security     ApiKeyAuth
// @Router       /v1.0/partners/{id} [patch]
func (h *partnerHandlerV1) UpdatePartner(ctx *fiber.Ctx) error {
	traceID := ctx.Get(constants.HEADER_TRACE_ID)

	// === BODY PARSER === //
	req := request.UpdatePartnerRequest{}
	if err := ctx.BodyParser(&req); err != nil {
		utils.ErrorLog(
			ctx.UserContext(),
			constants.ERR_MSG_INVALID_BODY_REQUEST,
			err,
			traceID,
		)
		return ctx.Status(
			responseutils.HC_422.INVALID_REQUEST_DATA.HttpCode,
		).JSON(responseutils.NewResponseError(&responseutils.ErrorResponse{
			HttpCode: responseutils.HC_422.INVALID_REQUEST_DATA.HttpCode,
			Suffix:   responseutils.HC_422.INVALID_REQUEST_DATA.Suffix,
			Message:  responseutils.HC_422.INVALID_REQUEST_DATA.Message,
			Data:     err.Error(),
		}))
	}

	// === PROCESS === //
	errResponse := h.UC.Update(ctx.UserContext(), ctx.Params("id"), &req, ctx.Get(constants.HEADER_TRACE_ID))
	if errResponse != nil {
		return ctx.Status(errResponse.HttpCode).JSON(responseutils.NewResponseError(errResponse))
	}

	return ctx.Status(responseutils.HC_200.SUCCESSFUL.HttpCode).JSON(responseutils.NewResponseSuccess())
}
