// Package shellenv описывает окружение пользователя, в котором открывается терминал:
// какую оболочку запускать и в каком каталоге она начинается.
package shellenv

import (
	"context"
	"fmt"
	"os"

	"github.com/arootcom/zerolegacy-kllr/internal/usecase"
)

// defaultShell — оболочка, когда переменная окружения SHELL не задана или ведет
// не к исполняемому файлу. В контейнере приложения SHELL не задана.
const defaultShell = "/bin/bash"

// Environment — окружение пользователя из переменных окружения процесса.
// Реализует usecase.ShellEnvironment.
type Environment struct{}

// New создает окружение.
func New() *Environment {
	return &Environment{}
}

var _ usecase.ShellEnvironment = (*Environment)(nil)

// Shell возвращает оболочку из переменной окружения SHELL, если по этому пути лежит
// исполняемый файл, иначе — /bin/bash.
func (e *Environment) Shell(ctx context.Context) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", fmt.Errorf("shell: %w", err)
	}
	if shell := os.Getenv("SHELL"); executable(shell) {
		return shell, nil
	}
	return defaultShell, nil
}

// HomeDir возвращает домашний каталог пользователя.
func (e *Environment) HomeDir(ctx context.Context) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", fmt.Errorf("home directory: %w", err)
	}
	dir, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("home directory: %w", err)
	}
	return dir, nil
}

// executable сообщает, что по пути path лежит исполняемый файл.
func executable(path string) bool {
	if path == "" {
		return false
	}
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular() && info.Mode().Perm()&0o111 != 0
}
