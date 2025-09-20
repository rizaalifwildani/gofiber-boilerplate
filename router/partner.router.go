package router

import (
	"github.com/gofiber/fiber/v2"
	"github.com/rizaalifwildani/gofiber-boilerplate/infrastructure/middleware"
	partnerhandler "github.com/rizaalifwildani/gofiber-boilerplate/interfaces/http/partner"
	"github.com/rizaalifwildani/gofiber-boilerplate/usecases"
)

type partnerRoute struct {
	Router fiber.Router
	UC     usecases.IPartnerUsecase
}

// NewHandler creates a new instance of Handler.
func NewPartnerRouter(
	router fiber.Router,
	uc usecases.IPartnerUsecase,
) *partnerRoute {
	route := &partnerRoute{
		Router: router,
		UC:     uc,
	}
	route.partnerRouter()
	return route
}

func (r *partnerRoute) partnerRouter() {
	handler := partnerhandler.NewPartnerHandlerV1_0(r.UC)
	http := r.Router.Group("/v1.0/partners", middleware.TraceIDMiddleware(), middleware.ApiKeyMiddleware())
	http.Post("/", handler.CreatePartner)
	http.Patch("/:id", handler.UpdatePartner)
}
