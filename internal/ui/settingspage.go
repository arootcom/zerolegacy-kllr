package ui

import (
	"context"
	"errors"
	"fmt"

	"github.com/mappu/miqt/qt6"
	"github.com/mappu/miqt/qt6/mainthread"

	"github.com/arootcom/zerolegacy-kllr/internal/domain"
)

// apiFormatNames — названия форматов API в выпадающем списке.
var apiFormatNames = map[domain.APIFormat]string{
	domain.APIFormatAnthropicMessages: "Anthropic messages (v1/messages)",
}

const (
	testButtonLabel = "Проверить соединение"
	testingLabel    = "Проверяю…"
	cancelLabel     = "Отмена"
	saveLabel       = "Сохранить"
	savedMessage    = "Настройки сохранены"
	errorColor      = "#f87171"
	successColor    = "#4ade80"

	revealLabel = "показать"
	hideLabel   = "скрыть"

	// settingsWidth — предельная ширина столбца настроек: как поля в окнах, он держится
	// полосой по центру и не растягивается на всю рабочую область.
	settingsWidth = 600
)

// Названия вкладок раздела настроек.
const (
	apiTabTitle    = "API"
	gitLabTabTitle = "GitLab"
)

// SettingsPage — раздел «Изменить настройки» рабочей области (UC-0003, UC-0007, UC-0008):
// вкладка «API» с адресом, форматом, ключом и списком моделей и вкладка «GitLab» с адресом
// сервера и токеном. Страница живет, пока открыто окно, поэтому введённые значения
// и результаты проверок сохраняются при переходах к другим разделам.
type SettingsPage struct {
	saved  domain.APISettings // сохранённые настройки: «Отмена» возвращает поля к ним
	models []domain.Model     // список моделей с правками, которые еще не сохранены
	save   func(domain.APISettings) (domain.APISettings, error)
	check  func(context.Context, domain.APISettings) (domain.ConnectionReport, error)

	widget    *qt6.QWidget
	probe     *checkView
	baseURL   *qt6.QLineEdit
	format    *qt6.QComboBox
	key       *secretField
	modelRows *qt6.QVBoxLayout
	rows      []*qt6.QWidget
	gitlab    *gitLabTab

	checkCtx    context.Context
	checkCancel context.CancelFunc
	closed      bool // окно закрыто: результаты проверок больше не показываются
}

// NewSettingsPage создает раздел с текущими настройками. save вызывается по кнопке
// «Сохранить» вкладки «API»; вернувшая ошибка показывается в разделе и не дает считать
// значения сохранёнными. check проверяет соединение по значениям, введенным в поля.
// gitlab и gitlabActions обслуживают вкладку «GitLab» так же.
func NewSettingsPage(
	ctx context.Context,
	parent *qt6.QWidget,
	settings domain.APISettings,
	save func(domain.APISettings) (domain.APISettings, error),
	check func(context.Context, domain.APISettings) (domain.ConnectionReport, error),
	gitlab domain.GitLabSettings,
	gitlabActions GitLabActions,
) *SettingsPage {
	p := &SettingsPage{
		saved: settings.Normalized(),
		save:  save,
		check: check,
	}
	p.models = append([]domain.Model(nil), p.saved.Models...)
	p.checkCtx, p.checkCancel = context.WithCancel(ctx)

	p.widget = qt6.NewQWidget(parent)
	setObjectName(p.widget, "settingsPage")
	page := qt6.NewQVBoxLayout2()
	page.QLayout.SetContentsMargins(0, 0, 0, 0)
	p.widget.SetLayout(page.QLayout)

	tabs := qt6.NewQTabWidget(p.widget)
	page.QBoxLayout.AddWidget(tabs.QWidget)

	apiWidget, apiForm := newFormColumn(tabs.QWidget)
	p.buildForm(apiForm)
	tabs.AddTab(apiWidget, apiTabTitle)

	p.gitlab = newGitLabTab(tabs.QWidget, p.checkCtx, gitlab, gitlabActions, func() bool { return p.closed })
	tabs.AddTab(p.gitlab.widget, gitLabTabTitle)

	return p
}

