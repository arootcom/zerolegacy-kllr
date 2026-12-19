package ui

import (
	"context"
	"errors"

	"github.com/mappu/miqt/qt6"
	"github.com/mappu/miqt/qt6/mainthread"

	"github.com/arootcom/zerolegacy-kllr/internal/domain"
)

// Окно нового репозитория (UC-0010): путь в GitLab, строка результата и кнопки
// «Проверить», «Отмена» и «Добавить».
const (
	// repositoryDialogWidth — ширина окна, как у остальных окон приложения.
	repositoryDialogWidth = 380

	// repositoryPathPlaceholder — подсказка с примером пути в поле.
	repositoryPathPlaceholder = "например: rnd/kllr"

	checkRepositoryLabel   = "Проверить"
	checkingRepositoryText = "Проверяю…"
	cloningText            = "Клонирование…"
	stoppingCloneText      = "Останавливаю…"
	openSettingsLabel      = "Открыть настройки"

	// mutedColor — цвет строки состояния, которая не является ни ошибкой, ни успехом.
	mutedColor = "#a3a3a3"
)

// repositoryDialogResult — итог работы окна «Новый репозиторий».
type repositoryDialogResult struct {
	added        string // имя добавленного репозитория; пусто, если окно закрыли без добавления
	openSettings bool   // пользователь перешел в настройки задать адрес и токен GitLab
}

// repositoryDialog — окно нового репозитория. Проверка и клонирование идут в сеть,
// поэтому выполняются в фоновых горутинах, а виджеты обновляются только через возврат
// в главный поток (mainthread.Wait), иначе приложение упадет.
type repositoryDialog struct {
	ctx    context.Context
	cancel context.CancelFunc // останавливает идущие проверку или клонирование

	check func(ctx context.Context, rawPath string) (domain.GitLabProject, error)
	add   func(ctx context.Context, rawPath string) (domain.Repository, error)

	result repositoryDialogResult

	dialog      *qt6.QDialog
	pathEdit    *qt6.QLineEdit
	statusLbl   *qt6.QLabel
	settingsBtn *qt6.QPushButton
	checkBtn    *qt6.QPushButton
	cancelBtn   *qt6.QPushButton
	addBtn      *qt6.QPushButton

	busy      bool // идет проверка или клонирование
	closing   bool // окно закрыто: результаты горутин больше не показываются
	cancelled bool // «Отмена» нажата во время команды: закрыть окно, когда она остановится
}

// runRepositoryDialog открывает окно нового репозитория. Когда окно закрыли, идущие
// проверка и клонирование останавливаются.
func runRepositoryDialog(
	parent *qt6.QWidget,
	ctx context.Context,
	check func(ctx context.Context, rawPath string) (domain.GitLabProject, error),
	add func(ctx context.Context, rawPath string) (domain.Repository, error),
) repositoryDialogResult {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	d := &repositoryDialog{ctx: ctx, cancel: cancel, check: check, add: add}
	d.build(parent)
	d.dialog.Exec()
	d.closing = true
	return d.result
}

// build собирает окно: поле пути, строку результата и кнопки.
func (d *repositoryDialog) build(parent *qt6.QWidget) {
	d.dialog = qt6.NewQDialog(parent)
	d.dialog.SetWindowTitle("Новый репозиторий")
	d.dialog.SetFixedWidth(repositoryDialogWidth)

	// Рамку окно рисует само: название в строке сверху, скругленные углы (UC-0006).
	form := newDialogLayout()
	frameDialog(d.dialog, "Новый репозиторий", form)

	d.pathEdit = qt6.NewQLineEdit3("")
	d.pathEdit.SetPlaceholderText(repositoryPathPlaceholder)
	addField(form, "Путь в GitLab", d.pathEdit.QWidget)
	// Enter обрабатывается здесь и не передается дальше: иначе сработает еще и кнопка
	// по умолчанию. Enter проверяет репозиторий, а не клонирует: клонирование долгое
	// и не должно начинаться случайно.
	d.pathEdit.OnKeyPressEvent(func(super func(e *qt6.QKeyEvent), e *qt6.QKeyEvent) {
		if isSendKey(e) && !d.busy {
			d.onCheckClicked()
			return
		}
		super(e)
	})

	d.settingsBtn = qt6.NewQPushButton3(openSettingsLabel)
	setObjectName(d.settingsBtn.QWidget, "ghost")
	d.settingsBtn.OnClicked(d.onSettingsClicked)

	// Строка состояния: сообщение занимает всю ширину, а «Открыть настройки» появляется
	// справа, когда причина ошибки лечится в настройках. Кнопки действий стоят ниже.
	d.statusLbl = newErrorLabel(d.dialog.QWidget)
	d.statusLbl.SetWordWrap(true)
	// Под сообщение отведены две строки: большинство сообщений укладывается в них,
	// и окно не меняет высоту, когда появляется ошибка.
	d.statusLbl.SetMinimumHeight(2 * d.statusLbl.FontMetrics().Height())
	statusRow := qt6.NewQHBoxLayout2()
	statusRow.QLayout.SetContentsMargins(0, 0, 0, 0)
	statusRow.QBoxLayout.SetSpacing(8)
	statusRow.QBoxLayout.AddWidget2(d.statusLbl.QWidget, 1)
	statusRow.QBoxLayout.AddWidget(d.settingsBtn.QWidget)
	form.QBoxLayout.AddLayout(statusRow.QLayout)
	d.settingsBtn.Hide()

	d.checkBtn = qt6.NewQPushButton3(checkRepositoryLabel)
	d.checkBtn.OnClicked(d.onCheckClicked)

	d.cancelBtn = qt6.NewQPushButton3("Отмена")
	d.cancelBtn.OnClicked(d.onCancelClicked)

	d.addBtn = qt6.NewQPushButton3("Добавить")
	setObjectName(d.addBtn.QWidget, "primary")
	d.addBtn.SetDefault(true)
	d.addBtn.OnClicked(d.onAddClicked)
	addButtonRow(form, nil, d.checkBtn.QWidget, d.cancelBtn.QWidget, d.addBtn.QWidget)

	d.dialog.AdjustSize()
	d.pathEdit.SetFocus()
}

