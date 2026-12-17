package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"

	"github.com/PathumSandeepa/iconfigly-cli/internal/client"
	"github.com/spf13/cobra"
)

func newAccessCmd(rootOpts *rootOptions) *cobra.Command {
	accessCmd := &cobra.Command{
		Use:   "access",
		Short: "Request time-boxed access and fetch ephemeral OpenBao database credentials",
	}

	accessCmd.AddCommand(
		newAccessRequestCmd(rootOpts),
		newAccessCredentialsCmd(rootOpts),
	)

	return accessCmd
}

func newAccessRequestCmd(rootOpts *rootOptions) *cobra.Command {
	var resourceRef string
	var serviceRef string
	var role string
	var duration int
	var reason string

	cmd := &cobra.Command{
		Use:   "request",
		Short: "Submit a time-boxed Temporary Access Request",
		RunE: func(cmd *cobra.Command, _ []string) error {
			projectRef, err := rootOpts.resolvedProject()
			if err != nil {
				return err
			}
			envRef, err := rootOpts.resolvedEnv()
			if err != nil {
				return err
			}
			if strings.TrimSpace(resourceRef) == "" && strings.TrimSpace(serviceRef) == "" {
				return fmt.Errorf("either --resource or --service is required")
			}
			if strings.TrimSpace(reason) == "" {
				return fmt.Errorf("--reason is required")
			}

			apiClient, err := rootOpts.authedClient()
			if err != nil {
				return err
			}

			projectID, err := apiClient.ResolveProjectID(cmd.Context(), projectRef)
			if err != nil {
				return err
			}
			envID, err := apiClient.ResolveEnvironmentID(cmd.Context(), projectID, envRef)
			if err != nil {
				return err
			}

			scopeType := "RESOURCE"
			var scopeID string
			if strings.TrimSpace(resourceRef) != "" {
				scopeID, err = apiClient.ResolveResourceID(cmd.Context(), projectID, envID, resourceRef)
				if err != nil {
					return err
				}
			} else {
				scopeType = "SERVICE"
				scopeID, err = apiClient.ResolveServiceID(cmd.Context(), projectID, serviceRef)
				if err != nil {
					return err
				}
			}

			req, err := apiClient.RequestAccess(cmd.Context(), projectID, client.RequestAccessCmd{
				EnvironmentID:   envID,
				ScopeType:       scopeType,
				ScopeID:         scopeID,
				RequestedRole:   strings.ToUpper(strings.TrimSpace(role)),
				DurationMinutes: duration,
				Reason:          strings.TrimSpace(reason),
			})
			if err != nil {
				return err
			}

			printer := rootOpts.printer()
			if printer.IsJSON() {
				return printer.PrintJSON(req)
			}

			return printer.PrintTable(
				[]string{"FIELD", "VALUE"},
				[][]string{
					{"Request ID", req.ID},
					{"Status", req.Status},
					{"Scope Type", req.ScopeType},
					{"Scope ID", req.ScopeID},
					{"Requested Role", req.RequestedRole},
					{"Duration (min)", strconv.Itoa(req.DurationMinutes)},
				},
			)
		},
	}

	cmd.Flags().StringVar(&resourceRef, "resource", "", "Target resource slug or UUID")
	cmd.Flags().StringVar(&serviceRef, "service", "", "Target service slug or UUID")
	cmd.Flags().StringVar(&role, "role", "VIEWER", "Requested temporary role (VIEWER|DEVELOPER|SERVICE_LEAD)")
	cmd.Flags().IntVar(&duration, "duration", 60, "Access duration in minutes")
	cmd.Flags().StringVar(&reason, "reason", "", "Justification for temporary access")

	return cmd
}

func newAccessCredentialsCmd(rootOpts *rootOptions) *cobra.Command {
	var launchPsql bool

	cmd := &cobra.Command{
		Use:   "credentials <request-id>",
		Short: "Fetch ephemeral OpenBao database credentials for an active Access Request",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			projectRef, err := rootOpts.resolvedProject()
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

			creds, err := apiClient.IssueCredentials(cmd.Context(), projectID, args[0])
			if err != nil {
				return err
			}

			if launchPsql {
				psqlCmd := exec.CommandContext(
					cmd.Context(),
					"psql",
					"-h", creds.Host,
					"-p", strconv.Itoa(creds.Port),
					"-U", creds.Username,
					"-d", creds.DatabaseName,
				)
				psqlCmd.Env = append(os.Environ(), "PGPASSWORD="+creds.Password)
				psqlCmd.Stdin = os.Stdin
				psqlCmd.Stdout = os.Stdout
				psqlCmd.Stderr = os.Stderr
				if err := psqlCmd.Run(); err != nil {
					return err
				}
				return nil
			}

			printer := rootOpts.printer()
			if printer.IsJSON() {
				return printer.PrintJSON(creds)
			}

			return printer.PrintTable(
				[]string{"FIELD", "VALUE"},
				[][]string{
					{"Lease ID", creds.LeaseID},
					{"Host", creds.Host},
					{"Port", strconv.Itoa(creds.Port)},
					{"Database", creds.DatabaseName},
					{"Username", creds.Username},
					{"Password", creds.Password},
					{"TTL (sec)", strconv.Itoa(creds.TTLSeconds)},
					{"Expires At", creds.ExpiresAt.Format("2006-01-02T15:04:05Z")},
					{"Command", creds.ConnectionCommand},
				},
			)
		},
	}

	cmd.Flags().BoolVar(&launchPsql, "psql", false, "Launch interactive psql with PGPASSWORD injected in memory")

	return cmd
}
