package configfile

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/arootcom/zerolegacy-kllr/internal/domain"
)

// newFile создает файл конфигурации в отдельном каталоге теста; сам файл не создается.
func newFile(t *testing.T) *File {
	t.Helper()
	return New(filepath.Join(t.TempDir(), fileName))
}

// writeFile записывает содержимое на место файла конфигурации.
func writeFile(t *testing.T, file *File, content string) {
	t.Helper()
	if err := os.WriteFile(file.path, []byte(content), 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}
}

// readBack возвращает содержимое файла конфигурации.
func readBack(t *testing.T, file *File) string {
	t.Helper()
	raw, err := os.ReadFile(file.path)
	if err != nil {
		t.Fatalf("read config: %v", err)
	}
	return string(raw)
}

// dirEntries перечисляет имена файлов в каталоге конфигурации.
func dirEntries(t *testing.T, file *File) []string {
	t.Helper()
	entries, err := os.ReadDir(filepath.Dir(file.path))
	if err != nil {
		t.Fatalf("read config directory: %v", err)
	}
	names := make([]string, len(entries))
	for i, entry := range entries {
		names[i] = entry.Name()
	}
	return names
}

func TestDefaultPath(t *testing.T) {
	t.Run("каталог конфигурации задан переменной окружения", func(t *testing.T) {
		t.Setenv("XDG_CONFIG_HOME", "/xdg/config")
		t.Setenv("HOME", "/home/user")

		got, err := DefaultPath()
		if err != nil {
			t.Fatalf("DefaultPath() error = %v, want nil", err)
		}
		if want := filepath.Join("/xdg/config", "kllr", fileName); got != want {
			t.Errorf("DefaultPath() = %q, want %q", got, want)
		}
	})

	t.Run("переменная не задана — .config в домашнем каталоге", func(t *testing.T) {
		t.Setenv("XDG_CONFIG_HOME", "")
		t.Setenv("HOME", "/home/user")

		got, err := DefaultPath()
		if err != nil {
			t.Fatalf("DefaultPath() error = %v, want nil", err)
		}
		if want := filepath.Join("/home/user/.config", "kllr", fileName); got != want {
			t.Errorf("DefaultPath() = %q, want %q", got, want)
		}
	})

	t.Run("домашний каталог не задан", func(t *testing.T) {
		t.Setenv("XDG_CONFIG_HOME", "")
		t.Setenv("HOME", "")

		if _, err := DefaultPath(); err == nil {
			t.Errorf("DefaultPath() error = nil, want error")
		}
	})
}

