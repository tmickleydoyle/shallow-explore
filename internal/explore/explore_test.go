package explore

import (
	"bytes"
	"encoding/json"
	"errors"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func mustRead(t *testing.T, s string) [][]string {
	t.Helper()
	records, err := ReadCSV(strings.NewReader(s))
	if err != nil {
		t.Fatalf("ReadCSV: %v", err)
	}
	return records
}

func approx(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

func TestReadCSV(t *testing.T) {
	t.Run("ragged rows and BOM", func(t *testing.T) {
		got := mustRead(t, "\ufeffa,b\n1\n2,3,4\n")
		want := [][]string{{"a", "b"}, {"1"}, {"2", "3", "4"}}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("got %q, want %q", got, want)
		}
	})
	t.Run("empty", func(t *testing.T) {
		if _, err := ReadCSV(strings.NewReader("")); !errors.Is(err, ErrEmpty) {
			t.Fatalf("err = %v, want ErrEmpty", err)
		}
	})
	t.Run("malformed", func(t *testing.T) {
		if _, err := ReadCSV(strings.NewReader("a\n\"unterminated\n")); err == nil {
			t.Fatal("expected parse error")
		}
	})
}

func TestReadCSVFile(t *testing.T) {
	records, err := ReadCSVFile("../../testdata/sample.csv")
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 21 || records[0][0] != "name" {
		t.Fatalf("unexpected records: %d rows, header %q", len(records), records[0])
	}
	if _, err := ReadCSVFile(filepath.Join(t.TempDir(), "missing.csv")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("err = %v, want ErrNotExist", err)
	}
}

func TestColumn(t *testing.T) {
	records := [][]string{{"a", "b"}, {"1", "2"}, {"3"}}
	if got := Column(records, 1); !reflect.DeepEqual(got, []string{"2", ""}) {
		t.Fatalf("got %q", got)
	}
	if got := Column(records[:1], 0); len(got) != 0 {
		t.Fatalf("header-only column = %q", got)
	}
}

func TestParseNumber(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want float64
		ok   bool
	}{
		{"1", 1, true},
		{" 2.5 ", 2.5, true},
		{"-3e2", -300, true},
		{"NaN", 0, false},
		{"inf", 0, false},
		{"Infinity", 0, false},
		{"1e400", 0, false},
		{"abc", 0, false},
		{"", 0, false},
	} {
		got, ok := ParseNumber(tc.in)
		if ok != tc.ok || got != tc.want {
			t.Errorf("ParseNumber(%q) = %v, %v; want %v, %v", tc.in, got, ok, tc.want, tc.ok)
		}
	}
}

func TestParseNumeric(t *testing.T) {
	for _, tc := range []struct {
		name string
		in   []string
		want []float64
		ok   bool
	}{
		{"ints", []string{"1", "2", "3"}, []float64{1, 2, 3}, true},
		{"skips blanks", []string{"1", "", " ", "2.5"}, []float64{1, 2.5}, true},
		{"mixed is not numeric", []string{"1", "two", "3"}, nil, false},
		{"words", []string{"one", "two"}, nil, false},
		{"all blank", []string{"", ""}, nil, false},
		{"nan word", []string{"1", "nan"}, nil, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := ParseNumeric(tc.in)
			if ok != tc.ok || (ok && !reflect.DeepEqual(got, tc.want)) {
				t.Fatalf("got %v, %v; want %v, %v", got, ok, tc.want, tc.ok)
			}
		})
	}
}

func TestDescribe(t *testing.T) {
	in := []float64{4, 1, 3, 2}
	s, ok := Describe(in)
	if !ok {
		t.Fatal("Describe reported no data")
	}
	if s.Count != 4 || s.Min != 1 || s.Max != 4 || !approx(s.Mean, 2.5) || !approx(s.Median, 2.5) || !approx(s.StdDev, math.Sqrt(1.25)) {
		t.Fatalf("unexpected stats %+v", s)
	}
	if !reflect.DeepEqual(in, []float64{4, 1, 3, 2}) {
		t.Fatalf("Describe mutated its input: %v", in)
	}

	odd, _ := Describe([]float64{5, 1, 9})
	if odd.Median != 5 {
		t.Fatalf("odd median = %v", odd.Median)
	}
	if _, ok := Describe(nil); ok {
		t.Fatal("Describe(nil) reported data")
	}
}

func TestFormatNumber(t *testing.T) {
	for in, want := range map[float64]string{
		0: "0", 2.5: "2.5", 3: "3", -1.23456: "-1.2346", 1234567.1: "1234567.1", -0.00001: "0",
	} {
		if got := FormatNumber(in); got != want {
			t.Errorf("FormatNumber(%v) = %q, want %q", in, got, want)
		}
	}
}

