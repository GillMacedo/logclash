# Architecture

`logclash` is one standard-library Go file, `plugin/scripts/logclash.go`, plus a skill that tells Claude when and how to run it.

## Flow

1. **Load.** `go list -e -export -deps -json` on the patterns, with `GOTOOLCHAIN=local` and the `go` binary from the Go that built the tool. Any package error, dependency error or incomplete package refuses the run. `-export` compiles every package, so a package that doesn't build is caught here.
2. **Type-check.** The target packages (not `DepOnly`) are parsed from their `CompiledGoFiles` and type-checked with `go/types`. Imports are read from the compiler's export data through `importer.ForCompiler(fset, "gc", lookup)`, so no dependency is type-checked from source. A type error here (for example export data from another Go version) refuses the run.
3. **Wrappers.** `findWrappers` looks for functions and methods whose last parameter is variadic and is passed with `...` to a supported call. Each one becomes a supported call with the same reading rule, keyed by `types.Func.FullName`, so calls from other packages match. It repeats until nothing new is found, so wrappers of wrappers count.
4. **Prefixes.** `collectVars` records the values assigned to logger variables. `prefixOf` follows `WithGroup`, `With`, `zap.Namespace` in `With`, `Sugar`, `Named` and variables. Struct fields and parameters have no known prefix and are treated as the root.
5. **Calls.** `walk` visits every call to a supported function. `slogKV` pairs keys and values the way `log/slog` does (a `string` is a key, an `Attr` stands alone), `slogAttr` reads `slog.String`, `slog.Group` and the other constructors, `zapFields` and `zapField` read zap's field constructors and `zap.Namespace`, and `sugarKV` reads `SugaredLogger` pairs through `zap.Any`. Each key with a constant name and a value of known kind becomes an occurrence; everything else is recorded as not checked.
6. **Kinds.** `slogKind` follows `slog.AnyValue` and the JSON handler: exact built-in types first, then `LogValue` (unknown), `MarshalJSON` (unknown), `Error` (string), then `jsonKind`, which follows `encoding/json` (`MarshalText` is a string, structs and maps are objects, `[]byte` is a base64 string, arrays count as their elements). `zapAnyKind` follows `zap.Any`'s type switch: exact built-in types, then `MarshalLogObject`, `Error`, `String`, then `encoding/json`.
7. **Clashes.** `findClashes` groups occurrences by dotted path. Every prefix of a path is also marked as an object. A path with more than one kind is a finding. Keys the handler writes itself are a separate finding.
8. **Report.** Text or JSON. If no occurrence has a known kind, the run is refused instead.

## Why the checks are strict

The tool exists to say that log keys are consistent, so a run that loaded or understood nothing must not come out as "No clashes". See `docs/decisions/0002-refuse-untrusted-input.md`.
