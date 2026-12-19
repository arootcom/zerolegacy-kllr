// Package sigchld согласует обработчик сигнала завершения дочерних процессов
// (SIGCHLD) у Qt и рантайма Go (ADR-0006).
//
// Приложение запускает процессы двумя способами: оболочку терминала и внешние
// программы для ссылок — Qt через QProcess, git — рантайм Go через os/exec.
// При первом запуске своего процесса Qt ставит на SIGCHLD собственный обработчик,
// запоминая прежний, чтобы вызывать его напрямую. Прежним оказывается обработчик
// рантайма Go, и первый завершившийся процесс обрушает приложение: рантайм
// отказывается выполнять свой обработчик не на сигнальном стеке. Даже без этого
// флаг SA_NOCLDWAIT у обработчика Qt заставляет ядро убирать завершившиеся
// процессы, и рантайм не может дождаться своего.
//
// Поэтому до первого процесса Qt сигнал оставляют без обработчика: Qt запомнит,
// что вызывать нечего. Сам обработчик Qt нужен терминалу — по нему Qt узнает о
// завершении оболочки, — поэтому перед запуском процесса Go у него убирают только
// SA_NOCLDWAIT: ожидать завершения своих процессов Go умеет и без сигнала.
//
// Получать SIGCHLD через os/signal в этом приложении нельзя: обработчик рантайма
// вытеснит обработчик Qt, и терминал перестанет замечать завершение оболочки.
package sigchld

/*
#include <signal.h>
#include <string.h>

// default_action возвращает SIGCHLD к действию по умолчанию: завершение дочернего
// процесса больше не вызывает обработчик.
static int default_action(void)
{
	struct sigaction action;
	memset(&action, 0, sizeof action);
	action.sa_handler = SIG_DFL;
	return sigaction(SIGCHLD, &action, NULL);
}

// waitable_children делает завершившиеся процессы ожидаемыми, не снимая чужой
// обработчик. С SIG_IGN и SA_NOCLDWAIT ядро убирает их само, и дождаться нельзя.
static int waitable_children(void)
{
	struct sigaction action;
	if (sigaction(SIGCHLD, NULL, &action) != 0) {
		return -1;
	}
	if (action.sa_handler == SIG_IGN) {
		return default_action();
	}
	if (action.sa_handler == SIG_DFL || !(action.sa_flags & SA_NOCLDWAIT)) {
		return 0;
	}
	action.sa_flags &= ~SA_NOCLDWAIT;
	return sigaction(SIGCHLD, &action, NULL);
}
*/
import "C"

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"
)

// interested принимает сигнал, пока Init переучивает рантайм; после Init сигнал
// не приходит.
var interested = make(chan os.Signal, 1)

// Init переводит SIGCHLD к действию по умолчанию. Вызывается один раз при запуске,
// до первого процесса Qt: тогда Qt запомнит, что обработчика нет, и нечего будет
// вызывать напрямую. К этому моменту не должно быть запущено ни одного дочернего
// процесса.
func Init() error {
	// Рантайм ставит на SIGCHLD свой обработчик еще при старте, а os/signal не
	// убирает его обратно: Reset для SIGCHLD ничего не меняет. Поэтому рантайму
	// сначала сообщают, что сигнал игнорируется, и только затем обработчик
	// снимается. Так рантайм знает, что сигнал не его, и os/signal поставит свой
	// обработчик заново, если он когда-нибудь понадобится.
	signal.Notify(interested, syscall.SIGCHLD)
	signal.Ignore(syscall.SIGCHLD)
	signal.Stop(interested)
	if _, err := C.default_action(); err != nil {
		return fmt.Errorf("default SIGCHLD action: %w", err)
	}
	return nil
}

// Restore делает завершившиеся процессы ожидаемыми для рантайма. Вызывается перед
// запуском каждого дочернего процесса средствами Go: к этому моменту Qt мог
// поставить на SIGCHLD свой обработчик.
func Restore() error {
	if _, err := C.waitable_children(); err != nil {
		return fmt.Errorf("make exited children waitable: %w", err)
	}
	return nil
}
