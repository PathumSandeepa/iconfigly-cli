package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

func newDiffCmd(rootOpts *rootOptions) *cobra.Command {
	var fromEnv string
	var toEnv string

	cmd := &cobra.Command{
		Use:   "diff <service-slug>",
		Short: "Compare service configuration keys between two environments",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			projectRef, err := rootOpts.resolvedProject()
			if err != nil {
				return err
			}
			if strings.TrimSpace(fromEnv) == "" {
				return fmt.Errorf("--from-env is required")
			}
			if strings.TrimSpace(toEnv) == "" {
				return fmt.Errorf("--to-env is required")
			}

			apiClient, err := rootOpts.authedClient()
			if err != nil {
				return err
			}

			projectID, err := apiClient.ResolveProjectID(cmd.Context(), projectRef)
			if err != nil {
				return err
			}
			serviceID, err := apiClient.ResolveServiceID(cmd.Context(), projectID, args[0])
			if err != nil {
				return err
			}
			baseEnvID, err := apiClient.ResolveEnvironmentID(cmd.Context(), projectID, fromEnv)
			if err != nil {
				return err
			}
			compareEnvID, err := apiClient.ResolveEnvironmentID(cmd.Context(), projectID, toEnv)
			if err != nil {
				return err
			}

			diff, err := apiClient.CompareEnvironments(cmd.Context(), projectID, serviceID, baseEnvID, compareEnvID)
			if err != nil {
				return err
			}

			return rootOpts.printer().PrintComparison(diff)
		},
	}

	cmd.Flags().StringVar(&fromEnv, "from-env", "", "Source environment slug (e.g. uat)")
	cmd.Flags().StringVar(&toEnv, "to-env", "", "Target environment slug (e.g. prod)")

	return cmd
}
