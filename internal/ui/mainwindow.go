package ui

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/mappu/miqt/qt6"
	"github.com/mappu/miqt/qt6/mainthread"

	"github.com/arootcom/zerolegacy-kllr/internal/domain"
	"github.com/arootcom/zerolegacy-kllr/internal/usecase"
)

// Размеры основного окна при открытии, разделителя панелей и наименьшая ширина
// рабочей области: уже нее она не сужается, чтобы в диалоге помещались приветствие
// и поле ввода, а в настройках — поля (UC-0004).
const (
	windowWidth      = 1040
	windowHeight     = 700
	splitHandleWidth = 1
	chatMinWidth     = 560
	windowMinHeight  = 520

	// Рабочая область и панель терминала делят правую часть окна по высоте (UC-0009).
	// Панель открывается стандартной высоты; ниже минимума она и рабочая область
	// не сужаются, чтобы в терминале оставались строки, а над ним — поле ввода.
	terminalPanelHeight    = 220
	terminalPanelMinHeight = 110
	workspaceMinHeight     = 240

	// terminalToggleTip — подсказка кнопки «Toggle terminal»: действие и его сочетание клавиш.
	terminalToggleTip = "Toggle terminal (Ctrl+J)"
	terminalShortcut  = "Ctrl+J"

	// chatColor — фон рабочей области и верхней строки окна; его рисуют они сами,
	// чтобы скруглить углы окна (UC-0006).
	chatColor = "#161616"
)

// GitLabUseCases — сценарии настроек GitLab, которые окно передает разделу настроек.
type GitLabUseCases struct {
	Get   *usecase.GetGitLabSettingsUseCase
	Save  *usecase.SaveGitLabSettingsUseCase
	Check *usecase.CheckGitLabConnectionUseCase
}

// MainWindow — основное окно: сверху строка с названием выбранного раздела
// и кнопками окна, под ней панель управления слева и рабочая область справа;
// под рабочей областью, когда терминал открыт, лежит панель терминала (UC-0009).
type MainWindow struct {
	ctx             context.Context
	getSettings     *usecase.GetSettingsUseCase
	saveSettings    *usecase.SaveSettingsUseCase
	checkConnection *usecase.CheckConnectionUseCase
	gitlab          GitLabUseCases
	sendMessage     *usecase.SendMessageUseCase
	dialog          *domain.Chat

	userName string
	settings domain.APISettings
	cancel   context.CancelFunc // останавливает текущий запрос к агенту; nil, если запроса нет

	window         *qt6.QMainWindow
	bar            *qt6.QWidget // верхняя строка окна во всю его ширину
	title          *qt6.QLabel  // название выбранного раздела в верхней строке
	sidebar        *Sidebar
	workspace      *qt6.QWidget   // рабочая область: закрашивает фон под разделами
	panes          *qt6.QSplitter // делит рабочую область и панель терминала по высоте
	terminal       *TerminalPanel
	terminalOpened bool // панель терминала уже открывалась: высоту больше не сбрасываем
	sections       *qt6.QStackedWidget
	chatPage       *qt6.QWidget
	settingsPage   *SettingsPage
	repositories   map[string]*qt6.QWidget // страницы разделов репозиториев по имени репозитория
	current        section                 // раздел, который показывает рабочая область

	maximizeBtn *qt6.QToolButton
	border      *windowBorder
	edges       *resizeEdges
	maximized   bool // окно развернуто на весь экран (UC-0006)
	chatView    *ChatView
	composer    *Composer
}

// failedTurn — сообщение, на которое агент не ответил: его убирают из чата и отправляют заново.
type failedTurn struct {
	block *qt6.QWidget // сообщение пользователя
	row   *qt6.QWidget // строка с причиной ошибки
	text  string
}

