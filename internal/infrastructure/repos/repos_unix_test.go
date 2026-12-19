//go:build unix

package repos

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Клонирование из «медленного» источника отменяют посреди команды. Источник —
// помощник транспорта git-remote-slow, который вместо ответа спит: так команда
// стоит с живыми сыновними процессами, пока её не отменят.
func TestStore_Clone_CancelledMidway(t *testing.T) {
	requireGit(t)

	bin := t.TempDir()
	helper := "#!/bin/sh\nsleep 30\n"
	if err := os.WriteFile(filepath.Join(bin, "git-remote-slow"), []byte(helper), 0o700); err != nil {
		t.Fatalf("write git-remote-slow: %v", err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))

	dir := filepath.Join(t.TempDir(), "repos")
	store := New(dir)
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(500 * time.Millisecond)
		cancel()
	}()

	start := time.Now()
	err := store.Clone(ctx, "slow::"+filepath.Join(t.TempDir(), "repo.git"), "slow", "glpat-secret")
	elapsed := time.Since(start)

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Clone() error = %v, want context.Canceled", err)
	}
	// Без остановки группы процессов команда ждала бы окончания sleep в помощнике.
	if elapsed > 5*time.Second {
		t.Errorf("cancelled Clone() took %s, want a prompt return", elapsed)
	}
	if _, statErr := os.Stat(filepath.Join(dir, "slow")); !errors.Is(statErr, os.ErrNotExist) {
		t.Errorf("cancelled clone left a directory: %v", statErr)
	}
	// Группа процессов остановлена целиком: иначе помощник транспорта досыпал бы свои 30 секунд.
	if left := runningProcesses("sleep 30"); left != 0 {
		t.Errorf("%d processes of the transport helper are still running after cancel", left)
	}
}

// runningProcesses считает процессы системы с заданной командной строкой.
func runningProcesses(want string) int {
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return 0
	}
	count := 0
	for _, entry := range entries {
		raw, err := os.ReadFile(filepath.Join("/proc", entry.Name(), "cmdline"))
		if err != nil || strings.TrimSpace(strings.ReplaceAll(string(raw), "\x00", " ")) != want {
			continue
		}
		count++
	}
	return count
}
