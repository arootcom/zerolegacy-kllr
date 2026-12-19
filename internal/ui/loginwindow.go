package ui

import (
	"context"
	"errors"

	"github.com/mappu/miqt/qt6"

	"github.com/arootcom/zerolegacy-kllr/internal/domain"
	"github.com/arootcom/zerolegacy-kllr/internal/usecase"
)

// LoginWindow — окно входа: пользователь вводит имя, без имени дальше не пускает (UC-0001).
type LoginWindow struct {
	ctx       context.Context
	enterName *usecase.EnterNameUseCase

	dialog   *qt6.QDialog
	nameEdit *qt6.QLineEdit
	hint     *qt6.QLabel

	userName string
}

// NewLoginWindow собирает окно входа и связывает его со сценарием входа.
func NewLoginWindow(ctx context.Context, enterName *usecase.EnterNameUseCase) *LoginWindow {
	w := &LoginWindow{
		ctx:       ctx,
		enterName: enterName,
	}

	w.dialog = qt6.NewQDialog2()
	w.dialog.SetWindowTitle("Вход")
	w.dialog.SetFixedWidth(360)

	// Рамку окно рисует само: строка «Вход» с кнопкой «закрыть», скругленные углы (UC-0006).
	layout := qt6.NewQVBoxLayout2()
	layout.QLayout.SetContentsMargins(28, 8, 28, 24)
	layout.QBoxLayout.SetSpacing(12)
	frameDialog(w.dialog, "Вход", layout)

	prompt := qt6.NewQLabel3("Введите ваше имя")
	setObjectName(prompt.QWidget, "title")
	layout.QBoxLayout.AddWidget(prompt.QWidget)

	w.nameEdit = qt6.NewQLineEdit3("")
	w.nameEdit.SetPlaceholderText("Имя")
	w.nameEdit.OnReturnPressed(w.submit)
	w.nameEdit.OnTextChanged(w.onNameChanged)
	layout.QBoxLayout.AddWidget(w.nameEdit.QWidget)

	// Подсказка всегда занимает строку, чтобы окно не меняло высоту, когда она появляется.
	w.hint = qt6.NewQLabel3(" ")
	setObjectName(w.hint.QWidget, "hint")
	layout.QBoxLayout.AddWidget(w.hint.QWidget)

	button := qt6.NewQPushButton3("Продолжить")
	setObjectName(button.QWidget, "primary")
	button.SetDefault(true)
	button.OnClicked(w.submit)
	layout.QBoxLayout.AddWidget(button.QWidget)

	w.dialog.AdjustSize()

	return w
}

// Run показывает окно входа и ждет, пока пользователь введет имя или закроет окно.
// Возвращает имя и true, если имя введено; иначе — пустую строку и false.
func (w *LoginWindow) Run() (string, bool) {
	if w.dialog.Exec() != int(qt6.QDialog__Accepted) {
		return "", false
	}
	return w.userName, true
}

// onNameChanged убирает подсказку, как только пользователь начал вводить имя.
func (w *LoginWindow) onNameChanged(string) {
	w.hint.SetText(" ")
}

// submit вызывается по кнопке «Продолжить» и по Enter в поле имени.
// Сценарий синхронный и мгновенный, поэтому горутина здесь не нужна.
func (w *LoginWindow) submit() {
	out, err := w.enterName.Do(w.ctx, w.nameEdit.Text())
	switch {
	case errors.Is(err, domain.ErrEmptyName):
		w.hint.SetText("Введите имя, чтобы продолжить")
	case err != nil:
		w.hint.SetText("Не удалось выполнить вход")
	default:
		w.userName = out.UserName
		w.dialog.Accept()
	}
}
