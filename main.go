// Command shallow-explore is a quick gut check for CSV files: it plots
// numeric columns, histograms text columns, and offers summary, filter,
// JSON export, correlation and anomaly detection modes.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/guptarohit/asciigraph"

	"github.com/tmickleydoyle/shallow-explore/internal/explore"
)

// version is set at build time with -ldflags "-X main.version=...".
var version = ""

const (
	histogramTop   = 10
	histogramWidth = 75
	plotHeight     = 20
	plotWidth      = 90
	maxAnomalies   = 5
)

type options struct {
	csv        string
	style      string
	column     string
	condition  string
	value      string
	summary    bool
	exportJSON bool
	exportPath string
	correlate  bool
	col1       string
	col2       string
	anomalies  bool
	threshold  float64
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("shallow-explore", flag.ContinueOnError)
	fs.SetOutput(stderr)

	var o options
	var showVersion bool
	conditions := make([]string, len(explore.Conditions))
	for i, c := range explore.Conditions {
		conditions[i] = string(c)
	}

	fs.StringVar(&o.csv, "csv", "", "path to the CSV file, or - for stdin (may also be given as the first argument)")
	fs.StringVar(&o.style, "style", "light", "output style: light or dark")
	fs.BoolVar(&o.summary, "summary", false, "print row count, column types and completeness")
	fs.StringVar(&o.column, "column", "", "filter rows on this column (requires -value)")
	fs.StringVar(&o.condition, "condition", string(explore.Equals), "filter condition: "+strings.Join(conditions, ", "))
	fs.StringVar(&o.value, "value", "", "value to compare against when filtering")
	fs.BoolVar(&o.exportJSON, "export-json", false, "export rows to JSON")
	fs.StringVar(&o.exportPath, "export-path", "", "JSON output path (default <name>_<timestamp>.json)")
	fs.BoolVar(&o.correlate, "correlate", false, "Pearson correlation between -col1 and -col2")
	fs.StringVar(&o.col1, "col1", "", "first column for -correlate")
	fs.StringVar(&o.col2, "col2", "", "second column for -correlate")
	fs.BoolVar(&o.anomalies, "anomalies", false, "flag numeric outliers by z-score")
	fs.Float64Var(&o.threshold, "threshold", 3.0, "absolute z-score above which a value is an anomaly")
	fs.BoolVar(&showVersion, "version", false, "print version and exit")
	fs.Usage = func() {
		fmt.Fprint(fs.Output(), "Usage: shallow-explore [flags] <file.csv>\n\nQuickly explore the columns of a CSV file from the terminal.\n\nFlags:\n")
		fs.PrintDefaults()
		fmt.Fprint(fs.Output(), "\nFiltering (-column/-value) applies before any other mode.\n")
	}

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if showVersion {
		fmt.Fprintln(stdout, "shallow-explore", resolveVersion())
		return 0
	}
	if o.csv == "" && fs.NArg() > 0 {
		o.csv = fs.Arg(0)
		fs.Args()[0] = ""
	}
	if err := o.validate(fs.Args()); err != nil {
		fmt.Fprintf(stderr, "shallow-explore: %v\n\n", err)
		fs.Usage()
		return 2
	}
	if err := execute(o, stdin, stdout); err != nil {
		fmt.Fprintf(stderr, "shallow-explore: %v\n", err)
		return 1
	}
	return 0
}

func (o options) validate(rest []string) error {
	var extra []string
	for _, a := range rest {
		if a != "" {
			extra = append(extra, a)
		}
	}
	modes := 0
	for _, on := range []bool{o.summary, o.exportJSON, o.correlate, o.anomalies} {
		if on {
			modes++
		}
	}
	switch {
	case o.csv == "":
		return errors.New("no CSV file given")
	case len(extra) > 0:
		return fmt.Errorf("unexpected arguments: %s", strings.Join(extra, " "))
	case o.style != "light" && o.style != "dark":
		return fmt.Errorf("unknown -style %q (want light or dark)", o.style)
	case modes > 1:
		return errors.New("-summary, -export-json, -correlate and -anomalies are mutually exclusive")
	case (o.column == "") != (o.value == ""):
		return errors.New("filtering needs both -column and -value")
	case o.correlate && (o.col1 == "" || o.col2 == ""):
		return errors.New("-correlate needs both -col1 and -col2")
	case o.anomalies && o.threshold <= 0:
		return errors.New("-threshold must be greater than 0")
	case o.exportPath != "" && !o.exportJSON:
		return errors.New("-export-path requires -export-json")
	}
	return nil
}

