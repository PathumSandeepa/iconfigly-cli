package runner

import (
	"context"
	cryptorand "crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	mathrand "math/rand/v2"
	"os"
	"os/exec"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/PathumSandeepa/iconfigly-cli/internal/client"
)

const (
	defaultHeartbeatInterval = 30 * time.Second
	jitterFraction           = 0.15
)

type RuntimeAPI interface {
	FetchRuntimeBundle(ctx context.Context, projectSlug, serviceSlug, envSlug string, resolveSecrets bool, ifNoneMatch string) (*client.RuntimeBundle, bool, error)
	SendHeartbeat(ctx context.Context, payload client.HeartbeatPayload) (*client.HeartbeatResponse, error)
	DeregisterInstance(ctx context.Context, payload client.DeregisterPayload) error
}

type SupervisorOptions struct {
	Project           string
	Service           string
	Environment       string
	InstanceID        string
	ClientVersion     string
	Command           []string
	Watch             bool
	HeartbeatInterval time.Duration
	Stdin             io.Reader
	Stdout            io.Writer
	Stderr            io.Writer
}

type Supervisor struct {
	api  RuntimeAPI
	opts SupervisorOptions
}

func NewSupervisor(api RuntimeAPI, opts SupervisorOptions) *Supervisor {
	if opts.HeartbeatInterval <= 0 {
		opts.HeartbeatInterval = defaultHeartbeatInterval
	}
	if opts.ClientVersion == "" {
		opts.ClientVersion = "1.0.0"
	}
	if opts.InstanceID == "" {
		opts.InstanceID = generateInstanceID()
	}
	if opts.Stdin == nil {
		opts.Stdin = os.Stdin
	}
	if opts.Stdout == nil {
		opts.Stdout = os.Stdout
	}
	if opts.Stderr == nil {
		opts.Stderr = os.Stderr
	}
	return &Supervisor{
		api:  api,
		opts: opts,
	}
}

func ComputeJitteredDelay(base time.Duration, randomFloat func() float64) time.Duration {
	if base <= 0 {
		return time.Millisecond
	}
	if randomFloat == nil {
		randomFloat = mathrand.Float64
	}
	offset := (randomFloat()*2 - 1) * jitterFraction * float64(base)
	delay := time.Duration(float64(base) + offset)
	if delay < time.Millisecond {
		return time.Millisecond
	}
	return delay
}

func (s *Supervisor) Run(ctx context.Context) (int, error) {
	if len(s.opts.Command) == 0 {
		return 1, errors.New("command to execute is required after '--'")
	}

	bundle, _, err := s.api.FetchRuntimeBundle(ctx, s.opts.Project, s.opts.Service, s.opts.Environment, true, "")
	if err != nil {
		return 1, fmt.Errorf("fetch runtime bundle: %w", err)
	}

	defer func() {
		deregCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = s.api.DeregisterInstance(deregCtx, client.DeregisterPayload{
			Project:     s.opts.Project,
			Service:     s.opts.Service,
			Environment: s.opts.Environment,
			InstanceID:  s.opts.InstanceID,
		})
	}()

	var mu sync.RWMutex
	activeBundle := bundle

	reloadCh := make(chan *client.RuntimeBundle, 1)
	hbCtx, stopHeartbeats := context.WithCancel(ctx)
	var hbWG sync.WaitGroup
	hbWG.Add(1)
	go func() {
		defer hbWG.Done()
		s.runHeartbeatLoop(hbCtx, &mu, &activeBundle, reloadCh)
	}()
	defer func() {
		stopHeartbeats()
		hbWG.Wait()
	}()

	sigCh := make(chan os.Signal, 2)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(sigCh)

	for {
		mu.RLock()
		current := activeBundle
		mu.RUnlock()

		exitCode, restart, nextBundle, runErr := s.runChildOnce(ctx, current, sigCh, reloadCh)
		if runErr != nil {
			return exitCode, runErr
		}
		if !restart {
			return exitCode, nil
		}

		mu.Lock()
		activeBundle = nextBundle
		mu.Unlock()
	}
}

