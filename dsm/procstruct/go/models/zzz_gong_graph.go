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
func (datacorrespondence *DataCorrespondence) GongIsStaged(stage *Stage) bool {
	_, ok := stage.DataCorrespondences[datacorrespondence]
	return ok
}

func (datacorrespondenceshape *DataCorrespondenceShape) GongIsStaged(stage *Stage) bool {
	_, ok := stage.DataCorrespondenceShapes[datacorrespondenceshape]
	return ok
}

func (diagramprocstruct *DiagramProcstruct) GongIsStaged(stage *Stage) bool {
	_, ok := stage.DiagramProcstructs[diagramprocstruct]
	return ok
}

func (library *Library) GongIsStaged(stage *Stage) bool {
	_, ok := stage.Librarys[library]
	return ok
}

func (resourceallocation *ResourceAllocation) GongIsStaged(stage *Stage) bool {
	_, ok := stage.ResourceAllocations[resourceallocation]
	return ok
}

func (resourceallocationshape *ResourceAllocationShape) GongIsStaged(stage *Stage) bool {
	_, ok := stage.ResourceAllocationShapes[resourceallocationshape]
	return ok
}

// StageBranch is the Stage method that stages instance and applies StageBranch recursively.
func (stage *Stage) StageBranch(instance GongstructIF) {
	if instance != nil {
		instance.GongStageBranch(stage)
	}
}

// insertion point for stage branch per struct
func (datacorrespondence *DataCorrespondence) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(datacorrespondence) {
		return
	}

	datacorrespondence.Stage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

}

func (datacorrespondenceshape *DataCorrespondenceShape) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(datacorrespondenceshape) {
		return
	}

	datacorrespondenceshape.Stage(stage)

	//insertion point for the staging of instances referenced by pointers
	if datacorrespondenceshape.DataCorrespondence != nil {
		stage.StageBranch(datacorrespondenceshape.DataCorrespondence)
	}

	//insertion point for the staging of instances referenced by slice of pointers

}

func (diagramprocstruct *DiagramProcstruct) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(diagramprocstruct) {
		return
	}

	diagramprocstruct.Stage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _resourceallocation := range diagramprocstruct.ResourceAllocations {
		stage.StageBranch(_resourceallocation)
	}
	for _, _resourceallocationshape := range diagramprocstruct.ResourceAllocation_Shapes {
		stage.StageBranch(_resourceallocationshape)
	}
	for _, _datacorrespondence := range diagramprocstruct.DataCorrespondences {
		stage.StageBranch(_datacorrespondence)
	}
	for _, _datacorrespondenceshape := range diagramprocstruct.DataCorrespondence_Shapes {
		stage.StageBranch(_datacorrespondenceshape)
	}

}

func (library *Library) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(library) {
		return
	}

	library.Stage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _library := range library.SubLibraries {
		stage.StageBranch(_library)
	}
	for _, _resourceallocation := range library.ResourceAllocations {
		stage.StageBranch(_resourceallocation)
	}
	for _, _datacorrespondence := range library.DataCorrespondences {
		stage.StageBranch(_datacorrespondence)
	}
	for _, _diagramprocstruct := range library.Diagrams {
		stage.StageBranch(_diagramprocstruct)
	}
	for _, _library := range library.SubLibrariesWhoseNodeIsExpanded {
		stage.StageBranch(_library)
	}
	for _, _resourceallocation := range library.ResourceAllocationsWhoseNodeIsExpanded {
		stage.StageBranch(_resourceallocation)
	}
	for _, _datacorrespondence := range library.DataCorrespondencesWhoseNodeIsExpanded {
		stage.StageBranch(_datacorrespondence)
	}
	for _, _diagramprocstruct := range library.DiagramsWhoseNodeIsExpanded {
		stage.StageBranch(_diagramprocstruct)
	}

}

func (resourceallocation *ResourceAllocation) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(resourceallocation) {
		return
	}

	resourceallocation.Stage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

}