// Widget возвращает виджет раздела — его добавляют в рабочую область.
func (p *SettingsPage) Widget() *qt6.QWidget {
	return p.widget
}

// buildForm собирает поля вкладки «API», строку кнопок под ними и строку результата.
func (p *SettingsPage) buildForm(form *qt6.QVBoxLayout) {
	p.baseURL = qt6.NewQLineEdit4(p.saved.BaseURL, p.widget)
	addField(form, "Базовый URL", p.baseURL.QWidget)

	p.format = qt6.NewQComboBox2()
	for _, format := range domain.APIFormats() {
		p.format.AddItem(apiFormatNames[format])
	}
	p.showFormat(p.saved.Format)
	addField(form, "Формат API", p.format.QWidget)

	p.key = newSecretField(p.saved.APIKey)
	addField(form, "API-ключ", p.key.widget)

	addButton := qt6.NewQPushButton3("+ Добавить модель")
	setObjectName(addButton.QWidget, "ghost")
	addButton.OnClicked(p.onAddModelClicked)
	addField(form, "Список моделей", p.buildModelList(), addButton.QWidget)

	p.probe = newCheckView(p.widget, p.onTestConnectionClicked)
	cancel := qt6.NewQPushButton3(cancelLabel)
	cancel.OnClicked(p.onCancelClicked)
	submit := qt6.NewQPushButton3(saveLabel)
	setObjectName(submit.QWidget, "primary")
	submit.OnClicked(p.onSaveClicked)
	addButtonRow(form, []*qt6.QWidget{p.probe.button.QWidget}, cancel.QWidget, submit.QWidget)
	form.QBoxLayout.AddWidget(p.probe.result.QWidget)
	form.QBoxLayout.AddStretch()
}

// showFormat выбирает формат API в выпадающем списке.
func (p *SettingsPage) showFormat(format domain.APIFormat) {
	for i, candidate := range domain.APIFormats() {
		if candidate == format {
			p.format.SetCurrentIndex(i)
			return
		}
	}
}

// buildModelList собирает список моделей. Строка растяжения в конце держит строки сверху.
func (p *SettingsPage) buildModelList() *qt6.QWidget {
	p.modelRows = qt6.NewQVBoxLayout2()
	p.modelRows.QLayout.SetContentsMargins(0, 0, 0, 0)
	p.modelRows.QBoxLayout.SetSpacing(8)
	p.modelRows.QBoxLayout.AddStretch()

	list := qt6.NewQWidget2()
	setObjectName(list, "list")
	list.SetLayout(p.modelRows.QLayout)

	p.rebuildModelRows()
	return list
}

func (p *SettingsPage) onAddModelClicked() {
	model, outcome := runModelDialog(p.widget.Window(), domain.Model{Enabled: true}, true)
	if outcome != modelSaved {
		return
	}
	p.models = append(p.models, model)
	p.rebuildModelRows()
}

func (p *SettingsPage) onEditModelClicked(index int) {
	model, outcome := runModelDialog(p.widget.Window(), p.models[index], false)
	switch outcome {
	case modelSaved:
		p.models[index] = model
	case modelRemoved:
		p.models = append(p.models[:index], p.models[index+1:]...)
	default:
		return
	}
	p.rebuildModelRows()
}

// rebuildModelRows перерисовывает строки моделей по текущему списку.
func (p *SettingsPage) rebuildModelRows() {
	for _, row := range p.rows {
		p.modelRows.QLayout.RemoveWidget(row)
		row.DeleteLater()
	}
	p.rows = nil

	for i := range p.models {
		row := p.buildModelRow(i)
		p.modelRows.QBoxLayout.InsertWidget(len(p.rows), row)
		p.rows = append(p.rows, row)
	}
}

