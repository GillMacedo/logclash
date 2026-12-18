---
name: checking-go-log-key-types
description: Finds structured log keys that a Go program logs with different JSON types (a string in one place and a number or object in another, or a key used both as a value and as the parent of a dotted or grouped key), and keys that collide with the logger's own time, level and msg keys. Reads Go source with go/types and supports log/slog and go.uber.org/zap, including SugaredLogger and wrapper functions. Use when the user's Go service ships JSON logs to Elasticsearch, OpenSearch, Logz.io or another store that types fields from the first value, when they see mapper_parsing_exception, "failed to parse field", "can't merge a non object mapping", a mapping conflict or missing log lines, or when they ask whether their slog or zap keys are consistent.
---

# Checking Go log keys for type clashes

Stores that set a field's type from the first value they see reject or drop later lines that disagree. In Go this happens when the same key is logged as `int` here and `string` there, when a struct is logged under a key that elsewhere holds a string, or when `"http"` is a value in one line and the parent of `"http.status"` in another. The bundled tool finds these from source before they reach production.

It runs `go list -export` on the user's module, which compiles the packages (as `go build` would) but doesn't run them. It reads nothing outside the module and its dependencies and has no network code of its own; `go list` may download modules if they aren't in the module cache.

## Run

From the root of the module to check (the directory with `go.mod`):

    go run "${CLAUDE_PLUGIN_ROOT}/scripts/logclash.go" ./...

- `-C DIR` checks the module in DIR instead of the current directory.
- Pass package patterns to narrow it (`./cmd/... ./internal/...`). Narrow it when one package doesn't build and the user wants the rest checked.
- `-tags TAGS` for build tags the service is built with.
- `-v` lists every value or call that could not be checked, with the reason.
- `-json` for machine-readable output; `-fail` exits 1 on findings, for CI.

Exit code 2 means nothing was checked: a package doesn't build, the patterns match nothing, or there are no slog or zap calls it understands. Say why from the message. Never call that a clean result. If the go command is newer or older than the Go that runs the tool, run it with the same Go.

## Read the result

1. **"KEY is logged as a string and a number"** (or bool): each place is listed with its file, line and Go type. Lines with the type the store didn't pick first are rejected or lose the field.
2. **"... as a string and an object"**: an object comes from a struct, map, `slog.Group`, `zap.Object`, `zap.Dict`, or from being the parent of a dotted or grouped key (`as the parent of "order.id"`). Stores can't hold both.
3. **"KEY is written by log/slog's handlers (or zap's JSON encoder) and also logged by hand"**: the line ends up with two `msg`, `level`, `time` or `ts` keys.
4. Notes on a place explain non-obvious types: `zap.Any` uses a `String` method (a named `uint32` with `String()` becomes a string), slog's JSON handler ignores `String` methods but uses `MarshalText`, durations are numbers in slog's JSON handler (nanoseconds) and with zap's production encoder (seconds).

## Fix

Suggest one of these for each finding, and ask before editing code:

- Keep one type per key: log `resp.StatusCode` and `"ok"` under different keys (`status_code`, `status`).
- Log a struct under its own key, or log one field of it under a more specific key (`user_id`).
- For durations, pick one form across the code base: a number with a unit in the key (`took_ms`) or `d.String()` under another key.
- Rename keys that collide with `msg`, `level` or `time`, or nest them in a group.

Changing a key's type in a store that already has data may need a new index or a reindex; say so.

## Limits to mention

- It assumes JSON output with the default key names. If the service uses `slog.TextHandler`, logfmt or a `ReplaceAttr` that renames keys, say that the result may not apply.
- Values of interface type (`any`, `fmt.Stringer`), `slog.LogValuer` and `json.Marshaler` types are only known at run time and are listed as not checked.
- Loggers kept in struct fields are assumed to have no group prefix. `WithGroup` and `zap.Namespace` are followed through local and package variables only.
- Struct contents aren't compared field by field, test files aren't read, and each run covers one module. Services that share an index need a run each.
- Clashes found here are from code paths that exist, not ones that ran. A clash between a debug line and an info line only matters if both reach the store.
