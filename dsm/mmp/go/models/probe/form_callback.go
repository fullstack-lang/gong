// generated code - do not edit
package probe

import (
	form "github.com/fullstack-lang/gong/lib/form/go/models"
	gongprobe "github.com/fullstack-lang/gong/pkg/runtime/probe"

	"github.com/fullstack-lang/gong/dsm/mmp/go/models"
	capture "github.com/fullstack-lang/gong/dsm/capture/go/models"
	book "github.com/fullstack-lang/gong/dsm/book/go/models"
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

func saveStageSet_BookTargetBookShape_Stage(
	inst *models.BookTargetBookShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Book":
			StageSetFormDivSelectFieldToField(&inst.Book, probe.stageOfInterest.BookStage.GetInstancesSet[*book.Book](), formDiv)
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
		case "models.DiagramMmp:BookTargetBook_Shapes":
			StageSetFormDivReverseSliceOfPointersToField(inst, "BookTargetBook_Shapes", func() []*models.DiagramMmp { return probe.stageOfInterest.GetInstancesByOrder[*models.DiagramMmp]() }, func(owner *models.DiagramMmp) *[]*models.BookTargetBookShape { return &owner.BookTargetBook_Shapes }, formDiv, probe)
		}
	}
}

func saveStageSet_BookTargetChapterShape_Stage(
	inst *models.BookTargetChapterShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Chapter":
			StageSetFormDivSelectFieldToField(&inst.Chapter, probe.stageOfInterest.BookStage.GetInstancesSet[*book.Chapter](), formDiv)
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
		case "models.DiagramMmp:BookTargetChapter_Shapes":
			StageSetFormDivReverseSliceOfPointersToField(inst, "BookTargetChapter_Shapes", func() []*models.DiagramMmp { return probe.stageOfInterest.GetInstancesByOrder[*models.DiagramMmp]() }, func(owner *models.DiagramMmp) *[]*models.BookTargetChapterShape { return &owner.BookTargetChapter_Shapes }, formDiv, probe)
		}
	}
}

func saveStageSet_BookTargetImageShape_Stage(
	inst *models.BookTargetImageShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Image":
			StageSetFormDivSelectFieldToField(&inst.Image, probe.stageOfInterest.BookStage.GetInstancesSet[*book.Image](), formDiv)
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
		case "models.DiagramMmp:BookTargetImage_Shapes":
			StageSetFormDivReverseSliceOfPointersToField(inst, "BookTargetImage_Shapes", func() []*models.DiagramMmp { return probe.stageOfInterest.GetInstancesByOrder[*models.DiagramMmp]() }, func(owner *models.DiagramMmp) *[]*models.BookTargetImageShape { return &owner.BookTargetImage_Shapes }, formDiv, probe)
		}
	}
}

func saveStageSet_BookTargetParagraphShape_Stage(
	inst *models.BookTargetParagraphShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Paragraph":
			StageSetFormDivSelectFieldToField(&inst.Paragraph, probe.stageOfInterest.BookStage.GetInstancesSet[*book.Paragraph](), formDiv)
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
		case "models.DiagramMmp:BookTargetParagraph_Shapes":
			StageSetFormDivReverseSliceOfPointersToField(inst, "BookTargetParagraph_Shapes", func() []*models.DiagramMmp { return probe.stageOfInterest.GetInstancesByOrder[*models.DiagramMmp]() }, func(owner *models.DiagramMmp) *[]*models.BookTargetParagraphShape { return &owner.BookTargetParagraph_Shapes }, formDiv, probe)
		}
	}
}

func saveStageSet_CaptureConceptSet_Stage(
	inst *models.CaptureConceptSet,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Kind":
			StageSetFormDivEnumStringFieldToField(&inst.Kind, formDiv)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&inst.ComputedPrefix, formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&inst.IsExpanded, formDiv)
		case "models.ContentCorrespondence:CaptureConceptSets":
			StageSetFormDivReverseSliceOfPointersToField(inst, "CaptureConceptSets", func() []*models.ContentCorrespondence { return probe.stageOfInterest.GetInstancesByOrder[*models.ContentCorrespondence]() }, func(owner *models.ContentCorrespondence) *[]*models.CaptureConceptSet { return &owner.CaptureConceptSets }, formDiv, probe)
		case "models.DiagramCorrespondence:CaptureConceptSets":
			StageSetFormDivReverseSliceOfPointersToField(inst, "CaptureConceptSets", func() []*models.DiagramCorrespondence { return probe.stageOfInterest.GetInstancesByOrder[*models.DiagramCorrespondence]() }, func(owner *models.DiagramCorrespondence) *[]*models.CaptureConceptSet { return &owner.CaptureConceptSets }, formDiv, probe)
		case "models.Library:CaptureConceptSets":
			StageSetFormDivReverseSliceOfPointersToField(inst, "CaptureConceptSets", func() []*models.Library { return probe.stageOfInterest.GetInstancesByOrder[*models.Library]() }, func(owner *models.Library) *[]*models.CaptureConceptSet { return &owner.CaptureConceptSets }, formDiv, probe)
		}
	}
}

func saveStageSet_CaptureConceptSetShape_Stage(
	inst *models.CaptureConceptSetShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "CaptureConceptSet":
			StageSetFormDivSelectFieldToField(&inst.CaptureConceptSet, probe.stageOfInterest.GetInstancesSet[*models.CaptureConceptSet](), formDiv)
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
		case "models.DiagramMmp:CaptureConceptSet_Shapes":
			StageSetFormDivReverseSliceOfPointersToField(inst, "CaptureConceptSet_Shapes", func() []*models.DiagramMmp { return probe.stageOfInterest.GetInstancesByOrder[*models.DiagramMmp]() }, func(owner *models.DiagramMmp) *[]*models.CaptureConceptSetShape { return &owner.CaptureConceptSet_Shapes }, formDiv, probe)
		}
	}
}

func saveStageSet_CaptureConceptShape_Stage(
	inst *models.CaptureConceptShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Concept":
			StageSetFormDivSelectFieldToField(&inst.Concept, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.Concept](), formDiv)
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
		case "models.DiagramMmp:CaptureConcept_Shapes":
			StageSetFormDivReverseSliceOfPointersToField(inst, "CaptureConcept_Shapes", func() []*models.DiagramMmp { return probe.stageOfInterest.GetInstancesByOrder[*models.DiagramMmp]() }, func(owner *models.DiagramMmp) *[]*models.CaptureConceptShape { return &owner.CaptureConcept_Shapes }, formDiv, probe)
		}
	}
}

func saveStageSet_CaptureConcernShape_Stage(
	inst *models.CaptureConcernShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Concern":
			StageSetFormDivSelectFieldToField(&inst.Concern, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.Concern](), formDiv)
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
		case "models.DiagramMmp:CaptureConcern_Shapes":
			StageSetFormDivReverseSliceOfPointersToField(inst, "CaptureConcern_Shapes", func() []*models.DiagramMmp { return probe.stageOfInterest.GetInstancesByOrder[*models.DiagramMmp]() }, func(owner *models.DiagramMmp) *[]*models.CaptureConcernShape { return &owner.CaptureConcern_Shapes }, formDiv, probe)
		}
	}
}

func saveStageSet_CaptureDeliverableShape_Stage(
	inst *models.CaptureDeliverableShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Deliverable":
			StageSetFormDivSelectFieldToField(&inst.Deliverable, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.Deliverable](), formDiv)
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
		case "models.DiagramMmp:CaptureDeliverable_Shapes":
			StageSetFormDivReverseSliceOfPointersToField(inst, "CaptureDeliverable_Shapes", func() []*models.DiagramMmp { return probe.stageOfInterest.GetInstancesByOrder[*models.DiagramMmp]() }, func(owner *models.DiagramMmp) *[]*models.CaptureDeliverableShape { return &owner.CaptureDeliverable_Shapes }, formDiv, probe)
		}
	}
}

func saveStageSet_CaptureDiagramShape_Stage(
	inst *models.CaptureDiagramShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Diagram":
			StageSetFormDivSelectFieldToField(&inst.Diagram, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.Diagram](), formDiv)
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
		case "models.DiagramMmp:CaptureDiagram_Shapes":
			StageSetFormDivReverseSliceOfPointersToField(inst, "CaptureDiagram_Shapes", func() []*models.DiagramMmp { return probe.stageOfInterest.GetInstancesByOrder[*models.DiagramMmp]() }, func(owner *models.DiagramMmp) *[]*models.CaptureDiagramShape { return &owner.CaptureDiagram_Shapes }, formDiv, probe)
		}
	}
}

func saveStageSet_CaptureNoteShape_Stage(
	inst *models.CaptureNoteShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Note":
			StageSetFormDivSelectFieldToField(&inst.Note, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.Note](), formDiv)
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
		case "models.DiagramMmp:CaptureNote_Shapes":
			StageSetFormDivReverseSliceOfPointersToField(inst, "CaptureNote_Shapes", func() []*models.DiagramMmp { return probe.stageOfInterest.GetInstancesByOrder[*models.DiagramMmp]() }, func(owner *models.DiagramMmp) *[]*models.CaptureNoteShape { return &owner.CaptureNote_Shapes }, formDiv, probe)
		}
	}
}

func saveStageSet_CaptureRequirementShape_Stage(
	inst *models.CaptureRequirementShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Requirement":
			StageSetFormDivSelectFieldToField(&inst.Requirement, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.Requirement](), formDiv)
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
		case "models.DiagramMmp:CaptureRequirement_Shapes":
			StageSetFormDivReverseSliceOfPointersToField(inst, "CaptureRequirement_Shapes", func() []*models.DiagramMmp { return probe.stageOfInterest.GetInstancesByOrder[*models.DiagramMmp]() }, func(owner *models.DiagramMmp) *[]*models.CaptureRequirementShape { return &owner.CaptureRequirement_Shapes }, formDiv, probe)
		}
	}
}

func saveStageSet_CaptureStakeholderShape_Stage(
	inst *models.CaptureStakeholderShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Stakeholder":
			StageSetFormDivSelectFieldToField(&inst.Stakeholder, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.Stakeholder](), formDiv)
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
		case "models.DiagramMmp:CaptureStakeholder_Shapes":
			StageSetFormDivReverseSliceOfPointersToField(inst, "CaptureStakeholder_Shapes", func() []*models.DiagramMmp { return probe.stageOfInterest.GetInstancesByOrder[*models.DiagramMmp]() }, func(owner *models.DiagramMmp) *[]*models.CaptureStakeholderShape { return &owner.CaptureStakeholder_Shapes }, formDiv, probe)
		}
	}
}

func saveStageSet_CaptureViewShape_Stage(
	inst *models.CaptureViewShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "View":
			StageSetFormDivSelectFieldToField(&inst.View, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.View](), formDiv)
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
		case "models.DiagramMmp:CaptureView_Shapes":
			StageSetFormDivReverseSliceOfPointersToField(inst, "CaptureView_Shapes", func() []*models.DiagramMmp { return probe.stageOfInterest.GetInstancesByOrder[*models.DiagramMmp]() }, func(owner *models.DiagramMmp) *[]*models.CaptureViewShape { return &owner.CaptureView_Shapes }, formDiv, probe)
		}
	}
}

func saveStageSet_ContentCorrespondence_Stage(
	inst *models.ContentCorrespondence,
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
		case "CaptureConceptSets":
			FormDivSliceOfPointersToField(inst, "CaptureConceptSets", &inst.CaptureConceptSets, formDiv, probe)
		case "CaptureStakeholders":
			StageSetFormDivSliceOfPointersToField(inst, "CaptureStakeholders", &inst.CaptureStakeholders, func() []*capture.Stakeholder { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Stakeholder]() }, formDiv, probe)
		case "CaptureConcerns":
			StageSetFormDivSliceOfPointersToField(inst, "CaptureConcerns", &inst.CaptureConcerns, func() []*capture.Concern { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Concern]() }, formDiv, probe)
		case "CaptureDeliverables":
			StageSetFormDivSliceOfPointersToField(inst, "CaptureDeliverables", &inst.CaptureDeliverables, func() []*capture.Deliverable { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Deliverable]() }, formDiv, probe)
		case "CaptureRequirements":
			StageSetFormDivSliceOfPointersToField(inst, "CaptureRequirements", &inst.CaptureRequirements, func() []*capture.Requirement { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Requirement]() }, formDiv, probe)
		case "CaptureViews":
			StageSetFormDivSliceOfPointersToField(inst, "CaptureViews", &inst.CaptureViews, func() []*capture.View { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.View]() }, formDiv, probe)
		case "CaptureConcepts":
			StageSetFormDivSliceOfPointersToField(inst, "CaptureConcepts", &inst.CaptureConcepts, func() []*capture.Concept { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Concept]() }, formDiv, probe)
		case "CaptureNotes":
			StageSetFormDivSliceOfPointersToField(inst, "CaptureNotes", &inst.CaptureNotes, func() []*capture.Note { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Note]() }, formDiv, probe)
		case "TargetBooks":
			StageSetFormDivSliceOfPointersToField(inst, "TargetBooks", &inst.TargetBooks, func() []*book.Book { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.Book]() }, formDiv, probe)
		case "TargetChapters":
			StageSetFormDivSliceOfPointersToField(inst, "TargetChapters", &inst.TargetChapters, func() []*book.Chapter { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.Chapter]() }, formDiv, probe)
		case "TargetParagraphs":
			StageSetFormDivSliceOfPointersToField(inst, "TargetParagraphs", &inst.TargetParagraphs, func() []*book.Paragraph { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.Paragraph]() }, formDiv, probe)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&inst.ComputedPrefix, formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&inst.IsExpanded, formDiv)
		case "models.DiagramMmp:ContentCorrespondences":
			StageSetFormDivReverseSliceOfPointersToField(inst, "ContentCorrespondences", func() []*models.DiagramMmp { return probe.stageOfInterest.GetInstancesByOrder[*models.DiagramMmp]() }, func(owner *models.DiagramMmp) *[]*models.ContentCorrespondence { return &owner.ContentCorrespondences }, formDiv, probe)
		case "models.Library:ContentCorrespondences":
			StageSetFormDivReverseSliceOfPointersToField(inst, "ContentCorrespondences", func() []*models.Library { return probe.stageOfInterest.GetInstancesByOrder[*models.Library]() }, func(owner *models.Library) *[]*models.ContentCorrespondence { return &owner.ContentCorrespondences }, formDiv, probe)
		case "models.Library:ContentCorrespondencesWhoseNodeIsExpanded":
			StageSetFormDivReverseSliceOfPointersToField(inst, "ContentCorrespondencesWhoseNodeIsExpanded", func() []*models.Library { return probe.stageOfInterest.GetInstancesByOrder[*models.Library]() }, func(owner *models.Library) *[]*models.ContentCorrespondence { return &owner.ContentCorrespondencesWhoseNodeIsExpanded }, formDiv, probe)
		}
	}
}

func saveStageSet_ContentCorrespondenceShape_Stage(
	inst *models.ContentCorrespondenceShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "ContentCorrespondence":
			StageSetFormDivSelectFieldToField(&inst.ContentCorrespondence, probe.stageOfInterest.GetInstancesSet[*models.ContentCorrespondence](), formDiv)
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
		case "models.DiagramMmp:ContentCorrespondence_Shapes":
			StageSetFormDivReverseSliceOfPointersToField(inst, "ContentCorrespondence_Shapes", func() []*models.DiagramMmp { return probe.stageOfInterest.GetInstancesByOrder[*models.DiagramMmp]() }, func(owner *models.DiagramMmp) *[]*models.ContentCorrespondenceShape { return &owner.ContentCorrespondence_Shapes }, formDiv, probe)
		}
	}
}

func saveStageSet_DiagramCorrespondence_Stage(
	inst *models.DiagramCorrespondence,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "CaptionOverride":
			FormDivBasicFieldToField(&inst.CaptionOverride, formDiv)
		case "CaptureConceptSets":
			FormDivSliceOfPointersToField(inst, "CaptureConceptSets", &inst.CaptureConceptSets, formDiv, probe)
		case "CaptureDiagrams":
			StageSetFormDivSliceOfPointersToField(inst, "CaptureDiagrams", &inst.CaptureDiagrams, func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, formDiv, probe)
		case "TargetImages":
			StageSetFormDivSliceOfPointersToField(inst, "TargetImages", &inst.TargetImages, func() []*book.Image { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.Image]() }, formDiv, probe)
		case "TargetChapters":
			StageSetFormDivSliceOfPointersToField(inst, "TargetChapters", &inst.TargetChapters, func() []*book.Chapter { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.Chapter]() }, formDiv, probe)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&inst.ComputedPrefix, formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&inst.IsExpanded, formDiv)
		case "models.DiagramMmp:DiagramCorrespondences":
			StageSetFormDivReverseSliceOfPointersToField(inst, "DiagramCorrespondences", func() []*models.DiagramMmp { return probe.stageOfInterest.GetInstancesByOrder[*models.DiagramMmp]() }, func(owner *models.DiagramMmp) *[]*models.DiagramCorrespondence { return &owner.DiagramCorrespondences }, formDiv, probe)
		case "models.Library:DiagramCorrespondences":
			StageSetFormDivReverseSliceOfPointersToField(inst, "DiagramCorrespondences", func() []*models.Library { return probe.stageOfInterest.GetInstancesByOrder[*models.Library]() }, func(owner *models.Library) *[]*models.DiagramCorrespondence { return &owner.DiagramCorrespondences }, formDiv, probe)
		case "models.Library:DiagramCorrespondencesWhoseNodeIsExpanded":
			StageSetFormDivReverseSliceOfPointersToField(inst, "DiagramCorrespondencesWhoseNodeIsExpanded", func() []*models.Library { return probe.stageOfInterest.GetInstancesByOrder[*models.Library]() }, func(owner *models.Library) *[]*models.DiagramCorrespondence { return &owner.DiagramCorrespondencesWhoseNodeIsExpanded }, formDiv, probe)
		}
	}
}

