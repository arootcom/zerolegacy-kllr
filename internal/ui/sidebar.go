package ui

import (
	"context"

	"github.com/mappu/miqt/qt6"
	"github.com/mappu/miqt/qt6/mainthread"

	"github.com/arootcom/zerolegacy-kllr/internal/usecase"
)

// Панель управления оформлена как боковая панель ZCode: строки меню со значком
// и подписью, при наведении строка подсвечивается скругленной плашкой.
const (
	panelWidth    = 260 // стандартная ширина панели управления
	panelMinWidth = 220 // уже этого панель не сужается, чтобы названия читались (UC-0004)
	panelMargin   = 8   // отступ строк меню от краев панели

	// panelColor — фон панели; его рисует сама панель, чтобы скруглить нижний угол
	// окна (UC-0006).
	panelColor = "#2f2f2f"

	// repositoriesTitle — заголовок раздела с репозиториями.
	repositoriesTitle = "Репозитории"

	// addRepositoryTip — подсказка у кнопки «+» в заголовке раздела.
	addRepositoryTip = "Добавить репозиторий"

	// trashSize — сторона корзины в строке репозитория, как у кнопки «+» у заголовка;
	// trashMargin — отступ корзины от правого края строки. trashSize + 2 × trashMargin —
	// правое поле строки в theme.go, чтобы длинное имя не уходило под значок.
	trashSize   = 22
	trashMargin = 5

	// deletingRepositoryText — текст строки репозитория, пока идет удаление.
	deletingRepositoryText = "Удаление…"
)

// RepositoryUseCases — сценарии репозиториев, которые окно передает панели управления.
type RepositoryUseCases struct {
	List   *usecase.ListRepositoriesUseCase
	Check  *usecase.CheckRepositoryUseCase
	Add    *usecase.AddRepositoryUseCase
	Delete *usecase.DeleteRepositoryUseCase
}

// Sidebar — панель управления слева: строки меню «Диалог с агентом» и «Изменить
// настройки» и раздел «Репозитории» со списком репозиториев (UC-0003, UC-0010). Нажатие
// строки выбирает раздел рабочей области, выбранная строка подсвечена (UC-0007).
// Корзина в строке репозитория удаляет репозиторий (UC-0011).
type Sidebar struct {
	ctx      context.Context
	useCases RepositoryUseCases
	onSelect func(section)
	// onRepositoryDeleted вызывается в главном потоке, когда клон репозитория удален.
	onRepositoryDeleted func(name string)

	widget         *qt6.QWidget
	maximized      bool // окно развернуто на весь экран: нижний угол панели прямой
	chatRow        *qt6.QPushButton
	settingsRow    *qt6.QPushButton
	repositoryRows *qt6.QVBoxLayout
	rows           []repositoryRow
	current        section
	errorLbl       *qt6.QLabel

	// deleting — имя репозитория, клон которого удаляется; пусто, когда удаления нет.
	// Удаляется один репозиторий за раз: пока имя задано, корзина не появляется.
	deleting string
}

// repositoryRow — строка репозитория в списке: кнопка, которая выбирает репозиторий,
// и корзина поверх кнопки справа, которая его удаляет (UC-0011).
type repositoryRow struct {
	button *qt6.QPushButton
	trash  *qt6.QToolButton
	name   string
}

// NewSidebar собирает панель и читает список репозиториев. Выбран раздел «Диалог с агентом».
func NewSidebar(parent *qt6.QWidget, ctx context.Context, useCases RepositoryUseCases) *Sidebar {
	s := &Sidebar{
		ctx:      ctx,
		useCases: useCases,
		current:  section{kind: sectionChat},
	}

	s.widget = qt6.NewQWidget(parent)
	setObjectName(s.widget, "panel")
	s.widget.SetMinimumWidth(panelMinWidth)

	// Панель лежит на левом краю окна под его верхней строкой и сама рисует свой фон:
	// так сглаживается ее нижний угол, а у развернутого окна угол прямой (UC-0006).
	s.widget.OnPaintEvent(func(super func(e *qt6.QPaintEvent), e *qt6.QPaintEvent) {
		paintWindowBackground(s.widget, panelColor, 0, 0, s.corner(), s.corner())
	})

	// Поля раскладки нулевые: разделительная полоса идет на всю ширину панели,
	// а отступы краев задают сами части панели.
	layout := qt6.NewQVBoxLayout2()
	layout.QLayout.SetContentsMargins(0, 0, 0, 0)
	layout.QBoxLayout.SetSpacing(0)
	s.widget.SetLayout(layout.QLayout)

	layout.QBoxLayout.AddLayout(s.buildMenu().QLayout)
	layout.QBoxLayout.AddWidget(newSeparator(s.widget))
	layout.QBoxLayout.AddLayout(s.buildRepositories().QLayout)
	layout.QBoxLayout.AddStretch()

	return s
}

