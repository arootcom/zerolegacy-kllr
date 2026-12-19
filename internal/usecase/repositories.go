package usecase

import (
	"context"
	"fmt"

	"github.com/arootcom/zerolegacy-kllr/internal/domain"
)

// RepositoryStore — папка с клонами репозиториев пользователя (порт).
type RepositoryStore interface {
	// List возвращает репозитории, которые есть в папке, по именам в алфавитном порядке.
	List(ctx context.Context) ([]domain.Repository, error)
	// Has сообщает, есть ли в папке репозиторий с именем name.
	Has(ctx context.Context, name string) (bool, error)
	// Clone клонирует репозиторий по адресу url в каталог name, передавая токен Git
	// для доступа по HTTPS. Репозитория с именем name в папке нет.
	Clone(ctx context.Context, url, name, token string) error
	// Delete удаляет каталог клона name из папки целиком (UC-0011).
	Delete(ctx context.Context, name string) error
}

// GitLabProjects — шлюз к данным проектов GitLab (порт).
type GitLabProjects interface {
	// Project возвращает данные проекта по его пути или domain.ErrRepositoryNotFound.
	Project(ctx context.Context, settings domain.GitLabSettings, path string) (domain.GitLabProject, error)
}

// ListRepositoriesUseCase возвращает репозитории из папки (UC-0010).
type ListRepositoriesUseCase struct {
	store RepositoryStore
}

// NewListRepositoriesUseCase создает сценарий чтения списка репозиториев.
func NewListRepositoriesUseCase(store RepositoryStore) *ListRepositoriesUseCase {
	return &ListRepositoriesUseCase{store: store}
}

// Do возвращает репозитории папки в порядке хранилища — по именам; пока папка пуста —
// пустой список.
func (uc *ListRepositoriesUseCase) Do(ctx context.Context) ([]domain.Repository, error) {
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("list repositories: %w", err)
	}

	repositories, err := uc.store.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list repositories: %w", err)
	}
	return repositories, nil
}

// repositoryTimeout — сколько ждать GitLab при проверке репозитория.
const repositoryTimeout = connectionTimeout

// CheckRepositoryUseCase проверяет путь репозитория и спрашивает GitLab о проекте (UC-0010).
type CheckRepositoryUseCase struct {
	gitlab   GitLabProjects
	settings GitLabSettingsRepository
}

// NewCheckRepositoryUseCase создает сценарий проверки репозитория: gitlab отвечает за
// данные проекта, settings — сохраненные настройки GitLab.
func NewCheckRepositoryUseCase(gitlab GitLabProjects, settings GitLabSettingsRepository) *CheckRepositoryUseCase {
	return &CheckRepositoryUseCase{gitlab: gitlab, settings: settings}
}

// Do возвращает данные проекта GitLab по введенному пути. Пустой и неправильный путь —
// domain.ErrEmptyRepoPath и domain.ErrInvalidRepoPath; пока токен не сохранен —
// domain.ErrEmptyToken; репозитория нет или нет доступа — domain.ErrRepositoryNotFound.
func (uc *CheckRepositoryUseCase) Do(ctx context.Context, rawPath string) (domain.GitLabProject, error) {
	project, _, err := uc.lookup(ctx, rawPath)
	return project, err
}

// lookup читает сохраненные настройки GitLab, проверяет путь и запрашивает проект.
// Возвращает проект и настройки, с которыми к нему обращались: они нужны для клонирования.
func (uc *CheckRepositoryUseCase) lookup(ctx context.Context, rawPath string) (domain.GitLabProject, domain.GitLabSettings, error) {
	const action = "check repository"
	if err := ctx.Err(); err != nil {
		return domain.GitLabProject{}, domain.GitLabSettings{}, fmt.Errorf("%s: %w", action, err)
	}

	path, err := domain.ParseRepoPath(rawPath)
	if err != nil {
		return domain.GitLabProject{}, domain.GitLabSettings{}, fmt.Errorf("%s: %w", action, err)
	}

	settings, err := NewGetGitLabSettingsUseCase(uc.settings).Do(ctx)
	if err != nil {
		return domain.GitLabProject{}, domain.GitLabSettings{}, fmt.Errorf("%s: %w", action, err)
	}
	if err := settings.Validate(); err != nil {
		return domain.GitLabProject{}, domain.GitLabSettings{}, fmt.Errorf("%s: %w", action, err)
	}

	requestCtx, cancel := context.WithTimeout(ctx, repositoryTimeout)
	defer cancel()
	project, err := uc.gitlab.Project(requestCtx, settings, path)
	if err != nil {
		return domain.GitLabProject{}, domain.GitLabSettings{}, requestError(action, err)
	}
	return project, settings, nil
}

// AddRepositoryUseCase проверяет репозиторий и клонирует его в папку (UC-0010).
type AddRepositoryUseCase struct {
	check *CheckRepositoryUseCase
	store RepositoryStore
}

// NewAddRepositoryUseCase создает сценарий добавления репозитория.
func NewAddRepositoryUseCase(gitlab GitLabProjects, settings GitLabSettingsRepository, store RepositoryStore) *AddRepositoryUseCase {
	return &AddRepositoryUseCase{
		check: NewCheckRepositoryUseCase(gitlab, settings),
		store: store,
	}
}

// Do клонирует репозиторий в каталог с его именем и возвращает добавленный репозиторий.
// Ошибки проверки — как у CheckRepositoryUseCase; репозиторий уже есть в папке —
// domain.ErrRepositoryExists; клонирование не удалось — domain.ErrRepositoryClone.
func (uc *AddRepositoryUseCase) Do(ctx context.Context, rawPath string) (domain.Repository, error) {
	project, settings, err := uc.check.lookup(ctx, rawPath)
	if err != nil {
		return domain.Repository{}, err
	}

	const action = "add repository"
	if err := ctx.Err(); err != nil {
		return domain.Repository{}, fmt.Errorf("%s: %w", action, err)
	}
	exists, err := uc.store.Has(ctx, project.Name())
	if err != nil {
		return domain.Repository{}, fmt.Errorf("%s: %w", action, err)
	}
	if exists {
		return domain.Repository{}, fmt.Errorf("%s: %w", action, domain.ErrRepositoryExists)
	}

	err = uc.store.Clone(ctx, domain.RepoURL(settings.BaseURL, project.Path), project.Name(), settings.Token)
	if err != nil {
		return domain.Repository{}, fmt.Errorf("%s: %w", action, err)
	}
	return domain.Repository{Name: project.Name()}, nil
}

// DeleteRepositoryUseCase удаляет клон репозитория из папки (UC-0011).
type DeleteRepositoryUseCase struct {
	store RepositoryStore
}

// NewDeleteRepositoryUseCase создает сценарий удаления репозитория.
func NewDeleteRepositoryUseCase(store RepositoryStore) *DeleteRepositoryUseCase {
	return &DeleteRepositoryUseCase{store: store}
}

// Do удаляет каталог клона с именем name вместе с его содержимым. Имя — один элемент
// пути, иначе domain.ErrInvalidRepoPath; удалить не удалось — domain.ErrRepositoryDelete.
// Отмены нет: удаление нельзя прервать, поэтому контекст проверяется только до него.
func (uc *DeleteRepositoryUseCase) Do(ctx context.Context, name string) error {
	const action = "delete repository"
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("%s: %w", action, err)
	}
	if err := uc.store.Delete(ctx, name); err != nil {
		return fmt.Errorf("%s: %w", action, err)
	}
	return nil
}
