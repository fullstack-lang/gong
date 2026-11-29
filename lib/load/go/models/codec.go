package models

import (
	"encoding/base64"
	"fmt"
	"sort"
	"strings"
)

// EncodeDirectoryFiles serializes a relativePath -> content map into deterministic
// tab-separated "relPath\tbase64Content\n" lines without using reflection.
func EncodeDirectoryFiles(files map[string][]byte) string {
	if len(files) == 0 {
		return ""
	}
	keys := make([]string, 0, len(files))
	for k := range files {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var sb strings.Builder
	for _, k := range keys {
		norm := strings.ReplaceAll(k, "\\", "/")
		norm = strings.TrimPrefix(norm, "./")
		norm = strings.TrimPrefix(norm, "/")
		if norm == "" {
			continue
		}
		sb.WriteString(norm)
		sb.WriteByte('\t')
		sb.WriteString(base64.StdEncoding.EncodeToString(files[k]))
		sb.WriteByte('\n')
	}
	return sb.String()
}

// DecodeDirectoryFiles parses "relPath\tbase64Content\n" lines into a relativePath -> content map.
func DecodeDirectoryFiles(encoded string) (map[string][]byte, error) {
	res := make(map[string][]byte)
	if encoded == "" {
		return res, nil
	}
	for _, rawLine := range strings.Split(encoded, "\n") {
		line := strings.TrimRight(rawLine, "\r")
		if line == "" {
			continue
		}
		relPath, b64, ok := strings.Cut(line, "\t")
		if !ok {
			return nil, fmt.Errorf("invalid encoded directory line (missing tab): %q", line)
		}
		norm := strings.ReplaceAll(strings.TrimSpace(relPath), "\\", "/")
		norm = strings.TrimPrefix(norm, "./")
		norm = strings.TrimPrefix(norm, "/")
		if norm == "" {
			continue
		}
		decoded, err := base64.StdEncoding.DecodeString(strings.TrimSpace(b64))
		if err != nil {
			return nil, fmt.Errorf("failed decoding %q: %w", norm, err)
		}
		res[norm] = decoded
	}
	return res, nil
}
