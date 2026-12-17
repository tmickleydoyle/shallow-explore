# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.1.0] - 2026-12-17

First tagged release.

### Added
- Modes: `-summary`, filtering (`-column`/`-condition`/`-value`), `-export-json`, `-correlate` and `-anomalies`.
- Read from stdin with `-`. The CSV path may be given as a positional argument.
- `-version` flag.
- Standard deviation and count in numeric column stats.
- Filtering composes with every mode.
- Clear usage errors with exit code 2; runtime errors exit with 1.
- Prebuilt binaries for Linux, macOS and Windows (amd64/arm64) via GoReleaser.
- CI on Linux, macOS and Windows; golangci-lint; Dependabot.
- Test suite with over 95% coverage, plus benchmarks.
- Project logo.

### Changed
- Analysis code moved from `utils/` to `internal/explore` and now returns errors instead of exiting the process.
- JSON export keeps column order and no longer escapes `<`, `>` and `&`.
- Histogram ties and anomaly output have a deterministic order.
- A column is numeric only when every non-empty cell is a finite number.
- Bumped Go to 1.22, lipgloss to v1.1.1 and asciigraph to v0.10.0.

### Fixed
- The project did not compile (missing `math` import, unused imports).
- The mean was rounded to an integer.
- Computing the median sorted the caller's data in place.
- `"NaN"`, `"inf"` and `"Infinity"` were treated as numbers.
- Panics on empty files and header-only files.
- Rows with a different number of fields than the header were rejected.
- Summary completeness showed `NaN%` when there were no data rows; empty columns were typed `integer`.
- Long multi-byte labels were truncated mid-character.
- `-correlate` without `-col1`/`-col2` silently fell back to the default view.
- `-filter` required a dummy `true` value. The flag is removed; `-column` with `-value` is enough.

### Removed
- Non-functional `CallChatGPTAPI` helper.
- Committed build binary.

[Unreleased]: https://github.com/tmickleydoyle/shallow-explore/compare/v0.1.0...HEAD
[0.1.0]: https://github.com/tmickleydoyle/shallow-explore/releases/tag/v0.1.0