func (resourceallocationshape *ResourceAllocationShape) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(resourceallocationshape) {
		return
	}

	resourceallocationshape.Stage(stage)

	//insertion point for the staging of instances referenced by pointers
	if resourceallocationshape.ResourceAllocation != nil {
		stage.StageBranch(resourceallocationshape.ResourceAllocation)
	}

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
	case *DataCorrespondence:
		toT := GongCopyBranchDataCorrespondence(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *DataCorrespondenceShape:
		toT := GongCopyBranchDataCorrespondenceShape(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *DiagramProcstruct:
		toT := GongCopyBranchDiagramProcstruct(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *Library:
		toT := GongCopyBranchLibrary(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *ResourceAllocation:
		toT := GongCopyBranchResourceAllocation(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *ResourceAllocationShape:
		toT := GongCopyBranchResourceAllocationShape(mapOrigCopy, fromT)
		return any(toT).(*Type)

	default:
		_ = fromT // to espace compilation issue when model is empty
	}
	return
}

// insertion point for stage branch per struct
func GongCopyBranchDataCorrespondence(mapOrigCopy map[any]any, datacorrespondenceFrom *DataCorrespondence) (datacorrespondenceTo *DataCorrespondence) {
	var alreadyCopied bool
	datacorrespondenceTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, datacorrespondenceFrom)
	if alreadyCopied {
		return
	}
	datacorrespondenceFrom.GongCopyBasicFields(datacorrespondenceTo)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

	return
}

func GongCopyBranchDataCorrespondenceShape(mapOrigCopy map[any]any, datacorrespondenceshapeFrom *DataCorrespondenceShape) (datacorrespondenceshapeTo *DataCorrespondenceShape) {
	var alreadyCopied bool
	datacorrespondenceshapeTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, datacorrespondenceshapeFrom)
	if alreadyCopied {
		return
	}
	datacorrespondenceshapeFrom.GongCopyBasicFields(datacorrespondenceshapeTo)

	//insertion point for the staging of instances referenced by pointers
	if datacorrespondenceshapeFrom.DataCorrespondence != nil {
		datacorrespondenceshapeTo.DataCorrespondence = GongCopyBranchDataCorrespondence(mapOrigCopy, datacorrespondenceshapeFrom.DataCorrespondence)
	}

	//insertion point for the staging of instances referenced by slice of pointers

	return
}

func GongCopyBranchDiagramProcstruct(mapOrigCopy map[any]any, diagramprocstructFrom *DiagramProcstruct) (diagramprocstructTo *DiagramProcstruct) {
	var alreadyCopied bool
	diagramprocstructTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, diagramprocstructFrom)
	if alreadyCopied {
		return
	}
	diagramprocstructFrom.GongCopyBasicFields(diagramprocstructTo)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _resourceallocation := range diagramprocstructFrom.ResourceAllocations {
		diagramprocstructTo.ResourceAllocations = append(diagramprocstructTo.ResourceAllocations, GongCopyBranchResourceAllocation(mapOrigCopy, _resourceallocation))
	}
	for _, _resourceallocationshape := range diagramprocstructFrom.ResourceAllocation_Shapes {
		diagramprocstructTo.ResourceAllocation_Shapes = append(diagramprocstructTo.ResourceAllocation_Shapes, GongCopyBranchResourceAllocationShape(mapOrigCopy, _resourceallocationshape))
	}
	for _, _datacorrespondence := range diagramprocstructFrom.DataCorrespondences {
		diagramprocstructTo.DataCorrespondences = append(diagramprocstructTo.DataCorrespondences, GongCopyBranchDataCorrespondence(mapOrigCopy, _datacorrespondence))
	}
	for _, _datacorrespondenceshape := range diagramprocstructFrom.DataCorrespondence_Shapes {
		diagramprocstructTo.DataCorrespondence_Shapes = append(diagramprocstructTo.DataCorrespondence_Shapes, GongCopyBranchDataCorrespondenceShape(mapOrigCopy, _datacorrespondenceshape))
	}

	return
}

func GongCopyBranchLibrary(mapOrigCopy map[any]any, libraryFrom *Library) (libraryTo *Library) {
	var alreadyCopied bool
	libraryTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, libraryFrom)
	if alreadyCopied {
		return
	}
	libraryFrom.GongCopyBasicFields(libraryTo)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _library := range libraryFrom.SubLibraries {
		libraryTo.SubLibraries = append(libraryTo.SubLibraries, GongCopyBranchLibrary(mapOrigCopy, _library))
	}
	for _, _resourceallocation := range libraryFrom.ResourceAllocations {
		libraryTo.ResourceAllocations = append(libraryTo.ResourceAllocations, GongCopyBranchResourceAllocation(mapOrigCopy, _resourceallocation))
	}
	for _, _datacorrespondence := range libraryFrom.DataCorrespondences {
		libraryTo.DataCorrespondences = append(libraryTo.DataCorrespondences, GongCopyBranchDataCorrespondence(mapOrigCopy, _datacorrespondence))
	}
	for _, _diagramprocstruct := range libraryFrom.Diagrams {
		libraryTo.Diagrams = append(libraryTo.Diagrams, GongCopyBranchDiagramProcstruct(mapOrigCopy, _diagramprocstruct))
	}
	for _, _library := range libraryFrom.SubLibrariesWhoseNodeIsExpanded {
		libraryTo.SubLibrariesWhoseNodeIsExpanded = append(libraryTo.SubLibrariesWhoseNodeIsExpanded, GongCopyBranchLibrary(mapOrigCopy, _library))
	}
	for _, _resourceallocation := range libraryFrom.ResourceAllocationsWhoseNodeIsExpanded {
		libraryTo.ResourceAllocationsWhoseNodeIsExpanded = append(libraryTo.ResourceAllocationsWhoseNodeIsExpanded, GongCopyBranchResourceAllocation(mapOrigCopy, _resourceallocation))
	}
	for _, _datacorrespondence := range libraryFrom.DataCorrespondencesWhoseNodeIsExpanded {
		libraryTo.DataCorrespondencesWhoseNodeIsExpanded = append(libraryTo.DataCorrespondencesWhoseNodeIsExpanded, GongCopyBranchDataCorrespondence(mapOrigCopy, _datacorrespondence))
	}
	for _, _diagramprocstruct := range libraryFrom.DiagramsWhoseNodeIsExpanded {
		libraryTo.DiagramsWhoseNodeIsExpanded = append(libraryTo.DiagramsWhoseNodeIsExpanded, GongCopyBranchDiagramProcstruct(mapOrigCopy, _diagramprocstruct))
	}

	return
}

