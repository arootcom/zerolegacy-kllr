package domain

import (
	"errors"
	"time"
)

// AgentRequest — запрос к модели агента по протоколу Anthropic messages.
type AgentRequest struct {
	BaseURL   string
	APIKey    string
	Model     string
	System    string    // инструкция агенту; пустая не передается
	Messages  []Message // диалог; последнее сообщение — от пользователя
	MaxTokens int       // верхняя граница длины ответа
}

// AgentResponse — ответ агента на запрос.
type AgentResponse struct {
	Text string
	// Truncated — агент остановился на пределе длины ответа и не закончил мысль.
	Truncated bool
}

// ConnectionReport — результат проверки соединения с API агента.
type ConnectionReport struct {
	Model   string
	Latency time.Duration
}

var (
	// ErrEmptyAPIKey возвращается, когда ключ не заполнен, а без него запрос невозможен.
	ErrEmptyAPIKey = errors.New("api key is empty")

	ErrNoEnabledModels   = errors.New("no enabled models")
	ErrModelDisabled     = errors.New("model is not enabled or unknown")
	ErrUnauthorized      = errors.New("api key rejected")
	ErrEndpointNotFound  = errors.New("endpoint not found")
	ErrAgentUnavailable  = errors.New("agent unavailable")
	ErrConnectionTimeout = errors.New("connection timeout")
)

// DetailError — ошибка с пояснением от сервера или сети; извлекается через errors.As.
type DetailError struct {
	Err    error
	Detail string
}

func (e *DetailError) Error() string {
	return e.Err.Error() + ": " + e.Detail
}

func (e *DetailError) Unwrap() error {
	return e.Err
}
