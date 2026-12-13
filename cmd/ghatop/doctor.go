package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os/exec"
	"runtime"
	"time"

	"github.com/anton-fuji/ghatop/review"
	"github.com/anton-fuji/ghatop/reviewui"
	"github.com/anton-fuji/ghatop/screen"
)

// The report is designed for pasting into issues. Never echo command output,
// config errors, environment values, git URLs, account or repository names.
type doctorReport struct {
	out  io.Writer
	lang string
}

func (d doctorReport) tr(ja, en string) string {
	if d.lang == "en" {
		return en
	}
	return ja
}

func (d doctorReport) row(mark, label, value string) {
	fmt.Fprintf(d.out, "  %s %s%*s%s\n", mark, label, 20-screen.TextWidth(label), "", value)
}

func runDoctor(out io.Writer, args []string) error {
	d := doctorReport{out: out}
	const usage = "usage: ghatop doctor [--lang ja|en] [--repo OWNER/REPO] [--mouse=false]"
	flags := flag.NewFlagSet("doctor", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.StringVar(&d.lang, "lang", "ja", "display language")
	repo := flags.String("repo", "", "GitHub owner/repo")
	mouse := flags.Bool("mouse", true, "enable mouse controls")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return err
		}
		return errors.New(usage)
	}
	if flags.NArg() != 0 || (d.lang != "ja" && d.lang != "en") {
		return errors.New(usage)
	}
	var mouseOverride *bool
	explicit := false
	flags.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "mouse":
			mouseOverride = mouse
		case "repo":
			explicit = true
		}
	})
	if explicit {
		view := review.DefaultView()
		view.Source, view.Repo, view.Scope = "github", *repo, "all"
		if view.Validate() != nil {
			return errors.New(d.tr("--repo には OWNER/REPO を指定してください", "expected --repo OWNER/REPO"))
		}
	}
	fmt.Fprintf(out, "  ◈ ghatop  %s  ·  %s/%s\n\n", d.tr("環境診断", "diagnostics"), runtime.GOOS, runtime.GOARCH)
	installed := d.tr("インストール済み", "installed")
	_, gitErr := exec.LookPath("git")
	if gitErr != nil {
		d.row("!", "Git", d.tr("見つかりません · --repo OWNER/REPO で指定", "missing · use --repo OWNER/REPO"))
	} else {
		d.row("✓", "Git", installed)
		if !explicit {
			*repo, _ = detectGitHubOrigin()
		}
	}
	d.github(*repo)
	display := reviewui.InspectDisplay(userConfigPath(), mouseOverride)
	if display.TrueColor {
		d.row("✓", d.tr("端末", "Terminal"), "TrueColor")
	} else {
		d.row("○", d.tr("端末", "Terminal"), d.tr("TrueColor 未検出", "TrueColor not detected"))
	}
	if !display.ConfigValid {
		d.row("!", d.tr("設定", "Config"), d.tr("config.yaml またはテーマを確認してください", "check config.yaml and the referenced theme"))
		d.row("○", d.tr("マウス", "Mouse"), d.tr("不明", "unknown"))
	} else {
		d.row("✓", d.tr("設定", "Config"), d.tr("有効（既定値を含む）", "valid (including defaults)"))
		mouseState := d.tr("無効", "disabled")
		if display.Mouse {
			mouseState = d.tr("有効", "enabled")
		}
		d.row("✓", d.tr("マウス", "Mouse"), mouseState)
	}
	if _, err := exec.LookPath("hc"); err != nil {
		d.row("○", "Herdr (hc)", d.tr("未検出（任意）", "not found (optional)"))
	} else {
		d.row("✓", "Herdr (hc)", installed)
	}
	return nil
}

func (d doctorReport) github(repo string) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	gh := func(args ...string) *exec.Cmd {
		cmd := exec.CommandContext(ctx, "gh", args...)
		cmd.Env = append(cmd.Environ(), "GH_PROMPT_DISABLED=1", "GH_PAGER=cat")
		cmd.WaitDelay = 500 * time.Millisecond
		return cmd
	}
	_, ghErr := exec.LookPath("gh")
	auth := false
	switch {
	case ghErr != nil:
		d.row("!", "GitHub CLI", d.tr("gh をインストールしてください", "install gh"))
	case gh("auth", "status", "--hostname", "github.com", "--active").Run() != nil:
		d.row("!", "GitHub CLI", d.tr("認証を確認できません · gh auth status", "could not verify sign-in · gh auth status"))
	default:
		auth = true
		d.row("✓", "GitHub CLI", d.tr("認証済み", "authenticated"))
	}
	skipped := d.tr("未確認", "not checked")
	label := d.tr("リポジトリ", "Repository")
	switch {
	case repo == "":
		d.row("○", label, d.tr("GitHub origin なし · --repo OWNER/REPO", "no GitHub origin · use --repo OWNER/REPO"))
	case !auth:
		d.row("○", label, d.tr("PR の読み取り未確認", "PR access not checked"))
	case gh("pr", "list", "--repo", repo, "--limit", "1", "--json", "number").Run() != nil:
		d.row("!", label, d.tr("PR の取得に失敗 · 権限と利用枠を確認", "PR lookup failed · check access and quota"))
	default:
		d.row("✓", label, d.tr("PR の読み取り可", "PR list accessible"))
	}
	if !auth {
		d.row("○", d.tr("API 残量", "API quota"), skipped)
		return
	}
	data, err := gh("api", "rate_limit").Output()
	var response struct {
		Resources map[string]struct {
			Remaining *int
			Limit     int
		}
	}
	if err != nil || json.Unmarshal(data, &response) != nil {
		d.row("!", d.tr("API 残量", "API quota"), d.tr("取得に失敗しました", "unavailable"))
		return
	}
	for _, bucket := range []struct{ name, key string }{{"REST", "core"}, {"GraphQL", "graphql"}} {
		q := response.Resources[bucket.key]
		label := bucket.name + d.tr(" 残量", " quota")
		if q.Remaining == nil || q.Limit <= 0 || *q.Remaining < 0 || *q.Remaining > q.Limit {
			d.row("○", label, skipped)
			continue
		}
		mark := "✓"
		if *q.Remaining == 0 {
			mark = "!"
		}
		d.row(mark, label, fmt.Sprintf("%d / %d", *q.Remaining, q.Limit))
	}
}
