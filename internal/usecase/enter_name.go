package usecase

import (
	"context"
	"fmt"

	"github.com/arootcom/zerolegacy-kllr/internal/domain"
)

// EnterNameOutput — результат входа: имя, под которым пользователь работает.
type EnterNameOutput struct {
	UserName string
}

// EnterNameUseCase проверяет имя, введенное в окне входа (UC-0001).
type EnterNameUseCase struct{}

// NewEnterNameUseCase создает сценарий входа с именем.
func NewEnterNameUseCase() *EnterNameUseCase {
	return &EnterNameUseCase{}
}

// Do возвращает проверенное имя. Пустое имя — ошибка domain.ErrEmptyName.
func (uc *EnterNameUseCase) Do(ctx context.Context, rawName string) (EnterNameOutput, error) {
	if err := ctx.Err(); err != nil {
		return EnterNameOutput{}, fmt.Errorf("enter name: %w", err)
	}

	name, err := domain.NewUserName(rawName)
	if err != nil {
		return EnterNameOutput{}, fmt.Errorf("enter name: %w", err)
	}

	return EnterNameOutput{UserName: name.String()}, nil
}