func TestFormatStats(t *testing.T) {
	out := FormatStats(Stats{Count: 2, Min: 1, Max: 2, Mean: 1.5, Median: 1.5})
	for _, want := range []string{"Count: 2", "Mean: 1.5", "Median: 1.5", "StdDev: 0"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
}

func TestFrequencies(t *testing.T) {
	got := Frequencies([]string{"b", "a", "c", "a", "b", "a"})
	want := []Count{{"a", 3}, {"b", 2}, {"c", 1}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	ties := Frequencies([]string{"z", "y", "x"})
	if ties[0].Value != "x" || ties[2].Value != "z" {
		t.Fatalf("ties not ordered by value: %v", ties)
	}
}

func TestHistogram(t *testing.T) {
	t.Run("empty", func(t *testing.T) {
		if got := Histogram(nil, 10, 75); got != "No values\n" {
			t.Fatalf("got %q", got)
		}
	})
	t.Run("top and scaling", func(t *testing.T) {
		var counts []Count
		for i := 0; i < 12; i++ {
			counts = append(counts, Count{Value: string(rune('a' + i)), N: 200 - i})
		}
		out := Histogram(counts, 10, 50)
		if !strings.Contains(out, "Top 10") || !strings.Contains(out, "Unique Values: 12") {
			t.Fatalf("missing header/footer:\n%s", out)
		}
		if strings.Contains(out, " l:") {
			t.Fatalf("11th+ entries should be cut:\n%s", out)
		}
		if n := strings.Count(strings.Split(out, "\n")[2], "☐"); n != 50 {
			t.Fatalf("longest bar = %d cells, want 50", n)
		}
	})
	t.Run("labels", func(t *testing.T) {
		long := strings.Repeat("é", 30)
		out := Histogram([]Count{{long, 1}, {"", 1}}, 10, 75)
		if !strings.Contains(out, strings.Repeat("é", 17)+"...") {
			t.Fatalf("multibyte label not truncated by rune:\n%s", out)
		}
		if !strings.Contains(out, "(empty)") {
			t.Fatalf("blank label not shown as (empty):\n%s", out)
		}
	})
}

func TestInferType(t *testing.T) {
	for _, tc := range []struct {
		in   []string
		want string
	}{
		{[]string{"1", "", "3"}, TypeInteger},
		{[]string{"1", "2.5"}, TypeFloat},
		{[]string{"1", "x"}, TypeString},
		{[]string{"", " "}, TypeEmpty},
		{nil, TypeEmpty},
		{[]string{"nan"}, TypeString},
	} {
		if got := InferType(tc.in); got != tc.want {
			t.Errorf("InferType(%q) = %s, want %s", tc.in, got, tc.want)
		}
	}
}

func TestSummarize(t *testing.T) {
	s := Summarize(mustRead(t, "id,name,score,blank\n1,a,1.5,\n2,,2,\n3,c,x,\n4,d\n"))
	if s.Rows != 4 || len(s.Columns) != 4 {
		t.Fatalf("rows=%d cols=%d", s.Rows, len(s.Columns))
	}
	want := []ColumnSummary{
		{"id", TypeInteger, 4, 100},
		{"name", TypeString, 3, 75},
		{"score", TypeString, 3, 75},
		{"blank", TypeEmpty, 0, 0},
	}
	if !reflect.DeepEqual(s.Columns, want) {
		t.Fatalf("got %+v\nwant %+v", s.Columns, want)
	}

	headerOnly := Summarize([][]string{{"a"}})
	if headerOnly.Rows != 0 || headerOnly.Columns[0].Completeness != 0 {
		t.Fatalf("header-only summary %+v", headerOnly)
	}
}

func TestFilter(t *testing.T) {
	records := mustRead(t, "name,age\nann,30\nbob,25\nbea,x\ncal\n")
	for _, tc := range []struct {
		cond  Condition
		value string
		want  []string
	}{
		{Equals, "bob", []string{"bob"}},
		{Contains, "b", []string{"bob", "bea"}},
		{StartsWith, "b", []string{"bob", "bea"}},
		{EndsWith, "n", []string{"ann"}},
		{GreaterThan, "26", []string{"ann"}},
		{LessThan, "26", []string{"bob"}},
	} {
		t.Run(string(tc.cond), func(t *testing.T) {
			col := "name"
			if tc.cond == GreaterThan || tc.cond == LessThan {
				col = "age"
			}
			got, err := Filter(records, col, tc.cond, tc.value)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got[0], records[0]) {
				t.Fatalf("header dropped: %q", got[0])
			}
			if names := Column(got, 0); !reflect.DeepEqual(names, tc.want) {
				t.Fatalf("got %q, want %q", names, tc.want)
			}
		})
	}

	for name, call := range map[string]func() ([][]string, error){
		"unknown column":    func() ([][]string, error) { return Filter(records, "nope", Equals, "x") },
		"unknown condition": func() ([][]string, error) { return Filter(records, "name", "like", "x") },
		"non-numeric value": func() ([][]string, error) { return Filter(records, "age", GreaterThan, "old") },
	} {
		if _, err := call(); err == nil {
			t.Errorf("%s: expected error", name)
		}
	}
}

func TestWriteJSON(t *testing.T) {
	var buf bytes.Buffer
	records := [][]string{{"z", "a", "html"}, {"1", "2", "<b>&"}, {"3"}}
	if err := WriteJSON(&buf, records); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if strings.Index(out, `"z"`) > strings.Index(out, `"a"`) {
		t.Fatalf("column order not preserved:\n%s", out)
	}
	if !strings.Contains(out, `"<b>&"`) {
		t.Fatalf("HTML characters escaped:\n%s", out)
	}
	var got []map[string]string
	if err := json.Unmarshal(buf.Bytes(), &got); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, out)
	}
	want := []map[string]string{{"z": "1", "a": "2", "html": "<b>&"}, {"z": "3", "a": "", "html": ""}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}

	buf.Reset()
	if err := WriteJSON(&buf, [][]string{{"a"}}); err != nil || buf.String() != "[]\n" {
		t.Fatalf("header-only = %q, %v", buf.String(), err)
	}
}

