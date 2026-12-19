// Package repos хранит клоны репозиториев пользователя в папке, клонирует и удаляет их
// (ADR-0005).
package repos

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/arootcom/zerolegacy-kllr/internal/domain"
	"github.com/arootcom/zerolegacy-kllr/internal/infrastructure/sigchld"
	"github.com/arootcom/zerolegacy-kllr/internal/usecase"
)

const (
	// tokenEnv — переменная окружения, из которой помощник учётных данных git берет
	// токен. Токен уходит в git через окружение, а не через аргументы команды.
	tokenEnv = "KLLR_GIT_TOKEN"

	// credentialHelper — одноразовый помощник учётных данных: git берет из него логин и
	// токен для доступа по HTTPS. Адрес источника в клоне остается без токена.
	credentialHelper = `!f() { echo username=oauth2; echo "password=$KLLR_GIT_TOKEN"; }; f`

	// maxGitOutput — сколько байтов вывода git помнить: прогресс бывает длинным, а для
	// пояснения ошибки нужна только последняя строка.
	maxGitOutput = 16 << 10

	// maxDetailRunes — предел пояснения: одна строка в окне.
	maxDetailRunes = 200

	// killWait — сколько ждать закрытия каналов вывода git после отмены.
	killWait = 2 * time.Second
)

var _ usecase.RepositoryStore = (*Store)(nil)

// Store — папка с клонами репозиториев: в подкаталоге с именем репозитория лежит клон.
type Store struct {
	dir      string              // папка с клонами
	git      string              // программа git
	mu       sync.Mutex          // защищает deleting
	deleting map[string]struct{} // имена репозиториев, клоны которых удаляются
}

// New создает папку с клонами по пути dir. Диск не затрагивается: каталог появится
// при первом клонировании.
func New(dir string) *Store {
	return &Store{dir: dir, git: "git", deleting: map[string]struct{}{}}
}

// Dir возвращает путь папки с клонами.
func (s *Store) Dir() string {
	return s.dir
}

// List возвращает подкаталоги папки с репозиторием Git внутри — по именам, в алфавитном
// порядке. Пока папки нет — пустой список.
func (s *Store) List(ctx context.Context) ([]domain.Repository, error) {
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("list repositories: %w", err)
	}

	entries, err := os.ReadDir(s.dir)
	if errors.Is(err, fs.ErrNotExist) {
		return []domain.Repository{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("list repositories: %w", err)
	}

	var repositories []domain.Repository
	for _, entry := range entries {
		// os.ReadDir возвращает записи по именам, поэтому список уже в алфавитном порядке.
		if !entry.IsDir() {
			continue
		}
		ok, err := isRepository(filepath.Join(s.dir, entry.Name()))
		if err != nil {
			return nil, fmt.Errorf("list repositories: %w", err)
		}
		if ok {
			repositories = append(repositories, domain.Repository{Name: entry.Name()})
		}
	}
	return repositories, nil
}

// Has сообщает, есть ли в папке репозиторий с именем name.
func (s *Store) Has(ctx context.Context, name string) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, fmt.Errorf("check repository: %w", err)
	}

	dir, err := s.repositoryDir(name)
	if err != nil {
		return false, fmt.Errorf("check repository: %w", err)
	}
	// Пока клон удаляется, имя считается занятым — даже когда .git уже удален: без этого
	// добавление начало бы писать в каталог, который удаление собирается убрать (UC-0011).
	if s.isDeleting(name) {
		return true, nil
	}
	ok, err := isRepository(dir)
	if err != nil {
		return false, fmt.Errorf("check repository: %w", err)
	}
	return ok, nil
}

