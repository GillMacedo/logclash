Add or fix how logclash types this kind of value: $ARGUMENTS

1. Add a key with that value to `plugin/scripts/testdata/slogkinds/main.go` or `plugin/scripts/testdata/zapkinds/main.go`.
2. Run `go test ./plugin/...`. The test runs the program and compares the real JSON type with logclash's prediction. Fix `slogKind`, `jsonKind` or `zapAnyKind` until it passes.
3. Update the type table in the README.
