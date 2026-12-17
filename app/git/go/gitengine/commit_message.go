package gitengine

import (
	"bytes"
	"errors"
	"fmt"
	"path"
	"regexp"
	"sort"
	"strings"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing/format/index"
)

type pendingFileChange struct {
	Path       string
	StatusCode string // "A", "M", "D"
	Additions  int
	Deletions  int
	IsBinary   bool
	Detail     string
}

var (
	// Matches inline Gong struct declarations such as:
	//   __models__Task__00000000_ := (&models.Task{Name: `Architecture RFC`}).Stage(stage)
	//   var E__process__Data_000000 = &process.Data{Name: `Radar Plot Stream`}
	reGongInlineNamedDecl = regexp.MustCompile(
		`(?:([A-Za-z0-9_]+)\s*(?::=|=)\s*\(?)?&(?:[A-Za-z0-9_]+\.)?([A-Za-z0-9_]+)\{\s*Name:\s*(?:` + "`([^`]*)`" + `|"((?:[^"\\]|\\.)*)")\s*\}`,
	)
	// Matches empty Gong struct declarations such as:
	//   __models__Task__00000000_ := (&models.Task{}).Stage(stage)
	reGongEmptyDecl = regexp.MustCompile(
		`([A-Za-z0-9_]+)\s*(?::=|=)\s*\(?&(?:[A-Za-z0-9_]+\.)?([A-Za-z0-9_]+)\{\s*\}`,
	)
	// Matches Gong field assignments such as:
	//   __models__Task__00000000_.Name = `Sprint 1`
	//   __models__TaskShape__00000000_.X = 120.000000
	reGongFieldAssign = regexp.MustCompile(
		`^\s*(__[A-Za-z0-9_]+|E__[A-Za-z0-9_]+)\.([A-Za-z0-9_]+)\s*=\s*(.*)$`,
	)
	reQuotedLiteral = regexp.MustCompile(
		`^(?:` + "`([^`]*)`" + `|"((?:[^"\\]|\\.)*)")`,
	)
	reGoSymbolLine = regexp.MustCompile(
		`^(?:func\s+(?:\([^)]+\)\s*)?([A-Za-z0-9_]+)\(|type\s+([A-Za-z0-9_]+)\s+)`,
	)
)

// GenerateCommitMessage inspects the pending changes that would be included in a commit
// (all working-tree + staged changes when autoStageAll is true, or staged-only changes
// when autoStageAll is false) and produces a concise, descriptive Git commit message.
func (e *Engine) GenerateCommitMessage(autoStageAll bool) (string, error) {
	e.mu.Lock()
	defer e.mu.Unlock()

	if !e.isRepo || e.repo == nil {
		return "", errors.New("repository is not initialized")
	}

	changes, isInitialCommit, err := e.collectPendingCommitChangesLocked(autoStageAll)
	if err != nil {
		return "", err
	}
	if len(changes) == 0 {
		if !autoStageAll {
			return "", errors.New("nothing staged to commit (stage files or enable 'Stage all changes before commit')")
		}
		return "", errors.New("nothing to commit (working tree is clean)")
	}

	return formatAutoCommitMessage(changes, isInitialCommit), nil
}

