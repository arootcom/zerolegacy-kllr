// Package qtermwidget встраивает терминал QTermWidget — виджет оболочки из одноименной
// библиотеки (ADR-0004). Биндингов к ней в miqt нет, поэтому пакет общается с C++
// через собственный мост: виджет создает C++ и возвращает miqt-обертку QWidget.
package qtermwidget

/*
#cgo pkg-config: qtermwidget6
#cgo CXXFLAGS: -std=c++17
#include <stdlib.h>
#include "bridge.h"
*/
import "C"

import (
	"sync"
	"unsafe"

	"github.com/mappu/miqt/qt6"
)

const (
	// colorScheme — файл цветовой схемы терминала: тот же фон, что у окна, и цвета
	// палитры ZCode. Файл кладет в образ запуска Dockerfile.local; если его нет,
	// терминал открывается со схемой библиотеки по умолчанию.
	colorScheme = "/usr/share/kllr/terminal.colorscheme"

	// Терминал рисует текст сам, мимо таблицы стилей, поэтому шрифт задается ему
	// напрямую: тот же моноширинный и размер, что у остального текста окна.
	fontFamily    = "DejaVu Sans Mono"
	fontPixelSize = 14
)

// terminals — терминалы, зарегистрированные по указателю на их виджет C++. По указателю
// мост находит терминал, когда его оболочка завершилась, и снимает регистрацию,
// когда виджет уничтожен. Обращения идут из главного потока Qt.
var terminals sync.Map // unsafe.Pointer → *Terminal

// Terminal — терминал с одной оболочкой. Виджет терминала принадлежит дереву Qt:
// он удаляется вместе с родителем или вызовом Delete.
type Terminal struct {
	widget     *qt6.QWidget
	handle     unsafe.Pointer
	onFinished func()
}

// New создает терминал с родителем parent и оформляет его под тему приложения.
// Оболочка не запущена: ее запускает Start.
func New(parent *qt6.QWidget) *Terminal {
	handle := unsafe.Pointer(C.kllr_term_new(parent.UnsafePointer()))
	withCString(colorScheme, func(scheme *C.char) { C.kllr_term_set_color_scheme(handle, scheme) })
	withCString(fontFamily, func(family *C.char) { C.kllr_term_set_font(handle, family, C.int(fontPixelSize)) })
	return &Terminal{
		widget: qt6.UnsafeNewQWidget(handle),
		handle: handle,
	}
}

// Widget возвращает виджет терминала — его добавляют в раскладку.
func (t *Terminal) Widget() *qt6.QWidget {
	return t.widget
}

// Start запускает оболочку shell в каталоге dir.
func (t *Terminal) Start(shell, dir string) {
	withCString(shell, func(program *C.char) {
		withCString(dir, func(cwd *C.char) {
			C.kllr_term_start(t.handle, program, cwd)
		})
	})
}

// Focus переводит ввод с клавиатуры в терминал.
func (t *Terminal) Focus() {
	t.widget.SetFocus()
}

// OnFinished задает обработчик завершения оболочки, например по команде exit.
// Обработчик вызывается в главном потоке Qt, поэтому ему можно менять виджеты.
func (t *Terminal) OnFinished(handler func()) {
	t.onFinished = handler
	terminals.Store(t.handle, t)
	C.kllr_term_on_finished(t.handle)
}

// Delete завершает оболочку и удаляет терминал, когда управление вернется в цикл
// событий. После вызова терминалом пользоваться нельзя.
func (t *Terminal) Delete() {
	C.kllr_term_delete_later(t.handle)
}

// withCString передает строку в C++ на время вызова call: мост сразу копирует ее
// в QString, поэтому память освобождается, как только вызов вернулся.
func withCString(s string, call func(cs *C.char)) {
	cs := C.CString(s)
	defer C.free(unsafe.Pointer(cs))
	call(cs)
}

//export kllr_term_finished
func kllr_term_finished(term unsafe.Pointer) {
	if value, ok := terminals.Load(term); ok {
		value.(*Terminal).finished()
	}
}

func (t *Terminal) finished() {
	if t.onFinished != nil {
		t.onFinished()
	}
}

//export kllr_term_destroyed
func kllr_term_destroyed(term unsafe.Pointer) {
	// QTermWidget испускает destroyed дважды — сам в деструкторе и еще раз из QObject.
	// После первого вызова терминала в реестре нет, и обработчик завершения к нему
	// больше не придет.
	terminals.Delete(term)
}
