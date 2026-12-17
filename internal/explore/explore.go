// Package explore implements the CSV analysis behind the shallow-explore CLI:
// reading, type inference, descriptive statistics, frequency histograms,
// filtering, JSON export, correlation and z-score anomaly detection.
//
// Records are [][]string as produced by encoding/csv, with the header in
// records[0]. Rows may be ragged; missing cells are treated as empty.
package explore

import (
	"bufio"
	"bytes"
	"cmp"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
)

// ErrEmpty is returned when the input contains no header row.
var ErrEmpty = errors.New("csv is empty: no header row")

// ReadCSV parses all records from r. Ragged rows are allowed and a leading
// UTF-8 byte order mark is stripped from the header.
func ReadCSV(r io.Reader) ([][]string, error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = -1
	records, err := cr.ReadAll()
	if err != nil {
		return nil, err
	}
	if len(records) == 0 {
		return nil, ErrEmpty
	}
	records[0][0] = strings.TrimPrefix(records[0][0], "\ufeff")
	return records, nil
}

// ReadCSVFile opens path and parses it with ReadCSV.
func ReadCSVFile(path string) ([][]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }() // read-only: close errors carry no data loss

	records, err := ReadCSV(bufio.NewReader(f))
	if err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	return records, nil
}

// ColumnIndex returns the index of the first header equal to name, or -1.
func ColumnIndex(header []string, name string) int {
	return slices.Index(header, name)
}

// Column returns the data values (header excluded) of column idx. Cells
// missing from short rows are returned as "".
func Column(records [][]string, idx int) []string {
	values := make([]string, 0, max(len(records)-1, 0))
	for _, row := range dataRows(records) {
		values = append(values, cell(row, idx))
	}
	return values
}

// ParseNumber parses s as a finite float64, ignoring surrounding whitespace.
// NaN and infinities are rejected so that words like "nan" or "Infinity"
// are not mistaken for numbers.
func ParseNumber(s string) (float64, bool) {
	f, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if err != nil || math.IsNaN(f) || math.IsInf(f, 0) {
		return 0, false
	}
	return f, true
}

// ParseNumeric converts a column to numbers. Empty cells are skipped. It
// reports false if any non-empty cell is not a number or if there are no
// numbers at all.
func ParseNumeric(values []string) ([]float64, bool) {
	nums := make([]float64, 0, len(values))
	for _, v := range values {
		if isBlank(v) {
			continue
		}
		f, ok := ParseNumber(v)
		if !ok {
			return nil, false
		}
		nums = append(nums, f)
	}
	return nums, len(nums) > 0
}

// Stats holds descriptive statistics for a numeric column. StdDev is the
// population standard deviation.
type Stats struct {
	Count  int
	Min    float64
	Max    float64
	Mean   float64
	Median float64
	StdDev float64
}

// Describe computes Stats for nums without modifying it. It reports false
// for an empty slice.
func Describe(nums []float64) (Stats, bool) {
	n := len(nums)
	if n == 0 {
		return Stats{}, false
	}
	sorted := slices.Clone(nums)
	slices.Sort(sorted)

	median := sorted[n/2]
	if n%2 == 0 {
		median = (sorted[n/2-1] + sorted[n/2]) / 2
	}
	mean, sd := meanStdDev(nums)
	return Stats{
		Count:  n,
		Min:    sorted[0],
		Max:    sorted[n-1],
		Mean:   mean,
		Median: median,
		StdDev: sd,
	}, true
}

// meanStdDev uses Welford's algorithm for numerical stability.
func meanStdDev(nums []float64) (mean, stdDev float64) {
	var m2 float64
	for i, x := range nums {
		delta := x - mean
		mean += delta / float64(i+1)
		m2 += delta * (x - mean)
	}
	return mean, math.Sqrt(m2 / float64(len(nums)))
}

