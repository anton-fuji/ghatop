package review

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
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
	Version int     `json:"version"`
	Locale  string  `json:"locale"`
	Source  string  `json:"source"`
	Repo    string  `json:"repo,omitempty"`
	Scope   string  `json:"scope,omitempty"`
	Filter  Filter  `json:"filter"`
	Details []Field `json:"details"`
}

func DefaultView() View {
	return View{Version: 1, Locale: "ja", Source: "demo", Filter: Failing, Details: []Field{CI, Branches}}
}

func (v View) Validate() error {
	if v.Version != 1 {
		return fmt.Errorf("unsupported view version %d", v.Version)
	}
	if v.Locale != "ja" && v.Locale != "en" {
		return fmt.Errorf("unknown locale %q", v.Locale)
	}
	switch v.Source {
	case "demo":
		if v.Repo != "" || v.Scope != "" {
			return errors.New("demo source does not take a repo or scope")
		}
	case "github":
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
	return validateLayout(v.Filter, v.Details)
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

func decode(r io.Reader, value any) error {
	decoder := json.NewDecoder(io.LimitReader(r, 64<<10))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(value); err != nil {
		return err
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		return errors.New("expected a single JSON value")
	}
	return nil
}

func Load(path string) (View, error) {
	file, err := os.Open(path)
	if err != nil {
		return View{}, err
	}
	defer file.Close()
	var view View
	if err := decode(file, &view); err != nil {
		return View{}, err
	}
	return view, view.Validate()
}

func Save(path string, view View) error {
	if err := view.Validate(); err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	file, err := os.CreateTemp(dir, ".view-*.json")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	encodeErr := encoder.Encode(view)
	if err := errors.Join(encodeErr, file.Close()); err != nil {
		return err
	}
	return os.Rename(file.Name(), path)
}
