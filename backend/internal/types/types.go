package types

// AnalysisRequest is what the VSCode extension sends to the backend
type AnalysisRequest struct {
    Code     string `json:"code"`
    Language string `json:"language"` // e.g., "go", "javascript", "python"
    FilePath string `json:"file_path"` // Helps determine context
	Model    string `json:"model,omitempty"` // Add optional model field
}

// Vulnerability represents a single security issue found
type Vulnerability struct {
    Line        int    `json:"line"`
    Column      int    `json:"column"`
    RuleID      string `json:"rule_id"`      // e.g., "MASS_ASSIGNMENT"
    Title       string `json:"title"`        // e.g., "Potential Mass Assignment"
    Description string `json:"description"`  // Short technical description
    Severity    string `json:"severity"`     // "high", "medium", "low"
}

// AIExplanationRequest is the payload we send to OpenRouter
type AIExplanationRequest struct {
    Vulnerability Vulnerability `json:"vulnerability"`
    Code          string        `json:"code"`
    Language      string        `json:"language"`
}

// AnalysisResponse is what the backend sends back to the VSCode extension
type AnalysisResponse struct {
    Vulnerabilities []Vulnerability `json:"vulnerabilities,omitempty"`
    Explanation     string          `json:"explanation,omitempty"` // AI-generated fix/explanation
    Error           string          `json:"error,omitempty"`
    ModelUsed       string          `json:"model_used,omitempty"` // Add which model was used
}

// Add new type for health response
type HealthResponse struct {
	Status          string   `json:"status"`
	Model           string   `json:"model"`
	AIConnection    string   `json:"ai_connection,omitempty"`
	AvailableModels []string `json:"available_models,omitempty"`
}
