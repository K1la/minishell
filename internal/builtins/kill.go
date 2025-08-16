package builtins

import (
	"fmt"
	"os"
	"strconv"
)

func killProcess(args []string) bool {
	if len(args) < 1 {
		fmt.Println("killProcess: missing argument")
		return false
	}

	pid, err := strconv.Atoi(args[0])
	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "killProcess: bad process id: %v", pid)
		return false
	}

	proc, err := os.FindProcess(pid)
	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "killProcess: can't find process: %v", pid)
		return false
	}

	err = proc.Kill()
	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "killProcess: can't kill process: %v", pid)
		return false
	}

	fmt.Println("killed process:", pid)
	return true
}
