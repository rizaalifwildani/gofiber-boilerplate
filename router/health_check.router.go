package router

import (
	"github.com/gofiber/fiber/v2"
	healthcheckhandler "github.com/rizaalifwildani/gofiber-boilerplate/interfaces/http/health-check"
	"github.com/rizaalifwildani/gofiber-boilerplate/usecases"
)

type healthCheckRoute struct {
	Router fiber.Router
	UC     usecases.IHealthCheckUsecase
}

// NewHandler creates a new instance of Handler.
func NewHealthCheckRouter(
	router fiber.Router,
	uc usecases.IHealthCheckUsecase,
) *healthCheckRoute {
	route := &healthCheckRoute{
		Router: router,
		UC:     uc,
	}
	route.healthCheckRouter()
	return route
}

func (r *healthCheckRoute) healthCheckRouter() {
	handler := healthcheckhandler.NewHealthCheckHandler(r.UC)
	http := r.Router.Group("/healthcheck")
	http.Get("/", handler.HealthCheck)
	http.Get("/inspect", handler.HealthCheckInspect)
}