// onCheckClicked спрашивает GitLab о репозитории по пути из поля.
func (d *repositoryDialog) onCheckClicked() {
	if d.busy {
		return
	}
	d.start(checkingRepositoryText)
	rawPath := d.pathEdit.Text()

	go func() {
		project, err := d.check(d.ctx, rawPath)
		mainthread.Wait(func() {
			d.done(err, func() { d.showSuccess(repositoryFoundText(project)) })
		})
	}()
}

// onAddClicked проверяет репозиторий и клонирует его в папку.
func (d *repositoryDialog) onAddClicked() {
	if d.busy {
		return
	}
	d.start(cloningText)
	rawPath := d.pathEdit.Text()

	go func() {
		repository, err := d.add(d.ctx, rawPath)
		mainthread.Wait(func() {
			d.done(err, func() {
				d.result.added = repository.Name
				d.dialog.Accept()
			})
		})
	}()
}

// onCancelClicked закрывает окно. Если команда еще идет, она останавливается, а окно
// закрывается, когда она вернется.
func (d *repositoryDialog) onCancelClicked() {
	if !d.busy {
		d.dialog.Reject()
		return
	}
	d.cancelled = true
	d.cancel()
	d.cancelBtn.SetEnabled(false)
	d.show(stoppingCloneText, mutedColor)
}

// onSettingsClicked закрывает окно и просит открыть настройки GitLab.
func (d *repositoryDialog) onSettingsClicked() {
	d.result.openSettings = true
	d.dialog.Accept()
}

// start переводит окно в состояние фоновой команды: поле и кнопки проверки и добавления
// недоступны, чтобы результат относился к тому пути, который виден в поле.
func (d *repositoryDialog) start(text string) {
	d.busy = true
	d.pathEdit.SetEnabled(false)
	d.checkBtn.SetEnabled(false)
	d.addBtn.SetEnabled(false)
	d.settingsBtn.Hide()
	d.show(text, mutedColor)
}

// done вызывается в главном потоке, когда команда вернулась: возвращает кнопки и поле
// в рабочее состояние и показывает результат, если окно еще открыто.
func (d *repositoryDialog) done(err error, success func()) {
	if d.closing {
		return
	}
	d.busy = false
	d.pathEdit.SetEnabled(true)
	d.checkBtn.SetEnabled(true)
	d.addBtn.SetEnabled(true)
	d.cancelBtn.SetEnabled(true)
	// Пока шла команда, поле было недоступно и фокус ушел с него на кнопку. Без возврата
	// Enter после исправления пути ушел бы в эту кнопку.
	d.pathEdit.SetFocus()
	if d.cancelled {
		d.dialog.Reject()
		return
	}
	if err != nil {
		d.showError(err)
		return
	}
	success()
}

func (d *repositoryDialog) show(text, color string) {
	d.statusLbl.SetText(coloredText(text, color))
	// Сообщение длиннее двух строк отведенной высоты: окно подгоняется под содержимое.
	d.dialog.AdjustSize()
}

// showError показывает причину ошибки; кнопка «Открыть настройки» появляется, когда
// причина лечится в настройках.
func (d *repositoryDialog) showError(err error) {
	text, needSettings := repositoryErrorText(err)
	d.settingsBtn.SetVisible(needSettings)
	d.show(text, errorColor)
}

func (d *repositoryDialog) showSuccess(text string) {
	d.settingsBtn.Hide()
	d.show(text, successColor)
}

// repositoryFoundText описывает найденный репозиторий: имя и ветку по умолчанию.
func repositoryFoundText(project domain.GitLabProject) string {
	text := "Найден: " + project.Name()
	if project.DefaultBranch != "" {
		text += " · ветка " + project.DefaultBranch
	}
	return text
}

// repositoryErrorText переводит ошибку проверки и добавления репозитория в сообщение
// для пользователя. needSettings сообщает, что причина исправляется в настройках.
func repositoryErrorText(err error) (text string, needSettings bool) {
	switch {
	case errors.Is(err, domain.ErrEmptyRepoPath):
		return "Введите путь к репозиторию", false
	case errors.Is(err, domain.ErrInvalidRepoPath):
		return "Путь выглядит неправильно. Например: rnd/kllr", false
	case errors.Is(err, domain.ErrInvalidGitLabURL), errors.Is(err, domain.ErrEmptyToken):
		return "Сначала задайте адрес и токен GitLab в настройках", true
	case errors.Is(err, context.Canceled):
		return "Остановлено", false
	case errors.Is(err, domain.ErrRepositoryNotFound):
		return "Репозиторий не найден или нет доступа. Проверьте путь и права токена (read_repository)", false
	case errors.Is(err, domain.ErrRepositoryExists):
		return "Репозиторий уже добавлен", false
	case errors.Is(err, domain.ErrRepositoryDirectoryTaken), errors.Is(err, domain.ErrRepositoryClone):
		return withDetail("Не удалось клонировать репозиторий", err), false
	default:
		return gitLabConnectionErrorText(err), false
	}
}
