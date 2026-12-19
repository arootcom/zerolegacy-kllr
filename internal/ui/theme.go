package ui

import "github.com/mappu/miqt/qt6"

// Оформление повторяет темную тему ZCode: почти черный фон, темно-серые поверхности,
// тонкие полупрозрачные границы, скругления и светлые основные кнопки.
// Цвета соответствуют палитре ZCode (шкалы neutral и sky), размер текста — 14 px.
const styleSheet = `
* {
    font-family: "Noto Sans", "DejaVu Sans", "Sans Serif";
    font-size: 14px;
    color: #d4d4d4;
}

/* Рамку окна приложение рисует само (UC-0006): фон окна прозрачный, а его части
   сами закрашивают себя со скругленными углами; светлая линия по краю окна
   тоже рисуется в обработчике paintEvent (см. windowframe.go). Поэтому у QMainWindow,
   QDialog, панели управления, чата и верхней строки окна фон задан не здесь. */

QDialog {
    background: transparent;
}

QMainWindow {
    background: transparent;
}

QWidget#windowTitleRow {
    min-height: 44px;
    max-height: 44px;
}

QLabel#windowTitle {
    color: #fbfbfe;
    font-size: 15px;
    font-weight: 600;
}

QToolButton#windowButton {
    background: transparent;
    border: none;
    border-radius: 6px;
    padding: 0px;
    min-width: 32px;
    max-width: 32px;
    min-height: 32px;
    max-height: 32px;
}

QToolButton#windowButton:hover {
    background: rgba(255, 255, 255, 0.1);
}

QToolButton#windowButton:pressed {
    background: rgba(255, 255, 255, 0.16);
}

QLabel {
    background: transparent;
}

QLabel#title {
    color: #fbfbfe;
    font-size: 18px;
    font-weight: 600;
}

QLabel#fieldLabel {
    color: #a3a3a3;
    font-size: 13px;
}

QLabel#hint {
    color: #a3a3a3;
    font-size: 13px;
}

QLabel#error {
    color: #f87171;
    font-size: 13px;
}

QLabel#modelName {
    color: #fbfbfe;
    font-family: "DejaVu Sans Mono", "Noto Sans Mono", monospace;
    font-size: 13px;
    font-weight: 700;
}

QLabel#chip {
    background: rgba(255, 255, 255, 0.05);
    border: 1px solid rgba(255, 255, 255, 0.1);
    border-radius: 6px;
    padding: 2px 8px;
    color: #d4d4d4;
    font-size: 12px;
}

QLineEdit {
    background: #2b2b2b;
    color: #fbfbfe;
    border: 1px solid rgba(255, 255, 255, 0.1);
    border-radius: 8px;
    padding: 8px 12px;
    min-height: 20px;
    selection-background-color: #38bdf8;
    selection-color: #0a0a0a;
}

QLineEdit:focus {
    border: 1px solid #38bdf8;
}

QLineEdit#bare {
    background: transparent;
    border: none;
    padding: 0px;
}

QLineEdit#bare:focus {
    border: none;
}

QComboBox {
    background: #2b2b2b;
    color: #fbfbfe;
    border: 1px solid rgba(255, 255, 255, 0.1);
    border-radius: 8px;
    padding: 8px 12px;
    min-height: 20px;
}

QComboBox:hover {
    border: 1px solid rgba(255, 255, 255, 0.15);
}

QComboBox:focus {
    border: 1px solid #38bdf8;
}

QComboBox QAbstractItemView {
    background: #2b2b2b;
    color: #fbfbfe;
    border: 1px solid rgba(255, 255, 255, 0.15);
    border-radius: 8px;
    padding: 4px;
    outline: none;
    selection-background-color: rgba(255, 255, 255, 0.1);
    selection-color: #fbfbfe;
}

QWidget#field {
    background: #2b2b2b;
    border: 1px solid rgba(255, 255, 255, 0.1);
    border-radius: 8px;
    min-height: 36px;
}

QPushButton {
    background: rgba(255, 255, 255, 0.05);
    color: #fbfbfe;
    border: 1px solid rgba(255, 255, 255, 0.1);
    border-radius: 8px;
    padding: 8px 16px;
    min-height: 20px;
}

QPushButton:hover {
    background: rgba(255, 255, 255, 0.1);
    border: 1px solid rgba(255, 255, 255, 0.15);
}

QPushButton:pressed {
    background: rgba(255, 255, 255, 0.16);
}

QPushButton#primary {
    background: #fafafa;
    color: #0a0a0a;
    border: none;
}

QPushButton#primary:hover {
    background: #e5e5e5;
}

QPushButton#primary:pressed {
    background: #d4d4d4;
}

QPushButton#primary:disabled {
    background: #404040;
    color: #a3a3a3;
}

QPushButton#ghost {
    background: transparent;
    padding: 5px 12px;
    min-height: 18px;
    font-size: 13px;
}

QPushButton#danger {
    background: transparent;
    border: none;
    color: #f87171;
    padding: 8px 12px;
}

QPushButton#danger:hover {
    background: rgba(248, 113, 113, 0.12);
    border: none;
}

QPushButton#navItem,
QPushButton#repoItem {
    background: transparent;
    border: none;
    border-radius: 8px;
    text-align: left;
    padding: 0px 10px;
    min-height: 32px;
    max-height: 32px;
    color: #f4f4f4;
}

QPushButton#navItem:hover,
QPushButton#repoItem:hover {
    background: rgba(255, 255, 255, 0.07);
}

QPushButton#navItem:pressed,
QPushButton#repoItem:pressed {
    background: rgba(255, 255, 255, 0.12);
}

/* Выбранная строка меню или репозитория остается подсвеченной, пока открыт её раздел (UC-0007) */

QPushButton#navItem:checked,
QPushButton#repoItem:checked {
    background: rgba(255, 255, 255, 0.08);
    color: #fbfbfe;
}

QPushButton#navItem:checked:hover,
QPushButton#repoItem:checked:hover {
    background: rgba(255, 255, 255, 0.12);
}

/* Строка репозитория, пока клон удаляется (UC-0011): строка недоступна,
   текст «Удаление…» серый. */

QPushButton#repoItem:disabled {
    color: #a3a3a3;
}

/* Справа в строке репозитория место под корзину, чтобы длинное имя не уходило под значок.
   32 px — это trashSize и два trashMargin в sidebar.go. */

QPushButton#repoItem {
    padding-right: 32px;
}

QPushButton#switch {
    background: #404040;
    color: #fbfbfe;
    border: none;
    border-radius: 10px;
    padding: 0px 0px 0px 3px;
    text-align: left;
    font-size: 16px;
}

QPushButton#switch:hover {
    background: #525252;
}

QPushButton#switch:checked {
    background: #fafafa;
    color: #171717;
    padding: 0px 3px 0px 0px;
    text-align: right;
}

QPushButton#switch:checked:hover {
    background: #e5e5e5;
}

QToolButton {
    background: transparent;
    border: none;
    color: #fbfbfe;
    padding: 4px 8px;
    font-size: 13px;
}

QToolButton:hover {
    background: transparent;
    color: #38bdf8;
}

QCheckBox {
    background: transparent;
    color: #fbfbfe;
    spacing: 10px;
}

QCheckBox::indicator {
    width: 18px;
    height: 18px;
    border-radius: 5px;
    border: 1px solid rgba(255, 255, 255, 0.25);
    background: #2b2b2b;
}

QCheckBox::indicator:hover {
    border: 1px solid rgba(255, 255, 255, 0.45);
}

QCheckBox::indicator:checked {
    background: #fafafa;
    border: 1px solid #fafafa;
}

/* Панель управления: боковая панель ZCode — светлая поверхность рядом с темным окном.
   Фон панели рисует она сама, со скругленными углами окна (см. sidebar.go). */

/* Разделитель панелей: линия в 1 px, при наведении подсвечивается (UC-0004) */

QSplitter {
    background: transparent;
}

QSplitter::handle {
    background: #323232;
}

QSplitter::handle:hover {
    background: #a3a3a3;
}

QWidget#separator {
    background: rgba(255, 255, 255, 0.08);
    min-height: 1px;
    max-height: 1px;
}

/* Заголовок раздела: серая подпись и кнопка «+», которая видна при наведении (UC-0005) */

QWidget#sectionHeader {
    border-radius: 6px;
    min-height: 28px;
    max-height: 28px;
}

QWidget#sectionHeader:hover {
    background: rgba(255, 255, 255, 0.05);
}

QLabel#sectionLabel {
    color: #a3a3a3;
}

QLabel#sectionError {
    color: #f87171;
    font-size: 13px;
}

QToolButton#sectionAdd {
    background: transparent;
    border: none;
    border-radius: 6px;
    padding: 0px;
    min-width: 22px;
    max-width: 22px;
    min-height: 22px;
    max-height: 22px;
}

QToolButton#sectionAdd:hover {
    background: rgba(255, 255, 255, 0.1);
}

/* Корзина в строке репозитория: видна при наведении на строку (UC-0011) */

QToolButton#navItemDelete {
    background: transparent;
    border: none;
    border-radius: 6px;
    padding: 0px;
    min-width: 22px;
    max-width: 22px;
    min-height: 22px;
    max-height: 22px;
}

QToolButton#navItemDelete:hover {
    background: rgba(255, 255, 255, 0.1);
}

QWidget#row {
    background: rgba(255, 255, 255, 0.03);
    border-radius: 10px;
}

QWidget#list {
    background: transparent;
}

QStackedWidget {
    background: transparent;
}

QTextBrowser {
    background: transparent;
    border: none;
}

/* Рабочая область и диалог с агентом: приветствие и столбец сообщений.
   Фон рабочей области рисует она сама, со скругленным углом окна (см. mainwindow.go).
   Раздел настроек в рабочей области прокручивается, когда окно невысокое. */

/* Вкладки раздела настроек — «API» и «GitLab» (UC-0008). Выбранная вкладка подчёркнута. */

QTabWidget::pane {
    border: none;
    background: transparent;
}

QTabBar::tab {
    background: transparent;
    color: #a3a3a3;
    padding: 8px 4px;
    margin: 0 16px 0 0;
    border-bottom: 2px solid transparent;
}

QTabBar::tab:first {
    margin-left: 20px;
}

QTabBar::tab:hover {
    color: #fbfbfe;
}

QTabBar::tab:selected {
    color: #fbfbfe;
    border-bottom: 2px solid #fbfbfe;
}

/* Панель терминала внизу окна (UC-0009): строка с подписью «Terminal», названием
   оболочки, вкладками и кнопками «+» и «×», под ней терминал. Фон панели рисует она сама
   (см. terminalpanel.go), фон терминала задает его цветовая схема. */

QWidget#terminalHeader {
    min-height: 36px;
    max-height: 36px;
}

QLabel#terminalTitle {
    color: #a3a3a3;
    font-size: 13px;
}

QLabel#terminalShell {
    background: rgba(255, 255, 255, 0.06);
    border-radius: 5px;
    padding: 2px 8px;
    color: #d4d4d4;
    font-size: 12px;
}

QLabel#terminalError {
    color: #f87171;
    font-size: 13px;
}

QTabBar#terminalTabs::tab {
    background: transparent;
    color: #a3a3a3;
    border: none;
    border-radius: 6px;
    padding: 4px 4px 4px 8px;
    margin: 0 2px 0 0;
}

QTabBar#terminalTabs::tab:hover {
    background: rgba(255, 255, 255, 0.05);
}

QTabBar#terminalTabs::tab:selected {
    background: rgba(255, 255, 255, 0.08);
    color: #fbfbfe;
}

QToolButton#terminalTabClose {
    background: transparent;
    border: none;
    border-radius: 4px;
    padding: 0px;
    color: #a3a3a3;
}

QToolButton#terminalTabClose:hover {
    background: rgba(255, 255, 255, 0.1);
    color: #fbfbfe;
}

QToolButton#terminalButton {
    background: transparent;
    border: none;
    border-radius: 6px;
    padding: 0px;
    min-width: 26px;
    max-width: 26px;
    min-height: 26px;
    max-height: 26px;
}

QToolButton#terminalButton:hover {
    background: rgba(255, 255, 255, 0.1);
}

/* Верхняя строка основного окна во всю его ширину: название диалога, имя пользователя
   и кнопки окна, под ними линия (QWidget#separator). Фон строки рисует она сама (см. mainwindow.go). */

QWidget#windowBarRow {
    min-height: 40px;
    max-height: 40px;
}

QLabel#barTitle {
    color: #fbfbfe;
    font-size: 15px;
    font-weight: 600;
}

QLabel#userName {
    color: #a3a3a3;
    font-size: 13px;
}

QWidget#welcome {
    background: transparent;
}

QLabel#welcomeTitle {
    color: #fbfbfe;
    font-size: 24px;
    font-weight: 600;
}

QLabel#welcomeHint {
    color: #a3a3a3;
    font-size: 15px;
}

QScrollArea {
    background: transparent;
    border: none;
}

QScrollArea > QWidget > QWidget {
    background: transparent;
}

QWidget#chatColumn {
    background: transparent;
}

QWidget#userBubble {
    background: rgba(255, 255, 255, 0.08);
    border: none;
    border-radius: 16px;
}

QWidget#userBubble QLabel {
    color: #fbfbfe;
    font-size: 14px;
}

QLabel#meta {
    color: #a3a3a3;
    font-size: 12px;
    padding-right: 6px;
}

QTextBrowser#agentText {
    background: transparent;
    border: none;
    font-size: 15px;
    selection-background-color: #38bdf8;
    selection-color: #0a0a0a;
}

QLabel#pill {
    background: rgba(255, 255, 255, 0.06);
    border: 1px solid rgba(255, 255, 255, 0.08);
    border-radius: 11px;
    padding: 3px 10px;
    color: #d4d4d4;
    font-size: 12px;
}

QProgressBar#busy {
    background: rgba(255, 255, 255, 0.1);
    border: none;
    border-radius: 2px;
    max-height: 4px;
    min-height: 4px;
}

QProgressBar#busy::chunk {
    background: #38bdf8;
    border-radius: 2px;
}

QLabel#busyLabel {
    color: #a3a3a3;
    font-size: 13px;
}

QWidget#errorRow {
    background: rgba(248, 113, 113, 0.08);
    border: 1px solid rgba(248, 113, 113, 0.25);
    border-radius: 12px;
}

QLabel#errorText {
    color: #f87171;
    font-size: 13px;
}

QWidget#noticeRow {
    background: rgba(255, 255, 255, 0.05);
    border: 1px solid rgba(255, 255, 255, 0.1);
    border-radius: 12px;
}

QLabel#noticeText {
    color: #d4d4d4;
    font-size: 13px;
}

QWidget#errorRow QToolButton,
QWidget#noticeRow QToolButton {
    color: #fbfbfe;
    font-size: 13px;
    padding: 5px 10px;
    border: 1px solid rgba(255, 255, 255, 0.14);
    border-radius: 8px;
}

QWidget#errorRow QToolButton:hover,
QWidget#noticeRow QToolButton:hover {
    background: rgba(255, 255, 255, 0.1);
    border: 1px solid rgba(255, 255, 255, 0.22);
    color: #fbfbfe;
}

/* Поле ввода: карточка с многострочным текстом, выбором модели и круглой кнопкой */

QWidget#composer {
    background: #262626;
    border: 1px solid rgba(255, 255, 255, 0.1);
    border-radius: 16px;
}

QWidget#composer:hover {
    border: 1px solid rgba(255, 255, 255, 0.14);
}

QPlainTextEdit#prompt {
    background: transparent;
    border: none;
    color: #fbfbfe;
    padding: 0px;
    selection-background-color: #38bdf8;
    selection-color: #0a0a0a;
}

QLabel#promptHint {
    color: #a3a3a3;
    font-size: 12px;
}

QComboBox#modelPicker {
    background: transparent;
    border: none;
    color: #d4d4d4;
    padding: 5px 6px;
    min-height: 20px;
    font-size: 13px;
}

QComboBox#modelPicker:hover {
    background: rgba(255, 255, 255, 0.06);
}

QComboBox#modelPicker:disabled {
    color: #737373;
}

QPushButton#sendButton {
    background: #fafafa;
    color: #0a0a0a;
    border: none;
    border-radius: 16px;
    padding: 0px;
    min-height: 0px;
    font-size: 16px;
    font-weight: 700;
}

QPushButton#sendButton:hover {
    background: #e5e5e5;
}

QPushButton#sendButton:pressed {
    background: #d4d4d4;
}

QPushButton#sendButton:disabled {
    background: #404040;
    color: #1c1c1c;
}

QScrollBar:vertical {
    background: transparent;
    width: 10px;
    margin: 2px;
}

QScrollBar::handle:vertical {
    background: rgba(255, 255, 255, 0.15);
    border-radius: 3px;
    min-height: 32px;
}

QScrollBar::handle:vertical:hover {
    background: rgba(255, 255, 255, 0.25);
}

QScrollBar::add-line:vertical,
QScrollBar::sub-line:vertical {
    height: 0px;
}

QScrollBar::add-page:vertical,
QScrollBar::sub-page:vertical {
    background: transparent;
}

QToolTip {
    background: #2b2b2b;
    color: #fbfbfe;
    border: 1px solid rgba(255, 255, 255, 0.15);
    padding: 6px 8px;
}
`

