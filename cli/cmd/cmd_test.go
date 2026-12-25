package cmd

import (
	"bytes"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/pflag"
)

// run executes infra-cli in an empty directory, or the one of an earlier call.
func run(t *testing.T, stdin string, args ...string) (string, error) {
	t.Helper()
	// Flags keep their values between calls, because the commands are global.
	for _, c := range append(rootCmd.Commands(), append(secretsCmd.Commands(), migrateCmd.Commands()...)...) {
		c.Flags().VisitAll(func(f *pflag.Flag) { _ = f.Value.Set(f.DefValue); f.Changed = false })
	}
	cfgFile = ""
	var out bytes.Buffer
	rootCmd.SetArgs(args)
	rootCmd.SetIn(strings.NewReader(stdin))
	rootCmd.SetOut(&out)
	rootCmd.SetErr(&out)
	err := rootCmd.Execute()
	return out.String(), err
}

func write(t *testing.T, name, content string) {
	t.Helper()
	if err := os.WriteFile(name, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestSecrets(t *testing.T) {
	t.Chdir(t.TempDir())
	write(t, "a.key", strings.Repeat("ab", 32)+"\n")
	write(t, "b.key", strings.Repeat("cd", 32))
	write(t, "short.key", "abcd")

	if _, err := run(t, "s3cret value\n", "secrets", "set", "DB", "--key-file", "a.key"); err != nil {
		t.Fatal(err)
	}
	stored, _ := os.ReadFile(secretsFileName)
	if strings.Contains(string(stored), "s3cret") {
		t.Error("the secret is stored in plain text")
	}
	if out, err := run(t, "", "secrets", "get", "DB", "--key-file", "a.key"); err != nil || out != "s3cret value\n" {
		t.Errorf("got %q, %v", out, err)
	}
	if out, _ := run(t, "", "secrets", "list"); !strings.Contains(out, "DB") {
		t.Errorf("list: %q", out)
	}
	for name, args := range map[string][]string{
		"wrong key":   {"secrets", "get", "DB", "--key-file", "b.key"},
		"short key":   {"secrets", "get", "DB", "--key-file", "short.key"},
		"unknown":     {"secrets", "get", "NOPE", "--key-file", "a.key"},
		"empty value": {"secrets", "set", "EMPTY", "--key-file", "a.key"},
	} {
		if _, err := run(t, "", args...); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
	if _, err := run(t, "", "secrets", "delete", "DB"); err != nil {
		t.Error(err)
	}
	if out, _ := run(t, "", "secrets", "list"); strings.Contains(out, "DB") {
		t.Error("the secret is still there")
	}
}

func TestHealthFailsIfOneServiceIsDown(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/ok" {
			w.WriteHeader(http.StatusServiceUnavailable)
		}
	}))
	defer srv.Close()
	t.Chdir(t.TempDir())
	t.Setenv("HOME", t.TempDir())

	if _, err := run(t, "", "health"); err == nil || !strings.Contains(err.Error(), ".infra-cli.yaml") {
		t.Errorf("without configuration: %v", err)
	}
	write(t, ".infra-cli.yaml", "services:\n  Good:\n    image: x\n    health_url: "+srv.URL+"/ok\n  bad:\n    image: x\n    health_url: "+srv.URL+"/bad\n")
	if out, err := run(t, "", "health", "Good"); err != nil {
		t.Errorf("%v\n%s", err, out)
	}
	if out, err := run(t, "", "health"); err == nil || !strings.Contains(out, "HTTP 503") {
		t.Errorf("%v\n%s", err, out)
	}
	write(t, ".infra-cli.yaml", "services:\n  good:\n    imgae: x\n")
	if _, err := run(t, "", "health"); err == nil {
		t.Error("a misspelled setting was accepted")
	}
}

// Needs a throwaway PostgreSQL database in TEST_DATABASE_URL.
func TestMigrate(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	db, err := sql.Open("pgx/v5", url)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	reset := "DROP TABLE IF EXISTS schema_migrations, m_one, m_two"
	if _, err := db.Exec(reset); err != nil {
		t.Fatal(err)
	}
	defer func() { _, _ = db.Exec(reset) }()

	dir := t.TempDir()
	write(t, filepath.Join(dir, "000001_one.up.sql"), "CREATE TABLE m_one (id int)")
	write(t, filepath.Join(dir, "000001_one.down.sql"), "DROP TABLE m_one")
	write(t, filepath.Join(dir, "000002_two.up.sql"), "CREATE TABLE m_two (id int)")
	write(t, filepath.Join(dir, "000002_two.down.sql"), "DROP TABLE m_two")

	if _, err := run(t, "", "migrate", "status", "--dir", dir); err == nil {
		t.Error("expected an error without DATABASE_URL")
	}
	t.Setenv("DATABASE_URL", url)
	for _, step := range []struct {
		args []string
		want string
	}{
		{[]string{"up", "--dry-run"}, "Version 0, 2 pending\n  000001_one\n  000002_two\n"},
		{[]string{"up", "--steps", "1"}, "Database is at version 1\n"},
		{[]string{"status"}, "Version 1, 1 pending\n  000002_two\n"},
		{[]string{"up"}, "Database is at version 2\n"},
		{[]string{"up"}, "Database is at version 2\n"},
		{[]string{"down"}, "Database is at version 1\n"},
		{[]string{"down", "--steps", "5"}, "Database is at version 0\n"},
	} {
		out, err := run(t, "", append([]string{"migrate", "--dir", dir}, step.args...)...)
		if err != nil || !strings.HasSuffix(out, step.want) {
			t.Fatalf("migrate %v: %v\ngot  %q\nwant %q", step.args, err, out, step.want)
		}
	}

	write(t, filepath.Join(dir, "000001_one.up.sql"), "CREATE TABEL oops")
	if _, err := run(t, "", "migrate", "--dir", dir, "up"); err == nil {
		t.Error("a broken migration was reported as success")
	}
	if _, err := run(t, "", "migrate", "--dir", dir, "up"); err == nil || !strings.Contains(err.Error(), "half way") {
		t.Errorf("after a broken migration: %v", err)
	}
}