func saveStageSet_DiagramCorrespondenceShape_Stage(
	inst *models.DiagramCorrespondenceShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "DiagramCorrespondence":
			StageSetFormDivSelectFieldToField(&inst.DiagramCorrespondence, probe.stageOfInterest.GetInstancesSet[*models.DiagramCorrespondence](), formDiv)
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
		case "models.DiagramMmp:DiagramCorrespondence_Shapes":
			StageSetFormDivReverseSliceOfPointersToField(inst, "DiagramCorrespondence_Shapes", func() []*models.DiagramMmp { return probe.stageOfInterest.GetInstancesByOrder[*models.DiagramMmp]() }, func(owner *models.DiagramMmp) *[]*models.DiagramCorrespondenceShape { return &owner.DiagramCorrespondence_Shapes }, formDiv, probe)
		}
	}
}

func saveStageSet_DiagramMmp_Stage(
	inst *models.DiagramMmp,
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
		case "ContentCorrespondences":
			FormDivSliceOfPointersToField(inst, "ContentCorrespondences", &inst.ContentCorrespondences, formDiv, probe)
		case "ContentCorrespondence_Shapes":
			FormDivSliceOfPointersToField(inst, "ContentCorrespondence_Shapes", &inst.ContentCorrespondence_Shapes, formDiv, probe)
		case "DiagramCorrespondences":
			FormDivSliceOfPointersToField(inst, "DiagramCorrespondences", &inst.DiagramCorrespondences, formDiv, probe)
		case "DiagramCorrespondence_Shapes":
			FormDivSliceOfPointersToField(inst, "DiagramCorrespondence_Shapes", &inst.DiagramCorrespondence_Shapes, formDiv, probe)
		case "CaptureConceptSet_Shapes":
			FormDivSliceOfPointersToField(inst, "CaptureConceptSet_Shapes", &inst.CaptureConceptSet_Shapes, formDiv, probe)
		case "CaptureStakeholder_Shapes":
			FormDivSliceOfPointersToField(inst, "CaptureStakeholder_Shapes", &inst.CaptureStakeholder_Shapes, formDiv, probe)
		case "CaptureConcern_Shapes":
			FormDivSliceOfPointersToField(inst, "CaptureConcern_Shapes", &inst.CaptureConcern_Shapes, formDiv, probe)
		case "CaptureDeliverable_Shapes":
			FormDivSliceOfPointersToField(inst, "CaptureDeliverable_Shapes", &inst.CaptureDeliverable_Shapes, formDiv, probe)
		case "CaptureRequirement_Shapes":
			FormDivSliceOfPointersToField(inst, "CaptureRequirement_Shapes", &inst.CaptureRequirement_Shapes, formDiv, probe)
		case "CaptureView_Shapes":
			FormDivSliceOfPointersToField(inst, "CaptureView_Shapes", &inst.CaptureView_Shapes, formDiv, probe)
		case "CaptureConcept_Shapes":
			FormDivSliceOfPointersToField(inst, "CaptureConcept_Shapes", &inst.CaptureConcept_Shapes, formDiv, probe)
		case "CaptureNote_Shapes":
			FormDivSliceOfPointersToField(inst, "CaptureNote_Shapes", &inst.CaptureNote_Shapes, formDiv, probe)
		case "CaptureDiagram_Shapes":
			FormDivSliceOfPointersToField(inst, "CaptureDiagram_Shapes", &inst.CaptureDiagram_Shapes, formDiv, probe)
		case "BookTargetBook_Shapes":
			FormDivSliceOfPointersToField(inst, "BookTargetBook_Shapes", &inst.BookTargetBook_Shapes, formDiv, probe)
		case "BookTargetChapter_Shapes":
			FormDivSliceOfPointersToField(inst, "BookTargetChapter_Shapes", &inst.BookTargetChapter_Shapes, formDiv, probe)
		case "BookTargetParagraph_Shapes":
			FormDivSliceOfPointersToField(inst, "BookTargetParagraph_Shapes", &inst.BookTargetParagraph_Shapes, formDiv, probe)
		case "BookTargetImage_Shapes":
			FormDivSliceOfPointersToField(inst, "BookTargetImage_Shapes", &inst.BookTargetImage_Shapes, formDiv, probe)
		case "IsCaptureElementsNodeExpanded":
			FormDivBasicFieldToField(&inst.IsCaptureElementsNodeExpanded, formDiv)
		case "IsContentCorrespondencesNodeExpanded":
			FormDivBasicFieldToField(&inst.IsContentCorrespondencesNodeExpanded, formDiv)
		case "IsDiagramCorrespondencesNodeExpanded":
			FormDivBasicFieldToField(&inst.IsDiagramCorrespondencesNodeExpanded, formDiv)
		case "IsBookElementsNodeExpanded":
			FormDivBasicFieldToField(&inst.IsBookElementsNodeExpanded, formDiv)
		case "models.Library:Diagrams":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Diagrams", func() []*models.Library { return probe.stageOfInterest.GetInstancesByOrder[*models.Library]() }, func(owner *models.Library) *[]*models.DiagramMmp { return &owner.Diagrams }, formDiv, probe)
		case "models.Library:DiagramsWhoseNodeIsExpanded":
			StageSetFormDivReverseSliceOfPointersToField(inst, "DiagramsWhoseNodeIsExpanded", func() []*models.Library { return probe.stageOfInterest.GetInstancesByOrder[*models.Library]() }, func(owner *models.Library) *[]*models.DiagramMmp { return &owner.DiagramsWhoseNodeIsExpanded }, formDiv, probe)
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
		case "Language":
			StageSetFormDivEnumStringFieldToField(&inst.Language, formDiv)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&inst.ComputedPrefix, formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&inst.IsExpanded, formDiv)
		case "SubLibraries":
			FormDivSliceOfPointersToField(inst, "SubLibraries", &inst.SubLibraries, formDiv, probe)
		case "CaptureConceptSets":
			FormDivSliceOfPointersToField(inst, "CaptureConceptSets", &inst.CaptureConceptSets, formDiv, probe)
		case "ContentCorrespondences":
			FormDivSliceOfPointersToField(inst, "ContentCorrespondences", &inst.ContentCorrespondences, formDiv, probe)
		case "DiagramCorrespondences":
			FormDivSliceOfPointersToField(inst, "DiagramCorrespondences", &inst.DiagramCorrespondences, formDiv, probe)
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
		case "IsConceptSetsNodeExpanded":
			FormDivBasicFieldToField(&inst.IsConceptSetsNodeExpanded, formDiv)
		case "IsContentCorrespondencesNodeExpanded":
			FormDivBasicFieldToField(&inst.IsContentCorrespondencesNodeExpanded, formDiv)
		case "ContentCorrespondencesWhoseNodeIsExpanded":
			FormDivSliceOfPointersToField(inst, "ContentCorrespondencesWhoseNodeIsExpanded", &inst.ContentCorrespondencesWhoseNodeIsExpanded, formDiv, probe)
		case "IsDiagramCorrespondencesNodeExpanded":
			FormDivBasicFieldToField(&inst.IsDiagramCorrespondencesNodeExpanded, formDiv)
		case "DiagramCorrespondencesWhoseNodeIsExpanded":
			FormDivSliceOfPointersToField(inst, "DiagramCorrespondencesWhoseNodeIsExpanded", &inst.DiagramCorrespondencesWhoseNodeIsExpanded, formDiv, probe)
		case "IsDiagramsNodeExpanded":
			FormDivBasicFieldToField(&inst.IsDiagramsNodeExpanded, formDiv)
		case "DiagramsWhoseNodeIsExpanded":
			FormDivSliceOfPointersToField(inst, "DiagramsWhoseNodeIsExpanded", &inst.DiagramsWhoseNodeIsExpanded, formDiv, probe)
		case "IsCaptureToBookNodeExpanded":
			FormDivBasicFieldToField(&inst.IsCaptureToBookNodeExpanded, formDiv)
		case "IsBookToCaptureNodeExpanded":
			FormDivBasicFieldToField(&inst.IsBookToCaptureNodeExpanded, formDiv)
		case "models.Library:SubLibraries":
			StageSetFormDivReverseSliceOfPointersToField(inst, "SubLibraries", func() []*models.Library { return probe.stageOfInterest.GetInstancesByOrder[*models.Library]() }, func(owner *models.Library) *[]*models.Library { return &owner.SubLibraries }, formDiv, probe)
		case "models.Library:SubLibrariesWhoseNodeIsExpanded":
			StageSetFormDivReverseSliceOfPointersToField(inst, "SubLibrariesWhoseNodeIsExpanded", func() []*models.Library { return probe.stageOfInterest.GetInstancesByOrder[*models.Library]() }, func(owner *models.Library) *[]*models.Library { return &owner.SubLibrariesWhoseNodeIsExpanded }, formDiv, probe)
		}
	}
}

func saveStageSet_AnalysisNeed_CaptureStage(
	inst *capture.AnalysisNeed,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&inst.ComputedPrefix, formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&inst.IsExpanded, formDiv)
		case "capture.Library:AnalysisNeeds":
			StageSetFormDivReverseSliceOfPointersToField(inst, "AnalysisNeeds", func() []*capture.Library { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Library]() }, func(owner *capture.Library) *[]*capture.AnalysisNeed { return &owner.AnalysisNeeds }, formDiv, probe)
		}
	}
}

func saveStageSet_Concept_CaptureStage(
	inst *capture.Concept,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&inst.ComputedPrefix, formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&inst.IsExpanded, formDiv)
		case "Tools":
			StageSetFormDivSliceOfPointersToField(inst, "Tools", &inst.Tools, func() []*capture.Tool { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Tool]() }, formDiv, probe)
		case "models.ContentCorrespondence:CaptureConcepts":
			StageSetFormDivReverseSliceOfPointersToField(inst, "CaptureConcepts", func() []*models.ContentCorrespondence { return probe.stageOfInterest.GetInstancesByOrder[*models.ContentCorrespondence]() }, func(owner *models.ContentCorrespondence) *[]*capture.Concept { return &owner.CaptureConcepts }, formDiv, probe)
		case "capture.Deliverable:Concepts":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Concepts", func() []*capture.Deliverable { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Deliverable]() }, func(owner *capture.Deliverable) *[]*capture.Concept { return &owner.Concepts }, formDiv, probe)
		case "capture.Diagram:ConceptsWhoseNodeIsExpanded":
			StageSetFormDivReverseSliceOfPointersToField(inst, "ConceptsWhoseNodeIsExpanded", func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.Concept { return &owner.ConceptsWhoseNodeIsExpanded }, formDiv, probe)
		case "capture.Diagram:ConceptsWhoseViewsNodeIsExpanded":
			StageSetFormDivReverseSliceOfPointersToField(inst, "ConceptsWhoseViewsNodeIsExpanded", func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.Concept { return &owner.ConceptsWhoseViewsNodeIsExpanded }, formDiv, probe)
		case "capture.Diagram:ConceptsWhoseDeliverablesNodeIsExpanded":
			StageSetFormDivReverseSliceOfPointersToField(inst, "ConceptsWhoseDeliverablesNodeIsExpanded", func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.Concept { return &owner.ConceptsWhoseDeliverablesNodeIsExpanded }, formDiv, probe)
		case "capture.Diagram:ConceptsWhoseRequirementsNodeIsExpanded":
			StageSetFormDivReverseSliceOfPointersToField(inst, "ConceptsWhoseRequirementsNodeIsExpanded", func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.Concept { return &owner.ConceptsWhoseRequirementsNodeIsExpanded }, formDiv, probe)
		case "capture.Diagram:ConceptsWhoseNotesNodeIsExpanded":
			StageSetFormDivReverseSliceOfPointersToField(inst, "ConceptsWhoseNotesNodeIsExpanded", func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.Concept { return &owner.ConceptsWhoseNotesNodeIsExpanded }, formDiv, probe)
		case "capture.Library:RootConcepts":
			StageSetFormDivReverseSliceOfPointersToField(inst, "RootConcepts", func() []*capture.Library { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Library]() }, func(owner *capture.Library) *[]*capture.Concept { return &owner.RootConcepts }, formDiv, probe)
		case "capture.Note:Concepts":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Concepts", func() []*capture.Note { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Note]() }, func(owner *capture.Note) *[]*capture.Concept { return &owner.Concepts }, formDiv, probe)
		case "capture.Requirement:Concepts":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Concepts", func() []*capture.Requirement { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Requirement]() }, func(owner *capture.Requirement) *[]*capture.Concept { return &owner.Concepts }, formDiv, probe)
		case "capture.View:Concepts":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Concepts", func() []*capture.View { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.View]() }, func(owner *capture.View) *[]*capture.Concept { return &owner.Concepts }, formDiv, probe)
		}
	}
}

func saveStageSet_ConceptShape_CaptureStage(
	inst *capture.ConceptShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Concept":
			StageSetFormDivSelectFieldToField(&inst.Concept, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.Concept](), formDiv)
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
		case "capture.Diagram:Concept_Shapes":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Concept_Shapes", func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.ConceptShape { return &owner.Concept_Shapes }, formDiv, probe)
		}
	}
}

func saveStageSet_Concern_CaptureStage(
	inst *capture.Concern,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "IDAirbus":
			FormDivBasicFieldToField(&inst.IDAirbus, formDiv)
		case "Priority":
			StageSetFormDivEnumStringFieldToField(&inst.Priority, formDiv)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&inst.ComputedPrefix, formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&inst.IsExpanded, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "SubConcerns":
			StageSetFormDivSliceOfPointersToField(inst, "SubConcerns", &inst.SubConcerns, func() []*capture.Concern { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Concern]() }, formDiv, probe)
		case "Inputs":
			StageSetFormDivSliceOfPointersToField(inst, "Inputs", &inst.Inputs, func() []*capture.Deliverable { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Deliverable]() }, formDiv, probe)
		case "IsInputsNodeExpanded":
			FormDivBasicFieldToField(&inst.IsInputsNodeExpanded, formDiv)
		case "Outputs":
			StageSetFormDivSliceOfPointersToField(inst, "Outputs", &inst.Outputs, func() []*capture.Deliverable { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Deliverable]() }, formDiv, probe)
		case "IsOutputsNodeExpanded":
			FormDivBasicFieldToField(&inst.IsOutputsNodeExpanded, formDiv)
		case "IsWithCompletion":
			FormDivBasicFieldToField(&inst.IsWithCompletion, formDiv)
		case "Completion":
			StageSetFormDivEnumStringFieldToField(&inst.Completion, formDiv)
		case "models.ContentCorrespondence:CaptureConcerns":
			StageSetFormDivReverseSliceOfPointersToField(inst, "CaptureConcerns", func() []*models.ContentCorrespondence { return probe.stageOfInterest.GetInstancesByOrder[*models.ContentCorrespondence]() }, func(owner *models.ContentCorrespondence) *[]*capture.Concern { return &owner.CaptureConcerns }, formDiv, probe)
		case "capture.Concern:SubConcerns":
			StageSetFormDivReverseSliceOfPointersToField(inst, "SubConcerns", func() []*capture.Concern { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Concern]() }, func(owner *capture.Concern) *[]*capture.Concern { return &owner.SubConcerns }, formDiv, probe)
		case "capture.Diagram:ConcernsWhoseRequirementsNodeIsExpanded":
			StageSetFormDivReverseSliceOfPointersToField(inst, "ConcernsWhoseRequirementsNodeIsExpanded", func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.Concern { return &owner.ConcernsWhoseRequirementsNodeIsExpanded }, formDiv, probe)
		case "capture.Diagram:ConcernsWhoseNodeIsExpanded":
			StageSetFormDivReverseSliceOfPointersToField(inst, "ConcernsWhoseNodeIsExpanded", func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.Concern { return &owner.ConcernsWhoseNodeIsExpanded }, formDiv, probe)
		case "capture.Diagram:ConcernsWhoseInputNodeIsExpanded":
			StageSetFormDivReverseSliceOfPointersToField(inst, "ConcernsWhoseInputNodeIsExpanded", func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.Concern { return &owner.ConcernsWhoseInputNodeIsExpanded }, formDiv, probe)
		case "capture.Diagram:ConcernsWhoseStakeholderNodeIsExpanded":
			StageSetFormDivReverseSliceOfPointersToField(inst, "ConcernsWhoseStakeholderNodeIsExpanded", func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.Concern { return &owner.ConcernsWhoseStakeholderNodeIsExpanded }, formDiv, probe)
		case "capture.Diagram:ConcernssWhoseOutputNodeIsExpanded":
			StageSetFormDivReverseSliceOfPointersToField(inst, "ConcernssWhoseOutputNodeIsExpanded", func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.Concern { return &owner.ConcernssWhoseOutputNodeIsExpanded }, formDiv, probe)
		case "capture.Library:RootConcerns":
			StageSetFormDivReverseSliceOfPointersToField(inst, "RootConcerns", func() []*capture.Library { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Library]() }, func(owner *capture.Library) *[]*capture.Concern { return &owner.RootConcerns }, formDiv, probe)
		case "capture.Note:Tasks":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Tasks", func() []*capture.Note { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Note]() }, func(owner *capture.Note) *[]*capture.Concern { return &owner.Tasks }, formDiv, probe)
		case "capture.Requirement:Concerns":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Concerns", func() []*capture.Requirement { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Requirement]() }, func(owner *capture.Requirement) *[]*capture.Concern { return &owner.Concerns }, formDiv, probe)
		case "capture.Stakeholder:Concerns":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Concerns", func() []*capture.Stakeholder { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Stakeholder]() }, func(owner *capture.Stakeholder) *[]*capture.Concern { return &owner.Concerns }, formDiv, probe)
		}
	}
}

