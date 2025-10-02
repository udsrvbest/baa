package main

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"runtime/debug"
	"strings"

	b "baa/baml_client"

	"github.com/spf13/cobra"
	"github.com/spf13/cobra/doc"
)

const shortCommitLength = 7

var (
	Version    = "0.0.1"
	CommitSHA  = ""
	CommitDate = ""

	rootCmd = &cobra.Command{
		Use:   "baa [category] [category]",
		Short: "baa - categorize input from stdin",
		Long:  "baa - categorize input from stdin",
		Run:   executeDefault,
		Args:  cobra.ArbitraryArgs,
	}
)

func executeDefault(cmd *cobra.Command, args []string) {
	err := readFromStdin(categorize, args)
	if err != nil {
		log.Fatalf("Error reading from stdin: %v", err)
	}
}

func readFromStdin(fn func(string, *b.TypeBuilder), args []string) error {
	reader := bufio.NewReader(os.Stdin)
	for {
		line, err := reader.ReadString('\n')
		line = strings.TrimSpace(line)
		if err == io.EOF && line == "" {
			break
		}
		if err != nil && err != io.EOF {
			return err
		}
		tb, err := buildCategory(args)
		fn(line, tb)
		if err == io.EOF {
			break
		}
	}
	return nil
}

func categorize(input string, tb *b.TypeBuilder) {
	ctx := context.Background()
	category, _ := b.Categorize(ctx, input, b.WithTypeBuilder(tb))
	if category != "" {
		fmt.Printf("%v:%v\n", input, category)
	}
}

func buildCategory(items []string) (*b.TypeBuilder, error) {
	tb, err := b.NewTypeBuilder()
	if err != nil {
		return nil, err
	}

	category, err := tb.Category()
	if err != nil {
		return nil, err
	}
	for _, item := range items {
		_, err := category.AddValue(item)
		if err != nil {
			return nil, err
		}
	}
	return tb, nil
}

func main() {
	configureVersion()
	rootCmd.AddCommand(newCompletionCmd())
	rootCmd.AddCommand(newManCmd())

	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		os.Exit(1)
	}
}

func configureVersion() {
	if Version == "" {
		if info, ok := debug.ReadBuildInfo(); ok && info.Main.Sum != "" {
			Version = info.Main.Version
		} else {
			Version = "dev"
		}
	}
	rootCmd.Version = Version

	if len(CommitSHA) >= shortCommitLength {
		template := rootCmd.VersionTemplate()
		if template == "" {
			template = "{{.Version}}\n"
		}
		template = strings.TrimSuffix(template, "\n") + fmt.Sprintf(" (%s)\n", CommitSHA[:shortCommitLength])
		rootCmd.SetVersionTemplate(template)
	}
}

func newCompletionCmd() *cobra.Command {
	valid := []string{"bash", "zsh", "fish"}
	cmd := &cobra.Command{
		Use:       "completion [shell]",
		Short:     "Generate a shell completion script",
		ValidArgs: valid,
		Args:      cobra.ExactValidArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			switch args[0] {
			case "bash":
				return rootCmd.GenBashCompletion(cmd.OutOrStdout())
			case "zsh":
				return rootCmd.GenZshCompletion(cmd.OutOrStdout())
			case "fish":
				return rootCmd.GenFishCompletion(cmd.OutOrStdout(), true)
			default:
				return fmt.Errorf("unsupported shell: %s", args[0])
			}
		},
	}
	cmd.Hidden = true
	return cmd
}

func newManCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "man",
		Short: "Generate the manual page (man 1)",
		RunE: func(cmd *cobra.Command, _ []string) error {
			header := &doc.GenManHeader{
				Title:   strings.ToUpper(rootCmd.Name()),
				Section: "1",
			}
			var buf bytes.Buffer
			if err := doc.GenMan(rootCmd, header, &buf); err != nil {
				return err
			}
			_, err := io.Copy(cmd.OutOrStdout(), &buf)
			return err
		},
	}
}
