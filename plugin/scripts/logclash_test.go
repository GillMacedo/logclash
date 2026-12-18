package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"testing"
)

func goBin() string {
	name := "go"
	if runtime.GOOS == "windows" {
		name = "go.exe"
	}
	p := filepath.Join(runtime.GOROOT(), "bin", name)
	if _, err := os.Stat(p); err == nil {
		return p
	}
	return "go"
}

// jsonKindOf returns the kind of a decoded JSON value the way a log store
// that flattens arrays sees it, and false for null and empty arrays.
func jsonKindOf(v any) (Kind, bool) {
	switch x := v.(type) {
	case string:
		return kString, true
	case float64, json.Number:
		return kNumber, true
	case bool:
		return kBool, true
	case map[string]any:
		return kObject, true
	case []any:
		if len(x) == 0 {
			return kUnknown, false
		}
		return jsonKindOf(x[0])
	}
	return kUnknown, false
}

// realKinds runs the program in dir and returns the kind of every top-level
// key it logged, leaving out the keys the logger writes itself.
func realKinds(t *testing.T, dir string, skip ...string) (kinds map[string]Kind, nulls map[string]bool) {
	t.Helper()
	cmd := exec.Command(goBin(), "run", ".")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOFLAGS=-mod=vendor", "GOTOOLCHAIN=local")
	if _, err := os.Stat(filepath.Join(dir, "vendor")); err != nil {
		cmd.Env = append(os.Environ(), "GOTOOLCHAIN=local")
	}
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("running %s: %v", dir, err)
	}
	kinds, nulls = map[string]Kind{}, map[string]bool{}
	sc := bufio.NewScanner(bytes.NewReader(out))
	for sc.Scan() {
		var m map[string]any
		if err := json.Unmarshal(sc.Bytes(), &m); err != nil {
			t.Fatalf("bad JSON line %q: %v", sc.Text(), err)
		}
	keys:
		for k, v := range m {
			for _, s := range skip {
				if k == s {
					continue keys
				}
			}
			if kind, ok := jsonKindOf(v); ok {
				kinds[k] = kind
			} else {
				nulls[k] = true
			}
		}
	}
	return kinds, nulls
}

func analyzeKinds(t *testing.T, dir string) (map[string]Kind, *result) {
	t.Helper()
	t.Setenv("GOFLAGS", "")
	if _, err := os.Stat(filepath.Join(dir, "vendor")); err == nil {
		t.Setenv("GOFLAGS", "-mod=vendor")
	}
	res, err := analyze(dir, "", []string{"./..."})
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]Kind{}
	for _, o := range res.occs {
		if o.note == "builtin" || o.parent != "" || strings.Contains(o.path, ".") {
			continue
		}
		if prev, ok := got[o.path]; ok && prev != o.kind {
			t.Errorf("%s: predicted both %v and %v", o.path, prev, o.kind)
		}
		got[o.path] = o.kind
	}
	return got, res
}

// compareKinds checks every predicted kind against the real output, and
// that exactly the keys in unknown were left unchecked.
func compareKinds(t *testing.T, dir string, unknown []string, skip ...string) {
	real, nulls := realKinds(t, dir, skip...)
	got, res := analyzeKinds(t, dir)
	for key, want := range real {
		isUnknown := false
		for _, u := range unknown {
			if u == key {
				isUnknown = true
			}
		}
		k, ok := got[key]
		switch {
		case isUnknown && ok:
			t.Errorf("%s: predicted %v, want it left unchecked", key, k)
		case isUnknown:
		case !ok:
			t.Errorf("%s: not predicted, real output has %v", key, want)
		case k != want:
			t.Errorf("%s: predicted %v, real output has %v", key, k, want)
		}
	}
	for key := range got {
		if _, ok := real[key]; !ok && !nulls[key] {
			t.Errorf("%s: predicted but not in the real output", key)
		}
	}
	if len(res.unchecked) != len(unknown) {
		var u []string
		for _, x := range res.unchecked {
			u = append(u, x.reason)
		}
		t.Errorf("%d unchecked, want %d: %v", len(res.unchecked), len(unknown), u)
	}
}

