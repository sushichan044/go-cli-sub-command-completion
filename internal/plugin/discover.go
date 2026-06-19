// Package plugin discovers and wires external rt-* plugin binaries into the rt
// command tree, including completion delegation back to each plugin binary.
package plugin

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Prefix is the naming convention for plugin binaries: a plugin named "greet"
// is provided by an executable named "rt-greet" on PATH.
const Prefix = "rt-"

// Plugin is a discovered external subcommand binary.
type Plugin struct {
	// Name is the subcommand name as seen under rt (the binary name with Prefix stripped).
	Name string
	// BinPath is the absolute or PATH-resolvable path to the plugin executable.
	BinPath string
}

// Discover scans the directories on PATH for executables named "rt-*" and
// returns one Plugin per unique name. On name collisions the entry from the
// earlier PATH directory wins, matching how the shell resolves executables.
func Discover() []Plugin {
	seen := make(map[string]struct{})
	var plugins []Plugin

	for _, dir := range filepath.SplitList(os.Getenv("PATH")) {
		if dir == "" {
			continue
		}

		entries, err := os.ReadDir(dir)
		if err != nil {
			continue // unreadable PATH entry: skip, mirroring shell behavior
		}

		for _, entry := range entries {
			name := entry.Name()
			if !strings.HasPrefix(name, Prefix) {
				continue
			}

			pluginName := strings.TrimPrefix(name, Prefix)
			if pluginName == "" {
				continue
			}
			if _, ok := seen[pluginName]; ok {
				continue // earlier PATH dir already provided this name
			}

			binPath := filepath.Join(dir, name)
			if !isExecutable(binPath, entry) {
				continue
			}

			seen[pluginName] = struct{}{}
			plugins = append(plugins, Plugin{Name: pluginName, BinPath: binPath})
		}
	}

	return plugins
}

func isExecutable(path string, entry fs.DirEntry) bool {
	info, err := entry.Info()
	if err != nil {
		return false
	}
	// Resolve symlinks (common for tools installed via package managers).
	if info.Mode()&fs.ModeSymlink != 0 {
		// Scanning PATH directories for plugin binaries is the whole point here,
		// so the path is expected to come from PATH rather than user input.
		info, err = os.Stat(path) //nolint:gosec // path is a PATH entry we intentionally probe
		if err != nil {
			return false
		}
	}
	return info.Mode().IsRegular() && info.Mode().Perm()&0o111 != 0
}