// Clone клонирует репозиторий по адресу url в каталог name, передавая токен git через
// помощника учётных данных. Если команда не удалась или была отменена, каталог, который
// она создала, удаляется; непустой каталог, существовавший до команды, не трогается.
func (s *Store) Clone(ctx context.Context, url, name, token string) error {
	dir, err := s.repositoryDir(name)
	if err != nil {
		return fmt.Errorf("clone repository: %w", err)
	}

	// Пока клон удаляется, имя занято — и после удаления .git, когда каталог еще пуст
	// и git clone согласился бы в него писать (UC-0011).
	if s.isDeleting(name) {
		return fmt.Errorf("clone repository: %w", domain.ErrRepositoryExists)
	}

	free, err := dirEmpty(dir)
	if err != nil {
		return fmt.Errorf("clone repository: %w", err)
	}
	if !free {
		return &domain.DetailError{
			Err:    fmt.Errorf("clone repository: %w", domain.ErrRepositoryDirectoryTaken),
			Detail: "в папке уже есть непустой каталог с таким именем",
		}
	}

	git, err := exec.LookPath(s.git)
	if err != nil {
		return gitUnavailableError()
	}
	// К этому моменту Qt мог поставить на SIGCHLD свой обработчик, с которым не
	// дождаться завершения git (ADR-0006).
	if err := sigchld.Restore(); err != nil {
		return fmt.Errorf("clone repository: %w", err)
	}

	// Первая настройка сбрасывает помощников из системы, вторая задает своего.
	cmd := exec.CommandContext(ctx, git,
		"-c", "credential.helper=",
		"-c", "credential.helper="+credentialHelper,
		"clone", "--quiet", "--", url, dir,
	)
	// git запускает сыновние процессы — git-remote-https, index-pack. Отмена останавливает
	// всю группу: убитый один git оставил бы их ждать ответа сервера, держа каналы вывода.
	setProcessGroup(cmd)
	cmd.Cancel = func() error { return killGroup(cmd) }
	// Страховка на случай, когда группа не остановилась: не ждать каналы вывода дольше.
	cmd.WaitDelay = killWait
	// Без сохраненного пароля git стал бы спрашивать его; в приложении спросить некому.
	var output tailBuffer
	output.limit = maxGitOutput
	cmd.Stdout = &output
	cmd.Stderr = &output
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0", tokenEnv+"="+token)

	if err := cmd.Run(); err != nil {
		return s.failed(ctx, dir, err, output.bytes())
	}
	return nil
}

// failed оформляет неудачный запуск git. Отмена остается ошибкой контекста, остальное —
// domain.ErrRepositoryClone с пояснением; каталог, созданный командой, удаляется.
func (s *Store) failed(ctx context.Context, dir string, runErr error, output []byte) error {
	err := cloneError(ctx, runErr, output)
	if removeErr := os.RemoveAll(dir); removeErr != nil {
		return errors.Join(err, fmt.Errorf("clone repository: remove incomplete clone: %w", removeErr))
	}
	return err
}

// cloneError превращает ошибку запуска git в ошибку домена: отмененный контекст остается
// ошибкой контекста, остальное — domain.ErrRepositoryClone с последней строкой вывода.
func cloneError(ctx context.Context, runErr error, output []byte) error {
	if ctxErr := ctx.Err(); ctxErr != nil {
		return fmt.Errorf("clone repository: %w", ctxErr)
	}
	return &domain.DetailError{
		Err:    fmt.Errorf("clone repository: %w: %v", domain.ErrRepositoryClone, runErr),
		Detail: lastLine(output),
	}
}

// gitUnavailableError сообщает, что программа git не найдена и клонировать нечем.
func gitUnavailableError() error {
	return &domain.DetailError{
		Err:    fmt.Errorf("clone repository: %w", domain.ErrRepositoryClone),
		Detail: "в образе нет программы git",
	}
}

// lastLine возвращает последнюю непустую строку вывода, обрезанную до maxDetailRunes:
// git печатает причину ошибки в конце.
func lastLine(output []byte) string {
	lines := strings.Split(strings.TrimSpace(string(output)), "\n")
	detail := strings.TrimSpace(lines[len(lines)-1])
	if runes := []rune(detail); len(runes) > maxDetailRunes {
		return string(runes[:maxDetailRunes])
	}
	return detail
}

