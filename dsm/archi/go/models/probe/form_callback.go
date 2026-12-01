// generated code - do not edit
package probe

import (
	form "github.com/fullstack-lang/gong/lib/form/go/models"
	gongprobe "github.com/fullstack-lang/gong/pkg/runtime/probe"

	"github.com/fullstack-lang/gong/dsm/archi/go/models"
	structure "github.com/fullstack-lang/gong/dsm/structure/go/models"
	process "github.com/fullstack-lang/gong/dsm/process/go/models"
)

type FormCallbackIF = gongprobe.FormCallbackIF

type functionalStageSetFormCallback struct {
	onSave func()
}

func (cb *functionalStageSetFormCallback) OnSave() {
	if cb.onSave != nil {
		cb.onSave()
	}
}

func saveStageSet_DataCorrespondence_Stage(
	inst *models.DataCorrespondence,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "MappingKind":
			StageSetFormDivEnumStringFieldToField(&inst.MappingKind, formDiv)
		case "TransformationRule":
			FormDivBasicFieldToField(&inst.TransformationRule, formDiv)
		case "ProcessDatas":
			StageSetFormDivSliceOfPointersToField(inst, "ProcessDatas", &inst.ProcessDatas, func() []*process.Data { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Data]() }, formDiv, probe)
		case "StructureDatas":
			StageSetFormDivSliceOfPointersToField(inst, "StructureDatas", &inst.StructureDatas, func() []*structure.Data { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Data]() }, formDiv, probe)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&inst.ComputedPrefix, formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&inst.IsExpanded, formDiv)
		}
	}
}

func saveStageSet_DataCorrespondenceShape_Stage(
	inst *models.DataCorrespondenceShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "DataCorrespondence":
			StageSetFormDivSelectFieldToField(&inst.DataCorrespondence, probe.stageOfInterest.GetInstancesSet[*models.DataCorrespondence](), formDiv)
		case "X":
			FormDivBasicFieldToField(&inst.X, formDiv)
		case "Y":
			FormDivBasicFieldToField(&inst.Y, formDiv)
		case "Width":
			FormDivBasicFieldToField(&inst.Width, formDiv)
		case "Height":
			FormDivBasicFieldToField(&inst.Height, formDiv)
		case "IsHidden":
			FormDivBasicFieldToField(&inst.IsHidden, formDiv)
		case "IsPresentationOverridden":
			FormDivBasicFieldToField(&inst.IsPresentationOverridden, formDiv)
		case "Color":
			FormDivBasicFieldToField(&inst.Color, formDiv)
		case "FillOpacity":
			FormDivBasicFieldToField(&inst.FillOpacity, formDiv)
		case "Stroke":
			FormDivBasicFieldToField(&inst.Stroke, formDiv)
		case "StrokeWidth":
			FormDivBasicFieldToField(&inst.StrokeWidth, formDiv)
		case "StrokeOpacity":
			FormDivBasicFieldToField(&inst.StrokeOpacity, formDiv)
		case "StrokeDashArray":
			FormDivBasicFieldToField(&inst.StrokeDashArray, formDiv)
		case "RX":
			FormDivBasicFieldToField(&inst.RX, formDiv)
		case "FontSize":
			FormDivBasicFieldToField(&inst.FontSize, formDiv)
		case "FontWeight":
			FormDivBasicFieldToField(&inst.FontWeight, formDiv)
		case "FontColor":
			FormDivBasicFieldToField(&inst.FontColor, formDiv)
		case "IsLayoutDirectionDifferent":
			FormDivBasicFieldToField(&inst.IsLayoutDirectionDifferent, formDiv)
		}
	}
}

func saveStageSet_DiagramArchi_Stage(
	inst *models.DiagramArchi,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&inst.ComputedPrefix, formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&inst.IsExpanded, formDiv)
		case "IsChecked":
			FormDivBasicFieldToField(&inst.IsChecked, formDiv)
		case "IsEditable_":
			FormDivBasicFieldToField(&inst.IsEditable_, formDiv)
		case "IsShowPrefix":
			FormDivBasicFieldToField(&inst.IsShowPrefix, formDiv)
		case "IsInAutoLayoutMode":
			FormDivBasicFieldToField(&inst.IsInAutoLayoutMode, formDiv)
		case "Width":
			FormDivBasicFieldToField(&inst.Width, formDiv)
		case "Height":
			FormDivBasicFieldToField(&inst.Height, formDiv)
		case "DefaultBoxWidth":
			FormDivBasicFieldToField(&inst.DefaultBoxWidth, formDiv)
		case "DefaultBoxHeigth":
			FormDivBasicFieldToField(&inst.DefaultBoxHeigth, formDiv)
		case "ResourceAllocations":
			FormDivSliceOfPointersToField(inst, "ResourceAllocations", &inst.ResourceAllocations, formDiv, probe)
		case "ResourceAllocation_Shapes":
			FormDivSliceOfPointersToField(inst, "ResourceAllocation_Shapes", &inst.ResourceAllocation_Shapes, formDiv, probe)
		case "DataCorrespondences":
			FormDivSliceOfPointersToField(inst, "DataCorrespondences", &inst.DataCorrespondences, formDiv, probe)
		case "DataCorrespondence_Shapes":
			FormDivSliceOfPointersToField(inst, "DataCorrespondence_Shapes", &inst.DataCorrespondence_Shapes, formDiv, probe)
		case "IsResourceAllocationsNodeExpanded":
			FormDivBasicFieldToField(&inst.IsResourceAllocationsNodeExpanded, formDiv)
		case "IsDataCorrespondencesNodeExpanded":
			FormDivBasicFieldToField(&inst.IsDataCorrespondencesNodeExpanded, formDiv)
		}
	}
}

func saveStageSet_Library_Stage(
	inst *models.Library,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&inst.ComputedPrefix, formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&inst.IsExpanded, formDiv)
		case "SubLibraries":
			FormDivSliceOfPointersToField(inst, "SubLibraries", &inst.SubLibraries, formDiv, probe)
		case "ResourceAllocations":
			FormDivSliceOfPointersToField(inst, "ResourceAllocations", &inst.ResourceAllocations, formDiv, probe)
		case "DataCorrespondences":
			FormDivSliceOfPointersToField(inst, "DataCorrespondences", &inst.DataCorrespondences, formDiv, probe)
		case "Diagrams":
			FormDivSliceOfPointersToField(inst, "Diagrams", &inst.Diagrams, formDiv, probe)
		case "IsRootLibrary":
			FormDivBasicFieldToField(&inst.IsRootLibrary, formDiv)
		case "NbPixPerCharacter":
			FormDivBasicFieldToField(&inst.NbPixPerCharacter, formDiv)
		case "LogoSVGFile":
			FormDivBasicFieldToField(&inst.LogoSVGFile, formDiv)
		case "IsSubLibrariesNodeExpanded":
			FormDivBasicFieldToField(&inst.IsSubLibrariesNodeExpanded, formDiv)
		case "SubLibrariesWhoseNodeIsExpanded":
			FormDivSliceOfPointersToField(inst, "SubLibrariesWhoseNodeIsExpanded", &inst.SubLibrariesWhoseNodeIsExpanded, formDiv, probe)
		case "IsResourceAllocationsNodeExpanded":
			FormDivBasicFieldToField(&inst.IsResourceAllocationsNodeExpanded, formDiv)
		case "ResourceAllocationsWhoseNodeIsExpanded":
			FormDivSliceOfPointersToField(inst, "ResourceAllocationsWhoseNodeIsExpanded", &inst.ResourceAllocationsWhoseNodeIsExpanded, formDiv, probe)
		case "IsDataCorrespondencesNodeExpanded":
			FormDivBasicFieldToField(&inst.IsDataCorrespondencesNodeExpanded, formDiv)
		case "DataCorrespondencesWhoseNodeIsExpanded":
			FormDivSliceOfPointersToField(inst, "DataCorrespondencesWhoseNodeIsExpanded", &inst.DataCorrespondencesWhoseNodeIsExpanded, formDiv, probe)
		case "IsDiagramsNodeExpanded":
			FormDivBasicFieldToField(&inst.IsDiagramsNodeExpanded, formDiv)
		case "DiagramsWhoseNodeIsExpanded":
			FormDivSliceOfPointersToField(inst, "DiagramsWhoseNodeIsExpanded", &inst.DiagramsWhoseNodeIsExpanded, formDiv, probe)
		}
	}
}

func saveStageSet_ResourceAllocation_Stage(
	inst *models.ResourceAllocation,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Role":
			StageSetFormDivEnumStringFieldToField(&inst.Role, formDiv)
		case "Rationale":
			FormDivBasicFieldToField(&inst.Rationale, formDiv)
		case "ProcessParticipants":
			StageSetFormDivSliceOfPointersToField(inst, "ProcessParticipants", &inst.ProcessParticipants, func() []*process.Participant { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Participant]() }, formDiv, probe)
		case "ProcessResources":
			StageSetFormDivSliceOfPointersToField(inst, "ProcessResources", &inst.ProcessResources, func() []*process.Resource { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Resource]() }, formDiv, probe)
		case "StructureSystems":
			StageSetFormDivSliceOfPointersToField(inst, "StructureSystems", &inst.StructureSystems, func() []*structure.System { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.System]() }, formDiv, probe)
		case "StructureParts":
			StageSetFormDivSliceOfPointersToField(inst, "StructureParts", &inst.StructureParts, func() []*structure.Part { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Part]() }, formDiv, probe)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&inst.ComputedPrefix, formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&inst.IsExpanded, formDiv)
		}
	}
}

func saveStageSet_ResourceAllocationShape_Stage(
	inst *models.ResourceAllocationShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "ResourceAllocation":
			StageSetFormDivSelectFieldToField(&inst.ResourceAllocation, probe.stageOfInterest.GetInstancesSet[*models.ResourceAllocation](), formDiv)
		case "X":
			FormDivBasicFieldToField(&inst.X, formDiv)
		case "Y":
			FormDivBasicFieldToField(&inst.Y, formDiv)
		case "Width":
			FormDivBasicFieldToField(&inst.Width, formDiv)
		case "Height":
			FormDivBasicFieldToField(&inst.Height, formDiv)
		case "IsHidden":
			FormDivBasicFieldToField(&inst.IsHidden, formDiv)
		case "IsPresentationOverridden":
			FormDivBasicFieldToField(&inst.IsPresentationOverridden, formDiv)
		case "Color":
			FormDivBasicFieldToField(&inst.Color, formDiv)
		case "FillOpacity":
			FormDivBasicFieldToField(&inst.FillOpacity, formDiv)
		case "Stroke":
			FormDivBasicFieldToField(&inst.Stroke, formDiv)
		case "StrokeWidth":
			FormDivBasicFieldToField(&inst.StrokeWidth, formDiv)
		case "StrokeOpacity":
			FormDivBasicFieldToField(&inst.StrokeOpacity, formDiv)
		case "StrokeDashArray":
			FormDivBasicFieldToField(&inst.StrokeDashArray, formDiv)
		case "RX":
			FormDivBasicFieldToField(&inst.RX, formDiv)
		case "FontSize":
			FormDivBasicFieldToField(&inst.FontSize, formDiv)
		case "FontWeight":
			FormDivBasicFieldToField(&inst.FontWeight, formDiv)
		case "FontColor":
			FormDivBasicFieldToField(&inst.FontColor, formDiv)
		case "IsLayoutDirectionDifferent":
			FormDivBasicFieldToField(&inst.IsLayoutDirectionDifferent, formDiv)
		}
	}
}

func saveStageSet_AllocatedResourceShape_StructureStage(
	inst *structure.AllocatedResourceShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Part":
			StageSetFormDivSelectFieldToField(&inst.Part, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.Part](), formDiv)
		case "Resource":
			StageSetFormDivSelectFieldToField(&inst.Resource, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.Resource](), formDiv)
		}
	}
}

func saveStageSet_AllocatedSystemShape_StructureStage(
	inst *structure.AllocatedSystemShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Part":
			StageSetFormDivSelectFieldToField(&inst.Part, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.Part](), formDiv)
		case "System":
			StageSetFormDivSelectFieldToField(&inst.System, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.System](), formDiv)
		}
	}
}

func saveStageSet_ControlFlow_StructureStage(
	inst *structure.ControlFlow,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&inst.ComputedPrefix, formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&inst.IsExpanded, formDiv)
		case "Start":
			StageSetFormDivSelectFieldToField(&inst.Start, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.Port](), formDiv)
		case "End":
			StageSetFormDivSelectFieldToField(&inst.End, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.Port](), formDiv)
		}
	}
}

func saveStageSet_ControlFlowShape_StructureStage(
	inst *structure.ControlFlowShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "ControlFlow":
			StageSetFormDivSelectFieldToField(&inst.ControlFlow, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.ControlFlow](), formDiv)
		case "ParentPartShape":
			StageSetFormDivSelectFieldToField(&inst.ParentPartShape, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.PartShape](), formDiv)
		case "StartRatio":
			FormDivBasicFieldToField(&inst.StartRatio, formDiv)
		case "EndRatio":
			FormDivBasicFieldToField(&inst.EndRatio, formDiv)
		case "StartOrientation":
			StageSetFormDivEnumStringFieldToField(&inst.StartOrientation, formDiv)
		case "EndOrientation":
			StageSetFormDivEnumStringFieldToField(&inst.EndOrientation, formDiv)
		case "CornerOffsetRatio":
			FormDivBasicFieldToField(&inst.CornerOffsetRatio, formDiv)
		case "IsHidden":
			FormDivBasicFieldToField(&inst.IsHidden, formDiv)
		case "IsPresentationOverridden":
			FormDivBasicFieldToField(&inst.IsPresentationOverridden, formDiv)
		case "Stroke":
			FormDivBasicFieldToField(&inst.Stroke, formDiv)
		case "StrokeWidth":
			FormDivBasicFieldToField(&inst.StrokeWidth, formDiv)
		case "StrokeOpacity":
			FormDivBasicFieldToField(&inst.StrokeOpacity, formDiv)
		case "StrokeDashArray":
			FormDivBasicFieldToField(&inst.StrokeDashArray, formDiv)
		case "FontSize":
			FormDivBasicFieldToField(&inst.FontSize, formDiv)
		case "FontColor":
			FormDivBasicFieldToField(&inst.FontColor, formDiv)
		}
	}
}

func saveStageSet_ControlPointShape_StructureStage(
	inst *structure.ControlPointShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "X_Relative":
			FormDivBasicFieldToField(&inst.X_Relative, formDiv)
		case "Y_Relative":
			FormDivBasicFieldToField(&inst.Y_Relative, formDiv)
		case "IsStartShapeTheClosestShape":
			FormDivBasicFieldToField(&inst.IsStartShapeTheClosestShape, formDiv)
		}
	}
}

func saveStageSet_Data_StructureStage(
	inst *structure.Data,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Acronym":
			FormDivBasicFieldToField(&inst.Acronym, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "SubDatas":
			StageSetFormDivSliceOfPointersToField(inst, "SubDatas", &inst.SubDatas, func() []*structure.Data { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Data]() }, formDiv, probe)
		case "IsSubDatasNodeExpanded":
			FormDivBasicFieldToField(&inst.IsSubDatasNodeExpanded, formDiv)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&inst.ComputedPrefix, formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&inst.IsExpanded, formDiv)
		case "SVG_Path":
			FormDivBasicFieldToField(&inst.SVG_Path, formDiv)
		case "InverseAppliedScaling":
			FormDivBasicFieldToField(&inst.InverseAppliedScaling, formDiv)
		}
	}
}

func saveStageSet_DataFlow_StructureStage(
	inst *structure.DataFlow,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "StartPort":
			StageSetFormDivSelectFieldToField(&inst.StartPort, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.Port](), formDiv)
		case "EndPort":
			StageSetFormDivSelectFieldToField(&inst.EndPort, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.Port](), formDiv)
		case "StartExternalPart":
			StageSetFormDivSelectFieldToField(&inst.StartExternalPart, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.Part](), formDiv)
		case "EndExternalPart":
			StageSetFormDivSelectFieldToField(&inst.EndExternalPart, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.Part](), formDiv)
		case "Datas":
			StageSetFormDivSliceOfPointersToField(inst, "Datas", &inst.Datas, func() []*structure.Data { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Data]() }, formDiv, probe)
		case "Protocol":
			StageSetFormDivSelectFieldToField(&inst.Protocol, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.Protocol](), formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Direction":
			StageSetFormDivEnumStringFieldToField(&inst.Direction, formDiv)
		case "IsDatasNodeExpanded":
			FormDivBasicFieldToField(&inst.IsDatasNodeExpanded, formDiv)
		case "IsProtocolNodeExpanded":
			FormDivBasicFieldToField(&inst.IsProtocolNodeExpanded, formDiv)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&inst.ComputedPrefix, formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&inst.IsExpanded, formDiv)
		case "Type":
			StageSetFormDivEnumStringFieldToField(&inst.Type, formDiv)
		}
	}
}

