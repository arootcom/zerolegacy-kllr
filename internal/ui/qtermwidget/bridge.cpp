#include "bridge.h"

#include <QFont>
#include <QObject>
#include <QString>
#include <QWidget>
#include <qtermwidget.h>

void* kllr_term_new(void* parent)
{
    // startnow = 0: оболочку запускает kllr_term_start, когда уже заданы программа и каталог.
    auto* term = new QTermWidget(0, static_cast<QWidget*>(parent));
    // Размер панели задает раскладка, а не число строк терминала: без этого виджет
    // требует под себя высоту целого экрана 80x24.
    term->setTerminalSizeHint(false);
    return term;
}

void kllr_term_start(void* term, const char* program, const char* dir)
{
    auto* widget = static_cast<QTermWidget*>(term);
    widget->setShellProgram(QString::fromUtf8(program));
    widget->setWorkingDirectory(QString::fromUtf8(dir));
    widget->startShellProgram();
}

void kllr_term_set_color_scheme(void* term, const char* scheme)
{
    static_cast<QTermWidget*>(term)->setColorScheme(QString::fromUtf8(scheme));
}

void kllr_term_set_font(void* term, const char* family, int pixelSize)
{
    QFont font;
    font.setFamily(QString::fromUtf8(family));
    font.setPixelSize(pixelSize);
    font.setStyleHint(QFont::TypeWriter);
    static_cast<QTermWidget*>(term)->setTerminalFont(font);
}

void kllr_term_on_finished(void* term)
{
    auto* widget = static_cast<QTermWidget*>(term);
    // Получатель — сам виджет: связь уходит вместе с ним.
    QObject::connect(widget, &QTermWidget::finished, widget, [term]() {
        kllr_term_finished(term);
    });
    // Сигнал destroyed приходит, когда получателя уже нет, поэтому у связи нет получателя.
    // QTermWidget испускает destroyed дважды — сам в деструкторе и еще раз из QObject,
    // поэтому обработчик в Go обязан переносить повтор.
    QObject::connect(widget, &QObject::destroyed, [term]() {
        kllr_term_destroyed(term);
    });
}

void kllr_term_delete_later(void* term)
{
    static_cast<QTermWidget*>(term)->deleteLater();
}
