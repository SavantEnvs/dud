// Package fuzz_stage fuzzes the stage file (*.dud YAML) loader.
package fuzz_stage

import (
	"io"
	"os"
	"path/filepath"

	"github.com/kevin-hanselman/dud/src/stage"
)

// Fuzz writes data to a stage file and loads it the way `dud` does.
func Fuzz(data []byte) int {
	dir, err := os.MkdirTemp("", "fuzz_stage")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "stage.dud")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		panic(err)
	}
	stg, err := stage.FromFile(path)
	if err != nil {
		return -1
	}
	if err := stg.Validate(path); err != nil {
		return 0
	}
	if err := stg.Serialize(io.Discard); err != nil {
		panic(err)
	}
	if _, err := stg.CalculateChecksum(); err != nil {
		return 0
	}
	return 1
}
