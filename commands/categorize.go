package commands

import (
	_ "baa/internal/config"
)

import (
	b "baa/baml_client"
	"baa/internal/categorize"
	"baa/internal/io"
	"context"
	"fmt"
	"github.com/spf13/cobra"
	"os"
)

func categorizeCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "categorize [categories...]",
		Short: "Categorize stdin input using specified categories",
		Long: `Categorize content from stdin using the provided list of categories.

Requires ANTHROPIC_API_KEY environment variable to be set.

Categories are space-separated arguments. Use underscores (_) or hyphens (-)
instead of spaces in category names (e.g., "tech_news" or "tech-news").

Example:
  export ANTHROPIC_API_KEY=your_api_key
  echo "Mariners win the world series" | baa categorize sports technology finance
  cat input.txt | baa categorize urgent not-urgent`,
		Args: cobra.MinimumNArgs(1),
		PreRunE: func(cmd *cobra.Command, args []string) error {
			if os.Getenv("ANTHROPIC_API_KEY") == "" {
				return fmt.Errorf("ANTHROPIC_API_KEY environment variable is required")
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			tb, err := categorize.BuildCategories(args)
			if err != nil {
				return err
			}
			ctx := context.Background()
			types := b.WithTypeBuilder(tb)
			return io.ProcessStdin(func(line string) error {
				result, err := b.Categorize(ctx, line, types)
				if err != nil {
					return err
				}
				fmt.Println(result)
				return nil
			})
		},
	}
	return cmd
}
