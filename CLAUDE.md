# logclash

Claude Code skill and Go CLI that finds structured log keys a Go program logs with different JSON types (string, number, bool, object), keys that are both a value and the parent of a dotted or grouped key, and keys that collide with the logger's own keys. Supports `log/slog` and `go.uber.org/zap`.

## Architecture
`plugin/scripts/logclash.go` holds all the logic in one standard-library file, so `go run` needs no setup. `analyze` runs `go list -e -export -deps -json`, refuses any package error, type-checks the target packages from source with `go/types` and an importer over the export data, then `findWrappers` (functions that pass their variadic parameter to a supported call), `collectVars` (logger variables, for group prefixes) and `walk` (every supported call, read by `slogKV`, `slogAttr`, `zapFields`, `zapField` or `sugarKV`). `slogKind`, `jsonKind` and `zapAnyKind` decide a value's JSON kind from its static type. `findClashes` groups occurrences by key path, and `report` or `reportJSON` prints. `plugin/skills/checking-go-log-key-types/SKILL.md` tells Claude when to run it and how to read the result. See `docs/architecture.md`.

## Commands
- `make test`: gofmt, vet (including the example modules), unit tests, and integration tests in `tests/`, which build the tool, run it and the example programs, compare findings with the programs' real JSON output, check refusals, and run every `$ ` line in the README and compare its output
- `make lint`: plugin and marketplace validation
- `make demo`: run the examples
- `scripts/check-real-projects.sh`: run on public projects at fixed commits (needs network) and save the output in `examples/real-projects/`

## Conventions
- Standard library only. The tool runs `go list` and nothing else, and writes only to standard output and standard error.
- Anything that can't be trusted exits 2 with "nothing was checked" and prints nothing on standard output: build failures, load errors, no packages, no supported calls, no typed values. Never print "No clashes" or exit 0 for such input. Add every new kind of bad input to `TestRefusesBadInput`.
- A new type rule must be checked against real output: add a key to `plugin/scripts/testdata/slogkinds` or `zapkinds`, which the unit tests run.
- `tests/testdata/zapsvc` and `plugin/scripts/testdata/zapkinds` vendor zap v1.28.0 so tests run offline. Don't edit `vendor/` by hand; use `go mod vendor`.
- README examples are real output. If output changes, update the README, or `TestReadmeExamples` fails.
- Code must build and pass tests on Go 1.22. Tests must not assume the host's OS or architecture.

## Do and don't
- Do say what wasn't checked. "No clashes" covers only keys with a constant name and a value of known type.
- Don't claim a store rejected a line. Findings say the types differ in source; whether a store rejects them depends on its mapping.

## Definition of done
`make test` and `make lint` pass, and `ROADMAP.md`, the README and docs are updated when relevant.
