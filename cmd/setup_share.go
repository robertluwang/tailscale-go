package cmd

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/robertluwang/tailscale-go/pkg/config"
	"github.com/robertluwang/tailscale-go/pkg/ssh"
)

type SetupShareCommand struct {
	fs *flag.FlagSet
}

func NewSetupShareCommand() *SetupShareCommand {
	return &SetupShareCommand{
		fs: flag.NewFlagSet("setup-share", flag.ExitOnError),
	}
}

func (c *SetupShareCommand) Name() string             { return c.fs.Name() }
func (c *SetupShareCommand) Init(args []string) error { return c.fs.Parse(args) }

func (c *SetupShareCommand) Run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("config error: %w", err)
	}

	fmt.Printf("==========================================\n")
	fmt.Printf("    Tailscale NFS Shared Folder Setup     \n")
	fmt.Printf("==========================================\n")

	fmt.Printf("🖥️  Select the VM to act as the NFS SERVER (host for the shared folder):\n")
	for i, n := range cfg.Nodes {
		fmt.Printf("%d) %s (%s)\n", i+1, n.Name, n.IP)
	}
	fmt.Printf("%d) Quit\n", len(cfg.Nodes)+1)

	reader := bufio.NewReader(os.Stdin)
	var serverNode config.Node

	for {
		fmt.Print("#? ")
		text, _ := reader.ReadString('\n')
		text = strings.TrimSpace(text)

		idx, err := strconv.Atoi(text)
		if err == nil {
			if idx > 0 && idx <= len(cfg.Nodes) {
				serverNode = cfg.Nodes[idx-1]
				break
			} else if idx == len(cfg.Nodes)+1 {
				fmt.Println("Exiting.")
				return nil
			}
		}
		fmt.Println("Invalid choice. Please pick a number from the list.")
	}

	shareDir := "/srv/cluster-share"
	mountDir := "/mnt/cluster-share"
	tailscaleSubnet := "100.0.0.0/8"

	fmt.Printf("\n🚀 Setting up NFS Server on %s (%s)...\n", serverNode.Name, serverNode.IP)

	sshServerCmd := fmt.Sprintf(`sudo apt-get update && \
sudo apt-get install -y nfs-kernel-server && \
sudo mkdir -p %s && \
sudo chown nobody:nogroup %s && \
sudo chmod 777 %s && \
if ! grep -qs '%s' /etc/exports; then echo '%s %s(rw,sync,no_subtree_check,no_root_squash)' | sudo tee -a /etc/exports > /dev/null; fi && \
sudo exportfs -a && \
sudo systemctl restart nfs-kernel-server`, shareDir, shareDir, shareDir, shareDir, shareDir, tailscaleSubnet)

	ctx := context.Background()
	_, err = ssh.RunCommand(ctx, serverNode, cfg.KeyPath, sshServerCmd)
	if err != nil {
		return fmt.Errorf("❌ Failed to setup NFS Server on %s: %w", serverNode.Name, err)
	}
	fmt.Printf("✅ NFS Server configured on %s at %s\n\n", serverNode.Name, shareDir)

	fmt.Printf("🚀 Setting up NFS Clients on remaining nodes...\n")

	var wg sync.WaitGroup
	for _, n := range cfg.Nodes {
		if n.IP == serverNode.IP {
			continue
		}

		if strings.Contains(n.Name, "ish") || strings.Contains(n.Name, "iphone") || strings.Contains(n.Name, "ipad") {
			fmt.Printf("   ⚠️ Skipping %s (%s) - Native NFS mounting is not supported on iSH/iOS.\n", n.Name, n.IP)
			continue
		}

		fmt.Printf("   Configuring %s (%s)...\n", n.Name, n.IP)
		wg.Add(1)

		go func(clientNode config.Node) {
			defer wg.Done()

			sshClientCmd := fmt.Sprintf(`if command -v apt-get >/dev/null; then
    sudo apt-get update && sudo apt-get install -y nfs-common
elif command -v apk >/dev/null; then
    sudo apk add nfs-utils
else
    echo 'Unsupported package manager' && exit 1
fi && \
sudo mkdir -p %s && \
if ! grep -qs '%s' /proc/mounts; then sudo mount -t nfs %s:%s %s; fi && \
if ! grep -qs '%s:%s' /etc/fstab; then echo '%s:%s %s nfs defaults 0 0' | sudo tee -a /etc/fstab > /dev/null; fi && \
echo '✅ Configured and mounted'`, mountDir, mountDir, serverNode.IP, shareDir, mountDir, serverNode.IP, shareDir, serverNode.IP, shareDir, mountDir)

			ctxTimeout, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
			defer cancel()

			out, _ := ssh.RunCommand(ctxTimeout, clientNode, cfg.KeyPath, sshClientCmd)
			fmt.Print(out)
		}(n)
	}

	wg.Wait()

	fmt.Printf("\n==========================================\n")
	fmt.Printf("🎉 Cluster Shared Folder Setup Complete!\n")
	fmt.Printf("   Server: %s (%s)\n", serverNode.Name, shareDir)
	fmt.Printf("   Clients: Mounted at %s\n", mountDir)
	fmt.Printf("==========================================\n")

	return nil
}
