package module

import (
	"github.com/spf13/cobra"

	"github.com/infradots/idp-cli/internal/cli"
)

func newListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List the organization's private modules",
		RunE: func(cmd *cobra.Command, args []string) error {
			scope, err := cli.NewOrgScope()
			if err != nil {
				return err
			}
			modules, err := scope.Client.ListRegistryModules(scope.Org)
			if err != nil {
				return err
			}
			if scope.Printer.Quiet {
				for _, m := range modules {
					scope.Printer.PrintID(m.Name + "/" + m.Provider)
				}
				return nil
			}
			rows := make([][]string, len(modules))
			for i, m := range modules {
				rows[i] = listRow(m)
			}
			return scope.Printer.Print(modules, listHeaders, rows)
		},
	}
}
