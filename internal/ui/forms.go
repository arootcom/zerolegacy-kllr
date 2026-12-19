package ui

import (
	"fmt"
	"html"

	"github.com/mappu/miqt/qt6"
)

// dialogMargin — поле содержимого окна по краям: отступ от рамки окна до полей
// и кнопок.
const dialogMargin = 24

// newDialogLayout создает вертикальную раскладку окна с полями.
func newDialogLayout() *qt6.QVBoxLayout {
	layout := qt6.NewQVBoxLayout2()
	layout.QLayout.SetContentsMargins(dialogMargin, dialogMargin, dialogMargin, dialogMargin)
	layout.QBoxLayout.SetSpacing(14)
	return layout
}

// addField добавляет в форму блок из подписи и расположенного под ней элемента управления.
// Элементы из trailing встают в строку подписи справа.
func addField(form *qt6.QVBoxLayout, label string, control *qt6.QWidget, trailing ...*qt6.QWidget) {
	block := qt6.NewQVBoxLayout2()
	block.QLayout.SetContentsMargins(0, 0, 0, 0)
	block.QBoxLayout.SetSpacing(6)

	head := qt6.NewQHBoxLayout2()
	head.QLayout.SetContentsMargins(0, 0, 0, 0)
	caption := qt6.NewQLabel3(label)
	setObjectName(caption.QWidget, "fieldLabel")
	head.QBoxLayout.AddWidget(caption.QWidget)
	if len(trailing) > 0 {
		head.QBoxLayout.AddStretch()
		for _, w := range trailing {
			head.QBoxLayout.AddWidget(w)
		}
	}
	block.QBoxLayout.AddLayout(head.QLayout)
	block.QBoxLayout.AddWidget(control)

	form.QBoxLayout.AddLayout(block.QLayout)
}

// addButtonRow добавляет строку кнопок: left прижаты к левому краю, right — к правому.
func addButtonRow(form *qt6.QVBoxLayout, left []*qt6.QWidget, right ...*qt6.QWidget) {
	row := qt6.NewQHBoxLayout2()
	row.QLayout.SetContentsMargins(0, 0, 0, 0)
	row.QBoxLayout.SetSpacing(8)
	for _, w := range left {
		row.QBoxLayout.AddWidget(w)
	}
	row.QBoxLayout.AddStretch()
	for _, w := range right {
		row.QBoxLayout.AddWidget(w)
	}
	form.QBoxLayout.AddLayout(row.QLayout)
}

// newChip создает бейдж с меткой, как «500K» и «Vision» у моделей.
func newChip(text string, parent *qt6.QWidget) *qt6.QLabel {
	chip := qt6.NewQLabel5(text, parent)
	setObjectName(chip.QWidget, "chip")
	return chip
}

// newErrorLabel создает строку для сообщения об ошибке. Строка всегда занимает место,
// чтобы окно не меняло высоту, когда появляется ошибка.
func newErrorLabel(parent *qt6.QWidget) *qt6.QLabel {
	label := qt6.NewQLabel5(" ", parent)
	setObjectName(label.QWidget, "error")
	return label
}

// coloredText оформляет строку результата заданным цветом. Текст экранируется, потому
// что метка показывает его как размеченный.
func coloredText(text, color string) string {
	return fmt.Sprintf("<span style=\"color:%s\">%s</span>", color, html.EscapeString(text))
}
