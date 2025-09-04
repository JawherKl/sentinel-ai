package main

import (
	"log"
	mathrand "math/rand"
	"time"

	"github.com/JawherKl/backend/internal/server"
)

func main() {
	mathrand.New(mathrand.NewSource(time.Now().UnixNano()))

	s, err := server.NewServer()
	if err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
	
	log.Printf("Starting Sentinel AI backend on :8080")
	log.Printf("Using AI model: %s", s.Config.GetModelDisplayName())
	
	if err := s.Run(":8080"); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}