func saveStageSet_DataFlowShape_StructureStage(
	inst *structure.DataFlowShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "DataFlow":
			StageSetFormDivSelectFieldToField(&inst.DataFlow, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.DataFlow](), formDiv)
		case "ParentPartShape":
			StageSetFormDivSelectFieldToField(&inst.ParentPartShape, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.PartShape](), formDiv)
		case "StartPortShape":
			StageSetFormDivSelectFieldToField(&inst.StartPortShape, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.PortShape](), formDiv)
		case "EndPortShape":
			StageSetFormDivSelectFieldToField(&inst.EndPortShape, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.PortShape](), formDiv)
		case "IsProtocolNodeExpanded":
			FormDivBasicFieldToField(&inst.IsProtocolNodeExpanded, formDiv)
		case "IsOrthogonal":
			FormDivBasicFieldToField(&inst.IsOrthogonal, formDiv)
		case "StartRatio":
			FormDivBasicFieldToField(&inst.StartRatio, formDiv)
		case "EndRatio":
			FormDivBasicFieldToField(&inst.EndRatio, formDiv)
		case "StartOrientation":
			StageSetFormDivEnumStringFieldToField(&inst.StartOrientation, formDiv)
		case "EndOrientation":
			StageSetFormDivEnumStringFieldToField(&inst.EndOrientation, formDiv)
		case "CornerOffsetRatio":
			FormDivBasicFieldToField(&inst.CornerOffsetRatio, formDiv)
		case "IsHidden":
			FormDivBasicFieldToField(&inst.IsHidden, formDiv)
		case "IsPresentationOverridden":
			FormDivBasicFieldToField(&inst.IsPresentationOverridden, formDiv)
		case "Stroke":
			FormDivBasicFieldToField(&inst.Stroke, formDiv)
		case "StrokeWidth":
			FormDivBasicFieldToField(&inst.StrokeWidth, formDiv)
		case "StrokeOpacity":
			FormDivBasicFieldToField(&inst.StrokeOpacity, formDiv)
		case "StrokeDashArray":
			FormDivBasicFieldToField(&inst.StrokeDashArray, formDiv)
		case "FontSize":
			FormDivBasicFieldToField(&inst.FontSize, formDiv)
		case "FontColor":
			FormDivBasicFieldToField(&inst.FontColor, formDiv)
		case "ControlPointShapes":
			StageSetFormDivSliceOfPointersToField(inst, "ControlPointShapes", &inst.ControlPointShapes, func() []*structure.ControlPointShape { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.ControlPointShape]() }, formDiv, probe)
		}
	}
}

func saveStageSet_DataShape_StructureStage(
	inst *structure.DataShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Data":
			StageSetFormDivSelectFieldToField(&inst.Data, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.Data](), formDiv)
		case "DataFlow":
			StageSetFormDivSelectFieldToField(&inst.DataFlow, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.DataFlow](), formDiv)
		case "DataFlowShape":
			StageSetFormDivSelectFieldToField(&inst.DataFlowShape, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.DataFlowShape](), formDiv)
		case "X":
			FormDivBasicFieldToField(&inst.X, formDiv)
		case "Y":
			FormDivBasicFieldToField(&inst.Y, formDiv)
		case "Width":
			FormDivBasicFieldToField(&inst.Width, formDiv)
		case "Height":
			FormDivBasicFieldToField(&inst.Height, formDiv)
		case "IsHidden":
			FormDivBasicFieldToField(&inst.IsHidden, formDiv)
		case "IsPresentationOverridden":
			FormDivBasicFieldToField(&inst.IsPresentationOverridden, formDiv)
		case "Color":
			FormDivBasicFieldToField(&inst.Color, formDiv)
		case "FillOpacity":
			FormDivBasicFieldToField(&inst.FillOpacity, formDiv)
		case "Stroke":
			FormDivBasicFieldToField(&inst.Stroke, formDiv)
		case "StrokeWidth":
			FormDivBasicFieldToField(&inst.StrokeWidth, formDiv)
		case "StrokeOpacity":
			FormDivBasicFieldToField(&inst.StrokeOpacity, formDiv)
		case "StrokeDashArray":
			FormDivBasicFieldToField(&inst.StrokeDashArray, formDiv)
		case "RX":
			FormDivBasicFieldToField(&inst.RX, formDiv)
		case "FontSize":
			FormDivBasicFieldToField(&inst.FontSize, formDiv)
		case "FontWeight":
			FormDivBasicFieldToField(&inst.FontWeight, formDiv)
		case "FontColor":
			FormDivBasicFieldToField(&inst.FontColor, formDiv)
		}
	}
}

func saveStageSet_DiagramLayerState_StructureStage(
	inst *structure.DiagramLayerState,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "DiagramStructure":
			StageSetFormDivSelectFieldToField(&inst.DiagramStructure, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.DiagramStructure](), formDiv)
		case "LayerDefinition":
			StageSetFormDivSelectFieldToField(&inst.LayerDefinition, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.LayerDefinition](), formDiv)
		}
	}
}

func saveStageSet_DiagramStructure_StructureStage(
	inst *structure.DiagramStructure,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&inst.ComputedPrefix, formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&inst.IsExpanded, formDiv)
		case "IsChecked":
			FormDivBasicFieldToField(&inst.IsChecked, formDiv)
		case "IsEditable_":
			FormDivBasicFieldToField(&inst.IsEditable_, formDiv)
		case "IsShowPrefix":
			FormDivBasicFieldToField(&inst.IsShowPrefix, formDiv)
		case "IsShowPivotCorrespondences":
			FormDivBasicFieldToField(&inst.IsShowPivotCorrespondences, formDiv)
		case "DefaultBoxWidth":
			FormDivBasicFieldToField(&inst.DefaultBoxWidth, formDiv)
		case "DefaultBoxHeigth":
			FormDivBasicFieldToField(&inst.DefaultBoxHeigth, formDiv)
		case "IsWithDiscretePorts":
			FormDivBasicFieldToField(&inst.IsWithDiscretePorts, formDiv)
		case "Width":
			FormDivBasicFieldToField(&inst.Width, formDiv)
		case "Height":
			FormDivBasicFieldToField(&inst.Height, formDiv)
		case "System_Shapes":
			StageSetFormDivSliceOfPointersToField(inst, "System_Shapes", &inst.System_Shapes, func() []*structure.SystemShape { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.SystemShape]() }, formDiv, probe)
		case "IsSystemsNodeExpanded":
			FormDivBasicFieldToField(&inst.IsSystemsNodeExpanded, formDiv)
		case "SystemsWhoseNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "SystemsWhoseNodeIsExpanded", &inst.SystemsWhoseNodeIsExpanded, func() []*structure.System { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.System]() }, formDiv, probe)
		case "Part_Shapes":
			StageSetFormDivSliceOfPointersToField(inst, "Part_Shapes", &inst.Part_Shapes, func() []*structure.PartShape { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.PartShape]() }, formDiv, probe)
		case "IsPartsNodeExpanded":
			FormDivBasicFieldToField(&inst.IsPartsNodeExpanded, formDiv)
		case "PartWhoseNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "PartWhoseNodeIsExpanded", &inst.PartWhoseNodeIsExpanded, func() []*structure.Part { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Part]() }, formDiv, probe)
		case "ExternalPart_Shapes":
			StageSetFormDivSliceOfPointersToField(inst, "ExternalPart_Shapes", &inst.ExternalPart_Shapes, func() []*structure.ExternalPartShape { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.ExternalPartShape]() }, formDiv, probe)
		case "IsExternalPartsNodeExpanded":
			FormDivBasicFieldToField(&inst.IsExternalPartsNodeExpanded, formDiv)
		case "ExternalPartWhoseNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "ExternalPartWhoseNodeIsExpanded", &inst.ExternalPartWhoseNodeIsExpanded, func() []*structure.Part { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Part]() }, formDiv, probe)
		case "ExternalPartsWhoseOutDataFlowsNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "ExternalPartsWhoseOutDataFlowsNodeIsExpanded", &inst.ExternalPartsWhoseOutDataFlowsNodeIsExpanded, func() []*structure.Part { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Part]() }, formDiv, probe)
		case "ExternalPartsWhoseInDataFlowsNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "ExternalPartsWhoseInDataFlowsNodeIsExpanded", &inst.ExternalPartsWhoseInDataFlowsNodeIsExpanded, func() []*structure.Part { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Part]() }, formDiv, probe)
		case "PortsWhoseNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "PortsWhoseNodeIsExpanded", &inst.PortsWhoseNodeIsExpanded, func() []*structure.Port { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Port]() }, formDiv, probe)
		case "Port_Shapes":
			StageSetFormDivSliceOfPointersToField(inst, "Port_Shapes", &inst.Port_Shapes, func() []*structure.PortShape { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.PortShape]() }, formDiv, probe)
		case "ControlFlowsWhoseNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "ControlFlowsWhoseNodeIsExpanded", &inst.ControlFlowsWhoseNodeIsExpanded, func() []*structure.ControlFlow { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.ControlFlow]() }, formDiv, probe)
		case "ControlFlow_Shapes":
			StageSetFormDivSliceOfPointersToField(inst, "ControlFlow_Shapes", &inst.ControlFlow_Shapes, func() []*structure.ControlFlowShape { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.ControlFlowShape]() }, formDiv, probe)
		case "DataFlowsWhoseNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "DataFlowsWhoseNodeIsExpanded", &inst.DataFlowsWhoseNodeIsExpanded, func() []*structure.DataFlow { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.DataFlow]() }, formDiv, probe)
		case "DataFlow_Shapes":
			StageSetFormDivSliceOfPointersToField(inst, "DataFlow_Shapes", &inst.DataFlow_Shapes, func() []*structure.DataFlowShape { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.DataFlowShape]() }, formDiv, probe)
		case "DatasWhoseNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "DatasWhoseNodeIsExpanded", &inst.DatasWhoseNodeIsExpanded, func() []*structure.Data { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Data]() }, formDiv, probe)
		case "Data_Shapes":
			StageSetFormDivSliceOfPointersToField(inst, "Data_Shapes", &inst.Data_Shapes, func() []*structure.DataShape { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.DataShape]() }, formDiv, probe)
		case "DataFlowsWhoseDataNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "DataFlowsWhoseDataNodeIsExpanded", &inst.DataFlowsWhoseDataNodeIsExpanded, func() []*structure.DataFlow { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.DataFlow]() }, formDiv, probe)
		case "Protocol_Shapes":
			StageSetFormDivSliceOfPointersToField(inst, "Protocol_Shapes", &inst.Protocol_Shapes, func() []*structure.ProtocolShape { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.ProtocolShape]() }, formDiv, probe)
		case "ProtocolLayer_Shapes":
			StageSetFormDivSliceOfPointersToField(inst, "ProtocolLayer_Shapes", &inst.ProtocolLayer_Shapes, func() []*structure.ProtocolLayerShape { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.ProtocolLayerShape]() }, formDiv, probe)
		case "DataFlowsWhoseProtocolNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "DataFlowsWhoseProtocolNodeIsExpanded", &inst.DataFlowsWhoseProtocolNodeIsExpanded, func() []*structure.DataFlow { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.DataFlow]() }, formDiv, probe)
		case "AllocatedResourcesWhoseNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "AllocatedResourcesWhoseNodeIsExpanded", &inst.AllocatedResourcesWhoseNodeIsExpanded, func() []*structure.Resource { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Resource]() }, formDiv, probe)
		case "AllocatedResourceShapes":
			StageSetFormDivSliceOfPointersToField(inst, "AllocatedResourceShapes", &inst.AllocatedResourceShapes, func() []*structure.AllocatedResourceShape { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.AllocatedResourceShape]() }, formDiv, probe)
		case "AllocatedSystemesWhoseNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "AllocatedSystemesWhoseNodeIsExpanded", &inst.AllocatedSystemesWhoseNodeIsExpanded, func() []*structure.System { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.System]() }, formDiv, probe)
		case "AllocatedSystemShapes":
			StageSetFormDivSliceOfPointersToField(inst, "AllocatedSystemShapes", &inst.AllocatedSystemShapes, func() []*structure.AllocatedSystemShape { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.AllocatedSystemShape]() }, formDiv, probe)
		case "Note_Shapes":
			StageSetFormDivSliceOfPointersToField(inst, "Note_Shapes", &inst.Note_Shapes, func() []*structure.NoteShape { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.NoteShape]() }, formDiv, probe)
		case "NotesWhoseNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "NotesWhoseNodeIsExpanded", &inst.NotesWhoseNodeIsExpanded, func() []*structure.Note { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Note]() }, formDiv, probe)
		case "IsNotesNodeExpanded":
			FormDivBasicFieldToField(&inst.IsNotesNodeExpanded, formDiv)
		case "NotePortShapes":
			StageSetFormDivSliceOfPointersToField(inst, "NotePortShapes", &inst.NotePortShapes, func() []*structure.NotePortShape { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.NotePortShape]() }, formDiv, probe)
		case "NotePartShapes":
			StageSetFormDivSliceOfPointersToField(inst, "NotePartShapes", &inst.NotePartShapes, func() []*structure.NotePartShape { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.NotePartShape]() }, formDiv, probe)
		case "NoteDataFlowShapes":
			StageSetFormDivSliceOfPointersToField(inst, "NoteDataFlowShapes", &inst.NoteDataFlowShapes, func() []*structure.NoteDataFlowShape { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.NoteDataFlowShape]() }, formDiv, probe)
		}
	}
}

func saveStageSet_ExternalPartShape_StructureStage(
	inst *structure.ExternalPartShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Part":
			StageSetFormDivSelectFieldToField(&inst.Part, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.Part](), formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&inst.IsExpanded, formDiv)
		case "X":
			FormDivBasicFieldToField(&inst.X, formDiv)
		case "Y":
			FormDivBasicFieldToField(&inst.Y, formDiv)
		case "Width":
			FormDivBasicFieldToField(&inst.Width, formDiv)
		case "Height":
			FormDivBasicFieldToField(&inst.Height, formDiv)
		case "IsHidden":
			FormDivBasicFieldToField(&inst.IsHidden, formDiv)
		case "IsPresentationOverridden":
			FormDivBasicFieldToField(&inst.IsPresentationOverridden, formDiv)
		case "Color":
			FormDivBasicFieldToField(&inst.Color, formDiv)
		case "FillOpacity":
			FormDivBasicFieldToField(&inst.FillOpacity, formDiv)
		case "Stroke":
			FormDivBasicFieldToField(&inst.Stroke, formDiv)
		case "StrokeWidth":
			FormDivBasicFieldToField(&inst.StrokeWidth, formDiv)
		case "StrokeOpacity":
			FormDivBasicFieldToField(&inst.StrokeOpacity, formDiv)
		case "StrokeDashArray":
			FormDivBasicFieldToField(&inst.StrokeDashArray, formDiv)
		case "RX":
			FormDivBasicFieldToField(&inst.RX, formDiv)
		case "FontSize":
			FormDivBasicFieldToField(&inst.FontSize, formDiv)
		case "FontWeight":
			FormDivBasicFieldToField(&inst.FontWeight, formDiv)
		case "FontColor":
			FormDivBasicFieldToField(&inst.FontColor, formDiv)
		case "TailHeigth":
			FormDivBasicFieldToField(&inst.TailHeigth, formDiv)
		}
	}
}

func saveStageSet_LayerDefinition_StructureStage(
	inst *structure.LayerDefinition,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Query":
			StageSetFormDivSliceOfPointersToField(inst, "Query", &inst.Query, func() []*structure.SemanticTag { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.SemanticTag]() }, formDiv, probe)
		}
	}
}

func saveStageSet_Library_StructureStage(
	inst *structure.Library,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&inst.ComputedPrefix, formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&inst.IsExpanded, formDiv)
		case "IsRootLibrary":
			FormDivBasicFieldToField(&inst.IsRootLibrary, formDiv)
		case "IsPortAndDataFlowNamesAutoGenerated":
			FormDivBasicFieldToField(&inst.IsPortAndDataFlowNamesAutoGenerated, formDiv)
		case "IsPortAndDataFlowProtocolConsistencyRelaxed":
			FormDivBasicFieldToField(&inst.IsPortAndDataFlowProtocolConsistencyRelaxed, formDiv)
		case "SubLibraries":
			StageSetFormDivSliceOfPointersToField(inst, "SubLibraries", &inst.SubLibraries, func() []*structure.Library { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Library]() }, formDiv, probe)
		case "IsSubLibrariesNodeExpanded":
			FormDivBasicFieldToField(&inst.IsSubLibrariesNodeExpanded, formDiv)
		case "SubLibrariesWhoseNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "SubLibrariesWhoseNodeIsExpanded", &inst.SubLibrariesWhoseNodeIsExpanded, func() []*structure.Library { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Library]() }, formDiv, probe)
		case "NbPixPerCharacter":
			FormDivBasicFieldToField(&inst.NbPixPerCharacter, formDiv)
		case "LogoSVGFile":
			FormDivBasicFieldToField(&inst.LogoSVGFile, formDiv)
		case "RootSystemes":
			StageSetFormDivSliceOfPointersToField(inst, "RootSystemes", &inst.RootSystemes, func() []*structure.System { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.System]() }, formDiv, probe)
		case "IsSystemesNodeExpanded":
			FormDivBasicFieldToField(&inst.IsSystemesNodeExpanded, formDiv)
		case "SystemsWhoseNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "SystemsWhoseNodeIsExpanded", &inst.SystemsWhoseNodeIsExpanded, func() []*structure.System { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.System]() }, formDiv, probe)
		case "RootDataFlows":
			StageSetFormDivSliceOfPointersToField(inst, "RootDataFlows", &inst.RootDataFlows, func() []*structure.DataFlow { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.DataFlow]() }, formDiv, probe)
		case "IsDataFlowsNodeExpanded":
			FormDivBasicFieldToField(&inst.IsDataFlowsNodeExpanded, formDiv)
		case "DataFlowsWhoseNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "DataFlowsWhoseNodeIsExpanded", &inst.DataFlowsWhoseNodeIsExpanded, func() []*structure.DataFlow { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.DataFlow]() }, formDiv, probe)
		case "RootDatas":
			StageSetFormDivSliceOfPointersToField(inst, "RootDatas", &inst.RootDatas, func() []*structure.Data { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Data]() }, formDiv, probe)
		case "IsDatasNodeExpanded":
			FormDivBasicFieldToField(&inst.IsDatasNodeExpanded, formDiv)
		case "DatasWhoseNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "DatasWhoseNodeIsExpanded", &inst.DatasWhoseNodeIsExpanded, func() []*structure.Data { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Data]() }, formDiv, probe)
		case "RootProtocols":
			StageSetFormDivSliceOfPointersToField(inst, "RootProtocols", &inst.RootProtocols, func() []*structure.Protocol { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Protocol]() }, formDiv, probe)
		case "IsProtocolsNodeExpanded":
			FormDivBasicFieldToField(&inst.IsProtocolsNodeExpanded, formDiv)
		case "ProtocolsWhoseNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "ProtocolsWhoseNodeIsExpanded", &inst.ProtocolsWhoseNodeIsExpanded, func() []*structure.Protocol { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Protocol]() }, formDiv, probe)
		case "RootProtocolLayers":
			StageSetFormDivSliceOfPointersToField(inst, "RootProtocolLayers", &inst.RootProtocolLayers, func() []*structure.ProtocolLayer { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.ProtocolLayer]() }, formDiv, probe)
		case "IsProtocolLayersNodeExpanded":
			FormDivBasicFieldToField(&inst.IsProtocolLayersNodeExpanded, formDiv)
		case "ProtocolLayersWhoseNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "ProtocolLayersWhoseNodeIsExpanded", &inst.ProtocolLayersWhoseNodeIsExpanded, func() []*structure.ProtocolLayer { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.ProtocolLayer]() }, formDiv, probe)
		case "RootResources":
			StageSetFormDivSliceOfPointersToField(inst, "RootResources", &inst.RootResources, func() []*structure.Resource { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Resource]() }, formDiv, probe)
		case "IsResourcesNodeExpanded":
			FormDivBasicFieldToField(&inst.IsResourcesNodeExpanded, formDiv)
		case "ResourcesWhoseNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "ResourcesWhoseNodeIsExpanded", &inst.ResourcesWhoseNodeIsExpanded, func() []*structure.Resource { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Resource]() }, formDiv, probe)
		case "PartsWhoseNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "PartsWhoseNodeIsExpanded", &inst.PartsWhoseNodeIsExpanded, func() []*structure.Part { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Part]() }, formDiv, probe)
		case "RootNotes":
			StageSetFormDivSliceOfPointersToField(inst, "RootNotes", &inst.RootNotes, func() []*structure.Note { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Note]() }, formDiv, probe)
		case "IsNotesNodeExpanded":
			FormDivBasicFieldToField(&inst.IsNotesNodeExpanded, formDiv)
		case "NotesWhoseNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "NotesWhoseNodeIsExpanded", &inst.NotesWhoseNodeIsExpanded, func() []*structure.Note { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Note]() }, formDiv, probe)
		case "IsExpandedTmp":
			FormDivBasicFieldToField(&inst.IsExpandedTmp, formDiv)
		}
	}
}

