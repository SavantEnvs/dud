// Package fuzz_artifact fuzzes Artifact decoding (current and legacy schema).
package fuzz_artifact

import (
	"github.com/kevin-hanselman/dud/src/artifact"
)

// Fuzz decodes data as an artifact (YAML, JSON, or the old JSON schema).
func Fuzz(data []byte) int {
	var a artifact.Artifact
	if err := a.UnmarshalJSON(data); err != nil {
		return -1
	}
	return 1
}
