package models

import (
	"bytes"
	"testing"
)

func TestEncodeDecodeDirectoryFilesRoundTrip(t *testing.T) {
	orig := map[string][]byte{
		"go.mod":           []byte("module my_data\n\ngo 1.24\n"),
		"stage_project.go": []byte("package data\n\nfunc StageProject() {}\n"),
		"empty.txt":        {},
		"sub/nested.bin":   {0x00, 0x01, 0xfe, 0xff, 0x0a, 0x09},
	}

	encoded := EncodeDirectoryFiles(orig)
	decoded, err := DecodeDirectoryFiles(encoded)
	if err != nil {
		t.Fatalf("DecodeDirectoryFiles failed: %v", err)
	}

	if len(decoded) != len(orig) {
		t.Fatalf("decoded map size mismatch: got %d, want %d", len(decoded), len(orig))
	}

	for k, want := range orig {
		got, ok := decoded[k]
		if !ok {
			t.Errorf("missing key %q in decoded map", k)
			continue
		}
		if !bytes.Equal(got, want) {
			t.Errorf("value mismatch for %q: got %v, want %v", k, got, want)
		}
	}
}
