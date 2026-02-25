package echo

import (
	"context"

	"github.com/labstack/echo/v5"
)

type EchoServer struct{}

func (s *EchoServer) Start(port string) {
	server := echo.New()
	serverConfig := echo.StartConfig{
		Address:    port,
		HideBanner: true,
		HidePort:   true,
	}

	newRouteHander().initializeRoutes(server)

	if err := serverConfig.Start(context.Background(), server); err != nil {
		panic("http server failed to start")
	}
}
