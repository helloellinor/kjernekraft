// Package prover holds the tests that look at the house from outside.
//
// They reach only exported API. That is worth something on its own: a
// test that gets by without digging into the private parts is a sign
// the seam it tests is a real boundary.
package handlers_test

import (
	"os"
	"path/filepath"
)

// rota, absolute. Tests read files from here rather than through a path
// relative to the working directory: `go test` caches a result while the
// files a test opened are unchanged, and it resolves the name the test
// asked for. Asking for "static/css/deler/…" after a chdir found no such
// file under the package directory, and the stale answer came back
// marked "(cached)" while the stylesheet had been rewritten.
// rota is the repository root: the nearest directory upwards that holds
// go.mod. The tests run with the package directory as working directory,
// and the files they read live at the root.
func rota() string {
	wd, err := os.Getwd()
	if err != nil {
		panic(err)
	}
	for d := wd; ; d = filepath.Dir(d) {
		if _, err := os.Stat(filepath.Join(d, "go.mod")); err == nil {
			return d
		}
		if filepath.Dir(d) == d {
			panic("fann ikkje go.mod over " + wd)
		}
	}
}

// del gives the absolute path to one part of the stylesheet.
func del(namn string) string { return filepath.Join(rota(), "static", "css", "deler", namn) }
