package cmd

import (
	"context"
	"flag"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/robertluwang/tailscale-go/pkg/config"
	"github.com/robertluwang/tailscale-go/pkg/ssh"
)

type RunCommand struct {
	fs        *flag.FlagSet
	nodes     string
	noSummary bool
}

func NewRunCommand() *RunCommand {
	rc := &RunCommand{
		fs: flag.NewFlagSet("run", flag.ExitOnError),
	}
	rc.fs.StringVar(&rc.nodes, "nodes", "", "Run command on specific nodes (comma-separated)")
	rc.fs.BoolVar(&rc.noSummary, "no-summary", false, "Skip the summary report")
	return rc
}

func (c *RunCommand) Name() string             { return c.fs.Name() }
func (c *RunCommand) Init(args []string) error { return c.fs.Parse(args) }

func (c *RunCommand) Run() error {
	args := c.fs.Args()
	if len(args) < 1 {
		return fmt.Errorf("command is required")
	}
	command := args[0]

	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("config error: %w", err)
	}

	targetNodes := filterNodes(cfg.Nodes, c.nodes)
	if len(targetNodes) == 0 {
		return fmt.Errorf("no matching nodes found")
	}

	fmt.Printf("==========================================\n")
	fmt.Printf("🚀 Executing across %d of %d nodes:\n", len(targetNodes), len(cfg.Nodes))
	fmt.Printf("   Command: %s\n", command)
	if c.nodes != "" {
		fmt.Printf("   Nodes: %s\n", c.nodes)
	}
	fmt.Printf("==========================================\n\n")

	type result struct {
		node   config.Node
		output string
		err    error
	}

	results := make(chan result, len(targetNodes))
	var wg sync.WaitGroup

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	for _, n := range targetNodes {
		wg.Add(1)
		go func(node config.Node) {
			defer wg.Done()
			out, err := ssh.RunCommand(ctx, node, cfg.KeyPath, command)
			results <- result{node: node, output: out, err: err}
		}(n)
	}

	wg.Wait()
	close(results)

	var resList []result
	for r := range results {
		resList = append(resList, r)
	}

	// Make sure order matches targetNodes
	resMap := make(map[string]result)
	for _, r := range resList {
		resMap[r.node.Name] = r
	}

	success := 0
	failed := 0

	for _, n := range targetNodes {
		r := resMap[n.Name]
		if r.output != "" {
			fmt.Print(r.output)
		}
		if r.err == nil {
			success++
		} else {
			failed++
		}
	}

	if !c.noSummary {
		fmt.Printf("\n==========================================\n")
		fmt.Printf("📊 Summary\n")
		fmt.Printf("==========================================\n")
		fmt.Printf("%-15s | %-10s\n", "NODE", "STATUS")
		fmt.Printf("------------------------------------------\n")
		for _, n := range targetNodes {
			r := resMap[n.Name]
			if r.err == nil {
				fmt.Printf("%-15s | \033[32m%-10s\033[0m\n", n.Name, "OK")
			} else {
				exitCode := "ERR"
				if exitErr, ok := r.err.(interface{ ExitCode() int }); ok {
					exitCode = fmt.Sprintf("FAILED (%d)", exitErr.ExitCode())
				}
				fmt.Printf("%-15s | \033[31m%-10s\033[0m\n", n.Name, exitCode)
			}
		}
		fmt.Printf("------------------------------------------\n")
		fmt.Printf("Total: %d | Success: %d | Failed: %d\n", len(targetNodes), success, failed)
		fmt.Printf("==========================================\n")
	}

	if failed > 0 {
		return fmt.Errorf("some commands failed")
	}
	return nil
}

func filterNodes(all []config.Node, filterStr string) []config.Node {
	if filterStr == "" || filterStr == "all" {
		return all
	}

	filters := strings.Split(filterStr, ",")
	filterMap := make(map[string]bool)
	for _, f := range filters {
		filterMap[strings.TrimSpace(f)] = true
	}

	var filtered []config.Node
	for _, n := range all {
		if filterMap[n.Name] {
			filtered = append(filtered, n)
		}
	}
	return filtered
}
