package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func isolatedSSOHome(t *testing.T) (string, string) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	for _, key := range []string{"VIDI_SSO_CONFIG", "SSO_ENABLED", "SSO_ISSUER", "SSO_AUDIENCE", "SSO_JWT_SECRET", "SSO_PUBLIC_URL", "SSO_REDIRECT_HOST", "HOST"} {
		t.Setenv(key, "")
		if err := os.Unsetenv(key); err != nil {
			t.Fatal(err)
		}
	}
	return home, filepath.Join(home, ".config", "vidi", "sso.json")
}
func writeSSOFixture(t *testing.T, path, content string, mode os.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, mode); err != nil {
		t.Fatal(err)
	}
}
func TestSSOFileAbsentDefault(t *testing.T) {
	_, _ = isolatedSSOHome(t)
	if err := loadSSOConfigFile(); err != nil {
		t.Fatal(err)
	}
	c, err := loadSSOConfig(os.Getenv)
	if err != nil || c.enabled {
		t.Fatalf("not dormant: enabled=%v err=%v", c.enabled, err)
	}
	if appAddress() != "127.0.0.1:8794" {
		t.Fatal(appAddress())
	}
}
func TestSSOFileDefaultAndExplicit(t *testing.T) {
	for _, explicit := range []bool{false, true} {
		t.Run(map[bool]string{false: "default", true: "explicit"}[explicit], func(t *testing.T) {
			home, path := isolatedSSOHome(t)
			if explicit {
				// An explicitly chosen file is used instead of even a malformed default.
				writeSSOFixture(t, path, "invalid", 0600)
				path = filepath.Join(home, "dedicated-provider.json")
				t.Setenv("VIDI_SSO_CONFIG", path)
			}
			fixture := `{"SSO_ENABLED":"1","SSO_ISSUER":"https://login.example/vidi/","SSO_AUDIENCE":"vidi-dedicated","SSO_JWT_SECRET":"` + strings.Repeat("test-only-", 4) + `","SSO_PUBLIC_URL":"https://vidi.example.com","HOST":"127.0.0.1"}`
			writeSSOFixture(t, path, fixture, 0600)
			if err := loadSSOConfigFile(); err != nil {
				t.Fatal(err)
			}
			c, err := loadSSOConfig(os.Getenv)
			if err != nil || !c.enabled || c.issuer != "https://login.example/vidi/" || c.audience != "vidi-dedicated" || c.publicURL != testPublicURL || string(c.secret) != strings.Repeat("test-only-", 4) {
				t.Fatalf("configuration did not load correctly (err=%v)", err)
			}
			if os.Getenv("HOST") != "127.0.0.1" || appAddress() != "127.0.0.1:8794" {
				t.Fatal("HOST was not loaded")
			}
			info, err := os.Stat(path)
			if err != nil || info.Mode().Perm() != 0600 {
				t.Fatal("loader altered fixture permissions")
			}
		})
	}
}
func TestSSOFileProcessEnvironmentWins(t *testing.T) {
	_, path := isolatedSSOHome(t)
	writeSSOFixture(t, path, `{"SSO_ENABLED":"1","SSO_ISSUER":"file-issuer","SSO_AUDIENCE":"file-audience","HOST":"127.0.0.1"}`, 0600)
	t.Setenv("SSO_ENABLED", "0")
	t.Setenv("SSO_ISSUER", "") // Present but intentionally empty still wins.
	t.Setenv("HOST", "::1")
	if err := loadSSOConfigFile(); err != nil {
		t.Fatal(err)
	}
	if os.Getenv("SSO_ENABLED") != "0" || os.Getenv("SSO_ISSUER") != "" || os.Getenv("SSO_AUDIENCE") != "file-audience" || appAddress() != "[::1]:8794" {
		t.Fatal("process environment precedence violated")
	}
}
func TestSSOFileExplicitMissingOrEmpty(t *testing.T) {
	for _, empty := range []bool{false, true} {
		t.Run(map[bool]string{false: "missing", true: "empty"}[empty], func(t *testing.T) {
			home, _ := isolatedSSOHome(t)
			path := filepath.Join(home, "missing.json")
			if empty {
				path = ""
			}
			t.Setenv("VIDI_SSO_CONFIG", path)
			if err := loadSSOConfigFile(); err == nil {
				t.Fatal("explicit missing/empty file accepted")
			}
		})
	}
}
func TestSSOFileInvalidIsAtomic(t *testing.T) {
	for _, content := range []string{
		``, `invalid`, `null`, `[]`, `"object"`,
		`{"SSO_ENABLED":"1",}`, `{"SSO_ENABLED":"1"} {}`,
		`{"SSO_ENABLED":1}`, `{"SSO_ENABLED":true}`, `{"SSO_ENABLED":null}`,
		`{"SSO_ENABLED":[]}`, `{"SSO_ENABLED":{}}`,
		`{"SSO_ENABLED":"1","SSO_ENABELD":"1"}`,
		`{"SSO_ENABLED":"1","VIDI_SSO_CONFIG":"somewhere"}`,
		`{"SSO_ENABLED":"1","SSO_ENABLED":"0"}`,
		`{"SSO_ENABLED":"1","SSO_JWT_SECRET":"secret\u0000value"}`,
	} {
		t.Run(content, func(t *testing.T) {
			_, path := isolatedSSOHome(t)
			writeSSOFixture(t, path, content, 0600)
			// Invalid files must fail even if process env would otherwise disable SSO.
			t.Setenv("HOST", "127.0.0.1")
			if err := loadSSOConfigFile(); err == nil {
				t.Fatal("invalid config accepted")
			}
			if _, ok := os.LookupEnv("SSO_ENABLED"); ok {
				t.Fatal("invalid file partially applied")
			}
			if os.Getenv("HOST") != "127.0.0.1" {
				t.Fatal("existing environment changed")
			}
		})
	}
}
func TestSSOFilePermissions(t *testing.T) {
	for _, mode := range []os.FileMode{0600, 0400, 0644, 0640, 0620, 0604, 0700, 0000, 0200} {
		t.Run(mode.String(), func(t *testing.T) {
			_, path := isolatedSSOHome(t)
			writeSSOFixture(t, path, `{"SSO_ENABLED":"0"}`, mode)
			err := loadSSOConfigFile()
			if mode == 0600 || mode == 0400 {
				if err != nil {
					t.Fatal(err)
				}
			} else if err == nil {
				t.Fatal("unprotected/unreadable file accepted")
			}
		})
	}
}
func TestSSOFileNonregularAndSymlink(t *testing.T) {
	for _, kind := range []string{"directory", "symlink", "dangling-symlink"} {
		t.Run(kind, func(t *testing.T) {
			home, path := isolatedSSOHome(t)
			if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
				t.Fatal(err)
			}
			switch kind {
			case "directory":
				if err := os.Mkdir(path, 0700); err != nil {
					t.Fatal(err)
				}
			default:
				target := filepath.Join(home, "target.json")
				if kind == "symlink" {
					writeSSOFixture(t, target, `{"SSO_ENABLED":"0"}`, 0600)
				}
				if err := os.Symlink(target, path); err != nil {
					t.Fatal(err)
				}
			}
			if err := loadSSOConfigFile(); err == nil {
				t.Fatal("nonregular config accepted")
			}
		})
	}
}
func TestSSOFileEmptyObjectAndSizeLimit(t *testing.T) {
	_, path := isolatedSSOHome(t)
	writeSSOFixture(t, path, "{}\n", 0600)
	if err := loadSSOConfigFile(); err != nil {
		t.Fatal(err)
	}
	if _, exists := os.LookupEnv("SSO_ENABLED"); exists {
		t.Fatal("empty object populated settings")
	}
	writeSSOFixture(t, path, `{"SSO_ENABLED":"1","SSO_JWT_SECRET":"`+strings.Repeat("x", maxSSOConfigBytes)+`"}`, 0600)
	if err := loadSSOConfigFile(); err == nil {
		t.Fatal("oversized config accepted")
	}
	if _, exists := os.LookupEnv("SSO_ENABLED"); exists {
		t.Fatal("oversized file partially applied")
	}
}

func TestSSOFileInvalidSemanticConfigStillFails(t *testing.T) {
	_, path := isolatedSSOHome(t)
	writeSSOFixture(t, path, `{"SSO_ENABLED":"1","SSO_JWT_SECRET":"short","SSO_ISSUER":"issuer","SSO_AUDIENCE":"audience"}`, 0600)
	if err := loadSSOConfigFile(); err != nil {
		t.Fatal(err)
	}
	if _, err := loadSSOConfig(os.Getenv); err == nil {
		t.Fatal("semantic security validation bypassed")
	}
}
