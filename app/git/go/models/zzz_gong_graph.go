// generated code - do not edit
package models

import (
	"fmt"
	"slices"
)

// IsStaged is the Stage method checking if a gongstruct instance is staged.
func (stage *Stage) IsStaged(instance GongstructIF) (ok bool) {
	if instance != nil {
		return instance.GongIsStaged(stage)
	}
	return false
}

// insertion point for stage per struct
func (commitentry *CommitEntry) GongIsStaged(stage *Stage) bool {
	_, ok := stage.CommitEntrys[commitentry]
	return ok
}

func (filestatus *FileStatus) GongIsStaged(stage *Stage) bool {
	_, ok := stage.FileStatuss[filestatus]
	return ok
}

func (repository *Repository) GongIsStaged(stage *Stage) bool {
	_, ok := stage.Repositorys[repository]
	return ok
}

// StageBranch is the Stage method that stages instance and applies StageBranch recursively.
func (stage *Stage) StageBranch(instance GongstructIF) {
	if instance != nil {
		instance.GongStageBranch(stage)
	}
}

// insertion point for stage branch per struct
func (commitentry *CommitEntry) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(commitentry) {
		return
	}

	commitentry.Stage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

}

func (filestatus *FileStatus) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(filestatus) {
		return
	}

	filestatus.Stage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

}

func (repository *Repository) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(repository) {
		return
	}

	repository.Stage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _filestatus := range repository.StagedFiles {
		stage.StageBranch(_filestatus)
	}
	for _, _filestatus := range repository.UnstagedFiles {
		stage.StageBranch(_filestatus)
	}
	for _, _commitentry := range repository.Commits {
		stage.StageBranch(_commitentry)
	}

}

// GongCopyBranch stages instance and apply GongCopyBranch on all gongstruct instances that are
// referenced by pointers or slices of pointers of the instance
//
// the algorithm stops along the course of graph if a vertex is already staged
func GongCopyBranch[Type Gongstruct](from *Type) (to *Type) {

	mapOrigCopy := make(map[any]any)
	_ = mapOrigCopy

	switch fromT := any(from).(type) {
	// insertion point for stage branch
	case *CommitEntry:
		toT := GongCopyBranchCommitEntry(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *FileStatus:
		toT := GongCopyBranchFileStatus(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *Repository:
		toT := GongCopyBranchRepository(mapOrigCopy, fromT)
		return any(toT).(*Type)

	default:
		_ = fromT // to espace compilation issue when model is empty
	}
	return
}

// insertion point for stage branch per struct
func GongCopyBranchCommitEntry(mapOrigCopy map[any]any, commitentryFrom *CommitEntry) (commitentryTo *CommitEntry) {
	var alreadyCopied bool
	commitentryTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, commitentryFrom)
	if alreadyCopied {
		return
	}
	commitentryFrom.GongCopyBasicFields(commitentryTo)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

	return
}

func GongCopyBranchFileStatus(mapOrigCopy map[any]any, filestatusFrom *FileStatus) (filestatusTo *FileStatus) {
	var alreadyCopied bool
	filestatusTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, filestatusFrom)
	if alreadyCopied {
		return
	}
	filestatusFrom.GongCopyBasicFields(filestatusTo)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

	return
}

func GongCopyBranchRepository(mapOrigCopy map[any]any, repositoryFrom *Repository) (repositoryTo *Repository) {
	var alreadyCopied bool
	repositoryTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, repositoryFrom)
	if alreadyCopied {
		return
	}
	repositoryFrom.GongCopyBasicFields(repositoryTo)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _filestatus := range repositoryFrom.StagedFiles {
		repositoryTo.StagedFiles = append(repositoryTo.StagedFiles, GongCopyBranchFileStatus(mapOrigCopy, _filestatus))
	}
	for _, _filestatus := range repositoryFrom.UnstagedFiles {
		repositoryTo.UnstagedFiles = append(repositoryTo.UnstagedFiles, GongCopyBranchFileStatus(mapOrigCopy, _filestatus))
	}
	for _, _commitentry := range repositoryFrom.Commits {
		repositoryTo.Commits = append(repositoryTo.Commits, GongCopyBranchCommitEntry(mapOrigCopy, _commitentry))
	}

	return
}

