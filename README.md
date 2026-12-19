# rtops-suite

Retlinx Operations Tool Suite is a collection of tools for L2 support
engineers and L2 cybersecurity work. It brings operational and defensive
security utilities together in one repository.

## Repository layout

- [`ops/`](./ops/) contains operations and support tools.
- [`ops/rtremote-cmd/`](./ops/rtremote-cmd/) contains `rtremote-cmd`, a Go utility for running scripts on remote Linux and Windows hosts over SSH or WinRM. See its [README](./ops/rtremote-cmd/README.md) for build and usage instructions.
- [`secops/`](./secops/) is for cybersecurity-focused tools.

Tools are organized into their own directories and may have separate build and
usage instructions. Use them only on systems you are authorized to support or
secure.
