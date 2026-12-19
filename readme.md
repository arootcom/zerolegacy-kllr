# kllr — десктопная ADE

**kllr** — десктопная ADE (Agent Development Environment, агентная среда разработки): приложение, в котором разработчик работает с ИИ-агентом в одном окне — диалог, репозитории, настройки и терминал. Это нативное приложение на Go с интерфейсом на Qt 6; окно оформлено в стиле ZCode.

Проект на ранней стадии. Сейчас агент только отвечает в диалоге: он ещё не запускает команды и не работает с файлами репозиториев.

## Возможности

- **Диалог с агентом.** Пользователь пишет сообщение, агент отвечает с учётом всей переписки. Ответы оформлены: заголовки, списки, ссылки, код. Ожидание можно остановить, неудачную отправку — повторить, ответ — скопировать.
- **Настройки API.** Базовый URL, формат API, ключ и список моделей. По умолчанию настроены модели GLM (`api.z.ai`). Соединение проверяется настоящим запросом.
- **GitLab.** Адрес сервера и Personal Access Token; соединение проверяется запросом к GitLab.
- **Репозитории.** Список репозиториев на панели управления. Новый добавляется кнопкой «+» по пути в GitLab (например, `rnd/kllr`): приложение проверяет, что репозиторий доступен токену, и клонирует его в папку `~/repos` внутри контейнера. Список читается из этой папки. Репозиторий можно удалить: при наведении на его строку появляется корзина, а после подтверждения клон снимается с диска безвозвратно.
- **Рабочая область.** Разделы «Диалог с агентом», «Изменить настройки» и репозитории показываются в рабочей области по очереди. Набранный текст и введённые настройки не теряются при переключении.
- **Терминал.** Кнопка «Toggle terminal» или Ctrl+J открывает внизу окна панель с оболочкой `bash`: вкладки, полноэкранные программы, дополнение по Tab, файлы добавленных репозиториев.
- **Память между запусками.** Настройки API и настройки GitLab сохраняются в JSON-файле конфигурации; клоны репозиториев лежат в отдельном томе Docker и тоже переживают перезапуск.

## Чего пока нет

- Агент не действует: не запускает команды, не читает и не изменяет файлы репозиториев.
- Раздел репозитория пуст: файлы, состояние Git и история в приложении не показываются. Обновить (pull) или переименовать репозиторий из приложения нельзя — пока только в терминале.
- Репозитории добавляются только с GitLab компании по HTTPS; Merge Request, SSH и другие хосты не поддерживаются.
- Клоны лежат только внутри контейнера: на компьютер пользователя они не попадают. Токен GitLab в терминал не передаётся, поэтому `git pull` и `git push` спрашивают пароль.
- Поддерживается один формат API — Anthropic messages.
- История диалога живёт, пока открыто окно.

## Как устроено

Приложение написано на Go 1.27, интерфейс — на Qt 6 через биндинг `miqt`, терминал — виджет QTermWidget. Зависимостей в `go.mod` одна — `miqt`.

Код разделён по слоям чистой архитектуры, зависимости направлены только снаружи внутрь:

| Каталог | Что содержит |
|---|---|
| `internal/domain` | Сущности и бизнес-правила: диалог, настройки, репозиторий, ошибки. Только стандартная библиотека Go |
| `internal/usecase` | Сценарии приложения и интерфейсы хранилищ и сервисов |
| `internal/infrastructure` | Работа с внешним миром: API агента, GitLab, папка с клонами репозиториев, файл конфигурации, переменные окружения |
| `internal/ui` | Окна и виджеты Qt, тема, мост к QTermWidget |
| `cmd/app/main.go` | Точка входа: создаёт хранилища, сценарии и окно и связывает их вместе |

