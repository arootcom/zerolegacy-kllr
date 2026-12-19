package usecase

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/arootcom/zerolegacy-kllr/internal/domain"
)

type cloneCall struct {
	url   string
	name  string
	token string
}

type fakeRepositoryStore struct {
	repositories []domain.Repository
	listErr      error
	hasErr       error
	cloneErr     error
	deleteErr    error
	clones       []cloneCall
	deletes      []string
}

func (s *fakeRepositoryStore) List(context.Context) ([]domain.Repository, error) {
	if s.listErr != nil {
		return nil, s.listErr
	}
	return append([]domain.Repository(nil), s.repositories...), nil
}

func (s *fakeRepositoryStore) Has(_ context.Context, name string) (bool, error) {
	if s.hasErr != nil {
		return false, s.hasErr
	}
	for _, repository := range s.repositories {
		if repository.Name == name {
			return true, nil
		}
	}
	return false, nil
}

func (s *fakeRepositoryStore) Clone(_ context.Context, url, name, token string) error {
	if s.cloneErr != nil {
		return s.cloneErr
	}
	s.clones = append(s.clones, cloneCall{url: url, name: name, token: token})
	s.repositories = append(s.repositories, domain.Repository{Name: name})
	return nil
}

func (s *fakeRepositoryStore) Delete(_ context.Context, name string) error {
	if s.deleteErr != nil {
		return s.deleteErr
	}
	s.deletes = append(s.deletes, name)
	for i, repository := range s.repositories {
		if repository.Name == name {
			s.repositories = append(s.repositories[:i], s.repositories[i+1:]...)
			break
		}
	}
	return nil
}

type fakeGitLabProjects struct {
	got        domain.GitLabSettings
	gotPath    string
	calls      int
	project    domain.GitLabProject
	projectErr error
}

func (c *fakeGitLabProjects) Project(_ context.Context, settings domain.GitLabSettings, path string) (domain.GitLabProject, error) {
	c.calls++
	c.got, c.gotPath = settings, path
	return c.project, c.projectErr
}

func kllrProject() domain.GitLabProject {
	return domain.GitLabProject{Path: "rnd/kllr", DefaultBranch: "main"}
}

func TestListRepositoriesUseCase_Do(t *testing.T) {
	t.Run("папка пуста: возвращается пустой список", func(t *testing.T) {
		uc := NewListRepositoriesUseCase(&fakeRepositoryStore{})

		got, err := uc.Do(context.Background())
		if err != nil {
			t.Fatalf("Do() error = %v, want nil", err)
		}
		if len(got) != 0 {
			t.Errorf("Do() = %+v, want no repositories", got)
		}
	})

	t.Run("репозитории возвращаются в порядке хранилища", func(t *testing.T) {
		store := &fakeRepositoryStore{repositories: []domain.Repository{{Name: "kllr"}, {Name: "devlock"}}}
		uc := NewListRepositoriesUseCase(store)

		got, err := uc.Do(context.Background())
		if err != nil {
			t.Fatalf("Do() error = %v, want nil", err)
		}
		if len(got) != 2 || got[0].Name != "kllr" || got[1].Name != "devlock" {
			t.Errorf("Do() = %+v, want kllr then devlock", got)
		}
	})

	t.Run("ошибка хранилища заворачивается", func(t *testing.T) {
		storeErr := errors.New("disk")
		uc := NewListRepositoriesUseCase(&fakeRepositoryStore{listErr: storeErr})

		_, err := uc.Do(context.Background())
		if !errors.Is(err, storeErr) {
			t.Errorf("Do() error = %v, want wrapped %v", err, storeErr)
		}
	})

	t.Run("отмененный контекст", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		uc := NewListRepositoriesUseCase(&fakeRepositoryStore{})

		_, err := uc.Do(ctx)
		if !errors.Is(err, context.Canceled) {
			t.Errorf("Do() error = %v, want context.Canceled", err)
		}
	})
}

