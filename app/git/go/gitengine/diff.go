package gitengine

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/sergi/go-diff/diffmatchpatch"
)

type lineOpKind int

const (
	lineEqual lineOpKind = iota
	lineDelete
	lineInsert
)

type lineOp struct {
	kind lineOpKind
	text string
}

func isBinarySample(data []byte) bool {
	limit := len(data)
	if limit > 8000 {
		limit = 8000
	}
	return bytes.IndexByte(data[:limit], 0) >= 0
}

// ComputeUnifiedFileDiff generates a standard unified diff with 3 context lines
// along with line addition/deletion counts and binary file detection.
func ComputeUnifiedFileDiff(
	relPath string,
	oldBytes []byte,
	oldExists bool,
	newBytes []byte,
	newExists bool,
) (diff string, additions int, deletions int, isBinary bool) {
	if !oldExists && !newExists {
		return "", 0, 0, false
	}
	if oldExists && newExists && bytes.Equal(oldBytes, newBytes) {
		return "", 0, 0, false
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("diff --git a/%s b/%s\n", relPath, relPath))
	if !oldExists && newExists {
		sb.WriteString("new file mode 100644\n")
	} else if oldExists && !newExists {
		sb.WriteString("deleted file mode 100644\n")
	}

	if (oldExists && isBinarySample(oldBytes)) || (newExists && isBinarySample(newBytes)) {
		left := "/dev/null"
		if oldExists {
			left = "a/" + relPath
		}
		right := "/dev/null"
		if newExists {
			right = "b/" + relPath
		}
		sb.WriteString(fmt.Sprintf("Binary files %s and %s differ\n", left, right))
		return sb.String(), 0, 0, true
	}

	if oldExists {
		sb.WriteString(fmt.Sprintf("--- a/%s\n", relPath))
	} else {
		sb.WriteString("--- /dev/null\n")
	}
	if newExists {
		sb.WriteString(fmt.Sprintf("+++ b/%s\n", relPath))
	} else {
		sb.WriteString("+++ /dev/null\n")
	}

	oldStr := normalizeLF(string(oldBytes))
	newStr := normalizeLF(string(newBytes))

	ops := computeLineOps(oldStr, newStr)
	for _, op := range ops {
		switch op.kind {
		case lineInsert:
			additions++
		case lineDelete:
			deletions++
		}
	}

	hunks := buildUnifiedHunks(ops, 3)
	for _, h := range hunks {
		sb.WriteString(h)
	}

	return sb.String(), additions, deletions, false
}

func normalizeLF(s string) string {
	return strings.ReplaceAll(s, "\r\n", "\n")
}

func splitDiffLines(text string) []string {
	if text == "" {
		return nil
	}
	trimmed := strings.TrimSuffix(text, "\n")
	if trimmed == "" {
		return []string{""}
	}
	return strings.Split(trimmed, "\n")
}

func computeLineOps(oldStr, newStr string) []lineOp {
	if oldStr == "" && newStr == "" {
		return nil
	}
	if oldStr == "" {
		lines := splitDiffLines(newStr)
		ops := make([]lineOp, 0, len(lines))
		for _, l := range lines {
			ops = append(ops, lineOp{kind: lineInsert, text: l})
		}
		return ops
	}
	if newStr == "" {
		lines := splitDiffLines(oldStr)
		ops := make([]lineOp, 0, len(lines))
		for _, l := range lines {
			ops = append(ops, lineOp{kind: lineDelete, text: l})
		}
		return ops
	}

	dmp := diffmatchpatch.New()
	chars1, chars2, lineArray := dmp.DiffLinesToChars(oldStr, newStr)
	diffs := dmp.DiffMain(chars1, chars2, false)
	diffs = dmp.DiffCharsToLines(diffs, lineArray)

	var ops []lineOp
	for _, d := range diffs {
		lines := splitDiffLines(d.Text)
		var kind lineOpKind
		switch d.Type {
		case diffmatchpatch.DiffEqual:
			kind = lineEqual
		case diffmatchpatch.DiffDelete:
			kind = lineDelete
		case diffmatchpatch.DiffInsert:
			kind = lineInsert
		}
		for _, l := range lines {
			ops = append(ops, lineOp{kind: kind, text: l})
		}
	}
	return ops
}

func buildUnifiedHunks(ops []lineOp, contextLines int) []string {
	if len(ops) == 0 {
		return nil
	}

	type changeSpan struct {
		start int
		end   int // exclusive
	}

	var changes []changeSpan
	i := 0
	for i < len(ops) {
		if ops[i].kind == lineEqual {
			i++
			continue
		}
		start := i
		for i < len(ops) && ops[i].kind != lineEqual {
			i++
		}
		changes = append(changes, changeSpan{start: start, end: i})
	}
	if len(changes) == 0 {
		return nil
	}

	// Merge adjacent change spans whose context windows touch or overlap
	var groups []changeSpan
	curr := changeSpan{
		start: max(0, changes[0].start-contextLines),
		end:   min(len(ops), changes[0].end+contextLines),
	}
	for _, ch := range changes[1:] {
		nextStart := max(0, ch.start-contextLines)
		nextEnd := min(len(ops), ch.end+contextLines)
		if nextStart <= curr.end {
			curr.end = nextEnd
		} else {
			groups = append(groups, curr)
			curr = changeSpan{start: nextStart, end: nextEnd}
		}
	}
	groups = append(groups, curr)

	// Precompute 1-based line coordinates in old and new files before each op index
	oldLineAt := make([]int, len(ops)+1)
	newLineAt := make([]int, len(ops)+1)
	oldLine := 1
	newLine := 1
	for idx, op := range ops {
		oldLineAt[idx] = oldLine
		newLineAt[idx] = newLine
		switch op.kind {
		case lineEqual:
			oldLine++
			newLine++
		case lineDelete:
			oldLine++
		case lineInsert:
			newLine++
		}
	}
	oldLineAt[len(ops)] = oldLine
	newLineAt[len(ops)] = newLine

	var hunks []string
	for _, g := range groups {
		oldCount := 0
		newCount := 0
		var body strings.Builder
		for idx := g.start; idx < g.end; idx++ {
			op := ops[idx]
			switch op.kind {
			case lineEqual:
				oldCount++
				newCount++
				body.WriteByte(' ')
				body.WriteString(op.text)
				body.WriteByte('\n')
			case lineDelete:
				oldCount++
				body.WriteByte('-')
				body.WriteString(op.text)
				body.WriteByte('\n')
			case lineInsert:
				newCount++
				body.WriteByte('+')
				body.WriteString(op.text)
				body.WriteByte('\n')
			}
		}

		oldStart := oldLineAt[g.start]
		if oldCount == 0 {
			oldStart = 0
		}
		newStart := newLineAt[g.start]
		if newCount == 0 {
			newStart = 0
		}

		header := fmt.Sprintf("@@ -%d,%d +%d,%d @@\n", oldStart, oldCount, newStart, newCount)
		hunks = append(hunks, header+body.String())
	}

	return hunks
}
