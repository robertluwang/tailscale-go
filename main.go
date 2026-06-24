package main

import (
	"fmt"
	"os"

	"github.com/robertluwang/tailscale-go/cmd"
)

type Command interface {
	Name() string
	Init([]string) error
	Run() error
}

func main() {
	commands := []Command{
		cmd.NewRunCommand(),
		cmd.NewDispatchCommand(),
		cmd.NewStatusCommand(),
		cmd.NewConnectCommand(),
		cmd.NewSyncCommand(),
		cmd.NewSetupShareCommand(),
		cmd.NewTmuxCommand(),
	}

	if len(os.Args) < 2 {
		printUsage(commands)
		os.Exit(1)
	}

	subcommand := os.Args[1]

	for _, c := range commands {
		if c.Name() == subcommand {
			if err := c.Init(os.Args[2:]); err != nil {
				fmt.Fprintf(os.Stderr, "Error initializing command: %v\n", err)
				os.Exit(1)
			}
			if err := c.Run(); err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
				os.Exit(1)
			}
			os.Exit(0)
		}
	}

	fmt.Fprintf(os.Stderr, "Unknown command: %s\n", subcommand)
	printUsage(commands)
	os.Exit(1)
}

func printUsage(commands []Command) {
	fmt.Printf("Tailscale Cluster CLI\n\nUsage:\n  %s <command> [arguments]\n\nCommands:\n", os.Args[0])
	for _, c := range commands {
		fmt.Printf("  %s\n", c.Name())
	}
}