func TestCheckRepositoryUseCase_Do(t *testing.T) {
	t.Run("успех: путь обрезается, запрос идет с сохраненными настройками", func(t *testing.T) {
		client := &fakeGitLabProjects{project: kllrProject()}
		uc := NewCheckRepositoryUseCase(client, &fakeGitLabRepository{settings: gitLabSettingsWithToken(), saved: true})

		got, err := uc.Do(context.Background(), "  /rnd/kllr/ ")
		if err != nil {
			t.Fatalf("Do() error = %v, want nil", err)
		}
		if got != kllrProject() {
			t.Errorf("Do() = %+v, want %+v", got, kllrProject())
		}
		if client.gotPath != "rnd/kllr" {
			t.Errorf("client got path %q, want %q", client.gotPath, "rnd/kllr")
		}
		if want := gitLabSettingsWithToken(); client.got != want {
			t.Errorf("client got settings %+v, want %+v", client.got, want)
		}
	})

	t.Run("пустой путь не доходит до GitLab", func(t *testing.T) {
		client := &fakeGitLabProjects{}
		uc := NewCheckRepositoryUseCase(client, &fakeGitLabRepository{settings: gitLabSettingsWithToken(), saved: true})

		_, err := uc.Do(context.Background(), "   ")
		if !errors.Is(err, domain.ErrEmptyRepoPath) {
			t.Errorf("Do() error = %v, want domain.ErrEmptyRepoPath", err)
		}
		if client.calls != 0 {
			t.Errorf("client called %d times, want 0", client.calls)
		}
	})

	t.Run("неправильный путь не доходит до GitLab", func(t *testing.T) {
		client := &fakeGitLabProjects{}
		uc := NewCheckRepositoryUseCase(client, &fakeGitLabRepository{settings: gitLabSettingsWithToken(), saved: true})

		_, err := uc.Do(context.Background(), "rnd/my kllr")
		if !errors.Is(err, domain.ErrInvalidRepoPath) {
			t.Errorf("Do() error = %v, want domain.ErrInvalidRepoPath", err)
		}
		if client.calls != 0 {
			t.Errorf("client called %d times, want 0", client.calls)
		}
	})

	t.Run("токен не сохранен: запрос не отправляется", func(t *testing.T) {
		client := &fakeGitLabProjects{}
		saved := domain.GitLabSettings{BaseURL: "https://gitlab.example.com"}
		uc := NewCheckRepositoryUseCase(client, &fakeGitLabRepository{settings: saved, saved: true})

		_, err := uc.Do(context.Background(), "rnd/kllr")
		if !errors.Is(err, domain.ErrEmptyToken) {
			t.Errorf("Do() error = %v, want domain.ErrEmptyToken", err)
		}
		if client.calls != 0 {
			t.Errorf("client called %d times, want 0", client.calls)
		}
	})

	t.Run("настройки не сохранены: адреса нет, запрос не отправляется", func(t *testing.T) {
		client := &fakeGitLabProjects{}
		uc := NewCheckRepositoryUseCase(client, &fakeGitLabRepository{})

		_, err := uc.Do(context.Background(), "rnd/kllr")
		if !errors.Is(err, domain.ErrInvalidGitLabURL) {
			t.Errorf("Do() error = %v, want domain.ErrInvalidGitLabURL", err)
		}
		if client.calls != 0 {
			t.Errorf("client called %d times, want 0", client.calls)
		}
	})

	t.Run("ошибка чтения настроек заворачивается", func(t *testing.T) {
		loadErr := errors.New("config")
		uc := NewCheckRepositoryUseCase(&fakeGitLabProjects{}, &fakeGitLabRepository{loadErr: loadErr})

		_, err := uc.Do(context.Background(), "rnd/kllr")
		if !errors.Is(err, loadErr) {
			t.Errorf("Do() error = %v, want wrapped %v", err, loadErr)
		}
	})

	t.Run("репозиторий не найден", func(t *testing.T) {
		client := &fakeGitLabProjects{projectErr: domain.ErrRepositoryNotFound}
		uc := NewCheckRepositoryUseCase(client, &fakeGitLabRepository{settings: gitLabSettingsWithToken(), saved: true})

		_, err := uc.Do(context.Background(), "rnd/kllr")
		if !errors.Is(err, domain.ErrRepositoryNotFound) {
			t.Errorf("Do() error = %v, want domain.ErrRepositoryNotFound", err)
		}
	})

	t.Run("истекшее время ожидания становится ошибкой домена", func(t *testing.T) {
		client := &fakeGitLabProjects{projectErr: context.DeadlineExceeded}
		uc := NewCheckRepositoryUseCase(client, &fakeGitLabRepository{settings: gitLabSettingsWithToken(), saved: true})

		_, err := uc.Do(context.Background(), "rnd/kllr")
		if !errors.Is(err, domain.ErrConnectionTimeout) {
			t.Errorf("Do() error = %v, want domain.ErrConnectionTimeout", err)
		}
	})

	t.Run("отмененный контекст", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		uc := NewCheckRepositoryUseCase(&fakeGitLabProjects{}, &fakeGitLabRepository{settings: gitLabSettingsWithToken(), saved: true})

		_, err := uc.Do(ctx, "rnd/kllr")
		if !errors.Is(err, context.Canceled) {
			t.Errorf("Do() error = %v, want context.Canceled", err)
		}
	})
}

