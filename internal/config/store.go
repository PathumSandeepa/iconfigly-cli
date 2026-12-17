package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const (
	DefaultAPIURL        = "http://localhost:8080"
	requiredFileMode     = os.FileMode(0o600)
	requiredDirMode      = os.FileMode(0o700)
	EnvConfigPath        = "ICONFIGLY_CONFIG_PATH"
	EnvAPIURL            = "ICONFIGLY_API_URL"
	EnvToken             = "ICONFIGLY_TOKEN"
)

type Credentials struct {
	APIURL         string    `json:"api_url"`
	Token          string    `json:"token"`
	UserEmail      string    `json:"user_email"`
	OrganizationID string    `json:"organization_id,omitempty"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type Store struct {
	path string
}

func DefaultStorePath() (string, error) {
	if override := strings.TrimSpace(os.Getenv(EnvConfigPath)); override != "" {
		return override, nil
	}
	if xdg := strings.TrimSpace(os.Getenv("XDG_CONFIG_HOME")); xdg != "" {
		return filepath.Join(xdg, "iconfigly", "credentials.json"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolve home directory: %w", err)
	}
	return filepath.Join(home, ".config", "iconfigly", "credentials.json"), nil
}

func NewStore(path string) (*Store, error) {
	trimmed := strings.TrimSpace(path)
	if trimmed == "" {
		resolved, err := DefaultStorePath()
		if err != nil {
			return nil, err
		}
		trimmed = resolved
	}
	return &Store{path: trimmed}, nil
}

func (s *Store) Path() string {
	return s.path
}

func (s *Store) Save(creds Credentials) error {
	creds.APIURL = strings.TrimRight(strings.TrimSpace(creds.APIURL), "/")
	creds.Token = strings.TrimSpace(creds.Token)
	creds.UserEmail = strings.TrimSpace(creds.UserEmail)

	if creds.APIURL == "" {
		return errors.New("api_url is required")
	}
	if creds.Token == "" {
		return errors.New("token is required")
	}
	if creds.UpdatedAt.IsZero() {
		creds.UpdatedAt = time.Now().UTC().Truncate(time.Second)
	}

	dir := filepath.Dir(s.path)
	if err := os.MkdirAll(dir, requiredDirMode); err != nil {
		return fmt.Errorf("create credentials directory: %w", err)
	}

	payload, err := json.MarshalIndent(creds, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal credentials: %w", err)
	}
	payload = append(payload, '\n')

	tmpPath := s.path + ".tmp"
	f, err := os.OpenFile(tmpPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, requiredFileMode)
	if err != nil {
		return fmt.Errorf("open temp credentials file: %w", err)
	}
	if _, err := f.Write(payload); err != nil {
		_ = f.Close()
		_ = os.Remove(tmpPath)
		return fmt.Errorf("write credentials file: %w", err)
	}
	if err := f.Close(); err != nil {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("close credentials file: %w", err)
	}

	if err := os.Rename(tmpPath, s.path); err != nil {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("commit credentials file: %w", err)
	}

	if err := os.Chmod(s.path, requiredFileMode); err != nil {
		return fmt.Errorf("set 0600 permissions on credentials file: %w", err)
	}

	return nil
}

func (s *Store) Load() (Credentials, error) {
	info, err := os.Stat(s.path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return Credentials{}, fmt.Errorf("credentials not found at %s; run 'iconfigly login' first", s.path)
		}
		return Credentials{}, fmt.Errorf("stat credentials file: %w", err)
	}

	if runtime.GOOS != "windows" {
		mode := info.Mode().Perm()
		if mode&0o077 != 0 {
			return Credentials{}, fmt.Errorf("insecure permissions (%04o) on %s; expected 0600 (run: chmod 0600 %s)", mode, s.path, s.path)
		}
	}

	raw, err := os.ReadFile(s.path)
	if err != nil {
		return Credentials{}, fmt.Errorf("read credentials file: %w", err)
	}

	var creds Credentials
	if err := json.Unmarshal(raw, &creds); err != nil {
		return Credentials{}, fmt.Errorf("parse credentials file: %w", err)
	}
	if strings.TrimSpace(creds.Token) == "" {
		return Credentials{}, fmt.Errorf("credentials file %s does not contain a token", s.path)
	}
	creds.APIURL = strings.TrimRight(strings.TrimSpace(creds.APIURL), "/")

	return creds, nil
}

func (s *Store) ResolveAuth(flagAPIURL string) (string, string, error) {
	apiURL := strings.TrimRight(strings.TrimSpace(flagAPIURL), "/")
	if apiURL == "" {
		apiURL = strings.TrimRight(strings.TrimSpace(os.Getenv(EnvAPIURL)), "/")
	}

	token := strings.TrimSpace(os.Getenv(EnvToken))
	if token != "" {
		if apiURL == "" {
			if creds, err := s.Load(); err == nil && creds.APIURL != "" {
				apiURL = creds.APIURL
			}
		}
		if apiURL == "" {
			apiURL = DefaultAPIURL
		}
		return apiURL, token, nil
	}

	creds, err := s.Load()
	if err != nil {
		return "", "", err
	}

	if apiURL == "" {
		apiURL = creds.APIURL
	}
	if apiURL == "" {
		apiURL = DefaultAPIURL
	}

	return apiURL, creds.Token, nil
}
