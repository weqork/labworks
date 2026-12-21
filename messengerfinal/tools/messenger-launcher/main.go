package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
)

// Настройки файлов и адреса сервера относительно каталога лаунчера.
const (
	configFileName       = ".env"
	backendFileName      = "messenger-postgres.exe"
	createNewConsole     = 0x00000010
	firstBackendAddress  = "127.0.0.1:9091"
	secondBackendAddress = "127.0.0.1:9092"
	noPauseArgument      = "--no-pause"
)

// main запускает приложение и показывает ошибку, если запуск завершился неудачно.
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "Мессенджер не запустился:", err)
		fmt.Fprintln(os.Stderr, "Для запуска базы открой Start-PostgreSQL.exe.")

		if len(os.Args) != 2 || os.Args[1] != noPauseArgument {
			waitForEnter()
		}

		os.Exit(1)
	}
}

// run определяет каталог приложения, загружает настройки и запускает бэкенд.
func run() error {
	executable, err := os.Executable()
	if err != nil {
		return err
	}

	root := filepath.Dir(executable)
	configPath := filepath.Join(root, configFileName)

	settings, err := readSettings(configPath)
	if err != nil {
		return err
	}

	environment, err := buildEnvironment(settings, configPath)
	if err != nil {
		return err
	}

	// По очереди открываем отдельные окна двух бэкендов.
	for _, address := range []string{
		firstBackendAddress,
		secondBackendAddress,
	} {
		command, err := startBackend(root, environment, address)
		if err != nil {
			return err
		}

		// Ждём завершения команды открытия окна.
		if err := command.Wait(); err != nil {
			return fmt.Errorf(
				"ошибка открытия окна бэкенда %s: %w",
				address,
				err,
			)
		}
	}

	return nil
}

// readSettings читает пары ключ=значение из .env и учитывает BOM и окончания строк Windows.
func readSettings(configPath string) (map[string]string, error) {
	content, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("не удалось открыть %s: %w", configPath, err)
	}

	settings := make(map[string]string)
	text := strings.TrimPrefix(string(content), "\ufeff")

	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSuffix(line, "\r")
		key, value, ok := strings.Cut(line, "=")

		if ok {
			settings[key] = value
		}
	}

	return settings, nil
}

// buildEnvironment проверяет обязательные настройки PostgreSQL и передаёт их бэкенду.
func buildEnvironment(settings map[string]string, configPath string) ([]string, error) {
	requiredSettings := []string{
		"PGHOST",
		"PGPORT",
		"PGDATABASE",
		"PGUSER",
		"PGPASSWORD",
	}

	environment := os.Environ()

	for _, key := range requiredSettings {
		if settings[key] == "" {
			return nil, fmt.Errorf("в файле %s отсутствует настройка %s", configPath, key)
		}

		environment = append(environment, key+"="+settings[key])
	}

	environment = append(environment,
		"PGSSLMODE=disable",
		"PGCONNECT_TIMEOUT=5",
	)

	return environment, nil
}

// startBackend открывает отдельное окно с сервером.
// cmd /k сохраняет окно открытым, чтобы можно было прочитать ошибку запуска.
func startBackend(root string, environment []string, address string) (*exec.Cmd, error) {
	backendPath := filepath.Join(root, backendFileName)

	command := exec.Command("cmd.exe")
	command.Dir = root
	command.Env = environment

	command.SysProcAttr = &syscall.SysProcAttr{
		CmdLine: fmt.Sprintf(
			`cmd.exe /c start "Backend %s" cmd.exe /k ""%s" -addr %s"`,
			address,
			backendPath,
			address,
		),
	}

	if err := command.Start(); err != nil {
		return nil, fmt.Errorf(
			"не удалось открыть окно бэкенда %s: %w",
			address,
			err,
		)
	}

	return command, nil
}

// waitForEnter оставляет окно с сообщением об ошибке открытым до нажатия Enter.
func waitForEnter() {
	fmt.Print("Нажми Enter, чтобы закрыть окно.")
	_, _ = bufio.NewReader(os.Stdin).ReadString('\n')
}
