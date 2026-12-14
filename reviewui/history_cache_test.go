package reviewui

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/anton-fuji/ghatop/review"
)

func TestHistorySharingAndRefresh(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	gh := filepath.Join(dir, "gh")
	fake := `#!/bin/sh
echo "$2 $3 $4" >> "$0.calls"
case "$2" in
 */actions/runs/90)
  echo '{"id":90,"head_branch":"feat","head_repository":{"id":23},"workflow_id":11}';;
 */workflows/11/runs\?*)
  echo '{"workflow_runs":[
 {"id":90,"head_branch":"feat","head_repository":{"id":23},"workflow_id":11,"status":"completed","run_attempt":2},
 {"id":89,"head_branch":"feat","head_repository":{"id":23},"workflow_id":11,"status":"completed","run_attempt":1}]}';;
 */runs/*/attempts/*/jobs\?*)
  [ "$3" = --cache ] && [ "$4" = 24h ] || exit 63
  id=${2#*/runs/}; id=${id%%/*}
  num=${2#*/attempts/}; num=${num%%/*}
  state=success
  if [ "$id$num" = 902 ];then state=failure;fi
  echo '{"total_count":1,"jobs":[{"id":'${id}${num}',"run_id":'${id}',"name":"test","status":"completed","conclusion":"'${state}'"}]}';;
 */jobs/891) echo '{"id":891,"run_id":89}' ;;
 */jobs/891/logs) echo PASS ;;
 *) exit 64 ;;
esac`
	if err := os.WriteFile(gh, []byte(fake), 0700); err != nil {
		t.Fatal(err)
	}
	check := review.Check{State: review.Failing, Name: "test", JobID: 902, RunID: 90}
	wf := review.Workflow{RunID: 90, HasGraph: true, Jobs: []review.Job{{ID: "test", Name: "test", State: review.Failing, Checks: []review.Check{check}}}}
	pr := review.PR{Number: 1, Head: "feat", Checks: []review.Check{check}, Workflows: []review.Workflow{wf}}
	a := &app{Options: Options{View: review.View{Source: "github", Repo: "team/project", Locale: "en"}}, prs: []review.PR{pr}, selected: 1, width: 120, height: 28, pages: map[pageKey]pageData{}}
	press := func(keys string) {
		for _, k := range keys {
			a.handleKey(t.Context(), k, nil, nil, nil)
		}
	}
	load := func() pageData {
		t.Helper()
		key, fetch := a.pageRequest()
		if fetch == nil {
			t.Fatal("unexpected missing request")
		}
		if page, ok := a.pages[key]; ok {
			return page
		}
		data := fetch(t.Context())
		if data.err != nil {
			t.Fatal(data.err)
		}
		a.storePage(key, data)
		return data
	}
	press("gh")
	first := load()
	if first.historyAt.IsZero() || !strings.Contains(dashboardText(t, a), first.historyAt.Format("15:04:05")) {
		t.Fatal("missing timestamp")
	}
	press("ga")
	radar := load()
	if !radar.historyAt.Equal(first.historyAt) || len(radar.history.Runs[1].PreviousJobs) != 1 || len(first.history.Runs[1].PreviousJobs) != 0 {
		t.Fatal("radar changed history or refetched")
	}
	press("4\r")
	raw := a.jobLog.key()
	a.pages[raw] = pageData{log: review.JobLog{Lines: []string{"FAIL"}}}
	press("gd")
	if diff := load(); diff.log.BaselineJobID != 891 || !diff.historyAt.Equal(first.historyAt) {
		t.Fatalf("wrong diff %+v", diff)
	}
	base := historyBase(1, wf)
	other := historyBase(2, wf)
	a.pages[other] = first
	press("r")
	if _, ok := a.pages[base]; ok {
		t.Fatal("r left stale history")
	}
	if _, ok := a.pages[other]; !ok {
		t.Fatal("r invalidated another PR")
	}
	if _, ok := a.pages[raw]; !ok {
		t.Fatal("r discarded original job log")
	}
	diff := load()
	press("\x1b\x1bgh")
	if data := load(); !data.historyAt.Equal(diff.historyAt) {
		t.Fatal("history didn't use refreshed diff snapshot")
	}
	press("ga")
	if data := load(); !data.historyAt.Equal(diff.historyAt) {
		t.Fatal("radar didn't use refreshed diff snapshot")
	}
	press("r")
	if _, ok := a.pages[base]; ok {
		t.Fatal("radar refresh left stale history")
	}
	current := load()
	press("gh")
	if data := load(); !data.historyAt.Equal(current.historyAt) {
		t.Fatal("radar refresh not available in history")
	}
	press("r")
	press("ga")
	if _, ok := a.pages[a.historyKey(wf)]; ok {
		t.Fatal("history refresh left stale radar")
	}
	calls, err := os.ReadFile(gh + ".calls")
	text := string(calls)
	if err != nil || strings.Count(text, "/workflows/11/runs?") != 3 || strings.Count(text, "--cache 1m") != 2 || strings.Count(text, "--cache 24h") != 9 || strings.Count(text, "/logs") != 2 {
		t.Fatal(text, err)
	}
}

func TestHistoryReloadCancelsInitialRequest(t *testing.T) {
	a := demoDashboard(t, "en", 120, 28)
	a.pages = make(map[pageKey]pageData)
	a.showChecks(historyPane)
	var loader pageLoader
	defer loader.cancel()
	key, _ := a.pageRequest()
	ctx, cancel := context.WithTimeout(t.Context(), time.Second*3)
	defer cancel()
	loader.start(ctx, key, func(c context.Context) pageData { <-c.Done(); return pageData{err: c.Err()} })
	old := loader.result
	a.reloadHistory()
	loader.sync(ctx, a)
	if old == loader.result {
		t.Fatal("cache-backed request not superseded")
	}
	select {
	case stale := <-old:
		if stale.err != context.Canceled {
			t.Fatal(stale.err)
		}
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	select {
	case result := <-loader.result:
		if result.err != nil || len(result.history.Runs) == 0 {
			t.Fatal(result.err)
		}
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
}
