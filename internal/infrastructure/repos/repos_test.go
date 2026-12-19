package repos

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/arootcom/zerolegacy-kllr/internal/domain"
)

// requireGit пропускает тест, если в системе нет git: клонирование проверяется настоящим git.
func requireGit(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
}

// gitRun запускает git в каталоге dir и падает, если команда не удалась.
func gitRun(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
	}
	return string(out)
}

// sourceURL создает локальный репозиторий с одним коммитом и возвращает его адрес file://.
func sourceURL(t *testing.T) string {
	t.Helper()
	requireGit(t)

	root := t.TempDir()
	work := filepath.Join(root, "work")
	if err := os.MkdirAll(work, 0o700); err != nil {
		t.Fatalf("create work directory: %v", err)
	}
	gitRun(t, work, "init", "-q", "-b", "main")
	if err := os.WriteFile(filepath.Join(work, "README.md"), []byte("# source\n"), 0o600); err != nil {
		t.Fatalf("write README.md: %v", err)
	}
	gitRun(t, work, "add", ".")
	gitRun(t, work, "-c", "user.name=test", "-c", "user.email=test@example.invalid", "commit", "-qm", "init")

	bare := filepath.Join(root, "source.git")
	gitRun(t, root, "clone", "-q", "--bare", work, bare)
	return "file://" + bare
}

// makeDirectory создает каталог и, если задан file, кладет в него этот файл.
func makeDirectory(t *testing.T, dir string, file string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatalf("create directory %s: %v", dir, err)
	}
	if file != "" {
		if err := os.WriteFile(filepath.Join(dir, file), []byte("x"), 0o600); err != nil {
			t.Fatalf("write %s: %v", file, err)
		}
	}
}

// makeClone создает в папке dir каталог name, похожий на клон: .git и рабочие файлы.
// Возвращает путь каталога.
func makeClone(t *testing.T, dir, name string) string {
	t.Helper()
	clone := filepath.Join(dir, name)
	makeDirectory(t, filepath.Join(clone, ".git", "objects"), "pack-1.pack")
	makeDirectory(t, filepath.Join(clone, "src"), "main.go")
	makeDirectory(t, clone, "README.md")
	return clone
}

// makeSymlink создает ссылку target по пути link или пропускает тест, если ссылки
// в системе нет.
func makeSymlink(t *testing.T, target, link string) {
	t.Helper()
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("symlinks are not available: %v", err)
	}
}

func repositoryNames(repositories []domain.Repository) []string {
	names := make([]string, len(repositories))
	for i, repository := range repositories {
		names[i] = repository.Name
	}
	return names
}

// listRepositories читает список папки и падает, если прочитать его не удалось.
func listRepositories(t *testing.T, store *Store) []domain.Repository {
	t.Helper()
	repositories, err := store.List(context.Background())
	if err != nil {
		t.Fatalf("List() error = %v, want nil", err)
	}
	return repositories
}

// exists сообщает, что путь существует; проверка через Lstat, чтобы ссылка
// считалась существующей.
func exists(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}

// gone сообщает, что пути нет.
func gone(path string) bool {
	_, err := os.Lstat(path)
	return errors.Is(err, os.ErrNotExist)
}

// removeRecorder — функция удаления для теста removeClone: запоминает имена удаленных
// записей в порядке вызовов и падает на записи с именем failAt, ничего не удаляя.
type removeRecorder struct {
	failAt string
	calls  []string
}

func (r *removeRecorder) remove(path string) error {
	name := filepath.Base(path)
	if name == r.failAt {
		return errors.New("remove failed: " + name)
	}
	r.calls = append(r.calls, name)
	return os.RemoveAll(path)
}

func TestStore_List(t *testing.T) {
	ctx := context.Background()

	t.Run("папки еще нет: пустой список без ошибки", func(t *testing.T) {
		got, err := New(filepath.Join(t.TempDir(), "repos")).List(ctx)
		if err != nil {
			t.Fatalf("List() error = %v, want nil", err)
		}
		if len(got) != 0 {
			t.Errorf("List() = %+v, want no repositories", got)
		}
	})

	t.Run("репозиторий — каталог с .git: каталогом или файлом", func(t *testing.T) {
		dir := t.TempDir()
		makeDirectory(t, filepath.Join(dir, "clone", ".git"), "")
		makeDirectory(t, filepath.Join(dir, "linked"), ".git")
		makeDirectory(t, filepath.Join(dir, "plain"), "notes.txt")
		if err := os.WriteFile(filepath.Join(dir, "file.git"), nil, 0o600); err != nil {
			t.Fatalf("create file: %v", err)
		}

		got, err := New(dir).List(ctx)
		if err != nil {
			t.Fatalf("List() error = %v, want nil", err)
		}
		if names := repositoryNames(got); strings.Join(names, ",") != "clone,linked" {
			t.Errorf("List() = %v, want [clone linked]", names)
		}
	})

	t.Run("репозитории идут по именам в алфавитном порядке", func(t *testing.T) {
		dir := t.TempDir()
		for _, name := range []string{"kllr", "devlock", "ade"} {
			makeDirectory(t, filepath.Join(dir, name, ".git"), "")
		}

		got, err := New(dir).List(ctx)
		if err != nil {
			t.Fatalf("List() error = %v, want nil", err)
		}
		if names := repositoryNames(got); strings.Join(names, ",") != "ade,devlock,kllr" {
			t.Errorf("List() = %v, want [ade devlock kllr]", names)
		}
	})

	t.Run("отмененный контекст", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		_, err := New(t.TempDir()).List(ctx)
		if !errors.Is(err, context.Canceled) {
			t.Errorf("List() error = %v, want context.Canceled", err)
		}
	})
}

