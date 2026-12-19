package ui

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/mappu/miqt/qt6"
)

// chatColumnWidth — предельная ширина столбца сообщений и поля ввода: как в ZCode,
// диалог держится полосой по центру и не растягивается на весь экран.
const chatColumnWidth = 820

// Пузырь с сообщением пользователя: предельная ширина, поля вокруг текста и запас
// ширины текста.
const (
	userBubbleMaxWidth = 600
	userBubblePaddingX = 14
	userBubblePaddingY = 10
	textWidthSlack     = 6
)

// messageTimeLayout — время рядом с сообщением.
const messageTimeLayout = "15:04"

// copyLabel — подпись кнопки копирования ответа.
const copyLabel = "Копировать"

// copiedLabel — подпись кнопки копирования после нажатия.
const copiedLabel = "Скопировано"

// ChatAction — кнопка в строке с сообщением, например «Повторить» у ошибки.
type ChatAction struct {
	Label string
	Run   func()
}

// ChatView — сообщения диалога: прокручиваемый столбец по центру части чата.
// Пока сообщений нет, показывает приветствие.
type ChatView struct {
	stack   *qt6.QStackedWidget
	scroll  *qt6.QScrollArea
	column  *qt6.QVBoxLayout
	busy    *qt6.QWidget
	lastMax int // прежняя высота прокрутки: по ней видно, был ли список внизу
}

// NewChatView собирает список сообщений; userName — как обратиться к пользователю в приветствии.
func NewChatView(parent *qt6.QWidget, userName string) *ChatView {
	v := &ChatView{}

	v.stack = qt6.NewQStackedWidget(parent)
	v.stack.AddWidget(buildWelcome(v.stack.QWidget, userName))
	v.buildScroll()
	v.stack.SetCurrentIndex(0)

	return v
}

// Widget возвращает виджет списка — его добавляют в раскладку части чата.
func (v *ChatView) Widget() *qt6.QWidget {
	return v.stack.QWidget
}

// buildWelcome собирает приветствие пустого диалога.
func buildWelcome(parent *qt6.QWidget, userName string) *qt6.QWidget {
	welcome := qt6.NewQWidget(parent)
	setObjectName(welcome, "welcome")

	layout := qt6.NewQVBoxLayout2()
	layout.QLayout.SetContentsMargins(20, 20, 20, 20)
	layout.QBoxLayout.SetSpacing(8)
	welcome.SetLayout(layout.QLayout)

	layout.QBoxLayout.AddStretch()
	title := qt6.NewQLabel5(fmt.Sprintf("Чем могу помочь, %s?", userName), welcome)
	setObjectName(title.QWidget, "welcomeTitle")
	title.SetAlignment(qt6.AlignHCenter)
	layout.QBoxLayout.AddWidget(title.QWidget)
	hint := qt6.NewQLabel5("Напишите сообщение в поле внизу — агент ответит здесь.", welcome)
	setObjectName(hint.QWidget, "welcomeHint")
	hint.SetAlignment(qt6.AlignHCenter)
	layout.QBoxLayout.AddWidget(hint.QWidget)
	layout.QBoxLayout.AddStretch()

	return welcome
}

// buildScroll собирает прокручиваемый столбец сообщений.
func (v *ChatView) buildScroll() {
	v.scroll = qt6.NewQScrollArea(v.stack.QWidget)
	setObjectName(v.scroll.QWidget, "chatScroll")
	v.scroll.SetWidgetResizable(true)
	v.scroll.SetFrameShape(qt6.QFrame__NoFrame)
	v.scroll.SetHorizontalScrollBarPolicy(qt6.ScrollBarAlwaysOff)

	content := qt6.NewQWidget2()
	setObjectName(content, "chatContent")
	outer := qt6.NewQHBoxLayout2()
	outer.QLayout.SetContentsMargins(20, 16, 20, 16)
	outer.QBoxLayout.SetSpacing(0)
	content.SetLayout(outer.QLayout)

	column := qt6.NewQWidget(content)
	setObjectName(column, "chatColumn")
	v.column = qt6.NewQVBoxLayout2()
	v.column.QLayout.SetContentsMargins(0, 0, 0, 0)
	v.column.QBoxLayout.SetSpacing(20)
	v.column.QBoxLayout.AddStretch()
	column.SetLayout(v.column.QLayout)
	centerAsColumn(column, outer)

	v.scroll.SetWidget(content)

	// Новое сообщение и изменение высоты блоков меняют диапазон прокрутки.
	// Если список был у нижнего края (не дальше страницы), он следует за содержимым;
	// прокрученное вверх место не трогает. Положение сравнивается с прежним диапазоном,
	// потому что к моменту сигнала ползунок еще стоит на старом месте.
	v.scroll.VerticalScrollBar().OnRangeChanged(func(_, max int) {
		bar := v.scroll.VerticalScrollBar()
		atBottom := bar.Value() >= v.lastMax-bar.PageStep()
		v.lastMax = max
		if atBottom {
			bar.SetValue(max)
		}
	})

	v.stack.AddWidget(v.scroll.QWidget)
}