func TestSettingsRepository(t *testing.T) {
	ctx := context.Background()

	t.Run("файла еще нет: настройки не найдены и файл не создается", func(t *testing.T) {
		file := newFile(t)

		_, err := file.Settings().Load(ctx)
		if !errors.Is(err, domain.ErrSettingsNotFound) {
			t.Errorf("Load() error = %v, want domain.ErrSettingsNotFound", err)
		}
		if _, err := os.Stat(file.path); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("Stat() error = %v, want os.ErrNotExist: Load() must not create the file", err)
		}
	})

	t.Run("сохраненные настройки читаются обратно новым приложением", func(t *testing.T) {
		file := newFile(t)
		in := domain.DefaultAPISettings()
		in.APIKey = "secret"

		if err := file.Settings().Store(ctx, in); err != nil {
			t.Fatalf("Store() error = %v, want nil", err)
		}
		got, err := New(file.path).Settings().Load(ctx)
		if err != nil {
			t.Fatalf("Load() error = %v, want nil", err)
		}
		if !reflect.DeepEqual(got, in) {
			t.Errorf("Load() = %+v, want %+v", got, in)
		}
	})

	t.Run("повторное сохранение заменяет настройки, пустой список моделей — не nil", func(t *testing.T) {
		file := newFile(t)
		if err := file.Settings().Store(ctx, domain.DefaultAPISettings()); err != nil {
			t.Fatalf("Store() error = %v, want nil", err)
		}
		updated := domain.APISettings{
			BaseURL: "http://localhost:8080",
			Format:  domain.APIFormatAnthropicMessages,
			APIKey:  "new",
			Models:  []domain.Model{},
		}

		if err := file.Settings().Store(ctx, updated); err != nil {
			t.Fatalf("Store() error = %v, want nil", err)
		}
		got, err := file.Settings().Load(ctx)
		if err != nil {
			t.Fatalf("Load() error = %v, want nil", err)
		}
		if got.Models == nil {
			t.Errorf("Load() Models = nil, want empty slice")
		}
		if !reflect.DeepEqual(got, updated) {
			t.Errorf("Load() = %+v, want %+v", got, updated)
		}
	})

	t.Run("изменение прочитанных моделей не затрагивает файл", func(t *testing.T) {
		file := newFile(t)
		if err := file.Settings().Store(ctx, domain.DefaultAPISettings()); err != nil {
			t.Fatalf("Store() error = %v, want nil", err)
		}

		got, err := file.Settings().Load(ctx)
		if err != nil {
			t.Fatalf("Load() error = %v, want nil", err)
		}
		got.Models[0].ID = "changed"

		again, err := file.Settings().Load(ctx)
		if err != nil {
			t.Fatalf("Load() error = %v, want nil", err)
		}
		if again.Models[0].ID == "changed" {
			t.Errorf("Load() returned the changed model %q", again.Models[0].ID)
		}
	})

	t.Run("пустой файл — как отсутствие файла", func(t *testing.T) {
		file := newFile(t)
		writeFile(t, file, " \n")

		_, err := file.Settings().Load(ctx)
		if !errors.Is(err, domain.ErrSettingsNotFound) {
			t.Errorf("Load() error = %v, want domain.ErrSettingsNotFound", err)
		}
	})

	t.Run("неизвестные поля файла не мешают чтению", func(t *testing.T) {
		file := newFile(t)
		writeFile(t, file, `{"version": 2, "api": {"base_url": "http://localhost:8080", "format": "anthropic-messages", "api_key": "secret", "models": [], "future": 1}}`)

		got, err := file.Settings().Load(ctx)
		if err != nil {
			t.Fatalf("Load() error = %v, want nil", err)
		}
		if got.APIKey != "secret" || got.Models == nil {
			t.Errorf("Load() = %+v, want API key %q and empty models", got, "secret")
		}
	})

	t.Run("поврежденный файл — ошибка чтения", func(t *testing.T) {
		file := newFile(t)
		writeFile(t, file, `{"api": }`)

		_, err := file.Settings().Load(ctx)
		if err == nil || errors.Is(err, domain.ErrSettingsNotFound) {
			t.Errorf("Load() error = %v, want a parse error, not domain.ErrSettingsNotFound", err)
		}
	})

	t.Run("поле неверного типа — ошибка чтения", func(t *testing.T) {
		file := newFile(t)
		writeFile(t, file, `{"api": {"base_url": "http://localhost:8080", "format": "anthropic-messages", "api_key": "secret", "models": "GLM-5.4"}}`)

		if _, err := file.Settings().Load(ctx); err == nil {
			t.Errorf("Load() error = nil, want a parse error")
		}
	})

	t.Run("поврежденный файл не перезаписывается при сохранении", func(t *testing.T) {
		file := newFile(t)
		const broken = `{"api": }`
		writeFile(t, file, broken)

		if err := file.Settings().Store(ctx, domain.DefaultAPISettings()); err == nil {
			t.Fatal("Store() error = nil, want a parse error: a broken file must not be overwritten")
		}
		if got := readBack(t, file); got != broken {
			t.Errorf("config = %q, want it unchanged: %q", got, broken)
		}
		if got := dirEntries(t, file); !slices.Equal(got, []string{fileName}) {
			t.Errorf("config directory = %v, want only %s without temporary files", got, fileName)
		}
	})

	t.Run("каталог невозможно создать — ошибка сохранения", func(t *testing.T) {
		dir := t.TempDir()
		file := New(filepath.Join(dir, "not-a-directory", fileName))
		if err := os.WriteFile(filepath.Join(dir, "not-a-directory"), nil, 0o600); err != nil {
			t.Fatalf("create file: %v", err)
		}

		if err := file.Settings().Store(ctx, domain.DefaultAPISettings()); err == nil {
			t.Errorf("Store() error = nil, want error")
		}
	})

	t.Run("отмененный контекст", func(t *testing.T) {
		file := newFile(t)
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		if _, err := file.Settings().Load(ctx); !errors.Is(err, context.Canceled) {
			t.Errorf("Load() error = %v, want context.Canceled", err)
		}
		if err := file.Settings().Store(ctx, domain.DefaultAPISettings()); !errors.Is(err, context.Canceled) {
			t.Errorf("Store() error = %v, want context.Canceled", err)
		}
		if _, err := os.Stat(file.path); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("Stat() error = %v, want os.ErrNotExist: a canceled Store must not write", err)
		}
	})
}

