<p align="center">
  <img src="assets/logo.svg" alt="shallow-explore: a quick gut check for your CSVs" width="640">
</p>

[![CI](https://github.com/tmickleydoyle/shallow-explore/actions/workflows/ci.yml/badge.svg)](https://github.com/tmickleydoyle/shallow-explore/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/tmickleydoyle/shallow-explore?sort=semver)](https://github.com/tmickleydoyle/shallow-explore/releases)
[![Go Reference](https://pkg.go.dev/badge/github.com/tmickleydoyle/shallow-explore.svg)](https://pkg.go.dev/github.com/tmickleydoyle/shallow-explore)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

Quickly explore a CSV file from the terminal.

`shallow-explore` is a gut check for data. Point it at a CSV and it plots every numeric column, draws a histogram for every text column, and shows the basic statistics, so you can confirm the data looks the way you expect before you dig deeper.

- **Explore**: a line plot plus count, min, max, mean, median and standard deviation for numeric columns, and a top-10 histogram for text columns
- **Summary**: row count, inferred column types and completeness
- **Filter**: `equals`, `contains`, `starts_with`, `ends_with`, `greater_than` and `less_than`, combinable with every mode
- **Export**: write rows to JSON, keeping column order
- **Correlate**: Pearson correlation between two columns, with a plain-English interpretation
- **Anomalies**: flag numeric outliers by z-score
- Reads from a file or stdin, handles ragged rows and UTF-8 BOMs, ships as a single static binary

## Install

**Prebuilt binaries** for Linux, macOS and Windows (amd64/arm64) are on the [releases page](https://github.com/tmickleydoyle/shallow-explore/releases).

**With Go** (1.22+):

```bash
go install github.com/tmickleydoyle/shallow-explore@latest
```

**From source:**

```bash
git clone https://github.com/tmickleydoyle/shallow-explore
cd shallow-explore
make build   # produces ./shallow-explore
```

## Usage

```bash
shallow-explore data.csv                 # explore every column
shallow-explore -style dark data.csv     # dark theme
cat data.csv | shallow-explore -         # read from stdin
```

A sample file lives in [`testdata/sample.csv`](testdata/sample.csv).

### Explore

Numeric columns get a trend plot with summary statistics; text columns get a histogram of their ten most common values. Empty cells appear as `(empty)`. In the terminal each column is drawn in a bordered, colored panel (`-style light` or `dark`); the examples here leave the panel out.

```text
Column: age

 49.40 ┤                      ╭─╮
 48.17 ┤                      │ │                                                          ╭─╮
 46.93 ┤                      │ │                                                          │ │
 45.69 ┤                      │ │                          ╭╮                              │ │
 44.45 ┤         ╭╮           │ ╰╮                        ╭╯│                              │ ╰╮
 43.21 ┤        ╭╯╰╮         ╭╯  │                        │ │                     ╭╮      ╭╯  │
 41.97 ┤        │  ╰╮        │   │                        │ ╰╮                    ││      │   │
 40.73 ┤        │   ╰╮       │   ╰╮              ╭╮      ╭╯  │                   ╭╯│      │   ╰╮
 39.49 ┤       ╭╯    ╰╮      │    │             ╭╯│      │   ╰╮                  │ ╰╮     │    │
 38.26 ┤       │      │      │    │            ╭╯ ╰╮     │    │                 ╭╯  │    ╭╯    ╰╮
 37.02 ┤       │      │     ╭╯    │          ╭─╯   │    ╭╯    ╰╮         ╭╮     │   │    │      │
 35.78 ┤      ╭╯      ╰╮    │     ╰╮         │     ╰╮   │      │        ╭╯╰╮    │   ╰╮   │      │
 34.54 ┤      │        │    │      │        ╭╯      │   │      │        │  │   ╭╯    │   │      ╰
 33.30 ┼╮     │        │    │      │       ╭╯       ╰╮ ╭╯      ╰╮      ╭╯  ╰╮  │     │  ╭╯
 32.06 ┤╰╮   ╭╯        ╰╮   │      │       │         │ │        ╰╮     │    ╰╮╭╯     ╰╮ │
 30.82 ┤ ╰╮  │          │  ╭╯      ╰╮     ╭╯         ╰╮│         │    ╭╯     ╰╯       │ │
 29.58 ┤  ╰╮╭╯          │  │        ╰─╮  ╭╯           ╰╯         ╰╮   │               │ │
 28.35 ┤   ╰╯           ╰╮ │          ╰╮ │                        ╰╮ ╭╯               ╰─╯
 27.11 ┤                 │ │           ╰─╯                         │ │
 25.87 ┤                 ╰╮│                                       ╰╮│
 24.63 ┤                  ╰╯                                        ╰╯
        (The plot is a general trend of all points)

 Count: 20
   Min: 23
   Max: 52
  Mean: 35.65
Median: 34.5
StdDev: 8.404
```

```text
Column: city

Horizontal Histogram

              Austin: ☐☐☐☐☐☐☐ (7)
              Boston: ☐☐☐☐☐ (5)
              Denver: ☐☐☐☐ (4)
              Zürich: ☐☐☐ (3)
             (empty): ☐ (1)
       Unique Values: 5
```

A column counts as numeric when every non-empty cell is a finite number, so a stray word keeps a column on the histogram view.

### Summary

```bash
shallow-explore -summary data.csv
```

```text
CSV Summary for: testdata/sample.csv

Total Rows: 20
Total Columns: 6

Columns:
  name (Type: string, Completeness: 100.0%)
  age (Type: integer, Completeness: 100.0%)
  height_cm (Type: float, Completeness: 100.0%)
  weight_kg (Type: float, Completeness: 100.0%)
  city (Type: string, Completeness: 95.0%)
  plan (Type: string, Completeness: 100.0%)
```

### Filter

Filtering runs before any other mode, so it combines with summary, export, correlation, anomalies and the default view.

```bash
shallow-explore -column city -value Boston data.csv
shallow-explore -column age -condition greater_than -value 40 -summary data.csv
```

### Export to JSON

```bash
shallow-explore -export-json -export-path out.json data.csv
shallow-explore -export-json data.csv    # writes data_<timestamp>.json
```

### Correlate

```bash
shallow-explore -correlate -col1 height_cm -col2 weight_kg data.csv
```

```text
Correlation between "height_cm" and "weight_kg": 0.3449 (n=20)
Interpretation: Weak relationship (positive/direct)
```

Only rows where both cells are numeric are used; `n` in the output is how many rows that was.

### Anomalies

```bash
shallow-explore -anomalies data.csv                  # |z| > 3
shallow-explore -anomalies -threshold 2.5 data.csv
```

```text
Column "weight_kg": 1 anomaly (|z| > 3, mean 88.535, std dev 74.6504)
  Row 13: 410.0 (z=4.31)
```

Columns with fewer than five numeric values, or with no variation, are skipped. Row numbers count data rows, starting at 1 for the first row after the header. With the population standard deviation, the largest possible |z| in *n* values is (n−1)/√n, so a threshold of 3 needs at least 11 values to flag anything.

## Flags

| Flag | Default | Description |
| --- | --- | --- |
| `-csv` | | CSV path, or `-` for stdin. May also be the first argument. |
| `-style` | `light` | `light` or `dark` |
| `-summary` | | Show row count, column types and completeness |
| `-column`, `-value` | | Filter on a column (both are required) |
| `-condition` | `equals` | `equals`, `contains`, `greater_than`, `less_than`, `starts_with`, `ends_with` |
| `-export-json` | | Export rows to JSON |
| `-export-path` | `<name>_<timestamp>.json` | JSON output path |
| `-correlate`, `-col1`, `-col2` | | Pearson correlation between two columns |
| `-anomalies` | | Flag z-score outliers |
| `-threshold` | `3` | Absolute z-score cutoff for `-anomalies` |
| `-version` | | Print the version |

`-summary`, `-export-json`, `-correlate` and `-anomalies` can't be combined. Exit codes: `0` success, `1` runtime error (unreadable file, unknown column, and so on), `2` invalid usage.

## Limitations

`shallow-explore` loads the whole file into memory. That's fine for files up to a few hundred MB, but it isn't built for streaming very large datasets.

## Contributing

Contributions are welcome. See [CONTRIBUTING.md](CONTRIBUTING.md), and please follow the [Code of Conduct](CODE_OF_CONDUCT.md). To report a security issue, see [SECURITY.md](SECURITY.md).

## Why I built this

I kept running the same basic statistics on new data to understand how it was trending, so I made it a one-liner and shared it. I hope it speeds up your decision making :heart:

## License

[MIT](LICENSE) © Thomas Mickley-Doyle
