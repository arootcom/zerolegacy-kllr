// Package configfile хранит настройки приложения между запусками в файле конфигурации
// JSON (ADR-0003).
package configfile

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sync"

	"github.com/arootcom/zerolegacy-kllr/internal/domain"
)

const (
	// appDirName — каталог приложения внутри каталога конфигурации пользователя.
	appDirName = "kllr"
	// fileName — имя файла конфигурации в этом каталоге.
	fileName = "config.json"
	// tempPattern — шаблон имени временного файла, в который пишется новая версия
	// конфигурации; «*» заменяется случайной строкой.
	tempPattern = fileName + ".*.tmp"

	// dirPerm — права на создаваемые каталоги: в файле лежат ключи, поэтому доступ
	// только у владельца. Права самого файла — 0600, их задает os.CreateTemp.
	dirPerm fs.FileMode = 0o700
)

// File — файл конфигурации с разделами настроек агента и настроек GitLab.
// Файл читается при каждом обращении и целиком перезаписывается при сохранении, поэтому
// хранилища одного файла видят изменения друг друга, а правка файла снаружи — при
// следующем чтении.
type File struct {
	path string
	mu   sync.Mutex // сохранение читает и перезаписывает файл целиком, поэтому записи идут по очереди
}

// New создает файл конфигурации по пути path. Диск не затрагивается: каталог и файл
// появятся при первом сохранении.
func New(path string) *File {
	return &File{path: path}
}

// DefaultPath возвращает путь к файлу конфигурации пользователя: kllr/config.json
// внутри каталога конфигурации (XDG_CONFIG_HOME, а если он не задан — ~/.config).
func DefaultPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("config file path: %w", err)
	}
	return filepath.Join(dir, appDirName, fileName), nil
}

// Settings возвращает хранилище настроек агента. Реализует usecase.SettingsRepository.
func (f *File) Settings() *SettingsRepository {
	return &SettingsRepository{file: f}
}

// GitLab возвращает хранилище настроек GitLab. Реализует usecase.GitLabSettingsRepository.
func (f *File) GitLab() *GitLabRepository {
	return &GitLabRepository{file: f}
}

// view читает файл под блокировкой и передает его содержимое функции look.
func (f *File) view(look func(data *fileData) error) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	data, err := f.parse()
	if err != nil {
		return err
	}
	return look(data)
}

// update читает файл под блокировкой, дает функции change изменить содержимое
// и записывает файл целиком.
func (f *File) update(change func(data *fileData)) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	data, err := f.parse()
	if err != nil {
		return err
	}
	change(data)
	return f.store(data)
}

// parse читает и разбирает файл. Пока файла нет или он пуст, возвращается пустое
// содержимое: ни один раздел еще не сохранялся. Файл, который не удалось разобрать,
// — ошибка: приложение не должно перезаписывать его, пока его не исправили.
func (f *File) parse() (*fileData, error) {
	raw, err := os.ReadFile(f.path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return &fileData{}, nil
	case err != nil:
		return nil, fmt.Errorf("read config: %w", err)
	}
	if len(bytes.TrimSpace(raw)) == 0 {
		return &fileData{}, nil
	}

	var data fileData
	if err := json.Unmarshal(raw, &data); err != nil {
		return nil, fmt.Errorf("parse config %s: %w", f.path, err)
	}
	return &data, nil
}

// store записывает файл целиком и атомарно: новая версия пишется во временный файл
// в том же каталоге и, когда данные оказались на диске, заменяет конфигурацию
// переименованием. Сбой посреди записи оставляет прежний файл нетронутым.
func (f *File) store(data *fileData) error {
	dir := filepath.Dir(f.path)
	if err := os.MkdirAll(dir, dirPerm); err != nil {
		return fmt.Errorf("create config directory: %w", err)
	}

	tmp, err := os.CreateTemp(dir, tempPattern)
	if err != nil {
		return fmt.Errorf("create temporary config: %w", err)
	}
	if err := fill(tmp, data); err != nil {
		return errors.Join(err, discard(tmp.Name()))
	}
	if err := os.Rename(tmp.Name(), f.path); err != nil {
		return errors.Join(fmt.Errorf("replace config: %w", err), discard(tmp.Name()))
	}
	return nil
}

// fill записывает содержимое во временный файл, передает данные на диск и закрывает файл.
func fill(tmp *os.File, data *fileData) error {
	encoder := json.NewEncoder(tmp)
	encoder.SetIndent("", "  ")
	// Экранирование символов HTML отключено, чтобы адреса и ключи с &, < и > читались
	// в файле как есть.
	encoder.SetEscapeHTML(false)
	err := encoder.Encode(data)
	if err == nil {
		err = tmp.Sync()
	}
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return fmt.Errorf("write config: %w", err)
	}
	return nil
}

// discard убирает временный файл, который не стал конфигурацией.
func discard(name string) error {
	if err := os.Remove(name); err != nil {
		return fmt.Errorf("remove temporary config: %w", err)
	}
	return nil
}

