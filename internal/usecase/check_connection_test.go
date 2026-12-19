package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/arootcom/zerolegacy-kllr/internal/domain"
)

type fakeAgentClient struct {
	request  domain.AgentRequest
	response domain.AgentResponse
	err      error
	delay    time.Duration
	calls    int
}

func (c *fakeAgentClient) Send(ctx context.Context, request domain.AgentRequest) (domain.AgentResponse, error) {
	c.calls++
	c.request = request
	if c.delay > 0 {
		select {
		case <-time.After(c.delay):
		case <-ctx.Done():
			return domain.AgentResponse{}, ctx.Err()
		}
	}
	return c.response, c.err
}

func settingsWithKey() domain.APISettings {
	settings := domain.DefaultAPISettings()
	settings.APIKey = "secret"
	return settings
}

func TestCheckConnectionUseCase_Do(t *testing.T) {
	t.Run("успех: запрос уходит первой включенной модели", func(t *testing.T) {
		client := &fakeAgentClient{response: domain.AgentResponse{Text: "pong"}}
		uc := NewCheckConnectionUseCase(client)
		settings := settingsWithKey()

		report, err := uc.Do(context.Background(), settings)
		if err != nil {
			t.Fatalf("Do() error = %v, want nil", err)
		}
		if report.Model != "GLM-5.4" || report.Latency < 0 {
			t.Errorf("Do() report = %+v, want model GLM-5.4", report)
		}
		want := domain.AgentRequest{
			BaseURL:   settings.BaseURL,
			APIKey:    "secret",
			Model:     "GLM-5.4",
			Messages:  []domain.Message{{Role: domain.RoleUser, Content: connectionPrompt}},
			MaxTokens: 16,
		}
		if client.calls != 1 || !sameRequest(client.request, want) {
			t.Errorf("client got %+v (calls %d), want %+v", client.request, client.calls, want)
		}
	})

	t.Run("первая модель выключена: запрос уходит следующей", func(t *testing.T) {
		client := &fakeAgentClient{}
		uc := NewCheckConnectionUseCase(client)
		settings := settingsWithKey()
		settings.Models[0].Enabled = false

		report, err := uc.Do(context.Background(), settings)
		if err != nil {
			t.Fatalf("Do() error = %v, want nil", err)
		}
		if report.Model != "GLM-5.3" {
			t.Errorf("Do() model = %q, want GLM-5.3", report.Model)
		}
	})

	tests := []struct {
		name    string
		mutate  func(s *domain.APISettings)
		client  *fakeAgentClient
		wantErr error
	}{
		{"пустой ключ", func(s *domain.APISettings) { s.APIKey = " " }, &fakeAgentClient{}, domain.ErrEmptyAPIKey},
		{"все модели выключены", func(s *domain.APISettings) {
			for i := range s.Models {
				s.Models[i].Enabled = false
			}
		}, &fakeAgentClient{}, domain.ErrNoEnabledModels},
		{"неверный адрес", func(s *domain.APISettings) { s.BaseURL = "api.z.ai" }, &fakeAgentClient{}, domain.ErrInvalidBaseURL},
		{"ключ отклонен", func(s *domain.APISettings) {}, &fakeAgentClient{err: domain.ErrUnauthorized}, domain.ErrUnauthorized},
		{"агент недоступен", func(s *domain.APISettings) {}, &fakeAgentClient{err: domain.ErrAgentUnavailable}, domain.ErrAgentUnavailable},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			uc := NewCheckConnectionUseCase(tt.client)
			settings := settingsWithKey()
			tt.mutate(&settings)

			_, err := uc.Do(context.Background(), settings)
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("Do() error = %v, want %v", err, tt.wantErr)
			}
			wantCalls := 0
			if tt.client.err != nil {
				wantCalls = 1
			}
			if tt.client.calls != wantCalls {
				t.Errorf("client calls = %d, want %d", tt.client.calls, wantCalls)
			}
		})
	}

	t.Run("истекло время ожидания", func(t *testing.T) {
		client := &fakeAgentClient{delay: time.Second}
		uc := NewCheckConnectionUseCase(client)
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
		defer cancel()

		_, err := uc.Do(ctx, settingsWithKey())
		if !errors.Is(err, domain.ErrConnectionTimeout) {
			t.Errorf("Do() error = %v, want domain.ErrConnectionTimeout", err)
		}
	})

	t.Run("отмененный контекст", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		uc := NewCheckConnectionUseCase(&fakeAgentClient{})

		_, err := uc.Do(ctx, settingsWithKey())
		if !errors.Is(err, context.Canceled) {
			t.Errorf("Do() error = %v, want context.Canceled", err)
		}
	})
}
