package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/arootcom/zerolegacy-kllr/internal/domain"
)

type fakeSettingsRepository struct {
	settings domain.APISettings
	saved    bool
	loadErr  error
	storeErr error
}

func (r *fakeSettingsRepository) Load(context.Context) (domain.APISettings, error) {
	if r.loadErr != nil {
		return domain.APISettings{}, r.loadErr
	}
	if !r.saved {
		return domain.APISettings{}, domain.ErrSettingsNotFound
	}
	return r.settings, nil
}

func (r *fakeSettingsRepository) Store(_ context.Context, settings domain.APISettings) error {
	if r.storeErr != nil {
		return r.storeErr
	}
	r.settings, r.saved = settings, true
	return nil
}

func TestGetSettingsUseCase_Do(t *testing.T) {
	t.Run("настроек еще нет: возвращаются настройки по умолчанию", func(t *testing.T) {
		uc := NewGetSettingsUseCase(&fakeSettingsRepository{})

		got, err := uc.Do(context.Background())
		if err != nil {
			t.Fatalf("Do() error = %v, want nil", err)
		}
		if want := domain.DefaultAPISettings(); got.BaseURL != want.BaseURL || len(got.Models) != len(want.Models) {
			t.Errorf("Do() = %+v, want defaults %+v", got, want)
		}
	})

	t.Run("сохраненные настройки возвращаются", func(t *testing.T) {
		stored := domain.DefaultAPISettings()
		stored.APIKey = "secret"
		uc := NewGetSettingsUseCase(&fakeSettingsRepository{settings: stored, saved: true})

		got, err := uc.Do(context.Background())
		if err != nil {
			t.Fatalf("Do() error = %v, want nil", err)
		}
		if got.APIKey != "secret" {
			t.Errorf("Do() APIKey = %q, want %q", got.APIKey, "secret")
		}
	})

	t.Run("ошибка хранилища заворачывается", func(t *testing.T) {
		repoErr := errors.New("disk")
		uc := NewGetSettingsUseCase(&fakeSettingsRepository{loadErr: repoErr})

		_, err := uc.Do(context.Background())
		if !errors.Is(err, repoErr) {
			t.Errorf("Do() error = %v, want wrapped %v", err, repoErr)
		}
	})

	t.Run("отмененный контекст", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		uc := NewGetSettingsUseCase(&fakeSettingsRepository{})

		_, err := uc.Do(ctx)
		if !errors.Is(err, context.Canceled) {
			t.Errorf("Do() error = %v, want context.Canceled", err)
		}
	})
}

func TestSaveSettingsUseCase_Do(t *testing.T) {
	t.Run("успех: пробелы обрезаются, настройки сохраняются", func(t *testing.T) {
		repo := &fakeSettingsRepository{}
		uc := NewSaveSettingsUseCase(repo)
		in := domain.DefaultAPISettings()
		in.BaseURL = "  https://api.example.com/v1  "

		got, err := uc.Do(context.Background(), in)
		if err != nil {
			t.Fatalf("Do() error = %v, want nil", err)
		}
		if got.BaseURL != "https://api.example.com/v1" || !repo.saved || repo.settings.BaseURL != got.BaseURL {
			t.Errorf("Do() = %+v, stored %+v", got, repo.settings)
		}
	})

	t.Run("неверный адрес не сохраняется", func(t *testing.T) {
		repo := &fakeSettingsRepository{}
		uc := NewSaveSettingsUseCase(repo)
		in := domain.DefaultAPISettings()
		in.BaseURL = "not a url"

		_, err := uc.Do(context.Background(), in)
		if !errors.Is(err, domain.ErrInvalidBaseURL) {
			t.Errorf("Do() error = %v, want domain.ErrInvalidBaseURL", err)
		}
		if repo.saved {
			t.Errorf("Do() stored invalid settings")
		}
	})

	t.Run("ошибка хранилища заворачивается", func(t *testing.T) {
		repoErr := errors.New("disk")
		uc := NewSaveSettingsUseCase(&fakeSettingsRepository{storeErr: repoErr})

		_, err := uc.Do(context.Background(), domain.DefaultAPISettings())
		if !errors.Is(err, repoErr) {
			t.Errorf("Do() error = %v, want wrapped %v", err, repoErr)
		}
	})

	t.Run("отмененный контекст", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		uc := NewSaveSettingsUseCase(&fakeSettingsRepository{})

		_, err := uc.Do(ctx, domain.DefaultAPISettings())
		if !errors.Is(err, context.Canceled) {
			t.Errorf("Do() error = %v, want context.Canceled", err)
		}
	})
}