func GongCopyBranchResourceAllocation(mapOrigCopy map[any]any, resourceallocationFrom *ResourceAllocation) (resourceallocationTo *ResourceAllocation) {
	var alreadyCopied bool
	resourceallocationTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, resourceallocationFrom)
	if alreadyCopied {
		return
	}
	resourceallocationFrom.GongCopyBasicFields(resourceallocationTo)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

	return
}

func GongCopyBranchResourceAllocationShape(mapOrigCopy map[any]any, resourceallocationshapeFrom *ResourceAllocationShape) (resourceallocationshapeTo *ResourceAllocationShape) {
	var alreadyCopied bool
	resourceallocationshapeTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, resourceallocationshapeFrom)
	if alreadyCopied {
		return
	}
	resourceallocationshapeFrom.GongCopyBasicFields(resourceallocationshapeTo)

	//insertion point for the staging of instances referenced by pointers
	if resourceallocationshapeFrom.ResourceAllocation != nil {
		resourceallocationshapeTo.ResourceAllocation = GongCopyBranchResourceAllocation(mapOrigCopy, resourceallocationshapeFrom.ResourceAllocation)
	}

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
func (datacorrespondence *DataCorrespondence) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(datacorrespondence) {
		return
	}

	datacorrespondence.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

}

func (datacorrespondenceshape *DataCorrespondenceShape) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(datacorrespondenceshape) {
		return
	}

	datacorrespondenceshape.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers
	if datacorrespondenceshape.DataCorrespondence != nil {
		stage.UnstageBranch(datacorrespondenceshape.DataCorrespondence)
	}

	//insertion point for the staging of instances referenced by slice of pointers

}

func (diagramprocstruct *DiagramProcstruct) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(diagramprocstruct) {
		return
	}

	diagramprocstruct.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _resourceallocation := range diagramprocstruct.ResourceAllocations {
		stage.UnstageBranch(_resourceallocation)
	}
	for _, _resourceallocationshape := range diagramprocstruct.ResourceAllocation_Shapes {
		stage.UnstageBranch(_resourceallocationshape)
	}
	for _, _datacorrespondence := range diagramprocstruct.DataCorrespondences {
		stage.UnstageBranch(_datacorrespondence)
	}
	for _, _datacorrespondenceshape := range diagramprocstruct.DataCorrespondence_Shapes {
		stage.UnstageBranch(_datacorrespondenceshape)
	}

}

func (library *Library) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(library) {
		return
	}

	library.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _library := range library.SubLibraries {
		stage.UnstageBranch(_library)
	}
	for _, _resourceallocation := range library.ResourceAllocations {
		stage.UnstageBranch(_resourceallocation)
	}
	for _, _datacorrespondence := range library.DataCorrespondences {
		stage.UnstageBranch(_datacorrespondence)
	}
	for _, _diagramprocstruct := range library.Diagrams {
		stage.UnstageBranch(_diagramprocstruct)
	}
	for _, _library := range library.SubLibrariesWhoseNodeIsExpanded {
		stage.UnstageBranch(_library)
	}
	for _, _resourceallocation := range library.ResourceAllocationsWhoseNodeIsExpanded {
		stage.UnstageBranch(_resourceallocation)
	}
	for _, _datacorrespondence := range library.DataCorrespondencesWhoseNodeIsExpanded {
		stage.UnstageBranch(_datacorrespondence)
	}
	for _, _diagramprocstruct := range library.DiagramsWhoseNodeIsExpanded {
		stage.UnstageBranch(_diagramprocstruct)
	}

}

func (resourceallocation *ResourceAllocation) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(resourceallocation) {
		return
	}

	resourceallocation.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

}

func (resourceallocationshape *ResourceAllocationShape) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(resourceallocationshape) {
		return
	}

	resourceallocationshape.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers
	if resourceallocationshape.ResourceAllocation != nil {
		stage.UnstageBranch(resourceallocationshape.ResourceAllocation)
	}

	//insertion point for the staging of instances referenced by slice of pointers

}

// insertion point for pointer reconstruction from references
func (reference *DataCorrespondence) GongReconstructPointersFromReferences(stage *Stage, instance *DataCorrespondence) {
	// insertion point for pointers field
	// insertion point for slice of pointers field
}

func (reference *DataCorrespondenceShape) GongReconstructPointersFromReferences(stage *Stage, instance *DataCorrespondenceShape) {
	// insertion point for pointers field
	__gong__reconstructPointer(&reference.DataCorrespondence, stage.DataCorrespondences_reference, instance.DataCorrespondence)
	// insertion point for slice of pointers field
}

