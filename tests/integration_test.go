// Package tests runs logclash end to end. It builds the tool, runs it on the
// example programs, runs the programs themselves and checks that the keys
// logclash reports are exactly the keys whose JSON type really clashes in
// their output. It also checks exit codes, input it must refuse, and every
// "$ " line in the README.
package tests

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"testing"
)

var (
	tool    string
	goBin   string
	baseEnv []string
	tmpDir  string
)

func exe(name string) string {
	if runtime.GOOS == "windows" {
		return name + ".exe"
	}
	return name
}

func TestMain(m *testing.M) {
	code := func() int {
		var err error
		tmpDir, err = os.MkdirTemp("", "logclash-tests-")
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		defer os.RemoveAll(tmpDir)
		goBin = filepath.Join(runtime.GOROOT(), "bin", exe("go"))
		if _, err := os.Stat(goBin); err != nil {
			goBin = "go"
		}
		for _, kv := range os.Environ() {
			k, _, _ := strings.Cut(kv, "=")
			switch k {
			case "GOFLAGS", "GOTOOLCHAIN", "GOWORK", "PATH":
				continue
			}
			baseEnv = append(baseEnv, kv)
		}
		path := filepath.Dir(goBin) + string(os.PathListSeparator) + os.Getenv("PATH")
		baseEnv = append(baseEnv, "PATH="+path, "GOTOOLCHAIN=local", "GOWORK=off", "GOFLAGS=")
		tool = filepath.Join(tmpDir, exe("logclash"))
		cmd := exec.Command(goBin, "build", "-o", tool, "../plugin/scripts")
		cmd.Env = baseEnv
		if out, err := cmd.CombinedOutput(); err != nil {
			fmt.Fprintf(os.Stderr, "building logclash: %v\n%s", err, out)
			return 1
		}
		return m.Run()
	}()
	os.Exit(code)
}

type runResult struct {
	stdout, stderr string
	code           int
}

func runTool(t *testing.T, args ...string) runResult {
	t.Helper()
	cmd := exec.Command(tool, args...)
	cmd.Env = baseEnv
	var out, errOut bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errOut
	err := cmd.Run()
	code := 0
	if ee, ok := err.(*exec.ExitError); ok {
		code = ee.ExitCode()
	} else if err != nil {
		t.Fatal(err)
	}
	return runResult{out.String(), errOut.String(), code}
}

type jsonOut struct {
	Findings []struct {
		Key     string `json:"key"`
		Problem string `json:"problem"`
	} `json:"findings"`
	Typed int `json:"typed_values"`
}

func reportedKeys(t *testing.T, dir string) []string {
	t.Helper()
	r := runTool(t, "-json", "-C", dir)
	if r.code != 0 {
		t.Fatalf("logclash -json -C %s: exit %d: %s", dir, r.code, r.stderr)
	}
	var j jsonOut
	if err := json.Unmarshal([]byte(r.stdout), &j); err != nil {
		t.Fatalf("bad JSON: %v\n%s", err, r.stdout)
	}
	var keys []string
	for _, f := range j.Findings {
		if f.Problem == "builtin-key" {
			keys = append(keys, f.Key+" (builtin)")
		} else {
			keys = append(keys, f.Key)
		}
	}
	sort.Strings(keys)
	return keys
}

