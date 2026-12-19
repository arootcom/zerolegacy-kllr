package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/arootcom/zerolegacy-kllr/internal/domain"
)

type fakeGitLabRepository struct {
	settings domain.GitLabSettings
	saved    bool
	loadErr  error
	storeErr error
}

func (r *fakeGitLabRepository) Load(context.Context) (domain.GitLabSettings, error) {
	if r.loadErr != nil {
		return domain.GitLabSettings{}, r.loadErr
	}
	if !r.saved {
		return domain.GitLabSettings{}, domain.ErrSettingsNotFound
	}
	return r.settings, nil
}

func (r *fakeGitLabRepository) Store(_ context.Context, settings domain.GitLabSettings) error {
	if r.storeErr != nil {
		return r.storeErr
	}
	r.settings, r.saved = settings, true
	return nil
}

type fakeGitLabClient struct {
	got   domain.GitLabSettings
	calls int
	user  domain.GitLabUser
	err   error
}

func (c *fakeGitLabClient) CurrentUser(_ context.Context, settings domain.GitLabSettings) (domain.GitLabUser, error) {
	c.calls++
	c.got = settings
	return c.user, c.err
}

func gitLabSettingsWithToken() domain.GitLabSettings {
	return domain.GitLabSettings{BaseURL: "https://gitlab.example.com", Token: "glpat-secret"}
}

func TestGetGitLabSettingsUseCase_Do(t *testing.T) {
	t.Run("настроек еще нет: возвращаются настройки по умолчанию", func(t *testing.T) {
		uc := NewGetGitLabSettingsUseCase(&fakeGitLabRepository{})

		got, err := uc.Do(context.Background())
		if err != nil {
			t.Fatalf("Do() error = %v, want nil", err)
		}
		if want := domain.DefaultGitLabSettings(); got != want {
			t.Errorf("Do() = %+v, want defaults %+v", got, want)
		}
	})

	t.Run("сохраненные настройки возвращаются", func(t *testing.T) {
		uc := NewGetGitLabSettingsUseCase(&fakeGitLabRepository{settings: gitLabSettingsWithToken(), saved: true})

		got, err := uc.Do(context.Background())
		if err != nil {
			t.Fatalf("Do() error = %v, want nil", err)
		}
		if got.Token != "glpat-secret" {
			t.Errorf("Do() Token = %q, want %q", got.Token, "glpat-secret")
		}
	})

	t.Run("ошибка хранилища заворачивается", func(t *testing.T) {
		repoErr := errors.New("disk")
		uc := NewGetGitLabSettingsUseCase(&fakeGitLabRepository{loadErr: repoErr})

		_, err := uc.Do(context.Background())
		if !errors.Is(err, repoErr) {
			t.Errorf("Do() error = %v, want wrapped %v", err, repoErr)
		}
	})

	t.Run("отмененный контекст", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		uc := NewGetGitLabSettingsUseCase(&fakeGitLabRepository{})

		_, err := uc.Do(ctx)
		if !errors.Is(err, context.Canceled) {
			t.Errorf("Do() error = %v, want context.Canceled", err)
		}
	})
}

func TestSaveGitLabSettingsUseCase_Do(t *testing.T) {
	t.Run("успех: пробелы обрезаются, настройки сохраняются", func(t *testing.T) {
		repo := &fakeGitLabRepository{}
		uc := NewSaveGitLabSettingsUseCase(repo)
		in := gitLabSettingsWithToken()
		in.BaseURL, in.Token = "  https://gitlab.example.com/  ", " glpat-secret "

		got, err := uc.Do(context.Background(), in)
		if err != nil {
			t.Fatalf("Do() error = %v, want nil", err)
		}
		want := domain.GitLabSettings{BaseURL: "https://gitlab.example.com/", Token: "glpat-secret"}
		if got != want || !repo.saved || repo.settings != want {
			t.Errorf("Do() = %+v, stored %+v, want %+v", got, repo.settings, want)
		}
	})

	t.Run("неверный адрес не сохраняется", func(t *testing.T) {
		repo := &fakeGitLabRepository{}
		uc := NewSaveGitLabSettingsUseCase(repo)
		in := gitLabSettingsWithToken()
		in.BaseURL = "gitlab.example.com"

		_, err := uc.Do(context.Background(), in)
		if !errors.Is(err, domain.ErrInvalidGitLabURL) {
			t.Errorf("Do() error = %v, want domain.ErrInvalidGitLabURL", err)
		}
		if repo.saved {
			t.Errorf("Do() stored invalid settings")
		}
	})

	t.Run("пустой токен не сохраняется", func(t *testing.T) {
		repo := &fakeGitLabRepository{}
		uc := NewSaveGitLabSettingsUseCase(repo)

		_, err := uc.Do(context.Background(), domain.GitLabSettings{BaseURL: "https://gitlab.example.com"})
		if !errors.Is(err, domain.ErrEmptyToken) {
			t.Errorf("Do() error = %v, want domain.ErrEmptyToken", err)
		}
		if repo.saved {
			t.Errorf("Do() stored settings without token")
		}
	})

	t.Run("ошибка хранилища заворачивается", func(t *testing.T) {
		repoErr := errors.New("disk")
		uc := NewSaveGitLabSettingsUseCase(&fakeGitLabRepository{storeErr: repoErr})

		_, err := uc.Do(context.Background(), gitLabSettingsWithToken())
		if !errors.Is(err, repoErr) {
			t.Errorf("Do() error = %v, want wrapped %v", err, repoErr)
		}
	})

	t.Run("отмененный контекст", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		uc := NewSaveGitLabSettingsUseCase(&fakeGitLabRepository{})

		_, err := uc.Do(ctx, gitLabSettingsWithToken())
		if !errors.Is(err, context.Canceled) {
			t.Errorf("Do() error = %v, want context.Canceled", err)
		}
	})
}