Правила для ИИ-агентов разделены на два уровня. Протокол мультиагентной разработки — глобальный: он живет в репозитории [zerolegacy-core](https://github.com/arootcom/zerolegacy-core) (ветка `stable`) и подключен сюда как submodule в `external/zerolegacy-core/`; путь `docs/protocol` — символическая ссылка на его каталог `protocol`: [readme протокола](https://github.com/arootcom/zerolegacy-core/blob/stable/protocol/readme.md), [AGENTS.md](https://github.com/arootcom/zerolegacy-core/blob/stable/protocol/AGENTS.md) (роль Tech Lead, конвейер, приемка), [инструкции ролей](https://github.com/arootcom/zerolegacy-core/tree/stable/protocol/roles) (аналитик, архитектор, разработчик, тестировщик). Локальный уровень — [CONTEXT.md](CONTEXT.md) (контекст проекта, его обязательно читают перед работой) и проектные инструкции ролей в [docs/roles](docs/roles/readme.md); входная точка для агента — [AGENTS.md](AGENTS.md). Архитектурные решения фиксируются в [docs/adr](docs/adr), пользовательские сценарии — в [docs/usecases](docs/usecases/readme.md).

## Клонирование

Протокол мультиагентной разработки подключен как submodule. Клонируйте с субмодулями или инициализируйте их после клонирования — без этого `docs/protocol` остается висячей ссылкой, и агент не сможет прочитать протокол:

```bash
git clone --recurse-submodules <адрес репозитория>
# или в существующем клоне
git submodule update --init
```

## Сборка и запуск

Проект собирается, тестируется и запускается только в Docker; устанавливать Go и Qt на компьютер не нужно. Нужны Docker и графическая сессия Linux.

```bash
docker compose -f docker-compose-desktop.yaml build        # собрать образ
docker compose -f docker-compose-desktop.yaml build test   # прогнать unit-тесты
docker compose -f docker-compose-desktop.yaml up           # запустить приложение
```

Первая сборка занимает около десяти минут: компилируется C++ код биндинга `miqt`. Подробная инструкция — в [docs/local-environment/readme.md](docs/local-environment/readme.md): переменные сессии, тома с конфигурацией и репозиториями и что делать, если что-то не работает.

## Структура репозитория

```
.
├── AGENTS.md                  входная точка для агентов: отсылает к CONTEXT.md и протоколу
├── CONTEXT.md                 контекст проекта: слои, команды, права ролей
├── Dockerfile.local           сборка, тесты и образ запуска
├── docker-compose-desktop.yaml
├── cmd/app/                   точка входа
├── external/
│   └── zerolegacy-core/       протокол мультиагентной разработки (submodule): protocol/
├── internal/
│   ├── domain/
│   ├── usecase/
│   ├── infrastructure/        anthropic, configfile, gitlab, repos, shellenv, sigchld
│   └── ui/                    окна, тема, qtermwidget
└── docs/
    ├── adr/                   архитектурные решения
    ├── protocol/              символическая ссылка на external/zerolegacy-core/protocol: AGENTS.md, roles/, templates/
    ├── roles/                 проектные инструкции ролей: <роль>/AGENTS.md
    ├── usecases/              пользовательские сценарии
    ├── tasks/                 файлы задач: состояние работы над задачей
    └── local-environment/     инструкция по сборке и запуску
```

## Документация

- [AGENTS.md](AGENTS.md) — входная точка для агентов: какие инструкции глобальные, какие локальные.
- [readme протокола](https://github.com/arootcom/zerolegacy-core/blob/stable/protocol/readme.md) — протокол мультиагентной разработки, глобальный уровень, один для всех проектов: живет в репозитории `arootcom/zerolegacy-core` (ветка `stable`), в kllr доступен по пути `docs/protocol`: состав, как идет работа, как подключить проект. Внутри: [AGENTS.md](https://github.com/arootcom/zerolegacy-core/blob/stable/protocol/AGENTS.md) — роль Tech Lead, конвейер, приемка; [инструкции ролей](https://github.com/arootcom/zerolegacy-core/tree/stable/protocol/roles) — [аналитик](https://github.com/arootcom/zerolegacy-core/blob/stable/protocol/roles/analyst/AGENTS.md), [архитектор](https://github.com/arootcom/zerolegacy-core/blob/stable/protocol/roles/architect/AGENTS.md), [разработчик](https://github.com/arootcom/zerolegacy-core/blob/stable/protocol/roles/developer/AGENTS.md), [тестировщик](https://github.com/arootcom/zerolegacy-core/blob/stable/protocol/roles/tester/AGENTS.md); [шаблоны документации](https://github.com/arootcom/zerolegacy-core/tree/stable/protocol/templates) — ADR, сценарий, readme сценариев, файл задачи.
- [CONTEXT.md](CONTEXT.md) — контекст проекта, локальный уровень: карта слоев, сборка и запуск в Docker, что роли имеют право менять.
- [docs/roles/readme.md](docs/roles/readme.md) — проектные инструкции ролей: [аналитик](docs/roles/analyst/AGENTS.md), [архитектор](docs/roles/architect/AGENTS.md), [разработчик](docs/roles/developer/AGENTS.md), [тестировщик](docs/roles/tester/AGENTS.md) — области интерфейса, ограничения архитектуры, правила Go + Qt, стандарты кода, тесты, SIGCHLD.
- [docs/tasks](docs/tasks) — файлы задач: этап, решения, баги и чек-лист; ведутся по [шаблону](https://github.com/arootcom/zerolegacy-core/blob/stable/protocol/templates/tasks/0000-template.md).
- [docs/adr](docs/adr) — принятые решения: [miqt](docs/adr/0001-use-miqt-for-qt-bindings.md), [сборка и запуск в Docker](docs/adr/0002-build-and-run-in-docker.md), [JSON-файл конфигурации](docs/adr/0003-config-file-format.md), [QTermWidget для терминала](docs/adr/0004-terminal-widget.md), [хранение репозиториев](docs/adr/0005-repository-storage.md), [обработчик SIGCHLD у Qt и Go](docs/adr/0006-sigchld-qt-and-go.md).
- [docs/usecases/readme.md](docs/usecases/readme.md) — список пользовательских сценариев и области интерфейса.
- [docs/local-environment/readme.md](docs/local-environment/readme.md) — инструкция по локальной сборке и запуску.

## Ограничения и лицензии

- Приложение работает только на Linux с графической сессией X11; в Wayland окно показывается через XWayland. В Docker Desktop для macOS и Windows не проверялось.
- `miqt` распространяется по лицензии MIT, Qt 6 — по LGPLv3, QTermWidget — по GPLv2+. Что лицензия терминала значит для проекта, разобрано в [ADR-0004](docs/adr/0004-terminal-widget.md).
