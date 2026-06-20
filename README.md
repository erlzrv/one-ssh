# one-ssh

A lightweight terminal app for managing SSH connections on macOS (and other Unix systems). It reads and writes `~/.ssh/config`, fixes common PEM/key issues, and connects with one keystroke.

## Features

- Interactive TUI: list, connect, add, edit, delete hosts
- Key doctor: fix permissions (`chmod 600`), line endings, PuTTY `.ppk` conversion, validation via `ssh-keygen`
- SSH agent tools: view loaded local agent keys, load a key file into the agent
- Toggles for agent forwarding and identities-only
- Backs up `~/.ssh/config` before each write
- CLI subcommands for scripting

## Requirements

- Go 1.22+
- OpenSSH (`ssh`, `ssh-keygen`) — built into macOS

## Install

From this repo:

```bash
go install ./cmd/one-ssh
```

If `one-ssh` is "command not found", your Go bin directory is not on `PATH` yet.

### macOS (zsh)

Use these commands:

```bash
echo 'export PATH="$PATH:$(go env GOPATH)/bin"' >> ~/.zshrc
source ~/.zshrc
rehash
```

Then verify:

```bash
one-ssh --help
```

Tip: If you launch terminal sessions from GUI apps and still do not see `one-ssh`, add the same PATH line to `~/.zprofile` too.

## Uninstall

Run the uninstall script from this repo:

```bash
./uninstall.sh
```

The script removes the `one-ssh` binary from `GOBIN`/`GOPATH/bin` and cleans the optional PATH line from `~/.zshrc` and `~/.zprofile`.

## Usage

### Interactive (default)

```bash
one-ssh
```

| Key | Action |
|-----|--------|
| ↑/↓ or j/k | Move |
| Enter | Connect |
| a | Add connection |
| e | Edit selected |
| d | Delete selected |
| k | Key doctor |
| l | Agent keys (view/load) |
| / | Filter list |
| q | Quit |

On connect, the TUI exits and runs `ssh <Host>` in your terminal.

### CLI

```bash
one-ssh connect connection-alias
one-ssh doctor ~/.ssh/my-key.pem
one-ssh list
one-ssh help
```

## What it writes

Example `~/.ssh/config` block:

```ssh-config
Host connection-alias
    HostName example.com
    User ssh-user
    IdentityFile ~/.ssh/id_rsa
    IdentitiesOnly yes
    ForwardAgent yes
```

## Development

```bash
go test ./...
go run ./cmd/one-ssh
```
