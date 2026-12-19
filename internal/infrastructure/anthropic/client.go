// Package anthropic обращается к API агента по протоколу Anthropic messages.
package anthropic

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/arootcom/zerolegacy-kllr/internal/domain"
)

// apiVersion — значение заголовка anthropic-version.
const apiVersion = "2023-06-01"

// maxBodyBytes — предел чтения ответа, чтобы чужой сервер не заполнил память.
const maxBodyBytes = 1 << 20

// maxDetailRunes — сколько символов сообщения об ошибке сервера показывать пользователю.
const maxDetailRunes = 200

// Client — клиент API по протоколу Anthropic messages. Реализует usecase.AgentClient.
type Client struct {
	httpClient *http.Client
}

// New создает клиента поверх переданного HTTP-клиента.
func New(httpClient *http.Client) *Client {
	return &Client{httpClient: httpClient}
}

// Параметр thinking не передается: модели GLM-5.4, GLM-5.3 и GLM-5.3-Flash думают
// всегда, а GLM-5.4 принимает только thinking.type=enabled и может отклонить запрос
// с другим значением. Режим мышления остается на усмотрение модели.
type messagesRequest struct {
	Model     string    `json:"model"`
	MaxTokens int       `json:"max_tokens"`
	System    string    `json:"system,omitempty"`
	Messages  []message `json:"messages"`
}

type message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type messagesResponse struct {
	Content []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	} `json:"content"`
	StopReason string `json:"stop_reason"`
}

type errorResponse struct {
	Error struct {
		Message string `json:"message"`
	} `json:"error"`
}

// Send отправляет модели диалог из запроса и возвращает текст ответа.
// Блоки «мышления» пропускаются: пользователю показывается только готовый ответ.
func (c *Client) Send(ctx context.Context, request domain.AgentRequest) (response domain.AgentResponse, err error) {
	if len(request.Messages) == 0 {
		return domain.AgentResponse{}, fmt.Errorf("anthropic: request has no messages: %w", domain.ErrEmptyMessage)
	}

	messages := make([]message, 0, len(request.Messages))
	for _, m := range request.Messages {
		messages = append(messages, message{Role: string(m.Role), Content: m.Content})
	}
	body, err := json.Marshal(messagesRequest{
		Model:     request.Model,
		MaxTokens: request.MaxTokens,
		System:    request.System,
		Messages:  messages,
	})
	if err != nil {
		return domain.AgentResponse{}, fmt.Errorf("anthropic: encode request: %w", err)
	}

	httpRequest, err := http.NewRequestWithContext(ctx, http.MethodPost, messagesURL(request.BaseURL), bytes.NewReader(body))
	if err != nil {
		return domain.AgentResponse{}, fmt.Errorf("anthropic: build request: %w", err)
	}
	httpRequest.Header.Set("content-type", "application/json")
	httpRequest.Header.Set("x-api-key", request.APIKey)
	httpRequest.Header.Set("anthropic-version", apiVersion)

	httpResponse, err := c.httpClient.Do(httpRequest)
	if err != nil {
		return domain.AgentResponse{}, sendError(ctx, err)
	}
	defer func() {
		if closeErr := httpResponse.Body.Close(); closeErr != nil && err == nil {
			err = fmt.Errorf("anthropic: close response: %w", closeErr)
		}
	}()

	payload, err := io.ReadAll(io.LimitReader(httpResponse.Body, maxBodyBytes))
	if err != nil {
		return domain.AgentResponse{}, fmt.Errorf("anthropic: read response: %w", err)
	}
	if httpResponse.StatusCode != http.StatusOK {
		return domain.AgentResponse{}, statusError(httpResponse.StatusCode, payload)
	}

	var reply messagesResponse
	if err := json.Unmarshal(payload, &reply); err != nil {
		return domain.AgentResponse{}, fmt.Errorf("anthropic: decode response: %w", err)
	}
	return domain.AgentResponse{
		Text:      replyText(reply),
		Truncated: reply.StopReason == "max_tokens",
	}, nil
}

// messagesURL строит адрес запроса: базовый адрес без завершающего слеша и путь /v1/messages.
func messagesURL(baseURL string) string {
	return strings.TrimRight(baseURL, "/") + "/v1/messages"
}

// sendError превращает ошибку передачи в ошибку домена: отмена и время ожидания
// остаются ошибками контекста, остальное — «агент недоступен» с пояснением.
func sendError(ctx context.Context, err error) error {
	if ctxErr := ctx.Err(); ctxErr != nil {
		return fmt.Errorf("anthropic: %w", ctxErr)
	}
	return &domain.DetailError{
		Err:    fmt.Errorf("%w: %v", domain.ErrAgentUnavailable, err),
		Detail: limitDetail(transportDetail(err)),
	}
}

// transportDetail оставляет от ошибки сети суть: адрес запроса уже виден в поле,
// поэтому префикс вида `Post "https://…":` отбрасывается.
func transportDetail(err error) string {
	var urlErr *url.Error
	if errors.As(err, &urlErr) {
		return urlErr.Err.Error()
	}
	return err.Error()
}

// statusError переводит код ответа сервера в ошибку домена и сохраняет сообщение сервера.
func statusError(status int, payload []byte) error {
	detail := errorMessage(payload)
	if detail == "" {
		detail = http.StatusText(status)
	}

	switch {
	case status == http.StatusUnauthorized || status == http.StatusForbidden:
		return &domain.DetailError{Err: fmt.Errorf("%w: http %d", domain.ErrUnauthorized, status), Detail: detail}
	case status == http.StatusNotFound:
		return &domain.DetailError{Err: fmt.Errorf("%w: http %d", domain.ErrEndpointNotFound, status), Detail: detail}
	default:
		return &domain.DetailError{Err: fmt.Errorf("%w: http %d", domain.ErrAgentUnavailable, status), Detail: detail}
	}
}

// errorMessage извлекает сообщение об ошибке из тела ответа сервера.
func errorMessage(payload []byte) string {
	var reply errorResponse
	if err := json.Unmarshal(payload, &reply); err != nil {
		return ""
	}
	message := strings.TrimSpace(reply.Error.Message)
	return limitDetail(message)
}

// limitDetail обрезает пояснение, чтобы оно занимало не больше одной строки в окне.
func limitDetail(detail string) string {
	if runes := []rune(detail); len(runes) > maxDetailRunes {
		return string(runes[:maxDetailRunes])
	}
	return detail
}

// replyText собирает текст ответа из текстовых блоков.
func replyText(reply messagesResponse) string {
	var text strings.Builder
	for _, block := range reply.Content {
		if block.Type == "text" {
			text.WriteString(block.Text)
		}
	}
	return text.String()
}
