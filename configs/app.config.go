package configs

import (
	"errors"
	"log"
	"os"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/rizaalifwildani/gofiber-boilerplate/constants"
)

func NewApp() *fiber.App {
	log.Println("🚀 Initializing app...")

	appName := os.Getenv(constants.ENV_APP_NAME)
	appPrefork, err := strconv.ParseBool(os.Getenv(constants.ENV_APP_PREFORK))
	if err != nil {
		panic(errors.New("❌ invalid ENV_APP_PREFORK data type"))
	}

	var app = fiber.New(fiber.Config{
		AppName:      appName,
		ErrorHandler: NewErrorHandler(),
		Prefork:      appPrefork,
		Immutable:    true,
	})

	log.Println("✅ App initialized successfully")

	return app
}

func NewErrorHandler() fiber.ErrorHandler {
	return func(ctx *fiber.Ctx, err error) error {
		// Status code defaults to 500
		code := fiber.StatusInternalServerError
		errMessage := ""

		// Retrieve the custom status code if it's a *fiber.Error
		var e *fiber.Error
		if errors.As(err, &e) {
			errMessage = err.Error()
			code = e.Code
			if code == fiber.StatusNotFound {
				errMessage = "Invalid API route"
			}
		}

		return ctx.Status(code).JSON(fiber.Map{
			"errors": errMessage,
		})
	}
}
