package cmd

import (
	"github.com/spf13/cobra"
)

func newServiceCmd(rootOpts *rootOptions) *cobra.Command {
	serviceCmd := &cobra.Command{
		Use:   "service",
		Short: "Inspect microservices, bound resources, and runtime context",
	}

	contextCmd := &cobra.Command{
		Use:   "context <service-slug>",
		Short: "Display service context summary, bound resources, and active config version",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			projectRef, err := rootOpts.resolvedProject()
			if err != nil {
				return err
			}
			envSlug, err := rootOpts.resolvedEnv()
			if err != nil {
				return err
			}

			apiClient, err := rootOpts.authedClient()
			if err != nil {
				return err
			}

			projectID, err := apiClient.ResolveProjectID(cmd.Context(), projectRef)
			if err != nil {
				return err
			}

			ctxView, err := apiClient.GetServiceContext(cmd.Context(), projectID, args[0], envSlug)
			if err != nil {
				return err
			}

			return rootOpts.printer().PrintServiceContext(ctxView)
		},
	}

	serviceCmd.AddCommand(contextCmd)
	return serviceCmd
}
