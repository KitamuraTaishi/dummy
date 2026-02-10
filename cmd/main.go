package main

import (
	"fmt"
	"log"

	"frank/internal/server"
)

func main() {
	fmt.Println("Starting Dummy API Server...")

	s := server.New()
	addr := ":8080"

	fmt.Printf("Server listening on http://localhost%s\n", addr)
	fmt.Println("Endpoints:")
	fmt.Println("  GET / - Root endpoint")
	fmt.Println("  GET /api/users - Get users list")
	fmt.Println("  GET /api/status - Get server status")
	fmt.Println("  GET /api/slow - Slow response (2s)")

	if err := s.Start(addr); err != nil {
		log.Fatal(err)
	}
}
