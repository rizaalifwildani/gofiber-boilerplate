package healthcheckhandler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/rizaalifwildani/gofiber-boilerplate/usecases"
	responseutils "github.com/rizaalifwildani/gofiber-boilerplate/utils/response"
)

// Handler handles product-related HTTP requests.
type healthCheckHandler struct {
	UC usecases.IHealthCheckUsecase
}

// NewHandler creates a new instance of Handler
func NewHealthCheckHandler(uc usecases.IHealthCheckUsecase) *healthCheckHandler {
	return &healthCheckHandler{
		UC: uc,
	}
}

// HealthCheck godoc
// @Summary      Show Health Check
// @Description  get health check
// @Tags         healthcheck
// @Accept       json
// @Produce      json
// @Success      200
// @Router       /healthcheck [get]
func (h *healthCheckHandler) HealthCheck(ctx *fiber.Ctx) error {
	return ctx.Status(
		responseutils.HC_200.SUCCESSFUL.HttpCode,
	).JSON(responseutils.NewResponseSuccess())
}

func (h *healthCheckHandler) HealthCheckInspect(ctx *fiber.Ctx) error {
	// === PROCESS === //
	res := h.UC.HealthCheckInspect(ctx.UserContext(), &ctx.Request().Header)

	return ctx.Status(
		responseutils.HC_200.SUCCESSFUL.HttpCode,
	).JSON(responseutils.NewResponseSuccess(res))
}
