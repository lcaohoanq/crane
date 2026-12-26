# Crane Go CLI milestone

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
and passing Go tests. Interactive selection and remote hosts are later work.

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
