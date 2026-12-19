package ui

import (
	"math"

	"github.com/mappu/miqt/qt6"
)

// Рамку окна приложение рисует само, как в ZCode (UC-0006): окно без системной
// рамки, со скругленными углами, светлой линией по краю и кнопками со значками.
// Перемещают окно и меняют его размер менеджер окон: окно лишь просит его начать,
// а в панели задач ведет себя как обычно — сворачивается, разворачивается и закрывается.
const (
	windowRadius      = 8            // радиус скругления углов окна в пикселях
	windowBorderColor = "#ffffff"    // линия по внешнему краю окна
	dialogColor       = "#1e1e1e"    // фон окна диалога
	edgeSize          = 5            // полоса вдоль края окна, за которую окно меняет размер
	rightEdgeSize     = 3            // у правого края полоса уже: там полоса прокрутки чата
	cornerCurve       = 0.5522847498 // доля радиуса до касательных кривой четверти окружности
)

// makeFrameless убирает у окна системную рамку и делает его фон прозрачным:
// скругленные углы поверх него рисует содержимое окна.
func makeFrameless(window *qt6.QWidget, kind qt6.WindowType) {
	window.SetWindowFlags(kind | qt6.FramelessWindowHint)
	window.SetAttribute(qt6.WA_TranslucentBackground)
}

// roundedPath строит контур прямоугольника со скругленными углами; нулевой радиус
// оставляет угол прямым. Радиусы перечислены по часовой стрелке, начиная с левого верхнего.
func roundedPath(width, height, topLeft, topRight, bottomRight, bottomLeft float64) *qt6.QPainterPath {
	k := cornerCurve
	path := qt6.NewQPainterPath2(qt6.NewQPointF3(topLeft, 0))
	path.LineTo2(width-topRight, 0)
	path.CubicTo2(width-topRight+k*topRight, 0, width, topRight-k*topRight, width, topRight)
	path.LineTo2(width, height-bottomRight)
	path.CubicTo2(width, height-bottomRight+k*bottomRight, width-bottomRight+k*bottomRight, height, width-bottomRight, height)
	path.LineTo2(bottomLeft, height)
	path.CubicTo2(bottomLeft-k*bottomLeft, height, 0, height-bottomLeft+k*bottomLeft, 0, height-bottomLeft)
	path.LineTo2(0, topLeft)
	path.CubicTo2(0, topLeft-k*topLeft, topLeft-k*topLeft, 0, topLeft, 0)
	path.CloseSubpath()
	return path
}

// paintWindowBackground закрашивает виджет цветом со скругленными углами. Так части
// окна, лежащие на его краях, рисуют свой фон сами: таблица стилей не скругляет то,
// что нарисовано поверх нее, а маска окна оставила бы на углах ступеньки. Нулевой
// радиус оставляет угол прямым.
func paintWindowBackground(widget *qt6.QWidget, color string, topLeft, topRight, bottomRight, bottomLeft float64) {
	painter := qt6.NewQPainter2(widget.QPaintDevice)
	defer painter.End()
	painter.SetRenderHint(qt6.QPainter__Antialiasing)
	fillWindow(painter, float64(widget.Width()), float64(widget.Height()), color, topLeft, topRight, bottomRight, bottomLeft)
}

// paintWindowFrame закрашивает окно, как paintWindowBackground, и обводит его край.
func paintWindowFrame(widget *qt6.QWidget, color string, topLeft, topRight, bottomRight, bottomLeft float64) {
	painter := qt6.NewQPainter2(widget.QPaintDevice)
	defer painter.End()
	painter.SetRenderHint(qt6.QPainter__Antialiasing)
	width, height := float64(widget.Width()), float64(widget.Height())
	fillWindow(painter, width, height, color, topLeft, topRight, bottomRight, bottomLeft)
	strokeWindowBorder(painter, width, height, topLeft, topRight, bottomRight, bottomLeft)
}

