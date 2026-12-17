package ui

import (
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"strings"
	"text/tabwriter"

	"github.com/PathumSandeepa/iconfigly-cli/internal/client"
)

const (
	ansiReset  = "\033[0m"
	ansiGreen  = "\033[32m"
	ansiYellow = "\033[33m"
	ansiRed    = "\033[31m"
)

type Printer struct {
	out        io.Writer
	errOut     io.Writer
	outputMode string
	color      bool
}

func NewPrinter(out, errOut io.Writer, outputMode string, color bool) *Printer {
	mode := strings.ToLower(strings.TrimSpace(outputMode))
	if mode != "json" {
		mode = "table"
	}
	return &Printer{
		out:        out,
		errOut:     errOut,
		outputMode: mode,
		color:      color,
	}
}

func (p *Printer) IsJSON() bool {
	return p.outputMode == "json"
}

func (p *Printer) PrintJSON(v any) error {
	enc := json.NewEncoder(p.out)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

func (p *Printer) PrintTable(headers []string, rows [][]string) error {
	tw := tabwriter.NewWriter(p.out, 0, 4, 2, ' ', 0)
	if len(headers) > 0 {
		_, _ = fmt.Fprintln(tw, strings.Join(headers, "\t"))
		sep := make([]string, len(headers))
		for i, h := range headers {
			sep[i] = strings.Repeat("-", len(h))
		}
		_, _ = fmt.Fprintln(tw, strings.Join(sep, "\t"))
	}
	for _, row := range rows {
		_, _ = fmt.Fprintln(tw, strings.Join(row, "\t"))
	}
	return tw.Flush()
}

func (p *Printer) PrintEnv(flatEnv map[string]string) error {
	keys := make([]string, 0, len(flatEnv))
	for k := range flatEnv {
		keys = append(keys, k)
	}
	slices.Sort(keys)

	for _, k := range keys {
		val := strings.ReplaceAll(flatEnv[k], "\n", `\n`)
		if _, err := fmt.Fprintf(p.out, "%s=%s\n", k, val); err != nil {
			return err
		}
	}
	return nil
}

func (p *Printer) PrintServiceContext(ctxView *client.ServiceContextView) error {
	if p.IsJSON() {
		return p.PrintJSON(ctxView)
	}

	summaryRows := [][]string{
		{"Service", fmt.Sprintf("%s (%s)", ctxView.Service.Name, ctxView.Service.Slug)},
		{"Owner Team", fmt.Sprintf("%s (%s)", ctxView.OwnerTeam.Name, ctxView.OwnerTeam.Slug)},
		{"Environment", fmt.Sprintf("%s (%s)", ctxView.Environment.Name, ctxView.Environment.Slug)},
		{"Effective Role", ctxView.CallerEffectiveRole},
		{"Active Config Version", fmt.Sprintf("v%d", ctxView.ActiveConfigVersion)},
		{"Secret Refs", fmt.Sprintf("%d", ctxView.SecretRefCount)},
		{"Pending Changes", fmt.Sprintf("%d", ctxView.PendingChangesCount)},
	}
	if err := p.PrintTable([]string{"FIELD", "VALUE"}, summaryRows); err != nil {
		return err
	}

	if len(ctxView.BoundResources) == 0 {
		return nil
	}

	_, _ = fmt.Fprintln(p.out)
	resRows := make([][]string, 0, len(ctxView.BoundResources))
	for _, r := range ctxView.BoundResources {
		resRows = append(resRows, []string{r.Slug, r.ResourceType, r.AccessMode, r.Name})
	}
	return p.PrintTable([]string{"BOUND RESOURCE", "TYPE", "ACCESS MODE", "NAME"}, resRows)
}

func (p *Printer) PrintComparison(diff *client.EnvironmentComparisonResult) error {
	if p.IsJSON() {
		return p.PrintJSON(diff)
	}

	_, _ = fmt.Fprintf(p.out, "Comparing %s -> %s\n", diff.SourceEnvSlug, diff.TargetEnvSlug)

	if len(diff.MissingInTarget) == 0 && len(diff.MissingInSource) == 0 && len(diff.ValueDiffs) == 0 {
		_, _ = fmt.Fprintln(p.out, "No differences detected.")
		return nil
	}

	for _, added := range diff.MissingInTarget {
		line := fmt.Sprintf("+ ADDED    %s = %s (only in %s)", added.Key, added.Value, diff.SourceEnvSlug)
		_, _ = fmt.Fprintln(p.out, p.paint(ansiGreen, line))
	}
	for _, mod := range diff.ValueDiffs {
		line := fmt.Sprintf("~ MODIFIED %s: %s (%s) -> %s (%s)", mod.Key, mod.SourceValue, diff.SourceEnvSlug, mod.TargetValue, diff.TargetEnvSlug)
		_, _ = fmt.Fprintln(p.out, p.paint(ansiYellow, line))
	}
	for _, removed := range diff.MissingInSource {
		line := fmt.Sprintf("- REMOVED  %s = %s (only in %s)", removed.Key, removed.Value, diff.TargetEnvSlug)
		_, _ = fmt.Fprintln(p.out, p.paint(ansiRed, line))
	}

	return nil
}

func (p *Printer) Warn(msg string) {
	_, _ = fmt.Fprintln(p.errOut, msg)
}

func (p *Printer) paint(colorCode, text string) string {
	if !p.color {
		return text
	}
	return colorCode + text + ansiReset
}
