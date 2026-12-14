package module

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/infradots/idp-cli/internal/cli"
)

func newDeleteCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "delete <name> <provider> <version>",
		Short: "Unpublish a version (workspaces pinned to it stop resolving)",
		Long: `Unpublish one version of a module.

The version stops listing and stops resolving, so a workspace pinned to it fails its next init --
there is no undo, and republishing the same number afterwards is allowed. A run that already
downloaded the module keeps what it has.

This removes the registry metadata; the encrypted object stays in the bucket, unreachable but still
occupying space.`,
		Args: cobra.ExactArgs(3),
		RunE: func(cmd *cobra.Command, args []string) error {
			scope, err := cli.NewOrgScope()
			if err != nil {
				return err
			}
			if err := scope.Client.DeleteModuleVersion(scope.Org, args[0], args[1], args[2]); err != nil {
				return err
			}
			fmt.Printf("Unpublished %s/%s %s\n", args[0], args[1], args[2])
			return nil
		},
	}
}