func TestSlogKindsMatchRealOutput(t *testing.T) {
	compareKinds(t, "testdata/slogkinds", []string{"raw", "secret", "anyiface"}, "time", "level", "msg")
}

func TestZapKindsMatchRealOutput(t *testing.T) {
	compareKinds(t, "testdata/zapkinds", []string{"any_iface"}, "level", "msg")
}

func TestZerologKindsMatchRealOutput(t *testing.T) {
	compareKinds(t, "testdata/zerologkinds", []string{"if_iface", "any_err_iface"}, "level", "message")
}

func TestZerologClashesAndDict(t *testing.T) {
	// Copy the vendored zerolog test module into a temp dir with a custom main.go
	// that exercises type clashes, nested Dict paths, builtin key collisions, and
	// a Dict built in a separate variable.
	tmp := t.TempDir()
	srcDir := filepath.Join("testdata", "zerologkinds")
	for _, name := range []string{"go.mod", "go.sum"} {
		data, err := os.ReadFile(filepath.Join(srcDir, name))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(tmp, name), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	absVendor, err := filepath.Abs(filepath.Join(srcDir, "vendor"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(absVendor, filepath.Join(tmp, "vendor")); err != nil {
		t.Fatal(err)
	}
	mainSrc := `package main

import (
	"os"
	"time"

	"github.com/rs/zerolog"
)

func main() {
	log := zerolog.New(os.Stdout)
	log.Info().Str("status", "ok").Dur("took", time.Second).Msg("one")
	log.Info().Int("status", 200).Str("took", "1s").Msg("two")
	log.Info().Dict("req", zerolog.Dict().Int("code", 200).Str("method", "GET")).Msg("three")
	log.Info().Str("req.code", "200").Str("method", "POST").Msg("four")
	log.Info().Str("message", "dup").Msg("five")
	d := zerolog.Dict().Int("status", 500)
	log.Info().Dict("extra", d).Msg("six")
}
`
	if err := os.WriteFile(filepath.Join(tmp, "main.go"), []byte(mainSrc), 0o644); err != nil {
		t.Fatal(err)
	}

	t.Setenv("GOFLAGS", "-mod=vendor")
	res, err := analyze(tmp, "", []string{"./..."})
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, f := range findClashes(res.occs) {
		p := f.path
		if f.builtin {
			p += " (builtin)"
		}
		got = append(got, p)
	}
	sort.Strings(got)
	want := []string{"message (builtin)", "req.code", "status", "took"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("findings = %v, want %v", got, want)
	}
	// The standalone d := zerolog.Dict().Int("status", 500) passed to Dict("extra", d)
	// must be reported as unchecked and must not leak "status" at the top level.
	if len(res.unchecked) != 1 || !strings.Contains(res.unchecked[0].reason, "zerolog.Dict built elsewhere") {
		t.Fatalf("unchecked = %+v, want 1 zerolog.Dict built elsewhere", res.unchecked)
	}
}

func TestFindClashesDottedAndGroups(t *testing.T) {
	occs := []occurrence{
		{path: "http.status", kind: kNumber},
		{path: "http", kind: kString},
		{path: "order.id", kind: kString},
		{path: "order.id", kind: kString},
		{path: "a.b.c", kind: kBool},
		{path: "a.b", kind: kBool},
		{path: "msg", kind: kUnknown, note: "builtin", lib: "slog"},
		{path: "msg", kind: kString, lib: "slog"},
	}
	var got []string
	for _, f := range findClashes(occs) {
		p := f.path
		if f.builtin {
			p += " (builtin)"
		}
		got = append(got, p)
	}
	sort.Strings(got)
	want := []string{"a.b", "http", "msg (builtin)"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestRunFlags(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := run([]string{"-version"}, &out, &errOut); code != 0 || !strings.Contains(out.String(), version) {
		t.Fatalf("-version: code %d, %q", code, out.String())
	}
	out.Reset()
	if code := run([]string{"-nosuchflag"}, &out, &errOut); code != 2 {
		t.Fatalf("bad flag: code %d", code)
	}
	if out.Len() != 0 {
		t.Fatalf("bad flag printed to stdout: %q", out.String())
	}
}
