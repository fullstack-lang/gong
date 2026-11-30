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
func (directorytosync *DirectoryToSync) GongIsStaged(stage *Stage) bool {
	_, ok := stage.DirectoryToSyncs[directorytosync]
	return ok
}

func (directorytoupload *DirectoryToUpload) GongIsStaged(stage *Stage) bool {
	_, ok := stage.DirectoryToUploads[directorytoupload]
	return ok
}

func (filetodownload *FileToDownload) GongIsStaged(stage *Stage) bool {
	_, ok := stage.FileToDownloads[filetodownload]
	return ok
}

func (filetoupload *FileToUpload) GongIsStaged(stage *Stage) bool {
	_, ok := stage.FileToUploads[filetoupload]
	return ok
}

func (message *Message) GongIsStaged(stage *Stage) bool {
	_, ok := stage.Messages[message]
	return ok
}

// StageBranch is the Stage method that stages instance and applies StageBranch recursively.
func (stage *Stage) StageBranch(instance GongstructIF) {
	if instance != nil {
		instance.GongStageBranch(stage)
	}
}

// insertion point for stage branch per struct
func (directorytosync *DirectoryToSync) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(directorytosync) {
		return
	}

	directorytosync.Stage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

}

func (directorytoupload *DirectoryToUpload) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(directorytoupload) {
		return
	}

	directorytoupload.Stage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

}

func (filetodownload *FileToDownload) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(filetodownload) {
		return
	}

	filetodownload.Stage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

}

func (filetoupload *FileToUpload) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(filetoupload) {
		return
	}

	filetoupload.Stage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

}

func (message *Message) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(message) {
		return
	}

	message.Stage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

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
	case *DirectoryToSync:
		toT := GongCopyBranchDirectoryToSync(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *DirectoryToUpload:
		toT := GongCopyBranchDirectoryToUpload(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *FileToDownload:
		toT := GongCopyBranchFileToDownload(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *FileToUpload:
		toT := GongCopyBranchFileToUpload(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *Message:
		toT := GongCopyBranchMessage(mapOrigCopy, fromT)
		return any(toT).(*Type)

	default:
		_ = fromT // to espace compilation issue when model is empty
	}
	return
}

// insertion point for stage branch per struct
func GongCopyBranchDirectoryToSync(mapOrigCopy map[any]any, directorytosyncFrom *DirectoryToSync) (directorytosyncTo *DirectoryToSync) {
	var alreadyCopied bool
	directorytosyncTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, directorytosyncFrom)
	if alreadyCopied {
		return
	}
	directorytosyncFrom.GongCopyBasicFields(directorytosyncTo)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

	return
}

func GongCopyBranchDirectoryToUpload(mapOrigCopy map[any]any, directorytouploadFrom *DirectoryToUpload) (directorytouploadTo *DirectoryToUpload) {
	var alreadyCopied bool
	directorytouploadTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, directorytouploadFrom)
	if alreadyCopied {
		return
	}
	directorytouploadFrom.GongCopyBasicFields(directorytouploadTo)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

	return
}

func GongCopyBranchFileToDownload(mapOrigCopy map[any]any, filetodownloadFrom *FileToDownload) (filetodownloadTo *FileToDownload) {
	var alreadyCopied bool
	filetodownloadTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, filetodownloadFrom)
	if alreadyCopied {
		return
	}
	filetodownloadFrom.GongCopyBasicFields(filetodownloadTo)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

	return
}

func GongCopyBranchFileToUpload(mapOrigCopy map[any]any, filetouploadFrom *FileToUpload) (filetouploadTo *FileToUpload) {
	var alreadyCopied bool
	filetouploadTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, filetouploadFrom)
	if alreadyCopied {
		return
	}
	filetouploadFrom.GongCopyBasicFields(filetouploadTo)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

	return
}

func GongCopyBranchMessage(mapOrigCopy map[any]any, messageFrom *Message) (messageTo *Message) {
	var alreadyCopied bool
	messageTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, messageFrom)
	if alreadyCopied {
		return
	}
	messageFrom.GongCopyBasicFields(messageTo)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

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
func (directorytosync *DirectoryToSync) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(directorytosync) {
		return
	}

	directorytosync.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

}

func (directorytoupload *DirectoryToUpload) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(directorytoupload) {
		return
	}

	directorytoupload.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

}

func (filetodownload *FileToDownload) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(filetodownload) {
		return
	}

	filetodownload.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

}

func (filetoupload *FileToUpload) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(filetoupload) {
		return
	}

	filetoupload.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

}

func (message *Message) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(message) {
		return
	}

	message.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

}

// insertion point for pointer reconstruction from references
func (reference *DirectoryToSync) GongReconstructPointersFromReferences(stage *Stage, instance *DirectoryToSync) {
	// insertion point for pointers field
	// insertion point for slice of pointers field
}

func (reference *DirectoryToUpload) GongReconstructPointersFromReferences(stage *Stage, instance *DirectoryToUpload) {
	// insertion point for pointers field
	// insertion point for slice of pointers field
}

