package predict_test

import (
	"maps"
	"regexp"
	"runtime"
	"testing"
	"testing/fstest"

	"echo_image/pkg/predict"
)

// The version changes with the code, content and modules a sim is built from and its build tags, and
// with nothing else.
func TestVersionIsTheSourceWithoutTests(t *testing.T) {
	src := fstest.MapFS{
		"go.mod":                 {Data: []byte("module x\n")},
		"main.go":                {Data: []byte("package main\n")},
		"content/a/b.json":       {Data: []byte("{}")},
		"main_test.go":           {Data: []byte("package main\n")},
		"test/testdata/run.json": {Data: []byte("[]")},
		"internal/x/x.go":        {Data: []byte("package x\n")},
		"internal/x/x_test.go":   {Data: []byte("package x\n")},
	}
	with := func(path, data string) fstest.MapFS {
		c := maps.Clone(src)
		c[path] = &fstest.MapFile{Data: []byte(data)}

		return c
	}
	moved := maps.Clone(src)
	moved["internal/y/x.go"] = moved["internal/x/x.go"]
	delete(moved, "internal/x/x.go")

	base := predict.Version(src, "")
	if !regexp.MustCompile(`^` + regexp.QuoteMeta(runtime.Version()) + `\+[0-9a-f]{16}$`).MatchString(base) {
		t.Fatalf("version %q, want the Go release, +, and 16 hex digits", base)
	}

	for name, fsys := range map[string]fstest.MapFS{
		"the same files":   maps.Clone(src),
		"a test changed":   with("internal/x/x_test.go", "package x // more\n"),
		"testdata changed": with("test/testdata/run.json", "[1]"),
	} {
		if got := predict.Version(fsys, ""); got != base {
			t.Errorf("%s: version %s, want %s", name, got, base)
		}
	}

	for name, fsys := range map[string]fstest.MapFS{
		"code changed":     with("internal/x/x.go", "package x // more\n"),
		"content changed":  with("content/a/b.json", `{"speed": 2}`),
		"a module changed": with("go.mod", "module x\n\nrequire y v1.0.1\n"),
		"a file added":     with("internal/x/y.go", "package x\n"),
		"a file moved":     moved,
	} {
		if got := predict.Version(fsys, ""); got == base {
			t.Errorf("%s: version unchanged", name)
		}
	}

	want := runtime.Version() + "+rate60+" + base[len(runtime.Version())+1:]
	if got := predict.Version(src, "rate60"); got != want {
		t.Errorf("built with rate60: version %s, want %s", got, want)
	}
}