func TestStore_Has(t *testing.T) {
	dir := t.TempDir()
	makeDirectory(t, filepath.Join(dir, "kllr", ".git"), "")
	makeDirectory(t, filepath.Join(dir, "notes"), "notes.txt")
	store := New(dir)

	cases := []struct {
		name string
		want bool
	}{
		{"kllr", true},
		{"notes", false},
		{"missing", false},
	}
	for _, tc := range cases {
		got, err := store.Has(context.Background(), tc.name)
		if err != nil {
			t.Fatalf("Has(%q) error = %v, want nil", tc.name, err)
		}
		if got != tc.want {
			t.Errorf("Has(%q) = %v, want %v", tc.name, got, tc.want)
		}
	}

	t.Run("имя вне папки недопустимо", func(t *testing.T) {
		if _, err := store.Has(context.Background(), "../kllr"); !errors.Is(err, domain.ErrInvalidRepoPath) {
			t.Errorf("Has(%q) error = %v, want domain.ErrInvalidRepoPath", "../kllr", err)
		}
	})
}

func TestStore_Clone(t *testing.T) {
	t.Run("успех: клон с историей, адрес источника без токена", func(t *testing.T) {
		url := sourceURL(t)
		dir := filepath.Join(t.TempDir(), "repos")
		store := New(dir)

		if err := store.Clone(context.Background(), url, "source", "glpat-secret"); err != nil {
			t.Fatalf("Clone() error = %v, want nil", err)
		}

		clone := filepath.Join(dir, "source")
		if data, err := os.ReadFile(filepath.Join(clone, "README.md")); err != nil || string(data) != "# source\n" {
			t.Errorf("README.md = %q, %v, want the committed file", data, err)
		}
		if log := gitRun(t, clone, "log", "--oneline"); strings.Count(log, "\n") != 1 {
			t.Errorf("history = %q, want one commit", log)
		}
		if remote := strings.TrimSpace(gitRun(t, clone, "remote", "get-url", "origin")); remote != url {
			t.Errorf("origin = %q, want %q", remote, url)
		}
		config, err := os.ReadFile(filepath.Join(clone, ".git", "config"))
		if err != nil {
			t.Fatalf("read .git/config: %v", err)
		}
		if strings.Contains(string(config), "glpat-secret") {
			t.Errorf(".git/config keeps the token:\n%s", config)
		}

		has, err := store.Has(context.Background(), "source")
		if err != nil || !has {
			t.Errorf("Has(%q) = %v, %v, want true, nil", "source", has, err)
		}
	})

	t.Run("неудачное клонирование: каталог удаляется, пояснение из вывода git", func(t *testing.T) {
		dir := filepath.Join(t.TempDir(), "repos")
		store := New(dir)

		err := store.Clone(context.Background(), "file:///nonexistent/repository.git", "missing", "glpat-secret")
		if !errors.Is(err, domain.ErrRepositoryClone) {
			t.Fatalf("Clone() error = %v, want domain.ErrRepositoryClone", err)
		}
		var detailErr *domain.DetailError
		if !errors.As(err, &detailErr) || detailErr.Detail == "" {
			t.Errorf("Clone() error = %v, want DetailError with detail", err)
		}
		if _, statErr := os.Stat(filepath.Join(dir, "missing")); !errors.Is(statErr, os.ErrNotExist) {
			t.Errorf("incomplete clone directory is left behind: %v", statErr)
		}
	})

	t.Run("непустой каталог с именем репозитория уже есть: он не трогается", func(t *testing.T) {
		dir := filepath.Join(t.TempDir(), "repos")
		makeDirectory(t, filepath.Join(dir, "source"), "notes.txt")
		store := New(dir)

		err := store.Clone(context.Background(), sourceURL(t), "source", "glpat-secret")
		if !errors.Is(err, domain.ErrRepositoryDirectoryTaken) {
			t.Fatalf("Clone() error = %v, want domain.ErrRepositoryDirectoryTaken", err)
		}
		if _, statErr := os.Stat(filepath.Join(dir, "source", "notes.txt")); statErr != nil {
			t.Errorf("existing file is gone: %v", statErr)
		}
	})

	t.Run("отмененный контекст: ошибка контекста, каталога нет", func(t *testing.T) {
		requireGit(t)
		dir := filepath.Join(t.TempDir(), "repos")
		store := New(dir)
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		err := store.Clone(ctx, sourceURL(t), "source", "glpat-secret")
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("Clone() error = %v, want context.Canceled", err)
		}
		if _, statErr := os.Stat(filepath.Join(dir, "source")); !errors.Is(statErr, os.ErrNotExist) {
			t.Errorf("cancelled clone left a directory: %v", statErr)
		}
	})

	t.Run("имя вне папки недопустимо", func(t *testing.T) {
		root := t.TempDir()
		store := New(filepath.Join(root, "repos"))

		err := store.Clone(context.Background(), sourceURL(t), "..", "glpat-secret")
		if !errors.Is(err, domain.ErrInvalidRepoPath) {
			t.Fatalf("Clone() error = %v, want domain.ErrInvalidRepoPath", err)
		}
		entries, readErr := os.ReadDir(root)
		if readErr != nil || len(entries) != 0 {
			t.Errorf("root contains %d entries (%v), want none", len(entries), readErr)
		}
	})

	t.Run("без git клонирование недоступно", func(t *testing.T) {
		dir := filepath.Join(t.TempDir(), "repos")
		store := New(dir)
		store.git = filepath.Join(t.TempDir(), "no-such-git")

		err := store.Clone(context.Background(), sourceURL(t), "source", "glpat-secret")
		if !errors.Is(err, domain.ErrRepositoryClone) {
			t.Fatalf("Clone() error = %v, want domain.ErrRepositoryClone", err)
		}
		var detailErr *domain.DetailError
		if !errors.As(err, &detailErr) || detailErr.Detail == "" {
			t.Errorf("Clone() error = %v, want DetailError with detail", err)
		}
	})
}