func (e *Engine) collectPendingCommitChangesLocked(autoStageAll bool) ([]pendingFileChange, bool, error) {
	wt, err := e.repo.Worktree()
	if err != nil {
		return nil, false, err
	}
	status, err := wt.Status()
	if err != nil {
		return nil, false, err
	}

	_, errHead := e.repo.Head()
	isInitialCommit := errHead != nil
	headTree := e.headTreeLocked()

	idx, _ := e.storer.Index()
	indexEntries := make(map[string]*index.Entry)
	if idx != nil {
		for _, ent := range idx.Entries {
			indexEntries[ent.Name] = ent
		}
	}

	var workFiles map[string][]byte
	if autoStageAll {
		workFiles = make(map[string][]byte)
		if err := collectBillyFiles(e.wtFS, "", "", workFiles); err != nil {
			return nil, false, err
		}
	}

	paths := make([]string, 0, len(status))
	for p := range status {
		paths = append(paths, p)
	}
	sort.Strings(paths)

	var changes []pendingFileChange
	for _, p := range paths {
		st := status[p]

		var targetBytes []byte
		var targetExists bool

		if autoStageAll {
			if st.Worktree != git.Unmodified {
				targetBytes, targetExists = workFiles[p]
			} else if st.Staging != git.Unmodified && st.Staging != git.Untracked {
				targetBytes, targetExists = readIndexEntryBytes(e.storer, indexEntries[p])
			} else {
				continue
			}
		} else {
			if st.Staging == git.Unmodified || st.Staging == git.Untracked {
				continue
			}
			targetBytes, targetExists = readIndexEntryBytes(e.storer, indexEntries[p])
		}

		oldBytes, oldExists := readTreeFileBytes(headTree, p)
		if !oldExists && !targetExists {
			continue
		}

		var code string
		switch {
		case !oldExists && targetExists:
			code = "A"
		case oldExists && !targetExists:
			code = "D"
		default:
			if bytes.Equal(oldBytes, targetBytes) {
				// Ignore no-op content unless an explicit staged mode change exists with clean worktree
				if autoStageAll && st.Worktree != git.Unmodified {
					continue
				}
			}
			code = "M"
		}

		_, add, del, isBin := ComputeUnifiedFileDiff(p, oldBytes, oldExists, targetBytes, targetExists)
		detail := summarizeFileSemanticDiff(p, code, oldBytes, targetBytes, isBin)

		changes = append(changes, pendingFileChange{
			Path:       p,
			StatusCode: code,
			Additions:  add,
			Deletions:  del,
			IsBinary:   isBin,
			Detail:     detail,
		})
	}

	return changes, isInitialCommit, nil
}

func formatAutoCommitMessage(changes []pendingFileChange, isInitialCommit bool) string {
	subject := buildAutoCommitSubject(changes, isInitialCommit)

	// Add a structured body when multiple files changed or when per-file semantic details exist.
	needBody := len(changes) > 1
	if !needBody && len(changes) == 1 && changes[0].Detail != "" && !strings.Contains(subject, changes[0].Detail) {
		needBody = true
	}
	if !needBody {
		return subject
	}

	var body strings.Builder
	body.WriteString(subject)
	body.WriteString("\n\n")

	const maxBodyLines = 15
	for i, ch := range changes {
		if i >= maxBodyLines {
			body.WriteString(fmt.Sprintf("- ... and %d more file(s)\n", len(changes)-maxBodyLines))
			break
		}
		stats := fmt.Sprintf("+%d / -%d", ch.Additions, ch.Deletions)
		if ch.IsBinary {
			stats = "binary"
		}
		if ch.Detail != "" {
			body.WriteString(fmt.Sprintf("- %s %s (%s): %s\n", ch.StatusCode, ch.Path, stats, ch.Detail))
		} else {
			body.WriteString(fmt.Sprintf("- %s %s (%s)\n", ch.StatusCode, ch.Path, stats))
		}
	}

	return strings.TrimRight(body.String(), "\n")
}

func buildAutoCommitSubject(changes []pendingFileChange, isInitialCommit bool) string {
	shortLabels := disambiguatedFileLabels(changes)

	if isInitialCommit {
		if len(changes) <= 3 {
			return truncateSubject(fmt.Sprintf("Initial commit (%s)", strings.Join(shortLabels, ", ")))
		}
		return fmt.Sprintf("Initial commit (%d files)", len(changes))
	}

	if len(changes) == 1 {
		ch := changes[0]
		verb := verbForStatus(ch.StatusCode)
		if ch.Detail != "" {
			candidate := fmt.Sprintf("%s %s: %s", verb, shortLabels[0], ch.Detail)
			return truncateSubject(candidate)
		}
		return truncateSubject(fmt.Sprintf("%s %s", verb, shortLabels[0]))
	}

	var added, modified, deleted []string
	for i, ch := range changes {
		lbl := shortLabels[i]
		switch ch.StatusCode {
		case "A":
			added = append(added, lbl)
		case "D":
			deleted = append(deleted, lbl)
		default:
			modified = append(modified, lbl)
		}
	}

	// Homogeneous action across all changed files
	if len(added) == len(changes) {
		return truncateSubject("Add " + joinFileList(added, 3))
	}
	if len(deleted) == len(changes) {
		return truncateSubject("Remove " + joinFileList(deleted, 3))
	}
	if len(modified) == len(changes) {
		// If 2 stage files have concise details, surface the primary detail if short
		base := "Update " + joinFileList(modified, 3)
		if len(changes) == 2 && changes[0].Detail != "" && changes[0].Detail == changes[1].Detail {
			return truncateSubject(base + ": " + changes[0].Detail)
		}
		return truncateSubject(base)
	}

	// Mixed actions across 2 files: e.g. "Update stage.go, add README.md"
	if len(changes) == 2 {
		first := fmt.Sprintf("%s %s", verbForStatus(changes[0].StatusCode), shortLabels[0])
		second := fmt.Sprintf("%s %s", strings.ToLower(verbForStatus(changes[1].StatusCode)), shortLabels[1])
		return truncateSubject(first + ", " + second)
	}

	// Mixed actions across 3+ files
	var parts []string
	if len(modified) > 0 {
		parts = append(parts, fmt.Sprintf("update %s", countOrNames(modified, 2)))
	}
	if len(added) > 0 {
		parts = append(parts, fmt.Sprintf("add %s", countOrNames(added, 2)))
	}
	if len(deleted) > 0 {
		parts = append(parts, fmt.Sprintf("remove %s", countOrNames(deleted, 2)))
	}
	joined := strings.Join(parts, ", ")
	if len(joined) > 0 {
		joined = strings.ToUpper(joined[:1]) + joined[1:]
	}
	return truncateSubject(joined)
}

