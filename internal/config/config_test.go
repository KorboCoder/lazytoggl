package config

import (
	"errors"
	"testing"

	"github.com/zalando/go-keyring"
)

// Load/Save go through os.UserConfigDir, which on darwin resolves to
// $HOME/Library/Application Support — redirecting HOME isolates the test
// from the real machine's config.
func TestSaveAndLoadRoundTrip(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	if err := Save(Config{WorkspaceID: 42}); err != nil {
		t.Fatalf("Save: %v", err)
	}
	c, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if c.WorkspaceID != 42 {
		t.Fatalf("WorkspaceID = %d, want 42", c.WorkspaceID)
	}
}

func TestLoadWithoutFileReturnsZeroValue(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	c, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if c.WorkspaceID != 0 {
		t.Fatalf("WorkspaceID = %d, want 0 for a missing config file", c.WorkspaceID)
	}
}

// LoadToken's env-var override must short-circuit before touching the OS
// keychain, so this is testable without real credential storage.
func TestLoadTokenPrefersEnvVar(t *testing.T) {
	t.Setenv(EnvToken, "env-token-value")

	tok, err := LoadToken()
	if err != nil {
		t.Fatalf("LoadToken: %v", err)
	}
	if tok != "env-token-value" {
		t.Fatalf("token = %q, want the env var value", tok)
	}
}

// A Linux box with no Secret Service provider fails every keychain call
// with a D-Bus error, not ErrNotFound. That must surface as ErrNoKeychain
// so the caller can onboard without saving instead of quitting.
func TestLoadTokenWithoutKeychainReportsErrNoKeychain(t *testing.T) {
	t.Setenv(EnvToken, "")
	keyring.MockInitWithError(errors.New("The name is not activatable"))
	t.Cleanup(keyring.MockInit)

	tok, err := LoadToken()
	if !errors.Is(err, ErrNoKeychain) {
		t.Fatalf("err = %v, want ErrNoKeychain", err)
	}
	if tok != "" {
		t.Fatalf("token = %q, want empty", tok)
	}
}

func TestSaveTokenWithoutKeychainReportsErrNoKeychain(t *testing.T) {
	keyring.MockInitWithError(errors.New("The name is not activatable"))
	t.Cleanup(keyring.MockInit)

	if err := SaveToken("tok"); !errors.Is(err, ErrNoKeychain) {
		t.Fatalf("err = %v, want ErrNoKeychain", err)
	}
}

func TestLoadTokenWithEmptyKeychainMeansOnboard(t *testing.T) {
	t.Setenv(EnvToken, "")
	keyring.MockInit()

	tok, err := LoadToken()
	if err != nil || tok != "" {
		t.Fatalf("LoadToken = %q, %v; want empty and nil", tok, err)
	}
}