func TestStore_Delete(t *testing.T) {
	ctx := context.Background()

	t.Run("успех: клон удаляется целиком, папка и соседние репозитории остаются", func(t *testing.T) {
		dir := filepath.Join(t.TempDir(), "repos")
		clone := makeClone(t, dir, "kllr")
		makeClone(t, dir, "devlock")
		store := New(dir)

		if err := store.Delete(ctx, "kllr"); err != nil {
			t.Fatalf("Delete() error = %v, want nil", err)
		}

		if !gone(clone) {
			t.Errorf("clone directory %s is left behind", clone)
		}
		if !exists(filepath.Join(dir, "devlock", ".git")) {
			t.Errorf("neighboring repository is gone")
		}
		if names := repositoryNames(listRepositories(t, store)); strings.Join(names, ",") != "devlock" {
			t.Errorf("List() = %v, want [devlock]", names)
		}
		if has, err := store.Has(ctx, "kllr"); err != nil || has {
			t.Errorf(`Has("kllr") = %v, %v, want false, nil`, has, err)
		}
	})

	t.Run("настоящий клон удаляется вместе с .git", func(t *testing.T) {
		requireGit(t)
		dir := filepath.Join(t.TempDir(), "repos")
		store := New(dir)
		if err := store.Clone(ctx, sourceURL(t), "source", "glpat-secret"); err != nil {
			t.Fatalf("Clone() error = %v", err)
		}

		if err := store.Delete(ctx, "source"); err != nil {
			t.Fatalf("Delete() error = %v, want nil", err)
		}

		if !gone(filepath.Join(dir, "source")) {
			t.Errorf("clone directory is left behind")
		}
		if names := repositoryNames(listRepositories(t, store)); len(names) != 0 {
			t.Errorf("List() = %v, want no repositories", names)
		}
	})

	t.Run("каталога нет: нечего удалять, диск не тронут", func(t *testing.T) {
		dir := filepath.Join(t.TempDir(), "repos")
		store := New(dir)

		if err := store.Delete(ctx, "missing"); err != nil {
			t.Fatalf("Delete() error = %v, want nil", err)
		}

		if exists(dir) {
			t.Errorf("Delete() created the folder %s", dir)
		}
	})

	t.Run("имя вне папки недопустимо: папка и соседние каталоги не тронуты", func(t *testing.T) {
		root := t.TempDir()
		dir := filepath.Join(root, "repos")
		clone := makeClone(t, dir, "kllr")
		neighbor := filepath.Join(root, "other")
		makeDirectory(t, neighbor, "notes.txt")
		store := New(dir)

		for _, name := range []string{"..", ".", "", "a/b", `a\b`} {
			err := store.Delete(ctx, name)
			if !errors.Is(err, domain.ErrInvalidRepoPath) {
				t.Errorf("Delete(%q) error = %v, want domain.ErrInvalidRepoPath", name, err)
			}
		}

		if !exists(filepath.Join(clone, ".git")) {
			t.Errorf("repository inside the folder is gone")
		}
		if !exists(filepath.Join(neighbor, "notes.txt")) {
			t.Errorf("neighboring directory is gone")
		}
	})

	t.Run("файл с именем репозитория не удаляется", func(t *testing.T) {
		dir := t.TempDir()
		file := filepath.Join(dir, "notes")
		makeDirectory(t, dir, "notes")
		store := New(dir)

		err := store.Delete(ctx, "notes")
		if !errors.Is(err, domain.ErrRepositoryDelete) {
			t.Fatalf("Delete() error = %v, want domain.ErrRepositoryDelete", err)
		}

		if data, readErr := os.ReadFile(file); readErr != nil || string(data) != "x" {
			t.Errorf("file with the repository name = %q, %v, want it intact", data, readErr)
		}
	})

	t.Run("ссылка с именем репозитория не удаляется, ее цель цела", func(t *testing.T) {
		root := t.TempDir()
		dir := filepath.Join(root, "repos")
		target := filepath.Join(root, "other")
		makeDirectory(t, target, "notes.txt")
		makeDirectory(t, dir, "")
		link := filepath.Join(dir, "link")
		makeSymlink(t, target, link)
		store := New(dir)

		err := store.Delete(ctx, "link")
		if !errors.Is(err, domain.ErrRepositoryDelete) {
			t.Fatalf("Delete() error = %v, want domain.ErrRepositoryDelete", err)
		}

		if !exists(link) {
			t.Errorf("link with the repository name is gone")
		}
		if !exists(filepath.Join(target, "notes.txt")) {
			t.Errorf("the link target is gone")
		}
	})

	t.Run("символическая ссылка внутри клона удаляется как ссылка: цель не тронута", func(t *testing.T) {
		root := t.TempDir()
		dir := filepath.Join(root, "repos")
		shared := filepath.Join(root, "shared")
		makeDirectory(t, shared, "notes.txt")
		clone := makeClone(t, dir, "kllr")
		makeSymlink(t, shared, filepath.Join(clone, "shared"))
		store := New(dir)

		if err := store.Delete(ctx, "kllr"); err != nil {
			t.Fatalf("Delete() error = %v, want nil", err)
		}

		if !gone(clone) {
			t.Errorf("clone directory is left behind")
		}
		if !exists(filepath.Join(shared, "notes.txt")) {
			t.Errorf("the symlink target inside the clone is gone")
		}
	})

	t.Run("папку не удалось прочитать: ошибка удаления домена", func(t *testing.T) {
		// Путь к папке проходит через обычный файл: прочитать его нельзя, и это
		// не значит, что удалять нечего.
		file := filepath.Join(t.TempDir(), "file")
		if err := os.WriteFile(file, nil, 0o600); err != nil {
			t.Fatalf("create file: %v", err)
		}
		store := New(filepath.Join(file, "repos"))

		err := store.Delete(ctx, "kllr")
		if !errors.Is(err, domain.ErrRepositoryDelete) {
			t.Errorf("Delete() error = %v, want domain.ErrRepositoryDelete", err)
		}
	})

	t.Run("отмененный контекст: диск не тронут", func(t *testing.T) {
		dir := t.TempDir()
		clone := makeClone(t, dir, "kllr")
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		err := New(dir).Delete(ctx, "kllr")
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("Delete() error = %v, want context.Canceled", err)
		}
		if !exists(filepath.Join(clone, ".git")) {
			t.Errorf("cancelled Delete() touched the clone")
		}
	})
}

