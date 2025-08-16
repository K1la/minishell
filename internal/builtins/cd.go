package builtins

import (
	"fmt"
	"os"
)

func cd(args []string) bool {
	if len(args) < 1 {
		home, err := os.UserHomeDir()
		if err != nil {
			fmt.Println("cd: can't find home directory")
			return false
		}
		args = []string{home}
	}
	err := os.Chdir(args[0])
	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "cd error: %v\n", err)
		return false
	}
	return true
}
