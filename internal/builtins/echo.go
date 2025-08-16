package builtins

import (
	"fmt"
	"strings"
)

func echo(args []string) {
	if len(args) == 0 {
		fmt.Println()
		return
	}

	// Проверяем флаг -n
	noNewline := false
	startIndex := 0

	if len(args) > 0 && args[0] == "-n" {
		noNewline = true
		startIndex = 1
	}

	output := strings.Join(args[startIndex:], " ")

	if noNewline {
		fmt.Print(output)
	} else {
		fmt.Println(output)
	}
}