// fillWindow закрашивает прямоугольник заданного размера цветом со скругленными углами.
func fillWindow(painter *qt6.QPainter, width, height float64, color string, topLeft, topRight, bottomRight, bottomLeft float64) {
	painter.SetPenWithStyle(qt6.NoPen)
	path := roundedPath(width, height, topLeft, topRight, bottomRight, bottomLeft)
	painter.FillPath(path, qt6.NewQBrush3(qt6.NewQColor6(color)))
}

// strokeWindowBorder обводит край окна светлой линией в 1 px: без системной рамки
// темное окно иначе сливается с темным рабочим столом. Линия идет по внешнему
// контуру окна — по тому же, что и его заливка, — и занимает крайний ряд пикселей.
func strokeWindowBorder(painter *qt6.QPainter, width, height, topLeft, topRight, bottomRight, bottomLeft float64) {
	path := roundedPath(width-1, height-1, inset(topLeft), inset(topRight), inset(bottomRight), inset(bottomLeft))
	painter.Save()
	defer painter.Restore()
	// Линия в 1 px выходит четкой, когда идет по центрам пикселей, а не по их границам.
	painter.Translate2(0.5, 0.5)
	painter.SetBrushWithStyle(qt6.NoBrush)
	painter.SetPen(qt6.NewQColor6(windowBorderColor))
	painter.DrawPath(path)
}

// inset возвращает радиус контура, смещенного на полпикселя внутрь к заливке.
func inset(radius float64) float64 {
	return math.Max(0, radius-0.5)
}

// windowBorder — прозрачный слой поверх содержимого окна: рисует линию по его краю.
// Слой не реагирует на мышь, поэтому не мешает виджетам под ним.
type windowBorder struct {
	widget *qt6.QWidget
	corner func() float64 // радиус углов окна; у развернутого окна углы прямые
}

// newWindowBorder создает слой поверх окна. Он нужен там, где содержимое закрывает
// окно целиком и рисует свой фон само: линия, нарисованная самим окном, осталась бы
// под содержимым. Слой лежит поверх всего и растягивается на окно вызовом layout.
func newWindowBorder(window *qt6.QWidget, corner func() float64) *windowBorder {
	border := &windowBorder{corner: corner}
	border.widget = qt6.NewQWidget(window)
	border.widget.SetAttribute(qt6.WA_TransparentForMouseEvents)
	border.widget.OnPaintEvent(func(super func(e *qt6.QPaintEvent), e *qt6.QPaintEvent) {
		painter := qt6.NewQPainter2(border.widget.QPaintDevice)
		defer painter.End()
		painter.SetRenderHint(qt6.QPainter__Antialiasing)
		r := border.corner()
		strokeWindowBorder(painter, float64(border.widget.Width()), float64(border.widget.Height()), r, r, r, r)
	})
	return border
}

// layout растягивает слой на все окно; вызывается при изменении размера окна.
func (b *windowBorder) layout(window *qt6.QWidget) {
	b.widget.SetGeometry(0, 0, window.Width(), window.Height())
}

// SetVisible показывает или прячет линию по краю.
func (b *windowBorder) SetVisible(visible bool) {
	b.widget.SetVisible(visible)
}

// newWindowButton создает кнопку окна со значком. Вид кнопки задает таблица стилей.
func newWindowButton(icon *qt6.QIcon, tooltip string, parent *qt6.QWidget) *qt6.QToolButton {
	button := qt6.NewQToolButton(parent)
	setObjectName(button.QWidget, "windowButton")
	button.SetIcon(icon)
	button.SetIconSize(qt6.NewQSize2(iconSize, iconSize))
	button.SetToolTip(tooltip)
	button.SetFocusPolicy(qt6.NoFocus)
	return button
}

