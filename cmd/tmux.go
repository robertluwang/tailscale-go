package cmd

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"time"

	"github.com/robertluwang/tailscale-go/pkg/config"
)

type TmuxCommand struct {
	fs *flag.FlagSet
}

func NewTmuxCommand() *TmuxCommand {
	return &TmuxCommand{
		fs: flag.NewFlagSet("tmux", flag.ExitOnError),
	}
}

func (c *TmuxCommand) Name() string             { return c.fs.Name() }
func (c *TmuxCommand) Init(args []string) error { return c.fs.Parse(args) }

func (c *TmuxCommand) Run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("config error: %w", err)
	}

	if _, err := exec.LookPath("tmux"); err != nil {
		return fmt.Errorf("error: tmux is not installed. Please install it")
	}

	if len(cfg.Nodes) == 0 {
		return fmt.Errorf("error: no VMs defined in config")
	}

	sessionName := fmt.Sprintf("ts-cluster-%d", time.Now().Unix())

	fmt.Printf("🚀 Launching synchronized Tmux session for %d nodes...\n", len(cfg.Nodes))

	firstNode := cfg.Nodes[0]
	firstCmd := fmt.Sprintf("ssh -i %s -o IdentitiesOnly=yes -o StrictHostKeyChecking=accept-new %s@%s", cfg.KeyPath, firstNode.User, firstNode.IP)

	cmd := exec.Command("tmux", "new-session", "-d", "-s", sessionName, firstCmd)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to create tmux session: %w", err)
	}

	exec.Command("tmux", "rename-window", "-t", sessionName+":0", "Cluster").Run()

	for i := 1; i < len(cfg.Nodes); i++ {
		n := cfg.Nodes[i]
		sshCmd := fmt.Sprintf("ssh -i %s -o IdentitiesOnly=yes -o StrictHostKeyChecking=accept-new %s@%s", cfg.KeyPath, n.User, n.IP)

		exec.Command("tmux", "split-window", "-t", sessionName, "-v", sshCmd).Run()
		exec.Command("tmux", "select-layout", "-t", sessionName, "tiled").Run()
	}

	exec.Command("tmux", "set-window-option", "-t", sessionName, "synchronize-panes", "on").Run()

	fmt.Println("✅ Session created. Attaching now.")
	fmt.Println("💡 TIP: What you type will go to ALL nodes simultaneously.")
	fmt.Println("💡 TIP: To stop synchronizing, press: Ctrl+b, then type: :setw synchronize-panes off")

	attachCmd := exec.Command("tmux", "attach-session", "-t", sessionName)
	attachCmd.Stdin = os.Stdin
	attachCmd.Stdout = os.Stdout
	attachCmd.Stderr = os.Stderr
	return attachCmd.Run()
}
