# rtremote-cmd

`rtremote-cmd` is a Go command-line tool for running a script against one or
more remote hosts over SSH (Linux) or WinRM (Windows). It writes one result
row per host to a CSV file.

## Requirements

- Go 1.27 or later to build or run from source.
- SSH access to Linux hosts, or WinRM configured and reachable on Windows
  hosts.
- Credentials for each protocol used.

## Build

From this directory, use the Makefile to build both Linux and Windows
amd64 binaries:

```sh
make
```

The binaries are written to `dist/`:

- `dist/rtremote-cmd-linux-amd64`
- `dist/rtremote-cmd-windows-amd64.exe`

To build only one platform:

```sh
make linux
make windows
```

`make clean` removes the `dist/` directory. The build embeds the Git version
and short commit hash when available. The Makefile requires Go and GNU Make.

To build a native binary directly with Go instead:

```sh
go build -o rtremote-cmd .
```

## Usage

Choose either a single host or a CSV inventory. For one host, specify exactly
one of `-ssh` or `-winrm`:

```sh
./rtremote-cmd -server 192.0.2.10 -ssh \
  -ssh-user admin -ssh-key ~/.ssh/id_ed25519 \
  -script /opt/scripts/check -output results.csv
```

For an inventory, do not pass `-ssh` or `-winrm`; the protocol is selected per
row:

```sh
./rtremote-cmd -servers servers.csv \
  -ssh-user admin -ssh-key ~/.ssh/id_ed25519 \
  -win-user 'CONTOSO\admin' -win-pass 'secret' \
  -script /opt/scripts/check -output results.csv
```

The inventory is a CSV with host/IP in the first column and operating system or
protocol in the second. The first row may be a header whose first cell is
`ip` or `host`.

```csv
ip,os
192.0.2.10,linux
192.0.2.20,windows
```

Accepted protocol values are `linux` or `ssh` for SSH, and `windows` or
`winrm` for WinRM. Values are case-insensitive and whitespace around cells is
ignored. Rows with fewer than two columns are skipped.

## Flags

| Flag | Default | Description |
| --- | --- | --- |
| `-server` | - | A single host/IP address. Use with exactly one of `-ssh` or `-winrm`. |
| `-servers` | - | Path to the host inventory CSV. Cannot be combined with `-server`, `-ssh`, or `-winrm`. |
| `-ssh` | `false` | Use SSH for a single host. |
| `-ssh-user` | `$SSH_USER` | SSH username. |
| `-ssh-pass` | `$SSH_PASS` | SSH password. |
| `-ssh-key` | `$SSH_PASS` | Path to an SSH private key. |
| `-winrm` | `false` | Use WinRM for a single host. |
| `-win-user` | `$WIN_USER` | WinRM username. |
| `-win-pass` | `$WIN_PASS` | WinRM password. |
| `-win-https` | `false` | Use HTTPS on port 5986 instead of HTTP on port 5985. |
| `-script` | - | Remote script path/prefix; `.sh` or `.ps1` is appended. |
| `-output` | `output.csv` | Path to the results CSV. |
| `-concurrency` | `10` | Maximum number of hosts processed at once. |
| `-timeout` | `60s` | Per-host script execution timeout (Go duration, such as `30s` or `2m`). |

SSH uses port 22. SSH authentication can use a password, a private key, or
both. WinRM requires a username and password. When using an inventory with
both operating systems, provide credentials for both protocols.

## Results

The output CSV has no header row. Each host produces five fields:

1. Host/IP
2. Protocol (`ssh` or `winrm`)
3. Exit code (`-1` when connection or execution fails)
4. Standard output
5. Standard error or error message

## Current implementation notes

- The `-script` value has `.sh` or `.ps1` appended and is invoked on the remote
  host. The tool does not upload or read a local script file, so the file must
  already be available at that path on each target.
- The default for `-ssh-key` currently reads from `SSH_PASS`, not `SSH_KEY`.
  Pass `-ssh-key` explicitly to avoid relying on that default.
- SSH host-key verification is disabled, and WinRM TLS certificate
  verification is disabled by the current clients. Use only on networks and
  hosts where this is acceptable.