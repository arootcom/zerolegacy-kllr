package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/arootcom/zerolegacy-kllr/internal/domain"
)

func chatWithTurn() *domain.Chat {
	chat := domain.NewChat()
	if err := chat.AppendTurn("предыдущий вопрос", "предыдущий ответ"); err != nil {
		panic(err)
	}
	return chat
}

func TestSendMessageUseCase_Do(t *testing.T) {
	t.Run("успех: агенту уходит история с новым сообщением, обмен попадает в диалог", func(t *testing.T) {
		client := &fakeAgentClient{response: domain.AgentResponse{Text: " ответ "}}
		uc := NewSendMessageUseCase(client)
		chat := chatWithTurn()
		settings := settingsWithKey()
		history := chat.Messages()

		reply, err := uc.Do(context.Background(), chat, settings, "GLM-5.3", "  новый вопрос  ")
		if err != nil {
			t.Fatalf("Do() error = %v, want nil", err)
		}
		if reply.Text != " ответ " {
			t.Errorf("Do() reply = %+v, want the client response as is", reply)
		}

		want := domain.AgentRequest{
			BaseURL:   settings.BaseURL,
			APIKey:    "secret",
			Model:     "GLM-5.3",
			System:    chatSystemPrompt,
			Messages:  append(history, domain.Message{Role: domain.RoleUser, Content: "новый вопрос"}),
			MaxTokens: chatMaxTokens,
		}
		if client.calls != 1 || !sameRequest(client.request, want) {
			t.Errorf("client got %+v (calls %d), want %+v", client.request, client.calls, want)
		}

		got := chat.Messages()
		wantHistory := []domain.Message{
			{Role: domain.RoleUser, Content: "предыдущий вопрос"},
			{Role: domain.RoleAssistant, Content: "предыдущий ответ"},
			{Role: domain.RoleUser, Content: "новый вопрос"},
			{Role: domain.RoleAssistant, Content: "ответ"},
		}
		if len(got) != len(wantHistory) {
			t.Fatalf("chat history = %+v, want %+v", got, wantHistory)
		}
		for i := range wantHistory {
			if got[i] != wantHistory[i] {
				t.Errorf("chat history[%d] = %+v, want %+v", i, got[i], wantHistory[i])
			}
		}
	})

	t.Run("модель не задана: запрос уходит первой включенной", func(t *testing.T) {
		client := &fakeAgentClient{response: domain.AgentResponse{Text: "ответ"}}
		uc := NewSendMessageUseCase(client)

		if _, err := uc.Do(context.Background(), domain.NewChat(), settingsWithKey(), "", "вопрос"); err != nil {
			t.Fatalf("Do() error = %v, want nil", err)
		}
		if client.request.Model != "GLM-5.4" {
			t.Errorf("client model = %q, want GLM-5.4", client.request.Model)
		}
	})

	t.Run("флаг обрезанного ответа сохраняется", func(t *testing.T) {
		client := &fakeAgentClient{response: domain.AgentResponse{Text: "часть ответа", Truncated: true}}
		uc := NewSendMessageUseCase(client)

		reply, err := uc.Do(context.Background(), domain.NewChat(), settingsWithKey(), "", "вопрос")
		if err != nil {
			t.Fatalf("Do() error = %v, want nil", err)
		}
		if !reply.Truncated {
			t.Errorf("Do() truncated = false, want true")
		}
	})

	tests := []struct {
		name      string
		mutate    func(s *domain.APISettings)
		model     string
		text      string
		client    *fakeAgentClient
		wantErr   error
		wantCalls int
	}{
		{"пустое сообщение", func(s *domain.APISettings) {}, "", "   \n", &fakeAgentClient{}, domain.ErrEmptyMessage, 0},
		{"пустой ключ", func(s *domain.APISettings) { s.APIKey = " " }, "", "вопрос", &fakeAgentClient{}, domain.ErrEmptyAPIKey, 0},
		{
			"все модели выключены и модель не задана", func(s *domain.APISettings) {
				for i := range s.Models {
					s.Models[i].Enabled = false
				}
			}, "", "вопрос", &fakeAgentClient{}, domain.ErrNoEnabledModels, 0,
		},
		{
			"выбранная модель выключена", func(s *domain.APISettings) { s.Models[0].Enabled = false },
			"GLM-5.4", "вопрос", &fakeAgentClient{}, domain.ErrModelDisabled, 0,
		},
		{"выбранной модели нет в списке", func(s *domain.APISettings) {}, "GLM-4.6", "вопрос", &fakeAgentClient{}, domain.ErrModelDisabled, 0},
		{"неверный адрес", func(s *domain.APISettings) { s.BaseURL = "api.z.ai" }, "", "вопрос", &fakeAgentClient{}, domain.ErrInvalidBaseURL, 0},
		{"ключ отклонен", func(s *domain.APISettings) {}, "", "вопрос", &fakeAgentClient{err: domain.ErrUnauthorized}, domain.ErrUnauthorized, 1},
		{"агент недоступен", func(s *domain.APISettings) {}, "", "вопрос", &fakeAgentClient{err: domain.ErrAgentUnavailable}, domain.ErrAgentUnavailable, 1},
		{"пустой ответ", func(s *domain.APISettings) {}, "", "вопрос", &fakeAgentClient{response: domain.AgentResponse{Text: " \n"}}, domain.ErrEmptyReply, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name+": запрос не выполняется, диалог не меняется", func(t *testing.T) {
			uc := NewSendMessageUseCase(tt.client)
			chat := chatWithTurn()
			settings := settingsWithKey()
			tt.mutate(&settings)

			_, err := uc.Do(context.Background(), chat, settings, tt.model, tt.text)
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("Do() error = %v, want %v", err, tt.wantErr)
			}
			if tt.client.calls != tt.wantCalls {
				t.Errorf("client calls = %d, want %d", tt.client.calls, tt.wantCalls)
			}
			if got := chat.Messages(); len(got) != 2 {
				t.Errorf("chat history len = %d, want 2: %+v", len(got), got)
			}
		})
	}

	t.Run("истекло время ожидания", func(t *testing.T) {
		client := &fakeAgentClient{delay: time.Second}
		uc := NewSendMessageUseCase(client)
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
		defer cancel()

		_, err := uc.Do(ctx, domain.NewChat(), settingsWithKey(), "", "вопрос")
		if !errors.Is(err, domain.ErrConnectionTimeout) {
			t.Errorf("Do() error = %v, want domain.ErrConnectionTimeout", err)
		}
	})

	t.Run("запрос остановлен", func(t *testing.T) {
		client := &fakeAgentClient{delay: time.Second}
		uc := NewSendMessageUseCase(client)
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		go func() {
			time.Sleep(20 * time.Millisecond)
			cancel()
		}()

		_, err := uc.Do(ctx, domain.NewChat(), settingsWithKey(), "", "вопрос")
		if !errors.Is(err, context.Canceled) {
			t.Errorf("Do() error = %v, want context.Canceled", err)
		}
	})

	t.Run("диалог не создан", func(t *testing.T) {
		client := &fakeAgentClient{}
		uc := NewSendMessageUseCase(client)

		_, err := uc.Do(context.Background(), nil, settingsWithKey(), "", "вопрос")
		if !errors.Is(err, domain.ErrChatNotCreated) {
			t.Errorf("Do() error = %v, want domain.ErrChatNotCreated", err)
		}
		if client.calls != 0 {
			t.Errorf("client calls = %d, want 0", client.calls)
		}
	})
}

// sameRequest сравнивает запросы, полученные клиентом, без учета лишней емкости срезов.
func sameRequest(got, want domain.AgentRequest) bool {
	if got.BaseURL != want.BaseURL || got.APIKey != want.APIKey || got.Model != want.Model ||
		got.System != want.System || got.MaxTokens != want.MaxTokens ||
		len(got.Messages) != len(want.Messages) {
		return false
	}
	for i := range want.Messages {
		if got.Messages[i] != want.Messages[i] {
			return false
		}
	}
	return true
}
