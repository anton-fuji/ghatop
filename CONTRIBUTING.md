# Contributing to ghatop

English and Japanese are welcome in issues and pull requests. 日本語での報告・提案も歓迎です。

Try the [offline demo](#run-locally) first. A short sequence such as `4 → Enter → gd → Esc`, together with the terminal size, is often enough to reproduce a UI bug. For a larger change, open an issue describing the workflow you want to improve.

Please read the [code of conduct](CODE_OF_CONDUCT.md). For sensitive reports, follow the [security policy](SECURITY.md).

## Run locally

Use macOS or Linux and the Go version in [go.mod](go.mod) or later. The offline demo needs no GitHub credentials. Only builds with `-tags demo` include it.

```sh
go run -tags demo ./cmd/ghatop demo --lang en
go run -tags demo ./cmd/ghatop demo --lang ja
```

- **UI** — Check a narrow terminal (32×12) and a wide one (120×28). Try both languages, keyboard navigation and returning with Esc. Preserve the terminal background by default.
- **GitHub and agents** — Use fake commands, sample data and temporary state directories in tests. Keep tokens, live sessions and private CI output out of fixtures.
- **Documentation** — Update [English](README.md) and [Japanese](README.ja.md) instructions when behavior changes.

## Before opening a pull request

Add a regression test for a fix. Run the following from the repository root. The first command should print nothing.

```sh
gofmt -l .
go vet ./...
go vet -tags demo ./...
go test -race ./...
go test -race -tags demo ./...
go build ./cmd/ghatop
```

For intentional dashboard changes, run `go test -tags demo ./reviewui -run '^TestDashboardGolden$' -update-golden` and review each changed snapshot. Include the terminal dimensions and a small, sanitized before/after example in the pull request.