// centerAsColumn ставит виджет полосой по центру строки: он занимает всю свободную
// ширину, но не шире chatColumnWidth, а остаток делится между полями.
func centerAsColumn(widget *qt6.QWidget, row *qt6.QHBoxLayout) {
	centerColumn(widget, row, chatColumnWidth)
}

// centerColumn ставит виджет полосой по центру строки: он занимает всю свободную
// ширину, но не шире width, а остаток делится между полями.
func centerColumn(widget *qt6.QWidget, row *qt6.QHBoxLayout, width int) {
	widget.SetMaximumWidth(width)
	widget.SetSizePolicy(*qt6.NewQSizePolicy2(qt6.QSizePolicy__Expanding, qt6.QSizePolicy__Preferred))
	row.QBoxLayout.AddStretch()
	row.QBoxLayout.AddWidget2(widget, 1)
	row.QBoxLayout.AddStretch()
}

// AddUserMessage показывает сообщение пользователя пузырем справа; под ним — имя и время.
func (v *ChatView) AddUserMessage(text, author string, at time.Time) *qt6.QWidget {
	block := qt6.NewQWidget2()
	setObjectName(block, "userMessage")
	layout := qt6.NewQVBoxLayout2()
	layout.QLayout.SetContentsMargins(0, 0, 0, 0)
	layout.QBoxLayout.SetSpacing(4)
	block.SetLayout(layout.QLayout)

	row := qt6.NewQHBoxLayout2()
	row.QLayout.SetContentsMargins(0, 0, 0, 0)

	// Пузырь — контейнер с полями раскладки и меткой текста внутри. Поля нельзя задавать
	// таблицей стилей у самой метки: та не учтет их при расчете ширины.
	bubble := qt6.NewQWidget(block)
	setObjectName(bubble, "userBubble")
	bubble.SetMaximumWidth(userBubbleMaxWidth)
	bubbleLayout := qt6.NewQVBoxLayout2()
	bubbleLayout.QLayout.SetContentsMargins(userBubblePaddingX, userBubblePaddingY, userBubblePaddingX, userBubblePaddingY)
	bubbleLayout.QBoxLayout.SetSpacing(0)
	bubble.SetLayout(bubbleLayout.QLayout)

	message := qt6.NewQLabel5(text, bubble)
	message.SetTextFormat(qt6.PlainText)
	message.SetWordWrap(true)
	message.SetTextInteractionFlags(qt6.TextSelectableByMouse)
	// Стандартный расчет размера у метки с переносом ужат «под золотое сечение»:
	// даже короткий текст переносится, чтобы сложиться в несколько строк. Пузырю нужен
	// естественный размер: ширина самой длинной строки, но не шире пузыря. Запас нужен
	// потому, что фактическая разметка на пару пикселей шире расчета по метрикам.
	naturalWidth := lineWidth(qt6.NewQFontMetricsF(message.Font()), text) + textWidthSlack
	message.OnSizeHint(func(super func() *qt6.QSize) *qt6.QSize {
		width := min(naturalWidth, userBubbleMaxWidth-2*userBubblePaddingX)
		return qt6.NewQSize2(width, message.HeightForWidth(width))
	})
	bubbleLayout.QBoxLayout.AddWidget(message.QWidget)

	row.QBoxLayout.AddStretch()
	row.QBoxLayout.AddWidget(bubble)
	layout.QBoxLayout.AddLayout(row.QLayout)

	meta := qt6.NewQLabel5(author+" · "+at.Format(messageTimeLayout), block)
	setObjectName(meta.QWidget, "meta")
	meta.SetAlignment(qt6.AlignRight | qt6.AlignVCenter)
	layout.QBoxLayout.AddWidget(meta.QWidget)

	v.add(block)
	return block
}

// lineWidth — ширина самой длинной строки текста, если его не переносить.
func lineWidth(metrics *qt6.QFontMetricsF, text string) int {
	width := 0.0
	for _, line := range strings.Split(text, "\n") {
		width = math.Max(width, metrics.HorizontalAdvance(line))
	}
	return int(math.Ceil(width))
}

