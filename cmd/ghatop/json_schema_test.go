package main

import (
	"bytes"
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/anton-fuji/ghatop/review"
)

// The public examples are snapshots of real command and adapter output.
// Check just the schema keywords used here without adding a runtime dependency.
// DisallowUnknownFields keeps new validation keywords from silently being ignored.
type reportSchema struct {
	Dialect    string                  `json:"$schema"`
	Title      string                  `json:"title"`
	Type       string                  `json:"type"`
	Const      any                     `json:"const"`
	Properties map[string]reportSchema `json:"properties"`
	Required   []string                `json:"required"`
	Additional *bool                   `json:"additionalProperties"`
	Items      *reportSchema           `json:"items"`
	MinItems   int                     `json:"minItems"`
	MaxItems   int                     `json:"maxItems"`
	Minimum    float64                 `json:"minimum"`
}

func (s reportSchema) check(t *testing.T, path string, v any) {
	t.Helper()
	if s.Const != nil {
		if v != s.Const {
			t.Fatalf("%s: expected %v, got %v", path, s.Const, v)
		}
		return
	}
	switch value := v.(type) {
	case map[string]any:
		if s.Type != "object" || s.Additional == nil || *s.Additional {
			t.Fatalf("%s: expected a closed object schema", path)
		}
		for _, key := range s.Required {
			if _, ok := value[key]; !ok {
				t.Fatalf("%s: missing %q", path, key)
			}
		}
		for key, field := range value {
			child, ok := s.Properties[key]
			if !ok {
				t.Fatalf("%s: unexpected field %q", path, key)
			}
			child.check(t, path+"."+key, field)
		}
		return
	case []any:
		if s.Type != "array" || s.Items == nil || len(value) < s.MinItems || (s.MaxItems > 0 && len(value) > s.MaxItems) {
			t.Fatalf("%s: invalid array of length %d", path, len(value))
		}
		for _, item := range value {
			s.Items.check(t, path+"[]", item)
		}
		return
	case float64:
		if s.Type == "integer" && math.Trunc(value) == value && value >= s.Minimum {
			return
		}
	case string:
		if s.Type == "string" {
			return
		}
	case bool:
		if s.Type == "boolean" {
			return
		}
	}
	t.Fatalf("%s: expected %s, got %v", path, s.Type, v)
}

func notificationOutput(t *testing.T) []byte {
	t.Helper()
	dir := doctorEnvironment(t)
	doctorFake(t, dir, "sink", `/bin/cat > "$DOCTOR_FIXTURE/input"`)
	failure := review.CIFailure{PRNumber: 41, HeadOID: strings.Repeat("a", 40), FailedStep: "Test", BaselineRunID: 9, BaselineJobID: 99,
		Check: review.Check{Name: "テスト", Workflow: "CI", RunID: 11, JobID: 101, Outcome: "failure", URL: "https://github.com/team/repo/actions/runs/11/job/101"}}
	if err := review.SendCommandFailures(t.Context(), filepath.Join(dir, "sink"), "team/repo", []review.CIFailure{failure}); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(dir, "input"))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestJSONSchemas(t *testing.T) {
	root := filepath.Join("..", "..", "schemas")
	for _, command := range []string{"runs", "status", "failures", "logs", "notification"} {
		t.Run(command, func(t *testing.T) {
			schema, err := os.ReadFile(filepath.Join(root, command+".schema.json"))
			if err != nil {
				t.Fatal(err)
			}
			var contract reportSchema
			decoder := json.NewDecoder(bytes.NewReader(schema))
			decoder.DisallowUnknownFields()
			if err := decoder.Decode(&contract); err != nil {
				t.Fatal(err)
			}
			if !json.Valid(schema) || contract.Dialect != "https://json-schema.org/draft/2020-12/schema" {
				t.Fatal("invalid schema")
			}
			example, err := os.ReadFile(filepath.Join(root, "examples", command+".json"))
			if err != nil {
				t.Fatal(err)
			}
			var want, got any
			if err := json.Unmarshal(example, &want); err != nil {
				t.Fatal(err)
			}
			contract.check(t, command, want)
			var data []byte
			if command == "notification" {
				data = notificationOutput(t)
			} else {
				jsonFixture(t)
				args := []string{"--json", "--repo", "team/repo", "--run", "11"}
				if command == "logs" {
					args = append(args, "--failed")
				}
				var out bytes.Buffer
				if err := runReportCommand(&out, command, args); err != nil {
					t.Fatal(err)
				}
				data = out.Bytes()
				if command == "runs" || command == "status" {
					contract.check(t, command, jsonSummary(t, command))
				}
			}
			if err := json.Unmarshal(data, &got); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(want, got) {
				t.Fatalf("example out of sync with output: %s", data)
			}
		})
	}
}

func jsonSummary(t *testing.T, command string) any {
	t.Helper()
	var out bytes.Buffer
	if err := runReportCommand(&out, command, []string{"--json", "--repo", "team/repo"}); err != nil {
		t.Fatal(err)
	}
	var summary any
	if err := json.Unmarshal(out.Bytes(), &summary); err != nil {
		t.Fatal(err)
	}
	return summary
}
