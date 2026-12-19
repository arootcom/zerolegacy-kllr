package ui

import "github.com/mappu/miqt/qt6"

// Оформление ответа агента. Qt превращает Markdown в документ сам — заголовки, списки
// и ссылки он размечает по-своему, а таблицу стилей документа при этом не применяет,
// поэтому код и заголовки доводятся обходом документа.
const (
	headingColor    = "#fbfbfe"
	inlineCodeColor = "#fbfbfe"
	inlineCodeBack  = "#303030"
	blockCodeColor  = "#d4d4d4"
	blockCodeBack   = "#262626"
	codeFontPixels  = 13
)

// decorateMarkdown выделяет код и осветляет заголовки в документе с ответом агента.
func decorateMarkdown(doc *qt6.QTextDocument) {
	// Диапазоны формата блоков появляются только после раскладки документа.
	doc.DocumentLayout().DocumentSize()

	cursor := qt6.NewQTextCursor2(doc)
	cursor.BeginEditBlock()
	defer cursor.EndEditBlock()

	for block := doc.Begin(); block.IsValid(); block = block.Next() {
		if isCodeBlock(block) {
			decorateCodeBlock(cursor, block)
			continue
		}
		if block.BlockFormat().IntProperty(int(qt6.QTextFormat__HeadingLevel)) > 0 {
			mergeText(cursor, block.Position(), block.Length()-1, func(format *qt6.QTextCharFormat) {
				format.SetForeground(brush(headingColor))
			})
		}
		decorateInlineCode(cursor, block)
	}
}

// isCodeBlock сообщает, что блок — строка блока кода.
func isCodeBlock(block *qt6.QTextBlock) bool {
	return block.IsValid() && block.BlockFormat().HasProperty(int(qt6.QTextFormat__BlockCodeLanguage))
}

// decorateCodeBlock кладет строку блока кода на плашку и задает ему моноширинный шрифт
// поменьше. Строки блока кода — отдельные блоки документа, поэтому поля остаются
// только по краям всего фрагмента, чтобы не разрывать его на полоски.
func decorateCodeBlock(cursor *qt6.QTextCursor, block *qt6.QTextBlock) {
	format := block.BlockFormat()
	format.SetBackground(brush(blockCodeBack))
	format.SetTopMargin(0)
	if !isCodeBlock(block.Previous()) {
		format.SetTopMargin(6)
	}
	format.SetBottomMargin(0)
	if !isCodeBlock(block.Next()) {
		format.SetBottomMargin(10)
	}
	format.SetLeftMargin(12)
	format.SetRightMargin(8)
	cursor.SetPosition(block.Position())
	cursor.SetBlockFormat(format)

	codeFormat := qt6.NewQTextCharFormat()
	codeFormat.SetForeground(brush(blockCodeColor))
	codeFormat.SetFont(codeFont())
	cursor.SetBlockCharFormat(codeFormat)
}

// decorateInlineCode выделяет строчный код: импортер помечает его непропорциональным
// шрифтом. Сначала берутся готовые диапазоны формата блока — это дешевле, чем
// проверять каждый символ; если раскладка их еще не построила, текст идет посимвольно.
func decorateInlineCode(cursor *qt6.QTextCursor, block *qt6.QTextBlock) {
	spans := block.TextFormats()
	if len(spans) == 0 {
		decorateInlineCodeBySymbols(cursor, block)
		return
	}
	for i := range spans {
		if span := &spans[i]; span.Format().FontFixedPitch() {
			paintInlineCode(cursor, block.Position()+span.Start(), span.Length())
		}
	}
}

// decorateInlineCodeBySymbols находит строчный код последовательной проверкой
// формата каждого символа блока.
func decorateInlineCodeBySymbols(cursor *qt6.QTextCursor, block *qt6.QTextBlock) {
	start, end := block.Position(), block.Position()+block.Length()-1
	for start < end {
		cursor.SetPosition(start)
		if !cursor.CharFormat().FontFixedPitch() {
			start++
			continue
		}
		stop := start + 1
		for stop < end {
			cursor.SetPosition(stop)
			if !cursor.CharFormat().FontFixedPitch() {
				break
			}
			stop++
		}
		paintInlineCode(cursor, start, stop-start)
		start = stop
	}
}

// paintInlineCode задает строчному коду плашку и моноширинный шрифт поменьше.
func paintInlineCode(cursor *qt6.QTextCursor, start, length int) {
	mergeText(cursor, start, length, func(format *qt6.QTextCharFormat) {
		format.SetForeground(brush(inlineCodeColor))
		format.SetBackground(brush(inlineCodeBack))
		format.SetFont(codeFont())
	})
}

// mergeText добавляет свойства формата к тексту от start длиной length символов,
// не трогая остальное его оформление.
func mergeText(cursor *qt6.QTextCursor, start, length int, change func(*qt6.QTextCharFormat)) {
	if length <= 0 {
		return
	}
	cursor.SetPosition(start)
	cursor.MovePosition3(qt6.QTextCursor__NextCharacter, qt6.QTextCursor__KeepAnchor, length)
	format := qt6.NewQTextCharFormat()
	change(format)
	cursor.MergeCharFormat(format)
}

func brush(hex string) *qt6.QBrush {
	return qt6.NewQBrush3(qt6.NewQColor6(hex))
}

func codeFont() *qt6.QFont {
	font := qt6.NewQFont3([]string{"DejaVu Sans Mono", "Noto Sans Mono", "monospace"})
	font.SetPixelSize(codeFontPixels)
	return font
}