func TestExportJSON(t *testing.T) {
	path := filepath.Join(t.TempDir(), "out.json")
	if err := ExportJSON([][]string{{"a"}, {"1"}}, path); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !json.Valid(data) {
		t.Fatalf("invalid JSON: %s", data)
	}
	if err := ExportJSON([][]string{{"a"}}, filepath.Join(t.TempDir(), "missing", "out.json")); err == nil {
		t.Fatal("expected error for missing directory")
	}
}

func TestCorrelate(t *testing.T) {
	records := mustRead(t, "x,y,neg,flat,word\n1,2,10,5,a\n2,4,8,5,b\n3,6,6,5,c\n4,8,4,5,d\n")
	if r, n, err := Correlate(records, "x", "y"); err != nil || !approx(r, 1) || n != 4 {
		t.Fatalf("x,y = %v, %d, %v", r, n, err)
	}
	if r, _, err := Correlate(records, "x", "neg"); err != nil || !approx(r, -1) {
		t.Fatalf("x,neg = %v, %v", r, err)
	}
	for _, pair := range [][2]string{{"x", "missing"}, {"x", "flat"}, {"x", "word"}} {
		if _, _, err := Correlate(records, pair[0], pair[1]); err == nil {
			t.Errorf("Correlate(%q, %q): expected error", pair[0], pair[1])
		}
	}
}

func TestInterpretCorrelation(t *testing.T) {
	for r, want := range map[float64]string{
		0.95:  "Very strong relationship (positive/direct)",
		-0.75: "Strong relationship (negative/inverse)",
		0.5:   "Moderate relationship (positive/direct)",
		-0.3:  "Weak relationship (negative/inverse)",
		0.1:   "Little to no relationship",
		-0.1:  "Little to no relationship",
	} {
		if got := InterpretCorrelation(r); got != want {
			t.Errorf("InterpretCorrelation(%v) = %q, want %q", r, got, want)
		}
	}
}

func TestDetectAnomalies(t *testing.T) {
	records, err := ReadCSVFile("../../testdata/sample.csv")
	if err != nil {
		t.Fatal(err)
	}
	got := DetectAnomalies(records, 3)
	if len(got) != 1 || got[0].Column != "weight_kg" {
		t.Fatalf("got %+v", got)
	}
	a := got[0].Anomalies
	if len(a) != 1 || a[0].Row != 13 || a[0].Value != "410.0" || a[0].ZScore <= 3 {
		t.Fatalf("anomalies %+v", a)
	}

	small := mustRead(t, "v\n1\n1\n1\n100\n")
	if got := DetectAnomalies(small, 0.1); len(got) != 0 {
		t.Fatalf("columns under %d samples should be skipped: %+v", MinAnomalySamples, got)
	}
	flat := mustRead(t, "v\n1\n1\n1\n1\n1\n1\n")
	if got := DetectAnomalies(flat, 0.1); len(got) != 0 {
		t.Fatalf("zero-variance column flagged: %+v", got)
	}
	mixed := mustRead(t, "v\n1\n2\n3\n4\n5\nx\n1000\n")
	if got := DetectAnomalies(mixed, 0.1); len(got) != 0 {
		t.Fatalf("non-numeric column flagged: %+v", got)
	}
}

func BenchmarkDescribe(b *testing.B) {
	nums := make([]float64, 100_000)
	for i := range nums {
		nums[i] = float64((i * 7919) % 1000)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Describe(nums)
	}
}

func BenchmarkFrequencies(b *testing.B) {
	values := make([]string, 100_000)
	for i := range values {
		values[i] = string(rune('a' + i%26))
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Frequencies(values)
	}
}
