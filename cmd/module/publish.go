package module

import (
	"bytes"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/infradots/idp-cli/internal/cli"
)

func newPublishCmd() *cobra.Command {
	var dir string
	cmd := &cobra.Command{
		Use:   "publish <name> <provider> <version>",
		Short: "Publish a module directory as a new version",
		Long: `Pack a module directory and publish it as an immutable version.

    idp module publish vpc aws 1.4.0 --dir ./modules/vpc

Left out of the tarball: .git, .terraform, *.tfstate*, .terraform.lock.hcl and *.tfvars. State and
variable files are excluded because they routinely hold secrets, and everyone who can read the
module could read them; the lock file would pin provider versions for every consumer.

Republishing an existing version is refused, not overwritten. Publishing goes to the platform host
(app.infradots.com) -- the API host carries no registry route.`,
		Args: cobra.ExactArgs(3),
		RunE: func(cmd *cobra.Command, args []string) error {
			scope, err := cli.NewOrgScope()
			if err != nil {
				return err
			}
			tarball, err := buildTarball(dir)
			if err != nil {
				return err
			}
			published, err := scope.Client.PublishModule(scope.Org, args[0], args[1], args[2],
				bytes.NewReader(tarball))
			if err != nil {
				return err
			}
			if scope.Printer.Quiet {
				scope.Printer.PrintID(published.Version)
				return nil
			}
			fmt.Printf("Published %s/%s %s (%s, sha256:%s)\n", args[0], args[1], published.Version,
				humanBytes(published.SizeBytes), published.SHA256)
			fmt.Printf("  source  = \"%s/%s/%s/%s\"\n", hostOf(scope.Client.Host), scope.Org,
				args[0], args[1])
			fmt.Printf("  version = \"%s\"\n", published.Version)
			return nil
		},
	}
	cmd.Flags().StringVar(&dir, "dir", ".", "Module directory to publish")
	return cmd
}

// hostOf strips the scheme, because a module source address is a bare host.
func hostOf(host string) string {
	for _, prefix := range []string{"https://", "http://"} {
		if len(host) > len(prefix) && host[:len(prefix)] == prefix {
			return host[len(prefix):]
		}
	}
	return host
}
