package ui

import "github.com/mappu/miqt/qt6"

// Значки панели управления повторяют контурные значки ZCode (набор Lucide,
// лицензия ISC): рисунок задан на сетке iconGrid×iconGrid и обводится линией
// шириной 2 со скругленными углами и концами. Значки рисуются кодом, потому что
// у приложения нет файлов ресурсов.
const (
	iconSize  = 16        // сторона значка в пикселях
	iconGrid  = 24.0      // сторона сетки, на которой задан рисунок
	iconColor = "#f4f4f4" // тот же, что у подписей строк меню

	// folderIconGap — прозрачный запас справа у значка папки: название репозитория
	// стоит дальше от значка, чем подписи строк меню.
	folderIconGap = 8
)

// strokeIcon обводит контуры значка и собирает из них значок высотой iconSize:
// в обычном размере и удвоенном для экранов с высокой плотностью пикселей.
// gap — прозрачный запас справа от рисунка. Кнопка ставит подпись на фиксированном
// расстоянии от значка, поэтому отступ до подписи задается внутри значка.
func strokeIcon(gap int, paths ...*qt6.QPainterPath) *qt6.QIcon {
	return strokeIconColored(iconColor, gap, paths...)
}

// strokeIconColored — то же, что strokeIcon, но линией заданного цвета.
func strokeIconColored(color string, gap int, paths ...*qt6.QPainterPath) *qt6.QIcon {
	pen := qt6.NewQPen3(qt6.NewQColor6(color))
	pen.SetWidthF(2)
	pen.SetCapStyle(qt6.RoundCap)
	pen.SetJoinStyle(qt6.RoundJoin)

	icon := qt6.NewQIcon()
	for _, scale := range []int{1, 2} {
		width := (iconSize + gap) * scale
		side := iconSize * scale
		pixmap := qt6.NewQPixmap2(width, side)
		pixmap.FillWithFillColor(qt6.NewQColor6("transparent"))

		painter := qt6.NewQPainter2(pixmap.QPaintDevice)
		painter.SetRenderHint(qt6.QPainter__Antialiasing)
		unit := float64(side) / iconGrid
		painter.Scale(unit, unit)
		painter.SetPenWithPen(pen)
		painter.SetBrushWithStyle(qt6.NoBrush)
		for _, path := range paths {
			painter.DrawPath(path)
		}
		painter.End()

		pixmap.SetDevicePixelRatio(float64(scale))
		icon.AddPixmap(pixmap)
	}
	return icon
}

// blocksIcon — значок «Plugin Marketplace» в ZCode: квадрат, разделенный на три
// части, и маленький квадрат поверх его правого верхнего угла.
func blocksIcon() *qt6.QIcon {
	cells := qt6.NewQPainterPath2(qt6.NewQPointF3(10, 22))
	cells.LineTo2(10, 6)
	cells.LineTo2(2, 6)
	cells.LineTo2(2, 22)
	cells.LineTo2(18, 22)
	cells.LineTo2(18, 14)
	cells.LineTo2(2, 14)

	corner := qt6.NewQPainterPath()
	corner.AddRoundedRect2(14, 2, 8, 8, 1, 1)

	return strokeIcon(0, cells, corner)
}

// agentDialogIcon — значок «Диалог с агентом»: облако разговора с глазами, ушами
// и антенной, как «bot-message-square» в Lucide.
func agentDialogIcon() *qt6.QIcon {
	bubble := qt6.NewQPainterPath2(qt6.NewQPointF3(20, 16))
	bubble.ArcTo2(16, 14, 4, 4, 0, -90)
	bubble.LineTo2(8.828, 18)
	bubble.ArcTo2(6.828, 18, 4, 4, 90, 45)
	bubble.LineTo2(5.212, 20.788)
	bubble.ArcTo2(4, 19.576, 1.42, 1.42, 315, -135)
	bubble.LineTo2(4, 8)
	bubble.ArcTo2(4, 6, 4, 4, 180, -90)
	bubble.LineTo2(18, 6)
	bubble.ArcTo2(16, 6, 4, 4, 90, -90)
	bubble.CloseSubpath()

	return strokeIcon(0,
		bubble,
		segmentIcon(12, 6, 12, 2), // антенна
		segmentIcon(12, 2, 8, 2),
		segmentIcon(9, 11, 9, 13), // глаза
		segmentIcon(15, 11, 15, 13),
		segmentIcon(2, 12, 4, 12), // уши
		segmentIcon(20, 12, 22, 12),
	)
}

// segmentIcon — отрезок контура значка от точки (x1, y1) до точки (x2, y2).
func segmentIcon(x1, y1, x2, y2 float64) *qt6.QPainterPath {
	segment := qt6.NewQPainterPath2(qt6.NewQPointF3(x1, y1))
	segment.LineTo2(x2, y2)
	return segment
}

