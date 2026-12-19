package ui

import (
	"context"

	"github.com/mappu/miqt/qt6"

	"github.com/arootcom/zerolegacy-kllr/internal/ui/qtermwidget"
	"github.com/arootcom/zerolegacy-kllr/internal/usecase"
)

// Панель терминала внизу основного окна (UC-0009): строка с подписью «Terminal»,
// названием оболочки, вкладками и кнопками «+» и «×», под ней — терминал выбранной
// вкладки. Панель скрыта, пока пользователь не откроет её кнопкой «Toggle terminal»
// или сочетанием Ctrl+J; скрытие панели не завершает оболочки.
const (
	terminalTitle     = "Terminal"
	terminalErrorText = "Не удалось открыть терминал"

	// terminalTabName — название вкладки терминала, открытого не из раздела репозитория.
	terminalTabName = "kllr"

	addTabTooltip     = "Новая вкладка"
	closeTabTooltip   = "Закрыть вкладку"
	hideTerminalTip   = "Скрыть терминал"
	tabCloseIconSize  = 12
	tabCloseIconColor = "#a3a3a3"
)

// TerminalPanel — панель терминала.
type TerminalPanel struct {
	ctx         context.Context
	open        *usecase.OpenTerminalUseCase
	sectionName func() string  // название открытого раздела; вкладка называется именем репозитория
	corner      func() float64 // радиус нижнего правого угла окна
	onHidden    func()

	widget   *qt6.QWidget
	shellLbl *qt6.QLabel
	errorLbl *qt6.QLabel
	tabs     *qt6.QTabBar
	stack    *qt6.QStackedWidget
	sessions []*terminalSession // вкладки: i-я вкладка показывает i-й терминал
}

// terminalSession — вкладка терминала: оболочка и её виджет.
type terminalSession struct {
	terminal *qtermwidget.Terminal
}

// NewTerminalPanel собирает панель терминала. open определяет оболочку и каталог
// нового терминала; sectionName возвращает название открытого раздела — им называется
// новая вкладка; corner — радиус нижнего правого угла окна, который рисует панель.
// Панель создается скрытой.
func NewTerminalPanel(
	ctx context.Context,
	parent *qt6.QWidget,
	open *usecase.OpenTerminalUseCase,
	sectionName func() string,
	corner func() float64,
) *TerminalPanel {
	p := &TerminalPanel{
		ctx:         ctx,
		open:        open,
		sectionName: sectionName,
		corner:      corner,
	}

	p.widget = qt6.NewQWidget(parent)
	setObjectName(p.widget, "terminalPanel")
	// Панель лежит на правом краю окна и сама рисует свой фон: так сглаживается
	// нижний угол окна, а у развернутого окна угол прямой (UC-0006).
	p.widget.OnPaintEvent(func(super func(e *qt6.QPaintEvent), e *qt6.QPaintEvent) {
		paintWindowBackground(p.widget, chatColor, 0, 0, p.corner(), 0)
	})

	layout := qt6.NewQVBoxLayout2()
	layout.QLayout.SetContentsMargins(0, 0, 0, 0)
	layout.QBoxLayout.SetSpacing(0)
	p.widget.SetLayout(layout.QLayout)

	layout.QBoxLayout.AddWidget(p.buildHeader())

	// Каждая вкладка — отдельный терминал; виден терминал выбранной вкладки.
	p.stack = qt6.NewQStackedWidget(p.widget)
	layout.QBoxLayout.AddWidget(p.stack.QWidget)

	p.widget.Hide()
	return p
}

// Widget возвращает виджет панели.
func (p *TerminalPanel) Widget() *qt6.QWidget {
	return p.widget
}

// OnHidden задает обработчик, который вызывается, когда панель закрылась — кнопкой
// или потому, что закрылась последняя вкладка.
func (p *TerminalPanel) OnHidden(handler func()) {
	p.onHidden = handler
}

// IsVisible сообщает, открыта ли панель.
func (p *TerminalPanel) IsVisible() bool {
	return !p.widget.IsHidden()
}

// Show открывает панель: без вкладок открывает новую — и переводит ввод в терминал.
func (p *TerminalPanel) Show() {
	if len(p.sessions) == 0 {
		p.AddSession()
	}
	p.widget.Show()
	p.focusCurrent()
}

// Hide закрывает панель; оболочки вкладок продолжают работать.
func (p *TerminalPanel) Hide() {
	p.widget.Hide()
	if p.onHidden != nil {
		p.onHidden()
	}
}

// Toggle показывает панель или прячет её.
func (p *TerminalPanel) Toggle() {
	if p.IsVisible() {
		p.Hide()
		return
	}
	p.Show()
}

// AddSession открывает новую вкладку с оболочкой и делает её текущей. Если запустить
// оболочку не удалось, в строке панели появляется сообщение.
func (p *TerminalPanel) AddSession() {
	launch, err := p.open.Do(p.ctx)
	if err != nil {
		p.errorLbl.SetText(terminalErrorText)
		p.errorLbl.Show()
		return
	}
	p.errorLbl.Hide()

	terminal := qtermwidget.New(p.stack.QWidget)
	terminal.Start(launch.Shell, launch.Dir)
	// Оболочка завершилась, например по команде exit: вкладка закрывается.
	terminal.OnFinished(func() { p.close(p.indexOf(terminal)) })

	p.sessions = append(p.sessions, &terminalSession{terminal: terminal})
	p.stack.AddWidget(terminal.Widget())

	index := p.tabs.AddTab(p.tabName())
	p.tabs.SetTabButton(index, qt6.QTabBar__RightSide, p.newTabCloseButton(terminal))
	p.shellLbl.SetText(launch.ShellName)
	p.shellLbl.Show()
	p.tabs.SetCurrentIndex(index)
}

