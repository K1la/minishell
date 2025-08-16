package executor

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

// parseCommand разбирает команду с учетом кавычек
func parseCommand(cmdStr string) (string, []string) {
	// Используем общую функцию из redirects.go
	parts := ParseCommandWithQuotes(cmdStr)

	if len(parts) == 0 {
		return "", nil
	}

	return parts[0], parts[1:]
}

// RunPipeline выполняет пайплайн команд (обертка для обратной совместимости)
func RunPipeline(ctx context.Context, line string) {
	RunPipelineWithResult(ctx, line)
}

// RunPipelineWithResult выполняет пайплайн и возвращает true если все команды выполнились успешно
func RunPipelineWithResult(ctx context.Context, line string) bool {
	cmds := strings.Split(line, "|")
	if len(cmds) == 0 {
		return false
	}

	var commands []*exec.Cmd
	for _, cmd := range cmds {
		cmd = strings.TrimSpace(cmd)
		if cmd == "" {
			continue
		}

		cmdName, args := parseCommand(cmd)
		if cmdName == "" {
			continue
		}

		if runtime.GOOS == "windows" {
			// Для Windows используем универсальный подход
			// Сначала пытаемся найти исполняемый файл в PATH
			if _, err := exec.LookPath(cmdName); err == nil {
				// Команда найдена в PATH - запускаем напрямую
				commands = append(commands, exec.CommandContext(ctx, cmdName, args...))
			} else {
				// Команда не найдена - используем cmd /C
				// Собираем полную команду с аргументами
				fullCmd := cmdName
				if len(args) > 0 {
					fullCmd += " " + strings.Join(args, " ")
				}
				commands = append(commands, exec.CommandContext(ctx, "cmd", "/C", fullCmd))
			}
		} else {
			commands = append(commands, exec.CommandContext(ctx, cmdName, args...))
		}
	}

	if len(commands) == 0 {
		return false
	}

	// связываем пайпы
	for i := 0; i < len(commands)-1; i++ {
		r, w := io.Pipe()
		commands[i].Stdout = w
		commands[i+1].Stdin = r

		// обязательно закрываем w после завершения команды
		go func(c *exec.Cmd, w *io.PipeWriter) {
			defer func() {
				err := w.Close()
				if err != nil {
					fmt.Println("Error closing write pipe:", err)
				}
			}()

			err := c.Run()
			if err != nil {
				if ctx.Err() == context.Canceled {
					fmt.Println("\nPipeline command interrupted by Ctrl+C")
				} else if exitErr, ok := err.(*exec.ExitError); ok {
					// В Windows код 0xc000013a означает прерывание процесса
					if runtime.GOOS == "windows" && exitErr.ExitCode() == 0xc000013a {
						fmt.Println("\nPipeline command interrupted by Ctrl+C")
					} else if exitErr.ExitCode() != 1 {
						fmt.Printf("executor pipeline command error: %v\n", err)
					}
				} else {
					fmt.Println("executor pipeline command error:", err)
				}
			}
		}(commands[i], w)
	}

	// последнюю команду выводим через os.Stdout
	commands[len(commands)-1].Stdout = os.Stdout
	if commands[len(commands)-1].Stdin == nil {
		commands[len(commands)-1].Stdin = os.Stdin
	}

	// ждём завершения последней команды
	err := commands[len(commands)-1].Run()
	if err != nil {
		if ctx.Err() == context.Canceled {
			fmt.Println("\nPipeline interrupted by Ctrl+C")
			time.Sleep(100 * time.Millisecond)
			return false
		} else if exitErr, ok := err.(*exec.ExitError); ok {
			if exitErr.ExitCode() != 1 {
				fmt.Printf("command finished with code: %d\n", exitErr.ExitCode())
			}
			return false
		} else {
			fmt.Println("executor pipeline command error:", err)
			return false
		}
	}

	return true
}
