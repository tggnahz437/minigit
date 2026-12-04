package root

import (
	"github.com/tggnahz437/minigit/internal/cmd/version"

	"github.com/spf13/cobra"
)

func New() *cobra.Command {
	cmd := &cobra.Command{
		Use:          "minigit",
		Short:        "An educational implementation of Git",
		Long:         "MiniGit is a lightweight version control system written in Go to explore Git's internal mechanisms",
		SilenceUsage: true,
	}

	cmd.AddCommand(version.New())

	return cmd
}