// realClashes runs the program in dir and finds the clashes in its real JSON
// lines the way a log store that maps fields by type sees them: dots in keys
// and nested objects both make objects, arrays count as their elements, and
// a key the logger writes itself that appears twice at the top is a
// duplicate.
func realClashes(t *testing.T, dir string, builtins []string) []string {
	t.Helper()
	cmd := exec.Command(goBin, "run", ".")
	cmd.Dir = dir
	cmd.Env = baseEnv
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("running %s: %v", dir, err)
	}
	kinds := map[string]map[string]bool{}
	mark := func(path, kind string) {
		parts := strings.Split(path, ".")
		for i := 1; i < len(parts); i++ {
			p := strings.Join(parts[:i], ".")
			if kinds[p] == nil {
				kinds[p] = map[string]bool{}
			}
			kinds[p]["object"] = true
		}
		if kinds[path] == nil {
			kinds[path] = map[string]bool{}
		}
		kinds[path][kind] = true
	}
	var walk func(path string, v any)
	walk = func(path string, v any) {
		switch x := v.(type) {
		case string:
			mark(path, "string")
		case json.Number:
			mark(path, "number")
		case bool:
			mark(path, "bool")
		case map[string]any:
			mark(path, "object")
			for k, e := range x {
				walk(path+"."+k, e)
			}
		case []any:
			for _, e := range x {
				walk(path, e)
			}
		}
	}
	dups := map[string]bool{}
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		dec := json.NewDecoder(strings.NewReader(line))
		dec.UseNumber()
		if tok, err := dec.Token(); err != nil || tok != json.Delim('{') {
			t.Fatalf("bad line %q", line)
		}
		seen := map[string]bool{}
		for dec.More() {
			tok, err := dec.Token()
			if err != nil {
				t.Fatal(err)
			}
			key := tok.(string)
			var v any
			if err := dec.Decode(&v); err != nil {
				t.Fatal(err)
			}
			isBuiltin := false
			for _, b := range builtins {
				if b == key {
					isBuiltin = true
				}
			}
			if isBuiltin {
				if seen[key] {
					dups[key] = true
				}
				seen[key] = true
				continue
			}
			walk(key, v)
		}
	}
	var clashes []string
	for p, ks := range kinds {
		if len(ks) > 1 {
			clashes = append(clashes, p)
		}
	}
	for k := range dups {
		clashes = append(clashes, k+" (builtin)")
	}
	sort.Strings(clashes)
	return clashes
}

func TestFindingsMatchRealOutput(t *testing.T) {
	slogKeys := []string{"time", "level", "msg", "source"}
	zapKeys := []string{"ts", "level", "msg", "caller", "stacktrace", "logger"}
	for _, c := range []struct {
		dir      string
		builtins []string
		want     []string
	}{
		{"../examples/shop", slogKeys, []string{"msg (builtin)", "order", "took", "user"}},
		{"../examples/clean", slogKeys, nil},
		{"testdata/zapsvc", zapKeys, []string{"code", "http.status", "job", "level (builtin)", "took"}},
	} {
		t.Run(filepath.Base(c.dir), func(t *testing.T) {
			got := reportedKeys(t, c.dir)
			real := realClashes(t, c.dir, c.builtins)
			if strings.Join(got, ",") != strings.Join(real, ",") {
				t.Errorf("logclash reports %v, the real output clashes on %v", got, real)
			}
			if strings.Join(got, ",") != strings.Join(c.want, ",") {
				t.Errorf("logclash reports %v, want %v", got, c.want)
			}
		})
	}
}

func TestExitCodes(t *testing.T) {
	for _, c := range []struct {
		args []string
		code int
	}{
		{[]string{"-C", "../examples/shop"}, 0},
		{[]string{"-fail", "-C", "../examples/shop"}, 1},
		{[]string{"-fail", "-C", "../examples/shop", "./internal/applog"}, 0},
		{[]string{"-C", "../examples/clean"}, 0},
		{[]string{"-fail", "-C", "../examples/clean"}, 0},
		{[]string{"-fail", "-C", "testdata/zapsvc"}, 1},
		{[]string{"-fail", "-json", "-C", "testdata/zapsvc"}, 1},
	} {
		r := runTool(t, c.args...)
		if r.code != c.code {
			t.Errorf("logclash %v: exit %d, want %d\n%s%s", c.args, r.code, c.code, r.stdout, r.stderr)
		}
	}
	r := runTool(t, "-fail", "-C", "../examples/clean")
	if !strings.Contains(r.stdout, "No clashes in the keys that were checked.") {
		t.Errorf("clean example: %s", r.stdout)
	}
}