// buildModelRow собирает строку модели: название, метки, кнопка изменения и переключатель.
func (p *SettingsPage) buildModelRow(index int) *qt6.QWidget {
	model := p.models[index]

	row := qt6.NewQWidget2()
	setObjectName(row, "row")
	layout := qt6.NewQHBoxLayout2()
	layout.QLayout.SetContentsMargins(14, 8, 10, 8)
	layout.QBoxLayout.SetSpacing(8)
	row.SetLayout(layout.QLayout)

	name := qt6.NewQLabel5(model.ID, row)
	setObjectName(name.QWidget, "modelName")
	layout.QBoxLayout.AddWidget(name.QWidget)

	for _, tag := range []string{model.Context, visionTag(model)} {
		if tag != "" {
			layout.QBoxLayout.AddWidget(newChip(tag, row).QWidget)
		}
	}

	layout.QBoxLayout.AddStretch()

	edit := qt6.NewQToolButton(row)
	edit.SetText("изменить")
	edit.OnClicked(func() { p.onEditModelClicked(index) })
	layout.QBoxLayout.AddWidget(edit.QWidget)

	toggle := qt6.NewQPushButton5("●", row)
	setObjectName(toggle.QWidget, "switch")
	toggle.SetCheckable(true)
	toggle.SetChecked(model.Enabled)
	toggle.SetFixedSize2(36, 20)
	toggle.OnToggled(func(on bool) { p.models[index].Enabled = on })
	layout.QBoxLayout.AddWidget(toggle.QWidget)

	return row
}

func visionTag(model domain.Model) string {
	if model.Vision {
		return "Vision"
	}
	return ""
}

// onSaveClicked сохраняет введённые значения и сообщает об этом под кнопками.
// С этого момента «Отмена» возвращает уже к ним.
func (p *SettingsPage) onSaveClicked() {
	saved, err := p.save(p.collect())
	if err != nil {
		p.probe.show(settingsErrorText(err), errorColor)
		return
	}
	p.saved = saved
	p.probe.show(savedMessage, successColor)
}

// onCancelClicked возвращает поля к сохранённым настройкам.
func (p *SettingsPage) onCancelClicked() {
	p.baseURL.SetText(p.saved.BaseURL)
	p.key.set(p.saved.APIKey)
	p.showFormat(p.saved.Format)
	p.models = append([]domain.Model(nil), p.saved.Models...)
	p.rebuildModelRows()
	p.probe.clear()
}

// onTestConnectionClicked проверяет связь с агентом по значениям, введенным в поля.
// Запрос идет в фоновой горутине, поэтому виджеты обновляются только через
// возврат в главный поток (mainthread.Wait), иначе приложение упадет.
func (p *SettingsPage) onTestConnectionClicked() {
	settings := p.collect()
	p.probe.busy()

	go func() {
		report, err := p.check(p.checkCtx, settings)
		mainthread.Wait(func() {
			if p.closed {
				return
			}
			p.probe.idle()
			if err != nil {
				p.probe.show(connectionErrorText(err), errorColor)
				return
			}
			p.probe.show(connectionSuccessText(report), successColor)
		})
	}()
}

// Stop вызывается при закрытии окна: проверки соединения, если они идут, отменяются,
// а их результаты больше не показываются.
func (p *SettingsPage) Stop() {
	p.closed = true
	p.checkCancel()
}

// collect собирает настройки из полей раздела.
func (p *SettingsPage) collect() domain.APISettings {
	format := domain.APIFormat("")
	if index := p.format.CurrentIndex(); index >= 0 && index < len(domain.APIFormats()) {
		format = domain.APIFormats()[index]
	}
	return domain.APISettings{
		BaseURL: p.baseURL.Text(),
		Format:  format,
		APIKey:  p.key.input.Text(),
		Models:  append([]domain.Model(nil), p.models...),
	}
}

// GitLabActions — сценарии настроек GitLab, которые окно передает разделу настроек.
type GitLabActions struct {
	Save  func(context.Context, domain.GitLabSettings) (domain.GitLabSettings, error)
	Check func(context.Context, domain.GitLabSettings) (domain.GitLabConnectionReport, error)
}

// gitLabTab — вкладка «GitLab»: адрес сервера, Personal Access Token и кнопки проверки
// соединения, отмены и сохранения (UC-0008). Вкладка живет, пока открыто окно, поэтому
// введённые значения и результат проверки сохраняются при переходах.
type gitLabTab struct {
	saved   domain.GitLabSettings // сохранённые настройки: «Отмена» возвращает поля к ним
	actions GitLabActions

	widget  *qt6.QWidget
	baseURL *qt6.QLineEdit
	token   *secretField
	probe   *checkView

	ctx      context.Context // живет, пока открыто окно; запросы вкладки идут с ним
	isClosed func() bool
}

