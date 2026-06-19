package plugin

import (
	"errors"
	"fmt"
	"os"
	"os/exec"

	"github.com/spf13/cobra"
)

// NewCommand builds a placeholder cobra command that represents a plugin under
// rt. It forwards both execution and shell completion to the plugin binary.
func NewCommand(p Plugin) *cobra.Command {
	return &cobra.Command{
		Use:   p.Name,
		Short: fmt.Sprintf("Plugin provided by %s", Prefix+p.Name),
		// Forward every token (including flags and nested subcommands) to the
		// plugin instead of letting rt parse them. This is what makes the
		// plugin's own flags and subcommands reachable through rt.
		DisableFlagParsing: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			return run(cmd, p.BinPath, args)
		},
		ValidArgsFunction: func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
			return DelegateCompletion(cmd.Context(), p.BinPath, args, toComplete)
		},
	}
}

func run(cmd *cobra.Command, binPath string, args []string) error {
	c := exec.CommandContext(cmd.Context(), binPath, args...)
	c.Stdin = cmd.InOrStdin()
	c.Stdout = cmd.OutOrStdout()
	c.Stderr = cmd.ErrOrStderr()

	if err := c.Run(); err != nil {
		// Preserve the plugin's exit code so rt is transparent to callers.
		if exitErr, ok := errors.AsType[*exec.ExitError](err); ok {
			os.Exit(exitErr.ExitCode())
		}
		return fmt.Errorf("running plugin %q: %w", binPath, err)
	}
	return nil
}
