package server

import (
	"log"
	"net/http"

	"github.com/JawherKl/backend/internal/ai"
	"github.com/JawherKl/backend/internal/config"
	"github.com/JawherKl/backend/internal/scanner"
	"github.com/JawherKl/backend/internal/types"
	"github.com/gin-gonic/gin"
)

type Server struct {
	router   *gin.Engine
	scanner  *scanner.Scanner
	aiClient *ai.Client
	Config   *config.Config // Changed to exported (uppercase)
}

func NewServer() (*Server, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, err
	}

	r := gin.Default()
	aiClient := ai.NewClient(cfg)
	scanner := scanner.NewScanner()

	s := &Server{
		router:   r,
		scanner:  scanner,
		aiClient: aiClient,
		Config:   cfg, // Match the uppercase field name
	}

	s.setupRoutes()
	return s, nil
}

// setupRoutes defines all HTTP routes
func (s *Server) setupRoutes() {
	s.router.GET("/health", s.handleHealth)
	s.router.POST("/analyze", s.handleAnalysis)
}

func (s *Server) handleHealth(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "ok",
		"model":  s.Config.GetModelDisplayName(), // Use the exported Config field
	})
}

func (s *Server) handleAnalysis(c *gin.Context) {
	var req types.AnalysisRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, types.AnalysisResponse{
			Error: "Invalid request payload: " + err.Error(),
		})
		return
	}

	vulnerabilities := s.scanner.Scan(req.Code, req.Language)
	
	var explanation string
	var aiError error

	if len(vulnerabilities) > 0 {
		explanation, aiError = s.aiClient.GetExplanation(
			vulnerabilities[0], 
			req.Code, 
			req.Language,
		)
		if aiError != nil {
			log.Printf("AI service error: %v", aiError)
			explanation = "Could not generate AI explanation: " + aiError.Error()
		}
	}

	c.JSON(http.StatusOK, types.AnalysisResponse{
		Vulnerabilities: vulnerabilities,
		Explanation:     explanation,
	})
}

func (s *Server) Run(address string) error {
	return s.router.Run(address)
}