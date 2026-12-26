#!/usr/bin/env bash
# Exercise the package role with a simulated Arch host and a recording helper.
set -euo pipefail
cd "$(dirname "$0")/.."
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
export ANSIBLE_HOME="$PWD/.ansible" ANSIBLE_REMOTE_TEMP="$tmp/work"
export ANSIBLE_ROLES_PATH="$PWD/roles" PATH="$tmp:$PATH"
cat > "$tmp/yay" <<'HELPER'
#!/bin/sh
set -eu
# sudo opens the controlling terminal even when stdin is redirected.
sh -c 'test -t 1 && test -t 2 && test -t 3 3<>/dev/tty' </dev/null
echo "$*" >> "$0.log"
HELPER
chmod +x "$tmp/yay"
cat > "$tmp/test.yml" <<'PLAY'
- hosts: localhost
  connection: local
  gather_facts: false
  vars:
    ansible_python_interpreter: "{{ ansible_playbook_python }}"
    ansible_facts:
      pkg_mgr: "{{ manager | default('pacman') }}"
    crane_selected: [demo, existing, alias]
    crane_tools:
      demo: {package: demo-bin, executable: crane-test-missing, source: aur}
      alias: {package: demo-bin, executable: crane-test-alias, source: aur}
      existing: {package: skip-me, executable: sh, source: aur}
  roles: [packages]
PLAY
export TEST_PLAY="$tmp/test.yml"
play=(.venv/bin/ansible-playbook -i localhost, "$TEST_PLAY")
"${play[@]}" --check > "$tmp/plan"
grep -F '"aur: demo-bin"' "$tmp/plan"
test ! -e "$tmp/yay.log"
if "${play[@]}" --check -e manager=apt > "$tmp/unsupported"; then
    exit 1
fi
grep -q 'AUR packages require an Arch target' "$tmp/unsupported"
script -qec 'export CRANE_TTY=$(tty); .venv/bin/ansible-playbook -i localhost, "$TEST_PLAY"' /dev/null
test "$(cat "$tmp/yay.log")" = '-S --aur --needed demo-bin'