func disambiguatedFileLabels(changes []pendingFileChange) []string {
	baseCounts := make(map[string]int, len(changes))
	for _, ch := range changes {
		baseCounts[path.Base(ch.Path)]++
	}
	labels := make([]string, len(changes))
	for i, ch := range changes {
		b := path.Base(ch.Path)
		if baseCounts[b] == 1 {
			labels[i] = b
		} else {
			labels[i] = ch.Path
		}
	}
	return labels
}

func verbForStatus(code string) string {
	switch code {
	case "A":
		return "Add"
	case "D":
		return "Remove"
	default:
		return "Update"
	}
}

func joinFileList(names []string, maxShown int) string {
	if len(names) <= maxShown {
		return strings.Join(names, ", ")
	}
	shown := strings.Join(names[:maxShown], ", ")
	rem := len(names) - maxShown
	return fmt.Sprintf("%s (+%d more)", shown, rem)
}

func countOrNames(names []string, maxNames int) string {
	if len(names) <= maxNames {
		return strings.Join(names, ", ")
	}
	return fmt.Sprintf("%d files", len(names))
}

func truncateSubject(s string) string {
	const maxRunes = 76
	runes := []rune(strings.TrimSpace(s))
	if len(runes) <= maxRunes {
		return string(runes)
	}
	return strings.TrimSpace(string(runes[:maxRunes-3])) + "..."
}

// --- Semantic diff inspection (Gong DSM stage files & Go source files) ---

type gongObjectKey struct {
	TypeName string
	Name     string
}

type parsedGongStage struct {
	isGongStage bool
	varToObject map[string]gongObjectKey
	domainCount map[gongObjectKey]int
	shapeCount  map[gongObjectKey]int
}

func isGongShapeType(typeName string) bool {
	return strings.HasSuffix(typeName, "Shape")
}

func isLayoutFieldName(fieldName string) bool {
	switch fieldName {
	case "X", "Y", "Width", "Height",
		"StartRatio", "EndRatio", "CornerOffsetRatio",
		"StartOrientation", "EndOrientation",
		"IsHidden", "IsExpanded", "IsChecked":
		return true
	}
	return strings.HasSuffix(fieldName, "NodeExpanded") ||
		strings.HasSuffix(fieldName, "WhoseNodeIsExpanded")
}

func parseGongStageBytes(data []byte) parsedGongStage {
	res := parsedGongStage{
		varToObject: make(map[string]gongObjectKey),
		domainCount: make(map[gongObjectKey]int),
		shapeCount:  make(map[gongObjectKey]int),
	}
	if len(data) == 0 {
		return res
	}
	text := string(data)
	if strings.Contains(text, "// file generated by gong") || strings.Contains(text, ").Stage(stage)") {
		res.isGongStage = true
	}

	emptyVarTypes := make(map[string]string)
	lines := strings.Split(normalizeLF(text), "\n")
	for _, line := range lines {
		if m := reGongInlineNamedDecl.FindStringSubmatch(line); m != nil {
			res.isGongStage = true
			varName := m[1]
			typeName := m[2]
			objName := m[3]
			if objName == "" {
				objName = m[4]
			}
			key := gongObjectKey{TypeName: typeName, Name: objName}
			if varName != "" {
				res.varToObject[varName] = key
			}
			if isGongShapeType(typeName) {
				res.shapeCount[key]++
			} else {
				res.domainCount[key]++
			}
			continue
		}
		if m := reGongEmptyDecl.FindStringSubmatch(line); m != nil {
			emptyVarTypes[m[1]] = m[2]
			continue
		}
		if m := reGongFieldAssign.FindStringSubmatch(line); m != nil {
			varName := m[1]
			fieldName := m[2]
			rhs := strings.TrimSpace(m[3])
			if fieldName == "Name" {
				if typeName, ok := emptyVarTypes[varName]; ok {
					res.isGongStage = true
					objName := ""
					if qm := reQuotedLiteral.FindStringSubmatch(rhs); qm != nil {
						objName = qm[1]
						if objName == "" {
							objName = qm[2]
						}
					}
					key := gongObjectKey{TypeName: typeName, Name: objName}
					res.varToObject[varName] = key
					delete(emptyVarTypes, varName)
					if isGongShapeType(typeName) {
						res.shapeCount[key]++
					} else {
						res.domainCount[key]++
					}
				}
			}
		}
	}

	// Any remaining unnamed Gong declarations
	for varName, typeName := range emptyVarTypes {
		key := gongObjectKey{TypeName: typeName, Name: ""}
		res.varToObject[varName] = key
		if isGongShapeType(typeName) {
			res.shapeCount[key]++
		} else {
			res.domainCount[key]++
		}
	}

	return res
}

