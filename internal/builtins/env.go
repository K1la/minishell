package builtins

import (
	"fmt"
	"os"
	"sort"
)

func env() bool {
	envVars := os.Environ()

	// Сортируем переменные окружения для красивого вывода
	sort.Strings(envVars)

	for _, env := range envVars {
		fmt.Println(env)
	}

	return true
}
