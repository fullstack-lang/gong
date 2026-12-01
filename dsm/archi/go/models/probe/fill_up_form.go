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
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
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

		{
			var refNames []string
			for src := range probe.stageOfInterest.DiagramArchis {
				for _, target := range src.DataCorrespondences {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.DiagramArchi", "DataCorrespondences", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.Librarys {
				for _, target := range src.DataCorrespondences {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.Library", "DataCorrespondences", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.Librarys {
				for _, target := range src.DataCorrespondencesWhoseNodeIsExpanded {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.Library", "DataCorrespondencesWhoseNodeIsExpanded", refNames, formGroup, probe.formStage)
		}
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

		{
			var refNames []string
			for src := range probe.stageOfInterest.DiagramArchis {
				for _, target := range src.DataCorrespondence_Shapes {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.DiagramArchi", "DataCorrespondence_Shapes", refNames, formGroup, probe.formStage)
		}
	case *models.DiagramArchi:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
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
		StageSetBasicFieldtoForm("IsResourceAllocationsNodeExpanded", inst.IsResourceAllocationsNodeExpanded, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsDataCorrespondencesNodeExpanded", inst.IsDataCorrespondencesNodeExpanded, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.Librarys {
				for _, target := range src.Diagrams {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.Library", "Diagrams", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.Librarys {
				for _, target := range src.DiagramsWhoseNodeIsExpanded {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.Library", "DiagramsWhoseNodeIsExpanded", refNames, formGroup, probe.formStage)
		}
	case *models.Library:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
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

		{
			var refNames []string
			for src := range probe.stageOfInterest.Librarys {
				for _, target := range src.SubLibraries {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.Library", "SubLibraries", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.Librarys {
				for _, target := range src.SubLibrariesWhoseNodeIsExpanded {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.Library", "SubLibrariesWhoseNodeIsExpanded", refNames, formGroup, probe.formStage)
		}
	case *models.ResourceAllocation:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetEnumStringFieldToForm("Role", inst.Role, formGroup, probe.formStage)
		StageSetBasicFieldtoFormWithOptions("Rationale", inst.Rationale, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetAssociationSliceToForm("ProcessParticipants", &inst.ProcessParticipants, func() []*process.Participant { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Participant]() }, "process.Participant", formGroup, probe)
		StageSetAssociationSliceToForm("ProcessResources", &inst.ProcessResources, func() []*process.Resource { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Resource]() }, "process.Resource", formGroup, probe)
		StageSetAssociationSliceToForm("StructureSystems", &inst.StructureSystems, func() []*structure.System { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.System]() }, "structure.System", formGroup, probe)
		StageSetAssociationSliceToForm("StructureParts", &inst.StructureParts, func() []*structure.Part { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Part]() }, "structure.Part", formGroup, probe)
		StageSetBasicFieldtoForm("ComputedPrefix", inst.ComputedPrefix, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsExpanded", inst.IsExpanded, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.DiagramArchis {
				for _, target := range src.ResourceAllocations {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.DiagramArchi", "ResourceAllocations", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.Librarys {
				for _, target := range src.ResourceAllocations {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.Library", "ResourceAllocations", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.Librarys {
				for _, target := range src.ResourceAllocationsWhoseNodeIsExpanded {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.Library", "ResourceAllocationsWhoseNodeIsExpanded", refNames, formGroup, probe.formStage)
		}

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

		{
			var refNames []string
			for src := range probe.stageOfInterest.DiagramArchis {
				for _, target := range src.ResourceAllocation_Shapes {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.DiagramArchi", "ResourceAllocation_Shapes", refNames, formGroup, probe.formStage)
		}
	case *structure.AllocatedResourceShape:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Part", inst.Part, formGroup, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.Part](), probe.formStage)
		StageSetAssociationFieldToForm("Resource", inst.Resource, formGroup, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.Resource](), probe.formStage)

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.DiagramStructures {
				for _, target := range src.AllocatedResourceShapes {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.DiagramStructure", "AllocatedResourceShapes", refNames, formGroup, probe.formStage)
		}
	case *structure.AllocatedSystemShape:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Part", inst.Part, formGroup, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.Part](), probe.formStage)
		StageSetAssociationFieldToForm("System", inst.System, formGroup, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.System](), probe.formStage)

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.DiagramStructures {
				for _, target := range src.AllocatedSystemShapes {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.DiagramStructure", "AllocatedSystemShapes", refNames, formGroup, probe.formStage)
		}
	case *structure.ControlFlow:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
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

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.DiagramStructures {
				for _, target := range src.ControlFlowsWhoseNodeIsExpanded {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.DiagramStructure", "ControlFlowsWhoseNodeIsExpanded", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.Parts {
				for _, target := range src.ControlFlows {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.Part", "ControlFlows", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.PartShapes {
				for _, target := range src.ControlFlowsWhoseNodeIsExpanded {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.PartShape", "ControlFlowsWhoseNodeIsExpanded", refNames, formGroup, probe.formStage)
		}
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

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.DiagramStructures {
				for _, target := range src.ControlFlow_Shapes {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.DiagramStructure", "ControlFlow_Shapes", refNames, formGroup, probe.formStage)
		}
	case *structure.ControlPointShape:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("X_Relative", inst.X_Relative, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Y_Relative", inst.Y_Relative, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsStartShapeTheClosestShape", inst.IsStartShapeTheClosestShape, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.DataFlowShapes {
				for _, target := range src.ControlPointShapes {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.DataFlowShape", "ControlPointShapes", refNames, formGroup, probe.formStage)
		}
	case *structure.Data:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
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

		{
			var refNames []string
			for src := range probe.stageOfInterest.DataCorrespondences {
				for _, target := range src.StructureDatas {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.DataCorrespondence", "StructureDatas", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.Datas {
				for _, target := range src.SubDatas {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.Data", "SubDatas", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.DataFlows {
				for _, target := range src.Datas {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.DataFlow", "Datas", refNames, formGroup, probe.formStage)
		}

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

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.DiagramStructures {
				for _, target := range src.DatasWhoseNodeIsExpanded {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.DiagramStructure", "DatasWhoseNodeIsExpanded", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.Librarys {
				for _, target := range src.RootDatas {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.Library", "RootDatas", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.Librarys {
				for _, target := range src.DatasWhoseNodeIsExpanded {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.Library", "DatasWhoseNodeIsExpanded", refNames, formGroup, probe.formStage)
		}
	case *structure.DataFlow:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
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

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.DiagramStructures {
				for _, target := range src.DataFlowsWhoseNodeIsExpanded {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.DiagramStructure", "DataFlowsWhoseNodeIsExpanded", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.DiagramStructures {
				for _, target := range src.DataFlowsWhoseDataNodeIsExpanded {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.DiagramStructure", "DataFlowsWhoseDataNodeIsExpanded", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.DiagramStructures {
				for _, target := range src.DataFlowsWhoseProtocolNodeIsExpanded {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.DiagramStructure", "DataFlowsWhoseProtocolNodeIsExpanded", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.Librarys {
				for _, target := range src.RootDataFlows {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.Library", "RootDataFlows", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.Librarys {
				for _, target := range src.DataFlowsWhoseNodeIsExpanded {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.Library", "DataFlowsWhoseNodeIsExpanded", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.Notes {
				for _, target := range src.DataFlows {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.Note", "DataFlows", refNames, formGroup, probe.formStage)
		}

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

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.PartShapes {
				for _, target := range src.DataFlowsWhoseNodeIsExpanded {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.PartShape", "DataFlowsWhoseNodeIsExpanded", refNames, formGroup, probe.formStage)
		}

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

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.Systems {
				for _, target := range src.DataFlows {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.System", "DataFlows", refNames, formGroup, probe.formStage)
		}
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

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.DiagramStructures {
				for _, target := range src.DataFlow_Shapes {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.DiagramStructure", "DataFlow_Shapes", refNames, formGroup, probe.formStage)
		}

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

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.DiagramStructures {
				for _, target := range src.Data_Shapes {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.DiagramStructure", "Data_Shapes", refNames, formGroup, probe.formStage)
		}
	case *structure.DiagramLayerState:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("DiagramStructure", inst.DiagramStructure, formGroup, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.DiagramStructure](), probe.formStage)
		StageSetAssociationFieldToForm("LayerDefinition", inst.LayerDefinition, formGroup, probe.stageOfInterest.StructureStage.GetInstancesSet[*structure.LayerDefinition](), probe.formStage)
	case *structure.DiagramStructure:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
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

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.Systems {
				for _, target := range src.DiagramStructures {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.System", "DiagramStructures", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.Systems {
				for _, target := range src.DiagramStructureWhoseNodeIsExpanded {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.System", "DiagramStructureWhoseNodeIsExpanded", refNames, formGroup, probe.formStage)
		}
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

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.DiagramStructures {
				for _, target := range src.ExternalPart_Shapes {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.DiagramStructure", "ExternalPart_Shapes", refNames, formGroup, probe.formStage)
		}
	case *structure.LayerDefinition:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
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
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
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

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.Librarys {
				for _, target := range src.SubLibraries {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.Library", "SubLibraries", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.Librarys {
				for _, target := range src.SubLibrariesWhoseNodeIsExpanded {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.Library", "SubLibrariesWhoseNodeIsExpanded", refNames, formGroup, probe.formStage)
		}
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

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.DiagramStructures {
				for _, target := range src.NotesWhoseNodeIsExpanded {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.DiagramStructure", "NotesWhoseNodeIsExpanded", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.Librarys {
				for _, target := range src.RootNotes {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.Library", "RootNotes", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.Librarys {
				for _, target := range src.NotesWhoseNodeIsExpanded {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.Library", "NotesWhoseNodeIsExpanded", refNames, formGroup, probe.formStage)
		}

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

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.DiagramStructures {
				for _, target := range src.NoteDataFlowShapes {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.DiagramStructure", "NoteDataFlowShapes", refNames, formGroup, probe.formStage)
		}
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

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.DiagramStructures {
				for _, target := range src.NotePartShapes {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.DiagramStructure", "NotePartShapes", refNames, formGroup, probe.formStage)
		}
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

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.DiagramStructures {
				for _, target := range src.NotePortShapes {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.DiagramStructure", "NotePortShapes", refNames, formGroup, probe.formStage)
		}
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

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.DiagramStructures {
				for _, target := range src.Note_Shapes {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.DiagramStructure", "Note_Shapes", refNames, formGroup, probe.formStage)
		}
	case *structure.Part:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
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

		{
			var refNames []string
			for src := range probe.stageOfInterest.ResourceAllocations {
				for _, target := range src.StructureParts {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.ResourceAllocation", "StructureParts", refNames, formGroup, probe.formStage)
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

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.DiagramStructures {
				for _, target := range src.PartWhoseNodeIsExpanded {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.DiagramStructure", "PartWhoseNodeIsExpanded", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.DiagramStructures {
				for _, target := range src.ExternalPartWhoseNodeIsExpanded {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.DiagramStructure", "ExternalPartWhoseNodeIsExpanded", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.DiagramStructures {
				for _, target := range src.ExternalPartsWhoseOutDataFlowsNodeIsExpanded {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.DiagramStructure", "ExternalPartsWhoseOutDataFlowsNodeIsExpanded", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.DiagramStructures {
				for _, target := range src.ExternalPartsWhoseInDataFlowsNodeIsExpanded {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.DiagramStructure", "ExternalPartsWhoseInDataFlowsNodeIsExpanded", refNames, formGroup, probe.formStage)
		}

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

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.Librarys {
				for _, target := range src.PartsWhoseNodeIsExpanded {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.Library", "PartsWhoseNodeIsExpanded", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.Notes {
				for _, target := range src.Parts {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.Note", "Parts", refNames, formGroup, probe.formStage)
		}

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

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.PartShapes {
				for _, target := range src.SubPartsWhoseNodeIsExpanded {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.PartShape", "SubPartsWhoseNodeIsExpanded", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.SemanticTags {
				for _, target := range src.Parts {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.SemanticTag", "Parts", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.Systems {
				for _, target := range src.Parts {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.System", "Parts", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.Systems {
				for _, target := range src.PartWhoseNodeIsExpanded {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.System", "PartWhoseNodeIsExpanded", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.Systems {
				for _, target := range src.ExternalParts {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.System", "ExternalParts", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.Systems {
				for _, target := range src.ExternalPartWhoseNodeIsExpanded {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.System", "ExternalPartWhoseNodeIsExpanded", refNames, formGroup, probe.formStage)
		}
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

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.Parts {
				for _, target := range src.PartAnchoredPath {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.Part", "PartAnchoredPath", refNames, formGroup, probe.formStage)
		}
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

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.DiagramStructures {
				for _, target := range src.Part_Shapes {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.DiagramStructure", "Part_Shapes", refNames, formGroup, probe.formStage)
		}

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
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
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

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.DiagramStructures {
				for _, target := range src.PortsWhoseNodeIsExpanded {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.DiagramStructure", "PortsWhoseNodeIsExpanded", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.Notes {
				for _, target := range src.Ports {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.Note", "Ports", refNames, formGroup, probe.formStage)
		}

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

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.Parts {
				for _, target := range src.Ports {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.Part", "Ports", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.Parts {
				for _, target := range src.PortWhoseOutControlFlowsNodeIsExpanded {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.Part", "PortWhoseOutControlFlowsNodeIsExpanded", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.Parts {
				for _, target := range src.PortWhoseInControlFlowsNodeIsExpanded {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.Part", "PortWhoseInControlFlowsNodeIsExpanded", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.Parts {
				for _, target := range src.PortWhoseOutDataFlowsNodeIsExpanded {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.Part", "PortWhoseOutDataFlowsNodeIsExpanded", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.Parts {
				for _, target := range src.PortWhoseInDataFlowsNodeIsExpanded {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.Part", "PortWhoseInDataFlowsNodeIsExpanded", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.PartShapes {
				for _, target := range src.PortsWhoseNodeIsExpanded {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.PartShape", "PortsWhoseNodeIsExpanded", refNames, formGroup, probe.formStage)
		}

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

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.DiagramStructures {
				for _, target := range src.Port_Shapes {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.DiagramStructure", "Port_Shapes", refNames, formGroup, probe.formStage)
		}
	case *structure.Protocol:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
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

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.Librarys {
				for _, target := range src.RootProtocols {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.Library", "RootProtocols", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.Librarys {
				for _, target := range src.ProtocolsWhoseNodeIsExpanded {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.Library", "ProtocolsWhoseNodeIsExpanded", refNames, formGroup, probe.formStage)
		}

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
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Acronym", inst.Acronym, probe.formStage, formGroup)
		StageSetBasicFieldtoFormWithOptions("Description", inst.Description, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetBasicFieldtoForm("ComputedPrefix", inst.ComputedPrefix, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsExpanded", inst.IsExpanded, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.Librarys {
				for _, target := range src.RootProtocolLayers {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.Library", "RootProtocolLayers", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.Librarys {
				for _, target := range src.ProtocolLayersWhoseNodeIsExpanded {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.Library", "ProtocolLayersWhoseNodeIsExpanded", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.Protocols {
				for _, target := range src.ProtocolLayers {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.Protocol", "ProtocolLayers", refNames, formGroup, probe.formStage)
		}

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

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.DiagramStructures {
				for _, target := range src.ProtocolLayer_Shapes {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.DiagramStructure", "ProtocolLayer_Shapes", refNames, formGroup, probe.formStage)
		}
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

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.DiagramStructures {
				for _, target := range src.Protocol_Shapes {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.DiagramStructure", "Protocol_Shapes", refNames, formGroup, probe.formStage)
		}
	case *structure.Resource:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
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

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.DiagramStructures {
				for _, target := range src.AllocatedResourcesWhoseNodeIsExpanded {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.DiagramStructure", "AllocatedResourcesWhoseNodeIsExpanded", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.Librarys {
				for _, target := range src.RootResources {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.Library", "RootResources", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.Librarys {
				for _, target := range src.ResourcesWhoseNodeIsExpanded {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.Library", "ResourcesWhoseNodeIsExpanded", refNames, formGroup, probe.formStage)
		}
	case *structure.SemanticTag:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("Parts", &inst.Parts, func() []*structure.Part { return probe.stageOfInterest.StructureStage.GetInstancesByOrder[*structure.Part]() }, "structure.Part", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.LayerDefinitions {
				for _, target := range src.Query {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.LayerDefinition", "Query", refNames, formGroup, probe.formStage)
		}
	case *structure.System:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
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

		{
			var refNames []string
			for src := range probe.stageOfInterest.ResourceAllocations {
				for _, target := range src.StructureSystems {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.ResourceAllocation", "StructureSystems", refNames, formGroup, probe.formStage)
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

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.DiagramStructures {
				for _, target := range src.SystemsWhoseNodeIsExpanded {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.DiagramStructure", "SystemsWhoseNodeIsExpanded", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.DiagramStructures {
				for _, target := range src.AllocatedSystemesWhoseNodeIsExpanded {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.DiagramStructure", "AllocatedSystemesWhoseNodeIsExpanded", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.Librarys {
				for _, target := range src.RootSystemes {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.Library", "RootSystemes", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.Librarys {
				for _, target := range src.SystemsWhoseNodeIsExpanded {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.Library", "SystemsWhoseNodeIsExpanded", refNames, formGroup, probe.formStage)
		}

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

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.Systems {
				for _, target := range src.SubSystemes {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.System", "SubSystemes", refNames, formGroup, probe.formStage)
		}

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

		{
			var refNames []string
			for src := range probe.stageOfInterest.StructureStage.DiagramStructures {
				for _, target := range src.System_Shapes {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("structure.DiagramStructure", "System_Shapes", refNames, formGroup, probe.formStage)
		}
	case *process.AllocatedProcessShape:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("ExternalParticipant", inst.ExternalParticipant, formGroup, probe.stageOfInterest.ProcessStage.GetInstancesSet[*process.ExternalParticipant](), probe.formStage)
		StageSetAssociationFieldToForm("Process", inst.Process, formGroup, probe.stageOfInterest.ProcessStage.GetInstancesSet[*process.Process](), probe.formStage)

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.DiagramProcesss {
				for _, target := range src.AllocatedProcessShapes {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.DiagramProcess", "AllocatedProcessShapes", refNames, formGroup, probe.formStage)
		}
	case *process.AllocatedResourceShape:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Participant", inst.Participant, formGroup, probe.stageOfInterest.ProcessStage.GetInstancesSet[*process.Participant](), probe.formStage)
		StageSetAssociationFieldToForm("ExternalParticipant", inst.ExternalParticipant, formGroup, probe.stageOfInterest.ProcessStage.GetInstancesSet[*process.ExternalParticipant](), probe.formStage)
		StageSetAssociationFieldToForm("Resource", inst.Resource, formGroup, probe.stageOfInterest.ProcessStage.GetInstancesSet[*process.Resource](), probe.formStage)

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.DiagramProcesss {
				for _, target := range src.AllocatedResourceShapes {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.DiagramProcess", "AllocatedResourceShapes", refNames, formGroup, probe.formStage)
		}
	case *process.ControlFlow:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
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

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.DiagramProcesss {
				for _, target := range src.ControlFlowsWhoseNodeIsExpanded {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.DiagramProcess", "ControlFlowsWhoseNodeIsExpanded", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.DiagramProcesss {
				for _, target := range src.ControlFlowsWhoseDataNodeIsExpanded {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.DiagramProcess", "ControlFlowsWhoseDataNodeIsExpanded", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.Librarys {
				for _, target := range src.ControlFlowsWhoseNodeIsExpanded {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.Library", "ControlFlowsWhoseNodeIsExpanded", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.Notes {
				for _, target := range src.ControlFlows {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.Note", "ControlFlows", refNames, formGroup, probe.formStage)
		}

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

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.Participants {
				for _, target := range src.ControlFlows {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.Participant", "ControlFlows", refNames, formGroup, probe.formStage)
		}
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

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.DiagramProcesss {
				for _, target := range src.ControlFlow_Shapes {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.DiagramProcess", "ControlFlow_Shapes", refNames, formGroup, probe.formStage)
		}
	case *process.Data:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Acronym", inst.Acronym, probe.formStage, formGroup)
		StageSetBasicFieldtoFormWithOptions("Description", inst.Description, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetAssociationSliceToForm("SubDatas", &inst.SubDatas, func() []*process.Data { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Data]() }, "process.Data", formGroup, probe)
		StageSetBasicFieldtoForm("IsSubDatasNodeExpanded", inst.IsSubDatasNodeExpanded, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("ComputedPrefix", inst.ComputedPrefix, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsExpanded", inst.IsExpanded, probe.formStage, formGroup)
		StageSetBasicFieldtoFormWithOptions("SVG", inst.SVG, probe.formStage, formGroup, true, true, 600, true, 300, false)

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

		{
			var refNames []string
			for src := range probe.stageOfInterest.DataCorrespondences {
				for _, target := range src.ProcessDatas {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.DataCorrespondence", "ProcessDatas", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.ControlFlows {
				for _, target := range src.Datas {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.ControlFlow", "Datas", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.Datas {
				for _, target := range src.SubDatas {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.Data", "SubDatas", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.DataFlows {
				for _, target := range src.Datas {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.DataFlow", "Datas", refNames, formGroup, probe.formStage)
		}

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

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.DataStores {
				for _, target := range src.Datas {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.DataStore", "Datas", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.DiagramProcesss {
				for _, target := range src.DatasWhoseNodeIsExpanded {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.DiagramProcess", "DatasWhoseNodeIsExpanded", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.Librarys {
				for _, target := range src.RootDatas {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.Library", "RootDatas", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.Librarys {
				for _, target := range src.DatasWhoseNodeIsExpanded {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.Library", "DatasWhoseNodeIsExpanded", refNames, formGroup, probe.formStage)
		}
	case *process.DataFlow:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("Datas", &inst.Datas, func() []*process.Data { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Data]() }, "process.Data", formGroup, probe)
		StageSetBasicFieldtoFormWithOptions("Description", inst.Description, probe.formStage, formGroup, true, false, 0, false, 0, false)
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

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.DiagramProcesss {
				for _, target := range src.DataFlowsWhoseNodeIsExpanded {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.DiagramProcess", "DataFlowsWhoseNodeIsExpanded", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.DiagramProcesss {
				for _, target := range src.DataFlowsWhoseDataNodeIsExpanded {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.DiagramProcess", "DataFlowsWhoseDataNodeIsExpanded", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.Librarys {
				for _, target := range src.RootDataFlows {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.Library", "RootDataFlows", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.Librarys {
				for _, target := range src.DataFlowsWhoseNodeIsExpanded {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.Library", "DataFlowsWhoseNodeIsExpanded", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.Notes {
				for _, target := range src.DataFlows {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.Note", "DataFlows", refNames, formGroup, probe.formStage)
		}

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

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.Processs {
				for _, target := range src.DataFlows {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.Process", "DataFlows", refNames, formGroup, probe.formStage)
		}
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

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.DiagramProcesss {
				for _, target := range src.DataFlow_Shapes {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.DiagramProcess", "DataFlow_Shapes", refNames, formGroup, probe.formStage)
		}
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

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.DiagramProcesss {
				for _, target := range src.Data_Shapes {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.DiagramProcess", "Data_Shapes", refNames, formGroup, probe.formStage)
		}
	case *process.DataStore:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Acronym", inst.Acronym, probe.formStage, formGroup)
		StageSetBasicFieldtoFormWithOptions("Description", inst.Description, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetAssociationSliceToForm("Datas", &inst.Datas, func() []*process.Data { return probe.stageOfInterest.ProcessStage.GetInstancesByOrder[*process.Data]() }, "process.Data", formGroup, probe)
		StageSetBasicFieldtoForm("IsDatasNodeExpanded", inst.IsDatasNodeExpanded, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("ComputedPrefix", inst.ComputedPrefix, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsExpanded", inst.IsExpanded, probe.formStage, formGroup)
		StageSetBasicFieldtoFormWithOptions("SVG", inst.SVG, probe.formStage, formGroup, true, true, 600, true, 300, false)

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

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.DiagramProcesss {
				for _, target := range src.DataStoresWhoseNodeIsExpanded {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.DiagramProcess", "DataStoresWhoseNodeIsExpanded", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.DiagramProcesss {
				for _, target := range src.DataStoresWhoseOutDataFlowsNodeIsExpanded {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.DiagramProcess", "DataStoresWhoseOutDataFlowsNodeIsExpanded", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.DiagramProcesss {
				for _, target := range src.DataStoresWhoseInDataFlowsNodeIsExpanded {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.DiagramProcess", "DataStoresWhoseInDataFlowsNodeIsExpanded", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.Librarys {
				for _, target := range src.RootDataStores {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.Library", "RootDataStores", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.Librarys {
				for _, target := range src.DataStoresWhoseNodeIsExpanded {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.Library", "DataStoresWhoseNodeIsExpanded", refNames, formGroup, probe.formStage)
		}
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

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.DiagramProcesss {
				for _, target := range src.DataStore_Shapes {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.DiagramProcess", "DataStore_Shapes", refNames, formGroup, probe.formStage)
		}
	case *process.DiagramProcess:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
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

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.Processs {
				for _, target := range src.DiagramProcesss {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.Process", "DiagramProcesss", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.Processs {
				for _, target := range src.DiagramProcessWhoseNodeIsExpanded {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.Process", "DiagramProcessWhoseNodeIsExpanded", refNames, formGroup, probe.formStage)
		}
	case *process.ExternalParticipant:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsProcessResource", inst.IsProcessResource, probe.formStage, formGroup)
		StageSetBasicFieldtoFormWithOptions("Description", inst.Description, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetBasicFieldtoFormWithOptions("SVG", inst.SVG, probe.formStage, formGroup, true, true, 600, true, 300, false)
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

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.DiagramProcesss {
				for _, target := range src.ExternalParticipantWhoseNodeIsExpanded {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.DiagramProcess", "ExternalParticipantWhoseNodeIsExpanded", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.DiagramProcesss {
				for _, target := range src.ExternalParticipantsWhoseOutDataFlowsNodeIsExpanded {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.DiagramProcess", "ExternalParticipantsWhoseOutDataFlowsNodeIsExpanded", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.DiagramProcesss {
				for _, target := range src.ExternalParticipantsWhoseInDataFlowsNodeIsExpanded {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.DiagramProcess", "ExternalParticipantsWhoseInDataFlowsNodeIsExpanded", refNames, formGroup, probe.formStage)
		}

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

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.Librarys {
				for _, target := range src.ExternalParticipantsWhoseNodeIsExpanded {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.Library", "ExternalParticipantsWhoseNodeIsExpanded", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.Processs {
				for _, target := range src.ExternalParticipants {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.Process", "ExternalParticipants", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.Processs {
				for _, target := range src.ExternalParticipantWhoseNodeIsExpanded {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.Process", "ExternalParticipantWhoseNodeIsExpanded", refNames, formGroup, probe.formStage)
		}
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

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.DiagramProcesss {
				for _, target := range src.ExternalParticipant_Shapes {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.DiagramProcess", "ExternalParticipant_Shapes", refNames, formGroup, probe.formStage)
		}
	case *process.Library:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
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

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.Librarys {
				for _, target := range src.SubLibraries {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.Library", "SubLibraries", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.Librarys {
				for _, target := range src.SubLibrariesWhoseNodeIsExpanded {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.Library", "SubLibrariesWhoseNodeIsExpanded", refNames, formGroup, probe.formStage)
		}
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

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.DiagramProcesss {
				for _, target := range src.NotesWhoseNodeIsExpanded {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.DiagramProcess", "NotesWhoseNodeIsExpanded", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.Librarys {
				for _, target := range src.RootNotes {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.Library", "RootNotes", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.Librarys {
				for _, target := range src.NotesWhoseNodeIsExpanded {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.Library", "NotesWhoseNodeIsExpanded", refNames, formGroup, probe.formStage)
		}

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

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.DiagramProcesss {
				for _, target := range src.NoteControlFlowShapes {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.DiagramProcess", "NoteControlFlowShapes", refNames, formGroup, probe.formStage)
		}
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

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.DiagramProcesss {
				for _, target := range src.NoteDataFlowShapes {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.DiagramProcess", "NoteDataFlowShapes", refNames, formGroup, probe.formStage)
		}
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

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.DiagramProcesss {
				for _, target := range src.Note_Shapes {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.DiagramProcess", "Note_Shapes", refNames, formGroup, probe.formStage)
		}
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

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.DiagramProcesss {
				for _, target := range src.NoteTaskShapes {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.DiagramProcess", "NoteTaskShapes", refNames, formGroup, probe.formStage)
		}
	case *process.Participant:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsProcessResource", inst.IsProcessResource, probe.formStage, formGroup)
		StageSetBasicFieldtoFormWithOptions("Description", inst.Description, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetBasicFieldtoFormWithOptions("SVG", inst.SVG, probe.formStage, formGroup, true, true, 600, true, 300, false)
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
			for src := range probe.stageOfInterest.ResourceAllocations {
				for _, target := range src.ProcessParticipants {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.ResourceAllocation", "ProcessParticipants", refNames, formGroup, probe.formStage)
		}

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

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.DiagramProcesss {
				for _, target := range src.ParticipantWhoseNodeIsExpanded {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.DiagramProcess", "ParticipantWhoseNodeIsExpanded", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.Librarys {
				for _, target := range src.ParticipantsWhoseNodeIsExpanded {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.Library", "ParticipantsWhoseNodeIsExpanded", refNames, formGroup, probe.formStage)
		}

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

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.Processs {
				for _, target := range src.Participants {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.Process", "Participants", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.Processs {
				for _, target := range src.ParticipantWhoseNodeIsExpanded {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.Process", "ParticipantWhoseNodeIsExpanded", refNames, formGroup, probe.formStage)
		}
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

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.DiagramProcesss {
				for _, target := range src.Participant_Shapes {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.DiagramProcess", "Participant_Shapes", refNames, formGroup, probe.formStage)
		}
	case *process.Process:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoFormWithOptions("Description", inst.Description, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetBasicFieldtoForm("ComputedPrefix", inst.ComputedPrefix, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsExpanded", inst.IsExpanded, probe.formStage, formGroup)
		StageSetBasicFieldtoFormWithOptions("SVG", inst.SVG, probe.formStage, formGroup, true, true, 600, true, 300, false)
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

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.DiagramProcesss {
				for _, target := range src.ProcesssWhoseNodeIsExpanded {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.DiagramProcess", "ProcesssWhoseNodeIsExpanded", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.DiagramProcesss {
				for _, target := range src.AllocatedProcessesWhoseNodeIsExpanded {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.DiagramProcess", "AllocatedProcessesWhoseNodeIsExpanded", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.ExternalParticipants {
				for _, target := range src.Processes {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.ExternalParticipant", "Processes", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.Librarys {
				for _, target := range src.RootProcesses {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.Library", "RootProcesses", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.Librarys {
				for _, target := range src.ProcesssWhoseNodeIsExpanded {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.Library", "ProcesssWhoseNodeIsExpanded", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.Processs {
				for _, target := range src.SubProcesses {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.Process", "SubProcesses", refNames, formGroup, probe.formStage)
		}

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

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.DiagramProcesss {
				for _, target := range src.Process_Shapes {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.DiagramProcess", "Process_Shapes", refNames, formGroup, probe.formStage)
		}
	case *process.Resource:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Acronym", inst.Acronym, probe.formStage, formGroup)
		StageSetBasicFieldtoFormWithOptions("Description", inst.Description, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetBasicFieldtoForm("ComputedPrefix", inst.ComputedPrefix, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsExpanded", inst.IsExpanded, probe.formStage, formGroup)
		StageSetBasicFieldtoFormWithOptions("SVG", inst.SVG, probe.formStage, formGroup, true, true, 600, true, 300, false)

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
			for src := range probe.stageOfInterest.ResourceAllocations {
				for _, target := range src.ProcessResources {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.ResourceAllocation", "ProcessResources", refNames, formGroup, probe.formStage)
		}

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

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.DiagramProcesss {
				for _, target := range src.AllocatedResourcesWhoseNodeIsExpanded {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.DiagramProcess", "AllocatedResourcesWhoseNodeIsExpanded", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.ExternalParticipants {
				for _, target := range src.Resources {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.ExternalParticipant", "Resources", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.Librarys {
				for _, target := range src.RootResources {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.Library", "RootResources", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.Librarys {
				for _, target := range src.ResourcesWhoseNodeIsExpanded {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.Library", "ResourcesWhoseNodeIsExpanded", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.Participants {
				for _, target := range src.Resources {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.Participant", "Resources", refNames, formGroup, probe.formStage)
		}
	case *process.Task:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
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

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.DiagramProcesss {
				for _, target := range src.TasksWhoseNodeIsExpanded {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.DiagramProcess", "TasksWhoseNodeIsExpanded", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.Notes {
				for _, target := range src.Tasks {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.Note", "Tasks", refNames, formGroup, probe.formStage)
		}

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

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.Participants {
				for _, target := range src.Tasks {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.Participant", "Tasks", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.Participants {
				for _, target := range src.TaskWhoseOutControlFlowsNodeIsExpanded {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.Participant", "TaskWhoseOutControlFlowsNodeIsExpanded", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.Participants {
				for _, target := range src.TaskWhoseInControlFlowsNodeIsExpanded {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.Participant", "TaskWhoseInControlFlowsNodeIsExpanded", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.Participants {
				for _, target := range src.TaskWhoseOutDataFlowsNodeIsExpanded {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.Participant", "TaskWhoseOutDataFlowsNodeIsExpanded", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.Participants {
				for _, target := range src.TaskWhoseInDataFlowsNodeIsExpanded {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.Participant", "TaskWhoseInDataFlowsNodeIsExpanded", refNames, formGroup, probe.formStage)
		}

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

		{
			var refNames []string
			for src := range probe.stageOfInterest.ProcessStage.DiagramProcesss {
				for _, target := range src.Task_Shapes {
					if target == inst {
						refNames = append(refNames, src.GetName())
						break
					}
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("process.DiagramProcess", "Task_Shapes", refNames, formGroup, probe.formStage)
		}
	default:
		_ = inst
	}
}
