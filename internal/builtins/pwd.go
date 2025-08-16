package builtins

import (
	"fmt"
	"os"
)

func pwd() bool {
	dir, err := os.Getwd()
	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "error 'pwd': %v", err)
		return false
	}
	fmt.Println(dir)
	return true
}
