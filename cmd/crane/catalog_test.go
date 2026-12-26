package main

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

func TestCatalog(t *testing.T) {
	root := t.TempDir()
	t.Setenv("PATH", root)
	for _, dir := range []string{"registry", ".venv/bin"} {
		if err := os.MkdirAll(root+"/"+dir, 0755); err != nil {
			t.Fatal(err)
		}
	}
	for f, body := range map[string]string{"site.yml": "", "registry/tools.yml": "crane_tools:\n  ripgrep: {package: ripgrep, executable: rg}\n  fzf: {package: fzf, executable: fzf}\n", "rg": "", ".venv/bin/ansible-playbook": "#!/bin/sh\necho \"$@\"\n"} {
		if err := os.WriteFile(root+"/"+f, []byte(body), 0755); err != nil {
			t.Fatal(err)
		}
	}
	for _, tc := range []struct {
		args, want string
		fail       bool
	}{
		{"list", "available", false}, {"search RG", "ripgrep", false}, {"export", "crane_selected:\n    - ripgrep\n", false},
		{"install --dry-run fzf", `{"crane_selected":["fzf"]} --check`, false}, {"install fzf bad", "", true},
	} {
		cli := command(root)
		cli.SetArgs(strings.Fields(tc.args))
		var buf bytes.Buffer
		cli.SetOut(&buf)
		err := cli.Execute()
		if (err != nil) != tc.fail || !strings.Contains(buf.String(), tc.want) || tc.fail && buf.Len() > 0 {
			t.Errorf("%s: %q %v", tc.args, buf.String(), err)
		}
	}
}

func TestRegistrySource(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(root+"/registry", 0755); err != nil {
		t.Fatal(err)
	}
	for _, source := range []string{"aur", "repo", "unknown"} {
		body := "crane_tools:\n  demo: {package: demo-bin, executable: demo, source: " + source + "}\n"
		if err := os.WriteFile(root+"/registry/tools.yml", []byte(body), 0644); err != nil {
			t.Fatal(err)
		}
		db, err := load(root)
		if source == "unknown" {
			if err == nil {
				t.Fatal("accepted unknown package source")
			}
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		cli := command(root)
		cli.SetArgs([]string{"search", "demo"})
		var buf bytes.Buffer
		cli.SetOut(&buf)
		if err := cli.Execute(); err != nil {
			t.Fatal(err)
		}
		for _, output := range []string{buf.String(), (picker{db: db, height: 10}).View()} {
			if strings.Contains(output, "(AUR)") != (source == "aur") {
				t.Errorf("incorrect label for %s: %q", source, output)
			}
		}
	}
}
