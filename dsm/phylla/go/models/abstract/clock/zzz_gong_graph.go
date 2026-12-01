// generated code - do not edit
package clock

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
func (clockabstract *ClockAbstract) GongIsStaged(stage *Stage) bool {
	_, ok := stage.ClockAbstracts[clockabstract]
	return ok
}

// StageBranch is the Stage method that stages instance and applies StageBranch recursively.
func (stage *Stage) StageBranch(instance GongstructIF) {
	if instance != nil {
		instance.GongStageBranch(stage)
	}
}

// insertion point for stage branch per struct
func (clockabstract *ClockAbstract) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(clockabstract) {
		return
	}

	clockabstract.Stage(stage)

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
	case *ClockAbstract:
		toT := GongCopyBranchClockAbstract(mapOrigCopy, fromT)
		return any(toT).(*Type)

	default:
		_ = fromT // to espace compilation issue when model is empty
	}
	return
}

// insertion point for stage branch per struct
func GongCopyBranchClockAbstract(mapOrigCopy map[any]any, clockabstractFrom *ClockAbstract) (clockabstractTo *ClockAbstract) {
	var alreadyCopied bool
	clockabstractTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, clockabstractFrom)
	if alreadyCopied {
		return
	}
	clockabstractFrom.GongCopyBasicFields(clockabstractTo)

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
func (clockabstract *ClockAbstract) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(clockabstract) {
		return
	}

	clockabstract.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

}

// insertion point for pointer reconstruction from references
func (reference *ClockAbstract) GongReconstructPointersFromReferences(stage *Stage, instance *ClockAbstract) {
	// insertion point for pointers field
	// insertion point for slice of pointers field
}

// insertion point for pointer reconstruction from instances
func (reference *ClockAbstract) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	// insertion point for slice of pointers fields
}

// insertion point for diff per struct
// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (clockabstract *ClockAbstract) GongDiff(stage *Stage, clockabstractOther *ClockAbstract) (diffs []string) {
	// insertion point for field diffs
	if clockabstract.Name != clockabstractOther.Name {
		diffs = append(diffs, clockabstract.GongMarshallField(stage, "Name"))
	}
	if clockabstract.RadialRepetitions != clockabstractOther.RadialRepetitions {
		diffs = append(diffs, clockabstract.GongMarshallField(stage, "RadialRepetitions"))
	}
	if clockabstract.IsReverseChirality != clockabstractOther.IsReverseChirality {
		diffs = append(diffs, clockabstract.GongMarshallField(stage, "IsReverseChirality"))
	}
	if clockabstract.Transparency != clockabstractOther.Transparency {
		diffs = append(diffs, clockabstract.GongMarshallField(stage, "Transparency"))
	}
	if clockabstract.Hour != clockabstractOther.Hour {
		diffs = append(diffs, clockabstract.GongMarshallField(stage, "Hour"))
	}
	if clockabstract.Minute != clockabstractOther.Minute {
		diffs = append(diffs, clockabstract.GongMarshallField(stage, "Minute"))
	}
	if clockabstract.ZeroHourAngle != clockabstractOther.ZeroHourAngle {
		diffs = append(diffs, clockabstract.GongMarshallField(stage, "ZeroHourAngle"))
	}
	if clockabstract.Scale != clockabstractOther.Scale {
		diffs = append(diffs, clockabstract.GongMarshallField(stage, "Scale"))
	}
	if clockabstract.MinutePlateScale != clockabstractOther.MinutePlateScale {
		diffs = append(diffs, clockabstract.GongMarshallField(stage, "MinutePlateScale"))
	}
	if clockabstract.ExtentExtraSpace != clockabstractOther.ExtentExtraSpace {
		diffs = append(diffs, clockabstract.GongMarshallField(stage, "ExtentExtraSpace"))
	}
	if clockabstract.HourHoleRadialPos != clockabstractOther.HourHoleRadialPos {
		diffs = append(diffs, clockabstract.GongMarshallField(stage, "HourHoleRadialPos"))
	}
	if clockabstract.HourHoleRadius != clockabstractOther.HourHoleRadius {
		diffs = append(diffs, clockabstract.GongMarshallField(stage, "HourHoleRadius"))
	}
	if clockabstract.MinuteHoleRadialPos != clockabstractOther.MinuteHoleRadialPos {
		diffs = append(diffs, clockabstract.GongMarshallField(stage, "MinuteHoleRadialPos"))
	}
	if clockabstract.MinuteHoleRadius != clockabstractOther.MinuteHoleRadius {
		diffs = append(diffs, clockabstract.GongMarshallField(stage, "MinuteHoleRadius"))
	}
	if clockabstract.ShaftRadius != clockabstractOther.ShaftRadius {
		diffs = append(diffs, clockabstract.GongMarshallField(stage, "ShaftRadius"))
	}
	if clockabstract.PlateThickness != clockabstractOther.PlateThickness {
		diffs = append(diffs, clockabstract.GongMarshallField(stage, "PlateThickness"))
	}
	if clockabstract.LayerSpacing != clockabstractOther.LayerSpacing {
		diffs = append(diffs, clockabstract.GongMarshallField(stage, "LayerSpacing"))
	}
	if clockabstract.HasHangingKeyhole != clockabstractOther.HasHangingKeyhole {
		diffs = append(diffs, clockabstract.GongMarshallField(stage, "HasHangingKeyhole"))
	}
	if clockabstract.HangingBumpTipY != clockabstractOther.HangingBumpTipY {
		diffs = append(diffs, clockabstract.GongMarshallField(stage, "HangingBumpTipY"))
	}
	if clockabstract.HangingBumpDiamMM != clockabstractOther.HangingBumpDiamMM {
		diffs = append(diffs, clockabstract.GongMarshallField(stage, "HangingBumpDiamMM"))
	}
	if clockabstract.HasCurvedVCutout != clockabstractOther.HasCurvedVCutout {
		diffs = append(diffs, clockabstract.GongMarshallField(stage, "HasCurvedVCutout"))
	}
	if clockabstract.VCutoutHalfAngleDeg != clockabstractOther.VCutoutHalfAngleDeg {
		diffs = append(diffs, clockabstract.GongMarshallField(stage, "VCutoutHalfAngleDeg"))
	}
	if clockabstract.VCutoutConvexity != clockabstractOther.VCutoutConvexity {
		diffs = append(diffs, clockabstract.GongMarshallField(stage, "VCutoutConvexity"))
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
	case *ClockAbstract:
		if inst != nil {
			return stage.ClockAbstracts_reference[inst]
		}
	default:
		_ = inst
	}
	return nil
}

func (stage *Stage) __gong__lookupInstance(v any) any {
	switch ref := v.(type) { // insertion point for instance lookup
	case *ClockAbstract:
		if ref != nil {
			if inst, ok := stage.ClockAbstracts_instance[ref]; ok {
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
