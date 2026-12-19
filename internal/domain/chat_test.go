package domain

import (
	"errors"
	"testing"
)

func TestChat_AppendTurn(t *testing.T) {
	t.Run("успех: обмен добавляется в конец с чередованием ролей", func(t *testing.T) {
		chat := NewChat()

		if err := chat.AppendTurn("  привет  ", " здравствуйте "); err != nil {
			t.Fatalf("AppendTurn() error = %v, want nil", err)
		}
		if err := chat.AppendTurn("как дела?", "хорошо"); err != nil {
			t.Fatalf("AppendTurn() error = %v, want nil", err)
		}

		want := []Message{
			{Role: RoleUser, Content: "привет"},
			{Role: RoleAssistant, Content: "здравствуйте"},
			{Role: RoleUser, Content: "как дела?"},
			{Role: RoleAssistant, Content: "хорошо"},
		}
		got := chat.Messages()
		if len(got) != len(want) {
			t.Fatalf("Messages() = %+v, want %+v", got, want)
		}
		for i := range want {
			if got[i] != want[i] {
				t.Errorf("Messages()[%d] = %+v, want %+v", i, got[i], want[i])
			}
		}
	})

	t.Run("пустой вопрос или ответ: диалог не меняется", func(t *testing.T) {
		chat := NewChat()
		if err := chat.AppendTurn("вопрос", "ответ"); err != nil {
			t.Fatalf("AppendTurn() error = %v, want nil", err)
		}

		for _, turn := range [][2]string{{"   ", "ответ"}, {"вопрос", "\n\t"}, {"", ""}} {
			if err := chat.AppendTurn(turn[0], turn[1]); !errors.Is(err, ErrEmptyMessage) {
				t.Errorf("AppendTurn(%q, %q) error = %v, want ErrEmptyMessage", turn[0], turn[1], err)
			}
		}
		if got := chat.Messages(); len(got) != 2 {
			t.Errorf("Messages() len = %d, want 2: %+v", len(got), got)
		}
	})

	t.Run("Messages возвращает копию", func(t *testing.T) {
		chat := NewChat()
		if err := chat.AppendTurn("вопрос", "ответ"); err != nil {
			t.Fatalf("AppendTurn() error = %v, want nil", err)
		}

		history := chat.Messages()
		history[0].Content = "изменено"

		if got := chat.Messages()[0].Content; got != "вопрос" {
			t.Errorf("Messages()[0].Content = %q, want %q: изменение копии затронуло диалог", got, "вопрос")
		}
	})
}
