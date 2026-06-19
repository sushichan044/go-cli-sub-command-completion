// Command rt-greet is an example rt plugin. It is a self-contained cobra
// application; rt delegates both execution and completion to it.
package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

func main() {
	if err := newRootCommand().Execute(); err != nil {
		os.Exit(1)
	}
}

func newRootCommand() *cobra.Command {
	rootCmd := &cobra.Command{
		Use:           "rt-greet",
		Short:         "Example rt plugin that greets",
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	// In the rt plugin model the only completion script is rt's own, so the
	// plugin must not offer its own "completion" command — otherwise it leaks
	// into `rt greet <TAB>`. This only removes the user-facing command; the
	// hidden "__complete" machinery rt delegates to is unaffected.
	rootCmd.CompletionOptions.DisableDefaultCmd = true
	rootCmd.AddCommand(newHelloCommand(), newByeCommand())
	return rootCmd
}

func newHelloCommand() *cobra.Command {
	greetings := map[string]string{
		"en": "Hello",
		"ja": "こんにちは",
		"fr": "Bonjour",
	}

	var lang string

	cmd := &cobra.Command{
		Use:   "hello [name]",
		Short: "Say hello",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			greeting, ok := greetings[lang]
			if !ok {
				return fmt.Errorf("unknown lang %q", lang)
			}
			name := "world"
			if len(args) == 1 {
				name = args[0]
			}
			fmt.Fprintf(cmd.OutOrStdout(), "%s, %s!\n", greeting, name)
			return nil
		},
	}

	cmd.Flags().StringVar(&lang, "lang", "en", "greeting language")
	_ = cmd.RegisterFlagCompletionFunc(
		"lang",
		func(_ *cobra.Command, _ []string, _ string) ([]string, cobra.ShellCompDirective) {
			var langs []string
			for code := range greetings {
				langs = append(langs, code)
			}
			return langs, cobra.ShellCompDirectiveNoFileComp
		},
	)

	return cmd
}

func newByeCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "bye",
		Short: "Say goodbye",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			fmt.Fprintln(cmd.OutOrStdout(), "Goodbye!")
			return nil
		},
	}
}