// AddAgentReply показывает ответ агента: размеченный текст, под ним строка состояния
// с кнопкой копирования.
func (v *ChatView) AddAgentReply(markdown, status string) {
	block := qt6.NewQWidget2()
	setObjectName(block, "agentMessage")
	layout := qt6.NewQVBoxLayout2()
	layout.QLayout.SetContentsMargins(0, 0, 0, 0)
	layout.QBoxLayout.SetSpacing(8)
	block.SetLayout(layout.QLayout)

	text := qt6.NewQTextBrowser(block)
	setObjectName(text.QWidget, "agentText")
	text.SetReadOnly(true)
	text.SetOpenExternalLinks(true)
	text.SetVerticalScrollBarPolicy(qt6.ScrollBarAlwaysOff)
	text.SetHorizontalScrollBarPolicy(qt6.ScrollBarAlwaysOff)
	// Блок занимает ровно столько места, сколько нужно тексту.
	text.Document().DocumentLayout().OnDocumentSizeChanged(func(size *qt6.QSizeF) {
		text.SetFixedHeight(int(size.Height()) + 2)
	})
	layout.QBoxLayout.AddWidget(text.QWidget)
	text.SetMarkdown(markdown)
	decorateMarkdown(text.Document())

	statusRow := qt6.NewQHBoxLayout2()
	statusRow.QLayout.SetContentsMargins(0, 0, 0, 0)
	statusRow.QBoxLayout.SetSpacing(8)
	pill := qt6.NewQLabel5(status, block)
	setObjectName(pill.QWidget, "pill")
	statusRow.QBoxLayout.AddWidget(pill.QWidget)
	statusRow.QBoxLayout.AddStretch()
	statusRow.QBoxLayout.AddWidget(newCopyButton(block, markdown).QWidget)
	layout.QBoxLayout.AddLayout(statusRow.QLayout)

	v.add(block)
}

// newCopyButton создает кнопку «Копировать»: копирует ответ в буфер обмена
// и на полторы секунды меняет подпись на «Скопировано».
func newCopyButton(parent *qt6.QWidget, text string) *qt6.QToolButton {
	button := qt6.NewQToolButton(parent)
	button.SetText(copyLabel)
	reset := qt6.NewQTimer2(parent.QObject)
	reset.SetSingleShot(true)
	reset.OnTimeout(func() { button.SetText(copyLabel) })
	button.OnClicked(func() {
		qt6.QGuiApplication_Clipboard().SetText(text)
		button.SetText(copiedLabel)
		reset.Start(1500)
	})
	return button
}

// ShowBusy добавляет строку «Агент думает…» в конец диалога, пока идет запрос.
func (v *ChatView) ShowBusy() {
	if v.busy != nil {
		return
	}

	row := qt6.NewQWidget2()
	setObjectName(row, "busyRow")
	layout := qt6.NewQHBoxLayout2()
	layout.QLayout.SetContentsMargins(0, 0, 0, 0)
	layout.QBoxLayout.SetSpacing(10)
	row.SetLayout(layout.QLayout)

	bar := qt6.NewQProgressBar(row)
	setObjectName(bar.QWidget, "busy")
	bar.SetRange(0, 0) // диапазон пуст: полоса бежит, показывая ожидание
	bar.SetTextVisible(false)
	bar.SetFixedWidth(72)
	layout.QBoxLayout.AddWidget(bar.QWidget)

	label := qt6.NewQLabel5("Агент думает…", row)
	setObjectName(label.QWidget, "busyLabel")
	layout.QBoxLayout.AddWidget(label.QWidget)

	v.busy = row
	v.add(row)
}

// HideBusy убирает строку ожидания.
func (v *ChatView) HideBusy() {
	v.Remove(v.busy)
	v.busy = nil
}

// ShowError добавляет строку с причиной ошибки и кнопками для действий.
func (v *ChatView) ShowError(text string, actions ...ChatAction) *qt6.QWidget {
	return v.addNotice("error", text, actions)
}

// ShowNotice добавляет строку с пояснением, которое не является ошибкой.
func (v *ChatView) ShowNotice(text string) {
	v.addNotice("notice", text, nil)
}

// addNotice собирает строку пояснения; kind — «error» или «notice», он задает имена
// для таблицы стилей.
func (v *ChatView) addNotice(kind, text string, actions []ChatAction) *qt6.QWidget {
	row := qt6.NewQWidget2()
	setObjectName(row, kind+"Row")
	layout := qt6.NewQHBoxLayout2()
	layout.QLayout.SetContentsMargins(12, 10, 12, 10)
	layout.QBoxLayout.SetSpacing(12)
	row.SetLayout(layout.QLayout)

	label := qt6.NewQLabel5(text, row)
	setObjectName(label.QWidget, kind+"Text")
	label.SetTextFormat(qt6.PlainText)
	label.SetWordWrap(true)
	layout.QBoxLayout.AddWidget2(label.QWidget, 1)

	for _, action := range actions {
		button := qt6.NewQToolButton(row)
		button.SetText(action.Label)
		button.OnClicked(action.Run)
		layout.QBoxLayout.AddWidget(button.QWidget)
	}

	v.add(row)
	return row
}

// add вставляет блок в конец столбца сообщений — перед строкой растяжения —
// и прокручивает список к нему.
func (v *ChatView) add(widget *qt6.QWidget) {
	if v.stack.CurrentIndex() == 0 {
		v.stack.SetCurrentIndex(1)
	}
	v.column.QBoxLayout.InsertWidget(v.column.QBoxLayout.Count()-1, widget)
	bar := v.scroll.VerticalScrollBar()
	bar.SetValue(bar.Maximum())
}

// Remove убирает блок из списка и удаляет его; повторно использовать блок нельзя.
func (v *ChatView) Remove(widget *qt6.QWidget) {
	if widget == nil {
		return
	}
	v.column.QLayout.RemoveWidget(widget)
	widget.Hide()
	widget.DeleteLater()
}