// SettingsRepository — настройки агента в разделе api файла конфигурации.
type SettingsRepository struct {
	file *File
}

// Load возвращает сохраненные настройки или domain.ErrSettingsNotFound.
func (r *SettingsRepository) Load(ctx context.Context) (domain.APISettings, error) {
	if err := ctx.Err(); err != nil {
		return domain.APISettings{}, fmt.Errorf("load settings: %w", err)
	}

	var settings domain.APISettings
	err := r.file.view(func(data *fileData) error {
		if data.API == nil {
			return domain.ErrSettingsNotFound
		}
		settings = data.API.settings()
		return nil
	})
	if err != nil {
		return domain.APISettings{}, fmt.Errorf("load settings: %w", err)
	}
	return settings, nil
}

// Store сохраняет настройки, оставляя остальные разделы файла нетронутыми.
func (r *SettingsRepository) Store(ctx context.Context, settings domain.APISettings) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("store settings: %w", err)
	}

	err := r.file.update(func(data *fileData) {
		data.API = newAPIData(settings)
	})
	if err != nil {
		return fmt.Errorf("store settings: %w", err)
	}
	return nil
}

// GitLabRepository — настройки GitLab в разделе gitlab файла конфигурации.
type GitLabRepository struct {
	file *File
}

// Load возвращает сохраненные настройки или domain.ErrSettingsNotFound.
func (r *GitLabRepository) Load(ctx context.Context) (domain.GitLabSettings, error) {
	if err := ctx.Err(); err != nil {
		return domain.GitLabSettings{}, fmt.Errorf("load gitlab settings: %w", err)
	}

	var settings domain.GitLabSettings
	err := r.file.view(func(data *fileData) error {
		if data.GitLab == nil {
			return domain.ErrSettingsNotFound
		}
		settings = data.GitLab.settings()
		return nil
	})
	if err != nil {
		return domain.GitLabSettings{}, fmt.Errorf("load gitlab settings: %w", err)
	}
	return settings, nil
}

// Store сохраняет настройки, оставляя остальные разделы файла нетронутыми.
func (r *GitLabRepository) Store(ctx context.Context, settings domain.GitLabSettings) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("store gitlab settings: %w", err)
	}

	err := r.file.update(func(data *fileData) {
		data.GitLab = &gitLabData{BaseURL: settings.BaseURL, Token: settings.Token}
	})
	if err != nil {
		return fmt.Errorf("store gitlab settings: %w", err)
	}
	return nil
}

// fileData — содержимое файла конфигурации. Раздел, которого в файле нет, еще
// не сохранялся: настройки тогда не найдены. Неизвестные разделы — например, projects
// из прежних версий приложения — читаются молча и пропадают при следующей записи.
type fileData struct {
	API    *apiData    `json:"api,omitempty"`
	GitLab *gitLabData `json:"gitlab,omitempty"`
}

// apiData — настройки агента; поля соответствуют domain.APISettings.
type apiData struct {
	BaseURL string      `json:"base_url"`
	Format  string      `json:"format"`
	APIKey  string      `json:"api_key"`
	Models  []modelData `json:"models"`
}

// modelData — модель агента; поля соответствуют domain.Model.
type modelData struct {
	ID      string `json:"id"`
	Context string `json:"context,omitempty"`
	Vision  bool   `json:"vision,omitempty"`
	Enabled bool   `json:"enabled"`
}

// gitLabData — настройки GitLab; поля соответствуют domain.GitLabSettings.
type gitLabData struct {
	BaseURL string `json:"base_url"`
	Token   string `json:"token"`
}

// settings возвращает настройки агента в типах домена. Список моделей не бывает nil.
func (d *apiData) settings() domain.APISettings {
	settings := domain.APISettings{
		BaseURL: d.BaseURL,
		Format:  domain.APIFormat(d.Format),
		APIKey:  d.APIKey,
		Models:  make([]domain.Model, len(d.Models)),
	}
	for i, model := range d.Models {
		settings.Models[i] = domain.Model{ID: model.ID, Context: model.Context, Vision: model.Vision, Enabled: model.Enabled}
	}
	return settings
}

// newAPIData переводит настройки агента в раздел файла. Пустой список моделей
// записывается как [], а не null.
func newAPIData(settings domain.APISettings) *apiData {
	data := &apiData{
		BaseURL: settings.BaseURL,
		Format:  string(settings.Format),
		APIKey:  settings.APIKey,
		Models:  make([]modelData, len(settings.Models)),
	}
	for i, model := range settings.Models {
		data.Models[i] = modelData{ID: model.ID, Context: model.Context, Vision: model.Vision, Enabled: model.Enabled}
	}
	return data
}

// settings возвращает настройки GitLab в типах домена.
func (d *gitLabData) settings() domain.GitLabSettings {
	return domain.GitLabSettings{BaseURL: d.BaseURL, Token: d.Token}
}
