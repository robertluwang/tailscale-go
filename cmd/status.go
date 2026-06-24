package cmd

import (
	"context"
	"flag"
	"fmt"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/robertluwang/tailscale-go/pkg/config"
	"github.com/robertluwang/tailscale-go/pkg/ssh"
)

type StatusCommand struct {
	fs *flag.FlagSet
}

func NewStatusCommand() *StatusCommand {
	return &StatusCommand{
		fs: flag.NewFlagSet("status", flag.ExitOnError),
	}
}

func (c *StatusCommand) Name() string             { return c.fs.Name() }
func (c *StatusCommand) Init(args []string) error { return c.fs.Parse(args) }

func (c *StatusCommand) Run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("config error: %w", err)
	}

	fmt.Printf("========================================================================\n")
	fmt.Printf("%-15s | %-15s | %-10s | %-20s\n", "NODE", "IP", "STATUS", "LOAD/UPTIME")
	fmt.Printf("========================================================================\n")

	type result struct {
		node   config.Node
		status string
		uptime string
	}

	results := make(chan result, len(cfg.Nodes))
	var wg sync.WaitGroup

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	for _, n := range cfg.Nodes {
		wg.Add(1)
		go func(node config.Node) {
			defer wg.Done()
			res := result{node: node}

			// Ping
			pingCmd := exec.CommandContext(ctx, "ping", "-c", "1", "-W", "2", node.IP)
			if err := pingCmd.Run(); err != nil {
				res.status = "\033[31mOFFLINE\033[0m"
				res.uptime = "Unreachable"
			} else {
				// SSH Uptime
				out, err := ssh.RunCommand(ctx, node, cfg.KeyPath, "uptime | awk -F'( |,|:)+' '{print $6\"h \"$7\"m, Load: \"$14}'")
				if err != nil {
					res.status = "\033[33mSSH FAIL\033[0m"
					res.uptime = "Tailscale up, SSH down"
				} else {
					res.status = "\033[32mONLINE\033[0m"
					// Clean up output prefix [node] from ssh.RunCommand
					outStr := strings.TrimSpace(out)
					prefix := fmt.Sprintf("[%s] ", node.Name)
					if strings.HasPrefix(outStr, prefix) {
						outStr = strings.TrimPrefix(outStr, prefix)
					}
					res.uptime = outStr
				}
			}
			results <- res
		}(n)
	}

	wg.Wait()
	close(results)

	var resList []result
	for r := range results {
		resList = append(resList, r)
	}

	resMap := make(map[string]result)
	for _, r := range resList {
		resMap[r.node.Name] = r
	}

	for _, n := range cfg.Nodes {
		r := resMap[n.Name]
		// Need to adjust formatting since escape codes add length
		// fmt.Printf pad logic can be messed up by colors, so we format string without color to pad
		// then insert color
		fmt.Printf("%-15s | %-15s | ", r.node.Name, r.node.IP)

		statusRaw := strings.ReplaceAll(strings.ReplaceAll(strings.ReplaceAll(r.status, "\033[31m", ""), "\033[32m", ""), "\033[33m", "")
		statusRaw = strings.ReplaceAll(statusRaw, "\033[0m", "")

		padLen := 10 - len(statusRaw)
		if padLen < 0 {
			padLen = 0
		}

		fmt.Printf("%s%s | %-20s\n", r.status, strings.Repeat(" ", padLen), r.uptime)
	}

	fmt.Printf("========================================================================\n")
	return nil
}
