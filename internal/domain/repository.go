package domain

import (
	"errors"
	"net/url"
	"strings"
	"unicode"
)

// Repository — репозиторий пользователя на панели управления (UC-0010): клон
// хранилища GitLab в папке repos. Имя репозитория — последняя часть его пути в GitLab
// (rnd/kllr → kllr); так же называется каталог клона.
type Repository struct {
	Name string
}

// GitLabProject — данные проекта GitLab, как их описывает API.
type GitLabProject struct {
	Path          string // путь с группами, например rnd/kllr
	DefaultBranch string // ветка по умолчанию; у пустого репозитория пустая
}

// Name возвращает имя репозитория — последнюю часть пути в GitLab.
func (p GitLabProject) Name() string {
	return RepoName(p.Path)
}

var (
	// ErrEmptyRepoPath возвращается, когда путь к репозиторию не заполнен.
	ErrEmptyRepoPath = errors.New("repository path is empty")

	// ErrInvalidRepoPath возвращается, когда путь не похож на путь проекта GitLab.
	ErrInvalidRepoPath = errors.New("repository path is invalid")

	// ErrRepositoryNotFound возвращается, когда GitLab не нашел репозиторий по пути или
	// токен не дает доступа к нему: для пользователя эти случаи неразличимы.
	ErrRepositoryNotFound = errors.New("repository not found")

	// ErrRepositoryExists возвращается, когда репозиторий с таким именем уже есть в папке.
	ErrRepositoryExists = errors.New("repository already exists")

	// ErrRepositoryDirectoryTaken возвращается, когда в папке уже есть непустой каталог
	// с именем репозитория, но это не репозиторий.
	ErrRepositoryDirectoryTaken = errors.New("repository directory is already taken")

	// ErrRepositoryClone возвращается, когда клонирование не удалось.
	ErrRepositoryClone = errors.New("repository clone failed")

	// ErrRepositoryDelete возвращается, когда удалить клон из папки не удалось (UC-0011).
	ErrRepositoryDelete = errors.New("repository delete failed")
)

// ParseRepoPath проверяет путь проекта в GitLab, например rnd/kllr: части пути разделены
// «/» и состоят из букв, цифр, «.», «-» и «_». Пробелы по краям и крайние слэши
// отбрасываются. Пустой путь — ErrEmptyRepoPath, неправильный — ErrInvalidRepoPath.
func ParseRepoPath(raw string) (string, error) {
	path := strings.Trim(strings.TrimSpace(raw), "/")
	if path == "" {
		return "", ErrEmptyRepoPath
	}
	for _, part := range strings.Split(path, "/") {
		if part == "" || part == "." || part == ".." || !validRepoPathPart(part) {
			return "", ErrInvalidRepoPath
		}
	}
	return path, nil
}

// validRepoPathPart сообщает, что часть пути состоит только из символов, разрешенных
// в именах проектов GitLab и безопасных в адресе и имени каталога.
func validRepoPathPart(part string) bool {
	for _, r := range part {
		switch {
		case unicode.IsLetter(r), unicode.IsDigit(r), r == '.', r == '-', r == '_':
		default:
			return false
		}
	}
	return true
}

// RepoName возвращает последнюю часть пути — имя репозитория.
func RepoName(path string) string {
	path = strings.Trim(path, "/")
	if i := strings.LastIndex(path, "/"); i >= 0 {
		return path[i+1:]
	}
	return path
}

// RepoURL строит адрес клона по HTTPS: базовый адрес GitLab, путь проекта и «.git».
// Части пути экранируются, поэтому адрес остается верным для имен с буквами вне ASCII.
func RepoURL(baseURL, path string) string {
	parts := strings.Split(path, "/")
	for i, part := range parts {
		parts[i] = url.PathEscape(part)
	}
	return strings.TrimRight(baseURL, "/") + "/" + strings.Join(parts, "/") + ".git"
}

// RepoAPIPath возвращает путь запроса к проекту в API GitLab: путь проекта кодируется
// как один элемент адреса.
func RepoAPIPath(path string) string {
	return "/api/v4/projects/" + url.PathEscape(path)
}
