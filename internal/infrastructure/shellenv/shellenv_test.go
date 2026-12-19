package shellenv

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestEnvironment(t *testing.T) {
	ctx := context.Background()
	env := New()

	t.Run("оболочка из переменной окружения", func(t *testing.T) {
		shell := filepath.Join(t.TempDir(), "myshell")
		if err := os.WriteFile(shell, []byte("#!/bin/sh\n"), 0o755); err != nil {
			t.Fatalf("write shell: %v", err)
		}
		t.Setenv("SHELL", shell)

		got, err := env.Shell(ctx)
		if err != nil {
			t.Fatalf("Shell() error = %v, want nil", err)
		}
		if got != shell {
			t.Errorf("Shell() = %q, want %q", got, shell)
		}
	})

	t.Run("переменная не задана — /bin/bash", func(t *testing.T) {
		t.Setenv("SHELL", "")

		got, err := env.Shell(ctx)
		if err != nil {
			t.Fatalf("Shell() error = %v, want nil", err)
		}
		if got != "/bin/bash" {
			t.Errorf("Shell() = %q, want /bin/bash", got)
		}
	})

	t.Run("файла по пути нет — /bin/bash", func(t *testing.T) {
		t.Setenv("SHELL", filepath.Join(t.TempDir(), "missing"))

		got, err := env.Shell(ctx)
		if err != nil {
			t.Fatalf("Shell() error = %v, want nil", err)
		}
		if got != "/bin/bash" {
			t.Errorf("Shell() = %q, want /bin/bash", got)
		}
	})

	t.Run("файл не исполняемый — /bin/bash", func(t *testing.T) {
		shell := filepath.Join(t.TempDir(), "not-executable")
		if err := os.WriteFile(shell, []byte("text\n"), 0o644); err != nil {
			t.Fatalf("write file: %v", err)
		}
		t.Setenv("SHELL", shell)

		got, err := env.Shell(ctx)
		if err != nil {
			t.Fatalf("Shell() error = %v, want nil", err)
		}
		if got != "/bin/bash" {
			t.Errorf("Shell() = %q, want /bin/bash", got)
		}
	})

	t.Run("домашний каталог", func(t *testing.T) {
		home := t.TempDir()
		t.Setenv("HOME", home)

		got, err := env.HomeDir(ctx)
		if err != nil {
			t.Fatalf("HomeDir() error = %v, want nil", err)
		}
		if got != home {
			t.Errorf("HomeDir() = %q, want %q", got, home)
		}
	})

	t.Run("домашний каталог не задан", func(t *testing.T) {
		t.Setenv("HOME", "")

		if _, err := env.HomeDir(ctx); err == nil {
			t.Errorf("HomeDir() error = nil, want error")
		}
	})

	t.Run("отмененный контекст", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		if _, err := env.Shell(ctx); !errors.Is(err, context.Canceled) {
			t.Errorf("Shell() error = %v, want context.Canceled", err)
		}
		if _, err := env.HomeDir(ctx); !errors.Is(err, context.Canceled) {
			t.Errorf("HomeDir() error = %v, want context.Canceled", err)
		}
	})
}
