// Command rt is a CLI whose subcommands can be provided by external rt-*
// binaries discovered on PATH. A single completion script (rt's own) drives
// completion for every plugin by delegating to each plugin binary.
package main

import (
	"os"

	"github.com/sushichan044/go-cli-sub-command-completion/internal/cli"
)

func main() {
	if err := cli.NewRootCommand().Execute(); err != nil {
		os.Exit(1)
	}
}
