package builtins

import (
	"os"
)

func Run(cmd string, args []string) bool {
	switch cmd {
	case "pwd":
		return pwd()
	case "cd":
		return cd(args)
	case "echo":
		echo(args)
		return true
	case "ps":
		return ps()
	case "kill":
		return killProcess(args)
	case "env":
		return env()
	case "help":
		return help()
	case "exit":
		os.Exit(0)
		return true
	default:
		return false
	}
}