func execute(o options, stdin io.Reader, stdout io.Writer) error {
	var records [][]string
	var err error
	if o.csv == "-" {
		records, err = explore.ReadCSV(stdin)
	} else {
		records, err = explore.ReadCSVFile(o.csv)
	}
	if err != nil {
		return err
	}

	box := newStyle(lipgloss.NewRenderer(stdout), o.style == "dark")
	show := func(s string) { fmt.Fprintln(stdout, box.Render(strings.TrimRight(s, "\n"))) }

	if o.column != "" {
		records, err = explore.Filter(records, o.column, explore.Condition(o.condition), o.value)
		if err != nil {
			return err
		}
		show(fmt.Sprintf("Filtered rows where %s %s %s: %d match", o.column, o.condition, o.value, len(records)-1))
	}

	switch {
	case o.summary:
		show(summaryText(o.csv, explore.Summarize(records)))
	case o.exportJSON:
		path := o.exportPath
		if path == "" {
			path = defaultExportPath(o.csv, time.Now())
		}
		if err := explore.ExportJSON(records, path); err != nil {
			return fmt.Errorf("export JSON: %w", err)
		}
		show(fmt.Sprintf("Exported %d rows to %s", len(records)-1, path))
	case o.correlate:
		r, n, err := explore.Correlate(records, o.col1, o.col2)
		if err != nil {
			return err
		}
		show(fmt.Sprintf("Correlation between %q and %q: %.4f (n=%d)\nInterpretation: %s",
			o.col1, o.col2, r, n, explore.InterpretCorrelation(r)))
	case o.anomalies:
		found := explore.DetectAnomalies(records, o.threshold)
		if len(found) == 0 {
			show(fmt.Sprintf("No anomalies detected with threshold %g", o.threshold))
		}
		for _, ca := range found {
			show(anomalyText(ca, o.threshold))
		}
	default:
		for i, name := range records[0] {
			show(columnText(name, explore.Column(records, i)))
		}
	}
	return nil
}

func newStyle(r *lipgloss.Renderer, dark bool) lipgloss.Style {
	fg, bg := lipgloss.Color("#808080"), lipgloss.Color("#FAFAFA")
	if dark {
		fg, bg = bg, fg
	}
	return r.NewStyle().
		Bold(true).
		Foreground(fg).
		Background(bg).
		Padding(1, 2).
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(fg)
}

func columnText(name string, values []string) string {
	title := fmt.Sprintf("Column: %s\n\n", name)
	if nums, ok := explore.ParseNumeric(values); ok {
		stats, _ := explore.Describe(nums)
		return title + asciigraph.Plot(nums,
			asciigraph.Height(plotHeight),
			asciigraph.Width(plotWidth),
			asciigraph.Caption(explore.FormatStats(stats)))
	}
	return title + explore.Histogram(explore.Frequencies(values), histogramTop, histogramWidth)
}

func summaryText(source string, s explore.Summary) string {
	var b strings.Builder
	fmt.Fprintf(&b, "CSV Summary for: %s\n\nTotal Rows: %d\nTotal Columns: %d\n\nColumns:\n", source, s.Rows, len(s.Columns))
	for _, c := range s.Columns {
		fmt.Fprintf(&b, "  %s (Type: %s, Completeness: %.1f%%)\n", c.Name, c.Type, c.Completeness)
	}
	return b.String()
}

func anomalyText(ca explore.ColumnAnomalies, threshold float64) string {
	var b strings.Builder
	noun := "anomalies"
	if len(ca.Anomalies) == 1 {
		noun = "anomaly"
	}
	fmt.Fprintf(&b, "Column %q: %d %s (|z| > %g, mean %s, std dev %s)\n",
		ca.Column, len(ca.Anomalies), noun, threshold, explore.FormatNumber(ca.Mean), explore.FormatNumber(ca.StdDev))
	for _, a := range ca.Anomalies[:min(maxAnomalies, len(ca.Anomalies))] {
		fmt.Fprintf(&b, "  Row %d: %s (z=%.2f)\n", a.Row, a.Value, a.ZScore)
	}
	if extra := len(ca.Anomalies) - maxAnomalies; extra > 0 {
		fmt.Fprintf(&b, "  ... and %d more\n", extra)
	}
	return b.String()
}

func defaultExportPath(source string, now time.Time) string {
	base := "stdin"
	if source != "-" {
		base = strings.TrimSuffix(filepath.Base(source), filepath.Ext(source))
	}
	return base + "_" + now.Format("20060102_150405") + ".json"
}

func resolveVersion() string {
	if version != "" {
		return version
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}
	return "dev"
}
