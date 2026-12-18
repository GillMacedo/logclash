# 0001: One standard-library Go file, run as a skill

**Decision:** all logic lives in `plugin/scripts/logclash.go`, with no dependencies, and Claude runs it with `go run` from a skill. It isn't an MCP server and doesn't use `golang.org/x/tools`.

**Why:** anyone checking Go code has Go. `go run` of one file needs no install step, and the same file works as a CLI in CI. `go list -export` plus `go/importer` gives full type information without `x/tools/go/packages`. An agent only needs to run one command and read text, which a skill covers.

**Cost:** the file is long, and the importer must match the go command, so the tool runs `go list` with the Go that built it.