// Delete удаляет каталог клона name из папки целиком (UC-0011). Записи клона удаляются
// по одной, а .git — последним: пока .git на месте, каталог остается репозиторием —
// виден в списке и удаляется повторно, если удаление прервалось закрытием приложения
// или ошибкой. Каталога нет — нечего удалять; файл или ссылка с именем репозитория
// не трогаются. Удаление идет средствами os, без процесса: sigchld.Restore не нужен.
func (s *Store) Delete(ctx context.Context, name string) error {
	const action = "delete repository"
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("%s: %w", action, err)
	}

	dir, err := s.repositoryDir(name)
	if err != nil {
		return fmt.Errorf("%s: %w", action, err)
	}

	// Lstat, а не Stat: ссылка с именем репозитория не должна привести в чужой каталог.
	info, err := os.Lstat(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return deleteError(err)
	}
	if !info.IsDir() {
		return deleteError(errors.New(name + " is not a directory"))
	}

	// Пока клон удаляется, имя занято: Has отвечает «есть», а Clone отказывает (UC-0011).
	s.markDeleting(name)
	defer s.unmarkDeleting(name)

	if err := removeClone(dir, os.RemoveAll); err != nil {
		return deleteError(err)
	}
	return nil
}

// deleteError оформляет неудачное удаление: domain.ErrRepositoryDelete с причиной.
// Пользователь видит общее сообщение, причина остается в ошибке.
func deleteError(cause error) error {
	return fmt.Errorf("delete repository: %w: %v", domain.ErrRepositoryDelete, cause)
}

// removeClone удаляет содержимое каталога клона, а затем сам каталог — по одной записи
// через remove; .git удаляется последним, и на первой ошибке удаление останавливается.
// Поэтому после ошибки до .git каталог остается репозиторием (UC-0011, поток 5б);
// os.RemoveAll убрал бы записи в порядке файловой системы и продолжил бы после ошибки.
func removeClone(dir string, remove func(string) error) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if entry.Name() == ".git" {
			continue
		}
		if err := remove(filepath.Join(dir, entry.Name())); err != nil {
			return err
		}
	}
	if err := remove(filepath.Join(dir, ".git")); err != nil {
		return err
	}
	// Сам каталог — последним. К этому моменту он пуст; remove сносит и то, что в него
	// успели записать извне, например из терминала.
	return remove(dir)
}

// markDeleting помечает имя репозитория как удаляемое, а unmarkDeleting снимает пометку.
func (s *Store) markDeleting(name string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.deleting[name] = struct{}{}
}

func (s *Store) unmarkDeleting(name string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.deleting, name)
}

// isDeleting сообщает, что клон с именем name удаляется.
func (s *Store) isDeleting(name string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.deleting[name]
	return ok
}

// repositoryDir возвращает каталог клона. Имя должно быть одним элементом пути, чтобы
// клон не оказался за пределами папки.
func (s *Store) repositoryDir(name string) (string, error) {
	if name == "" || name == "." || name == ".." || strings.ContainsAny(name, `/\`) {
		return "", fmt.Errorf("%w: %q", domain.ErrInvalidRepoPath, name)
	}
	return filepath.Join(s.dir, name), nil
}

// isRepository сообщает, что в каталоге лежит репозиторий: .git — каталог обычного клона
// или файл подмодуля.
func isRepository(dir string) (bool, error) {
	_, err := os.Stat(filepath.Join(dir, ".git"))
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

// dirEmpty сообщает, что каталога нет или он пуст: в такой каталог git может клонировать,
// и его можно удалить при неудаче.
func dirEmpty(dir string) (bool, error) {
	entries, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return true, nil
	}
	if err != nil {
		return false, err
	}
	return len(entries) == 0, nil
}

// tailBuffer — буфер, который помнит только последние limit байтов.
type tailBuffer struct {
	buf   bytes.Buffer
	limit int
}

func (b *tailBuffer) Write(p []byte) (int, error) {
	keep := len(p)
	if keep > b.limit {
		keep = b.limit
	}
	b.buf.Write(p[len(p)-keep:])
	if over := b.buf.Len() - b.limit; over > 0 {
		b.buf.Next(over)
	}
	return len(p), nil
}

func (b *tailBuffer) bytes() []byte {
	return b.buf.Bytes()
}
