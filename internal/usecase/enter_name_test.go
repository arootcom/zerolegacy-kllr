package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/arootcom/zerolegacy-kllr/internal/domain"
)

func TestEnterNameUseCase_Do(t *testing.T) {
	uc := NewEnterNameUseCase()

	t.Run("успех: пробелы по краям обрезаются", func(t *testing.T) {
		got, err := uc.Do(context.Background(), "  Андрей ")
		if err != nil {
			t.Fatalf("Do() error = %v, want nil", err)
		}
		if want := "Андрей"; got.UserName != want {
			t.Errorf("Do() UserName = %q, want %q", got.UserName, want)
		}
	})

	t.Run("пустое имя", func(t *testing.T) {
		_, err := uc.Do(context.Background(), "   ")
		if !errors.Is(err, domain.ErrEmptyName) {
			t.Errorf("Do() error = %v, want domain.ErrEmptyName", err)
		}
	})

	t.Run("отмененный контекст", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		_, err := uc.Do(ctx, "Андрей")
		if !errors.Is(err, context.Canceled) {
			t.Errorf("Do() error = %v, want context.Canceled", err)
		}
	})
}
