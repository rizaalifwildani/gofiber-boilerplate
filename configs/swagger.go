package configs

import (
	"log"
	"os"
	"os/exec"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/swagger"
	"github.com/rizaalifwildani/gofiber-boilerplate/constants"
)

// NewSwagger regenerates Swagger docs automatically.
// Only runs in development mode (APP_ENV=dev).
func NewSwagger(app *fiber.App) {
	if os.Getenv(constants.ENV_APP_MODE) != constants.ENV_MODE_DEV {
		log.Println("ℹ️ Swagger auto-gen skipped (not in dev mode)")
		return
	}

	cmd := exec.Command("swag", "init", "-o", "documentation/collections/swagger", "--parseDependency", "--parseInternal")
	cmd.Stdout = log.Writer()
	cmd.Stderr = log.Writer()

	log.Println("🚀 Initializing swagger...")

	if err := cmd.Run(); err != nil {
		log.Printf("❌ Failed to run swag init: %v", err)
	} else {
		log.Println("✅ Swagger docs generated successfully at documentation/collections/swagger")
	}

	runSwagger(app)
}

func runSwagger(app *fiber.App) {
	http := app.Group(os.Getenv(constants.ENV_APP_BASE_PATH))
	http.Get("/apitry/*", swagger.HandlerDefault) // default
}
