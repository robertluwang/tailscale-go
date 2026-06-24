package cmd

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"

	"github.com/robertluwang/tailscale-go/pkg/config"
	"github.com/robertluwang/tailscale-go/pkg/ssh"
)

type ConnectCommand struct {
	fs *flag.FlagSet
}

func NewConnectCommand() *ConnectCommand {
	return &ConnectCommand{
		fs: flag.NewFlagSet("connect", flag.ExitOnError),
	}
}

func (c *ConnectCommand) Name() string             { return c.fs.Name() }
func (c *ConnectCommand) Init(args []string) error { return c.fs.Parse(args) }

func (c *ConnectCommand) Run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("config error: %w", err)
	}

	fmt.Printf("==========================================\n")
	fmt.Printf("    Tailscale SSH/SFTP Cluster Tool       \n")
	fmt.Printf("==========================================\n")

	fmt.Printf("🖥️  Select a VM to connect to:\n")
	for i, n := range cfg.Nodes {
		fmt.Printf("%d) %s (%s) - %s\n", i+1, n.Name, n.IP, n.User)
	}
	fmt.Printf("%d) Quit\n", len(cfg.Nodes)+1)

	reader := bufio.NewReader(os.Stdin)
	var selectedNode config.Node

	for {
		fmt.Print("#? ")
		text, _ := reader.ReadString('\n')
		text = strings.TrimSpace(text)

		idx, err := strconv.Atoi(text)
		if err == nil {
			if idx > 0 && idx <= len(cfg.Nodes) {
				selectedNode = cfg.Nodes[idx-1]
				break
			} else if idx == len(cfg.Nodes)+1 {
				fmt.Println("Exiting.")
				return nil
			}
		}
		fmt.Println("Invalid choice. Please pick a number from the list.")
	}

	fmt.Printf("\n🛠️  What would you like to do with %s (%s)?\n", selectedNode.Name, selectedNode.IP)
	fmt.Printf("1) SSH\n")
	fmt.Printf("2) SFTP\n")
	fmt.Printf("3) Quit\n")

	var opChoice string
	for {
		fmt.Print("#? ")
		text, _ := reader.ReadString('\n')
		text = strings.TrimSpace(text)

		if text == "1" {
			opChoice = "SSH"
			break
		} else if text == "2" {
			opChoice = "SFTP"
			break
		} else if text == "3" {
			fmt.Println("Exiting.")
			return nil
		}
		fmt.Println("Invalid choice.")
	}

	fmt.Printf("👤 Enter username (default: %s): ", selectedNode.User)
	userText, _ := reader.ReadString('\n')
	userText = strings.TrimSpace(userText)
	if userText != "" {
		selectedNode.User = userText
	}

	if opChoice == "SSH" {
		fmt.Printf("🚀 Starting SSH session to %s as %s...\n", selectedNode.Name, selectedNode.User)
		cmd := ssh.GetInteractiveCommand(selectedNode, cfg.KeyPath)
		cmd.Stdin = os.Stdin
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		return cmd.Run()
	} else {
		fmt.Printf("📁 Starting SFTP session to %s as %s...\n", selectedNode.Name, selectedNode.User)
		args := []string{
			"-F", "/dev/null",
			"-i", cfg.KeyPath,
			"-o", "IdentitiesOnly=yes",
			"-o", "StrictHostKeyChecking=accept-new",
			fmt.Sprintf("%s@%s", selectedNode.User, selectedNode.IP),
		}
		cmd := exec.Command("sftp", args...)
		cmd.Stdin = os.Stdin
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		return cmd.Run()
	}
}
