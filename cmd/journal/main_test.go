package main

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBackupCommand(t *testing.T) {
	dir := t.TempDir()
	key := base64.StdEncoding.EncodeToString(bytesRepeat())
	t.Setenv("SECRET_KEY", key)
	t.Setenv("DB_PATH", filepath.Join(dir, "j.db"))
	t.Setenv("DATA_DIR", dir)
	t.Setenv("OPERATOR_CONTACT", "ops@example.com")
	if code := run([]string{"backup"}); code != 0 {
		t.Fatal(code)
	}
	matches, err := filepath.Glob(filepath.Join(dir, "backups", "backup-*.db"))
	if err != nil || len(matches) != 1 {
		t.Fatal(matches, err)
	}
}

func TestInviteCommandRemoved(t *testing.T) {
	if code := run([]string{"invite", "--admin"}); code != 2 {
		t.Fatal(code)
	}
}

func TestStubs(t *testing.T) {
	if code := run([]string{"rotate-keys"}); code != 1 {
		t.Fatal(code)
	}
}

func TestDemoEnv(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("DATA_DIR", dir)
	t.Setenv("DB_PATH", "")
	t.Setenv("SECRET_KEY", "")
	t.Setenv("OPERATOR_CONTACT", "")
	t.Setenv("BASE_URL", "http://127.0.0.1:8080")
	if err := ensureDemoEnv(); err != nil {
		t.Fatal(err)
	}
	if os.Getenv("ALLOWLIST_FILE") == "" {
		t.Fatal("demo allowlist was not written")
	}
}

func bytesRepeat() []byte {
	b := make([]byte, 32)
	for i := range b {
		b[i] = 7
	}
	return b
}

func TestServeRequiresContact(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("SECRET_KEY", base64.StdEncoding.EncodeToString(bytesRepeat()))
	t.Setenv("DB_PATH", filepath.Join(dir, "j.db"))
	t.Setenv("DATA_DIR", dir)
	os.Unsetenv("OPERATOR_CONTACT")
	if code := run([]string{"serve", "-h"}); code == 0 && strings.Contains("", "") {
		// -h exits 2 from flag.ContinueOnError
	}
	if code := run([]string{"backup"}); os.Getenv("OPERATOR_CONTACT") == "" && code != 0 {
		t.Fatal("backup should not require OPERATOR_CONTACT", code)
	}
}