func TestAddRepositoryUseCase_Do(t *testing.T) {
	t.Run("успех: клонируется по адресу из настроек в каталог с именем репозитория", func(t *testing.T) {
		store := &fakeRepositoryStore{}
		client := &fakeGitLabProjects{project: kllrProject()}
		settings := gitLabSettingsWithToken()
		settings.BaseURL = "https://gitlab.example.com/"
		uc := NewAddRepositoryUseCase(client, &fakeGitLabRepository{settings: settings, saved: true}, store)

		got, err := uc.Do(context.Background(), "rnd/kllr")
		if err != nil {
			t.Fatalf("Do() error = %v, want nil", err)
		}
		if got.Name != "kllr" {
			t.Errorf("Do() = %+v, want name %q", got, "kllr")
		}
		want := cloneCall{url: "https://gitlab.example.com/rnd/kllr.git", name: "kllr", token: "glpat-secret"}
		if len(store.clones) != 1 || store.clones[0] != want {
			t.Errorf("cloned %+v, want %+v", store.clones, want)
		}
	})

	t.Run("имя берется из пути, который вернул GitLab", func(t *testing.T) {
		store := &fakeRepositoryStore{}
		client := &fakeGitLabProjects{project: domain.GitLabProject{Path: "rnd/platform/Kllr"}}
		uc := NewAddRepositoryUseCase(client, &fakeGitLabRepository{settings: gitLabSettingsWithToken(), saved: true}, store)

		got, err := uc.Do(context.Background(), " RND/platform/KLLR ")
		if err != nil {
			t.Fatalf("Do() error = %v, want nil", err)
		}
		if got.Name != "Kllr" {
			t.Errorf("Do() = %+v, want name %q", got, "Kllr")
		}
	})

	t.Run("ошибка проверки не клонирует", func(t *testing.T) {
		store := &fakeRepositoryStore{}
		client := &fakeGitLabProjects{projectErr: domain.ErrRepositoryNotFound}
		uc := NewAddRepositoryUseCase(client, &fakeGitLabRepository{settings: gitLabSettingsWithToken(), saved: true}, store)

		_, err := uc.Do(context.Background(), "rnd/kllr")
		if !errors.Is(err, domain.ErrRepositoryNotFound) {
			t.Errorf("Do() error = %v, want domain.ErrRepositoryNotFound", err)
		}
		if len(store.clones) != 0 {
			t.Errorf("cloned %+v, want no clone", store.clones)
		}
	})

	t.Run("репозиторий уже есть в папке", func(t *testing.T) {
		store := &fakeRepositoryStore{repositories: []domain.Repository{{Name: "kllr"}}}
		uc := NewAddRepositoryUseCase(&fakeGitLabProjects{project: kllrProject()}, &fakeGitLabRepository{settings: gitLabSettingsWithToken(), saved: true}, store)

		_, err := uc.Do(context.Background(), "rnd/kllr")
		if !errors.Is(err, domain.ErrRepositoryExists) {
			t.Errorf("Do() error = %v, want domain.ErrRepositoryExists", err)
		}
		if len(store.clones) != 0 {
			t.Errorf("cloned %+v, want no clone", store.clones)
		}
	})

	t.Run("ошибка папки заворачивается", func(t *testing.T) {
		hasErr := errors.New("disk")
		uc := NewAddRepositoryUseCase(&fakeGitLabProjects{project: kllrProject()}, &fakeGitLabRepository{settings: gitLabSettingsWithToken(), saved: true}, &fakeRepositoryStore{hasErr: hasErr})

		_, err := uc.Do(context.Background(), "rnd/kllr")
		if !errors.Is(err, hasErr) {
			t.Errorf("Do() error = %v, want wrapped %v", err, hasErr)
		}
	})

	t.Run("неудачное клонирование", func(t *testing.T) {
		cloneErr := fmt.Errorf("%w: network", domain.ErrRepositoryClone)
		uc := NewAddRepositoryUseCase(&fakeGitLabProjects{project: kllrProject()}, &fakeGitLabRepository{settings: gitLabSettingsWithToken(), saved: true}, &fakeRepositoryStore{cloneErr: cloneErr})

		_, err := uc.Do(context.Background(), "rnd/kllr")
		if !errors.Is(err, domain.ErrRepositoryClone) {
			t.Errorf("Do() error = %v, want domain.ErrRepositoryClone", err)
		}
	})

	t.Run("отмененный контекст", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		uc := NewAddRepositoryUseCase(&fakeGitLabProjects{}, &fakeGitLabRepository{}, &fakeRepositoryStore{})

		_, err := uc.Do(ctx, "rnd/kllr")
		if !errors.Is(err, context.Canceled) {
			t.Errorf("Do() error = %v, want context.Canceled", err)
		}
	})
}

