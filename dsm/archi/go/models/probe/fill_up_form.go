// generated code - do not edit
package probe

import (
	"sort"
	"strings"

	form "github.com/fullstack-lang/gong/lib/form/go/models"

	"github.com/fullstack-lang/gong/dsm/archi/go/models"
	structure "github.com/fullstack-lang/gong/dsm/structure/go/models"
	process "github.com/fullstack-lang/gong/dsm/process/go/models"
)

const FormName = "Form"

var (
	_ = sort.Strings
	_ = strings.Join
)

func FillUpForm(
	instance any,
	formGroup *form.FormGroup,
	probe *Probe,
) {
	switch inst := instance.(type) {
	case *models.DataCorrespondence:
		StageSetBasicFieldtoFormWithOptions("Name", inst.Name, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetEnumStringFieldToForm("MappingKind", inst.MappingKind, formGroup, probe.formStage)
		StageSetBasicFieldtoFormWithOptions("TransformationRule", inst.TransformationRule, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetAssociationSliceToForm("ProcessDatas", &inst.ProcessDatas, func() []*process.Data { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Data]() }, "process.Data", formGroup, probe)
		StageSetAssociationSliceToForm("StructureDatas", &inst.StructureDatas, func() []*structure.Data { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Data]() }, "structure.Data", formGroup, probe)
		StageSetBasicFieldtoForm("ComputedPrefix", inst.ComputedPrefix, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsExpanded", inst.IsExpanded, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.DataCorrespondenceShapes {
				if src.DataCorrespondence == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.DataCorrespondenceShape", "DataCorrespondence", refNames, formGroup, probe.formStage)
		}

		StageSetAssociationReverseSliceToForm("models.DiagramArchi", "DataCorrespondences", inst, func() []*models.DiagramArchi { return probe.stageOfInterest.GetInstancesByOrder[*models.DiagramArchi]() }, func(owner *models.DiagramArchi) *[]*models.DataCorrespondence { return &owner.DataCorrespondences }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("models.Library", "DataCorrespondences", inst, func() []*models.Library { return probe.stageOfInterest.GetInstancesByOrder[*models.Library]() }, func(owner *models.Library) *[]*models.DataCorrespondence { return &owner.DataCorrespondences }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("models.Library", "DataCorrespondencesWhoseNodeIsExpanded", inst, func() []*models.Library { return probe.stageOfInterest.GetInstancesByOrder[*models.Library]() }, func(owner *models.Library) *[]*models.DataCorrespondence { return &owner.DataCorrespondencesWhoseNodeIsExpanded }, formGroup, probe)
	case *models.DataCorrespondenceShape:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("DataCorrespondence", inst.DataCorrespondence, formGroup, probe.stageOfInterest.GetInstancesSet[*models.DataCorrespondence](), probe.formStage)
		StageSetBasicFieldtoForm("X", inst.X, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Y", inst.Y, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Width", inst.Width, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Height", inst.Height, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsHidden", inst.IsHidden, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsPresentationOverridden", inst.IsPresentationOverridden, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Color", inst.Color, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FillOpacity", inst.FillOpacity, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Stroke", inst.Stroke, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeWidth", inst.StrokeWidth, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeOpacity", inst.StrokeOpacity, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeDashArray", inst.StrokeDashArray, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("RX", inst.RX, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontSize", inst.FontSize, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontWeight", inst.FontWeight, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontColor", inst.FontColor, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsLayoutDirectionDifferent", inst.IsLayoutDirectionDifferent, probe.formStage, formGroup)

		StageSetAssociationReverseSliceToForm("models.DiagramArchi", "DataCorrespondence_Shapes", inst, func() []*models.DiagramArchi { return probe.stageOfInterest.GetInstancesByOrder[*models.DiagramArchi]() }, func(owner *models.DiagramArchi) *[]*models.DataCorrespondenceShape { return &owner.DataCorrespondence_Shapes }, formGroup, probe)
	case *models.DiagramArchi:
		StageSetBasicFieldtoFormWithOptions("Name", inst.Name, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetBasicFieldtoFormWithOptions("Description", inst.Description, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetBasicFieldtoForm("ComputedPrefix", inst.ComputedPrefix, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsExpanded", inst.IsExpanded, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsChecked", inst.IsChecked, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsEditable_", inst.IsEditable_, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsShowPrefix", inst.IsShowPrefix, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsInAutoLayoutMode", inst.IsInAutoLayoutMode, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Width", inst.Width, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Height", inst.Height, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("DefaultBoxWidth", inst.DefaultBoxWidth, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("DefaultBoxHeigth", inst.DefaultBoxHeigth, probe.formStage, formGroup)
		AssociationSliceToForm("ResourceAllocations", inst, &inst.ResourceAllocations, formGroup, probe)
		AssociationSliceToForm("ResourceAllocation_Shapes", inst, &inst.ResourceAllocation_Shapes, formGroup, probe)
		AssociationSliceToForm("DataCorrespondences", inst, &inst.DataCorrespondences, formGroup, probe)
		AssociationSliceToForm("DataCorrespondence_Shapes", inst, &inst.DataCorrespondence_Shapes, formGroup, probe)
		AssociationSliceToForm("ProcessParticipant_Shapes", inst, &inst.ProcessParticipant_Shapes, formGroup, probe)
		AssociationSliceToForm("ProcessResource_Shapes", inst, &inst.ProcessResource_Shapes, formGroup, probe)
		AssociationSliceToForm("ProcessData_Shapes", inst, &inst.ProcessData_Shapes, formGroup, probe)
		AssociationSliceToForm("StructureSystem_Shapes", inst, &inst.StructureSystem_Shapes, formGroup, probe)
		AssociationSliceToForm("StructurePart_Shapes", inst, &inst.StructurePart_Shapes, formGroup, probe)
		AssociationSliceToForm("StructureData_Shapes", inst, &inst.StructureData_Shapes, formGroup, probe)
		StageSetBasicFieldtoForm("IsProcessElementsNodeExpanded", inst.IsProcessElementsNodeExpanded, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsResourceAllocationsNodeExpanded", inst.IsResourceAllocationsNodeExpanded, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsDataCorrespondencesNodeExpanded", inst.IsDataCorrespondencesNodeExpanded, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsStructureElementsNodeExpanded", inst.IsStructureElementsNodeExpanded, probe.formStage, formGroup)

		StageSetAssociationReverseSliceToForm("models.Library", "Diagrams", inst, func() []*models.Library { return probe.stageOfInterest.GetInstancesByOrder[*models.Library]() }, func(owner *models.Library) *[]*models.DiagramArchi { return &owner.Diagrams }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("models.Library", "DiagramsWhoseNodeIsExpanded", inst, func() []*models.Library { return probe.stageOfInterest.GetInstancesByOrder[*models.Library]() }, func(owner *models.Library) *[]*models.DiagramArchi { return &owner.DiagramsWhoseNodeIsExpanded }, formGroup, probe)
	case *models.Library:
		StageSetBasicFieldtoFormWithOptions("Name", inst.Name, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetBasicFieldtoFormWithOptions("Description", inst.Description, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetBasicFieldtoForm("ComputedPrefix", inst.ComputedPrefix, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsExpanded", inst.IsExpanded, probe.formStage, formGroup)
		AssociationSliceToForm("SubLibraries", inst, &inst.SubLibraries, formGroup, probe)
		AssociationSliceToForm("ResourceAllocations", inst, &inst.ResourceAllocations, formGroup, probe)
		AssociationSliceToForm("DataCorrespondences", inst, &inst.DataCorrespondences, formGroup, probe)
		AssociationSliceToForm("Diagrams", inst, &inst.Diagrams, formGroup, probe)
		StageSetBasicFieldtoForm("IsRootLibrary", inst.IsRootLibrary, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NbPixPerCharacter", inst.NbPixPerCharacter, probe.formStage, formGroup)
		StageSetBasicFieldtoFormWithOptions("LogoSVGFile", inst.LogoSVGFile, probe.formStage, formGroup, false, true, 600, true, 300, false)
		StageSetBasicFieldtoForm("IsSubLibrariesNodeExpanded", inst.IsSubLibrariesNodeExpanded, probe.formStage, formGroup)
		AssociationSliceToForm("SubLibrariesWhoseNodeIsExpanded", inst, &inst.SubLibrariesWhoseNodeIsExpanded, formGroup, probe)
		StageSetBasicFieldtoForm("IsResourceAllocationsNodeExpanded", inst.IsResourceAllocationsNodeExpanded, probe.formStage, formGroup)
		AssociationSliceToForm("ResourceAllocationsWhoseNodeIsExpanded", inst, &inst.ResourceAllocationsWhoseNodeIsExpanded, formGroup, probe)
		StageSetBasicFieldtoForm("IsDataCorrespondencesNodeExpanded", inst.IsDataCorrespondencesNodeExpanded, probe.formStage, formGroup)
		AssociationSliceToForm("DataCorrespondencesWhoseNodeIsExpanded", inst, &inst.DataCorrespondencesWhoseNodeIsExpanded, formGroup, probe)
		StageSetBasicFieldtoForm("IsDiagramsNodeExpanded", inst.IsDiagramsNodeExpanded, probe.formStage, formGroup)
		AssociationSliceToForm("DiagramsWhoseNodeIsExpanded", inst, &inst.DiagramsWhoseNodeIsExpanded, formGroup, probe)
		StageSetBasicFieldtoForm("IsStructureToProcessNodeExpanded", inst.IsStructureToProcessNodeExpanded, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsProcessToStructureNodeExpanded", inst.IsProcessToStructureNodeExpanded, probe.formStage, formGroup)

		StageSetAssociationReverseSliceToForm("models.Library", "SubLibraries", inst, func() []*models.Library { return probe.stageOfInterest.GetInstancesByOrder[*models.Library]() }, func(owner *models.Library) *[]*models.Library { return &owner.SubLibraries }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("models.Library", "SubLibrariesWhoseNodeIsExpanded", inst, func() []*models.Library { return probe.stageOfInterest.GetInstancesByOrder[*models.Library]() }, func(owner *models.Library) *[]*models.Library { return &owner.SubLibrariesWhoseNodeIsExpanded }, formGroup, probe)
	case *models.ProcessDataShape:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Data", inst.Data, formGroup, probe.stageOfInterest.ProcessStage.GetInstancesSet[*process.Data](), probe.formStage)
		StageSetBasicFieldtoForm("X", inst.X, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Y", inst.Y, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Width", inst.Width, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Height", inst.Height, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsHidden", inst.IsHidden, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsPresentationOverridden", inst.IsPresentationOverridden, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Color", inst.Color, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FillOpacity", inst.FillOpacity, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Stroke", inst.Stroke, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeWidth", inst.StrokeWidth, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeOpacity", inst.StrokeOpacity, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeDashArray", inst.StrokeDashArray, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("RX", inst.RX, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontSize", inst.FontSize, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontWeight", inst.FontWeight, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontColor", inst.FontColor, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsLayoutDirectionDifferent", inst.IsLayoutDirectionDifferent, probe.formStage, formGroup)

		StageSetAssociationReverseSliceToForm("models.DiagramArchi", "ProcessData_Shapes", inst, func() []*models.DiagramArchi { return probe.stageOfInterest.GetInstancesByOrder[*models.DiagramArchi]() }, func(owner *models.DiagramArchi) *[]*models.ProcessDataShape { return &owner.ProcessData_Shapes }, formGroup, probe)
	case *models.ProcessParticipantShape:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Participant", inst.Participant, formGroup, probe.stageOfInterest.ProcessStage.GetInstancesSet[*process.Participant](), probe.formStage)
		StageSetBasicFieldtoForm("X", inst.X, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Y", inst.Y, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Width", inst.Width, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Height", inst.Height, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsHidden", inst.IsHidden, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsPresentationOverridden", inst.IsPresentationOverridden, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Color", inst.Color, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FillOpacity", inst.FillOpacity, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Stroke", inst.Stroke, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeWidth", inst.StrokeWidth, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeOpacity", inst.StrokeOpacity, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeDashArray", inst.StrokeDashArray, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("RX", inst.RX, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontSize", inst.FontSize, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontWeight", inst.FontWeight, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontColor", inst.FontColor, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsLayoutDirectionDifferent", inst.IsLayoutDirectionDifferent, probe.formStage, formGroup)

		StageSetAssociationReverseSliceToForm("models.DiagramArchi", "ProcessParticipant_Shapes", inst, func() []*models.DiagramArchi { return probe.stageOfInterest.GetInstancesByOrder[*models.DiagramArchi]() }, func(owner *models.DiagramArchi) *[]*models.ProcessParticipantShape { return &owner.ProcessParticipant_Shapes }, formGroup, probe)
	case *models.ProcessResourceShape:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Resource", inst.Resource, formGroup, probe.stageOfInterest.ProcessStage.GetInstancesSet[*process.Resource](), probe.formStage)
		StageSetBasicFieldtoForm("X", inst.X, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Y", inst.Y, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Width", inst.Width, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Height", inst.Height, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsHidden", inst.IsHidden, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsPresentationOverridden", inst.IsPresentationOverridden, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Color", inst.Color, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FillOpacity", inst.FillOpacity, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Stroke", inst.Stroke, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeWidth", inst.StrokeWidth, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeOpacity", inst.StrokeOpacity, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeDashArray", inst.StrokeDashArray, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("RX", inst.RX, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontSize", inst.FontSize, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontWeight", inst.FontWeight, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontColor", inst.FontColor, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsLayoutDirectionDifferent", inst.IsLayoutDirectionDifferent, probe.formStage, formGroup)

		StageSetAssociationReverseSliceToForm("models.DiagramArchi", "ProcessResource_Shapes", inst, func() []*models.DiagramArchi { return probe.stageOfInterest.GetInstancesByOrder[*models.DiagramArchi]() }, func(owner *models.DiagramArchi) *[]*models.ProcessResourceShape { return &owner.ProcessResource_Shapes }, formGroup, probe)
	case *models.ResourceAllocation:
		StageSetBasicFieldtoFormWithOptions("Name", inst.Name, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetEnumStringFieldToForm("Role", inst.Role, formGroup, probe.formStage)
		StageSetBasicFieldtoFormWithOptions("Rationale", inst.Rationale, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetAssociationSliceToForm("ProcessParticipants", &inst.ProcessParticipants, func() []*process.Participant { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Participant]() }, "process.Participant", formGroup, probe)
		StageSetAssociationSliceToForm("ProcessResources", &inst.ProcessResources, func() []*process.Resource { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Resource]() }, "process.Resource", formGroup, probe)
		StageSetAssociationSliceToForm("StructureSystems", &inst.StructureSystems, func() []*structure.System { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.System]() }, "structure.System", formGroup, probe)
		StageSetAssociationSliceToForm("StructureParts", &inst.StructureParts, func() []*structure.Part { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Part]() }, "structure.Part", formGroup, probe)
		StageSetBasicFieldtoForm("ComputedPrefix", inst.ComputedPrefix, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsExpanded", inst.IsExpanded, probe.formStage, formGroup)

		StageSetAssociationReverseSliceToForm("models.DiagramArchi", "ResourceAllocations", inst, func() []*models.DiagramArchi { return probe.stageOfInterest.GetInstancesByOrder[*models.DiagramArchi]() }, func(owner *models.DiagramArchi) *[]*models.ResourceAllocation { return &owner.ResourceAllocations }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("models.Library", "ResourceAllocations", inst, func() []*models.Library { return probe.stageOfInterest.GetInstancesByOrder[*models.Library]() }, func(owner *models.Library) *[]*models.ResourceAllocation { return &owner.ResourceAllocations }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("models.Library", "ResourceAllocationsWhoseNodeIsExpanded", inst, func() []*models.Library { return probe.stageOfInterest.GetInstancesByOrder[*models.Library]() }, func(owner *models.Library) *[]*models.ResourceAllocation { return &owner.ResourceAllocationsWhoseNodeIsExpanded }, formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.ResourceAllocationShapes {
				if src.ResourceAllocation == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.ResourceAllocationShape", "ResourceAllocation", refNames, formGroup, probe.formStage)
		}
	case *models.ResourceAllocationShape:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("ResourceAllocation", inst.ResourceAllocation, formGroup, probe.stageOfInterest.GetInstancesSet[*models.ResourceAllocation](), probe.formStage)
		StageSetBasicFieldtoForm("X", inst.X, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Y", inst.Y, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Width", inst.Width, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Height", inst.Height, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsHidden", inst.IsHidden, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsPresentationOverridden", inst.IsPresentationOverridden, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Color", inst.Color, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FillOpacity", inst.FillOpacity, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Stroke", inst.Stroke, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeWidth", inst.StrokeWidth, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeOpacity", inst.StrokeOpacity, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeDashArray", inst.StrokeDashArray, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("RX", inst.RX, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontSize", inst.FontSize, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontWeight", inst.FontWeight, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontColor", inst.FontColor, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsLayoutDirectionDifferent", inst.IsLayoutDirectionDifferent, probe.formStage, formGroup)

		StageSetAssociationReverseSliceToForm("models.DiagramArchi", "ResourceAllocation_Shapes", inst, func() []*models.DiagramArchi { return probe.stageOfInterest.GetInstancesByOrder[*models.DiagramArchi]() }, func(owner *models.DiagramArchi) *[]*models.ResourceAllocationShape { return &owner.ResourceAllocation_Shapes }, formGroup, probe)
	case *models.StructureDataShape:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Data", inst.Data, formGroup, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.Data](), probe.formStage)
		StageSetBasicFieldtoForm("X", inst.X, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Y", inst.Y, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Width", inst.Width, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Height", inst.Height, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsHidden", inst.IsHidden, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsPresentationOverridden", inst.IsPresentationOverridden, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Color", inst.Color, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FillOpacity", inst.FillOpacity, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Stroke", inst.Stroke, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeWidth", inst.StrokeWidth, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeOpacity", inst.StrokeOpacity, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeDashArray", inst.StrokeDashArray, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("RX", inst.RX, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontSize", inst.FontSize, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontWeight", inst.FontWeight, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontColor", inst.FontColor, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsLayoutDirectionDifferent", inst.IsLayoutDirectionDifferent, probe.formStage, formGroup)

		StageSetAssociationReverseSliceToForm("models.DiagramArchi", "StructureData_Shapes", inst, func() []*models.DiagramArchi { return probe.stageOfInterest.GetInstancesByOrder[*models.DiagramArchi]() }, func(owner *models.DiagramArchi) *[]*models.StructureDataShape { return &owner.StructureData_Shapes }, formGroup, probe)
	case *models.StructurePartShape:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Part", inst.Part, formGroup, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.Part](), probe.formStage)
		StageSetBasicFieldtoForm("X", inst.X, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Y", inst.Y, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Width", inst.Width, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Height", inst.Height, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsHidden", inst.IsHidden, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsPresentationOverridden", inst.IsPresentationOverridden, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Color", inst.Color, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FillOpacity", inst.FillOpacity, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Stroke", inst.Stroke, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeWidth", inst.StrokeWidth, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeOpacity", inst.StrokeOpacity, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeDashArray", inst.StrokeDashArray, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("RX", inst.RX, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontSize", inst.FontSize, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontWeight", inst.FontWeight, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontColor", inst.FontColor, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsLayoutDirectionDifferent", inst.IsLayoutDirectionDifferent, probe.formStage, formGroup)

		StageSetAssociationReverseSliceToForm("models.DiagramArchi", "StructurePart_Shapes", inst, func() []*models.DiagramArchi { return probe.stageOfInterest.GetInstancesByOrder[*models.DiagramArchi]() }, func(owner *models.DiagramArchi) *[]*models.StructurePartShape { return &owner.StructurePart_Shapes }, formGroup, probe)
	case *models.StructureSystemShape:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("System", inst.System, formGroup, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.System](), probe.formStage)
		StageSetBasicFieldtoForm("X", inst.X, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Y", inst.Y, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Width", inst.Width, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Height", inst.Height, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsHidden", inst.IsHidden, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsPresentationOverridden", inst.IsPresentationOverridden, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Color", inst.Color, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FillOpacity", inst.FillOpacity, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Stroke", inst.Stroke, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeWidth", inst.StrokeWidth, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeOpacity", inst.StrokeOpacity, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeDashArray", inst.StrokeDashArray, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("RX", inst.RX, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontSize", inst.FontSize, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontWeight", inst.FontWeight, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontColor", inst.FontColor, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsLayoutDirectionDifferent", inst.IsLayoutDirectionDifferent, probe.formStage, formGroup)

		StageSetAssociationReverseSliceToForm("models.DiagramArchi", "StructureSystem_Shapes", inst, func() []*models.DiagramArchi { return probe.stageOfInterest.GetInstancesByOrder[*models.DiagramArchi]() }, func(owner *models.DiagramArchi) *[]*models.StructureSystemShape { return &owner.StructureSystem_Shapes }, formGroup, probe)
	case *structure.AllocatedResourceShape:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Part", inst.Part, formGroup, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.Part](), probe.formStage)
		StageSetAssociationFieldToForm("Resource", inst.Resource, formGroup, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.Resource](), probe.formStage)

		StageSetAssociationReverseSliceToForm("structure.DiagramStructure", "AllocatedResourceShapes", inst, func() []*structure.DiagramStructure { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.DiagramStructure]() }, func(owner *structure.DiagramStructure) *[]*structure.AllocatedResourceShape { return &owner.AllocatedResourceShapes }, formGroup, probe)
	case *structure.AllocatedSystemShape:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Part", inst.Part, formGroup, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.Part](), probe.formStage)
		StageSetAssociationFieldToForm("System", inst.System, formGroup, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.System](), probe.formStage)

		StageSetAssociationReverseSliceToForm("structure.DiagramStructure", "AllocatedSystemShapes", inst, func() []*structure.DiagramStructure { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.DiagramStructure]() }, func(owner *structure.DiagramStructure) *[]*structure.AllocatedSystemShape { return &owner.AllocatedSystemShapes }, formGroup, probe)
	case *structure.ControlFlow:
		StageSetBasicFieldtoFormWithOptions("Name", inst.Name, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetBasicFieldtoFormWithOptions("Description", inst.Description, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetBasicFieldtoForm("ComputedPrefix", inst.ComputedPrefix, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsExpanded", inst.IsExpanded, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Start", inst.Start, formGroup, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.Port](), probe.formStage)
		StageSetAssociationFieldToForm("End", inst.End, formGroup, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.Port](), probe.formStage)

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.ControlFlowShapes {
				if src.ControlFlow == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.ControlFlowShape", "ControlFlow", refNames, formGroup, probe.formStage)
		}

		StageSetAssociationReverseSliceToForm("structure.DiagramStructure", "ControlFlowsWhoseNodeIsExpanded", inst, func() []*structure.DiagramStructure { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.DiagramStructure]() }, func(owner *structure.DiagramStructure) *[]*structure.ControlFlow { return &owner.ControlFlowsWhoseNodeIsExpanded }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("structure.Part", "ControlFlows", inst, func() []*structure.Part { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Part]() }, func(owner *structure.Part) *[]*structure.ControlFlow { return &owner.ControlFlows }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("structure.PartShape", "ControlFlowsWhoseNodeIsExpanded", inst, func() []*structure.PartShape { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.PartShape]() }, func(owner *structure.PartShape) *[]*structure.ControlFlow { return &owner.ControlFlowsWhoseNodeIsExpanded }, formGroup, probe)
	case *structure.ControlFlowShape:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("ControlFlow", inst.ControlFlow, formGroup, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.ControlFlow](), probe.formStage)
		StageSetAssociationFieldToForm("ParentPartShape", inst.ParentPartShape, formGroup, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.PartShape](), probe.formStage)
		StageSetBasicFieldtoForm("StartRatio", inst.StartRatio, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EndRatio", inst.EndRatio, probe.formStage, formGroup)
		StageSetEnumStringFieldToForm("StartOrientation", inst.StartOrientation, formGroup, probe.formStage)
		StageSetEnumStringFieldToForm("EndOrientation", inst.EndOrientation, formGroup, probe.formStage)
		StageSetBasicFieldtoForm("CornerOffsetRatio", inst.CornerOffsetRatio, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsHidden", inst.IsHidden, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsPresentationOverridden", inst.IsPresentationOverridden, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Stroke", inst.Stroke, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeWidth", inst.StrokeWidth, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeOpacity", inst.StrokeOpacity, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeDashArray", inst.StrokeDashArray, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontSize", inst.FontSize, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontColor", inst.FontColor, probe.formStage, formGroup)

		StageSetAssociationReverseSliceToForm("structure.DiagramStructure", "ControlFlow_Shapes", inst, func() []*structure.DiagramStructure { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.DiagramStructure]() }, func(owner *structure.DiagramStructure) *[]*structure.ControlFlowShape { return &owner.ControlFlow_Shapes }, formGroup, probe)
	case *structure.ControlPointShape:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("X_Relative", inst.X_Relative, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Y_Relative", inst.Y_Relative, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsStartShapeTheClosestShape", inst.IsStartShapeTheClosestShape, probe.formStage, formGroup)

		StageSetAssociationReverseSliceToForm("structure.DataFlowShape", "ControlPointShapes", inst, func() []*structure.DataFlowShape { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.DataFlowShape]() }, func(owner *structure.DataFlowShape) *[]*structure.ControlPointShape { return &owner.ControlPointShapes }, formGroup, probe)
	case *structure.Data:
		StageSetBasicFieldtoFormWithOptions("Name", inst.Name, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetBasicFieldtoForm("Acronym", inst.Acronym, probe.formStage, formGroup)
		StageSetBasicFieldtoFormWithOptions("Description", inst.Description, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetAssociationSliceToForm("SubDatas", &inst.SubDatas, func() []*structure.Data { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Data]() }, "structure.Data", formGroup, probe)
		StageSetBasicFieldtoForm("IsSubDatasNodeExpanded", inst.IsSubDatasNodeExpanded, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("ComputedPrefix", inst.ComputedPrefix, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsExpanded", inst.IsExpanded, probe.formStage, formGroup)
		StageSetBasicFieldtoFormWithOptions("SVG_Path", inst.SVG_Path, probe.formStage, formGroup, false, true, 600, true, 300, false)
		StageSetBasicFieldtoForm("InverseAppliedScaling", inst.InverseAppliedScaling, probe.formStage, formGroup)

		if len(inst.IF_to_data_correspondences) > 0 {
			var names []string
			for _, rawElem := range inst.IF_to_data_correspondences {
				if targetInst, ok := structure.GongUnwrapInterface(rawElem); ok {
					names = append(names, targetInst.GetName())
				} else if revName, ok := StageSetUnwrapNamed(rawElem); ok {
					names = append(names, revName)
				}
			}
			if len(names) > 0 {
				div := (&form.FormDiv{Name: "IF_to_data_correspondences"}).Stage(probe.formStage)
				formGroup.FormDivs = append(formGroup.FormDivs, div)
				fld := (&form.FormField{
					Name:       "IF_to_data_correspondences",
					Label:      "IF_to_data_correspondences",
					IsDisabled: true,
					FormFieldString: (&form.FormFieldString{
						Name:  "IF_to_data_correspondences",
						Value: strings.Join(names, ", "),
					}).Stage(probe.formStage),
				}).Stage(probe.formStage)
				div.FormFields = append(div.FormFields, fld)
			}
		}

		StageSetAssociationReverseSliceToForm("models.DataCorrespondence", "StructureDatas", inst, func() []*models.DataCorrespondence { return probe.stageOfInterest.GetInstancesByOrder[*models.DataCorrespondence]() }, func(owner *models.DataCorrespondence) *[]*structure.Data { return &owner.StructureDatas }, formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureDataShapes {
				if src.Data == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.StructureDataShape", "Data", refNames, formGroup, probe.formStage)
		}

		StageSetAssociationReverseSliceToForm("structure.Data", "SubDatas", inst, func() []*structure.Data { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Data]() }, func(owner *structure.Data) *[]*structure.Data { return &owner.SubDatas }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("structure.DataFlow", "Datas", inst, func() []*structure.DataFlow { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.DataFlow]() }, func(owner *structure.DataFlow) *[]*structure.Data { return &owner.Datas }, formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.DataShapes {
				if src.Data == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.DataShape", "Data", refNames, formGroup, probe.formStage)
		}

		StageSetAssociationReverseSliceToForm("structure.DiagramStructure", "DatasWhoseNodeIsExpanded", inst, func() []*structure.DiagramStructure { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.DiagramStructure]() }, func(owner *structure.DiagramStructure) *[]*structure.Data { return &owner.DatasWhoseNodeIsExpanded }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("structure.Library", "RootDatas", inst, func() []*structure.Library { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Library]() }, func(owner *structure.Library) *[]*structure.Data { return &owner.RootDatas }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("structure.Library", "DatasWhoseNodeIsExpanded", inst, func() []*structure.Library { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Library]() }, func(owner *structure.Library) *[]*structure.Data { return &owner.DatasWhoseNodeIsExpanded }, formGroup, probe)
	case *structure.DataFlow:
		StageSetBasicFieldtoFormWithOptions("Name", inst.Name, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetAssociationFieldToForm("StartPort", inst.StartPort, formGroup, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.Port](), probe.formStage)
		StageSetAssociationFieldToForm("EndPort", inst.EndPort, formGroup, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.Port](), probe.formStage)
		StageSetAssociationFieldToForm("StartExternalPart", inst.StartExternalPart, formGroup, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.Part](), probe.formStage)
		StageSetAssociationFieldToForm("EndExternalPart", inst.EndExternalPart, formGroup, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.Part](), probe.formStage)
		StageSetAssociationSliceToForm("Datas", &inst.Datas, func() []*structure.Data { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Data]() }, "structure.Data", formGroup, probe)
		StageSetAssociationFieldToForm("Protocol", inst.Protocol, formGroup, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.Protocol](), probe.formStage)
		StageSetBasicFieldtoFormWithOptions("Description", inst.Description, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetEnumStringFieldToForm("Direction", inst.Direction, formGroup, probe.formStage)
		StageSetBasicFieldtoForm("IsDatasNodeExpanded", inst.IsDatasNodeExpanded, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsProtocolNodeExpanded", inst.IsProtocolNodeExpanded, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("ComputedPrefix", inst.ComputedPrefix, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsExpanded", inst.IsExpanded, probe.formStage, formGroup)
		StageSetEnumStringFieldToForm("Type", inst.Type, formGroup, probe.formStage)

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.DataFlowShapes {
				if src.DataFlow == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.DataFlowShape", "DataFlow", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.DataShapes {
				if src.DataFlow == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.DataShape", "DataFlow", refNames, formGroup, probe.formStage)
		}

		StageSetAssociationReverseSliceToForm("structure.DiagramStructure", "DataFlowsWhoseNodeIsExpanded", inst, func() []*structure.DiagramStructure { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.DiagramStructure]() }, func(owner *structure.DiagramStructure) *[]*structure.DataFlow { return &owner.DataFlowsWhoseNodeIsExpanded }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("structure.DiagramStructure", "DataFlowsWhoseDataNodeIsExpanded", inst, func() []*structure.DiagramStructure { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.DiagramStructure]() }, func(owner *structure.DiagramStructure) *[]*structure.DataFlow { return &owner.DataFlowsWhoseDataNodeIsExpanded }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("structure.DiagramStructure", "DataFlowsWhoseProtocolNodeIsExpanded", inst, func() []*structure.DiagramStructure { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.DiagramStructure]() }, func(owner *structure.DiagramStructure) *[]*structure.DataFlow { return &owner.DataFlowsWhoseProtocolNodeIsExpanded }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("structure.Library", "RootDataFlows", inst, func() []*structure.Library { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Library]() }, func(owner *structure.Library) *[]*structure.DataFlow { return &owner.RootDataFlows }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("structure.Library", "DataFlowsWhoseNodeIsExpanded", inst, func() []*structure.Library { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Library]() }, func(owner *structure.Library) *[]*structure.DataFlow { return &owner.DataFlowsWhoseNodeIsExpanded }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("structure.Note", "DataFlows", inst, func() []*structure.Note { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Note]() }, func(owner *structure.Note) *[]*structure.DataFlow { return &owner.DataFlows }, formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.NoteDataFlowShapes {
				if src.DataFlow == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.NoteDataFlowShape", "DataFlow", refNames, formGroup, probe.formStage)
		}

		StageSetAssociationReverseSliceToForm("structure.PartShape", "DataFlowsWhoseNodeIsExpanded", inst, func() []*structure.PartShape { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.PartShape]() }, func(owner *structure.PartShape) *[]*structure.DataFlow { return &owner.DataFlowsWhoseNodeIsExpanded }, formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.ProtocolLayerShapes {
				if src.DataFlow == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.ProtocolLayerShape", "DataFlow", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.ProtocolShapes {
				if src.DataFlow == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.ProtocolShape", "DataFlow", refNames, formGroup, probe.formStage)
		}

		StageSetAssociationReverseSliceToForm("structure.System", "DataFlows", inst, func() []*structure.System { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.System]() }, func(owner *structure.System) *[]*structure.DataFlow { return &owner.DataFlows }, formGroup, probe)
	case *structure.DataFlowShape:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("DataFlow", inst.DataFlow, formGroup, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.DataFlow](), probe.formStage)
		StageSetAssociationFieldToForm("ParentPartShape", inst.ParentPartShape, formGroup, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.PartShape](), probe.formStage)
		StageSetAssociationFieldToForm("StartPortShape", inst.StartPortShape, formGroup, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.PortShape](), probe.formStage)
		StageSetAssociationFieldToForm("EndPortShape", inst.EndPortShape, formGroup, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.PortShape](), probe.formStage)
		StageSetBasicFieldtoForm("IsProtocolNodeExpanded", inst.IsProtocolNodeExpanded, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsOrthogonal", inst.IsOrthogonal, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StartRatio", inst.StartRatio, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EndRatio", inst.EndRatio, probe.formStage, formGroup)
		StageSetEnumStringFieldToForm("StartOrientation", inst.StartOrientation, formGroup, probe.formStage)
		StageSetEnumStringFieldToForm("EndOrientation", inst.EndOrientation, formGroup, probe.formStage)
		StageSetBasicFieldtoForm("CornerOffsetRatio", inst.CornerOffsetRatio, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsHidden", inst.IsHidden, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsPresentationOverridden", inst.IsPresentationOverridden, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Stroke", inst.Stroke, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeWidth", inst.StrokeWidth, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeOpacity", inst.StrokeOpacity, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeDashArray", inst.StrokeDashArray, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontSize", inst.FontSize, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontColor", inst.FontColor, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("ControlPointShapes", &inst.ControlPointShapes, func() []*structure.ControlPointShape { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.ControlPointShape]() }, "structure.ControlPointShape", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.DataShapes {
				if src.DataFlowShape == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.DataShape", "DataFlowShape", refNames, formGroup, probe.formStage)
		}

		StageSetAssociationReverseSliceToForm("structure.DiagramStructure", "DataFlow_Shapes", inst, func() []*structure.DiagramStructure { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.DiagramStructure]() }, func(owner *structure.DiagramStructure) *[]*structure.DataFlowShape { return &owner.DataFlow_Shapes }, formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.ProtocolLayerShapes {
				if src.DataFlowShape == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.ProtocolLayerShape", "DataFlowShape", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.ProtocolShapes {
				if src.DataFlowShape == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.ProtocolShape", "DataFlowShape", refNames, formGroup, probe.formStage)
		}
	case *structure.DataShape:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Data", inst.Data, formGroup, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.Data](), probe.formStage)
		StageSetAssociationFieldToForm("DataFlow", inst.DataFlow, formGroup, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.DataFlow](), probe.formStage)
		StageSetAssociationFieldToForm("DataFlowShape", inst.DataFlowShape, formGroup, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.DataFlowShape](), probe.formStage)
		StageSetBasicFieldtoForm("X", inst.X, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Y", inst.Y, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Width", inst.Width, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Height", inst.Height, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsHidden", inst.IsHidden, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsPresentationOverridden", inst.IsPresentationOverridden, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Color", inst.Color, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FillOpacity", inst.FillOpacity, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Stroke", inst.Stroke, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeWidth", inst.StrokeWidth, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeOpacity", inst.StrokeOpacity, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeDashArray", inst.StrokeDashArray, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("RX", inst.RX, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontSize", inst.FontSize, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontWeight", inst.FontWeight, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontColor", inst.FontColor, probe.formStage, formGroup)

		StageSetAssociationReverseSliceToForm("structure.DiagramStructure", "Data_Shapes", inst, func() []*structure.DiagramStructure { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.DiagramStructure]() }, func(owner *structure.DiagramStructure) *[]*structure.DataShape { return &owner.Data_Shapes }, formGroup, probe)
	case *structure.DiagramLayerState:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("DiagramStructure", inst.DiagramStructure, formGroup, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.DiagramStructure](), probe.formStage)
		StageSetAssociationFieldToForm("LayerDefinition", inst.LayerDefinition, formGroup, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.LayerDefinition](), probe.formStage)
	case *structure.DiagramStructure:
		StageSetBasicFieldtoFormWithOptions("Name", inst.Name, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetBasicFieldtoFormWithOptions("Description", inst.Description, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetBasicFieldtoForm("ComputedPrefix", inst.ComputedPrefix, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsExpanded", inst.IsExpanded, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsChecked", inst.IsChecked, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsEditable_", inst.IsEditable_, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsShowPrefix", inst.IsShowPrefix, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsShowPivotCorrespondences", inst.IsShowPivotCorrespondences, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("DefaultBoxWidth", inst.DefaultBoxWidth, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("DefaultBoxHeigth", inst.DefaultBoxHeigth, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsWithDiscretePorts", inst.IsWithDiscretePorts, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Width", inst.Width, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Height", inst.Height, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("System_Shapes", &inst.System_Shapes, func() []*structure.SystemShape { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.SystemShape]() }, "structure.SystemShape", formGroup, probe)
		StageSetBasicFieldtoForm("IsSystemsNodeExpanded", inst.IsSystemsNodeExpanded, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("SystemsWhoseNodeIsExpanded", &inst.SystemsWhoseNodeIsExpanded, func() []*structure.System { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.System]() }, "structure.System", formGroup, probe)
		StageSetAssociationSliceToForm("Part_Shapes", &inst.Part_Shapes, func() []*structure.PartShape { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.PartShape]() }, "structure.PartShape", formGroup, probe)
		StageSetBasicFieldtoForm("IsPartsNodeExpanded", inst.IsPartsNodeExpanded, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("PartWhoseNodeIsExpanded", &inst.PartWhoseNodeIsExpanded, func() []*structure.Part { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Part]() }, "structure.Part", formGroup, probe)
		StageSetAssociationSliceToForm("ExternalPart_Shapes", &inst.ExternalPart_Shapes, func() []*structure.ExternalPartShape { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.ExternalPartShape]() }, "structure.ExternalPartShape", formGroup, probe)
		StageSetBasicFieldtoForm("IsExternalPartsNodeExpanded", inst.IsExternalPartsNodeExpanded, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("ExternalPartWhoseNodeIsExpanded", &inst.ExternalPartWhoseNodeIsExpanded, func() []*structure.Part { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Part]() }, "structure.Part", formGroup, probe)
		StageSetAssociationSliceToForm("ExternalPartsWhoseOutDataFlowsNodeIsExpanded", &inst.ExternalPartsWhoseOutDataFlowsNodeIsExpanded, func() []*structure.Part { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Part]() }, "structure.Part", formGroup, probe)
		StageSetAssociationSliceToForm("ExternalPartsWhoseInDataFlowsNodeIsExpanded", &inst.ExternalPartsWhoseInDataFlowsNodeIsExpanded, func() []*structure.Part { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Part]() }, "structure.Part", formGroup, probe)
		StageSetAssociationSliceToForm("PortsWhoseNodeIsExpanded", &inst.PortsWhoseNodeIsExpanded, func() []*structure.Port { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Port]() }, "structure.Port", formGroup, probe)
		StageSetAssociationSliceToForm("Port_Shapes", &inst.Port_Shapes, func() []*structure.PortShape { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.PortShape]() }, "structure.PortShape", formGroup, probe)
		StageSetAssociationSliceToForm("ControlFlowsWhoseNodeIsExpanded", &inst.ControlFlowsWhoseNodeIsExpanded, func() []*structure.ControlFlow { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.ControlFlow]() }, "structure.ControlFlow", formGroup, probe)
		StageSetAssociationSliceToForm("ControlFlow_Shapes", &inst.ControlFlow_Shapes, func() []*structure.ControlFlowShape { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.ControlFlowShape]() }, "structure.ControlFlowShape", formGroup, probe)
		StageSetAssociationSliceToForm("DataFlowsWhoseNodeIsExpanded", &inst.DataFlowsWhoseNodeIsExpanded, func() []*structure.DataFlow { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.DataFlow]() }, "structure.DataFlow", formGroup, probe)
		StageSetAssociationSliceToForm("DataFlow_Shapes", &inst.DataFlow_Shapes, func() []*structure.DataFlowShape { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.DataFlowShape]() }, "structure.DataFlowShape", formGroup, probe)
		StageSetAssociationSliceToForm("DatasWhoseNodeIsExpanded", &inst.DatasWhoseNodeIsExpanded, func() []*structure.Data { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Data]() }, "structure.Data", formGroup, probe)
		StageSetAssociationSliceToForm("Data_Shapes", &inst.Data_Shapes, func() []*structure.DataShape { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.DataShape]() }, "structure.DataShape", formGroup, probe)
		StageSetAssociationSliceToForm("DataFlowsWhoseDataNodeIsExpanded", &inst.DataFlowsWhoseDataNodeIsExpanded, func() []*structure.DataFlow { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.DataFlow]() }, "structure.DataFlow", formGroup, probe)
		StageSetAssociationSliceToForm("Protocol_Shapes", &inst.Protocol_Shapes, func() []*structure.ProtocolShape { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.ProtocolShape]() }, "structure.ProtocolShape", formGroup, probe)
		StageSetAssociationSliceToForm("ProtocolLayer_Shapes", &inst.ProtocolLayer_Shapes, func() []*structure.ProtocolLayerShape { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.ProtocolLayerShape]() }, "structure.ProtocolLayerShape", formGroup, probe)
		StageSetAssociationSliceToForm("DataFlowsWhoseProtocolNodeIsExpanded", &inst.DataFlowsWhoseProtocolNodeIsExpanded, func() []*structure.DataFlow { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.DataFlow]() }, "structure.DataFlow", formGroup, probe)
		StageSetAssociationSliceToForm("AllocatedResourcesWhoseNodeIsExpanded", &inst.AllocatedResourcesWhoseNodeIsExpanded, func() []*structure.Resource { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Resource]() }, "structure.Resource", formGroup, probe)
		StageSetAssociationSliceToForm("AllocatedResourceShapes", &inst.AllocatedResourceShapes, func() []*structure.AllocatedResourceShape { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.AllocatedResourceShape]() }, "structure.AllocatedResourceShape", formGroup, probe)
		StageSetAssociationSliceToForm("AllocatedSystemesWhoseNodeIsExpanded", &inst.AllocatedSystemesWhoseNodeIsExpanded, func() []*structure.System { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.System]() }, "structure.System", formGroup, probe)
		StageSetAssociationSliceToForm("AllocatedSystemShapes", &inst.AllocatedSystemShapes, func() []*structure.AllocatedSystemShape { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.AllocatedSystemShape]() }, "structure.AllocatedSystemShape", formGroup, probe)
		StageSetAssociationSliceToForm("Note_Shapes", &inst.Note_Shapes, func() []*structure.NoteShape { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.NoteShape]() }, "structure.NoteShape", formGroup, probe)
		StageSetAssociationSliceToForm("NotesWhoseNodeIsExpanded", &inst.NotesWhoseNodeIsExpanded, func() []*structure.Note { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Note]() }, "structure.Note", formGroup, probe)
		StageSetBasicFieldtoForm("IsNotesNodeExpanded", inst.IsNotesNodeExpanded, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("NotePortShapes", &inst.NotePortShapes, func() []*structure.NotePortShape { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.NotePortShape]() }, "structure.NotePortShape", formGroup, probe)
		StageSetAssociationSliceToForm("NotePartShapes", &inst.NotePartShapes, func() []*structure.NotePartShape { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.NotePartShape]() }, "structure.NotePartShape", formGroup, probe)
		StageSetAssociationSliceToForm("NoteDataFlowShapes", &inst.NoteDataFlowShapes, func() []*structure.NoteDataFlowShape { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.NoteDataFlowShape]() }, "structure.NoteDataFlowShape", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.DiagramLayerStates {
				if src.DiagramStructure == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.DiagramLayerState", "DiagramStructure", refNames, formGroup, probe.formStage)
		}

		StageSetAssociationReverseSliceToForm("structure.System", "DiagramStructures", inst, func() []*structure.System { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.System]() }, func(owner *structure.System) *[]*structure.DiagramStructure { return &owner.DiagramStructures }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("structure.System", "DiagramStructureWhoseNodeIsExpanded", inst, func() []*structure.System { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.System]() }, func(owner *structure.System) *[]*structure.DiagramStructure { return &owner.DiagramStructureWhoseNodeIsExpanded }, formGroup, probe)
	case *structure.ExternalPartShape:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Part", inst.Part, formGroup, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.Part](), probe.formStage)
		StageSetBasicFieldtoForm("IsExpanded", inst.IsExpanded, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("X", inst.X, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Y", inst.Y, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Width", inst.Width, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Height", inst.Height, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsHidden", inst.IsHidden, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsPresentationOverridden", inst.IsPresentationOverridden, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Color", inst.Color, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FillOpacity", inst.FillOpacity, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Stroke", inst.Stroke, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeWidth", inst.StrokeWidth, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeOpacity", inst.StrokeOpacity, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeDashArray", inst.StrokeDashArray, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("RX", inst.RX, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontSize", inst.FontSize, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontWeight", inst.FontWeight, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontColor", inst.FontColor, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("TailHeigth", inst.TailHeigth, probe.formStage, formGroup)

		StageSetAssociationReverseSliceToForm("structure.DiagramStructure", "ExternalPart_Shapes", inst, func() []*structure.DiagramStructure { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.DiagramStructure]() }, func(owner *structure.DiagramStructure) *[]*structure.ExternalPartShape { return &owner.ExternalPart_Shapes }, formGroup, probe)
	case *structure.LayerDefinition:
		StageSetBasicFieldtoFormWithOptions("Name", inst.Name, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetAssociationSliceToForm("Query", &inst.Query, func() []*structure.SemanticTag { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.SemanticTag]() }, "structure.SemanticTag", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.DiagramLayerStates {
				if src.LayerDefinition == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.DiagramLayerState", "LayerDefinition", refNames, formGroup, probe.formStage)
		}
	case *structure.Library:
		StageSetBasicFieldtoFormWithOptions("Name", inst.Name, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetBasicFieldtoFormWithOptions("Description", inst.Description, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetBasicFieldtoForm("ComputedPrefix", inst.ComputedPrefix, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsExpanded", inst.IsExpanded, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsRootLibrary", inst.IsRootLibrary, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsPortAndDataFlowNamesAutoGenerated", inst.IsPortAndDataFlowNamesAutoGenerated, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsPortAndDataFlowProtocolConsistencyRelaxed", inst.IsPortAndDataFlowProtocolConsistencyRelaxed, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("SubLibraries", &inst.SubLibraries, func() []*structure.Library { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Library]() }, "structure.Library", formGroup, probe)
		StageSetBasicFieldtoForm("IsSubLibrariesNodeExpanded", inst.IsSubLibrariesNodeExpanded, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("SubLibrariesWhoseNodeIsExpanded", &inst.SubLibrariesWhoseNodeIsExpanded, func() []*structure.Library { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Library]() }, "structure.Library", formGroup, probe)
		StageSetBasicFieldtoForm("NbPixPerCharacter", inst.NbPixPerCharacter, probe.formStage, formGroup)
		StageSetBasicFieldtoFormWithOptions("LogoSVGFile", inst.LogoSVGFile, probe.formStage, formGroup, false, true, 600, true, 300, false)
		StageSetAssociationSliceToForm("RootSystemes", &inst.RootSystemes, func() []*structure.System { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.System]() }, "structure.System", formGroup, probe)
		StageSetBasicFieldtoForm("IsSystemesNodeExpanded", inst.IsSystemesNodeExpanded, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("SystemsWhoseNodeIsExpanded", &inst.SystemsWhoseNodeIsExpanded, func() []*structure.System { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.System]() }, "structure.System", formGroup, probe)
		StageSetAssociationSliceToForm("RootDataFlows", &inst.RootDataFlows, func() []*structure.DataFlow { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.DataFlow]() }, "structure.DataFlow", formGroup, probe)
		StageSetBasicFieldtoForm("IsDataFlowsNodeExpanded", inst.IsDataFlowsNodeExpanded, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("DataFlowsWhoseNodeIsExpanded", &inst.DataFlowsWhoseNodeIsExpanded, func() []*structure.DataFlow { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.DataFlow]() }, "structure.DataFlow", formGroup, probe)
		StageSetAssociationSliceToForm("RootDatas", &inst.RootDatas, func() []*structure.Data { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Data]() }, "structure.Data", formGroup, probe)
		StageSetBasicFieldtoForm("IsDatasNodeExpanded", inst.IsDatasNodeExpanded, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("DatasWhoseNodeIsExpanded", &inst.DatasWhoseNodeIsExpanded, func() []*structure.Data { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Data]() }, "structure.Data", formGroup, probe)
		StageSetAssociationSliceToForm("RootProtocols", &inst.RootProtocols, func() []*structure.Protocol { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Protocol]() }, "structure.Protocol", formGroup, probe)
		StageSetBasicFieldtoForm("IsProtocolsNodeExpanded", inst.IsProtocolsNodeExpanded, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("ProtocolsWhoseNodeIsExpanded", &inst.ProtocolsWhoseNodeIsExpanded, func() []*structure.Protocol { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Protocol]() }, "structure.Protocol", formGroup, probe)
		StageSetAssociationSliceToForm("RootProtocolLayers", &inst.RootProtocolLayers, func() []*structure.ProtocolLayer { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.ProtocolLayer]() }, "structure.ProtocolLayer", formGroup, probe)
		StageSetBasicFieldtoForm("IsProtocolLayersNodeExpanded", inst.IsProtocolLayersNodeExpanded, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("ProtocolLayersWhoseNodeIsExpanded", &inst.ProtocolLayersWhoseNodeIsExpanded, func() []*structure.ProtocolLayer { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.ProtocolLayer]() }, "structure.ProtocolLayer", formGroup, probe)
		StageSetAssociationSliceToForm("RootResources", &inst.RootResources, func() []*structure.Resource { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Resource]() }, "structure.Resource", formGroup, probe)
		StageSetBasicFieldtoForm("IsResourcesNodeExpanded", inst.IsResourcesNodeExpanded, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("ResourcesWhoseNodeIsExpanded", &inst.ResourcesWhoseNodeIsExpanded, func() []*structure.Resource { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Resource]() }, "structure.Resource", formGroup, probe)
		StageSetAssociationSliceToForm("PartsWhoseNodeIsExpanded", &inst.PartsWhoseNodeIsExpanded, func() []*structure.Part { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Part]() }, "structure.Part", formGroup, probe)
		StageSetAssociationSliceToForm("RootNotes", &inst.RootNotes, func() []*structure.Note { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Note]() }, "structure.Note", formGroup, probe)
		StageSetBasicFieldtoForm("IsNotesNodeExpanded", inst.IsNotesNodeExpanded, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("NotesWhoseNodeIsExpanded", &inst.NotesWhoseNodeIsExpanded, func() []*structure.Note { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Note]() }, "structure.Note", formGroup, probe)
		StageSetBasicFieldtoForm("IsExpandedTmp", inst.IsExpandedTmp, probe.formStage, formGroup)

		StageSetAssociationReverseSliceToForm("structure.Library", "SubLibraries", inst, func() []*structure.Library { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Library]() }, func(owner *structure.Library) *[]*structure.Library { return &owner.SubLibraries }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("structure.Library", "SubLibrariesWhoseNodeIsExpanded", inst, func() []*structure.Library { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Library]() }, func(owner *structure.Library) *[]*structure.Library { return &owner.SubLibrariesWhoseNodeIsExpanded }, formGroup, probe)
	case *structure.Note:
		StageSetBasicFieldtoFormWithOptions("Name", inst.Name, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetBasicFieldtoFormWithOptions("Description", inst.Description, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetBasicFieldtoForm("ComputedPrefix", inst.ComputedPrefix, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsExpanded", inst.IsExpanded, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsPartsNodeExpanded", inst.IsPartsNodeExpanded, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("Parts", &inst.Parts, func() []*structure.Part { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Part]() }, "structure.Part", formGroup, probe)
		StageSetBasicFieldtoForm("IsPortsNodeExpanded", inst.IsPortsNodeExpanded, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("Ports", &inst.Ports, func() []*structure.Port { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Port]() }, "structure.Port", formGroup, probe)
		StageSetBasicFieldtoForm("IsDataFlowsNodeExpanded", inst.IsDataFlowsNodeExpanded, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("DataFlows", &inst.DataFlows, func() []*structure.DataFlow { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.DataFlow]() }, "structure.DataFlow", formGroup, probe)

		StageSetAssociationReverseSliceToForm("structure.DiagramStructure", "NotesWhoseNodeIsExpanded", inst, func() []*structure.DiagramStructure { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.DiagramStructure]() }, func(owner *structure.DiagramStructure) *[]*structure.Note { return &owner.NotesWhoseNodeIsExpanded }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("structure.Library", "RootNotes", inst, func() []*structure.Library { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Library]() }, func(owner *structure.Library) *[]*structure.Note { return &owner.RootNotes }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("structure.Library", "NotesWhoseNodeIsExpanded", inst, func() []*structure.Library { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Library]() }, func(owner *structure.Library) *[]*structure.Note { return &owner.NotesWhoseNodeIsExpanded }, formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.NoteDataFlowShapes {
				if src.Note == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.NoteDataFlowShape", "Note", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.NotePartShapes {
				if src.Note == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.NotePartShape", "Note", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.NotePortShapes {
				if src.Note == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.NotePortShape", "Note", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.NoteShapes {
				if src.Note == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.NoteShape", "Note", refNames, formGroup, probe.formStage)
		}
	case *structure.NoteDataFlowShape:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Note", inst.Note, formGroup, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.Note](), probe.formStage)
		StageSetAssociationFieldToForm("DataFlow", inst.DataFlow, formGroup, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.DataFlow](), probe.formStage)
		StageSetBasicFieldtoForm("StartRatio", inst.StartRatio, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EndRatio", inst.EndRatio, probe.formStage, formGroup)
		StageSetEnumStringFieldToForm("StartOrientation", inst.StartOrientation, formGroup, probe.formStage)
		StageSetEnumStringFieldToForm("EndOrientation", inst.EndOrientation, formGroup, probe.formStage)
		StageSetBasicFieldtoForm("CornerOffsetRatio", inst.CornerOffsetRatio, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsHidden", inst.IsHidden, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsPresentationOverridden", inst.IsPresentationOverridden, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Stroke", inst.Stroke, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeWidth", inst.StrokeWidth, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeOpacity", inst.StrokeOpacity, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeDashArray", inst.StrokeDashArray, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontSize", inst.FontSize, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontColor", inst.FontColor, probe.formStage, formGroup)

		StageSetAssociationReverseSliceToForm("structure.DiagramStructure", "NoteDataFlowShapes", inst, func() []*structure.DiagramStructure { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.DiagramStructure]() }, func(owner *structure.DiagramStructure) *[]*structure.NoteDataFlowShape { return &owner.NoteDataFlowShapes }, formGroup, probe)
	case *structure.NotePartShape:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Note", inst.Note, formGroup, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.Note](), probe.formStage)
		StageSetAssociationFieldToForm("Part", inst.Part, formGroup, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.Part](), probe.formStage)
		StageSetBasicFieldtoForm("StartRatio", inst.StartRatio, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EndRatio", inst.EndRatio, probe.formStage, formGroup)
		StageSetEnumStringFieldToForm("StartOrientation", inst.StartOrientation, formGroup, probe.formStage)
		StageSetEnumStringFieldToForm("EndOrientation", inst.EndOrientation, formGroup, probe.formStage)
		StageSetBasicFieldtoForm("CornerOffsetRatio", inst.CornerOffsetRatio, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsHidden", inst.IsHidden, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsPresentationOverridden", inst.IsPresentationOverridden, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Stroke", inst.Stroke, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeWidth", inst.StrokeWidth, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeOpacity", inst.StrokeOpacity, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeDashArray", inst.StrokeDashArray, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontSize", inst.FontSize, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontColor", inst.FontColor, probe.formStage, formGroup)

		StageSetAssociationReverseSliceToForm("structure.DiagramStructure", "NotePartShapes", inst, func() []*structure.DiagramStructure { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.DiagramStructure]() }, func(owner *structure.DiagramStructure) *[]*structure.NotePartShape { return &owner.NotePartShapes }, formGroup, probe)
	case *structure.NotePortShape:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Note", inst.Note, formGroup, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.Note](), probe.formStage)
		StageSetAssociationFieldToForm("Port", inst.Port, formGroup, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.Port](), probe.formStage)
		StageSetBasicFieldtoForm("StartRatio", inst.StartRatio, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EndRatio", inst.EndRatio, probe.formStage, formGroup)
		StageSetEnumStringFieldToForm("StartOrientation", inst.StartOrientation, formGroup, probe.formStage)
		StageSetEnumStringFieldToForm("EndOrientation", inst.EndOrientation, formGroup, probe.formStage)
		StageSetBasicFieldtoForm("CornerOffsetRatio", inst.CornerOffsetRatio, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsHidden", inst.IsHidden, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsPresentationOverridden", inst.IsPresentationOverridden, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Stroke", inst.Stroke, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeWidth", inst.StrokeWidth, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeOpacity", inst.StrokeOpacity, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeDashArray", inst.StrokeDashArray, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontSize", inst.FontSize, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontColor", inst.FontColor, probe.formStage, formGroup)

		StageSetAssociationReverseSliceToForm("structure.DiagramStructure", "NotePortShapes", inst, func() []*structure.DiagramStructure { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.DiagramStructure]() }, func(owner *structure.DiagramStructure) *[]*structure.NotePortShape { return &owner.NotePortShapes }, formGroup, probe)
	case *structure.NoteShape:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Note", inst.Note, formGroup, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.Note](), probe.formStage)
		StageSetBasicFieldtoForm("X", inst.X, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Y", inst.Y, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Width", inst.Width, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Height", inst.Height, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsHidden", inst.IsHidden, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsPresentationOverridden", inst.IsPresentationOverridden, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Color", inst.Color, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FillOpacity", inst.FillOpacity, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Stroke", inst.Stroke, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeWidth", inst.StrokeWidth, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeOpacity", inst.StrokeOpacity, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeDashArray", inst.StrokeDashArray, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("RX", inst.RX, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontSize", inst.FontSize, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontWeight", inst.FontWeight, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontColor", inst.FontColor, probe.formStage, formGroup)

		StageSetAssociationReverseSliceToForm("structure.DiagramStructure", "Note_Shapes", inst, func() []*structure.DiagramStructure { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.DiagramStructure]() }, func(owner *structure.DiagramStructure) *[]*structure.NoteShape { return &owner.Note_Shapes }, formGroup, probe)
	case *structure.Part:
		StageSetBasicFieldtoFormWithOptions("Name", inst.Name, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetBasicFieldtoFormWithOptions("Description", inst.Description, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetAssociationSliceToForm("Ports", &inst.Ports, func() []*structure.Port { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Port]() }, "structure.Port", formGroup, probe)
		StageSetAssociationFieldToForm("Type", inst.Type, formGroup, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.System](), probe.formStage)
		StageSetBasicFieldtoForm("IsControlFlowsNodeExpanded", inst.IsControlFlowsNodeExpanded, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("ControlFlows", &inst.ControlFlows, func() []*structure.ControlFlow { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.ControlFlow]() }, "structure.ControlFlow", formGroup, probe)
		StageSetAssociationSliceToForm("PortWhoseOutControlFlowsNodeIsExpanded", &inst.PortWhoseOutControlFlowsNodeIsExpanded, func() []*structure.Port { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Port]() }, "structure.Port", formGroup, probe)
		StageSetAssociationSliceToForm("PortWhoseInControlFlowsNodeIsExpanded", &inst.PortWhoseInControlFlowsNodeIsExpanded, func() []*structure.Port { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Port]() }, "structure.Port", formGroup, probe)
		StageSetBasicFieldtoForm("IsDataFlowsNodeExpanded", inst.IsDataFlowsNodeExpanded, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("PortWhoseOutDataFlowsNodeIsExpanded", &inst.PortWhoseOutDataFlowsNodeIsExpanded, func() []*structure.Port { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Port]() }, "structure.Port", formGroup, probe)
		StageSetAssociationSliceToForm("PortWhoseInDataFlowsNodeIsExpanded", &inst.PortWhoseInDataFlowsNodeIsExpanded, func() []*structure.Port { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Port]() }, "structure.Port", formGroup, probe)
		StageSetAssociationSliceToForm("PartAnchoredPath", &inst.PartAnchoredPath, func() []*structure.PartAnchoredPath { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.PartAnchoredPath]() }, "structure.PartAnchoredPath", formGroup, probe)
		StageSetBasicFieldtoForm("ComputedPrefix", inst.ComputedPrefix, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsExpanded", inst.IsExpanded, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsPortsNodeExpanded", inst.IsPortsNodeExpanded, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsTypePartsNodeExpanded", inst.IsTypePartsNodeExpanded, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsTypeDataFlowsNodeExpanded", inst.IsTypeDataFlowsNodeExpanded, probe.formStage, formGroup)

		if len(inst.IF_to_allocations) > 0 {
			var names []string
			for _, rawElem := range inst.IF_to_allocations {
				if targetInst, ok := structure.GongUnwrapInterface(rawElem); ok {
					names = append(names, targetInst.GetName())
				} else if revName, ok := StageSetUnwrapNamed(rawElem); ok {
					names = append(names, revName)
				}
			}
			if len(names) > 0 {
				div := (&form.FormDiv{Name: "IF_to_allocations"}).Stage(probe.formStage)
				formGroup.FormDivs = append(formGroup.FormDivs, div)
				fld := (&form.FormField{
					Name:       "IF_to_allocations",
					Label:      "IF_to_allocations",
					IsDisabled: true,
					FormFieldString: (&form.FormFieldString{
						Name:  "IF_to_allocations",
						Value: strings.Join(names, ", "),
					}).Stage(probe.formStage),
				}).Stage(probe.formStage)
				div.FormFields = append(div.FormFields, fld)
			}
		}

		StageSetAssociationReverseSliceToForm("models.ResourceAllocation", "StructureParts", inst, func() []*models.ResourceAllocation { return probe.stageOfInterest.GetInstancesByOrder[*models.ResourceAllocation]() }, func(owner *models.ResourceAllocation) *[]*structure.Part { return &owner.StructureParts }, formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructurePartShapes {
				if src.Part == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.StructurePartShape", "Part", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.AllocatedResourceShapes {
				if src.Part == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.AllocatedResourceShape", "Part", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.AllocatedSystemShapes {
				if src.Part == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.AllocatedSystemShape", "Part", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.DataFlows {
				if src.StartExternalPart == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.DataFlow", "StartExternalPart", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.DataFlows {
				if src.EndExternalPart == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.DataFlow", "EndExternalPart", refNames, formGroup, probe.formStage)
		}

		StageSetAssociationReverseSliceToForm("structure.DiagramStructure", "PartWhoseNodeIsExpanded", inst, func() []*structure.DiagramStructure { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.DiagramStructure]() }, func(owner *structure.DiagramStructure) *[]*structure.Part { return &owner.PartWhoseNodeIsExpanded }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("structure.DiagramStructure", "ExternalPartWhoseNodeIsExpanded", inst, func() []*structure.DiagramStructure { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.DiagramStructure]() }, func(owner *structure.DiagramStructure) *[]*structure.Part { return &owner.ExternalPartWhoseNodeIsExpanded }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("structure.DiagramStructure", "ExternalPartsWhoseOutDataFlowsNodeIsExpanded", inst, func() []*structure.DiagramStructure { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.DiagramStructure]() }, func(owner *structure.DiagramStructure) *[]*structure.Part { return &owner.ExternalPartsWhoseOutDataFlowsNodeIsExpanded }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("structure.DiagramStructure", "ExternalPartsWhoseInDataFlowsNodeIsExpanded", inst, func() []*structure.DiagramStructure { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.DiagramStructure]() }, func(owner *structure.DiagramStructure) *[]*structure.Part { return &owner.ExternalPartsWhoseInDataFlowsNodeIsExpanded }, formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.ExternalPartShapes {
				if src.Part == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.ExternalPartShape", "Part", refNames, formGroup, probe.formStage)
		}

		StageSetAssociationReverseSliceToForm("structure.Library", "PartsWhoseNodeIsExpanded", inst, func() []*structure.Library { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Library]() }, func(owner *structure.Library) *[]*structure.Part { return &owner.PartsWhoseNodeIsExpanded }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("structure.Note", "Parts", inst, func() []*structure.Note { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Note]() }, func(owner *structure.Note) *[]*structure.Part { return &owner.Parts }, formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.NotePartShapes {
				if src.Part == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.NotePartShape", "Part", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.PartShapes {
				if src.Part == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.PartShape", "Part", refNames, formGroup, probe.formStage)
		}

		StageSetAssociationReverseSliceToForm("structure.PartShape", "SubPartsWhoseNodeIsExpanded", inst, func() []*structure.PartShape { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.PartShape]() }, func(owner *structure.PartShape) *[]*structure.Part { return &owner.SubPartsWhoseNodeIsExpanded }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("structure.SemanticTag", "Parts", inst, func() []*structure.SemanticTag { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.SemanticTag]() }, func(owner *structure.SemanticTag) *[]*structure.Part { return &owner.Parts }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("structure.System", "Parts", inst, func() []*structure.System { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.System]() }, func(owner *structure.System) *[]*structure.Part { return &owner.Parts }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("structure.System", "PartWhoseNodeIsExpanded", inst, func() []*structure.System { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.System]() }, func(owner *structure.System) *[]*structure.Part { return &owner.PartWhoseNodeIsExpanded }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("structure.System", "ExternalParts", inst, func() []*structure.System { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.System]() }, func(owner *structure.System) *[]*structure.Part { return &owner.ExternalParts }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("structure.System", "ExternalPartWhoseNodeIsExpanded", inst, func() []*structure.System { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.System]() }, func(owner *structure.System) *[]*structure.Part { return &owner.ExternalPartWhoseNodeIsExpanded }, formGroup, probe)
	case *structure.PartAnchoredPath:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Definition", inst.Definition, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("X_Offset", inst.X_Offset, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Y_Offset", inst.Y_Offset, probe.formStage, formGroup)
		StageSetEnumStringFieldToForm("RectAnchorType", inst.RectAnchorType, formGroup, probe.formStage)
		StageSetBasicFieldtoForm("ScalePropotionnally", inst.ScalePropotionnally, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("AppliedScaling", inst.AppliedScaling, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Color", inst.Color, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FillOpacity", inst.FillOpacity, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Stroke", inst.Stroke, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeOpacity", inst.StrokeOpacity, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeWidth", inst.StrokeWidth, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeDashArray", inst.StrokeDashArray, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeDashArrayWhenSelected", inst.StrokeDashArrayWhenSelected, probe.formStage, formGroup)
		StageSetBasicFieldtoFormWithOptions("Transform", inst.Transform, probe.formStage, formGroup, true, true, 600, true, 400, false)

		StageSetAssociationReverseSliceToForm("structure.Part", "PartAnchoredPath", inst, func() []*structure.Part { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Part]() }, func(owner *structure.Part) *[]*structure.PartAnchoredPath { return &owner.PartAnchoredPath }, formGroup, probe)
	case *structure.PartShape:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Part", inst.Part, formGroup, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.Part](), probe.formStage)
		StageSetAssociationFieldToForm("ParentPartShape", inst.ParentPartShape, formGroup, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.PartShape](), probe.formStage)
		StageSetBasicFieldtoForm("IsExpanded", inst.IsExpanded, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsPortsNodeExpanded", inst.IsPortsNodeExpanded, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsControlFlowsNodeExpanded", inst.IsControlFlowsNodeExpanded, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsTypePartsNodeExpanded", inst.IsTypePartsNodeExpanded, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsTypeDataFlowsNodeExpanded", inst.IsTypeDataFlowsNodeExpanded, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("SubPartsWhoseNodeIsExpanded", &inst.SubPartsWhoseNodeIsExpanded, func() []*structure.Part { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Part]() }, "structure.Part", formGroup, probe)
		StageSetAssociationSliceToForm("PortsWhoseNodeIsExpanded", &inst.PortsWhoseNodeIsExpanded, func() []*structure.Port { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Port]() }, "structure.Port", formGroup, probe)
		StageSetAssociationSliceToForm("ControlFlowsWhoseNodeIsExpanded", &inst.ControlFlowsWhoseNodeIsExpanded, func() []*structure.ControlFlow { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.ControlFlow]() }, "structure.ControlFlow", formGroup, probe)
		StageSetAssociationSliceToForm("DataFlowsWhoseNodeIsExpanded", &inst.DataFlowsWhoseNodeIsExpanded, func() []*structure.DataFlow { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.DataFlow]() }, "structure.DataFlow", formGroup, probe)
		StageSetBasicFieldtoForm("X", inst.X, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Y", inst.Y, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Width", inst.Width, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Height", inst.Height, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsHidden", inst.IsHidden, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsPresentationOverridden", inst.IsPresentationOverridden, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Color", inst.Color, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FillOpacity", inst.FillOpacity, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Stroke", inst.Stroke, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeWidth", inst.StrokeWidth, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeOpacity", inst.StrokeOpacity, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeDashArray", inst.StrokeDashArray, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("RX", inst.RX, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontSize", inst.FontSize, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontWeight", inst.FontWeight, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontColor", inst.FontColor, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.ControlFlowShapes {
				if src.ParentPartShape == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.ControlFlowShape", "ParentPartShape", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.DataFlowShapes {
				if src.ParentPartShape == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.DataFlowShape", "ParentPartShape", refNames, formGroup, probe.formStage)
		}

		StageSetAssociationReverseSliceToForm("structure.DiagramStructure", "Part_Shapes", inst, func() []*structure.DiagramStructure { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.DiagramStructure]() }, func(owner *structure.DiagramStructure) *[]*structure.PartShape { return &owner.Part_Shapes }, formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.PartShapes {
				if src.ParentPartShape == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.PartShape", "ParentPartShape", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.PortShapes {
				if src.ParentPartShape == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.PortShape", "ParentPartShape", refNames, formGroup, probe.formStage)
		}
	case *structure.Port:
		StageSetBasicFieldtoFormWithOptions("Name", inst.Name, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetBasicFieldtoFormWithOptions("Description", inst.Description, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetAssociationFieldToForm("Protocol", inst.Protocol, formGroup, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.Protocol](), probe.formStage)
		StageSetBasicFieldtoForm("ComputedPrefix", inst.ComputedPrefix, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsExpanded", inst.IsExpanded, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.ControlFlows {
				if src.Start == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.ControlFlow", "Start", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.ControlFlows {
				if src.End == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.ControlFlow", "End", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.DataFlows {
				if src.StartPort == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.DataFlow", "StartPort", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.DataFlows {
				if src.EndPort == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.DataFlow", "EndPort", refNames, formGroup, probe.formStage)
		}

		StageSetAssociationReverseSliceToForm("structure.DiagramStructure", "PortsWhoseNodeIsExpanded", inst, func() []*structure.DiagramStructure { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.DiagramStructure]() }, func(owner *structure.DiagramStructure) *[]*structure.Port { return &owner.PortsWhoseNodeIsExpanded }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("structure.Note", "Ports", inst, func() []*structure.Note { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Note]() }, func(owner *structure.Note) *[]*structure.Port { return &owner.Ports }, formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.NotePortShapes {
				if src.Port == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.NotePortShape", "Port", refNames, formGroup, probe.formStage)
		}

		StageSetAssociationReverseSliceToForm("structure.Part", "Ports", inst, func() []*structure.Part { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Part]() }, func(owner *structure.Part) *[]*structure.Port { return &owner.Ports }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("structure.Part", "PortWhoseOutControlFlowsNodeIsExpanded", inst, func() []*structure.Part { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Part]() }, func(owner *structure.Part) *[]*structure.Port { return &owner.PortWhoseOutControlFlowsNodeIsExpanded }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("structure.Part", "PortWhoseInControlFlowsNodeIsExpanded", inst, func() []*structure.Part { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Part]() }, func(owner *structure.Part) *[]*structure.Port { return &owner.PortWhoseInControlFlowsNodeIsExpanded }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("structure.Part", "PortWhoseOutDataFlowsNodeIsExpanded", inst, func() []*structure.Part { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Part]() }, func(owner *structure.Part) *[]*structure.Port { return &owner.PortWhoseOutDataFlowsNodeIsExpanded }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("structure.Part", "PortWhoseInDataFlowsNodeIsExpanded", inst, func() []*structure.Part { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Part]() }, func(owner *structure.Part) *[]*structure.Port { return &owner.PortWhoseInDataFlowsNodeIsExpanded }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("structure.PartShape", "PortsWhoseNodeIsExpanded", inst, func() []*structure.PartShape { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.PartShape]() }, func(owner *structure.PartShape) *[]*structure.Port { return &owner.PortsWhoseNodeIsExpanded }, formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.PortShapes {
				if src.Port == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.PortShape", "Port", refNames, formGroup, probe.formStage)
		}
	case *structure.PortShape:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Port", inst.Port, formGroup, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.Port](), probe.formStage)
		StageSetBasicFieldtoForm("IsExpanded", inst.IsExpanded, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("ParentPartShape", inst.ParentPartShape, formGroup, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.PartShape](), probe.formStage)
		StageSetBasicFieldtoForm("X", inst.X, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Y", inst.Y, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Width", inst.Width, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Height", inst.Height, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsHidden", inst.IsHidden, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsPresentationOverridden", inst.IsPresentationOverridden, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Color", inst.Color, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FillOpacity", inst.FillOpacity, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Stroke", inst.Stroke, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeWidth", inst.StrokeWidth, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeOpacity", inst.StrokeOpacity, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeDashArray", inst.StrokeDashArray, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("RX", inst.RX, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontSize", inst.FontSize, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontWeight", inst.FontWeight, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontColor", inst.FontColor, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.DataFlowShapes {
				if src.StartPortShape == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.DataFlowShape", "StartPortShape", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.DataFlowShapes {
				if src.EndPortShape == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.DataFlowShape", "EndPortShape", refNames, formGroup, probe.formStage)
		}

		StageSetAssociationReverseSliceToForm("structure.DiagramStructure", "Port_Shapes", inst, func() []*structure.DiagramStructure { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.DiagramStructure]() }, func(owner *structure.DiagramStructure) *[]*structure.PortShape { return &owner.Port_Shapes }, formGroup, probe)
	case *structure.Protocol:
		StageSetBasicFieldtoFormWithOptions("Name", inst.Name, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetBasicFieldtoForm("Acronym", inst.Acronym, probe.formStage, formGroup)
		StageSetBasicFieldtoFormWithOptions("Description", inst.Description, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetAssociationSliceToForm("ProtocolLayers", &inst.ProtocolLayers, func() []*structure.ProtocolLayer { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.ProtocolLayer]() }, "structure.ProtocolLayer", formGroup, probe)
		StageSetBasicFieldtoForm("IsProtocolLayersNodeExpanded", inst.IsProtocolLayersNodeExpanded, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("ComputedPrefix", inst.ComputedPrefix, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsExpanded", inst.IsExpanded, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.DataFlows {
				if src.Protocol == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.DataFlow", "Protocol", refNames, formGroup, probe.formStage)
		}

		StageSetAssociationReverseSliceToForm("structure.Library", "RootProtocols", inst, func() []*structure.Library { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Library]() }, func(owner *structure.Library) *[]*structure.Protocol { return &owner.RootProtocols }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("structure.Library", "ProtocolsWhoseNodeIsExpanded", inst, func() []*structure.Library { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Library]() }, func(owner *structure.Library) *[]*structure.Protocol { return &owner.ProtocolsWhoseNodeIsExpanded }, formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.Ports {
				if src.Protocol == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.Port", "Protocol", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.ProtocolShapes {
				if src.Protocol == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.ProtocolShape", "Protocol", refNames, formGroup, probe.formStage)
		}
	case *structure.ProtocolLayer:
		StageSetBasicFieldtoFormWithOptions("Name", inst.Name, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetBasicFieldtoForm("Acronym", inst.Acronym, probe.formStage, formGroup)
		StageSetBasicFieldtoFormWithOptions("Description", inst.Description, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetBasicFieldtoForm("ComputedPrefix", inst.ComputedPrefix, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsExpanded", inst.IsExpanded, probe.formStage, formGroup)

		StageSetAssociationReverseSliceToForm("structure.Library", "RootProtocolLayers", inst, func() []*structure.Library { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Library]() }, func(owner *structure.Library) *[]*structure.ProtocolLayer { return &owner.RootProtocolLayers }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("structure.Library", "ProtocolLayersWhoseNodeIsExpanded", inst, func() []*structure.Library { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Library]() }, func(owner *structure.Library) *[]*structure.ProtocolLayer { return &owner.ProtocolLayersWhoseNodeIsExpanded }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("structure.Protocol", "ProtocolLayers", inst, func() []*structure.Protocol { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Protocol]() }, func(owner *structure.Protocol) *[]*structure.ProtocolLayer { return &owner.ProtocolLayers }, formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.ProtocolLayerShapes {
				if src.ProtocolLayer == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.ProtocolLayerShape", "ProtocolLayer", refNames, formGroup, probe.formStage)
		}
	case *structure.ProtocolLayerShape:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("ProtocolLayer", inst.ProtocolLayer, formGroup, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.ProtocolLayer](), probe.formStage)
		StageSetAssociationFieldToForm("DataFlow", inst.DataFlow, formGroup, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.DataFlow](), probe.formStage)
		StageSetAssociationFieldToForm("DataFlowShape", inst.DataFlowShape, formGroup, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.DataFlowShape](), probe.formStage)
		StageSetBasicFieldtoForm("X", inst.X, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Y", inst.Y, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Width", inst.Width, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Height", inst.Height, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsHidden", inst.IsHidden, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsPresentationOverridden", inst.IsPresentationOverridden, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Color", inst.Color, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FillOpacity", inst.FillOpacity, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Stroke", inst.Stroke, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeWidth", inst.StrokeWidth, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeOpacity", inst.StrokeOpacity, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeDashArray", inst.StrokeDashArray, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("RX", inst.RX, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontSize", inst.FontSize, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontWeight", inst.FontWeight, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontColor", inst.FontColor, probe.formStage, formGroup)

		StageSetAssociationReverseSliceToForm("structure.DiagramStructure", "ProtocolLayer_Shapes", inst, func() []*structure.DiagramStructure { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.DiagramStructure]() }, func(owner *structure.DiagramStructure) *[]*structure.ProtocolLayerShape { return &owner.ProtocolLayer_Shapes }, formGroup, probe)
	case *structure.ProtocolShape:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Protocol", inst.Protocol, formGroup, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.Protocol](), probe.formStage)
		StageSetAssociationFieldToForm("DataFlow", inst.DataFlow, formGroup, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.DataFlow](), probe.formStage)
		StageSetAssociationFieldToForm("DataFlowShape", inst.DataFlowShape, formGroup, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.DataFlowShape](), probe.formStage)
		StageSetBasicFieldtoForm("X", inst.X, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Y", inst.Y, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Width", inst.Width, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Height", inst.Height, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsHidden", inst.IsHidden, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsPresentationOverridden", inst.IsPresentationOverridden, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Color", inst.Color, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FillOpacity", inst.FillOpacity, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Stroke", inst.Stroke, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeWidth", inst.StrokeWidth, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeOpacity", inst.StrokeOpacity, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeDashArray", inst.StrokeDashArray, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("RX", inst.RX, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontSize", inst.FontSize, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontWeight", inst.FontWeight, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontColor", inst.FontColor, probe.formStage, formGroup)

		StageSetAssociationReverseSliceToForm("structure.DiagramStructure", "Protocol_Shapes", inst, func() []*structure.DiagramStructure { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.DiagramStructure]() }, func(owner *structure.DiagramStructure) *[]*structure.ProtocolShape { return &owner.Protocol_Shapes }, formGroup, probe)
	case *structure.Resource:
		StageSetBasicFieldtoFormWithOptions("Name", inst.Name, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetBasicFieldtoForm("Acronym", inst.Acronym, probe.formStage, formGroup)
		StageSetBasicFieldtoFormWithOptions("Description", inst.Description, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetBasicFieldtoForm("ComputedPrefix", inst.ComputedPrefix, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsExpanded", inst.IsExpanded, probe.formStage, formGroup)
		StageSetBasicFieldtoFormWithOptions("SVG_Path", inst.SVG_Path, probe.formStage, formGroup, false, true, 600, true, 300, false)
		StageSetBasicFieldtoForm("InverseAppliedScaling", inst.InverseAppliedScaling, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.AllocatedResourceShapes {
				if src.Resource == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.AllocatedResourceShape", "Resource", refNames, formGroup, probe.formStage)
		}

		StageSetAssociationReverseSliceToForm("structure.DiagramStructure", "AllocatedResourcesWhoseNodeIsExpanded", inst, func() []*structure.DiagramStructure { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.DiagramStructure]() }, func(owner *structure.DiagramStructure) *[]*structure.Resource { return &owner.AllocatedResourcesWhoseNodeIsExpanded }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("structure.Library", "RootResources", inst, func() []*structure.Library { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Library]() }, func(owner *structure.Library) *[]*structure.Resource { return &owner.RootResources }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("structure.Library", "ResourcesWhoseNodeIsExpanded", inst, func() []*structure.Library { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Library]() }, func(owner *structure.Library) *[]*structure.Resource { return &owner.ResourcesWhoseNodeIsExpanded }, formGroup, probe)
	case *structure.SemanticTag:
		StageSetBasicFieldtoFormWithOptions("Name", inst.Name, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetAssociationSliceToForm("Parts", &inst.Parts, func() []*structure.Part { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Part]() }, "structure.Part", formGroup, probe)

		StageSetAssociationReverseSliceToForm("structure.LayerDefinition", "Query", inst, func() []*structure.LayerDefinition { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.LayerDefinition]() }, func(owner *structure.LayerDefinition) *[]*structure.SemanticTag { return &owner.Query }, formGroup, probe)
	case *structure.System:
		StageSetBasicFieldtoFormWithOptions("Name", inst.Name, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetBasicFieldtoFormWithOptions("Description", inst.Description, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetBasicFieldtoForm("ComputedPrefix", inst.ComputedPrefix, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsExpanded", inst.IsExpanded, probe.formStage, formGroup)
		StageSetBasicFieldtoFormWithOptions("SVG_Path", inst.SVG_Path, probe.formStage, formGroup, false, true, 600, true, 300, false)
		StageSetBasicFieldtoForm("InverseAppliedScaling", inst.InverseAppliedScaling, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("DiagramStructures", &inst.DiagramStructures, func() []*structure.DiagramStructure { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.DiagramStructure]() }, "structure.DiagramStructure", formGroup, probe)
		StageSetAssociationSliceToForm("DiagramStructureWhoseNodeIsExpanded", &inst.DiagramStructureWhoseNodeIsExpanded, func() []*structure.DiagramStructure { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.DiagramStructure]() }, "structure.DiagramStructure", formGroup, probe)
		StageSetBasicFieldtoForm("IsSubSystemNodeExpanded", inst.IsSubSystemNodeExpanded, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("SubSystemes", &inst.SubSystemes, func() []*structure.System { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.System]() }, "structure.System", formGroup, probe)
		StageSetAssociationSliceToForm("Parts", &inst.Parts, func() []*structure.Part { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Part]() }, "structure.Part", formGroup, probe)
		StageSetAssociationSliceToForm("PartWhoseNodeIsExpanded", &inst.PartWhoseNodeIsExpanded, func() []*structure.Part { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Part]() }, "structure.Part", formGroup, probe)
		StageSetAssociationSliceToForm("DataFlows", &inst.DataFlows, func() []*structure.DataFlow { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.DataFlow]() }, "structure.DataFlow", formGroup, probe)
		StageSetBasicFieldtoForm("IsDataFlowsNodeExpanded", inst.IsDataFlowsNodeExpanded, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("ExternalParts", &inst.ExternalParts, func() []*structure.Part { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Part]() }, "structure.Part", formGroup, probe)
		StageSetAssociationSliceToForm("ExternalPartWhoseNodeIsExpanded", &inst.ExternalPartWhoseNodeIsExpanded, func() []*structure.Part { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Part]() }, "structure.Part", formGroup, probe)

		if len(inst.IF_to_allocations) > 0 {
			var names []string
			for _, rawElem := range inst.IF_to_allocations {
				if targetInst, ok := structure.GongUnwrapInterface(rawElem); ok {
					names = append(names, targetInst.GetName())
				} else if revName, ok := StageSetUnwrapNamed(rawElem); ok {
					names = append(names, revName)
				}
			}
			if len(names) > 0 {
				div := (&form.FormDiv{Name: "IF_to_allocations"}).Stage(probe.formStage)
				formGroup.FormDivs = append(formGroup.FormDivs, div)
				fld := (&form.FormField{
					Name:       "IF_to_allocations",
					Label:      "IF_to_allocations",
					IsDisabled: true,
					FormFieldString: (&form.FormFieldString{
						Name:  "IF_to_allocations",
						Value: strings.Join(names, ", "),
					}).Stage(probe.formStage),
				}).Stage(probe.formStage)
				div.FormFields = append(div.FormFields, fld)
			}
		}

		StageSetAssociationReverseSliceToForm("models.ResourceAllocation", "StructureSystems", inst, func() []*models.ResourceAllocation { return probe.stageOfInterest.GetInstancesByOrder[*models.ResourceAllocation]() }, func(owner *models.ResourceAllocation) *[]*structure.System { return &owner.StructureSystems }, formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureSystemShapes {
				if src.System == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.StructureSystemShape", "System", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.AllocatedSystemShapes {
				if src.System == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.AllocatedSystemShape", "System", refNames, formGroup, probe.formStage)
		}

		StageSetAssociationReverseSliceToForm("structure.DiagramStructure", "SystemsWhoseNodeIsExpanded", inst, func() []*structure.DiagramStructure { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.DiagramStructure]() }, func(owner *structure.DiagramStructure) *[]*structure.System { return &owner.SystemsWhoseNodeIsExpanded }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("structure.DiagramStructure", "AllocatedSystemesWhoseNodeIsExpanded", inst, func() []*structure.DiagramStructure { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.DiagramStructure]() }, func(owner *structure.DiagramStructure) *[]*structure.System { return &owner.AllocatedSystemesWhoseNodeIsExpanded }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("structure.Library", "RootSystemes", inst, func() []*structure.Library { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Library]() }, func(owner *structure.Library) *[]*structure.System { return &owner.RootSystemes }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("structure.Library", "SystemsWhoseNodeIsExpanded", inst, func() []*structure.Library { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Library]() }, func(owner *structure.Library) *[]*structure.System { return &owner.SystemsWhoseNodeIsExpanded }, formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.Parts {
				if src.Type == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.Part", "Type", refNames, formGroup, probe.formStage)
		}

		StageSetAssociationReverseSliceToForm("structure.System", "SubSystemes", inst, func() []*structure.System { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.System]() }, func(owner *structure.System) *[]*structure.System { return &owner.SubSystemes }, formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.SystemShapes {
				if src.System == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.SystemShape", "System", refNames, formGroup, probe.formStage)
		}
	case *structure.SystemShape:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("System", inst.System, formGroup, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.System](), probe.formStage)
		StageSetBasicFieldtoForm("IsExpanded", inst.IsExpanded, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("X", inst.X, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Y", inst.Y, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Width", inst.Width, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Height", inst.Height, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsHidden", inst.IsHidden, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsPresentationOverridden", inst.IsPresentationOverridden, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Color", inst.Color, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FillOpacity", inst.FillOpacity, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Stroke", inst.Stroke, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeWidth", inst.StrokeWidth, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeOpacity", inst.StrokeOpacity, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeDashArray", inst.StrokeDashArray, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("RX", inst.RX, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontSize", inst.FontSize, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontWeight", inst.FontWeight, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontColor", inst.FontColor, probe.formStage, formGroup)

		StageSetAssociationReverseSliceToForm("structure.DiagramStructure", "System_Shapes", inst, func() []*structure.DiagramStructure { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.DiagramStructure]() }, func(owner *structure.DiagramStructure) *[]*structure.SystemShape { return &owner.System_Shapes }, formGroup, probe)
	case *process.AllocatedProcessShape:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("ExternalParticipant", inst.ExternalParticipant, formGroup, probe.stageOfInterest.ProcessStage.GetInstancesSet[*process.ExternalParticipant](), probe.formStage)
		StageSetAssociationFieldToForm("Process", inst.Process, formGroup, probe.stageOfInterest.ProcessStage.GetInstancesSet[*process.Process](), probe.formStage)

		StageSetAssociationReverseSliceToForm("process.DiagramProcess", "AllocatedProcessShapes", inst, func() []*process.DiagramProcess { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.DiagramProcess]() }, func(owner *process.DiagramProcess) *[]*process.AllocatedProcessShape { return &owner.AllocatedProcessShapes }, formGroup, probe)
	case *process.AllocatedResourceShape:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Participant", inst.Participant, formGroup, probe.stageOfInterest.ProcessStage.GetInstancesSet[*process.Participant](), probe.formStage)
		StageSetAssociationFieldToForm("ExternalParticipant", inst.ExternalParticipant, formGroup, probe.stageOfInterest.ProcessStage.GetInstancesSet[*process.ExternalParticipant](), probe.formStage)
		StageSetAssociationFieldToForm("Resource", inst.Resource, formGroup, probe.stageOfInterest.ProcessStage.GetInstancesSet[*process.Resource](), probe.formStage)

		StageSetAssociationReverseSliceToForm("process.DiagramProcess", "AllocatedResourceShapes", inst, func() []*process.DiagramProcess { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.DiagramProcess]() }, func(owner *process.DiagramProcess) *[]*process.AllocatedResourceShape { return &owner.AllocatedResourceShapes }, formGroup, probe)
	case *process.ControlFlow:
		StageSetBasicFieldtoFormWithOptions("Name", inst.Name, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetAssociationSliceToForm("Datas", &inst.Datas, func() []*process.Data { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Data]() }, "process.Data", formGroup, probe)
		StageSetBasicFieldtoFormWithOptions("Description", inst.Description, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetBasicFieldtoForm("Guard", inst.Guard, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("ComputedPrefix", inst.ComputedPrefix, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsExpanded", inst.IsExpanded, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Start", inst.Start, formGroup, probe.stageOfInterest.ProcessStage.GetInstancesSet[*process.Task](), probe.formStage)
		StageSetAssociationFieldToForm("End", inst.End, formGroup, probe.stageOfInterest.ProcessStage.GetInstancesSet[*process.Task](), probe.formStage)
		StageSetBasicFieldtoForm("IsDatasNodeExpanded", inst.IsDatasNodeExpanded, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.ControlFlowShapes {
				if src.ControlFlow == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.ControlFlowShape", "ControlFlow", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.DataShapes {
				if src.ControlFlow == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.DataShape", "ControlFlow", refNames, formGroup, probe.formStage)
		}

		StageSetAssociationReverseSliceToForm("process.DiagramProcess", "ControlFlowsWhoseNodeIsExpanded", inst, func() []*process.DiagramProcess { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.DiagramProcess]() }, func(owner *process.DiagramProcess) *[]*process.ControlFlow { return &owner.ControlFlowsWhoseNodeIsExpanded }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("process.DiagramProcess", "ControlFlowsWhoseDataNodeIsExpanded", inst, func() []*process.DiagramProcess { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.DiagramProcess]() }, func(owner *process.DiagramProcess) *[]*process.ControlFlow { return &owner.ControlFlowsWhoseDataNodeIsExpanded }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("process.Library", "ControlFlowsWhoseNodeIsExpanded", inst, func() []*process.Library { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Library]() }, func(owner *process.Library) *[]*process.ControlFlow { return &owner.ControlFlowsWhoseNodeIsExpanded }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("process.Note", "ControlFlows", inst, func() []*process.Note { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Note]() }, func(owner *process.Note) *[]*process.ControlFlow { return &owner.ControlFlows }, formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.NoteControlFlowShapes {
				if src.ControlFlow == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.NoteControlFlowShape", "ControlFlow", refNames, formGroup, probe.formStage)
		}

		StageSetAssociationReverseSliceToForm("process.Participant", "ControlFlows", inst, func() []*process.Participant { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Participant]() }, func(owner *process.Participant) *[]*process.ControlFlow { return &owner.ControlFlows }, formGroup, probe)
	case *process.ControlFlowShape:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("ControlFlow", inst.ControlFlow, formGroup, probe.stageOfInterest.ProcessStage.GetInstancesSet[*process.ControlFlow](), probe.formStage)
		StageSetBasicFieldtoForm("StartRatio", inst.StartRatio, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EndRatio", inst.EndRatio, probe.formStage, formGroup)
		StageSetEnumStringFieldToForm("StartOrientation", inst.StartOrientation, formGroup, probe.formStage)
		StageSetEnumStringFieldToForm("EndOrientation", inst.EndOrientation, formGroup, probe.formStage)
		StageSetBasicFieldtoForm("CornerOffsetRatio", inst.CornerOffsetRatio, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsHidden", inst.IsHidden, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsPresentationOverridden", inst.IsPresentationOverridden, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Stroke", inst.Stroke, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeWidth", inst.StrokeWidth, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeOpacity", inst.StrokeOpacity, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeDashArray", inst.StrokeDashArray, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontSize", inst.FontSize, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontColor", inst.FontColor, probe.formStage, formGroup)

		StageSetAssociationReverseSliceToForm("process.DiagramProcess", "ControlFlow_Shapes", inst, func() []*process.DiagramProcess { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.DiagramProcess]() }, func(owner *process.DiagramProcess) *[]*process.ControlFlowShape { return &owner.ControlFlow_Shapes }, formGroup, probe)
	case *process.Data:
		StageSetBasicFieldtoFormWithOptions("Name", inst.Name, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetBasicFieldtoForm("Acronym", inst.Acronym, probe.formStage, formGroup)
		StageSetBasicFieldtoFormWithOptions("Description", inst.Description, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetAssociationSliceToForm("SubDatas", &inst.SubDatas, func() []*process.Data { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Data]() }, "process.Data", formGroup, probe)
		StageSetBasicFieldtoForm("IsSubDatasNodeExpanded", inst.IsSubDatasNodeExpanded, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("ComputedPrefix", inst.ComputedPrefix, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsExpanded", inst.IsExpanded, probe.formStage, formGroup)
		StageSetBasicFieldtoFormWithOptions("SVG", inst.SVG, probe.formStage, formGroup, true, true, 600, true, 300, false)
		StageSetBasicFieldtoForm("IsSVG48x48", inst.IsSVG48x48, probe.formStage, formGroup)

		if len(inst.IF_to_data_correspondences) > 0 {
			var names []string
			for _, rawElem := range inst.IF_to_data_correspondences {
				if targetInst, ok := process.GongUnwrapInterface(rawElem); ok {
					names = append(names, targetInst.GetName())
				} else if revName, ok := StageSetUnwrapNamed(rawElem); ok {
					names = append(names, revName)
				}
			}
			if len(names) > 0 {
				div := (&form.FormDiv{Name: "IF_to_data_correspondences"}).Stage(probe.formStage)
				formGroup.FormDivs = append(formGroup.FormDivs, div)
				fld := (&form.FormField{
					Name:       "IF_to_data_correspondences",
					Label:      "IF_to_data_correspondences",
					IsDisabled: true,
					FormFieldString: (&form.FormFieldString{
						Name:  "IF_to_data_correspondences",
						Value: strings.Join(names, ", "),
					}).Stage(probe.formStage),
				}).Stage(probe.formStage)
				div.FormFields = append(div.FormFields, fld)
			}
		}

		StageSetAssociationReverseSliceToForm("models.DataCorrespondence", "ProcessDatas", inst, func() []*models.DataCorrespondence { return probe.stageOfInterest.GetInstancesByOrder[*models.DataCorrespondence]() }, func(owner *models.DataCorrespondence) *[]*process.Data { return &owner.ProcessDatas }, formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessDataShapes {
				if src.Data == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.ProcessDataShape", "Data", refNames, formGroup, probe.formStage)
		}

		StageSetAssociationReverseSliceToForm("process.ControlFlow", "Datas", inst, func() []*process.ControlFlow { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.ControlFlow]() }, func(owner *process.ControlFlow) *[]*process.Data { return &owner.Datas }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("process.Data", "SubDatas", inst, func() []*process.Data { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Data]() }, func(owner *process.Data) *[]*process.Data { return &owner.SubDatas }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("process.DataFlow", "Datas", inst, func() []*process.DataFlow { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.DataFlow]() }, func(owner *process.DataFlow) *[]*process.Data { return &owner.Datas }, formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.DataShapes {
				if src.Data == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.DataShape", "Data", refNames, formGroup, probe.formStage)
		}

		StageSetAssociationReverseSliceToForm("process.DataStore", "Datas", inst, func() []*process.DataStore { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.DataStore]() }, func(owner *process.DataStore) *[]*process.Data { return &owner.Datas }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("process.DiagramProcess", "DatasWhoseNodeIsExpanded", inst, func() []*process.DiagramProcess { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.DiagramProcess]() }, func(owner *process.DiagramProcess) *[]*process.Data { return &owner.DatasWhoseNodeIsExpanded }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("process.Library", "RootDatas", inst, func() []*process.Library { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Library]() }, func(owner *process.Library) *[]*process.Data { return &owner.RootDatas }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("process.Library", "DatasWhoseNodeIsExpanded", inst, func() []*process.Library { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Library]() }, func(owner *process.Library) *[]*process.Data { return &owner.DatasWhoseNodeIsExpanded }, formGroup, probe)
	case *process.DataFlow:
		StageSetBasicFieldtoFormWithOptions("Name", inst.Name, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetAssociationSliceToForm("Datas", &inst.Datas, func() []*process.Data { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Data]() }, "process.Data", formGroup, probe)
		StageSetBasicFieldtoFormWithOptions("Description", inst.Description, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetEnumStringFieldToForm("Direction", inst.Direction, formGroup, probe.formStage)
		StageSetBasicFieldtoForm("ComputedPrefix", inst.ComputedPrefix, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsExpanded", inst.IsExpanded, probe.formStage, formGroup)
		StageSetEnumStringFieldToForm("Type", inst.Type, formGroup, probe.formStage)
		StageSetAssociationFieldToForm("StartTask", inst.StartTask, formGroup, probe.stageOfInterest.ProcessStage.GetInstancesSet[*process.Task](), probe.formStage)
		StageSetAssociationFieldToForm("EndTask", inst.EndTask, formGroup, probe.stageOfInterest.ProcessStage.GetInstancesSet[*process.Task](), probe.formStage)
		StageSetAssociationFieldToForm("StartParticipant", inst.StartParticipant, formGroup, probe.stageOfInterest.ProcessStage.GetInstancesSet[*process.ExternalParticipant](), probe.formStage)
		StageSetAssociationFieldToForm("EndParticipant", inst.EndParticipant, formGroup, probe.stageOfInterest.ProcessStage.GetInstancesSet[*process.ExternalParticipant](), probe.formStage)
		StageSetAssociationFieldToForm("StartDataStore", inst.StartDataStore, formGroup, probe.stageOfInterest.ProcessStage.GetInstancesSet[*process.DataStore](), probe.formStage)
		StageSetAssociationFieldToForm("EndDataStore", inst.EndDataStore, formGroup, probe.stageOfInterest.ProcessStage.GetInstancesSet[*process.DataStore](), probe.formStage)
		StageSetBasicFieldtoForm("IsDatasNodeExpanded", inst.IsDatasNodeExpanded, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.DataFlowShapes {
				if src.DataFlow == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.DataFlowShape", "DataFlow", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.DataShapes {
				if src.DataFlow == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.DataShape", "DataFlow", refNames, formGroup, probe.formStage)
		}

		StageSetAssociationReverseSliceToForm("process.DiagramProcess", "DataFlowsWhoseNodeIsExpanded", inst, func() []*process.DiagramProcess { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.DiagramProcess]() }, func(owner *process.DiagramProcess) *[]*process.DataFlow { return &owner.DataFlowsWhoseNodeIsExpanded }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("process.DiagramProcess", "DataFlowsWhoseDataNodeIsExpanded", inst, func() []*process.DiagramProcess { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.DiagramProcess]() }, func(owner *process.DiagramProcess) *[]*process.DataFlow { return &owner.DataFlowsWhoseDataNodeIsExpanded }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("process.Library", "RootDataFlows", inst, func() []*process.Library { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Library]() }, func(owner *process.Library) *[]*process.DataFlow { return &owner.RootDataFlows }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("process.Library", "DataFlowsWhoseNodeIsExpanded", inst, func() []*process.Library { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Library]() }, func(owner *process.Library) *[]*process.DataFlow { return &owner.DataFlowsWhoseNodeIsExpanded }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("process.Note", "DataFlows", inst, func() []*process.Note { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Note]() }, func(owner *process.Note) *[]*process.DataFlow { return &owner.DataFlows }, formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.NoteDataFlowShapes {
				if src.DataFlow == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.NoteDataFlowShape", "DataFlow", refNames, formGroup, probe.formStage)
		}

		StageSetAssociationReverseSliceToForm("process.Process", "DataFlows", inst, func() []*process.Process { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Process]() }, func(owner *process.Process) *[]*process.DataFlow { return &owner.DataFlows }, formGroup, probe)
	case *process.DataFlowShape:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("DataFlow", inst.DataFlow, formGroup, probe.stageOfInterest.ProcessStage.GetInstancesSet[*process.DataFlow](), probe.formStage)
		StageSetBasicFieldtoForm("StartRatio", inst.StartRatio, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EndRatio", inst.EndRatio, probe.formStage, formGroup)
		StageSetEnumStringFieldToForm("StartOrientation", inst.StartOrientation, formGroup, probe.formStage)
		StageSetEnumStringFieldToForm("EndOrientation", inst.EndOrientation, formGroup, probe.formStage)
		StageSetBasicFieldtoForm("CornerOffsetRatio", inst.CornerOffsetRatio, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsHidden", inst.IsHidden, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsPresentationOverridden", inst.IsPresentationOverridden, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Stroke", inst.Stroke, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeWidth", inst.StrokeWidth, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeOpacity", inst.StrokeOpacity, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeDashArray", inst.StrokeDashArray, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontSize", inst.FontSize, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontColor", inst.FontColor, probe.formStage, formGroup)

		StageSetAssociationReverseSliceToForm("process.DiagramProcess", "DataFlow_Shapes", inst, func() []*process.DiagramProcess { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.DiagramProcess]() }, func(owner *process.DiagramProcess) *[]*process.DataFlowShape { return &owner.DataFlow_Shapes }, formGroup, probe)
	case *process.DataShape:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Data", inst.Data, formGroup, probe.stageOfInterest.ProcessStage.GetInstancesSet[*process.Data](), probe.formStage)
		StageSetAssociationFieldToForm("DataFlow", inst.DataFlow, formGroup, probe.stageOfInterest.ProcessStage.GetInstancesSet[*process.DataFlow](), probe.formStage)
		StageSetAssociationFieldToForm("ControlFlow", inst.ControlFlow, formGroup, probe.stageOfInterest.ProcessStage.GetInstancesSet[*process.ControlFlow](), probe.formStage)
		StageSetBasicFieldtoForm("X", inst.X, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Y", inst.Y, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Width", inst.Width, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Height", inst.Height, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsHidden", inst.IsHidden, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsPresentationOverridden", inst.IsPresentationOverridden, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Color", inst.Color, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FillOpacity", inst.FillOpacity, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Stroke", inst.Stroke, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeWidth", inst.StrokeWidth, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeOpacity", inst.StrokeOpacity, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeDashArray", inst.StrokeDashArray, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("RX", inst.RX, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontSize", inst.FontSize, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontWeight", inst.FontWeight, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontColor", inst.FontColor, probe.formStage, formGroup)

		StageSetAssociationReverseSliceToForm("process.DiagramProcess", "Data_Shapes", inst, func() []*process.DiagramProcess { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.DiagramProcess]() }, func(owner *process.DiagramProcess) *[]*process.DataShape { return &owner.Data_Shapes }, formGroup, probe)
	case *process.DataStore:
		StageSetBasicFieldtoFormWithOptions("Name", inst.Name, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetBasicFieldtoForm("Acronym", inst.Acronym, probe.formStage, formGroup)
		StageSetBasicFieldtoFormWithOptions("Description", inst.Description, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetAssociationSliceToForm("SubDataStores", &inst.SubDataStores, func() []*process.DataStore { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.DataStore]() }, "process.DataStore", formGroup, probe)
		StageSetBasicFieldtoForm("IsSubDataStoresNodeExpanded", inst.IsSubDataStoresNodeExpanded, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("Datas", &inst.Datas, func() []*process.Data { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Data]() }, "process.Data", formGroup, probe)
		StageSetBasicFieldtoForm("IsDatasNodeExpanded", inst.IsDatasNodeExpanded, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("ComputedPrefix", inst.ComputedPrefix, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsExpanded", inst.IsExpanded, probe.formStage, formGroup)
		StageSetBasicFieldtoFormWithOptions("SVG", inst.SVG, probe.formStage, formGroup, true, true, 600, true, 300, false)
		StageSetBasicFieldtoForm("IsSVG48x48", inst.IsSVG48x48, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.DataFlows {
				if src.StartDataStore == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.DataFlow", "StartDataStore", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.DataFlows {
				if src.EndDataStore == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.DataFlow", "EndDataStore", refNames, formGroup, probe.formStage)
		}

		StageSetAssociationReverseSliceToForm("process.DataStore", "SubDataStores", inst, func() []*process.DataStore { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.DataStore]() }, func(owner *process.DataStore) *[]*process.DataStore { return &owner.SubDataStores }, formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.DataStoreShapes {
				if src.DataStore == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.DataStoreShape", "DataStore", refNames, formGroup, probe.formStage)
		}

		StageSetAssociationReverseSliceToForm("process.DiagramProcess", "DataStoresWhoseNodeIsExpanded", inst, func() []*process.DiagramProcess { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.DiagramProcess]() }, func(owner *process.DiagramProcess) *[]*process.DataStore { return &owner.DataStoresWhoseNodeIsExpanded }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("process.DiagramProcess", "DataStoresWhoseOutDataFlowsNodeIsExpanded", inst, func() []*process.DiagramProcess { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.DiagramProcess]() }, func(owner *process.DiagramProcess) *[]*process.DataStore { return &owner.DataStoresWhoseOutDataFlowsNodeIsExpanded }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("process.DiagramProcess", "DataStoresWhoseInDataFlowsNodeIsExpanded", inst, func() []*process.DiagramProcess { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.DiagramProcess]() }, func(owner *process.DiagramProcess) *[]*process.DataStore { return &owner.DataStoresWhoseInDataFlowsNodeIsExpanded }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("process.Library", "RootDataStores", inst, func() []*process.Library { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Library]() }, func(owner *process.Library) *[]*process.DataStore { return &owner.RootDataStores }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("process.Library", "DataStoresWhoseNodeIsExpanded", inst, func() []*process.Library { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Library]() }, func(owner *process.Library) *[]*process.DataStore { return &owner.DataStoresWhoseNodeIsExpanded }, formGroup, probe)
	case *process.DataStoreShape:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("DataStore", inst.DataStore, formGroup, probe.stageOfInterest.ProcessStage.GetInstancesSet[*process.DataStore](), probe.formStage)
		StageSetBasicFieldtoForm("X", inst.X, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Y", inst.Y, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Width", inst.Width, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Height", inst.Height, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsHidden", inst.IsHidden, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsPresentationOverridden", inst.IsPresentationOverridden, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Color", inst.Color, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FillOpacity", inst.FillOpacity, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Stroke", inst.Stroke, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeWidth", inst.StrokeWidth, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeOpacity", inst.StrokeOpacity, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeDashArray", inst.StrokeDashArray, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("RX", inst.RX, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontSize", inst.FontSize, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontWeight", inst.FontWeight, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontColor", inst.FontColor, probe.formStage, formGroup)

		StageSetAssociationReverseSliceToForm("process.DiagramProcess", "DataStore_Shapes", inst, func() []*process.DiagramProcess { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.DiagramProcess]() }, func(owner *process.DiagramProcess) *[]*process.DataStoreShape { return &owner.DataStore_Shapes }, formGroup, probe)
	case *process.DiagramProcess:
		StageSetBasicFieldtoFormWithOptions("Name", inst.Name, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetBasicFieldtoFormWithOptions("Description", inst.Description, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetBasicFieldtoForm("ComputedPrefix", inst.ComputedPrefix, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsExpanded", inst.IsExpanded, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsChecked", inst.IsChecked, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsEditable_", inst.IsEditable_, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsShowPrefix", inst.IsShowPrefix, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsShowPivotCorrespondences", inst.IsShowPivotCorrespondences, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("DefaultBoxWidth", inst.DefaultBoxWidth, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("DefaultBoxHeigth", inst.DefaultBoxHeigth, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Width", inst.Width, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Height", inst.Height, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("Process_Shapes", &inst.Process_Shapes, func() []*process.ProcessShape { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.ProcessShape]() }, "process.ProcessShape", formGroup, probe)
		StageSetBasicFieldtoForm("IsProcesssNodeExpanded", inst.IsProcesssNodeExpanded, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("ProcesssWhoseNodeIsExpanded", &inst.ProcesssWhoseNodeIsExpanded, func() []*process.Process { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Process]() }, "process.Process", formGroup, probe)
		StageSetAssociationSliceToForm("Participant_Shapes", &inst.Participant_Shapes, func() []*process.ParticipantShape { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.ParticipantShape]() }, "process.ParticipantShape", formGroup, probe)
		StageSetBasicFieldtoForm("IsParticipantsNodeExpanded", inst.IsParticipantsNodeExpanded, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("ParticipantWhoseNodeIsExpanded", &inst.ParticipantWhoseNodeIsExpanded, func() []*process.Participant { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Participant]() }, "process.Participant", formGroup, probe)
		StageSetAssociationSliceToForm("ExternalParticipant_Shapes", &inst.ExternalParticipant_Shapes, func() []*process.ExternalParticipantShape { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.ExternalParticipantShape]() }, "process.ExternalParticipantShape", formGroup, probe)
		StageSetBasicFieldtoForm("IsExternalParticipantsNodeExpanded", inst.IsExternalParticipantsNodeExpanded, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("ExternalParticipantWhoseNodeIsExpanded", &inst.ExternalParticipantWhoseNodeIsExpanded, func() []*process.ExternalParticipant { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.ExternalParticipant]() }, "process.ExternalParticipant", formGroup, probe)
		StageSetAssociationSliceToForm("ExternalParticipantsWhoseOutDataFlowsNodeIsExpanded", &inst.ExternalParticipantsWhoseOutDataFlowsNodeIsExpanded, func() []*process.ExternalParticipant { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.ExternalParticipant]() }, "process.ExternalParticipant", formGroup, probe)
		StageSetAssociationSliceToForm("ExternalParticipantsWhoseInDataFlowsNodeIsExpanded", &inst.ExternalParticipantsWhoseInDataFlowsNodeIsExpanded, func() []*process.ExternalParticipant { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.ExternalParticipant]() }, "process.ExternalParticipant", formGroup, probe)
		StageSetAssociationSliceToForm("TasksWhoseNodeIsExpanded", &inst.TasksWhoseNodeIsExpanded, func() []*process.Task { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Task]() }, "process.Task", formGroup, probe)
		StageSetAssociationSliceToForm("Task_Shapes", &inst.Task_Shapes, func() []*process.TaskShape { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.TaskShape]() }, "process.TaskShape", formGroup, probe)
		StageSetAssociationSliceToForm("ControlFlowsWhoseNodeIsExpanded", &inst.ControlFlowsWhoseNodeIsExpanded, func() []*process.ControlFlow { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.ControlFlow]() }, "process.ControlFlow", formGroup, probe)
		StageSetAssociationSliceToForm("ControlFlow_Shapes", &inst.ControlFlow_Shapes, func() []*process.ControlFlowShape { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.ControlFlowShape]() }, "process.ControlFlowShape", formGroup, probe)
		StageSetAssociationSliceToForm("DataFlowsWhoseNodeIsExpanded", &inst.DataFlowsWhoseNodeIsExpanded, func() []*process.DataFlow { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.DataFlow]() }, "process.DataFlow", formGroup, probe)
		StageSetAssociationSliceToForm("DataFlow_Shapes", &inst.DataFlow_Shapes, func() []*process.DataFlowShape { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.DataFlowShape]() }, "process.DataFlowShape", formGroup, probe)
		StageSetAssociationSliceToForm("DatasWhoseNodeIsExpanded", &inst.DatasWhoseNodeIsExpanded, func() []*process.Data { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Data]() }, "process.Data", formGroup, probe)
		StageSetAssociationSliceToForm("Data_Shapes", &inst.Data_Shapes, func() []*process.DataShape { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.DataShape]() }, "process.DataShape", formGroup, probe)
		StageSetAssociationSliceToForm("DataFlowsWhoseDataNodeIsExpanded", &inst.DataFlowsWhoseDataNodeIsExpanded, func() []*process.DataFlow { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.DataFlow]() }, "process.DataFlow", formGroup, probe)
		StageSetAssociationSliceToForm("ControlFlowsWhoseDataNodeIsExpanded", &inst.ControlFlowsWhoseDataNodeIsExpanded, func() []*process.ControlFlow { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.ControlFlow]() }, "process.ControlFlow", formGroup, probe)
		StageSetAssociationSliceToForm("DataStore_Shapes", &inst.DataStore_Shapes, func() []*process.DataStoreShape { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.DataStoreShape]() }, "process.DataStoreShape", formGroup, probe)
		StageSetAssociationSliceToForm("DataStoresWhoseNodeIsExpanded", &inst.DataStoresWhoseNodeIsExpanded, func() []*process.DataStore { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.DataStore]() }, "process.DataStore", formGroup, probe)
		StageSetBasicFieldtoForm("IsDataStoresNodeExpanded", inst.IsDataStoresNodeExpanded, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("DataStoresWhoseOutDataFlowsNodeIsExpanded", &inst.DataStoresWhoseOutDataFlowsNodeIsExpanded, func() []*process.DataStore { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.DataStore]() }, "process.DataStore", formGroup, probe)
		StageSetAssociationSliceToForm("DataStoresWhoseInDataFlowsNodeIsExpanded", &inst.DataStoresWhoseInDataFlowsNodeIsExpanded, func() []*process.DataStore { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.DataStore]() }, "process.DataStore", formGroup, probe)
		StageSetAssociationSliceToForm("AllocatedResourcesWhoseNodeIsExpanded", &inst.AllocatedResourcesWhoseNodeIsExpanded, func() []*process.Resource { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Resource]() }, "process.Resource", formGroup, probe)
		StageSetAssociationSliceToForm("AllocatedResourceShapes", &inst.AllocatedResourceShapes, func() []*process.AllocatedResourceShape { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.AllocatedResourceShape]() }, "process.AllocatedResourceShape", formGroup, probe)
		StageSetAssociationSliceToForm("AllocatedProcessesWhoseNodeIsExpanded", &inst.AllocatedProcessesWhoseNodeIsExpanded, func() []*process.Process { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Process]() }, "process.Process", formGroup, probe)
		StageSetAssociationSliceToForm("AllocatedProcessShapes", &inst.AllocatedProcessShapes, func() []*process.AllocatedProcessShape { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.AllocatedProcessShape]() }, "process.AllocatedProcessShape", formGroup, probe)
		StageSetAssociationSliceToForm("Note_Shapes", &inst.Note_Shapes, func() []*process.NoteShape { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.NoteShape]() }, "process.NoteShape", formGroup, probe)
		StageSetAssociationSliceToForm("NotesWhoseNodeIsExpanded", &inst.NotesWhoseNodeIsExpanded, func() []*process.Note { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Note]() }, "process.Note", formGroup, probe)
		StageSetBasicFieldtoForm("IsNotesNodeExpanded", inst.IsNotesNodeExpanded, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("NoteTaskShapes", &inst.NoteTaskShapes, func() []*process.NoteTaskShape { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.NoteTaskShape]() }, "process.NoteTaskShape", formGroup, probe)
		StageSetAssociationSliceToForm("NoteDataFlowShapes", &inst.NoteDataFlowShapes, func() []*process.NoteDataFlowShape { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.NoteDataFlowShape]() }, "process.NoteDataFlowShape", formGroup, probe)
		StageSetAssociationSliceToForm("NoteControlFlowShapes", &inst.NoteControlFlowShapes, func() []*process.NoteControlFlowShape { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.NoteControlFlowShape]() }, "process.NoteControlFlowShape", formGroup, probe)

		StageSetAssociationReverseSliceToForm("process.Process", "DiagramProcesss", inst, func() []*process.Process { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Process]() }, func(owner *process.Process) *[]*process.DiagramProcess { return &owner.DiagramProcesss }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("process.Process", "DiagramProcessWhoseNodeIsExpanded", inst, func() []*process.Process { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Process]() }, func(owner *process.Process) *[]*process.DiagramProcess { return &owner.DiagramProcessWhoseNodeIsExpanded }, formGroup, probe)
	case *process.ExternalParticipant:
		StageSetBasicFieldtoFormWithOptions("Name", inst.Name, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetBasicFieldtoForm("IsProcessResource", inst.IsProcessResource, probe.formStage, formGroup)
		StageSetBasicFieldtoFormWithOptions("Description", inst.Description, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetBasicFieldtoFormWithOptions("SVG", inst.SVG, probe.formStage, formGroup, true, true, 600, true, 300, false)
		StageSetBasicFieldtoForm("IsSVG48x48", inst.IsSVG48x48, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("Resources", &inst.Resources, func() []*process.Resource { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Resource]() }, "process.Resource", formGroup, probe)
		StageSetBasicFieldtoForm("IsResourcesNodeExpanded", inst.IsResourcesNodeExpanded, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("ComputedPrefix", inst.ComputedPrefix, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsExpanded", inst.IsExpanded, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("Processes", &inst.Processes, func() []*process.Process { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Process]() }, "process.Process", formGroup, probe)
		StageSetBasicFieldtoForm("IsProcessesNodeExpanded", inst.IsProcessesNodeExpanded, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.AllocatedProcessShapes {
				if src.ExternalParticipant == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.AllocatedProcessShape", "ExternalParticipant", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.AllocatedResourceShapes {
				if src.ExternalParticipant == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.AllocatedResourceShape", "ExternalParticipant", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.DataFlows {
				if src.StartParticipant == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.DataFlow", "StartParticipant", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.DataFlows {
				if src.EndParticipant == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.DataFlow", "EndParticipant", refNames, formGroup, probe.formStage)
		}

		StageSetAssociationReverseSliceToForm("process.DiagramProcess", "ExternalParticipantWhoseNodeIsExpanded", inst, func() []*process.DiagramProcess { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.DiagramProcess]() }, func(owner *process.DiagramProcess) *[]*process.ExternalParticipant { return &owner.ExternalParticipantWhoseNodeIsExpanded }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("process.DiagramProcess", "ExternalParticipantsWhoseOutDataFlowsNodeIsExpanded", inst, func() []*process.DiagramProcess { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.DiagramProcess]() }, func(owner *process.DiagramProcess) *[]*process.ExternalParticipant { return &owner.ExternalParticipantsWhoseOutDataFlowsNodeIsExpanded }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("process.DiagramProcess", "ExternalParticipantsWhoseInDataFlowsNodeIsExpanded", inst, func() []*process.DiagramProcess { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.DiagramProcess]() }, func(owner *process.DiagramProcess) *[]*process.ExternalParticipant { return &owner.ExternalParticipantsWhoseInDataFlowsNodeIsExpanded }, formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.ExternalParticipantShapes {
				if src.ExternalParticipant == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.ExternalParticipantShape", "ExternalParticipant", refNames, formGroup, probe.formStage)
		}

		StageSetAssociationReverseSliceToForm("process.Library", "ExternalParticipantsWhoseNodeIsExpanded", inst, func() []*process.Library { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Library]() }, func(owner *process.Library) *[]*process.ExternalParticipant { return &owner.ExternalParticipantsWhoseNodeIsExpanded }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("process.Process", "ExternalParticipants", inst, func() []*process.Process { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Process]() }, func(owner *process.Process) *[]*process.ExternalParticipant { return &owner.ExternalParticipants }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("process.Process", "ExternalParticipantWhoseNodeIsExpanded", inst, func() []*process.Process { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Process]() }, func(owner *process.Process) *[]*process.ExternalParticipant { return &owner.ExternalParticipantWhoseNodeIsExpanded }, formGroup, probe)
	case *process.ExternalParticipantShape:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("ExternalParticipant", inst.ExternalParticipant, formGroup, probe.stageOfInterest.ProcessStage.GetInstancesSet[*process.ExternalParticipant](), probe.formStage)
		StageSetBasicFieldtoForm("IsExpanded", inst.IsExpanded, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("X", inst.X, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Y", inst.Y, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Width", inst.Width, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Height", inst.Height, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsHidden", inst.IsHidden, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsPresentationOverridden", inst.IsPresentationOverridden, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Color", inst.Color, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FillOpacity", inst.FillOpacity, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Stroke", inst.Stroke, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeWidth", inst.StrokeWidth, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeOpacity", inst.StrokeOpacity, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeDashArray", inst.StrokeDashArray, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("RX", inst.RX, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontSize", inst.FontSize, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontWeight", inst.FontWeight, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontColor", inst.FontColor, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("TailHeigth", inst.TailHeigth, probe.formStage, formGroup)

		StageSetAssociationReverseSliceToForm("process.DiagramProcess", "ExternalParticipant_Shapes", inst, func() []*process.DiagramProcess { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.DiagramProcess]() }, func(owner *process.DiagramProcess) *[]*process.ExternalParticipantShape { return &owner.ExternalParticipant_Shapes }, formGroup, probe)
	case *process.Library:
		StageSetBasicFieldtoFormWithOptions("Name", inst.Name, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetBasicFieldtoFormWithOptions("Description", inst.Description, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetBasicFieldtoForm("ComputedPrefix", inst.ComputedPrefix, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsExpanded", inst.IsExpanded, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsRootLibrary", inst.IsRootLibrary, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("SubLibraries", &inst.SubLibraries, func() []*process.Library { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Library]() }, "process.Library", formGroup, probe)
		StageSetBasicFieldtoForm("IsSubLibrariesNodeExpanded", inst.IsSubLibrariesNodeExpanded, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("SubLibrariesWhoseNodeIsExpanded", &inst.SubLibrariesWhoseNodeIsExpanded, func() []*process.Library { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Library]() }, "process.Library", formGroup, probe)
		StageSetBasicFieldtoForm("NbPixPerCharacter", inst.NbPixPerCharacter, probe.formStage, formGroup)
		StageSetBasicFieldtoFormWithOptions("LogoSVGFile", inst.LogoSVGFile, probe.formStage, formGroup, false, true, 600, true, 300, false)
		StageSetAssociationSliceToForm("RootProcesses", &inst.RootProcesses, func() []*process.Process { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Process]() }, "process.Process", formGroup, probe)
		StageSetBasicFieldtoForm("IsProcessesNodeExpanded", inst.IsProcessesNodeExpanded, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("ProcesssWhoseNodeIsExpanded", &inst.ProcesssWhoseNodeIsExpanded, func() []*process.Process { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Process]() }, "process.Process", formGroup, probe)
		StageSetAssociationSliceToForm("RootDataFlows", &inst.RootDataFlows, func() []*process.DataFlow { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.DataFlow]() }, "process.DataFlow", formGroup, probe)
		StageSetBasicFieldtoForm("IsDataFlowsNodeExpanded", inst.IsDataFlowsNodeExpanded, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("DataFlowsWhoseNodeIsExpanded", &inst.DataFlowsWhoseNodeIsExpanded, func() []*process.DataFlow { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.DataFlow]() }, "process.DataFlow", formGroup, probe)
		StageSetAssociationSliceToForm("ControlFlowsWhoseNodeIsExpanded", &inst.ControlFlowsWhoseNodeIsExpanded, func() []*process.ControlFlow { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.ControlFlow]() }, "process.ControlFlow", formGroup, probe)
		StageSetAssociationSliceToForm("RootDatas", &inst.RootDatas, func() []*process.Data { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Data]() }, "process.Data", formGroup, probe)
		StageSetBasicFieldtoForm("IsDatasNodeExpanded", inst.IsDatasNodeExpanded, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("DatasWhoseNodeIsExpanded", &inst.DatasWhoseNodeIsExpanded, func() []*process.Data { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Data]() }, "process.Data", formGroup, probe)
		StageSetAssociationSliceToForm("RootDataStores", &inst.RootDataStores, func() []*process.DataStore { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.DataStore]() }, "process.DataStore", formGroup, probe)
		StageSetBasicFieldtoForm("IsDataStoresNodeExpanded", inst.IsDataStoresNodeExpanded, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("DataStoresWhoseNodeIsExpanded", &inst.DataStoresWhoseNodeIsExpanded, func() []*process.DataStore { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.DataStore]() }, "process.DataStore", formGroup, probe)
		StageSetAssociationSliceToForm("RootResources", &inst.RootResources, func() []*process.Resource { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Resource]() }, "process.Resource", formGroup, probe)
		StageSetBasicFieldtoForm("IsResourcesNodeExpanded", inst.IsResourcesNodeExpanded, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("ResourcesWhoseNodeIsExpanded", &inst.ResourcesWhoseNodeIsExpanded, func() []*process.Resource { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Resource]() }, "process.Resource", formGroup, probe)
		StageSetAssociationSliceToForm("ParticipantsWhoseNodeIsExpanded", &inst.ParticipantsWhoseNodeIsExpanded, func() []*process.Participant { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Participant]() }, "process.Participant", formGroup, probe)
		StageSetAssociationSliceToForm("ExternalParticipantsWhoseNodeIsExpanded", &inst.ExternalParticipantsWhoseNodeIsExpanded, func() []*process.ExternalParticipant { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.ExternalParticipant]() }, "process.ExternalParticipant", formGroup, probe)
		StageSetAssociationSliceToForm("RootNotes", &inst.RootNotes, func() []*process.Note { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Note]() }, "process.Note", formGroup, probe)
		StageSetBasicFieldtoForm("IsNotesNodeExpanded", inst.IsNotesNodeExpanded, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("NotesWhoseNodeIsExpanded", &inst.NotesWhoseNodeIsExpanded, func() []*process.Note { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Note]() }, "process.Note", formGroup, probe)
		StageSetBasicFieldtoForm("IsExpandedTmp", inst.IsExpandedTmp, probe.formStage, formGroup)

		StageSetAssociationReverseSliceToForm("process.Library", "SubLibraries", inst, func() []*process.Library { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Library]() }, func(owner *process.Library) *[]*process.Library { return &owner.SubLibraries }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("process.Library", "SubLibrariesWhoseNodeIsExpanded", inst, func() []*process.Library { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Library]() }, func(owner *process.Library) *[]*process.Library { return &owner.SubLibrariesWhoseNodeIsExpanded }, formGroup, probe)
	case *process.Note:
		StageSetBasicFieldtoFormWithOptions("Name", inst.Name, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetBasicFieldtoFormWithOptions("Description", inst.Description, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetBasicFieldtoForm("ComputedPrefix", inst.ComputedPrefix, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsExpanded", inst.IsExpanded, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsTasksNodeExpanded", inst.IsTasksNodeExpanded, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("Tasks", &inst.Tasks, func() []*process.Task { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Task]() }, "process.Task", formGroup, probe)
		StageSetBasicFieldtoForm("IsDataFlowsNodeExpanded", inst.IsDataFlowsNodeExpanded, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("DataFlows", &inst.DataFlows, func() []*process.DataFlow { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.DataFlow]() }, "process.DataFlow", formGroup, probe)
		StageSetBasicFieldtoForm("IsControlFlowsNodeExpanded", inst.IsControlFlowsNodeExpanded, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("ControlFlows", &inst.ControlFlows, func() []*process.ControlFlow { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.ControlFlow]() }, "process.ControlFlow", formGroup, probe)

		StageSetAssociationReverseSliceToForm("process.DiagramProcess", "NotesWhoseNodeIsExpanded", inst, func() []*process.DiagramProcess { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.DiagramProcess]() }, func(owner *process.DiagramProcess) *[]*process.Note { return &owner.NotesWhoseNodeIsExpanded }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("process.Library", "RootNotes", inst, func() []*process.Library { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Library]() }, func(owner *process.Library) *[]*process.Note { return &owner.RootNotes }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("process.Library", "NotesWhoseNodeIsExpanded", inst, func() []*process.Library { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Library]() }, func(owner *process.Library) *[]*process.Note { return &owner.NotesWhoseNodeIsExpanded }, formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.NoteControlFlowShapes {
				if src.Note == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.NoteControlFlowShape", "Note", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.NoteDataFlowShapes {
				if src.Note == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.NoteDataFlowShape", "Note", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.NoteShapes {
				if src.Note == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.NoteShape", "Note", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.NoteTaskShapes {
				if src.Note == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.NoteTaskShape", "Note", refNames, formGroup, probe.formStage)
		}
	case *process.NoteControlFlowShape:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Note", inst.Note, formGroup, probe.stageOfInterest.ProcessStage.GetInstancesSet[*process.Note](), probe.formStage)
		StageSetAssociationFieldToForm("ControlFlow", inst.ControlFlow, formGroup, probe.stageOfInterest.ProcessStage.GetInstancesSet[*process.ControlFlow](), probe.formStage)
		StageSetBasicFieldtoForm("StartRatio", inst.StartRatio, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EndRatio", inst.EndRatio, probe.formStage, formGroup)
		StageSetEnumStringFieldToForm("StartOrientation", inst.StartOrientation, formGroup, probe.formStage)
		StageSetEnumStringFieldToForm("EndOrientation", inst.EndOrientation, formGroup, probe.formStage)
		StageSetBasicFieldtoForm("CornerOffsetRatio", inst.CornerOffsetRatio, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsHidden", inst.IsHidden, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsPresentationOverridden", inst.IsPresentationOverridden, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Stroke", inst.Stroke, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeWidth", inst.StrokeWidth, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeOpacity", inst.StrokeOpacity, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeDashArray", inst.StrokeDashArray, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontSize", inst.FontSize, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontColor", inst.FontColor, probe.formStage, formGroup)

		StageSetAssociationReverseSliceToForm("process.DiagramProcess", "NoteControlFlowShapes", inst, func() []*process.DiagramProcess { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.DiagramProcess]() }, func(owner *process.DiagramProcess) *[]*process.NoteControlFlowShape { return &owner.NoteControlFlowShapes }, formGroup, probe)
	case *process.NoteDataFlowShape:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Note", inst.Note, formGroup, probe.stageOfInterest.ProcessStage.GetInstancesSet[*process.Note](), probe.formStage)
		StageSetAssociationFieldToForm("DataFlow", inst.DataFlow, formGroup, probe.stageOfInterest.ProcessStage.GetInstancesSet[*process.DataFlow](), probe.formStage)
		StageSetBasicFieldtoForm("StartRatio", inst.StartRatio, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EndRatio", inst.EndRatio, probe.formStage, formGroup)
		StageSetEnumStringFieldToForm("StartOrientation", inst.StartOrientation, formGroup, probe.formStage)
		StageSetEnumStringFieldToForm("EndOrientation", inst.EndOrientation, formGroup, probe.formStage)
		StageSetBasicFieldtoForm("CornerOffsetRatio", inst.CornerOffsetRatio, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsHidden", inst.IsHidden, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsPresentationOverridden", inst.IsPresentationOverridden, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Stroke", inst.Stroke, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeWidth", inst.StrokeWidth, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeOpacity", inst.StrokeOpacity, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeDashArray", inst.StrokeDashArray, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontSize", inst.FontSize, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontColor", inst.FontColor, probe.formStage, formGroup)

		StageSetAssociationReverseSliceToForm("process.DiagramProcess", "NoteDataFlowShapes", inst, func() []*process.DiagramProcess { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.DiagramProcess]() }, func(owner *process.DiagramProcess) *[]*process.NoteDataFlowShape { return &owner.NoteDataFlowShapes }, formGroup, probe)
	case *process.NoteShape:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Note", inst.Note, formGroup, probe.stageOfInterest.ProcessStage.GetInstancesSet[*process.Note](), probe.formStage)
		StageSetBasicFieldtoForm("X", inst.X, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Y", inst.Y, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Width", inst.Width, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Height", inst.Height, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsHidden", inst.IsHidden, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsPresentationOverridden", inst.IsPresentationOverridden, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Color", inst.Color, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FillOpacity", inst.FillOpacity, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Stroke", inst.Stroke, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeWidth", inst.StrokeWidth, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeOpacity", inst.StrokeOpacity, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeDashArray", inst.StrokeDashArray, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("RX", inst.RX, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontSize", inst.FontSize, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontWeight", inst.FontWeight, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontColor", inst.FontColor, probe.formStage, formGroup)

		StageSetAssociationReverseSliceToForm("process.DiagramProcess", "Note_Shapes", inst, func() []*process.DiagramProcess { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.DiagramProcess]() }, func(owner *process.DiagramProcess) *[]*process.NoteShape { return &owner.Note_Shapes }, formGroup, probe)
	case *process.NoteTaskShape:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Note", inst.Note, formGroup, probe.stageOfInterest.ProcessStage.GetInstancesSet[*process.Note](), probe.formStage)
		StageSetAssociationFieldToForm("Task", inst.Task, formGroup, probe.stageOfInterest.ProcessStage.GetInstancesSet[*process.Task](), probe.formStage)
		StageSetBasicFieldtoForm("StartRatio", inst.StartRatio, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("EndRatio", inst.EndRatio, probe.formStage, formGroup)
		StageSetEnumStringFieldToForm("StartOrientation", inst.StartOrientation, formGroup, probe.formStage)
		StageSetEnumStringFieldToForm("EndOrientation", inst.EndOrientation, formGroup, probe.formStage)
		StageSetBasicFieldtoForm("CornerOffsetRatio", inst.CornerOffsetRatio, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsHidden", inst.IsHidden, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsPresentationOverridden", inst.IsPresentationOverridden, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Stroke", inst.Stroke, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeWidth", inst.StrokeWidth, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeOpacity", inst.StrokeOpacity, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeDashArray", inst.StrokeDashArray, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontSize", inst.FontSize, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontColor", inst.FontColor, probe.formStage, formGroup)

		StageSetAssociationReverseSliceToForm("process.DiagramProcess", "NoteTaskShapes", inst, func() []*process.DiagramProcess { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.DiagramProcess]() }, func(owner *process.DiagramProcess) *[]*process.NoteTaskShape { return &owner.NoteTaskShapes }, formGroup, probe)
	case *process.Participant:
		StageSetBasicFieldtoFormWithOptions("Name", inst.Name, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetBasicFieldtoForm("IsProcessResource", inst.IsProcessResource, probe.formStage, formGroup)
		StageSetBasicFieldtoFormWithOptions("Description", inst.Description, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetBasicFieldtoFormWithOptions("SVG", inst.SVG, probe.formStage, formGroup, true, true, 600, true, 300, false)
		StageSetBasicFieldtoForm("IsSVG48x48", inst.IsSVG48x48, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("Resources", &inst.Resources, func() []*process.Resource { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Resource]() }, "process.Resource", formGroup, probe)
		StageSetBasicFieldtoForm("IsResourcesNodeExpanded", inst.IsResourcesNodeExpanded, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("ComputedPrefix", inst.ComputedPrefix, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsExpanded", inst.IsExpanded, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsTasksNodeExpanded", inst.IsTasksNodeExpanded, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("Tasks", &inst.Tasks, func() []*process.Task { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Task]() }, "process.Task", formGroup, probe)
		StageSetBasicFieldtoForm("IsControlFlowsNodeExpanded", inst.IsControlFlowsNodeExpanded, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("ControlFlows", &inst.ControlFlows, func() []*process.ControlFlow { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.ControlFlow]() }, "process.ControlFlow", formGroup, probe)
		StageSetAssociationSliceToForm("TaskWhoseOutControlFlowsNodeIsExpanded", &inst.TaskWhoseOutControlFlowsNodeIsExpanded, func() []*process.Task { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Task]() }, "process.Task", formGroup, probe)
		StageSetAssociationSliceToForm("TaskWhoseInControlFlowsNodeIsExpanded", &inst.TaskWhoseInControlFlowsNodeIsExpanded, func() []*process.Task { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Task]() }, "process.Task", formGroup, probe)
		StageSetBasicFieldtoForm("IsDataFlowsNodeExpanded", inst.IsDataFlowsNodeExpanded, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("TaskWhoseOutDataFlowsNodeIsExpanded", &inst.TaskWhoseOutDataFlowsNodeIsExpanded, func() []*process.Task { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Task]() }, "process.Task", formGroup, probe)
		StageSetAssociationSliceToForm("TaskWhoseInDataFlowsNodeIsExpanded", &inst.TaskWhoseInDataFlowsNodeIsExpanded, func() []*process.Task { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Task]() }, "process.Task", formGroup, probe)

		if len(inst.IF_to_allocations) > 0 {
			var names []string
			for _, rawElem := range inst.IF_to_allocations {
				if targetInst, ok := process.GongUnwrapInterface(rawElem); ok {
					names = append(names, targetInst.GetName())
				} else if revName, ok := StageSetUnwrapNamed(rawElem); ok {
					names = append(names, revName)
				}
			}
			if len(names) > 0 {
				div := (&form.FormDiv{Name: "IF_to_allocations"}).Stage(probe.formStage)
				formGroup.FormDivs = append(formGroup.FormDivs, div)
				fld := (&form.FormField{
					Name:       "IF_to_allocations",
					Label:      "IF_to_allocations",
					IsDisabled: true,
					FormFieldString: (&form.FormFieldString{
						Name:  "IF_to_allocations",
						Value: strings.Join(names, ", "),
					}).Stage(probe.formStage),
				}).Stage(probe.formStage)
				div.FormFields = append(div.FormFields, fld)
			}
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessParticipantShapes {
				if src.Participant == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.ProcessParticipantShape", "Participant", refNames, formGroup, probe.formStage)
		}

		StageSetAssociationReverseSliceToForm("models.ResourceAllocation", "ProcessParticipants", inst, func() []*models.ResourceAllocation { return probe.stageOfInterest.GetInstancesByOrder[*models.ResourceAllocation]() }, func(owner *models.ResourceAllocation) *[]*process.Participant { return &owner.ProcessParticipants }, formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.AllocatedResourceShapes {
				if src.Participant == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.AllocatedResourceShape", "Participant", refNames, formGroup, probe.formStage)
		}

		StageSetAssociationReverseSliceToForm("process.DiagramProcess", "ParticipantWhoseNodeIsExpanded", inst, func() []*process.DiagramProcess { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.DiagramProcess]() }, func(owner *process.DiagramProcess) *[]*process.Participant { return &owner.ParticipantWhoseNodeIsExpanded }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("process.Library", "ParticipantsWhoseNodeIsExpanded", inst, func() []*process.Library { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Library]() }, func(owner *process.Library) *[]*process.Participant { return &owner.ParticipantsWhoseNodeIsExpanded }, formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.ParticipantShapes {
				if src.Participant == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.ParticipantShape", "Participant", refNames, formGroup, probe.formStage)
		}

		StageSetAssociationReverseSliceToForm("process.Process", "Participants", inst, func() []*process.Process { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Process]() }, func(owner *process.Process) *[]*process.Participant { return &owner.Participants }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("process.Process", "ParticipantWhoseNodeIsExpanded", inst, func() []*process.Process { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Process]() }, func(owner *process.Process) *[]*process.Participant { return &owner.ParticipantWhoseNodeIsExpanded }, formGroup, probe)
	case *process.ParticipantShape:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Participant", inst.Participant, formGroup, probe.stageOfInterest.ProcessStage.GetInstancesSet[*process.Participant](), probe.formStage)
		StageSetBasicFieldtoForm("IsExpanded", inst.IsExpanded, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("X", inst.X, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Y", inst.Y, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Width", inst.Width, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Height", inst.Height, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsHidden", inst.IsHidden, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsPresentationOverridden", inst.IsPresentationOverridden, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Color", inst.Color, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FillOpacity", inst.FillOpacity, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Stroke", inst.Stroke, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeWidth", inst.StrokeWidth, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeOpacity", inst.StrokeOpacity, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeDashArray", inst.StrokeDashArray, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("RX", inst.RX, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontSize", inst.FontSize, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontWeight", inst.FontWeight, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontColor", inst.FontColor, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("WidthWeight", inst.WidthWeight, probe.formStage, formGroup)

		StageSetAssociationReverseSliceToForm("process.DiagramProcess", "Participant_Shapes", inst, func() []*process.DiagramProcess { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.DiagramProcess]() }, func(owner *process.DiagramProcess) *[]*process.ParticipantShape { return &owner.Participant_Shapes }, formGroup, probe)
	case *process.Process:
		StageSetBasicFieldtoFormWithOptions("Name", inst.Name, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetBasicFieldtoFormWithOptions("Description", inst.Description, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetBasicFieldtoForm("ComputedPrefix", inst.ComputedPrefix, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsExpanded", inst.IsExpanded, probe.formStage, formGroup)
		StageSetBasicFieldtoFormWithOptions("SVG", inst.SVG, probe.formStage, formGroup, true, true, 600, true, 300, false)
		StageSetBasicFieldtoForm("IsSVG48x48", inst.IsSVG48x48, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("DiagramProcesss", &inst.DiagramProcesss, func() []*process.DiagramProcess { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.DiagramProcess]() }, "process.DiagramProcess", formGroup, probe)
		StageSetAssociationSliceToForm("DiagramProcessWhoseNodeIsExpanded", &inst.DiagramProcessWhoseNodeIsExpanded, func() []*process.DiagramProcess { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.DiagramProcess]() }, "process.DiagramProcess", formGroup, probe)
		StageSetBasicFieldtoForm("IsSubProcessNodeExpanded", inst.IsSubProcessNodeExpanded, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("SubProcesses", &inst.SubProcesses, func() []*process.Process { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Process]() }, "process.Process", formGroup, probe)
		StageSetAssociationSliceToForm("Participants", &inst.Participants, func() []*process.Participant { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Participant]() }, "process.Participant", formGroup, probe)
		StageSetAssociationSliceToForm("ParticipantWhoseNodeIsExpanded", &inst.ParticipantWhoseNodeIsExpanded, func() []*process.Participant { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Participant]() }, "process.Participant", formGroup, probe)
		StageSetAssociationSliceToForm("DataFlows", &inst.DataFlows, func() []*process.DataFlow { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.DataFlow]() }, "process.DataFlow", formGroup, probe)
		StageSetBasicFieldtoForm("IsDataFlowsNodeExpanded", inst.IsDataFlowsNodeExpanded, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("ExternalParticipants", &inst.ExternalParticipants, func() []*process.ExternalParticipant { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.ExternalParticipant]() }, "process.ExternalParticipant", formGroup, probe)
		StageSetAssociationSliceToForm("ExternalParticipantWhoseNodeIsExpanded", &inst.ExternalParticipantWhoseNodeIsExpanded, func() []*process.ExternalParticipant { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.ExternalParticipant]() }, "process.ExternalParticipant", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.AllocatedProcessShapes {
				if src.Process == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.AllocatedProcessShape", "Process", refNames, formGroup, probe.formStage)
		}

		StageSetAssociationReverseSliceToForm("process.DiagramProcess", "ProcesssWhoseNodeIsExpanded", inst, func() []*process.DiagramProcess { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.DiagramProcess]() }, func(owner *process.DiagramProcess) *[]*process.Process { return &owner.ProcesssWhoseNodeIsExpanded }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("process.DiagramProcess", "AllocatedProcessesWhoseNodeIsExpanded", inst, func() []*process.DiagramProcess { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.DiagramProcess]() }, func(owner *process.DiagramProcess) *[]*process.Process { return &owner.AllocatedProcessesWhoseNodeIsExpanded }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("process.ExternalParticipant", "Processes", inst, func() []*process.ExternalParticipant { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.ExternalParticipant]() }, func(owner *process.ExternalParticipant) *[]*process.Process { return &owner.Processes }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("process.Library", "RootProcesses", inst, func() []*process.Library { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Library]() }, func(owner *process.Library) *[]*process.Process { return &owner.RootProcesses }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("process.Library", "ProcesssWhoseNodeIsExpanded", inst, func() []*process.Library { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Library]() }, func(owner *process.Library) *[]*process.Process { return &owner.ProcesssWhoseNodeIsExpanded }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("process.Process", "SubProcesses", inst, func() []*process.Process { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Process]() }, func(owner *process.Process) *[]*process.Process { return &owner.SubProcesses }, formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.ProcessShapes {
				if src.Process == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.ProcessShape", "Process", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.Tasks {
				if src.Type == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.Task", "Type", refNames, formGroup, probe.formStage)
		}
	case *process.ProcessShape:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Process", inst.Process, formGroup, probe.stageOfInterest.ProcessStage.GetInstancesSet[*process.Process](), probe.formStage)
		StageSetBasicFieldtoForm("IsExpanded", inst.IsExpanded, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("X", inst.X, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Y", inst.Y, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Width", inst.Width, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Height", inst.Height, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsHidden", inst.IsHidden, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsPresentationOverridden", inst.IsPresentationOverridden, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Color", inst.Color, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FillOpacity", inst.FillOpacity, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Stroke", inst.Stroke, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeWidth", inst.StrokeWidth, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeOpacity", inst.StrokeOpacity, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeDashArray", inst.StrokeDashArray, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("RX", inst.RX, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontSize", inst.FontSize, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontWeight", inst.FontWeight, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontColor", inst.FontColor, probe.formStage, formGroup)

		StageSetAssociationReverseSliceToForm("process.DiagramProcess", "Process_Shapes", inst, func() []*process.DiagramProcess { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.DiagramProcess]() }, func(owner *process.DiagramProcess) *[]*process.ProcessShape { return &owner.Process_Shapes }, formGroup, probe)
	case *process.Resource:
		StageSetBasicFieldtoFormWithOptions("Name", inst.Name, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetBasicFieldtoForm("Acronym", inst.Acronym, probe.formStage, formGroup)
		StageSetBasicFieldtoFormWithOptions("Description", inst.Description, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetAssociationSliceToForm("SubResources", &inst.SubResources, func() []*process.Resource { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Resource]() }, "process.Resource", formGroup, probe)
		StageSetBasicFieldtoForm("IsSubResourcesNodeExpanded", inst.IsSubResourcesNodeExpanded, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("ComputedPrefix", inst.ComputedPrefix, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsExpanded", inst.IsExpanded, probe.formStage, formGroup)
		StageSetBasicFieldtoFormWithOptions("SVG", inst.SVG, probe.formStage, formGroup, true, true, 600, true, 300, false)
		StageSetBasicFieldtoForm("IsSVG48x48", inst.IsSVG48x48, probe.formStage, formGroup)

		if len(inst.IF_to_allocations) > 0 {
			var names []string
			for _, rawElem := range inst.IF_to_allocations {
				if targetInst, ok := process.GongUnwrapInterface(rawElem); ok {
					names = append(names, targetInst.GetName())
				} else if revName, ok := StageSetUnwrapNamed(rawElem); ok {
					names = append(names, revName)
				}
			}
			if len(names) > 0 {
				div := (&form.FormDiv{Name: "IF_to_allocations"}).Stage(probe.formStage)
				formGroup.FormDivs = append(formGroup.FormDivs, div)
				fld := (&form.FormField{
					Name:       "IF_to_allocations",
					Label:      "IF_to_allocations",
					IsDisabled: true,
					FormFieldString: (&form.FormFieldString{
						Name:  "IF_to_allocations",
						Value: strings.Join(names, ", "),
					}).Stage(probe.formStage),
				}).Stage(probe.formStage)
				div.FormFields = append(div.FormFields, fld)
			}
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessResourceShapes {
				if src.Resource == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.ProcessResourceShape", "Resource", refNames, formGroup, probe.formStage)
		}

		StageSetAssociationReverseSliceToForm("models.ResourceAllocation", "ProcessResources", inst, func() []*models.ResourceAllocation { return probe.stageOfInterest.GetInstancesByOrder[*models.ResourceAllocation]() }, func(owner *models.ResourceAllocation) *[]*process.Resource { return &owner.ProcessResources }, formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.AllocatedResourceShapes {
				if src.Resource == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.AllocatedResourceShape", "Resource", refNames, formGroup, probe.formStage)
		}

		StageSetAssociationReverseSliceToForm("process.DiagramProcess", "AllocatedResourcesWhoseNodeIsExpanded", inst, func() []*process.DiagramProcess { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.DiagramProcess]() }, func(owner *process.DiagramProcess) *[]*process.Resource { return &owner.AllocatedResourcesWhoseNodeIsExpanded }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("process.ExternalParticipant", "Resources", inst, func() []*process.ExternalParticipant { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.ExternalParticipant]() }, func(owner *process.ExternalParticipant) *[]*process.Resource { return &owner.Resources }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("process.Library", "RootResources", inst, func() []*process.Library { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Library]() }, func(owner *process.Library) *[]*process.Resource { return &owner.RootResources }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("process.Library", "ResourcesWhoseNodeIsExpanded", inst, func() []*process.Library { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Library]() }, func(owner *process.Library) *[]*process.Resource { return &owner.ResourcesWhoseNodeIsExpanded }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("process.Participant", "Resources", inst, func() []*process.Participant { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Participant]() }, func(owner *process.Participant) *[]*process.Resource { return &owner.Resources }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("process.Resource", "SubResources", inst, func() []*process.Resource { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Resource]() }, func(owner *process.Resource) *[]*process.Resource { return &owner.SubResources }, formGroup, probe)
	case *process.Task:
		StageSetBasicFieldtoFormWithOptions("Name", inst.Name, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetBasicFieldtoFormWithOptions("Description", inst.Description, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetBasicFieldtoForm("ComputedPrefix", inst.ComputedPrefix, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsExpanded", inst.IsExpanded, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsStartTask", inst.IsStartTask, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsEndTask", inst.IsEndTask, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsForkJoin", inst.IsForkJoin, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsDecisionNode", inst.IsDecisionNode, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Type", inst.Type, formGroup, probe.stageOfInterest.ProcessStage.GetInstancesSet[*process.Process](), probe.formStage)
		StageSetBasicFieldtoForm("IsTaskNameNotProcessName", inst.IsTaskNameNotProcessName, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.ControlFlows {
				if src.Start == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.ControlFlow", "Start", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.ControlFlows {
				if src.End == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.ControlFlow", "End", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.DataFlows {
				if src.StartTask == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.DataFlow", "StartTask", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.DataFlows {
				if src.EndTask == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.DataFlow", "EndTask", refNames, formGroup, probe.formStage)
		}

		StageSetAssociationReverseSliceToForm("process.DiagramProcess", "TasksWhoseNodeIsExpanded", inst, func() []*process.DiagramProcess { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.DiagramProcess]() }, func(owner *process.DiagramProcess) *[]*process.Task { return &owner.TasksWhoseNodeIsExpanded }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("process.Note", "Tasks", inst, func() []*process.Note { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Note]() }, func(owner *process.Note) *[]*process.Task { return &owner.Tasks }, formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.NoteTaskShapes {
				if src.Task == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.NoteTaskShape", "Task", refNames, formGroup, probe.formStage)
		}

		StageSetAssociationReverseSliceToForm("process.Participant", "Tasks", inst, func() []*process.Participant { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Participant]() }, func(owner *process.Participant) *[]*process.Task { return &owner.Tasks }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("process.Participant", "TaskWhoseOutControlFlowsNodeIsExpanded", inst, func() []*process.Participant { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Participant]() }, func(owner *process.Participant) *[]*process.Task { return &owner.TaskWhoseOutControlFlowsNodeIsExpanded }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("process.Participant", "TaskWhoseInControlFlowsNodeIsExpanded", inst, func() []*process.Participant { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Participant]() }, func(owner *process.Participant) *[]*process.Task { return &owner.TaskWhoseInControlFlowsNodeIsExpanded }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("process.Participant", "TaskWhoseOutDataFlowsNodeIsExpanded", inst, func() []*process.Participant { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Participant]() }, func(owner *process.Participant) *[]*process.Task { return &owner.TaskWhoseOutDataFlowsNodeIsExpanded }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("process.Participant", "TaskWhoseInDataFlowsNodeIsExpanded", inst, func() []*process.Participant { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Participant]() }, func(owner *process.Participant) *[]*process.Task { return &owner.TaskWhoseInDataFlowsNodeIsExpanded }, formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.TaskShapes {
				if src.Task == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.TaskShape", "Task", refNames, formGroup, probe.formStage)
		}
	case *process.TaskShape:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Task", inst.Task, formGroup, probe.stageOfInterest.ProcessStage.GetInstancesSet[*process.Task](), probe.formStage)
		StageSetBasicFieldtoForm("IsExpanded", inst.IsExpanded, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsVertical", inst.IsVertical, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsNameDisplayed", inst.IsNameDisplayed, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("X", inst.X, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Y", inst.Y, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Width", inst.Width, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Height", inst.Height, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsHidden", inst.IsHidden, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsPresentationOverridden", inst.IsPresentationOverridden, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Color", inst.Color, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FillOpacity", inst.FillOpacity, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Stroke", inst.Stroke, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeWidth", inst.StrokeWidth, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeOpacity", inst.StrokeOpacity, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("StrokeDashArray", inst.StrokeDashArray, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("RX", inst.RX, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontSize", inst.FontSize, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontWeight", inst.FontWeight, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("FontColor", inst.FontColor, probe.formStage, formGroup)

		StageSetAssociationReverseSliceToForm("process.DiagramProcess", "Task_Shapes", inst, func() []*process.DiagramProcess { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.DiagramProcess]() }, func(owner *process.DiagramProcess) *[]*process.TaskShape { return &owner.Task_Shapes }, formGroup, probe)
	default:
		_ = inst
	}
}
