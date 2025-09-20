package middleware

import (
	"encoding/json"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/rizaalifwildani/gofiber-boilerplate/constants"
	"github.com/rizaalifwildani/gofiber-boilerplate/utils"
)

func RequestLogMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()
		var bodyMap map[string]any
		var err error

		// Handle JSON body
		if c.Is("json") {
			err = json.Unmarshal(c.Body(), &bodyMap)
		}

		headers := c.GetReqHeaders()

		utils.LogHTTP(utils.HTTPLogOptions{
			Ctx:         c.UserContext(),
			TraceID:     c.Get(constants.HEADER_TRACE_ID),
			Url:         c.OriginalURL(),
			Method:      c.Method(),
			ContentType: string(c.Request().Header.ContentType()),
			BodyMap:     bodyMap,
			UserAgent:   c.Get(constants.HEADER_USER_AGENT),
			RemoteIP:    c.IP(),
			Status:      c.Response().StatusCode(),
			StartTime:   start,
			Message:     "REQUEST_IN",
			Err:         err,
			Headers:     headers,
		})

		// Proceed with the next middleware or handler
		err = c.Next()

		// Try to parse response body as JSON
		var responseBody any
		_ = json.Unmarshal(c.Response().Body(), &responseBody) // best effort

		utils.LogHTTP(utils.HTTPLogOptions{
			Ctx:         c.UserContext(),
			TraceID:     c.Get(constants.HEADER_TRACE_ID),
			Url:         c.OriginalURL(),
			Method:      c.Method(),
			ContentType: string(c.Request().Header.ContentType()),
			BodyMap:     bodyMap,
			UserAgent:   c.Get(constants.HEADER_USER_AGENT),
			RemoteIP:    c.IP(),
			Status:      c.Response().StatusCode(),
			StartTime:   start,
			Message:     "RESPONSE_OUT",
			Err:         err,
			Response:    responseBody,
		})

		return err
	}
}
