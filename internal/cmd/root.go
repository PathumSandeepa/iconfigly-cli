package cmd

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/PathumSandeepa/iconfigly-cli/internal/client"
	"github.com/PathumSandeepa/iconfigly-cli/internal/config"
	"github.com/PathumSandeepa/iconfigly-cli/internal/ui"
	"github.com/spf13/cobra"
)

type ExitCodeError struct {
	Code int
	Err  error
}

func (e *ExitCodeError) Error() string {
	if e.Err != nil {
		return e.Err.Error()
	}
	return fmt.Sprintf("command exited with code %d", e.Code)
}

type rootOptions struct {
	apiURL  string
	project string
	env     string
	output  string
}

func NewRootCmd() *cobra.Command {
	opts := &rootOptions{}

	rootCmd := &cobra.Command{
		Use:           "iconfigly",
		Aliases:       []string{"icfg"},
		Short:         "Zero-disk developer control plane CLI for iconfigly",
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	rootCmd.PersistentFlags().StringVar(&opts.apiURL, "api-url", "", "iconfigly API base URL")
	rootCmd.PersistentFlags().StringVar(&opts.project, "project", "", "Project slug or UUID")
	rootCmd.PersistentFlags().StringVar(&opts.env, "env", "", "Environment slug (e.g. dev, qa, uat, prod)")
	rootCmd.PersistentFlags().StringVar(&opts.output, "output", "table", "Output format (table|json)")

	rootCmd.AddCommand(
		newLoginCmd(opts),
		newWhoAmICmd(opts),
		newServiceCmd(opts),
		newConfigCmd(opts),
		newRunCmd(opts),
		newAccessCmd(opts),
	)

	return rootCmd
}

func (o *rootOptions) printer() *ui.Printer {
	return ui.NewPrinter(os.Stdout, os.Stderr, o.output, isTerminal(os.Stdout))
}

func (o *rootOptions) store() (*config.Store, error) {
	return config.NewStore("")
}

func (o *rootOptions) authedClient() (*client.HTTPClient, error) {
	store, err := o.store()
	if err != nil {
		return nil, err
	}
	apiURL, token, err := store.ResolveAuth(o.apiURL)
	if err != nil {
		return nil, err
	}
	return client.NewHTTPClient(apiURL, token, 15*time.Second), nil
}

func (o *rootOptions) resolvedProject() (string, error) {
	trimmed := strings.TrimSpace(o.project)
	if trimmed == "" {
		return "", fmt.Errorf("--project is required")
	}
	return trimmed, nil
}

func (o *rootOptions) resolvedEnv() (string, error) {
	trimmed := strings.TrimSpace(o.env)
	if trimmed == "" {
		return "", fmt.Errorf("--env is required")
	}
	return trimmed, nil
}

func isTerminal(f *os.File) bool {
	if f == nil {
		return false
	}
	info, err := f.Stat()
	if err != nil {
		return false
	}
	return (info.Mode() & os.ModeCharDevice) != 0
}
