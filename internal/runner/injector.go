package runner

import (
	"slices"
	"strings"

	"github.com/PathumSandeepa/iconfigly-cli/internal/client"
)

func BuildProcessEnv(baseEnv []string, bundle *client.RuntimeBundle) []string {
	merged := make(map[string]string, len(baseEnv))
	order := make([]string, 0, len(baseEnv))

	for _, entry := range baseEnv {
		idx := strings.IndexByte(entry, '=')
		if idx <= 0 {
			continue
		}
		key := entry[:idx]
		val := entry[idx+1:]
		if _, exists := merged[key]; !exists {
			order = append(order, key)
		}
		merged[key] = val
	}

	if bundle != nil {
		bundleKeys := make([]string, 0, len(bundle.FlatEnv))
		for k := range bundle.FlatEnv {
			bundleKeys = append(bundleKeys, k)
		}
		slices.Sort(bundleKeys)

		for _, k := range bundleKeys {
			if _, exists := merged[k]; !exists {
				order = append(order, k)
			}
			merged[k] = bundle.FlatEnv[k]
		}
	}

	out := make([]string, 0, len(order))
	for _, key := range order {
		out = append(out, key+"="+merged[key])
	}
	return out
}