// NewMainWindow собирает основное окно для пользователя с заданным именем.
// dialog — история обмена с агентом, она общая для всех сообщений окна.
func NewMainWindow(
	ctx context.Context,
	userName string,
	dialog *domain.Chat,
	getSettings *usecase.GetSettingsUseCase,
	saveSettings *usecase.SaveSettingsUseCase,
	checkConnection *usecase.CheckConnectionUseCase,
	sendMessage *usecase.SendMessageUseCase,
	repositories RepositoryUseCases,
	gitlab GitLabUseCases,
	openTerminal *usecase.OpenTerminalUseCase,
) *MainWindow {
	w := &MainWindow{
		ctx:             ctx,
		getSettings:     getSettings,
		saveSettings:    saveSettings,
		checkConnection: checkConnection,
		gitlab:          gitlab,
		sendMessage:     sendMessage,
		dialog:          dialog,
		userName:        userName,
	}

	w.window = qt6.NewQMainWindow2()
	w.window.SetWindowTitle("kllr — " + userName)

	// Рамку окна приложение рисует само (UC-0006): сверху на всю ширину окна идет
	// строка с названием выбранного раздела и кнопками окна, по краю — светлая линия.
	// За строку окно перетаскивается, за края — меняет размер.
	makeFrameless(w.window.QWidget, qt6.Window)

	body := qt6.NewQWidget(w.window.QWidget)
	root := qt6.NewQVBoxLayout2()
	root.QLayout.SetContentsMargins(0, 0, 0, 0)
	root.QBoxLayout.SetSpacing(0)
	body.SetLayout(root.QLayout)
	root.QBoxLayout.AddWidget(w.buildBar(body))

	// Панель управления и рабочую область разделяет край, который перетаскивается мышью
	// (UC-0004). Панель не растягивается: при изменении окна она сохраняет ширину,
	// а рабочая область занимает остальное.
	splitter := qt6.NewQSplitter4(qt6.Horizontal, body)
	splitter.SetHandleWidth(splitHandleWidth)
	splitter.SetChildrenCollapsible(false)

	w.sidebar = NewSidebar(splitter.QWidget, ctx, repositories)
	w.sidebar.OnSelect(w.selectSection)
	w.sidebar.OnRepositoryDeleted(w.onRepositoryDeleted)
	splitter.AddWidget(w.sidebar.Widget())

	// Правая часть разделителя — рабочая область, а под ней, когда терминал открыт,
	// панель терминала (UC-0009). Их делит по высоте второй разделитель: панель меняет
	// высоту, когда перетаскивают её верхний край.
	content := qt6.NewQWidget(splitter.QWidget)
	contentLayout := qt6.NewQVBoxLayout2()
	contentLayout.QLayout.SetContentsMargins(0, 0, 0, 0)
	contentLayout.QBoxLayout.SetSpacing(0)
	content.SetLayout(contentLayout.QLayout)
	content.SetMinimumWidth(chatMinWidth)

	w.panes = qt6.NewQSplitter4(qt6.Vertical, content)
	w.panes.SetHandleWidth(splitHandleWidth)
	w.panes.SetChildrenCollapsible(false)
	contentLayout.QBoxLayout.AddWidget(w.panes.QWidget)

	workspace := w.buildWorkspace(w.panes.QWidget)
	workspace.SetMinimumSize2(0, workspaceMinHeight)
	w.panes.AddWidget(workspace)

	w.terminal = NewTerminalPanel(ctx, w.panes.QWidget, openTerminal, w.terminalTabName, w.corner)
	w.terminal.Widget().SetMinimumSize2(0, terminalPanelMinHeight)
	w.panes.AddWidget(w.terminal.Widget())
	w.terminal.OnHidden(w.onTerminalHidden)

	// Растяжение задается виджетам, поэтому после их добавления: панель управления
	// не растягивается, и всё свободное место при изменении окна достается правой части.
	splitter.SetStretchFactor(0, 0)
	splitter.SetStretchFactor(1, 1)
	// В правой части свободная высота достается рабочей области: панель терминала
	// держит высоту, которую ей задали.
	w.panes.SetStretchFactor(0, 1)
	w.panes.SetStretchFactor(1, 0)

	// При открытии панель управления имеет стандартную ширину.
	splitter.SetSizes([]int{panelWidth, windowWidth - panelWidth - splitHandleWidth})

	// Панель управления и правая часть занимают всю высоту окна под верхней строкой.
	root.QBoxLayout.AddWidget2(splitter.QWidget, 1)
	w.window.SetCentralWidget(body)
	w.window.Resize(windowWidth, windowHeight)
	// Окно не сужается дальше суммы наименьших ширин панели управления, разделителя
	// и рабочей области.
	w.window.SetMinimumSize2(panelMinWidth+splitHandleWidth+chatMinWidth, windowMinHeight)

	// Список моделей берется из настроек. Если прочитать их не удалось, окно открывается
	// с моделями по умолчанию, а причина появится в чате при первой отправке.
	w.settings = w.currentSettings()
	w.composer.SetModels(enabledModelIDs(w.settings), "")

	w.composer.OnSend(w.send)
	w.composer.OnStop(w.onStop)
	w.window.OnCloseEvent(func(super func(e *qt6.QCloseEvent), e *qt6.QCloseEvent) {
		w.onStop()
		w.settingsPage.Stop()
		super(e)
	})

	// Содержимое окна закрывает его целиком, поэтому линия по краю рисуется отдельным
	// слоем поверх содержимого; полосы по краям меняют размер окна.
	w.border = newWindowBorder(w.window.QWidget, w.corner)
	w.edges = newResizeEdges(w.window.QWidget)
	w.window.OnResizeEvent(func(super func(e *qt6.QResizeEvent), e *qt6.QResizeEvent) {
		super(e)
		w.border.layout(w.window.QWidget)
		w.edges.layout(w.window.QWidget)
	})
	w.window.OnChangeEvent(func(super func(e *qt6.QEvent), e *qt6.QEvent) {
		super(e)
		if e.Type() == qt6.QEvent__WindowStateChange {
			w.applyWindowState()
		}
	})

	return w
}

