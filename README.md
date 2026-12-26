# Crane

Set up local development tools on Linux with Ansible.
Crane installs missing packages from configured package repositories.
It leaves services, accounts, shell configuration and existing versions alone.

## Install from a release

Download the [Linux release](https://github.com/lcaohoanq/crane/releases/latest)
and follow its checksum and install steps. Go is only needed for source builds.
The installer links the extracted binary into `~/.local/bin`. Keep its directory
in place. If another program already uses the name crane, run
`CRANE_BIN_DIR="$HOME/.local/crane/bin" ./install.sh` and use that path.

Try `crane tui` to browse the registry or `crane plan -p terminal` to
preview Git, fzf, jq, ripgrep and tmux. Only apply after reviewing the plan.

## Build from source

On a supported Linux host, install Go 1.23+, GNU Make, uv and Python
3.12–3.14. Build from the repository root as a regular user.

```sh
make build
./bin/crane init
./bin/crane doctor
./bin/crane plan
./bin/crane plan --profile minimal
./bin/crane apply --profile minimal
```

Review the plan before applying the same profile. Applying a profile or installing tools prompts for
sudo. Keep the executable in this checkout's bin directory so it can locate
the playbook and virtual environment. You can symlink it into your PATH.
Run `make test-cli` for isolated command tests, including a simulated apply.
See [the implementation plan](PLAN.md) for scope and acceptance checks.

## Make workflow

Run from this directory as your regular user with Python 3.12–3.14,
uv, GNU Make and a supported package manager available. Applying changes requires sudo.

```sh
make setup                 # Create .venv with Ansible and community.general
make plan                  # Preview the default profile without sudo
make plan PROFILE=minimal  # Preview just fzf and lazygit
make apply                 # Apply the default profile with a sudo prompt
make test                  # Syntax check and preview both profiles
```

The default profile includes lazygit, lazydocker, fzf, tailscale and atuin.
Crane checks the invoking user's PATH before requesting packages. An existing
executable, including a user-installed one, satisfies the profile. A missing
executable from an already installed package may require a PATH fix.
Removing a tool from a profile never uninstalls it.

## Add a tool

Add an entry under `crane_tools` in `registry/tools.yml` using a trusted
package name and the executable it provides.

```yaml
  tree: { package: tree, executable: tree }
```

Add `- tree` under `crane_selected` in a profile. To make a new profile,
copy `profiles/minimal.yml` to `profiles/work.yml`, edit the list and run
`make plan PROFILE=work` before `make apply PROFILE=work`.

## Run Ansible directly

```sh
.venv/bin/ansible-playbook -i localhost, site.yml --check -e crane_profile=minimal
```

The playbook defaults to localhost. Review registry and role changes before
applying them. Only the package installation task requests elevated privileges.

## Interactive selection

Run `./bin/crane tui`. Move with arrows or j/k, toggle tools with Space,
then press Enter for a preview or a to apply. Press q or Esc to cancel.
Press `/` to filter by letters in order, Enter to finish filtering and Esc to clear. Hidden selections are preserved. The selection only applies to this run.

## Catalog

```sh
./bin/crane list
./bin/crane search git
./bin/crane install --dry-run fzf lazygit
./bin/crane install fzf lazygit
./bin/crane export > profiles/workstation.yml
./bin/crane plan -p workstation
```

Export includes only registry executables found on the local PATH.
Use a fresh filename to avoid overwriting an existing profile.

## Linux targets

Arch and Omarchy use pacman. Debian and Ubuntu use APT with python3-apt.
Fedora uses DNF with the corresponding system Python bindings. APT and DNF
support is experimental. Use `overrides: {apt: docker.io}` to customize a package by manager. Packages must
exist in configured repositories. Crane never adds third-party repositories.
Start with `crane install --dry-run fzf` on a new platform.

## Inventory mode

Use a trusted Ansible inventory file with SSH keys and Python on each Linux
target. Without `--limit`, Crane targets **every host in the inventory**.
Use a single group name or host alias (letters, digits, underscores, hyphens).
Package detection runs on each target. Apply prompts for a shared sudo password.

```ini
[dev]
builder ansible_host=192.0.2.10 ansible_user=developer
```

```sh
./bin/crane plan -i hosts.ini --limit dev -p minimal
./bin/crane apply -i hosts.ini --limit dev -p minimal
```

Only plan and apply accept inventory flags. The TUI and catalog remain local.
