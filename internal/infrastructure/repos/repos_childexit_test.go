package repos

import (
	"context"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"syscall"
	"testing"

	"github.com/arootcom/zerolegacy-kllr/internal/infrastructure/sigchld"
)

// Клонирование идет вслед за процессами Qt — например, за открытым терминалом, —
// после которых сигнал завершения дочерних процессов отдан обработчику Qt: с ним
// завершившийся git убирает ядро, и не дождаться его выхода. Store делает
// завершившиеся процессы ожидаемыми перед запуском (ADR-0006).
func TestStore_Clone_AfterQtChildProcess(t *testing.T) {
	requireGit(t)
	url := sourceURL(t)
	giveSIGCHLDToQt(t)
	// Условие проверено: пока сигнал чужой, завершение дочернего процесса теряется.
	if err := exec.Command("/bin/sh", "-c", ":").Run(); err == nil {
		t.Fatal("with SIGCHLD handed over the child was awaited; the condition is not reproduced")
	}

	store := New(filepath.Join(t.TempDir(), "repos"))
	if err := store.Clone(context.Background(), url, "source", "glpat-secret"); err != nil {
		t.Fatalf("Clone() error = %v", err)
	}
	has, err := store.Has(context.Background(), "source")
	if err != nil {
		t.Fatalf("Has() error = %v", err)
	}
	if !has {
		t.Error("the clone is missing after Clone()")
	}
}

// giveSIGCHLDToQt отдает сигнал завершения дочерних процессов чужому обработчику,
// как это делает Qt при первом запуске своего процесса: завершившиеся процессы
// убирает ядро, и дождаться их нельзя. По окончании теста сигнал возвращается к
// действию по умолчанию.
func giveSIGCHLDToQt(t *testing.T) {
	t.Helper()
	ch := make(chan os.Signal, 1)
	t.Cleanup(func() {
		signal.Stop(ch)
		if err := sigchld.Restore(); err != nil {
			t.Errorf("restore SIGCHLD after the test: %v", err)
		}
	})
	signal.Notify(ch, syscall.SIGCHLD)
	signal.Ignore(syscall.SIGCHLD)
}
