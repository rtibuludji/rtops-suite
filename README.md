# rtops-suite

Go tools for operations and security automation, built for L2 support and
L2 cybersecurity work. Each tool lives in its own directory with its own
build and usage instructions.

## Tools

| Tool | Area | Status | Description |
|------|------|--------|-------------|
| [`rtremote-cmd`](./ops/rtremote-cmd/) | Operations | Released ([v0.2.0](https://github.com/rtibuludji/rtops-suite/releases/tag/rtremote-cmd%2Fv0.2.0)) | Runs scripts on remote Linux and Windows hosts over SSH or WinRM. |
| [`ioc-sweep`](./secops/ioc-sweep/) | Security | In development | Parses IoCs from advisories, refangs and classifies them, and queues them for sweeping in Trellix HX and QRadar. |

## Repository layout

- [`ops/`](./ops/): operations and support tools.
- [`secops/`](./secops/): defensive security tools.

## Quick start

Each tool is a separate Go module. For example, to build `rtremote-cmd`:

```bash
cd ops/rtremote-cmd
make all          # Linux and Windows binaries in .dist/
```

Prebuilt binaries and checksums are on the
[Releases](https://github.com/rtibuludji/rtops-suite/releases) page. See each
tool's README for usage.

## Requirements

- Go [1.27 or later]
- `make`

## Releases and versioning

Tools are versioned independently. Release tags are prefixed with the tool
name, for example `rtremote-cmd/v0.2.0`.

## Responsible use

These tools are intended only for systems you are authorized to support or
secure. Never commit credentials, hostnames, or real indicator data.

## License

MIT. See [LICENSE](./LICENSE).
