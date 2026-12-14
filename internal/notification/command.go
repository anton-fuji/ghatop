package notification

import (
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"unicode"
)

// OpenCommand resolves the executable once, before loading queued reports.
// A future PATH change cannot redirect a running watcher or resume another
// executable's delivery history. The command receives no arguments.
func (e *Engine) OpenCommand(repo, scope, executable string) (string, error) {
	path, err := exec.LookPath(executable)
	if err != nil {
		return "", fmt.Errorf("--agent-command: %w", err)
	}
	path, err = filepath.Abs(path)
	if err != nil {
		return "", err
	}
	path, err = filepath.EvalSymlinks(path)
	if err != nil {
		return "", err
	}
	if strings.ContainsFunc(path, unicode.IsControl) {
		return "", errors.New("--agent-command: invalid executable path")
	}
	label := "exec:" + filepath.Base(path)
	if err := e.open(repo, scope, label, path); err != nil {
		return "", err
	}
	return label, nil
}
