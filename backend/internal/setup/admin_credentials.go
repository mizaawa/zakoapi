package setup

import (
	"fmt"
	"os"
	"strings"
)

type AdminConfig struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// CreateTemp creates a unique file with mode 0600. Never duplicate operator-supplied secrets.
func writeGeneratedAdminCredentials(dir string, admin AdminConfig, emailGenerated, passwordGenerated bool) (string, error) {
	f, err := os.CreateTemp(dir, ".initial-admin-*")
	if err != nil {
		return "", err
	}
	var data strings.Builder
	if emailGenerated {
		fmt.Fprintf(&data, "ADMIN_EMAIL=%s\n", admin.Email)
	}
	if passwordGenerated {
		fmt.Fprintf(&data, "ADMIN_PASSWORD=%s\n", admin.Password)
	}
	if _, err = f.WriteString(data.String()); err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		_ = os.Remove(f.Name())
		return "", err
	}
	return f.Name(), nil
}
