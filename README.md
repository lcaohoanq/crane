# Crane

Set up local development tools on Arch Linux and Omarchy with Ansible.
Crane installs missing packages from configured pacman repositories.
It leaves services, accounts, shell configuration and existing versions alone.

## Quick start

Run from this directory as your regular user with Python 3.12–3.14,
uv, GNU Make and pacman available. Applying changes requires sudo.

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
  ripgrep: { package: ripgrep, executable: rg }
```

Add `- ripgrep` under `crane_selected` in a profile. To make a new profile,
copy `profiles/minimal.yml` to `profiles/work.yml`, edit the list and run
`make plan PROFILE=work` before `make apply PROFILE=work`.

## Run Ansible directly

```sh
.venv/bin/ansible-playbook -i localhost, site.yml --check -e crane_profile=minimal
```

The playbook targets localhost only. Review registry and role changes before
applying them. Only the pacman task requests elevated privileges.
