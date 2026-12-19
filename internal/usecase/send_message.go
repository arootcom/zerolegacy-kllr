package usecase

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/arootcom/zerolegacy-kllr/internal/domain"
)

// chatTimeout — сколько ждать ответ на сообщение. Модели GLM сначала «думают»
// и только потом отвечают, поэтому запас большой.
const chatTimeout = 5 * time.Minute

// chatMaxTokens — предел длины ответа агента в токенах.
const chatMaxTokens = 4096

// chatSystemPrompt — инструкция агенту в начале каждого запроса.
const chatSystemPrompt = "Ты — ассистент в настольном приложении kllr. " +
	"Отвечай на языке сообщения пользователя и оформляй ответы в Markdown."

// SendMessageUseCase отправляет сообщение агента в рамках диалога (UC-0002).
type SendMessageUseCase struct {
	client AgentClient
}

// NewSendMessageUseCase создает сценарий отправки сообщения.
func NewSendMessageUseCase(client AgentClient) *SendMessageUseCase {
	return &SendMessageUseCase{client: client}
}

// Do передает агенту новое сообщение вместе с историей диалога и возвращает ответ.
// При успехе обмен «вопрос — ответ» добавляется в диалог; неудачный обмен в историю
// не попадает, поэтому агент его не увидит в следующих запросах.
// Пустая model означает первую включенную модель из настроек.
func (uc *SendMessageUseCase) Do(ctx context.Context, chat *domain.Chat, settings domain.APISettings, model, text string) (domain.AgentResponse, error) {
	if chat == nil {
		return domain.AgentResponse{}, fmt.Errorf("send message: %w", domain.ErrChatNotCreated)
	}
	if strings.TrimSpace(text) == "" {
		return domain.AgentResponse{}, fmt.Errorf("send message: %w", domain.ErrEmptyMessage)
	}

	normalized, model, err := connectionTarget(settings, model)
	if err != nil {
		return domain.AgentResponse{}, fmt.Errorf("send message: %w", err)
	}

	dialog := append(chat.Messages(), domain.Message{Role: domain.RoleUser, Content: strings.TrimSpace(text)})

	ctx, cancel := context.WithTimeout(ctx, chatTimeout)
	defer cancel()

	response, err := uc.client.Send(ctx, domain.AgentRequest{
		BaseURL:   normalized.BaseURL,
		APIKey:    normalized.APIKey,
		Model:     model,
		System:    chatSystemPrompt,
		Messages:  dialog,
		MaxTokens: chatMaxTokens,
	})
	if err != nil {
		return domain.AgentResponse{}, requestError("send message", err)
	}
	if strings.TrimSpace(response.Text) == "" {
		return domain.AgentResponse{}, fmt.Errorf("send message: %w", domain.ErrEmptyReply)
	}
	if err := chat.AppendTurn(text, response.Text); err != nil {
		return domain.AgentResponse{}, fmt.Errorf("send message: %w", err)
	}
	return response, nil
}
