package reviewui

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

type githubLink struct {
	url   string
	label string
}

// Derive Actions URLs from the selected IDs, never from third-party check URLs.
func (a *app) currentLink() (githubLink, message) {
	if a.View.Source != "github" {
		return githubLink{}, message{"GitHub表示で利用できます", "Use a GitHub view"}
	}
	unavailable := message{"URLを取得できません", "URL unavailable"}
	if a.View.Validate() != nil {
		return githubLink{}, unavailable
	}
	pr, ok := a.selectedPR()
	var run, job int64
	if a.runs.open {
		row, valid := a.runs.selected()
		if !valid {
			return githubLink{}, unavailable
		}
		run = row.id
		if parent := a.runs.parent; parent != nil {
			run, job = parent.rows[parent.index].id, row.id
		}
		if run <= 0 {
			return githubLink{}, unavailable
		}
	} else if a.jobLog != nil {
		target := a.jobLog.target()
		pr.Number = target.PRNumber
		run, job = target.Check.RunID, target.Check.JobID
		if run <= 0 || job <= 0 {
			return githubLink{}, unavailable
		}
	} else {
		if !ok || a.prReplaced {
			return githubLink{}, message{"PRを選択してください", "Select a PR first"}
		}
		if a.detailFocus && !a.titleOpen && a.tab == checksTab {
			if a.runReplaced {
				return githubLink{}, message{"4 で実行を選び直す", "4 Select a run"}
			}
			workflow, _, _, _, _ := a.displayWorkflow()
			run = workflow.RunID
			if a.canOpenJobLog() {
				jobs := a.checkJobs(workflow)
				i, m := a.chosenCheckJob(jobs)
				if i < 0 {
					return githubLink{}, selectAnotherJob
				}
				if len(jobs) > 0 {
					check := jobs[i].failures[m].Check
					if check.RunID != run {
						return githubLink{}, unavailable
					}
					job = check.JobID
				}
			}
			if run <= 0 {
				return githubLink{}, unavailable
			}
		}
	}
	if pr.Number <= 0 && !a.runs.open && (a.jobLog == nil || !a.jobLog.repository) {
		return githubLink{}, unavailable
	}
	host := os.Getenv("GH_HOST")
	if host == "" {
		host = "github.com"
	}
	u, err := url.Parse("https://" + host)
	if err != nil || u.Host != host || u.Hostname() == "" {
		return githubLink{}, unavailable
	}
	base := u.String() + "/" + a.View.Repo
	link := githubLink{fmt.Sprintf("%s/pull/%d", base, pr.Number), fmt.Sprintf("#%d", pr.Number)}
	if run > 0 {
		link = githubLink{fmt.Sprintf("%s/actions/runs/%d", base, run), fmt.Sprintf("run %d", run)}
		if job > 0 {
			link.url += fmt.Sprintf("/job/%d", job)
			link.label = fmt.Sprintf("job %d", job)
		}
	}
	return link, message{}
}

func (a *app) startLink(ctx context.Context, key rune) {
	if a.linkResult != nil {
		return
	}
	target, notice := a.currentLink()
	if target.url == "" {
		a.status = notice
		return
	}
	a.launchLink(ctx, key, target)
}

func (a *app) launchLink(ctx context.Context, key rune, target githubLink) {
	result := make(chan message, 1)
	a.linkResult = result
	go func() {
		timeout, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
		result <- performLink(timeout, key, target, runtime.GOOS)
	}()
}

func performLink(ctx context.Context, key rune, target githubLink, platform string) message {
	if key == 'o' {
		helper := "xdg-open"
		if platform == "darwin" {
			helper = "open"
		}
		if err := exec.CommandContext(ctx, helper, target.url).Run(); err != nil {
			return message{"開けません · y でコピー", "Open failed · y to copy"}
		}
		return message{"開きました · " + target.label, "Opened · " + target.label}
	}
	helpers := [][]string{{"wl-copy"}, {"xclip", "-selection", "clipboard"}, {"xsel", "--clipboard", "--input"}}
	if platform == "darwin" {
		helpers = [][]string{{"pbcopy"}}
	}
	for _, args := range helpers {
		if _, err := exec.LookPath(args[0]); err != nil {
			continue
		}
		cmd := exec.CommandContext(ctx, args[0], args[1:]...)
		cmd.Stdin = strings.NewReader(target.url)
		if cmd.Run() == nil {
			return message{"コピー済み · " + target.label, "Copied · " + target.label}
		}
	}
	if target.label == "JSON" {
		return message{"JSONのコピーに失敗しました", "JSON copy failed"}
	}
	return message{"コピー失敗 · o で開く", "Copy failed · o to open"}
}
