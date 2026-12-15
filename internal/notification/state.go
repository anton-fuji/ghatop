package notification

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/anton-fuji/ghatop/review"
)

// Persist identifiers, not PR bodies, logs or complete messages. Pending
// manual reports are rebuilt from a new successful GitHub snapshot.
type savedReport struct {
	ID            string
	Agent         string
	Step          string `json:",omitempty"`
	BaselineRunID int64  `json:",omitempty"`
	BaselineJobID int64  `json:",omitempty"`
}

// Status retains the localized descriptions stored in v1 snapshots.
// They are rendered by callers and never used as routing decisions.
type Status struct{ JA, EN string }

var (
	delivered       = Status{"共有済み", "Delivered"}
	unverified      = Status{"作業場所を確認できず未送信", "Worktree unverified · not sent"}
	busy            = Status{"作業中 · 再試行待ち", "Busy · retry pending"}
	unconfirmed     = Status{"送信未確認", "Unconfirmed"}
	deliveryError   = Status{"送信エラー", "Delivery error"}
	recoveredStatus = Status{"CI復旧", "Recovered"}
	newCommit       = Status{"新しいコミット", "New commit"}
	rerun           = Status{"CI再実行", "CI rerun"}
)

type savedRoute struct {
	Agent, SHA string
	Status
	Recovered bool
}

type snapshot struct {
	Version     int
	Baseline    bool
	Seen        map[string]struct{}
	Pinned      map[string]string
	History     map[int]savedRoute
	Manual      []savedReport
	InFlight    map[string]struct{}
	AbsentSince map[string]int64 `json:",omitempty"`
}

type stateFile struct {
	lock        *os.File
	path        string
	previous    []byte
	absentSince map[string]int64
	pending     []savedReport
	interrupted bool
	err         error
}

func (e *Engine) Err() error {
	if e.store == nil {
		return nil
	}
	return e.store.err
}

func (e *Engine) Close() error {
	if e.store == nil {
		return nil
	}
	return e.store.lock.Close()
}

// Open acquires the unique writer lock for the requested delivery scope.
func (e *Engine) Open(repo, scope, agent string) error {
	return e.open(repo, scope, agent, "")
}

func (e *Engine) open(repo, scope, agent, command string) error {
	root := os.Getenv("XDG_STATE_HOME")
	if !filepath.IsAbs(root) {
		home, err := os.UserHomeDir()
		if err != nil {
			return err
		}
		root = filepath.Join(home, ".local", "state")
	}
	dir := filepath.Join(root, "ghatop", "ci")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	destination := agent
	if command != "" {
		// Keep command destinations separate from Herdr sessions, even when
		// their display names match. Do not store executable paths in snapshots.
		destination = "command\x00" + command
	}
	key := strings.ToLower(repo) + "\x00" + scope + "\x00" + destination
	path := filepath.Join(dir, fmt.Sprintf("%x.json", sha256.Sum256([]byte(key))))
	lock, err := os.OpenFile(path+".lock", os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return err
	}
	if err = syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		lock.Close()
		return fmt.Errorf("cannot lock CI state for %s (another watcher may be running): %w", repo, err)
	}
	file := &stateFile{lock: lock, path: path}
	next := Engine{agent: agent, command: command, repo: repo, store: file}
	if err := file.load(&next); err != nil {
		lock.Close()
		return fmt.Errorf("read CI state %s: %w", path, err)
	}
	*e = next
	return nil
}

func (file *stateFile) load(e *Engine) error {
	data, err := os.ReadFile(file.path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	var saved snapshot
	if err = json.Unmarshal(data, &saved); err != nil {
		return err
	}
	if saved.Version != 1 {
		return errors.New("unsupported CI state version")
	}
	if saved.Seen == nil {
		saved.Seen = make(map[string]struct{})
	}
	// A process may have exited between hc accepting a send and our receiving
	// its result. Treat these as unconfirmed, never automatically repeat them.
	for id := range saved.InFlight {
		saved.Seen[id] = struct{}{}
	}
	file.interrupted = len(saved.InFlight) > 0
	file.previous = data
	file.pending = saved.Manual
	file.absentSince = saved.AbsentSince
	e.seen, e.baseline = saved.Seen, saved.Baseline
	e.pinned, e.history = saved.Pinned, saved.History
	return nil
}

// ResumeManual only rebuilds a report from a fresh PR/agent match.
// A transient discovery failure leaves pending reports intact.
func (e *Engine) ResumeManual(prs []review.PR) (interrupted, canceled bool) {
	file := e.store
	if file == nil {
		return
	}
	e.pruneHistory(prs, time.Now())
	interrupted = file.interrupted
	file.interrupted = false
	if len(file.pending) == 0 || e.discoveryFailed {
		return
	}
	current := make(map[string]review.CIFailure)
	for _, f := range review.CIFailures(prs) {
		current[deliveryID(f)] = f
	}
	var reports []review.CIFailure
	for _, entry := range file.pending {
		f, ok := current[entry.ID]
		agent := e.destination(f.PRNumber)
		if !ok || agent == "" || entry.Agent != agent {
			canceled = true
			continue
		}
		f.FailedStep = entry.Step
		f.BaselineRunID, f.BaselineJobID = entry.BaselineRunID, entry.BaselineJobID
		reports = append(reports, f)
	}
	e.Queue(reports, true)
	file.pending = nil
	return
}

func (e *Engine) checkpoint() bool {
	file := e.store
	if file == nil {
		return true
	}
	if file.err != nil {
		return false
	}
	saved := snapshot{
		Version: 1, Baseline: e.baseline, Seen: e.seen,
		Pinned: e.pinned, History: e.history, InFlight: make(map[string]struct{}),
		Manual:      append([]savedReport(nil), file.pending...),
		AbsentSince: file.absentSince,
	}
	if saved.History == nil {
		saved.History = make(map[int]savedRoute)
	}
	for _, b := range e.active {
		for _, f := range b.failures {
			saved.InFlight[deliveryID(f)] = struct{}{}
		}
	}
	for _, batches := range [][]batch{e.queue, e.retry} {
		for _, b := range batches {
			// Repository jobs cannot be revalidated against PRs at startup.
			if !b.manual || b.number == 0 {
				continue
			}
			for _, f := range b.failures {
				saved.Manual = append(saved.Manual, savedReport{ID: deliveryID(f), Agent: b.agent, Step: f.FailedStep,
					BaselineRunID: f.BaselineRunID, BaselineJobID: f.BaselineJobID})
			}
		}
	}
	if err := file.save(saved); err != nil {
		file.err = fmt.Errorf("save CI state %s: %w", file.path, err)
		return false
	}
	return true
}

func (file *stateFile) save(state snapshot) error {
	data, err := json.Marshal(state)
	if err != nil || bytes.Equal(data, file.previous) {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(file.path), ".ci-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err = tmp.Write(data); err == nil {
		err = tmp.Sync()
	}
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	if err = os.Rename(tmp.Name(), file.path); err != nil {
		return err
	}
	file.previous = data
	return nil
}
