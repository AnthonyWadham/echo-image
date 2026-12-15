package predict

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"runtime"
	"runtime/debug"
	"strings"
)

// Version names the build of a sim: the Go release, tags, and a hash of source, the files the sim is
// built from, without tests and testdata. Two builds with the same version run the same sim. A server
// sends its version, and its client predicts only with a predictor stamped with the same one. source is
// usually an [embed.FS] in the module's root package.
//
//world:allow nondet reads the source a binary embeds, the same bytes on every run of a build
func Version(source fs.FS, tags string) string {
	h := sha256.New()

	err := fs.WalkDir(source, ".", func(path string, d fs.DirEntry, err error) error {
		switch {
		case err != nil:
			return err
		case d.IsDir() && d.Name() == "testdata":
			return fs.SkipDir
		case d.IsDir() || strings.HasSuffix(path, "_test.go"):
			return nil
		}

		b, err := fs.ReadFile(source, path)
		if err != nil {
			return err
		}

		fmt.Fprintf(h, "%s %d\n", path, len(b))
		h.Write(b)

		return nil
	})
	if err != nil {
		panic(fmt.Sprintf("hashing the sim's source: %v", err))
	}

	v := runtime.Version()
	if tags != "" {
		v += "+" + tags
	}

	return v + "+" + hex.EncodeToString(h.Sum(nil)[:8])
}

// BuildTags is the -tags this binary was built with.
func BuildTags() string {
	if info, ok := debug.ReadBuildInfo(); ok {
		for _, s := range info.Settings {
			if s.Key == "-tags" {
				return s.Value
			}
		}
	}

	return ""
}
