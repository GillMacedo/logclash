# logclash plugin

This plugin adds the `checking-go-log-key-types` skill to Claude Code. When a Go service's JSON logs hit mapping conflicts in Elasticsearch or OpenSearch, or the user asks whether their log keys are consistent, Claude runs the bundled `scripts/logclash.go` with `go run` on the module. It reports keys logged with different JSON types, keys that are both a value and the parent of a dotted or grouped key, and keys that collide with the logger's own `msg`, `level` and `time` keys, with file and line for each place. It supports `log/slog` and `go.uber.org/zap` and refuses code that doesn't build.

Install it with `claude plugin marketplace add GillMacedo/logclash` and then `claude plugin install logclash@logclash-marketplace`.
