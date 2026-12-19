package usecase

import (
	"context"
	"errors"
	"fmt"

	"github.com/arootcom/zerolegacy-kllr/internal/domain"
)

// SettingsRepository — хранилище настроек приложения (порт).
type SettingsRepository interface {
	// Load возвращает сохраненные настройки или domain.ErrSettingsNotFound.
	Load(ctx context.Context) (domain.APISettings, error)
	// Store сохраняет настройки.
	Store(ctx context.Context, settings domain.APISettings) error
}

// GetSettingsUseCase возвращает сохраненные настройки, а пока их нет — настройки по умолчанию.
type GetSettingsUseCase struct {
	repo SettingsRepository
}

// NewGetSettingsUseCase создает сценарий чтения настроек.
func NewGetSettingsUseCase(repo SettingsRepository) *GetSettingsUseCase {
	return &GetSettingsUseCase{repo: repo}
}

// Do возвращает настройки приложения.
func (uc *GetSettingsUseCase) Do(ctx context.Context) (domain.APISettings, error) {
	if err := ctx.Err(); err != nil {
		return domain.APISettings{}, fmt.Errorf("get settings: %w", err)
	}

	settings, err := uc.repo.Load(ctx)
	if errors.Is(err, domain.ErrSettingsNotFound) {
		return domain.DefaultAPISettings(), nil
	}
	if err != nil {
		return domain.APISettings{}, fmt.Errorf("get settings: %w", err)
	}
	return settings, nil
}

// SaveSettingsUseCase проверяет и сохраняет настройки (UC-0003).
type SaveSettingsUseCase struct {
	repo SettingsRepository
}

// NewSaveSettingsUseCase создает сценарий сохранения настроек.
func NewSaveSettingsUseCase(repo SettingsRepository) *SaveSettingsUseCase {
	return &SaveSettingsUseCase{repo: repo}
}

// Do проверяет настройки и возвращает сохраненную копию.
func (uc *SaveSettingsUseCase) Do(ctx context.Context, settings domain.APISettings) (domain.APISettings, error) {
	if err := ctx.Err(); err != nil {
		return domain.APISettings{}, fmt.Errorf("save settings: %w", err)
	}

	normalized := settings.Normalized()
	if err := normalized.Validate(); err != nil {
		return domain.APISettings{}, fmt.Errorf("save settings: %w", err)
	}

	if err := uc.repo.Store(ctx, normalized); err != nil {
		return domain.APISettings{}, fmt.Errorf("save settings: %w", err)
	}
	return normalized, nil
}
