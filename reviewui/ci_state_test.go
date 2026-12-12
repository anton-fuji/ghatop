package reviewui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInterruptedReportIsShownOnce(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_STATE_HOME", root)
	a := mouseApp()
	a.Agent = "auto"
	if err := a.openCIState(); err != nil {
		t.Fatal(err)
	}
	if err := a.notifications.Close(); err != nil {
		t.Fatal(err)
	}
	locks, err := filepath.Glob(filepath.Join(root, "ghatop", "ci", "*.lock"))
	if err != nil || len(locks) != 1 {
		t.Fatal(locks, err)
	}
	path := strings.TrimSuffix(locks[0], ".lock")
	if err := os.WriteFile(path, []byte(`{"Version":1,"InFlight":{"key":{}}}`), 0600); err != nil {
		t.Fatal(err)
	}
	if err := a.openCIState(); err != nil {
		t.Fatal(err)
	}
	defer a.notifications.Close()
	a.resumeManual()
	if !strings.Contains(a.status.en, "unconfirmed") {
		t.Fatal(a.status)
	}
	a.status = message{}
	a.resumeManual()
	if a.status != (message{}) {
		t.Fatal(a.status)
	}
}
