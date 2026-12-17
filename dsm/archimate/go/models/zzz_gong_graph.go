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
func (archimateelement *ArchimateElement) GongIsStaged(stage *Stage) bool {
	_, ok := stage.ArchimateElements[archimateelement]
	return ok
}

func (connectionshape *ConnectionShape) GongIsStaged(stage *Stage) bool {
	_, ok := stage.ConnectionShapes[connectionshape]
	return ok
}

func (controlpointshape *ControlPointShape) GongIsStaged(stage *Stage) bool {
	_, ok := stage.ControlPointShapes[controlpointshape]
	return ok
}

func (diagram *Diagram) GongIsStaged(stage *Stage) bool {
	_, ok := stage.Diagrams[diagram]
	return ok
}

func (diagramgroupshape *DiagramGroupShape) GongIsStaged(stage *Stage) bool {
	_, ok := stage.DiagramGroupShapes[diagramgroupshape]
	return ok
}

func (diagramnoteshape *DiagramNoteShape) GongIsStaged(stage *Stage) bool {
	_, ok := stage.DiagramNoteShapes[diagramnoteshape]
	return ok
}

func (elementshape *ElementShape) GongIsStaged(stage *Stage) bool {
	_, ok := stage.ElementShapes[elementshape]
	return ok
}

func (folder *Folder) GongIsStaged(stage *Stage) bool {
	_, ok := stage.Folders[folder]
	return ok
}

func (library *Library) GongIsStaged(stage *Stage) bool {
	_, ok := stage.Librarys[library]
	return ok
}

func (property *Property) GongIsStaged(stage *Stage) bool {
	_, ok := stage.Propertys[property]
	return ok
}

func (relationship *Relationship) GongIsStaged(stage *Stage) bool {
	_, ok := stage.Relationships[relationship]
	return ok
}

// StageBranch is the Stage method that stages instance and applies StageBranch recursively.
func (stage *Stage) StageBranch(instance GongstructIF) {
	if instance != nil {
		instance.GongStageBranch(stage)
	}
}

// insertion point for stage branch per struct
func (archimateelement *ArchimateElement) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(archimateelement) {
		return
	}

	archimateelement.Stage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _property := range archimateelement.Properties {
		stage.StageBranch(_property)
	}

}

func (connectionshape *ConnectionShape) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(connectionshape) {
		return
	}

	connectionshape.Stage(stage)

	//insertion point for the staging of instances referenced by pointers
	if connectionshape.Relationship != nil {
		stage.StageBranch(connectionshape.Relationship)
	}
	if connectionshape.SourceElementShape != nil {
		stage.StageBranch(connectionshape.SourceElementShape)
	}
	if connectionshape.TargetElementShape != nil {
		stage.StageBranch(connectionshape.TargetElementShape)
	}
	if connectionshape.SourceGroupShape != nil {
		stage.StageBranch(connectionshape.SourceGroupShape)
	}
	if connectionshape.TargetGroupShape != nil {
		stage.StageBranch(connectionshape.TargetGroupShape)
	}
	if connectionshape.SourceNoteShape != nil {
		stage.StageBranch(connectionshape.SourceNoteShape)
	}
	if connectionshape.TargetNoteShape != nil {
		stage.StageBranch(connectionshape.TargetNoteShape)
	}
	if connectionshape.SourceConnectionShape != nil {
		stage.StageBranch(connectionshape.SourceConnectionShape)
	}
	if connectionshape.TargetConnectionShape != nil {
		stage.StageBranch(connectionshape.TargetConnectionShape)
	}

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _controlpointshape := range connectionshape.ControlPointShapes {
		stage.StageBranch(_controlpointshape)
	}
	for _, _property := range connectionshape.Properties {
		stage.StageBranch(_property)
	}

}

func (controlpointshape *ControlPointShape) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(controlpointshape) {
		return
	}

	controlpointshape.Stage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

}

func (diagram *Diagram) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(diagram) {
		return
	}

	diagram.Stage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _property := range diagram.Properties {
		stage.StageBranch(_property)
	}
	for _, _archimateelement := range diagram.Elements {
		stage.StageBranch(_archimateelement)
	}
	for _, _elementshape := range diagram.Element_Shapes {
		stage.StageBranch(_elementshape)
	}
	for _, _diagramgroupshape := range diagram.Group_Shapes {
		stage.StageBranch(_diagramgroupshape)
	}
	for _, _diagramnoteshape := range diagram.Note_Shapes {
		stage.StageBranch(_diagramnoteshape)
	}
	for _, _relationship := range diagram.Relationships {
		stage.StageBranch(_relationship)
	}
	for _, _connectionshape := range diagram.Connection_Shapes {
		stage.StageBranch(_connectionshape)
	}
	for _, _archimateelement := range diagram.ElementsWhoseNodeIsExpanded {
		stage.StageBranch(_archimateelement)
	}

}

func (diagramgroupshape *DiagramGroupShape) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(diagramgroupshape) {
		return
	}

	diagramgroupshape.Stage(stage)

	//insertion point for the staging of instances referenced by pointers
	if diagramgroupshape.ParentGroupShape != nil {
		stage.StageBranch(diagramgroupshape.ParentGroupShape)
	}
	if diagramgroupshape.ParentElementShape != nil {
		stage.StageBranch(diagramgroupshape.ParentElementShape)
	}

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _property := range diagramgroupshape.Properties {
		stage.StageBranch(_property)
	}

}

func (diagramnoteshape *DiagramNoteShape) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(diagramnoteshape) {
		return
	}

	diagramnoteshape.Stage(stage)

	//insertion point for the staging of instances referenced by pointers
	if diagramnoteshape.ReferencedDiagram != nil {
		stage.StageBranch(diagramnoteshape.ReferencedDiagram)
	}
	if diagramnoteshape.ParentGroupShape != nil {
		stage.StageBranch(diagramnoteshape.ParentGroupShape)
	}
	if diagramnoteshape.ParentElementShape != nil {
		stage.StageBranch(diagramnoteshape.ParentElementShape)
	}

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _property := range diagramnoteshape.Properties {
		stage.StageBranch(_property)
	}

}

func (elementshape *ElementShape) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(elementshape) {
		return
	}

	elementshape.Stage(stage)

	//insertion point for the staging of instances referenced by pointers
	if elementshape.Element != nil {
		stage.StageBranch(elementshape.Element)
	}
	if elementshape.ParentElementShape != nil {
		stage.StageBranch(elementshape.ParentElementShape)
	}
	if elementshape.ParentGroupShape != nil {
		stage.StageBranch(elementshape.ParentGroupShape)
	}

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _property := range elementshape.Properties {
		stage.StageBranch(_property)
	}

}

func (folder *Folder) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(folder) {
		return
	}

	folder.Stage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _folder := range folder.SubFolders {
		stage.StageBranch(_folder)
	}
	for _, _archimateelement := range folder.Elements {
		stage.StageBranch(_archimateelement)
	}
	for _, _relationship := range folder.Relationships {
		stage.StageBranch(_relationship)
	}
	for _, _diagram := range folder.Diagrams {
		stage.StageBranch(_diagram)
	}
	for _, _property := range folder.Properties {
		stage.StageBranch(_property)
	}
	for _, _folder := range folder.SubFoldersWhoseNodeIsExpanded {
		stage.StageBranch(_folder)
	}
	for _, _archimateelement := range folder.ElementsWhoseNodeIsExpanded {
		stage.StageBranch(_archimateelement)
	}
	for _, _relationship := range folder.RelationshipsWhoseNodeIsExpanded {
		stage.StageBranch(_relationship)
	}
	for _, _diagram := range folder.DiagramsWhoseNodeIsExpanded {
		stage.StageBranch(_diagram)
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
	for _, _folder := range library.Folders {
		stage.StageBranch(_folder)
	}
	for _, _archimateelement := range library.Elements {
		stage.StageBranch(_archimateelement)
	}
	for _, _relationship := range library.Relationships {
		stage.StageBranch(_relationship)
	}
	for _, _diagram := range library.Diagrams {
		stage.StageBranch(_diagram)
	}
	for _, _property := range library.Properties {
		stage.StageBranch(_property)
	}
	for _, _library := range library.SubLibrariesWhoseNodeIsExpanded {
		stage.StageBranch(_library)
	}
	for _, _folder := range library.FoldersWhoseNodeIsExpanded {
		stage.StageBranch(_folder)
	}
	for _, _archimateelement := range library.ElementsWhoseNodeIsExpanded {
		stage.StageBranch(_archimateelement)
	}
	for _, _relationship := range library.RelationshipsWhoseNodeIsExpanded {
		stage.StageBranch(_relationship)
	}
	for _, _diagram := range library.DiagramsWhoseNodeIsExpanded {
		stage.StageBranch(_diagram)
	}

}

func (property *Property) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(property) {
		return
	}

	property.Stage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

}