// makeDraggable позволяет перемещать окно за виджет. Менеджер окон получает
// запрос не сразу по нажатию, а когда курсор уйдет от точки нажатия: иначе он
// перехватывает и щелчки без движения, и двойной щелчок по виджету не срабатывает.
func makeDraggable(area *qt6.QWidget, window *qt6.QWidget) {
	pressed, origin := false, (*qt6.QPointF)(nil)
	area.OnMousePressEvent(func(super func(e *qt6.QMouseEvent), e *qt6.QMouseEvent) {
		if e.Button() == qt6.LeftButton {
			pressed, origin = true, e.Position()
			return // нажатие не передается дальше: окно решает, щелчок это или перетаскивание
		}
		super(e)
	})
	area.OnMouseMoveEvent(func(super func(e *qt6.QMouseEvent), e *qt6.QMouseEvent) {
		if pressed && e.Buttons()&qt6.LeftButton != 0 && movedAway(e.Position(), origin) {
			pressed = false
			startWindowMove(window) // дальше окно ведет менеджер окон
			return
		}
		super(e)
	})
	area.OnMouseReleaseEvent(func(super func(e *qt6.QMouseEvent), e *qt6.QMouseEvent) {
		pressed = false
		super(e)
	})
}

// movedAway сообщает, что курсор ушел от точки нажатия дальше, чем разрешено для щелчка.
func movedAway(position, origin *qt6.QPointF) bool {
	dx := math.Abs(position.X() - origin.X())
	dy := math.Abs(position.Y() - origin.Y())
	return int(dx+dy) >= qt6.QApplication_StartDragDistance()
}

// toggleMaximize разворачивает окно на весь экран или возвращает прежний размер.
func toggleMaximize(window *qt6.QWidget) {
	if window.IsMaximized() {
		window.ShowNormal()
		return
	}
	window.ShowMaximized()
}

// frameDialog оформляет диалог без системной рамки: строка с названием и кнопкой
// «закрыть», под ней — содержимое из раскладки body. Отступ содержимого от строки
// задает сама строка, поэтому сверху у body оставлен небольшой отступ. Фон и
// скругленные углы рисует сам диалог.
func frameDialog(dialog *qt6.QDialog, title string, body *qt6.QVBoxLayout) {
	makeFrameless(dialog.QWidget, qt6.Dialog)
	dialog.SetSizeGripEnabled(false)

	outer := qt6.NewQVBoxLayout2()
	outer.QLayout.SetContentsMargins(0, 0, 0, 0)
	outer.QBoxLayout.SetSpacing(0)
	dialog.SetLayout(outer.QLayout)

	margins := body.QLayout.ContentsMargins()
	body.QLayout.SetContentsMargins(margins.Left(), 4, margins.Right(), margins.Bottom())

	outer.QBoxLayout.AddWidget(newTitleRow(title, dialog))
	outer.QBoxLayout.AddLayout(body.QLayout)

	dialog.OnPaintEvent(func(super func(e *qt6.QPaintEvent), e *qt6.QPaintEvent) {
		paintWindowFrame(dialog.QWidget, dialogColor, windowRadius, windowRadius, windowRadius, windowRadius)
	})
}

// newTitleRow создает строку сверху окна диалога: название слева, «закрыть» справа.
// За строку окно перемещается.
func newTitleRow(title string, dialog *qt6.QDialog) *qt6.QWidget {
	row := qt6.NewQWidget(dialog.QWidget)
	setObjectName(row, "windowTitleRow")
	layout := qt6.NewQHBoxLayout2()
	layout.QLayout.SetContentsMargins(24, 0, 10, 0)
	row.SetLayout(layout.QLayout)

	label := qt6.NewQLabel5(title, row)
	setObjectName(label.QWidget, "windowTitle")
	layout.QBoxLayout.AddWidget(label.QWidget)
	layout.QBoxLayout.AddStretch()

	close := newWindowButton(closeIcon(), "Закрыть", row)
	close.OnClicked(dialog.Reject)
	layout.QBoxLayout.AddWidget(close.QWidget)

	makeDraggable(row, dialog.QWidget)
	return row
}

