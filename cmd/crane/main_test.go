package main

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestCommands(t *testing.T) {
	root := t.TempDir()
	for _, path := range []string{"hosts.ini", "site.yml", "profiles/default.yml", "profiles/minimal.yml", ".venv/bin/ansible-playbook", "make"} {
		full := filepath.Join(root, path)
		if err := os.MkdirAll(filepath.Dir(full), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte("#!/bin/sh\necho \"$@\"\nexit \"${FAKE_EXIT:-0}\"\n"), 0755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", root)
	for _, tc := range []struct {
		args []string
		want string
		fail bool
	}{
		{[]string{"init"}, "setup\n", false},
		{[]string{"plan"}, "-i localhost, site.yml -e crane_profile=default --check\n", false},
		{[]string{"apply", "-p", "minimal"}, "-i localhost, site.yml -e crane_profile=minimal --ask-become-pass\n", false},
		{[]string{"plan", "--profile", "../default"}, "", true},
		{[]string{"apply", "--profile", "unknown"}, "", true},
		{[]string{"plan", "--limit", "dev"}, "", true},
		{[]string{"apply", "-i", ""}, "", true},
		{[]string{"plan", "-i", root + "/hosts.ini", "--limit", "dev"}, "-i " + root + "/hosts.ini site.yml -e crane_profile=default --check -e crane_remote=true --limit dev\n", false},
		{[]string{"apply", "unexpected"}, "", true},
	} {
		cli := command(root)
		var out bytes.Buffer
		cli.SetOut(&out)
		cli.SetArgs(tc.args)
		err := cli.Execute()
		if (err != nil) != tc.fail || out.String() != tc.want {
			t.Errorf("%v: output %q, error %v", tc.args, out.String(), err)
		}
	}
	t.Setenv("FAKE_EXIT", "7")
	cli := command(root)
	cli.SetArgs([]string{"plan"})
	var status *exec.ExitError
	if err := cli.Execute(); !errors.As(err, &status) || status.ExitCode() != 7 {
		t.Fatalf("expected exit 7, got %v", err)
	}
}