func summarizeFileSemanticDiff(relPath, statusCode string, oldBytes, newBytes []byte, isBinary bool) string {
	if isBinary {
		return ""
	}
	if strings.HasSuffix(relPath, ".go") {
		if detail := summarizeGongStageDiff(statusCode, oldBytes, newBytes); detail != "" {
			return detail
		}
		if statusCode == "M" {
			if sym := summarizeGoSymbolsDiff(oldBytes, newBytes); sym != "" {
				return sym
			}
		}
	}
	return ""
}

func summarizeGongStageDiff(statusCode string, oldBytes, newBytes []byte) string {
	oldStage := parseGongStageBytes(oldBytes)
	newStage := parseGongStageBytes(newBytes)
	if !oldStage.isGongStage && !newStage.isGongStage {
		return ""
	}

	switch statusCode {
	case "A":
		total := 0
		for _, c := range newStage.domainCount {
			total += c
		}
		if total > 0 {
			return fmt.Sprintf("%d model element(s)", total)
		}
		return ""
	case "D":
		return ""
	}

	// Modified Gong stage file: compare domain object multisets
	var addedObjs, removedObjs []gongObjectKey
	allKeysMap := make(map[gongObjectKey]struct{})
	for k := range oldStage.domainCount {
		allKeysMap[k] = struct{}{}
	}
	for k := range newStage.domainCount {
		allKeysMap[k] = struct{}{}
	}

	allKeys := make([]gongObjectKey, 0, len(allKeysMap))
	for k := range allKeysMap {
		allKeys = append(allKeys, k)
	}
	sort.Slice(allKeys, func(i, j int) bool {
		if allKeys[i].TypeName != allKeys[j].TypeName {
			return allKeys[i].TypeName < allKeys[j].TypeName
		}
		return allKeys[i].Name < allKeys[j].Name
	})

	for _, k := range allKeys {
		diff := newStage.domainCount[k] - oldStage.domainCount[k]
		for n := 0; n < diff; n++ {
			addedObjs = append(addedObjs, k)
		}
		for n := 0; n < -diff; n++ {
			removedObjs = append(removedObjs, k)
		}
	}

	// Detect clean single-type renames (1 removed + 1 added of the same TypeName)
	addedByType := make(map[string][]gongObjectKey)
	removedByType := make(map[string][]gongObjectKey)
	for _, a := range addedObjs {
		addedByType[a.TypeName] = append(addedByType[a.TypeName], a)
	}
	for _, r := range removedObjs {
		removedByType[r.TypeName] = append(removedByType[r.TypeName], r)
	}

	var phrases []string
	handledTypes := make(map[string]bool)
	for _, k := range allKeys {
		tName := k.TypeName
		if handledTypes[tName] {
			continue
		}
		aList := addedByType[tName]
		rList := removedByType[tName]
		if len(aList) == 1 && len(rList) == 1 && aList[0].Name != "" && rList[0].Name != "" {
			phrases = append(phrases, fmt.Sprintf("rename %s %q to %q", tName, rList[0].Name, aList[0].Name))
			handledTypes[tName] = true
		}
	}

	var remAdded, remRemoved []gongObjectKey
	for _, a := range addedObjs {
		if !handledTypes[a.TypeName] {
			remAdded = append(remAdded, a)
		}
	}
	for _, r := range removedObjs {
		if !handledTypes[r.TypeName] {
			remRemoved = append(remRemoved, r)
		}
	}

	if len(remAdded) > 0 {
		phrases = append(phrases, formatGongObjectAction("add", remAdded))
	}
	if len(remRemoved) > 0 {
		phrases = append(phrases, formatGongObjectAction("remove", remRemoved))
	}
	if len(phrases) > 0 {
		return strings.Join(phrases, ", ")
	}

	// Domain object set is unchanged — inspect changed lines to distinguish diagram layout edits vs property edits.
	ops := computeLineOps(normalizeLF(string(oldBytes)), normalizeLF(string(newBytes)))
	hasAnyChange := false
	onlyLayoutOrShape := true
	updatedDomainObjects := make(map[gongObjectKey]struct{})

	for _, op := range ops {
		if op.kind == lineEqual {
			continue
		}
		trimmed := strings.TrimSpace(op.text)
		if trimmed == "" || strings.HasPrefix(trimmed, "//") {
			continue
		}
		hasAnyChange = true
		if m := reGongFieldAssign.FindStringSubmatch(op.text); m != nil {
			varName := m[1]
			fieldName := m[2]
			objKey, knownNew := newStage.varToObject[varName]
			if !knownNew {
				objKey, knownNew = oldStage.varToObject[varName]
			}
			if knownNew {
				if isGongShapeType(objKey.TypeName) || isLayoutFieldName(fieldName) {
					continue
				}
				onlyLayoutOrShape = false
				updatedDomainObjects[objKey] = struct{}{}
				continue
			}
			if isLayoutFieldName(fieldName) {
				continue
			}
		}
		// Check if line is a shape declaration or diagram shape slice append
		if strings.Contains(trimmed, "Shape") {
			continue
		}
		onlyLayoutOrShape = false
	}

	if !hasAnyChange {
		return ""
	}
	if onlyLayoutOrShape {
		return "update diagram layout"
	}
	if len(updatedDomainObjects) > 0 {
		upd := make([]gongObjectKey, 0, len(updatedDomainObjects))
		for k := range updatedDomainObjects {
			upd = append(upd, k)
		}
		sort.Slice(upd, func(i, j int) bool {
			if upd[i].TypeName != upd[j].TypeName {
				return upd[i].TypeName < upd[j].TypeName
			}
			return upd[i].Name < upd[j].Name
		})
		return formatGongObjectAction("update", upd)
	}
	return ""
}

