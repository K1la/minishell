package builtins

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
)

func ps() bool {
	var cmd *exec.Cmd

	if runtime.GOOS == "windows" {
		// В Windows: выводим tasklist
		cmd = exec.Command("tasklist")
	} else {
		// В Unix-системах: используем ps aux
		cmd = exec.Command("ps", "aux")
	}

	out, err := cmd.Output()
	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "ps error: %v", err)
		return false
	}
	fmt.Println(string(out))
	return true
}
