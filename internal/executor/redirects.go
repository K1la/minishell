package executor

import (
	"strings"
)

// CommandWithRedirects представляет команду с редиректами
type CommandWithRedirects struct {
	Command string
	Args    []string
	Input   string // файл для ввода (<)
	Output  string // файл для вывода (>)
	Append  bool   // >> для добавления в конец файла
}

// ParseRedirects парсит команду и извлекает редиректы
func ParseRedirects(line string) *CommandWithRedirects {
	cmd := &CommandWithRedirects{}

	// Разбиваем на части, сохраняя кавычки
	parts := ParseCommandWithQuotes(line)

	var commandParts []string
	var i int

	// Обрабатываем части команды
	for i = 0; i < len(parts); i++ {
		part := parts[i]

		// Проверяем редиректы
		if part == ">" {
			if i+1 < len(parts) {
				cmd.Output = parts[i+1]
				i++ // Пропускаем следующий элемент
			}
		} else if part == ">>" {
			if i+1 < len(parts) {
				cmd.Output = parts[i+1]
				cmd.Append = true
				i++ // Пропускаем следующий элемент
			}
		} else if part == "<" {
			if i+1 < len(parts) {
				cmd.Input = parts[i+1]
				i++ // Пропускаем следующий элемент
			}
		} else {
			// Это часть команды или аргумент
			commandParts = append(commandParts, part)
		}
	}

	// Устанавливаем команду и аргументы
	if len(commandParts) > 0 {
		cmd.Command = commandParts[0]
		cmd.Args = commandParts[1:]
	}

	return cmd
}

// ParseCommandWithQuotes разбирает команду с учетом кавычек
func ParseCommandWithQuotes(cmdStr string) []string {
	cmdStr = strings.TrimSpace(cmdStr)
	if cmdStr == "" {
		return nil
	}

	var parts []string
	var current strings.Builder
	var inSingleQuote, inDoubleQuote bool
	var escaped bool

	for _, char := range cmdStr {
		if escaped {
			current.WriteRune(char)
			escaped = false
			continue
		}

		if char == '\\' {
			escaped = true
			continue
		}

		if char == '\'' && !inDoubleQuote {
			inSingleQuote = !inSingleQuote
			continue
		}

		if char == '"' && !inSingleQuote {
			inDoubleQuote = !inDoubleQuote
			continue
		}

		if char == ' ' && !inSingleQuote && !inDoubleQuote {
			if current.Len() > 0 {
				parts = append(parts, current.String())
				current.Reset()
			}
		} else {
			current.WriteRune(char)
		}
	}

	if current.Len() > 0 {
		parts = append(parts, current.String())
	}

	return parts
}
