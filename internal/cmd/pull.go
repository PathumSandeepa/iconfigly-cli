package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

func newConfigCmd(rootOpts *rootOptions) *cobra.Command {
	configCmd := &cobra.Command{
		Use:   "config",
		Short: "Inspect and compare service configurations across environments",
	}

	configCmd.AddCommand(
		newPullCmd(rootOpts),
		newDiffCmd(rootOpts),
	)

	return configCmd
}

func newPullCmd(rootOpts *rootOptions) *cobra.Command {
	var format string
	var resolveSecrets bool

	cmd := &cobra.Command{
		Use:   "pull <service-slug>",
		Short: "Print runtime configuration bundle to stdout (never writes disk files)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			projectSlug, err := rootOpts.resolvedProject()
			if err != nil {
				return err
			}
			envSlug, err := rootOpts.resolvedEnv()
			if err != nil {
				return err
			}

			printer := rootOpts.printer()
			if resolveSecrets && !isTerminal(os.Stdout) {
				printer.Warn("WARNING: --resolve-secrets is enabled while stdout is not a TTY; avoid redirecting plaintext secrets to disk.")
			}

			apiClient, err := rootOpts.authedClient()
			if err != nil {
				return err
			}

			bundle, _, err := apiClient.FetchRuntimeBundle(cmd.Context(), projectSlug, args[0], envSlug, resolveSecrets, "")
			if err != nil {
				return err
			}

			normalizedFormat := strings.ToLower(strings.TrimSpace(format))
			if normalizedFormat == "json" || printer.IsJSON() {
				return printer.PrintJSON(bundle)
			}
			if normalizedFormat != "" && normalizedFormat != "env" {
				return fmt.Errorf("unsupported --format %q (must be env or json)", format)
			}

			return printer.PrintEnv(bundle.FlatEnv)
		},
	}

	cmd.Flags().StringVar(&format, "format", "env", "Output format (env|json)")
	cmd.Flags().BoolVar(&resolveSecrets, "resolve-secrets", false, "Resolve attached KV v2 secrets from OpenBao")

	return cmd
}