// applyWindowState подстраивает окно под состояние (UC-0006): у развернутого на
// весь экран окна углы прямые, нет линии по краю, края не меняют размер, а кнопка
// показывает «восстановить». Вызывается в главном потоке, когда состояние уже изменилось.
func (w *MainWindow) applyWindowState() {
	maximized := w.window.IsMaximized()
	if maximized == w.maximized {
		return
	}
	w.maximized = maximized

	w.sidebar.SetMaximized(maximized)
	w.bar.Update()
	w.workspace.Update()
	w.terminal.Update()
	w.border.SetVisible(!maximized)
	w.edges.SetVisible(!maximized)

	if maximized {
		w.maximizeBtn.SetIcon(restoreIcon())
		w.maximizeBtn.SetToolTip("Восстановить")
		return
	}
	w.maximizeBtn.SetIcon(maximizeIcon())
	w.maximizeBtn.SetToolTip("Развернуть")
}

// toggleTerminal показывает панель терминала или прячет её (UC-0009). Скрытие
// не завершает оболочки: открытая снова панель показывает те же вкладки.
func (w *MainWindow) toggleTerminal() {
	if w.terminal.IsVisible() {
		w.terminal.Hide()
		return
	}
	w.openTerminal()
}

// openTerminal показывает панель терминала. При первом открытии она получает
// стандартную высоту, а остальная высота остается рабочей области; позже панель
// открывается той высоты, которую ей задали перетаскиванием края.
func (w *MainWindow) openTerminal() {
	first := !w.terminalOpened
	w.terminalOpened = true
	w.terminal.Show()
	if height := w.panes.Height() - splitHandleWidth; first && height > terminalPanelHeight {
		w.panes.SetSizes([]int{height - terminalPanelHeight, terminalPanelHeight})
	}
	w.workspace.Update()
}

// onTerminalHidden вызывается, когда панель терминала закрылась — кнопкой или вместе
// с последней вкладкой: рабочая область снова рисует нижний угол окна, а курсор
// возвращается в поле сообщения, если открыт диалог.
func (w *MainWindow) onTerminalHidden() {
	w.workspace.Update()
	if w.current.kind == sectionChat {
		w.composer.Focus()
	}
}