func saveStageSet_ConcernCompositionShape_CaptureStage(
	inst *capture.ConcernCompositionShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Concern":
			StageSetFormDivSelectFieldToField(&inst.Concern, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.Concern](), formDiv)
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
			StageSetFormDivSliceOfPointersToField(inst, "ControlPointShapes", &inst.ControlPointShapes, func() []*capture.ControlPointShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.ControlPointShape]() }, formDiv, probe)
		case "capture.Diagram:ConcernComposition_Shapes":
			StageSetFormDivReverseSliceOfPointersToField(inst, "ConcernComposition_Shapes", func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.ConcernCompositionShape { return &owner.ConcernComposition_Shapes }, formDiv, probe)
		}
	}
}

func saveStageSet_ConcernInputShape_CaptureStage(
	inst *capture.ConcernInputShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Deliverable":
			StageSetFormDivSelectFieldToField(&inst.Deliverable, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.Deliverable](), formDiv)
		case "Concern":
			StageSetFormDivSelectFieldToField(&inst.Concern, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.Concern](), formDiv)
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
			StageSetFormDivSliceOfPointersToField(inst, "ControlPointShapes", &inst.ControlPointShapes, func() []*capture.ControlPointShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.ControlPointShape]() }, formDiv, probe)
		case "capture.Diagram:ConcernInputShapes":
			StageSetFormDivReverseSliceOfPointersToField(inst, "ConcernInputShapes", func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.ConcernInputShape { return &owner.ConcernInputShapes }, formDiv, probe)
		}
	}
}

func saveStageSet_ConcernOutputShape_CaptureStage(
	inst *capture.ConcernOutputShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Concern":
			StageSetFormDivSelectFieldToField(&inst.Concern, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.Concern](), formDiv)
		case "Deliverable":
			StageSetFormDivSelectFieldToField(&inst.Deliverable, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.Deliverable](), formDiv)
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
			StageSetFormDivSliceOfPointersToField(inst, "ControlPointShapes", &inst.ControlPointShapes, func() []*capture.ControlPointShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.ControlPointShape]() }, formDiv, probe)
		case "capture.Diagram:ConcernOutputShapes":
			StageSetFormDivReverseSliceOfPointersToField(inst, "ConcernOutputShapes", func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.ConcernOutputShape { return &owner.ConcernOutputShapes }, formDiv, probe)
		}
	}
}

func saveStageSet_ConcernShape_CaptureStage(
	inst *capture.ConcernShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Concern":
			StageSetFormDivSelectFieldToField(&inst.Concern, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.Concern](), formDiv)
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
		case "capture.Diagram:Concern_Shapes":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Concern_Shapes", func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.ConcernShape { return &owner.Concern_Shapes }, formDiv, probe)
		}
	}
}

func saveStageSet_ControlPointShape_CaptureStage(
	inst *capture.ControlPointShape,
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
		case "capture.ConcernCompositionShape:ControlPointShapes":
			StageSetFormDivReverseSliceOfPointersToField(inst, "ControlPointShapes", func() []*capture.ConcernCompositionShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.ConcernCompositionShape]() }, func(owner *capture.ConcernCompositionShape) *[]*capture.ControlPointShape { return &owner.ControlPointShapes }, formDiv, probe)
		case "capture.ConcernInputShape:ControlPointShapes":
			StageSetFormDivReverseSliceOfPointersToField(inst, "ControlPointShapes", func() []*capture.ConcernInputShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.ConcernInputShape]() }, func(owner *capture.ConcernInputShape) *[]*capture.ControlPointShape { return &owner.ControlPointShapes }, formDiv, probe)
		case "capture.ConcernOutputShape:ControlPointShapes":
			StageSetFormDivReverseSliceOfPointersToField(inst, "ControlPointShapes", func() []*capture.ConcernOutputShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.ConcernOutputShape]() }, func(owner *capture.ConcernOutputShape) *[]*capture.ControlPointShape { return &owner.ControlPointShapes }, formDiv, probe)
		case "capture.DeliverableCompositionShape:ControlPointShapes":
			StageSetFormDivReverseSliceOfPointersToField(inst, "ControlPointShapes", func() []*capture.DeliverableCompositionShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.DeliverableCompositionShape]() }, func(owner *capture.DeliverableCompositionShape) *[]*capture.ControlPointShape { return &owner.ControlPointShapes }, formDiv, probe)
		case "capture.DeliverableConceptShape:ControlPointShapes":
			StageSetFormDivReverseSliceOfPointersToField(inst, "ControlPointShapes", func() []*capture.DeliverableConceptShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.DeliverableConceptShape]() }, func(owner *capture.DeliverableConceptShape) *[]*capture.ControlPointShape { return &owner.ControlPointShapes }, formDiv, probe)
		case "capture.DeliverableViewShape:ControlPointShapes":
			StageSetFormDivReverseSliceOfPointersToField(inst, "ControlPointShapes", func() []*capture.DeliverableViewShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.DeliverableViewShape]() }, func(owner *capture.DeliverableViewShape) *[]*capture.ControlPointShape { return &owner.ControlPointShapes }, formDiv, probe)
		case "capture.NoteConceptShape:ControlPointShapes":
			StageSetFormDivReverseSliceOfPointersToField(inst, "ControlPointShapes", func() []*capture.NoteConceptShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.NoteConceptShape]() }, func(owner *capture.NoteConceptShape) *[]*capture.ControlPointShape { return &owner.ControlPointShapes }, formDiv, probe)
		case "capture.NoteDeliverableShape:ControlPointShapes":
			StageSetFormDivReverseSliceOfPointersToField(inst, "ControlPointShapes", func() []*capture.NoteDeliverableShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.NoteDeliverableShape]() }, func(owner *capture.NoteDeliverableShape) *[]*capture.ControlPointShape { return &owner.ControlPointShapes }, formDiv, probe)
		case "capture.NoteStakeholderShape:ControlPointShapes":
			StageSetFormDivReverseSliceOfPointersToField(inst, "ControlPointShapes", func() []*capture.NoteStakeholderShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.NoteStakeholderShape]() }, func(owner *capture.NoteStakeholderShape) *[]*capture.ControlPointShape { return &owner.ControlPointShapes }, formDiv, probe)
		case "capture.NoteTaskShape:ControlPointShapes":
			StageSetFormDivReverseSliceOfPointersToField(inst, "ControlPointShapes", func() []*capture.NoteTaskShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.NoteTaskShape]() }, func(owner *capture.NoteTaskShape) *[]*capture.ControlPointShape { return &owner.ControlPointShapes }, formDiv, probe)
		case "capture.NoteViewShape:ControlPointShapes":
			StageSetFormDivReverseSliceOfPointersToField(inst, "ControlPointShapes", func() []*capture.NoteViewShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.NoteViewShape]() }, func(owner *capture.NoteViewShape) *[]*capture.ControlPointShape { return &owner.ControlPointShapes }, formDiv, probe)
		case "capture.RequirementConceptShape:ControlPointShapes":
			StageSetFormDivReverseSliceOfPointersToField(inst, "ControlPointShapes", func() []*capture.RequirementConceptShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.RequirementConceptShape]() }, func(owner *capture.RequirementConceptShape) *[]*capture.ControlPointShape { return &owner.ControlPointShapes }, formDiv, probe)
		case "capture.RequirementConcernShape:ControlPointShapes":
			StageSetFormDivReverseSliceOfPointersToField(inst, "ControlPointShapes", func() []*capture.RequirementConcernShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.RequirementConcernShape]() }, func(owner *capture.RequirementConcernShape) *[]*capture.ControlPointShape { return &owner.ControlPointShapes }, formDiv, probe)
		case "capture.RequirementViewShape:ControlPointShapes":
			StageSetFormDivReverseSliceOfPointersToField(inst, "ControlPointShapes", func() []*capture.RequirementViewShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.RequirementViewShape]() }, func(owner *capture.RequirementViewShape) *[]*capture.ControlPointShape { return &owner.ControlPointShapes }, formDiv, probe)
		case "capture.StakeholderCompositionShape:ControlPointShapes":
			StageSetFormDivReverseSliceOfPointersToField(inst, "ControlPointShapes", func() []*capture.StakeholderCompositionShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.StakeholderCompositionShape]() }, func(owner *capture.StakeholderCompositionShape) *[]*capture.ControlPointShape { return &owner.ControlPointShapes }, formDiv, probe)
		case "capture.StakeholderConcernShape:ControlPointShapes":
			StageSetFormDivReverseSliceOfPointersToField(inst, "ControlPointShapes", func() []*capture.StakeholderConcernShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.StakeholderConcernShape]() }, func(owner *capture.StakeholderConcernShape) *[]*capture.ControlPointShape { return &owner.ControlPointShapes }, formDiv, probe)
		case "capture.ViewConceptShape:ControlPointShapes":
			StageSetFormDivReverseSliceOfPointersToField(inst, "ControlPointShapes", func() []*capture.ViewConceptShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.ViewConceptShape]() }, func(owner *capture.ViewConceptShape) *[]*capture.ControlPointShape { return &owner.ControlPointShapes }, formDiv, probe)
		}
	}
}

func saveStageSet_Deliverable_CaptureStage(
	inst *capture.Deliverable,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&inst.ComputedPrefix, formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&inst.IsExpanded, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "SubDeliverables":
			StageSetFormDivSliceOfPointersToField(inst, "SubDeliverables", &inst.SubDeliverables, func() []*capture.Deliverable { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Deliverable]() }, formDiv, probe)
		case "IsProducersNodeExpanded":
			FormDivBasicFieldToField(&inst.IsProducersNodeExpanded, formDiv)
		case "IsConsumersNodeExpanded":
			FormDivBasicFieldToField(&inst.IsConsumersNodeExpanded, formDiv)
		case "Views":
			StageSetFormDivSliceOfPointersToField(inst, "Views", &inst.Views, func() []*capture.View { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.View]() }, formDiv, probe)
		case "Concepts":
			StageSetFormDivSliceOfPointersToField(inst, "Concepts", &inst.Concepts, func() []*capture.Concept { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Concept]() }, formDiv, probe)
		case "models.ContentCorrespondence:CaptureDeliverables":
			StageSetFormDivReverseSliceOfPointersToField(inst, "CaptureDeliverables", func() []*models.ContentCorrespondence { return probe.stageOfInterest.GetInstancesByOrder[*models.ContentCorrespondence]() }, func(owner *models.ContentCorrespondence) *[]*capture.Deliverable { return &owner.CaptureDeliverables }, formDiv, probe)
		case "capture.Concern:Inputs":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Inputs", func() []*capture.Concern { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Concern]() }, func(owner *capture.Concern) *[]*capture.Deliverable { return &owner.Inputs }, formDiv, probe)
		case "capture.Concern:Outputs":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Outputs", func() []*capture.Concern { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Concern]() }, func(owner *capture.Concern) *[]*capture.Deliverable { return &owner.Outputs }, formDiv, probe)
		case "capture.Deliverable:SubDeliverables":
			StageSetFormDivReverseSliceOfPointersToField(inst, "SubDeliverables", func() []*capture.Deliverable { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Deliverable]() }, func(owner *capture.Deliverable) *[]*capture.Deliverable { return &owner.SubDeliverables }, formDiv, probe)
		case "capture.Diagram:DeliverablesWhoseNodeIsExpanded":
			StageSetFormDivReverseSliceOfPointersToField(inst, "DeliverablesWhoseNodeIsExpanded", func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.Deliverable { return &owner.DeliverablesWhoseNodeIsExpanded }, formDiv, probe)
		case "capture.Diagram:DeliverablesWhoseViewsNodeIsExpanded":
			StageSetFormDivReverseSliceOfPointersToField(inst, "DeliverablesWhoseViewsNodeIsExpanded", func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.Deliverable { return &owner.DeliverablesWhoseViewsNodeIsExpanded }, formDiv, probe)
		case "capture.Diagram:DeliverablesWhoseConceptsNodeIsExpanded":
			StageSetFormDivReverseSliceOfPointersToField(inst, "DeliverablesWhoseConceptsNodeIsExpanded", func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.Deliverable { return &owner.DeliverablesWhoseConceptsNodeIsExpanded }, formDiv, probe)
		case "capture.Library:RootDeliverables":
			StageSetFormDivReverseSliceOfPointersToField(inst, "RootDeliverables", func() []*capture.Library { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Library]() }, func(owner *capture.Library) *[]*capture.Deliverable { return &owner.RootDeliverables }, formDiv, probe)
		case "capture.Note:Deliverables":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Deliverables", func() []*capture.Note { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Note]() }, func(owner *capture.Note) *[]*capture.Deliverable { return &owner.Deliverables }, formDiv, probe)
		}
	}
}

func saveStageSet_DeliverableCompositionShape_CaptureStage(
	inst *capture.DeliverableCompositionShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Deliverable":
			StageSetFormDivSelectFieldToField(&inst.Deliverable, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.Deliverable](), formDiv)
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
			StageSetFormDivSliceOfPointersToField(inst, "ControlPointShapes", &inst.ControlPointShapes, func() []*capture.ControlPointShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.ControlPointShape]() }, formDiv, probe)
		case "capture.Diagram:DeliverableComposition_Shapes":
			StageSetFormDivReverseSliceOfPointersToField(inst, "DeliverableComposition_Shapes", func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.DeliverableCompositionShape { return &owner.DeliverableComposition_Shapes }, formDiv, probe)
		}
	}
}

func saveStageSet_DeliverableConceptShape_CaptureStage(
	inst *capture.DeliverableConceptShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Deliverable":
			StageSetFormDivSelectFieldToField(&inst.Deliverable, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.Deliverable](), formDiv)
		case "Concept":
			StageSetFormDivSelectFieldToField(&inst.Concept, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.Concept](), formDiv)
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
			StageSetFormDivSliceOfPointersToField(inst, "ControlPointShapes", &inst.ControlPointShapes, func() []*capture.ControlPointShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.ControlPointShape]() }, formDiv, probe)
		case "capture.Diagram:DeliverableConceptShapes":
			StageSetFormDivReverseSliceOfPointersToField(inst, "DeliverableConceptShapes", func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.DeliverableConceptShape { return &owner.DeliverableConceptShapes }, formDiv, probe)
		}
	}
}

func saveStageSet_DeliverableShape_CaptureStage(
	inst *capture.DeliverableShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Deliverable":
			StageSetFormDivSelectFieldToField(&inst.Deliverable, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.Deliverable](), formDiv)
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
		case "capture.Diagram:Deliverable_Shapes":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Deliverable_Shapes", func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.DeliverableShape { return &owner.Deliverable_Shapes }, formDiv, probe)
		}
	}
}

func saveStageSet_DeliverableViewShape_CaptureStage(
	inst *capture.DeliverableViewShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Deliverable":
			StageSetFormDivSelectFieldToField(&inst.Deliverable, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.Deliverable](), formDiv)
		case "View":
			StageSetFormDivSelectFieldToField(&inst.View, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.View](), formDiv)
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
			StageSetFormDivSliceOfPointersToField(inst, "ControlPointShapes", &inst.ControlPointShapes, func() []*capture.ControlPointShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.ControlPointShape]() }, formDiv, probe)
		case "capture.Diagram:DeliverableViewShapes":
			StageSetFormDivReverseSliceOfPointersToField(inst, "DeliverableViewShapes", func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.DeliverableViewShape { return &owner.DeliverableViewShapes }, formDiv, probe)
		}
	}
}

