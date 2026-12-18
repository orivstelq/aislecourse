package main

import (
	"bytes"
	"github.com/orivstelq/aislecourse"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestVerifySavedPlan(t *testing.T) {
	var saved bytes.Buffer
	if code, err := run([]string{"plan", "@sample"}, nil, &saved, io.Discard); code != 0 || err != nil {
		t.Fatal(code, err)
	}
	path := filepath.Join(t.TempDir(), "plan.json")
	if err := os.WriteFile(path, saved.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	sample, err := assets.ReadFile("warehouse.json")
	if err != nil {
		t.Fatal(err)
	}
	plan := saved.String()
	for _, tc := range []struct {
		name, scenario, planFile, data string
		want                           int
	}{
		{"file", "@sample", path, "", 0},
		{"scenario stdin", "-", path, string(sample), 0},
		{"plan stdin", "@sample", "-", plan, 0},
		{"double stdin", "-", "-", "", 2},
		{"tampered", "@sample", "-", strings.Replace(plan, `"battery": `, `"battery": -`, 1), 1},
		{"unsolved", "@sample", "-", strings.Replace(plan, "solved", "canceled", 1), 1},
		{"duplicate", "@sample", "-", strings.Replace(plan, "{", `{"version": 1,`, 1), 2},
		{"alias", "@sample", "-", strings.Replace(plan, "battery", "Battery", 1), 2},
		{"unknown", "@sample", "-", strings.Replace(plan, "battery", "extra", 1), 2},
		{"trailing", "@sample", "-", plan + "{}", 2},
		{"oversize", "@sample", "-", plan + strings.Repeat(" ", aislecourse.MaxResultBytes), 2},
		{"null", "@sample", "-", strings.Replace(plan, `"progress": 0`, `"progress": null`, 1), 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			code, err := run([]string{"verify", tc.scenario, tc.planFile}, strings.NewReader(tc.data), &out, io.Discard)
			if code != tc.want || (err == nil) != (code == 0) || (out.Len() > 0) != (code == 0) {
				t.Fatalf("got %d, %v, %q", code, err, out.String())
			}
		})
	}
}
