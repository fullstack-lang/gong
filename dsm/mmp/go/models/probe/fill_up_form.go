// generated code - do not edit
package probe

import (
	"sort"
	"strings"

	form "github.com/fullstack-lang/gong/lib/form/go/models"

	"github.com/fullstack-lang/gong/dsm/mmp/go/models"
	capture "github.com/fullstack-lang/gong/dsm/capture/go/models"
	book "github.com/fullstack-lang/gong/dsm/book/go/models"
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
	case *models.BookTargetBookShape:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Book", inst.Book, formGroup, probe.stageOfInterest.BookStage.GetInstancesSet[*book.Book](), probe.formStage)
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

		StageSetAssociationReverseSliceToForm("models.DiagramMmp", "BookTargetBook_Shapes", inst, func() []*models.DiagramMmp { return probe.stageOfInterest.GetInstancesByOrder[*models.DiagramMmp]() }, func(owner *models.DiagramMmp) *[]*models.BookTargetBookShape { return &owner.BookTargetBook_Shapes }, formGroup, probe)
	case *models.BookTargetChapterShape:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Chapter", inst.Chapter, formGroup, probe.stageOfInterest.BookStage.GetInstancesSet[*book.Chapter](), probe.formStage)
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

		StageSetAssociationReverseSliceToForm("models.DiagramMmp", "BookTargetChapter_Shapes", inst, func() []*models.DiagramMmp { return probe.stageOfInterest.GetInstancesByOrder[*models.DiagramMmp]() }, func(owner *models.DiagramMmp) *[]*models.BookTargetChapterShape { return &owner.BookTargetChapter_Shapes }, formGroup, probe)
	case *models.BookTargetImageShape:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Image", inst.Image, formGroup, probe.stageOfInterest.BookStage.GetInstancesSet[*book.Image](), probe.formStage)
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

		StageSetAssociationReverseSliceToForm("models.DiagramMmp", "BookTargetImage_Shapes", inst, func() []*models.DiagramMmp { return probe.stageOfInterest.GetInstancesByOrder[*models.DiagramMmp]() }, func(owner *models.DiagramMmp) *[]*models.BookTargetImageShape { return &owner.BookTargetImage_Shapes }, formGroup, probe)
	case *models.BookTargetParagraphShape:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Paragraph", inst.Paragraph, formGroup, probe.stageOfInterest.BookStage.GetInstancesSet[*book.Paragraph](), probe.formStage)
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

		StageSetAssociationReverseSliceToForm("models.DiagramMmp", "BookTargetParagraph_Shapes", inst, func() []*models.DiagramMmp { return probe.stageOfInterest.GetInstancesByOrder[*models.DiagramMmp]() }, func(owner *models.DiagramMmp) *[]*models.BookTargetParagraphShape { return &owner.BookTargetParagraph_Shapes }, formGroup, probe)
	case *models.CaptureConceptSet:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetEnumStringFieldToForm("Kind", inst.Kind, formGroup, probe.formStage)
		StageSetBasicFieldtoForm("ComputedPrefix", inst.ComputedPrefix, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsExpanded", inst.IsExpanded, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.CaptureConceptSetShapes {
				if src.CaptureConceptSet == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.CaptureConceptSetShape", "CaptureConceptSet", refNames, formGroup, probe.formStage)
		}

		StageSetAssociationReverseSliceToForm("models.ContentCorrespondence", "CaptureConceptSets", inst, func() []*models.ContentCorrespondence { return probe.stageOfInterest.GetInstancesByOrder[*models.ContentCorrespondence]() }, func(owner *models.ContentCorrespondence) *[]*models.CaptureConceptSet { return &owner.CaptureConceptSets }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("models.DiagramCorrespondence", "CaptureConceptSets", inst, func() []*models.DiagramCorrespondence { return probe.stageOfInterest.GetInstancesByOrder[*models.DiagramCorrespondence]() }, func(owner *models.DiagramCorrespondence) *[]*models.CaptureConceptSet { return &owner.CaptureConceptSets }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("models.Library", "CaptureConceptSets", inst, func() []*models.Library { return probe.stageOfInterest.GetInstancesByOrder[*models.Library]() }, func(owner *models.Library) *[]*models.CaptureConceptSet { return &owner.CaptureConceptSets }, formGroup, probe)
	case *models.CaptureConceptSetShape:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("CaptureConceptSet", inst.CaptureConceptSet, formGroup, probe.stageOfInterest.GetInstancesSet[*models.CaptureConceptSet](), probe.formStage)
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

		StageSetAssociationReverseSliceToForm("models.DiagramMmp", "CaptureConceptSet_Shapes", inst, func() []*models.DiagramMmp { return probe.stageOfInterest.GetInstancesByOrder[*models.DiagramMmp]() }, func(owner *models.DiagramMmp) *[]*models.CaptureConceptSetShape { return &owner.CaptureConceptSet_Shapes }, formGroup, probe)
	case *models.CaptureConceptShape:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Concept", inst.Concept, formGroup, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.Concept](), probe.formStage)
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

		StageSetAssociationReverseSliceToForm("models.DiagramMmp", "CaptureConcept_Shapes", inst, func() []*models.DiagramMmp { return probe.stageOfInterest.GetInstancesByOrder[*models.DiagramMmp]() }, func(owner *models.DiagramMmp) *[]*models.CaptureConceptShape { return &owner.CaptureConcept_Shapes }, formGroup, probe)
	case *models.CaptureConcernShape:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Concern", inst.Concern, formGroup, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.Concern](), probe.formStage)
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

		StageSetAssociationReverseSliceToForm("models.DiagramMmp", "CaptureConcern_Shapes", inst, func() []*models.DiagramMmp { return probe.stageOfInterest.GetInstancesByOrder[*models.DiagramMmp]() }, func(owner *models.DiagramMmp) *[]*models.CaptureConcernShape { return &owner.CaptureConcern_Shapes }, formGroup, probe)
	case *models.CaptureDeliverableShape:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Deliverable", inst.Deliverable, formGroup, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.Deliverable](), probe.formStage)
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

		StageSetAssociationReverseSliceToForm("models.DiagramMmp", "CaptureDeliverable_Shapes", inst, func() []*models.DiagramMmp { return probe.stageOfInterest.GetInstancesByOrder[*models.DiagramMmp]() }, func(owner *models.DiagramMmp) *[]*models.CaptureDeliverableShape { return &owner.CaptureDeliverable_Shapes }, formGroup, probe)
	case *models.CaptureDiagramShape:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Diagram", inst.Diagram, formGroup, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.Diagram](), probe.formStage)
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

		StageSetAssociationReverseSliceToForm("models.DiagramMmp", "CaptureDiagram_Shapes", inst, func() []*models.DiagramMmp { return probe.stageOfInterest.GetInstancesByOrder[*models.DiagramMmp]() }, func(owner *models.DiagramMmp) *[]*models.CaptureDiagramShape { return &owner.CaptureDiagram_Shapes }, formGroup, probe)
	case *models.CaptureNoteShape:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Note", inst.Note, formGroup, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.Note](), probe.formStage)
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

		StageSetAssociationReverseSliceToForm("models.DiagramMmp", "CaptureNote_Shapes", inst, func() []*models.DiagramMmp { return probe.stageOfInterest.GetInstancesByOrder[*models.DiagramMmp]() }, func(owner *models.DiagramMmp) *[]*models.CaptureNoteShape { return &owner.CaptureNote_Shapes }, formGroup, probe)
	case *models.CaptureRequirementShape:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Requirement", inst.Requirement, formGroup, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.Requirement](), probe.formStage)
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

		StageSetAssociationReverseSliceToForm("models.DiagramMmp", "CaptureRequirement_Shapes", inst, func() []*models.DiagramMmp { return probe.stageOfInterest.GetInstancesByOrder[*models.DiagramMmp]() }, func(owner *models.DiagramMmp) *[]*models.CaptureRequirementShape { return &owner.CaptureRequirement_Shapes }, formGroup, probe)
	case *models.CaptureStakeholderShape:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Stakeholder", inst.Stakeholder, formGroup, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.Stakeholder](), probe.formStage)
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

		StageSetAssociationReverseSliceToForm("models.DiagramMmp", "CaptureStakeholder_Shapes", inst, func() []*models.DiagramMmp { return probe.stageOfInterest.GetInstancesByOrder[*models.DiagramMmp]() }, func(owner *models.DiagramMmp) *[]*models.CaptureStakeholderShape { return &owner.CaptureStakeholder_Shapes }, formGroup, probe)
	case *models.CaptureViewShape:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("View", inst.View, formGroup, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.View](), probe.formStage)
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

		StageSetAssociationReverseSliceToForm("models.DiagramMmp", "CaptureView_Shapes", inst, func() []*models.DiagramMmp { return probe.stageOfInterest.GetInstancesByOrder[*models.DiagramMmp]() }, func(owner *models.DiagramMmp) *[]*models.CaptureViewShape { return &owner.CaptureView_Shapes }, formGroup, probe)
	case *models.ContentCorrespondence:
		StageSetBasicFieldtoFormWithOptions("Name", inst.Name, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetEnumStringFieldToForm("Role", inst.Role, formGroup, probe.formStage)
		StageSetBasicFieldtoFormWithOptions("Rationale", inst.Rationale, probe.formStage, formGroup, true, false, 0, false, 0, false)
		AssociationSliceToForm("CaptureConceptSets", inst, &inst.CaptureConceptSets, formGroup, probe)
		StageSetAssociationSliceToForm("CaptureStakeholders", &inst.CaptureStakeholders, func() []*capture.Stakeholder { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Stakeholder]() }, "capture.Stakeholder", formGroup, probe)
		StageSetAssociationSliceToForm("CaptureConcerns", &inst.CaptureConcerns, func() []*capture.Concern { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Concern]() }, "capture.Concern", formGroup, probe)
		StageSetAssociationSliceToForm("CaptureDeliverables", &inst.CaptureDeliverables, func() []*capture.Deliverable { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Deliverable]() }, "capture.Deliverable", formGroup, probe)
		StageSetAssociationSliceToForm("CaptureRequirements", &inst.CaptureRequirements, func() []*capture.Requirement { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Requirement]() }, "capture.Requirement", formGroup, probe)
		StageSetAssociationSliceToForm("CaptureViews", &inst.CaptureViews, func() []*capture.View { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.View]() }, "capture.View", formGroup, probe)
		StageSetAssociationSliceToForm("CaptureConcepts", &inst.CaptureConcepts, func() []*capture.Concept { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Concept]() }, "capture.Concept", formGroup, probe)
		StageSetAssociationSliceToForm("CaptureNotes", &inst.CaptureNotes, func() []*capture.Note { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Note]() }, "capture.Note", formGroup, probe)
		StageSetAssociationSliceToForm("TargetBooks", &inst.TargetBooks, func() []*book.Book { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.Book]() }, "book.Book", formGroup, probe)
		StageSetAssociationSliceToForm("TargetChapters", &inst.TargetChapters, func() []*book.Chapter { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.Chapter]() }, "book.Chapter", formGroup, probe)
		StageSetAssociationSliceToForm("TargetParagraphs", &inst.TargetParagraphs, func() []*book.Paragraph { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.Paragraph]() }, "book.Paragraph", formGroup, probe)
		StageSetBasicFieldtoForm("ComputedPrefix", inst.ComputedPrefix, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsExpanded", inst.IsExpanded, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.ContentCorrespondenceShapes {
				if src.ContentCorrespondence == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.ContentCorrespondenceShape", "ContentCorrespondence", refNames, formGroup, probe.formStage)
		}

		StageSetAssociationReverseSliceToForm("models.DiagramMmp", "ContentCorrespondences", inst, func() []*models.DiagramMmp { return probe.stageOfInterest.GetInstancesByOrder[*models.DiagramMmp]() }, func(owner *models.DiagramMmp) *[]*models.ContentCorrespondence { return &owner.ContentCorrespondences }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("models.Library", "ContentCorrespondences", inst, func() []*models.Library { return probe.stageOfInterest.GetInstancesByOrder[*models.Library]() }, func(owner *models.Library) *[]*models.ContentCorrespondence { return &owner.ContentCorrespondences }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("models.Library", "ContentCorrespondencesWhoseNodeIsExpanded", inst, func() []*models.Library { return probe.stageOfInterest.GetInstancesByOrder[*models.Library]() }, func(owner *models.Library) *[]*models.ContentCorrespondence { return &owner.ContentCorrespondencesWhoseNodeIsExpanded }, formGroup, probe)
	case *models.ContentCorrespondenceShape:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("ContentCorrespondence", inst.ContentCorrespondence, formGroup, probe.stageOfInterest.GetInstancesSet[*models.ContentCorrespondence](), probe.formStage)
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

		StageSetAssociationReverseSliceToForm("models.DiagramMmp", "ContentCorrespondence_Shapes", inst, func() []*models.DiagramMmp { return probe.stageOfInterest.GetInstancesByOrder[*models.DiagramMmp]() }, func(owner *models.DiagramMmp) *[]*models.ContentCorrespondenceShape { return &owner.ContentCorrespondence_Shapes }, formGroup, probe)
	case *models.DiagramCorrespondence:
		StageSetBasicFieldtoFormWithOptions("Name", inst.Name, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetBasicFieldtoFormWithOptions("CaptionOverride", inst.CaptionOverride, probe.formStage, formGroup, true, false, 0, false, 0, false)
		AssociationSliceToForm("CaptureConceptSets", inst, &inst.CaptureConceptSets, formGroup, probe)
		StageSetAssociationSliceToForm("CaptureDiagrams", &inst.CaptureDiagrams, func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, "capture.Diagram", formGroup, probe)
		StageSetAssociationSliceToForm("TargetImages", &inst.TargetImages, func() []*book.Image { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.Image]() }, "book.Image", formGroup, probe)
		StageSetAssociationSliceToForm("TargetChapters", &inst.TargetChapters, func() []*book.Chapter { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.Chapter]() }, "book.Chapter", formGroup, probe)
		StageSetBasicFieldtoForm("ComputedPrefix", inst.ComputedPrefix, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsExpanded", inst.IsExpanded, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.DiagramCorrespondenceShapes {
				if src.DiagramCorrespondence == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.DiagramCorrespondenceShape", "DiagramCorrespondence", refNames, formGroup, probe.formStage)
		}

		StageSetAssociationReverseSliceToForm("models.DiagramMmp", "DiagramCorrespondences", inst, func() []*models.DiagramMmp { return probe.stageOfInterest.GetInstancesByOrder[*models.DiagramMmp]() }, func(owner *models.DiagramMmp) *[]*models.DiagramCorrespondence { return &owner.DiagramCorrespondences }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("models.Library", "DiagramCorrespondences", inst, func() []*models.Library { return probe.stageOfInterest.GetInstancesByOrder[*models.Library]() }, func(owner *models.Library) *[]*models.DiagramCorrespondence { return &owner.DiagramCorrespondences }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("models.Library", "DiagramCorrespondencesWhoseNodeIsExpanded", inst, func() []*models.Library { return probe.stageOfInterest.GetInstancesByOrder[*models.Library]() }, func(owner *models.Library) *[]*models.DiagramCorrespondence { return &owner.DiagramCorrespondencesWhoseNodeIsExpanded }, formGroup, probe)
	case *models.DiagramCorrespondenceShape:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("DiagramCorrespondence", inst.DiagramCorrespondence, formGroup, probe.stageOfInterest.GetInstancesSet[*models.DiagramCorrespondence](), probe.formStage)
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

		StageSetAssociationReverseSliceToForm("models.DiagramMmp", "DiagramCorrespondence_Shapes", inst, func() []*models.DiagramMmp { return probe.stageOfInterest.GetInstancesByOrder[*models.DiagramMmp]() }, func(owner *models.DiagramMmp) *[]*models.DiagramCorrespondenceShape { return &owner.DiagramCorrespondence_Shapes }, formGroup, probe)
	case *models.DiagramMmp:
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
		AssociationSliceToForm("ContentCorrespondences", inst, &inst.ContentCorrespondences, formGroup, probe)
		AssociationSliceToForm("ContentCorrespondence_Shapes", inst, &inst.ContentCorrespondence_Shapes, formGroup, probe)
		AssociationSliceToForm("DiagramCorrespondences", inst, &inst.DiagramCorrespondences, formGroup, probe)
		AssociationSliceToForm("DiagramCorrespondence_Shapes", inst, &inst.DiagramCorrespondence_Shapes, formGroup, probe)
		AssociationSliceToForm("CaptureConceptSet_Shapes", inst, &inst.CaptureConceptSet_Shapes, formGroup, probe)
		AssociationSliceToForm("CaptureStakeholder_Shapes", inst, &inst.CaptureStakeholder_Shapes, formGroup, probe)
		AssociationSliceToForm("CaptureConcern_Shapes", inst, &inst.CaptureConcern_Shapes, formGroup, probe)
		AssociationSliceToForm("CaptureDeliverable_Shapes", inst, &inst.CaptureDeliverable_Shapes, formGroup, probe)
		AssociationSliceToForm("CaptureRequirement_Shapes", inst, &inst.CaptureRequirement_Shapes, formGroup, probe)
		AssociationSliceToForm("CaptureView_Shapes", inst, &inst.CaptureView_Shapes, formGroup, probe)
		AssociationSliceToForm("CaptureConcept_Shapes", inst, &inst.CaptureConcept_Shapes, formGroup, probe)
		AssociationSliceToForm("CaptureNote_Shapes", inst, &inst.CaptureNote_Shapes, formGroup, probe)
		AssociationSliceToForm("CaptureDiagram_Shapes", inst, &inst.CaptureDiagram_Shapes, formGroup, probe)
		AssociationSliceToForm("BookTargetBook_Shapes", inst, &inst.BookTargetBook_Shapes, formGroup, probe)
		AssociationSliceToForm("BookTargetChapter_Shapes", inst, &inst.BookTargetChapter_Shapes, formGroup, probe)
		AssociationSliceToForm("BookTargetParagraph_Shapes", inst, &inst.BookTargetParagraph_Shapes, formGroup, probe)
		AssociationSliceToForm("BookTargetImage_Shapes", inst, &inst.BookTargetImage_Shapes, formGroup, probe)
		StageSetBasicFieldtoForm("IsCaptureElementsNodeExpanded", inst.IsCaptureElementsNodeExpanded, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsContentCorrespondencesNodeExpanded", inst.IsContentCorrespondencesNodeExpanded, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsDiagramCorrespondencesNodeExpanded", inst.IsDiagramCorrespondencesNodeExpanded, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsBookElementsNodeExpanded", inst.IsBookElementsNodeExpanded, probe.formStage, formGroup)

		StageSetAssociationReverseSliceToForm("models.Library", "Diagrams", inst, func() []*models.Library { return probe.stageOfInterest.GetInstancesByOrder[*models.Library]() }, func(owner *models.Library) *[]*models.DiagramMmp { return &owner.Diagrams }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("models.Library", "DiagramsWhoseNodeIsExpanded", inst, func() []*models.Library { return probe.stageOfInterest.GetInstancesByOrder[*models.Library]() }, func(owner *models.Library) *[]*models.DiagramMmp { return &owner.DiagramsWhoseNodeIsExpanded }, formGroup, probe)
	case *models.Library:
		StageSetBasicFieldtoFormWithOptions("Name", inst.Name, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetBasicFieldtoFormWithOptions("Description", inst.Description, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetEnumStringFieldToForm("Language", inst.Language, formGroup, probe.formStage)
		StageSetBasicFieldtoForm("ComputedPrefix", inst.ComputedPrefix, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsExpanded", inst.IsExpanded, probe.formStage, formGroup)
		AssociationSliceToForm("SubLibraries", inst, &inst.SubLibraries, formGroup, probe)
		AssociationSliceToForm("CaptureConceptSets", inst, &inst.CaptureConceptSets, formGroup, probe)
		AssociationSliceToForm("ContentCorrespondences", inst, &inst.ContentCorrespondences, formGroup, probe)
		AssociationSliceToForm("DiagramCorrespondences", inst, &inst.DiagramCorrespondences, formGroup, probe)
		AssociationSliceToForm("Diagrams", inst, &inst.Diagrams, formGroup, probe)
		StageSetBasicFieldtoForm("IsRootLibrary", inst.IsRootLibrary, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NbPixPerCharacter", inst.NbPixPerCharacter, probe.formStage, formGroup)
		StageSetBasicFieldtoFormWithOptions("LogoSVGFile", inst.LogoSVGFile, probe.formStage, formGroup, false, true, 600, true, 300, false)
		StageSetBasicFieldtoForm("IsSubLibrariesNodeExpanded", inst.IsSubLibrariesNodeExpanded, probe.formStage, formGroup)
		AssociationSliceToForm("SubLibrariesWhoseNodeIsExpanded", inst, &inst.SubLibrariesWhoseNodeIsExpanded, formGroup, probe)
		StageSetBasicFieldtoForm("IsConceptSetsNodeExpanded", inst.IsConceptSetsNodeExpanded, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsContentCorrespondencesNodeExpanded", inst.IsContentCorrespondencesNodeExpanded, probe.formStage, formGroup)
		AssociationSliceToForm("ContentCorrespondencesWhoseNodeIsExpanded", inst, &inst.ContentCorrespondencesWhoseNodeIsExpanded, formGroup, probe)
		StageSetBasicFieldtoForm("IsDiagramCorrespondencesNodeExpanded", inst.IsDiagramCorrespondencesNodeExpanded, probe.formStage, formGroup)
		AssociationSliceToForm("DiagramCorrespondencesWhoseNodeIsExpanded", inst, &inst.DiagramCorrespondencesWhoseNodeIsExpanded, formGroup, probe)
		StageSetBasicFieldtoForm("IsDiagramsNodeExpanded", inst.IsDiagramsNodeExpanded, probe.formStage, formGroup)
		AssociationSliceToForm("DiagramsWhoseNodeIsExpanded", inst, &inst.DiagramsWhoseNodeIsExpanded, formGroup, probe)
		StageSetBasicFieldtoForm("IsCaptureToBookNodeExpanded", inst.IsCaptureToBookNodeExpanded, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsBookToCaptureNodeExpanded", inst.IsBookToCaptureNodeExpanded, probe.formStage, formGroup)

		StageSetAssociationReverseSliceToForm("models.Library", "SubLibraries", inst, func() []*models.Library { return probe.stageOfInterest.GetInstancesByOrder[*models.Library]() }, func(owner *models.Library) *[]*models.Library { return &owner.SubLibraries }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("models.Library", "SubLibrariesWhoseNodeIsExpanded", inst, func() []*models.Library { return probe.stageOfInterest.GetInstancesByOrder[*models.Library]() }, func(owner *models.Library) *[]*models.Library { return &owner.SubLibrariesWhoseNodeIsExpanded }, formGroup, probe)
	case *capture.AnalysisNeed:
		StageSetBasicFieldtoFormWithOptions("Name", inst.Name, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetBasicFieldtoForm("ComputedPrefix", inst.ComputedPrefix, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsExpanded", inst.IsExpanded, probe.formStage, formGroup)

		if len(inst.IF_to_book_correspondences) > 0 {
			var names []string
			for _, rawElem := range inst.IF_to_book_correspondences {
				if targetInst, ok := capture.GongUnwrapInterface(rawElem); ok {
					names = append(names, targetInst.GetName())
				} else if revName, ok := StageSetUnwrapNamed(rawElem); ok {
					names = append(names, revName)
				}
			}
			if len(names) > 0 {
				div := (&form.FormDiv{Name: "IF_to_book_correspondences"}).Stage(probe.formStage)
				formGroup.FormDivs = append(formGroup.FormDivs, div)
				fld := (&form.FormField{
					Name:       "IF_to_book_correspondences",
					Label:      "IF_to_book_correspondences",
					IsDisabled: true,
					FormFieldString: (&form.FormFieldString{
						Name:  "IF_to_book_correspondences",
						Value: strings.Join(names, ", "),
					}).Stage(probe.formStage),
				}).Stage(probe.formStage)
				div.FormFields = append(div.FormFields, fld)
			}
		}

		StageSetAssociationReverseSliceToForm("capture.Library", "AnalysisNeeds", inst, func() []*capture.Library { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Library]() }, func(owner *capture.Library) *[]*capture.AnalysisNeed { return &owner.AnalysisNeeds }, formGroup, probe)
	case *capture.Concept:
		StageSetBasicFieldtoFormWithOptions("Name", inst.Name, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetBasicFieldtoForm("ComputedPrefix", inst.ComputedPrefix, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsExpanded", inst.IsExpanded, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("Tools", &inst.Tools, func() []*capture.Tool { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Tool]() }, "capture.Tool", formGroup, probe)

		if len(inst.IF_to_book_correspondences) > 0 {
			var names []string
			for _, rawElem := range inst.IF_to_book_correspondences {
				if targetInst, ok := capture.GongUnwrapInterface(rawElem); ok {
					names = append(names, targetInst.GetName())
				} else if revName, ok := StageSetUnwrapNamed(rawElem); ok {
					names = append(names, revName)
				}
			}
			if len(names) > 0 {
				div := (&form.FormDiv{Name: "IF_to_book_correspondences"}).Stage(probe.formStage)
				formGroup.FormDivs = append(formGroup.FormDivs, div)
				fld := (&form.FormField{
					Name:       "IF_to_book_correspondences",
					Label:      "IF_to_book_correspondences",
					IsDisabled: true,
					FormFieldString: (&form.FormFieldString{
						Name:  "IF_to_book_correspondences",
						Value: strings.Join(names, ", "),
					}).Stage(probe.formStage),
				}).Stage(probe.formStage)
				div.FormFields = append(div.FormFields, fld)
			}
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.CaptureConceptShapes {
				if src.Concept == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.CaptureConceptShape", "Concept", refNames, formGroup, probe.formStage)
		}

		StageSetAssociationReverseSliceToForm("models.ContentCorrespondence", "CaptureConcepts", inst, func() []*models.ContentCorrespondence { return probe.stageOfInterest.GetInstancesByOrder[*models.ContentCorrespondence]() }, func(owner *models.ContentCorrespondence) *[]*capture.Concept { return &owner.CaptureConcepts }, formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.CaptureStage.ConceptShapes {
				if src.Concept == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("capture.ConceptShape", "Concept", refNames, formGroup, probe.formStage)
		}

		StageSetAssociationReverseSliceToForm("capture.Deliverable", "Concepts", inst, func() []*capture.Deliverable { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Deliverable]() }, func(owner *capture.Deliverable) *[]*capture.Concept { return &owner.Concepts }, formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.CaptureStage.DeliverableConceptShapes {
				if src.Concept == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("capture.DeliverableConceptShape", "Concept", refNames, formGroup, probe.formStage)
		}

		StageSetAssociationReverseSliceToForm("capture.Diagram", "ConceptsWhoseNodeIsExpanded", inst, func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.Concept { return &owner.ConceptsWhoseNodeIsExpanded }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("capture.Diagram", "ConceptsWhoseViewsNodeIsExpanded", inst, func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.Concept { return &owner.ConceptsWhoseViewsNodeIsExpanded }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("capture.Diagram", "ConceptsWhoseDeliverablesNodeIsExpanded", inst, func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.Concept { return &owner.ConceptsWhoseDeliverablesNodeIsExpanded }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("capture.Diagram", "ConceptsWhoseRequirementsNodeIsExpanded", inst, func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.Concept { return &owner.ConceptsWhoseRequirementsNodeIsExpanded }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("capture.Diagram", "ConceptsWhoseNotesNodeIsExpanded", inst, func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.Concept { return &owner.ConceptsWhoseNotesNodeIsExpanded }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("capture.Library", "RootConcepts", inst, func() []*capture.Library { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Library]() }, func(owner *capture.Library) *[]*capture.Concept { return &owner.RootConcepts }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("capture.Note", "Concepts", inst, func() []*capture.Note { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Note]() }, func(owner *capture.Note) *[]*capture.Concept { return &owner.Concepts }, formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.CaptureStage.NoteConceptShapes {
				if src.Concept == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("capture.NoteConceptShape", "Concept", refNames, formGroup, probe.formStage)
		}

		StageSetAssociationReverseSliceToForm("capture.Requirement", "Concepts", inst, func() []*capture.Requirement { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Requirement]() }, func(owner *capture.Requirement) *[]*capture.Concept { return &owner.Concepts }, formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.CaptureStage.RequirementConceptShapes {
				if src.Concept == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("capture.RequirementConceptShape", "Concept", refNames, formGroup, probe.formStage)
		}

		StageSetAssociationReverseSliceToForm("capture.View", "Concepts", inst, func() []*capture.View { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.View]() }, func(owner *capture.View) *[]*capture.Concept { return &owner.Concepts }, formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.CaptureStage.ViewConceptShapes {
				if src.Concept == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("capture.ViewConceptShape", "Concept", refNames, formGroup, probe.formStage)
		}
	case *capture.ConceptShape:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Concept", inst.Concept, formGroup, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.Concept](), probe.formStage)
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

		StageSetAssociationReverseSliceToForm("capture.Diagram", "Concept_Shapes", inst, func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.ConceptShape { return &owner.Concept_Shapes }, formGroup, probe)
	case *capture.Concern:
		StageSetBasicFieldtoFormWithOptions("Name", inst.Name, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetBasicFieldtoForm("IDAirbus", inst.IDAirbus, probe.formStage, formGroup)
		StageSetEnumStringFieldToForm("Priority", inst.Priority, formGroup, probe.formStage)
		StageSetBasicFieldtoForm("ComputedPrefix", inst.ComputedPrefix, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsExpanded", inst.IsExpanded, probe.formStage, formGroup)
		StageSetBasicFieldtoFormWithOptions("Description", inst.Description, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetAssociationSliceToForm("SubConcerns", &inst.SubConcerns, func() []*capture.Concern { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Concern]() }, "capture.Concern", formGroup, probe)
		StageSetAssociationSliceToForm("Inputs", &inst.Inputs, func() []*capture.Deliverable { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Deliverable]() }, "capture.Deliverable", formGroup, probe)
		StageSetBasicFieldtoForm("IsInputsNodeExpanded", inst.IsInputsNodeExpanded, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("Outputs", &inst.Outputs, func() []*capture.Deliverable { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Deliverable]() }, "capture.Deliverable", formGroup, probe)
		StageSetBasicFieldtoForm("IsOutputsNodeExpanded", inst.IsOutputsNodeExpanded, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsWithCompletion", inst.IsWithCompletion, probe.formStage, formGroup)
		StageSetEnumStringFieldToForm("Completion", inst.Completion, formGroup, probe.formStage)

		if len(inst.IF_to_book_correspondences) > 0 {
			var names []string
			for _, rawElem := range inst.IF_to_book_correspondences {
				if targetInst, ok := capture.GongUnwrapInterface(rawElem); ok {
					names = append(names, targetInst.GetName())
				} else if revName, ok := StageSetUnwrapNamed(rawElem); ok {
					names = append(names, revName)
				}
			}
			if len(names) > 0 {
				div := (&form.FormDiv{Name: "IF_to_book_correspondences"}).Stage(probe.formStage)
				formGroup.FormDivs = append(formGroup.FormDivs, div)
				fld := (&form.FormField{
					Name:       "IF_to_book_correspondences",
					Label:      "IF_to_book_correspondences",
					IsDisabled: true,
					FormFieldString: (&form.FormFieldString{
						Name:  "IF_to_book_correspondences",
						Value: strings.Join(names, ", "),
					}).Stage(probe.formStage),
				}).Stage(probe.formStage)
				div.FormFields = append(div.FormFields, fld)
			}
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.CaptureConcernShapes {
				if src.Concern == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.CaptureConcernShape", "Concern", refNames, formGroup, probe.formStage)
		}

		StageSetAssociationReverseSliceToForm("models.ContentCorrespondence", "CaptureConcerns", inst, func() []*models.ContentCorrespondence { return probe.stageOfInterest.GetInstancesByOrder[*models.ContentCorrespondence]() }, func(owner *models.ContentCorrespondence) *[]*capture.Concern { return &owner.CaptureConcerns }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("capture.Concern", "SubConcerns", inst, func() []*capture.Concern { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Concern]() }, func(owner *capture.Concern) *[]*capture.Concern { return &owner.SubConcerns }, formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.CaptureStage.ConcernCompositionShapes {
				if src.Concern == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("capture.ConcernCompositionShape", "Concern", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.CaptureStage.ConcernInputShapes {
				if src.Concern == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("capture.ConcernInputShape", "Concern", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.CaptureStage.ConcernOutputShapes {
				if src.Concern == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("capture.ConcernOutputShape", "Concern", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.CaptureStage.ConcernShapes {
				if src.Concern == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("capture.ConcernShape", "Concern", refNames, formGroup, probe.formStage)
		}

		StageSetAssociationReverseSliceToForm("capture.Diagram", "ConcernsWhoseRequirementsNodeIsExpanded", inst, func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.Concern { return &owner.ConcernsWhoseRequirementsNodeIsExpanded }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("capture.Diagram", "ConcernsWhoseNodeIsExpanded", inst, func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.Concern { return &owner.ConcernsWhoseNodeIsExpanded }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("capture.Diagram", "ConcernsWhoseInputNodeIsExpanded", inst, func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.Concern { return &owner.ConcernsWhoseInputNodeIsExpanded }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("capture.Diagram", "ConcernsWhoseStakeholderNodeIsExpanded", inst, func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.Concern { return &owner.ConcernsWhoseStakeholderNodeIsExpanded }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("capture.Diagram", "ConcernssWhoseOutputNodeIsExpanded", inst, func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.Concern { return &owner.ConcernssWhoseOutputNodeIsExpanded }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("capture.Library", "RootConcerns", inst, func() []*capture.Library { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Library]() }, func(owner *capture.Library) *[]*capture.Concern { return &owner.RootConcerns }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("capture.Note", "Tasks", inst, func() []*capture.Note { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Note]() }, func(owner *capture.Note) *[]*capture.Concern { return &owner.Tasks }, formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.CaptureStage.NoteTaskShapes {
				if src.Task == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("capture.NoteTaskShape", "Task", refNames, formGroup, probe.formStage)
		}

		StageSetAssociationReverseSliceToForm("capture.Requirement", "Concerns", inst, func() []*capture.Requirement { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Requirement]() }, func(owner *capture.Requirement) *[]*capture.Concern { return &owner.Concerns }, formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.CaptureStage.RequirementConcernShapes {
				if src.Concern == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("capture.RequirementConcernShape", "Concern", refNames, formGroup, probe.formStage)
		}

		StageSetAssociationReverseSliceToForm("capture.Stakeholder", "Concerns", inst, func() []*capture.Stakeholder { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Stakeholder]() }, func(owner *capture.Stakeholder) *[]*capture.Concern { return &owner.Concerns }, formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.CaptureStage.StakeholderConcernShapes {
				if src.Concern == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("capture.StakeholderConcernShape", "Concern", refNames, formGroup, probe.formStage)
		}
	case *capture.ConcernCompositionShape:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Concern", inst.Concern, formGroup, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.Concern](), probe.formStage)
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
		StageSetAssociationSliceToForm("ControlPointShapes", &inst.ControlPointShapes, func() []*capture.ControlPointShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.ControlPointShape]() }, "capture.ControlPointShape", formGroup, probe)

		StageSetAssociationReverseSliceToForm("capture.Diagram", "ConcernComposition_Shapes", inst, func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.ConcernCompositionShape { return &owner.ConcernComposition_Shapes }, formGroup, probe)
	case *capture.ConcernInputShape:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Deliverable", inst.Deliverable, formGroup, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.Deliverable](), probe.formStage)
		StageSetAssociationFieldToForm("Concern", inst.Concern, formGroup, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.Concern](), probe.formStage)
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
		StageSetAssociationSliceToForm("ControlPointShapes", &inst.ControlPointShapes, func() []*capture.ControlPointShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.ControlPointShape]() }, "capture.ControlPointShape", formGroup, probe)

		StageSetAssociationReverseSliceToForm("capture.Diagram", "ConcernInputShapes", inst, func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.ConcernInputShape { return &owner.ConcernInputShapes }, formGroup, probe)
	case *capture.ConcernOutputShape:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Concern", inst.Concern, formGroup, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.Concern](), probe.formStage)
		StageSetAssociationFieldToForm("Deliverable", inst.Deliverable, formGroup, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.Deliverable](), probe.formStage)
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
		StageSetAssociationSliceToForm("ControlPointShapes", &inst.ControlPointShapes, func() []*capture.ControlPointShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.ControlPointShape]() }, "capture.ControlPointShape", formGroup, probe)

		StageSetAssociationReverseSliceToForm("capture.Diagram", "ConcernOutputShapes", inst, func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.ConcernOutputShape { return &owner.ConcernOutputShapes }, formGroup, probe)
	case *capture.ConcernShape:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Concern", inst.Concern, formGroup, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.Concern](), probe.formStage)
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

		StageSetAssociationReverseSliceToForm("capture.Diagram", "Concern_Shapes", inst, func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.ConcernShape { return &owner.Concern_Shapes }, formGroup, probe)
	case *capture.ControlPointShape:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("X_Relative", inst.X_Relative, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Y_Relative", inst.Y_Relative, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsStartShapeTheClosestShape", inst.IsStartShapeTheClosestShape, probe.formStage, formGroup)

		StageSetAssociationReverseSliceToForm("capture.ConcernCompositionShape", "ControlPointShapes", inst, func() []*capture.ConcernCompositionShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.ConcernCompositionShape]() }, func(owner *capture.ConcernCompositionShape) *[]*capture.ControlPointShape { return &owner.ControlPointShapes }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("capture.ConcernInputShape", "ControlPointShapes", inst, func() []*capture.ConcernInputShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.ConcernInputShape]() }, func(owner *capture.ConcernInputShape) *[]*capture.ControlPointShape { return &owner.ControlPointShapes }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("capture.ConcernOutputShape", "ControlPointShapes", inst, func() []*capture.ConcernOutputShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.ConcernOutputShape]() }, func(owner *capture.ConcernOutputShape) *[]*capture.ControlPointShape { return &owner.ControlPointShapes }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("capture.DeliverableCompositionShape", "ControlPointShapes", inst, func() []*capture.DeliverableCompositionShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.DeliverableCompositionShape]() }, func(owner *capture.DeliverableCompositionShape) *[]*capture.ControlPointShape { return &owner.ControlPointShapes }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("capture.DeliverableConceptShape", "ControlPointShapes", inst, func() []*capture.DeliverableConceptShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.DeliverableConceptShape]() }, func(owner *capture.DeliverableConceptShape) *[]*capture.ControlPointShape { return &owner.ControlPointShapes }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("capture.DeliverableViewShape", "ControlPointShapes", inst, func() []*capture.DeliverableViewShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.DeliverableViewShape]() }, func(owner *capture.DeliverableViewShape) *[]*capture.ControlPointShape { return &owner.ControlPointShapes }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("capture.NoteConceptShape", "ControlPointShapes", inst, func() []*capture.NoteConceptShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.NoteConceptShape]() }, func(owner *capture.NoteConceptShape) *[]*capture.ControlPointShape { return &owner.ControlPointShapes }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("capture.NoteDeliverableShape", "ControlPointShapes", inst, func() []*capture.NoteDeliverableShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.NoteDeliverableShape]() }, func(owner *capture.NoteDeliverableShape) *[]*capture.ControlPointShape { return &owner.ControlPointShapes }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("capture.NoteStakeholderShape", "ControlPointShapes", inst, func() []*capture.NoteStakeholderShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.NoteStakeholderShape]() }, func(owner *capture.NoteStakeholderShape) *[]*capture.ControlPointShape { return &owner.ControlPointShapes }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("capture.NoteTaskShape", "ControlPointShapes", inst, func() []*capture.NoteTaskShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.NoteTaskShape]() }, func(owner *capture.NoteTaskShape) *[]*capture.ControlPointShape { return &owner.ControlPointShapes }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("capture.NoteViewShape", "ControlPointShapes", inst, func() []*capture.NoteViewShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.NoteViewShape]() }, func(owner *capture.NoteViewShape) *[]*capture.ControlPointShape { return &owner.ControlPointShapes }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("capture.RequirementConceptShape", "ControlPointShapes", inst, func() []*capture.RequirementConceptShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.RequirementConceptShape]() }, func(owner *capture.RequirementConceptShape) *[]*capture.ControlPointShape { return &owner.ControlPointShapes }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("capture.RequirementConcernShape", "ControlPointShapes", inst, func() []*capture.RequirementConcernShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.RequirementConcernShape]() }, func(owner *capture.RequirementConcernShape) *[]*capture.ControlPointShape { return &owner.ControlPointShapes }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("capture.RequirementViewShape", "ControlPointShapes", inst, func() []*capture.RequirementViewShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.RequirementViewShape]() }, func(owner *capture.RequirementViewShape) *[]*capture.ControlPointShape { return &owner.ControlPointShapes }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("capture.StakeholderCompositionShape", "ControlPointShapes", inst, func() []*capture.StakeholderCompositionShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.StakeholderCompositionShape]() }, func(owner *capture.StakeholderCompositionShape) *[]*capture.ControlPointShape { return &owner.ControlPointShapes }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("capture.StakeholderConcernShape", "ControlPointShapes", inst, func() []*capture.StakeholderConcernShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.StakeholderConcernShape]() }, func(owner *capture.StakeholderConcernShape) *[]*capture.ControlPointShape { return &owner.ControlPointShapes }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("capture.ViewConceptShape", "ControlPointShapes", inst, func() []*capture.ViewConceptShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.ViewConceptShape]() }, func(owner *capture.ViewConceptShape) *[]*capture.ControlPointShape { return &owner.ControlPointShapes }, formGroup, probe)
	case *capture.Deliverable:
		StageSetBasicFieldtoFormWithOptions("Name", inst.Name, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetBasicFieldtoForm("ComputedPrefix", inst.ComputedPrefix, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsExpanded", inst.IsExpanded, probe.formStage, formGroup)
		StageSetBasicFieldtoFormWithOptions("Description", inst.Description, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetAssociationSliceToForm("SubDeliverables", &inst.SubDeliverables, func() []*capture.Deliverable { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Deliverable]() }, "capture.Deliverable", formGroup, probe)
		StageSetBasicFieldtoForm("IsProducersNodeExpanded", inst.IsProducersNodeExpanded, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsConsumersNodeExpanded", inst.IsConsumersNodeExpanded, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("Views", &inst.Views, func() []*capture.View { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.View]() }, "capture.View", formGroup, probe)
		StageSetAssociationSliceToForm("Concepts", &inst.Concepts, func() []*capture.Concept { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Concept]() }, "capture.Concept", formGroup, probe)

		if len(inst.IF_to_book_correspondences) > 0 {
			var names []string
			for _, rawElem := range inst.IF_to_book_correspondences {
				if targetInst, ok := capture.GongUnwrapInterface(rawElem); ok {
					names = append(names, targetInst.GetName())
				} else if revName, ok := StageSetUnwrapNamed(rawElem); ok {
					names = append(names, revName)
				}
			}
			if len(names) > 0 {
				div := (&form.FormDiv{Name: "IF_to_book_correspondences"}).Stage(probe.formStage)
				formGroup.FormDivs = append(formGroup.FormDivs, div)
				fld := (&form.FormField{
					Name:       "IF_to_book_correspondences",
					Label:      "IF_to_book_correspondences",
					IsDisabled: true,
					FormFieldString: (&form.FormFieldString{
						Name:  "IF_to_book_correspondences",
						Value: strings.Join(names, ", "),
					}).Stage(probe.formStage),
				}).Stage(probe.formStage)
				div.FormFields = append(div.FormFields, fld)
			}
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.CaptureDeliverableShapes {
				if src.Deliverable == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.CaptureDeliverableShape", "Deliverable", refNames, formGroup, probe.formStage)
		}

		StageSetAssociationReverseSliceToForm("models.ContentCorrespondence", "CaptureDeliverables", inst, func() []*models.ContentCorrespondence { return probe.stageOfInterest.GetInstancesByOrder[*models.ContentCorrespondence]() }, func(owner *models.ContentCorrespondence) *[]*capture.Deliverable { return &owner.CaptureDeliverables }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("capture.Concern", "Inputs", inst, func() []*capture.Concern { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Concern]() }, func(owner *capture.Concern) *[]*capture.Deliverable { return &owner.Inputs }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("capture.Concern", "Outputs", inst, func() []*capture.Concern { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Concern]() }, func(owner *capture.Concern) *[]*capture.Deliverable { return &owner.Outputs }, formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.CaptureStage.ConcernInputShapes {
				if src.Deliverable == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("capture.ConcernInputShape", "Deliverable", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.CaptureStage.ConcernOutputShapes {
				if src.Deliverable == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("capture.ConcernOutputShape", "Deliverable", refNames, formGroup, probe.formStage)
		}

		StageSetAssociationReverseSliceToForm("capture.Deliverable", "SubDeliverables", inst, func() []*capture.Deliverable { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Deliverable]() }, func(owner *capture.Deliverable) *[]*capture.Deliverable { return &owner.SubDeliverables }, formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.CaptureStage.DeliverableCompositionShapes {
				if src.Deliverable == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("capture.DeliverableCompositionShape", "Deliverable", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.CaptureStage.DeliverableConceptShapes {
				if src.Deliverable == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("capture.DeliverableConceptShape", "Deliverable", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.CaptureStage.DeliverableShapes {
				if src.Deliverable == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("capture.DeliverableShape", "Deliverable", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.CaptureStage.DeliverableViewShapes {
				if src.Deliverable == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("capture.DeliverableViewShape", "Deliverable", refNames, formGroup, probe.formStage)
		}

		StageSetAssociationReverseSliceToForm("capture.Diagram", "DeliverablesWhoseNodeIsExpanded", inst, func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.Deliverable { return &owner.DeliverablesWhoseNodeIsExpanded }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("capture.Diagram", "DeliverablesWhoseViewsNodeIsExpanded", inst, func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.Deliverable { return &owner.DeliverablesWhoseViewsNodeIsExpanded }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("capture.Diagram", "DeliverablesWhoseConceptsNodeIsExpanded", inst, func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.Deliverable { return &owner.DeliverablesWhoseConceptsNodeIsExpanded }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("capture.Library", "RootDeliverables", inst, func() []*capture.Library { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Library]() }, func(owner *capture.Library) *[]*capture.Deliverable { return &owner.RootDeliverables }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("capture.Note", "Deliverables", inst, func() []*capture.Note { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Note]() }, func(owner *capture.Note) *[]*capture.Deliverable { return &owner.Deliverables }, formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.CaptureStage.NoteDeliverableShapes {
				if src.Deliverable == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("capture.NoteDeliverableShape", "Deliverable", refNames, formGroup, probe.formStage)
		}
	case *capture.DeliverableCompositionShape:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Deliverable", inst.Deliverable, formGroup, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.Deliverable](), probe.formStage)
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
		StageSetAssociationSliceToForm("ControlPointShapes", &inst.ControlPointShapes, func() []*capture.ControlPointShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.ControlPointShape]() }, "capture.ControlPointShape", formGroup, probe)

		StageSetAssociationReverseSliceToForm("capture.Diagram", "DeliverableComposition_Shapes", inst, func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.DeliverableCompositionShape { return &owner.DeliverableComposition_Shapes }, formGroup, probe)
	case *capture.DeliverableConceptShape:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Deliverable", inst.Deliverable, formGroup, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.Deliverable](), probe.formStage)
		StageSetAssociationFieldToForm("Concept", inst.Concept, formGroup, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.Concept](), probe.formStage)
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
		StageSetAssociationSliceToForm("ControlPointShapes", &inst.ControlPointShapes, func() []*capture.ControlPointShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.ControlPointShape]() }, "capture.ControlPointShape", formGroup, probe)

		StageSetAssociationReverseSliceToForm("capture.Diagram", "DeliverableConceptShapes", inst, func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.DeliverableConceptShape { return &owner.DeliverableConceptShapes }, formGroup, probe)
	case *capture.DeliverableShape:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Deliverable", inst.Deliverable, formGroup, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.Deliverable](), probe.formStage)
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

		StageSetAssociationReverseSliceToForm("capture.Diagram", "Deliverable_Shapes", inst, func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.DeliverableShape { return &owner.Deliverable_Shapes }, formGroup, probe)
	case *capture.DeliverableViewShape:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Deliverable", inst.Deliverable, formGroup, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.Deliverable](), probe.formStage)
		StageSetAssociationFieldToForm("View", inst.View, formGroup, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.View](), probe.formStage)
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
		StageSetAssociationSliceToForm("ControlPointShapes", &inst.ControlPointShapes, func() []*capture.ControlPointShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.ControlPointShape]() }, "capture.ControlPointShape", formGroup, probe)

		StageSetAssociationReverseSliceToForm("capture.Diagram", "DeliverableViewShapes", inst, func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.DeliverableViewShape { return &owner.DeliverableViewShapes }, formGroup, probe)
	case *capture.Diagram:
		StageSetBasicFieldtoFormWithOptions("Name", inst.Name, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetBasicFieldtoForm("ComputedPrefix", inst.ComputedPrefix, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsExpanded", inst.IsExpanded, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsChecked", inst.IsChecked, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsEditable_", inst.IsEditable_, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsShowPivotCorrespondences", inst.IsShowPivotCorrespondences, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("ShowPrefix", inst.ShowPrefix, probe.formStage, formGroup)

		if len(inst.IF_to_book_correspondences) > 0 {
			var names []string
			for _, rawElem := range inst.IF_to_book_correspondences {
				if targetInst, ok := capture.GongUnwrapInterface(rawElem); ok {
					names = append(names, targetInst.GetName())
				} else if revName, ok := StageSetUnwrapNamed(rawElem); ok {
					names = append(names, revName)
				}
			}
			if len(names) > 0 {
				div := (&form.FormDiv{Name: "IF_to_book_correspondences"}).Stage(probe.formStage)
				formGroup.FormDivs = append(formGroup.FormDivs, div)
				fld := (&form.FormField{
					Name:       "IF_to_book_correspondences",
					Label:      "IF_to_book_correspondences",
					IsDisabled: true,
					FormFieldString: (&form.FormFieldString{
						Name:  "IF_to_book_correspondences",
						Value: strings.Join(names, ", "),
					}).Stage(probe.formStage),
				}).Stage(probe.formStage)
				div.FormFields = append(div.FormFields, fld)
			}
		}
		StageSetBasicFieldtoForm("DefaultBoxWidth", inst.DefaultBoxWidth, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("DefaultBoxHeigth", inst.DefaultBoxHeigth, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Width", inst.Width, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Height", inst.Height, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("ConcernsWhoseRequirementsNodeIsExpanded", &inst.ConcernsWhoseRequirementsNodeIsExpanded, func() []*capture.Concern { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Concern]() }, "capture.Concern", formGroup, probe)
		StageSetBasicFieldtoForm("IsRequirementsNodeExpanded", inst.IsRequirementsNodeExpanded, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsViewsNodeExpanded", inst.IsViewsNodeExpanded, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsConceptsNodeExpanded", inst.IsConceptsNodeExpanded, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("Deliverable_Shapes", &inst.Deliverable_Shapes, func() []*capture.DeliverableShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.DeliverableShape]() }, "capture.DeliverableShape", formGroup, probe)
		StageSetAssociationSliceToForm("DeliverablesWhoseNodeIsExpanded", &inst.DeliverablesWhoseNodeIsExpanded, func() []*capture.Deliverable { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Deliverable]() }, "capture.Deliverable", formGroup, probe)
		StageSetAssociationSliceToForm("DeliverablesWhoseViewsNodeIsExpanded", &inst.DeliverablesWhoseViewsNodeIsExpanded, func() []*capture.Deliverable { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Deliverable]() }, "capture.Deliverable", formGroup, probe)
		StageSetAssociationSliceToForm("DeliverablesWhoseConceptsNodeIsExpanded", &inst.DeliverablesWhoseConceptsNodeIsExpanded, func() []*capture.Deliverable { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Deliverable]() }, "capture.Deliverable", formGroup, probe)
		StageSetBasicFieldtoForm("IsPBSNodeExpanded", inst.IsPBSNodeExpanded, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("DeliverableComposition_Shapes", &inst.DeliverableComposition_Shapes, func() []*capture.DeliverableCompositionShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.DeliverableCompositionShape]() }, "capture.DeliverableCompositionShape", formGroup, probe)
		StageSetBasicFieldtoForm("IsConcernsNodeExpanded", inst.IsConcernsNodeExpanded, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("Concern_Shapes", &inst.Concern_Shapes, func() []*capture.ConcernShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.ConcernShape]() }, "capture.ConcernShape", formGroup, probe)
		StageSetAssociationSliceToForm("ConcernsWhoseNodeIsExpanded", &inst.ConcernsWhoseNodeIsExpanded, func() []*capture.Concern { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Concern]() }, "capture.Concern", formGroup, probe)
		StageSetAssociationSliceToForm("ConcernsWhoseInputNodeIsExpanded", &inst.ConcernsWhoseInputNodeIsExpanded, func() []*capture.Concern { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Concern]() }, "capture.Concern", formGroup, probe)
		StageSetAssociationSliceToForm("ConcernsWhoseStakeholderNodeIsExpanded", &inst.ConcernsWhoseStakeholderNodeIsExpanded, func() []*capture.Concern { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Concern]() }, "capture.Concern", formGroup, probe)
		StageSetAssociationSliceToForm("ConcernssWhoseOutputNodeIsExpanded", &inst.ConcernssWhoseOutputNodeIsExpanded, func() []*capture.Concern { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Concern]() }, "capture.Concern", formGroup, probe)
		StageSetAssociationSliceToForm("ConcernComposition_Shapes", &inst.ConcernComposition_Shapes, func() []*capture.ConcernCompositionShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.ConcernCompositionShape]() }, "capture.ConcernCompositionShape", formGroup, probe)
		StageSetAssociationSliceToForm("ConcernInputShapes", &inst.ConcernInputShapes, func() []*capture.ConcernInputShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.ConcernInputShape]() }, "capture.ConcernInputShape", formGroup, probe)
		StageSetAssociationSliceToForm("ConcernOutputShapes", &inst.ConcernOutputShapes, func() []*capture.ConcernOutputShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.ConcernOutputShape]() }, "capture.ConcernOutputShape", formGroup, probe)
		StageSetAssociationSliceToForm("Note_Shapes", &inst.Note_Shapes, func() []*capture.NoteShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.NoteShape]() }, "capture.NoteShape", formGroup, probe)
		StageSetAssociationSliceToForm("NotesWhoseNodeIsExpanded", &inst.NotesWhoseNodeIsExpanded, func() []*capture.Note { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Note]() }, "capture.Note", formGroup, probe)
		StageSetBasicFieldtoForm("IsNotesNodeExpanded", inst.IsNotesNodeExpanded, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("NoteDeliverableShapes", &inst.NoteDeliverableShapes, func() []*capture.NoteDeliverableShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.NoteDeliverableShape]() }, "capture.NoteDeliverableShape", formGroup, probe)
		StageSetAssociationSliceToForm("NoteTaskShapes", &inst.NoteTaskShapes, func() []*capture.NoteTaskShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.NoteTaskShape]() }, "capture.NoteTaskShape", formGroup, probe)
		StageSetAssociationSliceToForm("NoteResourceShapes", &inst.NoteResourceShapes, func() []*capture.NoteStakeholderShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.NoteStakeholderShape]() }, "capture.NoteStakeholderShape", formGroup, probe)
		StageSetAssociationSliceToForm("NoteViewShapes", &inst.NoteViewShapes, func() []*capture.NoteViewShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.NoteViewShape]() }, "capture.NoteViewShape", formGroup, probe)
		StageSetAssociationSliceToForm("NoteConceptShapes", &inst.NoteConceptShapes, func() []*capture.NoteConceptShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.NoteConceptShape]() }, "capture.NoteConceptShape", formGroup, probe)
		StageSetAssociationSliceToForm("Stakeholder_Shapes", &inst.Stakeholder_Shapes, func() []*capture.StakeholderShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.StakeholderShape]() }, "capture.StakeholderShape", formGroup, probe)
		StageSetAssociationSliceToForm("ResourcesWhoseNodeIsExpanded", &inst.ResourcesWhoseNodeIsExpanded, func() []*capture.Stakeholder { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Stakeholder]() }, "capture.Stakeholder", formGroup, probe)
		StageSetBasicFieldtoForm("IsStakeholdersNodeExpanded", inst.IsStakeholdersNodeExpanded, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("ResourceComposition_Shapes", &inst.ResourceComposition_Shapes, func() []*capture.StakeholderCompositionShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.StakeholderCompositionShape]() }, "capture.StakeholderCompositionShape", formGroup, probe)
		StageSetAssociationSliceToForm("StakeholderConcernShapes", &inst.StakeholderConcernShapes, func() []*capture.StakeholderConcernShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.StakeholderConcernShape]() }, "capture.StakeholderConcernShape", formGroup, probe)
		StageSetAssociationSliceToForm("Requirement_Shapes", &inst.Requirement_Shapes, func() []*capture.RequirementShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.RequirementShape]() }, "capture.RequirementShape", formGroup, probe)
		StageSetAssociationSliceToForm("RequirementsWhoseNodeIsExpanded", &inst.RequirementsWhoseNodeIsExpanded, func() []*capture.Requirement { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Requirement]() }, "capture.Requirement", formGroup, probe)
		StageSetAssociationSliceToForm("RequirementsWhoseConcernsNodeIsExpanded", &inst.RequirementsWhoseConcernsNodeIsExpanded, func() []*capture.Requirement { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Requirement]() }, "capture.Requirement", formGroup, probe)
		StageSetAssociationSliceToForm("RequirementsWhoseViewsNodeIsExpanded", &inst.RequirementsWhoseViewsNodeIsExpanded, func() []*capture.Requirement { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Requirement]() }, "capture.Requirement", formGroup, probe)
		StageSetAssociationSliceToForm("RequirementsWhoseConceptsNodeIsExpanded", &inst.RequirementsWhoseConceptsNodeIsExpanded, func() []*capture.Requirement { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Requirement]() }, "capture.Requirement", formGroup, probe)
		StageSetAssociationSliceToForm("RequirementConcernShapes", &inst.RequirementConcernShapes, func() []*capture.RequirementConcernShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.RequirementConcernShape]() }, "capture.RequirementConcernShape", formGroup, probe)
		StageSetAssociationSliceToForm("RequirementViewShapes", &inst.RequirementViewShapes, func() []*capture.RequirementViewShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.RequirementViewShape]() }, "capture.RequirementViewShape", formGroup, probe)
		StageSetAssociationSliceToForm("RequirementConceptShapes", &inst.RequirementConceptShapes, func() []*capture.RequirementConceptShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.RequirementConceptShape]() }, "capture.RequirementConceptShape", formGroup, probe)
		StageSetAssociationSliceToForm("View_Shapes", &inst.View_Shapes, func() []*capture.ViewShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.ViewShape]() }, "capture.ViewShape", formGroup, probe)
		StageSetAssociationSliceToForm("ViewsWhoseNodeIsExpanded", &inst.ViewsWhoseNodeIsExpanded, func() []*capture.View { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.View]() }, "capture.View", formGroup, probe)
		StageSetAssociationSliceToForm("ViewsWhoseDeliverablesNodeIsExpanded", &inst.ViewsWhoseDeliverablesNodeIsExpanded, func() []*capture.View { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.View]() }, "capture.View", formGroup, probe)
		StageSetAssociationSliceToForm("ViewsWhoseConceptsNodeIsExpanded", &inst.ViewsWhoseConceptsNodeIsExpanded, func() []*capture.View { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.View]() }, "capture.View", formGroup, probe)
		StageSetAssociationSliceToForm("ViewsWhoseRequirementsNodeIsExpanded", &inst.ViewsWhoseRequirementsNodeIsExpanded, func() []*capture.View { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.View]() }, "capture.View", formGroup, probe)
		StageSetAssociationSliceToForm("ViewsWhoseNotesNodeIsExpanded", &inst.ViewsWhoseNotesNodeIsExpanded, func() []*capture.View { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.View]() }, "capture.View", formGroup, probe)
		StageSetAssociationSliceToForm("DeliverableViewShapes", &inst.DeliverableViewShapes, func() []*capture.DeliverableViewShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.DeliverableViewShape]() }, "capture.DeliverableViewShape", formGroup, probe)
		StageSetAssociationSliceToForm("ViewConceptShapes", &inst.ViewConceptShapes, func() []*capture.ViewConceptShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.ViewConceptShape]() }, "capture.ViewConceptShape", formGroup, probe)
		StageSetAssociationSliceToForm("Concept_Shapes", &inst.Concept_Shapes, func() []*capture.ConceptShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.ConceptShape]() }, "capture.ConceptShape", formGroup, probe)
		StageSetAssociationSliceToForm("ConceptsWhoseNodeIsExpanded", &inst.ConceptsWhoseNodeIsExpanded, func() []*capture.Concept { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Concept]() }, "capture.Concept", formGroup, probe)
		StageSetAssociationSliceToForm("ConceptsWhoseViewsNodeIsExpanded", &inst.ConceptsWhoseViewsNodeIsExpanded, func() []*capture.Concept { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Concept]() }, "capture.Concept", formGroup, probe)
		StageSetAssociationSliceToForm("ConceptsWhoseDeliverablesNodeIsExpanded", &inst.ConceptsWhoseDeliverablesNodeIsExpanded, func() []*capture.Concept { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Concept]() }, "capture.Concept", formGroup, probe)
		StageSetAssociationSliceToForm("ConceptsWhoseRequirementsNodeIsExpanded", &inst.ConceptsWhoseRequirementsNodeIsExpanded, func() []*capture.Concept { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Concept]() }, "capture.Concept", formGroup, probe)
		StageSetAssociationSliceToForm("ConceptsWhoseNotesNodeIsExpanded", &inst.ConceptsWhoseNotesNodeIsExpanded, func() []*capture.Concept { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Concept]() }, "capture.Concept", formGroup, probe)
		StageSetAssociationSliceToForm("DeliverableConceptShapes", &inst.DeliverableConceptShapes, func() []*capture.DeliverableConceptShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.DeliverableConceptShape]() }, "capture.DeliverableConceptShape", formGroup, probe)
		StageSetAssociationSliceToForm("Library_Shapes", &inst.Library_Shapes, func() []*capture.LibraryShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.LibraryShape]() }, "capture.LibraryShape", formGroup, probe)
		StageSetBasicFieldtoForm("IsLibrariesNodeExpanded", inst.IsLibrariesNodeExpanded, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("LibrariesWhoseNodeIsExpanded", &inst.LibrariesWhoseNodeIsExpanded, func() []*capture.Library { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Library]() }, "capture.Library", formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.CaptureDiagramShapes {
				if src.Diagram == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.CaptureDiagramShape", "Diagram", refNames, formGroup, probe.formStage)
		}

		StageSetAssociationReverseSliceToForm("models.DiagramCorrespondence", "CaptureDiagrams", inst, func() []*models.DiagramCorrespondence { return probe.stageOfInterest.GetInstancesByOrder[*models.DiagramCorrespondence]() }, func(owner *models.DiagramCorrespondence) *[]*capture.Diagram { return &owner.CaptureDiagrams }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("capture.Library", "Diagrams", inst, func() []*capture.Library { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Library]() }, func(owner *capture.Library) *[]*capture.Diagram { return &owner.Diagrams }, formGroup, probe)
	case *capture.Library:
		StageSetBasicFieldtoFormWithOptions("Name", inst.Name, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetBasicFieldtoForm("IsRootLibrary", inst.IsRootLibrary, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("ComputedPrefix", inst.ComputedPrefix, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsExpanded", inst.IsExpanded, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("RootDeliverables", &inst.RootDeliverables, func() []*capture.Deliverable { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Deliverable]() }, "capture.Deliverable", formGroup, probe)
		StageSetAssociationSliceToForm("RootConcerns", &inst.RootConcerns, func() []*capture.Concern { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Concern]() }, "capture.Concern", formGroup, probe)
		StageSetAssociationSliceToForm("RootStakeholders", &inst.RootStakeholders, func() []*capture.Stakeholder { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Stakeholder]() }, "capture.Stakeholder", formGroup, probe)
		StageSetAssociationSliceToForm("RootRequirements", &inst.RootRequirements, func() []*capture.Requirement { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Requirement]() }, "capture.Requirement", formGroup, probe)
		StageSetAssociationSliceToForm("RootViews", &inst.RootViews, func() []*capture.View { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.View]() }, "capture.View", formGroup, probe)
		StageSetAssociationSliceToForm("RootConcepts", &inst.RootConcepts, func() []*capture.Concept { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Concept]() }, "capture.Concept", formGroup, probe)
		StageSetAssociationSliceToForm("AnalysisNeeds", &inst.AnalysisNeeds, func() []*capture.AnalysisNeed { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.AnalysisNeed]() }, "capture.AnalysisNeed", formGroup, probe)
		StageSetAssociationSliceToForm("Notes", &inst.Notes, func() []*capture.Note { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Note]() }, "capture.Note", formGroup, probe)
		StageSetAssociationSliceToForm("Diagrams", &inst.Diagrams, func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, "capture.Diagram", formGroup, probe)
		StageSetAssociationSliceToForm("SubLibraries", &inst.SubLibraries, func() []*capture.Library { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Library]() }, "capture.Library", formGroup, probe)
		StageSetBasicFieldtoForm("NbPixPerCharacter", inst.NbPixPerCharacter, probe.formStage, formGroup)

		StageSetAssociationReverseSliceToForm("capture.Diagram", "LibrariesWhoseNodeIsExpanded", inst, func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.Library { return &owner.LibrariesWhoseNodeIsExpanded }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("capture.Library", "SubLibraries", inst, func() []*capture.Library { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Library]() }, func(owner *capture.Library) *[]*capture.Library { return &owner.SubLibraries }, formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.CaptureStage.LibraryShapes {
				if src.Library == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("capture.LibraryShape", "Library", refNames, formGroup, probe.formStage)
		}
	case *capture.LibraryShape:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Library", inst.Library, formGroup, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.Library](), probe.formStage)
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

		StageSetAssociationReverseSliceToForm("capture.Diagram", "Library_Shapes", inst, func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.LibraryShape { return &owner.Library_Shapes }, formGroup, probe)
	case *capture.Note:
		StageSetBasicFieldtoFormWithOptions("Name", inst.Name, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetBasicFieldtoForm("ComputedPrefix", inst.ComputedPrefix, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsExpanded", inst.IsExpanded, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("Deliverables", &inst.Deliverables, func() []*capture.Deliverable { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Deliverable]() }, "capture.Deliverable", formGroup, probe)
		StageSetAssociationSliceToForm("Tasks", &inst.Tasks, func() []*capture.Concern { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Concern]() }, "capture.Concern", formGroup, probe)
		StageSetAssociationSliceToForm("Resources", &inst.Resources, func() []*capture.Stakeholder { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Stakeholder]() }, "capture.Stakeholder", formGroup, probe)
		StageSetAssociationSliceToForm("Views", &inst.Views, func() []*capture.View { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.View]() }, "capture.View", formGroup, probe)
		StageSetAssociationSliceToForm("Concepts", &inst.Concepts, func() []*capture.Concept { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Concept]() }, "capture.Concept", formGroup, probe)

		if len(inst.IF_to_book_correspondences) > 0 {
			var names []string
			for _, rawElem := range inst.IF_to_book_correspondences {
				if targetInst, ok := capture.GongUnwrapInterface(rawElem); ok {
					names = append(names, targetInst.GetName())
				} else if revName, ok := StageSetUnwrapNamed(rawElem); ok {
					names = append(names, revName)
				}
			}
			if len(names) > 0 {
				div := (&form.FormDiv{Name: "IF_to_book_correspondences"}).Stage(probe.formStage)
				formGroup.FormDivs = append(formGroup.FormDivs, div)
				fld := (&form.FormField{
					Name:       "IF_to_book_correspondences",
					Label:      "IF_to_book_correspondences",
					IsDisabled: true,
					FormFieldString: (&form.FormFieldString{
						Name:  "IF_to_book_correspondences",
						Value: strings.Join(names, ", "),
					}).Stage(probe.formStage),
				}).Stage(probe.formStage)
				div.FormFields = append(div.FormFields, fld)
			}
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.CaptureNoteShapes {
				if src.Note == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.CaptureNoteShape", "Note", refNames, formGroup, probe.formStage)
		}

		StageSetAssociationReverseSliceToForm("models.ContentCorrespondence", "CaptureNotes", inst, func() []*models.ContentCorrespondence { return probe.stageOfInterest.GetInstancesByOrder[*models.ContentCorrespondence]() }, func(owner *models.ContentCorrespondence) *[]*capture.Note { return &owner.CaptureNotes }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("capture.Diagram", "NotesWhoseNodeIsExpanded", inst, func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.Note { return &owner.NotesWhoseNodeIsExpanded }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("capture.Library", "Notes", inst, func() []*capture.Library { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Library]() }, func(owner *capture.Library) *[]*capture.Note { return &owner.Notes }, formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.CaptureStage.NoteConceptShapes {
				if src.Note == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("capture.NoteConceptShape", "Note", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.CaptureStage.NoteDeliverableShapes {
				if src.Note == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("capture.NoteDeliverableShape", "Note", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.CaptureStage.NoteShapes {
				if src.Note == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("capture.NoteShape", "Note", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.CaptureStage.NoteStakeholderShapes {
				if src.Note == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("capture.NoteStakeholderShape", "Note", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.CaptureStage.NoteTaskShapes {
				if src.Note == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("capture.NoteTaskShape", "Note", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.CaptureStage.NoteViewShapes {
				if src.Note == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("capture.NoteViewShape", "Note", refNames, formGroup, probe.formStage)
		}
	case *capture.NoteConceptShape:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Note", inst.Note, formGroup, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.Note](), probe.formStage)
		StageSetAssociationFieldToForm("Concept", inst.Concept, formGroup, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.Concept](), probe.formStage)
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
		StageSetAssociationSliceToForm("ControlPointShapes", &inst.ControlPointShapes, func() []*capture.ControlPointShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.ControlPointShape]() }, "capture.ControlPointShape", formGroup, probe)

		StageSetAssociationReverseSliceToForm("capture.Diagram", "NoteConceptShapes", inst, func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.NoteConceptShape { return &owner.NoteConceptShapes }, formGroup, probe)
	case *capture.NoteDeliverableShape:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Note", inst.Note, formGroup, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.Note](), probe.formStage)
		StageSetAssociationFieldToForm("Deliverable", inst.Deliverable, formGroup, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.Deliverable](), probe.formStage)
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
		StageSetAssociationSliceToForm("ControlPointShapes", &inst.ControlPointShapes, func() []*capture.ControlPointShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.ControlPointShape]() }, "capture.ControlPointShape", formGroup, probe)

		StageSetAssociationReverseSliceToForm("capture.Diagram", "NoteDeliverableShapes", inst, func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.NoteDeliverableShape { return &owner.NoteDeliverableShapes }, formGroup, probe)
	case *capture.NoteShape:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Note", inst.Note, formGroup, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.Note](), probe.formStage)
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

		StageSetAssociationReverseSliceToForm("capture.Diagram", "Note_Shapes", inst, func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.NoteShape { return &owner.Note_Shapes }, formGroup, probe)
	case *capture.NoteStakeholderShape:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Note", inst.Note, formGroup, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.Note](), probe.formStage)
		StageSetAssociationFieldToForm("Stakeholder", inst.Stakeholder, formGroup, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.Stakeholder](), probe.formStage)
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
		StageSetAssociationSliceToForm("ControlPointShapes", &inst.ControlPointShapes, func() []*capture.ControlPointShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.ControlPointShape]() }, "capture.ControlPointShape", formGroup, probe)

		StageSetAssociationReverseSliceToForm("capture.Diagram", "NoteResourceShapes", inst, func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.NoteStakeholderShape { return &owner.NoteResourceShapes }, formGroup, probe)
	case *capture.NoteTaskShape:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Note", inst.Note, formGroup, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.Note](), probe.formStage)
		StageSetAssociationFieldToForm("Task", inst.Task, formGroup, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.Concern](), probe.formStage)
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
		StageSetAssociationSliceToForm("ControlPointShapes", &inst.ControlPointShapes, func() []*capture.ControlPointShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.ControlPointShape]() }, "capture.ControlPointShape", formGroup, probe)

		StageSetAssociationReverseSliceToForm("capture.Diagram", "NoteTaskShapes", inst, func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.NoteTaskShape { return &owner.NoteTaskShapes }, formGroup, probe)
	case *capture.NoteViewShape:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Note", inst.Note, formGroup, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.Note](), probe.formStage)
		StageSetAssociationFieldToForm("View", inst.View, formGroup, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.View](), probe.formStage)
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
		StageSetAssociationSliceToForm("ControlPointShapes", &inst.ControlPointShapes, func() []*capture.ControlPointShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.ControlPointShape]() }, "capture.ControlPointShape", formGroup, probe)

		StageSetAssociationReverseSliceToForm("capture.Diagram", "NoteViewShapes", inst, func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.NoteViewShape { return &owner.NoteViewShapes }, formGroup, probe)
	case *capture.Requirement:
		StageSetBasicFieldtoFormWithOptions("Name", inst.Name, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetBasicFieldtoForm("ComputedPrefix", inst.ComputedPrefix, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsExpanded", inst.IsExpanded, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("SupportLevels", &inst.SupportLevels, func() []*capture.SupportLevel { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.SupportLevel]() }, "capture.SupportLevel", formGroup, probe)
		StageSetAssociationSliceToForm("Concerns", &inst.Concerns, func() []*capture.Concern { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Concern]() }, "capture.Concern", formGroup, probe)
		StageSetAssociationSliceToForm("Views", &inst.Views, func() []*capture.View { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.View]() }, "capture.View", formGroup, probe)
		StageSetAssociationSliceToForm("Concepts", &inst.Concepts, func() []*capture.Concept { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Concept]() }, "capture.Concept", formGroup, probe)

		if len(inst.IF_to_book_correspondences) > 0 {
			var names []string
			for _, rawElem := range inst.IF_to_book_correspondences {
				if targetInst, ok := capture.GongUnwrapInterface(rawElem); ok {
					names = append(names, targetInst.GetName())
				} else if revName, ok := StageSetUnwrapNamed(rawElem); ok {
					names = append(names, revName)
				}
			}
			if len(names) > 0 {
				div := (&form.FormDiv{Name: "IF_to_book_correspondences"}).Stage(probe.formStage)
				formGroup.FormDivs = append(formGroup.FormDivs, div)
				fld := (&form.FormField{
					Name:       "IF_to_book_correspondences",
					Label:      "IF_to_book_correspondences",
					IsDisabled: true,
					FormFieldString: (&form.FormFieldString{
						Name:  "IF_to_book_correspondences",
						Value: strings.Join(names, ", "),
					}).Stage(probe.formStage),
				}).Stage(probe.formStage)
				div.FormFields = append(div.FormFields, fld)
			}
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.CaptureRequirementShapes {
				if src.Requirement == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.CaptureRequirementShape", "Requirement", refNames, formGroup, probe.formStage)
		}

		StageSetAssociationReverseSliceToForm("models.ContentCorrespondence", "CaptureRequirements", inst, func() []*models.ContentCorrespondence { return probe.stageOfInterest.GetInstancesByOrder[*models.ContentCorrespondence]() }, func(owner *models.ContentCorrespondence) *[]*capture.Requirement { return &owner.CaptureRequirements }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("capture.Diagram", "RequirementsWhoseNodeIsExpanded", inst, func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.Requirement { return &owner.RequirementsWhoseNodeIsExpanded }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("capture.Diagram", "RequirementsWhoseConcernsNodeIsExpanded", inst, func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.Requirement { return &owner.RequirementsWhoseConcernsNodeIsExpanded }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("capture.Diagram", "RequirementsWhoseViewsNodeIsExpanded", inst, func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.Requirement { return &owner.RequirementsWhoseViewsNodeIsExpanded }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("capture.Diagram", "RequirementsWhoseConceptsNodeIsExpanded", inst, func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.Requirement { return &owner.RequirementsWhoseConceptsNodeIsExpanded }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("capture.Library", "RootRequirements", inst, func() []*capture.Library { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Library]() }, func(owner *capture.Library) *[]*capture.Requirement { return &owner.RootRequirements }, formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.CaptureStage.RequirementConceptShapes {
				if src.Requirement == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("capture.RequirementConceptShape", "Requirement", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.CaptureStage.RequirementConcernShapes {
				if src.Requirement == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("capture.RequirementConcernShape", "Requirement", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.CaptureStage.RequirementShapes {
				if src.Requirement == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("capture.RequirementShape", "Requirement", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.CaptureStage.RequirementViewShapes {
				if src.Requirement == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("capture.RequirementViewShape", "Requirement", refNames, formGroup, probe.formStage)
		}
	case *capture.RequirementConceptShape:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Requirement", inst.Requirement, formGroup, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.Requirement](), probe.formStage)
		StageSetAssociationFieldToForm("Concept", inst.Concept, formGroup, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.Concept](), probe.formStage)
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
		StageSetAssociationSliceToForm("ControlPointShapes", &inst.ControlPointShapes, func() []*capture.ControlPointShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.ControlPointShape]() }, "capture.ControlPointShape", formGroup, probe)

		StageSetAssociationReverseSliceToForm("capture.Diagram", "RequirementConceptShapes", inst, func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.RequirementConceptShape { return &owner.RequirementConceptShapes }, formGroup, probe)
	case *capture.RequirementConcernShape:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Requirement", inst.Requirement, formGroup, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.Requirement](), probe.formStage)
		StageSetAssociationFieldToForm("Concern", inst.Concern, formGroup, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.Concern](), probe.formStage)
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
		StageSetAssociationSliceToForm("ControlPointShapes", &inst.ControlPointShapes, func() []*capture.ControlPointShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.ControlPointShape]() }, "capture.ControlPointShape", formGroup, probe)

		StageSetAssociationReverseSliceToForm("capture.Diagram", "RequirementConcernShapes", inst, func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.RequirementConcernShape { return &owner.RequirementConcernShapes }, formGroup, probe)
	case *capture.RequirementShape:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Requirement", inst.Requirement, formGroup, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.Requirement](), probe.formStage)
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

		StageSetAssociationReverseSliceToForm("capture.Diagram", "Requirement_Shapes", inst, func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.RequirementShape { return &owner.Requirement_Shapes }, formGroup, probe)
	case *capture.RequirementViewShape:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Requirement", inst.Requirement, formGroup, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.Requirement](), probe.formStage)
		StageSetAssociationFieldToForm("View", inst.View, formGroup, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.View](), probe.formStage)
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
		StageSetAssociationSliceToForm("ControlPointShapes", &inst.ControlPointShapes, func() []*capture.ControlPointShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.ControlPointShape]() }, "capture.ControlPointShape", formGroup, probe)

		StageSetAssociationReverseSliceToForm("capture.Diagram", "RequirementViewShapes", inst, func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.RequirementViewShape { return &owner.RequirementViewShapes }, formGroup, probe)
	case *capture.Stakeholder:
		StageSetBasicFieldtoFormWithOptions("Name", inst.Name, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetBasicFieldtoForm("IDAirbus", inst.IDAirbus, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("ComputedPrefix", inst.ComputedPrefix, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsExpanded", inst.IsExpanded, probe.formStage, formGroup)
		StageSetBasicFieldtoFormWithOptions("Description", inst.Description, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetAssociationSliceToForm("Concerns", &inst.Concerns, func() []*capture.Concern { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Concern]() }, "capture.Concern", formGroup, probe)
		StageSetAssociationSliceToForm("SubStakeholders", &inst.SubStakeholders, func() []*capture.Stakeholder { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Stakeholder]() }, "capture.Stakeholder", formGroup, probe)

		if len(inst.IF_to_book_correspondences) > 0 {
			var names []string
			for _, rawElem := range inst.IF_to_book_correspondences {
				if targetInst, ok := capture.GongUnwrapInterface(rawElem); ok {
					names = append(names, targetInst.GetName())
				} else if revName, ok := StageSetUnwrapNamed(rawElem); ok {
					names = append(names, revName)
				}
			}
			if len(names) > 0 {
				div := (&form.FormDiv{Name: "IF_to_book_correspondences"}).Stage(probe.formStage)
				formGroup.FormDivs = append(formGroup.FormDivs, div)
				fld := (&form.FormField{
					Name:       "IF_to_book_correspondences",
					Label:      "IF_to_book_correspondences",
					IsDisabled: true,
					FormFieldString: (&form.FormFieldString{
						Name:  "IF_to_book_correspondences",
						Value: strings.Join(names, ", "),
					}).Stage(probe.formStage),
				}).Stage(probe.formStage)
				div.FormFields = append(div.FormFields, fld)
			}
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.CaptureStakeholderShapes {
				if src.Stakeholder == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.CaptureStakeholderShape", "Stakeholder", refNames, formGroup, probe.formStage)
		}

		StageSetAssociationReverseSliceToForm("models.ContentCorrespondence", "CaptureStakeholders", inst, func() []*models.ContentCorrespondence { return probe.stageOfInterest.GetInstancesByOrder[*models.ContentCorrespondence]() }, func(owner *models.ContentCorrespondence) *[]*capture.Stakeholder { return &owner.CaptureStakeholders }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("capture.Diagram", "ResourcesWhoseNodeIsExpanded", inst, func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.Stakeholder { return &owner.ResourcesWhoseNodeIsExpanded }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("capture.Library", "RootStakeholders", inst, func() []*capture.Library { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Library]() }, func(owner *capture.Library) *[]*capture.Stakeholder { return &owner.RootStakeholders }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("capture.Note", "Resources", inst, func() []*capture.Note { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Note]() }, func(owner *capture.Note) *[]*capture.Stakeholder { return &owner.Resources }, formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.CaptureStage.NoteStakeholderShapes {
				if src.Stakeholder == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("capture.NoteStakeholderShape", "Stakeholder", refNames, formGroup, probe.formStage)
		}

		StageSetAssociationReverseSliceToForm("capture.Stakeholder", "SubStakeholders", inst, func() []*capture.Stakeholder { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Stakeholder]() }, func(owner *capture.Stakeholder) *[]*capture.Stakeholder { return &owner.SubStakeholders }, formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.CaptureStage.StakeholderCompositionShapes {
				if src.Stakeholder == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("capture.StakeholderCompositionShape", "Stakeholder", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.CaptureStage.StakeholderConcernShapes {
				if src.Stakeholder == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("capture.StakeholderConcernShape", "Stakeholder", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.CaptureStage.StakeholderShapes {
				if src.Stakeholder == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("capture.StakeholderShape", "Stakeholder", refNames, formGroup, probe.formStage)
		}
	case *capture.StakeholderCompositionShape:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Stakeholder", inst.Stakeholder, formGroup, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.Stakeholder](), probe.formStage)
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
		StageSetAssociationSliceToForm("ControlPointShapes", &inst.ControlPointShapes, func() []*capture.ControlPointShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.ControlPointShape]() }, "capture.ControlPointShape", formGroup, probe)

		StageSetAssociationReverseSliceToForm("capture.Diagram", "ResourceComposition_Shapes", inst, func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.StakeholderCompositionShape { return &owner.ResourceComposition_Shapes }, formGroup, probe)
	case *capture.StakeholderConcernShape:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Stakeholder", inst.Stakeholder, formGroup, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.Stakeholder](), probe.formStage)
		StageSetAssociationFieldToForm("Concern", inst.Concern, formGroup, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.Concern](), probe.formStage)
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
		StageSetAssociationSliceToForm("ControlPointShapes", &inst.ControlPointShapes, func() []*capture.ControlPointShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.ControlPointShape]() }, "capture.ControlPointShape", formGroup, probe)

		StageSetAssociationReverseSliceToForm("capture.Diagram", "StakeholderConcernShapes", inst, func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.StakeholderConcernShape { return &owner.StakeholderConcernShapes }, formGroup, probe)
	case *capture.StakeholderShape:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Stakeholder", inst.Stakeholder, formGroup, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.Stakeholder](), probe.formStage)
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

		StageSetAssociationReverseSliceToForm("capture.Diagram", "Stakeholder_Shapes", inst, func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.StakeholderShape { return &owner.Stakeholder_Shapes }, formGroup, probe)
	case *capture.SupportLevel:
		StageSetBasicFieldtoFormWithOptions("Name", inst.Name, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetAssociationFieldToForm("Tool", inst.Tool, formGroup, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.Tool](), probe.formStage)

		StageSetAssociationReverseSliceToForm("capture.Requirement", "SupportLevels", inst, func() []*capture.Requirement { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Requirement]() }, func(owner *capture.Requirement) *[]*capture.SupportLevel { return &owner.SupportLevels }, formGroup, probe)
	case *capture.Tool:
		StageSetBasicFieldtoFormWithOptions("Name", inst.Name, probe.formStage, formGroup, true, false, 0, false, 0, false)

		StageSetAssociationReverseSliceToForm("capture.Concept", "Tools", inst, func() []*capture.Concept { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Concept]() }, func(owner *capture.Concept) *[]*capture.Tool { return &owner.Tools }, formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.CaptureStage.SupportLevels {
				if src.Tool == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("capture.SupportLevel", "Tool", refNames, formGroup, probe.formStage)
		}
	case *capture.View:
		StageSetBasicFieldtoFormWithOptions("Name", inst.Name, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetBasicFieldtoForm("ComputedPrefix", inst.ComputedPrefix, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsExpanded", inst.IsExpanded, probe.formStage, formGroup)
		StageSetBasicFieldtoFormWithOptions("Description", inst.Description, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetAssociationSliceToForm("Concepts", &inst.Concepts, func() []*capture.Concept { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Concept]() }, "capture.Concept", formGroup, probe)

		if len(inst.IF_to_book_correspondences) > 0 {
			var names []string
			for _, rawElem := range inst.IF_to_book_correspondences {
				if targetInst, ok := capture.GongUnwrapInterface(rawElem); ok {
					names = append(names, targetInst.GetName())
				} else if revName, ok := StageSetUnwrapNamed(rawElem); ok {
					names = append(names, revName)
				}
			}
			if len(names) > 0 {
				div := (&form.FormDiv{Name: "IF_to_book_correspondences"}).Stage(probe.formStage)
				formGroup.FormDivs = append(formGroup.FormDivs, div)
				fld := (&form.FormField{
					Name:       "IF_to_book_correspondences",
					Label:      "IF_to_book_correspondences",
					IsDisabled: true,
					FormFieldString: (&form.FormFieldString{
						Name:  "IF_to_book_correspondences",
						Value: strings.Join(names, ", "),
					}).Stage(probe.formStage),
				}).Stage(probe.formStage)
				div.FormFields = append(div.FormFields, fld)
			}
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.CaptureViewShapes {
				if src.View == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.CaptureViewShape", "View", refNames, formGroup, probe.formStage)
		}

		StageSetAssociationReverseSliceToForm("models.ContentCorrespondence", "CaptureViews", inst, func() []*models.ContentCorrespondence { return probe.stageOfInterest.GetInstancesByOrder[*models.ContentCorrespondence]() }, func(owner *models.ContentCorrespondence) *[]*capture.View { return &owner.CaptureViews }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("capture.Deliverable", "Views", inst, func() []*capture.Deliverable { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Deliverable]() }, func(owner *capture.Deliverable) *[]*capture.View { return &owner.Views }, formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.CaptureStage.DeliverableViewShapes {
				if src.View == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("capture.DeliverableViewShape", "View", refNames, formGroup, probe.formStage)
		}

		StageSetAssociationReverseSliceToForm("capture.Diagram", "ViewsWhoseNodeIsExpanded", inst, func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.View { return &owner.ViewsWhoseNodeIsExpanded }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("capture.Diagram", "ViewsWhoseDeliverablesNodeIsExpanded", inst, func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.View { return &owner.ViewsWhoseDeliverablesNodeIsExpanded }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("capture.Diagram", "ViewsWhoseConceptsNodeIsExpanded", inst, func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.View { return &owner.ViewsWhoseConceptsNodeIsExpanded }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("capture.Diagram", "ViewsWhoseRequirementsNodeIsExpanded", inst, func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.View { return &owner.ViewsWhoseRequirementsNodeIsExpanded }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("capture.Diagram", "ViewsWhoseNotesNodeIsExpanded", inst, func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.View { return &owner.ViewsWhoseNotesNodeIsExpanded }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("capture.Library", "RootViews", inst, func() []*capture.Library { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Library]() }, func(owner *capture.Library) *[]*capture.View { return &owner.RootViews }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("capture.Note", "Views", inst, func() []*capture.Note { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Note]() }, func(owner *capture.Note) *[]*capture.View { return &owner.Views }, formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.CaptureStage.NoteViewShapes {
				if src.View == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("capture.NoteViewShape", "View", refNames, formGroup, probe.formStage)
		}

		StageSetAssociationReverseSliceToForm("capture.Requirement", "Views", inst, func() []*capture.Requirement { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Requirement]() }, func(owner *capture.Requirement) *[]*capture.View { return &owner.Views }, formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.CaptureStage.RequirementViewShapes {
				if src.View == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("capture.RequirementViewShape", "View", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.CaptureStage.ViewConceptShapes {
				if src.View == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("capture.ViewConceptShape", "View", refNames, formGroup, probe.formStage)
		}

		{
			var refNames []string
			for src := range probe.stageOfInterest.CaptureStage.ViewShapes {
				if src.View == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("capture.ViewShape", "View", refNames, formGroup, probe.formStage)
		}
	case *capture.ViewConceptShape:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("View", inst.View, formGroup, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.View](), probe.formStage)
		StageSetAssociationFieldToForm("Concept", inst.Concept, formGroup, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.Concept](), probe.formStage)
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
		StageSetAssociationSliceToForm("ControlPointShapes", &inst.ControlPointShapes, func() []*capture.ControlPointShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.ControlPointShape]() }, "capture.ControlPointShape", formGroup, probe)

		StageSetAssociationReverseSliceToForm("capture.Diagram", "ViewConceptShapes", inst, func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.ViewConceptShape { return &owner.ViewConceptShapes }, formGroup, probe)
	case *capture.ViewShape:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("View", inst.View, formGroup, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.View](), probe.formStage)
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

		StageSetAssociationReverseSliceToForm("capture.Diagram", "View_Shapes", inst, func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.ViewShape { return &owner.View_Shapes }, formGroup, probe)
	case *book.Book:
		StageSetBasicFieldtoFormWithOptions("Name", inst.Name, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetBasicFieldtoFormWithOptions("Subtitle", inst.Subtitle, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetBasicFieldtoForm("Authors", inst.Authors, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("VersionInfo", inst.VersionInfo, probe.formStage, formGroup)
		StageSetBasicFieldtoFormWithOptions("Introduction", inst.Introduction, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetBasicFieldtoFormWithOptions("LogoSVG", inst.LogoSVG, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetAssociationSliceToForm("Chapters", &inst.Chapters, func() []*book.Chapter { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.Chapter]() }, "book.Chapter", formGroup, probe)

		if len(inst.IF_to_sources) > 0 {
			var names []string
			for _, rawElem := range inst.IF_to_sources {
				if targetInst, ok := book.GongUnwrapInterface(rawElem); ok {
					names = append(names, targetInst.GetName())
				} else if revName, ok := StageSetUnwrapNamed(rawElem); ok {
					names = append(names, revName)
				}
			}
			if len(names) > 0 {
				div := (&form.FormDiv{Name: "IF_to_sources"}).Stage(probe.formStage)
				formGroup.FormDivs = append(formGroup.FormDivs, div)
				fld := (&form.FormField{
					Name:       "IF_to_sources",
					Label:      "IF_to_sources",
					IsDisabled: true,
					FormFieldString: (&form.FormFieldString{
						Name:  "IF_to_sources",
						Value: strings.Join(names, ", "),
					}).Stage(probe.formStage),
				}).Stage(probe.formStage)
				div.FormFields = append(div.FormFields, fld)
			}
		}
		StageSetBasicFieldtoForm("IsChaptersNodeExpanded", inst.IsChaptersNodeExpanded, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("ChaptersWhoseNodeIsExpanded", &inst.ChaptersWhoseNodeIsExpanded, func() []*book.Chapter { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.Chapter]() }, "book.Chapter", formGroup, probe)
		StageSetBasicFieldtoForm("ComputedPrefix", inst.ComputedPrefix, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsExpanded", inst.IsExpanded, probe.formStage, formGroup)
		StageSetEnumIntFieldToForm("LayoutDirection", inst.LayoutDirection, formGroup, probe.formStage)

		{
			var refNames []string
			for src := range probe.stageOfInterest.BookTargetBookShapes {
				if src.Book == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.BookTargetBookShape", "Book", refNames, formGroup, probe.formStage)
		}

		StageSetAssociationReverseSliceToForm("models.ContentCorrespondence", "TargetBooks", inst, func() []*models.ContentCorrespondence { return probe.stageOfInterest.GetInstancesByOrder[*models.ContentCorrespondence]() }, func(owner *models.ContentCorrespondence) *[]*book.Book { return &owner.TargetBooks }, formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.BookStage.BookShapes {
				if src.Book == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("book.BookShape", "Book", refNames, formGroup, probe.formStage)
		}

		StageSetAssociationReverseSliceToForm("book.DiagramBook", "Books", inst, func() []*book.DiagramBook { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.DiagramBook]() }, func(owner *book.DiagramBook) *[]*book.Book { return &owner.Books }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("book.Library", "Books", inst, func() []*book.Library { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.Library]() }, func(owner *book.Library) *[]*book.Book { return &owner.Books }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("book.Library", "BooksWhoseNodeIsExpanded", inst, func() []*book.Library { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.Library]() }, func(owner *book.Library) *[]*book.Book { return &owner.BooksWhoseNodeIsExpanded }, formGroup, probe)
	case *book.BookShape:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Book", inst.Book, formGroup, probe.stageOfInterest.BookStage.GetInstancesSet[*book.Book](), probe.formStage)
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

		StageSetAssociationReverseSliceToForm("book.DiagramBook", "Book_Shapes", inst, func() []*book.DiagramBook { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.DiagramBook]() }, func(owner *book.DiagramBook) *[]*book.BookShape { return &owner.Book_Shapes }, formGroup, probe)
	case *book.Chapter:
		StageSetBasicFieldtoFormWithOptions("Name", inst.Name, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetBasicFieldtoForm("PrefixCode", inst.PrefixCode, probe.formStage, formGroup)
		StageSetBasicFieldtoFormWithOptions("Summary", inst.Summary, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetAssociationSliceToForm("Paragraphs", &inst.Paragraphs, func() []*book.Paragraph { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.Paragraph]() }, "book.Paragraph", formGroup, probe)
		StageSetAssociationSliceToForm("Images", &inst.Images, func() []*book.Image { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.Image]() }, "book.Image", formGroup, probe)
		StageSetAssociationSliceToForm("SubChapters", &inst.SubChapters, func() []*book.Chapter { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.Chapter]() }, "book.Chapter", formGroup, probe)

		if len(inst.IF_to_sources) > 0 {
			var names []string
			for _, rawElem := range inst.IF_to_sources {
				if targetInst, ok := book.GongUnwrapInterface(rawElem); ok {
					names = append(names, targetInst.GetName())
				} else if revName, ok := StageSetUnwrapNamed(rawElem); ok {
					names = append(names, revName)
				}
			}
			if len(names) > 0 {
				div := (&form.FormDiv{Name: "IF_to_sources"}).Stage(probe.formStage)
				formGroup.FormDivs = append(formGroup.FormDivs, div)
				fld := (&form.FormField{
					Name:       "IF_to_sources",
					Label:      "IF_to_sources",
					IsDisabled: true,
					FormFieldString: (&form.FormFieldString{
						Name:  "IF_to_sources",
						Value: strings.Join(names, ", "),
					}).Stage(probe.formStage),
				}).Stage(probe.formStage)
				div.FormFields = append(div.FormFields, fld)
			}
		}
		StageSetBasicFieldtoForm("IsParagraphsNodeExpanded", inst.IsParagraphsNodeExpanded, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsImagesNodeExpanded", inst.IsImagesNodeExpanded, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsSubChaptersNodeExpanded", inst.IsSubChaptersNodeExpanded, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("ComputedPrefix", inst.ComputedPrefix, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsExpanded", inst.IsExpanded, probe.formStage, formGroup)
		StageSetEnumIntFieldToForm("LayoutDirection", inst.LayoutDirection, formGroup, probe.formStage)

		{
			var refNames []string
			for src := range probe.stageOfInterest.BookTargetChapterShapes {
				if src.Chapter == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.BookTargetChapterShape", "Chapter", refNames, formGroup, probe.formStage)
		}

		StageSetAssociationReverseSliceToForm("models.ContentCorrespondence", "TargetChapters", inst, func() []*models.ContentCorrespondence { return probe.stageOfInterest.GetInstancesByOrder[*models.ContentCorrespondence]() }, func(owner *models.ContentCorrespondence) *[]*book.Chapter { return &owner.TargetChapters }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("models.DiagramCorrespondence", "TargetChapters", inst, func() []*models.DiagramCorrespondence { return probe.stageOfInterest.GetInstancesByOrder[*models.DiagramCorrespondence]() }, func(owner *models.DiagramCorrespondence) *[]*book.Chapter { return &owner.TargetChapters }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("book.Book", "Chapters", inst, func() []*book.Book { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.Book]() }, func(owner *book.Book) *[]*book.Chapter { return &owner.Chapters }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("book.Book", "ChaptersWhoseNodeIsExpanded", inst, func() []*book.Book { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.Book]() }, func(owner *book.Book) *[]*book.Chapter { return &owner.ChaptersWhoseNodeIsExpanded }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("book.Chapter", "SubChapters", inst, func() []*book.Chapter { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.Chapter]() }, func(owner *book.Chapter) *[]*book.Chapter { return &owner.SubChapters }, formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.BookStage.ChapterShapes {
				if src.Chapter == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("book.ChapterShape", "Chapter", refNames, formGroup, probe.formStage)
		}

		StageSetAssociationReverseSliceToForm("book.DiagramBook", "Chapters", inst, func() []*book.DiagramBook { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.DiagramBook]() }, func(owner *book.DiagramBook) *[]*book.Chapter { return &owner.Chapters }, formGroup, probe)
	case *book.ChapterShape:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Chapter", inst.Chapter, formGroup, probe.stageOfInterest.BookStage.GetInstancesSet[*book.Chapter](), probe.formStage)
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

		StageSetAssociationReverseSliceToForm("book.DiagramBook", "Chapter_Shapes", inst, func() []*book.DiagramBook { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.DiagramBook]() }, func(owner *book.DiagramBook) *[]*book.ChapterShape { return &owner.Chapter_Shapes }, formGroup, probe)
	case *book.DiagramBook:
		StageSetBasicFieldtoFormWithOptions("Name", inst.Name, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetBasicFieldtoFormWithOptions("Description", inst.Description, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetBasicFieldtoForm("ComputedPrefix", inst.ComputedPrefix, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsExpanded", inst.IsExpanded, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsChecked", inst.IsChecked, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsEditable_", inst.IsEditable_, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsShowPrefix", inst.IsShowPrefix, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsShowPivotCorrespondences", inst.IsShowPivotCorrespondences, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsInAutoLayoutMode", inst.IsInAutoLayoutMode, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Width", inst.Width, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("Height", inst.Height, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("DefaultBoxWidth", inst.DefaultBoxWidth, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("DefaultBoxHeigth", inst.DefaultBoxHeigth, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("Books", &inst.Books, func() []*book.Book { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.Book]() }, "book.Book", formGroup, probe)
		StageSetAssociationSliceToForm("Book_Shapes", &inst.Book_Shapes, func() []*book.BookShape { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.BookShape]() }, "book.BookShape", formGroup, probe)
		StageSetAssociationSliceToForm("Chapters", &inst.Chapters, func() []*book.Chapter { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.Chapter]() }, "book.Chapter", formGroup, probe)
		StageSetAssociationSliceToForm("Chapter_Shapes", &inst.Chapter_Shapes, func() []*book.ChapterShape { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.ChapterShape]() }, "book.ChapterShape", formGroup, probe)
		StageSetAssociationSliceToForm("Paragraphs", &inst.Paragraphs, func() []*book.Paragraph { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.Paragraph]() }, "book.Paragraph", formGroup, probe)
		StageSetAssociationSliceToForm("Paragraph_Shapes", &inst.Paragraph_Shapes, func() []*book.ParagraphShape { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.ParagraphShape]() }, "book.ParagraphShape", formGroup, probe)
		StageSetAssociationSliceToForm("Images", &inst.Images, func() []*book.Image { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.Image]() }, "book.Image", formGroup, probe)
		StageSetAssociationSliceToForm("Image_Shapes", &inst.Image_Shapes, func() []*book.ImageShape { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.ImageShape]() }, "book.ImageShape", formGroup, probe)
		StageSetBasicFieldtoForm("IsBooksNodeExpanded", inst.IsBooksNodeExpanded, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsChaptersNodeExpanded", inst.IsChaptersNodeExpanded, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsParagraphsNodeExpanded", inst.IsParagraphsNodeExpanded, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsImagesNodeExpanded", inst.IsImagesNodeExpanded, probe.formStage, formGroup)

		StageSetAssociationReverseSliceToForm("book.Library", "Diagrams", inst, func() []*book.Library { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.Library]() }, func(owner *book.Library) *[]*book.DiagramBook { return &owner.Diagrams }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("book.Library", "DiagramsWhoseNodeIsExpanded", inst, func() []*book.Library { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.Library]() }, func(owner *book.Library) *[]*book.DiagramBook { return &owner.DiagramsWhoseNodeIsExpanded }, formGroup, probe)
	case *book.Image:
		StageSetBasicFieldtoFormWithOptions("Name", inst.Name, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetBasicFieldtoFormWithOptions("Caption", inst.Caption, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetEnumStringFieldToForm("Format", inst.Format, formGroup, probe.formStage)
		StageSetBasicFieldtoFormWithOptions("SvgContent", inst.SvgContent, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetBasicFieldtoFormWithOptions("Base64Content", inst.Base64Content, probe.formStage, formGroup, true, false, 0, false, 0, false)

		if len(inst.IF_to_sources) > 0 {
			var names []string
			for _, rawElem := range inst.IF_to_sources {
				if targetInst, ok := book.GongUnwrapInterface(rawElem); ok {
					names = append(names, targetInst.GetName())
				} else if revName, ok := StageSetUnwrapNamed(rawElem); ok {
					names = append(names, revName)
				}
			}
			if len(names) > 0 {
				div := (&form.FormDiv{Name: "IF_to_sources"}).Stage(probe.formStage)
				formGroup.FormDivs = append(formGroup.FormDivs, div)
				fld := (&form.FormField{
					Name:       "IF_to_sources",
					Label:      "IF_to_sources",
					IsDisabled: true,
					FormFieldString: (&form.FormFieldString{
						Name:  "IF_to_sources",
						Value: strings.Join(names, ", "),
					}).Stage(probe.formStage),
				}).Stage(probe.formStage)
				div.FormFields = append(div.FormFields, fld)
			}
		}
		StageSetBasicFieldtoForm("ComputedPrefix", inst.ComputedPrefix, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsExpanded", inst.IsExpanded, probe.formStage, formGroup)

		{
			var refNames []string
			for src := range probe.stageOfInterest.BookTargetImageShapes {
				if src.Image == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.BookTargetImageShape", "Image", refNames, formGroup, probe.formStage)
		}

		StageSetAssociationReverseSliceToForm("models.DiagramCorrespondence", "TargetImages", inst, func() []*models.DiagramCorrespondence { return probe.stageOfInterest.GetInstancesByOrder[*models.DiagramCorrespondence]() }, func(owner *models.DiagramCorrespondence) *[]*book.Image { return &owner.TargetImages }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("book.Chapter", "Images", inst, func() []*book.Chapter { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.Chapter]() }, func(owner *book.Chapter) *[]*book.Image { return &owner.Images }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("book.DiagramBook", "Images", inst, func() []*book.DiagramBook { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.DiagramBook]() }, func(owner *book.DiagramBook) *[]*book.Image { return &owner.Images }, formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.BookStage.ImageShapes {
				if src.Image == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("book.ImageShape", "Image", refNames, formGroup, probe.formStage)
		}

		StageSetAssociationReverseSliceToForm("book.Library", "Images", inst, func() []*book.Library { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.Library]() }, func(owner *book.Library) *[]*book.Image { return &owner.Images }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("book.Library", "ImagesWhoseNodeIsExpanded", inst, func() []*book.Library { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.Library]() }, func(owner *book.Library) *[]*book.Image { return &owner.ImagesWhoseNodeIsExpanded }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("book.Paragraph", "Images", inst, func() []*book.Paragraph { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.Paragraph]() }, func(owner *book.Paragraph) *[]*book.Image { return &owner.Images }, formGroup, probe)
	case *book.ImageShape:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Image", inst.Image, formGroup, probe.stageOfInterest.BookStage.GetInstancesSet[*book.Image](), probe.formStage)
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

		StageSetAssociationReverseSliceToForm("book.DiagramBook", "Image_Shapes", inst, func() []*book.DiagramBook { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.DiagramBook]() }, func(owner *book.DiagramBook) *[]*book.ImageShape { return &owner.Image_Shapes }, formGroup, probe)
	case *book.Library:
		StageSetBasicFieldtoFormWithOptions("Name", inst.Name, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetBasicFieldtoFormWithOptions("Description", inst.Description, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetBasicFieldtoForm("ComputedPrefix", inst.ComputedPrefix, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsExpanded", inst.IsExpanded, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("SubLibraries", &inst.SubLibraries, func() []*book.Library { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.Library]() }, "book.Library", formGroup, probe)
		StageSetAssociationSliceToForm("Books", &inst.Books, func() []*book.Book { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.Book]() }, "book.Book", formGroup, probe)
		StageSetAssociationSliceToForm("Images", &inst.Images, func() []*book.Image { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.Image]() }, "book.Image", formGroup, probe)
		StageSetAssociationSliceToForm("Diagrams", &inst.Diagrams, func() []*book.DiagramBook { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.DiagramBook]() }, "book.DiagramBook", formGroup, probe)
		StageSetBasicFieldtoForm("IsRootLibrary", inst.IsRootLibrary, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("NbPixPerCharacter", inst.NbPixPerCharacter, probe.formStage, formGroup)
		StageSetBasicFieldtoFormWithOptions("LogoSVGFile", inst.LogoSVGFile, probe.formStage, formGroup, false, true, 600, true, 300, false)
		StageSetBasicFieldtoForm("IsSubLibrariesNodeExpanded", inst.IsSubLibrariesNodeExpanded, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("SubLibrariesWhoseNodeIsExpanded", &inst.SubLibrariesWhoseNodeIsExpanded, func() []*book.Library { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.Library]() }, "book.Library", formGroup, probe)
		StageSetBasicFieldtoForm("IsBooksNodeExpanded", inst.IsBooksNodeExpanded, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("BooksWhoseNodeIsExpanded", &inst.BooksWhoseNodeIsExpanded, func() []*book.Book { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.Book]() }, "book.Book", formGroup, probe)
		StageSetBasicFieldtoForm("IsImagesNodeExpanded", inst.IsImagesNodeExpanded, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("ImagesWhoseNodeIsExpanded", &inst.ImagesWhoseNodeIsExpanded, func() []*book.Image { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.Image]() }, "book.Image", formGroup, probe)
		StageSetBasicFieldtoForm("IsDiagramsNodeExpanded", inst.IsDiagramsNodeExpanded, probe.formStage, formGroup)
		StageSetAssociationSliceToForm("DiagramsWhoseNodeIsExpanded", &inst.DiagramsWhoseNodeIsExpanded, func() []*book.DiagramBook { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.DiagramBook]() }, "book.DiagramBook", formGroup, probe)

		StageSetAssociationReverseSliceToForm("book.Library", "SubLibraries", inst, func() []*book.Library { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.Library]() }, func(owner *book.Library) *[]*book.Library { return &owner.SubLibraries }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("book.Library", "SubLibrariesWhoseNodeIsExpanded", inst, func() []*book.Library { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.Library]() }, func(owner *book.Library) *[]*book.Library { return &owner.SubLibrariesWhoseNodeIsExpanded }, formGroup, probe)
	case *book.Paragraph:
		StageSetBasicFieldtoFormWithOptions("Name", inst.Name, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetBasicFieldtoForm("IsShowNameInMarkdown", inst.IsShowNameInMarkdown, probe.formStage, formGroup)
		StageSetEnumStringFieldToForm("Style", inst.Style, formGroup, probe.formStage)
		StageSetBasicFieldtoFormWithOptions("MarkdownText", inst.MarkdownText, probe.formStage, formGroup, true, false, 0, false, 0, false)
		StageSetAssociationSliceToForm("Images", &inst.Images, func() []*book.Image { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.Image]() }, "book.Image", formGroup, probe)

		if len(inst.IF_to_sources) > 0 {
			var names []string
			for _, rawElem := range inst.IF_to_sources {
				if targetInst, ok := book.GongUnwrapInterface(rawElem); ok {
					names = append(names, targetInst.GetName())
				} else if revName, ok := StageSetUnwrapNamed(rawElem); ok {
					names = append(names, revName)
				}
			}
			if len(names) > 0 {
				div := (&form.FormDiv{Name: "IF_to_sources"}).Stage(probe.formStage)
				formGroup.FormDivs = append(formGroup.FormDivs, div)
				fld := (&form.FormField{
					Name:       "IF_to_sources",
					Label:      "IF_to_sources",
					IsDisabled: true,
					FormFieldString: (&form.FormFieldString{
						Name:  "IF_to_sources",
						Value: strings.Join(names, ", "),
					}).Stage(probe.formStage),
				}).Stage(probe.formStage)
				div.FormFields = append(div.FormFields, fld)
			}
		}
		StageSetBasicFieldtoForm("IsImagesNodeExpanded", inst.IsImagesNodeExpanded, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("ComputedPrefix", inst.ComputedPrefix, probe.formStage, formGroup)
		StageSetBasicFieldtoForm("IsExpanded", inst.IsExpanded, probe.formStage, formGroup)
		StageSetEnumIntFieldToForm("LayoutDirection", inst.LayoutDirection, formGroup, probe.formStage)

		{
			var refNames []string
			for src := range probe.stageOfInterest.BookTargetParagraphShapes {
				if src.Paragraph == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("models.BookTargetParagraphShape", "Paragraph", refNames, formGroup, probe.formStage)
		}

		StageSetAssociationReverseSliceToForm("models.ContentCorrespondence", "TargetParagraphs", inst, func() []*models.ContentCorrespondence { return probe.stageOfInterest.GetInstancesByOrder[*models.ContentCorrespondence]() }, func(owner *models.ContentCorrespondence) *[]*book.Paragraph { return &owner.TargetParagraphs }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("book.Chapter", "Paragraphs", inst, func() []*book.Chapter { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.Chapter]() }, func(owner *book.Chapter) *[]*book.Paragraph { return &owner.Paragraphs }, formGroup, probe)

		StageSetAssociationReverseSliceToForm("book.DiagramBook", "Paragraphs", inst, func() []*book.DiagramBook { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.DiagramBook]() }, func(owner *book.DiagramBook) *[]*book.Paragraph { return &owner.Paragraphs }, formGroup, probe)

		{
			var refNames []string
			for src := range probe.stageOfInterest.BookStage.ParagraphShapes {
				if src.Paragraph == inst {
					refNames = append(refNames, src.GetName())
				}
			}
			sort.Strings(refNames)
			StageSetAssociationReverseFieldToForm("book.ParagraphShape", "Paragraph", refNames, formGroup, probe.formStage)
		}
	case *book.ParagraphShape:
		StageSetBasicFieldtoForm("Name", inst.Name, probe.formStage, formGroup)
		StageSetAssociationFieldToForm("Paragraph", inst.Paragraph, formGroup, probe.stageOfInterest.BookStage.GetInstancesSet[*book.Paragraph](), probe.formStage)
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

		StageSetAssociationReverseSliceToForm("book.DiagramBook", "Paragraph_Shapes", inst, func() []*book.DiagramBook { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.DiagramBook]() }, func(owner *book.DiagramBook) *[]*book.ParagraphShape { return &owner.Paragraph_Shapes }, formGroup, probe)
	default:
		_ = inst
	}
}
