package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadEnvKeepsVariablesThatHaveAValue(t *testing.T) {
	path := filepath.Join(t.TempDir(), "keys.env")
	content := "# comment\nVIDI_TEST_SET=from-file\nVIDI_TEST_EMPTY=from-file\nVIDI_TEST_UNSET = from-file \n\nnot a pair\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("VIDI_TEST_SET", "from-env")
	t.Setenv("VIDI_TEST_EMPTY", "")
	t.Setenv("VIDI_TEST_UNSET", "")
	os.Unsetenv("VIDI_TEST_UNSET")

	loadEnv(path)

	if got := os.Getenv("VIDI_TEST_SET"); got != "from-env" {
		t.Errorf("VIDI_TEST_SET = %q, want the environment's value", got)
	}
	for _, key := range []string{"VIDI_TEST_EMPTY", "VIDI_TEST_UNSET"} {
		if got := os.Getenv(key); got != "from-file" {
			t.Errorf("%s = %q, want the file's value", key, got)
		}
	}
}