func saveStageSet_Note_StructureStage(
	inst *structure.Note,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&inst.ComputedPrefix, formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&inst.IsExpanded, formDiv)
		case "IsPartsNodeExpanded":
			FormDivBasicFieldToField(&inst.IsPartsNodeExpanded, formDiv)
		case "Parts":
			StageSetFormDivSliceOfPointersToField(inst, "Parts", &inst.Parts, func() []*structure.Part { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Part]() }, formDiv, probe)
		case "IsPortsNodeExpanded":
			FormDivBasicFieldToField(&inst.IsPortsNodeExpanded, formDiv)
		case "Ports":
			StageSetFormDivSliceOfPointersToField(inst, "Ports", &inst.Ports, func() []*structure.Port { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Port]() }, formDiv, probe)
		case "IsDataFlowsNodeExpanded":
			FormDivBasicFieldToField(&inst.IsDataFlowsNodeExpanded, formDiv)
		case "DataFlows":
			StageSetFormDivSliceOfPointersToField(inst, "DataFlows", &inst.DataFlows, func() []*structure.DataFlow { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.DataFlow]() }, formDiv, probe)
		}
	}
}

func saveStageSet_NoteDataFlowShape_StructureStage(
	inst *structure.NoteDataFlowShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Note":
			StageSetFormDivSelectFieldToField(&inst.Note, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.Note](), formDiv)
		case "DataFlow":
			StageSetFormDivSelectFieldToField(&inst.DataFlow, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.DataFlow](), formDiv)
		case "StartRatio":
			FormDivBasicFieldToField(&inst.StartRatio, formDiv)
		case "EndRatio":
			FormDivBasicFieldToField(&inst.EndRatio, formDiv)
		case "StartOrientation":
			StageSetFormDivEnumStringFieldToField(&inst.StartOrientation, formDiv)
		case "EndOrientation":
			StageSetFormDivEnumStringFieldToField(&inst.EndOrientation, formDiv)
		case "CornerOffsetRatio":
			FormDivBasicFieldToField(&inst.CornerOffsetRatio, formDiv)
		case "IsHidden":
			FormDivBasicFieldToField(&inst.IsHidden, formDiv)
		case "IsPresentationOverridden":
			FormDivBasicFieldToField(&inst.IsPresentationOverridden, formDiv)
		case "Stroke":
			FormDivBasicFieldToField(&inst.Stroke, formDiv)
		case "StrokeWidth":
			FormDivBasicFieldToField(&inst.StrokeWidth, formDiv)
		case "StrokeOpacity":
			FormDivBasicFieldToField(&inst.StrokeOpacity, formDiv)
		case "StrokeDashArray":
			FormDivBasicFieldToField(&inst.StrokeDashArray, formDiv)
		case "FontSize":
			FormDivBasicFieldToField(&inst.FontSize, formDiv)
		case "FontColor":
			FormDivBasicFieldToField(&inst.FontColor, formDiv)
		}
	}
}

func saveStageSet_NotePartShape_StructureStage(
	inst *structure.NotePartShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Note":
			StageSetFormDivSelectFieldToField(&inst.Note, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.Note](), formDiv)
		case "Part":
			StageSetFormDivSelectFieldToField(&inst.Part, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.Part](), formDiv)
		case "StartRatio":
			FormDivBasicFieldToField(&inst.StartRatio, formDiv)
		case "EndRatio":
			FormDivBasicFieldToField(&inst.EndRatio, formDiv)
		case "StartOrientation":
			StageSetFormDivEnumStringFieldToField(&inst.StartOrientation, formDiv)
		case "EndOrientation":
			StageSetFormDivEnumStringFieldToField(&inst.EndOrientation, formDiv)
		case "CornerOffsetRatio":
			FormDivBasicFieldToField(&inst.CornerOffsetRatio, formDiv)
		case "IsHidden":
			FormDivBasicFieldToField(&inst.IsHidden, formDiv)
		case "IsPresentationOverridden":
			FormDivBasicFieldToField(&inst.IsPresentationOverridden, formDiv)
		case "Stroke":
			FormDivBasicFieldToField(&inst.Stroke, formDiv)
		case "StrokeWidth":
			FormDivBasicFieldToField(&inst.StrokeWidth, formDiv)
		case "StrokeOpacity":
			FormDivBasicFieldToField(&inst.StrokeOpacity, formDiv)
		case "StrokeDashArray":
			FormDivBasicFieldToField(&inst.StrokeDashArray, formDiv)
		case "FontSize":
			FormDivBasicFieldToField(&inst.FontSize, formDiv)
		case "FontColor":
			FormDivBasicFieldToField(&inst.FontColor, formDiv)
		}
	}
}

func saveStageSet_NotePortShape_StructureStage(
	inst *structure.NotePortShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Note":
			StageSetFormDivSelectFieldToField(&inst.Note, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.Note](), formDiv)
		case "Port":
			StageSetFormDivSelectFieldToField(&inst.Port, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.Port](), formDiv)
		case "StartRatio":
			FormDivBasicFieldToField(&inst.StartRatio, formDiv)
		case "EndRatio":
			FormDivBasicFieldToField(&inst.EndRatio, formDiv)
		case "StartOrientation":
			StageSetFormDivEnumStringFieldToField(&inst.StartOrientation, formDiv)
		case "EndOrientation":
			StageSetFormDivEnumStringFieldToField(&inst.EndOrientation, formDiv)
		case "CornerOffsetRatio":
			FormDivBasicFieldToField(&inst.CornerOffsetRatio, formDiv)
		case "IsHidden":
			FormDivBasicFieldToField(&inst.IsHidden, formDiv)
		case "IsPresentationOverridden":
			FormDivBasicFieldToField(&inst.IsPresentationOverridden, formDiv)
		case "Stroke":
			FormDivBasicFieldToField(&inst.Stroke, formDiv)
		case "StrokeWidth":
			FormDivBasicFieldToField(&inst.StrokeWidth, formDiv)
		case "StrokeOpacity":
			FormDivBasicFieldToField(&inst.StrokeOpacity, formDiv)
		case "StrokeDashArray":
			FormDivBasicFieldToField(&inst.StrokeDashArray, formDiv)
		case "FontSize":
			FormDivBasicFieldToField(&inst.FontSize, formDiv)
		case "FontColor":
			FormDivBasicFieldToField(&inst.FontColor, formDiv)
		}
	}
}

func saveStageSet_NoteShape_StructureStage(
	inst *structure.NoteShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Note":
			StageSetFormDivSelectFieldToField(&inst.Note, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.Note](), formDiv)
		case "X":
			FormDivBasicFieldToField(&inst.X, formDiv)
		case "Y":
			FormDivBasicFieldToField(&inst.Y, formDiv)
		case "Width":
			FormDivBasicFieldToField(&inst.Width, formDiv)
		case "Height":
			FormDivBasicFieldToField(&inst.Height, formDiv)
		case "IsHidden":
			FormDivBasicFieldToField(&inst.IsHidden, formDiv)
		case "IsPresentationOverridden":
			FormDivBasicFieldToField(&inst.IsPresentationOverridden, formDiv)
		case "Color":
			FormDivBasicFieldToField(&inst.Color, formDiv)
		case "FillOpacity":
			FormDivBasicFieldToField(&inst.FillOpacity, formDiv)
		case "Stroke":
			FormDivBasicFieldToField(&inst.Stroke, formDiv)
		case "StrokeWidth":
			FormDivBasicFieldToField(&inst.StrokeWidth, formDiv)
		case "StrokeOpacity":
			FormDivBasicFieldToField(&inst.StrokeOpacity, formDiv)
		case "StrokeDashArray":
			FormDivBasicFieldToField(&inst.StrokeDashArray, formDiv)
		case "RX":
			FormDivBasicFieldToField(&inst.RX, formDiv)
		case "FontSize":
			FormDivBasicFieldToField(&inst.FontSize, formDiv)
		case "FontWeight":
			FormDivBasicFieldToField(&inst.FontWeight, formDiv)
		case "FontColor":
			FormDivBasicFieldToField(&inst.FontColor, formDiv)
		}
	}
}

func saveStageSet_Part_StructureStage(
	inst *structure.Part,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Ports":
			StageSetFormDivSliceOfPointersToField(inst, "Ports", &inst.Ports, func() []*structure.Port { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Port]() }, formDiv, probe)
		case "Type":
			StageSetFormDivSelectFieldToField(&inst.Type, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.System](), formDiv)
		case "IsControlFlowsNodeExpanded":
			FormDivBasicFieldToField(&inst.IsControlFlowsNodeExpanded, formDiv)
		case "ControlFlows":
			StageSetFormDivSliceOfPointersToField(inst, "ControlFlows", &inst.ControlFlows, func() []*structure.ControlFlow { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.ControlFlow]() }, formDiv, probe)
		case "PortWhoseOutControlFlowsNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "PortWhoseOutControlFlowsNodeIsExpanded", &inst.PortWhoseOutControlFlowsNodeIsExpanded, func() []*structure.Port { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Port]() }, formDiv, probe)
		case "PortWhoseInControlFlowsNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "PortWhoseInControlFlowsNodeIsExpanded", &inst.PortWhoseInControlFlowsNodeIsExpanded, func() []*structure.Port { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Port]() }, formDiv, probe)
		case "IsDataFlowsNodeExpanded":
			FormDivBasicFieldToField(&inst.IsDataFlowsNodeExpanded, formDiv)
		case "PortWhoseOutDataFlowsNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "PortWhoseOutDataFlowsNodeIsExpanded", &inst.PortWhoseOutDataFlowsNodeIsExpanded, func() []*structure.Port { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Port]() }, formDiv, probe)
		case "PortWhoseInDataFlowsNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "PortWhoseInDataFlowsNodeIsExpanded", &inst.PortWhoseInDataFlowsNodeIsExpanded, func() []*structure.Port { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Port]() }, formDiv, probe)
		case "PartAnchoredPath":
			StageSetFormDivSliceOfPointersToField(inst, "PartAnchoredPath", &inst.PartAnchoredPath, func() []*structure.PartAnchoredPath { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.PartAnchoredPath]() }, formDiv, probe)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&inst.ComputedPrefix, formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&inst.IsExpanded, formDiv)
		case "IsPortsNodeExpanded":
			FormDivBasicFieldToField(&inst.IsPortsNodeExpanded, formDiv)
		case "IsTypePartsNodeExpanded":
			FormDivBasicFieldToField(&inst.IsTypePartsNodeExpanded, formDiv)
		case "IsTypeDataFlowsNodeExpanded":
			FormDivBasicFieldToField(&inst.IsTypeDataFlowsNodeExpanded, formDiv)
		}
	}
}

func saveStageSet_PartAnchoredPath_StructureStage(
	inst *structure.PartAnchoredPath,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Definition":
			FormDivBasicFieldToField(&inst.Definition, formDiv)
		case "X_Offset":
			FormDivBasicFieldToField(&inst.X_Offset, formDiv)
		case "Y_Offset":
			FormDivBasicFieldToField(&inst.Y_Offset, formDiv)
		case "RectAnchorType":
			StageSetFormDivEnumStringFieldToField(&inst.RectAnchorType, formDiv)
		case "ScalePropotionnally":
			FormDivBasicFieldToField(&inst.ScalePropotionnally, formDiv)
		case "AppliedScaling":
			FormDivBasicFieldToField(&inst.AppliedScaling, formDiv)
		case "Color":
			FormDivBasicFieldToField(&inst.Color, formDiv)
		case "FillOpacity":
			FormDivBasicFieldToField(&inst.FillOpacity, formDiv)
		case "Stroke":
			FormDivBasicFieldToField(&inst.Stroke, formDiv)
		case "StrokeOpacity":
			FormDivBasicFieldToField(&inst.StrokeOpacity, formDiv)
		case "StrokeWidth":
			FormDivBasicFieldToField(&inst.StrokeWidth, formDiv)
		case "StrokeDashArray":
			FormDivBasicFieldToField(&inst.StrokeDashArray, formDiv)
		case "StrokeDashArrayWhenSelected":
			FormDivBasicFieldToField(&inst.StrokeDashArrayWhenSelected, formDiv)
		case "Transform":
			FormDivBasicFieldToField(&inst.Transform, formDiv)
		}
	}
}

func saveStageSet_PartShape_StructureStage(
	inst *structure.PartShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Part":
			StageSetFormDivSelectFieldToField(&inst.Part, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.Part](), formDiv)
		case "ParentPartShape":
			StageSetFormDivSelectFieldToField(&inst.ParentPartShape, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.PartShape](), formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&inst.IsExpanded, formDiv)
		case "IsPortsNodeExpanded":
			FormDivBasicFieldToField(&inst.IsPortsNodeExpanded, formDiv)
		case "IsControlFlowsNodeExpanded":
			FormDivBasicFieldToField(&inst.IsControlFlowsNodeExpanded, formDiv)
		case "IsTypePartsNodeExpanded":
			FormDivBasicFieldToField(&inst.IsTypePartsNodeExpanded, formDiv)
		case "IsTypeDataFlowsNodeExpanded":
			FormDivBasicFieldToField(&inst.IsTypeDataFlowsNodeExpanded, formDiv)
		case "SubPartsWhoseNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "SubPartsWhoseNodeIsExpanded", &inst.SubPartsWhoseNodeIsExpanded, func() []*structure.Part { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Part]() }, formDiv, probe)
		case "PortsWhoseNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "PortsWhoseNodeIsExpanded", &inst.PortsWhoseNodeIsExpanded, func() []*structure.Port { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Port]() }, formDiv, probe)
		case "ControlFlowsWhoseNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "ControlFlowsWhoseNodeIsExpanded", &inst.ControlFlowsWhoseNodeIsExpanded, func() []*structure.ControlFlow { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.ControlFlow]() }, formDiv, probe)
		case "DataFlowsWhoseNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "DataFlowsWhoseNodeIsExpanded", &inst.DataFlowsWhoseNodeIsExpanded, func() []*structure.DataFlow { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.DataFlow]() }, formDiv, probe)
		case "X":
			FormDivBasicFieldToField(&inst.X, formDiv)
		case "Y":
			FormDivBasicFieldToField(&inst.Y, formDiv)
		case "Width":
			FormDivBasicFieldToField(&inst.Width, formDiv)
		case "Height":
			FormDivBasicFieldToField(&inst.Height, formDiv)
		case "IsHidden":
			FormDivBasicFieldToField(&inst.IsHidden, formDiv)
		case "IsPresentationOverridden":
			FormDivBasicFieldToField(&inst.IsPresentationOverridden, formDiv)
		case "Color":
			FormDivBasicFieldToField(&inst.Color, formDiv)
		case "FillOpacity":
			FormDivBasicFieldToField(&inst.FillOpacity, formDiv)
		case "Stroke":
			FormDivBasicFieldToField(&inst.Stroke, formDiv)
		case "StrokeWidth":
			FormDivBasicFieldToField(&inst.StrokeWidth, formDiv)
		case "StrokeOpacity":
			FormDivBasicFieldToField(&inst.StrokeOpacity, formDiv)
		case "StrokeDashArray":
			FormDivBasicFieldToField(&inst.StrokeDashArray, formDiv)
		case "RX":
			FormDivBasicFieldToField(&inst.RX, formDiv)
		case "FontSize":
			FormDivBasicFieldToField(&inst.FontSize, formDiv)
		case "FontWeight":
			FormDivBasicFieldToField(&inst.FontWeight, formDiv)
		case "FontColor":
			FormDivBasicFieldToField(&inst.FontColor, formDiv)
		}
	}
}

func saveStageSet_Port_StructureStage(
	inst *structure.Port,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Protocol":
			StageSetFormDivSelectFieldToField(&inst.Protocol, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.Protocol](), formDiv)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&inst.ComputedPrefix, formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&inst.IsExpanded, formDiv)
		}
	}
}

