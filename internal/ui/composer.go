package ui

import (
	"math"
	"strings"

	"github.com/mappu/miqt/qt6"
)

const (
	promptPlaceholder = "Напишите сообщение…"
	promptHint        = "Enter — отправить · Shift+Enter — новая строка"

	sendGlyph   = "↑"
	sendTooltip = "Отправить (Enter)"
	stopGlyph   = "■"
	stopTooltip = "Остановить ожидание ответа"

	// Поле ввода растет вместе с текстом от двух до восьми строк, дальше листает.
	minPromptLines = 2
	maxPromptLines = 8
)

// Composer — поле ввода сообщения внизу чата: многострочный текст, выбор модели
// и круглая кнопка отправки, как в ZCode. Пока агент отвечает, кнопка останавливает ожидание.
type Composer struct {
	widget  *qt6.QWidget
	input   *qt6.QPlainTextEdit
	models  *qt6.QComboBox
	sendBtn *qt6.QPushButton
	busy    bool
	onSend  func(text string)
	onStop  func()
}

// NewComposer собирает поле ввода и ставит в него курсор.
func NewComposer(parent *qt6.QWidget) *Composer {
	c := &Composer{}

	c.widget = qt6.NewQWidget(parent)
	setObjectName(c.widget, "composer")
	layout := qt6.NewQVBoxLayout2()
	layout.QLayout.SetContentsMargins(14, 12, 12, 10)
	layout.QBoxLayout.SetSpacing(8)
	c.widget.SetLayout(layout.QLayout)

	c.input = qt6.NewQPlainTextEdit(c.widget)
	setObjectName(c.input.QWidget, "prompt")
	c.input.SetPlaceholderText(promptPlaceholder)
	c.input.SetTabChangesFocus(true)
	// Без полосы прокрутки: Qt пересчитывает ее диапазон, когда поле еще не выросло,
	// и после роста показывает устаревшую полосу. Поле само следует за курсором.
	c.input.SetVerticalScrollBarPolicy(qt6.ScrollBarAlwaysOff)
	layout.QBoxLayout.AddWidget(c.input.QWidget)

	foot := qt6.NewQHBoxLayout2()
	foot.QLayout.SetContentsMargins(0, 0, 0, 0)
	foot.QBoxLayout.SetSpacing(8)
	hint := qt6.NewQLabel5(promptHint, c.widget)
	setObjectName(hint.QWidget, "promptHint")
	foot.QBoxLayout.AddWidget2(hint.QWidget, 1)
	c.models = qt6.NewQComboBox(c.widget)
	setObjectName(c.models.QWidget, "modelPicker")
	c.models.SetSizeAdjustPolicy(qt6.QComboBox__AdjustToContents)
	foot.QBoxLayout.AddWidget(c.models.QWidget)
	c.sendBtn = qt6.NewQPushButton5(sendGlyph, c.widget)
	setObjectName(c.sendBtn.QWidget, "sendButton")
	c.sendBtn.SetFixedSize2(32, 32)
	c.sendBtn.OnClicked(c.onButtonClicked)
	foot.QBoxLayout.AddWidget(c.sendBtn.QWidget)
	layout.QBoxLayout.AddLayout(foot.QLayout)

	c.input.OnTextChanged(c.onTextChanged)
	c.input.OnKeyPressEvent(func(super func(e *qt6.QKeyEvent), e *qt6.QKeyEvent) {
		if isSendKey(e) {
			c.submit()
			return // событие не передается дальше: перевода строки не будет
		}
		super(e)
	})

	c.fitInputHeight()
	c.updateSendButton()
	c.input.SetFocus()
	return c
}

// Widget возвращает виджет поля ввода — его добавляют в раскладку части чата.
func (c *Composer) Widget() *qt6.QWidget {
	return c.widget
}

// OnSend задает обработчик отправленного сообщения; текст передается без пробелов по краям.
func (c *Composer) OnSend(handler func(text string)) {
	c.onSend = handler
}