// newGitLabTab собирает вкладку с текущими настройками. save вызывается по кнопке
// «Сохранить»; вернувшая ошибка показывается на вкладке и не дает считать значения
// сохранёнными. check проверяет соединение по значениям, введенным в поля.
func newGitLabTab(
	parent *qt6.QWidget,
	ctx context.Context,
	settings domain.GitLabSettings,
	actions GitLabActions,
	isClosed func() bool,
) *gitLabTab {
	t := &gitLabTab{
		saved:    settings.Normalized(),
		actions:  actions,
		ctx:      ctx,
		isClosed: isClosed,
	}

	widget, form := newFormColumn(parent)
	t.widget = widget

	t.baseURL = qt6.NewQLineEdit4(t.saved.BaseURL, widget)
	addField(form, "Адрес GitLab", t.baseURL.QWidget)

	t.token = newSecretField(t.saved.Token)
	addField(form, "Personal Access Token", t.token.widget)

	t.probe = newCheckView(widget, t.onTestConnectionClicked)
	cancel := qt6.NewQPushButton3(cancelLabel)
	cancel.OnClicked(t.onCancelClicked)
	submit := qt6.NewQPushButton3(saveLabel)
	setObjectName(submit.QWidget, "primary")
	submit.OnClicked(t.onSaveClicked)
	addButtonRow(form, []*qt6.QWidget{t.probe.button.QWidget}, cancel.QWidget, submit.QWidget)
	form.QBoxLayout.AddWidget(t.probe.result.QWidget)
	form.QBoxLayout.AddStretch()

	return t
}

// onSaveClicked сохраняет введённые значения и сообщает об этом под кнопками.
// С этого момента «Отмена» возвращает уже к ним.
func (t *gitLabTab) onSaveClicked() {
	saved, err := t.actions.Save(t.ctx, t.collect())
	if err != nil {
		t.probe.show(gitLabSettingsErrorText(err), errorColor)
		return
	}
	t.saved = saved
	t.probe.show(savedMessage, successColor)
}

// onCancelClicked возвращает поля к сохранённым настройкам.
func (t *gitLabTab) onCancelClicked() {
	t.baseURL.SetText(t.saved.BaseURL)
	t.token.set(t.saved.Token)
	t.probe.clear()
}

// onTestConnectionClicked проверяет токен по значениям, введенным в поля. Запрос идет
// в фоновой горутине, поэтому виджеты обновляются только через возврат в главный поток
// (mainthread.Wait), иначе приложение упадет.
func (t *gitLabTab) onTestConnectionClicked() {
	settings := t.collect()
	t.probe.busy()

	go func() {
		report, err := t.actions.Check(t.ctx, settings)
		mainthread.Wait(func() {
			if t.isClosed() {
				return
			}
			t.probe.idle()
			if err != nil {
				t.probe.show(gitLabConnectionErrorText(err), errorColor)
				return
			}
			t.probe.show(gitLabSuccessText(report), successColor)
		})
	}()
}

// collect собирает настройки из полей вкладки.
func (t *gitLabTab) collect() domain.GitLabSettings {
	return domain.GitLabSettings{BaseURL: t.baseURL.Text(), Token: t.token.input.Text()}
}

// newFormColumn собирает прокручиваемый столбец для полей вкладки настроек: форма держится
// полосой по центру и прокручивается, когда окно невысокое. Строка растяжения в конце
// формы прижимает ее к верху — кнопки стоят сразу под полями, а не у низа рабочей области.
func newFormColumn(parent *qt6.QWidget) (*qt6.QWidget, *qt6.QVBoxLayout) {
	scroll := qt6.NewQScrollArea(parent)
	scroll.SetWidgetResizable(true)
	scroll.SetFrameShape(qt6.QFrame__NoFrame)
	scroll.SetHorizontalScrollBarPolicy(qt6.ScrollBarAlwaysOff)

	content := qt6.NewQWidget2()
	row := qt6.NewQHBoxLayout2()
	row.QLayout.SetContentsMargins(28, 24, 28, 24)
	content.SetLayout(row.QLayout)

	column := qt6.NewQWidget(content)
	form := qt6.NewQVBoxLayout2()
	form.QLayout.SetContentsMargins(0, 0, 0, 0)
	form.QBoxLayout.SetSpacing(14)
	column.SetLayout(form.QLayout)
	centerColumn(column, row, settingsWidth)
	scroll.SetWidget(content)

	return scroll.QWidget, form
}

