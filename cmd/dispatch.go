package cmd

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/robertluwang/tailscale-go/pkg/config"
	"github.com/robertluwang/tailscale-go/pkg/ssh"
)

type DispatchCommand struct {
	fs        *flag.FlagSet
	noSummary bool
}

func NewDispatchCommand() *DispatchCommand {
	dc := &DispatchCommand{
		fs: flag.NewFlagSet("dispatch", flag.ExitOnError),
	}
	dc.fs.BoolVar(&dc.noSummary, "no-summary", false, "Skip the summary report")
	return dc
}

func (c *DispatchCommand) Name() string             { return c.fs.Name() }
func (c *DispatchCommand) Init(args []string) error { return c.fs.Parse(args) }

func (c *DispatchCommand) Run() error {
	args := c.fs.Args()
	if len(args) < 1 {
		return fmt.Errorf("task file is required")
	}
	taskFile := args[0]

	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("config error: %w", err)
	}

	file, err := os.Open(taskFile)
	if err != nil {
		return fmt.Errorf("failed to open task file: %w", err)
	}
	defer file.Close()

	tasks := make(map[string]string)
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, ":", 2)
		if len(parts) == 2 {
			tasks[strings.TrimSpace(parts[0])] = strings.TrimSpace(parts[1])
		}
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("error reading task file: %w", err)
	}

	// build job list
	type job struct {
		node config.Node
		cmd  string
	}
	var jobs []job

	allCmd, hasAll := tasks["all"]

	for _, n := range cfg.Nodes {
		cmd, ok := tasks[n.Name]
		if ok {
			jobs = append(jobs, job{node: n, cmd: cmd})
		} else if hasAll {
			jobs = append(jobs, job{node: n, cmd: allCmd})
		}
	}

	if len(jobs) == 0 {
		return fmt.Errorf("no tasks found for available nodes")
	}

	fmt.Printf("==========================================\n")
	fmt.Printf("🚀 Dispatching tasks to %d nodes:\n", len(jobs))
	fmt.Printf("   Task file: %s\n", taskFile)
	fmt.Printf("==========================================\n\n")

	type result struct {
		node   config.Node
		output string
		err    error
	}

	results := make(chan result, len(jobs))
	var wg sync.WaitGroup

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	for _, j := range jobs {
		wg.Add(1)
		go func(jb job) {
			defer wg.Done()
			out, err := ssh.RunCommand(ctx, jb.node, cfg.KeyPath, jb.cmd)
			results <- result{node: jb.node, output: out, err: err}
		}(j)
	}

	wg.Wait()
	close(results)

	var resList []result
	for r := range results {
		resList = append(resList, r)
	}

	success := 0
	failed := 0

	resMap := make(map[string]result)
	for _, r := range resList {
		resMap[r.node.Name] = r
	}

	for _, j := range jobs {
		r := resMap[j.node.Name]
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
		for _, j := range jobs {
			r := resMap[j.node.Name]
			if r.err == nil {
				fmt.Printf("%-15s | \033[32m%-10s\033[0m\n", j.node.Name, "OK")
			} else {
				exitCode := "ERR"
				if exitErr, ok := r.err.(interface{ ExitCode() int }); ok {
					exitCode = fmt.Sprintf("FAILED (%d)", exitErr.ExitCode())
				}
				fmt.Printf("%-15s | \033[31m%-10s\033[0m\n", j.node.Name, exitCode)
			}
		}
		fmt.Printf("------------------------------------------\n")
		fmt.Printf("Total: %d | Success: %d | Failed: %d\n", len(jobs), success, failed)
		fmt.Printf("==========================================\n")
	}

	if failed > 0 {
		return fmt.Errorf("some tasks failed")
	}
	return nil
}