func (reference *DiagramProcstruct) GongReconstructPointersFromReferences(stage *Stage, instance *DiagramProcstruct) {
	// insertion point for pointers field
	// insertion point for slice of pointers field
	__gong__reconstructSliceOfPointersFromReferences(&reference.ResourceAllocations, stage.ResourceAllocations_reference, instance.ResourceAllocations)
	__gong__reconstructSliceOfPointersFromReferences(&reference.ResourceAllocation_Shapes, stage.ResourceAllocationShapes_reference, instance.ResourceAllocation_Shapes)
	__gong__reconstructSliceOfPointersFromReferences(&reference.DataCorrespondences, stage.DataCorrespondences_reference, instance.DataCorrespondences)
	__gong__reconstructSliceOfPointersFromReferences(&reference.DataCorrespondence_Shapes, stage.DataCorrespondenceShapes_reference, instance.DataCorrespondence_Shapes)
}

func (reference *Library) GongReconstructPointersFromReferences(stage *Stage, instance *Library) {
	// insertion point for pointers field
	// insertion point for slice of pointers field
	__gong__reconstructSliceOfPointersFromReferences(&reference.SubLibraries, stage.Librarys_reference, instance.SubLibraries)
	__gong__reconstructSliceOfPointersFromReferences(&reference.ResourceAllocations, stage.ResourceAllocations_reference, instance.ResourceAllocations)
	__gong__reconstructSliceOfPointersFromReferences(&reference.DataCorrespondences, stage.DataCorrespondences_reference, instance.DataCorrespondences)
	__gong__reconstructSliceOfPointersFromReferences(&reference.Diagrams, stage.DiagramProcstructs_reference, instance.Diagrams)
	__gong__reconstructSliceOfPointersFromReferences(&reference.SubLibrariesWhoseNodeIsExpanded, stage.Librarys_reference, instance.SubLibrariesWhoseNodeIsExpanded)
	__gong__reconstructSliceOfPointersFromReferences(&reference.ResourceAllocationsWhoseNodeIsExpanded, stage.ResourceAllocations_reference, instance.ResourceAllocationsWhoseNodeIsExpanded)
	__gong__reconstructSliceOfPointersFromReferences(&reference.DataCorrespondencesWhoseNodeIsExpanded, stage.DataCorrespondences_reference, instance.DataCorrespondencesWhoseNodeIsExpanded)
	__gong__reconstructSliceOfPointersFromReferences(&reference.DiagramsWhoseNodeIsExpanded, stage.DiagramProcstructs_reference, instance.DiagramsWhoseNodeIsExpanded)
}

func (reference *ResourceAllocation) GongReconstructPointersFromReferences(stage *Stage, instance *ResourceAllocation) {
	// insertion point for pointers field
	// insertion point for slice of pointers field
}

func (reference *ResourceAllocationShape) GongReconstructPointersFromReferences(stage *Stage, instance *ResourceAllocationShape) {
	// insertion point for pointers field
	__gong__reconstructPointer(&reference.ResourceAllocation, stage.ResourceAllocations_reference, instance.ResourceAllocation)
	// insertion point for slice of pointers field
}

// insertion point for pointer reconstruction from instances
func (reference *DataCorrespondence) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	// insertion point for slice of pointers fields
}

func (reference *DataCorrespondenceShape) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	__gong__reconstructPointerFromInstance(&reference.DataCorrespondence, stage.DataCorrespondences_instance)
	// insertion point for slice of pointers fields
}

func (reference *DiagramProcstruct) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	// insertion point for slice of pointers fields
	__gong__reconstructSliceOfPointersFromInstances(&reference.ResourceAllocations, stage.ResourceAllocations_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.ResourceAllocation_Shapes, stage.ResourceAllocationShapes_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.DataCorrespondences, stage.DataCorrespondences_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.DataCorrespondence_Shapes, stage.DataCorrespondenceShapes_instance)
}

func (reference *Library) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	// insertion point for slice of pointers fields
	__gong__reconstructSliceOfPointersFromInstances(&reference.SubLibraries, stage.Librarys_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.ResourceAllocations, stage.ResourceAllocations_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.DataCorrespondences, stage.DataCorrespondences_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.Diagrams, stage.DiagramProcstructs_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.SubLibrariesWhoseNodeIsExpanded, stage.Librarys_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.ResourceAllocationsWhoseNodeIsExpanded, stage.ResourceAllocations_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.DataCorrespondencesWhoseNodeIsExpanded, stage.DataCorrespondences_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.DiagramsWhoseNodeIsExpanded, stage.DiagramProcstructs_instance)
}

func (reference *ResourceAllocation) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	// insertion point for slice of pointers fields
}

func (reference *ResourceAllocationShape) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	__gong__reconstructPointerFromInstance(&reference.ResourceAllocation, stage.ResourceAllocations_instance)
	// insertion point for slice of pointers fields
}

