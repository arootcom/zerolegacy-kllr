package domain

import (
	"errors"
	"strings"
)

// ErrEmptyName возвращается, когда имя не заполнено.
var ErrEmptyName = errors.New("name is empty")

// UserName — имя, под которым пользователь работает в приложении (UC-0001).
// Значение создается только через NewUserName, поэтому пустого имени не существует.
type UserName struct {
	value string
}

// NewUserName проверяет сырое значение и обрезает пробелы по краям.
func NewUserName(raw string) (UserName, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return UserName{}, ErrEmptyName
	}
	return UserName{value: trimmed}, nil
}

// String возвращает имя.
func (n UserName) String() string {
	return n.value
}
