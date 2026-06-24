package cmd

import (
	"bytes"
	"context"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/robertluwang/tailscale-go/pkg/config"
)

type SyncCommand struct {
	fs *flag.FlagSet
}

func NewSyncCommand() *SyncCommand {
	return &SyncCommand{
		fs: flag.NewFlagSet("sync", flag.ExitOnError),
	}
}

func (c *SyncCommand) Name() string             { return c.fs.Name() }
func (c *SyncCommand) Init(args []string) error { return c.fs.Parse(args) }

func (c *SyncCommand) Run() error {
	args := c.fs.Args()
	if len(args) < 2 {
		return fmt.Errorf("usage: sync <source_path> <destination_path> [node_name|all]")
	}

	source := args[0]
	dest := args[1]
	target := "all"
	if len(args) >= 3 {
		target = args[2]
	}

	if _, err := os.Stat(source); os.IsNotExist(err) {
		return fmt.Errorf("source path '%s' does not exist", source)
	}

	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("config error: %w", err)
	}

	targetNodes := filterNodes(cfg.Nodes, target)
	if len(targetNodes) == 0 {
		return fmt.Errorf("node '%s' not found", target)
	}

	if target == "all" || len(targetNodes) > 1 {
		fmt.Printf("==========================================\n")
		fmt.Printf("🚀 Syncing '%s' to ALL nodes at '%s'\n", source, dest)
		fmt.Printf("==========================================\n")
	}

	var wg sync.WaitGroup
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	errs := make(chan error, len(targetNodes))

	for _, n := range targetNodes {
		wg.Add(1)
		go func(node config.Node) {
			defer wg.Done()
			fmt.Printf("🔄 Syncing to %s (%s)...\n", node.Name, node.IP)

			sshCmd := fmt.Sprintf("ssh -i %s -o StrictHostKeyChecking=accept-new", cfg.KeyPath)
			destStr := fmt.Sprintf("%s@%s:%s", node.User, node.IP, dest)

			cmd := exec.CommandContext(ctx, "rsync", "-avz", "-e", sshCmd, source, destStr)
			var outBuf bytes.Buffer
			cmd.Stdout = &outBuf
			cmd.Stderr = &outBuf

			err := cmd.Run()

			outLines := strings.Split(strings.TrimRight(outBuf.String(), "\n"), "\n")
			for _, line := range outLines {
				if line != "" {
					fmt.Printf("[%s] %s\n", node.Name, line)
				}
			}

			if err != nil {
				errs <- fmt.Errorf("sync to %s failed: %w", node.Name, err)
			} else {
				errs <- nil
			}
		}(n)
	}

	wg.Wait()
	close(errs)

	hasError := false
	for e := range errs {
		if e != nil {
			fmt.Println(e)
			hasError = true
		}
	}

	if target == "all" || len(targetNodes) > 1 {
		if !hasError {
			fmt.Println("✅ Sync to all nodes complete.")
		} else {
			fmt.Println("❌ Sync finished with errors.")
		}
	}

	if hasError {
		return fmt.Errorf("sync encountered errors")
	}
	return nil
}
