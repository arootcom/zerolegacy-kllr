package ui

import (
	"fmt"

	"github.com/mappu/miqt/qt6"
)

// Окно подтверждения удаления репозитория (UC-0011): текст с именем репозитория
// и кнопки «Отмена» и «Удалить».
const (
	// deleteRepositoryTitle — название окна в его строке.
	deleteRepositoryTitle = "Удаление репозитория"

	// deleteRepositoryTip — подсказка у корзины в строке репозитория.
	deleteRepositoryTip = "Удалить репозиторий"

	deleteRepositoryLabel = "Удалить"
)

// deleteRepositoryText складывает текст подтверждения с именем репозитория.
func deleteRepositoryText(name string) string {
	return fmt.Sprintf("Удалить репозиторий „%s“? Клон будет удалён с файловой системы безвозвратно.", name)
}

// runDeleteRepositoryDialog открывает окно подтверждения удаления репозитория name
// и ждет, пока оно закроется. Окно модальное: пока оно открыто, основное окно
// заблокировано — как при открытом окне «Новый репозиторий». Возвращает true, только
// когда нажали «Удалить»: «Отмена», Enter, Esc и кнопка «закрыть» закрывают окно
// без удаления.
func runDeleteRepositoryDialog(parent *qt6.QWidget, name string) bool {
	dialog := qt6.NewQDialog(parent)
	dialog.SetWindowTitle(deleteRepositoryTitle)
	dialog.SetFixedWidth(repositoryDialogWidth)
	// Окно больше не нужно, когда закрылось: освобождается, когда управление вернется
	// в цикл событий.
	defer dialog.DeleteLater()

	// Рамку окно рисует само: название в строке сверху, кнопка «закрыть» (UC-0006).
	form := newDialogLayout()
	frameDialog(dialog, deleteRepositoryTitle, form)

	// Текст — обычный текст, а не разметка: имя репозитория — имя каталога, и оно
	// показывается как есть, даже если похоже на тег.
	text := qt6.NewQLabel5(deleteRepositoryText(name), dialog.QWidget)
	text.SetTextFormat(qt6.PlainText)
	text.SetWordWrap(true)
	// Ширина текста известна заранее — по ширине окна без полей. С ней Qt рассчитывает
	// высоту окна по перенесенному тексту; иначе ширина берется на глаз и окно
	// получается выше, чем нужно.
	text.SetFixedWidth(repositoryDialogWidth - 2*dialogMargin)
	form.QBoxLayout.AddWidget(text.QWidget)

	// «Отмена» — кнопка по умолчанию, она же получает фокус при открытии. «Удалить»
	// не становится кнопкой по умолчанию, даже когда на ней фокус: Enter закрывает
	// окно без удаления, удаление начинается только нажатием «Удалить».
	cancel := qt6.NewQPushButton3(cancelLabel)
	cancel.SetDefault(true)
	cancel.OnClicked(dialog.Reject)

	remove := qt6.NewQPushButton3(deleteRepositoryLabel)
	setObjectName(remove.QWidget, "danger")
	remove.SetAutoDefault(false)
	remove.OnClicked(dialog.Accept)

	addButtonRow(form, nil, cancel.QWidget, remove.QWidget)

	dialog.AdjustSize()
	cancel.SetFocus()

	return dialog.Exec() == int(qt6.QDialog__Accepted)
}
