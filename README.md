# optional

You do not need this repository to use these tools: run `bashy NAME` directly
(see [bashy installation](https://github.com/qiangli/bashy#install)).

Standalone source wrappers for the 98 optional CLI tools and utilities used by
[bashy](https://github.com/qiangli/bashy).

Each tool directory holds a Bash# adapter script (`<name>.bsh`), a `main.go`
wrapper built against the shared `internal/toolrun` helper (or `custom/adapter`
for external CLIs), and tests. The stock `bashy` binary already links these
tools and runs them directly; this repository holds the standalone source
layout for offline bundles, source builds, and `bashy src fetch`.

## Layout

- `98` tool directories (`arch/`, `jq/`, `kubectl/`, `rg/`, …)
- `internal/toolrun/` — shared runner for in-process utility wrappers
- `go.mod` / `go.sum` — standalone Go module (`github.com/dhnt/optional`)
- `light_deps_test.go` — verifies light utility tools stay free of heavy dependencies

## Build one tool

```sh
GOWORK=off go build ./jq
```

Run tests for one tool or the dependency check:

```sh
GOWORK=off go test ./jq
GOWORK=off go test .
```

## Change a tool

1. Edit `<tool>/main.go` or `<tool>/<tool>.bsh` and update its tests.
2. Run `GOWORK=off go build ./<tool>` and `GOWORK=off go test ./<tool> .`.
3. Commit and push to `main`.

## License

See [LICENSE](LICENSE).
