package ai

import (
	"fmt"

	"github.com/JawherKl/backend/internal/api/openrouter"
	"github.com/JawherKl/backend/internal/config"
)

func (c *Client) GetRefactoringSuggestions(code, language, modelOverride string) (string, string, error) {
	prompt := fmt.Sprintf(`You are an expert code refactoring assistant. 

Please analyze this %s code and provide specific refactoring suggestions:

%s

Provide:
1. Code smells and issues identified
2. Specific refactoring techniques to apply
3. Improved code examples
4. Performance optimization suggestions
5. Best practices for this language

Format your response with clear sections and code examples.`, language, code)

	modelToUse := c.getModelToUse(modelOverride)
	return c.getAIResponse(prompt, modelToUse)
}

func (c *Client) GenerateDocumentation(code, language, modelOverride string) (string, string, error) {
	prompt := fmt.Sprintf(`You are an expert technical writer. 

Please generate comprehensive documentation for this %s code:

%s

Include:
1. Function/module documentation
2. Parameter descriptions with types
3. Return value explanations
4. Usage examples with edge cases
5. Error handling documentation
6. Performance characteristics

Format in professional documentation style.`, language, code)

	modelToUse := c.getModelToUse(modelOverride)
	return c.getAIResponse(prompt, modelToUse)
}

func (c *Client) CodeOptimization(code, language, modelOverride string) (string, string, error) {
	prompt := fmt.Sprintf(`You are a performance optimization expert.

Analyze this %s code for performance improvements:

%s

Provide:
1. Performance bottlenecks identified
2. Memory usage optimizations
3. Time complexity improvements
4. Alternative algorithms or data structures
5. Language-specific optimizations

Include before/after code examples.`, language, code)

	modelToUse := c.getModelToUse(modelOverride)
	return c.getAIResponse(prompt, modelToUse)
}

func (c *Client) getAIResponse(prompt, model string) (string, string, error) {
	messages := []openrouter.Message{
		{
			Role:    "system",
			Content: "You are a helpful programming assistant providing detailed, actionable advice.",
		},
		{
			Role:    "user",
			Content: prompt,
		},
	}

	request := c.apiClient.CreateChatRequest(model, messages)
	response, err := c.apiClient.ChatCompletion(request)
	if err != nil {
		return "", model, err
	}

	return response.Choices[0].Message.Content, model, nil
}

func (c *Client) getModelToUse(modelOverride string) string {
	if modelOverride != "" {
		if fullModel, exists := config.ModelMapping[modelOverride]; exists {
			return fullModel
		}
		return modelOverride
	}
	return c.config.PreferredModel
}