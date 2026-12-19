package domain

import (
	"errors"
	"testing"
)

func TestAPISettings_Validate(t *testing.T) {
	valid := func(mutate func(s *APISettings)) APISettings {
		s := DefaultAPISettings()
		mutate(&s)
		return s
	}

	tests := []struct {
		name     string
		settings APISettings
		wantErr  error
	}{
		{"настройки по умолчанию корректны", DefaultAPISettings(), nil},
		{"адрес без схемы", valid(func(s *APISettings) { s.BaseURL = "api.z.ai" }), ErrInvalidBaseURL},
		{"адрес без хоста", valid(func(s *APISettings) { s.BaseURL = "https://" }), ErrInvalidBaseURL},
		{"неподдерживаемая схема", valid(func(s *APISettings) { s.BaseURL = "ftp://api.z.ai" }), ErrInvalidBaseURL},
		{"неизвестный формат", valid(func(s *APISettings) { s.Format = "grpc" }), ErrUnsupportedAPIFormat},
		{"пустое название модели", valid(func(s *APISettings) { s.Models[1].ID = "  " }), ErrEmptyModelID},
		{"повторяющаяся модель", valid(func(s *APISettings) { s.Models[2].ID = "GLM-5.4" }), ErrDuplicateModelID},
		{"пустой список моделей разрешен", valid(func(s *APISettings) { s.Models = nil }), nil},
		{"пустой ключ разрешен", valid(func(s *APISettings) { s.APIKey = "" }), nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.settings.Normalized().Validate()
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("Validate() error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestAPISettings_Normalized(t *testing.T) {
	s := DefaultAPISettings()
	s.BaseURL = "  https://api.example.com/v1  "
	s.APIKey = " key "
	s.Models[0].ID = " GLM-5.4 "

	got := s.Normalized()

	if got.BaseURL != "https://api.example.com/v1" || got.APIKey != "key" || got.Models[0].ID != "GLM-5.4" {
		t.Errorf("Normalized() trimmed values incorrectly: %+v", got)
	}
	if s.BaseURL != "  https://api.example.com/v1  " {
		t.Errorf("Normalized() changed the original settings")
	}
}

func TestAPIFormats(t *testing.T) {
	formats := APIFormats()
	formats[0] = "changed"

	if APIFormats()[0] != APIFormatAnthropicMessages {
		t.Errorf("APIFormats() must return a fresh slice on every call")
	}
}
