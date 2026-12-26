# AGENTS.md

This repository is public (`dhnt/optional`). Never commit machine names, OS
logins, IP addresses, local paths, or credentials.

## Contents

- 98 optional tool wrapper directories (`<tool>/main.go`, `<tool>/<tool>.bsh`)
- `internal/toolrun/` — shared helper used by in-process utility wrappers
- `light_deps_test.go` — dependency guard for lightweight tools

## Verification

Always run with `GOWORK=off`:

```sh
GOWORK=off go build ./...
GOWORK=off go test .
```

The stock `bashy` binary links and runs these tools directly; there is no
submodule pin to bump in `bashy`.
