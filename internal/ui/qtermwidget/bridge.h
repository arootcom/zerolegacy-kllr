#ifndef KLLR_QTERMWIDGET_BRIDGE_H
#define KLLR_QTERMWIDGET_BRIDGE_H

#ifdef __cplusplus
extern "C" {
#endif

// term во всех функциях — указатель на QTermWidget, который вернул kllr_term_new;
// parent — указатель на QWidget из miqt.

// Создает терминал с родителем parent. Оболочка не запускается: ее запускает kllr_term_start.
void* kllr_term_new(void* parent);
// Запускает оболочку program в каталоге dir; строки — в UTF-8.
void kllr_term_start(void* term, const char* program, const char* dir);
// Задает цветовую схему: название из поставленных с библиотекой или путь к файлу схемы.
void kllr_term_set_color_scheme(void* term, const char* scheme);
// Задает моноширинный шрифт терминала размером pixelSize пикселей.
void kllr_term_set_font(void* term, const char* family, int pixelSize);
// Подключает к терминалу уведомления kllr_term_finished и kllr_term_destroyed.
void kllr_term_on_finished(void* term);
// Удаляет терминал, когда управление вернется в цикл событий; оболочка завершается.
void kllr_term_delete_later(void* term);

// Вызывается из C++ в главном потоке Qt, когда оболочка завершилась.
extern void kllr_term_finished(void* term);
// Вызывается из C++ в главном потоке Qt, когда виджет терминала уничтожен.
extern void kllr_term_destroyed(void* term);

#ifdef __cplusplus
}
#endif

#endif
