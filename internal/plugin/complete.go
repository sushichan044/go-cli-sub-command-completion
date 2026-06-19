package plugin

import (
	"context"
	"os/exec"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
)

// DelegateCompletion forwards a completion request to a plugin binary and
// returns its results unchanged. Because both rt and the plugin use cobra, the
// plugin understands the same hidden "__complete" request command and emits the
// same wire format, so rt can pass candidates and the directive straight
// through without re-interpreting them.
func DelegateCompletion(
	ctx context.Context,
	binPath string,
	args []string,
	toComplete string,
) ([]string, cobra.ShellCompDirective) {
	// Mirror what cobra's own completion script sends: "__complete <args...> <toComplete>".
	cargs := []string{cobra.ShellCompRequestCmd}
	cargs = append(cargs, args...)
	cargs = append(cargs, toComplete)

	out, err := exec.CommandContext(ctx, binPath, cargs...).Output()
	if err != nil {
		return nil, cobra.ShellCompDirectiveError
	}

	return parseCompletionOutput(string(out))
}

// parseCompletionOutput parses the stdout of a cobra "__complete" invocation.
// The format is one candidate per line ("value\tdescription"), terminated by a
// final line ":<directive>" carrying the ShellCompDirective bitmask.
func parseCompletionOutput(out string) ([]string, cobra.ShellCompDirective) {
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	if len(lines) == 0 {
		return nil, cobra.ShellCompDirectiveError
	}

	directiveLine := lines[len(lines)-1]
	if !strings.HasPrefix(directiveLine, ":") {
		// No directive line means the plugin did not speak the protocol.
		return nil, cobra.ShellCompDirectiveError
	}

	directive, err := strconv.Atoi(strings.TrimPrefix(directiveLine, ":"))
	if err != nil {
		return nil, cobra.ShellCompDirectiveError
	}

	candidates := lines[:len(lines)-1]
	// A lone directive line (or a single empty line before it) means "no
	// candidates"; normalize to nil rather than an empty/[""] slice.
	if len(candidates) == 0 || (len(candidates) == 1 && candidates[0] == "") {
		return nil, cobra.ShellCompDirective(directive)
	}

	return candidates, cobra.ShellCompDirective(directive)
}