func (s *Supervisor) runChildOnce(
	ctx context.Context,
	bundle *client.RuntimeBundle,
	sigCh <-chan os.Signal,
	reloadCh <-chan *client.RuntimeBundle,
) (int, bool, *client.RuntimeBundle, error) {
	cmd := exec.Command(s.opts.Command[0], s.opts.Command[1:]...)
	cmd.Env = BuildProcessEnv(os.Environ(), bundle)
	cmd.Stdin = s.opts.Stdin
	cmd.Stdout = s.opts.Stdout
	cmd.Stderr = s.opts.Stderr

	if err := cmd.Start(); err != nil {
		return 1, false, nil, fmt.Errorf("start child process: %w", err)
	}

	waitDone := make(chan error, 1)
	go func() {
		waitDone <- cmd.Wait()
	}()

	for {
		select {
		case waitErr := <-waitDone:
			return exitCodeFromWait(waitErr), false, nil, nil

		case sig := <-sigCh:
			if cmd.Process != nil {
				_ = cmd.Process.Signal(sig)
			}
			waitErr := <-waitDone
			return exitCodeFromWait(waitErr), false, nil, nil

		case <-ctx.Done():
			if cmd.Process != nil {
				_ = cmd.Process.Signal(os.Interrupt)
			}
			waitErr := <-waitDone
			return exitCodeFromWait(waitErr), false, nil, nil

		case nextBundle := <-reloadCh:
			if !s.opts.Watch || nextBundle == nil {
				continue
			}
			if cmd.Process != nil {
				_ = cmd.Process.Signal(syscall.SIGTERM)
			}
			select {
			case <-waitDone:
			case <-time.After(3 * time.Second):
				if cmd.Process != nil {
					_ = cmd.Process.Kill()
				}
				<-waitDone
			}
			return 0, true, nextBundle, nil
		}
	}
}

func (s *Supervisor) runHeartbeatLoop(
	ctx context.Context,
	mu *sync.RWMutex,
	activeBundle **client.RuntimeBundle,
	reloadCh chan<- *client.RuntimeBundle,
) {
	hostname, _ := os.Hostname()
	sendOnce := func() {
		mu.RLock()
		b := *activeBundle
		mu.RUnlock()
		if b == nil {
			return
		}

		resp, err := s.api.SendHeartbeat(ctx, client.HeartbeatPayload{
			Project:                s.opts.Project,
			Service:                s.opts.Service,
			Environment:            s.opts.Environment,
			InstanceID:             s.opts.InstanceID,
			Hostname:               hostname,
			ClientType:             "CLI",
			ClientVersion:          s.opts.ClientVersion,
			ActiveConfigVersion:    b.VersionVector.ConfigVersion,
			ActiveResourceVersions: b.VersionVector.ResourceVersions,
			ActiveSecretVersions:   b.VersionVector.SecretVersions,
			BundleChecksum:         b.ETag,
		})
		if err != nil || resp == nil {
			return
		}

		if s.opts.Watch && (resp.ReloadRequired || (resp.LatestETag != "" && resp.LatestETag != b.ETag)) {
			nextBundle, notModified, fetchErr := s.api.FetchRuntimeBundle(
				ctx,
				s.opts.Project,
				s.opts.Service,
				s.opts.Environment,
				true,
				b.ETag,
			)
			if fetchErr == nil && !notModified && nextBundle != nil {
				select {
				case reloadCh <- nextBundle:
				default:
				}
			}
		}
	}

	sendOnce()

	for {
		delay := ComputeJitteredDelay(s.opts.HeartbeatInterval, nil)
		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
			sendOnce()
		}
	}
}

func exitCodeFromWait(err error) int {
	if err == nil {
		return 0
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return exitErr.ExitCode()
	}
	return 1
}

func generateInstanceID() string {
	host, err := os.Hostname()
	if err != nil || host == "" {
		host = "local"
	}
	buf := make([]byte, 4)
	_, _ = cryptorand.Read(buf)
	return fmt.Sprintf("cli-%s-%s", host, hex.EncodeToString(buf))
}