// FormatStats renders s as an aligned block suitable for a plot caption.
func FormatStats(s Stats) string {
	return fmt.Sprintf(`(The plot is a general trend of all points)

 Count: %d
   Min: %s
   Max: %s
  Mean: %s
Median: %s
StdDev: %s
`, s.Count, FormatNumber(s.Min), FormatNumber(s.Max), FormatNumber(s.Mean), FormatNumber(s.Median), FormatNumber(s.StdDev))
}

// FormatNumber prints f with at most four decimal places and no trailing
// zeros.
func FormatNumber(f float64) string {
	s := strconv.FormatFloat(f, 'f', 4, 64)
	s = strings.TrimRight(s, "0")
	s = strings.TrimSuffix(s, ".")
	if s == "-0" {
		return "0"
	}
	return s
}

// Count is a distinct value and how often it occurs.
type Count struct {
	Value string
	N     int
}

// Frequencies counts distinct values, sorted by count descending and then
// by value ascending so output is deterministic.
func Frequencies(values []string) []Count {
	m := make(map[string]int)
	for _, v := range values {
		m[v]++
	}
	counts := make([]Count, 0, len(m))
	for v, n := range m {
		counts = append(counts, Count{Value: v, N: n})
	}
	slices.SortFunc(counts, func(a, b Count) int {
		if c := cmp.Compare(b.N, a.N); c != 0 {
			return c
		}
		return strings.Compare(a.Value, b.Value)
	})
	return counts
}

const labelWidth = 20

// Histogram renders the top entries of counts (as returned by Frequencies)
// as a horizontal bar chart whose longest bar is at most width cells.
func Histogram(counts []Count, top, width int) string {
	if len(counts) == 0 {
		return "No values\n"
	}
	var b strings.Builder
	b.WriteString("Horizontal Histogram")
	if len(counts) > top {
		fmt.Fprintf(&b, " - Top %d", top)
	}
	b.WriteString("\n\n")

	peak := counts[0].N
	for _, c := range counts[:min(top, len(counts))] {
		bar := c.N
		if peak > width {
			bar = max(1, c.N*width/peak)
		}
		fmt.Fprintf(&b, "%*s: %s (%d)\n", labelWidth, label(c.Value), strings.Repeat("☐", bar), c.N)
	}
	fmt.Fprintf(&b, "%*s: %d\n", labelWidth, "Unique Values", len(counts))
	return b.String()
}

func label(v string) string {
	if isBlank(v) {
		return "(empty)"
	}
	r := []rune(v)
	if len(r) > labelWidth {
		return string(r[:labelWidth-3]) + "..."
	}
	return v
}

// Column types reported by InferType.
const (
	TypeInteger = "integer"
	TypeFloat   = "float"
	TypeString  = "string"
	TypeEmpty   = "empty"
)

// InferType classifies a column from all of its non-empty values.
func InferType(values []string) string {
	seen, isInt, isNum := false, true, true
	for _, v := range values {
		if isBlank(v) {
			continue
		}
		seen = true
		if isInt {
			if _, err := strconv.ParseInt(strings.TrimSpace(v), 10, 64); err != nil {
				isInt = false
			}
		}
		if _, ok := ParseNumber(v); !ok {
			isNum = false
			break
		}
	}
	switch {
	case !seen:
		return TypeEmpty
	case isInt:
		return TypeInteger
	case isNum:
		return TypeFloat
	default:
		return TypeString
	}
}

// ColumnSummary describes one column of a CSV.
type ColumnSummary struct {
	Name string
	Type string
	// Filled is the number of non-empty cells.
	Filled int
	// Completeness is Filled as a percentage of all data rows.
	Completeness float64
}

// Summary describes a whole CSV.
type Summary struct {
	Rows    int
	Columns []ColumnSummary
}

