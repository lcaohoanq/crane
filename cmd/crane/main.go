package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"

	"github.com/spf13/cobra"
)

var version = "dev"

func main() {
	exe, err := os.Executable()
	if err == nil {
		root := filepath.Dir(filepath.Dir(exe))
		err = command(root).Execute()
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "crane:", err)
		var exit *exec.ExitError
		if errors.As(err, &exit) && exit.ExitCode() > 0 {
			os.Exit(exit.ExitCode())
		}
		os.Exit(1)
	}
}

func command(root string) *cobra.Command {
	cli := &cobra.Command{Use: "crane", Version: version, Short: "Manage development tools with Ansible", SilenceUsage: true, SilenceErrors: true}
	cli.CompletionOptions.DisableDefaultCmd = true
	cli.AddCommand(pickerCommand(root))
	addCatalogCommands(cli, root)
	cli.AddCommand(&cobra.Command{Use: "init", Short: "Set up the local Ansible environment", Args: cobra.NoArgs, RunE: func(c *cobra.Command, _ []string) error {
		return run(c, root, "make", "setup")
	}})
	cli.AddCommand(&cobra.Command{Use: "doctor", Short: "Check prerequisites and playbook syntax", Args: cobra.NoArgs, RunE: func(c *cobra.Command, _ []string) error {
		var issues []error
		manager := ""
		for _, name := range []string{"pacman", "apt-get", "dnf5", "dnf"} {
			if _, err := exec.LookPath(name); err == nil {
				manager = name
				break
			}
		}
		if manager == "" {
			issues = append(issues, errors.New("need pacman, apt or dnf"))
		} else {
			c.Println("OK", manager)
		}
		for _, name := range []string{"make", "uv", "sudo", filepath.Join(root, ".venv/bin/ansible-playbook")} {
			_, err := exec.LookPath(name)
			if err != nil {
				issues = append(issues, err)
				c.Println("MISSING", name)
			} else {
				c.Println("OK", name)
			}
		}
		if len(issues) > 0 {
			return fmt.Errorf("check prerequisites and run crane init for Ansible: %w", errors.Join(issues...))
		}
		return run(c, root, "make", "syntax")
	}})
	for _, op := range []struct{ name, help, flag string }{
		{"plan", "Preview changes without installing packages", "--check"},
		{"apply", "Install missing tools with a sudo prompt", "--ask-become-pass"},
	} {
		var profile, inventory, limit string
		sub := &cobra.Command{Use: op.name, Short: op.help, Args: cobra.NoArgs, RunE: func(c *cobra.Command, _ []string) error {
			if !profileName.MatchString(profile) {
				return fmt.Errorf("invalid profile %q", profile)
			}
			if _, err := os.Stat(filepath.Join(root, "profiles", profile+".yml")); err != nil {
				return fmt.Errorf("profile %q: %w", profile, err)
			}
			play := filepath.Join(root, ".venv/bin/ansible-playbook")
			if _, err := exec.LookPath(play); err != nil {
				return fmt.Errorf("run crane init first: %w", err)
			}
			args := []string{"-i", "localhost,", "site.yml", "-e", "crane_profile=" + profile, op.flag}
			if c.Flags().Changed("inventory") {
				if inventory == "" {
					return errors.New("inventory path cannot be empty")
				}
				path, err := filepath.Abs(inventory)
				if err != nil {
					return err
				}
				info, err := os.Stat(path)
				if err != nil {
					return err
				}
				if !info.Mode().IsRegular() {
					return errors.New("expected an inventory file")
				}
				args[1] = path
				args = append(args, "-e", "crane_remote=true")
				if c.Flags().Changed("limit") {
					if !profileName.MatchString(limit) {
						return errors.New("limit must be a single host alias or group name")
					}
					args = append(args, "--limit", limit)
				}
			} else if c.Flags().Changed("limit") {
				return errors.New("--limit requires --inventory")
			}
			return run(c, root, play, args...)
		}}
		sub.Flags().StringVarP(&inventory, "inventory", "i", "", "trusted Ansible inventory file (all hosts unless limited)")
		sub.Flags().StringVar(&limit, "limit", "", "restrict inventory to a host alias or group")
		sub.Flags().StringVarP(&profile, "profile", "p", "default", "profile in profiles/ (without .yml)")
		cli.AddCommand(sub)
	}
	return cli
}

var profileName = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

func run(c *cobra.Command, root, program string, args ...string) error {
	if _, err := os.Stat(filepath.Join(root, "site.yml")); err != nil {
		return fmt.Errorf("keep the binary in the Crane bin directory: %w", err)
	}
	proc := exec.CommandContext(c.Context(), program, args...)
	proc.Dir = root
	home := filepath.Join(root, ".ansible")
	proc.Env = append(proc.Environ(), "ANSIBLE_HOME="+home)
	if c.Flags().Changed("inventory") {
		proc.Env = append(proc.Env, "ANSIBLE_INVENTORY_ANY_UNPARSED_IS_FAILED=true", "ANSIBLE_HOST_PATTERN_MISMATCH=error")
	} else {
		// Ansible workers may have no controlling terminal for the AUR helper.
		tty, _ := os.Readlink("/proc/self/fd/0")
		proc.Env = append(proc.Env, "ANSIBLE_REMOTE_TEMP="+filepath.Join(home, "tmp"), "CRANE_TTY="+tty)
	}
	proc.Stdin = c.InOrStdin()
	proc.Stdout = c.OutOrStdout()
	proc.Stderr = c.ErrOrStderr()
	return proc.Run()
}
