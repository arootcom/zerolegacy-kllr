package usecase

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/arootcom/zerolegacy-kllr/internal/domain"
)

// GitLabSettingsRepository — хранилище настроек GitLab (порт).
type GitLabSettingsRepository interface {
	// Load возвращает сохраненные настройки или domain.ErrSettingsNotFound.
	Load(ctx context.Context) (domain.GitLabSettings, error)
	// Store сохраняет настройки.
	Store(ctx context.Context, settings domain.GitLabSettings) error
}

// GitLabClient — шлюз к API GitLab (порт).
type GitLabClient interface {
	// CurrentUser возвращает владельца токена.
	CurrentUser(ctx context.Context, settings domain.GitLabSettings) (domain.GitLabUser, error)
}

// GetGitLabSettingsUseCase возвращает сохраненные настройки GitLab, а пока их нет —
// настройки по умолчанию (UC-0008).
type GetGitLabSettingsUseCase struct {
	repo GitLabSettingsRepository
}

// NewGetGitLabSettingsUseCase создает сценарий чтения настроек GitLab.
func NewGetGitLabSettingsUseCase(repo GitLabSettingsRepository) *GetGitLabSettingsUseCase {
	return &GetGitLabSettingsUseCase{repo: repo}
}

// Do возвращает настройки GitLab.
func (uc *GetGitLabSettingsUseCase) Do(ctx context.Context) (domain.GitLabSettings, error) {
	if err := ctx.Err(); err != nil {
		return domain.GitLabSettings{}, fmt.Errorf("get gitlab settings: %w", err)
	}

	settings, err := uc.repo.Load(ctx)
	if errors.Is(err, domain.ErrSettingsNotFound) {
		return domain.DefaultGitLabSettings(), nil
	}
	if err != nil {
		return domain.GitLabSettings{}, fmt.Errorf("get gitlab settings: %w", err)
	}
	return settings, nil
}

// SaveGitLabSettingsUseCase проверяет и сохраняет настройки GitLab (UC-0008).
type SaveGitLabSettingsUseCase struct {
	repo GitLabSettingsRepository
}

// NewSaveGitLabSettingsUseCase создает сценарий сохранения настроек GitLab.
func NewSaveGitLabSettingsUseCase(repo GitLabSettingsRepository) *SaveGitLabSettingsUseCase {
	return &SaveGitLabSettingsUseCase{repo: repo}
}

// Do проверяет настройки и возвращает сохраненную копию.
func (uc *SaveGitLabSettingsUseCase) Do(ctx context.Context, settings domain.GitLabSettings) (domain.GitLabSettings, error) {
	if err := ctx.Err(); err != nil {
		return domain.GitLabSettings{}, fmt.Errorf("save gitlab settings: %w", err)
	}

	normalized := settings.Normalized()
	if err := normalized.Validate(); err != nil {
		return domain.GitLabSettings{}, fmt.Errorf("save gitlab settings: %w", err)
	}

	if err := uc.repo.Store(ctx, normalized); err != nil {
		return domain.GitLabSettings{}, fmt.Errorf("save gitlab settings: %w", err)
	}
	return normalized, nil
}

// CheckGitLabConnectionUseCase проверяет токен: запрашивает у GitLab его владельца (UC-0008).
type CheckGitLabConnectionUseCase struct {
	client GitLabClient
}

// NewCheckGitLabConnectionUseCase создает сценарий проверки соединения с GitLab.
func NewCheckGitLabConnectionUseCase(client GitLabClient) *CheckGitLabConnectionUseCase {
	return &CheckGitLabConnectionUseCase{client: client}
}

// Do запрашивает владельца токена по заданным адресу и токену и возвращает его
// вместе со временем ответа.
func (uc *CheckGitLabConnectionUseCase) Do(ctx context.Context, settings domain.GitLabSettings) (domain.GitLabConnectionReport, error) {
	if err := ctx.Err(); err != nil {
		return domain.GitLabConnectionReport{}, fmt.Errorf("check gitlab connection: %w", err)
	}

	normalized := settings.Normalized()
	if err := normalized.Validate(); err != nil {
		return domain.GitLabConnectionReport{}, fmt.Errorf("check gitlab connection: %w", err)
	}

	ctx, cancel := context.WithTimeout(ctx, connectionTimeout)
	defer cancel()

	start := time.Now()
	user, err := uc.client.CurrentUser(ctx, normalized)
	if err != nil {
		return domain.GitLabConnectionReport{}, requestError("check gitlab connection", err)
	}
	return domain.GitLabConnectionReport{User: user, Latency: time.Since(start)}, nil
}
