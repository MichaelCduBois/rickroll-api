package main

import (
	"github.com/michaelcdubois/rickroll-api/internal/adapters/http"
)

func main() {
	http.NewServer().Start(":6565")
}
