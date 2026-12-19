// Package gitlab обращается к API GitLab.
package gitlab

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/arootcom/zerolegacy-kllr/internal/domain"
	"github.com/arootcom/zerolegacy-kllr/internal/usecase"
)

// maxBodyBytes — предел чтения ответа, чтобы чужой сервер не заполнил память.
const maxBodyBytes = 1 << 20

// maxDetailRunes — сколько символов сообщения об ошибке сервера показывать пользователю.
const maxDetailRunes = 200

// Client — клиент API GitLab. Реализует usecase.GitLabClient и usecase.GitLabProjects.
type Client struct {
	httpClient *http.Client
}

var (
	_ usecase.GitLabClient   = (*Client)(nil)
	_ usecase.GitLabProjects = (*Client)(nil)
)

// New создает клиента поверх переданного HTTP-клиента.
func New(httpClient *http.Client) *Client {
	return &Client{httpClient: httpClient}
}

type userResponse struct {
	Username string `json:"username"`
	Name     string `json:"name"`
}

type projectResponse struct {
	Path          string `json:"path_with_namespace"`
	DefaultBranch string `json:"default_branch"`
}

type errorResponse struct {
	Message string `json:"message"`
}

// CurrentUser запрашивает у GitLab данные владельца токена: GET /api/v4/user.
func (c *Client) CurrentUser(ctx context.Context, settings domain.GitLabSettings) (user domain.GitLabUser, err error) {
	status, payload, err := c.get(ctx, settings, userURL(settings.BaseURL))
	if err != nil {
		return domain.GitLabUser{}, err
	}
	if status != http.StatusOK {
		return domain.GitLabUser{}, statusError(status, payload)
	}

	var reply userResponse
	if err := json.Unmarshal(payload, &reply); err != nil {
		return domain.GitLabUser{}, fmt.Errorf("gitlab: decode response: %w", err)
	}
	reply.Username = strings.TrimSpace(reply.Username)
	if reply.Username == "" {
		return domain.GitLabUser{}, fmt.Errorf("gitlab: response has no username: %w", domain.ErrGitLabUnavailable)
	}
	return domain.GitLabUser{Username: reply.Username, Name: strings.TrimSpace(reply.Name)}, nil
}

// Project запрашивает у GitLab данные проекта по его пути: GET /api/v4/projects/:id,
// где путь проекта закодирован как один элемент адреса. Проекта нет или токен не дает
// к нему доступа — domain.ErrRepositoryNotFound: GitLab отвечает 404 в обоих случаях.
func (c *Client) Project(ctx context.Context, settings domain.GitLabSettings, path string) (domain.GitLabProject, error) {
	status, payload, err := c.get(ctx, settings, projectURL(settings.BaseURL, path))
	if err != nil {
		return domain.GitLabProject{}, err
	}
	if status == http.StatusNotFound {
		return domain.GitLabProject{}, projectNotFoundError(payload)
	}
	if status != http.StatusOK {
		return domain.GitLabProject{}, statusError(status, payload)
	}

	var reply projectResponse
	if err := json.Unmarshal(payload, &reply); err != nil {
		return domain.GitLabProject{}, fmt.Errorf("gitlab: decode response: %w", err)
	}
	if strings.TrimSpace(reply.Path) == "" {
		return domain.GitLabProject{}, fmt.Errorf("gitlab: response has no project path: %w", domain.ErrGitLabUnavailable)
	}
	return domain.GitLabProject{Path: strings.TrimSpace(reply.Path), DefaultBranch: strings.TrimSpace(reply.DefaultBranch)}, nil
}

// get отправляет запрос к API с токеном из настроек и возвращает код ответа и тело
// длиной не больше maxBodyBytes.
func (c *Client) get(ctx context.Context, settings domain.GitLabSettings, address string) (status int, payload []byte, err error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return 0, nil, fmt.Errorf("gitlab: build request: %w", err)
	}
	request.Header.Set("PRIVATE-TOKEN", settings.Token)

	response, err := c.httpClient.Do(request)
	if err != nil {
		return 0, nil, sendError(ctx, err)
	}
	defer func() {
		if closeErr := response.Body.Close(); closeErr != nil && err == nil {
			err = fmt.Errorf("gitlab: close response: %w", closeErr)
		}
	}()

	payload, err = io.ReadAll(io.LimitReader(response.Body, maxBodyBytes))
	if err != nil {
		return 0, nil, fmt.Errorf("gitlab: read response: %w", err)
	}
	return response.StatusCode, payload, nil
}

// userURL строит адрес запроса: базовый адрес без завершающего слеша и путь /api/v4/user.
func userURL(baseURL string) string {
	return strings.TrimRight(baseURL, "/") + "/api/v4/user"
}

// projectURL строит адрес проекта: базовый адрес без завершающего слеша и путь к проекту
// в API, закодированный как один элемент адреса.
func projectURL(baseURL, path string) string {
	return strings.TrimRight(baseURL, "/") + domain.RepoAPIPath(path)
}

// sendError превращает ошибку передачи в ошибку домена: отмена и время ожидания
// остаются ошибками контекста, остальное — «GitLab недоступен» с пояснением.
func sendError(ctx context.Context, err error) error {
	if ctxErr := ctx.Err(); ctxErr != nil {
		return fmt.Errorf("gitlab: %w", ctxErr)
	}
	return &domain.DetailError{
		Err:    fmt.Errorf("%w: %v", domain.ErrGitLabUnavailable, err),
		Detail: limitDetail(transportDetail(err)),
	}
}

// transportDetail оставляет от ошибки сети суть: адрес запроса уже виден в поле,
// поэтому префикс вида `Get "https://…":` отбрасывается.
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
		return &domain.DetailError{Err: fmt.Errorf("%w: http %d", domain.ErrTokenRejected, status), Detail: detail}
	case status == http.StatusNotFound:
		return &domain.DetailError{Err: fmt.Errorf("%w: http %d", domain.ErrEndpointNotFound, status), Detail: detail}
	default:
		return &domain.DetailError{Err: fmt.Errorf("%w: http %d", domain.ErrGitLabUnavailable, status), Detail: detail}
	}
}

// projectNotFoundError разбирает ответ 404 на запрос проекта. GitLab отвечает
// «Project Not Found» и когда проекта нет, и когда токен не дает доступа к нему;
// другой ответ 404 означает, что по адресу нет API GitLab.
func projectNotFoundError(payload []byte) error {
	detail := errorMessage(payload)
	if strings.Contains(detail, "Project Not Found") {
		return &domain.DetailError{Err: fmt.Errorf("%w: http %d", domain.ErrRepositoryNotFound, http.StatusNotFound), Detail: detail}
	}
	return statusError(http.StatusNotFound, payload)
}

// errorMessage извлекает сообщение об ошибке из тела ответа сервера.
func errorMessage(payload []byte) string {
	var reply errorResponse
	if err := json.Unmarshal(payload, &reply); err != nil {
		return ""
	}
	return limitDetail(strings.TrimSpace(reply.Message))
}

// limitDetail обрезает пояснение, чтобы оно занимало не больше одной строки в окне.
func limitDetail(detail string) string {
	if runes := []rune(detail); len(runes) > maxDetailRunes {
		return string(runes[:maxDetailRunes])
	}
	return detail
}
