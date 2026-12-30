# rtremote-cmd

Run one script across many Linux and Windows hosts and collect the results in
a CSV file.

`rtremote-cmd` is a Go command-line tool for running a script against one or
more remote hosts over SSH (Linux) or WinRM (Windows). It writes one result
row per host to a CSV file.

## Requirements

- Go 1.27 or later to build or run from source.
- SSH access to Linux hosts, or WinRM configured and reachable on Windows
  hosts.
- Credentials for each protocol used.
- Bash on Linux targets and PowerShell on Windows targets.

## Download and verify

Prebuilt Linux and Windows (amd64) binaries are on the
[Releases page](https://github.com/rtibuludji/rtops-suite/releases/tag/rtremote-cmd%2Fv0.2.0).
Verify a download with:

```sh
sha256sum -c SHA256SUMS --ignore-missing
```

## Build

From this directory, use the Makefile to build both Linux and Windows
amd64 binaries:

```sh
make all
```

The binaries are written to `.dist/`:

- `.dist/rtremote-cmd-linux-amd64`
- `.dist/rtremote-cmd-windows-amd64.exe`

To build only one platform:

```sh
make linux
make windows
```

`make clean` removes the `.dist/` directory. The build embeds the version and
the short Git commit hash when available. The Makefile requires Go and GNU
Make.

To build a native binary directly with Go instead:

```sh
go build -o rtremote-cmd ./cmd/rtremote-cmd
```

## Usage

The executable is organized into subcommands:

```sh
rtremote-cmd exec [flags]
rtremote-cmd version
```

Use `-v` before the subcommand to enable debug logging:

```sh
rtremote-cmd -v exec [flags]
```

Choose either one target or a CSV inventory.

### Single target

Specify exactly one of `-ssh` or `-winrm`:

```sh
./rtremote-cmd exec -target 192.0.2.10 -ssh \
  -script ./check.sh -output results.csv
```

```sh
./rtremote-cmd exec -target 192.0.2.20 -winrm \
  -script ./check.ps1 -output results.csv
```

### CSV inventory

Do not pass `-ssh` or `-winrm` with `-targets`; the protocol is selected per
row:

```sh
./rtremote-cmd exec -targets servers.csv \
  -script ./check -output results.csv
```

The inventory CSV has the host/IP in the first column and the protocol in the
second. The optional first row may be a header whose first cell is `ip` or
`host`.

```csv
ip,os
192.0.2.10,linux
192.0.2.20,windows
```

Accepted protocol values are `linux` or `ssh` for SSH, and `windows` or `winrm`
for WinRM. Values are case-insensitive and surrounding whitespace is ignored.
Rows with fewer than two columns are skipped.

## Flags

| Flag | Default | Description |
| --- | --- | --- |
| `-target` | - | A single host/IP address. Cannot be combined with `-targets`. |
| `-targets` | - | Path to a host inventory CSV. Protocol is read from each row. |
| `-ssh` | `false` | Use SSH for `-target`. Cannot be used with `-targets`. |
| `-winrm` | `false` | Use WinRM for `-target`. Cannot be used with `-targets`. |
| `-creds` | `credentials.json` | Path to a JSON credentials file. |
| `-script` | - | Required path to the local script file to upload and execute. |
| `-output` | `output.csv` | Path to the results CSV. |

You must specify exactly one of `-target` or `-targets`. A single target must
also specify exactly one protocol.

## Credentials

Credentials are loaded in this order:

1. The JSON credentials file selected by `-creds`.
2. The supported environment variables.
3. Interactive terminal prompts for values still missing.

Example `credentials.json` (placeholder values only):

```json
{
  "ssh": {
    "username": "admin",
    "private_key": "/home/admin/.ssh/id_ed25519",
    "passphrase": "",
    "port": 22
  },
  "winrm": {
    "username": "CONTOSO\\admin",
    "password": "change-me",
    "port": 5986,
    "tls": true,
    "insecure": false,
    "ca_cert": "/path/to/ca.pem"
  }
}
```

Supported environment variables:

| Variable | Credential |
| --- | --- |
| `RTREMOTE_CMD_SSH_USER` | SSH username |
| `RTREMOTE_CMD_SSH_PASS` | SSH password |
| `RTREMOTE_CMD_SSH_KEY` | SSH private-key path |
| `RTREMOTE_CMD_SSH_PASSPHRASE` | SSH private-key passphrase |
| `RTREMOTE_CMD_WINRM_USER` | WinRM username |
| `RTREMOTE_CMD_WINRM_PASS` | WinRM password |

Environment variables fill only values absent from the credentials JSON.
Missing credentials are requested interactively when stdin is a terminal.
Non-interactive execution requires all required credentials to be present in
the JSON file or environment.

The SSH port defaults to 22. WinRM defaults to port 5985 for HTTP and 5986
for HTTPS. Set `winrm.insecure: true` to disable WinRM certificate
verification, or set `winrm.ca_cert` to the path of a CA certificate. `insecure`
and `ca_cert` cannot be used together. WinRM HTTP and HTTPS settings are
controlled by the JSON credentials.

## Results

The output CSV has no header row. Each host produces five fields:

1. Host/IP
2. Protocol (`ssh` or `winrm`)
3. Exit code (`-1` when connection or execution fails)
4. Standard output
5. Standard error or error message

Standard output and standard error are trimmed of surrounding whitespace.
CSV quoting is handled automatically.

Example (illustrative):

```csv
192.0.2.10,ssh,0,"up 12 days",""
192.0.2.20,winrm,-1,"","connection refused"
```

## Security considerations

- **SSH host keys are not verified** in this version. Connections are open to
  man-in-the-middle attacks, so use the tool only on trusted networks.
- **Credentials:** prefer a key file or environment variables. If you use
  `credentials.json`, restrict it with `chmod 600` and never commit it.
- **WinRM certificates:** `winrm.insecure` disables certificate checks. Use
  `ca_cert` where possible.
- **Output:** the results CSV may contain sensitive command output. Store it
  with restricted permissions and delete it when no longer needed.
- Use this tool only on systems you are authorized to administer.

## Implementation notes and limitations

- `-script` is always a local file path. Its content is sent to SSH targets
  through `bash -s` and to WinRM targets as a temporary PowerShell `.ps1`
  file.
- The remote PowerShell script is removed after execution.
- A maximum of 10 hosts are processed concurrently.
- Each host execution has a fixed 120-second context timeout.
- There is no retry on failure and no privilege escalation; scripts run as the
  authenticated user.

## License

MIT. See the [LICENSE](../../LICENSE) in the repository root.