// Порядок удаления — .git последним — проверяется через функцию удаления, которую
// removeClone принимает параметром: она падает на заданной записи и запоминает порядок.
func TestRemoveClone(t *testing.T) {
	// clone собирает папку с клоном kllr и хранилище для проверки списка.
	clone := func(t *testing.T) (string, *Store) {
		t.Helper()
		dir := t.TempDir()
		return makeClone(t, dir, "kllr"), New(dir)
	}

	t.Run("записи удаляются по одной, .git — последним, каталог — самым последним", func(t *testing.T) {
		dir, _ := clone(t)
		rec := &removeRecorder{}

		if err := removeClone(dir, rec.remove); err != nil {
			t.Fatalf("removeClone() error = %v, want nil", err)
		}

		// os.ReadDir возвращает записи по именам; .git пропускается в обходе.
		want := []string{"README.md", "src", ".git", "kllr"}
		if strings.Join(rec.calls, ",") != strings.Join(want, ",") {
			t.Errorf("removed %v in this order, want %v", rec.calls, want)
		}
		if !gone(dir) {
			t.Errorf("clone directory is left behind")
		}
	})

	t.Run("ошибка на записи до .git: удаление останавливается, .git на месте и репозиторий остается в списке", func(t *testing.T) {
		dir, store := clone(t)
		rec := &removeRecorder{failAt: "src"}

		err := removeClone(dir, rec.remove)
		if err == nil {
			t.Fatal("removeClone() error = nil, want the failure on src")
		}

		if strings.Join(rec.calls, ",") != "README.md" {
			t.Errorf("removed %v, want only README.md: the failure stops the deletion", rec.calls)
		}
		if !exists(filepath.Join(dir, ".git", "objects")) {
			t.Errorf(".git is gone after a failure before its turn")
		}
		if !exists(filepath.Join(dir, "src", "main.go")) {
			t.Errorf("the failed entry is gone")
		}
		if !gone(filepath.Join(dir, "README.md")) {
			t.Errorf("README.md is left behind")
		}
		if names := repositoryNames(listRepositories(t, store)); strings.Join(names, ",") != "kllr" {
			t.Errorf("List() = %v, want [kllr]: the interrupted clone stays in the list", names)
		}
	})

	t.Run("ошибка на .git: он остается на месте", func(t *testing.T) {
		dir, store := clone(t)
		rec := &removeRecorder{failAt: ".git"}

		if err := removeClone(dir, rec.remove); err == nil {
			t.Fatal("removeClone() error = nil, want the failure on .git")
		}

		if !exists(filepath.Join(dir, ".git")) {
			t.Errorf(".git is gone after the failure on it")
		}
		if strings.Join(rec.calls, ",") != "README.md,src" {
			t.Errorf("removed %v, want [README.md src]", rec.calls)
		}
		if names := repositoryNames(listRepositories(t, store)); strings.Join(names, ",") != "kllr" {
			t.Errorf("List() = %v, want [kllr]", names)
		}
	})

	t.Run("ошибка на каталоге после .git: остается пустой каталог — не в списке и не мешает добавлению", func(t *testing.T) {
		dir, store := clone(t)
		// Имя каталога клона — kllr: отказ приходит последним, когда .git уже удален.
		rec := &removeRecorder{failAt: "kllr"}

		if err := removeClone(dir, rec.remove); err == nil {
			t.Fatal("removeClone() error = nil, want the failure on the clone directory")
		}

		if !exists(dir) {
			t.Fatalf("clone directory is gone, want it left behind")
		}
		if !gone(filepath.Join(dir, ".git")) {
			t.Errorf(".git is left behind")
		}
		if names := repositoryNames(listRepositories(t, store)); len(names) != 0 {
			t.Errorf("List() = %v, want no repositories", names)
		}
		if free, err := dirEmpty(dir); err != nil || !free {
			t.Errorf("dirEmpty() = %v, %v, want true: adding the repository again must be allowed", free, err)
		}
	})
}