func (relationship *Relationship) GongStageBranch(stage *Stage) {

	// check if instance is already staged
	if stage.IsStaged(relationship) {
		return
	}

	relationship.Stage(stage)

	//insertion point for the staging of instances referenced by pointers
	if relationship.Source != nil {
		stage.StageBranch(relationship.Source)
	}
	if relationship.Target != nil {
		stage.StageBranch(relationship.Target)
	}
	if relationship.SourceRelationship != nil {
		stage.StageBranch(relationship.SourceRelationship)
	}
	if relationship.TargetRelationship != nil {
		stage.StageBranch(relationship.TargetRelationship)
	}

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _property := range relationship.Properties {
		stage.StageBranch(_property)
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
	case *ArchimateElement:
		toT := GongCopyBranchArchimateElement(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *ConnectionShape:
		toT := GongCopyBranchConnectionShape(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *ControlPointShape:
		toT := GongCopyBranchControlPointShape(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *Diagram:
		toT := GongCopyBranchDiagram(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *DiagramGroupShape:
		toT := GongCopyBranchDiagramGroupShape(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *DiagramNoteShape:
		toT := GongCopyBranchDiagramNoteShape(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *ElementShape:
		toT := GongCopyBranchElementShape(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *Folder:
		toT := GongCopyBranchFolder(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *Library:
		toT := GongCopyBranchLibrary(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *Property:
		toT := GongCopyBranchProperty(mapOrigCopy, fromT)
		return any(toT).(*Type)

	case *Relationship:
		toT := GongCopyBranchRelationship(mapOrigCopy, fromT)
		return any(toT).(*Type)

	default:
		_ = fromT // to espace compilation issue when model is empty
	}
	return
}

// insertion point for stage branch per struct
func GongCopyBranchArchimateElement(mapOrigCopy map[any]any, archimateelementFrom *ArchimateElement) (archimateelementTo *ArchimateElement) {
	var alreadyCopied bool
	archimateelementTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, archimateelementFrom)
	if alreadyCopied {
		return
	}
	archimateelementFrom.GongCopyBasicFields(archimateelementTo)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _property := range archimateelementFrom.Properties {
		archimateelementTo.Properties = append(archimateelementTo.Properties, GongCopyBranchProperty(mapOrigCopy, _property))
	}

	return
}

func GongCopyBranchConnectionShape(mapOrigCopy map[any]any, connectionshapeFrom *ConnectionShape) (connectionshapeTo *ConnectionShape) {
	var alreadyCopied bool
	connectionshapeTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, connectionshapeFrom)
	if alreadyCopied {
		return
	}
	connectionshapeFrom.GongCopyBasicFields(connectionshapeTo)

	//insertion point for the staging of instances referenced by pointers
	if connectionshapeFrom.Relationship != nil {
		connectionshapeTo.Relationship = GongCopyBranchRelationship(mapOrigCopy, connectionshapeFrom.Relationship)
	}
	if connectionshapeFrom.SourceElementShape != nil {
		connectionshapeTo.SourceElementShape = GongCopyBranchElementShape(mapOrigCopy, connectionshapeFrom.SourceElementShape)
	}
	if connectionshapeFrom.TargetElementShape != nil {
		connectionshapeTo.TargetElementShape = GongCopyBranchElementShape(mapOrigCopy, connectionshapeFrom.TargetElementShape)
	}
	if connectionshapeFrom.SourceGroupShape != nil {
		connectionshapeTo.SourceGroupShape = GongCopyBranchDiagramGroupShape(mapOrigCopy, connectionshapeFrom.SourceGroupShape)
	}
	if connectionshapeFrom.TargetGroupShape != nil {
		connectionshapeTo.TargetGroupShape = GongCopyBranchDiagramGroupShape(mapOrigCopy, connectionshapeFrom.TargetGroupShape)
	}
	if connectionshapeFrom.SourceNoteShape != nil {
		connectionshapeTo.SourceNoteShape = GongCopyBranchDiagramNoteShape(mapOrigCopy, connectionshapeFrom.SourceNoteShape)
	}
	if connectionshapeFrom.TargetNoteShape != nil {
		connectionshapeTo.TargetNoteShape = GongCopyBranchDiagramNoteShape(mapOrigCopy, connectionshapeFrom.TargetNoteShape)
	}
	if connectionshapeFrom.SourceConnectionShape != nil {
		connectionshapeTo.SourceConnectionShape = GongCopyBranchConnectionShape(mapOrigCopy, connectionshapeFrom.SourceConnectionShape)
	}
	if connectionshapeFrom.TargetConnectionShape != nil {
		connectionshapeTo.TargetConnectionShape = GongCopyBranchConnectionShape(mapOrigCopy, connectionshapeFrom.TargetConnectionShape)
	}

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _controlpointshape := range connectionshapeFrom.ControlPointShapes {
		connectionshapeTo.ControlPointShapes = append(connectionshapeTo.ControlPointShapes, GongCopyBranchControlPointShape(mapOrigCopy, _controlpointshape))
	}
	for _, _property := range connectionshapeFrom.Properties {
		connectionshapeTo.Properties = append(connectionshapeTo.Properties, GongCopyBranchProperty(mapOrigCopy, _property))
	}

	return
}

func GongCopyBranchControlPointShape(mapOrigCopy map[any]any, controlpointshapeFrom *ControlPointShape) (controlpointshapeTo *ControlPointShape) {
	var alreadyCopied bool
	controlpointshapeTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, controlpointshapeFrom)
	if alreadyCopied {
		return
	}
	controlpointshapeFrom.GongCopyBasicFields(controlpointshapeTo)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

	return
}

func GongCopyBranchDiagram(mapOrigCopy map[any]any, diagramFrom *Diagram) (diagramTo *Diagram) {
	var alreadyCopied bool
	diagramTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, diagramFrom)
	if alreadyCopied {
		return
	}
	diagramFrom.GongCopyBasicFields(diagramTo)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _property := range diagramFrom.Properties {
		diagramTo.Properties = append(diagramTo.Properties, GongCopyBranchProperty(mapOrigCopy, _property))
	}
	for _, _archimateelement := range diagramFrom.Elements {
		diagramTo.Elements = append(diagramTo.Elements, GongCopyBranchArchimateElement(mapOrigCopy, _archimateelement))
	}
	for _, _elementshape := range diagramFrom.Element_Shapes {
		diagramTo.Element_Shapes = append(diagramTo.Element_Shapes, GongCopyBranchElementShape(mapOrigCopy, _elementshape))
	}
	for _, _diagramgroupshape := range diagramFrom.Group_Shapes {
		diagramTo.Group_Shapes = append(diagramTo.Group_Shapes, GongCopyBranchDiagramGroupShape(mapOrigCopy, _diagramgroupshape))
	}
	for _, _diagramnoteshape := range diagramFrom.Note_Shapes {
		diagramTo.Note_Shapes = append(diagramTo.Note_Shapes, GongCopyBranchDiagramNoteShape(mapOrigCopy, _diagramnoteshape))
	}
	for _, _relationship := range diagramFrom.Relationships {
		diagramTo.Relationships = append(diagramTo.Relationships, GongCopyBranchRelationship(mapOrigCopy, _relationship))
	}
	for _, _connectionshape := range diagramFrom.Connection_Shapes {
		diagramTo.Connection_Shapes = append(diagramTo.Connection_Shapes, GongCopyBranchConnectionShape(mapOrigCopy, _connectionshape))
	}
	for _, _archimateelement := range diagramFrom.ElementsWhoseNodeIsExpanded {
		diagramTo.ElementsWhoseNodeIsExpanded = append(diagramTo.ElementsWhoseNodeIsExpanded, GongCopyBranchArchimateElement(mapOrigCopy, _archimateelement))
	}

	return
}

func GongCopyBranchDiagramGroupShape(mapOrigCopy map[any]any, diagramgroupshapeFrom *DiagramGroupShape) (diagramgroupshapeTo *DiagramGroupShape) {
	var alreadyCopied bool
	diagramgroupshapeTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, diagramgroupshapeFrom)
	if alreadyCopied {
		return
	}
	diagramgroupshapeFrom.GongCopyBasicFields(diagramgroupshapeTo)

	//insertion point for the staging of instances referenced by pointers
	if diagramgroupshapeFrom.ParentGroupShape != nil {
		diagramgroupshapeTo.ParentGroupShape = GongCopyBranchDiagramGroupShape(mapOrigCopy, diagramgroupshapeFrom.ParentGroupShape)
	}
	if diagramgroupshapeFrom.ParentElementShape != nil {
		diagramgroupshapeTo.ParentElementShape = GongCopyBranchElementShape(mapOrigCopy, diagramgroupshapeFrom.ParentElementShape)
	}

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _property := range diagramgroupshapeFrom.Properties {
		diagramgroupshapeTo.Properties = append(diagramgroupshapeTo.Properties, GongCopyBranchProperty(mapOrigCopy, _property))
	}

	return
}

func GongCopyBranchDiagramNoteShape(mapOrigCopy map[any]any, diagramnoteshapeFrom *DiagramNoteShape) (diagramnoteshapeTo *DiagramNoteShape) {
	var alreadyCopied bool
	diagramnoteshapeTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, diagramnoteshapeFrom)
	if alreadyCopied {
		return
	}
	diagramnoteshapeFrom.GongCopyBasicFields(diagramnoteshapeTo)

	//insertion point for the staging of instances referenced by pointers
	if diagramnoteshapeFrom.ReferencedDiagram != nil {
		diagramnoteshapeTo.ReferencedDiagram = GongCopyBranchDiagram(mapOrigCopy, diagramnoteshapeFrom.ReferencedDiagram)
	}
	if diagramnoteshapeFrom.ParentGroupShape != nil {
		diagramnoteshapeTo.ParentGroupShape = GongCopyBranchDiagramGroupShape(mapOrigCopy, diagramnoteshapeFrom.ParentGroupShape)
	}
	if diagramnoteshapeFrom.ParentElementShape != nil {
		diagramnoteshapeTo.ParentElementShape = GongCopyBranchElementShape(mapOrigCopy, diagramnoteshapeFrom.ParentElementShape)
	}

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _property := range diagramnoteshapeFrom.Properties {
		diagramnoteshapeTo.Properties = append(diagramnoteshapeTo.Properties, GongCopyBranchProperty(mapOrigCopy, _property))
	}

	return
}

func GongCopyBranchElementShape(mapOrigCopy map[any]any, elementshapeFrom *ElementShape) (elementshapeTo *ElementShape) {
	var alreadyCopied bool
	elementshapeTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, elementshapeFrom)
	if alreadyCopied {
		return
	}
	elementshapeFrom.GongCopyBasicFields(elementshapeTo)

	//insertion point for the staging of instances referenced by pointers
	if elementshapeFrom.Element != nil {
		elementshapeTo.Element = GongCopyBranchArchimateElement(mapOrigCopy, elementshapeFrom.Element)
	}
	if elementshapeFrom.ParentElementShape != nil {
		elementshapeTo.ParentElementShape = GongCopyBranchElementShape(mapOrigCopy, elementshapeFrom.ParentElementShape)
	}
	if elementshapeFrom.ParentGroupShape != nil {
		elementshapeTo.ParentGroupShape = GongCopyBranchDiagramGroupShape(mapOrigCopy, elementshapeFrom.ParentGroupShape)
	}

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _property := range elementshapeFrom.Properties {
		elementshapeTo.Properties = append(elementshapeTo.Properties, GongCopyBranchProperty(mapOrigCopy, _property))
	}

	return
}

func GongCopyBranchFolder(mapOrigCopy map[any]any, folderFrom *Folder) (folderTo *Folder) {
	var alreadyCopied bool
	folderTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, folderFrom)
	if alreadyCopied {
		return
	}
	folderFrom.GongCopyBasicFields(folderTo)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _folder := range folderFrom.SubFolders {
		folderTo.SubFolders = append(folderTo.SubFolders, GongCopyBranchFolder(mapOrigCopy, _folder))
	}
	for _, _archimateelement := range folderFrom.Elements {
		folderTo.Elements = append(folderTo.Elements, GongCopyBranchArchimateElement(mapOrigCopy, _archimateelement))
	}
	for _, _relationship := range folderFrom.Relationships {
		folderTo.Relationships = append(folderTo.Relationships, GongCopyBranchRelationship(mapOrigCopy, _relationship))
	}
	for _, _diagram := range folderFrom.Diagrams {
		folderTo.Diagrams = append(folderTo.Diagrams, GongCopyBranchDiagram(mapOrigCopy, _diagram))
	}
	for _, _property := range folderFrom.Properties {
		folderTo.Properties = append(folderTo.Properties, GongCopyBranchProperty(mapOrigCopy, _property))
	}
	for _, _folder := range folderFrom.SubFoldersWhoseNodeIsExpanded {
		folderTo.SubFoldersWhoseNodeIsExpanded = append(folderTo.SubFoldersWhoseNodeIsExpanded, GongCopyBranchFolder(mapOrigCopy, _folder))
	}
	for _, _archimateelement := range folderFrom.ElementsWhoseNodeIsExpanded {
		folderTo.ElementsWhoseNodeIsExpanded = append(folderTo.ElementsWhoseNodeIsExpanded, GongCopyBranchArchimateElement(mapOrigCopy, _archimateelement))
	}
	for _, _relationship := range folderFrom.RelationshipsWhoseNodeIsExpanded {
		folderTo.RelationshipsWhoseNodeIsExpanded = append(folderTo.RelationshipsWhoseNodeIsExpanded, GongCopyBranchRelationship(mapOrigCopy, _relationship))
	}
	for _, _diagram := range folderFrom.DiagramsWhoseNodeIsExpanded {
		folderTo.DiagramsWhoseNodeIsExpanded = append(folderTo.DiagramsWhoseNodeIsExpanded, GongCopyBranchDiagram(mapOrigCopy, _diagram))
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
	for _, _folder := range libraryFrom.Folders {
		libraryTo.Folders = append(libraryTo.Folders, GongCopyBranchFolder(mapOrigCopy, _folder))
	}
	for _, _archimateelement := range libraryFrom.Elements {
		libraryTo.Elements = append(libraryTo.Elements, GongCopyBranchArchimateElement(mapOrigCopy, _archimateelement))
	}
	for _, _relationship := range libraryFrom.Relationships {
		libraryTo.Relationships = append(libraryTo.Relationships, GongCopyBranchRelationship(mapOrigCopy, _relationship))
	}
	for _, _diagram := range libraryFrom.Diagrams {
		libraryTo.Diagrams = append(libraryTo.Diagrams, GongCopyBranchDiagram(mapOrigCopy, _diagram))
	}
	for _, _property := range libraryFrom.Properties {
		libraryTo.Properties = append(libraryTo.Properties, GongCopyBranchProperty(mapOrigCopy, _property))
	}
	for _, _library := range libraryFrom.SubLibrariesWhoseNodeIsExpanded {
		libraryTo.SubLibrariesWhoseNodeIsExpanded = append(libraryTo.SubLibrariesWhoseNodeIsExpanded, GongCopyBranchLibrary(mapOrigCopy, _library))
	}
	for _, _folder := range libraryFrom.FoldersWhoseNodeIsExpanded {
		libraryTo.FoldersWhoseNodeIsExpanded = append(libraryTo.FoldersWhoseNodeIsExpanded, GongCopyBranchFolder(mapOrigCopy, _folder))
	}
	for _, _archimateelement := range libraryFrom.ElementsWhoseNodeIsExpanded {
		libraryTo.ElementsWhoseNodeIsExpanded = append(libraryTo.ElementsWhoseNodeIsExpanded, GongCopyBranchArchimateElement(mapOrigCopy, _archimateelement))
	}
	for _, _relationship := range libraryFrom.RelationshipsWhoseNodeIsExpanded {
		libraryTo.RelationshipsWhoseNodeIsExpanded = append(libraryTo.RelationshipsWhoseNodeIsExpanded, GongCopyBranchRelationship(mapOrigCopy, _relationship))
	}
	for _, _diagram := range libraryFrom.DiagramsWhoseNodeIsExpanded {
		libraryTo.DiagramsWhoseNodeIsExpanded = append(libraryTo.DiagramsWhoseNodeIsExpanded, GongCopyBranchDiagram(mapOrigCopy, _diagram))
	}

	return
}

func GongCopyBranchProperty(mapOrigCopy map[any]any, propertyFrom *Property) (propertyTo *Property) {
	var alreadyCopied bool
	propertyTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, propertyFrom)
	if alreadyCopied {
		return
	}
	propertyFrom.GongCopyBasicFields(propertyTo)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

	return
}

func GongCopyBranchRelationship(mapOrigCopy map[any]any, relationshipFrom *Relationship) (relationshipTo *Relationship) {
	var alreadyCopied bool
	relationshipTo, alreadyCopied = __gong__copyBranchCheck(mapOrigCopy, relationshipFrom)
	if alreadyCopied {
		return
	}
	relationshipFrom.GongCopyBasicFields(relationshipTo)

	//insertion point for the staging of instances referenced by pointers
	if relationshipFrom.Source != nil {
		relationshipTo.Source = GongCopyBranchArchimateElement(mapOrigCopy, relationshipFrom.Source)
	}
	if relationshipFrom.Target != nil {
		relationshipTo.Target = GongCopyBranchArchimateElement(mapOrigCopy, relationshipFrom.Target)
	}
	if relationshipFrom.SourceRelationship != nil {
		relationshipTo.SourceRelationship = GongCopyBranchRelationship(mapOrigCopy, relationshipFrom.SourceRelationship)
	}
	if relationshipFrom.TargetRelationship != nil {
		relationshipTo.TargetRelationship = GongCopyBranchRelationship(mapOrigCopy, relationshipFrom.TargetRelationship)
	}

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _property := range relationshipFrom.Properties {
		relationshipTo.Properties = append(relationshipTo.Properties, GongCopyBranchProperty(mapOrigCopy, _property))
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
func (archimateelement *ArchimateElement) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(archimateelement) {
		return
	}

	archimateelement.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _property := range archimateelement.Properties {
		stage.UnstageBranch(_property)
	}

}

func (connectionshape *ConnectionShape) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(connectionshape) {
		return
	}

	connectionshape.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers
	if connectionshape.Relationship != nil {
		stage.UnstageBranch(connectionshape.Relationship)
	}
	if connectionshape.SourceElementShape != nil {
		stage.UnstageBranch(connectionshape.SourceElementShape)
	}
	if connectionshape.TargetElementShape != nil {
		stage.UnstageBranch(connectionshape.TargetElementShape)
	}
	if connectionshape.SourceGroupShape != nil {
		stage.UnstageBranch(connectionshape.SourceGroupShape)
	}
	if connectionshape.TargetGroupShape != nil {
		stage.UnstageBranch(connectionshape.TargetGroupShape)
	}
	if connectionshape.SourceNoteShape != nil {
		stage.UnstageBranch(connectionshape.SourceNoteShape)
	}
	if connectionshape.TargetNoteShape != nil {
		stage.UnstageBranch(connectionshape.TargetNoteShape)
	}
	if connectionshape.SourceConnectionShape != nil {
		stage.UnstageBranch(connectionshape.SourceConnectionShape)
	}
	if connectionshape.TargetConnectionShape != nil {
		stage.UnstageBranch(connectionshape.TargetConnectionShape)
	}

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _controlpointshape := range connectionshape.ControlPointShapes {
		stage.UnstageBranch(_controlpointshape)
	}
	for _, _property := range connectionshape.Properties {
		stage.UnstageBranch(_property)
	}

}

func (controlpointshape *ControlPointShape) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(controlpointshape) {
		return
	}

	controlpointshape.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

}

