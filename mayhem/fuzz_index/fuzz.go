// Package fuzz_index fuzzes the index file loader and the dependency graph.
package fuzz_index

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"

	"github.com/awalterschulze/gographviz"

	"github.com/kevin-hanselman/dud/src/index"
)

// Fuzz splits data at NUL bytes: the first part is the index file (one stage
// path per line), every further part is the content of a stage file s1.dud,
// s2.dud, ... that the index may reference by relative path.
func Fuzz(data []byte) int {
	dir, err := os.MkdirTemp("", "fuzz_index")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	oldwd, err := os.Getwd()
	if err != nil {
		panic(err)
	}
	if err := os.Chdir(dir); err != nil {
		panic(err)
	}
	defer os.Chdir(oldwd)

	parts := bytes.Split(data, []byte{0})
	for i, p := range parts[1:] {
		if err := os.WriteFile(filepath.Join(dir, fmt.Sprintf("s%d.dud", i+1)), p, 0o600); err != nil {
			panic(err)
		}
	}
	indexPath := filepath.Join(dir, "index")
	if err := os.WriteFile(indexPath, parts[0], 0o600); err != nil {
		panic(err)
	}
	idx, err := index.FromFile(indexPath)
	if err != nil {
		return -1
	}
	for _, path := range idx.SortStagePaths() {
		graph := gographviz.NewEscape()
		_ = graph.SetName("dud")
		_ = idx.Graph(path, map[string]bool{}, graph, false)
		graph2 := gographviz.NewEscape()
		_ = graph2.SetName("dud")
		_ = idx.Graph(path, map[string]bool{}, graph2, true)
	}
	if err := idx.ToFile(filepath.Join(dir, "index.out")); err != nil {
		panic(err)
	}
	return 1
}
