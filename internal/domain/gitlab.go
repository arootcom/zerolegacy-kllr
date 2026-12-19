package domain

import (
	"errors"
	"strings"
	"time"
)

// GitLabSettings — настройки подключения к GitLab по Personal Access Token (UC-0008).
type GitLabSettings struct {
	BaseURL string
	Token   string
}

// GitLabUser — владелец токена, как его описывает GitLab.
type GitLabUser struct {
	Username string
	Name     string // отображаемое имя; может быть пустым
}

// GitLabConnectionReport — результат проверки соединения с GitLab.
type GitLabConnectionReport struct {
	User    GitLabUser
	Latency time.Duration
}

var (
	ErrInvalidGitLabURL = errors.New("gitlab url must be a valid http or https address")
	ErrEmptyToken       = errors.New("personal access token is empty")

	// ErrTokenRejected возвращается, когда GitLab не принял токен.
	ErrTokenRejected = errors.New("personal access token rejected")
	// ErrGitLabUnavailable возвращается, когда GitLab недоступен или ответил неожиданно.
	ErrGitLabUnavailable = errors.New("gitlab unavailable")
)

// DefaultGitLabSettings — настройки при первом запуске: пустые, адрес сервера и токен
// вводит пользователь.
func DefaultGitLabSettings() GitLabSettings {
	return GitLabSettings{}
}

// Label возвращает владельца токена так, как его показывают пользователю: отображаемое
// имя с логином, а если имени нет — один логин.
func (u GitLabUser) Label() string {
	if u.Name == "" || u.Name == u.Username {
		return u.Username
	}
	return u.Name + " (" + u.Username + ")"
}

// Normalized возвращает копию настроек с обрезанными пробелами по краям.
func (s GitLabSettings) Normalized() GitLabSettings {
	return GitLabSettings{
		BaseURL: strings.TrimSpace(s.BaseURL),
		Token:   strings.TrimSpace(s.Token),
	}
}

// Validate проверяет настройки и возвращает первую найденную ошибку.
func (s GitLabSettings) Validate() error {
	if !validHTTPAddress(s.BaseURL) {
		return ErrInvalidGitLabURL
	}
	if strings.TrimSpace(s.Token) == "" {
		return ErrEmptyToken
	}
	return nil
}
