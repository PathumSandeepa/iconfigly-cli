package config

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestStoreSaveLoadAndPermissions(t *testing.T) {
	dir := t.TempDir()
	credPath := filepath.Join(dir, "iconfigly", "credentials.json")

	store, err := NewStore(credPath)
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}

	want := Credentials{
		APIURL:         "http://api:8080/",
		Token:          "icfg_pat_secret_token",
		UserEmail:      "lead@iconfigly.dev",
		OrganizationID: "0192e226-9f44-7f1b-a951-8728d48bb701",
	}

	if err := store.Save(want); err != nil {
		t.Fatalf("Save: %v", err)
	}

	info, err := os.Stat(credPath)
	if err != nil {
		t.Fatalf("Stat: %v", err)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Fatalf("expected 0600 permissions, got %04o", info.Mode().Perm())
	}

	got, err := store.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got.APIURL != "http://api:8080" || got.Token != want.Token || got.UserEmail != want.UserEmail {
		t.Fatalf("loaded credentials mismatch: got %+v", got)
	}

	if runtime.GOOS != "windows" {
		if err := os.Chmod(credPath, 0o644); err != nil {
			t.Fatalf("Chmod 0644: %v", err)
		}
		_, loadErr := store.Load()
		if loadErr == nil || !strings.Contains(loadErr.Error(), "insecure permissions") {
			t.Fatalf("expected insecure permissions error for 0644 file, got %v", loadErr)
		}
	}
}

func TestStoreResolveAuthPrecedence(t *testing.T) {
	dir := t.TempDir()
	credPath := filepath.Join(dir, "credentials.json")
	store, err := NewStore(credPath)
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}

	if err := store.Save(Credentials{
		APIURL: "http://saved:8080",
		Token:  "icfg_pat_saved",
	}); err != nil {
		t.Fatalf("Save: %v", err)
	}

	t.Setenv(EnvAPIURL, "")
	t.Setenv(EnvToken, "")

	apiURL, token, err := store.ResolveAuth("")
	if err != nil || apiURL != "http://saved:8080" || token != "icfg_pat_saved" {
		t.Fatalf("expected saved creds, got url=%q token=%q err=%v", apiURL, token, err)
	}

	t.Setenv(EnvAPIURL, "http://env:8080")
	t.Setenv(EnvToken, "icfg_pat_env")
	apiURL, token, err = store.ResolveAuth("http://flag:8080/")
	if err != nil || apiURL != "http://flag:8080" || token != "icfg_pat_env" {
		t.Fatalf("expected flag url + env token, got url=%q token=%q err=%v", apiURL, token, err)
	}
}
