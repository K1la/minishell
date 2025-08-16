package builtins

import (
	"fmt"
)

func help() bool {
	fmt.Println("Available commands:")
	fmt.Println()
	fmt.Println("Built-in commands:")
	fmt.Println("  cd <path>     - Change current directory")
	fmt.Println("  pwd           - Print current working directory")
	fmt.Println("  echo [args]   - Print arguments (use -n to suppress newline)")
	fmt.Println("  ps            - List running processes")
	fmt.Println("  kill <pid>    - Kill process by PID")
	fmt.Println("  env           - Print environment variables")
	fmt.Println("  help          - Show this help message")
	fmt.Println("  exit          - Exit the shell")
	fmt.Println()
	fmt.Println("Operators:")
	fmt.Println("  |             - Pipeline (output of one command to input of another)")
	fmt.Println("  &&            - Execute next command only if previous succeeded")
	fmt.Println("  ||            - Execute next command only if previous failed")
	fmt.Println()
	fmt.Println("Redirections:")
	fmt.Println("  > file        - Redirect output to file (overwrite)")
	fmt.Println("  >> file       - Redirect output to file (append)")
	fmt.Println("  < file        - Redirect input from file")
	fmt.Println()
	fmt.Println("Environment variables:")
	fmt.Println("  $VAR          - Expand environment variable")
	fmt.Println("  ${VAR}        - Expand environment variable (alternative syntax)")
	fmt.Println()
	fmt.Println("Examples:")
	fmt.Println("  echo Hello World")
	fmt.Println("  ps | findstr chrome")
	fmt.Println("  echo 'success' && echo 'next'")
	fmt.Println("  echo 'text' > output.txt")
	fmt.Println("  echo $PATH")

	return true
}
