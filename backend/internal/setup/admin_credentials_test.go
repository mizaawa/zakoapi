package setup

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAdminHandoffPrivateAndOnlyGeneratedFields(t *testing.T) {
	dir := t.TempDir()
	admin := AdminConfig{Email: "new@example.test", Password: "test-value"}
	for _, tc := range []struct {
		email, password bool
		want            string
	}{
		{true, false, "ADMIN_EMAIL=new@example.test\n"},
		{false, true, "ADMIN_PASSWORD=test-value\n"},
		{true, true, "ADMIN_EMAIL=new@example.test\nADMIN_PASSWORD=test-value\n"},
	} {
		name, err := writeGeneratedAdminCredentials(dir, admin, tc.email, tc.password)
		if err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(name)
		if err != nil || string(data) != tc.want {
			t.Fatal("only generated values may be written")
		}
		info, err := os.Stat(name)
		if err != nil || info.Mode().Perm() != 0600 {
			t.Fatal("initial credentials must be owner-only")
		}
	}
	if files, err := os.ReadDir(dir); err != nil || len(files) != 3 {
		t.Fatal("previous credential file was overwritten")
	}
}

func TestAdminHandoffRequiresWritableDataDir(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "does-not-exist")
	if name, err := writeGeneratedAdminCredentials(dir, AdminConfig{}, true, true); err == nil || name != "" {
		t.Fatal("unavailable data directory must fail closed")
	}
}