func (diagram *Diagram) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(diagram) {
		return
	}

	diagram.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _property := range diagram.Properties {
		stage.UnstageBranch(_property)
	}
	for _, _archimateelement := range diagram.Elements {
		stage.UnstageBranch(_archimateelement)
	}
	for _, _elementshape := range diagram.Element_Shapes {
		stage.UnstageBranch(_elementshape)
	}
	for _, _diagramgroupshape := range diagram.Group_Shapes {
		stage.UnstageBranch(_diagramgroupshape)
	}
	for _, _diagramnoteshape := range diagram.Note_Shapes {
		stage.UnstageBranch(_diagramnoteshape)
	}
	for _, _relationship := range diagram.Relationships {
		stage.UnstageBranch(_relationship)
	}
	for _, _connectionshape := range diagram.Connection_Shapes {
		stage.UnstageBranch(_connectionshape)
	}
	for _, _archimateelement := range diagram.ElementsWhoseNodeIsExpanded {
		stage.UnstageBranch(_archimateelement)
	}

}

func (diagramgroupshape *DiagramGroupShape) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(diagramgroupshape) {
		return
	}

	diagramgroupshape.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers
	if diagramgroupshape.ParentGroupShape != nil {
		stage.UnstageBranch(diagramgroupshape.ParentGroupShape)
	}
	if diagramgroupshape.ParentElementShape != nil {
		stage.UnstageBranch(diagramgroupshape.ParentElementShape)
	}

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _property := range diagramgroupshape.Properties {
		stage.UnstageBranch(_property)
	}

}

func (diagramnoteshape *DiagramNoteShape) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(diagramnoteshape) {
		return
	}

	diagramnoteshape.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers
	if diagramnoteshape.ReferencedDiagram != nil {
		stage.UnstageBranch(diagramnoteshape.ReferencedDiagram)
	}
	if diagramnoteshape.ParentGroupShape != nil {
		stage.UnstageBranch(diagramnoteshape.ParentGroupShape)
	}
	if diagramnoteshape.ParentElementShape != nil {
		stage.UnstageBranch(diagramnoteshape.ParentElementShape)
	}

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _property := range diagramnoteshape.Properties {
		stage.UnstageBranch(_property)
	}

}

func (elementshape *ElementShape) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(elementshape) {
		return
	}

	elementshape.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers
	if elementshape.Element != nil {
		stage.UnstageBranch(elementshape.Element)
	}
	if elementshape.ParentElementShape != nil {
		stage.UnstageBranch(elementshape.ParentElementShape)
	}
	if elementshape.ParentGroupShape != nil {
		stage.UnstageBranch(elementshape.ParentGroupShape)
	}

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _property := range elementshape.Properties {
		stage.UnstageBranch(_property)
	}

}

func (folder *Folder) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(folder) {
		return
	}

	folder.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _folder := range folder.SubFolders {
		stage.UnstageBranch(_folder)
	}
	for _, _archimateelement := range folder.Elements {
		stage.UnstageBranch(_archimateelement)
	}
	for _, _relationship := range folder.Relationships {
		stage.UnstageBranch(_relationship)
	}
	for _, _diagram := range folder.Diagrams {
		stage.UnstageBranch(_diagram)
	}
	for _, _property := range folder.Properties {
		stage.UnstageBranch(_property)
	}
	for _, _folder := range folder.SubFoldersWhoseNodeIsExpanded {
		stage.UnstageBranch(_folder)
	}
	for _, _archimateelement := range folder.ElementsWhoseNodeIsExpanded {
		stage.UnstageBranch(_archimateelement)
	}
	for _, _relationship := range folder.RelationshipsWhoseNodeIsExpanded {
		stage.UnstageBranch(_relationship)
	}
	for _, _diagram := range folder.DiagramsWhoseNodeIsExpanded {
		stage.UnstageBranch(_diagram)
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
	for _, _folder := range library.Folders {
		stage.UnstageBranch(_folder)
	}
	for _, _archimateelement := range library.Elements {
		stage.UnstageBranch(_archimateelement)
	}
	for _, _relationship := range library.Relationships {
		stage.UnstageBranch(_relationship)
	}
	for _, _diagram := range library.Diagrams {
		stage.UnstageBranch(_diagram)
	}
	for _, _property := range library.Properties {
		stage.UnstageBranch(_property)
	}
	for _, _library := range library.SubLibrariesWhoseNodeIsExpanded {
		stage.UnstageBranch(_library)
	}
	for _, _folder := range library.FoldersWhoseNodeIsExpanded {
		stage.UnstageBranch(_folder)
	}
	for _, _archimateelement := range library.ElementsWhoseNodeIsExpanded {
		stage.UnstageBranch(_archimateelement)
	}
	for _, _relationship := range library.RelationshipsWhoseNodeIsExpanded {
		stage.UnstageBranch(_relationship)
	}
	for _, _diagram := range library.DiagramsWhoseNodeIsExpanded {
		stage.UnstageBranch(_diagram)
	}

}

func (property *Property) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(property) {
		return
	}

	property.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers

	//insertion point for the staging of instances referenced by slice of pointers

}

func (relationship *Relationship) GongUnstageBranch(stage *Stage) {

	// check if instance is already staged
	if !stage.IsStaged(relationship) {
		return
	}

	relationship.Unstage(stage)

	//insertion point for the staging of instances referenced by pointers
	if relationship.Source != nil {
		stage.UnstageBranch(relationship.Source)
	}
	if relationship.Target != nil {
		stage.UnstageBranch(relationship.Target)
	}
	if relationship.SourceRelationship != nil {
		stage.UnstageBranch(relationship.SourceRelationship)
	}
	if relationship.TargetRelationship != nil {
		stage.UnstageBranch(relationship.TargetRelationship)
	}

	//insertion point for the staging of instances referenced by slice of pointers
	for _, _property := range relationship.Properties {
		stage.UnstageBranch(_property)
	}

}

// insertion point for pointer reconstruction from references
func (reference *ArchimateElement) GongReconstructPointersFromReferences(stage *Stage, instance *ArchimateElement) {
	// insertion point for pointers field
	// insertion point for slice of pointers field
	__gong__reconstructSliceOfPointersFromReferences(&reference.Properties, stage.Propertys_reference, instance.Properties)
}

