# Examples

- `shop/`: a made-up order service (module `example.com/shop`, `go 1.22`, standard library only). `internal/applog` wraps `slog.Logger`; `internal/orders` logs `user`, `took` and `order` with two types each and writes a `msg` key by hand. `main.go` runs every log call once with `slog.NewJSONHandler`.
- `clean/`: a made-up worker whose keys keep one type each. It must stay quiet.
- `real-projects/`: output of `../scripts/check-real-projects.sh` on 2026-12-18, run with Go 1.27.4 on linux/arm64, on public projects at the commits listed in the script. All are Apache-2.0 licensed; the files quote short expressions from their source. `alertmanager.txt` is the refused full run, `alertmanager-core.txt` the run on the packages that build.

Test modules in `../tests/testdata/`:

- `zapsvc/`: a made-up worker using zap v1.28.0 (vendored, MIT licensed) with its production JSON encoder, with five findings.
- `broken/`: a module that doesn't compile, which must be refused.

`../plugin/scripts/testdata/slogkinds` and `zapkinds` log one key per kind of Go value; the unit tests run them and compare the JSON types with logclash's predictions.