// terminalTabName возвращает название для новой вкладки терминала: имя репозитория,
// если открыт его раздел; иначе вкладка называется именем приложения.
func (w *MainWindow) terminalTabName() string {
	if w.current.kind == sectionRepository {
		return w.current.repository
	}
	return ""
}

// bottomCorner возвращает радиус нижнего правого угла рабочей области: когда под ней
// открыта панель терминала, угол прямой.
func (w *MainWindow) bottomCorner() float64 {
	if w.terminal != nil && w.terminal.IsVisible() {
		return 0
	}
	return w.corner()
}

// Show показывает окно на экране.
func (w *MainWindow) Show() {
	w.window.Show()
}

// buildWorkspace собирает рабочую область — стопку разделов, в которой виден
// выбранный (UC-0007). Страницы разделов не пересоздаются, поэтому каждый раздел
// сохраняет свое состояние, пока открыто окно, — кроме удаленного репозитория:
// его страница освобождается (UC-0011).
func (w *MainWindow) buildWorkspace(parent *qt6.QWidget) *qt6.QWidget {
	workspace := qt6.NewQWidget(parent)
	setObjectName(workspace, "workspace")
	layout := qt6.NewQVBoxLayout2()
	layout.QLayout.SetContentsMargins(0, 0, 0, 0)
	workspace.SetLayout(layout.QLayout)
	w.workspace = workspace

	// Рабочая область лежит на правом краю окна под его верхней строкой и сама
	// рисует свой фон: так сглаживается ее нижний угол, а у развернутого окна углы
	// прямые (UC-0006). Когда под ней открыта панель терминала, угол прямой: скругленный
	// угол окна рисует панель.
	workspace.OnPaintEvent(func(super func(e *qt6.QPaintEvent), e *qt6.QPaintEvent) {
		paintWindowBackground(workspace, chatColor, 0, 0, w.bottomCorner(), 0)
	})

	w.sections = qt6.NewQStackedWidget(workspace)
	layout.QBoxLayout.AddWidget(w.sections.QWidget)
	w.repositories = map[string]*qt6.QWidget{}

	w.chatPage = w.buildChat(w.sections.QWidget)
	w.sections.AddWidget(w.chatPage)

	// Раздел настроек начинается с сохранённых значений.
	gitlab := GitLabActions{Save: w.gitlab.Save.Do, Check: w.gitlab.Check.Do}
	w.settingsPage = NewSettingsPage(w.ctx, w.sections.QWidget, w.currentSettings(), w.saveSettingsValues, w.checkConnection.Do, w.currentGitLabSettings(), gitlab)
	w.sections.AddWidget(w.settingsPage.Widget())

	w.selectSection(section{kind: sectionChat})
	return workspace
}

// selectSection показывает раздел в рабочей области и его название в заголовке
// окна, а на панели управления подсвечивает его строку (UC-0007).
func (w *MainWindow) selectSection(sec section) {
	w.current = sec
	w.sections.SetCurrentWidget(w.sectionPage(sec))
	w.title.SetText(sec.title())
	w.sidebar.SetCurrent(sec)
}

// sectionPage возвращает страницу раздела. Страница репозитория создается при первом
// его выборе и остается пустой, пока у репозитория нет содержимого.
func (w *MainWindow) sectionPage(sec section) *qt6.QWidget {
	switch sec.kind {
	case sectionSettings:
		return w.settingsPage.Widget()
	case sectionRepository:
		page, ok := w.repositories[sec.repository]
		if !ok {
			page = qt6.NewQWidget(w.sections.QWidget)
			w.sections.AddWidget(page)
			w.repositories[sec.repository] = page
		}
		return page
	default:
		return w.chatPage
	}
}

// onRepositoryDeleted вызывается в главном потоке, когда клон репозитория удален
// из папки (UC-0011). Если его раздел был открыт, рабочая область переходит
// в «Диалог с агентом» — и верхняя строка окна показывает его (UC-0007).
func (w *MainWindow) onRepositoryDeleted(name string) {
	if w.current.kind == sectionRepository && w.current.repository == name {
		w.selectSection(section{kind: sectionChat})
	}
	w.forgetRepository(name)
}