func writeFiles(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for name, body := range files {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func copyDir(t *testing.T, src, dst string) {
	t.Helper()
	err := filepath.Walk(src, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		target := filepath.Join(dst, rel)
		if info.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		in, err := os.Open(p)
		if err != nil {
			return err
		}
		defer in.Close()
		out, err := os.Create(target)
		if err != nil {
			return err
		}
		defer out.Close()
		_, err = io.Copy(out, in)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

const goMod = "module example.com/bad\n\ngo 1.22\n"

func expectRefused(t *testing.T, args ...string) {
	t.Helper()
	for _, fail := range []bool{false, true} {
		a := args
		if fail {
			a = append([]string{"-fail"}, args...)
		}
		r := runTool(t, a...)
		if r.code != 2 {
			t.Errorf("logclash %v: exit %d, want 2\nstdout: %s\nstderr: %s", a, r.code, r.stdout, r.stderr)
		}
		if r.stdout != "" {
			t.Errorf("logclash %v printed a result for input it can't trust:\n%s", a, r.stdout)
		}
		if !strings.Contains(r.stderr, "nothing was checked") {
			t.Errorf("logclash %v: stderr doesn't say nothing was checked: %s", a, r.stderr)
		}
	}
}

func TestRefusesBadInput(t *testing.T) {
	failedBuild := "# example.com/bad\n./main.go:3:32: undefined: undefinedThing\n"
	cases := map[string]map[string]string{
		"empty dir":         {},
		"go.mod only":       {"go.mod": goMod},
		"bad go.mod":        {"go.mod": "this is not a go.mod\n", "main.go": "package main\nfunc main() {}\n"},
		"garbage go file":   {"go.mod": goMod, "main.go": "\x8f\x01\xff garbage \x00\x00 }{ ]["},
		"nul bytes":         {"go.mod": goMod, "main.go": strings.Repeat("\x00", 512)},
		"gzip as go file":   {"go.mod": goMod, "main.go": "\x1f\x8b\x08\x00\x00\x00\x00\x00\x00\x03"},
		"json as go file":   {"go.mod": goMod, "main.go": `{"level":"INFO","msg":"x","status":200}`},
		"type error":        {"go.mod": goMod, "main.go": "package main\nimport \"log/slog\"\nfunc main() { slog.Info(\"x\", \"a\", undefinedThing) }\n"},
		"dependency fails":  {"go.mod": goMod, "lib/lib.go": "package lib\nvar X int = \"s\"\n", "main.go": "package main\nimport (\"log/slog\"; \"example.com/bad/lib\")\nfunc main() { slog.Info(\"x\", \"a\", lib.X) }\n"},
		"missing import":    {"go.mod": goMod, "main.go": "package main\nimport (\"log/slog\"; \"example.com/notthere\")\nfunc main() { slog.Info(\"x\", \"a\", notthere.X) }\n"},
		"no log calls":      {"go.mod": goMod, "main.go": "package main\nfunc main() { println(1) }\n"},
		"only unknown":      {"go.mod": goMod, "main.go": "package main\nimport \"log/slog\"\nfunc main() { var v any = 1; k := \"a\"; slog.Info(\"x\", \"a\", v, k, 2) }\n"},
		"build tags":        {"go.mod": goMod, "main.go": "//go:build never\n\npackage main\nimport \"log/slog\"\nfunc main() { slog.Info(\"x\", \"a\", 1) }\n"},
		"failed build log":  {"go.mod": goMod, "main.go": failedBuild},
		"build log only":    {"build.log": failedBuild},
		"test files only":   {"go.mod": goMod, "x_test.go": "package x\nimport (\"log/slog\"; \"testing\")\nfunc TestX(t *testing.T) { slog.Info(\"x\", \"a\", 1) }\n"},
		"slog via comments": {"go.mod": goMod, "main.go": "package main\n// slog.Info(\"x\", \"a\", 1)\nfunc main() {}\n"},
	}
	for name, files := range cases {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			writeFiles(t, dir, files)
			expectRefused(t, "-C", dir)
			expectRefused(t, "-json", "-C", dir)
		})
	}
	t.Run("missing dir", func(t *testing.T) {
		expectRefused(t, "-C", filepath.Join(t.TempDir(), "nope"))
	})
	t.Run("file instead of dir", func(t *testing.T) {
		dir := t.TempDir()
		writeFiles(t, dir, map[string]string{"build.log": failedBuild})
		expectRefused(t, "-C", filepath.Join(dir, "build.log"))
	})
	t.Run("log file as pattern", func(t *testing.T) {
		dir := t.TempDir()
		writeFiles(t, dir, map[string]string{"go.mod": goMod, "build.log": failedBuild, "main.go": "package main\nimport \"log/slog\"\nfunc main() { slog.Info(\"x\", \"a\", 1) }\n"})
		expectRefused(t, "-C", dir, "build.log")
	})
	t.Run("pattern matches nothing", func(t *testing.T) {
		expectRefused(t, "-C", "../examples/clean", "./nothing/...")
	})
	t.Run("one package of several fails", func(t *testing.T) {
		dir := t.TempDir()
		copyDir(t, "../examples/shop", dir)
		writeFiles(t, dir, map[string]string{"internal/broken/broken.go": "package broken\nfunc f() { return 1 }\n"})
		expectRefused(t, "-C", dir)
	})
}

// TestRefusesCutFiles cuts a real source file at many points. Each cut must
// be refused, unless it happens to leave a complete, valid Go file, which is
// just a shorter program.
func TestRefusesCutFiles(t *testing.T) {
	src, err := os.ReadFile("../examples/shop/internal/orders/orders.go")
	if err != nil {
		t.Fatal(err)
	}
	cuts := 0
	for n := 1; n < len(src); n += len(src)/25 + 1 {
		dir := t.TempDir()
		copyDir(t, "../examples/shop", dir)
		p := filepath.Join(dir, "internal/orders/orders.go")
		if err := os.WriteFile(p, src[:n], 0o644); err != nil {
			t.Fatal(err)
		}
		vet := exec.Command(goBin, "vet", "./...")
		vet.Dir = dir
		vet.Env = baseEnv
		if vet.Run() == nil {
			continue // still a valid program
		}
		cuts++
		expectRefused(t, "-C", dir)
	}
	if cuts < 20 {
		t.Fatalf("only %d cuts made invalid files", cuts)
	}
}

type readmeExample struct {
	line int
	cmd  string
	want string
}

func readmeExamples(t *testing.T) []readmeExample {
	data, err := os.ReadFile("../README.md")
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(string(data), "\n")
	var examples []readmeExample
	for i := 0; i < len(lines); i++ {
		if !strings.HasPrefix(lines[i], "    $ ") {
			continue
		}
		ex := readmeExample{line: i + 1, cmd: strings.TrimPrefix(lines[i], "    $ ")}
		var out []string
		j := i + 1
		for ; j < len(lines); j++ {
			l := lines[j]
			if strings.HasPrefix(l, "    $ ") || (l != "" && !strings.HasPrefix(l, "    ")) {
				break
			}
			out = append(out, strings.TrimPrefix(l, "    "))
		}
		for len(out) > 0 && out[len(out)-1] == "" {
			out = out[:len(out)-1]
		}
		ex.want = strings.Join(out, "\n")
		examples = append(examples, ex)
		i = j - 1
	}
	return examples
}

func TestReadmeExamples(t *testing.T) {
	examples := readmeExamples(t)
	if len(examples) < 4 {
		t.Fatalf("only %d README examples found", len(examples))
	}
	for _, ex := range examples {
		t.Run(fmt.Sprintf("line%d", ex.line), func(t *testing.T) {
			cmd := exec.Command("sh", "-c", ex.cmd)
			cmd.Dir = ".."
			cmd.Env = baseEnv
			out, _ := cmd.CombinedOutput()
			got := strings.TrimRight(string(out), "\n")
			if got != ex.want {
				t.Errorf("README line %d: %s\n--- got ---\n%s\n--- want ---\n%s", ex.line, ex.cmd, got, ex.want)
			}
		})
	}
}

func TestGroupAndNamespaceOrigin(t *testing.T) {
	// 1. slog WithGroup in examples/shop shows WithGroup call position, while
	// dotted key "order.id" on line 67 does not.
	cmd := exec.Command(tool, "-C", "../examples/shop")
	cmd.Env = baseEnv
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("examples/shop failed: %v\n%s", err, out)
	}
	text := string(out)
	wantWithGroup := `(as the parent of "order.id", via WithGroup at internal/orders/orders.go:64)`
	if !strings.Contains(text, wantWithGroup) {
		t.Fatalf("missing WithGroup origin %q in output:\n%s", wantWithGroup, text)
	}
	wantDotted := `(*applog.Logger).Warn: "order.id", o.ID (string) (as the parent of "order.id")` + "\n"
	if !strings.Contains(text, wantDotted) {
		t.Fatalf("dotted key should not carry a WithGroup origin:\n%s", text)
	}

	// JSON output carries prefix_from for WithGroup and omits it for dotted keys.
	jcmd := exec.Command(tool, "-json", "-C", "../examples/shop")
	jcmd.Env = baseEnv
	jout, err := jcmd.CombinedOutput()
	if err != nil {
		t.Fatalf("examples/shop -json failed: %v\n%s", err, jout)
	}
	var parsed struct {
		Findings []struct {
			Key   string `json:"key"`
			Kinds map[string][]struct {
				Pos  string `json:"pos"`
				Of   string `json:"parent_of"`
				From string `json:"prefix_from"`
			} `json:"kinds"`
		} `json:"findings"`
	}
	if err := json.Unmarshal(jout, &parsed); err != nil {
		t.Fatalf("unmarshal json: %v\n%s", err, jout)
	}
	foundWithGroup, foundDotted := false, false
	for _, f := range parsed.Findings {
		if f.Key != "order" {
			continue
		}
		for _, p := range f.Kinds["object"] {
			if p.Pos == "internal/orders/orders.go:65" && p.From == "WithGroup at internal/orders/orders.go:64" {
				foundWithGroup = true
			}
			if p.Pos == "internal/orders/orders.go:67" && p.From == "" {
				foundDotted = true
			}
		}
	}
	if !foundWithGroup || !foundDotted {
		t.Fatalf("unexpected JSON prefix_from: foundWithGroup=%v foundDotted=%v\n%s", foundWithGroup, foundDotted, jout)
	}

	// 2. zap.Namespace (both With(zap.Namespace(...)) and inline zap.Namespace(...))
	// in a temp module using the vendored zap package.
	dir := t.TempDir()
	// Copy vendor and go.mod from tests/testdata/zapsvc so the temp module builds offline.
	modBytes, err := os.ReadFile("testdata/zapsvc/go.mod")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), modBytes, 0o644); err != nil {
		t.Fatal(err)
	}
	vendorAbs, err := filepath.Abs("testdata/zapsvc/vendor")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(vendorAbs, filepath.Join(dir, "vendor")); err != nil {
		t.Fatal(err)
	}
	mainGo := `package main

import "go.uber.org/zap"

func main() {
	l, _ := zap.NewProduction()
	l.Info("flat", zap.String("http", "ok"), zap.String("req", "ok"))
	withNS := l.With(zap.Namespace("http"))
	withNS.Info("grouped", zap.Int("status", 200))
	l.Info("inline", zap.Namespace("req"), zap.String("id", "abc"))
}
`
	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte(mainGo), 0o644); err != nil {
		t.Fatal(err)
	}
	zcmd := exec.Command(tool, "-C", dir)
	zcmd.Env = baseEnv
	zout, err := zcmd.CombinedOutput()
	if err != nil {
		t.Fatalf("zap namespace check failed: %v\n%s", err, zout)
	}
	ztext := string(zout)
	for _, want := range []string{
		`(as the parent of "http.status", via zap.Namespace at main.go:8)`,
		`(as the parent of "req.id", via zap.Namespace at main.go:10)`,
	} {
		if !strings.Contains(ztext, want) {
			t.Fatalf("missing %q in zap output:\n%s", want, ztext)
		}
	}
}
