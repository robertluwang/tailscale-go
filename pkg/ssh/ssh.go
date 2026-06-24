package ssh

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strings"

	"github.com/robertluwang/tailscale-go/pkg/config"
)

func RunCommand(ctx context.Context, node config.Node, keyPath, command string) (string, error) {
	args := []string{
		"-n", "-F", "/dev/null",
		"-i", keyPath,
		"-o", "ConnectTimeout=10",
		"-o", "IdentitiesOnly=yes",
		"-o", "StrictHostKeyChecking=accept-new",
		fmt.Sprintf("%s@%s", node.User, node.IP),
		command,
	}

	cmd := exec.CommandContext(ctx, "ssh", args...)

	var outBuf bytes.Buffer
	cmd.Stdout = &outBuf
	cmd.Stderr = &outBuf

	err := cmd.Run()

	// Prepend node name to each line of output
	outLines := strings.Split(strings.TrimRight(outBuf.String(), "\n"), "\n")
	var resultBuf bytes.Buffer
	for _, line := range outLines {
		if line == "" && len(outLines) == 1 {
			continue
		}
		resultBuf.WriteString(fmt.Sprintf("[%s] %s\n", node.Name, line))
	}

	return resultBuf.String(), err
}

func GetInteractiveCommand(node config.Node, keyPath string) *exec.Cmd {
	args := []string{
		"-F", "/dev/null",
		"-i", keyPath,
		"-o", "ConnectTimeout=10",
		"-o", "IdentitiesOnly=yes",
		"-o", "StrictHostKeyChecking=accept-new",
		fmt.Sprintf("%s@%s", node.User, node.IP),
	}
	return exec.Command("ssh", args...)
}
