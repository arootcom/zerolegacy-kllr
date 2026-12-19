package anthropic

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/arootcom/zerolegacy-kllr/internal/domain"
)

func request(baseURL string) domain.AgentRequest {
	return domain.AgentRequest{
		BaseURL: baseURL,
		APIKey:  "secret",
		Model:   "GLM-5.4",
		System:  "you are a test assistant",
		Messages: []domain.Message{
			{Role: domain.RoleUser, Content: "ping"},
			{Role: domain.RoleAssistant, Content: "pong"},
			{Role: domain.RoleUser, Content: "ping again"},
		},
		MaxTokens: 16,
	}
}

func TestClient_Send(t *testing.T) {
	t.Run("успех: путь, заголовки, диалог в теле запроса и текст ответа", func(t *testing.T) {
		var gotMethod, gotPath, gotKey, gotVersion, gotType string
		var gotBody messagesRequest
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			gotMethod, gotPath = r.Method, r.URL.Path
			gotKey, gotVersion = r.Header.Get("x-api-key"), r.Header.Get("anthropic-version")
			gotType = r.Header.Get("content-type")

			payload, err := io.ReadAll(r.Body)
			if err != nil {
				t.Errorf("read request body: %v", err)
			}
			if err := json.Unmarshal(payload, &gotBody); err != nil {
				t.Errorf("decode request body: %v", err)
			}
			if _, err := io.WriteString(w, `{"stop_reason":"end_turn","content":[{"type":"thinking","thinking":"секрет размышлений"},{"type":"text","text":"pong"},{"type":"text","text":"!"}]}`); err != nil {
				t.Errorf("write response: %v", err)
			}
		}))
		defer server.Close()

		response, err := New(server.Client()).Send(context.Background(), request(server.URL+"/"))
		if err != nil {
			t.Fatalf("Send() error = %v, want nil", err)
		}
		if response.Text != "pong!" {
			t.Errorf("Send() text = %q, want %q", response.Text, "pong!")
		}
		if response.Truncated {
			t.Errorf("Send() truncated = true, want false for end_turn")
		}
		if gotMethod != http.MethodPost || gotPath != "/v1/messages" {
			t.Errorf("request = %s %s, want POST /v1/messages", gotMethod, gotPath)
		}
		if gotKey != "secret" || gotVersion != "2023-06-01" || gotType != "application/json" {
			t.Errorf("headers key=%q version=%q type=%q", gotKey, gotVersion, gotType)
		}
		want := messagesRequest{
			Model:     "GLM-5.4",
			MaxTokens: 16,
			System:    "you are a test assistant",
			Messages: []message{
				{Role: "user", Content: "ping"},
				{Role: "assistant", Content: "pong"},
				{Role: "user", Content: "ping again"},
			},
		}
		if gotBody.Model != want.Model || gotBody.MaxTokens != want.MaxTokens || gotBody.System != want.System {
			t.Errorf("body = %+v, want %+v", gotBody, want)
		}
		if len(gotBody.Messages) != len(want.Messages) {
			t.Fatalf("body messages = %+v, want %+v", gotBody.Messages, want.Messages)
		}
		for i := range want.Messages {
			if gotBody.Messages[i] != want.Messages[i] {
				t.Errorf("body messages[%d] = %+v, want %+v", i, gotBody.Messages[i], want.Messages[i])
			}
		}
	})

	t.Run("системная инструкция не передается, если она пустая", func(t *testing.T) {
		var raw map[string]json.RawMessage
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			payload, err := io.ReadAll(r.Body)
			if err != nil {
				t.Errorf("read request body: %v", err)
			}
			if err := json.Unmarshal(payload, &raw); err != nil {
				t.Errorf("decode request body: %v", err)
			}
			if _, err := io.WriteString(w, `{"content":[{"type":"text","text":"pong"}]}`); err != nil {
				t.Errorf("write response: %v", err)
			}
		}))
		defer server.Close()

		empty := request(server.URL)
		empty.System = ""
		if _, err := New(server.Client()).Send(context.Background(), empty); err != nil {
			t.Fatalf("Send() error = %v, want nil", err)
		}
		if _, hasSystem := raw["system"]; hasSystem {
			t.Errorf("request body has %q field, want it omitted", "system")
		}
	})

	t.Run("ответ обрезан по длине", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			if _, err := io.WriteString(w, `{"stop_reason":"max_tokens","content":[{"type":"text","text":"частичный ответ"}]}`); err != nil {
				t.Errorf("write response: %v", err)
			}
		}))
		defer server.Close()

		response, err := New(server.Client()).Send(context.Background(), request(server.URL))
		if err != nil {
			t.Fatalf("Send() error = %v, want nil", err)
		}
		if !response.Truncated {
			t.Errorf("Send() truncated = false, want true for max_tokens")
		}
	})

	t.Run("запрос без сообщений не отправляется", func(t *testing.T) {
		calls := 0
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			calls++
		}))
		defer server.Close()

		empty := request(server.URL)
		empty.Messages = nil
		_, err := New(server.Client()).Send(context.Background(), empty)
		if !errors.Is(err, domain.ErrEmptyMessage) {
			t.Fatalf("Send() error = %v, want domain.ErrEmptyMessage", err)
		}
		if calls != 0 {
			t.Errorf("server calls = %d, want 0", calls)
		}
	})

	t.Run("ошибки сервера переводятся в ошибки домена", func(t *testing.T) {
		tests := []struct {
			name       string
			status     int
			body       string
			wantErr    error
			wantInText string
		}{
			{"ключ отклонен", http.StatusUnauthorized, `{"error":{"message":"invalid api key"}}`, domain.ErrUnauthorized, "invalid api key"},
			{"доступ запрещен", http.StatusForbidden, `{"error":{"message":"forbidden"}}`, domain.ErrUnauthorized, "forbidden"},
			{"адрес не найден", http.StatusNotFound, `{"error":{"message":"not found"}}`, domain.ErrEndpointNotFound, "not found"},
			{"слишком много запросов", http.StatusTooManyRequests, "", domain.ErrAgentUnavailable, ""},
			{"ошибка сервера", http.StatusBadGateway, "<html>bad gateway</html>", domain.ErrAgentUnavailable, "502"},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
					w.WriteHeader(tt.status)
					if _, err := io.WriteString(w, tt.body); err != nil {
						t.Errorf("write response: %v", err)
					}
				}))
				defer server.Close()

				_, err := New(server.Client()).Send(context.Background(), request(server.URL))
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("Send() error = %v, want %v", err, tt.wantErr)
				}
				if tt.wantInText != "" && !strings.Contains(err.Error(), tt.wantInText) {
					t.Errorf("Send() error = %q, want it to mention %q", err, tt.wantInText)
				}
			})
		}
	})

	t.Run("сервер недоступен", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
		server.Close()

		_, err := New(http.DefaultClient).Send(context.Background(), request(server.URL))
		if !errors.Is(err, domain.ErrAgentUnavailable) {
			t.Fatalf("Send() error = %v, want domain.ErrAgentUnavailable", err)
		}
		var detailErr *domain.DetailError
		if !errors.As(err, &detailErr) {
			t.Fatalf("Send() error = %v, want it to carry a detail", err)
		}
		if detailErr.Detail == "" || strings.Contains(detailErr.Detail, "Post ") {
			t.Errorf("detail = %q, want the network error without the request prefix", detailErr.Detail)
		}
	})

	t.Run("истекло время ожидания", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			select {
			case <-time.After(time.Second):
			case <-r.Context().Done():
			}
		}))
		defer server.Close()

		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
		defer cancel()

		_, err := New(server.Client()).Send(ctx, request(server.URL))
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("Send() error = %v, want context.DeadlineExceeded", err)
		}
	})

	t.Run("ответ не в формате JSON", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			if _, err := io.WriteString(w, "oops"); err != nil {
				t.Errorf("write response: %v", err)
			}
		}))
		defer server.Close()

		_, err := New(server.Client()).Send(context.Background(), request(server.URL))
		if err == nil {
			t.Errorf("Send() error = nil, want decode error")
		}
	})
}
