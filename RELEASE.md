# Crane 1.0.0

Manage Linux development tools from a terminal picker or reusable YAML profiles.
The first stable release includes 15 registry entries, three profiles, local
previews and Ansible inventory support.

## Install

Download the Linux archive matching your CPU and checksums.txt from this
release. Use amd64 for x86_64 or arm64 for aarch64. With GNU Make, Bash,
uv and Python 3.12–3.14 available, run the following from the download
directory (replace amd64 with arm64 if needed).

```sh
sha256sum --check --ignore-missing checksums.txt
tar -xzf crane_1.0.0_linux_amd64.tar.gz
cd crane_1.0.0_linux_amd64
./install.sh
./bin/crane doctor
./bin/crane install --dry-run fzf
./bin/crane tui
```

Keep the extracted directory in place. The installer creates a local Ansible
environment and a symlink under ~/.local/bin. It refuses to replace an existing
command. Set CRANE_BIN_DIR to select a different location.

## Compatibility

The catalog assumes Arch Linux package names unless overridden. APT and DNF
require matching repositories and system Python bindings. Some tools may be
unavailable. Docker service activation and shell setup remain manual.

Verified on Omarchy in check mode and with fzf installation over SSH on
Ubuntu 24.04 and Fedora 44 containers. The arm64 binary is cross-compiled.
