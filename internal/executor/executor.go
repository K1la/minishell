package executor

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

// Run выполняет команду (обертка для обратной совместимости)
func Run(ctx context.Context, cmdExec string, args []string) {
	RunWithResult(ctx, cmdExec, args)
}

// RunWithResult выполняет команду и возвращает true если команда выполнилась успешно
func RunWithResult(ctx context.Context, cmdExec string, args []string) bool {
	// Проверяем, есть ли редиректы в команде
	line := cmdExec
	if len(args) > 0 {
		line += " " + strings.Join(args, " ")
	}

	// Парсим редиректы
	cmdWithRedirects := ParseRedirects(line)

	var cmd *exec.Cmd

	if runtime.GOOS == "windows" {
		allArgs := append([]string{"/C", cmdWithRedirects.Command}, cmdWithRedirects.Args...)
		cmd = exec.CommandContext(ctx, "cmd", allArgs...)
	} else {
		cmd = exec.CommandContext(ctx, cmdWithRedirects.Command, cmdWithRedirects.Args...)
	}

	// Настраиваем ввод/вывод для команды
	if cmdWithRedirects.Input != "" {
		inputFile, err := os.Open(cmdWithRedirects.Input)
		if err != nil {
			fmt.Printf("Cannot open input file %s: %v\n", cmdWithRedirects.Input, err)
			return false
		}
		defer func() {
			err := inputFile.Close()
			if err != nil {
				fmt.Printf("Cannot close input file %s: %v\n", cmdWithRedirects.Input, err)
			}
		}()
		cmd.Stdin = inputFile
	} else {
		cmd.Stdin = os.Stdin
	}

	if cmdWithRedirects.Output != "" {
		var outputFile *os.File
		var err error

		if cmdWithRedirects.Append {
			outputFile, err = os.OpenFile(cmdWithRedirects.Output, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0644)
		} else {
			outputFile, err = os.OpenFile(cmdWithRedirects.Output, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0644)
		}

		if err != nil {
			fmt.Printf("Cannot open output file %s: %v\n", cmdWithRedirects.Output, err)
			return false
		}
		defer func() {
			err := outputFile.Close()
			if err != nil {
				fmt.Printf("Cannot close output file %s: %v\n", cmdWithRedirects.Output, err)
			}
		}()
		cmd.Stdout = outputFile
	} else {
		cmd.Stdout = os.Stdout
	}

	cmd.Stderr = os.Stderr

	err := cmd.Run()
	if err != nil {
		if ctx.Err() == context.Canceled {
			fmt.Println("\nCommand interrupted by Ctrl+C")
			time.Sleep(100 * time.Millisecond)
			return false
		} else if exitErr, ok := err.(*exec.ExitError); ok {
			// В Windows код 0xc000013a означает прерывание процесса
			if runtime.GOOS == "windows" && exitErr.ExitCode() == 0xc000013a {
				fmt.Println("\nCommand interrupted by Ctrl+C")
				time.Sleep(100 * time.Millisecond)
				return false
			} else {
				fmt.Printf("executor command error: %v\n", err)
				return false
			}
		} else {
			fmt.Printf("executor command error: %v\n", err)
			return false
		}
	}

	return true
}
