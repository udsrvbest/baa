package commands

import (
	"github.com/spf13/cobra"
)

func Root() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "baa [category] [category]",
		Short: "baa - categorize input from stdin",
		Long:  "baa - categorize input from stdin",
		Args:  cobra.ArbitraryArgs,
	}
	cmd.AddCommand(categorizeCommand())
	return cmd
}