// checkView — кнопка проверки соединения и строка результата под кнопками.
type checkView struct {
	button *qt6.QPushButton
	result *qt6.QLabel
}

// newCheckView создает кнопку «Проверить соединение» и пустую строку результата.
func newCheckView(parent *qt6.QWidget, onTest func()) *checkView {
	v := &checkView{
		button: qt6.NewQPushButton3(testButtonLabel),
		result: newErrorLabel(parent),
	}
	v.result.SetWordWrap(true)
	v.button.OnClicked(onTest)
	return v
}

// busy помечает, что проверка идет: кнопка недоступна, прежний результат скрыт.
func (v *checkView) busy() {
	v.button.SetEnabled(false)
	v.button.SetText(testingLabel)
	v.show(" ", errorColor)
}

// idle возвращает кнопку в обычный вид после проверки.
func (v *checkView) idle() {
	v.button.SetText(testButtonLabel)
	v.button.SetEnabled(true)
}

// show выводит строку результата заданным цветом.
func (v *checkView) show(text string, color string) {
	v.result.SetText(coloredText(text, color))
}

// clear убирает сообщение, но оставляет строку на месте.
func (v *checkView) clear() {
	v.result.SetText(" ")
}

// secretField — поле скрытого значения: ключ API или токен. Внутри поля — кнопка,
// которая показывает или прячет значение.
type secretField struct {
	widget *qt6.QWidget
	input  *qt6.QLineEdit
	reveal *qt6.QToolButton
}

// newSecretField собирает поле со значением value; значение показывается скрытым.
func newSecretField(value string) *secretField {
	f := &secretField{}
	f.widget = qt6.NewQWidget2()
	setObjectName(f.widget, "field")

	layout := qt6.NewQHBoxLayout2()
	layout.QLayout.SetContentsMargins(12, 0, 6, 0)
	layout.QBoxLayout.SetSpacing(4)
	f.widget.SetLayout(layout.QLayout)

	f.input = qt6.NewQLineEdit4(value, f.widget)
	setObjectName(f.input.QWidget, "bare")
	f.input.SetEchoMode(qt6.QLineEdit__Password)
	layout.QBoxLayout.AddWidget2(f.input.QWidget, 1)

	f.reveal = qt6.NewQToolButton(f.widget)
	f.reveal.SetText(revealLabel)
	f.reveal.OnClicked(f.toggle)
	layout.QBoxLayout.AddWidget(f.reveal.QWidget)

	return f
}

// toggle показывает или прячет значение.
func (f *secretField) toggle() {
	if f.input.EchoMode() == qt6.QLineEdit__Password {
		f.input.SetEchoMode(qt6.QLineEdit__Normal)
		f.reveal.SetText(hideLabel)
		return
	}
	f.hide()
}

// hide прячет значение и возвращает кнопке подпись «показать».
func (f *secretField) hide() {
	f.input.SetEchoMode(qt6.QLineEdit__Password)
	f.reveal.SetText(revealLabel)
}

// set меняет значение и прячет его.
func (f *secretField) set(value string) {
	f.input.SetText(value)
	f.hide()
}

// settingsErrorText переводит ошибку проверки настроек в сообщение для пользователя.
func settingsErrorText(err error) string {
	switch {
	case errors.Is(err, domain.ErrInvalidBaseURL):
		return "Базовый URL должен начинаться с http:// или https:// и содержать адрес сервера"
	case errors.Is(err, domain.ErrUnsupportedAPIFormat):
		return "Выберите поддерживаемый формат API"
	case errors.Is(err, domain.ErrEmptyModelID):
		return "У модели не заполнено название"
	case errors.Is(err, domain.ErrDuplicateModelID):
		return "Модель с таким названием уже есть в списке"
	default:
		return "Не удалось сохранить настройки"
	}
}

