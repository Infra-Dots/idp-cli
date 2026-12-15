// Package module is `idp module`: the organization's private Terraform/OpenTofu module registry.
package module

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/infradots/idp-cli/internal/api"
)

// NewCmd returns the `idp module` command group.
func NewCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "module",
		Short: "Publish and inspect private modules",
		Long: `Manage the organization's private Terraform/OpenTofu module registry.

A published module is addressed by the platform host, so a workspace uses it with no credentials
of its own -- the executor already authenticates ` + "`terraform init`" + ` with the job's token:

    module "vpc" {
      source  = "app.infradots.com/acme/vpc/aws"
      version = "~> 1.4"
    }

Each organization's tarballs are encrypted in the bucket under a data key only the registry service
can read. A version is immutable: republishing one is refused rather than overwriting it.`,
	}
	cmd.AddCommand(newListCmd(), newVersionsCmd(), newPublishCmd(), newDeleteCmd())
	return cmd
}

var listHeaders = []string{"NAME", "PROVIDER", "VERSIONS", "LATEST", "PUBLISHED"}

func listRow(m api.RegistryModule) []string {
	latest := m.LatestVersion
	if latest == "" {
		latest = "-"
	}
	return []string{m.Name, m.Provider, fmt.Sprint(m.VersionCount), latest, m.LatestPublishedAt}
}

// Rows arrive highest version first, which is the order idp returns them in.
var versionHeaders = []string{"VERSION", "SIZE", "PUBLISHED BY", "PUBLISHED", "SHA256"}

func versionRow(v api.RegistryModuleVersion) []string {
	return []string{v.Version, humanBytes(v.SizeBytes), v.PublishedBy, v.PublishedAt, v.SHA256}
}

// humanBytes keeps the versions table readable; module tarballs run from a few KiB to the 64 MiB cap.
func humanBytes(n int64) string {
	switch {
	case n >= 1<<20:
		return fmt.Sprintf("%.1f MiB", float64(n)/(1<<20))
	case n >= 1<<10:
		return fmt.Sprintf("%.1f KiB", float64(n)/(1<<10))
	default:
		return fmt.Sprintf("%d B", n)
	}
}
