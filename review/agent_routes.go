package review

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// GitHubRepoFromURL returns owner/repo for supported GitHub remotes or an empty string.
func GitHubRepoFromURL(remote string) string {
	var path string
	if strings.Contains(remote, "://") {
		u, err := url.Parse(remote)
		if err != nil || u.ForceQuery || u.RawQuery != "" || u.Fragment != "" {
			return ""
		}
		host, port := strings.ToLower(u.Hostname()), u.Port()
		switch u.Scheme {
		case "https":
			if host != "github.com" || (port != "" && port != "443") {
				return ""
			}
		case "ssh":
			if !((host == "github.com" && (port == "" || port == "22")) ||
				(host == "ssh.github.com" && port == "443")) {
				return ""
			}
		default:
			return ""
		}
		path = u.EscapedPath()
	} else {
		address, repoPath, ok := strings.Cut(remote, ":")
		// In GitHub's SCP form, the SSH user appears before the host.
		host := strings.TrimPrefix(address, "git@")
		if !ok || !strings.EqualFold(host, "github.com") {
			return ""
		}
		path = repoPath
	}
	path = strings.TrimPrefix(path, "/")
	path = strings.TrimSuffix(path, "/")
	name := strings.TrimSuffix(path, ".git")
	view := DefaultView()
	view.Source, view.Repo, view.Scope = "github", name, "all"
	if view.Validate() != nil {
		return ""
	}
	return name
}

type agentRoute struct {
	address string
	root    string
}

// DiscoverAgents matches PRs to a single local Codex terminal in the worktree
// for their branch. A missing entry is not permission to use a default session.
func DiscoverAgents(ctx context.Context, repo string, prs []PR) (map[int]string, error) {
	agents := make(map[int]string)
	if len(prs) == 0 {
		return agents, nil
	}
	routes, err := localRoutes(ctx, repo)
	if err != nil {
		return nil, err
	}
	for _, pr := range prs {
		if route, ok := routes[pr.Head]; ok && pr.Number > 0 && !pr.CrossRepository {
			agents[pr.Number] = route.address
		}
	}
	return agents, nil
}

func localRoutes(ctx context.Context, repo string) (map[string]agentRoute, error) {
	origin, err := exec.CommandContext(ctx, "git", "remote", "get-url", "origin").Output()
	if err != nil {
		return nil, fmt.Errorf("read Git origin: %w", err)
	}
	if repo == "" || !strings.EqualFold(GitHubRepoFromURL(strings.TrimRight(string(origin), "\r\n")), repo) {
		return nil, errors.New("GitHub repository does not match local origin")
	}
	list, err := exec.CommandContext(ctx, "git", "worktree", "list", "--porcelain", "-z").Output()
	if err != nil {
		return nil, fmt.Errorf("list Git worktrees: %w", err)
	}
	roots := worktreeBranches(string(list))
	data, err := runHerdr(ctx, "ls", "--json")
	if err != nil {
		return nil, fmt.Errorf("list Herdr agents: %w", err)
	}
	var listing struct {
		Terminals []struct{ Address, Agent, Cwd, State string }
	}
	if err := json.Unmarshal(data, &listing); err != nil {
		return nil, fmt.Errorf("read Herdr agents: %w", err)
	}
	routes := make(map[string]agentRoute)
	counts := make(map[string]int)
	for _, terminal := range listing.Terminals {
		if terminal.Agent != "codex" || terminal.State != "live" || !validHerdrAddress(terminal.Address) || strings.Contains(terminal.Address, "/") {
			continue
		}
		root := checkoutRoot(terminal.Cwd)
		branch := roots[root]
		if branch == "" {
			continue
		}
		counts[branch]++
		if counts[branch] == 1 {
			routes[branch] = agentRoute{terminal.Address, root}
		} else {
			delete(routes, branch)
		}
	}
	return routes, nil
}

// A worktree path can contain whitespace, including newlines. Git's -z output
// separates attributes with NUL and worktree records with two NULs.
func worktreeBranches(list string) map[string]string {
	roots := make(map[string]string)
	seen := make(map[string]string)
	for record := range strings.SplitSeq(list, "\x00\x00") {
		fields := strings.Split(record, "\x00")
		path, ok := strings.CutPrefix(fields[0], "worktree ")
		if !ok || !filepath.IsAbs(path) {
			continue
		}
		var branch string
		for _, field := range fields[1:] {
			if name, ok := strings.CutPrefix(field, "branch refs/heads/"); ok {
				branch = name
			}
			if field == "detached" || field == "bare" || strings.HasPrefix(field, "prunable") {
				branch = ""
				break
			}
		}
		if branch == "" {
			continue
		}
		root, err := filepath.EvalSymlinks(path)
		if err != nil {
			continue
		}
		// A forced checkout can attach one branch to multiple worktrees.
		if previous, duplicate := seen[branch]; duplicate {
			delete(roots, previous)
			continue
		}
		seen[branch] = root
		roots[root] = branch
	}
	return roots
}

// Resolve symlinks (including macOS /var) and stop at the nearest checkout,
// so a nested worktree or a different repository never inherits its parent.
func checkoutRoot(cwd string) string {
	if !filepath.IsAbs(cwd) {
		return ""
	}
	dir, err := filepath.EvalSymlinks(cwd)
	if err != nil {
		return ""
	}
	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		return ""
	}
	for {
		if _, err := os.Lstat(filepath.Join(dir, ".git")); err == nil {
			return dir
		} else if !os.IsNotExist(err) {
			return ""
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}

// SendRoutedFailures rechecks a previously discovered address immediately
// before delivery and refuses to forward failures from a different PR or SHA.
func SendRoutedFailures(ctx context.Context, agent, repo string, pr PR, failures []CIFailure) error {
	if len(failures) == 0 {
		return nil
	}
	if agent == "" || pr.CrossRepository || pr.Head == "" {
		return errors.New("no unique local agent for this PR")
	}
	current := make(map[string]CIFailure)
	for _, f := range CIFailures([]PR{pr}) {
		current[f.Key()] = f
	}
	for _, f := range failures {
		active, ok := current[f.Key()]
		if !ok || f.HeadOID != pr.HeadOID || f.Check != active.Check {
			return errors.New("CI failure no longer matches the selected PR")
		}
	}
	routes, err := localRoutes(ctx, repo)
	if err != nil {
		return err
	}
	route := routes[pr.Head]
	if route.address != agent {
		return ErrAgentChanged
	}
	return sendCIFailures(ctx, agent, repo, failures, route)
}