func TestCheckGitLabConnectionUseCase_Do(t *testing.T) {
	t.Run("успех: запрос уходит по адресу и токену без пробелов по краям", func(t *testing.T) {
		user := domain.GitLabUser{Username: "andrey", Name: "Andrey Sizikov"}
		client := &fakeGitLabClient{user: user}
		uc := NewCheckGitLabConnectionUseCase(client)
		in := gitLabSettingsWithToken()
		in.Token = " glpat-secret "

		got, err := uc.Do(context.Background(), in)
		if err != nil {
			t.Fatalf("Do() error = %v, want nil", err)
		}
		if got.User != user || got.Latency < 0 {
			t.Errorf("Do() report = %+v, want user %+v", got, user)
		}
		want := gitLabSettingsWithToken()
		if client.calls != 1 || client.got != want {
			t.Errorf("client got %+v (calls %d), want %+v", client.got, client.calls, want)
		}
	})

	t.Run("пустой токен: запрос не отправляется", func(t *testing.T) {
		client := &fakeGitLabClient{}
		uc := NewCheckGitLabConnectionUseCase(client)

		_, err := uc.Do(context.Background(), domain.GitLabSettings{BaseURL: "https://gitlab.example.com"})
		if !errors.Is(err, domain.ErrEmptyToken) {
			t.Errorf("Do() error = %v, want domain.ErrEmptyToken", err)
		}
		if client.calls != 0 {
			t.Errorf("client calls = %d, want 0", client.calls)
		}
	})

	t.Run("неверный адрес: запрос не отправляется", func(t *testing.T) {
		client := &fakeGitLabClient{}
		uc := NewCheckGitLabConnectionUseCase(client)
		in := gitLabSettingsWithToken()
		in.BaseURL = "not a url"

		_, err := uc.Do(context.Background(), in)
		if !errors.Is(err, domain.ErrInvalidGitLabURL) {
			t.Errorf("Do() error = %v, want domain.ErrInvalidGitLabURL", err)
		}
		if client.calls != 0 {
			t.Errorf("client calls = %d, want 0", client.calls)
		}
	})

	t.Run("ошибка шлюза сохраняется", func(t *testing.T) {
		clientErr := &domain.DetailError{Err: domain.ErrTokenRejected, Detail: "401 Unauthorized"}
		uc := NewCheckGitLabConnectionUseCase(&fakeGitLabClient{err: clientErr})

		_, err := uc.Do(context.Background(), gitLabSettingsWithToken())
		if !errors.Is(err, domain.ErrTokenRejected) {
			t.Errorf("Do() error = %v, want domain.ErrTokenRejected", err)
		}
	})

	t.Run("истекшее время ожидания становится ошибкой домена", func(t *testing.T) {
		uc := NewCheckGitLabConnectionUseCase(&fakeGitLabClient{err: context.DeadlineExceeded})

		_, err := uc.Do(context.Background(), gitLabSettingsWithToken())
		if !errors.Is(err, domain.ErrConnectionTimeout) {
			t.Errorf("Do() error = %v, want domain.ErrConnectionTimeout", err)
		}
	})

	t.Run("отмененный контекст", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		client := &fakeGitLabClient{}
		uc := NewCheckGitLabConnectionUseCase(client)

		_, err := uc.Do(ctx, gitLabSettingsWithToken())
		if !errors.Is(err, context.Canceled) {
			t.Errorf("Do() error = %v, want context.Canceled", err)
		}
		if client.calls != 0 {
			t.Errorf("client calls = %d, want 0", client.calls)
		}
	})
}