// Summarize computes row count, column types and completeness.
func Summarize(records [][]string) Summary {
	rows := len(records) - 1
	s := Summary{Rows: rows, Columns: make([]ColumnSummary, len(records[0]))}
	for i, name := range records[0] {
		values := Column(records, i)
		filled := 0
		for _, v := range values {
			if !isBlank(v) {
				filled++
			}
		}
		var pct float64
		if rows > 0 {
			pct = float64(filled) / float64(rows) * 100
		}
		s.Columns[i] = ColumnSummary{Name: name, Type: InferType(values), Filled: filled, Completeness: pct}
	}
	return s
}

// Condition is a filter predicate name.
type Condition string

// Supported filter conditions.
const (
	Equals      Condition = "equals"
	Contains    Condition = "contains"
	GreaterThan Condition = "greater_than"
	LessThan    Condition = "less_than"
	StartsWith  Condition = "starts_with"
	EndsWith    Condition = "ends_with"
)

// Conditions lists every supported Condition.
var Conditions = []Condition{Equals, Contains, GreaterThan, LessThan, StartsWith, EndsWith}

// Filter returns the header plus every row whose cell in column satisfies
// cond against value. Numeric conditions skip rows whose cell is not a
// number.
func Filter(records [][]string, column string, cond Condition, value string) ([][]string, error) {
	idx := ColumnIndex(records[0], column)
	if idx == -1 {
		return nil, fmt.Errorf("column %q not found", column)
	}

	var match func(string) bool
	switch cond {
	case Equals:
		match = func(c string) bool { return c == value }
	case Contains:
		match = func(c string) bool { return strings.Contains(c, value) }
	case StartsWith:
		match = func(c string) bool { return strings.HasPrefix(c, value) }
	case EndsWith:
		match = func(c string) bool { return strings.HasSuffix(c, value) }
	case GreaterThan, LessThan:
		want, ok := ParseNumber(value)
		if !ok {
			return nil, fmt.Errorf("condition %s needs a numeric value, got %q", cond, value)
		}
		match = func(c string) bool {
			got, ok := ParseNumber(c)
			if !ok {
				return false
			}
			if cond == GreaterThan {
				return got > want
			}
			return got < want
		}
	default:
		return nil, fmt.Errorf("unknown condition %q", cond)
	}

	filtered := [][]string{records[0]}
	for _, row := range dataRows(records) {
		if match(cell(row, idx)) {
			filtered = append(filtered, row)
		}
	}
	return filtered, nil
}

// WriteJSON writes records as a JSON array of objects keyed by header,
// preserving column order. Cells beyond the header are dropped; missing
// cells become "".
func WriteJSON(w io.Writer, records [][]string) error {
	keys := make([][]byte, len(records[0]))
	for i, h := range records[0] {
		keys[i] = jsonString(h)
	}

	bw := bufio.NewWriter(w)
	bw.WriteByte('[')
	for i, row := range dataRows(records) {
		if i > 0 {
			bw.WriteByte(',')
		}
		bw.WriteString("\n  {")
		for j, k := range keys {
			if j > 0 {
				bw.WriteByte(',')
			}
			bw.WriteString("\n    ")
			bw.Write(k)
			bw.WriteString(": ")
			bw.Write(jsonString(cell(row, j)))
		}
		bw.WriteString("\n  }")
	}
	if len(records) > 1 {
		bw.WriteByte('\n')
	}
	bw.WriteString("]\n")
	return bw.Flush()
}

// ExportJSON writes records to path with WriteJSON.
func ExportJSON(records [][]string, path string) (err error) {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer func() {
		if cerr := f.Close(); err == nil {
			err = cerr
		}
	}()
	return WriteJSON(f, records)
}

func jsonString(s string) []byte {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(s) // encoding a string cannot fail
	return bytes.TrimSuffix(buf.Bytes(), []byte("\n"))
}

