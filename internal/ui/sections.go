package ui

// Разделы рабочей области (UC-0007): строка меню «Диалог с агентом», строка
// «Изменить настройки» или репозиторий из списка. Выбранный раздел показывает рабочая
// область, а его название стоит в заголовке окна.

// sectionKind — какие бывают разделы рабочей области.
type sectionKind int

const (
	sectionChat       sectionKind = iota // «Диалог с агентом»
	sectionSettings                      // «Изменить настройки»
	sectionRepository                    // репозиторий из списка
)

// section — раздел, выбранный на панели управления.
type section struct {
	kind       sectionKind
	repository string // имя репозитория; заполнено только у раздела репозитория
}

// Названия строк меню — они же названия разделов в заголовке окна.
const (
	chatTitle     = "Диалог с агентом"
	settingsTitle = "Изменить настройки"
)

// title возвращает название раздела для заголовка окна: имя строки меню или репозитория.
func (s section) title() string {
	switch s.kind {
	case sectionRepository:
		return s.repository
	case sectionSettings:
		return settingsTitle
	default:
		return chatTitle
	}
}
