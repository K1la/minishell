package executor

import (
	"context"
	"strings"

	"github.com/K1la/minishell/internal/builtins"
)

// ConditionalCommand представляет команду с условным выполнением
type ConditionalCommand struct {
	Commands  []string
	Operators []string // "&&" или "||"
}

// ParseConditionalCommands парсит строку с условными операторами
func ParseConditionalCommands(line string) *ConditionalCommand {
	// Разбиваем по && и ||, сохраняя операторы
	parts := strings.Fields(line)

	var commands []string
	var operators []string
	var currentCmd strings.Builder

	for _, part := range parts {
		if part == "&&" || part == "||" {
			// Сохраняем текущую команду
			if currentCmd.Len() > 0 {
				commands = append(commands, strings.TrimSpace(currentCmd.String()))
				currentCmd.Reset()
			}
			// Сохраняем оператор
			operators = append(operators, part)
		} else {
			// Добавляем к текущей команде
			if currentCmd.Len() > 0 {
				currentCmd.WriteString(" ")
			}
			currentCmd.WriteString(part)
		}
	}

	// Добавляем последнюю команду
	if currentCmd.Len() > 0 {
		commands = append(commands, strings.TrimSpace(currentCmd.String()))
	}

	return &ConditionalCommand{
		Commands:  commands,
		Operators: operators,
	}
}

// ExecuteConditionalCommands выполняет команды с условной логикой
func ExecuteConditionalCommands(ctx context.Context, cond *ConditionalCommand) {
	if len(cond.Commands) == 0 {
		return
	}

	// Выполняем первую команду
	success := executeSingleCommand(ctx, cond.Commands[0])

	// Выполняем остальные команды в зависимости от операторов
	for i, operator := range cond.Operators {
		if i+1 >= len(cond.Commands) {
			break
		}

		nextCmd := cond.Commands[i+1]

		switch operator {
		case "&&":
			// Выполняем только если предыдущая команда успешна
			if success {
				success = executeSingleCommand(ctx, nextCmd)
			}
		case "||":
			// Выполняем только если предыдущая команда неуспешна
			if !success {
				success = executeSingleCommand(ctx, nextCmd)
			}
		}
	}
}

// executeSingleCommand выполняет одну команду и возвращает результат
func executeSingleCommand(ctx context.Context, cmdLine string) bool {
	// Проверяем, есть ли пайплайн
	if strings.Contains(cmdLine, "|") {
		return RunPipelineWithResult(ctx, cmdLine)
	}

	// Парсим команду
	cmd, args := ParseAndExpandCommand(cmdLine)
	if cmd == "" {
		return false
	}

	// Проверяем, является ли встроенной командой
	if builtins.Run(cmd, args) {
		return true
	}

	// Выполняем внешнюю команду и проверяем результат
	return RunWithResult(ctx, cmd, args)
}
