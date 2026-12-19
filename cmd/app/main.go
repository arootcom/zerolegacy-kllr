package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"

	"github.com/mappu/miqt/qt6"

	"github.com/arootcom/zerolegacy-kllr/internal/domain"
	"github.com/arootcom/zerolegacy-kllr/internal/infrastructure/anthropic"
	"github.com/arootcom/zerolegacy-kllr/internal/infrastructure/configfile"
	"github.com/arootcom/zerolegacy-kllr/internal/infrastructure/gitlab"
	"github.com/arootcom/zerolegacy-kllr/internal/infrastructure/repos"
	"github.com/arootcom/zerolegacy-kllr/internal/infrastructure/shellenv"
	"github.com/arootcom/zerolegacy-kllr/internal/infrastructure/sigchld"
	"github.com/arootcom/zerolegacy-kllr/internal/ui"
	"github.com/arootcom/zerolegacy-kllr/internal/usecase"
)

// reposDirName — папка с клонами репозиториев в домашнем каталоге пользователя (UC-0010).
const reposDirName = "repos"

func main() {
	ctx := context.Background()

	// Настройки переживают перезапуск: все хранилища лежат в одном файле конфигурации
	// пользователя (ADR-0003).
	configPath, err := configfile.DefaultPath()
	if err != nil {
		fmt.Fprintln(os.Stderr, "kllr:", err)
		os.Exit(1)
	}
	config := configfile.New(configPath)

	// Сигнал завершения дочерних процессов остается без обработчика, пока работает
	// Qt: иначе первый процесс, запущенный средствами Go после процесса Qt, обрушит
	// приложение (ADR-0006). Настраивается до первого процесса Qt.
	if err := sigchld.Init(); err != nil {
		fmt.Fprintln(os.Stderr, "kllr:", err)
		os.Exit(1)
	}

	app := qt6.NewQApplication(os.Args)
	ui.ApplyTheme(app)

	settingsRepo := config.Settings()
	getSettings := usecase.NewGetSettingsUseCase(settingsRepo)
	saveSettings := usecase.NewSaveSettingsUseCase(settingsRepo)

	agentClient := anthropic.New(&http.Client{})
	checkConnection := usecase.NewCheckConnectionUseCase(agentClient)
	sendMessage := usecase.NewSendMessageUseCase(agentClient)
	dialog := domain.NewChat()

	gitLabSettingsRepo := config.GitLab()
	gitLabClient := gitlab.New(&http.Client{})
	gitLab := ui.GitLabUseCases{
		Get:   usecase.NewGetGitLabSettingsUseCase(gitLabSettingsRepo),
		Save:  usecase.NewSaveGitLabSettingsUseCase(gitLabSettingsRepo),
		Check: usecase.NewCheckGitLabConnectionUseCase(gitLabClient),
	}

	// Репозитории пользователя — клоны в папке repos домашнего каталога (UC-0010, ADR-0005).
	// Все сценарии работают с одной папкой: пометка «удаляется» видна и добавлению (UC-0011).
	home, err := shellenv.New().HomeDir(ctx)
	if err != nil {
		fmt.Fprintln(os.Stderr, "kllr:", err)
		os.Exit(1)
	}
	repositoryStore := repos.New(filepath.Join(home, reposDirName))
	repositories := ui.RepositoryUseCases{
		List:   usecase.NewListRepositoriesUseCase(repositoryStore),
		Check:  usecase.NewCheckRepositoryUseCase(gitLabClient, gitLabSettingsRepo),
		Add:    usecase.NewAddRepositoryUseCase(gitLabClient, gitLabSettingsRepo, repositoryStore),
		Delete: usecase.NewDeleteRepositoryUseCase(repositoryStore),
	}

	openTerminal := usecase.NewOpenTerminalUseCase(shellenv.New())

	// UC-0001: без имени основное окно не открывается.
	login := ui.NewLoginWindow(ctx, usecase.NewEnterNameUseCase())
	userName, ok := login.Run()
	if !ok {
		os.Exit(0)
	}

	window := ui.NewMainWindow(
		ctx, userName, dialog,
		getSettings, saveSettings, checkConnection, sendMessage,
		repositories,
		gitLab, openTerminal,
	)
	window.Show()

	os.Exit(qt6.QApplication_Exec())
}