// Пока клон удаляется, его имя занято: Has отвечает «есть», а Clone отказывает. Так
// добавление не пишет в каталог, который удаление собирается убрать, — в том числе
// на последнем шаге удаления, когда .git уже нет, а каталог еще есть (UC-0011).
func TestStore_Deleting(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	// Каталог gone без .git — остаток клона на последнем шаге удаления.
	makeDirectory(t, filepath.Join(dir, "gone"), "README.md")
	store := New(dir)

	t.Run("Has отвечает «есть», даже когда .git уже нет", func(t *testing.T) {
		if has, err := store.Has(ctx, "gone"); err != nil || has {
			t.Fatalf(`Has("gone") without the mark = %v, %v, want false, nil`, has, err)
		}

		store.markDeleting("gone")
		defer store.unmarkDeleting("gone")

		if has, err := store.Has(ctx, "gone"); err != nil || !has {
			t.Errorf(`Has("gone") while deleting = %v, %v, want true, nil`, has, err)
		}
	})

	t.Run("Clone отказывает: каталог не тронут", func(t *testing.T) {
		store.markDeleting("gone")
		defer store.unmarkDeleting("gone")

		// Адрес не используется: отказ происходит до запуска git.
		err := store.Clone(ctx, "file:///nonexistent/repository.git", "gone", "glpat-secret")
		if !errors.Is(err, domain.ErrRepositoryExists) {
			t.Fatalf("Clone() error = %v, want domain.ErrRepositoryExists", err)
		}

		entries, readErr := os.ReadDir(filepath.Join(dir, "gone"))
		if readErr != nil || len(entries) != 1 || entries[0].Name() != "README.md" {
			t.Errorf("directory gone contains %d entries (%v), want only README.md", len(entries), readErr)
		}
	})

	t.Run("после снятия пометки имя снова свободно", func(t *testing.T) {
		store.markDeleting("gone")
		store.unmarkDeleting("gone")

		if has, err := store.Has(ctx, "gone"); err != nil || has {
			t.Errorf(`Has("gone") after unmarking = %v, %v, want false, nil`, has, err)
		}
	})

	t.Run("после удаления пометка снята", func(t *testing.T) {
		clone := makeClone(t, dir, "kllr")
		if err := store.Delete(ctx, "kllr"); err != nil {
			t.Fatalf("Delete() error = %v, want nil", err)
		}
		if !gone(clone) {
			t.Fatalf("clone directory is left behind")
		}

		if has, err := store.Has(ctx, "kllr"); err != nil || has {
			t.Errorf(`Has("kllr") after Delete() = %v, %v, want false, nil`, has, err)
		}
		if store.isDeleting("kllr") {
			t.Errorf("kllr is still marked as deleting after Delete()")
		}
	})
}