// OnStop задает обработчик остановки ожидания ответа.
func (c *Composer) OnStop(handler func()) {
	c.onStop = handler
}

// Focus возвращает курсор в поле ввода.
func (c *Composer) Focus() {
	c.input.SetFocus()
}

// SetModels заполняет выбор моделями из настроек; current остается выбранным,
// если она есть в новом списке.
func (c *Composer) SetModels(models []string, current string) {
	c.models.Clear()
	selected := 0
	for i, id := range models {
		c.models.AddItem(id)
		if id == current {
			selected = i
		}
	}
	if c.models.Count() > 0 {
		c.models.SetCurrentIndex(selected)
	}
}

// CurrentModel возвращает выбранную модель; пустая строка — если выбирать не из чего.
func (c *Composer) CurrentModel() string {
	if c.models.Count() == 0 {
		return ""
	}
	return c.models.CurrentText()
}

// SetBusy переключает поле в режим ожидания ответа и обратно: кнопка отправки
// превращается в «остановить», выбор модели недоступен.
func (c *Composer) SetBusy(busy bool) {
	c.busy = busy
	c.models.SetEnabled(!busy)
	if busy {
		c.sendBtn.SetText(stopGlyph)
		c.sendBtn.SetToolTip(stopTooltip)
	} else {
		c.sendBtn.SetText(sendGlyph)
		c.sendBtn.SetToolTip(sendTooltip)
	}
	c.updateSendButton()
}

// isSendKey сообщает, что нажатие — это Enter для отправки: без Shift, иначе вводится перевод строки.
func isSendKey(e *qt6.QKeyEvent) bool {
	if e.Key() != int(qt6.Key_Return) && e.Key() != int(qt6.Key_Enter) {
		return false
	}
	return e.Modifiers()&qt6.ShiftModifier == 0
}

func (c *Composer) onTextChanged() {
	c.fitInputHeight()
	c.updateSendButton()
}

// fitInputHeight подгоняет высоту поля под текст: оно растет вместе с ним
// до maxPromptLines строк, дальше появляется прокрутка.
func (c *Composer) fitInputHeight() {
	metrics := qt6.NewQFontMetricsF(c.input.Font())
	doc := c.input.Document()
	lines := min(max(c.promptLines(metrics), minPromptLines), maxPromptLines)
	height := int(float64(lines)*metrics.LineSpacing()+2*doc.DocumentMargin()) + 2
	c.input.SetFixedHeight(height)
	c.input.EnsureCursorVisible()
}

// promptLines считает видимые строки текста: абзацы плюс переносы длинных абзацев
// по ширине поля. Счетчик абзацев самого Qt внутри обработки изменения текста еще
// старый, поэтому строки считаются по тексту.
func (c *Composer) promptLines(metrics *qt6.QFontMetricsF) int {
	width := float64(c.input.Viewport().Width()) - 2*c.input.Document().DocumentMargin()
	lines := 0
	for _, paragraph := range strings.Split(c.input.ToPlainText(), "\n") {
		paragraphLines := 1
		if width > 0 {
			paragraphLines = max(1, int(math.Ceil(float64(lineWidth(metrics, paragraph))/width)))
		}
		lines += paragraphLines
	}
	return lines
}

// updateSendButton делает кнопку доступной, только если есть что отправить.
func (c *Composer) updateSendButton() {
	c.sendBtn.SetEnabled(c.busy || strings.TrimSpace(c.input.ToPlainText()) != "")
}

func (c *Composer) onButtonClicked() {
	if !c.busy {
		c.submit()
		return
	}
	if c.onStop != nil {
		c.onStop()
	}
}

// submit очищает поле и передает сообщение обработчику.
func (c *Composer) submit() {
	if c.busy || c.onSend == nil {
		return
	}
	text := strings.TrimSpace(c.input.ToPlainText())
	if text == "" {
		return
	}
	c.input.Clear()
	c.onSend(text)
}