// forgetRepository убирает страницу раздела репозитория из стопки разделов и из карты
// страниц и удаляет ее: после удаления репозитория страница больше не нужна.
func (w *MainWindow) forgetRepository(name string) {
	page, ok := w.repositories[name]
	if !ok {
		return
	}
	w.sections.RemoveWidget(page)
	delete(w.repositories, name)
	page.DeleteLater()
}

// saveSettingsValues сохраняет настройки и обновляет список моделей в поле ввода;
// разделу настроек возвращается сохраненная копия. Ошибка не скрывается: раздел
// показывает ее под списком моделей.
func (w *MainWindow) saveSettingsValues(candidate domain.APISettings) (domain.APISettings, error) {
	saved, err := w.saveSettings.Do(w.ctx, candidate)
	if err != nil {
		return domain.APISettings{}, err
	}
	w.settings = saved
	w.composer.SetModels(enabledModelIDs(saved), w.composer.CurrentModel())
	return saved, nil
}

// buildChat собирает раздел «Диалог с агентом»: список сообщений и поле ввода.
func (w *MainWindow) buildChat(parent *qt6.QWidget) *qt6.QWidget {
	page := qt6.NewQWidget(parent)
	setObjectName(page, "chatPage")
	layout := qt6.NewQVBoxLayout2()
	layout.QLayout.SetContentsMargins(0, 12, 0, 16)
	layout.QBoxLayout.SetSpacing(14)
	page.SetLayout(layout.QLayout)

	w.chatView = NewChatView(page, w.userName)
	layout.QBoxLayout.AddWidget2(w.chatView.Widget(), 1)

	// Поле ввода стоит той же полосой по центру, что и сообщения.
	composerRow := qt6.NewQHBoxLayout2()
	composerRow.QLayout.SetContentsMargins(20, 0, 20, 0)
	w.composer = NewComposer(page)
	centerAsColumn(w.composer.Widget(), composerRow)
	layout.QBoxLayout.AddLayout(composerRow.QLayout)

	return page
}

// buildBar собирает верхнюю строку окна во всю его ширину: название выбранного
// раздела, имя пользователя и кнопки окна, под ними тонкая линия. Строка лежит
// на верхнем краю окна и сама рисует свой фон со скругленными углами. За строку
// окно перетаскивается, двойной щелчок разворачивает его (UC-0006).
func (w *MainWindow) buildBar(parent *qt6.QWidget) *qt6.QWidget {
	bar := qt6.NewQWidget(parent)
	setObjectName(bar, "windowBar")
	w.bar = bar
	layout := qt6.NewQVBoxLayout2()
	layout.QLayout.SetContentsMargins(0, 0, 0, 0)
	layout.QBoxLayout.SetSpacing(0)
	bar.SetLayout(layout.QLayout)

	bar.OnPaintEvent(func(super func(e *qt6.QPaintEvent), e *qt6.QPaintEvent) {
		paintWindowBackground(bar, chatColor, w.corner(), w.corner(), 0, 0)
	})

	row := qt6.NewQWidget(bar)
	setObjectName(row, "windowBarRow")
	rowLayout := qt6.NewQHBoxLayout2()
	rowLayout.QLayout.SetContentsMargins(20, 0, 4, 0)
	// Кнопки окна стоят вплотную друг к другу, как в ZCode.
	rowLayout.QBoxLayout.SetSpacing(0)
	row.SetLayout(rowLayout.QLayout)

	w.title = qt6.NewQLabel5(section{kind: sectionChat}.title(), row)
	setObjectName(w.title.QWidget, "barTitle")
	rowLayout.QBoxLayout.AddWidget(w.title.QWidget)
	rowLayout.QBoxLayout.AddStretch()
	user := qt6.NewQLabel5(w.userName, row)
	setObjectName(user.QWidget, "userName")
	rowLayout.QBoxLayout.AddWidget(user.QWidget)
	rowLayout.QBoxLayout.AddSpacing(16)

	// Кнопка «Toggle terminal» (UC-0009): значок слева от кнопок окна. То же действие
	// выполняет сочетание Ctrl+J — оно действует во всем окне.
	toggle := qt6.NewQAction5(terminalToggleTip, row.QObject)
	toggle.SetIcon(terminalIcon())
	toggle.SetShortcut(qt6.NewQKeySequence2(terminalShortcut))
	toggle.SetToolTip(terminalToggleTip)
	toggle.OnTriggered(w.toggleTerminal)
	w.window.AddAction(toggle)
	terminalButton := qt6.NewQToolButton(row)
	setObjectName(terminalButton.QWidget, "windowButton")
	terminalButton.SetDefaultAction(toggle)
	terminalButton.SetIconSize(qt6.NewQSize2(iconSize, iconSize))
	terminalButton.SetFocusPolicy(qt6.NoFocus)
	rowLayout.QBoxLayout.AddWidget(terminalButton.QWidget)

	minimize := newWindowButton(minusIcon(), "Свернуть", row)
	minimize.OnClicked(w.window.ShowMinimized)
	rowLayout.QBoxLayout.AddWidget(minimize.QWidget)

	w.maximizeBtn = newWindowButton(maximizeIcon(), "Развернуть", row)
	w.maximizeBtn.OnClicked(func() { toggleMaximize(w.window.QWidget) })
	rowLayout.QBoxLayout.AddWidget(w.maximizeBtn.QWidget)

	close := newWindowButton(closeIcon(), "Закрыть", row)
	close.OnClicked(func() { w.window.Close() })
	rowLayout.QBoxLayout.AddWidget(close.QWidget)

	makeDraggable(row, w.window.QWidget)
	row.OnMouseDoubleClickEvent(func(super func(e *qt6.QMouseEvent), e *qt6.QMouseEvent) {
		if e.Button() == qt6.LeftButton {
			toggleMaximize(w.window.QWidget)
			return
		}
		super(e)
	})

	layout.QBoxLayout.AddWidget(row)
	layout.QBoxLayout.AddWidget(newSeparator(bar))

	return bar
}

