package version

import (
	"fmt"

	"github.com/spf13/cobra"
)

const versionNumber = "v0.1.0"

type options struct {
	short bool
}

func New() *cobra.Command {
	o := &options{} // init struct options with zero value
	cmd := &cobra.Command{
		Use:   "version",
		Short: "version of MiniGit",
		Long:  "The 'version' command displays the current version of MiniGit",
		Args:  cobra.NoArgs,
		RunE:  o.Run,
	}

	o.AddFlags(cmd)

	return cmd
}

func (o *options) AddFlags(cmd *cobra.Command) {
	cmd.Flags().BoolVarP(
		&o.short,
		"short",
		"s",
		false,
		"Prints only the version number",
	)
}

func (o *options) Run(cmd *cobra.Command, args []string) error {
	if o.short {
		_, err := fmt.Fprintln(cmd.OutOrStdout(), versionNumber)
		return err
	}

	_, err := fmt.Fprintln(cmd.OutOrStdout(), "minigit:", versionNumber)
	return err
}
