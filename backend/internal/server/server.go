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
	s.router.POST("/refactor", s.handleRefactor)
	s.router.POST("/document", s.handleDocument)
	s.router.POST("/chat/sessions", s.handleChatStart)
	s.router.POST("/chat/sessions/:sessionId", s.handleChatMessage)
}

func (s *Server) handleHealth(c *gin.Context) {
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
	c.JSON(http.StatusOK, gin.H{
		"available_models": config.GetAvailableModels(),
		"default_model":    s.Config.GetSimpleModelName(),
		"model_details":    config.ModelMapping,
	})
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

func (s *Server) handleRefactor(c *gin.Context) {
	var req struct {
		Code     string `json:"code"`
		Language string `json:"language"`
		Model    string `json:"model,omitempty"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		s.sendJSON(c, http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	suggestion, modelUsed, err := s.aiClient.GetRefactoringSuggestions(req.Code, req.Language, req.Model)
	if err != nil {
		s.sendJSON(c, http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	s.sendJSON(c, http.StatusOK, gin.H{
		"refactoring_suggestions": suggestion,
		"model_used":              modelUsed,
	})
}

func (s *Server) handleDocument(c *gin.Context) {
	var req struct {
		Code     string `json:"code"`
		Language string `json:"language"`
		Model    string `json:"model,omitempty"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		s.sendJSON(c, http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	documentation, modelUsed, err := s.aiClient.GenerateDocumentation(req.Code, req.Language, req.Model)
	if err != nil {
		s.sendJSON(c, http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	s.sendJSON(c, http.StatusOK, gin.H{
		"documentation": documentation,
		"model_used":    modelUsed,
	})
}

func (s *Server) handleChatStart(c *gin.Context) {
	var req struct {
		Context map[string]string `json:"context,omitempty"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		s.sendJSON(c, http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	sessionID := s.aiClient.GetChatManager().StartSession(req.Context)
	
	s.sendJSON(c, http.StatusOK, gin.H{
		"session_id": sessionID,
		"expires_in": "24h",
	})
}

func (s *Server) handleChatMessage(c *gin.Context) {
	sessionID := c.Param("sessionId")
	
	var req struct {
		Message string `json:"message"`
		Model   string `json:"model,omitempty"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		s.sendJSON(c, http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response, err := s.aiClient.GetChatManager().GetChatResponse(sessionID, req.Message, req.Model)
	if err != nil {
		s.sendJSON(c, http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	s.sendJSON(c, http.StatusOK, gin.H{
		"response":   response,
		"session_id": sessionID,
	})
}

// Helper function to choose between JSON and IndentedJSON
func (s *Server) sendJSON(c *gin.Context, status int, obj interface{}) {
	// Check for pretty parameter in query string
	if c.Query("pretty") == "true" {
		c.IndentedJSON(status, obj)
	} else {
		c.JSON(status, obj)
	}
}

func (s *Server) Run(address string) error {
	return s.router.Run(address)
}