func saveStageSet_Diagram_CaptureStage(
	inst *capture.Diagram,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&inst.ComputedPrefix, formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&inst.IsExpanded, formDiv)
		case "IsChecked":
			FormDivBasicFieldToField(&inst.IsChecked, formDiv)
		case "IsEditable_":
			FormDivBasicFieldToField(&inst.IsEditable_, formDiv)
		case "IsShowPivotCorrespondences":
			FormDivBasicFieldToField(&inst.IsShowPivotCorrespondences, formDiv)
		case "ShowPrefix":
			FormDivBasicFieldToField(&inst.ShowPrefix, formDiv)
		case "DefaultBoxWidth":
			FormDivBasicFieldToField(&inst.DefaultBoxWidth, formDiv)
		case "DefaultBoxHeigth":
			FormDivBasicFieldToField(&inst.DefaultBoxHeigth, formDiv)
		case "Width":
			FormDivBasicFieldToField(&inst.Width, formDiv)
		case "Height":
			FormDivBasicFieldToField(&inst.Height, formDiv)
		case "ConcernsWhoseRequirementsNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "ConcernsWhoseRequirementsNodeIsExpanded", &inst.ConcernsWhoseRequirementsNodeIsExpanded, func() []*capture.Concern { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Concern]() }, formDiv, probe)
		case "IsRequirementsNodeExpanded":
			FormDivBasicFieldToField(&inst.IsRequirementsNodeExpanded, formDiv)
		case "IsViewsNodeExpanded":
			FormDivBasicFieldToField(&inst.IsViewsNodeExpanded, formDiv)
		case "IsConceptsNodeExpanded":
			FormDivBasicFieldToField(&inst.IsConceptsNodeExpanded, formDiv)
		case "Deliverable_Shapes":
			StageSetFormDivSliceOfPointersToField(inst, "Deliverable_Shapes", &inst.Deliverable_Shapes, func() []*capture.DeliverableShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.DeliverableShape]() }, formDiv, probe)
		case "DeliverablesWhoseNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "DeliverablesWhoseNodeIsExpanded", &inst.DeliverablesWhoseNodeIsExpanded, func() []*capture.Deliverable { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Deliverable]() }, formDiv, probe)
		case "DeliverablesWhoseViewsNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "DeliverablesWhoseViewsNodeIsExpanded", &inst.DeliverablesWhoseViewsNodeIsExpanded, func() []*capture.Deliverable { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Deliverable]() }, formDiv, probe)
		case "DeliverablesWhoseConceptsNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "DeliverablesWhoseConceptsNodeIsExpanded", &inst.DeliverablesWhoseConceptsNodeIsExpanded, func() []*capture.Deliverable { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Deliverable]() }, formDiv, probe)
		case "IsPBSNodeExpanded":
			FormDivBasicFieldToField(&inst.IsPBSNodeExpanded, formDiv)
		case "DeliverableComposition_Shapes":
			StageSetFormDivSliceOfPointersToField(inst, "DeliverableComposition_Shapes", &inst.DeliverableComposition_Shapes, func() []*capture.DeliverableCompositionShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.DeliverableCompositionShape]() }, formDiv, probe)
		case "IsConcernsNodeExpanded":
			FormDivBasicFieldToField(&inst.IsConcernsNodeExpanded, formDiv)
		case "Concern_Shapes":
			StageSetFormDivSliceOfPointersToField(inst, "Concern_Shapes", &inst.Concern_Shapes, func() []*capture.ConcernShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.ConcernShape]() }, formDiv, probe)
		case "ConcernsWhoseNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "ConcernsWhoseNodeIsExpanded", &inst.ConcernsWhoseNodeIsExpanded, func() []*capture.Concern { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Concern]() }, formDiv, probe)
		case "ConcernsWhoseInputNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "ConcernsWhoseInputNodeIsExpanded", &inst.ConcernsWhoseInputNodeIsExpanded, func() []*capture.Concern { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Concern]() }, formDiv, probe)
		case "ConcernsWhoseStakeholderNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "ConcernsWhoseStakeholderNodeIsExpanded", &inst.ConcernsWhoseStakeholderNodeIsExpanded, func() []*capture.Concern { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Concern]() }, formDiv, probe)
		case "ConcernssWhoseOutputNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "ConcernssWhoseOutputNodeIsExpanded", &inst.ConcernssWhoseOutputNodeIsExpanded, func() []*capture.Concern { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Concern]() }, formDiv, probe)
		case "ConcernComposition_Shapes":
			StageSetFormDivSliceOfPointersToField(inst, "ConcernComposition_Shapes", &inst.ConcernComposition_Shapes, func() []*capture.ConcernCompositionShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.ConcernCompositionShape]() }, formDiv, probe)
		case "ConcernInputShapes":
			StageSetFormDivSliceOfPointersToField(inst, "ConcernInputShapes", &inst.ConcernInputShapes, func() []*capture.ConcernInputShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.ConcernInputShape]() }, formDiv, probe)
		case "ConcernOutputShapes":
			StageSetFormDivSliceOfPointersToField(inst, "ConcernOutputShapes", &inst.ConcernOutputShapes, func() []*capture.ConcernOutputShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.ConcernOutputShape]() }, formDiv, probe)
		case "Note_Shapes":
			StageSetFormDivSliceOfPointersToField(inst, "Note_Shapes", &inst.Note_Shapes, func() []*capture.NoteShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.NoteShape]() }, formDiv, probe)
		case "NotesWhoseNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "NotesWhoseNodeIsExpanded", &inst.NotesWhoseNodeIsExpanded, func() []*capture.Note { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Note]() }, formDiv, probe)
		case "IsNotesNodeExpanded":
			FormDivBasicFieldToField(&inst.IsNotesNodeExpanded, formDiv)
		case "NoteDeliverableShapes":
			StageSetFormDivSliceOfPointersToField(inst, "NoteDeliverableShapes", &inst.NoteDeliverableShapes, func() []*capture.NoteDeliverableShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.NoteDeliverableShape]() }, formDiv, probe)
		case "NoteTaskShapes":
			StageSetFormDivSliceOfPointersToField(inst, "NoteTaskShapes", &inst.NoteTaskShapes, func() []*capture.NoteTaskShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.NoteTaskShape]() }, formDiv, probe)
		case "NoteResourceShapes":
			StageSetFormDivSliceOfPointersToField(inst, "NoteResourceShapes", &inst.NoteResourceShapes, func() []*capture.NoteStakeholderShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.NoteStakeholderShape]() }, formDiv, probe)
		case "NoteViewShapes":
			StageSetFormDivSliceOfPointersToField(inst, "NoteViewShapes", &inst.NoteViewShapes, func() []*capture.NoteViewShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.NoteViewShape]() }, formDiv, probe)
		case "NoteConceptShapes":
			StageSetFormDivSliceOfPointersToField(inst, "NoteConceptShapes", &inst.NoteConceptShapes, func() []*capture.NoteConceptShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.NoteConceptShape]() }, formDiv, probe)
		case "Stakeholder_Shapes":
			StageSetFormDivSliceOfPointersToField(inst, "Stakeholder_Shapes", &inst.Stakeholder_Shapes, func() []*capture.StakeholderShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.StakeholderShape]() }, formDiv, probe)
		case "ResourcesWhoseNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "ResourcesWhoseNodeIsExpanded", &inst.ResourcesWhoseNodeIsExpanded, func() []*capture.Stakeholder { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Stakeholder]() }, formDiv, probe)
		case "IsStakeholdersNodeExpanded":
			FormDivBasicFieldToField(&inst.IsStakeholdersNodeExpanded, formDiv)
		case "ResourceComposition_Shapes":
			StageSetFormDivSliceOfPointersToField(inst, "ResourceComposition_Shapes", &inst.ResourceComposition_Shapes, func() []*capture.StakeholderCompositionShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.StakeholderCompositionShape]() }, formDiv, probe)
		case "StakeholderConcernShapes":
			StageSetFormDivSliceOfPointersToField(inst, "StakeholderConcernShapes", &inst.StakeholderConcernShapes, func() []*capture.StakeholderConcernShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.StakeholderConcernShape]() }, formDiv, probe)
		case "Requirement_Shapes":
			StageSetFormDivSliceOfPointersToField(inst, "Requirement_Shapes", &inst.Requirement_Shapes, func() []*capture.RequirementShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.RequirementShape]() }, formDiv, probe)
		case "RequirementsWhoseNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "RequirementsWhoseNodeIsExpanded", &inst.RequirementsWhoseNodeIsExpanded, func() []*capture.Requirement { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Requirement]() }, formDiv, probe)
		case "RequirementsWhoseConcernsNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "RequirementsWhoseConcernsNodeIsExpanded", &inst.RequirementsWhoseConcernsNodeIsExpanded, func() []*capture.Requirement { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Requirement]() }, formDiv, probe)
		case "RequirementsWhoseViewsNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "RequirementsWhoseViewsNodeIsExpanded", &inst.RequirementsWhoseViewsNodeIsExpanded, func() []*capture.Requirement { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Requirement]() }, formDiv, probe)
		case "RequirementsWhoseConceptsNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "RequirementsWhoseConceptsNodeIsExpanded", &inst.RequirementsWhoseConceptsNodeIsExpanded, func() []*capture.Requirement { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Requirement]() }, formDiv, probe)
		case "RequirementConcernShapes":
			StageSetFormDivSliceOfPointersToField(inst, "RequirementConcernShapes", &inst.RequirementConcernShapes, func() []*capture.RequirementConcernShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.RequirementConcernShape]() }, formDiv, probe)
		case "RequirementViewShapes":
			StageSetFormDivSliceOfPointersToField(inst, "RequirementViewShapes", &inst.RequirementViewShapes, func() []*capture.RequirementViewShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.RequirementViewShape]() }, formDiv, probe)
		case "RequirementConceptShapes":
			StageSetFormDivSliceOfPointersToField(inst, "RequirementConceptShapes", &inst.RequirementConceptShapes, func() []*capture.RequirementConceptShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.RequirementConceptShape]() }, formDiv, probe)
		case "View_Shapes":
			StageSetFormDivSliceOfPointersToField(inst, "View_Shapes", &inst.View_Shapes, func() []*capture.ViewShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.ViewShape]() }, formDiv, probe)
		case "ViewsWhoseNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "ViewsWhoseNodeIsExpanded", &inst.ViewsWhoseNodeIsExpanded, func() []*capture.View { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.View]() }, formDiv, probe)
		case "ViewsWhoseDeliverablesNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "ViewsWhoseDeliverablesNodeIsExpanded", &inst.ViewsWhoseDeliverablesNodeIsExpanded, func() []*capture.View { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.View]() }, formDiv, probe)
		case "ViewsWhoseConceptsNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "ViewsWhoseConceptsNodeIsExpanded", &inst.ViewsWhoseConceptsNodeIsExpanded, func() []*capture.View { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.View]() }, formDiv, probe)
		case "ViewsWhoseRequirementsNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "ViewsWhoseRequirementsNodeIsExpanded", &inst.ViewsWhoseRequirementsNodeIsExpanded, func() []*capture.View { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.View]() }, formDiv, probe)
		case "ViewsWhoseNotesNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "ViewsWhoseNotesNodeIsExpanded", &inst.ViewsWhoseNotesNodeIsExpanded, func() []*capture.View { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.View]() }, formDiv, probe)
		case "DeliverableViewShapes":
			StageSetFormDivSliceOfPointersToField(inst, "DeliverableViewShapes", &inst.DeliverableViewShapes, func() []*capture.DeliverableViewShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.DeliverableViewShape]() }, formDiv, probe)
		case "ViewConceptShapes":
			StageSetFormDivSliceOfPointersToField(inst, "ViewConceptShapes", &inst.ViewConceptShapes, func() []*capture.ViewConceptShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.ViewConceptShape]() }, formDiv, probe)
		case "Concept_Shapes":
			StageSetFormDivSliceOfPointersToField(inst, "Concept_Shapes", &inst.Concept_Shapes, func() []*capture.ConceptShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.ConceptShape]() }, formDiv, probe)
		case "ConceptsWhoseNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "ConceptsWhoseNodeIsExpanded", &inst.ConceptsWhoseNodeIsExpanded, func() []*capture.Concept { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Concept]() }, formDiv, probe)
		case "ConceptsWhoseViewsNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "ConceptsWhoseViewsNodeIsExpanded", &inst.ConceptsWhoseViewsNodeIsExpanded, func() []*capture.Concept { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Concept]() }, formDiv, probe)
		case "ConceptsWhoseDeliverablesNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "ConceptsWhoseDeliverablesNodeIsExpanded", &inst.ConceptsWhoseDeliverablesNodeIsExpanded, func() []*capture.Concept { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Concept]() }, formDiv, probe)
		case "ConceptsWhoseRequirementsNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "ConceptsWhoseRequirementsNodeIsExpanded", &inst.ConceptsWhoseRequirementsNodeIsExpanded, func() []*capture.Concept { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Concept]() }, formDiv, probe)
		case "ConceptsWhoseNotesNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "ConceptsWhoseNotesNodeIsExpanded", &inst.ConceptsWhoseNotesNodeIsExpanded, func() []*capture.Concept { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Concept]() }, formDiv, probe)
		case "DeliverableConceptShapes":
			StageSetFormDivSliceOfPointersToField(inst, "DeliverableConceptShapes", &inst.DeliverableConceptShapes, func() []*capture.DeliverableConceptShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.DeliverableConceptShape]() }, formDiv, probe)
		case "Library_Shapes":
			StageSetFormDivSliceOfPointersToField(inst, "Library_Shapes", &inst.Library_Shapes, func() []*capture.LibraryShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.LibraryShape]() }, formDiv, probe)
		case "IsLibrariesNodeExpanded":
			FormDivBasicFieldToField(&inst.IsLibrariesNodeExpanded, formDiv)
		case "LibrariesWhoseNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "LibrariesWhoseNodeIsExpanded", &inst.LibrariesWhoseNodeIsExpanded, func() []*capture.Library { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Library]() }, formDiv, probe)
		case "models.DiagramCorrespondence:CaptureDiagrams":
			StageSetFormDivReverseSliceOfPointersToField(inst, "CaptureDiagrams", func() []*models.DiagramCorrespondence { return probe.stageOfInterest.GetInstancesByOrder[*models.DiagramCorrespondence]() }, func(owner *models.DiagramCorrespondence) *[]*capture.Diagram { return &owner.CaptureDiagrams }, formDiv, probe)
		case "capture.Library:Diagrams":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Diagrams", func() []*capture.Library { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Library]() }, func(owner *capture.Library) *[]*capture.Diagram { return &owner.Diagrams }, formDiv, probe)
		}
	}
}

func saveStageSet_Library_CaptureStage(
	inst *capture.Library,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "IsRootLibrary":
			FormDivBasicFieldToField(&inst.IsRootLibrary, formDiv)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&inst.ComputedPrefix, formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&inst.IsExpanded, formDiv)
		case "RootDeliverables":
			StageSetFormDivSliceOfPointersToField(inst, "RootDeliverables", &inst.RootDeliverables, func() []*capture.Deliverable { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Deliverable]() }, formDiv, probe)
		case "RootConcerns":
			StageSetFormDivSliceOfPointersToField(inst, "RootConcerns", &inst.RootConcerns, func() []*capture.Concern { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Concern]() }, formDiv, probe)
		case "RootStakeholders":
			StageSetFormDivSliceOfPointersToField(inst, "RootStakeholders", &inst.RootStakeholders, func() []*capture.Stakeholder { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Stakeholder]() }, formDiv, probe)
		case "RootRequirements":
			StageSetFormDivSliceOfPointersToField(inst, "RootRequirements", &inst.RootRequirements, func() []*capture.Requirement { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Requirement]() }, formDiv, probe)
		case "RootViews":
			StageSetFormDivSliceOfPointersToField(inst, "RootViews", &inst.RootViews, func() []*capture.View { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.View]() }, formDiv, probe)
		case "RootConcepts":
			StageSetFormDivSliceOfPointersToField(inst, "RootConcepts", &inst.RootConcepts, func() []*capture.Concept { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Concept]() }, formDiv, probe)
		case "AnalysisNeeds":
			StageSetFormDivSliceOfPointersToField(inst, "AnalysisNeeds", &inst.AnalysisNeeds, func() []*capture.AnalysisNeed { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.AnalysisNeed]() }, formDiv, probe)
		case "Notes":
			StageSetFormDivSliceOfPointersToField(inst, "Notes", &inst.Notes, func() []*capture.Note { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Note]() }, formDiv, probe)
		case "Diagrams":
			StageSetFormDivSliceOfPointersToField(inst, "Diagrams", &inst.Diagrams, func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, formDiv, probe)
		case "SubLibraries":
			StageSetFormDivSliceOfPointersToField(inst, "SubLibraries", &inst.SubLibraries, func() []*capture.Library { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Library]() }, formDiv, probe)
		case "NbPixPerCharacter":
			FormDivBasicFieldToField(&inst.NbPixPerCharacter, formDiv)
		case "capture.Diagram:LibrariesWhoseNodeIsExpanded":
			StageSetFormDivReverseSliceOfPointersToField(inst, "LibrariesWhoseNodeIsExpanded", func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.Library { return &owner.LibrariesWhoseNodeIsExpanded }, formDiv, probe)
		case "capture.Library:SubLibraries":
			StageSetFormDivReverseSliceOfPointersToField(inst, "SubLibraries", func() []*capture.Library { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Library]() }, func(owner *capture.Library) *[]*capture.Library { return &owner.SubLibraries }, formDiv, probe)
		}
	}
}