func (reference *ConnectionShape) GongReconstructPointersFromReferences(stage *Stage, instance *ConnectionShape) {
	// insertion point for pointers field
	__gong__reconstructPointer(&reference.Relationship, stage.Relationships_reference, instance.Relationship)
	__gong__reconstructPointer(&reference.SourceElementShape, stage.ElementShapes_reference, instance.SourceElementShape)
	__gong__reconstructPointer(&reference.TargetElementShape, stage.ElementShapes_reference, instance.TargetElementShape)
	__gong__reconstructPointer(&reference.SourceGroupShape, stage.DiagramGroupShapes_reference, instance.SourceGroupShape)
	__gong__reconstructPointer(&reference.TargetGroupShape, stage.DiagramGroupShapes_reference, instance.TargetGroupShape)
	__gong__reconstructPointer(&reference.SourceNoteShape, stage.DiagramNoteShapes_reference, instance.SourceNoteShape)
	__gong__reconstructPointer(&reference.TargetNoteShape, stage.DiagramNoteShapes_reference, instance.TargetNoteShape)
	__gong__reconstructPointer(&reference.SourceConnectionShape, stage.ConnectionShapes_reference, instance.SourceConnectionShape)
	__gong__reconstructPointer(&reference.TargetConnectionShape, stage.ConnectionShapes_reference, instance.TargetConnectionShape)
	// insertion point for slice of pointers field
	__gong__reconstructSliceOfPointersFromReferences(&reference.ControlPointShapes, stage.ControlPointShapes_reference, instance.ControlPointShapes)
	__gong__reconstructSliceOfPointersFromReferences(&reference.Properties, stage.Propertys_reference, instance.Properties)
}

func (reference *ControlPointShape) GongReconstructPointersFromReferences(stage *Stage, instance *ControlPointShape) {
	// insertion point for pointers field
	// insertion point for slice of pointers field
}

func (reference *Diagram) GongReconstructPointersFromReferences(stage *Stage, instance *Diagram) {
	// insertion point for pointers field
	// insertion point for slice of pointers field
	__gong__reconstructSliceOfPointersFromReferences(&reference.Properties, stage.Propertys_reference, instance.Properties)
	__gong__reconstructSliceOfPointersFromReferences(&reference.Elements, stage.ArchimateElements_reference, instance.Elements)
	__gong__reconstructSliceOfPointersFromReferences(&reference.Element_Shapes, stage.ElementShapes_reference, instance.Element_Shapes)
	__gong__reconstructSliceOfPointersFromReferences(&reference.Group_Shapes, stage.DiagramGroupShapes_reference, instance.Group_Shapes)
	__gong__reconstructSliceOfPointersFromReferences(&reference.Note_Shapes, stage.DiagramNoteShapes_reference, instance.Note_Shapes)
	__gong__reconstructSliceOfPointersFromReferences(&reference.Relationships, stage.Relationships_reference, instance.Relationships)
	__gong__reconstructSliceOfPointersFromReferences(&reference.Connection_Shapes, stage.ConnectionShapes_reference, instance.Connection_Shapes)
	__gong__reconstructSliceOfPointersFromReferences(&reference.ElementsWhoseNodeIsExpanded, stage.ArchimateElements_reference, instance.ElementsWhoseNodeIsExpanded)
}

func (reference *DiagramGroupShape) GongReconstructPointersFromReferences(stage *Stage, instance *DiagramGroupShape) {
	// insertion point for pointers field
	__gong__reconstructPointer(&reference.ParentGroupShape, stage.DiagramGroupShapes_reference, instance.ParentGroupShape)
	__gong__reconstructPointer(&reference.ParentElementShape, stage.ElementShapes_reference, instance.ParentElementShape)
	// insertion point for slice of pointers field
	__gong__reconstructSliceOfPointersFromReferences(&reference.Properties, stage.Propertys_reference, instance.Properties)
}

func (reference *DiagramNoteShape) GongReconstructPointersFromReferences(stage *Stage, instance *DiagramNoteShape) {
	// insertion point for pointers field
	__gong__reconstructPointer(&reference.ReferencedDiagram, stage.Diagrams_reference, instance.ReferencedDiagram)
	__gong__reconstructPointer(&reference.ParentGroupShape, stage.DiagramGroupShapes_reference, instance.ParentGroupShape)
	__gong__reconstructPointer(&reference.ParentElementShape, stage.ElementShapes_reference, instance.ParentElementShape)
	// insertion point for slice of pointers field
	__gong__reconstructSliceOfPointersFromReferences(&reference.Properties, stage.Propertys_reference, instance.Properties)
}

func (reference *ElementShape) GongReconstructPointersFromReferences(stage *Stage, instance *ElementShape) {
	// insertion point for pointers field
	__gong__reconstructPointer(&reference.Element, stage.ArchimateElements_reference, instance.Element)
	__gong__reconstructPointer(&reference.ParentElementShape, stage.ElementShapes_reference, instance.ParentElementShape)
	__gong__reconstructPointer(&reference.ParentGroupShape, stage.DiagramGroupShapes_reference, instance.ParentGroupShape)
	// insertion point for slice of pointers field
	__gong__reconstructSliceOfPointersFromReferences(&reference.Properties, stage.Propertys_reference, instance.Properties)
}

func (reference *Folder) GongReconstructPointersFromReferences(stage *Stage, instance *Folder) {
	// insertion point for pointers field
	// insertion point for slice of pointers field
	__gong__reconstructSliceOfPointersFromReferences(&reference.SubFolders, stage.Folders_reference, instance.SubFolders)
	__gong__reconstructSliceOfPointersFromReferences(&reference.Elements, stage.ArchimateElements_reference, instance.Elements)
	__gong__reconstructSliceOfPointersFromReferences(&reference.Relationships, stage.Relationships_reference, instance.Relationships)
	__gong__reconstructSliceOfPointersFromReferences(&reference.Diagrams, stage.Diagrams_reference, instance.Diagrams)
	__gong__reconstructSliceOfPointersFromReferences(&reference.Properties, stage.Propertys_reference, instance.Properties)
	__gong__reconstructSliceOfPointersFromReferences(&reference.SubFoldersWhoseNodeIsExpanded, stage.Folders_reference, instance.SubFoldersWhoseNodeIsExpanded)
	__gong__reconstructSliceOfPointersFromReferences(&reference.ElementsWhoseNodeIsExpanded, stage.ArchimateElements_reference, instance.ElementsWhoseNodeIsExpanded)
	__gong__reconstructSliceOfPointersFromReferences(&reference.RelationshipsWhoseNodeIsExpanded, stage.Relationships_reference, instance.RelationshipsWhoseNodeIsExpanded)
	__gong__reconstructSliceOfPointersFromReferences(&reference.DiagramsWhoseNodeIsExpanded, stage.Diagrams_reference, instance.DiagramsWhoseNodeIsExpanded)
}

func (reference *Library) GongReconstructPointersFromReferences(stage *Stage, instance *Library) {
	// insertion point for pointers field
	// insertion point for slice of pointers field
	__gong__reconstructSliceOfPointersFromReferences(&reference.SubLibraries, stage.Librarys_reference, instance.SubLibraries)
	__gong__reconstructSliceOfPointersFromReferences(&reference.Folders, stage.Folders_reference, instance.Folders)
	__gong__reconstructSliceOfPointersFromReferences(&reference.Elements, stage.ArchimateElements_reference, instance.Elements)
	__gong__reconstructSliceOfPointersFromReferences(&reference.Relationships, stage.Relationships_reference, instance.Relationships)
	__gong__reconstructSliceOfPointersFromReferences(&reference.Diagrams, stage.Diagrams_reference, instance.Diagrams)
	__gong__reconstructSliceOfPointersFromReferences(&reference.Properties, stage.Propertys_reference, instance.Properties)
	__gong__reconstructSliceOfPointersFromReferences(&reference.SubLibrariesWhoseNodeIsExpanded, stage.Librarys_reference, instance.SubLibrariesWhoseNodeIsExpanded)
	__gong__reconstructSliceOfPointersFromReferences(&reference.FoldersWhoseNodeIsExpanded, stage.Folders_reference, instance.FoldersWhoseNodeIsExpanded)
	__gong__reconstructSliceOfPointersFromReferences(&reference.ElementsWhoseNodeIsExpanded, stage.ArchimateElements_reference, instance.ElementsWhoseNodeIsExpanded)
	__gong__reconstructSliceOfPointersFromReferences(&reference.RelationshipsWhoseNodeIsExpanded, stage.Relationships_reference, instance.RelationshipsWhoseNodeIsExpanded)
	__gong__reconstructSliceOfPointersFromReferences(&reference.DiagramsWhoseNodeIsExpanded, stage.Diagrams_reference, instance.DiagramsWhoseNodeIsExpanded)
}

func (reference *Property) GongReconstructPointersFromReferences(stage *Stage, instance *Property) {
	// insertion point for pointers field
	// insertion point for slice of pointers field
}

func (reference *Relationship) GongReconstructPointersFromReferences(stage *Stage, instance *Relationship) {
	// insertion point for pointers field
	__gong__reconstructPointer(&reference.Source, stage.ArchimateElements_reference, instance.Source)
	__gong__reconstructPointer(&reference.Target, stage.ArchimateElements_reference, instance.Target)
	__gong__reconstructPointer(&reference.SourceRelationship, stage.Relationships_reference, instance.SourceRelationship)
	__gong__reconstructPointer(&reference.TargetRelationship, stage.Relationships_reference, instance.TargetRelationship)
	// insertion point for slice of pointers field
	__gong__reconstructSliceOfPointersFromReferences(&reference.Properties, stage.Propertys_reference, instance.Properties)
}

// insertion point for pointer reconstruction from instances
func (reference *ArchimateElement) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	// insertion point for slice of pointers fields
	__gong__reconstructSliceOfPointersFromInstances(&reference.Properties, stage.Propertys_instance)
}

func (reference *ConnectionShape) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	__gong__reconstructPointerFromInstance(&reference.Relationship, stage.Relationships_instance)
	__gong__reconstructPointerFromInstance(&reference.SourceElementShape, stage.ElementShapes_instance)
	__gong__reconstructPointerFromInstance(&reference.TargetElementShape, stage.ElementShapes_instance)
	__gong__reconstructPointerFromInstance(&reference.SourceGroupShape, stage.DiagramGroupShapes_instance)
	__gong__reconstructPointerFromInstance(&reference.TargetGroupShape, stage.DiagramGroupShapes_instance)
	__gong__reconstructPointerFromInstance(&reference.SourceNoteShape, stage.DiagramNoteShapes_instance)
	__gong__reconstructPointerFromInstance(&reference.TargetNoteShape, stage.DiagramNoteShapes_instance)
	__gong__reconstructPointerFromInstance(&reference.SourceConnectionShape, stage.ConnectionShapes_instance)
	__gong__reconstructPointerFromInstance(&reference.TargetConnectionShape, stage.ConnectionShapes_instance)
	// insertion point for slice of pointers fields
	__gong__reconstructSliceOfPointersFromInstances(&reference.ControlPointShapes, stage.ControlPointShapes_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.Properties, stage.Propertys_instance)
}

func (reference *ControlPointShape) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	// insertion point for slice of pointers fields
}

func (reference *Diagram) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	// insertion point for slice of pointers fields
	__gong__reconstructSliceOfPointersFromInstances(&reference.Properties, stage.Propertys_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.Elements, stage.ArchimateElements_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.Element_Shapes, stage.ElementShapes_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.Group_Shapes, stage.DiagramGroupShapes_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.Note_Shapes, stage.DiagramNoteShapes_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.Relationships, stage.Relationships_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.Connection_Shapes, stage.ConnectionShapes_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.ElementsWhoseNodeIsExpanded, stage.ArchimateElements_instance)
}

func (reference *DiagramGroupShape) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	__gong__reconstructPointerFromInstance(&reference.ParentGroupShape, stage.DiagramGroupShapes_instance)
	__gong__reconstructPointerFromInstance(&reference.ParentElementShape, stage.ElementShapes_instance)
	// insertion point for slice of pointers fields
	__gong__reconstructSliceOfPointersFromInstances(&reference.Properties, stage.Propertys_instance)
}