// Остаток клона после прерванного удаления (UC-0011, поток 5б): записи удаляются
// по одной, а .git — последним, поэтому остаток остается репозиторием — виден
// в списке при следующем запуске и удаляется повторно тем же способом.
func TestStore_DeleteInterrupted(t *testing.T) {
	ctx := context.Background()

	t.Run("остаток с .git виден в списке и удаляется повторно", func(t *testing.T) {
		dir := t.TempDir()
		clone := makeClone(t, dir, "kllr")
		// Приложение закрыли после первой записи: README.md удален, остальное на месте.
		if err := os.Remove(filepath.Join(clone, "README.md")); err != nil {
			t.Fatalf("remove README.md: %v", err)
		}
		store := New(dir)

		if names := repositoryNames(listRepositories(t, store)); strings.Join(names, ",") != "kllr" {
			t.Fatalf("List() = %v, want [kllr]: the remainder stays a repository", names)
		}
		if has, err := store.Has(ctx, "kllr"); err != nil || !has {
			t.Fatalf(`Has("kllr") = %v, %v, want true, nil`, has, err)
		}

		if err := store.Delete(ctx, "kllr"); err != nil {
			t.Fatalf("Delete() error = %v, want nil", err)
		}
		if !gone(clone) {
			t.Errorf("clone directory is left behind")
		}
		if names := repositoryNames(listRepositories(t, store)); len(names) != 0 {
			t.Errorf("List() = %v, want no repositories", names)
		}
	})

	t.Run("пустой каталог на границе потока: в списке его нет, добавлению он не мешает", func(t *testing.T) {
		requireGit(t)
		dir := t.TempDir()
		clone := makeClone(t, dir, "kllr")
		store := New(dir)
		// Прерывание между двумя последними вызовами: .git удален, каталог остался.
		rec := &removeRecorder{failAt: "kllr"}
		if err := removeClone(clone, rec.remove); err == nil {
			t.Fatal("removeClone() error = nil, want the failure on the clone directory")
		}

		if names := repositoryNames(listRepositories(t, store)); len(names) != 0 {
			t.Fatalf("List() = %v, want no repositories", names)
		}
		if has, err := store.Has(ctx, "kllr"); err != nil || has {
			t.Fatalf(`Has("kllr") = %v, %v, want false, nil`, has, err)
		}

		if err := store.Clone(ctx, sourceURL(t), "kllr", "glpat-secret"); err != nil {
			t.Fatalf("Clone() error = %v, want nil: the empty directory must not block adding", err)
		}
		if names := repositoryNames(listRepositories(t, store)); strings.Join(names, ",") != "kllr" {
			t.Errorf("List() = %v, want [kllr]", names)
		}
	})
}

// Удаляется только каталог клона (постусловие UC-0011): сама папка, соседние файлы
// и каталоги без .git остаются на месте. Имя каталога — любое допустимое имя файла:
// в папку репозиторий мог попасть и не кнопкой «+».
func TestStore_DeleteScope(t *testing.T) {
	ctx := context.Background()

	t.Run("папка, соседние файлы и каталоги без .git остаются", func(t *testing.T) {
		dir := t.TempDir()
		clone := makeClone(t, dir, "kllr")
		plain := filepath.Join(dir, "plain")
		makeDirectory(t, plain, "notes.txt")
		notes := filepath.Join(dir, "notes.txt")
		makeDirectory(t, dir, "notes.txt")

		if err := New(dir).Delete(ctx, "kllr"); err != nil {
			t.Fatalf("Delete() error = %v, want nil", err)
		}

		if !gone(clone) {
			t.Errorf("clone directory is left behind")
		}
		for _, path := range []string{dir, notes, filepath.Join(plain, "notes.txt")} {
			if !exists(path) {
				t.Errorf("%s is gone, want it left behind", path)
			}
		}
	})

	t.Run("имя с пробелом, скобками и буквами вне ASCII", func(t *testing.T) {
		dir := t.TempDir()
		name := "мой repo (копия)"
		clone := makeClone(t, dir, name)

		if err := New(dir).Delete(ctx, name); err != nil {
			t.Fatalf("Delete() error = %v, want nil", err)
		}
		if !gone(clone) {
			t.Errorf("clone directory is left behind")
		}
	})
}

