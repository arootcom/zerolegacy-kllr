package usecase

import (
	"context"
	"errors"
	"testing"
)

type fakeShellEnvironment struct {
	shell    string
	homeDir  string
	shellErr error
	homeErr  error
}

func (e *fakeShellEnvironment) Shell(context.Context) (string, error) {
	return e.shell, e.shellErr
}

func (e *fakeShellEnvironment) HomeDir(context.Context) (string, error) {
	return e.homeDir, e.homeErr
}

func TestOpenTerminalUseCase_Do(t *testing.T) {
	t.Run("оболочка пользователя и домашний каталог", func(t *testing.T) {
		env := &fakeShellEnvironment{shell: "/usr/bin/zsh", homeDir: "/home/user"}
		uc := NewOpenTerminalUseCase(env)

		got, err := uc.Do(context.Background())
		if err != nil {
			t.Fatalf("Do() error = %v, want nil", err)
		}
		want := TerminalLaunch{Shell: "/usr/bin/zsh", ShellName: "zsh", Dir: "/home/user"}
		if got != want {
			t.Errorf("Do() = %+v, want %+v", got, want)
		}
	})

	t.Run("оболочка не задана", func(t *testing.T) {
		uc := NewOpenTerminalUseCase(&fakeShellEnvironment{shell: " ", homeDir: "/home/user"})

		if _, err := uc.Do(context.Background()); err == nil {
			t.Errorf("Do() error = nil, want error")
		}
	})

	t.Run("каталог не задан", func(t *testing.T) {
		uc := NewOpenTerminalUseCase(&fakeShellEnvironment{shell: "/bin/bash", homeDir: ""})

		if _, err := uc.Do(context.Background()); err == nil {
			t.Errorf("Do() error = nil, want error")
		}
	})

	t.Run("ошибка окружения заворачивается", func(t *testing.T) {
		envErr := errors.New("shell lookup")
		uc := NewOpenTerminalUseCase(&fakeShellEnvironment{shellErr: envErr, homeDir: "/home/user"})

		_, err := uc.Do(context.Background())
		if !errors.Is(err, envErr) {
			t.Errorf("Do() error = %v, want wrapped %v", err, envErr)
		}
	})

	t.Run("ошибка домашнего каталога заворачивается", func(t *testing.T) {
		homeErr := errors.New("home lookup")
		uc := NewOpenTerminalUseCase(&fakeShellEnvironment{shell: "/bin/bash", homeErr: homeErr})

		_, err := uc.Do(context.Background())
		if !errors.Is(err, homeErr) {
			t.Errorf("Do() error = %v, want wrapped %v", err, homeErr)
		}
	})

	t.Run("отмененный контекст", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		uc := NewOpenTerminalUseCase(&fakeShellEnvironment{shell: "/bin/bash", homeDir: "/home/user"})

		_, err := uc.Do(ctx)
		if !errors.Is(err, context.Canceled) {
			t.Errorf("Do() error = %v, want context.Canceled", err)
		}
	})
}