func saveStageSet_LibraryShape_CaptureStage(
	inst *capture.LibraryShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Library":
			StageSetFormDivSelectFieldToField(&inst.Library, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.Library](), formDiv)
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
		case "capture.Diagram:Library_Shapes":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Library_Shapes", func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.LibraryShape { return &owner.Library_Shapes }, formDiv, probe)
		}
	}
}

func saveStageSet_Note_CaptureStage(
	inst *capture.Note,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&inst.ComputedPrefix, formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&inst.IsExpanded, formDiv)
		case "Deliverables":
			StageSetFormDivSliceOfPointersToField(inst, "Deliverables", &inst.Deliverables, func() []*capture.Deliverable { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Deliverable]() }, formDiv, probe)
		case "Tasks":
			StageSetFormDivSliceOfPointersToField(inst, "Tasks", &inst.Tasks, func() []*capture.Concern { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Concern]() }, formDiv, probe)
		case "Resources":
			StageSetFormDivSliceOfPointersToField(inst, "Resources", &inst.Resources, func() []*capture.Stakeholder { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Stakeholder]() }, formDiv, probe)
		case "Views":
			StageSetFormDivSliceOfPointersToField(inst, "Views", &inst.Views, func() []*capture.View { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.View]() }, formDiv, probe)
		case "Concepts":
			StageSetFormDivSliceOfPointersToField(inst, "Concepts", &inst.Concepts, func() []*capture.Concept { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Concept]() }, formDiv, probe)
		case "models.ContentCorrespondence:CaptureNotes":
			StageSetFormDivReverseSliceOfPointersToField(inst, "CaptureNotes", func() []*models.ContentCorrespondence { return probe.stageOfInterest.GetInstancesByOrder[*models.ContentCorrespondence]() }, func(owner *models.ContentCorrespondence) *[]*capture.Note { return &owner.CaptureNotes }, formDiv, probe)
		case "capture.Diagram:NotesWhoseNodeIsExpanded":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NotesWhoseNodeIsExpanded", func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.Note { return &owner.NotesWhoseNodeIsExpanded }, formDiv, probe)
		case "capture.Library:Notes":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Notes", func() []*capture.Library { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Library]() }, func(owner *capture.Library) *[]*capture.Note { return &owner.Notes }, formDiv, probe)
		}
	}
}

func saveStageSet_NoteConceptShape_CaptureStage(
	inst *capture.NoteConceptShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Note":
			StageSetFormDivSelectFieldToField(&inst.Note, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.Note](), formDiv)
		case "Concept":
			StageSetFormDivSelectFieldToField(&inst.Concept, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.Concept](), formDiv)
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
			StageSetFormDivSliceOfPointersToField(inst, "ControlPointShapes", &inst.ControlPointShapes, func() []*capture.ControlPointShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.ControlPointShape]() }, formDiv, probe)
		case "capture.Diagram:NoteConceptShapes":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NoteConceptShapes", func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.NoteConceptShape { return &owner.NoteConceptShapes }, formDiv, probe)
		}
	}
}

func saveStageSet_NoteDeliverableShape_CaptureStage(
	inst *capture.NoteDeliverableShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Note":
			StageSetFormDivSelectFieldToField(&inst.Note, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.Note](), formDiv)
		case "Deliverable":
			StageSetFormDivSelectFieldToField(&inst.Deliverable, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.Deliverable](), formDiv)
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
			StageSetFormDivSliceOfPointersToField(inst, "ControlPointShapes", &inst.ControlPointShapes, func() []*capture.ControlPointShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.ControlPointShape]() }, formDiv, probe)
		case "capture.Diagram:NoteDeliverableShapes":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NoteDeliverableShapes", func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.NoteDeliverableShape { return &owner.NoteDeliverableShapes }, formDiv, probe)
		}
	}
}

func saveStageSet_NoteShape_CaptureStage(
	inst *capture.NoteShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Note":
			StageSetFormDivSelectFieldToField(&inst.Note, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.Note](), formDiv)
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
		case "capture.Diagram:Note_Shapes":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Note_Shapes", func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.NoteShape { return &owner.Note_Shapes }, formDiv, probe)
		}
	}
}

func saveStageSet_NoteStakeholderShape_CaptureStage(
	inst *capture.NoteStakeholderShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Note":
			StageSetFormDivSelectFieldToField(&inst.Note, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.Note](), formDiv)
		case "Stakeholder":
			StageSetFormDivSelectFieldToField(&inst.Stakeholder, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.Stakeholder](), formDiv)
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
			StageSetFormDivSliceOfPointersToField(inst, "ControlPointShapes", &inst.ControlPointShapes, func() []*capture.ControlPointShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.ControlPointShape]() }, formDiv, probe)
		case "capture.Diagram:NoteResourceShapes":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NoteResourceShapes", func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.NoteStakeholderShape { return &owner.NoteResourceShapes }, formDiv, probe)
		}
	}
}

func saveStageSet_NoteTaskShape_CaptureStage(
	inst *capture.NoteTaskShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Note":
			StageSetFormDivSelectFieldToField(&inst.Note, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.Note](), formDiv)
		case "Task":
			StageSetFormDivSelectFieldToField(&inst.Task, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.Concern](), formDiv)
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
			StageSetFormDivSliceOfPointersToField(inst, "ControlPointShapes", &inst.ControlPointShapes, func() []*capture.ControlPointShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.ControlPointShape]() }, formDiv, probe)
		case "capture.Diagram:NoteTaskShapes":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NoteTaskShapes", func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.NoteTaskShape { return &owner.NoteTaskShapes }, formDiv, probe)
		}
	}
}

func saveStageSet_NoteViewShape_CaptureStage(
	inst *capture.NoteViewShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Note":
			StageSetFormDivSelectFieldToField(&inst.Note, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.Note](), formDiv)
		case "View":
			StageSetFormDivSelectFieldToField(&inst.View, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.View](), formDiv)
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
			StageSetFormDivSliceOfPointersToField(inst, "ControlPointShapes", &inst.ControlPointShapes, func() []*capture.ControlPointShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.ControlPointShape]() }, formDiv, probe)
		case "capture.Diagram:NoteViewShapes":
			StageSetFormDivReverseSliceOfPointersToField(inst, "NoteViewShapes", func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.NoteViewShape { return &owner.NoteViewShapes }, formDiv, probe)
		}
	}
}

func saveStageSet_Requirement_CaptureStage(
	inst *capture.Requirement,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&inst.ComputedPrefix, formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&inst.IsExpanded, formDiv)
		case "SupportLevels":
			StageSetFormDivSliceOfPointersToField(inst, "SupportLevels", &inst.SupportLevels, func() []*capture.SupportLevel { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.SupportLevel]() }, formDiv, probe)
		case "Concerns":
			StageSetFormDivSliceOfPointersToField(inst, "Concerns", &inst.Concerns, func() []*capture.Concern { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Concern]() }, formDiv, probe)
		case "Views":
			StageSetFormDivSliceOfPointersToField(inst, "Views", &inst.Views, func() []*capture.View { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.View]() }, formDiv, probe)
		case "Concepts":
			StageSetFormDivSliceOfPointersToField(inst, "Concepts", &inst.Concepts, func() []*capture.Concept { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Concept]() }, formDiv, probe)
		case "models.ContentCorrespondence:CaptureRequirements":
			StageSetFormDivReverseSliceOfPointersToField(inst, "CaptureRequirements", func() []*models.ContentCorrespondence { return probe.stageOfInterest.GetInstancesByOrder[*models.ContentCorrespondence]() }, func(owner *models.ContentCorrespondence) *[]*capture.Requirement { return &owner.CaptureRequirements }, formDiv, probe)
		case "capture.Diagram:RequirementsWhoseNodeIsExpanded":
			StageSetFormDivReverseSliceOfPointersToField(inst, "RequirementsWhoseNodeIsExpanded", func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.Requirement { return &owner.RequirementsWhoseNodeIsExpanded }, formDiv, probe)
		case "capture.Diagram:RequirementsWhoseConcernsNodeIsExpanded":
			StageSetFormDivReverseSliceOfPointersToField(inst, "RequirementsWhoseConcernsNodeIsExpanded", func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.Requirement { return &owner.RequirementsWhoseConcernsNodeIsExpanded }, formDiv, probe)
		case "capture.Diagram:RequirementsWhoseViewsNodeIsExpanded":
			StageSetFormDivReverseSliceOfPointersToField(inst, "RequirementsWhoseViewsNodeIsExpanded", func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.Requirement { return &owner.RequirementsWhoseViewsNodeIsExpanded }, formDiv, probe)
		case "capture.Diagram:RequirementsWhoseConceptsNodeIsExpanded":
			StageSetFormDivReverseSliceOfPointersToField(inst, "RequirementsWhoseConceptsNodeIsExpanded", func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.Requirement { return &owner.RequirementsWhoseConceptsNodeIsExpanded }, formDiv, probe)
		case "capture.Library:RootRequirements":
			StageSetFormDivReverseSliceOfPointersToField(inst, "RootRequirements", func() []*capture.Library { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Library]() }, func(owner *capture.Library) *[]*capture.Requirement { return &owner.RootRequirements }, formDiv, probe)
		}
	}
}

func saveStageSet_RequirementConceptShape_CaptureStage(
	inst *capture.RequirementConceptShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Requirement":
			StageSetFormDivSelectFieldToField(&inst.Requirement, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.Requirement](), formDiv)
		case "Concept":
			StageSetFormDivSelectFieldToField(&inst.Concept, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.Concept](), formDiv)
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
			StageSetFormDivSliceOfPointersToField(inst, "ControlPointShapes", &inst.ControlPointShapes, func() []*capture.ControlPointShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.ControlPointShape]() }, formDiv, probe)
		case "capture.Diagram:RequirementConceptShapes":
			StageSetFormDivReverseSliceOfPointersToField(inst, "RequirementConceptShapes", func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.RequirementConceptShape { return &owner.RequirementConceptShapes }, formDiv, probe)
		}
	}
}

func saveStageSet_RequirementConcernShape_CaptureStage(
	inst *capture.RequirementConcernShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Requirement":
			StageSetFormDivSelectFieldToField(&inst.Requirement, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.Requirement](), formDiv)
		case "Concern":
			StageSetFormDivSelectFieldToField(&inst.Concern, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.Concern](), formDiv)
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
			StageSetFormDivSliceOfPointersToField(inst, "ControlPointShapes", &inst.ControlPointShapes, func() []*capture.ControlPointShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.ControlPointShape]() }, formDiv, probe)
		case "capture.Diagram:RequirementConcernShapes":
			StageSetFormDivReverseSliceOfPointersToField(inst, "RequirementConcernShapes", func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.RequirementConcernShape { return &owner.RequirementConcernShapes }, formDiv, probe)
		}
	}
}

func saveStageSet_RequirementShape_CaptureStage(
	inst *capture.RequirementShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Requirement":
			StageSetFormDivSelectFieldToField(&inst.Requirement, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.Requirement](), formDiv)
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
		case "capture.Diagram:Requirement_Shapes":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Requirement_Shapes", func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.RequirementShape { return &owner.Requirement_Shapes }, formDiv, probe)
		}
	}
}

func saveStageSet_RequirementViewShape_CaptureStage(
	inst *capture.RequirementViewShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Requirement":
			StageSetFormDivSelectFieldToField(&inst.Requirement, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.Requirement](), formDiv)
		case "View":
			StageSetFormDivSelectFieldToField(&inst.View, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.View](), formDiv)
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
			StageSetFormDivSliceOfPointersToField(inst, "ControlPointShapes", &inst.ControlPointShapes, func() []*capture.ControlPointShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.ControlPointShape]() }, formDiv, probe)
		case "capture.Diagram:RequirementViewShapes":
			StageSetFormDivReverseSliceOfPointersToField(inst, "RequirementViewShapes", func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.RequirementViewShape { return &owner.RequirementViewShapes }, formDiv, probe)
		}
	}
}

func saveStageSet_Stakeholder_CaptureStage(
	inst *capture.Stakeholder,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "IDAirbus":
			FormDivBasicFieldToField(&inst.IDAirbus, formDiv)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&inst.ComputedPrefix, formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&inst.IsExpanded, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Concerns":
			StageSetFormDivSliceOfPointersToField(inst, "Concerns", &inst.Concerns, func() []*capture.Concern { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Concern]() }, formDiv, probe)
		case "SubStakeholders":
			StageSetFormDivSliceOfPointersToField(inst, "SubStakeholders", &inst.SubStakeholders, func() []*capture.Stakeholder { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Stakeholder]() }, formDiv, probe)
		case "models.ContentCorrespondence:CaptureStakeholders":
			StageSetFormDivReverseSliceOfPointersToField(inst, "CaptureStakeholders", func() []*models.ContentCorrespondence { return probe.stageOfInterest.GetInstancesByOrder[*models.ContentCorrespondence]() }, func(owner *models.ContentCorrespondence) *[]*capture.Stakeholder { return &owner.CaptureStakeholders }, formDiv, probe)
		case "capture.Diagram:ResourcesWhoseNodeIsExpanded":
			StageSetFormDivReverseSliceOfPointersToField(inst, "ResourcesWhoseNodeIsExpanded", func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.Stakeholder { return &owner.ResourcesWhoseNodeIsExpanded }, formDiv, probe)
		case "capture.Library:RootStakeholders":
			StageSetFormDivReverseSliceOfPointersToField(inst, "RootStakeholders", func() []*capture.Library { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Library]() }, func(owner *capture.Library) *[]*capture.Stakeholder { return &owner.RootStakeholders }, formDiv, probe)
		case "capture.Note:Resources":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Resources", func() []*capture.Note { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Note]() }, func(owner *capture.Note) *[]*capture.Stakeholder { return &owner.Resources }, formDiv, probe)
		case "capture.Stakeholder:SubStakeholders":
			StageSetFormDivReverseSliceOfPointersToField(inst, "SubStakeholders", func() []*capture.Stakeholder { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Stakeholder]() }, func(owner *capture.Stakeholder) *[]*capture.Stakeholder { return &owner.SubStakeholders }, formDiv, probe)
		}
	}
}

func saveStageSet_StakeholderCompositionShape_CaptureStage(
	inst *capture.StakeholderCompositionShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Stakeholder":
			StageSetFormDivSelectFieldToField(&inst.Stakeholder, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.Stakeholder](), formDiv)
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
			StageSetFormDivSliceOfPointersToField(inst, "ControlPointShapes", &inst.ControlPointShapes, func() []*capture.ControlPointShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.ControlPointShape]() }, formDiv, probe)
		case "capture.Diagram:ResourceComposition_Shapes":
			StageSetFormDivReverseSliceOfPointersToField(inst, "ResourceComposition_Shapes", func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.StakeholderCompositionShape { return &owner.ResourceComposition_Shapes }, formDiv, probe)
		}
	}
}

func saveStageSet_StakeholderConcernShape_CaptureStage(
	inst *capture.StakeholderConcernShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Stakeholder":
			StageSetFormDivSelectFieldToField(&inst.Stakeholder, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.Stakeholder](), formDiv)
		case "Concern":
			StageSetFormDivSelectFieldToField(&inst.Concern, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.Concern](), formDiv)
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
			StageSetFormDivSliceOfPointersToField(inst, "ControlPointShapes", &inst.ControlPointShapes, func() []*capture.ControlPointShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.ControlPointShape]() }, formDiv, probe)
		case "capture.Diagram:StakeholderConcernShapes":
			StageSetFormDivReverseSliceOfPointersToField(inst, "StakeholderConcernShapes", func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.StakeholderConcernShape { return &owner.StakeholderConcernShapes }, formDiv, probe)
		}
	}
}

func saveStageSet_StakeholderShape_CaptureStage(
	inst *capture.StakeholderShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Stakeholder":
			StageSetFormDivSelectFieldToField(&inst.Stakeholder, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.Stakeholder](), formDiv)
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
		case "capture.Diagram:Stakeholder_Shapes":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Stakeholder_Shapes", func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.StakeholderShape { return &owner.Stakeholder_Shapes }, formDiv, probe)
		}
	}
}

func saveStageSet_SupportLevel_CaptureStage(
	inst *capture.SupportLevel,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Tool":
			StageSetFormDivSelectFieldToField(&inst.Tool, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.Tool](), formDiv)
		case "capture.Requirement:SupportLevels":
			StageSetFormDivReverseSliceOfPointersToField(inst, "SupportLevels", func() []*capture.Requirement { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Requirement]() }, func(owner *capture.Requirement) *[]*capture.SupportLevel { return &owner.SupportLevels }, formDiv, probe)
		}
	}
}