// UnstageBranch stages instance and apply UnstageBranch on all gongstruct instances that are
// referenced by pointers or slices of pointers of the insance
//
// the algorithm stops along the course of graph if a vertex is already staged
// UnstageBranch is the Stage method that unstages instance and applies UnstageBranch recursively.
func (stage *Stage) UnstageBranch(instance GongstructIF) {
	if instance != nil {
		instance.GongUnstageBranch(stage)
	}
}

// insertion point for unstage branch per struct
func (commitentry *CommitEntry) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(commitentry) {
		return
	}

	commitentry.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

}

func (filestatus *FileStatus) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(filestatus) {
		return
	}

	filestatus.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

}

func (repository *Repository) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(repository) {
		return
	}

	repository.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _filestatus := range repository.StagedFiles {
		stage.UnstageBranch(_filestatus)
	}
	for _, _filestatus := range repository.UnstagedFiles {
		stage.UnstageBranch(_filestatus)
	}
	for _, _commitentry := range repository.Commits {
		stage.UnstageBranch(_commitentry)
	}

}

// insertion point for pointer reconstruction from references
func (reference *CommitEntry) GongReconstructPointersFromReferences(stage *Stage, instance *CommitEntry) {
	// insertion point for pointers field
	// insertion point for slice of pointers field
}

func (reference *FileStatus) GongReconstructPointersFromReferences(stage *Stage, instance *FileStatus) {
	// insertion point for pointers field
	// insertion point for slice of pointers field
}

func (reference *Repository) GongReconstructPointersFromReferences(stage *Stage, instance *Repository) {
	// insertion point for pointers field
	// insertion point for slice of pointers field
	__gong__reconstructSliceOfPointersFromReferences(&reference.StagedFiles, stage.FileStatuss_reference, instance.StagedFiles)
	__gong__reconstructSliceOfPointersFromReferences(&reference.UnstagedFiles, stage.FileStatuss_reference, instance.UnstagedFiles)
	__gong__reconstructSliceOfPointersFromReferences(&reference.Commits, stage.CommitEntrys_reference, instance.Commits)
}

// insertion point for pointer reconstruction from instances
func (reference *CommitEntry) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	// insertion point for slice of pointers fields
}

func (reference *FileStatus) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	// insertion point for slice of pointers fields
}

func (reference *Repository) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	// insertion point for slice of pointers fields
	__gong__reconstructSliceOfPointersFromInstances(&reference.StagedFiles, stage.FileStatuss_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.UnstagedFiles, stage.FileStatuss_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.Commits, stage.CommitEntrys_instance)
}