// ApplyTheme задает приложению шрифт, палитру и таблицу стилей.
// Вызывается один раз после создания QApplication и до создания окон.
func ApplyTheme(app *qt6.QApplication) {
	font := qt6.NewQFont3([]string{"Noto Sans", "DejaVu Sans", "Sans Serif"})
	font.SetPixelSize(14)
	qt6.QApplication_SetFont(font)

	qt6.QApplication_SetPalette(darkPalette())
	app.SetStyleSheet(styleSheet)
}

// darkPalette задает цвета системных элементов, которые таблица стилей не охватывает, —
// например стрелку выпадающего списка.
func darkPalette() *qt6.QPalette {
	colors := map[qt6.QPalette__ColorRole]string{
		qt6.QPalette__Window:          "#161616",
		qt6.QPalette__WindowText:      "#fbfbfe",
		qt6.QPalette__Base:            "#2b2b2b",
		qt6.QPalette__AlternateBase:   "#1e1e1e",
		qt6.QPalette__Text:            "#fbfbfe",
		qt6.QPalette__Button:          "#2b2b2b",
		qt6.QPalette__ButtonText:      "#fbfbfe",
		qt6.QPalette__Light:           "#3a3a3a",
		qt6.QPalette__Midlight:        "#333333",
		qt6.QPalette__Dark:            "#202020",
		qt6.QPalette__Mid:             "#404040",
		qt6.QPalette__Shadow:          "#0a0a0a",
		qt6.QPalette__Highlight:       "#38bdf8",
		qt6.QPalette__HighlightedText: "#0a0a0a",
		qt6.QPalette__Link:            "#38bdf8",
		qt6.QPalette__LinkVisited:     "#38bdf8",
		qt6.QPalette__ToolTipBase:     "#2b2b2b",
		qt6.QPalette__ToolTipText:     "#fbfbfe",
		qt6.QPalette__PlaceholderText: "#a3a3a3",
	}

	palette := qt6.NewQPalette()
	for role, hex := range colors {
		palette.SetColor2(role, qt6.NewQColor6(hex))
	}
	return palette
}

// setObjectName задает виджету имя, по которому его находят селекторы таблицы стилей.
func setObjectName(w *qt6.QWidget, name string) {
	w.SetObjectName(*qt6.NewQAnyStringView3(name))
}
