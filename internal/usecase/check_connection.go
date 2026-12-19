package usecase

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/arootcom/zerolegacy-kllr/internal/domain"
)

// AgentClient — шлюз к API агента (порт).
type AgentClient interface {
	// Send передает запрос модели и возвращает ответ агента.
	Send(ctx context.Context, request domain.AgentRequest) (domain.AgentResponse, error)
}

// connectionTimeout — сколько ждать ответа агента при проверке соединения.
const connectionTimeout = 20 * time.Second

// connectionPrompt — короткое сообщение, которое отправляется при проверке соединения.
const connectionPrompt = "Reply with the single word: pong"

// CheckConnectionUseCase проверяет связь с API агента по настройкам (UC-0003).
type CheckConnectionUseCase struct {
	client AgentClient
}

// NewCheckConnectionUseCase создает сценарий проверки соединения.
func NewCheckConnectionUseCase(client AgentClient) *CheckConnectionUseCase {
	return &CheckConnectionUseCase{client: client}
}

// Do отправляет короткий запрос первой включенной модели по заданным адресу и ключу
// и возвращает модель и время ответа.
func (uc *CheckConnectionUseCase) Do(ctx context.Context, settings domain.APISettings) (domain.ConnectionReport, error) {
	if err := ctx.Err(); err != nil {
		return domain.ConnectionReport{}, fmt.Errorf("check connection: %w", err)
	}

	normalized, model, err := connectionTarget(settings, "")
	if err != nil {
		return domain.ConnectionReport{}, fmt.Errorf("check connection: %w", err)
	}

	ctx, cancel := context.WithTimeout(ctx, connectionTimeout)
	defer cancel()

	start := time.Now()
	_, err = uc.client.Send(ctx, domain.AgentRequest{
		BaseURL:   normalized.BaseURL,
		APIKey:    normalized.APIKey,
		Model:     model,
		Messages:  []domain.Message{{Role: domain.RoleUser, Content: connectionPrompt}},
		MaxTokens: 16,
	})
	if err != nil {
		return domain.ConnectionReport{}, requestError("check connection", err)
	}
	return domain.ConnectionReport{Model: model, Latency: time.Since(start)}, nil
}

// connectionTarget проверяет настройки и выбирает модель для запроса: заданную в model,
// а если она не задана — первую включенную из списка.
func connectionTarget(settings domain.APISettings, model string) (domain.APISettings, string, error) {
	normalized := settings.Normalized()
	if err := normalized.Validate(); err != nil {
		return normalized, "", err
	}
	if normalized.APIKey == "" {
		return normalized, "", domain.ErrEmptyAPIKey
	}

	if model = strings.TrimSpace(model); model != "" {
		for _, m := range normalized.Models {
			if m.ID == model && m.Enabled {
				return normalized, model, nil
			}
		}
		return normalized, "", domain.ErrModelDisabled
	}

	first, ok := normalized.FirstEnabledModel()
	if !ok {
		return normalized, "", domain.ErrNoEnabledModels
	}
	return normalized, first.ID, nil
}

// requestError оформляет ошибку запроса к агенту: истекшее время ожидания становится
// отдельной ошибкой домена, остальные сохраняются под действием action.
func requestError(action string, err error) error {
	if errors.Is(err, context.DeadlineExceeded) {
		return fmt.Errorf("%s: %w", action, domain.ErrConnectionTimeout)
	}
	return fmt.Errorf("%s: %w", action, err)
}
