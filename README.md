<h1 align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/banner-dark.webp">
    <img src="assets/banner.webp" width="100%" alt="Crane installs missing development tools on Linux. A gantry lowers a package toward a terminal.">
  </picture>
</h1>

**Pick the tools you want, preview what’s missing, and reuse the same YAML profile on another Linux machine.**

[Install](#install) · [Choose tools](#choose-tools) · [Profiles](#profiles) · [Remote hosts](#remote-hosts) · [Platform roadmap](PLAN.md#platform-roadmap)

Crane checks each executable on the target’s `PATH`. If you already installed
Atuin in your home directory and your shell can find it, Crane skips it.
Otherwise, Ansible checks the package manager and installs missing packages
when you apply the plan.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="assets/workflow-dark.webp">
  <img src="assets/workflow.webp" width="100%" alt="For each selected tool, keep the executable found on PATH or check its package status if the executable is missing.">
</picture>

## Install

[Download Crane for Linux](https://github.com/lcaohoanq/crane/releases/latest).
Choose **amd64** for x86_64 or **arm64** for aarch64. Download `checksums.txt`
from the same release. You’ll need Bash, GNU Make, uv, Python 3.12–3.14 and
a supported package manager. Applying changes requires sudo.

For v1.0.0 on x86_64, run these commands in the download directory.
On aarch64, replace `amd64` with `arm64`. Continue only if the archive reports `OK`.

```sh
grep ' crane_1.0.0_linux_amd64.tar.gz$' checksums.txt | sha256sum --check
```

```sh
tar -xzf crane_1.0.0_linux_amd64.tar.gz
cd crane_1.0.0_linux_amd64
./install.sh
./bin/crane doctor
./bin/crane install --dry-run fzf
```

Keep the extracted directory in place. The installer creates a local Ansible
environment and links `crane` into `~/.local/bin`. Add that directory to
`PATH` or use `./bin/crane` from the extracted directory. If the name is
taken, choose another location with `CRANE_BIN_DIR="$HOME/.local/crane/bin" ./install.sh`.

### Platform support

| Platform | Package manager | Status |
| --- | --- | --- |
| Arch Linux, Omarchy | pacman | Primary Linux target |
| Debian, Ubuntu | APT | Experimental. Requires `python3-apt` |
| Fedora | DNF | Experimental. Requires matching Python bindings |
| Windows | WinGet | Planned |
| macOS | Homebrew | Planned |

Crane uses configured repositories by default. Arch users can also [select AUR packages](#aur-packages). Package availability varies by distribution.
The [platform roadmap](PLAN.md#platform-roadmap) describes the proposed native
Windows and macOS providers. **Current releases run on Linux only.**

## Choose tools

```sh
crane tui
```

Move with the arrow keys or `j` and `k`. Press Space to select tools.
Use `/` to filter by letters in order, then Enter to finish filtering.
Esc clears the filter. **Hidden selections stay selected.** Press Enter
to preview, `a` to apply, or `q` to quit. Selections last for one run.

For a repeatable command, use the [catalog](registry/tools.yml) directly.

```sh
crane list
crane search git
crane install --dry-run fzf lazygit
crane install fzf lazygit
```

## Profiles

| Profile | Tools |
| --- | --- |
| [minimal](profiles/minimal.yml) | fzf, lazygit |
| [terminal](profiles/terminal.yml) | Git, fzf, jq, ripgrep, tmux |
| [default](profiles/default.yml) | lazygit, lazydocker, fzf, Tailscale, Atuin |

```sh
crane plan -p terminal
crane apply -p terminal
```

Review the plan before applying it. Omitting `-p` selects `default`.
Removing a tool from a profile leaves the installed software in place.
Crane doesn’t configure shell integrations, log into accounts or start services itself.

To capture the catalog tools available on your local `PATH`, run the following
from the Crane directory. Use a fresh filename to avoid overwriting a profile.

```sh
crane export > profiles/workstation.yml
crane plan -p workstation
```

<details>
<summary>Add a tool to the registry</summary>

Add a trusted package under `crane_tools` in `registry/tools.yml`.

```yaml
  tree: { package: tree, executable: tree }
```

For manager-specific names, see Docker’s `overrides` in the registry.
Create `profiles/work.yml` with the following contents.

```yaml
crane_selected:
  - tree
  - fzf
```

Preview it with `crane plan -p work`. If a package is installed but its
executable is missing from `PATH`, check your shell configuration.

</details>

## AUR packages

For tools from the Arch User Repository, add `source: aur` under
`crane_tools` in `registry/tools.yml`. The included Google Chrome entry uses
Omarchy’s repository. On Arch systems where `pacman -Si google-chrome`
cannot find Chrome, replace that entry with the following line.

```yaml
  google-chrome: { package: google-chrome, executable: google-chrome-stable, source: aur }
```

An omitted source and `source: repo` both use the configured repositories.

```sh
crane install --dry-run google-chrome
crane install google-chrome
```

Crane skips executables already on PATH. Missing AUR tools require a
non-root user on Arch with `yay` or `paru` installed. Crane prefers `yay`.
Preview checks prerequisites without downloading or building packages.
Apply installs repository packages first, then runs the helper with
`--aur --needed`. Local installs require a terminal for review and may
prompt for sudo again.

**AUR build scripts run as your user.** Review the PKGBUILD and related
files before applying. Remote installs pass `--noconfirm` and require
noninteractive sudo for the helper. Ansible's become password is not
passed to the helper.

## Remote hosts

Only `plan` and `apply` accept an Ansible inventory. **Without `--limit`,
Crane targets every host in the inventory.** The picker and catalog run locally.

<details>
<summary>Preview and apply a profile to one SSH group</summary>

Use a trusted inventory and configure SSH keys and Python on each Linux target.
Save this example as `hosts.ini` and replace the example address and user.

```ini
[dev]
builder ansible_host=192.0.2.10 ansible_user=developer
```

```sh
crane plan -i hosts.ini --limit dev -p minimal
crane apply -i hosts.ini --limit dev -p minimal
```

Use a single group or host alias with letters, digits, underscores or hyphens.
Apply prompts for a shared sudo password. Crane checks tools on each target.

</details>

## Build from source

With Go 1.23+ and the [runtime prerequisites](#install), run these commands
from the repository root as your regular user.

```sh
make build
./bin/crane init
./bin/crane doctor
./bin/crane plan
```

<details>
<summary>Make targets, tests and direct Ansible usage</summary>

```sh
make setup
make plan PROFILE=minimal
make apply PROFILE=minimal
make test-cli
make test
```

The Go tests simulate installation. The Ansible tests check syntax and
preview the default and minimal profiles. To preview one profile directly, run

```sh
.venv/bin/ansible-playbook -i localhost, site.yml --check -e crane_profile=minimal
```

Review registry and role changes before applying them. Only package installation
requests elevated privileges.

</details>
