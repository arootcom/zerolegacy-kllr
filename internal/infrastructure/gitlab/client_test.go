package gitlab

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/arootcom/zerolegacy-kllr/internal/domain"
)

func settings(baseURL string) domain.GitLabSettings {
	return domain.GitLabSettings{BaseURL: baseURL, Token: "glpat-secret"}
}

// respondWith запускает сервер, который отвечает заданными кодом и телом.
func respondWith(t *testing.T, status int, body string) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(status)
		if _, err := io.WriteString(w, body); err != nil {
			t.Errorf("write response: %v", err)
		}
	}))
}

func respondOK(t *testing.T, body string) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if _, err := io.WriteString(w, body); err != nil {
			t.Errorf("write response: %v", err)
		}
	}))
}

func TestClient_CurrentUser(t *testing.T) {
	t.Run("успех: метод, путь, заголовок с токеном и данные владельца", func(t *testing.T) {
		var gotMethod, gotPath, gotToken string
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			gotMethod, gotPath, gotToken = r.Method, r.URL.Path, r.Header.Get("PRIVATE-TOKEN")
			if _, err := io.WriteString(w, `{"id":1,"username":"andrey","name":" Andrey Sizikov "}`); err != nil {
				t.Errorf("write response: %v", err)
			}
		}))
		defer server.Close()

		user, err := New(server.Client()).CurrentUser(context.Background(), settings(server.URL+"/"))
		if err != nil {
			t.Fatalf("CurrentUser() error = %v, want nil", err)
		}
		want := domain.GitLabUser{Username: "andrey", Name: "Andrey Sizikov"}
		if user != want {
			t.Errorf("CurrentUser() = %+v, want %+v", user, want)
		}
		if gotMethod != http.MethodGet || gotPath != "/api/v4/user" || gotToken != "glpat-secret" {
			t.Errorf("request = %s %s token %q, want GET /api/v4/user with token", gotMethod, gotPath, gotToken)
		}
	})

	t.Run("токен не принят", func(t *testing.T) {
		server := respondWith(t, http.StatusUnauthorized, `{"message":"401 Unauthorized"}`)
		defer server.Close()

		_, err := New(server.Client()).CurrentUser(context.Background(), settings(server.URL))
		assertDomainError(t, err, domain.ErrTokenRejected, "401 Unauthorized")
	})

	t.Run("адрес не найден", func(t *testing.T) {
		server := respondWith(t, http.StatusNotFound, `{"message":"404 Not Found"}`)
		defer server.Close()

		_, err := New(server.Client()).CurrentUser(context.Background(), settings(server.URL))
		assertDomainError(t, err, domain.ErrEndpointNotFound, "404 Not Found")
	})

	t.Run("ошибка сервера без сообщения: пояснением служит статус", func(t *testing.T) {
		server := respondWith(t, http.StatusBadGateway, "<html>bad gateway</html>")
		defer server.Close()

		_, err := New(server.Client()).CurrentUser(context.Background(), settings(server.URL))
		assertDomainError(t, err, domain.ErrGitLabUnavailable, "Bad Gateway")
	})

	t.Run("ответ без логина — GitLab недоступен", func(t *testing.T) {
		server := respondOK(t, `{"id":1,"name":"No Login"}`)
		defer server.Close()

		_, err := New(server.Client()).CurrentUser(context.Background(), settings(server.URL))
		if !errors.Is(err, domain.ErrGitLabUnavailable) {
			t.Errorf("CurrentUser() error = %v, want domain.ErrGitLabUnavailable", err)
		}
	})

	t.Run("сервер недоступен", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
		server.Close() // адрес остается, но соединение закрыто

		_, err := New(http.DefaultClient).CurrentUser(context.Background(), settings(server.URL))
		if !errors.Is(err, domain.ErrGitLabUnavailable) {
			t.Fatalf("CurrentUser() error = %v, want domain.ErrGitLabUnavailable", err)
		}
		var detailErr *domain.DetailError
		if !errors.As(err, &detailErr) || detailErr.Detail == "" {
			t.Fatalf("CurrentUser() error = %v, want DetailError with detail", err)
		}
		// Пользователю показывается только пояснение: адрес запроса уже виден в поле.
		if strings.Contains(detailErr.Detail, server.URL) {
			t.Errorf("detail = %q, want no request address in it", detailErr.Detail)
		}
	})

	t.Run("отмененный контекст остается ошибкой контекста", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		_, err := New(http.DefaultClient).CurrentUser(ctx, settings("https://gitlab.example.com"))
		if !errors.Is(err, context.Canceled) {
			t.Errorf("CurrentUser() error = %v, want context.Canceled", err)
		}
	})
}