func saveStageSet_Tool_CaptureStage(
	inst *capture.Tool,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "capture.Concept:Tools":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Tools", func() []*capture.Concept { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Concept]() }, func(owner *capture.Concept) *[]*capture.Tool { return &owner.Tools }, formDiv, probe)
		}
	}
}

func saveStageSet_View_CaptureStage(
	inst *capture.View,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&inst.ComputedPrefix, formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&inst.IsExpanded, formDiv)
		case "Description":
			FormDivBasicFieldToField(&inst.Description, formDiv)
		case "Concepts":
			StageSetFormDivSliceOfPointersToField(inst, "Concepts", &inst.Concepts, func() []*capture.Concept { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Concept]() }, formDiv, probe)
		case "models.ContentCorrespondence:CaptureViews":
			StageSetFormDivReverseSliceOfPointersToField(inst, "CaptureViews", func() []*models.ContentCorrespondence { return probe.stageOfInterest.GetInstancesByOrder[*models.ContentCorrespondence]() }, func(owner *models.ContentCorrespondence) *[]*capture.View { return &owner.CaptureViews }, formDiv, probe)
		case "capture.Deliverable:Views":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Views", func() []*capture.Deliverable { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Deliverable]() }, func(owner *capture.Deliverable) *[]*capture.View { return &owner.Views }, formDiv, probe)
		case "capture.Diagram:ViewsWhoseNodeIsExpanded":
			StageSetFormDivReverseSliceOfPointersToField(inst, "ViewsWhoseNodeIsExpanded", func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.View { return &owner.ViewsWhoseNodeIsExpanded }, formDiv, probe)
		case "capture.Diagram:ViewsWhoseDeliverablesNodeIsExpanded":
			StageSetFormDivReverseSliceOfPointersToField(inst, "ViewsWhoseDeliverablesNodeIsExpanded", func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.View { return &owner.ViewsWhoseDeliverablesNodeIsExpanded }, formDiv, probe)
		case "capture.Diagram:ViewsWhoseConceptsNodeIsExpanded":
			StageSetFormDivReverseSliceOfPointersToField(inst, "ViewsWhoseConceptsNodeIsExpanded", func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.View { return &owner.ViewsWhoseConceptsNodeIsExpanded }, formDiv, probe)
		case "capture.Diagram:ViewsWhoseRequirementsNodeIsExpanded":
			StageSetFormDivReverseSliceOfPointersToField(inst, "ViewsWhoseRequirementsNodeIsExpanded", func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.View { return &owner.ViewsWhoseRequirementsNodeIsExpanded }, formDiv, probe)
		case "capture.Diagram:ViewsWhoseNotesNodeIsExpanded":
			StageSetFormDivReverseSliceOfPointersToField(inst, "ViewsWhoseNotesNodeIsExpanded", func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.View { return &owner.ViewsWhoseNotesNodeIsExpanded }, formDiv, probe)
		case "capture.Library:RootViews":
			StageSetFormDivReverseSliceOfPointersToField(inst, "RootViews", func() []*capture.Library { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Library]() }, func(owner *capture.Library) *[]*capture.View { return &owner.RootViews }, formDiv, probe)
		case "capture.Note:Views":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Views", func() []*capture.Note { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Note]() }, func(owner *capture.Note) *[]*capture.View { return &owner.Views }, formDiv, probe)
		case "capture.Requirement:Views":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Views", func() []*capture.Requirement { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Requirement]() }, func(owner *capture.Requirement) *[]*capture.View { return &owner.Views }, formDiv, probe)
		}
	}
}

func saveStageSet_ViewConceptShape_CaptureStage(
	inst *capture.ViewConceptShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "View":
			StageSetFormDivSelectFieldToField(&inst.View, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.View](), formDiv)
		case "Concept":
			StageSetFormDivSelectFieldToField(&inst.Concept, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.Concept](), formDiv)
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
			StageSetFormDivSliceOfPointersToField(inst, "ControlPointShapes", &inst.ControlPointShapes, func() []*capture.ControlPointShape { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.ControlPointShape]() }, formDiv, probe)
		case "capture.Diagram:ViewConceptShapes":
			StageSetFormDivReverseSliceOfPointersToField(inst, "ViewConceptShapes", func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.ViewConceptShape { return &owner.ViewConceptShapes }, formDiv, probe)
		}
	}
}

func saveStageSet_ViewShape_CaptureStage(
	inst *capture.ViewShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "View":
			StageSetFormDivSelectFieldToField(&inst.View, probe.stageOfInterest.CaptureStage.GetInstancesSet[*capture.View](), formDiv)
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
		case "capture.Diagram:View_Shapes":
			StageSetFormDivReverseSliceOfPointersToField(inst, "View_Shapes", func() []*capture.Diagram { return probe.stageOfInterest.CaptureStage.GetInstancesByOrder[*capture.Diagram]() }, func(owner *capture.Diagram) *[]*capture.ViewShape { return &owner.View_Shapes }, formDiv, probe)
		}
	}
}

func saveStageSet_Book_BookStage(
	inst *book.Book,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Subtitle":
			FormDivBasicFieldToField(&inst.Subtitle, formDiv)
		case "Authors":
			FormDivBasicFieldToField(&inst.Authors, formDiv)
		case "VersionInfo":
			FormDivBasicFieldToField(&inst.VersionInfo, formDiv)
		case "Introduction":
			FormDivBasicFieldToField(&inst.Introduction, formDiv)
		case "LogoSVG":
			FormDivBasicFieldToField(&inst.LogoSVG, formDiv)
		case "Chapters":
			StageSetFormDivSliceOfPointersToField(inst, "Chapters", &inst.Chapters, func() []*book.Chapter { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.Chapter]() }, formDiv, probe)
		case "IsChaptersNodeExpanded":
			FormDivBasicFieldToField(&inst.IsChaptersNodeExpanded, formDiv)
		case "ChaptersWhoseNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "ChaptersWhoseNodeIsExpanded", &inst.ChaptersWhoseNodeIsExpanded, func() []*book.Chapter { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.Chapter]() }, formDiv, probe)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&inst.ComputedPrefix, formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&inst.IsExpanded, formDiv)
		case "LayoutDirection":
			StageSetFormDivEnumIntFieldToField(&inst.LayoutDirection, formDiv)
		case "models.ContentCorrespondence:TargetBooks":
			StageSetFormDivReverseSliceOfPointersToField(inst, "TargetBooks", func() []*models.ContentCorrespondence { return probe.stageOfInterest.GetInstancesByOrder[*models.ContentCorrespondence]() }, func(owner *models.ContentCorrespondence) *[]*book.Book { return &owner.TargetBooks }, formDiv, probe)
		case "book.DiagramBook:Books":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Books", func() []*book.DiagramBook { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.DiagramBook]() }, func(owner *book.DiagramBook) *[]*book.Book { return &owner.Books }, formDiv, probe)
		case "book.Library:Books":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Books", func() []*book.Library { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.Library]() }, func(owner *book.Library) *[]*book.Book { return &owner.Books }, formDiv, probe)
		case "book.Library:BooksWhoseNodeIsExpanded":
			StageSetFormDivReverseSliceOfPointersToField(inst, "BooksWhoseNodeIsExpanded", func() []*book.Library { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.Library]() }, func(owner *book.Library) *[]*book.Book { return &owner.BooksWhoseNodeIsExpanded }, formDiv, probe)
		}
	}
}

func saveStageSet_BookShape_BookStage(
	inst *book.BookShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Book":
			StageSetFormDivSelectFieldToField(&inst.Book, probe.stageOfInterest.BookStage.GetInstancesSet[*book.Book](), formDiv)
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
		case "book.DiagramBook:Book_Shapes":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Book_Shapes", func() []*book.DiagramBook { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.DiagramBook]() }, func(owner *book.DiagramBook) *[]*book.BookShape { return &owner.Book_Shapes }, formDiv, probe)
		}
	}
}

func saveStageSet_Chapter_BookStage(
	inst *book.Chapter,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "PrefixCode":
			FormDivBasicFieldToField(&inst.PrefixCode, formDiv)
		case "Summary":
			FormDivBasicFieldToField(&inst.Summary, formDiv)
		case "Paragraphs":
			StageSetFormDivSliceOfPointersToField(inst, "Paragraphs", &inst.Paragraphs, func() []*book.Paragraph { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.Paragraph]() }, formDiv, probe)
		case "Images":
			StageSetFormDivSliceOfPointersToField(inst, "Images", &inst.Images, func() []*book.Image { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.Image]() }, formDiv, probe)
		case "SubChapters":
			StageSetFormDivSliceOfPointersToField(inst, "SubChapters", &inst.SubChapters, func() []*book.Chapter { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.Chapter]() }, formDiv, probe)
		case "IsParagraphsNodeExpanded":
			FormDivBasicFieldToField(&inst.IsParagraphsNodeExpanded, formDiv)
		case "IsImagesNodeExpanded":
			FormDivBasicFieldToField(&inst.IsImagesNodeExpanded, formDiv)
		case "IsSubChaptersNodeExpanded":
			FormDivBasicFieldToField(&inst.IsSubChaptersNodeExpanded, formDiv)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&inst.ComputedPrefix, formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&inst.IsExpanded, formDiv)
		case "LayoutDirection":
			StageSetFormDivEnumIntFieldToField(&inst.LayoutDirection, formDiv)
		case "models.ContentCorrespondence:TargetChapters":
			StageSetFormDivReverseSliceOfPointersToField(inst, "TargetChapters", func() []*models.ContentCorrespondence { return probe.stageOfInterest.GetInstancesByOrder[*models.ContentCorrespondence]() }, func(owner *models.ContentCorrespondence) *[]*book.Chapter { return &owner.TargetChapters }, formDiv, probe)
		case "models.DiagramCorrespondence:TargetChapters":
			StageSetFormDivReverseSliceOfPointersToField(inst, "TargetChapters", func() []*models.DiagramCorrespondence { return probe.stageOfInterest.GetInstancesByOrder[*models.DiagramCorrespondence]() }, func(owner *models.DiagramCorrespondence) *[]*book.Chapter { return &owner.TargetChapters }, formDiv, probe)
		case "book.Book:Chapters":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Chapters", func() []*book.Book { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.Book]() }, func(owner *book.Book) *[]*book.Chapter { return &owner.Chapters }, formDiv, probe)
		case "book.Book:ChaptersWhoseNodeIsExpanded":
			StageSetFormDivReverseSliceOfPointersToField(inst, "ChaptersWhoseNodeIsExpanded", func() []*book.Book { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.Book]() }, func(owner *book.Book) *[]*book.Chapter { return &owner.ChaptersWhoseNodeIsExpanded }, formDiv, probe)
		case "book.Chapter:SubChapters":
			StageSetFormDivReverseSliceOfPointersToField(inst, "SubChapters", func() []*book.Chapter { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.Chapter]() }, func(owner *book.Chapter) *[]*book.Chapter { return &owner.SubChapters }, formDiv, probe)
		case "book.DiagramBook:Chapters":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Chapters", func() []*book.DiagramBook { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.DiagramBook]() }, func(owner *book.DiagramBook) *[]*book.Chapter { return &owner.Chapters }, formDiv, probe)
		}
	}
}

func saveStageSet_ChapterShape_BookStage(
	inst *book.ChapterShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Chapter":
			StageSetFormDivSelectFieldToField(&inst.Chapter, probe.stageOfInterest.BookStage.GetInstancesSet[*book.Chapter](), formDiv)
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
		case "book.DiagramBook:Chapter_Shapes":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Chapter_Shapes", func() []*book.DiagramBook { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.DiagramBook]() }, func(owner *book.DiagramBook) *[]*book.ChapterShape { return &owner.Chapter_Shapes }, formDiv, probe)
		}
	}
}

func saveStageSet_DiagramBook_BookStage(
	inst *book.DiagramBook,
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
		case "Books":
			StageSetFormDivSliceOfPointersToField(inst, "Books", &inst.Books, func() []*book.Book { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.Book]() }, formDiv, probe)
		case "Book_Shapes":
			StageSetFormDivSliceOfPointersToField(inst, "Book_Shapes", &inst.Book_Shapes, func() []*book.BookShape { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.BookShape]() }, formDiv, probe)
		case "Chapters":
			StageSetFormDivSliceOfPointersToField(inst, "Chapters", &inst.Chapters, func() []*book.Chapter { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.Chapter]() }, formDiv, probe)
		case "Chapter_Shapes":
			StageSetFormDivSliceOfPointersToField(inst, "Chapter_Shapes", &inst.Chapter_Shapes, func() []*book.ChapterShape { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.ChapterShape]() }, formDiv, probe)
		case "Paragraphs":
			StageSetFormDivSliceOfPointersToField(inst, "Paragraphs", &inst.Paragraphs, func() []*book.Paragraph { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.Paragraph]() }, formDiv, probe)
		case "Paragraph_Shapes":
			StageSetFormDivSliceOfPointersToField(inst, "Paragraph_Shapes", &inst.Paragraph_Shapes, func() []*book.ParagraphShape { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.ParagraphShape]() }, formDiv, probe)
		case "Images":
			StageSetFormDivSliceOfPointersToField(inst, "Images", &inst.Images, func() []*book.Image { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.Image]() }, formDiv, probe)
		case "Image_Shapes":
			StageSetFormDivSliceOfPointersToField(inst, "Image_Shapes", &inst.Image_Shapes, func() []*book.ImageShape { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.ImageShape]() }, formDiv, probe)
		case "IsBooksNodeExpanded":
			FormDivBasicFieldToField(&inst.IsBooksNodeExpanded, formDiv)
		case "IsChaptersNodeExpanded":
			FormDivBasicFieldToField(&inst.IsChaptersNodeExpanded, formDiv)
		case "IsParagraphsNodeExpanded":
			FormDivBasicFieldToField(&inst.IsParagraphsNodeExpanded, formDiv)
		case "IsImagesNodeExpanded":
			FormDivBasicFieldToField(&inst.IsImagesNodeExpanded, formDiv)
		case "book.Library:Diagrams":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Diagrams", func() []*book.Library { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.Library]() }, func(owner *book.Library) *[]*book.DiagramBook { return &owner.Diagrams }, formDiv, probe)
		case "book.Library:DiagramsWhoseNodeIsExpanded":
			StageSetFormDivReverseSliceOfPointersToField(inst, "DiagramsWhoseNodeIsExpanded", func() []*book.Library { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.Library]() }, func(owner *book.Library) *[]*book.DiagramBook { return &owner.DiagramsWhoseNodeIsExpanded }, formDiv, probe)
		}
	}
}

func saveStageSet_Image_BookStage(
	inst *book.Image,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Caption":
			FormDivBasicFieldToField(&inst.Caption, formDiv)
		case "Format":
			StageSetFormDivEnumStringFieldToField(&inst.Format, formDiv)
		case "SvgContent":
			FormDivBasicFieldToField(&inst.SvgContent, formDiv)
		case "Base64Content":
			FormDivBasicFieldToField(&inst.Base64Content, formDiv)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&inst.ComputedPrefix, formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&inst.IsExpanded, formDiv)
		case "models.DiagramCorrespondence:TargetImages":
			StageSetFormDivReverseSliceOfPointersToField(inst, "TargetImages", func() []*models.DiagramCorrespondence { return probe.stageOfInterest.GetInstancesByOrder[*models.DiagramCorrespondence]() }, func(owner *models.DiagramCorrespondence) *[]*book.Image { return &owner.TargetImages }, formDiv, probe)
		case "book.Chapter:Images":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Images", func() []*book.Chapter { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.Chapter]() }, func(owner *book.Chapter) *[]*book.Image { return &owner.Images }, formDiv, probe)
		case "book.DiagramBook:Images":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Images", func() []*book.DiagramBook { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.DiagramBook]() }, func(owner *book.DiagramBook) *[]*book.Image { return &owner.Images }, formDiv, probe)
		case "book.Library:Images":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Images", func() []*book.Library { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.Library]() }, func(owner *book.Library) *[]*book.Image { return &owner.Images }, formDiv, probe)
		case "book.Library:ImagesWhoseNodeIsExpanded":
			StageSetFormDivReverseSliceOfPointersToField(inst, "ImagesWhoseNodeIsExpanded", func() []*book.Library { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.Library]() }, func(owner *book.Library) *[]*book.Image { return &owner.ImagesWhoseNodeIsExpanded }, formDiv, probe)
		case "book.Paragraph:Images":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Images", func() []*book.Paragraph { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.Paragraph]() }, func(owner *book.Paragraph) *[]*book.Image { return &owner.Images }, formDiv, probe)
		}
	}
}

func saveStageSet_ImageShape_BookStage(
	inst *book.ImageShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Image":
			StageSetFormDivSelectFieldToField(&inst.Image, probe.stageOfInterest.BookStage.GetInstancesSet[*book.Image](), formDiv)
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
		case "book.DiagramBook:Image_Shapes":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Image_Shapes", func() []*book.DiagramBook { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.DiagramBook]() }, func(owner *book.DiagramBook) *[]*book.ImageShape { return &owner.Image_Shapes }, formDiv, probe)
		}
	}
}