func formatGongObjectAction(verb string, objs []gongObjectKey) string {
	if len(objs) == 1 {
		if objs[0].Name != "" {
			return fmt.Sprintf("%s %s %q", verb, objs[0].TypeName, objs[0].Name)
		}
		return fmt.Sprintf("%s %s", verb, objs[0].TypeName)
	}
	if len(objs) == 2 {
		return fmt.Sprintf("%s %s and %s", verb, formatSingleGongObj(objs[0]), formatSingleGongObj(objs[1]))
	}
	// Group counts by TypeName
	counts := make(map[string]int)
	var order []string
	for _, o := range objs {
		if counts[o.TypeName] == 0 {
			order = append(order, o.TypeName)
		}
		counts[o.TypeName]++
	}
	if len(order) == 1 {
		return fmt.Sprintf("%s %d %ss", verb, len(objs), order[0])
	}
	return fmt.Sprintf("%s %d elements (%s)", verb, len(objs), strings.Join(order, ", "))
}

func formatSingleGongObj(k gongObjectKey) string {
	if k.Name != "" {
		return fmt.Sprintf("%s %q", k.TypeName, k.Name)
	}
	return k.TypeName
}

func summarizeGoSymbolsDiff(oldBytes, newBytes []byte) string {
	ops := computeLineOps(normalizeLF(string(oldBytes)), normalizeLF(string(newBytes)))
	seen := make(map[string]bool)
	var symbols []string
	for _, op := range ops {
		if op.kind == lineEqual {
			continue
		}
		if m := reGoSymbolLine.FindStringSubmatch(strings.TrimSpace(op.text)); m != nil {
			sym := m[1]
			if sym == "" {
				sym = m[2]
			}
			if sym != "" && !seen[sym] {
				seen[sym] = true
				symbols = append(symbols, sym)
			}
		}
	}
	if len(symbols) == 0 {
		return ""
	}
	if len(symbols) <= 2 {
		return strings.Join(symbols, ", ")
	}
	return fmt.Sprintf("%s (+%d more)", strings.Join(symbols[:2], ", "), len(symbols)-2)
}