// folderIcon — значок репозитория, как у папок проектов в ZCode.
func folderIcon() *qt6.QIcon {
	folder := qt6.NewQPainterPath2(qt6.NewQPointF3(20, 20))
	folder.LineTo2(22, 18)
	folder.LineTo2(22, 6)
	folder.LineTo2(12.1, 6)
	folder.LineTo2(10.41, 5.1)
	folder.LineTo2(9.6, 3.9)
	folder.LineTo2(7.93, 3)
	folder.LineTo2(4, 3)
	folder.LineTo2(2, 5)
	folder.LineTo2(2, 18)
	folder.LineTo2(4, 20)
	folder.CloseSubpath()

	return strokeIcon(folderIconGap, folder)
}

// plusIcon — значок «+» у заголовка раздела, как кнопка добавления в ZCode.
func plusIcon() *qt6.QIcon {
	plus := qt6.NewQPainterPath2(qt6.NewQPointF3(5, 12))
	plus.LineTo2(19, 12)
	plus.MoveTo2(12, 5)
	plus.LineTo2(12, 19)

	return strokeIcon(0, plus)
}

// trashIcon — значок корзины в строке репозитория (UC-0011), как «trash-2» в Lucide:
// ведро, крышка с ручкой и две черточки на ведре.
func trashIcon() *qt6.QIcon {
	// Ведро: от правого верхнего угла вниз, скругленный правый нижний угол, дно,
	// скругленный левый нижний угол и вверх до левого верхнего угла.
	bucket := qt6.NewQPainterPath2(qt6.NewQPointF3(19, 6))
	bucket.LineTo2(19, 20)
	bucket.CubicTo2(19, 21, 18, 22, 17, 22)
	bucket.LineTo2(7, 22)
	bucket.CubicTo2(6, 22, 5, 21, 5, 20)
	bucket.LineTo2(5, 6)

	// Ручка: скругленный верх над крышкой.
	handle := qt6.NewQPainterPath2(qt6.NewQPointF3(8, 6))
	handle.LineTo2(8, 4)
	handle.CubicTo2(8, 3, 9, 2, 10, 2)
	handle.LineTo2(14, 2)
	handle.CubicTo2(15, 2, 16, 3, 16, 4)
	handle.LineTo2(16, 6)

	return strokeIcon(0,
		segmentIcon(3, 6, 21, 6), // крышка
		bucket,
		handle,
		segmentIcon(10, 11, 10, 17), // черточки на ведре
		segmentIcon(14, 11, 14, 17),
	)
}

// Кнопки окна (UC-0006) — как в ZCode: черта, квадрат, два квадрата и крестик.

func minusIcon() *qt6.QIcon {
	minus := qt6.NewQPainterPath2(qt6.NewQPointF3(5, 12))
	minus.LineTo2(19, 12)

	return strokeIcon(0, minus)
}

// maximizeIcon — значок «развернуть»: квадрат.
func maximizeIcon() *qt6.QIcon {
	square := qt6.NewQPainterPath()
	square.AddRoundedRect2(4, 4, 16, 16, 2, 2)

	return strokeIcon(0, square)
}

// restoreIcon — значок «восстановить» у развернутого окна: два квадрата друг на друге.
func restoreIcon() *qt6.QIcon {
	front := qt6.NewQPainterPath()
	front.AddRoundedRect2(3, 7, 13, 13, 2, 2)

	back := qt6.NewQPainterPath2(qt6.NewQPointF3(7, 4))
	back.LineTo2(20, 4)
	back.LineTo2(20, 16)

	return strokeIcon(0, front, back)
}

// closeIcon — значок «закрыть»: крестик.
func closeIcon() *qt6.QIcon {
	cross := qt6.NewQPainterPath2(qt6.NewQPointF3(5, 5))
	cross.LineTo2(19, 19)
	cross.MoveTo2(19, 5)
	cross.LineTo2(5, 19)

	return strokeIcon(0, cross)
}

// terminalIcon — значок «Toggle terminal» (UC-0009), как «terminal» в Lucide:
// уголок приглашения командной строки и черта под ним.
func terminalIcon() *qt6.QIcon {
	prompt := qt6.NewQPainterPath2(qt6.NewQPointF3(4, 17))
	prompt.LineTo2(10, 11)
	prompt.LineTo2(4, 5)

	return strokeIcon(0, prompt, segmentIcon(12, 19, 20, 19))
}

// tabCloseIcon — значок «закрыть» на вкладке терминала: крестик серым, как подпись
// невыбранной вкладки.
func tabCloseIcon() *qt6.QIcon {
	cross := qt6.NewQPainterPath2(qt6.NewQPointF3(6, 6))
	cross.LineTo2(18, 18)
	cross.MoveTo2(18, 6)
	cross.LineTo2(6, 18)

	return strokeIconColored(tabCloseIconColor, 0, cross)
}