func TestGitLabRepository(t *testing.T) {
	ctx := context.Background()

	t.Run("файла еще нет: настройки не найдены", func(t *testing.T) {
		file := newFile(t)

		_, err := file.GitLab().Load(ctx)
		if !errors.Is(err, domain.ErrSettingsNotFound) {
			t.Errorf("Load() error = %v, want domain.ErrSettingsNotFound", err)
		}
	})

	t.Run("сохраненные настройки читаются обратно новым приложением", func(t *testing.T) {
		file := newFile(t)
		in := domain.GitLabSettings{BaseURL: "https://gitlab.example.com", Token: "glpat-secret"}

		if err := file.GitLab().Store(ctx, in); err != nil {
			t.Fatalf("Store() error = %v, want nil", err)
		}
		got, err := New(file.path).GitLab().Load(ctx)
		if err != nil {
			t.Fatalf("Load() error = %v, want nil", err)
		}
		if got != in {
			t.Errorf("Load() = %+v, want %+v", got, in)
		}
	})

	t.Run("повторное сохранение заменяет настройки", func(t *testing.T) {
		file := newFile(t)
		if err := file.GitLab().Store(ctx, domain.GitLabSettings{BaseURL: "https://gitlab.example.com", Token: "glpat-secret"}); err != nil {
			t.Fatalf("Store() error = %v, want nil", err)
		}
		updated := domain.GitLabSettings{BaseURL: "https://gitlab.example.com", Token: "glpat-new"}

		if err := file.GitLab().Store(ctx, updated); err != nil {
			t.Fatalf("Store() error = %v, want nil", err)
		}
		got, err := file.GitLab().Load(ctx)
		if err != nil {
			t.Fatalf("Load() error = %v, want nil", err)
		}
		if got != updated {
			t.Errorf("Load() = %+v, want %+v", got, updated)
		}
	})

	t.Run("отмененный контекст", func(t *testing.T) {
		file := newFile(t)
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		if _, err := file.GitLab().Load(ctx); !errors.Is(err, context.Canceled) {
			t.Errorf("Load() error = %v, want context.Canceled", err)
		}
		if err := file.GitLab().Store(ctx, domain.GitLabSettings{}); !errors.Is(err, context.Canceled) {
			t.Errorf("Store() error = %v, want context.Canceled", err)
		}
	})
}

