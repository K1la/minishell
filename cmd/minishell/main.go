package main

import (
	"fmt"

	"github.com/K1la/minishell/internal/minishell"
)

func main() {
	fmt.Println("Welcome to Minishell v1.1")
	fmt.Println("Type 'help' for available commands, 'exit' to quit")
	fmt.Printf("Use Ctrl+C to interrupt commands, Ctrl+D (Unix) or Ctrl+Z+Enter (Windows) to exit\n\n")
	minishell.Start()
}
