package executor

import (
	"os"
	"regexp"
	"strings"
)

// ExpandEnvironmentVariables заменяет переменные окружения в строке
func ExpandEnvironmentVariables(line string) string {
	// Регулярное выражение для поиска переменных $VAR или ${VAR}
	re := regexp.MustCompile(`\$([a-zA-Z_][a-zA-Z0-9_]*)|\$\{([a-zA-Z_][a-zA-Z0-9_]*)`)

	return re.ReplaceAllStringFunc(line, func(match string) string {
		// Убираем $ или ${}
		varName := strings.TrimPrefix(match, "$")
		varName = strings.Trim(varName, "{}")

		// Получаем значение переменной окружения
		if value := os.Getenv(varName); value != "" {
			return value
		}

		// Если переменная не найдена, возвращаем пустую строку
		return ""
	})
}

// ParseAndExpandCommand парсит команду и расширяет переменные окружения
func ParseAndExpandCommand(line string) (string, []string) {
	// Сначала расширяем переменные окружения
	expandedLine := ExpandEnvironmentVariables(line)

	// Затем парсим команду, используя функцию из redirects.go
	parts := ParseCommandWithQuotes(expandedLine)

	if len(parts) == 0 {
		return "", nil
	}

	return parts[0], parts[1:]
}