// insertion point for diff per struct
// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (datacorrespondence *DataCorrespondence) GongDiff(stage *Stage, datacorrespondenceOther *DataCorrespondence) (diffs []string) {
	// insertion point for field diffs
	if datacorrespondence.Name != datacorrespondenceOther.Name {
		diffs = append(diffs, datacorrespondence.GongMarshallField(stage, "Name"))
	}
	if datacorrespondence.MappingKind != datacorrespondenceOther.MappingKind {
		diffs = append(diffs, datacorrespondence.GongMarshallField(stage, "MappingKind"))
	}
	if datacorrespondence.TransformationRule != datacorrespondenceOther.TransformationRule {
		diffs = append(diffs, datacorrespondence.GongMarshallField(stage, "TransformationRule"))
	}
	if datacorrespondence.ComputedPrefix != datacorrespondenceOther.ComputedPrefix {
		diffs = append(diffs, datacorrespondence.GongMarshallField(stage, "ComputedPrefix"))
	}
	if datacorrespondence.IsExpanded != datacorrespondenceOther.IsExpanded {
		diffs = append(diffs, datacorrespondence.GongMarshallField(stage, "IsExpanded"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (datacorrespondenceshape *DataCorrespondenceShape) GongDiff(stage *Stage, datacorrespondenceshapeOther *DataCorrespondenceShape) (diffs []string) {
	// insertion point for field diffs
	if datacorrespondenceshape.Name != datacorrespondenceshapeOther.Name {
		diffs = append(diffs, datacorrespondenceshape.GongMarshallField(stage, "Name"))
	}
	if datacorrespondenceshape.DataCorrespondence != datacorrespondenceshapeOther.DataCorrespondence {
		diffs = append(diffs, datacorrespondenceshape.GongMarshallField(stage, "DataCorrespondence"))
	}
	if datacorrespondenceshape.X != datacorrespondenceshapeOther.X {
		diffs = append(diffs, datacorrespondenceshape.GongMarshallField(stage, "X"))
	}
	if datacorrespondenceshape.Y != datacorrespondenceshapeOther.Y {
		diffs = append(diffs, datacorrespondenceshape.GongMarshallField(stage, "Y"))
	}
	if datacorrespondenceshape.Width != datacorrespondenceshapeOther.Width {
		diffs = append(diffs, datacorrespondenceshape.GongMarshallField(stage, "Width"))
	}
	if datacorrespondenceshape.Height != datacorrespondenceshapeOther.Height {
		diffs = append(diffs, datacorrespondenceshape.GongMarshallField(stage, "Height"))
	}
	if datacorrespondenceshape.IsHidden != datacorrespondenceshapeOther.IsHidden {
		diffs = append(diffs, datacorrespondenceshape.GongMarshallField(stage, "IsHidden"))
	}
	if datacorrespondenceshape.IsPresentationOverridden != datacorrespondenceshapeOther.IsPresentationOverridden {
		diffs = append(diffs, datacorrespondenceshape.GongMarshallField(stage, "IsPresentationOverridden"))
	}
	if datacorrespondenceshape.Color != datacorrespondenceshapeOther.Color {
		diffs = append(diffs, datacorrespondenceshape.GongMarshallField(stage, "Color"))
	}
	if datacorrespondenceshape.FillOpacity != datacorrespondenceshapeOther.FillOpacity {
		diffs = append(diffs, datacorrespondenceshape.GongMarshallField(stage, "FillOpacity"))
	}
	if datacorrespondenceshape.Stroke != datacorrespondenceshapeOther.Stroke {
		diffs = append(diffs, datacorrespondenceshape.GongMarshallField(stage, "Stroke"))
	}
	if datacorrespondenceshape.StrokeWidth != datacorrespondenceshapeOther.StrokeWidth {
		diffs = append(diffs, datacorrespondenceshape.GongMarshallField(stage, "StrokeWidth"))
	}
	if datacorrespondenceshape.StrokeOpacity != datacorrespondenceshapeOther.StrokeOpacity {
		diffs = append(diffs, datacorrespondenceshape.GongMarshallField(stage, "StrokeOpacity"))
	}
	if datacorrespondenceshape.StrokeDashArray != datacorrespondenceshapeOther.StrokeDashArray {
		diffs = append(diffs, datacorrespondenceshape.GongMarshallField(stage, "StrokeDashArray"))
	}
	if datacorrespondenceshape.RX != datacorrespondenceshapeOther.RX {
		diffs = append(diffs, datacorrespondenceshape.GongMarshallField(stage, "RX"))
	}
	if datacorrespondenceshape.FontSize != datacorrespondenceshapeOther.FontSize {
		diffs = append(diffs, datacorrespondenceshape.GongMarshallField(stage, "FontSize"))
	}
	if datacorrespondenceshape.FontWeight != datacorrespondenceshapeOther.FontWeight {
		diffs = append(diffs, datacorrespondenceshape.GongMarshallField(stage, "FontWeight"))
	}
	if datacorrespondenceshape.FontColor != datacorrespondenceshapeOther.FontColor {
		diffs = append(diffs, datacorrespondenceshape.GongMarshallField(stage, "FontColor"))
	}
	if datacorrespondenceshape.IsLayoutDirectionDifferent != datacorrespondenceshapeOther.IsLayoutDirectionDifferent {
		diffs = append(diffs, datacorrespondenceshape.GongMarshallField(stage, "IsLayoutDirectionDifferent"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (diagramprocstruct *DiagramProcstruct) GongDiff(stage *Stage, diagramprocstructOther *DiagramProcstruct) (diffs []string) {
	// insertion point for field diffs
	if diagramprocstruct.Name != diagramprocstructOther.Name {
		diffs = append(diffs, diagramprocstruct.GongMarshallField(stage, "Name"))
	}
	if diagramprocstruct.Description != diagramprocstructOther.Description {
		diffs = append(diffs, diagramprocstruct.GongMarshallField(stage, "Description"))
	}
	if diagramprocstruct.ComputedPrefix != diagramprocstructOther.ComputedPrefix {
		diffs = append(diffs, diagramprocstruct.GongMarshallField(stage, "ComputedPrefix"))
	}
	if diagramprocstruct.IsExpanded != diagramprocstructOther.IsExpanded {
		diffs = append(diffs, diagramprocstruct.GongMarshallField(stage, "IsExpanded"))
	}
	if diagramprocstruct.IsChecked != diagramprocstructOther.IsChecked {
		diffs = append(diffs, diagramprocstruct.GongMarshallField(stage, "IsChecked"))
	}
	if diagramprocstruct.IsEditable_ != diagramprocstructOther.IsEditable_ {
		diffs = append(diffs, diagramprocstruct.GongMarshallField(stage, "IsEditable_"))
	}
	if diagramprocstruct.IsShowPrefix != diagramprocstructOther.IsShowPrefix {
		diffs = append(diffs, diagramprocstruct.GongMarshallField(stage, "IsShowPrefix"))
	}
	if diagramprocstruct.IsInAutoLayoutMode != diagramprocstructOther.IsInAutoLayoutMode {
		diffs = append(diffs, diagramprocstruct.GongMarshallField(stage, "IsInAutoLayoutMode"))
	}
	if diagramprocstruct.Width != diagramprocstructOther.Width {
		diffs = append(diffs, diagramprocstruct.GongMarshallField(stage, "Width"))
	}
	if diagramprocstruct.Height != diagramprocstructOther.Height {
		diffs = append(diffs, diagramprocstruct.GongMarshallField(stage, "Height"))
	}
	if diagramprocstruct.DefaultBoxWidth != diagramprocstructOther.DefaultBoxWidth {
		diffs = append(diffs, diagramprocstruct.GongMarshallField(stage, "DefaultBoxWidth"))
	}
	if diagramprocstruct.DefaultBoxHeigth != diagramprocstructOther.DefaultBoxHeigth {
		diffs = append(diffs, diagramprocstruct.GongMarshallField(stage, "DefaultBoxHeigth"))
	}
	if ops := __gong__diffSliceOfPointers(stage, diagramprocstruct, "ResourceAllocations", diagramprocstructOther.ResourceAllocations, diagramprocstruct.ResourceAllocations); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, diagramprocstruct, "ResourceAllocation_Shapes", diagramprocstructOther.ResourceAllocation_Shapes, diagramprocstruct.ResourceAllocation_Shapes); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, diagramprocstruct, "DataCorrespondences", diagramprocstructOther.DataCorrespondences, diagramprocstruct.DataCorrespondences); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, diagramprocstruct, "DataCorrespondence_Shapes", diagramprocstructOther.DataCorrespondence_Shapes, diagramprocstruct.DataCorrespondence_Shapes); ops != "" {
		diffs = append(diffs, ops)
	}
	if diagramprocstruct.IsResourceAllocationsNodeExpanded != diagramprocstructOther.IsResourceAllocationsNodeExpanded {
		diffs = append(diffs, diagramprocstruct.GongMarshallField(stage, "IsResourceAllocationsNodeExpanded"))
	}
	if diagramprocstruct.IsDataCorrespondencesNodeExpanded != diagramprocstructOther.IsDataCorrespondencesNodeExpanded {
		diffs = append(diffs, diagramprocstruct.GongMarshallField(stage, "IsDataCorrespondencesNodeExpanded"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (library *Library) GongDiff(stage *Stage, libraryOther *Library) (diffs []string) {
	// insertion point for field diffs
	if library.Name != libraryOther.Name {
		diffs = append(diffs, library.GongMarshallField(stage, "Name"))
	}
	if library.Description != libraryOther.Description {
		diffs = append(diffs, library.GongMarshallField(stage, "Description"))
	}
	if library.ComputedPrefix != libraryOther.ComputedPrefix {
		diffs = append(diffs, library.GongMarshallField(stage, "ComputedPrefix"))
	}
	if library.IsExpanded != libraryOther.IsExpanded {
		diffs = append(diffs, library.GongMarshallField(stage, "IsExpanded"))
	}
	if ops := __gong__diffSliceOfPointers(stage, library, "SubLibraries", libraryOther.SubLibraries, library.SubLibraries); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, library, "ResourceAllocations", libraryOther.ResourceAllocations, library.ResourceAllocations); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, library, "DataCorrespondences", libraryOther.DataCorrespondences, library.DataCorrespondences); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, library, "Diagrams", libraryOther.Diagrams, library.Diagrams); ops != "" {
		diffs = append(diffs, ops)
	}
	if library.IsRootLibrary != libraryOther.IsRootLibrary {
		diffs = append(diffs, library.GongMarshallField(stage, "IsRootLibrary"))
	}
	if library.NbPixPerCharacter != libraryOther.NbPixPerCharacter {
		diffs = append(diffs, library.GongMarshallField(stage, "NbPixPerCharacter"))
	}
	if library.LogoSVGFile != libraryOther.LogoSVGFile {
		diffs = append(diffs, library.GongMarshallField(stage, "LogoSVGFile"))
	}
	if library.IsSubLibrariesNodeExpanded != libraryOther.IsSubLibrariesNodeExpanded {
		diffs = append(diffs, library.GongMarshallField(stage, "IsSubLibrariesNodeExpanded"))
	}
	if ops := __gong__diffSliceOfPointers(stage, library, "SubLibrariesWhoseNodeIsExpanded", libraryOther.SubLibrariesWhoseNodeIsExpanded, library.SubLibrariesWhoseNodeIsExpanded); ops != "" {
		diffs = append(diffs, ops)
	}
	if library.IsResourceAllocationsNodeExpanded != libraryOther.IsResourceAllocationsNodeExpanded {
		diffs = append(diffs, library.GongMarshallField(stage, "IsResourceAllocationsNodeExpanded"))
	}
	if ops := __gong__diffSliceOfPointers(stage, library, "ResourceAllocationsWhoseNodeIsExpanded", libraryOther.ResourceAllocationsWhoseNodeIsExpanded, library.ResourceAllocationsWhoseNodeIsExpanded); ops != "" {
		diffs = append(diffs, ops)
	}
	if library.IsDataCorrespondencesNodeExpanded != libraryOther.IsDataCorrespondencesNodeExpanded {
		diffs = append(diffs, library.GongMarshallField(stage, "IsDataCorrespondencesNodeExpanded"))
	}
	if ops := __gong__diffSliceOfPointers(stage, library, "DataCorrespondencesWhoseNodeIsExpanded", libraryOther.DataCorrespondencesWhoseNodeIsExpanded, library.DataCorrespondencesWhoseNodeIsExpanded); ops != "" {
		diffs = append(diffs, ops)
	}
	if library.IsDiagramsNodeExpanded != libraryOther.IsDiagramsNodeExpanded {
		diffs = append(diffs, library.GongMarshallField(stage, "IsDiagramsNodeExpanded"))
	}
	if ops := __gong__diffSliceOfPointers(stage, library, "DiagramsWhoseNodeIsExpanded", libraryOther.DiagramsWhoseNodeIsExpanded, library.DiagramsWhoseNodeIsExpanded); ops != "" {
		diffs = append(diffs, ops)
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (resourceallocation *ResourceAllocation) GongDiff(stage *Stage, resourceallocationOther *ResourceAllocation) (diffs []string) {
	// insertion point for field diffs
	if resourceallocation.Name != resourceallocationOther.Name {
		diffs = append(diffs, resourceallocation.GongMarshallField(stage, "Name"))
	}
	if resourceallocation.Role != resourceallocationOther.Role {
		diffs = append(diffs, resourceallocation.GongMarshallField(stage, "Role"))
	}
	if resourceallocation.Rationale != resourceallocationOther.Rationale {
		diffs = append(diffs, resourceallocation.GongMarshallField(stage, "Rationale"))
	}
	if resourceallocation.ComputedPrefix != resourceallocationOther.ComputedPrefix {
		diffs = append(diffs, resourceallocation.GongMarshallField(stage, "ComputedPrefix"))
	}
	if resourceallocation.IsExpanded != resourceallocationOther.IsExpanded {
		diffs = append(diffs, resourceallocation.GongMarshallField(stage, "IsExpanded"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (resourceallocationshape *ResourceAllocationShape) GongDiff(stage *Stage, resourceallocationshapeOther *ResourceAllocationShape) (diffs []string) {
	// insertion point for field diffs
	if resourceallocationshape.Name != resourceallocationshapeOther.Name {
		diffs = append(diffs, resourceallocationshape.GongMarshallField(stage, "Name"))
	}
	if resourceallocationshape.ResourceAllocation != resourceallocationshapeOther.ResourceAllocation {
		diffs = append(diffs, resourceallocationshape.GongMarshallField(stage, "ResourceAllocation"))
	}
	if resourceallocationshape.X != resourceallocationshapeOther.X {
		diffs = append(diffs, resourceallocationshape.GongMarshallField(stage, "X"))
	}
	if resourceallocationshape.Y != resourceallocationshapeOther.Y {
		diffs = append(diffs, resourceallocationshape.GongMarshallField(stage, "Y"))
	}
	if resourceallocationshape.Width != resourceallocationshapeOther.Width {
		diffs = append(diffs, resourceallocationshape.GongMarshallField(stage, "Width"))
	}
	if resourceallocationshape.Height != resourceallocationshapeOther.Height {
		diffs = append(diffs, resourceallocationshape.GongMarshallField(stage, "Height"))
	}
	if resourceallocationshape.IsHidden != resourceallocationshapeOther.IsHidden {
		diffs = append(diffs, resourceallocationshape.GongMarshallField(stage, "IsHidden"))
	}
	if resourceallocationshape.IsPresentationOverridden != resourceallocationshapeOther.IsPresentationOverridden {
		diffs = append(diffs, resourceallocationshape.GongMarshallField(stage, "IsPresentationOverridden"))
	}
	if resourceallocationshape.Color != resourceallocationshapeOther.Color {
		diffs = append(diffs, resourceallocationshape.GongMarshallField(stage, "Color"))
	}
	if resourceallocationshape.FillOpacity != resourceallocationshapeOther.FillOpacity {
		diffs = append(diffs, resourceallocationshape.GongMarshallField(stage, "FillOpacity"))
	}
	if resourceallocationshape.Stroke != resourceallocationshapeOther.Stroke {
		diffs = append(diffs, resourceallocationshape.GongMarshallField(stage, "Stroke"))
	}
	if resourceallocationshape.StrokeWidth != resourceallocationshapeOther.StrokeWidth {
		diffs = append(diffs, resourceallocationshape.GongMarshallField(stage, "StrokeWidth"))
	}
	if resourceallocationshape.StrokeOpacity != resourceallocationshapeOther.StrokeOpacity {
		diffs = append(diffs, resourceallocationshape.GongMarshallField(stage, "StrokeOpacity"))
	}
	if resourceallocationshape.StrokeDashArray != resourceallocationshapeOther.StrokeDashArray {
		diffs = append(diffs, resourceallocationshape.GongMarshallField(stage, "StrokeDashArray"))
	}
	if resourceallocationshape.RX != resourceallocationshapeOther.RX {
		diffs = append(diffs, resourceallocationshape.GongMarshallField(stage, "RX"))
	}
	if resourceallocationshape.FontSize != resourceallocationshapeOther.FontSize {
		diffs = append(diffs, resourceallocationshape.GongMarshallField(stage, "FontSize"))
	}
	if resourceallocationshape.FontWeight != resourceallocationshapeOther.FontWeight {
		diffs = append(diffs, resourceallocationshape.GongMarshallField(stage, "FontWeight"))
	}
	if resourceallocationshape.FontColor != resourceallocationshapeOther.FontColor {
		diffs = append(diffs, resourceallocationshape.GongMarshallField(stage, "FontColor"))
	}
	if resourceallocationshape.IsLayoutDirectionDifferent != resourceallocationshapeOther.IsLayoutDirectionDifferent {
		diffs = append(diffs, resourceallocationshape.GongMarshallField(stage, "IsLayoutDirectionDifferent"))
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
	case *DataCorrespondence:
		if inst != nil {
			return stage.DataCorrespondences_reference[inst]
		}
	case *DataCorrespondenceShape:
		if inst != nil {
			return stage.DataCorrespondenceShapes_reference[inst]
		}
	case *DiagramProcstruct:
		if inst != nil {
			return stage.DiagramProcstructs_reference[inst]
		}
	case *Library:
		if inst != nil {
			return stage.Librarys_reference[inst]
		}
	case *ResourceAllocation:
		if inst != nil {
			return stage.ResourceAllocations_reference[inst]
		}
	case *ResourceAllocationShape:
		if inst != nil {
			return stage.ResourceAllocationShapes_reference[inst]
		}
	default:
		_ = inst
	}
	return nil
}

func (stage *Stage) __gong__lookupInstance(v any) any {
	switch ref := v.(type) { // insertion point for instance lookup
	case *DataCorrespondence:
		if ref != nil {
			if inst, ok := stage.DataCorrespondences_instance[ref]; ok {
				return inst
			}
		}
	case *DataCorrespondenceShape:
		if ref != nil {
			if inst, ok := stage.DataCorrespondenceShapes_instance[ref]; ok {
				return inst
			}
		}
	case *DiagramProcstruct:
		if ref != nil {
			if inst, ok := stage.DiagramProcstructs_instance[ref]; ok {
				return inst
			}
		}
	case *Library:
		if ref != nil {
			if inst, ok := stage.Librarys_instance[ref]; ok {
				return inst
			}
		}
	case *ResourceAllocation:
		if ref != nil {
			if inst, ok := stage.ResourceAllocations_instance[ref]; ok {
				return inst
			}
		}
	case *ResourceAllocationShape:
		if ref != nil {
			if inst, ok := stage.ResourceAllocationShapes_instance[ref]; ok {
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
