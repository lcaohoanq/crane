# Crane development plan

## Linux CLI milestone

Build a local CLI for the existing Arch Linux and Omarchy playbook.
Keep package selection, detection and installation in Ansible.

1. Add a Go module, Cobra commands and a reproducible build target.
2. Bootstrap the existing virtual environment with init. Diagnose missing
   prerequisites and check playbook syntax with doctor.
3. Validate profile names and pass the selected profile to Ansible.
   Use check mode for plan and forward the terminal for apply.
4. Test both profiles, invalid input, process failures and the apply arguments
   with a fake runner. Verify the real playbook in check mode only.
5. Document CLI usage alongside the existing Make and Ansible workflows.

Acceptance requires a repeatable init, a successful doctor, both dry runs,
and passing Go tests.

## Follow-up milestones

- [x] v0.3 — Bubble Tea tool selection and preview
- [x] v0.4 — Catalog listing, search, installation and profile export
- [x] v0.5 — Package manager dispatch for pacman, APT and DNF
- [x] v0.6 — Inventory targeting for plan and apply

- [x] v0.7 — Fuzzy search and persistent selections while filtering
- [x] v0.8 — Fifteen registry entries and target-specific package names
- [x] v0.9 — CI, release archives and bootstrap script
- [x] v1.0 — Verify archive installation, SSH and repeatable package installation

## Verification

Tested the amd64 archive in a clean directory, including repeated bootstrap,
doctor and plan. Checked local profiles on Omarchy. Used isolated Ubuntu 24.04
and Fedora 44 SSH targets for fzf preview, installation and a second apply
with zero changes. ARM64 is cross-compiled. Non-root sudo over SSH and the
full catalog on non-Arch targets still need coverage.

## Platform roadmap

Crane 1.0 ships Linux binaries only. The proposed order is Windows first,
then macOS. Neither platform has a committed release date.

### Shared work

- [ ] Separate the Go CLI and picker from package installation. Keep the
  existing Ansible playbook and SSH inventory behavior for Linux.
- [ ] Keep profile names and `crane_selected` portable. Resolve each registry
  key to a verified identifier for the current platform. Show unsupported
  tools in the preview and reject them before making changes.
- [ ] Make `doctor` check only the prerequisites for the selected platform.
  Keep local catalog status, previews and actual installation consistent.

### Windows

- [ ] Add a native WinGet provider and a PowerShell bootstrap for `crane.exe`.
  Target local Windows installations without requiring WSL or Ansible.
- [ ] Verify exact package IDs, detect existing installations and report
  elevation, agreement and restart requirements before installation.
- [ ] Test from PowerShell on a clean Windows host, including paths with
  spaces, a missing WinGet installation and a second apply.

### macOS

- [ ] Add a Homebrew provider. Distinguish formulae from casks and detect
  Homebrew on Apple Silicon and Intel Macs.
- [ ] Test an existing user installation, missing Homebrew and unavailable
  packages. Verify the CLI and picker on both architectures before shipping.

### Release checks for each platform

Build native archives with checksums and installation instructions. On a
clean machine, run doctor, preview a shared profile without changing package
state, apply it and confirm a second apply makes no changes. Test cancellation
and installer failures. Keep Linux regression tests green. Remote Windows
and macOS provisioning are outside this initial scope.