func saveStageSet_Library_BookStage(
	inst *book.Library,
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
			StageSetFormDivSliceOfPointersToField(inst, "SubLibraries", &inst.SubLibraries, func() []*book.Library { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.Library]() }, formDiv, probe)
		case "Books":
			StageSetFormDivSliceOfPointersToField(inst, "Books", &inst.Books, func() []*book.Book { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.Book]() }, formDiv, probe)
		case "Images":
			StageSetFormDivSliceOfPointersToField(inst, "Images", &inst.Images, func() []*book.Image { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.Image]() }, formDiv, probe)
		case "Diagrams":
			StageSetFormDivSliceOfPointersToField(inst, "Diagrams", &inst.Diagrams, func() []*book.DiagramBook { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.DiagramBook]() }, formDiv, probe)
		case "IsRootLibrary":
			FormDivBasicFieldToField(&inst.IsRootLibrary, formDiv)
		case "NbPixPerCharacter":
			FormDivBasicFieldToField(&inst.NbPixPerCharacter, formDiv)
		case "LogoSVGFile":
			FormDivBasicFieldToField(&inst.LogoSVGFile, formDiv)
		case "IsSubLibrariesNodeExpanded":
			FormDivBasicFieldToField(&inst.IsSubLibrariesNodeExpanded, formDiv)
		case "SubLibrariesWhoseNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "SubLibrariesWhoseNodeIsExpanded", &inst.SubLibrariesWhoseNodeIsExpanded, func() []*book.Library { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.Library]() }, formDiv, probe)
		case "IsBooksNodeExpanded":
			FormDivBasicFieldToField(&inst.IsBooksNodeExpanded, formDiv)
		case "BooksWhoseNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "BooksWhoseNodeIsExpanded", &inst.BooksWhoseNodeIsExpanded, func() []*book.Book { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.Book]() }, formDiv, probe)
		case "IsImagesNodeExpanded":
			FormDivBasicFieldToField(&inst.IsImagesNodeExpanded, formDiv)
		case "ImagesWhoseNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "ImagesWhoseNodeIsExpanded", &inst.ImagesWhoseNodeIsExpanded, func() []*book.Image { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.Image]() }, formDiv, probe)
		case "IsDiagramsNodeExpanded":
			FormDivBasicFieldToField(&inst.IsDiagramsNodeExpanded, formDiv)
		case "DiagramsWhoseNodeIsExpanded":
			StageSetFormDivSliceOfPointersToField(inst, "DiagramsWhoseNodeIsExpanded", &inst.DiagramsWhoseNodeIsExpanded, func() []*book.DiagramBook { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.DiagramBook]() }, formDiv, probe)
		case "book.Library:SubLibraries":
			StageSetFormDivReverseSliceOfPointersToField(inst, "SubLibraries", func() []*book.Library { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.Library]() }, func(owner *book.Library) *[]*book.Library { return &owner.SubLibraries }, formDiv, probe)
		case "book.Library:SubLibrariesWhoseNodeIsExpanded":
			StageSetFormDivReverseSliceOfPointersToField(inst, "SubLibrariesWhoseNodeIsExpanded", func() []*book.Library { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.Library]() }, func(owner *book.Library) *[]*book.Library { return &owner.SubLibrariesWhoseNodeIsExpanded }, formDiv, probe)
		}
	}
}

func saveStageSet_Paragraph_BookStage(
	inst *book.Paragraph,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "IsShowNameInMarkdown":
			FormDivBasicFieldToField(&inst.IsShowNameInMarkdown, formDiv)
		case "Style":
			StageSetFormDivEnumStringFieldToField(&inst.Style, formDiv)
		case "MarkdownText":
			FormDivBasicFieldToField(&inst.MarkdownText, formDiv)
		case "Images":
			StageSetFormDivSliceOfPointersToField(inst, "Images", &inst.Images, func() []*book.Image { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.Image]() }, formDiv, probe)
		case "IsImagesNodeExpanded":
			FormDivBasicFieldToField(&inst.IsImagesNodeExpanded, formDiv)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&inst.ComputedPrefix, formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&inst.IsExpanded, formDiv)
		case "LayoutDirection":
			StageSetFormDivEnumIntFieldToField(&inst.LayoutDirection, formDiv)
		case "models.ContentCorrespondence:TargetParagraphs":
			StageSetFormDivReverseSliceOfPointersToField(inst, "TargetParagraphs", func() []*models.ContentCorrespondence { return probe.stageOfInterest.GetInstancesByOrder[*models.ContentCorrespondence]() }, func(owner *models.ContentCorrespondence) *[]*book.Paragraph { return &owner.TargetParagraphs }, formDiv, probe)
		case "book.Chapter:Paragraphs":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Paragraphs", func() []*book.Chapter { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.Chapter]() }, func(owner *book.Chapter) *[]*book.Paragraph { return &owner.Paragraphs }, formDiv, probe)
		case "book.DiagramBook:Paragraphs":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Paragraphs", func() []*book.DiagramBook { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.DiagramBook]() }, func(owner *book.DiagramBook) *[]*book.Paragraph { return &owner.Paragraphs }, formDiv, probe)
		}
	}
}

func saveStageSet_ParagraphShape_BookStage(
	inst *book.ParagraphShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		case "Name":
			FormDivBasicFieldToField(&inst.Name, formDiv)
		case "Paragraph":
			StageSetFormDivSelectFieldToField(&inst.Paragraph, probe.stageOfInterest.BookStage.GetInstancesSet[*book.Paragraph](), formDiv)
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
		case "book.DiagramBook:Paragraph_Shapes":
			StageSetFormDivReverseSliceOfPointersToField(inst, "Paragraph_Shapes", func() []*book.DiagramBook { return probe.stageOfInterest.BookStage.GetInstancesByOrder[*book.DiagramBook]() }, func(owner *book.DiagramBook) *[]*book.ParagraphShape { return &owner.Paragraph_Shapes }, formDiv, probe)
		}
	}
}


func StageSetNewInstance_BookTargetBookShape_Stage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New BookTargetBookShape",
	}).Stage(probe.formStage)
	inst := new(models.BookTargetBookShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.Lock()
			defer probe.stageOfInterest.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest)
			saveStageSet_BookTargetBookShape_Stage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.Commit()
			updateStageSetTable_BookTargetBookShape_Stage(probe)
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

func StageSetNewInstance_BookTargetChapterShape_Stage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New BookTargetChapterShape",
	}).Stage(probe.formStage)
	inst := new(models.BookTargetChapterShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.Lock()
			defer probe.stageOfInterest.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest)
			saveStageSet_BookTargetChapterShape_Stage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.Commit()
			updateStageSetTable_BookTargetChapterShape_Stage(probe)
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

func StageSetNewInstance_BookTargetImageShape_Stage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New BookTargetImageShape",
	}).Stage(probe.formStage)
	inst := new(models.BookTargetImageShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.Lock()
			defer probe.stageOfInterest.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest)
			saveStageSet_BookTargetImageShape_Stage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.Commit()
			updateStageSetTable_BookTargetImageShape_Stage(probe)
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

func StageSetNewInstance_BookTargetParagraphShape_Stage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New BookTargetParagraphShape",
	}).Stage(probe.formStage)
	inst := new(models.BookTargetParagraphShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.Lock()
			defer probe.stageOfInterest.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest)
			saveStageSet_BookTargetParagraphShape_Stage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.Commit()
			updateStageSetTable_BookTargetParagraphShape_Stage(probe)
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

func StageSetNewInstance_CaptureConceptSet_Stage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New CaptureConceptSet",
	}).Stage(probe.formStage)
	inst := new(models.CaptureConceptSet)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.Lock()
			defer probe.stageOfInterest.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest)
			saveStageSet_CaptureConceptSet_Stage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.Commit()
			updateStageSetTable_CaptureConceptSet_Stage(probe)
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

func StageSetNewInstance_CaptureConceptSetShape_Stage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New CaptureConceptSetShape",
	}).Stage(probe.formStage)
	inst := new(models.CaptureConceptSetShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.Lock()
			defer probe.stageOfInterest.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest)
			saveStageSet_CaptureConceptSetShape_Stage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.Commit()
			updateStageSetTable_CaptureConceptSetShape_Stage(probe)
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

func StageSetNewInstance_CaptureConceptShape_Stage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New CaptureConceptShape",
	}).Stage(probe.formStage)
	inst := new(models.CaptureConceptShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.Lock()
			defer probe.stageOfInterest.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest)
			saveStageSet_CaptureConceptShape_Stage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.Commit()
			updateStageSetTable_CaptureConceptShape_Stage(probe)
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

func StageSetNewInstance_CaptureConcernShape_Stage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New CaptureConcernShape",
	}).Stage(probe.formStage)
	inst := new(models.CaptureConcernShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.Lock()
			defer probe.stageOfInterest.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest)
			saveStageSet_CaptureConcernShape_Stage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.Commit()
			updateStageSetTable_CaptureConcernShape_Stage(probe)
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

func StageSetNewInstance_CaptureDeliverableShape_Stage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New CaptureDeliverableShape",
	}).Stage(probe.formStage)
	inst := new(models.CaptureDeliverableShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.Lock()
			defer probe.stageOfInterest.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest)
			saveStageSet_CaptureDeliverableShape_Stage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.Commit()
			updateStageSetTable_CaptureDeliverableShape_Stage(probe)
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

func StageSetNewInstance_CaptureDiagramShape_Stage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New CaptureDiagramShape",
	}).Stage(probe.formStage)
	inst := new(models.CaptureDiagramShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.Lock()
			defer probe.stageOfInterest.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest)
			saveStageSet_CaptureDiagramShape_Stage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.Commit()
			updateStageSetTable_CaptureDiagramShape_Stage(probe)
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

func StageSetNewInstance_CaptureNoteShape_Stage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New CaptureNoteShape",
	}).Stage(probe.formStage)
	inst := new(models.CaptureNoteShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.Lock()
			defer probe.stageOfInterest.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest)
			saveStageSet_CaptureNoteShape_Stage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.Commit()
			updateStageSetTable_CaptureNoteShape_Stage(probe)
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

func StageSetNewInstance_CaptureRequirementShape_Stage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New CaptureRequirementShape",
	}).Stage(probe.formStage)
	inst := new(models.CaptureRequirementShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.Lock()
			defer probe.stageOfInterest.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest)
			saveStageSet_CaptureRequirementShape_Stage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.Commit()
			updateStageSetTable_CaptureRequirementShape_Stage(probe)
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

func StageSetNewInstance_CaptureStakeholderShape_Stage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New CaptureStakeholderShape",
	}).Stage(probe.formStage)
	inst := new(models.CaptureStakeholderShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.Lock()
			defer probe.stageOfInterest.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest)
			saveStageSet_CaptureStakeholderShape_Stage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.Commit()
			updateStageSetTable_CaptureStakeholderShape_Stage(probe)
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

func StageSetNewInstance_CaptureViewShape_Stage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New CaptureViewShape",
	}).Stage(probe.formStage)
	inst := new(models.CaptureViewShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.Lock()
			defer probe.stageOfInterest.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest)
			saveStageSet_CaptureViewShape_Stage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.Commit()
			updateStageSetTable_CaptureViewShape_Stage(probe)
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

func StageSetNewInstance_ContentCorrespondence_Stage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New ContentCorrespondence",
	}).Stage(probe.formStage)
	inst := new(models.ContentCorrespondence)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.Lock()
			defer probe.stageOfInterest.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest)
			saveStageSet_ContentCorrespondence_Stage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.Commit()
			updateStageSetTable_ContentCorrespondence_Stage(probe)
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

func StageSetNewInstance_ContentCorrespondenceShape_Stage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New ContentCorrespondenceShape",
	}).Stage(probe.formStage)
	inst := new(models.ContentCorrespondenceShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.Lock()
			defer probe.stageOfInterest.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest)
			saveStageSet_ContentCorrespondenceShape_Stage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.Commit()
			updateStageSetTable_ContentCorrespondenceShape_Stage(probe)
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

func StageSetNewInstance_DiagramCorrespondence_Stage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New DiagramCorrespondence",
	}).Stage(probe.formStage)
	inst := new(models.DiagramCorrespondence)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.Lock()
			defer probe.stageOfInterest.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest)
			saveStageSet_DiagramCorrespondence_Stage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.Commit()
			updateStageSetTable_DiagramCorrespondence_Stage(probe)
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

func StageSetNewInstance_DiagramCorrespondenceShape_Stage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New DiagramCorrespondenceShape",
	}).Stage(probe.formStage)
	inst := new(models.DiagramCorrespondenceShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.Lock()
			defer probe.stageOfInterest.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest)
			saveStageSet_DiagramCorrespondenceShape_Stage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.Commit()
			updateStageSetTable_DiagramCorrespondenceShape_Stage(probe)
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

func StageSetNewInstance_DiagramMmp_Stage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New DiagramMmp",
	}).Stage(probe.formStage)
	inst := new(models.DiagramMmp)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.Lock()
			defer probe.stageOfInterest.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest)
			saveStageSet_DiagramMmp_Stage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.Commit()
			updateStageSetTable_DiagramMmp_Stage(probe)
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
			probe.stageOfInterest.SyncReverseInterfaces()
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

func StageSetNewInstance_AnalysisNeed_CaptureStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New AnalysisNeed",
	}).Stage(probe.formStage)
	inst := new(capture.AnalysisNeed)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.CaptureStage.Lock()
			defer probe.stageOfInterest.CaptureStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.CaptureStage)
			saveStageSet_AnalysisNeed_CaptureStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.CaptureStage.Commit()
			updateStageSetTable_AnalysisNeed_CaptureStage(probe)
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

func StageSetNewInstance_Concept_CaptureStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New Concept",
	}).Stage(probe.formStage)
	inst := new(capture.Concept)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.CaptureStage.Lock()
			defer probe.stageOfInterest.CaptureStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.CaptureStage)
			saveStageSet_Concept_CaptureStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.CaptureStage.Commit()
			updateStageSetTable_Concept_CaptureStage(probe)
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

func StageSetNewInstance_ConceptShape_CaptureStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New ConceptShape",
	}).Stage(probe.formStage)
	inst := new(capture.ConceptShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.CaptureStage.Lock()
			defer probe.stageOfInterest.CaptureStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.CaptureStage)
			saveStageSet_ConceptShape_CaptureStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.CaptureStage.Commit()
			updateStageSetTable_ConceptShape_CaptureStage(probe)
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

func StageSetNewInstance_Concern_CaptureStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New Concern",
	}).Stage(probe.formStage)
	inst := new(capture.Concern)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.CaptureStage.Lock()
			defer probe.stageOfInterest.CaptureStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.CaptureStage)
			saveStageSet_Concern_CaptureStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.CaptureStage.Commit()
			updateStageSetTable_Concern_CaptureStage(probe)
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

func StageSetNewInstance_ConcernCompositionShape_CaptureStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New ConcernCompositionShape",
	}).Stage(probe.formStage)
	inst := new(capture.ConcernCompositionShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.CaptureStage.Lock()
			defer probe.stageOfInterest.CaptureStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.CaptureStage)
			saveStageSet_ConcernCompositionShape_CaptureStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.CaptureStage.Commit()
			updateStageSetTable_ConcernCompositionShape_CaptureStage(probe)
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

func StageSetNewInstance_ConcernInputShape_CaptureStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New ConcernInputShape",
	}).Stage(probe.formStage)
	inst := new(capture.ConcernInputShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.CaptureStage.Lock()
			defer probe.stageOfInterest.CaptureStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.CaptureStage)
			saveStageSet_ConcernInputShape_CaptureStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.CaptureStage.Commit()
			updateStageSetTable_ConcernInputShape_CaptureStage(probe)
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

func StageSetNewInstance_ConcernOutputShape_CaptureStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New ConcernOutputShape",
	}).Stage(probe.formStage)
	inst := new(capture.ConcernOutputShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.CaptureStage.Lock()
			defer probe.stageOfInterest.CaptureStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.CaptureStage)
			saveStageSet_ConcernOutputShape_CaptureStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.CaptureStage.Commit()
			updateStageSetTable_ConcernOutputShape_CaptureStage(probe)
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

func StageSetNewInstance_ConcernShape_CaptureStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New ConcernShape",
	}).Stage(probe.formStage)
	inst := new(capture.ConcernShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.CaptureStage.Lock()
			defer probe.stageOfInterest.CaptureStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.CaptureStage)
			saveStageSet_ConcernShape_CaptureStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.CaptureStage.Commit()
			updateStageSetTable_ConcernShape_CaptureStage(probe)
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