func saveStageSet_PortShape_StructureStage(
	inst *structure.PortShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Port":
			StageSetFormDivSelectFieldToField(&inst.Port, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.Port](), formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&inst.IsExpanded, formDiv)
		case "ParentPartShape":
			StageSetFormDivSelectFieldToField(&inst.ParentPartShape, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.PartShape](), formDiv)
		case "X":
			FormDivBasicFieldToField(&inst.X, formDiv)
		case "Y":
			FormDivBasicFieldToField(&inst.Y, formDiv)
		case "Width":
			FormDivBasicFieldToField(&inst.Width, formDiv)
		case "Height":
			FormDivBasicFieldToField(&inst.Height, formDiv)
		case "IsHidden":
			FormDivBasicFieldToField(&inst.IsHidden, formDiv)
		case "IsPresentationOverridden":
			FormDivBasicFieldToField(&inst.IsPresentationOverridden, formDiv)
		case "Color":
			FormDivBasicFieldToField(&inst.Color, formDiv)
		case "FillOpacity":
			FormDivBasicFieldToField(&inst.FillOpacity, formDiv)
		case "Stroke":
			FormDivBasicFieldToField(&inst.Stroke, formDiv)
		case "StrokeWidth":
			FormDivBasicFieldToField(&inst.StrokeWidth, formDiv)
		case "StrokeOpacity":
			FormDivBasicFieldToField(&inst.StrokeOpacity, formDiv)
		case "StrokeDashArray":
			FormDivBasicFieldToField(&inst.StrokeDashArray, formDiv)
		case "RX":
			FormDivBasicFieldToField(&inst.RX, formDiv)
		case "FontSize":
			FormDivBasicFieldToField(&inst.FontSize, formDiv)
		case "FontWeight":
			FormDivBasicFieldToField(&inst.FontWeight, formDiv)
		case "FontColor":
			FormDivBasicFieldToField(&inst.FontColor, formDiv)
		}
	}
}

func saveStageSet_Protocol_StructureStage(
	inst *structure.Protocol,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Acronym":
			FormDivBasicFieldToField(&inst.Acronym, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "ProtocolLayers":
			StageSetFormDivSliceOfPointersToField(inst, "ProtocolLayers", &inst.ProtocolLayers, func() []*structure.ProtocolLayer { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.ProtocolLayer]() }, formDiv, probe)
		case "IsProtocolLayersNodeExpanded":
			FormDivBasicFieldToField(&inst.IsProtocolLayersNodeExpanded, formDiv)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&inst.ComputedPrefix, formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&inst.IsExpanded, formDiv)
		}
	}
}

func saveStageSet_ProtocolLayer_StructureStage(
	inst *structure.ProtocolLayer,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Acronym":
			FormDivBasicFieldToField(&inst.Acronym, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&inst.ComputedPrefix, formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&inst.IsExpanded, formDiv)
		}
	}
}

func saveStageSet_ProtocolLayerShape_StructureStage(
	inst *structure.ProtocolLayerShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "ProtocolLayer":
			StageSetFormDivSelectFieldToField(&inst.ProtocolLayer, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.ProtocolLayer](), formDiv)
		case "DataFlow":
			StageSetFormDivSelectFieldToField(&inst.DataFlow, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.DataFlow](), formDiv)
		case "DataFlowShape":
			StageSetFormDivSelectFieldToField(&inst.DataFlowShape, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.DataFlowShape](), formDiv)
		case "X":
			FormDivBasicFieldToField(&inst.X, formDiv)
		case "Y":
			FormDivBasicFieldToField(&inst.Y, formDiv)
		case "Width":
			FormDivBasicFieldToField(&inst.Width, formDiv)
		case "Height":
			FormDivBasicFieldToField(&inst.Height, formDiv)
		case "IsHidden":
			FormDivBasicFieldToField(&inst.IsHidden, formDiv)
		case "IsPresentationOverridden":
			FormDivBasicFieldToField(&inst.IsPresentationOverridden, formDiv)
		case "Color":
			FormDivBasicFieldToField(&inst.Color, formDiv)
		case "FillOpacity":
			FormDivBasicFieldToField(&inst.FillOpacity, formDiv)
		case "Stroke":
			FormDivBasicFieldToField(&inst.Stroke, formDiv)
		case "StrokeWidth":
			FormDivBasicFieldToField(&inst.StrokeWidth, formDiv)
		case "StrokeOpacity":
			FormDivBasicFieldToField(&inst.StrokeOpacity, formDiv)
		case "StrokeDashArray":
			FormDivBasicFieldToField(&inst.StrokeDashArray, formDiv)
		case "RX":
			FormDivBasicFieldToField(&inst.RX, formDiv)
		case "FontSize":
			FormDivBasicFieldToField(&inst.FontSize, formDiv)
		case "FontWeight":
			FormDivBasicFieldToField(&inst.FontWeight, formDiv)
		case "FontColor":
			FormDivBasicFieldToField(&inst.FontColor, formDiv)
		}
	}
}

func saveStageSet_ProtocolShape_StructureStage(
	inst *structure.ProtocolShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Protocol":
			StageSetFormDivSelectFieldToField(&inst.Protocol, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.Protocol](), formDiv)
		case "DataFlow":
			StageSetFormDivSelectFieldToField(&inst.DataFlow, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.DataFlow](), formDiv)
		case "DataFlowShape":
			StageSetFormDivSelectFieldToField(&inst.DataFlowShape, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.DataFlowShape](), formDiv)
		case "X":
			FormDivBasicFieldToField(&inst.X, formDiv)
		case "Y":
			FormDivBasicFieldToField(&inst.Y, formDiv)
		case "Width":
			FormDivBasicFieldToField(&inst.Width, formDiv)
		case "Height":
			FormDivBasicFieldToField(&inst.Height, formDiv)
		case "IsHidden":
			FormDivBasicFieldToField(&inst.IsHidden, formDiv)
		case "IsPresentationOverridden":
			FormDivBasicFieldToField(&inst.IsPresentationOverridden, formDiv)
		case "Color":
			FormDivBasicFieldToField(&inst.Color, formDiv)
		case "FillOpacity":
			FormDivBasicFieldToField(&inst.FillOpacity, formDiv)
		case "Stroke":
			FormDivBasicFieldToField(&inst.Stroke, formDiv)
		case "StrokeWidth":
			FormDivBasicFieldToField(&inst.StrokeWidth, formDiv)
		case "StrokeOpacity":
			FormDivBasicFieldToField(&inst.StrokeOpacity, formDiv)
		case "StrokeDashArray":
			FormDivBasicFieldToField(&inst.StrokeDashArray, formDiv)
		case "RX":
			FormDivBasicFieldToField(&inst.RX, formDiv)
		case "FontSize":
			FormDivBasicFieldToField(&inst.FontSize, formDiv)
		case "FontWeight":
			FormDivBasicFieldToField(&inst.FontWeight, formDiv)
		case "FontColor":
			FormDivBasicFieldToField(&inst.FontColor, formDiv)
		}
	}
}

func saveStageSet_Resource_StructureStage(
	inst *structure.Resource,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Acronym":
			FormDivBasicFieldToField(&inst.Acronym, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&inst.ComputedPrefix, formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&inst.IsExpanded, formDiv)
		case "SVG_Path":
			FormDivBasicFieldToField(&inst.SVG_Path, formDiv)
		case "InverseAppliedScaling":
			FormDivBasicFieldToField(&inst.InverseAppliedScaling, formDiv)
		}
	}
}

func saveStageSet_SemanticTag_StructureStage(
	inst *structure.SemanticTag,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Parts":
			StageSetFormDivSliceOfPointersToField(inst, "Parts", &inst.Parts, func() []*structure.Part { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Part]() }, formDiv, probe)
		}
	}
}

func saveStageSet_System_StructureStage(
	inst *structure.System,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&inst.ComputedPrefix, formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&inst.IsExpanded, formDiv)
		case "SVG_Path":
			FormDivBasicFieldToField(&inst.SVG_Path, formDiv)
		case "InverseAppliedScaling":
			FormDivBasicFieldToField(&inst.InverseAppliedScaling, formDiv)
		case "DiagramStructures":
			StageSetFormDivSliceOfPointersToField(inst, "DiagramStructures", &inst.DiagramStructures, func() []*structure.DiagramStructure { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.DiagramStructure]() }, formDiv, probe)
		case "DiagramStructureWhoseNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "DiagramStructureWhoseNodeIsExpanded", &inst.DiagramStructureWhoseNodeIsExpanded, func() []*structure.DiagramStructure { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.DiagramStructure]() }, formDiv, probe)
		case "IsSubSystemNodeExpanded":
			FormDivBasicFieldToField(&inst.IsSubSystemNodeExpanded, formDiv)
		case "SubSystemes":
			StageSetFormDivSliceOfPointersToField(inst, "SubSystemes", &inst.SubSystemes, func() []*structure.System { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.System]() }, formDiv, probe)
		case "Parts":
			StageSetFormDivSliceOfPointersToField(inst, "Parts", &inst.Parts, func() []*structure.Part { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Part]() }, formDiv, probe)
		case "PartWhoseNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "PartWhoseNodeIsExpanded", &inst.PartWhoseNodeIsExpanded, func() []*structure.Part { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Part]() }, formDiv, probe)
		case "DataFlows":
			StageSetFormDivSliceOfPointersToField(inst, "DataFlows", &inst.DataFlows, func() []*structure.DataFlow { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.DataFlow]() }, formDiv, probe)
		case "IsDataFlowsNodeExpanded":
			FormDivBasicFieldToField(&inst.IsDataFlowsNodeExpanded, formDiv)
		case "ExternalParts":
			StageSetFormDivSliceOfPointersToField(inst, "ExternalParts", &inst.ExternalParts, func() []*structure.Part { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Part]() }, formDiv, probe)
		case "ExternalPartWhoseNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "ExternalPartWhoseNodeIsExpanded", &inst.ExternalPartWhoseNodeIsExpanded, func() []*structure.Part { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Part]() }, formDiv, probe)
		}
	}
}

func saveStageSet_SystemShape_StructureStage(
	inst *structure.SystemShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "System":
			StageSetFormDivSelectFieldToField(&inst.System, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.System](), formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&inst.IsExpanded, formDiv)
		case "X":
			FormDivBasicFieldToField(&inst.X, formDiv)
		case "Y":
			FormDivBasicFieldToField(&inst.Y, formDiv)
		case "Width":
			FormDivBasicFieldToField(&inst.Width, formDiv)
		case "Height":
			FormDivBasicFieldToField(&inst.Height, formDiv)
		case "IsHidden":
			FormDivBasicFieldToField(&inst.IsHidden, formDiv)
		case "IsPresentationOverridden":
			FormDivBasicFieldToField(&inst.IsPresentationOverridden, formDiv)
		case "Color":
			FormDivBasicFieldToField(&inst.Color, formDiv)
		case "FillOpacity":
			FormDivBasicFieldToField(&inst.FillOpacity, formDiv)
		case "Stroke":
			FormDivBasicFieldToField(&inst.Stroke, formDiv)
		case "StrokeWidth":
			FormDivBasicFieldToField(&inst.StrokeWidth, formDiv)
		case "StrokeOpacity":
			FormDivBasicFieldToField(&inst.StrokeOpacity, formDiv)
		case "StrokeDashArray":
			FormDivBasicFieldToField(&inst.StrokeDashArray, formDiv)
		case "RX":
			FormDivBasicFieldToField(&inst.RX, formDiv)
		case "FontSize":
			FormDivBasicFieldToField(&inst.FontSize, formDiv)
		case "FontWeight":
			FormDivBasicFieldToField(&inst.FontWeight, formDiv)
		case "FontColor":
			FormDivBasicFieldToField(&inst.FontColor, formDiv)
		}
	}
}

func saveStageSet_AllocatedProcessShape_ProcessStage(
	inst *process.AllocatedProcessShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "ExternalParticipant":
			StageSetFormDivSelectFieldToField(&inst.ExternalParticipant, probe.stageOfInterest.ProcessStage.GetInstancesSet[*process.ExternalParticipant](), formDiv)
		case "Process":
			StageSetFormDivSelectFieldToField(&inst.Process, probe.stageOfInterest.ProcessStage.GetInstancesSet[*process.Process](), formDiv)
		}
	}
}

func saveStageSet_AllocatedResourceShape_ProcessStage(
	inst *process.AllocatedResourceShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Participant":
			StageSetFormDivSelectFieldToField(&inst.Participant, probe.stageOfInterest.ProcessStage.GetInstancesSet[*process.Participant](), formDiv)
		case "ExternalParticipant":
			StageSetFormDivSelectFieldToField(&inst.ExternalParticipant, probe.stageOfInterest.ProcessStage.GetInstancesSet[*process.ExternalParticipant](), formDiv)
		case "Resource":
			StageSetFormDivSelectFieldToField(&inst.Resource, probe.stageOfInterest.ProcessStage.GetInstancesSet[*process.Resource](), formDiv)
		}
	}
}

func saveStageSet_ControlFlow_ProcessStage(
	inst *process.ControlFlow,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Datas":
			StageSetFormDivSliceOfPointersToField(inst, "Datas", &inst.Datas, func() []*process.Data { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Data]() }, formDiv, probe)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Guard":
			FormDivBasicFieldToField(&inst.Guard, formDiv)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&inst.ComputedPrefix, formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&inst.IsExpanded, formDiv)
		case "Start":
			StageSetFormDivSelectFieldToField(&inst.Start, probe.stageOfInterest.ProcessStage.GetInstancesSet[*process.Task](), formDiv)
		case "End":
			StageSetFormDivSelectFieldToField(&inst.End, probe.stageOfInterest.ProcessStage.GetInstancesSet[*process.Task](), formDiv)
		case "IsDatasNodeExpanded":
			FormDivBasicFieldToField(&inst.IsDatasNodeExpanded, formDiv)
		}
	}
}

func saveStageSet_ControlFlowShape_ProcessStage(
	inst *process.ControlFlowShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "ControlFlow":
			StageSetFormDivSelectFieldToField(&inst.ControlFlow, probe.stageOfInterest.ProcessStage.GetInstancesSet[*process.ControlFlow](), formDiv)
		case "StartRatio":
			FormDivBasicFieldToField(&inst.StartRatio, formDiv)
		case "EndRatio":
			FormDivBasicFieldToField(&inst.EndRatio, formDiv)
		case "StartOrientation":
			StageSetFormDivEnumStringFieldToField(&inst.StartOrientation, formDiv)
		case "EndOrientation":
			StageSetFormDivEnumStringFieldToField(&inst.EndOrientation, formDiv)
		case "CornerOffsetRatio":
			FormDivBasicFieldToField(&inst.CornerOffsetRatio, formDiv)
		case "IsHidden":
			FormDivBasicFieldToField(&inst.IsHidden, formDiv)
		case "IsPresentationOverridden":
			FormDivBasicFieldToField(&inst.IsPresentationOverridden, formDiv)
		case "Stroke":
			FormDivBasicFieldToField(&inst.Stroke, formDiv)
		case "StrokeWidth":
			FormDivBasicFieldToField(&inst.StrokeWidth, formDiv)
		case "StrokeOpacity":
			FormDivBasicFieldToField(&inst.StrokeOpacity, formDiv)
		case "StrokeDashArray":
			FormDivBasicFieldToField(&inst.StrokeDashArray, formDiv)
		case "FontSize":
			FormDivBasicFieldToField(&inst.FontSize, formDiv)
		case "FontColor":
			FormDivBasicFieldToField(&inst.FontColor, formDiv)
		}
	}
}

func saveStageSet_Data_ProcessStage(
	inst *process.Data,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Acronym":
			FormDivBasicFieldToField(&inst.Acronym, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "SubDatas":
			StageSetFormDivSliceOfPointersToField(inst, "SubDatas", &inst.SubDatas, func() []*process.Data { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Data]() }, formDiv, probe)
		case "IsSubDatasNodeExpanded":
			FormDivBasicFieldToField(&inst.IsSubDatasNodeExpanded, formDiv)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&inst.ComputedPrefix, formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&inst.IsExpanded, formDiv)
		case "SVG":
			FormDivBasicFieldToField(&inst.SVG, formDiv)
		}
	}
}

func saveStageSet_DataFlow_ProcessStage(
	inst *process.DataFlow,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Datas":
			StageSetFormDivSliceOfPointersToField(inst, "Datas", &inst.Datas, func() []*process.Data { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Data]() }, formDiv, probe)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&inst.ComputedPrefix, formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&inst.IsExpanded, formDiv)
		case "Type":
			StageSetFormDivEnumStringFieldToField(&inst.Type, formDiv)
		case "StartTask":
			StageSetFormDivSelectFieldToField(&inst.StartTask, probe.stageOfInterest.ProcessStage.GetInstancesSet[*process.Task](), formDiv)
		case "EndTask":
			StageSetFormDivSelectFieldToField(&inst.EndTask, probe.stageOfInterest.ProcessStage.GetInstancesSet[*process.Task](), formDiv)
		case "StartParticipant":
			StageSetFormDivSelectFieldToField(&inst.StartParticipant, probe.stageOfInterest.ProcessStage.GetInstancesSet[*process.ExternalParticipant](), formDiv)
		case "EndParticipant":
			StageSetFormDivSelectFieldToField(&inst.EndParticipant, probe.stageOfInterest.ProcessStage.GetInstancesSet[*process.ExternalParticipant](), formDiv)
		case "StartDataStore":
			StageSetFormDivSelectFieldToField(&inst.StartDataStore, probe.stageOfInterest.ProcessStage.GetInstancesSet[*process.DataStore](), formDiv)
		case "EndDataStore":
			StageSetFormDivSelectFieldToField(&inst.EndDataStore, probe.stageOfInterest.ProcessStage.GetInstancesSet[*process.DataStore](), formDiv)
		case "IsDatasNodeExpanded":
			FormDivBasicFieldToField(&inst.IsDatasNodeExpanded, formDiv)
		}
	}
}