func TestClient_Project(t *testing.T) {
	t.Run("успех: путь закодирован одним элементом адреса, данные проекта обрезаны", func(t *testing.T) {
		var gotMethod, gotPath, gotToken, gotQuery string
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// EscapedPath: сервер Go раскодирует %2F в URL.Path, а GitLab нужен закодированный путь.
			gotMethod, gotPath, gotToken, gotQuery = r.Method, r.URL.EscapedPath(), r.Header.Get("PRIVATE-TOKEN"), r.URL.RawQuery
			if _, err := io.WriteString(w, `{"id":42,"path_with_namespace":" rnd/kllr ","default_branch":" main ","http_url_to_repo":"https://gitlab.example.com/rnd/kllr.git"}`); err != nil {
				t.Errorf("write response: %v", err)
			}
		}))
		defer server.Close()

		project, err := New(server.Client()).Project(context.Background(), settings(server.URL+"/"), "rnd/kllr")
		if err != nil {
			t.Fatalf("Project() error = %v, want nil", err)
		}
		want := domain.GitLabProject{Path: "rnd/kllr", DefaultBranch: "main"}
		if project != want {
			t.Errorf("Project() = %+v, want %+v", project, want)
		}
		if gotMethod != http.MethodGet || gotPath != "/api/v4/projects/rnd%2Fkllr" || gotQuery != "" {
			t.Errorf("request = %s %s?%s, want GET /api/v4/projects/rnd%%2Fkllr", gotMethod, gotPath, gotQuery)
		}
		if gotToken != "glpat-secret" {
			t.Errorf("request token = %q, want %q", gotToken, "glpat-secret")
		}
	})

	t.Run("проекта нет — репозиторий не найден", func(t *testing.T) {
		server := respondWith(t, http.StatusNotFound, `{"message":"404 Project Not Found"}`)
		defer server.Close()

		_, err := New(server.Client()).Project(context.Background(), settings(server.URL), "rnd/kllr")
		assertDomainError(t, err, domain.ErrRepositoryNotFound, "404 Project Not Found")
	})

	t.Run("нет доступа к проекту — для пользователя тот же ответ, что и у отсутствующего", func(t *testing.T) {
		server := respondWith(t, http.StatusNotFound, `{"message":"404 Project Not Found"}`)
		defer server.Close()

		_, err := New(server.Client()).Project(context.Background(), settings(server.URL), "rnd/private")
		if !errors.Is(err, domain.ErrRepositoryNotFound) {
			t.Errorf("Project() error = %v, want domain.ErrRepositoryNotFound", err)
		}
	})

	t.Run("по адресу нет API GitLab — адрес не найден", func(t *testing.T) {
		server := respondWith(t, http.StatusNotFound, "<html>Not Found</html>")
		defer server.Close()

		_, err := New(server.Client()).Project(context.Background(), settings(server.URL), "rnd/kllr")
		assertDomainError(t, err, domain.ErrEndpointNotFound, "Not Found")
	})

	t.Run("токен не принят", func(t *testing.T) {
		server := respondWith(t, http.StatusForbidden, `{"message":"403 Forbidden"}`)
		defer server.Close()

		_, err := New(server.Client()).Project(context.Background(), settings(server.URL), "rnd/kllr")
		assertDomainError(t, err, domain.ErrTokenRejected, "403 Forbidden")
	})

	t.Run("ошибка сервера — GitLab недоступен", func(t *testing.T) {
		server := respondWith(t, http.StatusInternalServerError, `{"message":"500 Internal Server Error"}`)
		defer server.Close()

		_, err := New(server.Client()).Project(context.Background(), settings(server.URL), "rnd/kllr")
		assertDomainError(t, err, domain.ErrGitLabUnavailable, "500 Internal Server Error")
	})

	t.Run("ответ без пути проекта — GitLab недоступен", func(t *testing.T) {
		server := respondOK(t, `{"id":42,"default_branch":"main"}`)
		defer server.Close()

		_, err := New(server.Client()).Project(context.Background(), settings(server.URL), "rnd/kllr")
		if !errors.Is(err, domain.ErrGitLabUnavailable) {
			t.Errorf("Project() error = %v, want domain.ErrGitLabUnavailable", err)
		}
	})

	t.Run("отмененный контекст остается ошибкой контекста", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		_, err := New(http.DefaultClient).Project(ctx, settings("https://gitlab.example.com"), "rnd/kllr")
		if !errors.Is(err, context.Canceled) {
			t.Errorf("Project() error = %v, want context.Canceled", err)
		}
	})
}

// assertDomainError проверяет, что ошибка принадлежит домену и несет пояснение сервера.
func assertDomainError(t *testing.T, err error, want error, wantDetail string) {
	t.Helper()
	if !errors.Is(err, want) {
		t.Fatalf("error = %v, want %v", err, want)
	}
	var detailErr *domain.DetailError
	if !errors.As(err, &detailErr) || detailErr.Detail != wantDetail {
		t.Errorf("error = %v, want DetailError with detail %q", err, wantDetail)
	}
}
