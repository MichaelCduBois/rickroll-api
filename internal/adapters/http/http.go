package http

import (
	"github.com/michaelcdubois/rickroll-api/internal/adapters/http/echo"
	"github.com/michaelcdubois/rickroll-api/internal/ports/http"
)

func NewServer() http.HttpServer {
	return &echo.EchoServer{}
}