func saveStageSet_DataFlowShape_ProcessStage(
	inst *process.DataFlowShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "DataFlow":
			StageSetFormDivSelectFieldToField(&inst.DataFlow, probe.stageOfInterest.ProcessStage.GetInstancesSet[*process.DataFlow](), formDiv)
		case "StartRatio":
			FormDivBasicFieldToField(&inst.StartRatio, formDiv)
		case "EndRatio":
			FormDivBasicFieldToField(&inst.EndRatio, formDiv)
		case "StartOrientation":
			StageSetFormDivEnumStringFieldToField(&inst.StartOrientation, formDiv)
		case "EndOrientation":
			StageSetFormDivEnumStringFieldToField(&inst.EndOrientation, formDiv)
		case "CornerOffsetRatio":
			FormDivBasicFieldToField(&inst.CornerOffsetRatio, formDiv)
		case "IsHidden":
			FormDivBasicFieldToField(&inst.IsHidden, formDiv)
		case "IsPresentationOverridden":
			FormDivBasicFieldToField(&inst.IsPresentationOverridden, formDiv)
		case "Stroke":
			FormDivBasicFieldToField(&inst.Stroke, formDiv)
		case "StrokeWidth":
			FormDivBasicFieldToField(&inst.StrokeWidth, formDiv)
		case "StrokeOpacity":
			FormDivBasicFieldToField(&inst.StrokeOpacity, formDiv)
		case "StrokeDashArray":
			FormDivBasicFieldToField(&inst.StrokeDashArray, formDiv)
		case "FontSize":
			FormDivBasicFieldToField(&inst.FontSize, formDiv)
		case "FontColor":
			FormDivBasicFieldToField(&inst.FontColor, formDiv)
		}
	}
}

func saveStageSet_DataShape_ProcessStage(
	inst *process.DataShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Data":
			StageSetFormDivSelectFieldToField(&inst.Data, probe.stageOfInterest.ProcessStage.GetInstancesSet[*process.Data](), formDiv)
		case "DataFlow":
			StageSetFormDivSelectFieldToField(&inst.DataFlow, probe.stageOfInterest.ProcessStage.GetInstancesSet[*process.DataFlow](), formDiv)
		case "ControlFlow":
			StageSetFormDivSelectFieldToField(&inst.ControlFlow, probe.stageOfInterest.ProcessStage.GetInstancesSet[*process.ControlFlow](), formDiv)
		case "X":
			FormDivBasicFieldToField(&inst.X, formDiv)
		case "Y":
			FormDivBasicFieldToField(&inst.Y, formDiv)
		case "Width":
			FormDivBasicFieldToField(&inst.Width, formDiv)
		case "Height":
			FormDivBasicFieldToField(&inst.Height, formDiv)
		case "IsHidden":
			FormDivBasicFieldToField(&inst.IsHidden, formDiv)
		case "IsPresentationOverridden":
			FormDivBasicFieldToField(&inst.IsPresentationOverridden, formDiv)
		case "Color":
			FormDivBasicFieldToField(&inst.Color, formDiv)
		case "FillOpacity":
			FormDivBasicFieldToField(&inst.FillOpacity, formDiv)
		case "Stroke":
			FormDivBasicFieldToField(&inst.Stroke, formDiv)
		case "StrokeWidth":
			FormDivBasicFieldToField(&inst.StrokeWidth, formDiv)
		case "StrokeOpacity":
			FormDivBasicFieldToField(&inst.StrokeOpacity, formDiv)
		case "StrokeDashArray":
			FormDivBasicFieldToField(&inst.StrokeDashArray, formDiv)
		case "RX":
			FormDivBasicFieldToField(&inst.RX, formDiv)
		case "FontSize":
			FormDivBasicFieldToField(&inst.FontSize, formDiv)
		case "FontWeight":
			FormDivBasicFieldToField(&inst.FontWeight, formDiv)
		case "FontColor":
			FormDivBasicFieldToField(&inst.FontColor, formDiv)
		}
	}
}

func saveStageSet_DataStore_ProcessStage(
	inst *process.DataStore,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Acronym":
			FormDivBasicFieldToField(&inst.Acronym, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Datas":
			StageSetFormDivSliceOfPointersToField(inst, "Datas", &inst.Datas, func() []*process.Data { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Data]() }, formDiv, probe)
		case "IsDatasNodeExpanded":
			FormDivBasicFieldToField(&inst.IsDatasNodeExpanded, formDiv)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&inst.ComputedPrefix, formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&inst.IsExpanded, formDiv)
		case "SVG":
			FormDivBasicFieldToField(&inst.SVG, formDiv)
		}
	}
}

func saveStageSet_DataStoreShape_ProcessStage(
	inst *process.DataStoreShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "DataStore":
			StageSetFormDivSelectFieldToField(&inst.DataStore, probe.stageOfInterest.ProcessStage.GetInstancesSet[*process.DataStore](), formDiv)
		case "X":
			FormDivBasicFieldToField(&inst.X, formDiv)
		case "Y":
			FormDivBasicFieldToField(&inst.Y, formDiv)
		case "Width":
			FormDivBasicFieldToField(&inst.Width, formDiv)
		case "Height":
			FormDivBasicFieldToField(&inst.Height, formDiv)
		case "IsHidden":
			FormDivBasicFieldToField(&inst.IsHidden, formDiv)
		case "IsPresentationOverridden":
			FormDivBasicFieldToField(&inst.IsPresentationOverridden, formDiv)
		case "Color":
			FormDivBasicFieldToField(&inst.Color, formDiv)
		case "FillOpacity":
			FormDivBasicFieldToField(&inst.FillOpacity, formDiv)
		case "Stroke":
			FormDivBasicFieldToField(&inst.Stroke, formDiv)
		case "StrokeWidth":
			FormDivBasicFieldToField(&inst.StrokeWidth, formDiv)
		case "StrokeOpacity":
			FormDivBasicFieldToField(&inst.StrokeOpacity, formDiv)
		case "StrokeDashArray":
			FormDivBasicFieldToField(&inst.StrokeDashArray, formDiv)
		case "RX":
			FormDivBasicFieldToField(&inst.RX, formDiv)
		case "FontSize":
			FormDivBasicFieldToField(&inst.FontSize, formDiv)
		case "FontWeight":
			FormDivBasicFieldToField(&inst.FontWeight, formDiv)
		case "FontColor":
			FormDivBasicFieldToField(&inst.FontColor, formDiv)
		}
	}
}

func saveStageSet_DiagramProcess_ProcessStage(
	inst *process.DiagramProcess,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&inst.ComputedPrefix, formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&inst.IsExpanded, formDiv)
		case "IsChecked":
			FormDivBasicFieldToField(&inst.IsChecked, formDiv)
		case "IsEditable_":
			FormDivBasicFieldToField(&inst.IsEditable_, formDiv)
		case "IsShowPrefix":
			FormDivBasicFieldToField(&inst.IsShowPrefix, formDiv)
		case "IsShowPivotCorrespondences":
			FormDivBasicFieldToField(&inst.IsShowPivotCorrespondences, formDiv)
		case "DefaultBoxWidth":
			FormDivBasicFieldToField(&inst.DefaultBoxWidth, formDiv)
		case "DefaultBoxHeigth":
			FormDivBasicFieldToField(&inst.DefaultBoxHeigth, formDiv)
		case "Width":
			FormDivBasicFieldToField(&inst.Width, formDiv)
		case "Height":
			FormDivBasicFieldToField(&inst.Height, formDiv)
		case "Process_Shapes":
			StageSetFormDivSliceOfPointersToField(inst, "Process_Shapes", &inst.Process_Shapes, func() []*process.ProcessShape { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.ProcessShape]() }, formDiv, probe)
		case "IsProcesssNodeExpanded":
			FormDivBasicFieldToField(&inst.IsProcesssNodeExpanded, formDiv)
		case "ProcesssWhoseNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "ProcesssWhoseNodeIsExpanded", &inst.ProcesssWhoseNodeIsExpanded, func() []*process.Process { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Process]() }, formDiv, probe)
		case "Participant_Shapes":
			StageSetFormDivSliceOfPointersToField(inst, "Participant_Shapes", &inst.Participant_Shapes, func() []*process.ParticipantShape { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.ParticipantShape]() }, formDiv, probe)
		case "IsParticipantsNodeExpanded":
			FormDivBasicFieldToField(&inst.IsParticipantsNodeExpanded, formDiv)
		case "ParticipantWhoseNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "ParticipantWhoseNodeIsExpanded", &inst.ParticipantWhoseNodeIsExpanded, func() []*process.Participant { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Participant]() }, formDiv, probe)
		case "ExternalParticipant_Shapes":
			StageSetFormDivSliceOfPointersToField(inst, "ExternalParticipant_Shapes", &inst.ExternalParticipant_Shapes, func() []*process.ExternalParticipantShape { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.ExternalParticipantShape]() }, formDiv, probe)
		case "IsExternalParticipantsNodeExpanded":
			FormDivBasicFieldToField(&inst.IsExternalParticipantsNodeExpanded, formDiv)
		case "ExternalParticipantWhoseNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "ExternalParticipantWhoseNodeIsExpanded", &inst.ExternalParticipantWhoseNodeIsExpanded, func() []*process.ExternalParticipant { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.ExternalParticipant]() }, formDiv, probe)
		case "ExternalParticipantsWhoseOutDataFlowsNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "ExternalParticipantsWhoseOutDataFlowsNodeIsExpanded", &inst.ExternalParticipantsWhoseOutDataFlowsNodeIsExpanded, func() []*process.ExternalParticipant { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.ExternalParticipant]() }, formDiv, probe)
		case "ExternalParticipantsWhoseInDataFlowsNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "ExternalParticipantsWhoseInDataFlowsNodeIsExpanded", &inst.ExternalParticipantsWhoseInDataFlowsNodeIsExpanded, func() []*process.ExternalParticipant { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.ExternalParticipant]() }, formDiv, probe)
		case "TasksWhoseNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "TasksWhoseNodeIsExpanded", &inst.TasksWhoseNodeIsExpanded, func() []*process.Task { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Task]() }, formDiv, probe)
		case "Task_Shapes":
			StageSetFormDivSliceOfPointersToField(inst, "Task_Shapes", &inst.Task_Shapes, func() []*process.TaskShape { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.TaskShape]() }, formDiv, probe)
		case "ControlFlowsWhoseNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "ControlFlowsWhoseNodeIsExpanded", &inst.ControlFlowsWhoseNodeIsExpanded, func() []*process.ControlFlow { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.ControlFlow]() }, formDiv, probe)
		case "ControlFlow_Shapes":
			StageSetFormDivSliceOfPointersToField(inst, "ControlFlow_Shapes", &inst.ControlFlow_Shapes, func() []*process.ControlFlowShape { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.ControlFlowShape]() }, formDiv, probe)
		case "DataFlowsWhoseNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "DataFlowsWhoseNodeIsExpanded", &inst.DataFlowsWhoseNodeIsExpanded, func() []*process.DataFlow { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.DataFlow]() }, formDiv, probe)
		case "DataFlow_Shapes":
			StageSetFormDivSliceOfPointersToField(inst, "DataFlow_Shapes", &inst.DataFlow_Shapes, func() []*process.DataFlowShape { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.DataFlowShape]() }, formDiv, probe)
		case "DatasWhoseNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "DatasWhoseNodeIsExpanded", &inst.DatasWhoseNodeIsExpanded, func() []*process.Data { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Data]() }, formDiv, probe)
		case "Data_Shapes":
			StageSetFormDivSliceOfPointersToField(inst, "Data_Shapes", &inst.Data_Shapes, func() []*process.DataShape { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.DataShape]() }, formDiv, probe)
		case "DataFlowsWhoseDataNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "DataFlowsWhoseDataNodeIsExpanded", &inst.DataFlowsWhoseDataNodeIsExpanded, func() []*process.DataFlow { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.DataFlow]() }, formDiv, probe)
		case "ControlFlowsWhoseDataNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "ControlFlowsWhoseDataNodeIsExpanded", &inst.ControlFlowsWhoseDataNodeIsExpanded, func() []*process.ControlFlow { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.ControlFlow]() }, formDiv, probe)
		case "DataStore_Shapes":
			StageSetFormDivSliceOfPointersToField(inst, "DataStore_Shapes", &inst.DataStore_Shapes, func() []*process.DataStoreShape { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.DataStoreShape]() }, formDiv, probe)
		case "DataStoresWhoseNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "DataStoresWhoseNodeIsExpanded", &inst.DataStoresWhoseNodeIsExpanded, func() []*process.DataStore { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.DataStore]() }, formDiv, probe)
		case "IsDataStoresNodeExpanded":
			FormDivBasicFieldToField(&inst.IsDataStoresNodeExpanded, formDiv)
		case "DataStoresWhoseOutDataFlowsNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "DataStoresWhoseOutDataFlowsNodeIsExpanded", &inst.DataStoresWhoseOutDataFlowsNodeIsExpanded, func() []*process.DataStore { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.DataStore]() }, formDiv, probe)
		case "DataStoresWhoseInDataFlowsNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "DataStoresWhoseInDataFlowsNodeIsExpanded", &inst.DataStoresWhoseInDataFlowsNodeIsExpanded, func() []*process.DataStore { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.DataStore]() }, formDiv, probe)
		case "AllocatedResourcesWhoseNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "AllocatedResourcesWhoseNodeIsExpanded", &inst.AllocatedResourcesWhoseNodeIsExpanded, func() []*process.Resource { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Resource]() }, formDiv, probe)
		case "AllocatedResourceShapes":
			StageSetFormDivSliceOfPointersToField(inst, "AllocatedResourceShapes", &inst.AllocatedResourceShapes, func() []*process.AllocatedResourceShape { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.AllocatedResourceShape]() }, formDiv, probe)
		case "AllocatedProcessesWhoseNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "AllocatedProcessesWhoseNodeIsExpanded", &inst.AllocatedProcessesWhoseNodeIsExpanded, func() []*process.Process { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Process]() }, formDiv, probe)
		case "AllocatedProcessShapes":
			StageSetFormDivSliceOfPointersToField(inst, "AllocatedProcessShapes", &inst.AllocatedProcessShapes, func() []*process.AllocatedProcessShape { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.AllocatedProcessShape]() }, formDiv, probe)
		case "Note_Shapes":
			StageSetFormDivSliceOfPointersToField(inst, "Note_Shapes", &inst.Note_Shapes, func() []*process.NoteShape { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.NoteShape]() }, formDiv, probe)
		case "NotesWhoseNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "NotesWhoseNodeIsExpanded", &inst.NotesWhoseNodeIsExpanded, func() []*process.Note { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Note]() }, formDiv, probe)
		case "IsNotesNodeExpanded":
			FormDivBasicFieldToField(&inst.IsNotesNodeExpanded, formDiv)
		case "NoteTaskShapes":
			StageSetFormDivSliceOfPointersToField(inst, "NoteTaskShapes", &inst.NoteTaskShapes, func() []*process.NoteTaskShape { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.NoteTaskShape]() }, formDiv, probe)
		case "NoteDataFlowShapes":
			StageSetFormDivSliceOfPointersToField(inst, "NoteDataFlowShapes", &inst.NoteDataFlowShapes, func() []*process.NoteDataFlowShape { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.NoteDataFlowShape]() }, formDiv, probe)
		case "NoteControlFlowShapes":
			StageSetFormDivSliceOfPointersToField(inst, "NoteControlFlowShapes", &inst.NoteControlFlowShapes, func() []*process.NoteControlFlowShape { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.NoteControlFlowShape]() }, formDiv, probe)
		}
	}
}

func saveStageSet_ExternalParticipant_ProcessStage(
	inst *process.ExternalParticipant,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "IsProcessResource":
			FormDivBasicFieldToField(&inst.IsProcessResource, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "SVG":
			FormDivBasicFieldToField(&inst.SVG, formDiv)
		case "Resources":
			StageSetFormDivSliceOfPointersToField(inst, "Resources", &inst.Resources, func() []*process.Resource { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Resource]() }, formDiv, probe)
		case "IsResourcesNodeExpanded":
			FormDivBasicFieldToField(&inst.IsResourcesNodeExpanded, formDiv)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&inst.ComputedPrefix, formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&inst.IsExpanded, formDiv)
		case "Processes":
			StageSetFormDivSliceOfPointersToField(inst, "Processes", &inst.Processes, func() []*process.Process { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Process]() }, formDiv, probe)
		case "IsProcessesNodeExpanded":
			FormDivBasicFieldToField(&inst.IsProcessesNodeExpanded, formDiv)
		}
	}
}

func saveStageSet_ExternalParticipantShape_ProcessStage(
	inst *process.ExternalParticipantShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "ExternalParticipant":
			StageSetFormDivSelectFieldToField(&inst.ExternalParticipant, probe.stageOfInterest.ProcessStage.GetInstancesSet[*process.ExternalParticipant](), formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&inst.IsExpanded, formDiv)
		case "X":
			FormDivBasicFieldToField(&inst.X, formDiv)
		case "Y":
			FormDivBasicFieldToField(&inst.Y, formDiv)
		case "Width":
			FormDivBasicFieldToField(&inst.Width, formDiv)
		case "Height":
			FormDivBasicFieldToField(&inst.Height, formDiv)
		case "IsHidden":
			FormDivBasicFieldToField(&inst.IsHidden, formDiv)
		case "IsPresentationOverridden":
			FormDivBasicFieldToField(&inst.IsPresentationOverridden, formDiv)
		case "Color":
			FormDivBasicFieldToField(&inst.Color, formDiv)
		case "FillOpacity":
			FormDivBasicFieldToField(&inst.FillOpacity, formDiv)
		case "Stroke":
			FormDivBasicFieldToField(&inst.Stroke, formDiv)
		case "StrokeWidth":
			FormDivBasicFieldToField(&inst.StrokeWidth, formDiv)
		case "StrokeOpacity":
			FormDivBasicFieldToField(&inst.StrokeOpacity, formDiv)
		case "StrokeDashArray":
			FormDivBasicFieldToField(&inst.StrokeDashArray, formDiv)
		case "RX":
			FormDivBasicFieldToField(&inst.RX, formDiv)
		case "FontSize":
			FormDivBasicFieldToField(&inst.FontSize, formDiv)
		case "FontWeight":
			FormDivBasicFieldToField(&inst.FontWeight, formDiv)
		case "FontColor":
			FormDivBasicFieldToField(&inst.FontColor, formDiv)
		case "TailHeigth":
			FormDivBasicFieldToField(&inst.TailHeigth, formDiv)
		}
	}
}

