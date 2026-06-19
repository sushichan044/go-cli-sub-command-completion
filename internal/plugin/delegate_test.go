package plugin_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sushichan044/go-cli-sub-command-completion/internal/plugin"
)

// writeFakePlugin creates an executable that prints body as its "__complete"
// response, so we can exercise the exec + parse path without building a binary.
func writeFakePlugin(t *testing.T, body string) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "rt-fake")
	// %b makes printf interpret the \t and \n escapes embedded in body.
	script := "#!/bin/sh\nprintf '%b' \"" + body + "\"\n"
	require.NoError(t, os.WriteFile(path, []byte(script), 0o755))
	return path
}

func TestDelegateCompletion(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		body           string
		wantCandidates []string
		wantDirective  cobra.ShellCompDirective
	}{
		{
			name:           "candidates with descriptions and directive",
			body:           "hello\\tSay hello\\nbye\\tSay goodbye\\n:4\\n",
			wantCandidates: []string{"hello\tSay hello", "bye\tSay goodbye"},
			wantDirective:  cobra.ShellCompDirectiveNoFileComp,
		},
		{
			name:           "only a directive means no candidates",
			body:           ":4\\n",
			wantCandidates: nil,
			wantDirective:  cobra.ShellCompDirectiveNoFileComp,
		},
		{
			name:           "missing directive line is an error",
			body:           "hello\\nbye\\n",
			wantCandidates: nil,
			wantDirective:  cobra.ShellCompDirectiveError,
		},
		{
			name:           "non-numeric directive is an error",
			body:           "hello\\n:abc\\n",
			wantCandidates: nil,
			wantDirective:  cobra.ShellCompDirectiveError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			binPath := writeFakePlugin(t, tt.body)

			candidates, directive := plugin.DelegateCompletion(context.Background(), binPath, nil, "")

			assert.Equal(t, tt.wantCandidates, candidates)
			assert.Equal(t, tt.wantDirective, directive)
		})
	}
}

func TestDelegateCompletionMissingBinaryIsError(t *testing.T) {
	t.Parallel()

	missing := filepath.Join(t.TempDir(), "rt-missing")

	_, directive := plugin.DelegateCompletion(context.Background(), missing, nil, "")

	assert.Equal(t, cobra.ShellCompDirectiveError, directive)
}

// TestPluginCommandCompletesViaRoot verifies that a plugin registered on a root
// command answers a "__complete" request by delegating to the plugin binary —
// the mechanism that lets rt's single completion script drive plugin completion.
func TestPluginCommandCompletesViaRoot(t *testing.T) {
	t.Parallel()

	binPath := writeFakePlugin(t, "hello\\tSay hello\\nbye\\tSay goodbye\\n:4\\n")
	rootCmd := &cobra.Command{Use: "rt"}
	rootCmd.AddCommand(plugin.NewCommand(plugin.Plugin{Name: "fake", BinPath: binPath}))

	out := new(strings.Builder)
	rootCmd.SetOut(out)
	rootCmd.SetArgs([]string{cobra.ShellCompRequestCmd, "fake", ""})
	require.NoError(t, rootCmd.Execute())

	assert.Contains(t, out.String(), "hello")
	assert.Contains(t, out.String(), "bye")
}
