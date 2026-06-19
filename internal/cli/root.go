// Package cli builds the rt root command and wires in discovered plugins.
package cli

import (
	"github.com/spf13/cobra"

	"github.com/sushichan044/go-cli-sub-command-completion/internal/plugin"
	"github.com/sushichan044/go-cli-sub-command-completion/internal/version"
)

// NewRootCommand builds the rt command tree, registering every plugin found on
// PATH as a subcommand. Plugins are added on every invocation — including the
// hidden "__complete" requests — so completion delegation works without any
// extra setup.
func NewRootCommand() *cobra.Command {
	rootCmd := &cobra.Command{
		Use:           "rt",
		Short:         "rt CLI with pluggable rt-* subcommands",
		Version:       version.Get(),
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	registerPlugins(rootCmd, plugin.Discover())

	return rootCmd
}

func registerPlugins(rootCmd *cobra.Command, plugins []plugin.Plugin) {
	// help/completion are cobra built-ins added lazily, so they are not yet on
	// rootCmd.Commands() when plugins are registered; reserve them explicitly.
	reserved := map[string]struct{}{
		"help":       {},
		"completion": {},
	}

	for _, p := range plugins {
		if _, ok := reserved[p.Name]; ok {
			continue
		}
		if hasSubcommand(rootCmd, p.Name) {
			continue // an explicitly registered command wins over a plugin
		}
		rootCmd.AddCommand(plugin.NewCommand(p))
	}
}

func hasSubcommand(rootCmd *cobra.Command, name string) bool {
	for _, c := range rootCmd.Commands() {
		if c.Name() == name {
			return true
		}
	}
	return false
}