func saveStageSet_Library_ProcessStage(
	inst *process.Library,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&inst.ComputedPrefix, formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&inst.IsExpanded, formDiv)
		case "IsRootLibrary":
			FormDivBasicFieldToField(&inst.IsRootLibrary, formDiv)
		case "SubLibraries":
			StageSetFormDivSliceOfPointersToField(inst, "SubLibraries", &inst.SubLibraries, func() []*process.Library { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Library]() }, formDiv, probe)
		case "IsSubLibrariesNodeExpanded":
			FormDivBasicFieldToField(&inst.IsSubLibrariesNodeExpanded, formDiv)
		case "SubLibrariesWhoseNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "SubLibrariesWhoseNodeIsExpanded", &inst.SubLibrariesWhoseNodeIsExpanded, func() []*process.Library { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Library]() }, formDiv, probe)
		case "NbPixPerCharacter":
			FormDivBasicFieldToField(&inst.NbPixPerCharacter, formDiv)
		case "LogoSVGFile":
			FormDivBasicFieldToField(&inst.LogoSVGFile, formDiv)
		case "RootProcesses":
			StageSetFormDivSliceOfPointersToField(inst, "RootProcesses", &inst.RootProcesses, func() []*process.Process { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Process]() }, formDiv, probe)
		case "IsProcessesNodeExpanded":
			FormDivBasicFieldToField(&inst.IsProcessesNodeExpanded, formDiv)
		case "ProcesssWhoseNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "ProcesssWhoseNodeIsExpanded", &inst.ProcesssWhoseNodeIsExpanded, func() []*process.Process { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Process]() }, formDiv, probe)
		case "RootDataFlows":
			StageSetFormDivSliceOfPointersToField(inst, "RootDataFlows", &inst.RootDataFlows, func() []*process.DataFlow { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.DataFlow]() }, formDiv, probe)
		case "IsDataFlowsNodeExpanded":
			FormDivBasicFieldToField(&inst.IsDataFlowsNodeExpanded, formDiv)
		case "DataFlowsWhoseNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "DataFlowsWhoseNodeIsExpanded", &inst.DataFlowsWhoseNodeIsExpanded, func() []*process.DataFlow { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.DataFlow]() }, formDiv, probe)
		case "ControlFlowsWhoseNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "ControlFlowsWhoseNodeIsExpanded", &inst.ControlFlowsWhoseNodeIsExpanded, func() []*process.ControlFlow { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.ControlFlow]() }, formDiv, probe)
		case "RootDatas":
			StageSetFormDivSliceOfPointersToField(inst, "RootDatas", &inst.RootDatas, func() []*process.Data { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Data]() }, formDiv, probe)
		case "IsDatasNodeExpanded":
			FormDivBasicFieldToField(&inst.IsDatasNodeExpanded, formDiv)
		case "DatasWhoseNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "DatasWhoseNodeIsExpanded", &inst.DatasWhoseNodeIsExpanded, func() []*process.Data { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Data]() }, formDiv, probe)
		case "RootDataStores":
			StageSetFormDivSliceOfPointersToField(inst, "RootDataStores", &inst.RootDataStores, func() []*process.DataStore { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.DataStore]() }, formDiv, probe)
		case "IsDataStoresNodeExpanded":
			FormDivBasicFieldToField(&inst.IsDataStoresNodeExpanded, formDiv)
		case "DataStoresWhoseNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "DataStoresWhoseNodeIsExpanded", &inst.DataStoresWhoseNodeIsExpanded, func() []*process.DataStore { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.DataStore]() }, formDiv, probe)
		case "RootResources":
			StageSetFormDivSliceOfPointersToField(inst, "RootResources", &inst.RootResources, func() []*process.Resource { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Resource]() }, formDiv, probe)
		case "IsResourcesNodeExpanded":
			FormDivBasicFieldToField(&inst.IsResourcesNodeExpanded, formDiv)
		case "ResourcesWhoseNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "ResourcesWhoseNodeIsExpanded", &inst.ResourcesWhoseNodeIsExpanded, func() []*process.Resource { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Resource]() }, formDiv, probe)
		case "ParticipantsWhoseNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "ParticipantsWhoseNodeIsExpanded", &inst.ParticipantsWhoseNodeIsExpanded, func() []*process.Participant { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Participant]() }, formDiv, probe)
		case "ExternalParticipantsWhoseNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "ExternalParticipantsWhoseNodeIsExpanded", &inst.ExternalParticipantsWhoseNodeIsExpanded, func() []*process.ExternalParticipant { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.ExternalParticipant]() }, formDiv, probe)
		case "RootNotes":
			StageSetFormDivSliceOfPointersToField(inst, "RootNotes", &inst.RootNotes, func() []*process.Note { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Note]() }, formDiv, probe)
		case "IsNotesNodeExpanded":
			FormDivBasicFieldToField(&inst.IsNotesNodeExpanded, formDiv)
		case "NotesWhoseNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "NotesWhoseNodeIsExpanded", &inst.NotesWhoseNodeIsExpanded, func() []*process.Note { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Note]() }, formDiv, probe)
		case "IsExpandedTmp":
			FormDivBasicFieldToField(&inst.IsExpandedTmp, formDiv)
		}
	}
}

func saveStageSet_Note_ProcessStage(
	inst *process.Note,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&inst.ComputedPrefix, formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&inst.IsExpanded, formDiv)
		case "IsTasksNodeExpanded":
			FormDivBasicFieldToField(&inst.IsTasksNodeExpanded, formDiv)
		case "Tasks":
			StageSetFormDivSliceOfPointersToField(inst, "Tasks", &inst.Tasks, func() []*process.Task { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Task]() }, formDiv, probe)
		case "IsDataFlowsNodeExpanded":
			FormDivBasicFieldToField(&inst.IsDataFlowsNodeExpanded, formDiv)
		case "DataFlows":
			StageSetFormDivSliceOfPointersToField(inst, "DataFlows", &inst.DataFlows, func() []*process.DataFlow { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.DataFlow]() }, formDiv, probe)
		case "IsControlFlowsNodeExpanded":
			FormDivBasicFieldToField(&inst.IsControlFlowsNodeExpanded, formDiv)
		case "ControlFlows":
			StageSetFormDivSliceOfPointersToField(inst, "ControlFlows", &inst.ControlFlows, func() []*process.ControlFlow { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.ControlFlow]() }, formDiv, probe)
		}
	}
}

func saveStageSet_NoteControlFlowShape_ProcessStage(
	inst *process.NoteControlFlowShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Note":
			StageSetFormDivSelectFieldToField(&inst.Note, probe.stageOfInterest.ProcessStage.GetInstancesSet[*process.Note](), formDiv)
		case "ControlFlow":
			StageSetFormDivSelectFieldToField(&inst.ControlFlow, probe.stageOfInterest.ProcessStage.GetInstancesSet[*process.ControlFlow](), formDiv)
		case "StartRatio":
			FormDivBasicFieldToField(&inst.StartRatio, formDiv)
		case "EndRatio":
			FormDivBasicFieldToField(&inst.EndRatio, formDiv)
		case "StartOrientation":
			StageSetFormDivEnumStringFieldToField(&inst.StartOrientation, formDiv)
		case "EndOrientation":
			StageSetFormDivEnumStringFieldToField(&inst.EndOrientation, formDiv)
		case "CornerOffsetRatio":
			FormDivBasicFieldToField(&inst.CornerOffsetRatio, formDiv)
		case "IsHidden":
			FormDivBasicFieldToField(&inst.IsHidden, formDiv)
		case "IsPresentationOverridden":
			FormDivBasicFieldToField(&inst.IsPresentationOverridden, formDiv)
		case "Stroke":
			FormDivBasicFieldToField(&inst.Stroke, formDiv)
		case "StrokeWidth":
			FormDivBasicFieldToField(&inst.StrokeWidth, formDiv)
		case "StrokeOpacity":
			FormDivBasicFieldToField(&inst.StrokeOpacity, formDiv)
		case "StrokeDashArray":
			FormDivBasicFieldToField(&inst.StrokeDashArray, formDiv)
		case "FontSize":
			FormDivBasicFieldToField(&inst.FontSize, formDiv)
		case "FontColor":
			FormDivBasicFieldToField(&inst.FontColor, formDiv)
		}
	}
}

func saveStageSet_NoteDataFlowShape_ProcessStage(
	inst *process.NoteDataFlowShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Note":
			StageSetFormDivSelectFieldToField(&inst.Note, probe.stageOfInterest.ProcessStage.GetInstancesSet[*process.Note](), formDiv)
		case "DataFlow":
			StageSetFormDivSelectFieldToField(&inst.DataFlow, probe.stageOfInterest.ProcessStage.GetInstancesSet[*process.DataFlow](), formDiv)
		case "StartRatio":
			FormDivBasicFieldToField(&inst.StartRatio, formDiv)
		case "EndRatio":
			FormDivBasicFieldToField(&inst.EndRatio, formDiv)
		case "StartOrientation":
			StageSetFormDivEnumStringFieldToField(&inst.StartOrientation, formDiv)
		case "EndOrientation":
			StageSetFormDivEnumStringFieldToField(&inst.EndOrientation, formDiv)
		case "CornerOffsetRatio":
			FormDivBasicFieldToField(&inst.CornerOffsetRatio, formDiv)
		case "IsHidden":
			FormDivBasicFieldToField(&inst.IsHidden, formDiv)
		case "IsPresentationOverridden":
			FormDivBasicFieldToField(&inst.IsPresentationOverridden, formDiv)
		case "Stroke":
			FormDivBasicFieldToField(&inst.Stroke, formDiv)
		case "StrokeWidth":
			FormDivBasicFieldToField(&inst.StrokeWidth, formDiv)
		case "StrokeOpacity":
			FormDivBasicFieldToField(&inst.StrokeOpacity, formDiv)
		case "StrokeDashArray":
			FormDivBasicFieldToField(&inst.StrokeDashArray, formDiv)
		case "FontSize":
			FormDivBasicFieldToField(&inst.FontSize, formDiv)
		case "FontColor":
			FormDivBasicFieldToField(&inst.FontColor, formDiv)
		}
	}
}

func saveStageSet_NoteShape_ProcessStage(
	inst *process.NoteShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Note":
			StageSetFormDivSelectFieldToField(&inst.Note, probe.stageOfInterest.ProcessStage.GetInstancesSet[*process.Note](), formDiv)
		case "X":
			FormDivBasicFieldToField(&inst.X, formDiv)
		case "Y":
			FormDivBasicFieldToField(&inst.Y, formDiv)
		case "Width":
			FormDivBasicFieldToField(&inst.Width, formDiv)
		case "Height":
			FormDivBasicFieldToField(&inst.Height, formDiv)
		case "IsHidden":
			FormDivBasicFieldToField(&inst.IsHidden, formDiv)
		case "IsPresentationOverridden":
			FormDivBasicFieldToField(&inst.IsPresentationOverridden, formDiv)
		case "Color":
			FormDivBasicFieldToField(&inst.Color, formDiv)
		case "FillOpacity":
			FormDivBasicFieldToField(&inst.FillOpacity, formDiv)
		case "Stroke":
			FormDivBasicFieldToField(&inst.Stroke, formDiv)
		case "StrokeWidth":
			FormDivBasicFieldToField(&inst.StrokeWidth, formDiv)
		case "StrokeOpacity":
			FormDivBasicFieldToField(&inst.StrokeOpacity, formDiv)
		case "StrokeDashArray":
			FormDivBasicFieldToField(&inst.StrokeDashArray, formDiv)
		case "RX":
			FormDivBasicFieldToField(&inst.RX, formDiv)
		case "FontSize":
			FormDivBasicFieldToField(&inst.FontSize, formDiv)
		case "FontWeight":
			FormDivBasicFieldToField(&inst.FontWeight, formDiv)
		case "FontColor":
			FormDivBasicFieldToField(&inst.FontColor, formDiv)
		}
	}
}

func saveStageSet_NoteTaskShape_ProcessStage(
	inst *process.NoteTaskShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Note":
			StageSetFormDivSelectFieldToField(&inst.Note, probe.stageOfInterest.ProcessStage.GetInstancesSet[*process.Note](), formDiv)
		case "Task":
			StageSetFormDivSelectFieldToField(&inst.Task, probe.stageOfInterest.ProcessStage.GetInstancesSet[*process.Task](), formDiv)
		case "StartRatio":
			FormDivBasicFieldToField(&inst.StartRatio, formDiv)
		case "EndRatio":
			FormDivBasicFieldToField(&inst.EndRatio, formDiv)
		case "StartOrientation":
			StageSetFormDivEnumStringFieldToField(&inst.StartOrientation, formDiv)
		case "EndOrientation":
			StageSetFormDivEnumStringFieldToField(&inst.EndOrientation, formDiv)
		case "CornerOffsetRatio":
			FormDivBasicFieldToField(&inst.CornerOffsetRatio, formDiv)
		case "IsHidden":
			FormDivBasicFieldToField(&inst.IsHidden, formDiv)
		case "IsPresentationOverridden":
			FormDivBasicFieldToField(&inst.IsPresentationOverridden, formDiv)
		case "Stroke":
			FormDivBasicFieldToField(&inst.Stroke, formDiv)
		case "StrokeWidth":
			FormDivBasicFieldToField(&inst.StrokeWidth, formDiv)
		case "StrokeOpacity":
			FormDivBasicFieldToField(&inst.StrokeOpacity, formDiv)
		case "StrokeDashArray":
			FormDivBasicFieldToField(&inst.StrokeDashArray, formDiv)
		case "FontSize":
			FormDivBasicFieldToField(&inst.FontSize, formDiv)
		case "FontColor":
			FormDivBasicFieldToField(&inst.FontColor, formDiv)
		}
	}
}

func saveStageSet_Participant_ProcessStage(
	inst *process.Participant,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "IsProcessResource":
			FormDivBasicFieldToField(&inst.IsProcessResource, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "SVG":
			FormDivBasicFieldToField(&inst.SVG, formDiv)
		case "Resources":
			StageSetFormDivSliceOfPointersToField(inst, "Resources", &inst.Resources, func() []*process.Resource { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Resource]() }, formDiv, probe)
		case "IsResourcesNodeExpanded":
			FormDivBasicFieldToField(&inst.IsResourcesNodeExpanded, formDiv)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&inst.ComputedPrefix, formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&inst.IsExpanded, formDiv)
		case "IsTasksNodeExpanded":
			FormDivBasicFieldToField(&inst.IsTasksNodeExpanded, formDiv)
		case "Tasks":
			StageSetFormDivSliceOfPointersToField(inst, "Tasks", &inst.Tasks, func() []*process.Task { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Task]() }, formDiv, probe)
		case "IsControlFlowsNodeExpanded":
			FormDivBasicFieldToField(&inst.IsControlFlowsNodeExpanded, formDiv)
		case "ControlFlows":
			StageSetFormDivSliceOfPointersToField(inst, "ControlFlows", &inst.ControlFlows, func() []*process.ControlFlow { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.ControlFlow]() }, formDiv, probe)
		case "TaskWhoseOutControlFlowsNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "TaskWhoseOutControlFlowsNodeIsExpanded", &inst.TaskWhoseOutControlFlowsNodeIsExpanded, func() []*process.Task { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Task]() }, formDiv, probe)
		case "TaskWhoseInControlFlowsNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "TaskWhoseInControlFlowsNodeIsExpanded", &inst.TaskWhoseInControlFlowsNodeIsExpanded, func() []*process.Task { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Task]() }, formDiv, probe)
		case "IsDataFlowsNodeExpanded":
			FormDivBasicFieldToField(&inst.IsDataFlowsNodeExpanded, formDiv)
		case "TaskWhoseOutDataFlowsNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "TaskWhoseOutDataFlowsNodeIsExpanded", &inst.TaskWhoseOutDataFlowsNodeIsExpanded, func() []*process.Task { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Task]() }, formDiv, probe)
		case "TaskWhoseInDataFlowsNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "TaskWhoseInDataFlowsNodeIsExpanded", &inst.TaskWhoseInDataFlowsNodeIsExpanded, func() []*process.Task { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Task]() }, formDiv, probe)
		}
	}
}

func saveStageSet_ParticipantShape_ProcessStage(
	inst *process.ParticipantShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Participant":
			StageSetFormDivSelectFieldToField(&inst.Participant, probe.stageOfInterest.ProcessStage.GetInstancesSet[*process.Participant](), formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&inst.IsExpanded, formDiv)
		case "X":
			FormDivBasicFieldToField(&inst.X, formDiv)
		case "Y":
			FormDivBasicFieldToField(&inst.Y, formDiv)
		case "Width":
			FormDivBasicFieldToField(&inst.Width, formDiv)
		case "Height":
			FormDivBasicFieldToField(&inst.Height, formDiv)
		case "IsHidden":
			FormDivBasicFieldToField(&inst.IsHidden, formDiv)
		case "IsPresentationOverridden":
			FormDivBasicFieldToField(&inst.IsPresentationOverridden, formDiv)
		case "Color":
			FormDivBasicFieldToField(&inst.Color, formDiv)
		case "FillOpacity":
			FormDivBasicFieldToField(&inst.FillOpacity, formDiv)
		case "Stroke":
			FormDivBasicFieldToField(&inst.Stroke, formDiv)
		case "StrokeWidth":
			FormDivBasicFieldToField(&inst.StrokeWidth, formDiv)
		case "StrokeOpacity":
			FormDivBasicFieldToField(&inst.StrokeOpacity, formDiv)
		case "StrokeDashArray":
			FormDivBasicFieldToField(&inst.StrokeDashArray, formDiv)
		case "RX":
			FormDivBasicFieldToField(&inst.RX, formDiv)
		case "FontSize":
			FormDivBasicFieldToField(&inst.FontSize, formDiv)
		case "FontWeight":
			FormDivBasicFieldToField(&inst.FontWeight, formDiv)
		case "FontColor":
			FormDivBasicFieldToField(&inst.FontColor, formDiv)
		case "WidthWeight":
			FormDivBasicFieldToField(&inst.WidthWeight, formDiv)
		}
	}
}

