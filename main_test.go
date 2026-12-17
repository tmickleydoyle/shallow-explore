package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const sample = "testdata/sample.csv"

func runCLI(t *testing.T, stdin string, args ...string) (code int, stdout, stderr string) {
	t.Helper()
	var out, errOut bytes.Buffer
	code = run(args, strings.NewReader(stdin), &out, &errOut)
	return code, out.String(), errOut.String()
}

func TestRunModes(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
		want []string
	}{
		{"explore", []string{sample}, []string{"Column: age", "Median: 34.5", "Column: city", "Unique Values: 5", "(empty)"}},
		{"csv flag dark", []string{"-csv", sample, "-style", "dark"}, []string{"Column: name"}},
		{"summary", []string{"-summary", sample}, []string{"Total Rows: 20", "age (Type: integer, Completeness: 100.0%)", "city (Type: string, Completeness: 95.0%)"}},
		{"filter", []string{"-column", "city", "-value", "Boston", sample}, []string{"5 match", "Column: weight_kg"}},
		{"filter numeric then summary", []string{"-summary", "-column", "age", "-condition", "greater_than", "-value", "40", sample}, []string{"6 match", "Total Rows: 6"}},
		{"correlate", []string{"-correlate", "-col1", "height_cm", "-col2", "age", sample}, []string{"Correlation between \"height_cm\" and \"age\"", "n=20", "Interpretation:"}},
		{"anomalies", []string{"-anomalies", sample}, []string{"Column \"weight_kg\": 1 anomaly", "Row 13: 410.0"}},
		{"no anomalies", []string{"-anomalies", "-threshold", "10", sample}, []string{"No anomalies detected with threshold 10"}},
		{"version", []string{"-version"}, []string{"shallow-explore dev"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			code, out, errOut := runCLI(t, "", tc.args...)
			if code != 0 {
				t.Fatalf("exit %d, stderr: %s", code, errOut)
			}
			for _, w := range tc.want {
				if !strings.Contains(out, w) {
					t.Errorf("missing %q in output:\n%s", w, out)
				}
			}
		})
	}
}

func TestRunStdin(t *testing.T) {
	code, out, errOut := runCLI(t, "a,b\n1,x\n2,y\n", "-summary", "-")
	if code != 0 || !strings.Contains(out, "Total Rows: 2") {
		t.Fatalf("exit %d\nstdout: %s\nstderr: %s", code, out, errOut)
	}
}

func TestRunExportJSON(t *testing.T) {
	path := filepath.Join(t.TempDir(), "out.json")
	code, out, errOut := runCLI(t, "", "-export-json", "-export-path", path, "-column", "plan", "-value", "team", sample)
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	if !strings.Contains(out, "Exported 4 rows") {
		t.Errorf("unexpected output:\n%s", out)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var rows []map[string]string
	if err := json.Unmarshal(data, &rows); err != nil || len(rows) != 4 {
		t.Fatalf("rows=%d err=%v", len(rows), err)
	}
}

func TestRunErrors(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing.csv")
	empty := filepath.Join(t.TempDir(), "empty.csv")
	if err := os.WriteFile(empty, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name string
		args []string
		code int
		want string
	}{
		{"no file", nil, 2, "no CSV file given"},
		{"bad style", []string{"-style", "neon", sample}, 2, "unknown -style"},
		{"two modes", []string{"-summary", "-anomalies", sample}, 2, "mutually exclusive"},
		{"column without value", []string{"-column", "age", sample}, 2, "both -column and -value"},
		{"correlate without cols", []string{"-correlate", "-col1", "age", sample}, 2, "-col1 and -col2"},
		{"bad threshold", []string{"-anomalies", "-threshold", "0", sample}, 2, "-threshold"},
		{"export path alone", []string{"-export-path", "x.json", sample}, 2, "requires -export-json"},
		{"extra args", []string{sample, "other.csv"}, 2, "unexpected arguments: other.csv"},
		{"unknown flag", []string{"-nope", sample}, 2, "flag provided but not defined"},
		{"missing file", []string{missing}, 1, "no such file"},
		{"empty file", []string{empty}, 1, "csv is empty"},
		{"unknown column", []string{"-column", "nope", "-value", "x", sample}, 1, "column \"nope\" not found"},
		{"unknown condition", []string{"-column", "age", "-condition", "like", "-value", "x", sample}, 1, "unknown condition"},
		{"correlate text", []string{"-correlate", "-col1", "age", "-col2", "city", sample}, 1, "need at least 2 rows"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			code, _, errOut := runCLI(t, "", tc.args...)
			if code != tc.code {
				t.Fatalf("exit %d, want %d; stderr: %s", code, tc.code, errOut)
			}
			if !strings.Contains(errOut, tc.want) {
				t.Errorf("stderr missing %q:\n%s", tc.want, errOut)
			}
		})
	}
}

func TestRunHelp(t *testing.T) {
	code, _, errOut := runCLI(t, "", "-h")
	if code != 0 || !strings.Contains(errOut, "Usage: shallow-explore") {
		t.Fatalf("exit %d, stderr: %s", code, errOut)
	}
}

func TestDefaultExportPath(t *testing.T) {
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	if got := defaultExportPath("/data/sales.v2.csv", now); got != "sales.v2_20260102_030405.json" {
		t.Errorf("got %q", got)
	}
	if got := defaultExportPath("-", now); got != "stdin_20260102_030405.json" {
		t.Errorf("got %q", got)
	}
}