// Widget возвращает виджет панели — его добавляют в разделитель основного окна.
func (s *Sidebar) Widget() *qt6.QWidget {
	return s.widget
}

// OnSelect задает обработчик выбора раздела: строк меню или репозитория.
func (s *Sidebar) OnSelect(handler func(section)) {
	s.onSelect = handler
}

// OnRepositoryDeleted задает обработчик удаления репозитория: он вызывается в главном
// потоке, когда удаление закончилось успешно.
func (s *Sidebar) OnRepositoryDeleted(handler func(name string)) {
	s.onRepositoryDeleted = handler
}

// SetCurrent подсвечивает строку раздела как выбранную, не сообщая о выборе, —
// так панель узнает о разделе, выбранном вне ее, например кнопкой «Открыть настройки».
func (s *Sidebar) SetCurrent(sec section) {
	s.current = sec
	s.highlight()
}

// choose вызывается по нажатию строки: подсвечивает ее и сообщает о выборе раздела.
func (s *Sidebar) choose(sec section) {
	s.current = sec
	s.highlight()
	if s.onSelect != nil {
		s.onSelect(sec)
	}
}

// highlight подсвечивает строку выбранного раздела, с остальных строк снимает подсветку.
func (s *Sidebar) highlight() {
	s.chatRow.SetChecked(s.current.kind == sectionChat)
	s.settingsRow.SetChecked(s.current.kind == sectionSettings)
	for _, row := range s.rows {
		row.button.SetChecked(s.current.kind == sectionRepository && s.current.repository == row.name)
	}
}

// SetMaximized подстраивает панель под состояние окна: у развернутого на весь экран
// окна нижний угол панели прямой (UC-0006).
func (s *Sidebar) SetMaximized(maximized bool) {
	if maximized == s.maximized {
		return
	}
	s.maximized = maximized
	s.widget.Update()
}

// corner возвращает радиус нижнего левого угла панели: у развернутого окна угол прямой.
func (s *Sidebar) corner() float64 {
	if s.maximized {
		return 0
	}
	return windowRadius
}

// buildMenu собирает верхнюю часть панели: строки меню.
func (s *Sidebar) buildMenu() *qt6.QVBoxLayout {
	menu := qt6.NewQVBoxLayout2()
	menu.QLayout.SetContentsMargins(panelMargin, panelMargin, panelMargin, panelMargin)
	menu.QBoxLayout.SetSpacing(4)

	s.chatRow = newNavRow("navItem", chatTitle, agentDialogIcon(), s.widget)
	s.chatRow.OnClicked(func() { s.choose(section{kind: sectionChat}) })
	menu.QBoxLayout.AddWidget(s.chatRow.QWidget)

	s.settingsRow = newNavRow("navItem", settingsTitle, blocksIcon(), s.widget)
	s.settingsRow.OnClicked(func() { s.choose(section{kind: sectionSettings}) })
	menu.QBoxLayout.AddWidget(s.settingsRow.QWidget)

	s.highlight()
	return menu
}

// buildRepositories собирает раздел «Репозитории»: заголовок с кнопкой «+» и список.
func (s *Sidebar) buildRepositories() *qt6.QVBoxLayout {
	block := qt6.NewQVBoxLayout2()
	block.QLayout.SetContentsMargins(panelMargin, 8, panelMargin, panelMargin)
	block.QBoxLayout.SetSpacing(4)

	header, add := newSectionHeader(repositoriesTitle, addRepositoryTip, s.widget)
	add.OnClicked(s.onAddRepositoryClicked)
	block.QBoxLayout.AddWidget(header)

	s.repositoryRows = qt6.NewQVBoxLayout2()
	s.repositoryRows.QLayout.SetContentsMargins(0, 0, 0, 0)
	s.repositoryRows.QBoxLayout.SetSpacing(4)
	block.QBoxLayout.AddLayout(s.repositoryRows.QLayout)

	// Сообщение об ошибке появляется только с ошибкой и не занимает места в остальное время.
	s.errorLbl = qt6.NewQLabel5("", s.widget)
	setObjectName(s.errorLbl.QWidget, "sectionError")
	s.errorLbl.SetWordWrap(true)
	s.errorLbl.Hide()
	block.QBoxLayout.AddWidget(s.errorLbl.QWidget)

	s.ShowRepositories()
	return block
}

