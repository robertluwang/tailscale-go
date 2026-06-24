# Tailscale Go Cluster CLI

A lightweight, single-binary Go CLI tool to manage, connect, and run commands concurrently across a group of virtual machines connected via Tailscale. 

This is a complete rewrite of the original [tailscale-cluster](https://github.com/robertluwang/tailscale-cluster) bash scripts, optimized for tiny VMs. It utilizes Go's built-in standard library with **zero third-party dependencies** to produce a highly compact and fast binary.

## Why Go?
* **Single Binary:** No need to manage multiple bash scripts.
* **Lightweight:** Built without heavy external libraries (like Cobra or Viper), keeping the binary size incredibly small (~2MB).
* **Concurrency:** Leverages Go routines for blazing fast concurrent executions across nodes.
* **Cross-Platform:** Can be compiled for various architectures.

## Setup

The CLI requires a `~/.env` file in your home directory to store the configuration. This keeps your SSH keys and VM IPs out of the scripts and version control.

Create or edit `~/.env`:

```bash
# ~/.env

# Path to the SSH key used to authenticate with the cluster
export TS_KEY_PATH="$HOME/.ssh/my-cluster-key.pem"

# List of VMs in the format: "name|ip|user name2|ip2|user2"
export TS_VMS="node1|100.x.y.1|ubuntu node2|100.x.y.2|admin node3|100.x.y.3|root"
```

## Build / Installation

You can build the extremely lightweight binary using:

```bash
go build -ldflags="-s -w" -o tailscale-go
```

## Usage

Run the CLI without arguments to see available commands:

```bash
./tailscale-go
```

### Commands

* **`status`**: A quick visual dashboard that pings all nodes and fetches their uptime and system load to verify cluster health.
* **`run <command>`**: Run a single command concurrently across all or specific nodes.
  * *Example:* `./tailscale-go run "df -h"`
  * *Example:* `./tailscale-go run -nodes="node1,node3" "uptime"`
* **`connect`**: An interactive prompt to quickly SSH or SFTP into any node in your cluster.
* **`sync <source> <dest> [node|all]`**: Syncs a local file or directory to a specific node or all nodes concurrently using `rsync` over Tailscale SSH.
* **`dispatch <task-file>`**: Run different commands on different nodes using a task file.
* **`tmux`**: Launches a synchronized `tmux` session with split panes for every node in your cluster.
* **`setup-share`**: Interactive tool to set up an NFS shared folder across the cluster.

## License
MIT
