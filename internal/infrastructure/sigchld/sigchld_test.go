//go:build linux && amd64

package sigchld

import (
	"errors"
	"os"
	"os/exec"
	"os/signal"
	"syscall"
	"testing"
	"time"
	"unsafe"
)

// Состояние SIGCHLD проверяется прямым системным вызовом: cgo в тестовых файлах
// не поддерживается, а структуру sigaction ядра для x86-64 проще повторить здесь,
// чем подключать ради теста библиотеку.
type kernelSigaction struct {
	handler  uintptr
	flags    uint64
	restorer uintptr
	mask     uint64
}

const (
	defaultAction = 0 // SIG_DFL
	ignoreAction  = 1 // SIG_IGN

	saNoCLDStop  = 0x1
	saNoCLDWait  = 0x2
	foreignEntry = 0xdeadbeef
)

func setSIGCHLD(t *testing.T, action kernelSigaction) {
	t.Helper()
	_, _, errno := syscall.Syscall6(syscall.SYS_RT_SIGACTION, uintptr(syscall.SIGCHLD),
		uintptr(unsafe.Pointer(&action)), 0, 8, 0, 0)
	if errno != 0 {
		t.Fatalf("set the SIGCHLD action: %v", errno)
	}
}

func currentSIGCHLD(t *testing.T) kernelSigaction {
	t.Helper()
	var action kernelSigaction
	_, _, errno := syscall.Syscall6(syscall.SYS_RT_SIGACTION, uintptr(syscall.SIGCHLD),
		0, uintptr(unsafe.Pointer(&action)), 8, 0, 0)
	if errno != 0 {
		t.Fatalf("read the SIGCHLD action: %v", errno)
	}
	return action
}

// ignoreChildren отдает SIGCHLD игнорированию: как обработчик Qt с SA_NOCLDWAIT,
// оно заставляет ядро убирать завершившиеся процессы, не оставляя их для ожидания.
func ignoreChildren(t *testing.T) {
	t.Helper()
	setSIGCHLD(t, kernelSigaction{handler: ignoreAction})
}

// installQtHandler ставит обработчик с флагами обработчика Qt. Адрес функции
// фиктивный: сигнал не приходит, пока он стоит, поэтому он не вызывается.
func installQtHandler(t *testing.T) {
	t.Helper()
	t.Cleanup(func() {
		if err := Init(); err != nil {
			t.Errorf("Init() in cleanup error = %v", err)
		}
	})
	setSIGCHLD(t, kernelSigaction{handler: foreignEntry, flags: saNoCLDStop | saNoCLDWait})
}

// requiresDefault проверяет, что SIGCHLD остался с действием по умолчанию.
func requiresDefault(t *testing.T, after string) {
	t.Helper()
	if got := currentSIGCHLD(t).handler; got != defaultAction {
		t.Errorf("SIGCHLD handler %s = %d, want SIG_DFL", after, got)
	}
}

func TestInit_LeavesSIGCHLDDefault(t *testing.T) {
	ignoreChildren(t)

	if err := Init(); err != nil {
		t.Fatalf("Init() error = %v", err)
	}
	requiresDefault(t, "after Init()")
}

func TestInit_Twice(t *testing.T) {
	if err := Init(); err != nil {
		t.Fatalf("Init() error = %v", err)
	}
	if err := Init(); err != nil {
		t.Fatalf("second Init() error = %v", err)
	}
	requiresDefault(t, "after two Init()")
}

// runExitThree запускает программу, которая завершается с кодом 3, и возвращает
// ошибку запуска.
func runExitThree() error {
	return exec.Command("/bin/sh", "-c", "exit 3").Run()
}

// exitedWithThree сообщает, что ошибка — завершение программы с кодом 3.
func exitedWithThree(err error) bool {
	var exitErr *exec.ExitError
	return errors.As(err, &exitErr) && exitErr.ExitCode() == 3
}

func TestRestore_ReplacesIgnoring(t *testing.T) {
	if err := Init(); err != nil {
		t.Fatalf("Init() error = %v", err)
	}
	ignoreChildren(t)

	if err := Restore(); err != nil {
		t.Fatalf("Restore() error = %v", err)
	}
	requiresDefault(t, "after Restore()")
}

func TestRestore_KeepsDefault(t *testing.T) {
	if err := Init(); err != nil {
		t.Fatalf("Init() error = %v", err)
	}

	if err := Restore(); err != nil {
		t.Fatalf("Restore() error = %v", err)
	}
	requiresDefault(t, "after Restore()")
}

// Чужой обработчик остается на месте: терминал узнает о завершении оболочки по
// нему. Убирается только SA_NOCLDWAIT — завершившиеся процессы должны остаться
// ожидаемыми.
func TestRestore_KeepsForeignHandler(t *testing.T) {
	installQtHandler(t)

	if err := Restore(); err != nil {
		t.Fatalf("Restore() error = %v", err)
	}
	got := currentSIGCHLD(t)
	if got.handler != foreignEntry {
		t.Errorf("SIGCHLD handler after Restore() = %#x, want the foreign one kept", got.handler)
	}
	if got.flags&saNoCLDWait != 0 {
		t.Errorf("SIGCHLD flags after Restore() = %#x, want SA_NOCLDWAIT cleared", got.flags)
	}
	if got.flags&saNoCLDStop == 0 {
		t.Errorf("SIGCHLD flags after Restore() = %#x, want SA_NOCLDSTOP kept", got.flags)
	}
}

func TestRestore_LetsExecWaitForChild(t *testing.T) {
	ignoreChildren(t)

	// Пока SIGCHLD отдан чужому обработчику, завершение дочернего процесса
	// теряется: так пропадал результат клонирования после открытия терминала.
	if err := runExitThree(); exitedWithThree(err) {
		t.Fatalf("with SIGCHLD ignored the child was awaited: %v", err)
	}

	if err := Restore(); err != nil {
		t.Fatalf("Restore() error = %v", err)
	}
	if err := runExitThree(); !exitedWithThree(err) {
		t.Fatalf("run after Restore() error = %v, want exit code 3", err)
	}
}

// TestInit_KeepsGoAbleToNotify проверяет, что после Init рантайм не считает сигнал
// своим и os/signal сможет получать его, если когда-нибудь понадобится.
func TestInit_KeepsGoAbleToNotify(t *testing.T) {
	if err := Init(); err != nil {
		t.Fatalf("Init() error = %v", err)
	}
	ch := make(chan os.Signal, 1)
	t.Cleanup(func() {
		signal.Stop(ch)
		if err := Init(); err != nil {
			t.Errorf("Init() in cleanup error = %v", err)
		}
	})
	signal.Notify(ch, syscall.SIGCHLD)

	if err := runExitThree(); !exitedWithThree(err) {
		t.Fatalf("run error = %v, want exit code 3", err)
	}
	select {
	case <-ch:
	case <-time.After(5 * time.Second):
		t.Fatal("SIGCHLD was not delivered after Notify")
	}
}
