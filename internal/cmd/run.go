package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/PathumSandeepa/iconfigly-cli/internal/runner"
	"github.com/spf13/cobra"
)

func newRunCmd(rootOpts *rootOptions) *cobra.Command {
	var serviceSlug string
	var watch bool
	var instanceID string

	cmd := &cobra.Command{
		Use:   "run -- <command> [args...]",
		Short: "Inject runtime config, resources, and secrets into a child process in memory",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			projectSlug, err := rootOpts.resolvedProject()
			if err != nil {
				return err
			}
			envSlug, err := rootOpts.resolvedEnv()
			if err != nil {
				return err
			}
			if strings.TrimSpace(serviceSlug) == "" {
				return fmt.Errorf("--service is required")
			}

			apiClient, err := rootOpts.authedClient()
			if err != nil {
				return err
			}

			sup := runner.NewSupervisor(apiClient, runner.SupervisorOptions{
				Project:     projectSlug,
				Service:     strings.TrimSpace(serviceSlug),
				Environment: envSlug,
				InstanceID:  strings.TrimSpace(instanceID),
				Command:     args,
				Watch:       watch,
				Stdin:       os.Stdin,
				Stdout:      os.Stdout,
				Stderr:      os.Stderr,
			})

			exitCode, err := sup.Run(cmd.Context())
			if err != nil {
				return &ExitCodeError{Code: exitCode, Err: err}
			}
			if exitCode != 0 {
				return &ExitCodeError{Code: exitCode}
			}
			return nil
		},
	}

	cmd.Flags().StringVar(&serviceSlug, "service", "", "Service slug")
	cmd.Flags().BoolVar(&watch, "watch", false, "Restart child process when heartbeat reports reload_required")
	cmd.Flags().StringVar(&instanceID, "instance-id", "", "Optional deterministic instance identifier")

	return cmd
}