// ShowRepositories перечитывает список репозиториев из папки и перерисовывает строки
// раздела (UC-0010). Чтение папки быстрое, поэтому идет в главном потоке. Сообщение
// под заголовком — о загрузке или об удалении — пропадает: список обновился.
func (s *Sidebar) ShowRepositories() {
	for _, row := range s.rows {
		s.repositoryRows.QLayout.RemoveWidget(row.button.QWidget)
		row.button.DeleteLater()
	}
	s.rows = nil
	s.errorLbl.Hide()

	list, err := s.useCases.List.Do(s.ctx)
	if err != nil {
		s.errorLbl.SetText("Не удалось загрузить репозитории")
		s.errorLbl.Show()
		return
	}

	icon := folderIcon()
	for _, repository := range list {
		row := s.newRepositoryRow(repository.Name, icon)
		s.repositoryRows.QBoxLayout.AddWidget(row.button.QWidget)
		s.rows = append(s.rows, row)
	}
	// Удаление еще идет, а список перерисован: строка снова показывает «Удаление…».
	for i := range s.rows {
		if s.rows[i].name == s.deleting {
			s.showDeleting(&s.rows[i])
		}
	}
	s.highlight()
}

// onAddRepositoryClicked открывает окно нового репозитория; добавленный репозиторий
// появляется в списке и выбирается (UC-0010, UC-0007). По кнопке «Открыть настройки»
// в окне открывается раздел настроек — там задают токен GitLab.
func (s *Sidebar) onAddRepositoryClicked() {
	result := runRepositoryDialog(s.widget.Window(), s.ctx, s.useCases.Check.Do, s.useCases.Add.Do)
	switch {
	case result.added != "":
		s.ShowRepositories()
		s.choose(section{kind: sectionRepository, repository: result.added})
	case result.openSettings:
		s.choose(section{kind: sectionSettings})
	}
}

// onDeleteClicked спрашивает подтверждение и удаляет репозиторий (UC-0011). Пока
// удаляется другой репозиторий, корзина ничего не делает: удаляется один за раз.
// Строку корзина не выбирает, поэтому рабочая область остается в прежнем разделе.
func (s *Sidebar) onDeleteClicked(name string) {
	if s.deleting != "" {
		return
	}
	if !runDeleteRepositoryDialog(s.widget.Window(), name) {
		return
	}
	s.startDeleting(name)

	// Удаление клона — работа с диском: идет в фоновой горутине, а результат приходит
	// в виджеты только через возврат в главный поток (mainthread.Wait), иначе
	// приложение упадет.
	go func() {
		err := s.useCases.Delete.Do(s.ctx, name)
		mainthread.Wait(func() { s.onDeleted(name, err) })
	}()
}

// startDeleting переводит строку репозитория в состояние удаления: «Удаление…», строка
// недоступна, корзина спрятана. Пока имя в deleting, корзина не показывается и у других
// строк. Отмены нет.
func (s *Sidebar) startDeleting(name string) {
	s.deleting = name
	for i := range s.rows {
		if s.rows[i].name == name {
			s.showDeleting(&s.rows[i])
		}
	}
}

// showDeleting переводит строку в вид «идет удаление».
func (s *Sidebar) showDeleting(row *repositoryRow) {
	row.button.SetText(deletingRepositoryText)
	row.button.SetEnabled(false)
	row.trash.Hide()
}

// onDeleted вызывается в главном потоке, когда удаление закончилось. Не удалось —
// строка возвращается в обычный вид, а под заголовком появляется «Не удалось удалить
// репозиторий»; сообщение пропадает при следующем обновлении списка. Удался — список
// перечитывается: репозитория в нем больше нет, — и окно узнает об удалении.
func (s *Sidebar) onDeleted(name string, err error) {
	s.deleting = ""
	if err != nil {
		for i := range s.rows {
			if s.rows[i].name == name {
				s.restoreRow(&s.rows[i])
			}
		}
		s.errorLbl.SetText("Не удалось удалить репозиторий")
		s.errorLbl.Show()
		return
	}
	s.ShowRepositories()
	if s.onRepositoryDeleted != nil {
		s.onRepositoryDeleted(name)
	}
}

// restoreRow возвращает строке имя репозитория и доступность. Корзина показывается
// снова, только если курсор стоит на строке: иначе она появится при наведении.
func (s *Sidebar) restoreRow(row *repositoryRow) {
	row.button.SetText(row.name)
	row.button.SetEnabled(true)
	if row.button.UnderMouse() {
		row.trash.Show()
	}
}

