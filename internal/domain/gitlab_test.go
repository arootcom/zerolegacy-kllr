package domain

import (
	"errors"
	"testing"
)

func TestGitLabSettings_Validate(t *testing.T) {
	valid := GitLabSettings{BaseURL: "https://gitlab.example.com", Token: "glpat-secret"}

	cases := []struct {
		name     string
		settings GitLabSettings
		wantErr  error
	}{
		{"адрес и токен заполнены", valid, nil},
		{"пробелы по краям не мешают", GitLabSettings{BaseURL: "  " + valid.BaseURL + "  ", Token: " " + valid.Token + " "}, nil},
		{"пустой адрес", GitLabSettings{Token: valid.Token}, ErrInvalidGitLabURL},
		{"адрес без схемы", GitLabSettings{BaseURL: "gitlab.example.com", Token: valid.Token}, ErrInvalidGitLabURL},
		{"адрес с чужой схемой", GitLabSettings{BaseURL: "ftp://gitlab.example.com", Token: valid.Token}, ErrInvalidGitLabURL},
		{"адрес без сервера", GitLabSettings{BaseURL: "https://", Token: valid.Token}, ErrInvalidGitLabURL},
		{"токен не заполнен", GitLabSettings{BaseURL: valid.BaseURL}, ErrEmptyToken},
		{"токен из пробелов", GitLabSettings{BaseURL: valid.BaseURL, Token: "   "}, ErrEmptyToken},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.settings.Validate()
			if !errors.Is(err, tc.wantErr) {
				t.Errorf("Validate() error = %v, want %v", err, tc.wantErr)
			}
		})
	}
}

func TestGitLabSettings_Normalized(t *testing.T) {
	in := GitLabSettings{BaseURL: "  https://gitlab.example.com/  ", Token: " glpat-secret "}

	got := in.Normalized()
	if got.BaseURL != "https://gitlab.example.com/" || got.Token != "glpat-secret" {
		t.Errorf("Normalized() = %+v, want trimmed fields", got)
	}
	if in.Token != " glpat-secret " {
		t.Errorf("Normalized() changed the original: %+v", in)
	}
}

func TestDefaultGitLabSettings(t *testing.T) {
	got := DefaultGitLabSettings()
	if got != (GitLabSettings{}) {
		t.Errorf("DefaultGitLabSettings() = %+v, want empty settings: адрес и токен вводит пользователь", got)
	}
	if err := got.Validate(); !errors.Is(err, ErrInvalidGitLabURL) {
		t.Errorf("Validate() error = %v, want ErrInvalidGitLabURL: адреса нет, пока пользователь не ввел его", err)
	}
}

func TestGitLabUser_Label(t *testing.T) {
	cases := []struct {
		name string
		user GitLabUser
		want string
	}{
		{"имя и логин", GitLabUser{Username: "andrey", Name: "Andrey Sizikov"}, "Andrey Sizikov (andrey)"},
		{"только логин", GitLabUser{Username: "andrey"}, "andrey"},
		{"имя совпадает с логином", GitLabUser{Username: "andrey", Name: "andrey"}, "andrey"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.user.Label(); got != tc.want {
				t.Errorf("Label() = %q, want %q", got, tc.want)
			}
		})
	}
}