func (reference *DiagramNoteShape) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	__gong__reconstructPointerFromInstance(&reference.ReferencedDiagram, stage.Diagrams_instance)
	__gong__reconstructPointerFromInstance(&reference.ParentGroupShape, stage.DiagramGroupShapes_instance)
	__gong__reconstructPointerFromInstance(&reference.ParentElementShape, stage.ElementShapes_instance)
	// insertion point for slice of pointers fields
	__gong__reconstructSliceOfPointersFromInstances(&reference.Properties, stage.Propertys_instance)
}

func (reference *ElementShape) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	__gong__reconstructPointerFromInstance(&reference.Element, stage.ArchimateElements_instance)
	__gong__reconstructPointerFromInstance(&reference.ParentElementShape, stage.ElementShapes_instance)
	__gong__reconstructPointerFromInstance(&reference.ParentGroupShape, stage.DiagramGroupShapes_instance)
	// insertion point for slice of pointers fields
	__gong__reconstructSliceOfPointersFromInstances(&reference.Properties, stage.Propertys_instance)
}

func (reference *Folder) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	// insertion point for slice of pointers fields
	__gong__reconstructSliceOfPointersFromInstances(&reference.SubFolders, stage.Folders_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.Elements, stage.ArchimateElements_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.Relationships, stage.Relationships_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.Diagrams, stage.Diagrams_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.Properties, stage.Propertys_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.SubFoldersWhoseNodeIsExpanded, stage.Folders_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.ElementsWhoseNodeIsExpanded, stage.ArchimateElements_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.RelationshipsWhoseNodeIsExpanded, stage.Relationships_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.DiagramsWhoseNodeIsExpanded, stage.Diagrams_instance)
}

func (reference *Library) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	// insertion point for slice of pointers fields
	__gong__reconstructSliceOfPointersFromInstances(&reference.SubLibraries, stage.Librarys_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.Folders, stage.Folders_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.Elements, stage.ArchimateElements_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.Relationships, stage.Relationships_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.Diagrams, stage.Diagrams_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.Properties, stage.Propertys_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.SubLibrariesWhoseNodeIsExpanded, stage.Librarys_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.FoldersWhoseNodeIsExpanded, stage.Folders_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.ElementsWhoseNodeIsExpanded, stage.ArchimateElements_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.RelationshipsWhoseNodeIsExpanded, stage.Relationships_instance)
	__gong__reconstructSliceOfPointersFromInstances(&reference.DiagramsWhoseNodeIsExpanded, stage.Diagrams_instance)
}

func (reference *Property) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	// insertion point for slice of pointers fields
}

func (reference *Relationship) GongReconstructPointersFromInstances(stage *Stage) {
	// insertion point for pointers field
	__gong__reconstructPointerFromInstance(&reference.Source, stage.ArchimateElements_instance)
	__gong__reconstructPointerFromInstance(&reference.Target, stage.ArchimateElements_instance)
	__gong__reconstructPointerFromInstance(&reference.SourceRelationship, stage.Relationships_instance)
	__gong__reconstructPointerFromInstance(&reference.TargetRelationship, stage.Relationships_instance)
	// insertion point for slice of pointers fields
	__gong__reconstructSliceOfPointersFromInstances(&reference.Properties, stage.Propertys_instance)
}