// startWindowMove просит менеджер окон начать перемещение окна. Возвращает true,
// если он взялся за перемещение.
func startWindowMove(window *qt6.QWidget) bool {
	handle := window.WindowHandle()
	return handle != nil && handle.StartSystemMove()
}

// resizeEdges — прозрачные полосы вдоль краев окна: курсор на них меняет форму,
// а нажатие просит менеджер окон изменить размер окна.
type resizeEdges struct {
	zones  []resizeZone
	widget []*qt6.QWidget
}

// resizeZone — одна полоса: края окна, за которые она отвечает, форма курсора
// и положение внутри окна.
type resizeZone struct {
	edges  qt6.Edge
	cursor qt6.CursorShape
	rect   func(width, height int) (x, y, w, h int)
}

// newResizeEdges раскладывает полосы по краям окна; они лежат поверх содержимого.
func newResizeEdges(window *qt6.QWidget) *resizeEdges {
	e, r := edgeSize, rightEdgeSize
	resize := &resizeEdges{zones: []resizeZone{
		{qt6.TopEdge, qt6.SizeVerCursor, func(width, _ int) (int, int, int, int) { return e, 0, width - 2*e, e }},
		{qt6.BottomEdge, qt6.SizeVerCursor, func(width, height int) (int, int, int, int) { return e, height - e, width - e - r, e }},
		{qt6.LeftEdge, qt6.SizeHorCursor, func(_, height int) (int, int, int, int) { return 0, e, e, height - 2*e }},
		{qt6.RightEdge, qt6.SizeHorCursor, func(width, height int) (int, int, int, int) { return width - r, e, r, height - 2*e }},
		{qt6.TopEdge | qt6.LeftEdge, qt6.SizeFDiagCursor, func(int, int) (int, int, int, int) { return 0, 0, e, e }},
		{qt6.TopEdge | qt6.RightEdge, qt6.SizeBDiagCursor, func(width, _ int) (int, int, int, int) { return width - e, 0, e, e }},
		{qt6.BottomEdge | qt6.RightEdge, qt6.SizeFDiagCursor, func(width, height int) (int, int, int, int) { return width - e, height - e, e, e }},
		{qt6.BottomEdge | qt6.LeftEdge, qt6.SizeBDiagCursor, func(_, height int) (int, int, int, int) { return 0, height - e, e, e }},
	}}

	for _, zone := range resize.zones {
		widget := qt6.NewQWidget(window)
		widget.SetCursor(qt6.NewQCursor2(zone.cursor))
		widget.SetFocusPolicy(qt6.NoFocus)
		widget.OnMousePressEvent(func(super func(e *qt6.QMouseEvent), e *qt6.QMouseEvent) {
			if e.Button() == qt6.LeftButton {
				startWindowResize(window, zone.edges)
				return // размер меняет менеджер окон
			}
			super(e)
		})
		resize.widget = append(resize.widget, widget)
	}
	return resize
}

// layout расставляет полосы по краям окна; вызывается при изменении размера окна.
func (r *resizeEdges) layout(window *qt6.QWidget) {
	for i, zone := range r.zones {
		x, y, width, height := zone.rect(window.Width(), window.Height())
		r.widget[i].SetGeometry(x, y, width, height)
	}
}

// SetVisible показывает или прячет полосы: у развернутого окна размер не меняется.
func (r *resizeEdges) SetVisible(visible bool) {
	for _, widget := range r.widget {
		widget.SetVisible(visible)
	}
}

// startWindowResize просит менеджер окон начать изменение размера окна за заданные края.
func startWindowResize(window *qt6.QWidget, edges qt6.Edge) {
	handle := window.WindowHandle()
	if handle != nil {
		handle.StartSystemResize(edges)
	}
}
