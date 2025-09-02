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
	Config   *config.Config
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
		Config:   cfg,
	}

	s.setupRoutes()
	return s, nil
}

func (s *Server) setupRoutes() {
	s.router.GET("/health", s.handleHealth)
	s.router.POST("/analyze", s.handleAnalysis)
	s.router.GET("/models", s.handleGetModels)
}

// Helper function to choose between JSON and IndentedJSON
func (s *Server) sendJSON(c *gin.Context, status int, obj interface{}) {
	// Check for pretty parameter in query string or Accept header
	if c.Query("pretty") == "true" {
		c.IndentedJSON(status, obj)
	} else {
		c.JSON(status, obj)
	}
}

func (s *Server) handleHealth(c *gin.Context) {
	// Test AI connection
	aiStatus := "connected"
	if err := s.aiClient.HealthCheck(); err != nil {
		aiStatus = "disconnected: " + err.Error()
	}

	response := types.HealthResponse{
		Status:          "ok",
		Model:           s.Config.GetSimpleModelName(),
		AIConnection:    aiStatus,
		AvailableModels: config.GetAvailableModels(),
	}
	s.sendJSON(c, http.StatusOK, response)
}

func (s *Server) handleGetModels(c *gin.Context) {
	response := gin.H{
		"available_models": config.GetAvailableModels(),
		"default_model":    s.Config.GetSimpleModelName(),
		"model_details":    config.ModelMapping,
	}
	s.sendJSON(c, http.StatusOK, response)
}

func (s *Server) handleAnalysis(c *gin.Context) {
	var req types.AnalysisRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		s.sendJSON(c, http.StatusBadRequest, types.AnalysisResponse{
			Error: "Invalid request payload: " + err.Error(),
		})
		return
	}

	vulnerabilities := s.scanner.Scan(req.Code, req.Language)
	
	var explanations map[string]string
	var modelUsed string
	var aiError error

	if len(vulnerabilities) > 0 {
		explanations, modelUsed, aiError = s.aiClient.GetMultipleExplanations(
			vulnerabilities, 
			req.Code, 
			req.Language,
			req.Model,
		)
		if aiError != nil {
			log.Printf("AI service error for some vulnerabilities: %v", aiError)
		}
	}

	if modelUsed == "" {
		modelUsed = s.Config.PreferredModel
	}

	simpleModelName := s.Config.GetSimpleModelName()
	for simpleName, fullName := range config.ModelMapping {
		if fullName == modelUsed {
			simpleModelName = simpleName
			break
		}
	}

	response := types.AnalysisResponse{
		Vulnerabilities: vulnerabilities,
		Explanations:    explanations,
		ModelUsed:       simpleModelName,
	}

	s.sendJSON(c, http.StatusOK, response)
}

func (s *Server) Run(address string) error {
	return s.router.Run(address)
}