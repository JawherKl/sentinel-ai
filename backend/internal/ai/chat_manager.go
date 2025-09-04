package ai

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"sync"
	"time"
)

type ChatSession struct {
	ID         string
	Messages   []Message
	CreatedAt  time.Time
	LastActive time.Time
	Context    map[string]string
}

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type ChatManager struct {
	mu       sync.RWMutex
	sessions map[string]*ChatSession
	ttl      time.Duration
	aiClient *Client
}

func NewChatManager(ttl time.Duration, aiClient *Client) *ChatManager {
	cm := &ChatManager{
		sessions: make(map[string]*ChatSession),
		ttl:      ttl,
		aiClient: aiClient,
	}
	go cm.cleanupSessions()
	return cm
}

func generateSessionID() string {
	bytes := make([]byte, 16)
	n, err := rand.Read(bytes)
	if err != nil || n != len(bytes) {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(bytes)
}

func (cm *ChatManager) StartSession(initialContext map[string]string) string {
	sessionID := generateSessionID()

	cm.mu.Lock()
	cm.sessions[sessionID] = &ChatSession{
		ID:         sessionID,
		Messages:   []Message{},
		CreatedAt:  time.Now(),
		LastActive: time.Now(),
		Context:    initialContext,
	}
	cm.mu.Unlock()

	return sessionID
}

func (cm *ChatManager) GetSession(sessionID string) (*ChatSession, bool) {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	session, exists := cm.sessions[sessionID]
	if !exists || time.Since(session.LastActive) > cm.ttl {
		return nil, false
	}
	return session, true
}

func (cm *ChatManager) AddMessage(sessionID, role, content string) error {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	session, exists := cm.sessions[sessionID]
	if !exists {
		return fmt.Errorf("session not found")
	}

	session.Messages = append(session.Messages, Message{
		Role:    role,
		Content: content,
	})
	session.LastActive = time.Now()

	// Keep only last 20 messages to manage context length
	if len(session.Messages) > 20 {
		session.Messages = session.Messages[len(session.Messages)-20:]
	}

	return nil
}

func (cm *ChatManager) GetChatResponse(sessionID, userMessage, modelOverride string) (string, error) {
	session, exists := cm.GetSession(sessionID)
	if !exists {
		return "", fmt.Errorf("session expired or not found")
	}

	// Add user message to session
	if err := cm.AddMessage(sessionID, "user", userMessage); err != nil {
		return "", err
	}

	// Prepare context-enhanced prompt
	enhancedPrompt := cm.enhancePromptWithContext(userMessage, session)

	// Use the AI client's existing method to get response
	response, _, err := cm.aiClient.getAIResponse(enhancedPrompt, modelOverride)
	if err != nil {
		return "", err
	}

	// Add AI response to session
	if err := cm.AddMessage(sessionID, "assistant", response); err != nil {
		return response, err // Return response even if session save fails
	}

	return response, nil
}

func (cm *ChatManager) enhancePromptWithContext(prompt string, session *ChatSession) string {
	if session.Context == nil {
		return prompt
	}

	contextStr := ""
	for key, value := range session.Context {
		contextStr += fmt.Sprintf("%s: %s\n", key, value)
	}

	if contextStr != "" {
		return fmt.Sprintf("Context:\n%s\n\nUser Question: %s", contextStr, prompt)
	}
	return prompt
}

func (cm *ChatManager) cleanupSessions() {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		cm.mu.Lock()
		now := time.Now()
		for id, session := range cm.sessions {
			if now.Sub(session.LastActive) > cm.ttl {
				delete(cm.sessions, id)
			}
		}
		cm.mu.Unlock()
	}
}