package reviewui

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

	"github.com/anton-fuji/ghatop/review"
)

// Persist identifiers, not PR bodies, logs or complete messages. Pending
// manual reports are rebuilt from a new successful GitHub snapshot.
type savedReport struct {
	ID    string
	Agent string
	Step  string `json:",omitempty"`
}

type savedRoute struct {
	Agent, SHA string
	JA, EN     string
	Recovered  bool
}

type ciSnapshot struct {
	Version  int
	Baseline bool
	Seen     map[string]struct{}
	Pinned   map[string]string
	History  map[int]savedRoute
	Manual   []savedReport
	InFlight map[string]struct{}
}

type ciStateFile struct {
	lock        *os.File
	path        string
	previous    []byte
	pending     []savedReport
	interrupted bool
	err         error
}

func deliveryID(f review.CIFailure) string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte(f.HeadOID+"\x00"+f.Key())))
}

func (a *app) openCIState() (*ciStateFile, error) {
	root := os.Getenv("XDG_STATE_HOME")
	if !filepath.IsAbs(root) {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, err
		}
		root = filepath.Join(home, ".local", "state")
	}
	dir := filepath.Join(root, "ghatop", "ci")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	scope := strings.ToLower(a.View.Repo) + "\x00" + a.View.Scope + "\x00" + a.Agent
	path := filepath.Join(dir, fmt.Sprintf("%x.json", sha256.Sum256([]byte(scope))))
	lock, err := os.OpenFile(path+".lock", os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	if err = syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		lock.Close()
		return nil, fmt.Errorf("cannot lock CI state for %s (another watcher may be running): %w", a.View.Repo, err)
	}
	file := &ciStateFile{lock: lock, path: path}
	if err := file.load(a); err != nil {
		lock.Close()
		return nil, fmt.Errorf("read CI state %s: %w", path, err)
	}
	a.state = file
	return file, nil
}

func (file *ciStateFile) load(a *app) error {
	data, err := os.ReadFile(file.path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	var saved ciSnapshot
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
	a.delivery.seen, a.delivery.baseline = saved.Seen, saved.Baseline
	a.routing.pinned = saved.Pinned
	a.routing.history = make(map[int]routeHistory)
	for n, h := range saved.History {
		a.routing.history[n] = routeHistory{agent: h.Agent, sha: h.SHA, status: message{h.JA, h.EN}, recovered: h.Recovered}
	}
	return nil
}

func (a *app) resumeManual() {
	file := a.state
	if file == nil {
		return
	}
	if file.interrupted {
		a.status = message{"前回の送信結果は未確認 · 必要なら手動再送", "Previous delivery unconfirmed · resend manually if needed"}
		file.interrupted = false
	}
	if len(file.pending) == 0 || a.routing.discoveryFailed {
		return
	}
	current := make(map[string]review.CIFailure)
	for _, f := range review.CIFailures(a.prs) {
		current[deliveryID(f)] = f
	}
	var reports []review.CIFailure
	for _, entry := range file.pending {
		f, ok := current[entry.ID]
		agent := a.Agent
		if agent == "auto" {
			agent = a.routing.agents[f.PRNumber]
		}
		if !ok || agent == "" || entry.Agent != agent {
			a.ciStatus = message{"CIまたは宛先変更 · 再送中止", "CI or destination changed · retry canceled"}
			continue
		}
		f.FailedStep = entry.Step
		reports = append(reports, f)
	}
	a.queueRoutes(reports, true)
	file.pending = nil
}

func (a *app) checkpointCI() bool {
	file := a.state
	if file == nil {
		return true
	}
	if file.err != nil {
		return false
	}
	r := &a.routing
	snapshot := ciSnapshot{
		Version: 1, Baseline: a.delivery.baseline, Seen: a.delivery.seen,
		Pinned: r.pinned, History: make(map[int]savedRoute), InFlight: make(map[string]struct{}),
		Manual: append([]savedReport(nil), file.pending...),
	}
	for n, h := range r.history {
		snapshot.History[n] = savedRoute{h.agent, h.sha, h.status.ja, h.status.en, h.recovered}
	}
	for _, b := range r.active {
		for _, f := range b.failures {
			snapshot.InFlight[deliveryID(f)] = struct{}{}
		}
	}
	for _, batches := range [][]routedBatch{r.queue, r.retry} {
		for _, b := range batches {
			if !b.manual {
				continue
			}
			for _, f := range b.failures {
				snapshot.Manual = append(snapshot.Manual, savedReport{ID: deliveryID(f), Agent: b.agent, Step: f.FailedStep})
			}
		}
	}
	if err := file.save(snapshot); err != nil {
		file.err = fmt.Errorf("save CI state %s: %w", file.path, err)
		return false
	}
	return true
}

func (file *ciStateFile) save(state ciSnapshot) error {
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
