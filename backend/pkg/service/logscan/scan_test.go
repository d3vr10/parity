package logscan_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/parity/parity/pkg/service/logscan"
)

func TestPilotServicesNoSensitiveLogKeys(t *testing.T) {
	root := filepath.Clean(filepath.Join("..", "..", ".."))
	targets := []string{
		filepath.Join(root, "services", "chat"),
		filepath.Join(root, "services", "profiles"),
		filepath.Join(root, "services", "gateway", "internal", "api"),
		filepath.Join(root, "services", "identity", "internal", "httpapi"),
	}
	var violations []string
	for _, dir := range targets {
		v, err := logscan.ScanTree(dir)
		if err != nil {
			t.Fatalf("scan %s: %v", dir, err)
		}
		violations = append(violations, v...)
	}
	if len(violations) > 0 {
		t.Fatalf("sensitive log keys:\n%s", strings.Join(violations, "\n"))
	}
}
