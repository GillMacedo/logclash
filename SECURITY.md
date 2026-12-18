# Security

Report vulnerabilities through [GitHub's private vulnerability reporting](https://github.com/GillMacedo/logclash/security/advisories/new), not in a public issue.

`logclash` runs `go list -export` on the module you point it at, which compiles the packages and may download modules, as `go build` would. It doesn't run your program, has no network code of its own, and writes nothing except the Go build cache that `go list` uses. Its report quotes short source expressions and file paths. A wrong finding is a normal bug. A case where the tool runs, reads or sends something you didn't ask for is a security issue, so report that privately.