func TestFileSections(t *testing.T) {
	ctx := context.Background()

	t.Run("сохранение раздела не трогает остальные", func(t *testing.T) {
		file := newFile(t)
		settings := domain.DefaultAPISettings()
		settings.APIKey = "secret"

		// Настроен только агент: GitLab еще не настраивали.
		if err := file.Settings().Store(ctx, settings); err != nil {
			t.Fatalf("Store() error = %v, want nil", err)
		}
		if _, err := file.GitLab().Load(ctx); !errors.Is(err, domain.ErrSettingsNotFound) {
			t.Errorf("GitLab Load() error = %v, want domain.ErrSettingsNotFound", err)
		}

		// Сохранен токен: настройки агента не изменились.
		if err := file.GitLab().Store(ctx, domain.GitLabSettings{BaseURL: "https://gitlab.example.com", Token: "glpat-secret"}); err != nil {
			t.Fatalf("GitLab Store() error = %v, want nil", err)
		}
		got, err := file.Settings().Load(ctx)
		if err != nil {
			t.Fatalf("Load() error = %v, want nil", err)
		}
		if !reflect.DeepEqual(got, settings) {
			t.Errorf("Load() = %+v, want %+v", got, settings)
		}
	})

	t.Run("раздел projects из прежних версий читается молча и пропадает при следующей записи", func(t *testing.T) {
		file := newFile(t)
		writeFile(t, file, `{"api": {"base_url": "http://localhost:8080", "format": "anthropic-messages", "api_key": "sk-test", "models": []}, "projects": [{"name": "kllr"}]}`)

		got, err := file.Settings().Load(ctx)
		if err != nil {
			t.Fatalf("Load() error = %v, want nil", err)
		}
		if got.APIKey != "sk-test" {
			t.Errorf("Load() APIKey = %q, want %q", got.APIKey, "sk-test")
		}
		if err := file.GitLab().Store(ctx, domain.GitLabSettings{BaseURL: "https://gitlab.example.com", Token: "glpat-secret"}); err != nil {
			t.Fatalf("GitLab Store() error = %v, want nil", err)
		}
		if content := readBack(t, file); strings.Contains(content, "projects") {
			t.Errorf("config keeps the obsolete projects section:\n%s", content)
		}
	})

	t.Run("файл читается при каждом обращении", func(t *testing.T) {
		file := newFile(t)
		if err := file.Settings().Store(ctx, domain.DefaultAPISettings()); err != nil {
			t.Fatalf("Store() error = %v, want nil", err)
		}
		writeFile(t, file, `{"api": {"base_url": "http://localhost:8080", "format": "anthropic-messages", "api_key": "edited", "models": []}}`)

		got, err := file.Settings().Load(ctx)
		if err != nil {
			t.Fatalf("Load() error = %v, want nil", err)
		}
		if got.APIKey != "edited" {
			t.Errorf("Load() APIKey = %q, want %q from the edited file", got.APIKey, "edited")
		}
	})

	t.Run("файл записывается в читаемом виде", func(t *testing.T) {
		file := newFile(t)
		settings := domain.APISettings{
			BaseURL: "http://localhost:8080/v1?a=1&b=2",
			Format:  domain.APIFormatAnthropicMessages,
			APIKey:  "sk-test",
			Models: []domain.Model{
				{ID: "GLM-5.4", Context: "500K", Vision: true, Enabled: true},
				{ID: "GLM-5.3"},
			},
		}
		if err := file.Settings().Store(ctx, settings); err != nil {
			t.Fatalf("Store() error = %v, want nil", err)
		}
		if err := file.GitLab().Store(ctx, domain.GitLabSettings{BaseURL: "https://gitlab.example.com", Token: "glpat-secret"}); err != nil {
			t.Fatalf("GitLab Store() error = %v, want nil", err)
		}

		want := `{
  "api": {
    "base_url": "http://localhost:8080/v1?a=1&b=2",
    "format": "anthropic-messages",
    "api_key": "sk-test",
    "models": [
      {
        "id": "GLM-5.4",
        "context": "500K",
        "vision": true,
        "enabled": true
      },
      {
        "id": "GLM-5.3",
        "enabled": false
      }
    ]
  },
  "gitlab": {
    "base_url": "https://gitlab.example.com",
    "token": "glpat-secret"
  }
}
`
		if got := readBack(t, file); got != want {
			t.Errorf("config =\n%s\nwant\n%s", got, want)
		}
	})

	t.Run("после сохранения в каталоге остается только файл конфигурации", func(t *testing.T) {
		file := newFile(t)
		if err := file.GitLab().Store(ctx, domain.GitLabSettings{BaseURL: "https://gitlab.example.com", Token: "glpat-secret"}); err != nil {
			t.Fatalf("GitLab Store() error = %v, want nil", err)
		}

		if got := dirEntries(t, file); !slices.Equal(got, []string{fileName}) {
			t.Errorf("config directory = %v, want only %s", got, fileName)
		}
	})

	t.Run("каталог и файл доступны только владельцу", func(t *testing.T) {
		dir := t.TempDir()
		file := New(filepath.Join(dir, "kllr", fileName))
		if err := file.Settings().Store(ctx, domain.DefaultAPISettings()); err != nil {
			t.Fatalf("Store() error = %v, want nil", err)
		}

		for path, want := range map[string]fs.FileMode{
			filepath.Join(dir, "kllr"): dirPerm,
			file.path:                  0o600,
		} {
			info, err := os.Stat(path)
			if err != nil {
				t.Fatalf("Stat(%q): %v", path, err)
			}
			if got := info.Mode().Perm(); got != want {
				t.Errorf("%s permissions = %o, want %o", path, got, want)
			}
		}
	})
}
