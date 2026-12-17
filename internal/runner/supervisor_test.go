package runner

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/PathumSandeepa/iconfigly-cli/internal/client"
)

type fakeRuntimeAPI struct {
	mu          sync.Mutex
	bundle      *client.RuntimeBundle
	heartbeats  []client.HeartbeatPayload
	deregisters []client.DeregisterPayload
	reloadNext  bool
}

func (f *fakeRuntimeAPI) FetchRuntimeBundle(_ context.Context, _, _, _ string, _ bool, ifNoneMatch string) (*client.RuntimeBundle, bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if ifNoneMatch != "" && ifNoneMatch == f.bundle.ETag {
		return nil, true, nil
	}
	cp := *f.bundle
	return &cp, false, nil
}

func (f *fakeRuntimeAPI) SendHeartbeat(_ context.Context, payload client.HeartbeatPayload) (*client.HeartbeatResponse, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.heartbeats = append(f.heartbeats, payload)
	resp := &client.HeartbeatResponse{
		InstanceID:     payload.InstanceID,
		DriftStatus:    "IN_SYNC",
		LatestETag:     f.bundle.ETag,
		ReloadRequired: f.reloadNext,
	}
	if f.reloadNext {
		resp.DriftStatus = "DRIFTED"
		f.reloadNext = false
	}
	return resp, nil
}

func (f *fakeRuntimeAPI) DeregisterInstance(_ context.Context, payload client.DeregisterPayload) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.deregisters = append(f.deregisters, payload)
	return nil
}

func TestBuildProcessEnvZeroDiskAndOverride(t *testing.T) {
	bundle := &client.RuntimeBundle{
		FlatEnv: map[string]string{
			"LOG_LEVEL":        "debug",
			"PAYMENTS_DB_HOST": "postgres",
			"DB_PASSWORD":      "secret-in-memory-only",
		},
	}

	env := BuildProcessEnv([]string{"PATH=/usr/bin", "LOG_LEVEL=info"}, bundle)
	joined := strings.Join(env, "\n")

	if !strings.Contains(joined, "LOG_LEVEL=debug") || strings.Contains(joined, "LOG_LEVEL=info") {
		t.Fatalf("expected bundle LOG_LEVEL=debug to override base env, got %v", env)
	}
	if !strings.Contains(joined, "DB_PASSWORD=secret-in-memory-only") {
		t.Fatalf("expected DB_PASSWORD in memory env slice")
	}
}

func TestComputeJitteredDelayBounds(t *testing.T) {
	if got := ComputeJitteredDelay(10*time.Second, func() float64 { return 0 }); got != 8500*time.Millisecond {
		t.Fatalf("expected 8500ms at rand=0, got %s", got)
	}
	if got := ComputeJitteredDelay(10*time.Second, func() float64 { return 0.5 }); got != 10*time.Second {
		t.Fatalf("expected 10000ms at rand=0.5, got %s", got)
	}
	if got := ComputeJitteredDelay(10*time.Second, func() float64 { return 1 }); got != 11500*time.Millisecond {
		t.Fatalf("expected 11500ms at rand=1, got %s", got)
	}
}

func TestSupervisorInjectsEnvPropagatesExitCodeAndDeregisters(t *testing.T) {
	workDir := t.TempDir()
	prevDir, err := os.Getwd()
	if err != nil {
		t.Fatalf("Getwd: %v", err)
	}
	if err := os.Chdir(workDir); err != nil {
		t.Fatalf("Chdir: %v", err)
	}
	t.Cleanup(func() { _ = os.Chdir(prevDir) })

	api := &fakeRuntimeAPI{
		bundle: &client.RuntimeBundle{
			ETag: "sha256:v1",
			VersionVector: client.VersionVector{
				ConfigVersion:    15,
				ResourceVersions: map[string]int{"payments-db": 2},
				SecretVersions:   map[string]int{"DB_PASSWORD": 1},
			},
			FlatEnv: map[string]string{
				"PAYMENT_RETRY_COUNT": "7",
				"DB_PASSWORD":         "ephemeral-memory-secret",
			},
		},
	}

	var stdout, stderr bytes.Buffer
	sup := NewSupervisor(api, SupervisorOptions{
		Project:           "core-banking",
		Service:           "payment-service",
		Environment:       "uat",
		InstanceID:        "cli-test-1",
		Command:           []string{"sh", "-c", "printf '%s|%s' \"$PAYMENT_RETRY_COUNT\" \"$DB_PASSWORD\" && exit 42"},
		HeartbeatInterval: 25 * time.Millisecond,
		Stdout:            &stdout,
		Stderr:            &stderr,
	})

	exitCode, err := sup.Run(context.Background())
	if err != nil {
		t.Fatalf("Supervisor Run error: %v", err)
	}
	if exitCode != 42 {
		t.Fatalf("expected exit code 42, got %d", exitCode)
	}
	if stdout.String() != "7|ephemeral-memory-secret" {
		t.Fatalf("expected child process to receive injected env, got %q", stdout.String())
	}

	entries, err := os.ReadDir(workDir)
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("expected zero files written to disk in %s, found %d", filepath.Clean(workDir), len(entries))
	}

	api.mu.Lock()
	defer api.mu.Unlock()
	if len(api.heartbeats) == 0 || api.heartbeats[0].ClientType != "CLI" {
		t.Fatalf("expected at least one CLI heartbeat, got %+v", api.heartbeats)
	}
	if len(api.deregisters) != 1 || api.deregisters[0].InstanceID != "cli-test-1" {
		t.Fatalf("expected graceful deregister for cli-test-1, got %+v", api.deregisters)
	}
}

func TestSupervisorWatchRestartsChildOnReloadRequired(t *testing.T) {
	api := &fakeRuntimeAPI{
		bundle: &client.RuntimeBundle{
			ETag: "sha256:v1",
			VersionVector: client.VersionVector{
				ConfigVersion: 1,
			},
			FlatEnv: map[string]string{
				"APP_MSG": "v1",
			},
		},
	}

	go func() {
		time.Sleep(80 * time.Millisecond)
		api.mu.Lock()
		api.bundle = &client.RuntimeBundle{
			ETag: "sha256:v2",
			VersionVector: client.VersionVector{
				ConfigVersion: 2,
			},
			FlatEnv: map[string]string{
				"APP_MSG": "v2",
			},
		}
		api.reloadNext = true
		api.mu.Unlock()
	}()

	var stdout, stderr bytes.Buffer
	sup := NewSupervisor(api, SupervisorOptions{
		Project:           "core-banking",
		Service:           "payment-service",
		Environment:       "uat",
		InstanceID:        "cli-watch-1",
		Watch:             true,
		HeartbeatInterval: 30 * time.Millisecond,
		Command:           []string{"sh", "-c", "printf '%s;' \"$APP_MSG\"; if [ \"$APP_MSG\" = \"v1\" ]; then trap 'exit 0' TERM; sleep 5; fi"},
		Stdout:            &stdout,
		Stderr:            &stderr,
	})

	exitCode, err := sup.Run(context.Background())
	if err != nil {
		t.Fatalf("Supervisor watch Run error: %v", err)
	}
	if exitCode != 0 {
		t.Fatalf("expected exit code 0, got %d", exitCode)
	}
	if !strings.Contains(stdout.String(), "v1;") || !strings.Contains(stdout.String(), "v2;") {
		t.Fatalf("expected child restart with v1 then v2, got %q", stdout.String())
	}
}
