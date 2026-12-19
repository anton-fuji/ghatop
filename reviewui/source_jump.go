package reviewui

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/anton-fuji/ghatop/review"
	"github.com/anton-fuji/ghatop/screen"
)

func (a *app) jumpSource(ctx context.Context) {
	v := a.jobLog
	if v == nil {
		a.status = message{"ログで gf を実行", "Use gf in a job log"}
		return
	}
	if v.repository {
		a.status = prLogOnly
		return
	}
	data, ok := a.pages[v.key()]
	line := v.Match
	if v.ErrorIndex >= 0 && v.ErrorIndex < len(v.Errors) {
		line = v.Errors[v.ErrorIndex]
	} else if line < 0 && v.Top >= 0 && v.Top < v.RowCount() {
		line = v.LineAt(v.Top)
	}
	var location string
	if ok && data.err == nil && line >= 0 && line < len(data.log.Lines) {
		location = sourceLocation(data.log.Lines[line])
	}
	sep := strings.LastIndexByte(location, ':')
	if sep < 1 {
		a.status = message{"位置情報なし · [e ]e で移動", "No source here · try [e ]e"}
		return
	}
	if a.View.IsDemo() {
		a.status = message{"デモ · " + location, "Demo · " + location}
		return
	}
	if a.View.Source != "github" {
		a.status = message{location, location}
		return
	}
	number, err := strconv.ParseUint(location[sep+1:], 10, 31)
	if err != nil || number == 0 {
		a.status = message{"行番号が不正です", "Invalid line number"}
		return
	}
	lookup, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	path, notice := trackedSource(lookup, a.View.Repo, location[:sep])
	if path == "" {
		a.status = notice
		return
	}
	a.editor = sourceEditor(ctx, path, strconv.FormatUint(number, 10))
	if a.editor == nil {
		a.status = message{"$EDITOR の書式が不正です", "Invalid $EDITOR syntax"}
		return
	}
	a.status = message{"手元のファイル · " + location, "Local file · " + location}
}

var noSource = message{"追跡ファイルが見つかりません", "No tracked source file"}

// A log is untrusted. Only open a unique, regular tracked file under this
// checkout. In particular, a basename from Go tests is not a filesystem path.
func trackedSource(ctx context.Context, repo, name string) (string, message) {
	git := func(args ...string) ([]byte, error) {
		return exec.CommandContext(ctx, "git", args...).Output()
	}
	origin, err := git("remote", "get-url", "origin")
	if err != nil || repo == "" || !strings.EqualFold(review.GitHubRepoFromURL(strings.TrimRight(string(origin), "\r\n")), repo) {
		return "", message{"対象リポジトリで起動してください", "Open the matching repo"}
	}
	dir, err := git("rev-parse", "--show-toplevel")
	if err != nil {
		return "", noSource
	}
	root, err := filepath.EvalSymlinks(strings.TrimSuffix(string(dir), "\n"))
	if err != nil || !filepath.IsAbs(root) {
		return "", noSource
	}
	project := filepath.Base(repo)
	for _, prefix := range []string{
		root + "/", "/github/workspace/",
		"/home/runner/work/" + project + "/" + project + "/",
		"/Users/runner/work/" + project + "/" + project + "/",
	} {
		if relative, ok := strings.CutPrefix(name, prefix); ok {
			name = relative
			break
		}
	}
	name = strings.TrimPrefix(name, "./")
	if !filepath.IsLocal(name) || filepath.Clean(name) != name || strings.IndexFunc(name, unicode.IsControl) >= 0 || strings.ContainsAny(name, ":\\*?[") {
		return "", noSource
	}

	files, err := git("-C", root, "ls-files", "--stage", "-z", "--", ":(glob)**/"+name)
	if err != nil {
		return "", noSource
	}
	var path string
	for entry := range bytes.SplitSeq(files, []byte{0}) {
		meta, p, ok := bytes.Cut(entry, []byte{'\t'})
		if !ok || !(string(p) == name || strings.HasSuffix(string(p), "/"+name)) {
			continue
		}
		if path != "" {
			return "", message{"同名の候補が複数あります", "Ambiguous source path"}
		}
		if !bytes.HasPrefix(meta, []byte("100")) || !bytes.HasSuffix(meta, []byte(" 0")) || strings.IndexFunc(string(p), unicode.IsControl) >= 0 {
			return "", noSource
		}
		path = filepath.Join(root, string(p))
	}
	if path == "" {
		return "", noSource
	}
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil || resolved != path {
		return "", noSource
	}
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() {
		return "", noSource
	}
	return path, message{}
}

// editorArgs handles quotes and escapes only. No shell, variable expansion,
// command substitution or globbing. The log's path and line are added later.
func editorArgs(value string) []string {
	var args []string
	var word strings.Builder
	var quote rune
	var escaped, started bool
	for _, r := range value {
		switch {
		case r == '\x00' || r == '\n' || r == '\r':
			return nil
		case escaped:
			if quote == '"' && !strings.ContainsRune("\\\"$`", r) {
				word.WriteRune('\\')
			}
			word.WriteRune(r)
			escaped = false
		case r == '\\' && quote != '\'':
			escaped = true
		case quote != 0:
			if r == quote {
				quote = 0
			} else {
				word.WriteRune(r)
			}
		case r == '"' || r == '\'':
			quote = r
		case unicode.IsSpace(r):
			if started {
				args = append(args, word.String())
				word.Reset()
				started = false
			}
			continue
		default:
			word.WriteRune(r)
		}
		started = true
	}
	if escaped || quote != 0 {
		return nil
	}
	if started {
		args = append(args, word.String())
	}
	if len(args) == 0 {
		return []string{"vi"}
	}
	if args[0] == "" {
		return nil
	}
	return args
}

func sourceEditor(ctx context.Context, path, line string) *exec.Cmd {
	editor := editorArgs(os.Getenv("EDITOR"))
	if editor == nil {
		return nil
	}
	args := editor[1:]
	switch filepath.Base(editor[0]) {
	case "code", "code-insiders", "codium", "cursor":
		args = append(args, "--goto", path+":"+line)
	case "hx", "helix", "subl", "zed":
		args = append(args, path+":"+line)
	default:
		args = append(args, "+"+line, path)
	}
	cmd := exec.CommandContext(ctx, editor[0], args...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	return cmd
}

func (l *eventLoop) runEditor(ctx context.Context) error {
	cmd := l.app.editor
	l.app.editor = nil
	l.terminal.Close()
	if err := cmd.Run(); err != nil {
		l.app.status = message{"エディタ失敗 · $EDITOR", "Editor failed · $EDITOR"}
	}
	if err := l.terminal.Resume(); err != nil {
		return err
	}
	events, err := l.terminal.Events(ctx)
	if err != nil {
		return err
	}
	l.events = events
	// The restored alternate screen is blank. Invalidate every cached row.
	return l.draw(screen.New(0, 0, nil))
}
