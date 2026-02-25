package echo

import (
	// "net/http"

	"github.com/michaelcdubois/rickroll-api/internal/content"

	"github.com/labstack/echo/v5"
)

type routeHandler struct{}

func newRouteHander() *routeHandler {
	return &routeHandler{}
}

func (h *routeHandler) initializeRoutes(e *echo.Echo) {
	e.Any("*", h.getRickroll)
}

func (h *routeHandler) getRickroll(ctx *echo.Context) error {
	return ctx.FileFS("rickroll.webp", content.WebContent)
}