// gitLabSettingsErrorText переводит ошибку проверки настроек GitLab в сообщение для пользователя.
func gitLabSettingsErrorText(err error) string {
	switch {
	case errors.Is(err, domain.ErrInvalidGitLabURL):
		return "Адрес GitLab должен начинаться с http:// или https:// и содержать адрес сервера"
	case errors.Is(err, domain.ErrEmptyToken):
		return "Введите Personal Access Token"
	default:
		return "Не удалось сохранить настройки"
	}
}

// connectionErrorText переводит ошибку проверки соединения в сообщение для пользователя.
func connectionErrorText(err error) string {
	if errors.Is(err, context.Canceled) {
		return "Проверка отменена"
	}
	if text, ok := agentErrorText(err); ok {
		return withDetail(text, err)
	}
	return settingsErrorText(err)
}

// gitLabConnectionErrorText переводит ошибку проверки соединения с GitLab в сообщение
// для пользователя.
func gitLabConnectionErrorText(err error) string {
	if errors.Is(err, context.Canceled) {
		return "Проверка отменена"
	}

	var text string
	switch {
	case errors.Is(err, domain.ErrInvalidGitLabURL), errors.Is(err, domain.ErrEmptyToken):
		return gitLabSettingsErrorText(err)
	case errors.Is(err, domain.ErrTokenRejected):
		text = "Токен не принят. Проверьте его"
	case errors.Is(err, domain.ErrEndpointNotFound):
		text = "Адрес не найден. Проверьте адрес GitLab"
	case errors.Is(err, domain.ErrConnectionTimeout):
		text = "GitLab не ответил за отведенное время"
	case errors.Is(err, domain.ErrGitLabUnavailable):
		text = "GitLab недоступен. Проверьте адрес и доступность сервера"
	default:
		text = "Не удалось проверить соединение"
	}
	return withDetail(text, err)
}

// agentErrorText переводит известные ошибки запроса к агенту в сообщение для пользователя.
// ok=false означает, что ошибка не из списка: текст нужно взять из другого источника.
func agentErrorText(err error) (text string, ok bool) {
	switch {
	case errors.Is(err, domain.ErrEmptyAPIKey):
		return "Введите API-ключ", true
	case errors.Is(err, domain.ErrNoEnabledModels):
		return "Включите хотя бы одну модель в списке", true
	case errors.Is(err, domain.ErrModelDisabled):
		return "Выбранная модель выключена или удалена в настройках", true
	case errors.Is(err, domain.ErrUnauthorized):
		return "API-ключ не принят. Проверьте ключ", true
	case errors.Is(err, domain.ErrEndpointNotFound):
		return "Адрес не найден. Проверьте базовый URL", true
	case errors.Is(err, domain.ErrConnectionTimeout):
		return "Агент не ответил за отведенное время", true
	case errors.Is(err, domain.ErrAgentUnavailable):
		return "Агент недоступен. Проверьте адрес и доступность сервиса", true
	case errors.Is(err, domain.ErrEmptyReply):
		return "Агент прислал пустой ответ", true
	}
	return "", false
}

// withDetail добавляет к сообщению пояснение от сервера или сети, если оно есть.
func withDetail(text string, err error) string {
	var detailErr *domain.DetailError
	if errors.As(err, &detailErr) && detailErr.Detail != "" {
		return text + " (" + detailErr.Detail + ")"
	}
	return text
}

// connectionSuccessText описывает успешную проверку: модель и время ответа.
func connectionSuccessText(report domain.ConnectionReport) string {
	return fmt.Sprintf("Соединение установлено: %s, %d мс", report.Model, report.Latency.Milliseconds())
}

// gitLabSuccessText описывает успешную проверку: владелец токена и время ответа.
func gitLabSuccessText(report domain.GitLabConnectionReport) string {
	return fmt.Sprintf("Соединение установлено: %s, %d мс", report.User.Label(), report.Latency.Milliseconds())
}
