package middleware

import (
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/rizaalifwildani/gofiber-boilerplate/constants"
	responseutils "github.com/rizaalifwildani/gofiber-boilerplate/utils/response"
)

func ApiKeyMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		apiKey := c.Get(constants.HEADER_API_KEY)
		if apiKey != os.Getenv(constants.ENV_APP_API_KEY) {
			return c.Status(
				responseutils.HC_401.UNAUTHORIZED.HttpCode,
			).JSON(responseutils.NewResponseError(&responseutils.ErrorResponse{
				HttpCode: responseutils.HC_401.UNAUTHORIZED.HttpCode,
				Suffix:   responseutils.HC_401.UNAUTHORIZED.Suffix,
				Message:  responseutils.HC_401.UNAUTHORIZED.Message,
				Data:     constants.ERR_MSG_UNAUTHORIZED,
			}))
		}

		return c.Next() // Proceed to the next middleware or route handler
	}
}
