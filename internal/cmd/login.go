package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/PathumSandeepa/iconfigly-cli/internal/client"
	"github.com/PathumSandeepa/iconfigly-cli/internal/config"
	"github.com/spf13/cobra"
)

func newLoginCmd(rootOpts *rootOptions) *cobra.Command {
	var urlFlag string
	var tokenFlag string

	cmd := &cobra.Command{
		Use:   "login",
		Short: "Verify a Personal Access Token and store credentials with 0600 permissions",
		RunE: func(cmd *cobra.Command, _ []string) error {
			apiURL := strings.TrimRight(strings.TrimSpace(urlFlag), "/")
			if apiURL == "" {
				apiURL = strings.TrimRight(strings.TrimSpace(rootOpts.apiURL), "/")
			}
			if apiURL == "" {
				apiURL = strings.TrimRight(strings.TrimSpace(os.Getenv(config.EnvAPIURL)), "/")
			}
			if apiURL == "" {
				apiURL = config.DefaultAPIURL
			}

			token := strings.TrimSpace(tokenFlag)
			if token == "" {
				_, _ = fmt.Fprint(os.Stderr, "Enter iconfigly Personal Access Token: ")
				reader := bufio.NewReader(os.Stdin)
				line, err := reader.ReadString('\n')
				if err != nil && len(line) == 0 {
					return fmt.Errorf("read token: %w", err)
				}
				token = strings.TrimSpace(line)
			}
			if token == "" {
				return fmt.Errorf("--token is required")
			}

			apiClient := client.NewHTTPClient(apiURL, token, 10*time.Second)
			me, err := apiClient.WhoAmI(cmd.Context())
			if err != nil {
				return fmt.Errorf("verify credentials against %s: %w", apiURL, err)
			}

			store, err := rootOpts.store()
			if err != nil {
				return err
			}

			creds := config.Credentials{
				APIURL:         apiURL,
				Token:          token,
				UserEmail:      me.User.Email,
				OrganizationID: me.Actor.OrganizationID,
				UpdatedAt:      time.Now().UTC().Truncate(time.Second),
			}
			if err := store.Save(creds); err != nil {
				return err
			}

			printer := rootOpts.printer()
			if printer.IsJSON() {
				return printer.PrintJSON(map[string]any{
					"api_url":         creds.APIURL,
					"user_email":      creds.UserEmail,
					"organization_id": creds.OrganizationID,
					"store_path":      store.Path(),
				})
			}

			return printer.PrintTable(
				[]string{"FIELD", "VALUE"},
				[][]string{
					{"Status", "Authenticated"},
					{"API URL", creds.APIURL},
					{"User", creds.UserEmail},
					{"Organization", creds.OrganizationID},
					{"Credentials Path", store.Path()},
				},
			)
		},
	}

	cmd.Flags().StringVar(&urlFlag, "url", "", "iconfigly API URL")
	cmd.Flags().StringVar(&tokenFlag, "token", "", "Personal Access Token (icfg_pat_...)")

	return cmd
}

func newWhoAmICmd(rootOpts *rootOptions) *cobra.Command {
	return &cobra.Command{
		Use:   "whoami",
		Short: "Display the currently authenticated user, organization, and auth method",
		RunE: func(cmd *cobra.Command, _ []string) error {
			apiClient, err := rootOpts.authedClient()
			if err != nil {
				return err
			}

			me, err := apiClient.WhoAmI(cmd.Context())
			if err != nil {
				return err
			}

			printer := rootOpts.printer()
			if printer.IsJSON() {
				return printer.PrintJSON(me)
			}

			return printer.PrintTable(
				[]string{"FIELD", "VALUE"},
				[][]string{
					{"User ID", me.User.ID},
					{"Name", me.User.FullName},
					{"Email", me.User.Email},
					{"Organization ID", me.Actor.OrganizationID},
					{"Super Admin", fmt.Sprintf("%t", me.Actor.IsSuperAdmin)},
					{"Teams", fmt.Sprintf("%d", len(me.Actor.TeamIDs))},
					{"Auth Method", me.Actor.AuthMethod},
				},
			)
		},
	}
}
