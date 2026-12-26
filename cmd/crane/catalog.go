package main

import (
	"fmt"
	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"
	"strings"
)

func addCatalogCommands(cli *cobra.Command, root string) {
	var dry bool
	for _, spec := range []struct {
		use, help string
		args      cobra.PositionalArgs
	}{
		{"list", "List known tools and local status", cobra.NoArgs},
		{"search QUERY", "Find tools by name, package or executable", cobra.ExactArgs(1)},
		{"export", "Print installed registry tools as a YAML profile", cobra.NoArgs},
		{"install TOOL...", "Install named registry tools", cobra.MinimumNArgs(1)},
	} {
		sub := &cobra.Command{Use: spec.use, Short: spec.help, Args: spec.args, RunE: func(c *cobra.Command, args []string) error {
			db, err := load(root)
			if err != nil {
				return err
			}
			if c.Name() == "install" {
				for _, name := range args {
					if _, ok := db.Tools[name]; !ok {
						return fmt.Errorf("unknown tool %q, see crane list", name)
					}
				}
				return selected(c, root, args, dry)
			}
			var installed []string
			for _, name := range db.names {
				t := db.Tools[name]
				if c.Name() == "search" && !strings.Contains(strings.ToLower(name+" "+t.Package+" "+t.Executable), strings.ToLower(args[0])) {
					continue
				}
				status := "available"
				if t.installed() {
					status = "installed"
					installed = append(installed, name)
				}
				if t.Source == "aur" {
					status += " (AUR)"
				}
				if c.Name() != "export" {
					fmt.Fprintf(c.OutOrStdout(), "%-20s %s\n", name, status)
				}
			}
			if c.Name() == "export" {
				if len(installed) == 0 {
					return fmt.Errorf("no installed registry tools found")
				}
				return yaml.NewEncoder(c.OutOrStdout()).Encode(map[string][]string{"crane_selected": installed})
			}
			return nil
		}}
		if sub.Name() == "install" {
			sub.Flags().BoolVar(&dry, "dry-run", false, "preview without installing")
		}
		cli.AddCommand(sub)
	}
}
