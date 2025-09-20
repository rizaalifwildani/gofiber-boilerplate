package middleware

import (
	"github.com/gofiber/fiber/v2"
	"github.com/rizaalifwildani/gofiber-boilerplate/constants"
	responseutils "github.com/rizaalifwildani/gofiber-boilerplate/utils/response"
)

func TraceIDMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		requestTraceID := c.Get(constants.HEADER_TRACE_ID)
		if requestTraceID == "" {
			return c.Status(
				responseutils.HC_422.INVALID_HEADER.HttpCode,
			).JSON(responseutils.NewResponseError(&responseutils.ErrorResponse{
				HttpCode: responseutils.HC_422.INVALID_HEADER.HttpCode,
				Suffix:   responseutils.HC_422.INVALID_HEADER.Suffix,
				Message:  responseutils.HC_422.INVALID_HEADER.Message,
				Data:     constants.ERR_MSG_INVALID_TRACE_ID,
			}))
		}

		return c.Next() // Proceed to the next middleware or route handler
	}
}
