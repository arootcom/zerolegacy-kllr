package usecase

import (
	"context"
	"fmt"
	"path"
	"strings"
)

// ShellEnvironment — окружение, в котором открывается терминал (порт).
type ShellEnvironment interface {
	// Shell возвращает путь к исполняемому файлу оболочки пользователя.
	Shell(ctx context.Context) (string, error)
	// HomeDir возвращает домашний каталог пользователя.
	HomeDir(ctx context.Context) (string, error)
}

// TerminalLaunch — где запускать оболочку нового терминала.
type TerminalLaunch struct {
	Shell     string // путь к исполняемому файлу оболочки
	ShellName string // название оболочки для строки панели терминала, например "bash"
	Dir       string // каталог, в котором начинается оболочка
}

// OpenTerminalUseCase определяет оболочку и каталог нового терминала (UC-0009).
type OpenTerminalUseCase struct {
	env ShellEnvironment
}

// NewOpenTerminalUseCase создает сценарий открытия терминала.
func NewOpenTerminalUseCase(env ShellEnvironment) *OpenTerminalUseCase {
	return &OpenTerminalUseCase{env: env}
}

// Do возвращает параметры запуска: оболочка пользователя и её домашний каталог.
func (uc *OpenTerminalUseCase) Do(ctx context.Context) (TerminalLaunch, error) {
	if err := ctx.Err(); err != nil {
		return TerminalLaunch{}, fmt.Errorf("open terminal: %w", err)
	}

	shell, err := uc.env.Shell(ctx)
	if err != nil {
		return TerminalLaunch{}, fmt.Errorf("open terminal: %w", err)
	}
	dir, err := uc.env.HomeDir(ctx)
	if err != nil {
		return TerminalLaunch{}, fmt.Errorf("open terminal: %w", err)
	}
	if strings.TrimSpace(shell) == "" || strings.TrimSpace(dir) == "" {
		return TerminalLaunch{}, fmt.Errorf("open terminal: shell or home directory is not set")
	}
	return TerminalLaunch{
		Shell:     shell,
		ShellName: path.Base(shell),
		Dir:       dir,
	}, nil
}