func saveStageSet_Process_ProcessStage(
	inst *process.Process,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&inst.ComputedPrefix, formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&inst.IsExpanded, formDiv)
		case "SVG":
			FormDivBasicFieldToField(&inst.SVG, formDiv)
		case "DiagramProcesss":
			StageSetFormDivSliceOfPointersToField(inst, "DiagramProcesss", &inst.DiagramProcesss, func() []*process.DiagramProcess { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.DiagramProcess]() }, formDiv, probe)
		case "DiagramProcessWhoseNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "DiagramProcessWhoseNodeIsExpanded", &inst.DiagramProcessWhoseNodeIsExpanded, func() []*process.DiagramProcess { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.DiagramProcess]() }, formDiv, probe)
		case "IsSubProcessNodeExpanded":
			FormDivBasicFieldToField(&inst.IsSubProcessNodeExpanded, formDiv)
		case "SubProcesses":
			StageSetFormDivSliceOfPointersToField(inst, "SubProcesses", &inst.SubProcesses, func() []*process.Process { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Process]() }, formDiv, probe)
		case "Participants":
			StageSetFormDivSliceOfPointersToField(inst, "Participants", &inst.Participants, func() []*process.Participant { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Participant]() }, formDiv, probe)
		case "ParticipantWhoseNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "ParticipantWhoseNodeIsExpanded", &inst.ParticipantWhoseNodeIsExpanded, func() []*process.Participant { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Participant]() }, formDiv, probe)
		case "DataFlows":
			StageSetFormDivSliceOfPointersToField(inst, "DataFlows", &inst.DataFlows, func() []*process.DataFlow { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.DataFlow]() }, formDiv, probe)
		case "IsDataFlowsNodeExpanded":
			FormDivBasicFieldToField(&inst.IsDataFlowsNodeExpanded, formDiv)
		case "ExternalParticipants":
			StageSetFormDivSliceOfPointersToField(inst, "ExternalParticipants", &inst.ExternalParticipants, func() []*process.ExternalParticipant { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.ExternalParticipant]() }, formDiv, probe)
		case "ExternalParticipantWhoseNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "ExternalParticipantWhoseNodeIsExpanded", &inst.ExternalParticipantWhoseNodeIsExpanded, func() []*process.ExternalParticipant { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.ExternalParticipant]() }, formDiv, probe)
		}
	}
}

func saveStageSet_ProcessShape_ProcessStage(
	inst *process.ProcessShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Process":
			StageSetFormDivSelectFieldToField(&inst.Process, probe.stageOfInterest.ProcessStage.GetInstancesSet[*process.Process](), formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&inst.IsExpanded, formDiv)
		case "X":
			FormDivBasicFieldToField(&inst.X, formDiv)
		case "Y":
			FormDivBasicFieldToField(&inst.Y, formDiv)
		case "Width":
			FormDivBasicFieldToField(&inst.Width, formDiv)
		case "Height":
			FormDivBasicFieldToField(&inst.Height, formDiv)
		case "IsHidden":
			FormDivBasicFieldToField(&inst.IsHidden, formDiv)
		case "IsPresentationOverridden":
			FormDivBasicFieldToField(&inst.IsPresentationOverridden, formDiv)
		case "Color":
			FormDivBasicFieldToField(&inst.Color, formDiv)
		case "FillOpacity":
			FormDivBasicFieldToField(&inst.FillOpacity, formDiv)
		case "Stroke":
			FormDivBasicFieldToField(&inst.Stroke, formDiv)
		case "StrokeWidth":
			FormDivBasicFieldToField(&inst.StrokeWidth, formDiv)
		case "StrokeOpacity":
			FormDivBasicFieldToField(&inst.StrokeOpacity, formDiv)
		case "StrokeDashArray":
			FormDivBasicFieldToField(&inst.StrokeDashArray, formDiv)
		case "RX":
			FormDivBasicFieldToField(&inst.RX, formDiv)
		case "FontSize":
			FormDivBasicFieldToField(&inst.FontSize, formDiv)
		case "FontWeight":
			FormDivBasicFieldToField(&inst.FontWeight, formDiv)
		case "FontColor":
			FormDivBasicFieldToField(&inst.FontColor, formDiv)
		}
	}
}

func saveStageSet_Resource_ProcessStage(
	inst *process.Resource,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Acronym":
			FormDivBasicFieldToField(&inst.Acronym, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&inst.ComputedPrefix, formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&inst.IsExpanded, formDiv)
		case "SVG":
			FormDivBasicFieldToField(&inst.SVG, formDiv)
		}
	}
}

func saveStageSet_Task_ProcessStage(
	inst *process.Task,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&inst.ComputedPrefix, formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&inst.IsExpanded, formDiv)
		case "IsStartTask":
			FormDivBasicFieldToField(&inst.IsStartTask, formDiv)
		case "IsEndTask":
			FormDivBasicFieldToField(&inst.IsEndTask, formDiv)
		case "IsForkJoin":
			FormDivBasicFieldToField(&inst.IsForkJoin, formDiv)
		case "IsDecisionNode":
			FormDivBasicFieldToField(&inst.IsDecisionNode, formDiv)
		case "Type":
			StageSetFormDivSelectFieldToField(&inst.Type, probe.stageOfInterest.ProcessStage.GetInstancesSet[*process.Process](), formDiv)
		case "IsTaskNameNotProcessName":
			FormDivBasicFieldToField(&inst.IsTaskNameNotProcessName, formDiv)
		}
	}
}

func saveStageSet_TaskShape_ProcessStage(
	inst *process.TaskShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Task":
			StageSetFormDivSelectFieldToField(&inst.Task, probe.stageOfInterest.ProcessStage.GetInstancesSet[*process.Task](), formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&inst.IsExpanded, formDiv)
		case "IsVertical":
			FormDivBasicFieldToField(&inst.IsVertical, formDiv)
		case "IsNameDisplayed":
			FormDivBasicFieldToField(&inst.IsNameDisplayed, formDiv)
		case "X":
			FormDivBasicFieldToField(&inst.X, formDiv)
		case "Y":
			FormDivBasicFieldToField(&inst.Y, formDiv)
		case "Width":
			FormDivBasicFieldToField(&inst.Width, formDiv)
		case "Height":
			FormDivBasicFieldToField(&inst.Height, formDiv)
		case "IsHidden":
			FormDivBasicFieldToField(&inst.IsHidden, formDiv)
		case "IsPresentationOverridden":
			FormDivBasicFieldToField(&inst.IsPresentationOverridden, formDiv)
		case "Color":
			FormDivBasicFieldToField(&inst.Color, formDiv)
		case "FillOpacity":
			FormDivBasicFieldToField(&inst.FillOpacity, formDiv)
		case "Stroke":
			FormDivBasicFieldToField(&inst.Stroke, formDiv)
		case "StrokeWidth":
			FormDivBasicFieldToField(&inst.StrokeWidth, formDiv)
		case "StrokeOpacity":
			FormDivBasicFieldToField(&inst.StrokeOpacity, formDiv)
		case "StrokeDashArray":
			FormDivBasicFieldToField(&inst.StrokeDashArray, formDiv)
		case "RX":
			FormDivBasicFieldToField(&inst.RX, formDiv)
		case "FontSize":
			FormDivBasicFieldToField(&inst.FontSize, formDiv)
		case "FontWeight":
			FormDivBasicFieldToField(&inst.FontWeight, formDiv)
		case "FontColor":
			FormDivBasicFieldToField(&inst.FontColor, formDiv)
		}
	}
}