// insertion point for diff per struct
// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (commitentry *CommitEntry) GongDiff(stage *Stage, commitentryOther *CommitEntry) (diffs []string) {
	// insertion point for field diffs
	if commitentry.Name != commitentryOther.Name {
		diffs = append(diffs, commitentry.GongMarshallField(stage, "Name"))
	}
	if commitentry.Hash != commitentryOther.Hash {
		diffs = append(diffs, commitentry.GongMarshallField(stage, "Hash"))
	}
	if commitentry.ShortHash != commitentryOther.ShortHash {
		diffs = append(diffs, commitentry.GongMarshallField(stage, "ShortHash"))
	}
	if commitentry.Subject != commitentryOther.Subject {
		diffs = append(diffs, commitentry.GongMarshallField(stage, "Subject"))
	}
	if commitentry.AuthorName != commitentryOther.AuthorName {
		diffs = append(diffs, commitentry.GongMarshallField(stage, "AuthorName"))
	}
	if commitentry.AuthorEmail != commitentryOther.AuthorEmail {
		diffs = append(diffs, commitentry.GongMarshallField(stage, "AuthorEmail"))
	}
	if commitentry.CommittedAt != commitentryOther.CommittedAt {
		diffs = append(diffs, commitentry.GongMarshallField(stage, "CommittedAt"))
	}
	if commitentry.FilesChanged != commitentryOther.FilesChanged {
		diffs = append(diffs, commitentry.GongMarshallField(stage, "FilesChanged"))
	}
	if commitentry.Additions != commitentryOther.Additions {
		diffs = append(diffs, commitentry.GongMarshallField(stage, "Additions"))
	}
	if commitentry.Deletions != commitentryOther.Deletions {
		diffs = append(diffs, commitentry.GongMarshallField(stage, "Deletions"))
	}
	if commitentry.Message != commitentryOther.Message {
		diffs = append(diffs, commitentry.GongMarshallField(stage, "Message"))
	}
	if commitentry.UnifiedPatch != commitentryOther.UnifiedPatch {
		diffs = append(diffs, commitentry.GongMarshallField(stage, "UnifiedPatch"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (filestatus *FileStatus) GongDiff(stage *Stage, filestatusOther *FileStatus) (diffs []string) {
	// insertion point for field diffs
	if filestatus.Name != filestatusOther.Name {
		diffs = append(diffs, filestatus.GongMarshallField(stage, "Name"))
	}
	if filestatus.FilePath != filestatusOther.FilePath {
		diffs = append(diffs, filestatus.GongMarshallField(stage, "FilePath"))
	}
	if filestatus.Area != filestatusOther.Area {
		diffs = append(diffs, filestatus.GongMarshallField(stage, "Area"))
	}
	if filestatus.StatusCode != filestatusOther.StatusCode {
		diffs = append(diffs, filestatus.GongMarshallField(stage, "StatusCode"))
	}
	if filestatus.IsStaged != filestatusOther.IsStaged {
		diffs = append(diffs, filestatus.GongMarshallField(stage, "IsStaged"))
	}
	if filestatus.IsBinary != filestatusOther.IsBinary {
		diffs = append(diffs, filestatus.GongMarshallField(stage, "IsBinary"))
	}
	if filestatus.Additions != filestatusOther.Additions {
		diffs = append(diffs, filestatus.GongMarshallField(stage, "Additions"))
	}
	if filestatus.Deletions != filestatusOther.Deletions {
		diffs = append(diffs, filestatus.GongMarshallField(stage, "Deletions"))
	}
	if filestatus.UnifiedDiff != filestatusOther.UnifiedDiff {
		diffs = append(diffs, filestatus.GongMarshallField(stage, "UnifiedDiff"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (repository *Repository) GongDiff(stage *Stage, repositoryOther *Repository) (diffs []string) {
	// insertion point for field diffs
	if repository.Name != repositoryOther.Name {
		diffs = append(diffs, repository.GongMarshallField(stage, "Name"))
	}
	if repository.RepoState != repositoryOther.RepoState {
		diffs = append(diffs, repository.GongMarshallField(stage, "RepoState"))
	}
	if repository.BranchName != repositoryOther.BranchName {
		diffs = append(diffs, repository.GongMarshallField(stage, "BranchName"))
	}
	if repository.HeadShortHash != repositoryOther.HeadShortHash {
		diffs = append(diffs, repository.GongMarshallField(stage, "HeadShortHash"))
	}
	if repository.TotalFilesCount != repositoryOther.TotalFilesCount {
		diffs = append(diffs, repository.GongMarshallField(stage, "TotalFilesCount"))
	}
	if repository.AuthorName != repositoryOther.AuthorName {
		diffs = append(diffs, repository.GongMarshallField(stage, "AuthorName"))
	}
	if repository.AuthorEmail != repositoryOther.AuthorEmail {
		diffs = append(diffs, repository.GongMarshallField(stage, "AuthorEmail"))
	}
	if repository.CommitMessage != repositoryOther.CommitMessage {
		diffs = append(diffs, repository.GongMarshallField(stage, "CommitMessage"))
	}
	if repository.AutoStageAll != repositoryOther.AutoStageAll {
		diffs = append(diffs, repository.GongMarshallField(stage, "AutoStageAll"))
	}
	if repository.StatusBanner != repositoryOther.StatusBanner {
		diffs = append(diffs, repository.GongMarshallField(stage, "StatusBanner"))
	}
	if repository.SelectionKind != repositoryOther.SelectionKind {
		diffs = append(diffs, repository.GongMarshallField(stage, "SelectionKind"))
	}
	if repository.SelectedKey != repositoryOther.SelectedKey {
		diffs = append(diffs, repository.GongMarshallField(stage, "SelectedKey"))
	}
	if repository.IsStagedNodeExpanded != repositoryOther.IsStagedNodeExpanded {
		diffs = append(diffs, repository.GongMarshallField(stage, "IsStagedNodeExpanded"))
	}
	if repository.IsUnstagedNodeExpanded != repositoryOther.IsUnstagedNodeExpanded {
		diffs = append(diffs, repository.GongMarshallField(stage, "IsUnstagedNodeExpanded"))
	}
	if repository.IsCommitsNodeExpanded != repositoryOther.IsCommitsNodeExpanded {
		diffs = append(diffs, repository.GongMarshallField(stage, "IsCommitsNodeExpanded"))
	}
	if ops := __gong__diffSliceOfPointers(stage, repository, "StagedFiles", repositoryOther.StagedFiles, repository.StagedFiles); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, repository, "UnstagedFiles", repositoryOther.UnstagedFiles, repository.UnstagedFiles); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, repository, "Commits", repositoryOther.Commits, repository.Commits); ops != "" {
		diffs = append(diffs, ops)
	}

	return
}

// Diff is the Stage method that returns the sequence of operations to transform oldSlice into newSlice.
func (stage *Stage) Diff(
	a GongstructIF,
	fieldName string,
	lenOld, lenNew int,
	equal func(i, j int) bool,
	getNewIdentifier func(j int) string,
) (ops string) {
	m, n := lenOld, lenNew

	// 1. Build the LCS (Longest Common Subsequence) Matrix
	// This helps us find the "anchor" elements that shouldn't move.
	dp := make([][]int, m+1)
	for i := range dp {
		dp[i] = make([]int, n+1)
	}

	for i := range m {
		for j := range n {
			if equal(i, j) {
				dp[i+1][j+1] = dp[i][j] + 1
			} else {
				// Take the maximum of previous options
				dp[i+1][j+1] = max(dp[i][j+1], dp[i+1][j])
			}
		}
	}

	// 2. Backtrack to find which indices in oldSlice are part of the LCS
	// We use a map for O(1) lookups.
	keptIndices := make(map[int]bool)
	i, j := m, n
	for i > 0 && j > 0 {
		if equal(i-1, j-1) {
			keptIndices[i-1] = true
			i--
			j--
		} else if dp[i-1][j] > dp[i][j-1] {
			i--
		} else {
			j--
		}
	}

	// 3. PHASE 1: Generate Deletions
	// MUST go from High Index -> Low Index to preserve validity of lower indices.
	for k := m - 1; k >= 0; k-- {
		if !keptIndices[k] {
			ops += fmt.Sprintf("\n\t%s.%s = slices.Delete( %s.%s, %d, %d)", a.GongGetReferenceIdentifier(stage), fieldName, a.GongGetReferenceIdentifier(stage), fieldName, k, k+1)
		}
	}

	// 4. PHASE 2: Generate Insertions
	// We simulate the state of the slice after deletions to determine insertion points.
	// The 'current' slice essentially consists of only the kept LCS items.

	// Track kept indices in old slice
	keptOldIndices := make([]int, 0, len(keptIndices))
	for k := range m {
		if keptIndices[k] {
			keptOldIndices = append(keptOldIndices, k)
		}
	}

	lcsIdx := 0
	// Iterate through the NEW slice. If it matches the current LCS head, we keep it.
	// If it doesn't match, it must be inserted here.
	for k := range n {
		if lcsIdx < len(keptOldIndices) && equal(keptOldIndices[lcsIdx], k) {
			lcsIdx++
		} else {
			ops += fmt.Sprintf("\n\t%s.%s = slices.Insert( %s.%s, %d, %s)", a.GongGetIdentifier(stage), fieldName, a.GongGetIdentifier(stage), fieldName, k, getNewIdentifier(k))
		}
	}

	return ops
}

func __gong__copyBranchCheck[T any](mapOrigCopy map[any]any, from *T) (*T, bool) {
	if to, ok := mapOrigCopy[from]; ok {
		return to.(*T), true
	}
	to := new(T)
	mapOrigCopy[from] = to
	return to, false
}

func __gong__reconstructPointer[T comparable](field *T, refMap map[T]T, instanceField T) {
	var zero T
	if instanceField != zero {
		*field = refMap[instanceField]
	}
}

func __gong__reconstructPointerFromInstance[T comparable](field *T, instMap map[T]T) {
	ref := *field
	var zero T
	if ref != zero {
		*field = zero
		if inst, ok := instMap[ref]; ok {
			*field = inst
		}
	}
}

func __gong__reconstructSliceOfPointersFromReferences[T comparable](field *[]T, refMap map[T]T, instanceSlice []T) {
	*field = (*field)[:0]
	for _, b := range instanceSlice {
		*field = append(*field, refMap[b])
	}
}

func __gong__reconstructSliceOfPointersFromInstances[T comparable](field *[]T, instMap map[T]T) {
	var res []T
	for _, ref := range *field {
		if inst, ok := instMap[ref]; ok {
			res = append(res, inst)
		}
	}
	*field = res
}

func __gong__diffSliceOfPointers[T interface {
	comparable
	GongstructIF
}](
	stage *Stage,
	instance GongstructIF,
	fieldName string,
	oldSlice, newSlice []T,
) string {
	if slices.Equal(oldSlice, newSlice) {
		return ""
	}
	return stage.Diff(
		instance,
		fieldName,
		len(oldSlice),
		len(newSlice),
		func(i, j int) bool {
			return oldSlice[i] == newSlice[j]
		},
		func(j int) string {
			return newSlice[j].GongGetIdentifier(stage)
		},
	)
}

func (stage *Stage) __gong__lookupReference(v any) any {
	switch inst := v.(type) { // insertion point for reference lookup
	case *CommitEntry:
		if inst != nil {
			return stage.CommitEntrys_reference[inst]
		}
	case *FileStatus:
		if inst != nil {
			return stage.FileStatuss_reference[inst]
		}
	case *Repository:
		if inst != nil {
			return stage.Repositorys_reference[inst]
		}
	default:
		_ = inst
	}
	return nil
}

func (stage *Stage) __gong__lookupInstance(v any) any {
	switch ref := v.(type) { // insertion point for instance lookup
	case *CommitEntry:
		if ref != nil {
			if inst, ok := stage.CommitEntrys_instance[ref]; ok {
				return inst
			}
		}
	case *FileStatus:
		if ref != nil {
			if inst, ok := stage.FileStatuss_instance[ref]; ok {
				return inst
			}
		}
	case *Repository:
		if ref != nil {
			if inst, ok := stage.Repositorys_instance[ref]; ok {
				return inst
			}
		}
	default:
		_ = ref
	}
	return nil
}

func __gong__reconstructInterfaceFromReferences[T any](stage *Stage, field *T, instanceField T) {
	if r := stage.__gong__lookupReference(instanceField); r != nil {
		if typed, ok := r.(T); ok {
			*field = typed
			return
		}
	}
	var zero T
	*field = zero
}

func __gong__reconstructInterfaceFromInstances[T any](stage *Stage, field *T) {
	if inst := stage.__gong__lookupInstance(*field); inst != nil {
		if typed, ok := inst.(T); ok {
			*field = typed
			return
		}
	}
	var zero T
	*field = zero
}

func __gong__reconstructSliceOfInterfacesFromReferences[T any](stage *Stage, field *[]T, instanceSlice []T) {
	*field = (*field)[:0]
	for _, elem := range instanceSlice {
		if r := stage.__gong__lookupReference(elem); r != nil {
			if typed, ok := r.(T); ok {
				*field = append(*field, typed)
			}
		}
	}
}

func __gong__reconstructSliceOfInterfacesFromInstances[T any](stage *Stage, field *[]T) {
	var res []T
	for _, ref := range *field {
		if inst := stage.__gong__lookupInstance(ref); inst != nil {
			if typed, ok := inst.(T); ok {
				res = append(res, typed)
			}
		}
	}
	*field = res
}

func __gong__diffSliceOfInterfaces[T any](
	stage *Stage,
	instance GongstructIF,
	fieldName string,
	oldSlice, newSlice []T,
) string {
	var oldInsts, newInsts []GongstructIF
	for _, e := range oldSlice {
		if inst, ok := GongUnwrapInterface(e); ok {
			oldInsts = append(oldInsts, inst)
		}
	}
	for _, e := range newSlice {
		if inst, ok := GongUnwrapInterface(e); ok {
			newInsts = append(newInsts, inst)
		}
	}
	if len(oldInsts) == len(newInsts) {
		same := true
		for i := range oldInsts {
			if any(oldInsts[i]) != any(newInsts[i]) {
				same = false
				break
			}
		}
		if same {
			return ""
		}
	}
	return stage.Diff(
		instance,
		fieldName,
		len(oldInsts),
		len(newInsts),
		func(i, j int) bool {
			return any(oldInsts[i]) == any(newInsts[j])
		},
		func(j int) string {
			return newInsts[j].GongGetIdentifier(stage)
		},
	)
}
