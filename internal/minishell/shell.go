package minishell

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/K1la/minishell/internal/builtins"
	"github.com/K1la/minishell/internal/executor"
)

func Start() {
	// Канал для сигналов
	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)

	// Переменная для отслеживания текущей команды
	var currentCmdCancel context.CancelFunc

	reader := bufio.NewReader(os.Stdin)

	// Горутина для обработки сигналов
	go func() {
		for {
			sig := <-sigs
			if currentCmdCancel != nil {
				fmt.Printf("\n[%s received] Interrupting current command...\n", sig)
				currentCmdCancel() // Отменяем текущую команду
				// Очищаем буфер ввода
				_, err := reader.Discard(reader.Buffered())
				if err != nil {
					fmt.Printf("\n[%s received] Error occurred when trying to clear buffer of reader stdin: %s\n", sig, err)
				}
			} else {
				fmt.Printf("\n[%s received] No command to interrupt\n", sig)
			}
		}
	}()

	for {
		fmt.Print("> ")

		line, err := reader.ReadString('\n')
		if err != nil {
			if err == io.EOF {
				fmt.Println("\nBye!") // EOF (Ctrl+D в Unix, Ctrl+Z+Enter в Windows)
				return
			}
			_, _ = fmt.Fprintf(os.Stderr, "Error reading: %v", err)
			return
		}

		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		// Создаем новый контекст для каждой команды
		cmdCtx, cmdCancel := context.WithCancel(context.Background())
		currentCmdCancel = cmdCancel

		// Парсим команду с расширением переменных окружения
		cmd, args := executor.ParseAndExpandCommand(line)
		if cmd == "" {
			currentCmdCancel = nil
			cmdCancel()
			continue
		}

		// Проверяем, есть ли условные операторы
		if strings.Contains(line, "&&") || strings.Contains(line, "||") {
			executor.ExecuteConditionalCommands(cmdCtx, executor.ParseConditionalCommands(line))
		} else if strings.Contains(line, "|") {
			executor.RunPipeline(cmdCtx, line)
		} else if strings.Contains(line, ">") || strings.Contains(line, "<") {
			// Команды с редиректами всегда выполняем через executor
			executor.Run(cmdCtx, cmd, args)
		} else if !builtins.Run(cmd, args) {
			executor.Run(cmdCtx, cmd, args)
		}

		// Очищаем ссылку на текущую команду
		currentCmdCancel = nil
		// Отменяем контекст команды
		cmdCancel()
	}
}
