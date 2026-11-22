package echoimage

import (
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// SimVersion hashes every file the shard and the predictor are built from, and nothing builds from code
// outside them (a local replace). The shard doesn't embed its tests' data, and the predictor doesn't
// embed the source itself: players never download the server's code.
func TestSimVersionCoversWhatTheSimIsBuiltFrom(t *testing.T) {
	root, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range []string{"go.mod", "go.sum"} {
		if _, err := fs.Stat(source, file); err != nil {
			t.Errorf("SimVersion doesn't hash %s", file)
		}
	}
	if _, err := fs.Stat(source, "shards/game/test/testdata"); err == nil {
		t.Error("the shard binary embeds its tests' data")
	}
	local, err := exec.Command("go", "list", "-m", "-f", `{{with .Replace}}{{if not .Version}}{{.Path}}{{end}}{{end}}`,
		"all").Output()
	if err != nil {
		t.Fatalf("go list -m: %v", err)
	}
	if dirs := strings.Fields(string(local)); len(dirs) > 0 {
		t.Errorf("replaced by local directories %v, which SimVersion doesn't hash", dirs)
	}
	for _, build := range []struct {
		pkg string
		env []string
	}{
		{"./shards/game", nil},
		{"./shards/game/predictor", []string{"GOOS=js", "GOARCH=wasm"}},
	} {
		// Each package of this module it builds: its import path, then its Go and embedded files.
		list := exec.Command("go", "list", "-deps", "-f", `{{if .Module}}{{if .Module.Main}}{{$dir := .Dir}}`+
			`{{.ImportPath}}{{range .GoFiles}} {{$dir}}/{{.}}{{end}}{{range .EmbedFiles}} {{$dir}}/{{.}}{{end}}{{end}}{{end}}`,
			build.pkg)
		list.Env = append(os.Environ(), build.env...)
		out, err := list.Output()
		if err != nil {
			t.Fatalf("go list %s: %v", build.pkg, err)
		}
		for line := range strings.Lines(string(out)) {
			fields := strings.Fields(line)
			if len(fields) == 0 {
				continue
			}
			if fields[0] == "echo_image" { // this package
				if strings.HasSuffix(build.pkg, "predictor") {
					t.Errorf("the predictor imports %s, so it would ship the source", fields[0])
				}
				continue
			}
			for _, file := range fields[1:] {
				rel, err := filepath.Rel(root, file)
				if err != nil {
					t.Fatal(err)
				}
				if _, err := fs.Stat(source, filepath.ToSlash(rel)); err != nil {
					t.Errorf("%s builds from %s, which SimVersion doesn't hash: embed it in source", build.pkg, rel)
				}
			}
		}
	}
}