func (reference *FileToDownload) GongReconstructPointersFromReferences(stage *Stage, instance *FileToDownload) {
	// insertion point for pointers field
	// insertion point for slice of pointers field
}

func (reference *FileToUpload) GongReconstructPointersFromReferences(stage *Stage, instance *FileToUpload) {
	// insertion point for pointers field
	// insertion point for slice of pointers field
}

func (reference *Message) GongReconstructPointersFromReferences(stage *Stage, instance *Message) {
	// insertion point for pointers field
	// insertion point for slice of pointers field
}

// insertion point for pointer reconstruction from instances
func (reference *DirectoryToSync) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	// insertion point for slice of pointers fields
}

func (reference *DirectoryToUpload) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	// insertion point for slice of pointers fields
}

func (reference *FileToDownload) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	// insertion point for slice of pointers fields
}

func (reference *FileToUpload) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	// insertion point for slice of pointers fields
}

func (reference *Message) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	// insertion point for slice of pointers fields
}

// insertion point for diff per struct
// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (directorytosync *DirectoryToSync) GongDiff(stage *Stage, directorytosyncOther *DirectoryToSync) (diffs []string) {
	// insertion point for field diffs
	if directorytosync.Name != directorytosyncOther.Name {
		diffs = append(diffs, directorytosync.GongMarshallField(stage, "Name"))
	}
	if directorytosync.SyncToken != directorytosyncOther.SyncToken {
		diffs = append(diffs, directorytosync.GongMarshallField(stage, "SyncToken"))
	}
	if directorytosync.EncodedFiles != directorytosyncOther.EncodedFiles {
		diffs = append(diffs, directorytosync.GongMarshallField(stage, "EncodedFiles"))
	}
	if directorytosync.DeletedFiles != directorytosyncOther.DeletedFiles {
		diffs = append(diffs, directorytosync.GongMarshallField(stage, "DeletedFiles"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (directorytoupload *DirectoryToUpload) GongDiff(stage *Stage, directorytouploadOther *DirectoryToUpload) (diffs []string) {
	// insertion point for field diffs
	if directorytoupload.Name != directorytouploadOther.Name {
		diffs = append(diffs, directorytoupload.GongMarshallField(stage, "Name"))
	}
	if directorytoupload.EncodedFiles != directorytouploadOther.EncodedFiles {
		diffs = append(diffs, directorytoupload.GongMarshallField(stage, "EncodedFiles"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (filetodownload *FileToDownload) GongDiff(stage *Stage, filetodownloadOther *FileToDownload) (diffs []string) {
	// insertion point for field diffs
	if filetodownload.Name != filetodownloadOther.Name {
		diffs = append(diffs, filetodownload.GongMarshallField(stage, "Name"))
	}
	if filetodownload.Base64EncodedContent != filetodownloadOther.Base64EncodedContent {
		diffs = append(diffs, filetodownload.GongMarshallField(stage, "Base64EncodedContent"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (filetoupload *FileToUpload) GongDiff(stage *Stage, filetouploadOther *FileToUpload) (diffs []string) {
	// insertion point for field diffs
	if filetoupload.Name != filetouploadOther.Name {
		diffs = append(diffs, filetoupload.GongMarshallField(stage, "Name"))
	}
	if filetoupload.Base64EncodedContent != filetouploadOther.Base64EncodedContent {
		diffs = append(diffs, filetoupload.GongMarshallField(stage, "Base64EncodedContent"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (message *Message) GongDiff(stage *Stage, messageOther *Message) (diffs []string) {
	// insertion point for field diffs
	if message.Name != messageOther.Name {
		diffs = append(diffs, message.GongMarshallField(stage, "Name"))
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
	case *DirectoryToSync:
		if inst != nil {
			return stage.DirectoryToSyncs_reference[inst]
		}
	case *DirectoryToUpload:
		if inst != nil {
			return stage.DirectoryToUploads_reference[inst]
		}
	case *FileToDownload:
		if inst != nil {
			return stage.FileToDownloads_reference[inst]
		}
	case *FileToUpload:
		if inst != nil {
			return stage.FileToUploads_reference[inst]
		}
	case *Message:
		if inst != nil {
			return stage.Messages_reference[inst]
		}
	default:
		_ = inst
	}
	return nil
}

func (stage *Stage) __gong__lookupInstance(v any) any {
	switch ref := v.(type) { // insertion point for instance lookup
	case *DirectoryToSync:
		if ref != nil {
			if inst, ok := stage.DirectoryToSyncs_instance[ref]; ok {
				return inst
			}
		}
	case *DirectoryToUpload:
		if ref != nil {
			if inst, ok := stage.DirectoryToUploads_instance[ref]; ok {
				return inst
			}
		}
	case *FileToDownload:
		if ref != nil {
			if inst, ok := stage.FileToDownloads_instance[ref]; ok {
				return inst
			}
		}
	case *FileToUpload:
		if ref != nil {
			if inst, ok := stage.FileToUploads_instance[ref]; ok {
				return inst
			}
		}
	case *Message:
		if ref != nil {
			if inst, ok := stage.Messages_instance[ref]; ok {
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
