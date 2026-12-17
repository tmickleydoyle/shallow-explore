# Contributing to shallow-explore

Thanks for helping out! Bug reports, feature ideas, docs fixes and code are all welcome.

## Ground rules

- Be kind. This project follows the [Code of Conduct](CODE_OF_CONDUCT.md).
- For anything bigger than a small fix, open an issue first so we can agree on the approach.
- Keep the tool *shallow*: fast, dependency-light, zero configuration.

## Development

You need Go 1.22 or newer. [golangci-lint](https://golangci-lint.run/) v2 and [GoReleaser](https://goreleaser.com/) are optional.

```bash
git clone https://github.com/tmickleydoyle/shallow-explore
cd shallow-explore
make test       # go test -race ./...
make lint       # golangci-lint run
make build      # ./shallow-explore
./shallow-explore testdata/sample.csv
```

Layout:

| Path | Purpose |
| --- | --- |
| `main.go` | Flag parsing, validation and rendering |
| `internal/explore` | Pure analysis functions (no I/O to the terminal) |
| `testdata/` | Sample CSVs used by tests and docs |

## Pull requests

1. Fork the repo and branch from `main`.
2. Add or update tests. Analysis logic belongs in `internal/explore`, with table-driven tests.
3. Run `make test lint` and make sure both pass.
4. Add an entry under **Unreleased** in [CHANGELOG.md](CHANGELOG.md) for any user-visible change.
5. Open the PR and describe the *why*.

## Releasing (maintainers)

1. Move the **Unreleased** changelog entries under a new version heading and update the compare links.
2. Tag and push: `git tag -a vX.Y.Z -m "vX.Y.Z" && git push origin vX.Y.Z`.
3. The [Release workflow](.github/workflows/release.yml) builds the binaries and publishes the GitHub release with GoReleaser.