// Признак репозитория — .git каталогом или файлом (ADR-0005). Клон, у которого
// .git — файл, как у подмодуля, или ссылка, тоже удаляется целиком, а цель ссылки
// не трогается.
func TestStore_DeleteDotGit(t *testing.T) {
	ctx := context.Background()

	t.Run(".git — файл: клон удаляется целиком", func(t *testing.T) {
		dir := t.TempDir()
		clone := filepath.Join(dir, "lib")
		makeDirectory(t, filepath.Join(clone, "src"), "main.go")
		if err := os.WriteFile(filepath.Join(clone, ".git"), []byte("gitdir: ../.git/modules/lib\n"), 0o600); err != nil {
			t.Fatalf("create .git: %v", err)
		}
		store := New(dir)

		if names := repositoryNames(listRepositories(t, store)); strings.Join(names, ",") != "lib" {
			t.Fatalf("List() = %v, want [lib]", names)
		}

		if err := store.Delete(ctx, "lib"); err != nil {
			t.Fatalf("Delete() error = %v, want nil", err)
		}
		if !gone(clone) {
			t.Errorf("clone directory is left behind")
		}
		if names := repositoryNames(listRepositories(t, store)); len(names) != 0 {
			t.Errorf("List() = %v, want no repositories", names)
		}
	})

	t.Run(".git — ссылка на чужой репозиторий: удаляется как ссылка, цель цела", func(t *testing.T) {
		root := t.TempDir()
		dir := filepath.Join(root, "repos")
		target := makeClone(t, root, "other")
		clone := filepath.Join(dir, "link")
		makeDirectory(t, clone, "")
		makeSymlink(t, filepath.Join(target, ".git"), filepath.Join(clone, ".git"))
		store := New(dir)

		// Такой каталог считается репозиторием и попадает в список — значит, корзина
		// у него появляется.
		if names := repositoryNames(listRepositories(t, store)); strings.Join(names, ",") != "link" {
			t.Fatalf("List() = %v, want [link]", names)
		}

		if err := store.Delete(ctx, "link"); err != nil {
			t.Fatalf("Delete() error = %v, want nil", err)
		}
		if !gone(clone) {
			t.Errorf("clone directory is left behind")
		}
		if !exists(filepath.Join(target, ".git", "objects", "pack-1.pack")) {
			t.Errorf("the symlink target .git is gone")
		}
		if !exists(filepath.Join(target, "README.md")) {
			t.Errorf("the symlink target repository is gone")
		}
	})
}

// Порядок удаления в клоне с обычными точечными файлами и вложенным репозиторием
// (UC-0011, поток 5б): записи идут по алфавиту, а .git — всегда последним, каким бы
// ни было его место по алфавиту.
func TestRemoveCloneOrder(t *testing.T) {
	t.Run("точечные записи до и после .git по алфавиту: .git все равно последний", func(t *testing.T) {
		dir := t.TempDir()
		clone := filepath.Join(dir, "kllr")
		makeDirectory(t, filepath.Join(clone, ".editorconfig"), "")
		makeDirectory(t, filepath.Join(clone, ".git", "objects"), "pack-1.pack")
		makeDirectory(t, filepath.Join(clone, ".github", "workflows"), "ci.yml")
		makeDirectory(t, filepath.Join(clone, ".gitignore"), "")
		makeDirectory(t, filepath.Join(clone, ".gitlab-ci.yml"), "")
		makeDirectory(t, filepath.Join(clone, "src"), "main.go")
		rec := &removeRecorder{}

		if err := removeClone(clone, rec.remove); err != nil {
			t.Fatalf("removeClone() error = %v, want nil", err)
		}

		// os.ReadDir дает записи по именам: .editorconfig, .git, .github, .gitignore,
		// .gitlab-ci.yml, src. Запись .git пропускается в обходе и удаляется своим
		// вызовом — после всех остальных.
		want := []string{".editorconfig", ".github", ".gitignore", ".gitlab-ci.yml", "src", ".git", "kllr"}
		if strings.Join(rec.calls, ",") != strings.Join(want, ",") {
			t.Errorf("removed %v in this order, want %v", rec.calls, want)
		}
		if !gone(clone) {
			t.Errorf("clone directory is left behind")
		}
	})

	t.Run("вложенный репозиторий уходит вместе со своим каталогом — раньше верхнего .git", func(t *testing.T) {
		dir := t.TempDir()
		clone := filepath.Join(dir, "kllr")
		makeDirectory(t, filepath.Join(clone, ".git", "objects"), "pack-1.pack")
		makeDirectory(t, filepath.Join(clone, "vendor", "lib", ".git"), "HEAD")
		makeDirectory(t, filepath.Join(clone, "vendor", "lib"), "README.md")
		rec := &removeRecorder{}

		if err := removeClone(clone, rec.remove); err != nil {
			t.Fatalf("removeClone() error = %v, want nil", err)
		}

		// Vendor удаляется одним вызовом — вместе с репозиторием внутри.
		if strings.Join(rec.calls, ",") != "vendor,.git,kllr" {
			t.Errorf("removed %v in this order, want [vendor .git kllr]", rec.calls)
		}
		if !gone(clone) {
			t.Errorf("clone directory is left behind")
		}
	})

	t.Run(".git — файл, как у подмодуля: удаляется последним", func(t *testing.T) {
		dir := t.TempDir()
		clone := filepath.Join(dir, "lib")
		makeDirectory(t, filepath.Join(clone, "src"), "main.go")
		if err := os.WriteFile(filepath.Join(clone, ".git"), []byte("gitdir: ../.git/modules/lib\n"), 0o600); err != nil {
			t.Fatalf("create .git: %v", err)
		}
		rec := &removeRecorder{}

		if err := removeClone(clone, rec.remove); err != nil {
			t.Fatalf("removeClone() error = %v, want nil", err)
		}

		if strings.Join(rec.calls, ",") != "src,.git,lib" {
			t.Errorf("removed %v in this order, want [src .git lib]", rec.calls)
		}
		if !gone(clone) {
			t.Errorf("clone directory is left behind")
		}
	})
}

