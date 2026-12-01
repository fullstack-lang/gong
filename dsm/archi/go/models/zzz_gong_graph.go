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

func (diagramarchi *DiagramArchi) GongIsStaged(stage *Stage) bool {
	_, ok := stage.DiagramArchis[diagramarchi]
	return ok
}

func (library *Library) GongIsStaged(stage *Stage) bool {
	_, ok := stage.Librarys[library]
	return ok
}

func (processdatashape *ProcessDataShape) GongIsStaged(stage *Stage) bool {
	_, ok := stage.ProcessDataShapes[processdatashape]
	return ok
}

func (processparticipantshape *ProcessParticipantShape) GongIsStaged(stage *Stage) bool {
	_, ok := stage.ProcessParticipantShapes[processparticipantshape]
	return ok
}

func (processresourceshape *ProcessResourceShape) GongIsStaged(stage *Stage) bool {
	_, ok := stage.ProcessResourceShapes[processresourceshape]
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

func (structuredatashape *StructureDataShape) GongIsStaged(stage *Stage) bool {
	_, ok := stage.StructureDataShapes[structuredatashape]
	return ok
}

func (structurepartshape *StructurePartShape) GongIsStaged(stage *Stage) bool {
	_, ok := stage.StructurePartShapes[structurepartshape]
	return ok
}

func (structuresystemshape *StructureSystemShape) GongIsStaged(stage *Stage) bool {
	_, ok := stage.StructureSystemShapes[structuresystemshape]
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

func (diagramarchi *DiagramArchi) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(diagramarchi) {
		return
	}

	diagramarchi.Stage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _resourceallocation := range diagramarchi.ResourceAllocations {
		stage.StageBranch(_resourceallocation)
	}
	for _, _resourceallocationshape := range diagramarchi.ResourceAllocation_Shapes {
		stage.StageBranch(_resourceallocationshape)
	}
	for _, _datacorrespondence := range diagramarchi.DataCorrespondences {
		stage.StageBranch(_datacorrespondence)
	}
	for _, _datacorrespondenceshape := range diagramarchi.DataCorrespondence_Shapes {
		stage.StageBranch(_datacorrespondenceshape)
	}
	for _, _processparticipantshape := range diagramarchi.ProcessParticipant_Shapes {
		stage.StageBranch(_processparticipantshape)
	}
	for _, _processresourceshape := range diagramarchi.ProcessResource_Shapes {
		stage.StageBranch(_processresourceshape)
	}
	for _, _processdatashape := range diagramarchi.ProcessData_Shapes {
		stage.StageBranch(_processdatashape)
	}
	for _, _structuresystemshape := range diagramarchi.StructureSystem_Shapes {
		stage.StageBranch(_structuresystemshape)
	}
	for _, _structurepartshape := range diagramarchi.StructurePart_Shapes {
		stage.StageBranch(_structurepartshape)
	}
	for _, _structuredatashape := range diagramarchi.StructureData_Shapes {
		stage.StageBranch(_structuredatashape)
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
	for _, _diagramarchi := range library.Diagrams {
		stage.StageBranch(_diagramarchi)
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
	for _, _diagramarchi := range library.DiagramsWhoseNodeIsExpanded {
		stage.StageBranch(_diagramarchi)
	}

}

func (processdatashape *ProcessDataShape) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(processdatashape) {
		return
	}

	processdatashape.Stage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

}

func (processparticipantshape *ProcessParticipantShape) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(processparticipantshape) {
		return
	}

	processparticipantshape.Stage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

}

func (processresourceshape *ProcessResourceShape) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(processresourceshape) {
		return
	}

	processresourceshape.Stage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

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

func (structuredatashape *StructureDataShape) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(structuredatashape) {
		return
	}

	structuredatashape.Stage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

}

func (structurepartshape *StructurePartShape) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(structurepartshape) {
		return
	}

	structurepartshape.Stage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

}

