package ui

import (
	"github.com/mappu/miqt/qt6"

	"github.com/arootcom/zerolegacy-kllr/internal/domain"
)

// modelOutcome — чем закончилась работа с окном модели.
type modelOutcome int

const (
	modelCancelled modelOutcome = iota
	modelSaved
	modelRemoved
)

// modelDialog — окно добавления и изменения модели из списка в настройках.
type modelDialog struct {
	dialog      *qt6.QDialog
	idEdit      *qt6.QLineEdit
	contextEdit *qt6.QLineEdit
	visionCheck *qt6.QCheckBox
	errorLbl    *qt6.QLabel

	outcome  modelOutcome
	original domain.Model
}

// runModelDialog открывает окно модели: новой (isNew) или существующей.
// Возвращает модель с изменениями и исход: сохранение, удаление или отмена.
func runModelDialog(parent *qt6.QWidget, model domain.Model, isNew bool) (domain.Model, modelOutcome) {
	d := &modelDialog{original: model}

	d.dialog = qt6.NewQDialog(parent)
	title := "Изменение модели"
	if isNew {
		title = "Новая модель"
	}
	d.dialog.SetWindowTitle(title)
	d.dialog.SetFixedWidth(380)

	// Рамку окно рисует само: название в строке сверху, скругленные углы (UC-0006).
	form := newDialogLayout()
	frameDialog(d.dialog, title, form)

	d.idEdit = qt6.NewQLineEdit4(model.ID, d.dialog.QWidget)
	d.idEdit.SetPlaceholderText("например: GLM-5.4")
	addField(form, "Название", d.idEdit.QWidget)

	d.contextEdit = qt6.NewQLineEdit4(model.Context, d.dialog.QWidget)
	d.contextEdit.SetPlaceholderText("например: 500K")
	addField(form, "Контекст", d.contextEdit.QWidget)

	d.visionCheck = qt6.NewQCheckBox4("Принимает изображения (Vision)", d.dialog.QWidget)
	d.visionCheck.SetChecked(model.Vision)
	form.QBoxLayout.AddWidget(d.visionCheck.QWidget)

	d.errorLbl = newErrorLabel(d.dialog.QWidget)
	form.QBoxLayout.AddWidget(d.errorLbl.QWidget)

	var left []*qt6.QWidget
	if !isNew {
		remove := qt6.NewQPushButton3("Удалить")
		setObjectName(remove.QWidget, "danger")
		remove.OnClicked(d.onRemoveClicked)
		left = append(left, remove.QWidget)
	}
	cancel := qt6.NewQPushButton3("Отмена")
	cancel.OnClicked(d.dialog.Reject)
	submit := qt6.NewQPushButton3("Сохранить")
	setObjectName(submit.QWidget, "primary")
	submit.OnClicked(d.onSaveClicked)
	addButtonRow(form, left, cancel.QWidget, submit.QWidget)

	d.dialog.AdjustSize()

	if d.dialog.Exec() != int(qt6.QDialog__Accepted) {
		return domain.Model{}, modelCancelled
	}
	return d.collect(), d.outcome
}

func (d *modelDialog) onSaveClicked() {
	if err := d.collect().Validate(); err != nil {
		d.errorLbl.SetText(settingsErrorText(err))
		return
	}
	d.outcome = modelSaved
	d.dialog.Accept()
}

func (d *modelDialog) onRemoveClicked() {
	d.outcome = modelRemoved
	d.dialog.Accept()
}

// collect возвращает модель из полей окна. Признак включения окно не меняет:
// он остается таким, каким был у модели до открытия.
func (d *modelDialog) collect() domain.Model {
	return domain.Model{
		ID:      d.idEdit.Text(),
		Context: d.contextEdit.Text(),
		Vision:  d.visionCheck.IsChecked(),
		Enabled: d.original.Enabled,
	}.Normalized()
}
