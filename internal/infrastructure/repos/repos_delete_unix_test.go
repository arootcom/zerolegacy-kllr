//go:build unix

package repos

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/arootcom/zerolegacy-kllr/internal/domain"
)

// Неудачное удаление на настоящем диске (UC-0011, поток 5а): Store.Delete падает
// уже после того, как пометил имя удаляемым. Клон не тронут — .git на месте, остаток
// по-прежнему репозиторий и виден в списке; ошибка — доменная, имя снова не помечено
// удаляемым, повторное удаление проходит. Остановку на первой ошибке посреди клона
// проверяет TestRemoveClone с подменяемой функцией удаления: у Store.Delete такого
// параметра нет.
//
// Ошибку создает операционная система: предел открытых файлов опускается так, что
// любой новый open отклоняется, а удаление начинается с чтения каталога. Способ
// не зависит ни от того, сколько файлов уже открыто в процессе, ни от устройства
// os.RemoveAll.
func TestStore_DeleteFailedOnDisk(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	clone := makeClone(t, dir, "kllr")
	store := New(dir)

	restore := blockNewOpenFiles(t)
	err := store.Delete(ctx, "kllr")
	restore()

	if !errors.Is(err, domain.ErrRepositoryDelete) {
		t.Fatalf("Delete() error = %v, want domain.ErrRepositoryDelete", err)
	}
	// Условие проверено: отказал open каталога клона — первое действие удаления
	// после пометки имени. Иначе падение произошло бы до пометки, как в TestStore_Delete.
	if message := err.Error(); !strings.Contains(message, "open "+clone+":") || !strings.Contains(strings.ToLower(message), "too many open files") {
		t.Errorf("Delete() error = %v, want the open of %s refused by the limit of open files", err, clone)
	}
	for _, path := range []string{filepath.Join(clone, ".git", "objects"), filepath.Join(clone, "src", "main.go"), filepath.Join(clone, "README.md")} {
		if !exists(path) {
			t.Errorf("%s is gone: a failed Delete() must leave the clone as it was", path)
		}
	}
	if names := repositoryNames(listRepositories(t, store)); strings.Join(names, ",") != "kllr" {
		t.Errorf("List() = %v, want [kllr]: the failed clone stays in the list", names)
	}
	if has, err := store.Has(ctx, "kllr"); err != nil || !has {
		t.Errorf(`Has("kllr") after the failure = %v, %v, want true, nil`, has, err)
	}
	if store.isDeleting("kllr") {
		t.Errorf("kllr is still marked as deleting after the failure")
	}

	// Повторное удаление проходит: остаток уходит тем же способом.
	if err := store.Delete(ctx, "kllr"); err != nil {
		t.Fatalf("second Delete() error = %v, want nil", err)
	}
	if !gone(clone) {
		t.Errorf("clone directory is left behind after the second Delete()")
	}
}

// blockNewOpenFiles опускает предел открытых файлов процесса до наименьшего
// свободного номера дескриптора: с этого момента любой новый open отклоняется
// ошибкой «too many open files». Возвращает функцию, которая восстанавливает прежний
// предел; по окончании теста предел восстанавливается в любом случае.
func blockNewOpenFiles(t *testing.T) (restore func()) {
	t.Helper()

	// open возвращает наименьший свободный номер — его и запросит следующий open.
	probe, err := os.Create(filepath.Join(t.TempDir(), "probe"))
	if err != nil {
		t.Fatalf("find a free file descriptor: %v", err)
	}
	next := probe.Fd()
	if err := probe.Close(); err != nil {
		t.Fatalf("close the probe file: %v", err)
	}

	var original syscall.Rlimit
	if err := syscall.Getrlimit(syscall.RLIMIT_NOFILE, &original); err != nil {
		t.Fatalf("get the limit of open files: %v", err)
	}
	limited := syscall.Rlimit{Cur: uint64(next), Max: original.Max}
	if err := syscall.Setrlimit(syscall.RLIMIT_NOFILE, &limited); err != nil {
		t.Fatalf("set the limit of open files: %v", err)
	}
	restore = func() {
		if err := syscall.Setrlimit(syscall.RLIMIT_NOFILE, &original); err != nil {
			t.Errorf("restore the limit of open files: %v", err)
		}
	}
	t.Cleanup(restore)
	return restore
}