// insertion point for diff per struct
// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (archimateelement *ArchimateElement) GongDiff(stage *Stage, archimateelementOther *ArchimateElement) (diffs []string) {
	// insertion point for field diffs
	if archimateelement.Name != archimateelementOther.Name {
		diffs = append(diffs, archimateelement.GongMarshallField(stage, "Name"))
	}
	if archimateelement.ArchimateID != archimateelementOther.ArchimateID {
		diffs = append(diffs, archimateelement.GongMarshallField(stage, "ArchimateID"))
	}
	if archimateelement.Layer != archimateelementOther.Layer {
		diffs = append(diffs, archimateelement.GongMarshallField(stage, "Layer"))
	}
	if archimateelement.ElementType != archimateelementOther.ElementType {
		diffs = append(diffs, archimateelement.GongMarshallField(stage, "ElementType"))
	}
	if archimateelement.JunctionType != archimateelementOther.JunctionType {
		diffs = append(diffs, archimateelement.GongMarshallField(stage, "JunctionType"))
	}
	if archimateelement.Specialization != archimateelementOther.Specialization {
		diffs = append(diffs, archimateelement.GongMarshallField(stage, "Specialization"))
	}
	if archimateelement.Documentation != archimateelementOther.Documentation {
		diffs = append(diffs, archimateelement.GongMarshallField(stage, "Documentation"))
	}
	if ops := __gong__diffSliceOfPointers(stage, archimateelement, "Properties", archimateelementOther.Properties, archimateelement.Properties); ops != "" {
		diffs = append(diffs, ops)
	}
	if archimateelement.ComputedPrefix != archimateelementOther.ComputedPrefix {
		diffs = append(diffs, archimateelement.GongMarshallField(stage, "ComputedPrefix"))
	}
	if archimateelement.IsExpanded != archimateelementOther.IsExpanded {
		diffs = append(diffs, archimateelement.GongMarshallField(stage, "IsExpanded"))
	}
	if archimateelement.IsPropertiesNodeExpanded != archimateelementOther.IsPropertiesNodeExpanded {
		diffs = append(diffs, archimateelement.GongMarshallField(stage, "IsPropertiesNodeExpanded"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (connectionshape *ConnectionShape) GongDiff(stage *Stage, connectionshapeOther *ConnectionShape) (diffs []string) {
	// insertion point for field diffs
	if connectionshape.Name != connectionshapeOther.Name {
		diffs = append(diffs, connectionshape.GongMarshallField(stage, "Name"))
	}
	if connectionshape.ArchimateID != connectionshapeOther.ArchimateID {
		diffs = append(diffs, connectionshape.GongMarshallField(stage, "ArchimateID"))
	}
	if connectionshape.Label != connectionshapeOther.Label {
		diffs = append(diffs, connectionshape.GongMarshallField(stage, "Label"))
	}
	if connectionshape.Documentation != connectionshapeOther.Documentation {
		diffs = append(diffs, connectionshape.GongMarshallField(stage, "Documentation"))
	}
	if connectionshape.Relationship != connectionshapeOther.Relationship {
		diffs = append(diffs, connectionshape.GongMarshallField(stage, "Relationship"))
	}
	if connectionshape.SourceElementShape != connectionshapeOther.SourceElementShape {
		diffs = append(diffs, connectionshape.GongMarshallField(stage, "SourceElementShape"))
	}
	if connectionshape.TargetElementShape != connectionshapeOther.TargetElementShape {
		diffs = append(diffs, connectionshape.GongMarshallField(stage, "TargetElementShape"))
	}
	if connectionshape.SourceGroupShape != connectionshapeOther.SourceGroupShape {
		diffs = append(diffs, connectionshape.GongMarshallField(stage, "SourceGroupShape"))
	}
	if connectionshape.TargetGroupShape != connectionshapeOther.TargetGroupShape {
		diffs = append(diffs, connectionshape.GongMarshallField(stage, "TargetGroupShape"))
	}
	if connectionshape.SourceNoteShape != connectionshapeOther.SourceNoteShape {
		diffs = append(diffs, connectionshape.GongMarshallField(stage, "SourceNoteShape"))
	}
	if connectionshape.TargetNoteShape != connectionshapeOther.TargetNoteShape {
		diffs = append(diffs, connectionshape.GongMarshallField(stage, "TargetNoteShape"))
	}
	if connectionshape.SourceConnectionShape != connectionshapeOther.SourceConnectionShape {
		diffs = append(diffs, connectionshape.GongMarshallField(stage, "SourceConnectionShape"))
	}
	if connectionshape.TargetConnectionShape != connectionshapeOther.TargetConnectionShape {
		diffs = append(diffs, connectionshape.GongMarshallField(stage, "TargetConnectionShape"))
	}
	if connectionshape.IsOrthogonal != connectionshapeOther.IsOrthogonal {
		diffs = append(diffs, connectionshape.GongMarshallField(stage, "IsOrthogonal"))
	}
	if connectionshape.LineStyle != connectionshapeOther.LineStyle {
		diffs = append(diffs, connectionshape.GongMarshallField(stage, "LineStyle"))
	}
	if connectionshape.TextPosition != connectionshapeOther.TextPosition {
		diffs = append(diffs, connectionshape.GongMarshallField(stage, "TextPosition"))
	}
	if ops := __gong__diffSliceOfPointers(stage, connectionshape, "ControlPointShapes", connectionshapeOther.ControlPointShapes, connectionshape.ControlPointShapes); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, connectionshape, "Properties", connectionshapeOther.Properties, connectionshape.Properties); ops != "" {
		diffs = append(diffs, ops)
	}
	if connectionshape.StartRatio != connectionshapeOther.StartRatio {
		diffs = append(diffs, connectionshape.GongMarshallField(stage, "StartRatio"))
	}
	if connectionshape.EndRatio != connectionshapeOther.EndRatio {
		diffs = append(diffs, connectionshape.GongMarshallField(stage, "EndRatio"))
	}
	if connectionshape.StartOrientation != connectionshapeOther.StartOrientation {
		diffs = append(diffs, connectionshape.GongMarshallField(stage, "StartOrientation"))
	}
	if connectionshape.EndOrientation != connectionshapeOther.EndOrientation {
		diffs = append(diffs, connectionshape.GongMarshallField(stage, "EndOrientation"))
	}
	if connectionshape.CornerOffsetRatio != connectionshapeOther.CornerOffsetRatio {
		diffs = append(diffs, connectionshape.GongMarshallField(stage, "CornerOffsetRatio"))
	}
	if connectionshape.IsHidden != connectionshapeOther.IsHidden {
		diffs = append(diffs, connectionshape.GongMarshallField(stage, "IsHidden"))
	}
	if connectionshape.IsPresentationOverridden != connectionshapeOther.IsPresentationOverridden {
		diffs = append(diffs, connectionshape.GongMarshallField(stage, "IsPresentationOverridden"))
	}
	if connectionshape.Stroke != connectionshapeOther.Stroke {
		diffs = append(diffs, connectionshape.GongMarshallField(stage, "Stroke"))
	}
	if connectionshape.StrokeWidth != connectionshapeOther.StrokeWidth {
		diffs = append(diffs, connectionshape.GongMarshallField(stage, "StrokeWidth"))
	}
	if connectionshape.StrokeOpacity != connectionshapeOther.StrokeOpacity {
		diffs = append(diffs, connectionshape.GongMarshallField(stage, "StrokeOpacity"))
	}
	if connectionshape.StrokeDashArray != connectionshapeOther.StrokeDashArray {
		diffs = append(diffs, connectionshape.GongMarshallField(stage, "StrokeDashArray"))
	}
	if connectionshape.FontSize != connectionshapeOther.FontSize {
		diffs = append(diffs, connectionshape.GongMarshallField(stage, "FontSize"))
	}
	if connectionshape.FontColor != connectionshapeOther.FontColor {
		diffs = append(diffs, connectionshape.GongMarshallField(stage, "FontColor"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (controlpointshape *ControlPointShape) GongDiff(stage *Stage, controlpointshapeOther *ControlPointShape) (diffs []string) {
	// insertion point for field diffs
	if controlpointshape.Name != controlpointshapeOther.Name {
		diffs = append(diffs, controlpointshape.GongMarshallField(stage, "Name"))
	}
	if controlpointshape.AbsX != controlpointshapeOther.AbsX {
		diffs = append(diffs, controlpointshape.GongMarshallField(stage, "AbsX"))
	}
	if controlpointshape.AbsY != controlpointshapeOther.AbsY {
		diffs = append(diffs, controlpointshape.GongMarshallField(stage, "AbsY"))
	}
	if controlpointshape.HasAbsCoords != controlpointshapeOther.HasAbsCoords {
		diffs = append(diffs, controlpointshape.GongMarshallField(stage, "HasAbsCoords"))
	}
	if controlpointshape.X_Relative != controlpointshapeOther.X_Relative {
		diffs = append(diffs, controlpointshape.GongMarshallField(stage, "X_Relative"))
	}
	if controlpointshape.Y_Relative != controlpointshapeOther.Y_Relative {
		diffs = append(diffs, controlpointshape.GongMarshallField(stage, "Y_Relative"))
	}
	if controlpointshape.IsStartShapeTheClosestShape != controlpointshapeOther.IsStartShapeTheClosestShape {
		diffs = append(diffs, controlpointshape.GongMarshallField(stage, "IsStartShapeTheClosestShape"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (diagram *Diagram) GongDiff(stage *Stage, diagramOther *Diagram) (diffs []string) {
	// insertion point for field diffs
	if diagram.Name != diagramOther.Name {
		diffs = append(diffs, diagram.GongMarshallField(stage, "Name"))
	}
	if diagram.ArchimateID != diagramOther.ArchimateID {
		diffs = append(diffs, diagram.GongMarshallField(stage, "ArchimateID"))
	}
	if diagram.DiagramKind != diagramOther.DiagramKind {
		diffs = append(diffs, diagram.GongMarshallField(stage, "DiagramKind"))
	}
	if diagram.Viewpoint != diagramOther.Viewpoint {
		diffs = append(diffs, diagram.GongMarshallField(stage, "Viewpoint"))
	}
	if diagram.ConnectionRouterType != diagramOther.ConnectionRouterType {
		diffs = append(diffs, diagram.GongMarshallField(stage, "ConnectionRouterType"))
	}
	if diagram.Background != diagramOther.Background {
		diffs = append(diffs, diagram.GongMarshallField(stage, "Background"))
	}
	if diagram.Documentation != diagramOther.Documentation {
		diffs = append(diffs, diagram.GongMarshallField(stage, "Documentation"))
	}
	if ops := __gong__diffSliceOfPointers(stage, diagram, "Properties", diagramOther.Properties, diagram.Properties); ops != "" {
		diffs = append(diffs, ops)
	}
	if diagram.ComputedPrefix != diagramOther.ComputedPrefix {
		diffs = append(diffs, diagram.GongMarshallField(stage, "ComputedPrefix"))
	}
	if diagram.IsExpanded != diagramOther.IsExpanded {
		diffs = append(diffs, diagram.GongMarshallField(stage, "IsExpanded"))
	}
	if diagram.IsChecked != diagramOther.IsChecked {
		diffs = append(diffs, diagram.GongMarshallField(stage, "IsChecked"))
	}
	if diagram.IsEditable_ != diagramOther.IsEditable_ {
		diffs = append(diffs, diagram.GongMarshallField(stage, "IsEditable_"))
	}
	if diagram.IsShowPrefix != diagramOther.IsShowPrefix {
		diffs = append(diffs, diagram.GongMarshallField(stage, "IsShowPrefix"))
	}
	if diagram.IsInAutoLayoutMode != diagramOther.IsInAutoLayoutMode {
		diffs = append(diffs, diagram.GongMarshallField(stage, "IsInAutoLayoutMode"))
	}
	if diagram.Width != diagramOther.Width {
		diffs = append(diffs, diagram.GongMarshallField(stage, "Width"))
	}
	if diagram.Height != diagramOther.Height {
		diffs = append(diffs, diagram.GongMarshallField(stage, "Height"))
	}
	if diagram.DefaultBoxWidth != diagramOther.DefaultBoxWidth {
		diffs = append(diffs, diagram.GongMarshallField(stage, "DefaultBoxWidth"))
	}
	if diagram.DefaultBoxHeigth != diagramOther.DefaultBoxHeigth {
		diffs = append(diffs, diagram.GongMarshallField(stage, "DefaultBoxHeigth"))
	}
	if ops := __gong__diffSliceOfPointers(stage, diagram, "Elements", diagramOther.Elements, diagram.Elements); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, diagram, "Element_Shapes", diagramOther.Element_Shapes, diagram.Element_Shapes); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, diagram, "Group_Shapes", diagramOther.Group_Shapes, diagram.Group_Shapes); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, diagram, "Note_Shapes", diagramOther.Note_Shapes, diagram.Note_Shapes); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, diagram, "Relationships", diagramOther.Relationships, diagram.Relationships); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, diagram, "Connection_Shapes", diagramOther.Connection_Shapes, diagram.Connection_Shapes); ops != "" {
		diffs = append(diffs, ops)
	}
	if diagram.IsStrategyNodeExpanded != diagramOther.IsStrategyNodeExpanded {
		diffs = append(diffs, diagram.GongMarshallField(stage, "IsStrategyNodeExpanded"))
	}
	if diagram.IsBusinessNodeExpanded != diagramOther.IsBusinessNodeExpanded {
		diffs = append(diffs, diagram.GongMarshallField(stage, "IsBusinessNodeExpanded"))
	}
	if diagram.IsApplicationNodeExpanded != diagramOther.IsApplicationNodeExpanded {
		diffs = append(diffs, diagram.GongMarshallField(stage, "IsApplicationNodeExpanded"))
	}
	if diagram.IsTechnologyNodeExpanded != diagramOther.IsTechnologyNodeExpanded {
		diffs = append(diffs, diagram.GongMarshallField(stage, "IsTechnologyNodeExpanded"))
	}
	if diagram.IsPhysicalNodeExpanded != diagramOther.IsPhysicalNodeExpanded {
		diffs = append(diffs, diagram.GongMarshallField(stage, "IsPhysicalNodeExpanded"))
	}
	if diagram.IsMotivationNodeExpanded != diagramOther.IsMotivationNodeExpanded {
		diffs = append(diffs, diagram.GongMarshallField(stage, "IsMotivationNodeExpanded"))
	}
	if diagram.IsImplementationNodeExpanded != diagramOther.IsImplementationNodeExpanded {
		diffs = append(diffs, diagram.GongMarshallField(stage, "IsImplementationNodeExpanded"))
	}
	if diagram.IsOtherNodeExpanded != diagramOther.IsOtherNodeExpanded {
		diffs = append(diffs, diagram.GongMarshallField(stage, "IsOtherNodeExpanded"))
	}
	if diagram.IsRelationshipsNodeExpanded != diagramOther.IsRelationshipsNodeExpanded {
		diffs = append(diffs, diagram.GongMarshallField(stage, "IsRelationshipsNodeExpanded"))
	}
	if diagram.IsAnnotationsNodeExpanded != diagramOther.IsAnnotationsNodeExpanded {
		diffs = append(diffs, diagram.GongMarshallField(stage, "IsAnnotationsNodeExpanded"))
	}
	if ops := __gong__diffSliceOfPointers(stage, diagram, "ElementsWhoseNodeIsExpanded", diagramOther.ElementsWhoseNodeIsExpanded, diagram.ElementsWhoseNodeIsExpanded); ops != "" {
		diffs = append(diffs, ops)
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (diagramgroupshape *DiagramGroupShape) GongDiff(stage *Stage, diagramgroupshapeOther *DiagramGroupShape) (diffs []string) {
	// insertion point for field diffs
	if diagramgroupshape.Name != diagramgroupshapeOther.Name {
		diffs = append(diffs, diagramgroupshape.GongMarshallField(stage, "Name"))
	}
	if diagramgroupshape.ArchimateID != diagramgroupshapeOther.ArchimateID {
		diffs = append(diffs, diagramgroupshape.GongMarshallField(stage, "ArchimateID"))
	}
	if diagramgroupshape.Label != diagramgroupshapeOther.Label {
		diffs = append(diffs, diagramgroupshape.GongMarshallField(stage, "Label"))
	}
	if diagramgroupshape.Documentation != diagramgroupshapeOther.Documentation {
		diffs = append(diffs, diagramgroupshape.GongMarshallField(stage, "Documentation"))
	}
	if diagramgroupshape.ParentGroupShape != diagramgroupshapeOther.ParentGroupShape {
		diffs = append(diffs, diagramgroupshape.GongMarshallField(stage, "ParentGroupShape"))
	}
	if diagramgroupshape.ParentElementShape != diagramgroupshapeOther.ParentElementShape {
		diffs = append(diffs, diagramgroupshape.GongMarshallField(stage, "ParentElementShape"))
	}
	if diagramgroupshape.BorderType != diagramgroupshapeOther.BorderType {
		diffs = append(diffs, diagramgroupshape.GongMarshallField(stage, "BorderType"))
	}
	if diagramgroupshape.TextAlignment != diagramgroupshapeOther.TextAlignment {
		diffs = append(diffs, diagramgroupshape.GongMarshallField(stage, "TextAlignment"))
	}
	if diagramgroupshape.TextPosition != diagramgroupshapeOther.TextPosition {
		diffs = append(diffs, diagramgroupshape.GongMarshallField(stage, "TextPosition"))
	}
	if diagramgroupshape.IsLocked != diagramgroupshapeOther.IsLocked {
		diffs = append(diffs, diagramgroupshape.GongMarshallField(stage, "IsLocked"))
	}
	if ops := __gong__diffSliceOfPointers(stage, diagramgroupshape, "Properties", diagramgroupshapeOther.Properties, diagramgroupshape.Properties); ops != "" {
		diffs = append(diffs, ops)
	}
	if diagramgroupshape.X != diagramgroupshapeOther.X {
		diffs = append(diffs, diagramgroupshape.GongMarshallField(stage, "X"))
	}
	if diagramgroupshape.Y != diagramgroupshapeOther.Y {
		diffs = append(diffs, diagramgroupshape.GongMarshallField(stage, "Y"))
	}
	if diagramgroupshape.Width != diagramgroupshapeOther.Width {
		diffs = append(diffs, diagramgroupshape.GongMarshallField(stage, "Width"))
	}
	if diagramgroupshape.Height != diagramgroupshapeOther.Height {
		diffs = append(diffs, diagramgroupshape.GongMarshallField(stage, "Height"))
	}
	if diagramgroupshape.IsHidden != diagramgroupshapeOther.IsHidden {
		diffs = append(diffs, diagramgroupshape.GongMarshallField(stage, "IsHidden"))
	}
	if diagramgroupshape.IsPresentationOverridden != diagramgroupshapeOther.IsPresentationOverridden {
		diffs = append(diffs, diagramgroupshape.GongMarshallField(stage, "IsPresentationOverridden"))
	}
	if diagramgroupshape.Color != diagramgroupshapeOther.Color {
		diffs = append(diffs, diagramgroupshape.GongMarshallField(stage, "Color"))
	}
	if diagramgroupshape.FillOpacity != diagramgroupshapeOther.FillOpacity {
		diffs = append(diffs, diagramgroupshape.GongMarshallField(stage, "FillOpacity"))
	}
	if diagramgroupshape.Stroke != diagramgroupshapeOther.Stroke {
		diffs = append(diffs, diagramgroupshape.GongMarshallField(stage, "Stroke"))
	}
	if diagramgroupshape.StrokeWidth != diagramgroupshapeOther.StrokeWidth {
		diffs = append(diffs, diagramgroupshape.GongMarshallField(stage, "StrokeWidth"))
	}
	if diagramgroupshape.StrokeOpacity != diagramgroupshapeOther.StrokeOpacity {
		diffs = append(diffs, diagramgroupshape.GongMarshallField(stage, "StrokeOpacity"))
	}
	if diagramgroupshape.StrokeDashArray != diagramgroupshapeOther.StrokeDashArray {
		diffs = append(diffs, diagramgroupshape.GongMarshallField(stage, "StrokeDashArray"))
	}
	if diagramgroupshape.RX != diagramgroupshapeOther.RX {
		diffs = append(diffs, diagramgroupshape.GongMarshallField(stage, "RX"))
	}
	if diagramgroupshape.FontSize != diagramgroupshapeOther.FontSize {
		diffs = append(diffs, diagramgroupshape.GongMarshallField(stage, "FontSize"))
	}
	if diagramgroupshape.FontWeight != diagramgroupshapeOther.FontWeight {
		diffs = append(diffs, diagramgroupshape.GongMarshallField(stage, "FontWeight"))
	}
	if diagramgroupshape.FontColor != diagramgroupshapeOther.FontColor {
		diffs = append(diffs, diagramgroupshape.GongMarshallField(stage, "FontColor"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (diagramnoteshape *DiagramNoteShape) GongDiff(stage *Stage, diagramnoteshapeOther *DiagramNoteShape) (diffs []string) {
	// insertion point for field diffs
	if diagramnoteshape.Name != diagramnoteshapeOther.Name {
		diffs = append(diffs, diagramnoteshape.GongMarshallField(stage, "Name"))
	}
	if diagramnoteshape.ArchimateID != diagramnoteshapeOther.ArchimateID {
		diffs = append(diffs, diagramnoteshape.GongMarshallField(stage, "ArchimateID"))
	}
	if diagramnoteshape.VisualKind != diagramnoteshapeOther.VisualKind {
		diffs = append(diffs, diagramnoteshape.GongMarshallField(stage, "VisualKind"))
	}
	if diagramnoteshape.Content != diagramnoteshapeOther.Content {
		diffs = append(diffs, diagramnoteshape.GongMarshallField(stage, "Content"))
	}
	if diagramnoteshape.Notes != diagramnoteshapeOther.Notes {
		diffs = append(diffs, diagramnoteshape.GongMarshallField(stage, "Notes"))
	}
	if diagramnoteshape.ReferencedDiagram != diagramnoteshapeOther.ReferencedDiagram {
		diffs = append(diffs, diagramnoteshape.GongMarshallField(stage, "ReferencedDiagram"))
	}
	if diagramnoteshape.ParentGroupShape != diagramnoteshapeOther.ParentGroupShape {
		diffs = append(diffs, diagramnoteshape.GongMarshallField(stage, "ParentGroupShape"))
	}
	if diagramnoteshape.ParentElementShape != diagramnoteshapeOther.ParentElementShape {
		diffs = append(diffs, diagramnoteshape.GongMarshallField(stage, "ParentElementShape"))
	}
	if diagramnoteshape.BorderType != diagramnoteshapeOther.BorderType {
		diffs = append(diffs, diagramnoteshape.GongMarshallField(stage, "BorderType"))
	}
	if diagramnoteshape.TextAlignment != diagramnoteshapeOther.TextAlignment {
		diffs = append(diffs, diagramnoteshape.GongMarshallField(stage, "TextAlignment"))
	}
	if diagramnoteshape.TextPosition != diagramnoteshapeOther.TextPosition {
		diffs = append(diffs, diagramnoteshape.GongMarshallField(stage, "TextPosition"))
	}
	if diagramnoteshape.IsLocked != diagramnoteshapeOther.IsLocked {
		diffs = append(diffs, diagramnoteshape.GongMarshallField(stage, "IsLocked"))
	}
	if diagramnoteshape.ImagePath != diagramnoteshapeOther.ImagePath {
		diffs = append(diffs, diagramnoteshape.GongMarshallField(stage, "ImagePath"))
	}
	if ops := __gong__diffSliceOfPointers(stage, diagramnoteshape, "Properties", diagramnoteshapeOther.Properties, diagramnoteshape.Properties); ops != "" {
		diffs = append(diffs, ops)
	}
	if diagramnoteshape.X != diagramnoteshapeOther.X {
		diffs = append(diffs, diagramnoteshape.GongMarshallField(stage, "X"))
	}
	if diagramnoteshape.Y != diagramnoteshapeOther.Y {
		diffs = append(diffs, diagramnoteshape.GongMarshallField(stage, "Y"))
	}
	if diagramnoteshape.Width != diagramnoteshapeOther.Width {
		diffs = append(diffs, diagramnoteshape.GongMarshallField(stage, "Width"))
	}
	if diagramnoteshape.Height != diagramnoteshapeOther.Height {
		diffs = append(diffs, diagramnoteshape.GongMarshallField(stage, "Height"))
	}
	if diagramnoteshape.IsHidden != diagramnoteshapeOther.IsHidden {
		diffs = append(diffs, diagramnoteshape.GongMarshallField(stage, "IsHidden"))
	}
	if diagramnoteshape.IsPresentationOverridden != diagramnoteshapeOther.IsPresentationOverridden {
		diffs = append(diffs, diagramnoteshape.GongMarshallField(stage, "IsPresentationOverridden"))
	}
	if diagramnoteshape.Color != diagramnoteshapeOther.Color {
		diffs = append(diffs, diagramnoteshape.GongMarshallField(stage, "Color"))
	}
	if diagramnoteshape.FillOpacity != diagramnoteshapeOther.FillOpacity {
		diffs = append(diffs, diagramnoteshape.GongMarshallField(stage, "FillOpacity"))
	}
	if diagramnoteshape.Stroke != diagramnoteshapeOther.Stroke {
		diffs = append(diffs, diagramnoteshape.GongMarshallField(stage, "Stroke"))
	}
	if diagramnoteshape.StrokeWidth != diagramnoteshapeOther.StrokeWidth {
		diffs = append(diffs, diagramnoteshape.GongMarshallField(stage, "StrokeWidth"))
	}
	if diagramnoteshape.StrokeOpacity != diagramnoteshapeOther.StrokeOpacity {
		diffs = append(diffs, diagramnoteshape.GongMarshallField(stage, "StrokeOpacity"))
	}
	if diagramnoteshape.StrokeDashArray != diagramnoteshapeOther.StrokeDashArray {
		diffs = append(diffs, diagramnoteshape.GongMarshallField(stage, "StrokeDashArray"))
	}
	if diagramnoteshape.RX != diagramnoteshapeOther.RX {
		diffs = append(diffs, diagramnoteshape.GongMarshallField(stage, "RX"))
	}
	if diagramnoteshape.FontSize != diagramnoteshapeOther.FontSize {
		diffs = append(diffs, diagramnoteshape.GongMarshallField(stage, "FontSize"))
	}
	if diagramnoteshape.FontWeight != diagramnoteshapeOther.FontWeight {
		diffs = append(diffs, diagramnoteshape.GongMarshallField(stage, "FontWeight"))
	}
	if diagramnoteshape.FontColor != diagramnoteshapeOther.FontColor {
		diffs = append(diffs, diagramnoteshape.GongMarshallField(stage, "FontColor"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (elementshape *ElementShape) GongDiff(stage *Stage, elementshapeOther *ElementShape) (diffs []string) {
	// insertion point for field diffs
	if elementshape.Name != elementshapeOther.Name {
		diffs = append(diffs, elementshape.GongMarshallField(stage, "Name"))
	}
	if elementshape.ArchimateID != elementshapeOther.ArchimateID {
		diffs = append(diffs, elementshape.GongMarshallField(stage, "ArchimateID"))
	}
	if elementshape.Element != elementshapeOther.Element {
		diffs = append(diffs, elementshape.GongMarshallField(stage, "Element"))
	}
	if elementshape.ParentElementShape != elementshapeOther.ParentElementShape {
		diffs = append(diffs, elementshape.GongMarshallField(stage, "ParentElementShape"))
	}
	if elementshape.ParentGroupShape != elementshapeOther.ParentGroupShape {
		diffs = append(diffs, elementshape.GongMarshallField(stage, "ParentGroupShape"))
	}
	if elementshape.TextAlignment != elementshapeOther.TextAlignment {
		diffs = append(diffs, elementshape.GongMarshallField(stage, "TextAlignment"))
	}
	if elementshape.TextPosition != elementshapeOther.TextPosition {
		diffs = append(diffs, elementshape.GongMarshallField(stage, "TextPosition"))
	}
	if elementshape.FigureType != elementshapeOther.FigureType {
		diffs = append(diffs, elementshape.GongMarshallField(stage, "FigureType"))
	}
	if ops := __gong__diffSliceOfPointers(stage, elementshape, "Properties", elementshapeOther.Properties, elementshape.Properties); ops != "" {
		diffs = append(diffs, ops)
	}
	if elementshape.X != elementshapeOther.X {
		diffs = append(diffs, elementshape.GongMarshallField(stage, "X"))
	}
	if elementshape.Y != elementshapeOther.Y {
		diffs = append(diffs, elementshape.GongMarshallField(stage, "Y"))
	}
	if elementshape.Width != elementshapeOther.Width {
		diffs = append(diffs, elementshape.GongMarshallField(stage, "Width"))
	}
	if elementshape.Height != elementshapeOther.Height {
		diffs = append(diffs, elementshape.GongMarshallField(stage, "Height"))
	}
	if elementshape.IsHidden != elementshapeOther.IsHidden {
		diffs = append(diffs, elementshape.GongMarshallField(stage, "IsHidden"))
	}
	if elementshape.IsPresentationOverridden != elementshapeOther.IsPresentationOverridden {
		diffs = append(diffs, elementshape.GongMarshallField(stage, "IsPresentationOverridden"))
	}
	if elementshape.Color != elementshapeOther.Color {
		diffs = append(diffs, elementshape.GongMarshallField(stage, "Color"))
	}
	if elementshape.FillOpacity != elementshapeOther.FillOpacity {
		diffs = append(diffs, elementshape.GongMarshallField(stage, "FillOpacity"))
	}
	if elementshape.Stroke != elementshapeOther.Stroke {
		diffs = append(diffs, elementshape.GongMarshallField(stage, "Stroke"))
	}
	if elementshape.StrokeWidth != elementshapeOther.StrokeWidth {
		diffs = append(diffs, elementshape.GongMarshallField(stage, "StrokeWidth"))
	}
	if elementshape.StrokeOpacity != elementshapeOther.StrokeOpacity {
		diffs = append(diffs, elementshape.GongMarshallField(stage, "StrokeOpacity"))
	}
	if elementshape.StrokeDashArray != elementshapeOther.StrokeDashArray {
		diffs = append(diffs, elementshape.GongMarshallField(stage, "StrokeDashArray"))
	}
	if elementshape.RX != elementshapeOther.RX {
		diffs = append(diffs, elementshape.GongMarshallField(stage, "RX"))
	}
	if elementshape.FontSize != elementshapeOther.FontSize {
		diffs = append(diffs, elementshape.GongMarshallField(stage, "FontSize"))
	}
	if elementshape.FontWeight != elementshapeOther.FontWeight {
		diffs = append(diffs, elementshape.GongMarshallField(stage, "FontWeight"))
	}
	if elementshape.FontColor != elementshapeOther.FontColor {
		diffs = append(diffs, elementshape.GongMarshallField(stage, "FontColor"))
	}
	if elementshape.IsLayoutDirectionDifferent != elementshapeOther.IsLayoutDirectionDifferent {
		diffs = append(diffs, elementshape.GongMarshallField(stage, "IsLayoutDirectionDifferent"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (folder *Folder) GongDiff(stage *Stage, folderOther *Folder) (diffs []string) {
	// insertion point for field diffs
	if folder.Name != folderOther.Name {
		diffs = append(diffs, folder.GongMarshallField(stage, "Name"))
	}
	if folder.ArchimateID != folderOther.ArchimateID {
		diffs = append(diffs, folder.GongMarshallField(stage, "ArchimateID"))
	}
	if folder.FolderType != folderOther.FolderType {
		diffs = append(diffs, folder.GongMarshallField(stage, "FolderType"))
	}
	if folder.Documentation != folderOther.Documentation {
		diffs = append(diffs, folder.GongMarshallField(stage, "Documentation"))
	}
	if ops := __gong__diffSliceOfPointers(stage, folder, "SubFolders", folderOther.SubFolders, folder.SubFolders); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, folder, "Elements", folderOther.Elements, folder.Elements); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, folder, "Relationships", folderOther.Relationships, folder.Relationships); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, folder, "Diagrams", folderOther.Diagrams, folder.Diagrams); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, folder, "Properties", folderOther.Properties, folder.Properties); ops != "" {
		diffs = append(diffs, ops)
	}
	if folder.ComputedPrefix != folderOther.ComputedPrefix {
		diffs = append(diffs, folder.GongMarshallField(stage, "ComputedPrefix"))
	}
	if folder.IsExpanded != folderOther.IsExpanded {
		diffs = append(diffs, folder.GongMarshallField(stage, "IsExpanded"))
	}
	if ops := __gong__diffSliceOfPointers(stage, folder, "SubFoldersWhoseNodeIsExpanded", folderOther.SubFoldersWhoseNodeIsExpanded, folder.SubFoldersWhoseNodeIsExpanded); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, folder, "ElementsWhoseNodeIsExpanded", folderOther.ElementsWhoseNodeIsExpanded, folder.ElementsWhoseNodeIsExpanded); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, folder, "RelationshipsWhoseNodeIsExpanded", folderOther.RelationshipsWhoseNodeIsExpanded, folder.RelationshipsWhoseNodeIsExpanded); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, folder, "DiagramsWhoseNodeIsExpanded", folderOther.DiagramsWhoseNodeIsExpanded, folder.DiagramsWhoseNodeIsExpanded); ops != "" {
		diffs = append(diffs, ops)
	}
	if folder.IsPropertiesNodeExpanded != folderOther.IsPropertiesNodeExpanded {
		diffs = append(diffs, folder.GongMarshallField(stage, "IsPropertiesNodeExpanded"))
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
	if library.ArchimateID != libraryOther.ArchimateID {
		diffs = append(diffs, library.GongMarshallField(stage, "ArchimateID"))
	}
	if library.Version != libraryOther.Version {
		diffs = append(diffs, library.GongMarshallField(stage, "Version"))
	}
	if library.Purpose != libraryOther.Purpose {
		diffs = append(diffs, library.GongMarshallField(stage, "Purpose"))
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
	if ops := __gong__diffSliceOfPointers(stage, library, "Folders", libraryOther.Folders, library.Folders); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, library, "Elements", libraryOther.Elements, library.Elements); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, library, "Relationships", libraryOther.Relationships, library.Relationships); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, library, "Diagrams", libraryOther.Diagrams, library.Diagrams); ops != "" {
		diffs = append(diffs, ops)
	}
	if ops := __gong__diffSliceOfPointers(stage, library, "Properties", libraryOther.Properties, library.Properties); ops != "" {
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
	if library.IsFoldersNodeExpanded != libraryOther.IsFoldersNodeExpanded {
		diffs = append(diffs, library.GongMarshallField(stage, "IsFoldersNodeExpanded"))
	}
	if ops := __gong__diffSliceOfPointers(stage, library, "FoldersWhoseNodeIsExpanded", libraryOther.FoldersWhoseNodeIsExpanded, library.FoldersWhoseNodeIsExpanded); ops != "" {
		diffs = append(diffs, ops)
	}
	if library.IsElementsNodeExpanded != libraryOther.IsElementsNodeExpanded {
		diffs = append(diffs, library.GongMarshallField(stage, "IsElementsNodeExpanded"))
	}
	if ops := __gong__diffSliceOfPointers(stage, library, "ElementsWhoseNodeIsExpanded", libraryOther.ElementsWhoseNodeIsExpanded, library.ElementsWhoseNodeIsExpanded); ops != "" {
		diffs = append(diffs, ops)
	}
	if library.IsRelationshipsNodeExpanded != libraryOther.IsRelationshipsNodeExpanded {
		diffs = append(diffs, library.GongMarshallField(stage, "IsRelationshipsNodeExpanded"))
	}
	if ops := __gong__diffSliceOfPointers(stage, library, "RelationshipsWhoseNodeIsExpanded", libraryOther.RelationshipsWhoseNodeIsExpanded, library.RelationshipsWhoseNodeIsExpanded); ops != "" {
		diffs = append(diffs, ops)
	}
	if library.IsDiagramsNodeExpanded != libraryOther.IsDiagramsNodeExpanded {
		diffs = append(diffs, library.GongMarshallField(stage, "IsDiagramsNodeExpanded"))
	}
	if ops := __gong__diffSliceOfPointers(stage, library, "DiagramsWhoseNodeIsExpanded", libraryOther.DiagramsWhoseNodeIsExpanded, library.DiagramsWhoseNodeIsExpanded); ops != "" {
		diffs = append(diffs, ops)
	}
	if library.IsPropertiesNodeExpanded != libraryOther.IsPropertiesNodeExpanded {
		diffs = append(diffs, library.GongMarshallField(stage, "IsPropertiesNodeExpanded"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (property *Property) GongDiff(stage *Stage, propertyOther *Property) (diffs []string) {
	// insertion point for field diffs
	if property.Name != propertyOther.Name {
		diffs = append(diffs, property.GongMarshallField(stage, "Name"))
	}
	if property.Value != propertyOther.Value {
		diffs = append(diffs, property.GongMarshallField(stage, "Value"))
	}
	if property.ComputedPrefix != propertyOther.ComputedPrefix {
		diffs = append(diffs, property.GongMarshallField(stage, "ComputedPrefix"))
	}
	if property.IsExpanded != propertyOther.IsExpanded {
		diffs = append(diffs, property.GongMarshallField(stage, "IsExpanded"))
	}

	return
}

// GongDiff computes the diff between the instance and another instance of same gong struct type
// and returns the list of differences as strings
func (relationship *Relationship) GongDiff(stage *Stage, relationshipOther *Relationship) (diffs []string) {
	// insertion point for field diffs
	if relationship.Name != relationshipOther.Name {
		diffs = append(diffs, relationship.GongMarshallField(stage, "Name"))
	}
	if relationship.ArchimateID != relationshipOther.ArchimateID {
		diffs = append(diffs, relationship.GongMarshallField(stage, "ArchimateID"))
	}
	if relationship.RelationshipType != relationshipOther.RelationshipType {
		diffs = append(diffs, relationship.GongMarshallField(stage, "RelationshipType"))
	}
	if relationship.Source != relationshipOther.Source {
		diffs = append(diffs, relationship.GongMarshallField(stage, "Source"))
	}
	if relationship.Target != relationshipOther.Target {
		diffs = append(diffs, relationship.GongMarshallField(stage, "Target"))
	}
	if relationship.SourceRelationship != relationshipOther.SourceRelationship {
		diffs = append(diffs, relationship.GongMarshallField(stage, "SourceRelationship"))
	}
	if relationship.TargetRelationship != relationshipOther.TargetRelationship {
		diffs = append(diffs, relationship.GongMarshallField(stage, "TargetRelationship"))
	}
	if relationship.AccessType != relationshipOther.AccessType {
		diffs = append(diffs, relationship.GongMarshallField(stage, "AccessType"))
	}
	if relationship.InfluenceStrength != relationshipOther.InfluenceStrength {
		diffs = append(diffs, relationship.GongMarshallField(stage, "InfluenceStrength"))
	}
	if relationship.IsDirected != relationshipOther.IsDirected {
		diffs = append(diffs, relationship.GongMarshallField(stage, "IsDirected"))
	}
	if relationship.Specialization != relationshipOther.Specialization {
		diffs = append(diffs, relationship.GongMarshallField(stage, "Specialization"))
	}
	if relationship.Documentation != relationshipOther.Documentation {
		diffs = append(diffs, relationship.GongMarshallField(stage, "Documentation"))
	}
	if ops := __gong__diffSliceOfPointers(stage, relationship, "Properties", relationshipOther.Properties, relationship.Properties); ops != "" {
		diffs = append(diffs, ops)
	}
	if relationship.ComputedPrefix != relationshipOther.ComputedPrefix {
		diffs = append(diffs, relationship.GongMarshallField(stage, "ComputedPrefix"))
	}
	if relationship.IsExpanded != relationshipOther.IsExpanded {
		diffs = append(diffs, relationship.GongMarshallField(stage, "IsExpanded"))
	}
	if relationship.IsPropertiesNodeExpanded != relationshipOther.IsPropertiesNodeExpanded {
		diffs = append(diffs, relationship.GongMarshallField(stage, "IsPropertiesNodeExpanded"))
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
	case *ArchimateElement:
		if inst != nil {
			return stage.ArchimateElements_reference[inst]
		}
	case *ConnectionShape:
		if inst != nil {
			return stage.ConnectionShapes_reference[inst]
		}
	case *ControlPointShape:
		if inst != nil {
			return stage.ControlPointShapes_reference[inst]
		}
	case *Diagram:
		if inst != nil {
			return stage.Diagrams_reference[inst]
		}
	case *DiagramGroupShape:
		if inst != nil {
			return stage.DiagramGroupShapes_reference[inst]
		}
	case *DiagramNoteShape:
		if inst != nil {
			return stage.DiagramNoteShapes_reference[inst]
		}
	case *ElementShape:
		if inst != nil {
			return stage.ElementShapes_reference[inst]
		}
	case *Folder:
		if inst != nil {
			return stage.Folders_reference[inst]
		}
	case *Library:
		if inst != nil {
			return stage.Librarys_reference[inst]
		}
	case *Property:
		if inst != nil {
			return stage.Propertys_reference[inst]
		}
	case *Relationship:
		if inst != nil {
			return stage.Relationships_reference[inst]
		}
	default:
		_ = inst
	}
	return nil
}

func (stage *Stage) __gong__lookupInstance(v any) any {
	switch ref := v.(type) { // insertion point for instance lookup
	case *ArchimateElement:
		if ref != nil {
			if inst, ok := stage.ArchimateElements_instance[ref]; ok {
				return inst
			}
		}
	case *ConnectionShape:
		if ref != nil {
			if inst, ok := stage.ConnectionShapes_instance[ref]; ok {
				return inst
			}
		}
	case *ControlPointShape:
		if ref != nil {
			if inst, ok := stage.ControlPointShapes_instance[ref]; ok {
				return inst
			}
		}
	case *Diagram:
		if ref != nil {
			if inst, ok := stage.Diagrams_instance[ref]; ok {
				return inst
			}
		}
	case *DiagramGroupShape:
		if ref != nil {
			if inst, ok := stage.DiagramGroupShapes_instance[ref]; ok {
				return inst
			}
		}
	case *DiagramNoteShape:
		if ref != nil {
			if inst, ok := stage.DiagramNoteShapes_instance[ref]; ok {
				return inst
			}
		}
	case *ElementShape:
		if ref != nil {
			if inst, ok := stage.ElementShapes_instance[ref]; ok {
				return inst
			}
		}
	case *Folder:
		if ref != nil {
			if inst, ok := stage.Folders_instance[ref]; ok {
				return inst
			}
		}
	case *Library:
		if ref != nil {
			if inst, ok := stage.Librarys_instance[ref]; ok {
				return inst
			}
		}
	case *Property:
		if ref != nil {
			if inst, ok := stage.Propertys_instance[ref]; ok {
				return inst
			}
		}
	case *Relationship:
		if ref != nil {
			if inst, ok := stage.Relationships_instance[ref]; ok {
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
