package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"
)

const maxSSOConfigBytes = 64 * 1024

// Startup-only application configuration. It never writes a config file or
// changes a LaunchAgent/global environment; existing process values always win.
func loadSSOConfigFile() error {
	path, explicit := os.LookupEnv("VIDI_SSO_CONFIG")
	if explicit {
		if strings.TrimSpace(path) == "" {
			return fmt.Errorf("VIDI_SSO_CONFIG must name a file when set")
		}
	} else {
		home, err := os.UserHomeDir()
		if err != nil {
			return fmt.Errorf("locate default Vidi SSO config: %w", err)
		}
		path = filepath.Join(home, ".config", "vidi", "sso.json")
	}
	before, err := os.Lstat(path)
	if err != nil {
		if !explicit && os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("inspect Vidi SSO config: %w", err)
	}
	if err := protectedSSOFile(before); err != nil {
		return err
	}
	// Refuse symlink swaps and avoid blocking on a substituted FIFO. Check the
	// opened descriptor as well as the directory entry before trusting contents.
	file, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		return fmt.Errorf("open Vidi SSO config: %w", err)
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return fmt.Errorf("stat Vidi SSO config: %w", err)
	}
	if !os.SameFile(before, info) {
		return fmt.Errorf("Vidi SSO config changed while opening")
	}
	if err := protectedSSOFile(info); err != nil {
		return err
	}
	data, err := io.ReadAll(io.LimitReader(file, maxSSOConfigBytes+1))
	if err != nil {
		return fmt.Errorf("read Vidi SSO config: %w", err)
	}
	if len(data) > maxSSOConfigBytes {
		return fmt.Errorf("Vidi SSO config exceeds 64 KiB")
	}
	values, err := parseSSOFile(data)
	if err != nil {
		return err
	}
	// All syntax, keys and values are validated before applying any settings.
	// LookupEnv deliberately distinguishes an intentional empty value from unset.
	for key, value := range values {
		if _, present := os.LookupEnv(key); !present {
			if err := os.Setenv(key, value); err != nil {
				return fmt.Errorf("apply Vidi SSO setting %s: %w", key, err)
			}
		}
	}
	return nil
}

func protectedSSOFile(info os.FileInfo) error {
	if !info.Mode().IsRegular() {
		return fmt.Errorf("Vidi SSO config must be a regular file, not a symlink or directory")
	}
	if mode := info.Mode().Perm(); mode != 0600 && mode != 0400 {
		return fmt.Errorf("Vidi SSO config must have owner-only permissions 0600 or 0400")
	}
	owner, ok := info.Sys().(*syscall.Stat_t)
	if !ok || uint64(owner.Uid) != uint64(os.Geteuid()) {
		return fmt.Errorf("Vidi SSO config must be owned by the app process user")
	}
	return nil
}

func allowedSSOFileKey(key string) bool {
	switch key {
	case "SSO_ENABLED", "SSO_ISSUER", "SSO_AUDIENCE", "SSO_JWT_SECRET", "SSO_PUBLIC_URL", "SSO_REDIRECT_HOST", "HOST":
		return true
	default:
		return false
	}
}

func parseSSOFile(data []byte) (map[string]string, error) {
	// Token parsing rejects duplicate keys and JSON null (which unmarshalling
	// into map[string]string would otherwise silently accept as an empty value).
	decoder := json.NewDecoder(bytes.NewReader(data))
	token, err := decoder.Token()
	if err != nil || token != json.Delim('{') {
		return nil, fmt.Errorf("Vidi SSO config must be a JSON object of string settings")
	}
	values := make(map[string]string)
	for decoder.More() {
		token, err = decoder.Token()
		key, ok := token.(string)
		if err != nil || !ok {
			return nil, fmt.Errorf("invalid Vidi SSO config key")
		}
		if !allowedSSOFileKey(key) {
			return nil, fmt.Errorf("Vidi SSO config contains an unknown setting")
		}
		if _, duplicate := values[key]; duplicate {
			return nil, fmt.Errorf("Vidi SSO config contains a duplicate setting")
		}
		token, err = decoder.Token()
		value, ok := token.(string)
		if err != nil || !ok || strings.ContainsRune(value, '\x00') {
			return nil, fmt.Errorf("Vidi SSO config values must be strings without NUL characters")
		}
		values[key] = value
	}
	token, err = decoder.Token()
	if err != nil || token != json.Delim('}') {
		return nil, fmt.Errorf("invalid Vidi SSO config object")
	}
	if _, err = decoder.Token(); err != io.EOF {
		return nil, fmt.Errorf("Vidi SSO config must contain exactly one JSON object")
	}
	return values, nil
}
