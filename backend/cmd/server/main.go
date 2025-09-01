package main

import (
	"log"

	"github.com/JawherKl/backend/internal/server"
)

func main() {
	s, err := server.NewServer()
	if err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}

	log.Printf("Starting Sentinel AI backend on :3080")
	log.Printf("Using AI model: %s", s.Config.GetModelDisplayName()) // Now s.Config is accessible
	
	if err := s.Run(":3080"); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}