func TestDeleteRepositoryUseCase_Do(t *testing.T) {
	t.Run("успех: хранилищу передается имя репозитория", func(t *testing.T) {
		store := &fakeRepositoryStore{repositories: []domain.Repository{{Name: "kllr"}, {Name: "devlock"}}}
		uc := NewDeleteRepositoryUseCase(store)

		err := uc.Do(context.Background(), "kllr")
		if err != nil {
			t.Fatalf("Do() error = %v, want nil", err)
		}
		if len(store.deletes) != 1 || store.deletes[0] != "kllr" {
			t.Errorf("deleted %v, want [kllr]", store.deletes)
		}
		if len(store.repositories) != 1 || store.repositories[0].Name != "devlock" {
			t.Errorf("repositories left %+v, want only devlock", store.repositories)
		}
	})

	t.Run("ошибка хранилища заворачивается", func(t *testing.T) {
		storeErr := errors.New("disk")
		uc := NewDeleteRepositoryUseCase(&fakeRepositoryStore{deleteErr: storeErr})

		err := uc.Do(context.Background(), "kllr")
		if !errors.Is(err, storeErr) {
			t.Errorf("Do() error = %v, want wrapped %v", err, storeErr)
		}
	})

	t.Run("неудачное удаление — ошибка домена", func(t *testing.T) {
		deleteErr := fmt.Errorf("%w: permission denied", domain.ErrRepositoryDelete)
		uc := NewDeleteRepositoryUseCase(&fakeRepositoryStore{deleteErr: deleteErr})

		err := uc.Do(context.Background(), "kllr")
		if !errors.Is(err, domain.ErrRepositoryDelete) {
			t.Errorf("Do() error = %v, want domain.ErrRepositoryDelete", err)
		}
	})

	t.Run("неправильное имя — ошибка хранилища: сценарий имя не разбирает", func(t *testing.T) {
		deleteErr := fmt.Errorf("%w: %q", domain.ErrInvalidRepoPath, "a/b")
		uc := NewDeleteRepositoryUseCase(&fakeRepositoryStore{deleteErr: deleteErr})

		err := uc.Do(context.Background(), "a/b")
		if !errors.Is(err, domain.ErrInvalidRepoPath) {
			t.Errorf("Do() error = %v, want domain.ErrInvalidRepoPath", err)
		}
	})

	t.Run("отмененный контекст: хранилище не трогается", func(t *testing.T) {
		store := &fakeRepositoryStore{repositories: []domain.Repository{{Name: "kllr"}}}
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		uc := NewDeleteRepositoryUseCase(store)

		err := uc.Do(ctx, "kllr")
		if !errors.Is(err, context.Canceled) {
			t.Errorf("Do() error = %v, want context.Canceled", err)
		}
		if len(store.deletes) != 0 {
			t.Errorf("deleted %v, want nothing", store.deletes)
		}
	})
}

// Удаление в терминах списка (UC-0011): после успешного удаления репозитория нет
// в списке (шаг 6), после неудачного он остается в списке (поток 5а).
func TestDeleteRepositoryUseCase_List(t *testing.T) {
	t.Run("после удаления репозитория нет в списке", func(t *testing.T) {
		store := &fakeRepositoryStore{repositories: []domain.Repository{{Name: "kllr"}, {Name: "devlock"}}}
		ctx := context.Background()

		if err := NewDeleteRepositoryUseCase(store).Do(ctx, "kllr"); err != nil {
			t.Fatalf("Delete.Do() error = %v, want nil", err)
		}
		got, err := NewListRepositoriesUseCase(store).Do(ctx)
		if err != nil {
			t.Fatalf("List.Do() error = %v, want nil", err)
		}
		if len(got) != 1 || got[0].Name != "devlock" {
			t.Errorf("List.Do() = %+v, want only devlock", got)
		}
	})

	t.Run("неудачное удаление: репозиторий остается в списке", func(t *testing.T) {
		deleteErr := fmt.Errorf("%w: permission denied", domain.ErrRepositoryDelete)
		store := &fakeRepositoryStore{
			repositories: []domain.Repository{{Name: "kllr"}, {Name: "devlock"}},
			deleteErr:    deleteErr,
		}
		ctx := context.Background()

		if err := NewDeleteRepositoryUseCase(store).Do(ctx, "kllr"); !errors.Is(err, domain.ErrRepositoryDelete) {
			t.Fatalf("Delete.Do() error = %v, want domain.ErrRepositoryDelete", err)
		}
		got, err := NewListRepositoriesUseCase(store).Do(ctx)
		if err != nil {
			t.Fatalf("List.Do() error = %v, want nil", err)
		}
		if len(got) != 2 || got[0].Name != "kllr" || got[1].Name != "devlock" {
			t.Errorf("List.Do() = %+v, want kllr then devlock", got)
		}
	})
}