// newRepositoryRow собирает строку репозитория: кнопка со значком и именем, а поверх
// нее справа — корзина (UC-0011).
func (s *Sidebar) newRepositoryRow(name string, icon *qt6.QIcon) repositoryRow {
	button := newNavRow("repoItem", name, icon, s.widget)
	button.OnClicked(func() { s.choose(section{kind: sectionRepository, repository: name}) })

	// Корзина — отдельный виджет поверх кнопки: ее нажатие не нажимает строку,
	// и репозиторий не выбирается.
	trash := qt6.NewQToolButton(button.QWidget)
	setObjectName(trash.QWidget, "navItemDelete")
	trash.SetIcon(trashIcon())
	trash.SetIconSize(qt6.NewQSize2(iconSize, iconSize))
	trash.SetToolTip(deleteRepositoryTip)
	trash.SetFocusPolicy(qt6.NoFocus)
	trash.OnClicked(func() { s.onDeleteClicked(name) })
	trash.Hide()

	// Корзина появляется, пока курсор на строке, и скрывается, когда уходит с нее, —
	// как «+» у заголовка. Пока идет удаление, она не появляется ни у одной строки.
	button.OnEnterEvent(func(super func(e *qt6.QEnterEvent), e *qt6.QEnterEvent) {
		if s.deleting == "" {
			trash.Show()
		}
		super(e)
	})
	button.OnLeaveEvent(func(super func(e *qt6.QEvent), e *qt6.QEvent) {
		trash.Hide()
		super(e)
	})
	// Корзина лежит на кнопке без раскладки: при изменении ширины строки она ставится
	// на место.
	button.OnResizeEvent(func(super func(e *qt6.QResizeEvent), e *qt6.QResizeEvent) {
		super(e)
		placeTrash(button.QWidget, trash.QWidget)
	})
	placeTrash(button.QWidget, trash.QWidget)

	return repositoryRow{button: button, trash: trash, name: name}
}

// placeTrash ставит корзину в правый конец строки, по центру ее высоты.
func placeTrash(button, trash *qt6.QWidget) {
	trash.SetGeometry(
		button.Width()-trashMargin-trashSize,
		(button.Height()-trashSize)/2,
		trashSize,
		trashSize,
	)
}

// newNavRow создает строку меню или репозитория со значком и подписью — как «Plugin
// Marketplace» в ZCode. Строка переключаемая: выбранная строка остается подсвеченной.
// objectName задает правила таблицы стилей для строки.
func newNavRow(objectName, text string, icon *qt6.QIcon, parent *qt6.QWidget) *qt6.QPushButton {
	button := qt6.NewQPushButton6(icon, text, parent)
	setObjectName(button.QWidget, objectName)
	// Значок берется целиком, вместе с прозрачным запасом справа, если он есть.
	button.SetIconSize(icon.ActualSize(qt6.NewQSize2(2*iconSize, 2*iconSize)))
	button.SetCheckable(true)
	return button
}

// newSectionHeader создает заголовок раздела: серую подпись и кнопку «+» справа.
// Кнопка появляется только пока курсор на заголовке — как в ZCode.
func newSectionHeader(title, addTip string, parent *qt6.QWidget) (*qt6.QWidget, *qt6.QToolButton) {
	header := qt6.NewQWidget(parent)
	setObjectName(header, "sectionHeader")
	layout := qt6.NewQHBoxLayout2()
	layout.QLayout.SetContentsMargins(6, 0, 2, 0)
	header.SetLayout(layout.QLayout)

	label := qt6.NewQLabel5(title, header)
	setObjectName(label.QWidget, "sectionLabel")
	layout.QBoxLayout.AddWidget(label.QWidget)
	layout.QBoxLayout.AddStretch()

	add := qt6.NewQToolButton(header)
	setObjectName(add.QWidget, "sectionAdd")
	add.SetIcon(plusIcon())
	add.SetIconSize(qt6.NewQSize2(iconSize, iconSize))
	add.SetToolTip(addTip)
	add.Hide()
	layout.QBoxLayout.AddWidget(add.QWidget)

	header.OnEnterEvent(func(super func(e *qt6.QEnterEvent), e *qt6.QEnterEvent) {
		add.Show()
		super(e)
	})
	header.OnLeaveEvent(func(super func(e *qt6.QEvent), e *qt6.QEvent) {
		add.Hide()
		super(e)
	})
	return header, add
}

// newSeparator создает разделительную полосу между строками меню и разделами.
func newSeparator(parent *qt6.QWidget) *qt6.QWidget {
	separator := qt6.NewQWidget(parent)
	setObjectName(separator, "separator")
	return separator
}
