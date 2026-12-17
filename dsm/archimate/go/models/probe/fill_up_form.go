// generated code - do not edit
package probe

import (
	"strings"

	form "github.com/fullstack-lang/gong/lib/form/go/models"

	"github.com/fullstack-lang/gong/dsm/archimate/go/models"
)

const FormName = "Form"

var _ = strings.Join

func FillUpForm(
	instance any,
	formGroup *form.FormGroup,
	probe *Probe,
) {

	switch instanceWithInferedType := any(instance).(type) {
	// insertion point
	case *models.ArchimateElement:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			true, false, 0, false, 0, false)
		BasicFieldtoForm("ArchimateID", instanceWithInferedType.ArchimateID, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		EnumTypeStringToForm("Layer", instanceWithInferedType.Layer, instanceWithInferedType, probe.formStage, formGroup)
		EnumTypeStringToForm("ElementType", instanceWithInferedType.ElementType, instanceWithInferedType, probe.formStage, formGroup)
		EnumTypeStringToForm("JunctionType", instanceWithInferedType.JunctionType, instanceWithInferedType, probe.formStage, formGroup)
		BasicFieldtoForm("Specialization", instanceWithInferedType.Specialization, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Documentation", instanceWithInferedType.Documentation, instanceWithInferedType, probe.formStage, formGroup,
			true, false, 0, false, 0, false)
		AssociationSliceToForm("Properties", instanceWithInferedType, &instanceWithInferedType.Properties, formGroup, probe)
		BasicFieldtoForm("ComputedPrefix", instanceWithInferedType.ComputedPrefix, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsExpanded", instanceWithInferedType.IsExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsPropertiesNodeExpanded", instanceWithInferedType.IsPropertiesNodeExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"Diagram",
			"Elements",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Diagram) []*models.ArchimateElement {
				return owner.Elements
			})
		AssociationReverseSliceToForm(
			"Diagram",
			"ElementsWhoseNodeIsExpanded",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Diagram) []*models.ArchimateElement {
				return owner.ElementsWhoseNodeIsExpanded
			})
		AssociationReverseSliceToForm(
			"Folder",
			"Elements",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Folder) []*models.ArchimateElement {
				return owner.Elements
			})
		AssociationReverseSliceToForm(
			"Folder",
			"ElementsWhoseNodeIsExpanded",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Folder) []*models.ArchimateElement {
				return owner.ElementsWhoseNodeIsExpanded
			})
		AssociationReverseSliceToForm(
			"Library",
			"Elements",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Library) []*models.ArchimateElement {
				return owner.Elements
			})
		AssociationReverseSliceToForm(
			"Library",
			"ElementsWhoseNodeIsExpanded",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Library) []*models.ArchimateElement {
				return owner.ElementsWhoseNodeIsExpanded
			})

	case *models.ConnectionShape:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("ArchimateID", instanceWithInferedType.ArchimateID, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Label", instanceWithInferedType.Label, instanceWithInferedType, probe.formStage, formGroup,
			true, false, 0, false, 0, false)
		BasicFieldtoForm("Documentation", instanceWithInferedType.Documentation, instanceWithInferedType, probe.formStage, formGroup,
			true, false, 0, false, 0, false)
		AssociationFieldToForm("Relationship", instanceWithInferedType.Relationship, formGroup, probe)
		AssociationFieldToForm("SourceElementShape", instanceWithInferedType.SourceElementShape, formGroup, probe)
		AssociationFieldToForm("TargetElementShape", instanceWithInferedType.TargetElementShape, formGroup, probe)
		AssociationFieldToForm("SourceGroupShape", instanceWithInferedType.SourceGroupShape, formGroup, probe)
		AssociationFieldToForm("TargetGroupShape", instanceWithInferedType.TargetGroupShape, formGroup, probe)
		AssociationFieldToForm("SourceNoteShape", instanceWithInferedType.SourceNoteShape, formGroup, probe)
		AssociationFieldToForm("TargetNoteShape", instanceWithInferedType.TargetNoteShape, formGroup, probe)
		AssociationFieldToForm("SourceConnectionShape", instanceWithInferedType.SourceConnectionShape, formGroup, probe)
		AssociationFieldToForm("TargetConnectionShape", instanceWithInferedType.TargetConnectionShape, formGroup, probe)
		BasicFieldtoForm("IsOrthogonal", instanceWithInferedType.IsOrthogonal, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("LineStyle", instanceWithInferedType.LineStyle, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("TextPosition", instanceWithInferedType.TextPosition, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationSliceToForm("ControlPointShapes", instanceWithInferedType, &instanceWithInferedType.ControlPointShapes, formGroup, probe)
		AssociationSliceToForm("Properties", instanceWithInferedType, &instanceWithInferedType.Properties, formGroup, probe)
		BasicFieldtoForm("StartRatio", instanceWithInferedType.StartRatio, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("EndRatio", instanceWithInferedType.EndRatio, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		EnumTypeStringToForm("StartOrientation", instanceWithInferedType.StartOrientation, instanceWithInferedType, probe.formStage, formGroup)
		EnumTypeStringToForm("EndOrientation", instanceWithInferedType.EndOrientation, instanceWithInferedType, probe.formStage, formGroup)
		BasicFieldtoForm("CornerOffsetRatio", instanceWithInferedType.CornerOffsetRatio, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsHidden", instanceWithInferedType.IsHidden, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsPresentationOverridden", instanceWithInferedType.IsPresentationOverridden, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Stroke", instanceWithInferedType.Stroke, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("StrokeWidth", instanceWithInferedType.StrokeWidth, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("StrokeOpacity", instanceWithInferedType.StrokeOpacity, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("StrokeDashArray", instanceWithInferedType.StrokeDashArray, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("FontSize", instanceWithInferedType.FontSize, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("FontColor", instanceWithInferedType.FontColor, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"Diagram",
			"Connection_Shapes",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Diagram) []*models.ConnectionShape {
				return owner.Connection_Shapes
			})

	case *models.ControlPointShape:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("AbsX", instanceWithInferedType.AbsX, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("AbsY", instanceWithInferedType.AbsY, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("HasAbsCoords", instanceWithInferedType.HasAbsCoords, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("X_Relative", instanceWithInferedType.X_Relative, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Y_Relative", instanceWithInferedType.Y_Relative, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsStartShapeTheClosestShape", instanceWithInferedType.IsStartShapeTheClosestShape, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"ConnectionShape",
			"ControlPointShapes",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.ConnectionShape) []*models.ControlPointShape {
				return owner.ControlPointShapes
			})

	case *models.Diagram:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			true, false, 0, false, 0, false)
		BasicFieldtoForm("ArchimateID", instanceWithInferedType.ArchimateID, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		EnumTypeStringToForm("DiagramKind", instanceWithInferedType.DiagramKind, instanceWithInferedType, probe.formStage, formGroup)
		EnumTypeStringToForm("Viewpoint", instanceWithInferedType.Viewpoint, instanceWithInferedType, probe.formStage, formGroup)
		BasicFieldtoForm("ConnectionRouterType", instanceWithInferedType.ConnectionRouterType, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Background", instanceWithInferedType.Background, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Documentation", instanceWithInferedType.Documentation, instanceWithInferedType, probe.formStage, formGroup,
			true, false, 0, false, 0, false)
		AssociationSliceToForm("Properties", instanceWithInferedType, &instanceWithInferedType.Properties, formGroup, probe)
		BasicFieldtoForm("ComputedPrefix", instanceWithInferedType.ComputedPrefix, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsExpanded", instanceWithInferedType.IsExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsChecked", instanceWithInferedType.IsChecked, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsEditable_", instanceWithInferedType.IsEditable_, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsShowPrefix", instanceWithInferedType.IsShowPrefix, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsInAutoLayoutMode", instanceWithInferedType.IsInAutoLayoutMode, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Width", instanceWithInferedType.Width, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Height", instanceWithInferedType.Height, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("DefaultBoxWidth", instanceWithInferedType.DefaultBoxWidth, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("DefaultBoxHeigth", instanceWithInferedType.DefaultBoxHeigth, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationSliceToForm("Elements", instanceWithInferedType, &instanceWithInferedType.Elements, formGroup, probe)
		AssociationSliceToForm("Element_Shapes", instanceWithInferedType, &instanceWithInferedType.Element_Shapes, formGroup, probe)
		AssociationSliceToForm("Group_Shapes", instanceWithInferedType, &instanceWithInferedType.Group_Shapes, formGroup, probe)
		AssociationSliceToForm("Note_Shapes", instanceWithInferedType, &instanceWithInferedType.Note_Shapes, formGroup, probe)
		AssociationSliceToForm("Relationships", instanceWithInferedType, &instanceWithInferedType.Relationships, formGroup, probe)
		AssociationSliceToForm("Connection_Shapes", instanceWithInferedType, &instanceWithInferedType.Connection_Shapes, formGroup, probe)
		BasicFieldtoForm("IsStrategyNodeExpanded", instanceWithInferedType.IsStrategyNodeExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsBusinessNodeExpanded", instanceWithInferedType.IsBusinessNodeExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsApplicationNodeExpanded", instanceWithInferedType.IsApplicationNodeExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsTechnologyNodeExpanded", instanceWithInferedType.IsTechnologyNodeExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsPhysicalNodeExpanded", instanceWithInferedType.IsPhysicalNodeExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsMotivationNodeExpanded", instanceWithInferedType.IsMotivationNodeExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsImplementationNodeExpanded", instanceWithInferedType.IsImplementationNodeExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsOtherNodeExpanded", instanceWithInferedType.IsOtherNodeExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsRelationshipsNodeExpanded", instanceWithInferedType.IsRelationshipsNodeExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsAnnotationsNodeExpanded", instanceWithInferedType.IsAnnotationsNodeExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationSliceToForm("ElementsWhoseNodeIsExpanded", instanceWithInferedType, &instanceWithInferedType.ElementsWhoseNodeIsExpanded, formGroup, probe)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"Folder",
			"Diagrams",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Folder) []*models.Diagram {
				return owner.Diagrams
			})
		AssociationReverseSliceToForm(
			"Folder",
			"DiagramsWhoseNodeIsExpanded",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Folder) []*models.Diagram {
				return owner.DiagramsWhoseNodeIsExpanded
			})
		AssociationReverseSliceToForm(
			"Library",
			"Diagrams",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Library) []*models.Diagram {
				return owner.Diagrams
			})
		AssociationReverseSliceToForm(
			"Library",
			"DiagramsWhoseNodeIsExpanded",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Library) []*models.Diagram {
				return owner.DiagramsWhoseNodeIsExpanded
			})

	case *models.DiagramGroupShape:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("ArchimateID", instanceWithInferedType.ArchimateID, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Label", instanceWithInferedType.Label, instanceWithInferedType, probe.formStage, formGroup,
			true, false, 0, false, 0, false)
		BasicFieldtoForm("Documentation", instanceWithInferedType.Documentation, instanceWithInferedType, probe.formStage, formGroup,
			true, false, 0, false, 0, false)
		AssociationFieldToForm("ParentGroupShape", instanceWithInferedType.ParentGroupShape, formGroup, probe)
		AssociationFieldToForm("ParentElementShape", instanceWithInferedType.ParentElementShape, formGroup, probe)
		BasicFieldtoForm("BorderType", instanceWithInferedType.BorderType, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("TextAlignment", instanceWithInferedType.TextAlignment, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("TextPosition", instanceWithInferedType.TextPosition, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsLocked", instanceWithInferedType.IsLocked, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationSliceToForm("Properties", instanceWithInferedType, &instanceWithInferedType.Properties, formGroup, probe)
		BasicFieldtoForm("X", instanceWithInferedType.X, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Y", instanceWithInferedType.Y, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Width", instanceWithInferedType.Width, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Height", instanceWithInferedType.Height, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsHidden", instanceWithInferedType.IsHidden, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsPresentationOverridden", instanceWithInferedType.IsPresentationOverridden, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Color", instanceWithInferedType.Color, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("FillOpacity", instanceWithInferedType.FillOpacity, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Stroke", instanceWithInferedType.Stroke, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("StrokeWidth", instanceWithInferedType.StrokeWidth, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("StrokeOpacity", instanceWithInferedType.StrokeOpacity, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("StrokeDashArray", instanceWithInferedType.StrokeDashArray, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("RX", instanceWithInferedType.RX, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("FontSize", instanceWithInferedType.FontSize, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("FontWeight", instanceWithInferedType.FontWeight, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("FontColor", instanceWithInferedType.FontColor, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"Diagram",
			"Group_Shapes",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Diagram) []*models.DiagramGroupShape {
				return owner.Group_Shapes
			})

	case *models.DiagramNoteShape:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("ArchimateID", instanceWithInferedType.ArchimateID, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		EnumTypeStringToForm("VisualKind", instanceWithInferedType.VisualKind, instanceWithInferedType, probe.formStage, formGroup)
		BasicFieldtoForm("Content", instanceWithInferedType.Content, instanceWithInferedType, probe.formStage, formGroup,
			true, false, 0, false, 0, false)
		BasicFieldtoForm("Notes", instanceWithInferedType.Notes, instanceWithInferedType, probe.formStage, formGroup,
			true, false, 0, false, 0, false)
		AssociationFieldToForm("ReferencedDiagram", instanceWithInferedType.ReferencedDiagram, formGroup, probe)
		AssociationFieldToForm("ParentGroupShape", instanceWithInferedType.ParentGroupShape, formGroup, probe)
		AssociationFieldToForm("ParentElementShape", instanceWithInferedType.ParentElementShape, formGroup, probe)
		BasicFieldtoForm("BorderType", instanceWithInferedType.BorderType, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("TextAlignment", instanceWithInferedType.TextAlignment, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("TextPosition", instanceWithInferedType.TextPosition, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsLocked", instanceWithInferedType.IsLocked, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("ImagePath", instanceWithInferedType.ImagePath, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationSliceToForm("Properties", instanceWithInferedType, &instanceWithInferedType.Properties, formGroup, probe)
		BasicFieldtoForm("X", instanceWithInferedType.X, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Y", instanceWithInferedType.Y, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Width", instanceWithInferedType.Width, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Height", instanceWithInferedType.Height, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsHidden", instanceWithInferedType.IsHidden, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsPresentationOverridden", instanceWithInferedType.IsPresentationOverridden, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Color", instanceWithInferedType.Color, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("FillOpacity", instanceWithInferedType.FillOpacity, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Stroke", instanceWithInferedType.Stroke, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("StrokeWidth", instanceWithInferedType.StrokeWidth, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("StrokeOpacity", instanceWithInferedType.StrokeOpacity, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("StrokeDashArray", instanceWithInferedType.StrokeDashArray, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("RX", instanceWithInferedType.RX, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("FontSize", instanceWithInferedType.FontSize, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("FontWeight", instanceWithInferedType.FontWeight, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("FontColor", instanceWithInferedType.FontColor, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"Diagram",
			"Note_Shapes",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Diagram) []*models.DiagramNoteShape {
				return owner.Note_Shapes
			})

	case *models.ElementShape:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("ArchimateID", instanceWithInferedType.ArchimateID, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationFieldToForm("Element", instanceWithInferedType.Element, formGroup, probe)
		AssociationFieldToForm("ParentElementShape", instanceWithInferedType.ParentElementShape, formGroup, probe)
		AssociationFieldToForm("ParentGroupShape", instanceWithInferedType.ParentGroupShape, formGroup, probe)
		BasicFieldtoForm("TextAlignment", instanceWithInferedType.TextAlignment, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("TextPosition", instanceWithInferedType.TextPosition, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("FigureType", instanceWithInferedType.FigureType, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationSliceToForm("Properties", instanceWithInferedType, &instanceWithInferedType.Properties, formGroup, probe)
		BasicFieldtoForm("X", instanceWithInferedType.X, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Y", instanceWithInferedType.Y, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Width", instanceWithInferedType.Width, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Height", instanceWithInferedType.Height, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsHidden", instanceWithInferedType.IsHidden, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsPresentationOverridden", instanceWithInferedType.IsPresentationOverridden, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Color", instanceWithInferedType.Color, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("FillOpacity", instanceWithInferedType.FillOpacity, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Stroke", instanceWithInferedType.Stroke, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("StrokeWidth", instanceWithInferedType.StrokeWidth, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("StrokeOpacity", instanceWithInferedType.StrokeOpacity, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("StrokeDashArray", instanceWithInferedType.StrokeDashArray, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("RX", instanceWithInferedType.RX, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("FontSize", instanceWithInferedType.FontSize, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("FontWeight", instanceWithInferedType.FontWeight, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("FontColor", instanceWithInferedType.FontColor, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsLayoutDirectionDifferent", instanceWithInferedType.IsLayoutDirectionDifferent, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"Diagram",
			"Element_Shapes",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Diagram) []*models.ElementShape {
				return owner.Element_Shapes
			})

	case *models.Folder:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			true, false, 0, false, 0, false)
		BasicFieldtoForm("ArchimateID", instanceWithInferedType.ArchimateID, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		EnumTypeStringToForm("FolderType", instanceWithInferedType.FolderType, instanceWithInferedType, probe.formStage, formGroup)
		BasicFieldtoForm("Documentation", instanceWithInferedType.Documentation, instanceWithInferedType, probe.formStage, formGroup,
			true, false, 0, false, 0, false)
		AssociationSliceToForm("SubFolders", instanceWithInferedType, &instanceWithInferedType.SubFolders, formGroup, probe)
		AssociationSliceToForm("Elements", instanceWithInferedType, &instanceWithInferedType.Elements, formGroup, probe)
		AssociationSliceToForm("Relationships", instanceWithInferedType, &instanceWithInferedType.Relationships, formGroup, probe)
		AssociationSliceToForm("Diagrams", instanceWithInferedType, &instanceWithInferedType.Diagrams, formGroup, probe)
		AssociationSliceToForm("Properties", instanceWithInferedType, &instanceWithInferedType.Properties, formGroup, probe)
		BasicFieldtoForm("ComputedPrefix", instanceWithInferedType.ComputedPrefix, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsExpanded", instanceWithInferedType.IsExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationSliceToForm("SubFoldersWhoseNodeIsExpanded", instanceWithInferedType, &instanceWithInferedType.SubFoldersWhoseNodeIsExpanded, formGroup, probe)
		AssociationSliceToForm("ElementsWhoseNodeIsExpanded", instanceWithInferedType, &instanceWithInferedType.ElementsWhoseNodeIsExpanded, formGroup, probe)
		AssociationSliceToForm("RelationshipsWhoseNodeIsExpanded", instanceWithInferedType, &instanceWithInferedType.RelationshipsWhoseNodeIsExpanded, formGroup, probe)
		AssociationSliceToForm("DiagramsWhoseNodeIsExpanded", instanceWithInferedType, &instanceWithInferedType.DiagramsWhoseNodeIsExpanded, formGroup, probe)
		BasicFieldtoForm("IsPropertiesNodeExpanded", instanceWithInferedType.IsPropertiesNodeExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"Folder",
			"SubFolders",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Folder) []*models.Folder {
				return owner.SubFolders
			})
		AssociationReverseSliceToForm(
			"Folder",
			"SubFoldersWhoseNodeIsExpanded",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Folder) []*models.Folder {
				return owner.SubFoldersWhoseNodeIsExpanded
			})
		AssociationReverseSliceToForm(
			"Library",
			"Folders",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Library) []*models.Folder {
				return owner.Folders
			})
		AssociationReverseSliceToForm(
			"Library",
			"FoldersWhoseNodeIsExpanded",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Library) []*models.Folder {
				return owner.FoldersWhoseNodeIsExpanded
			})

	case *models.Library:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			true, false, 0, false, 0, false)
		BasicFieldtoForm("ArchimateID", instanceWithInferedType.ArchimateID, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Version", instanceWithInferedType.Version, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Purpose", instanceWithInferedType.Purpose, instanceWithInferedType, probe.formStage, formGroup,
			true, false, 0, false, 0, false)
		BasicFieldtoForm("ComputedPrefix", instanceWithInferedType.ComputedPrefix, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsExpanded", instanceWithInferedType.IsExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationSliceToForm("SubLibraries", instanceWithInferedType, &instanceWithInferedType.SubLibraries, formGroup, probe)
		AssociationSliceToForm("Folders", instanceWithInferedType, &instanceWithInferedType.Folders, formGroup, probe)
		AssociationSliceToForm("Elements", instanceWithInferedType, &instanceWithInferedType.Elements, formGroup, probe)
		AssociationSliceToForm("Relationships", instanceWithInferedType, &instanceWithInferedType.Relationships, formGroup, probe)
		AssociationSliceToForm("Diagrams", instanceWithInferedType, &instanceWithInferedType.Diagrams, formGroup, probe)
		AssociationSliceToForm("Properties", instanceWithInferedType, &instanceWithInferedType.Properties, formGroup, probe)
		BasicFieldtoForm("IsRootLibrary", instanceWithInferedType.IsRootLibrary, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("NbPixPerCharacter", instanceWithInferedType.NbPixPerCharacter, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("LogoSVGFile", instanceWithInferedType.LogoSVGFile, instanceWithInferedType, probe.formStage, formGroup,
			false, true, 600, true, 300, false)
		BasicFieldtoForm("IsSubLibrariesNodeExpanded", instanceWithInferedType.IsSubLibrariesNodeExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationSliceToForm("SubLibrariesWhoseNodeIsExpanded", instanceWithInferedType, &instanceWithInferedType.SubLibrariesWhoseNodeIsExpanded, formGroup, probe)
		BasicFieldtoForm("IsFoldersNodeExpanded", instanceWithInferedType.IsFoldersNodeExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationSliceToForm("FoldersWhoseNodeIsExpanded", instanceWithInferedType, &instanceWithInferedType.FoldersWhoseNodeIsExpanded, formGroup, probe)
		BasicFieldtoForm("IsElementsNodeExpanded", instanceWithInferedType.IsElementsNodeExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationSliceToForm("ElementsWhoseNodeIsExpanded", instanceWithInferedType, &instanceWithInferedType.ElementsWhoseNodeIsExpanded, formGroup, probe)
		BasicFieldtoForm("IsRelationshipsNodeExpanded", instanceWithInferedType.IsRelationshipsNodeExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationSliceToForm("RelationshipsWhoseNodeIsExpanded", instanceWithInferedType, &instanceWithInferedType.RelationshipsWhoseNodeIsExpanded, formGroup, probe)
		BasicFieldtoForm("IsDiagramsNodeExpanded", instanceWithInferedType.IsDiagramsNodeExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationSliceToForm("DiagramsWhoseNodeIsExpanded", instanceWithInferedType, &instanceWithInferedType.DiagramsWhoseNodeIsExpanded, formGroup, probe)
		BasicFieldtoForm("IsPropertiesNodeExpanded", instanceWithInferedType.IsPropertiesNodeExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"Library",
			"SubLibraries",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Library) []*models.Library {
				return owner.SubLibraries
			})
		AssociationReverseSliceToForm(
			"Library",
			"SubLibrariesWhoseNodeIsExpanded",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Library) []*models.Library {
				return owner.SubLibrariesWhoseNodeIsExpanded
			})

	case *models.Property:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			true, false, 0, false, 0, false)
		BasicFieldtoForm("Value", instanceWithInferedType.Value, instanceWithInferedType, probe.formStage, formGroup,
			true, false, 0, false, 0, false)
		BasicFieldtoForm("ComputedPrefix", instanceWithInferedType.ComputedPrefix, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsExpanded", instanceWithInferedType.IsExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"ArchimateElement",
			"Properties",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.ArchimateElement) []*models.Property {
				return owner.Properties
			})
		AssociationReverseSliceToForm(
			"ConnectionShape",
			"Properties",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.ConnectionShape) []*models.Property {
				return owner.Properties
			})
		AssociationReverseSliceToForm(
			"Diagram",
			"Properties",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Diagram) []*models.Property {
				return owner.Properties
			})
		AssociationReverseSliceToForm(
			"DiagramGroupShape",
			"Properties",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.DiagramGroupShape) []*models.Property {
				return owner.Properties
			})
		AssociationReverseSliceToForm(
			"DiagramNoteShape",
			"Properties",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.DiagramNoteShape) []*models.Property {
				return owner.Properties
			})
		AssociationReverseSliceToForm(
			"ElementShape",
			"Properties",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.ElementShape) []*models.Property {
				return owner.Properties
			})
		AssociationReverseSliceToForm(
			"Folder",
			"Properties",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Folder) []*models.Property {
				return owner.Properties
			})
		AssociationReverseSliceToForm(
			"Library",
			"Properties",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Library) []*models.Property {
				return owner.Properties
			})
		AssociationReverseSliceToForm(
			"Relationship",
			"Properties",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Relationship) []*models.Property {
				return owner.Properties
			})

	case *models.Relationship:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			true, false, 0, false, 0, false)
		BasicFieldtoForm("ArchimateID", instanceWithInferedType.ArchimateID, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		EnumTypeStringToForm("RelationshipType", instanceWithInferedType.RelationshipType, instanceWithInferedType, probe.formStage, formGroup)
		AssociationFieldToForm("Source", instanceWithInferedType.Source, formGroup, probe)
		AssociationFieldToForm("Target", instanceWithInferedType.Target, formGroup, probe)
		AssociationFieldToForm("SourceRelationship", instanceWithInferedType.SourceRelationship, formGroup, probe)
		AssociationFieldToForm("TargetRelationship", instanceWithInferedType.TargetRelationship, formGroup, probe)
		EnumTypeStringToForm("AccessType", instanceWithInferedType.AccessType, instanceWithInferedType, probe.formStage, formGroup)
		BasicFieldtoForm("InfluenceStrength", instanceWithInferedType.InfluenceStrength, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsDirected", instanceWithInferedType.IsDirected, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Specialization", instanceWithInferedType.Specialization, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Documentation", instanceWithInferedType.Documentation, instanceWithInferedType, probe.formStage, formGroup,
			true, false, 0, false, 0, false)
		AssociationSliceToForm("Properties", instanceWithInferedType, &instanceWithInferedType.Properties, formGroup, probe)
		BasicFieldtoForm("ComputedPrefix", instanceWithInferedType.ComputedPrefix, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsExpanded", instanceWithInferedType.IsExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsPropertiesNodeExpanded", instanceWithInferedType.IsPropertiesNodeExpanded, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"Diagram",
			"Relationships",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Diagram) []*models.Relationship {
				return owner.Relationships
			})
		AssociationReverseSliceToForm(
			"Folder",
			"Relationships",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Folder) []*models.Relationship {
				return owner.Relationships
			})
		AssociationReverseSliceToForm(
			"Folder",
			"RelationshipsWhoseNodeIsExpanded",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Folder) []*models.Relationship {
				return owner.RelationshipsWhoseNodeIsExpanded
			})
		AssociationReverseSliceToForm(
			"Library",
			"Relationships",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Library) []*models.Relationship {
				return owner.Relationships
			})
		AssociationReverseSliceToForm(
			"Library",
			"RelationshipsWhoseNodeIsExpanded",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.Library) []*models.Relationship {
				return owner.RelationshipsWhoseNodeIsExpanded
			})

	default:
		_ = instanceWithInferedType
	}
}
