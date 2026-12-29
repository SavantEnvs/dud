// Package fuzz_cache fuzzes checksum handling and cache lookups.
package fuzz_cache

import (
	"bytes"
	"os"
	"path/filepath"

	"github.com/kevin-hanselman/dud/src/artifact"
	"github.com/kevin-hanselman/dud/src/cache"
	"github.com/kevin-hanselman/dud/src/checksum"
)

// Fuzz splits data at the first NUL: the head is used as an artifact checksum
// string, the tail as the content of a workspace file.
func Fuzz(data []byte) int {
	head, tail, _ := bytes.Cut(data, []byte{0})
	sum := string(head)

	if _, err := checksum.Checksum(bytes.NewReader(tail)); err != nil {
		panic(err)
	}

	dir, err := os.MkdirTemp("", "fuzz_cache")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	cacheDir := filepath.Join(dir, "cache")
	if err := os.Mkdir(cacheDir, 0o700); err != nil {
		panic(err)
	}
	ws := filepath.Join(dir, "ws")
	if err := os.Mkdir(ws, 0o700); err != nil {
		panic(err)
	}
	if err := os.WriteFile(filepath.Join(ws, "f"), tail, 0o600); err != nil {
		panic(err)
	}
	ch, err := cache.NewLocalCache(cacheDir)
	if err != nil {
		panic(err)
	}
	if _, err := ch.PathForChecksum(sum); err != nil {
		return -1
	}
	art := artifact.Artifact{Path: "f", Checksum: sum}
	_, _ = ch.Status(ws, art, false)
	return 1
}
