# Changelog

All notable changes are documented here, in [Keep a Changelog](https://keepachangelog.com/en/1.1.0/) format. This project uses [Semantic Versioning](https://semver.org/).

## [Unreleased]

## [0.1.0] - 2026-12-18
### Added
- Reads Go source through `go list -export` and `go/types` and finds `log/slog` and `go.uber.org/zap` calls, including `SugaredLogger` key-value calls, `With`, `WithGroup`, `slog.Group`, `zap.Namespace`, `zap.Dict` and wrapper functions that pass their variadic arguments on
- Reports keys logged with more than one JSON type, keys that are both a value and an object (including the parents of dotted keys), and keys that collide with the logger's own keys
- Refuses packages that don't build, patterns that match nothing, and code with no checkable log calls, with exit code 2
- `-fail`, `-v`, `-json`, `-C` and `-tags` flags
- Claude Code plugin with the `checking-go-log-key-types` skill