func (structuresystemshape *StructureSystemShape) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(structuresystemshape) {
		return
	}

	structuresystemshape.Stage(stage)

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
	case *DataCorrespondence:
		toT := GongCopyBranchDataCorrespondence(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *DataCorrespondenceShape:
		toT := GongCopyBranchDataCorrespondenceShape(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *DiagramArchi:
		toT := GongCopyBranchDiagramArchi(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *Library:
		toT := GongCopyBranchLibrary(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *ProcessDataShape:
		toT := GongCopyBranchProcessDataShape(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *ProcessParticipantShape:
		toT := GongCopyBranchProcessParticipantShape(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *ProcessResourceShape:
		toT := GongCopyBranchProcessResourceShape(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *ResourceAllocation:
		toT := GongCopyBranchResourceAllocation(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *ResourceAllocationShape:
		toT := GongCopyBranchResourceAllocationShape(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *StructureDataShape:
		toT := GongCopyBranchStructureDataShape(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *StructurePartShape:
		toT := GongCopyBranchStructurePartShape(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *StructureSystemShape:
		toT := GongCopyBranchStructureSystemShape(mapOrigCopy, fromT)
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

func GongCopyBranchDiagramArchi(mapOrigCopy map[any]any, diagramarchiFrom *DiagramArchi) (diagramarchiTo *DiagramArchi) {
	var alreadyCopied bool
	diagramarchiTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, diagramarchiFrom)
	if alreadyCopied {
		return
	}
	diagramarchiFrom.GongCopyBasicFields(diagramarchiTo)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _resourceallocation := range diagramarchiFrom.ResourceAllocations {
		diagramarchiTo.ResourceAllocations = append(diagramarchiTo.ResourceAllocations, GongCopyBranchResourceAllocation(mapOrigCopy, _resourceallocation))
	}
	for _, _resourceallocationshape := range diagramarchiFrom.ResourceAllocation_Shapes {
		diagramarchiTo.ResourceAllocation_Shapes = append(diagramarchiTo.ResourceAllocation_Shapes, GongCopyBranchResourceAllocationShape(mapOrigCopy, _resourceallocationshape))
	}
	for _, _datacorrespondence := range diagramarchiFrom.DataCorrespondences {
		diagramarchiTo.DataCorrespondences = append(diagramarchiTo.DataCorrespondences, GongCopyBranchDataCorrespondence(mapOrigCopy, _datacorrespondence))
	}
	for _, _datacorrespondenceshape := range diagramarchiFrom.DataCorrespondence_Shapes {
		diagramarchiTo.DataCorrespondence_Shapes = append(diagramarchiTo.DataCorrespondence_Shapes, GongCopyBranchDataCorrespondenceShape(mapOrigCopy, _datacorrespondenceshape))
	}
	for _, _processparticipantshape := range diagramarchiFrom.ProcessParticipant_Shapes {
		diagramarchiTo.ProcessParticipant_Shapes = append(diagramarchiTo.ProcessParticipant_Shapes, GongCopyBranchProcessParticipantShape(mapOrigCopy, _processparticipantshape))
	}
	for _, _processresourceshape := range diagramarchiFrom.ProcessResource_Shapes {
		diagramarchiTo.ProcessResource_Shapes = append(diagramarchiTo.ProcessResource_Shapes, GongCopyBranchProcessResourceShape(mapOrigCopy, _processresourceshape))
	}
	for _, _processdatashape := range diagramarchiFrom.ProcessData_Shapes {
		diagramarchiTo.ProcessData_Shapes = append(diagramarchiTo.ProcessData_Shapes, GongCopyBranchProcessDataShape(mapOrigCopy, _processdatashape))
	}
	for _, _structuresystemshape := range diagramarchiFrom.StructureSystem_Shapes {
		diagramarchiTo.StructureSystem_Shapes = append(diagramarchiTo.StructureSystem_Shapes, GongCopyBranchStructureSystemShape(mapOrigCopy, _structuresystemshape))
	}
	for _, _structurepartshape := range diagramarchiFrom.StructurePart_Shapes {
		diagramarchiTo.StructurePart_Shapes = append(diagramarchiTo.StructurePart_Shapes, GongCopyBranchStructurePartShape(mapOrigCopy, _structurepartshape))
	}
	for _, _structuredatashape := range diagramarchiFrom.StructureData_Shapes {
		diagramarchiTo.StructureData_Shapes = append(diagramarchiTo.StructureData_Shapes, GongCopyBranchStructureDataShape(mapOrigCopy, _structuredatashape))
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
	for _, _diagramarchi := range libraryFrom.Diagrams {
		libraryTo.Diagrams = append(libraryTo.Diagrams, GongCopyBranchDiagramArchi(mapOrigCopy, _diagramarchi))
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
	for _, _diagramarchi := range libraryFrom.DiagramsWhoseNodeIsExpanded {
		libraryTo.DiagramsWhoseNodeIsExpanded = append(libraryTo.DiagramsWhoseNodeIsExpanded, GongCopyBranchDiagramArchi(mapOrigCopy, _diagramarchi))
	}

	return
}

func GongCopyBranchProcessDataShape(mapOrigCopy map[any]any, processdatashapeFrom *ProcessDataShape) (processdatashapeTo *ProcessDataShape) {
	var alreadyCopied bool
	processdatashapeTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, processdatashapeFrom)
	if alreadyCopied {
		return
	}
	processdatashapeFrom.GongCopyBasicFields(processdatashapeTo)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

	return
}

func GongCopyBranchProcessParticipantShape(mapOrigCopy map[any]any, processparticipantshapeFrom *ProcessParticipantShape) (processparticipantshapeTo *ProcessParticipantShape) {
	var alreadyCopied bool
	processparticipantshapeTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, processparticipantshapeFrom)
	if alreadyCopied {
		return
	}
	processparticipantshapeFrom.GongCopyBasicFields(processparticipantshapeTo)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

	return
}

func GongCopyBranchProcessResourceShape(mapOrigCopy map[any]any, processresourceshapeFrom *ProcessResourceShape) (processresourceshapeTo *ProcessResourceShape) {
	var alreadyCopied bool
	processresourceshapeTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, processresourceshapeFrom)
	if alreadyCopied {
		return
	}
	processresourceshapeFrom.GongCopyBasicFields(processresourceshapeTo)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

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

func GongCopyBranchStructureDataShape(mapOrigCopy map[any]any, structuredatashapeFrom *StructureDataShape) (structuredatashapeTo *StructureDataShape) {
	var alreadyCopied bool
	structuredatashapeTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, structuredatashapeFrom)
	if alreadyCopied {
		return
	}
	structuredatashapeFrom.GongCopyBasicFields(structuredatashapeTo)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

	return
}

func GongCopyBranchStructurePartShape(mapOrigCopy map[any]any, structurepartshapeFrom *StructurePartShape) (structurepartshapeTo *StructurePartShape) {
	var alreadyCopied bool
	structurepartshapeTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, structurepartshapeFrom)
	if alreadyCopied {
		return
	}
	structurepartshapeFrom.GongCopyBasicFields(structurepartshapeTo)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

	return
}

func GongCopyBranchStructureSystemShape(mapOrigCopy map[any]any, structuresystemshapeFrom *StructureSystemShape) (structuresystemshapeTo *StructureSystemShape) {
	var alreadyCopied bool
	structuresystemshapeTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, structuresystemshapeFrom)
	if alreadyCopied {
		return
	}
	structuresystemshapeFrom.GongCopyBasicFields(structuresystemshapeTo)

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

func (diagramarchi *DiagramArchi) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(diagramarchi) {
		return
	}

	diagramarchi.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _resourceallocation := range diagramarchi.ResourceAllocations {
		stage.UnstageBranch(_resourceallocation)
	}
	for _, _resourceallocationshape := range diagramarchi.ResourceAllocation_Shapes {
		stage.UnstageBranch(_resourceallocationshape)
	}
	for _, _datacorrespondence := range diagramarchi.DataCorrespondences {
		stage.UnstageBranch(_datacorrespondence)
	}
	for _, _datacorrespondenceshape := range diagramarchi.DataCorrespondence_Shapes {
		stage.UnstageBranch(_datacorrespondenceshape)
	}
	for _, _processparticipantshape := range diagramarchi.ProcessParticipant_Shapes {
		stage.UnstageBranch(_processparticipantshape)
	}
	for _, _processresourceshape := range diagramarchi.ProcessResource_Shapes {
		stage.UnstageBranch(_processresourceshape)
	}
	for _, _processdatashape := range diagramarchi.ProcessData_Shapes {
		stage.UnstageBranch(_processdatashape)
	}
	for _, _structuresystemshape := range diagramarchi.StructureSystem_Shapes {
		stage.UnstageBranch(_structuresystemshape)
	}
	for _, _structurepartshape := range diagramarchi.StructurePart_Shapes {
		stage.UnstageBranch(_structurepartshape)
	}
	for _, _structuredatashape := range diagramarchi.StructureData_Shapes {
		stage.UnstageBranch(_structuredatashape)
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
	for _, _diagramarchi := range library.Diagrams {
		stage.UnstageBranch(_diagramarchi)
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
	for _, _diagramarchi := range library.DiagramsWhoseNodeIsExpanded {
		stage.UnstageBranch(_diagramarchi)
	}

}

func (processdatashape *ProcessDataShape) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(processdatashape) {
		return
	}

	processdatashape.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

}

func (processparticipantshape *ProcessParticipantShape) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(processparticipantshape) {
		return
	}

	processparticipantshape.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

}

func (processresourceshape *ProcessResourceShape) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(processresourceshape) {
		return
	}

	processresourceshape.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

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

func (structuredatashape *StructureDataShape) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(structuredatashape) {
		return
	}

	structuredatashape.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

}

func (structurepartshape *StructurePartShape) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(structurepartshape) {
		return
	}

	structurepartshape.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

}

func (structuresystemshape *StructureSystemShape) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(structuresystemshape) {
		return
	}

	structuresystemshape.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers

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

func (reference *DiagramArchi) GongReconstructPointersFromReferences(stage *Stage, instance *DiagramArchi) {
	// insertion point for pointers field
	// insertion point for slice of pointers field
	__gong__reconstructSliceOfPointersFromReferences(&reference.ResourceAllocations, stage.ResourceAllocations_reference, instance.ResourceAllocations)
	__gong__reconstructSliceOfPointersFromReferences(&reference.ResourceAllocation_Shapes, stage.ResourceAllocationShapes_reference, instance.ResourceAllocation_Shapes)
	__gong__reconstructSliceOfPointersFromReferences(&reference.DataCorrespondences, stage.DataCorrespondences_reference, instance.DataCorrespondences)
	__gong__reconstructSliceOfPointersFromReferences(&reference.DataCorrespondence_Shapes, stage.DataCorrespondenceShapes_reference, instance.DataCorrespondence_Shapes)
	__gong__reconstructSliceOfPointersFromReferences(&reference.ProcessParticipant_Shapes, stage.ProcessParticipantShapes_reference, instance.ProcessParticipant_Shapes)
	__gong__reconstructSliceOfPointersFromReferences(&reference.ProcessResource_Shapes, stage.ProcessResourceShapes_reference, instance.ProcessResource_Shapes)
	__gong__reconstructSliceOfPointersFromReferences(&reference.ProcessData_Shapes, stage.ProcessDataShapes_reference, instance.ProcessData_Shapes)
	__gong__reconstructSliceOfPointersFromReferences(&reference.StructureSystem_Shapes, stage.StructureSystemShapes_reference, instance.StructureSystem_Shapes)
	__gong__reconstructSliceOfPointersFromReferences(&reference.StructurePart_Shapes, stage.StructurePartShapes_reference, instance.StructurePart_Shapes)
	__gong__reconstructSliceOfPointersFromReferences(&reference.StructureData_Shapes, stage.StructureDataShapes_reference, instance.StructureData_Shapes)
}

func (reference *Library) GongReconstructPointersFromReferences(stage *Stage, instance *Library) {
	// insertion point for pointers field
	// insertion point for slice of pointers field
	__gong__reconstructSliceOfPointersFromReferences(&reference.SubLibraries, stage.Librarys_reference, instance.SubLibraries)
	__gong__reconstructSliceOfPointersFromReferences(&reference.ResourceAllocations, stage.ResourceAllocations_reference, instance.ResourceAllocations)
	__gong__reconstructSliceOfPointersFromReferences(&reference.DataCorrespondences, stage.DataCorrespondences_reference, instance.DataCorrespondences)
	__gong__reconstructSliceOfPointersFromReferences(&reference.Diagrams, stage.DiagramArchis_reference, instance.Diagrams)
	__gong__reconstructSliceOfPointersFromReferences(&reference.SubLibrariesWhoseNodeIsExpanded, stage.Librarys_reference, instance.SubLibrariesWhoseNodeIsExpanded)
	__gong__reconstructSliceOfPointersFromReferences(&reference.ResourceAllocationsWhoseNodeIsExpanded, stage.ResourceAllocations_reference, instance.ResourceAllocationsWhoseNodeIsExpanded)
	__gong__reconstructSliceOfPointersFromReferences(&reference.DataCorrespondencesWhoseNodeIsExpanded, stage.DataCorrespondences_reference, instance.DataCorrespondencesWhoseNodeIsExpanded)
	__gong__reconstructSliceOfPointersFromReferences(&reference.DiagramsWhoseNodeIsExpanded, stage.DiagramArchis_reference, instance.DiagramsWhoseNodeIsExpanded)
}

func (reference *ProcessDataShape) GongReconstructPointersFromReferences(stage *Stage, instance *ProcessDataShape) {
	// insertion point for pointers field
	// insertion point for slice of pointers field
}

func (reference *ProcessParticipantShape) GongReconstructPointersFromReferences(stage *Stage, instance *ProcessParticipantShape) {
	// insertion point for pointers field
	// insertion point for slice of pointers field
}

func (reference *ProcessResourceShape) GongReconstructPointersFromReferences(stage *Stage, instance *ProcessResourceShape) {
	// insertion point for pointers field
	// insertion point for slice of pointers field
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

func (reference *StructureDataShape) GongReconstructPointersFromReferences(stage *Stage, instance *StructureDataShape) {
	// insertion point for pointers field
	// insertion point for slice of pointers field
}

func (reference *StructurePartShape) GongReconstructPointersFromReferences(stage *Stage, instance *StructurePartShape) {
	// insertion point for pointers field
	// insertion point for slice of pointers field
}

func (reference *StructureSystemShape) GongReconstructPointersFromReferences(stage *Stage, instance *StructureSystemShape) {
	// insertion point for pointers field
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

func (reference *DiagramArchi) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	// insertion point for slice of pointers fields
	__gong__reconstructSliceOfPointersFromInstances(&reference.ResourceAllocations, stage.ResourceAllocations_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.ResourceAllocation_Shapes, stage.ResourceAllocationShapes_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.DataCorrespondences, stage.DataCorrespondences_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.DataCorrespondence_Shapes, stage.DataCorrespondenceShapes_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.ProcessParticipant_Shapes, stage.ProcessParticipantShapes_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.ProcessResource_Shapes, stage.ProcessResourceShapes_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.ProcessData_Shapes, stage.ProcessDataShapes_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.StructureSystem_Shapes, stage.StructureSystemShapes_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.StructurePart_Shapes, stage.StructurePartShapes_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.StructureData_Shapes, stage.StructureDataShapes_instance)
}

func (reference *Library) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	// insertion point for slice of pointers fields
	__gong__reconstructSliceOfPointersFromInstances(&reference.SubLibraries, stage.Librarys_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.ResourceAllocations, stage.ResourceAllocations_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.DataCorrespondences, stage.DataCorrespondences_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.Diagrams, stage.DiagramArchis_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.SubLibrariesWhoseNodeIsExpanded, stage.Librarys_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.ResourceAllocationsWhoseNodeIsExpanded, stage.ResourceAllocations_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.DataCorrespondencesWhoseNodeIsExpanded, stage.DataCorrespondences_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.DiagramsWhoseNodeIsExpanded, stage.DiagramArchis_instance)
}

func (reference *ProcessDataShape) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	// insertion point for slice of pointers fields
}

func (reference *ProcessParticipantShape) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	// insertion point for slice of pointers fields
}

func (reference *ProcessResourceShape) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	// insertion point for slice of pointers fields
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

func (reference *StructureDataShape) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	// insertion point for slice of pointers fields
}

func (reference *StructurePartShape) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	// insertion point for slice of pointers fields
}

func (reference *StructureSystemShape) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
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
func (diagramarchi *DiagramArchi) GongDiff(stage *Stage, diagramarchiOther *DiagramArchi) (diffs []string) {
	// insertion point for field diffs
	if diagramarchi.Name != diagramarchiOther.Name {
		diffs = append(diffs, diagramarchi.GongMarshallField(stage, "Name"))
	}
	if diagramarchi.Description != diagramarchiOther.Description {
		diffs = append(diffs, diagramarchi.GongMarshallField(stage, "Description"))
	}
	if diagramarchi.ComputedPrefix != diagramarchiOther.ComputedPrefix {
		diffs = append(diffs, diagramarchi.GongMarshallField(stage, "ComputedPrefix"))
	}
	if diagramarchi.IsExpanded != diagramarchiOther.IsExpanded {
		diffs = append(diffs, diagramarchi.GongMarshallField(stage, "IsExpanded"))
	}
	if diagramarchi.IsChecked != diagramarchiOther.IsChecked {
		diffs = append(diffs, diagramarchi.GongMarshallField(stage, "IsChecked"))
	}
	if diagramarchi.IsEditable_ != diagramarchiOther.IsEditable_ {
		diffs = append(diffs, diagramarchi.GongMarshallField(stage, "IsEditable_"))
	}
	if diagramarchi.IsShowPrefix != diagramarchiOther.IsShowPrefix {
		diffs = append(diffs, diagramarchi.GongMarshallField(stage, "IsShowPrefix"))
	}
	if diagramarchi.IsInAutoLayoutMode != diagramarchiOther.IsInAutoLayoutMode {
		diffs = append(diffs, diagramarchi.GongMarshallField(stage, "IsInAutoLayoutMode"))
	}
	if diagramarchi.Width != diagramarchiOther.Width {
		diffs = append(diffs, diagramarchi.GongMarshallField(stage, "Width"))
	}
	if diagramarchi.Height != diagramarchiOther.Height {
		diffs = append(diffs, diagramarchi.GongMarshallField(stage, "Height"))
	}
	if diagramarchi.DefaultBoxWidth != diagramarchiOther.DefaultBoxWidth {
		diffs = append(diffs, diagramarchi.GongMarshallField(stage, "DefaultBoxWidth"))
	}
	if diagramarchi.DefaultBoxHeigth != diagramarchiOther.DefaultBoxHeigth {
		diffs = append(diffs, diagramarchi.GongMarshallField(stage, "DefaultBoxHeigth"))
	}
	if ops := __gong__diffSliceOfPointers(stage, diagramarchi, "ResourceAllocations", diagramarchiOther.ResourceAllocations, diagramarchi.ResourceAllocations); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, diagramarchi, "ResourceAllocation_Shapes", diagramarchiOther.ResourceAllocation_Shapes, diagramarchi.ResourceAllocation_Shapes); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, diagramarchi, "DataCorrespondences", diagramarchiOther.DataCorrespondences, diagramarchi.DataCorrespondences); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, diagramarchi, "DataCorrespondence_Shapes", diagramarchiOther.DataCorrespondence_Shapes, diagramarchi.DataCorrespondence_Shapes); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, diagramarchi, "ProcessParticipant_Shapes", diagramarchiOther.ProcessParticipant_Shapes, diagramarchi.ProcessParticipant_Shapes); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, diagramarchi, "ProcessResource_Shapes", diagramarchiOther.ProcessResource_Shapes, diagramarchi.ProcessResource_Shapes); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, diagramarchi, "ProcessData_Shapes", diagramarchiOther.ProcessData_Shapes, diagramarchi.ProcessData_Shapes); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, diagramarchi, "StructureSystem_Shapes", diagramarchiOther.StructureSystem_Shapes, diagramarchi.StructureSystem_Shapes); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, diagramarchi, "StructurePart_Shapes", diagramarchiOther.StructurePart_Shapes, diagramarchi.StructurePart_Shapes); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, diagramarchi, "StructureData_Shapes", diagramarchiOther.StructureData_Shapes, diagramarchi.StructureData_Shapes); ops != "" {
		diffs = append(diffs, ops)
	}
	if diagramarchi.IsProcessElementsNodeExpanded != diagramarchiOther.IsProcessElementsNodeExpanded {
		diffs = append(diffs, diagramarchi.GongMarshallField(stage, "IsProcessElementsNodeExpanded"))
	}
	if diagramarchi.IsResourceAllocationsNodeExpanded != diagramarchiOther.IsResourceAllocationsNodeExpanded {
		diffs = append(diffs, diagramarchi.GongMarshallField(stage, "IsResourceAllocationsNodeExpanded"))
	}
	if diagramarchi.IsDataCorrespondencesNodeExpanded != diagramarchiOther.IsDataCorrespondencesNodeExpanded {
		diffs = append(diffs, diagramarchi.GongMarshallField(stage, "IsDataCorrespondencesNodeExpanded"))
	}
	if diagramarchi.IsStructureElementsNodeExpanded != diagramarchiOther.IsStructureElementsNodeExpanded {
		diffs = append(diffs, diagramarchi.GongMarshallField(stage, "IsStructureElementsNodeExpanded"))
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
	if library.IsStructureToProcessNodeExpanded != libraryOther.IsStructureToProcessNodeExpanded {
		diffs = append(diffs, library.GongMarshallField(stage, "IsStructureToProcessNodeExpanded"))
	}
	if library.IsProcessToStructureNodeExpanded != libraryOther.IsProcessToStructureNodeExpanded {
		diffs = append(diffs, library.GongMarshallField(stage, "IsProcessToStructureNodeExpanded"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (processdatashape *ProcessDataShape) GongDiff(stage *Stage, processdatashapeOther *ProcessDataShape) (diffs []string) {
	// insertion point for field diffs
	if processdatashape.Name != processdatashapeOther.Name {
		diffs = append(diffs, processdatashape.GongMarshallField(stage, "Name"))
	}
	if processdatashape.X != processdatashapeOther.X {
		diffs = append(diffs, processdatashape.GongMarshallField(stage, "X"))
	}
	if processdatashape.Y != processdatashapeOther.Y {
		diffs = append(diffs, processdatashape.GongMarshallField(stage, "Y"))
	}
	if processdatashape.Width != processdatashapeOther.Width {
		diffs = append(diffs, processdatashape.GongMarshallField(stage, "Width"))
	}
	if processdatashape.Height != processdatashapeOther.Height {
		diffs = append(diffs, processdatashape.GongMarshallField(stage, "Height"))
	}
	if processdatashape.IsHidden != processdatashapeOther.IsHidden {
		diffs = append(diffs, processdatashape.GongMarshallField(stage, "IsHidden"))
	}
	if processdatashape.IsPresentationOverridden != processdatashapeOther.IsPresentationOverridden {
		diffs = append(diffs, processdatashape.GongMarshallField(stage, "IsPresentationOverridden"))
	}
	if processdatashape.Color != processdatashapeOther.Color {
		diffs = append(diffs, processdatashape.GongMarshallField(stage, "Color"))
	}
	if processdatashape.FillOpacity != processdatashapeOther.FillOpacity {
		diffs = append(diffs, processdatashape.GongMarshallField(stage, "FillOpacity"))
	}
	if processdatashape.Stroke != processdatashapeOther.Stroke {
		diffs = append(diffs, processdatashape.GongMarshallField(stage, "Stroke"))
	}
	if processdatashape.StrokeWidth != processdatashapeOther.StrokeWidth {
		diffs = append(diffs, processdatashape.GongMarshallField(stage, "StrokeWidth"))
	}
	if processdatashape.StrokeOpacity != processdatashapeOther.StrokeOpacity {
		diffs = append(diffs, processdatashape.GongMarshallField(stage, "StrokeOpacity"))
	}
	if processdatashape.StrokeDashArray != processdatashapeOther.StrokeDashArray {
		diffs = append(diffs, processdatashape.GongMarshallField(stage, "StrokeDashArray"))
	}
	if processdatashape.RX != processdatashapeOther.RX {
		diffs = append(diffs, processdatashape.GongMarshallField(stage, "RX"))
	}
	if processdatashape.FontSize != processdatashapeOther.FontSize {
		diffs = append(diffs, processdatashape.GongMarshallField(stage, "FontSize"))
	}
	if processdatashape.FontWeight != processdatashapeOther.FontWeight {
		diffs = append(diffs, processdatashape.GongMarshallField(stage, "FontWeight"))
	}
	if processdatashape.FontColor != processdatashapeOther.FontColor {
		diffs = append(diffs, processdatashape.GongMarshallField(stage, "FontColor"))
	}
	if processdatashape.IsLayoutDirectionDifferent != processdatashapeOther.IsLayoutDirectionDifferent {
		diffs = append(diffs, processdatashape.GongMarshallField(stage, "IsLayoutDirectionDifferent"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (processparticipantshape *ProcessParticipantShape) GongDiff(stage *Stage, processparticipantshapeOther *ProcessParticipantShape) (diffs []string) {
	// insertion point for field diffs
	if processparticipantshape.Name != processparticipantshapeOther.Name {
		diffs = append(diffs, processparticipantshape.GongMarshallField(stage, "Name"))
	}
	if processparticipantshape.X != processparticipantshapeOther.X {
		diffs = append(diffs, processparticipantshape.GongMarshallField(stage, "X"))
	}
	if processparticipantshape.Y != processparticipantshapeOther.Y {
		diffs = append(diffs, processparticipantshape.GongMarshallField(stage, "Y"))
	}
	if processparticipantshape.Width != processparticipantshapeOther.Width {
		diffs = append(diffs, processparticipantshape.GongMarshallField(stage, "Width"))
	}
	if processparticipantshape.Height != processparticipantshapeOther.Height {
		diffs = append(diffs, processparticipantshape.GongMarshallField(stage, "Height"))
	}
	if processparticipantshape.IsHidden != processparticipantshapeOther.IsHidden {
		diffs = append(diffs, processparticipantshape.GongMarshallField(stage, "IsHidden"))
	}
	if processparticipantshape.IsPresentationOverridden != processparticipantshapeOther.IsPresentationOverridden {
		diffs = append(diffs, processparticipantshape.GongMarshallField(stage, "IsPresentationOverridden"))
	}
	if processparticipantshape.Color != processparticipantshapeOther.Color {
		diffs = append(diffs, processparticipantshape.GongMarshallField(stage, "Color"))
	}
	if processparticipantshape.FillOpacity != processparticipantshapeOther.FillOpacity {
		diffs = append(diffs, processparticipantshape.GongMarshallField(stage, "FillOpacity"))
	}
	if processparticipantshape.Stroke != processparticipantshapeOther.Stroke {
		diffs = append(diffs, processparticipantshape.GongMarshallField(stage, "Stroke"))
	}
	if processparticipantshape.StrokeWidth != processparticipantshapeOther.StrokeWidth {
		diffs = append(diffs, processparticipantshape.GongMarshallField(stage, "StrokeWidth"))
	}
	if processparticipantshape.StrokeOpacity != processparticipantshapeOther.StrokeOpacity {
		diffs = append(diffs, processparticipantshape.GongMarshallField(stage, "StrokeOpacity"))
	}
	if processparticipantshape.StrokeDashArray != processparticipantshapeOther.StrokeDashArray {
		diffs = append(diffs, processparticipantshape.GongMarshallField(stage, "StrokeDashArray"))
	}
	if processparticipantshape.RX != processparticipantshapeOther.RX {
		diffs = append(diffs, processparticipantshape.GongMarshallField(stage, "RX"))
	}
	if processparticipantshape.FontSize != processparticipantshapeOther.FontSize {
		diffs = append(diffs, processparticipantshape.GongMarshallField(stage, "FontSize"))
	}
	if processparticipantshape.FontWeight != processparticipantshapeOther.FontWeight {
		diffs = append(diffs, processparticipantshape.GongMarshallField(stage, "FontWeight"))
	}
	if processparticipantshape.FontColor != processparticipantshapeOther.FontColor {
		diffs = append(diffs, processparticipantshape.GongMarshallField(stage, "FontColor"))
	}
	if processparticipantshape.IsLayoutDirectionDifferent != processparticipantshapeOther.IsLayoutDirectionDifferent {
		diffs = append(diffs, processparticipantshape.GongMarshallField(stage, "IsLayoutDirectionDifferent"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (processresourceshape *ProcessResourceShape) GongDiff(stage *Stage, processresourceshapeOther *ProcessResourceShape) (diffs []string) {
	// insertion point for field diffs
	if processresourceshape.Name != processresourceshapeOther.Name {
		diffs = append(diffs, processresourceshape.GongMarshallField(stage, "Name"))
	}
	if processresourceshape.X != processresourceshapeOther.X {
		diffs = append(diffs, processresourceshape.GongMarshallField(stage, "X"))
	}
	if processresourceshape.Y != processresourceshapeOther.Y {
		diffs = append(diffs, processresourceshape.GongMarshallField(stage, "Y"))
	}
	if processresourceshape.Width != processresourceshapeOther.Width {
		diffs = append(diffs, processresourceshape.GongMarshallField(stage, "Width"))
	}
	if processresourceshape.Height != processresourceshapeOther.Height {
		diffs = append(diffs, processresourceshape.GongMarshallField(stage, "Height"))
	}
	if processresourceshape.IsHidden != processresourceshapeOther.IsHidden {
		diffs = append(diffs, processresourceshape.GongMarshallField(stage, "IsHidden"))
	}
	if processresourceshape.IsPresentationOverridden != processresourceshapeOther.IsPresentationOverridden {
		diffs = append(diffs, processresourceshape.GongMarshallField(stage, "IsPresentationOverridden"))
	}
	if processresourceshape.Color != processresourceshapeOther.Color {
		diffs = append(diffs, processresourceshape.GongMarshallField(stage, "Color"))
	}
	if processresourceshape.FillOpacity != processresourceshapeOther.FillOpacity {
		diffs = append(diffs, processresourceshape.GongMarshallField(stage, "FillOpacity"))
	}
	if processresourceshape.Stroke != processresourceshapeOther.Stroke {
		diffs = append(diffs, processresourceshape.GongMarshallField(stage, "Stroke"))
	}
	if processresourceshape.StrokeWidth != processresourceshapeOther.StrokeWidth {
		diffs = append(diffs, processresourceshape.GongMarshallField(stage, "StrokeWidth"))
	}
	if processresourceshape.StrokeOpacity != processresourceshapeOther.StrokeOpacity {
		diffs = append(diffs, processresourceshape.GongMarshallField(stage, "StrokeOpacity"))
	}
	if processresourceshape.StrokeDashArray != processresourceshapeOther.StrokeDashArray {
		diffs = append(diffs, processresourceshape.GongMarshallField(stage, "StrokeDashArray"))
	}
	if processresourceshape.RX != processresourceshapeOther.RX {
		diffs = append(diffs, processresourceshape.GongMarshallField(stage, "RX"))
	}
	if processresourceshape.FontSize != processresourceshapeOther.FontSize {
		diffs = append(diffs, processresourceshape.GongMarshallField(stage, "FontSize"))
	}
	if processresourceshape.FontWeight != processresourceshapeOther.FontWeight {
		diffs = append(diffs, processresourceshape.GongMarshallField(stage, "FontWeight"))
	}
	if processresourceshape.FontColor != processresourceshapeOther.FontColor {
		diffs = append(diffs, processresourceshape.GongMarshallField(stage, "FontColor"))
	}
	if processresourceshape.IsLayoutDirectionDifferent != processresourceshapeOther.IsLayoutDirectionDifferent {
		diffs = append(diffs, processresourceshape.GongMarshallField(stage, "IsLayoutDirectionDifferent"))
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

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (structuredatashape *StructureDataShape) GongDiff(stage *Stage, structuredatashapeOther *StructureDataShape) (diffs []string) {
	// insertion point for field diffs
	if structuredatashape.Name != structuredatashapeOther.Name {
		diffs = append(diffs, structuredatashape.GongMarshallField(stage, "Name"))
	}
	if structuredatashape.X != structuredatashapeOther.X {
		diffs = append(diffs, structuredatashape.GongMarshallField(stage, "X"))
	}
	if structuredatashape.Y != structuredatashapeOther.Y {
		diffs = append(diffs, structuredatashape.GongMarshallField(stage, "Y"))
	}
	if structuredatashape.Width != structuredatashapeOther.Width {
		diffs = append(diffs, structuredatashape.GongMarshallField(stage, "Width"))
	}
	if structuredatashape.Height != structuredatashapeOther.Height {
		diffs = append(diffs, structuredatashape.GongMarshallField(stage, "Height"))
	}
	if structuredatashape.IsHidden != structuredatashapeOther.IsHidden {
		diffs = append(diffs, structuredatashape.GongMarshallField(stage, "IsHidden"))
	}
	if structuredatashape.IsPresentationOverridden != structuredatashapeOther.IsPresentationOverridden {
		diffs = append(diffs, structuredatashape.GongMarshallField(stage, "IsPresentationOverridden"))
	}
	if structuredatashape.Color != structuredatashapeOther.Color {
		diffs = append(diffs, structuredatashape.GongMarshallField(stage, "Color"))
	}
	if structuredatashape.FillOpacity != structuredatashapeOther.FillOpacity {
		diffs = append(diffs, structuredatashape.GongMarshallField(stage, "FillOpacity"))
	}
	if structuredatashape.Stroke != structuredatashapeOther.Stroke {
		diffs = append(diffs, structuredatashape.GongMarshallField(stage, "Stroke"))
	}
	if structuredatashape.StrokeWidth != structuredatashapeOther.StrokeWidth {
		diffs = append(diffs, structuredatashape.GongMarshallField(stage, "StrokeWidth"))
	}
	if structuredatashape.StrokeOpacity != structuredatashapeOther.StrokeOpacity {
		diffs = append(diffs, structuredatashape.GongMarshallField(stage, "StrokeOpacity"))
	}
	if structuredatashape.StrokeDashArray != structuredatashapeOther.StrokeDashArray {
		diffs = append(diffs, structuredatashape.GongMarshallField(stage, "StrokeDashArray"))
	}
	if structuredatashape.RX != structuredatashapeOther.RX {
		diffs = append(diffs, structuredatashape.GongMarshallField(stage, "RX"))
	}
	if structuredatashape.FontSize != structuredatashapeOther.FontSize {
		diffs = append(diffs, structuredatashape.GongMarshallField(stage, "FontSize"))
	}
	if structuredatashape.FontWeight != structuredatashapeOther.FontWeight {
		diffs = append(diffs, structuredatashape.GongMarshallField(stage, "FontWeight"))
	}
	if structuredatashape.FontColor != structuredatashapeOther.FontColor {
		diffs = append(diffs, structuredatashape.GongMarshallField(stage, "FontColor"))
	}
	if structuredatashape.IsLayoutDirectionDifferent != structuredatashapeOther.IsLayoutDirectionDifferent {
		diffs = append(diffs, structuredatashape.GongMarshallField(stage, "IsLayoutDirectionDifferent"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (structurepartshape *StructurePartShape) GongDiff(stage *Stage, structurepartshapeOther *StructurePartShape) (diffs []string) {
	// insertion point for field diffs
	if structurepartshape.Name != structurepartshapeOther.Name {
		diffs = append(diffs, structurepartshape.GongMarshallField(stage, "Name"))
	}
	if structurepartshape.X != structurepartshapeOther.X {
		diffs = append(diffs, structurepartshape.GongMarshallField(stage, "X"))
	}
	if structurepartshape.Y != structurepartshapeOther.Y {
		diffs = append(diffs, structurepartshape.GongMarshallField(stage, "Y"))
	}
	if structurepartshape.Width != structurepartshapeOther.Width {
		diffs = append(diffs, structurepartshape.GongMarshallField(stage, "Width"))
	}
	if structurepartshape.Height != structurepartshapeOther.Height {
		diffs = append(diffs, structurepartshape.GongMarshallField(stage, "Height"))
	}
	if structurepartshape.IsHidden != structurepartshapeOther.IsHidden {
		diffs = append(diffs, structurepartshape.GongMarshallField(stage, "IsHidden"))
	}
	if structurepartshape.IsPresentationOverridden != structurepartshapeOther.IsPresentationOverridden {
		diffs = append(diffs, structurepartshape.GongMarshallField(stage, "IsPresentationOverridden"))
	}
	if structurepartshape.Color != structurepartshapeOther.Color {
		diffs = append(diffs, structurepartshape.GongMarshallField(stage, "Color"))
	}
	if structurepartshape.FillOpacity != structurepartshapeOther.FillOpacity {
		diffs = append(diffs, structurepartshape.GongMarshallField(stage, "FillOpacity"))
	}
	if structurepartshape.Stroke != structurepartshapeOther.Stroke {
		diffs = append(diffs, structurepartshape.GongMarshallField(stage, "Stroke"))
	}
	if structurepartshape.StrokeWidth != structurepartshapeOther.StrokeWidth {
		diffs = append(diffs, structurepartshape.GongMarshallField(stage, "StrokeWidth"))
	}
	if structurepartshape.StrokeOpacity != structurepartshapeOther.StrokeOpacity {
		diffs = append(diffs, structurepartshape.GongMarshallField(stage, "StrokeOpacity"))
	}
	if structurepartshape.StrokeDashArray != structurepartshapeOther.StrokeDashArray {
		diffs = append(diffs, structurepartshape.GongMarshallField(stage, "StrokeDashArray"))
	}
	if structurepartshape.RX != structurepartshapeOther.RX {
		diffs = append(diffs, structurepartshape.GongMarshallField(stage, "RX"))
	}
	if structurepartshape.FontSize != structurepartshapeOther.FontSize {
		diffs = append(diffs, structurepartshape.GongMarshallField(stage, "FontSize"))
	}
	if structurepartshape.FontWeight != structurepartshapeOther.FontWeight {
		diffs = append(diffs, structurepartshape.GongMarshallField(stage, "FontWeight"))
	}
	if structurepartshape.FontColor != structurepartshapeOther.FontColor {
		diffs = append(diffs, structurepartshape.GongMarshallField(stage, "FontColor"))
	}
	if structurepartshape.IsLayoutDirectionDifferent != structurepartshapeOther.IsLayoutDirectionDifferent {
		diffs = append(diffs, structurepartshape.GongMarshallField(stage, "IsLayoutDirectionDifferent"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (structuresystemshape *StructureSystemShape) GongDiff(stage *Stage, structuresystemshapeOther *StructureSystemShape) (diffs []string) {
	// insertion point for field diffs
	if structuresystemshape.Name != structuresystemshapeOther.Name {
		diffs = append(diffs, structuresystemshape.GongMarshallField(stage, "Name"))
	}
	if structuresystemshape.X != structuresystemshapeOther.X {
		diffs = append(diffs, structuresystemshape.GongMarshallField(stage, "X"))
	}
	if structuresystemshape.Y != structuresystemshapeOther.Y {
		diffs = append(diffs, structuresystemshape.GongMarshallField(stage, "Y"))
	}
	if structuresystemshape.Width != structuresystemshapeOther.Width {
		diffs = append(diffs, structuresystemshape.GongMarshallField(stage, "Width"))
	}
	if structuresystemshape.Height != structuresystemshapeOther.Height {
		diffs = append(diffs, structuresystemshape.GongMarshallField(stage, "Height"))
	}
	if structuresystemshape.IsHidden != structuresystemshapeOther.IsHidden {
		diffs = append(diffs, structuresystemshape.GongMarshallField(stage, "IsHidden"))
	}
	if structuresystemshape.IsPresentationOverridden != structuresystemshapeOther.IsPresentationOverridden {
		diffs = append(diffs, structuresystemshape.GongMarshallField(stage, "IsPresentationOverridden"))
	}
	if structuresystemshape.Color != structuresystemshapeOther.Color {
		diffs = append(diffs, structuresystemshape.GongMarshallField(stage, "Color"))
	}
	if structuresystemshape.FillOpacity != structuresystemshapeOther.FillOpacity {
		diffs = append(diffs, structuresystemshape.GongMarshallField(stage, "FillOpacity"))
	}
	if structuresystemshape.Stroke != structuresystemshapeOther.Stroke {
		diffs = append(diffs, structuresystemshape.GongMarshallField(stage, "Stroke"))
	}
	if structuresystemshape.StrokeWidth != structuresystemshapeOther.StrokeWidth {
		diffs = append(diffs, structuresystemshape.GongMarshallField(stage, "StrokeWidth"))
	}
	if structuresystemshape.StrokeOpacity != structuresystemshapeOther.StrokeOpacity {
		diffs = append(diffs, structuresystemshape.GongMarshallField(stage, "StrokeOpacity"))
	}
	if structuresystemshape.StrokeDashArray != structuresystemshapeOther.StrokeDashArray {
		diffs = append(diffs, structuresystemshape.GongMarshallField(stage, "StrokeDashArray"))
	}
	if structuresystemshape.RX != structuresystemshapeOther.RX {
		diffs = append(diffs, structuresystemshape.GongMarshallField(stage, "RX"))
	}
	if structuresystemshape.FontSize != structuresystemshapeOther.FontSize {
		diffs = append(diffs, structuresystemshape.GongMarshallField(stage, "FontSize"))
	}
	if structuresystemshape.FontWeight != structuresystemshapeOther.FontWeight {
		diffs = append(diffs, structuresystemshape.GongMarshallField(stage, "FontWeight"))
	}
	if structuresystemshape.FontColor != structuresystemshapeOther.FontColor {
		diffs = append(diffs, structuresystemshape.GongMarshallField(stage, "FontColor"))
	}
	if structuresystemshape.IsLayoutDirectionDifferent != structuresystemshapeOther.IsLayoutDirectionDifferent {
		diffs = append(diffs, structuresystemshape.GongMarshallField(stage, "IsLayoutDirectionDifferent"))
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
	case *DiagramArchi:
		if inst != nil {
			return stage.DiagramArchis_reference[inst]
		}
	case *Library:
		if inst != nil {
			return stage.Librarys_reference[inst]
		}
	case *ProcessDataShape:
		if inst != nil {
			return stage.ProcessDataShapes_reference[inst]
		}
	case *ProcessParticipantShape:
		if inst != nil {
			return stage.ProcessParticipantShapes_reference[inst]
		}
	case *ProcessResourceShape:
		if inst != nil {
			return stage.ProcessResourceShapes_reference[inst]
		}
	case *ResourceAllocation:
		if inst != nil {
			return stage.ResourceAllocations_reference[inst]
		}
	case *ResourceAllocationShape:
		if inst != nil {
			return stage.ResourceAllocationShapes_reference[inst]
		}
	case *StructureDataShape:
		if inst != nil {
			return stage.StructureDataShapes_reference[inst]
		}
	case *StructurePartShape:
		if inst != nil {
			return stage.StructurePartShapes_reference[inst]
		}
	case *StructureSystemShape:
		if inst != nil {
			return stage.StructureSystemShapes_reference[inst]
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
	case *DiagramArchi:
		if ref != nil {
			if inst, ok := stage.DiagramArchis_instance[ref]; ok {
				return inst
			}
		}
	case *Library:
		if ref != nil {
			if inst, ok := stage.Librarys_instance[ref]; ok {
				return inst
			}
		}
	case *ProcessDataShape:
		if ref != nil {
			if inst, ok := stage.ProcessDataShapes_instance[ref]; ok {
				return inst
			}
		}
	case *ProcessParticipantShape:
		if ref != nil {
			if inst, ok := stage.ProcessParticipantShapes_instance[ref]; ok {
				return inst
			}
		}
	case *ProcessResourceShape:
		if ref != nil {
			if inst, ok := stage.ProcessResourceShapes_instance[ref]; ok {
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
	case *StructureDataShape:
		if ref != nil {
			if inst, ok := stage.StructureDataShapes_instance[ref]; ok {
				return inst
			}
		}
	case *StructurePartShape:
		if ref != nil {
			if inst, ok := stage.StructurePartShapes_instance[ref]; ok {
				return inst
			}
		}
	case *StructureSystemShape:
		if ref != nil {
			if inst, ok := stage.StructureSystemShapes_instance[ref]; ok {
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
