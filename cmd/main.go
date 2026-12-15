package main

import (
	"log"

	"github.com/octaviookumu/ecom/cmd/api"
)

// entry point for API

func main() {
	server := api.NewAPIServer(":8080", nil)
	if err := server.Run(); err != nil {
		log.Fatalf("woi: %v", err)
	}
}