// corner возвращает радиус углов окна: у развернутого окна углы прямые.
func (w *MainWindow) corner() float64 {
	if w.maximized {
		return 0
	}
	return windowRadius
}

// applySettings читает настройки из хранилища и обновляет список моделей в поле ввода.
func (w *MainWindow) applySettings() error {
	settings, err := w.getSettings.Do(w.ctx)
	if err != nil {
		return err
	}
	w.settings = settings
	w.composer.SetModels(enabledModelIDs(settings), w.composer.CurrentModel())
	return nil
}

// send показывает сообщение в чате и передает его агенту (UC-0002). Ответ придет позже,
// поэтому запрос идет в фоновой горутине, а виджеты обновляются только после возврата
// в главный поток (mainthread.Wait), иначе приложение упадет.
func (w *MainWindow) send(text string) {
	if w.cancel != nil { // предыдущее сообщение еще ждет ответа
		return
	}
	if err := w.applySettings(); err != nil {
		w.chatView.ShowError("Не удалось прочитать настройки")
		return
	}

	settings, model := w.settings, w.composer.CurrentModel()
	start := time.Now()
	block := w.chatView.AddUserMessage(text, w.userName, start)
	w.chatView.ShowBusy()
	w.composer.SetBusy(true)

	requestCtx, cancel := context.WithCancel(w.ctx)
	w.cancel = cancel

	go func() {
		reply, err := w.sendMessage.Do(requestCtx, w.dialog, settings, model, text)
		elapsed := time.Since(start)
		mainthread.Wait(func() { w.onReply(block, text, reply, err, elapsed) })
	}()
}

// onStop прерывает ожидание ответа; агенту сообщение уже ушло, в историю оно не попадет.
func (w *MainWindow) onStop() {
	if w.cancel != nil {
		w.cancel()
	}
}

