# Development

[日本語](development.ja.md) · [ghatop](../README.md)

[Contributing](../CONTRIBUTING.md) · [Changelog](../CHANGELOG.md) · [Security policy](../SECURITY.md) · [Release process](../RELEASING.md)

On pull requests and pushes to `main`, [CI](../.github/workflows/ci.yml) checks formatting, runs `go vet` and tests with the race detector, and builds the CLI on Linux and macOS.

The coverage badge shows the percentage of Go statements exercised by the Linux tests with `-tags demo`. It updates after both platforms pass on `main`.

Standard builds exclude the demo command and sample data. To run the UI offline, use the `demo` build tag from the repository root.

```sh
go run -tags demo ./cmd/ghatop demo --lang en
```

## Tests

```sh
go test -race ./...
go test -race -tags demo -coverprofile=coverage.out ./...
go tool cover -func=coverage.out
go vet ./...
go vet -tags demo ./...
```

Golden tests compare the Japanese and English dashboards with saved snapshots. After an intentional UI change, run `go test -tags demo ./reviewui -run '^TestDashboardGolden$' -update-golden` and inspect the diff.

Linux CI fuzzes text layout and terminal input for five seconds each. The job summary reports rendering time and memory allocations. Run `go test -tags demo ./reviewui ./internal/logview -run '^$' -bench . -benchmem` to measure locally.

## Project layout

| Path | Responsibility |
| --- | --- |
| [`cmd/ghatop`](../cmd/ghatop) | CLI entry point and configuration paths |
| [`review`](../review) | Review models, GitHub data, demo fixtures, and agent handoff |
| [`reviewui`](../reviewui) | TUI event loop, key bindings, and views |
| [`screen`](../screen) | Cell canvas, text measurement, and ANSI rendering |
| [`internal/actionsview`](../internal/actionsview) | Run and job selection, filtering, and refresh |
| [`internal/celltext`](../internal/celltext) | Shared display widths and wrapping for terminal text and logs |
| [`internal/citrends`](../internal/citrends) | Workflow history aggregation and Flaky Radar analysis |
| [`internal/logview`](../internal/logview) | Log wrapping, search, and diagnostic navigation |
| [`internal/notification`](../internal/notification) | CI notification queue, retries, and delivery history |
| [`internal/term`](../internal/term) | Terminal input, dimensions, and OS-specific settings |
| [`internal/workflowgraph`](../internal/workflowgraph) | Job placement and dependency line routing |