// Во время удаления в каталог клона может записать кто-то извне — например, терминал.
// Каталог удаляется тем же os.RemoveAll, что и записи, поэтому появившаяся запись
// уходит вместе с ним.
func TestRemoveCloneWrittenDuring(t *testing.T) {
	t.Run("запись, появившаяся после чтения каталога, уходит вместе с каталогом", func(t *testing.T) {
		dir := t.TempDir()
		clone := makeClone(t, dir, "kllr")
		remove := func(path string) error {
			if filepath.Base(path) == ".git" {
				// Каталог уже прочитан: обход этой записи не увидит.
				if err := os.WriteFile(filepath.Join(clone, "notes.txt"), []byte("late"), 0o600); err != nil {
					t.Fatalf("write notes.txt: %v", err)
				}
			}
			return os.RemoveAll(path)
		}

		if err := removeClone(clone, remove); err != nil {
			t.Fatalf("removeClone() error = %v, want nil", err)
		}
		if !gone(clone) {
			t.Errorf("clone directory is left behind with the late entry")
		}
	})
}

// «Добавление во время удаления» (UC-0011): пока удаляется один репозиторий,
// репозиторий с другим именем добавляется без ограничений.
func TestStore_DeletingOtherName(t *testing.T) {
	t.Run("другое имя не занято: Has отвечает «нет», клонирование проходит", func(t *testing.T) {
		requireGit(t)
		store := New(filepath.Join(t.TempDir(), "repos"))
		store.markDeleting("kllr")
		defer store.unmarkDeleting("kllr")

		if has, err := store.Has(context.Background(), "devlock"); err != nil || has {
			t.Fatalf(`Has("devlock") while kllr is deleting = %v, %v, want false, nil`, has, err)
		}

		if err := store.Clone(context.Background(), sourceURL(t), "devlock", "glpat-secret"); err != nil {
			t.Fatalf("Clone() error = %v, want nil: another repository is added while kllr is deleting", err)
		}
		if has, err := store.Has(context.Background(), "devlock"); err != nil || !has {
			t.Errorf(`Has("devlock") after Clone() = %v, %v, want true, nil`, has, err)
		}
		if !store.isDeleting("kllr") {
			t.Errorf("kllr is no longer marked as deleting after another repository was cloned")
		}
	})
}

func TestTailBuffer(t *testing.T) {
	var b tailBuffer
	b.limit = 4
	for _, chunk := range []string{"abcdefgh", "12"} {
		if _, err := b.Write([]byte(chunk)); err != nil {
			t.Fatalf("Write() error = %v", err)
		}
	}
	if got := string(b.bytes()); got != "gh12" {
		t.Errorf("tailBuffer keeps %q, want %q", got, "gh12")
	}
}

func TestLastLine(t *testing.T) {
	cases := map[string]string{
		"fatal: destination path 'x' already exists\n":       "fatal: destination path 'x' already exists",
		"progress 10%\nprogress 20%\n\nerror: something\n\n": "error: something",
		"": "",
	}
	for output, want := range cases {
		if got := lastLine([]byte(output)); got != want {
			t.Errorf("lastLine(%q) = %q, want %q", output, got, want)
		}
	}
}