// onReply вызывается в главном потоке, когда агент ответил или запрос не удался.
func (w *MainWindow) onReply(block *qt6.QWidget, text string, reply domain.AgentResponse, err error, elapsed time.Duration) {
	w.cancel()
	w.cancel = nil
	w.chatView.HideBusy()
	w.composer.SetBusy(false)

	if err != nil {
		w.showTurnError(block, text, err)
		return
	}

	w.chatView.AddAgentReply(reply.Text, "✓ Завершено · "+formatElapsed(elapsed))
	if reply.Truncated {
		w.chatView.ShowNotice("Ответ обрезан: агент дошел до предела длины. Спросите, чтобы он продолжил.")
	}
	// Курсор возвращается в поле ввода, только когда открыт диалог: в другом разделе
	// оно не видно и не должно забирать фокус, например у поля настроек.
	if w.current.kind == sectionChat {
		w.composer.Focus()
	}
}

// showTurnError объясняет, почему агент не ответил, и предлагает повторить сообщение,
// а если дело в настройках — перейти в них.
func (w *MainWindow) showTurnError(block *qt6.QWidget, text string, err error) {
	turn := &failedTurn{block: block, text: text}
	actions := []ChatAction{{Label: "Повторить", Run: func() { w.retry(turn) }}}
	if settingsRelated(err) {
		settings := section{kind: sectionSettings}
		actions = append(actions, ChatAction{Label: "Открыть настройки", Run: func() { w.selectSection(settings) }})
	}
	turn.row = w.chatView.ShowError(chatErrorText(err), actions...)
}

// retry убирает неудачное сообщение с его ошибкой и отправляет текст заново.
func (w *MainWindow) retry(turn *failedTurn) {
	if w.cancel != nil { // предыдущее сообщение еще ждет ответа
		return
	}
	w.chatView.Remove(turn.row)
	w.chatView.Remove(turn.block)
	w.send(turn.text)
}

// currentSettings возвращает сохранённые настройки, а если прочитать их не удалось —
// настройки по умолчанию.
func (w *MainWindow) currentSettings() domain.APISettings {
	settings, err := w.getSettings.Do(w.ctx)
	if err != nil {
		return domain.DefaultAPISettings()
	}
	return settings
}

// currentGitLabSettings возвращает сохранённые настройки GitLab, а если прочитать их
// не удалось — настройки по умолчанию.
func (w *MainWindow) currentGitLabSettings() domain.GitLabSettings {
	settings, err := w.gitlab.Get.Do(w.ctx)
	if err != nil {
		return domain.DefaultGitLabSettings()
	}
	return settings
}

// enabledModelIDs перечисляет включенные модели из настроек в порядке списка.
func enabledModelIDs(settings domain.APISettings) []string {
	var ids []string
	for _, model := range settings.Models {
		if model.Enabled {
			ids = append(ids, model.ID)
		}
	}
	return ids
}

// chatErrorText переводит ошибку отправки в сообщение для пользователя.
func chatErrorText(err error) string {
	if errors.Is(err, context.Canceled) {
		return "Ответ остановлен"
	}
	if text, ok := agentErrorText(err); ok {
		return "Не получилось получить ответ. " + withDetail(text, err)
	}
	return "Не получилось получить ответ. Попробуйте еще раз"
}

// settingsRelated сообщает, исправляется ли ошибка в настройках: ключ, адрес или модели.
func settingsRelated(err error) bool {
	for _, target := range []error{
		domain.ErrEmptyAPIKey,
		domain.ErrNoEnabledModels,
		domain.ErrModelDisabled,
		domain.ErrInvalidBaseURL,
		domain.ErrUnsupportedAPIFormat,
		domain.ErrEmptyModelID,
		domain.ErrDuplicateModelID,
		domain.ErrUnauthorized,
		domain.ErrEndpointNotFound,
		domain.ErrAgentUnavailable,
	} {
		if errors.Is(err, target) {
			return true
		}
	}
	return false
}

// formatElapsed показывает время ответа: доли секунды с запятой, от минуты — целыми.
func formatElapsed(d time.Duration) string {
	if d >= time.Minute {
		return fmt.Sprintf("%d мин %d с", int(d.Minutes()), int(d.Seconds())%60)
	}
	return strings.Replace(fmt.Sprintf("%.1f с", d.Seconds()), ".", ",", 1)
}