func StageSetNewInstance_ControlPointShape_CaptureStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New ControlPointShape",
	}).Stage(probe.formStage)
	inst := new(capture.ControlPointShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.CaptureStage.Lock()
			defer probe.stageOfInterest.CaptureStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.CaptureStage)
			saveStageSet_ControlPointShape_CaptureStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.CaptureStage.Commit()
			updateStageSetTable_ControlPointShape_CaptureStage(probe)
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

func StageSetNewInstance_Deliverable_CaptureStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New Deliverable",
	}).Stage(probe.formStage)
	inst := new(capture.Deliverable)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.CaptureStage.Lock()
			defer probe.stageOfInterest.CaptureStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.CaptureStage)
			saveStageSet_Deliverable_CaptureStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.CaptureStage.Commit()
			updateStageSetTable_Deliverable_CaptureStage(probe)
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

func StageSetNewInstance_DeliverableCompositionShape_CaptureStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New DeliverableCompositionShape",
	}).Stage(probe.formStage)
	inst := new(capture.DeliverableCompositionShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.CaptureStage.Lock()
			defer probe.stageOfInterest.CaptureStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.CaptureStage)
			saveStageSet_DeliverableCompositionShape_CaptureStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.CaptureStage.Commit()
			updateStageSetTable_DeliverableCompositionShape_CaptureStage(probe)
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

func StageSetNewInstance_DeliverableConceptShape_CaptureStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New DeliverableConceptShape",
	}).Stage(probe.formStage)
	inst := new(capture.DeliverableConceptShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.CaptureStage.Lock()
			defer probe.stageOfInterest.CaptureStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.CaptureStage)
			saveStageSet_DeliverableConceptShape_CaptureStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.CaptureStage.Commit()
			updateStageSetTable_DeliverableConceptShape_CaptureStage(probe)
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

func StageSetNewInstance_DeliverableShape_CaptureStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New DeliverableShape",
	}).Stage(probe.formStage)
	inst := new(capture.DeliverableShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.CaptureStage.Lock()
			defer probe.stageOfInterest.CaptureStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.CaptureStage)
			saveStageSet_DeliverableShape_CaptureStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.CaptureStage.Commit()
			updateStageSetTable_DeliverableShape_CaptureStage(probe)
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

func StageSetNewInstance_DeliverableViewShape_CaptureStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New DeliverableViewShape",
	}).Stage(probe.formStage)
	inst := new(capture.DeliverableViewShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.CaptureStage.Lock()
			defer probe.stageOfInterest.CaptureStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.CaptureStage)
			saveStageSet_DeliverableViewShape_CaptureStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.CaptureStage.Commit()
			updateStageSetTable_DeliverableViewShape_CaptureStage(probe)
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

func StageSetNewInstance_Diagram_CaptureStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New Diagram",
	}).Stage(probe.formStage)
	inst := new(capture.Diagram)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.CaptureStage.Lock()
			defer probe.stageOfInterest.CaptureStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.CaptureStage)
			saveStageSet_Diagram_CaptureStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.CaptureStage.Commit()
			updateStageSetTable_Diagram_CaptureStage(probe)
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

func StageSetNewInstance_Library_CaptureStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New Library",
	}).Stage(probe.formStage)
	inst := new(capture.Library)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.CaptureStage.Lock()
			defer probe.stageOfInterest.CaptureStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.CaptureStage)
			saveStageSet_Library_CaptureStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.CaptureStage.Commit()
			updateStageSetTable_Library_CaptureStage(probe)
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

func StageSetNewInstance_LibraryShape_CaptureStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New LibraryShape",
	}).Stage(probe.formStage)
	inst := new(capture.LibraryShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.CaptureStage.Lock()
			defer probe.stageOfInterest.CaptureStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.CaptureStage)
			saveStageSet_LibraryShape_CaptureStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.CaptureStage.Commit()
			updateStageSetTable_LibraryShape_CaptureStage(probe)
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

func StageSetNewInstance_Note_CaptureStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New Note",
	}).Stage(probe.formStage)
	inst := new(capture.Note)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.CaptureStage.Lock()
			defer probe.stageOfInterest.CaptureStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.CaptureStage)
			saveStageSet_Note_CaptureStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.CaptureStage.Commit()
			updateStageSetTable_Note_CaptureStage(probe)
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

func StageSetNewInstance_NoteConceptShape_CaptureStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New NoteConceptShape",
	}).Stage(probe.formStage)
	inst := new(capture.NoteConceptShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.CaptureStage.Lock()
			defer probe.stageOfInterest.CaptureStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.CaptureStage)
			saveStageSet_NoteConceptShape_CaptureStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.CaptureStage.Commit()
			updateStageSetTable_NoteConceptShape_CaptureStage(probe)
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

func StageSetNewInstance_NoteDeliverableShape_CaptureStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New NoteDeliverableShape",
	}).Stage(probe.formStage)
	inst := new(capture.NoteDeliverableShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.CaptureStage.Lock()
			defer probe.stageOfInterest.CaptureStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.CaptureStage)
			saveStageSet_NoteDeliverableShape_CaptureStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.CaptureStage.Commit()
			updateStageSetTable_NoteDeliverableShape_CaptureStage(probe)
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

func StageSetNewInstance_NoteShape_CaptureStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New NoteShape",
	}).Stage(probe.formStage)
	inst := new(capture.NoteShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.CaptureStage.Lock()
			defer probe.stageOfInterest.CaptureStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.CaptureStage)
			saveStageSet_NoteShape_CaptureStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.CaptureStage.Commit()
			updateStageSetTable_NoteShape_CaptureStage(probe)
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

func StageSetNewInstance_NoteStakeholderShape_CaptureStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New NoteStakeholderShape",
	}).Stage(probe.formStage)
	inst := new(capture.NoteStakeholderShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.CaptureStage.Lock()
			defer probe.stageOfInterest.CaptureStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.CaptureStage)
			saveStageSet_NoteStakeholderShape_CaptureStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.CaptureStage.Commit()
			updateStageSetTable_NoteStakeholderShape_CaptureStage(probe)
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

func StageSetNewInstance_NoteTaskShape_CaptureStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New NoteTaskShape",
	}).Stage(probe.formStage)
	inst := new(capture.NoteTaskShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.CaptureStage.Lock()
			defer probe.stageOfInterest.CaptureStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.CaptureStage)
			saveStageSet_NoteTaskShape_CaptureStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.CaptureStage.Commit()
			updateStageSetTable_NoteTaskShape_CaptureStage(probe)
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

func StageSetNewInstance_NoteViewShape_CaptureStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New NoteViewShape",
	}).Stage(probe.formStage)
	inst := new(capture.NoteViewShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.CaptureStage.Lock()
			defer probe.stageOfInterest.CaptureStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.CaptureStage)
			saveStageSet_NoteViewShape_CaptureStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.CaptureStage.Commit()
			updateStageSetTable_NoteViewShape_CaptureStage(probe)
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

func StageSetNewInstance_Requirement_CaptureStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New Requirement",
	}).Stage(probe.formStage)
	inst := new(capture.Requirement)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.CaptureStage.Lock()
			defer probe.stageOfInterest.CaptureStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.CaptureStage)
			saveStageSet_Requirement_CaptureStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.CaptureStage.Commit()
			updateStageSetTable_Requirement_CaptureStage(probe)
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

func StageSetNewInstance_RequirementConceptShape_CaptureStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New RequirementConceptShape",
	}).Stage(probe.formStage)
	inst := new(capture.RequirementConceptShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.CaptureStage.Lock()
			defer probe.stageOfInterest.CaptureStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.CaptureStage)
			saveStageSet_RequirementConceptShape_CaptureStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.CaptureStage.Commit()
			updateStageSetTable_RequirementConceptShape_CaptureStage(probe)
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

func StageSetNewInstance_RequirementConcernShape_CaptureStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New RequirementConcernShape",
	}).Stage(probe.formStage)
	inst := new(capture.RequirementConcernShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.CaptureStage.Lock()
			defer probe.stageOfInterest.CaptureStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.CaptureStage)
			saveStageSet_RequirementConcernShape_CaptureStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.CaptureStage.Commit()
			updateStageSetTable_RequirementConcernShape_CaptureStage(probe)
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

func StageSetNewInstance_RequirementShape_CaptureStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New RequirementShape",
	}).Stage(probe.formStage)
	inst := new(capture.RequirementShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.CaptureStage.Lock()
			defer probe.stageOfInterest.CaptureStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.CaptureStage)
			saveStageSet_RequirementShape_CaptureStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.CaptureStage.Commit()
			updateStageSetTable_RequirementShape_CaptureStage(probe)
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

func StageSetNewInstance_RequirementViewShape_CaptureStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New RequirementViewShape",
	}).Stage(probe.formStage)
	inst := new(capture.RequirementViewShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.CaptureStage.Lock()
			defer probe.stageOfInterest.CaptureStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.CaptureStage)
			saveStageSet_RequirementViewShape_CaptureStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.CaptureStage.Commit()
			updateStageSetTable_RequirementViewShape_CaptureStage(probe)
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

func StageSetNewInstance_Stakeholder_CaptureStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New Stakeholder",
	}).Stage(probe.formStage)
	inst := new(capture.Stakeholder)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.CaptureStage.Lock()
			defer probe.stageOfInterest.CaptureStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.CaptureStage)
			saveStageSet_Stakeholder_CaptureStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.CaptureStage.Commit()
			updateStageSetTable_Stakeholder_CaptureStage(probe)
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

func StageSetNewInstance_StakeholderCompositionShape_CaptureStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New StakeholderCompositionShape",
	}).Stage(probe.formStage)
	inst := new(capture.StakeholderCompositionShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.CaptureStage.Lock()
			defer probe.stageOfInterest.CaptureStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.CaptureStage)
			saveStageSet_StakeholderCompositionShape_CaptureStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.CaptureStage.Commit()
			updateStageSetTable_StakeholderCompositionShape_CaptureStage(probe)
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

func StageSetNewInstance_StakeholderConcernShape_CaptureStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New StakeholderConcernShape",
	}).Stage(probe.formStage)
	inst := new(capture.StakeholderConcernShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.CaptureStage.Lock()
			defer probe.stageOfInterest.CaptureStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.CaptureStage)
			saveStageSet_StakeholderConcernShape_CaptureStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.CaptureStage.Commit()
			updateStageSetTable_StakeholderConcernShape_CaptureStage(probe)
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

func StageSetNewInstance_StakeholderShape_CaptureStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New StakeholderShape",
	}).Stage(probe.formStage)
	inst := new(capture.StakeholderShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.CaptureStage.Lock()
			defer probe.stageOfInterest.CaptureStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.CaptureStage)
			saveStageSet_StakeholderShape_CaptureStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.CaptureStage.Commit()
			updateStageSetTable_StakeholderShape_CaptureStage(probe)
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

func StageSetNewInstance_SupportLevel_CaptureStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New SupportLevel",
	}).Stage(probe.formStage)
	inst := new(capture.SupportLevel)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.CaptureStage.Lock()
			defer probe.stageOfInterest.CaptureStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.CaptureStage)
			saveStageSet_SupportLevel_CaptureStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.CaptureStage.Commit()
			updateStageSetTable_SupportLevel_CaptureStage(probe)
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

func StageSetNewInstance_Tool_CaptureStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New Tool",
	}).Stage(probe.formStage)
	inst := new(capture.Tool)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.CaptureStage.Lock()
			defer probe.stageOfInterest.CaptureStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.CaptureStage)
			saveStageSet_Tool_CaptureStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.CaptureStage.Commit()
			updateStageSetTable_Tool_CaptureStage(probe)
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

func StageSetNewInstance_View_CaptureStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New View",
	}).Stage(probe.formStage)
	inst := new(capture.View)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.CaptureStage.Lock()
			defer probe.stageOfInterest.CaptureStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.CaptureStage)
			saveStageSet_View_CaptureStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.CaptureStage.Commit()
			updateStageSetTable_View_CaptureStage(probe)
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

func StageSetNewInstance_ViewConceptShape_CaptureStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New ViewConceptShape",
	}).Stage(probe.formStage)
	inst := new(capture.ViewConceptShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.CaptureStage.Lock()
			defer probe.stageOfInterest.CaptureStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.CaptureStage)
			saveStageSet_ViewConceptShape_CaptureStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.CaptureStage.Commit()
			updateStageSetTable_ViewConceptShape_CaptureStage(probe)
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

func StageSetNewInstance_ViewShape_CaptureStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New ViewShape",
	}).Stage(probe.formStage)
	inst := new(capture.ViewShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.CaptureStage.Lock()
			defer probe.stageOfInterest.CaptureStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.CaptureStage)
			saveStageSet_ViewShape_CaptureStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.CaptureStage.Commit()
			updateStageSetTable_ViewShape_CaptureStage(probe)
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

func StageSetNewInstance_Book_BookStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New Book",
	}).Stage(probe.formStage)
	inst := new(book.Book)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.BookStage.Lock()
			defer probe.stageOfInterest.BookStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.BookStage)
			saveStageSet_Book_BookStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.BookStage.Commit()
			updateStageSetTable_Book_BookStage(probe)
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

func StageSetNewInstance_BookShape_BookStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New BookShape",
	}).Stage(probe.formStage)
	inst := new(book.BookShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.BookStage.Lock()
			defer probe.stageOfInterest.BookStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.BookStage)
			saveStageSet_BookShape_BookStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.BookStage.Commit()
			updateStageSetTable_BookShape_BookStage(probe)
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

func StageSetNewInstance_Chapter_BookStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New Chapter",
	}).Stage(probe.formStage)
	inst := new(book.Chapter)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.BookStage.Lock()
			defer probe.stageOfInterest.BookStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.BookStage)
			saveStageSet_Chapter_BookStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.BookStage.Commit()
			updateStageSetTable_Chapter_BookStage(probe)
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

func StageSetNewInstance_ChapterShape_BookStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New ChapterShape",
	}).Stage(probe.formStage)
	inst := new(book.ChapterShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.BookStage.Lock()
			defer probe.stageOfInterest.BookStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.BookStage)
			saveStageSet_ChapterShape_BookStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.BookStage.Commit()
			updateStageSetTable_ChapterShape_BookStage(probe)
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

func StageSetNewInstance_DiagramBook_BookStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New DiagramBook",
	}).Stage(probe.formStage)
	inst := new(book.DiagramBook)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.BookStage.Lock()
			defer probe.stageOfInterest.BookStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.BookStage)
			saveStageSet_DiagramBook_BookStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.BookStage.Commit()
			updateStageSetTable_DiagramBook_BookStage(probe)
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

func StageSetNewInstance_Image_BookStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New Image",
	}).Stage(probe.formStage)
	inst := new(book.Image)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.BookStage.Lock()
			defer probe.stageOfInterest.BookStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.BookStage)
			saveStageSet_Image_BookStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.BookStage.Commit()
			updateStageSetTable_Image_BookStage(probe)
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

func StageSetNewInstance_ImageShape_BookStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New ImageShape",
	}).Stage(probe.formStage)
	inst := new(book.ImageShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.BookStage.Lock()
			defer probe.stageOfInterest.BookStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.BookStage)
			saveStageSet_ImageShape_BookStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.BookStage.Commit()
			updateStageSetTable_ImageShape_BookStage(probe)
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

func StageSetNewInstance_Library_BookStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New Library",
	}).Stage(probe.formStage)
	inst := new(book.Library)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.BookStage.Lock()
			defer probe.stageOfInterest.BookStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.BookStage)
			saveStageSet_Library_BookStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.BookStage.Commit()
			updateStageSetTable_Library_BookStage(probe)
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

func StageSetNewInstance_Paragraph_BookStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New Paragraph",
	}).Stage(probe.formStage)
	inst := new(book.Paragraph)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.BookStage.Lock()
			defer probe.stageOfInterest.BookStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.BookStage)
			saveStageSet_Paragraph_BookStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.BookStage.Commit()
			updateStageSetTable_Paragraph_BookStage(probe)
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

func StageSetNewInstance_ParagraphShape_BookStage(probe *Probe) {
	probe.formStage.Reset()
	formGroup := (&form.FormGroup{
		Name:  FormName,
		Label: "New ParagraphShape",
	}).Stage(probe.formStage)
	inst := new(book.ParagraphShape)
	formGroup.HasSuppressButton = false
	formGroup.OnSave = &functionalStageSetFormCallback{
		onSave: func() {
			probe.stageOfInterest.BookStage.Lock()
			defer probe.stageOfInterest.BookStage.Unlock()
			probe.formStage.Checkout()
			inst.Stage(probe.stageOfInterest.BookStage)
			saveStageSet_ParagraphShape_BookStage(inst, probe, formGroup)
			probe.stageOfInterest.SyncReverseInterfaces()
			probe.stageOfInterest.BookStage.Commit()
			updateStageSetTable_ParagraphShape_BookStage(probe)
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

