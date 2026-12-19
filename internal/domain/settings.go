package domain

import (
	"errors"
	"net/url"
	"strings"
)

// APIFormat — протокол, по которому приложение общается с API агента.
type APIFormat string

// APIFormatAnthropicMessages — протокол Anthropic messages: POST {базовый URL}/v1/messages.
const APIFormatAnthropicMessages APIFormat = "anthropic-messages"

// APIFormats — поддерживаемые форматы API в порядке показа.
func APIFormats() []APIFormat {
	return []APIFormat{APIFormatAnthropicMessages}
}

// Model — модель агента из списка в настройках.
type Model struct {
	ID      string
	Context string // метка размера контекста, например "500K"; может быть пустой
	Vision  bool   // модель принимает изображения
	Enabled bool
}

// APISettings — настройки подключения к API агента (UC-0003).
type APISettings struct {
	BaseURL string
	Format  APIFormat
	APIKey  string
	Models  []Model
}

var (
	// ErrSettingsNotFound возвращается, когда настройки еще не сохранялись.
	ErrSettingsNotFound = errors.New("settings not found")

	ErrInvalidBaseURL       = errors.New("base url must be a valid http or https address")
	ErrUnsupportedAPIFormat = errors.New("unsupported api format")
	ErrEmptyModelID         = errors.New("model id is empty")
	ErrDuplicateModelID     = errors.New("model id is duplicated")
)

// DefaultAPISettings — настройки при первом запуске.
func DefaultAPISettings() APISettings {
	return APISettings{
		BaseURL: "https://api.z.ai/api/anthropic",
		Format:  APIFormatAnthropicMessages,
		Models: []Model{
			{ID: "GLM-5.4", Context: "500K", Vision: true, Enabled: true},
			{ID: "GLM-5.3", Context: "500K", Enabled: true},
			{ID: "GLM-5.3-Flash", Context: "1M", Vision: true, Enabled: true},
		},
	}
}

// Normalized возвращает копию настроек с обрезанными пробелами по краям.
func (s APISettings) Normalized() APISettings {
	normalized := s
	normalized.BaseURL = strings.TrimSpace(s.BaseURL)
	normalized.APIKey = strings.TrimSpace(s.APIKey)
	normalized.Models = make([]Model, len(s.Models))
	for i, m := range s.Models {
		normalized.Models[i] = m.Normalized()
	}
	return normalized
}

// FirstEnabledModel возвращает первую включенную модель из списка.
func (s APISettings) FirstEnabledModel() (Model, bool) {
	for _, m := range s.Models {
		if m.Enabled {
			return m, true
		}
	}
	return Model{}, false
}

// Normalized возвращает копию модели с обрезанными пробелами по краям.
func (m Model) Normalized() Model {
	m.ID = strings.TrimSpace(m.ID)
	m.Context = strings.TrimSpace(m.Context)
	return m
}

// Validate проверяет модель и возвращает первую найденную ошибку.
func (m Model) Validate() error {
	if strings.TrimSpace(m.ID) == "" {
		return ErrEmptyModelID
	}
	return nil
}

// Validate проверяет настройки и возвращает первую найденную ошибку.
func (s APISettings) Validate() error {
	if !validHTTPAddress(s.BaseURL) {
		return ErrInvalidBaseURL
	}

	supported := false
	for _, format := range APIFormats() {
		if s.Format == format {
			supported = true
		}
	}
	if !supported {
		return ErrUnsupportedAPIFormat
	}

	seen := make(map[string]struct{}, len(s.Models))
	for _, m := range s.Models {
		if err := m.Validate(); err != nil {
			return err
		}
		if _, duplicated := seen[strings.TrimSpace(m.ID)]; duplicated {
			return ErrDuplicateModelID
		}
		seen[strings.TrimSpace(m.ID)] = struct{}{}
	}
	return nil
}

// validHTTPAddress сообщает, что строка — адрес http или https с именем сервера.
func validHTTPAddress(raw string) bool {
	u, err := url.Parse(strings.TrimSpace(raw))
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}