// Correlate computes the Pearson correlation coefficient between two
// columns over rows where both cells are numbers, and the number of such
// rows.
func Correlate(records [][]string, column1, column2 string) (r float64, n int, err error) {
	i1, i2 := ColumnIndex(records[0], column1), ColumnIndex(records[0], column2)
	for _, c := range []struct {
		name string
		idx  int
	}{{column1, i1}, {column2, i2}} {
		if c.idx == -1 {
			return 0, 0, fmt.Errorf("column %q not found", c.name)
		}
	}

	var xs, ys []float64
	for _, row := range dataRows(records) {
		x, ok1 := ParseNumber(cell(row, i1))
		y, ok2 := ParseNumber(cell(row, i2))
		if ok1 && ok2 {
			xs = append(xs, x)
			ys = append(ys, y)
		}
	}
	n = len(xs)
	if n < 2 {
		return 0, n, fmt.Errorf("need at least 2 rows where both columns are numeric, found %d", n)
	}

	xMean, _ := meanStdDev(xs)
	yMean, _ := meanStdDev(ys)
	var num, xDen, yDen float64
	for i := range xs {
		dx, dy := xs[i]-xMean, ys[i]-yMean
		num += dx * dy
		xDen += dx * dx
		yDen += dy * dy
	}
	if xDen == 0 || yDen == 0 {
		return 0, n, errors.New("correlation is undefined: a column has no variation")
	}
	return num / math.Sqrt(xDen*yDen), n, nil
}

// InterpretCorrelation describes the strength and direction of r.
func InterpretCorrelation(r float64) string {
	var s string
	switch a := math.Abs(r); {
	case a >= 0.9:
		s = "Very strong relationship"
	case a >= 0.7:
		s = "Strong relationship"
	case a >= 0.5:
		s = "Moderate relationship"
	case a >= 0.3:
		s = "Weak relationship"
	default:
		return "Little to no relationship"
	}
	if r < 0 {
		return s + " (negative/inverse)"
	}
	return s + " (positive/direct)"
}

// MinAnomalySamples is the fewest numeric values a column needs before
// DetectAnomalies examines it.
const MinAnomalySamples = 5

// Anomaly is a single outlying cell. Row is the 1-based data row number
// (the header is row 0).
type Anomaly struct {
	Row    int
	Value  string
	ZScore float64
}

// ColumnAnomalies groups the anomalies found in one column.
type ColumnAnomalies struct {
	Column    string
	Mean      float64
	StdDev    float64
	Anomalies []Anomaly
}

// DetectAnomalies flags cells in numeric columns whose absolute z-score
// exceeds threshold. Results are in column order; columns without
// anomalies are omitted.
func DetectAnomalies(records [][]string, threshold float64) []ColumnAnomalies {
	var out []ColumnAnomalies
	for col, name := range records[0] {
		var values []float64
		var rows []int
		numeric := true
		for i, row := range dataRows(records) {
			c := cell(row, col)
			if isBlank(c) {
				continue
			}
			v, ok := ParseNumber(c)
			if !ok {
				numeric = false
				break
			}
			values = append(values, v)
			rows = append(rows, i+1)
		}
		if !numeric || len(values) < MinAnomalySamples {
			continue
		}

		mean, sd := meanStdDev(values)
		if sd == 0 {
			continue
		}
		ca := ColumnAnomalies{Column: name, Mean: mean, StdDev: sd}
		for i, v := range values {
			if z := (v - mean) / sd; math.Abs(z) > threshold {
				ca.Anomalies = append(ca.Anomalies, Anomaly{Row: rows[i], Value: cell(records[rows[i]], col), ZScore: z})
			}
		}
		if len(ca.Anomalies) > 0 {
			out = append(out, ca)
		}
	}
	return out
}

func dataRows(records [][]string) [][]string {
	if len(records) < 2 {
		return nil
	}
	return records[1:]
}

func cell(row []string, idx int) string {
	if idx < len(row) {
		return row[idx]
	}
	return ""
}

func isBlank(s string) bool {
	return strings.TrimSpace(s) == ""
}
