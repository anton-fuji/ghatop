package review

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

type Filter string

const (
	Failing Filter = "failing"
	All     Filter = "all"
	Passing Filter = "passing"
	Pending Filter = "pending"
)

type Field string

const (
	CI        Field = "ci"
	Author    Field = "author"
	Reviewers Field = "reviewers"
	Branches  Field = "branches"
	URL       Field = "url"
)

var fields = []Field{CI, Author, Reviewers, Branches, URL}
var filters = []Filter{Failing, All, Passing, Pending}

type View struct {
	Locale  string
	Source  string
	Repo    string
	Scope   string
	Filter  Filter
	Details []Field
}

func DefaultView() View {
	return View{Locale: "ja", Filter: Failing, Details: []Field{CI, Branches}}
}

func (v View) IsDemo() bool {
	return DemoEnabled && v.Source == "demo"
}

// ValidateDisplay checks settings that can be loaded before selecting a source.
func (v View) ValidateDisplay() error {
	if v.Locale != "ja" && v.Locale != "en" {
		return fmt.Errorf("unknown locale %q", v.Locale)
	}
	return validateLayout(v.Filter, v.Details)
}

func (v View) Validate() error {
	if err := v.ValidateDisplay(); err != nil {
		return err
	}
	switch {
	case v.IsDemo():
		if v.Repo != "" || v.Scope != "" {
			return errors.New("demo source does not take a repo or scope")
		}
	case v.Source == "github":
		owner, repo, ok := strings.Cut(v.Repo, "/")
		if !ok || !validName(owner) || !validName(repo) {
			return errors.New("GitHub source requires owner/repo")
		}
		if v.Scope != "requested" && v.Scope != "all" {
			return errors.New("GitHub scope must be requested or all")
		}
	default:
		if !validName(v.Source) || v.Repo != "" || v.Scope != "" {
			return fmt.Errorf("invalid custom source %q", v.Source)
		}
	}
	return nil
}

func validName(s string) bool {
	return len(s) > 0 && len(s) <= 100 && s[0] != '-' && s != "." && s != ".." &&
		strings.IndexFunc(s, func(r rune) bool {
			return !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || strings.ContainsRune("-_.", r))
		}) < 0
}

func validateLayout(filter Filter, details []Field) error {
	if !slices.Contains(filters, filter) {
		return fmt.Errorf("unknown filter %q", filter)
	}
	if details == nil {
		return errors.New("details must be an array")
	}
	seen := map[Field]bool{}
	for _, field := range details {
		if !slices.Contains(fields, field) || seen[field] {
			return fmt.Errorf("unknown or duplicate detail field %q", field)
		}
		seen[field] = true
	}
	return nil
}
