package module

import (
	"github.com/spf13/cobra"

	"github.com/infradots/idp-cli/internal/cli"
)

func newVersionsCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "versions <name> <provider>",
		Short: "List a module's published versions, oldest first",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			scope, err := cli.NewOrgScope()
			if err != nil {
				return err
			}
			versions, err := scope.Client.ListModuleVersions(scope.Org, args[0], args[1])
			if err != nil {
				return err
			}
			if scope.Printer.Quiet {
				for _, v := range versions {
					scope.Printer.PrintID(v.Version)
				}
				return nil
			}
			rows := make([][]string, len(versions))
			for i, v := range versions {
				rows[i] = versionRow(v)
			}
			return scope.Printer.Print(versions, versionHeaders, rows)
		},
	}
}
