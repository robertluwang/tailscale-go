package config

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type Node struct {
	Name string
	IP   string
	User string
}

type Config struct {
	KeyPath string
	Nodes   []Node
}

func Load() (*Config, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("failed to get home dir: %w", err)
	}

	envPath := filepath.Join(homeDir, ".env")
	file, err := os.Open(envPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open %s: %w", envPath, err)
	}
	defer file.Close()

	cfg := &Config{}
	var tsVms string

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, "#") || line == "" {
			continue
		}

		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}

		key := strings.TrimSpace(parts[0])
		val := strings.Trim(strings.TrimSpace(parts[1]), "\"'")

		switch key {
		case "export TS_KEY_PATH", "TS_KEY_PATH":
			cfg.KeyPath = val
		case "export TS_VMS", "TS_VMS":
			tsVms = val
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading %s: %w", envPath, err)
	}

	if cfg.KeyPath == "" {
		cfg.KeyPath = filepath.Join(homeDir, ".ssh", "my-cluster-key.pem")
	}

	if tsVms == "" {
		return nil, fmt.Errorf("TS_VMS not found in %s", envPath)
	}

	nodesStr := strings.Split(tsVms, " ")
	for _, nodeStr := range nodesStr {
		if nodeStr == "" {
			continue
		}
		parts := strings.Split(nodeStr, "|")
		if len(parts) >= 2 {
			node := Node{
				Name: parts[0],
				IP:   parts[1],
			}
			if len(parts) >= 3 {
				node.User = parts[2]
			} else {
				node.User = "ubuntu"
			}
			cfg.Nodes = append(cfg.Nodes, node)
		}
	}

	return cfg, nil
}