// Update перерисовывает панель: вызывается, когда меняется состояние окна.
func (p *TerminalPanel) Update() {
	p.widget.Update()
}

// buildHeader собирает строку панели: подпись «Terminal», название оболочки, вкладки,
// а справа — кнопки «+» (новая вкладка) и «×» (закрыть панель).
func (p *TerminalPanel) buildHeader() *qt6.QWidget {
	header := qt6.NewQWidget(p.widget)
	setObjectName(header, "terminalHeader")
	row := qt6.NewQHBoxLayout2()
	row.QLayout.SetContentsMargins(12, 0, 6, 0)
	header.SetLayout(row.QLayout)

	title := qt6.NewQLabel5(terminalTitle, header)
	setObjectName(title.QWidget, "terminalTitle")
	row.QBoxLayout.AddWidget(title.QWidget)

	p.shellLbl = qt6.NewQLabel5("", header)
	setObjectName(p.shellLbl.QWidget, "terminalShell")
	p.shellLbl.Hide()
	row.QBoxLayout.AddWidget(p.shellLbl.QWidget)

	p.tabs = qt6.NewQTabBar(header)
	setObjectName(p.tabs.QWidget, "terminalTabs")
	p.tabs.SetDrawBase(false)
	p.tabs.SetExpanding(false)
	p.tabs.SetElideMode(qt6.ElideRight)
	p.tabs.SetUsesScrollButtons(true)
	p.tabs.OnCurrentChanged(p.showSession)
	row.QBoxLayout.AddWidget2(p.tabs.QWidget, 1)

	// Сообщение об ошибке появляется только с ошибкой и не занимает места в остальное время.
	p.errorLbl = qt6.NewQLabel5("", header)
	setObjectName(p.errorLbl.QWidget, "terminalError")
	p.errorLbl.Hide()
	row.QBoxLayout.AddWidget(p.errorLbl.QWidget)

	add := qt6.NewQToolButton(header)
	setObjectName(add.QWidget, "terminalButton")
	add.SetIcon(plusIcon())
	add.SetIconSize(qt6.NewQSize2(iconSize, iconSize))
	add.SetToolTip(addTabTooltip)
	add.SetFocusPolicy(qt6.NoFocus)
	add.OnClicked(p.AddSession)
	row.QBoxLayout.AddWidget(add.QWidget)

	hide := qt6.NewQToolButton(header)
	setObjectName(hide.QWidget, "terminalButton")
	hide.SetIcon(closeIcon())
	hide.SetIconSize(qt6.NewQSize2(iconSize, iconSize))
	hide.SetToolTip(hideTerminalTip)
	hide.SetFocusPolicy(qt6.NoFocus)
	hide.OnClicked(p.Hide)
	row.QBoxLayout.AddWidget(hide.QWidget)

	return header
}

// newTabCloseButton создает кнопку «×» на вкладке терминала.
func (p *TerminalPanel) newTabCloseButton(terminal *qtermwidget.Terminal) *qt6.QWidget {
	close := qt6.NewQToolButton(p.tabs.QWidget)
	setObjectName(close.QWidget, "terminalTabClose")
	close.SetIcon(tabCloseIcon())
	close.SetIconSize(qt6.NewQSize2(tabCloseIconSize, tabCloseIconSize))
	close.SetToolTip(closeTabTooltip)
	close.SetFocusPolicy(qt6.NoFocus)
	close.SetCursor(qt6.NewQCursor2(qt6.PointingHandCursor))
	// Индекс вкладки берется в момент нажатия: вкладки выше могут уже закрыться.
	close.OnClicked(func() { p.close(p.indexOf(terminal)) })
	return close.QWidget
}

// showSession показывает терминал выбранной вкладки.
func (p *TerminalPanel) showSession(index int) {
	if index < 0 || index >= len(p.sessions) {
		return
	}
	p.stack.SetCurrentIndex(index)
	p.sessions[index].terminal.Focus()
}

// close закрывает вкладку с терминалом terminal; когда вкладок не осталось, панель
// закрывается. Удаляет терминал через цикл событий: close вызывается и из сигнала
// завершения самой оболочки.
func (p *TerminalPanel) close(index int) {
	if index < 0 || index >= len(p.sessions) {
		return
	}
	terminal := p.sessions[index].terminal
	p.sessions = append(p.sessions[:index], p.sessions[index+1:]...)
	p.tabs.RemoveTab(index)
	p.stack.RemoveWidget(terminal.Widget())
	terminal.Delete()

	if len(p.sessions) == 0 {
		p.Hide()
		return
	}
	p.showSession(p.tabs.CurrentIndex())
}

// indexOf возвращает номер вкладки с терминалом terminal или -1, если вкладки нет.
func (p *TerminalPanel) indexOf(terminal *qtermwidget.Terminal) int {
	for i, session := range p.sessions {
		if session.terminal == terminal {
			return i
		}
	}
	return -1
}

// tabName возвращает название новой вкладки: название открытого раздела, если оно есть.
func (p *TerminalPanel) tabName() string {
	if name := p.sectionName(); name != "" {
		return name
	}
	return terminalTabName
}

// focusCurrent переводит ввод в терминал выбранной вкладки.
func (p *TerminalPanel) focusCurrent() {
	p.showSession(p.tabs.CurrentIndex())
}