func StageSetNewInstance_DataCorrespondence_Stage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New DataCorrespondence",
	}).Stage(probe.formStage)
	inst := new(models.DataCorrespondence)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.Lock()
			defer probe.stageOfInterest.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest)
			saveStageSet_DataCorrespondence_Stage(inst, probe, formGroup)
			probe.stageOfInterest.Commit()
			updateStageSetTable_DataCorrespondence_Stage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_DataCorrespondenceShape_Stage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New DataCorrespondenceShape",
	}).Stage(probe.formStage)
	inst := new(models.DataCorrespondenceShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.Lock()
			defer probe.stageOfInterest.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest)
			saveStageSet_DataCorrespondenceShape_Stage(inst, probe, formGroup)
			probe.stageOfInterest.Commit()
			updateStageSetTable_DataCorrespondenceShape_Stage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_DiagramArchi_Stage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New DiagramArchi",
	}).Stage(probe.formStage)
	inst := new(models.DiagramArchi)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.Lock()
			defer probe.stageOfInterest.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest)
			saveStageSet_DiagramArchi_Stage(inst, probe, formGroup)
			probe.stageOfInterest.Commit()
			updateStageSetTable_DiagramArchi_Stage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_Library_Stage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New Library",
	}).Stage(probe.formStage)
	inst := new(models.Library)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.Lock()
			defer probe.stageOfInterest.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest)
			saveStageSet_Library_Stage(inst, probe, formGroup)
			probe.stageOfInterest.Commit()
			updateStageSetTable_Library_Stage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_ResourceAllocation_Stage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New ResourceAllocation",
	}).Stage(probe.formStage)
	inst := new(models.ResourceAllocation)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.Lock()
			defer probe.stageOfInterest.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest)
			saveStageSet_ResourceAllocation_Stage(inst, probe, formGroup)
			probe.stageOfInterest.Commit()
			updateStageSetTable_ResourceAllocation_Stage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_ResourceAllocationShape_Stage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New ResourceAllocationShape",
	}).Stage(probe.formStage)
	inst := new(models.ResourceAllocationShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.Lock()
			defer probe.stageOfInterest.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest)
			saveStageSet_ResourceAllocationShape_Stage(inst, probe, formGroup)
			probe.stageOfInterest.Commit()
			updateStageSetTable_ResourceAllocationShape_Stage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_AllocatedResourceShape_StructureStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New AllocatedResourceShape",
	}).Stage(probe.formStage)
	inst := new(structure.AllocatedResourceShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.StructureStage.Lock()
			defer probe.stageOfInterest.StructureStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.StructureStage)
			saveStageSet_AllocatedResourceShape_StructureStage(inst, probe, formGroup)
			probe.stageOfInterest.StructureStage.Commit()
			updateStageSetTable_AllocatedResourceShape_StructureStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_AllocatedSystemShape_StructureStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New AllocatedSystemShape",
	}).Stage(probe.formStage)
	inst := new(structure.AllocatedSystemShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.StructureStage.Lock()
			defer probe.stageOfInterest.StructureStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.StructureStage)
			saveStageSet_AllocatedSystemShape_StructureStage(inst, probe, formGroup)
			probe.stageOfInterest.StructureStage.Commit()
			updateStageSetTable_AllocatedSystemShape_StructureStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_ControlFlow_StructureStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New ControlFlow",
	}).Stage(probe.formStage)
	inst := new(structure.ControlFlow)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.StructureStage.Lock()
			defer probe.stageOfInterest.StructureStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.StructureStage)
			saveStageSet_ControlFlow_StructureStage(inst, probe, formGroup)
			probe.stageOfInterest.StructureStage.Commit()
			updateStageSetTable_ControlFlow_StructureStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_ControlFlowShape_StructureStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New ControlFlowShape",
	}).Stage(probe.formStage)
	inst := new(structure.ControlFlowShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.StructureStage.Lock()
			defer probe.stageOfInterest.StructureStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.StructureStage)
			saveStageSet_ControlFlowShape_StructureStage(inst, probe, formGroup)
			probe.stageOfInterest.StructureStage.Commit()
			updateStageSetTable_ControlFlowShape_StructureStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_ControlPointShape_StructureStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New ControlPointShape",
	}).Stage(probe.formStage)
	inst := new(structure.ControlPointShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.StructureStage.Lock()
			defer probe.stageOfInterest.StructureStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.StructureStage)
			saveStageSet_ControlPointShape_StructureStage(inst, probe, formGroup)
			probe.stageOfInterest.StructureStage.Commit()
			updateStageSetTable_ControlPointShape_StructureStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_Data_StructureStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New Data",
	}).Stage(probe.formStage)
	inst := new(structure.Data)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.StructureStage.Lock()
			defer probe.stageOfInterest.StructureStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.StructureStage)
			saveStageSet_Data_StructureStage(inst, probe, formGroup)
			probe.stageOfInterest.StructureStage.Commit()
			updateStageSetTable_Data_StructureStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_DataFlow_StructureStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New DataFlow",
	}).Stage(probe.formStage)
	inst := new(structure.DataFlow)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.StructureStage.Lock()
			defer probe.stageOfInterest.StructureStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.StructureStage)
			saveStageSet_DataFlow_StructureStage(inst, probe, formGroup)
			probe.stageOfInterest.StructureStage.Commit()
			updateStageSetTable_DataFlow_StructureStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_DataFlowShape_StructureStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New DataFlowShape",
	}).Stage(probe.formStage)
	inst := new(structure.DataFlowShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.StructureStage.Lock()
			defer probe.stageOfInterest.StructureStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.StructureStage)
			saveStageSet_DataFlowShape_StructureStage(inst, probe, formGroup)
			probe.stageOfInterest.StructureStage.Commit()
			updateStageSetTable_DataFlowShape_StructureStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_DataShape_StructureStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New DataShape",
	}).Stage(probe.formStage)
	inst := new(structure.DataShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.StructureStage.Lock()
			defer probe.stageOfInterest.StructureStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.StructureStage)
			saveStageSet_DataShape_StructureStage(inst, probe, formGroup)
			probe.stageOfInterest.StructureStage.Commit()
			updateStageSetTable_DataShape_StructureStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_DiagramLayerState_StructureStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New DiagramLayerState",
	}).Stage(probe.formStage)
	inst := new(structure.DiagramLayerState)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.StructureStage.Lock()
			defer probe.stageOfInterest.StructureStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.StructureStage)
			saveStageSet_DiagramLayerState_StructureStage(inst, probe, formGroup)
			probe.stageOfInterest.StructureStage.Commit()
			updateStageSetTable_DiagramLayerState_StructureStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_DiagramStructure_StructureStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New DiagramStructure",
	}).Stage(probe.formStage)
	inst := new(structure.DiagramStructure)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.StructureStage.Lock()
			defer probe.stageOfInterest.StructureStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.StructureStage)
			saveStageSet_DiagramStructure_StructureStage(inst, probe, formGroup)
			probe.stageOfInterest.StructureStage.Commit()
			updateStageSetTable_DiagramStructure_StructureStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_ExternalPartShape_StructureStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New ExternalPartShape",
	}).Stage(probe.formStage)
	inst := new(structure.ExternalPartShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.StructureStage.Lock()
			defer probe.stageOfInterest.StructureStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.StructureStage)
			saveStageSet_ExternalPartShape_StructureStage(inst, probe, formGroup)
			probe.stageOfInterest.StructureStage.Commit()
			updateStageSetTable_ExternalPartShape_StructureStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_LayerDefinition_StructureStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New LayerDefinition",
	}).Stage(probe.formStage)
	inst := new(structure.LayerDefinition)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.StructureStage.Lock()
			defer probe.stageOfInterest.StructureStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.StructureStage)
			saveStageSet_LayerDefinition_StructureStage(inst, probe, formGroup)
			probe.stageOfInterest.StructureStage.Commit()
			updateStageSetTable_LayerDefinition_StructureStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_Library_StructureStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New Library",
	}).Stage(probe.formStage)
	inst := new(structure.Library)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.StructureStage.Lock()
			defer probe.stageOfInterest.StructureStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.StructureStage)
			saveStageSet_Library_StructureStage(inst, probe, formGroup)
			probe.stageOfInterest.StructureStage.Commit()
			updateStageSetTable_Library_StructureStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_Note_StructureStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New Note",
	}).Stage(probe.formStage)
	inst := new(structure.Note)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.StructureStage.Lock()
			defer probe.stageOfInterest.StructureStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.StructureStage)
			saveStageSet_Note_StructureStage(inst, probe, formGroup)
			probe.stageOfInterest.StructureStage.Commit()
			updateStageSetTable_Note_StructureStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_NoteDataFlowShape_StructureStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New NoteDataFlowShape",
	}).Stage(probe.formStage)
	inst := new(structure.NoteDataFlowShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.StructureStage.Lock()
			defer probe.stageOfInterest.StructureStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.StructureStage)
			saveStageSet_NoteDataFlowShape_StructureStage(inst, probe, formGroup)
			probe.stageOfInterest.StructureStage.Commit()
			updateStageSetTable_NoteDataFlowShape_StructureStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_NotePartShape_StructureStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New NotePartShape",
	}).Stage(probe.formStage)
	inst := new(structure.NotePartShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.StructureStage.Lock()
			defer probe.stageOfInterest.StructureStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.StructureStage)
			saveStageSet_NotePartShape_StructureStage(inst, probe, formGroup)
			probe.stageOfInterest.StructureStage.Commit()
			updateStageSetTable_NotePartShape_StructureStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_NotePortShape_StructureStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New NotePortShape",
	}).Stage(probe.formStage)
	inst := new(structure.NotePortShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.StructureStage.Lock()
			defer probe.stageOfInterest.StructureStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.StructureStage)
			saveStageSet_NotePortShape_StructureStage(inst, probe, formGroup)
			probe.stageOfInterest.StructureStage.Commit()
			updateStageSetTable_NotePortShape_StructureStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_NoteShape_StructureStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New NoteShape",
	}).Stage(probe.formStage)
	inst := new(structure.NoteShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.StructureStage.Lock()
			defer probe.stageOfInterest.StructureStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.StructureStage)
			saveStageSet_NoteShape_StructureStage(inst, probe, formGroup)
			probe.stageOfInterest.StructureStage.Commit()
			updateStageSetTable_NoteShape_StructureStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_Part_StructureStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New Part",
	}).Stage(probe.formStage)
	inst := new(structure.Part)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.StructureStage.Lock()
			defer probe.stageOfInterest.StructureStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.StructureStage)
			saveStageSet_Part_StructureStage(inst, probe, formGroup)
			probe.stageOfInterest.StructureStage.Commit()
			updateStageSetTable_Part_StructureStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_PartAnchoredPath_StructureStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New PartAnchoredPath",
	}).Stage(probe.formStage)
	inst := new(structure.PartAnchoredPath)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.StructureStage.Lock()
			defer probe.stageOfInterest.StructureStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.StructureStage)
			saveStageSet_PartAnchoredPath_StructureStage(inst, probe, formGroup)
			probe.stageOfInterest.StructureStage.Commit()
			updateStageSetTable_PartAnchoredPath_StructureStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_PartShape_StructureStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New PartShape",
	}).Stage(probe.formStage)
	inst := new(structure.PartShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.StructureStage.Lock()
			defer probe.stageOfInterest.StructureStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.StructureStage)
			saveStageSet_PartShape_StructureStage(inst, probe, formGroup)
			probe.stageOfInterest.StructureStage.Commit()
			updateStageSetTable_PartShape_StructureStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_Port_StructureStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New Port",
	}).Stage(probe.formStage)
	inst := new(structure.Port)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.StructureStage.Lock()
			defer probe.stageOfInterest.StructureStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.StructureStage)
			saveStageSet_Port_StructureStage(inst, probe, formGroup)
			probe.stageOfInterest.StructureStage.Commit()
			updateStageSetTable_Port_StructureStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_PortShape_StructureStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New PortShape",
	}).Stage(probe.formStage)
	inst := new(structure.PortShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.StructureStage.Lock()
			defer probe.stageOfInterest.StructureStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.StructureStage)
			saveStageSet_PortShape_StructureStage(inst, probe, formGroup)
			probe.stageOfInterest.StructureStage.Commit()
			updateStageSetTable_PortShape_StructureStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_Protocol_StructureStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New Protocol",
	}).Stage(probe.formStage)
	inst := new(structure.Protocol)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.StructureStage.Lock()
			defer probe.stageOfInterest.StructureStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.StructureStage)
			saveStageSet_Protocol_StructureStage(inst, probe, formGroup)
			probe.stageOfInterest.StructureStage.Commit()
			updateStageSetTable_Protocol_StructureStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_ProtocolLayer_StructureStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New ProtocolLayer",
	}).Stage(probe.formStage)
	inst := new(structure.ProtocolLayer)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.StructureStage.Lock()
			defer probe.stageOfInterest.StructureStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.StructureStage)
			saveStageSet_ProtocolLayer_StructureStage(inst, probe, formGroup)
			probe.stageOfInterest.StructureStage.Commit()
			updateStageSetTable_ProtocolLayer_StructureStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_ProtocolLayerShape_StructureStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New ProtocolLayerShape",
	}).Stage(probe.formStage)
	inst := new(structure.ProtocolLayerShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.StructureStage.Lock()
			defer probe.stageOfInterest.StructureStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.StructureStage)
			saveStageSet_ProtocolLayerShape_StructureStage(inst, probe, formGroup)
			probe.stageOfInterest.StructureStage.Commit()
			updateStageSetTable_ProtocolLayerShape_StructureStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_ProtocolShape_StructureStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New ProtocolShape",
	}).Stage(probe.formStage)
	inst := new(structure.ProtocolShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.StructureStage.Lock()
			defer probe.stageOfInterest.StructureStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.StructureStage)
			saveStageSet_ProtocolShape_StructureStage(inst, probe, formGroup)
			probe.stageOfInterest.StructureStage.Commit()
			updateStageSetTable_ProtocolShape_StructureStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_Resource_StructureStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New Resource",
	}).Stage(probe.formStage)
	inst := new(structure.Resource)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.StructureStage.Lock()
			defer probe.stageOfInterest.StructureStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.StructureStage)
			saveStageSet_Resource_StructureStage(inst, probe, formGroup)
			probe.stageOfInterest.StructureStage.Commit()
			updateStageSetTable_Resource_StructureStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_SemanticTag_StructureStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New SemanticTag",
	}).Stage(probe.formStage)
	inst := new(structure.SemanticTag)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.StructureStage.Lock()
			defer probe.stageOfInterest.StructureStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.StructureStage)
			saveStageSet_SemanticTag_StructureStage(inst, probe, formGroup)
			probe.stageOfInterest.StructureStage.Commit()
			updateStageSetTable_SemanticTag_StructureStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_System_StructureStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New System",
	}).Stage(probe.formStage)
	inst := new(structure.System)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.StructureStage.Lock()
			defer probe.stageOfInterest.StructureStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.StructureStage)
			saveStageSet_System_StructureStage(inst, probe, formGroup)
			probe.stageOfInterest.StructureStage.Commit()
			updateStageSetTable_System_StructureStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_SystemShape_StructureStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New SystemShape",
	}).Stage(probe.formStage)
	inst := new(structure.SystemShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.StructureStage.Lock()
			defer probe.stageOfInterest.StructureStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.StructureStage)
			saveStageSet_SystemShape_StructureStage(inst, probe, formGroup)
			probe.stageOfInterest.StructureStage.Commit()
			updateStageSetTable_SystemShape_StructureStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_AllocatedProcessShape_ProcessStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New AllocatedProcessShape",
	}).Stage(probe.formStage)
	inst := new(process.AllocatedProcessShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.ProcessStage.Lock()
			defer probe.stageOfInterest.ProcessStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.ProcessStage)
			saveStageSet_AllocatedProcessShape_ProcessStage(inst, probe, formGroup)
			probe.stageOfInterest.ProcessStage.Commit()
			updateStageSetTable_AllocatedProcessShape_ProcessStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_AllocatedResourceShape_ProcessStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New AllocatedResourceShape",
	}).Stage(probe.formStage)
	inst := new(process.AllocatedResourceShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.ProcessStage.Lock()
			defer probe.stageOfInterest.ProcessStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.ProcessStage)
			saveStageSet_AllocatedResourceShape_ProcessStage(inst, probe, formGroup)
			probe.stageOfInterest.ProcessStage.Commit()
			updateStageSetTable_AllocatedResourceShape_ProcessStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_ControlFlow_ProcessStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New ControlFlow",
	}).Stage(probe.formStage)
	inst := new(process.ControlFlow)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.ProcessStage.Lock()
			defer probe.stageOfInterest.ProcessStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.ProcessStage)
			saveStageSet_ControlFlow_ProcessStage(inst, probe, formGroup)
			probe.stageOfInterest.ProcessStage.Commit()
			updateStageSetTable_ControlFlow_ProcessStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_ControlFlowShape_ProcessStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New ControlFlowShape",
	}).Stage(probe.formStage)
	inst := new(process.ControlFlowShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.ProcessStage.Lock()
			defer probe.stageOfInterest.ProcessStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.ProcessStage)
			saveStageSet_ControlFlowShape_ProcessStage(inst, probe, formGroup)
			probe.stageOfInterest.ProcessStage.Commit()
			updateStageSetTable_ControlFlowShape_ProcessStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_Data_ProcessStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New Data",
	}).Stage(probe.formStage)
	inst := new(process.Data)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.ProcessStage.Lock()
			defer probe.stageOfInterest.ProcessStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.ProcessStage)
			saveStageSet_Data_ProcessStage(inst, probe, formGroup)
			probe.stageOfInterest.ProcessStage.Commit()
			updateStageSetTable_Data_ProcessStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_DataFlow_ProcessStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New DataFlow",
	}).Stage(probe.formStage)
	inst := new(process.DataFlow)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.ProcessStage.Lock()
			defer probe.stageOfInterest.ProcessStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.ProcessStage)
			saveStageSet_DataFlow_ProcessStage(inst, probe, formGroup)
			probe.stageOfInterest.ProcessStage.Commit()
			updateStageSetTable_DataFlow_ProcessStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_DataFlowShape_ProcessStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New DataFlowShape",
	}).Stage(probe.formStage)
	inst := new(process.DataFlowShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.ProcessStage.Lock()
			defer probe.stageOfInterest.ProcessStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.ProcessStage)
			saveStageSet_DataFlowShape_ProcessStage(inst, probe, formGroup)
			probe.stageOfInterest.ProcessStage.Commit()
			updateStageSetTable_DataFlowShape_ProcessStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_DataShape_ProcessStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New DataShape",
	}).Stage(probe.formStage)
	inst := new(process.DataShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.ProcessStage.Lock()
			defer probe.stageOfInterest.ProcessStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.ProcessStage)
			saveStageSet_DataShape_ProcessStage(inst, probe, formGroup)
			probe.stageOfInterest.ProcessStage.Commit()
			updateStageSetTable_DataShape_ProcessStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_DataStore_ProcessStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New DataStore",
	}).Stage(probe.formStage)
	inst := new(process.DataStore)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.ProcessStage.Lock()
			defer probe.stageOfInterest.ProcessStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.ProcessStage)
			saveStageSet_DataStore_ProcessStage(inst, probe, formGroup)
			probe.stageOfInterest.ProcessStage.Commit()
			updateStageSetTable_DataStore_ProcessStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_DataStoreShape_ProcessStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New DataStoreShape",
	}).Stage(probe.formStage)
	inst := new(process.DataStoreShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.ProcessStage.Lock()
			defer probe.stageOfInterest.ProcessStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.ProcessStage)
			saveStageSet_DataStoreShape_ProcessStage(inst, probe, formGroup)
			probe.stageOfInterest.ProcessStage.Commit()
			updateStageSetTable_DataStoreShape_ProcessStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_DiagramProcess_ProcessStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New DiagramProcess",
	}).Stage(probe.formStage)
	inst := new(process.DiagramProcess)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.ProcessStage.Lock()
			defer probe.stageOfInterest.ProcessStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.ProcessStage)
			saveStageSet_DiagramProcess_ProcessStage(inst, probe, formGroup)
			probe.stageOfInterest.ProcessStage.Commit()
			updateStageSetTable_DiagramProcess_ProcessStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_ExternalParticipant_ProcessStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New ExternalParticipant",
	}).Stage(probe.formStage)
	inst := new(process.ExternalParticipant)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.ProcessStage.Lock()
			defer probe.stageOfInterest.ProcessStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.ProcessStage)
			saveStageSet_ExternalParticipant_ProcessStage(inst, probe, formGroup)
			probe.stageOfInterest.ProcessStage.Commit()
			updateStageSetTable_ExternalParticipant_ProcessStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_ExternalParticipantShape_ProcessStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New ExternalParticipantShape",
	}).Stage(probe.formStage)
	inst := new(process.ExternalParticipantShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.ProcessStage.Lock()
			defer probe.stageOfInterest.ProcessStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.ProcessStage)
			saveStageSet_ExternalParticipantShape_ProcessStage(inst, probe, formGroup)
			probe.stageOfInterest.ProcessStage.Commit()
			updateStageSetTable_ExternalParticipantShape_ProcessStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_Library_ProcessStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New Library",
	}).Stage(probe.formStage)
	inst := new(process.Library)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.ProcessStage.Lock()
			defer probe.stageOfInterest.ProcessStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.ProcessStage)
			saveStageSet_Library_ProcessStage(inst, probe, formGroup)
			probe.stageOfInterest.ProcessStage.Commit()
			updateStageSetTable_Library_ProcessStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_Note_ProcessStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New Note",
	}).Stage(probe.formStage)
	inst := new(process.Note)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.ProcessStage.Lock()
			defer probe.stageOfInterest.ProcessStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.ProcessStage)
			saveStageSet_Note_ProcessStage(inst, probe, formGroup)
			probe.stageOfInterest.ProcessStage.Commit()
			updateStageSetTable_Note_ProcessStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_NoteControlFlowShape_ProcessStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New NoteControlFlowShape",
	}).Stage(probe.formStage)
	inst := new(process.NoteControlFlowShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.ProcessStage.Lock()
			defer probe.stageOfInterest.ProcessStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.ProcessStage)
			saveStageSet_NoteControlFlowShape_ProcessStage(inst, probe, formGroup)
			probe.stageOfInterest.ProcessStage.Commit()
			updateStageSetTable_NoteControlFlowShape_ProcessStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_NoteDataFlowShape_ProcessStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New NoteDataFlowShape",
	}).Stage(probe.formStage)
	inst := new(process.NoteDataFlowShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.ProcessStage.Lock()
			defer probe.stageOfInterest.ProcessStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.ProcessStage)
			saveStageSet_NoteDataFlowShape_ProcessStage(inst, probe, formGroup)
			probe.stageOfInterest.ProcessStage.Commit()
			updateStageSetTable_NoteDataFlowShape_ProcessStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_NoteShape_ProcessStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New NoteShape",
	}).Stage(probe.formStage)
	inst := new(process.NoteShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.ProcessStage.Lock()
			defer probe.stageOfInterest.ProcessStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.ProcessStage)
			saveStageSet_NoteShape_ProcessStage(inst, probe, formGroup)
			probe.stageOfInterest.ProcessStage.Commit()
			updateStageSetTable_NoteShape_ProcessStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_NoteTaskShape_ProcessStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New NoteTaskShape",
	}).Stage(probe.formStage)
	inst := new(process.NoteTaskShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.ProcessStage.Lock()
			defer probe.stageOfInterest.ProcessStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.ProcessStage)
			saveStageSet_NoteTaskShape_ProcessStage(inst, probe, formGroup)
			probe.stageOfInterest.ProcessStage.Commit()
			updateStageSetTable_NoteTaskShape_ProcessStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_Participant_ProcessStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New Participant",
	}).Stage(probe.formStage)
	inst := new(process.Participant)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.ProcessStage.Lock()
			defer probe.stageOfInterest.ProcessStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.ProcessStage)
			saveStageSet_Participant_ProcessStage(inst, probe, formGroup)
			probe.stageOfInterest.ProcessStage.Commit()
			updateStageSetTable_Participant_ProcessStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_ParticipantShape_ProcessStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New ParticipantShape",
	}).Stage(probe.formStage)
	inst := new(process.ParticipantShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.ProcessStage.Lock()
			defer probe.stageOfInterest.ProcessStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.ProcessStage)
			saveStageSet_ParticipantShape_ProcessStage(inst, probe, formGroup)
			probe.stageOfInterest.ProcessStage.Commit()
			updateStageSetTable_ParticipantShape_ProcessStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_Process_ProcessStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New Process",
	}).Stage(probe.formStage)
	inst := new(process.Process)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.ProcessStage.Lock()
			defer probe.stageOfInterest.ProcessStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.ProcessStage)
			saveStageSet_Process_ProcessStage(inst, probe, formGroup)
			probe.stageOfInterest.ProcessStage.Commit()
			updateStageSetTable_Process_ProcessStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_ProcessShape_ProcessStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New ProcessShape",
	}).Stage(probe.formStage)
	inst := new(process.ProcessShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.ProcessStage.Lock()
			defer probe.stageOfInterest.ProcessStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.ProcessStage)
			saveStageSet_ProcessShape_ProcessStage(inst, probe, formGroup)
			probe.stageOfInterest.ProcessStage.Commit()
			updateStageSetTable_ProcessShape_ProcessStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_Resource_ProcessStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New Resource",
	}).Stage(probe.formStage)
	inst := new(process.Resource)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.ProcessStage.Lock()
			defer probe.stageOfInterest.ProcessStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.ProcessStage)
			saveStageSet_Resource_ProcessStage(inst, probe, formGroup)
			probe.stageOfInterest.ProcessStage.Commit()
			updateStageSetTable_Resource_ProcessStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_Task_ProcessStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New Task",
	}).Stage(probe.formStage)
	inst := new(process.Task)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.ProcessStage.Lock()
			defer probe.stageOfInterest.ProcessStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.ProcessStage)
			saveStageSet_Task_ProcessStage(inst, probe, formGroup)
			probe.stageOfInterest.ProcessStage.Commit()
			updateStageSetTable_Task_ProcessStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

func StageSetNewInstance_TaskShape_ProcessStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New TaskShape",
	}).Stage(probe.formStage)
	inst := new(process.TaskShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.ProcessStage.Lock()
			defer probe.stageOfInterest.ProcessStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.ProcessStage)
			saveStageSet_TaskShape_ProcessStage(inst, probe, formGroup)
			probe.stageOfInterest.ProcessStage.Commit()
			updateStageSetTable_TaskShape_ProcessStage(probe)
			probe.ux_tree()
			if probe.docStager != nil {
				probe.docStager.SetMap_GongStructName_InstancesNb(probe.ComputeInstancesNb())
				probe.docStager.Svg()
				probe.docStager.Tree()
			}
			FillUpFormFromGongstruct(inst, probe)
		},
	}
	FillUpForm(inst, formGroup, probe)
	probe.formStage.Commit()
}

