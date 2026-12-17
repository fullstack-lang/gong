// generated code - do not edit
package probe

import (
	"log"
	"slices"
	"time"

	form "github.com/fullstack-lang/gong/lib/form/go/models"
	gongprobe "github.com/fullstack-lang/gong/pkg/runtime/probe"

	"github.com/fullstack-lang/gong/dsm/archimate/go/models"
)

// to avoid errors when time and slices packages are not used in the generated code
const _ = time.Nanosecond

var _ = slices.Delete([]string{"a"}, 0, 1)

var _ = log.Panicf

type FormCallbackIF = gongprobe.FormCallbackIF


type FormCallback[T models.PointerToGongstruct] struct {
	Instance     T
	CreationMode bool
	probe        *Probe
	formGroup    *form.FormGroup
	saveFields   func(instance T, probe *Probe, formGroup *form.FormGroup)
}

func NewFormCallback[T models.PointerToGongstruct](
	instance T,
	probe *Probe,
	formGroup *form.FormGroup,
	saveFields func(instance T, probe *Probe, formGroup *form.FormGroup),
) *FormCallback[T] {
	var zero T
	return &FormCallback[T]{
		Instance:     instance,
		CreationMode: instance == zero,
		probe:        probe,
		formGroup:    formGroup,
		saveFields:   saveFields,
	}
}

func (cb *FormCallback[T]) GetCreationMode() bool     { return cb.CreationMode }
func (cb *FormCallback[T]) GetInstance() any           { return cb.Instance }
func (cb *FormCallback[T]) GetGongstructName() string { return models.GetPointerToGongstructName[T]() }

func (cb *FormCallback[T]) OnSave() {
	cb.probe.stageOfInterest.Lock()
	defer cb.probe.stageOfInterest.Unlock()

	cb.probe.formStage.Checkout()

	var zero T
	if cb.Instance == zero {
		cb.Instance = cb.probe.stageOfInterest.GongNewInstance[T]()
	}

	cb.saveFields(cb.Instance, cb.probe, cb.formGroup)

	if cb.formGroup.HasSuppressButtonBeenPressed {
		cb.Instance.UnstageVoid(cb.probe.stageOfInterest)
	}

	cb.probe.stageOfInterest.Commit()
	updateProbeTable[T](cb.probe)

	if cb.CreationMode || cb.formGroup.HasSuppressButtonBeenPressed {
		cb.probe.formStage.Reset()
		newFormGroup := (&form.FormGroup{
			Name: FormName,
		}).Stage(cb.probe.formStage)
		newFormGroup.OnSave = NewFormCallback[T](
			*new(T),
			cb.probe,
			newFormGroup,
			cb.saveFields,
		)
		newInstance := models.GongNewInstance[T]()
		FillUpForm(newInstance, newFormGroup, cb.probe)
		cb.probe.formStage.Commit()
	}

	cb.probe.ux_tree()
}

// insertion point
func __gong__New__ArchimateElementFormCallback(
	_instance *models.ArchimateElement,
	probe *Probe,
	formGroup *form.FormGroup,
) (archimateelementFormCallback *FormCallback[*models.ArchimateElement]) {
	return NewFormCallback(
		_instance,
		probe,
		formGroup,
		saveArchimateElementFields,
	)
}

type ArchimateElementFormCallback = FormCallback[*models.ArchimateElement]

func saveArchimateElementFields(
	_instance *models.ArchimateElement,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		// insertion point per field
		case "Name":
			FormDivBasicFieldToField(&(_instance.Name), formDiv)
		case "ArchimateID":
			FormDivBasicFieldToField(&(_instance.ArchimateID), formDiv)
		case "Layer":
			FormDivEnumStringFieldToField(&(_instance.Layer), formDiv)
		case "ElementType":
			FormDivEnumStringFieldToField(&(_instance.ElementType), formDiv)
		case "JunctionType":
			FormDivEnumStringFieldToField(&(_instance.JunctionType), formDiv)
		case "Specialization":
			FormDivBasicFieldToField(&(_instance.Specialization), formDiv)
		case "Documentation":
			FormDivBasicFieldToField(&(_instance.Documentation), formDiv)
		case "Properties":
			FormDivSliceOfPointersToField(_instance, "Properties", &(_instance.Properties), formDiv, probe)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&(_instance.ComputedPrefix), formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&(_instance.IsExpanded), formDiv)
		case "IsPropertiesNodeExpanded":
			FormDivBasicFieldToField(&(_instance.IsPropertiesNodeExpanded), formDiv)
		case "Diagram:Elements":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "Elements", func(owner *models.Diagram) *[]*models.ArchimateElement { return &owner.Elements })
		case "Diagram:ElementsWhoseNodeIsExpanded":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "ElementsWhoseNodeIsExpanded", func(owner *models.Diagram) *[]*models.ArchimateElement { return &owner.ElementsWhoseNodeIsExpanded })
		case "Folder:Elements":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "Elements", func(owner *models.Folder) *[]*models.ArchimateElement { return &owner.Elements })
		case "Folder:ElementsWhoseNodeIsExpanded":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "ElementsWhoseNodeIsExpanded", func(owner *models.Folder) *[]*models.ArchimateElement { return &owner.ElementsWhoseNodeIsExpanded })
		case "Library:Elements":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "Elements", func(owner *models.Library) *[]*models.ArchimateElement { return &owner.Elements })
		case "Library:ElementsWhoseNodeIsExpanded":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "ElementsWhoseNodeIsExpanded", func(owner *models.Library) *[]*models.ArchimateElement { return &owner.ElementsWhoseNodeIsExpanded })
		}
	}
}

func __gong__New__ConnectionShapeFormCallback(
	_instance *models.ConnectionShape,
	probe *Probe,
	formGroup *form.FormGroup,
) (connectionshapeFormCallback *FormCallback[*models.ConnectionShape]) {
	return NewFormCallback(
		_instance,
		probe,
		formGroup,
		saveConnectionShapeFields,
	)
}

type ConnectionShapeFormCallback = FormCallback[*models.ConnectionShape]

func saveConnectionShapeFields(
	_instance *models.ConnectionShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		// insertion point per field
		case "Name":
			FormDivBasicFieldToField(&(_instance.Name), formDiv)
		case "ArchimateID":
			FormDivBasicFieldToField(&(_instance.ArchimateID), formDiv)
		case "Label":
			FormDivBasicFieldToField(&(_instance.Label), formDiv)
		case "Documentation":
			FormDivBasicFieldToField(&(_instance.Documentation), formDiv)
		case "Relationship":
			FormDivSelectFieldToField(&(_instance.Relationship), probe.stageOfInterest, formDiv)
		case "SourceElementShape":
			FormDivSelectFieldToField(&(_instance.SourceElementShape), probe.stageOfInterest, formDiv)
		case "TargetElementShape":
			FormDivSelectFieldToField(&(_instance.TargetElementShape), probe.stageOfInterest, formDiv)
		case "SourceGroupShape":
			FormDivSelectFieldToField(&(_instance.SourceGroupShape), probe.stageOfInterest, formDiv)
		case "TargetGroupShape":
			FormDivSelectFieldToField(&(_instance.TargetGroupShape), probe.stageOfInterest, formDiv)
		case "SourceNoteShape":
			FormDivSelectFieldToField(&(_instance.SourceNoteShape), probe.stageOfInterest, formDiv)
		case "TargetNoteShape":
			FormDivSelectFieldToField(&(_instance.TargetNoteShape), probe.stageOfInterest, formDiv)
		case "SourceConnectionShape":
			FormDivSelectFieldToField(&(_instance.SourceConnectionShape), probe.stageOfInterest, formDiv)
		case "TargetConnectionShape":
			FormDivSelectFieldToField(&(_instance.TargetConnectionShape), probe.stageOfInterest, formDiv)
		case "IsOrthogonal":
			FormDivBasicFieldToField(&(_instance.IsOrthogonal), formDiv)
		case "LineStyle":
			FormDivBasicFieldToField(&(_instance.LineStyle), formDiv)
		case "TextPosition":
			FormDivBasicFieldToField(&(_instance.TextPosition), formDiv)
		case "ControlPointShapes":
			FormDivSliceOfPointersToField(_instance, "ControlPointShapes", &(_instance.ControlPointShapes), formDiv, probe)
		case "Properties":
			FormDivSliceOfPointersToField(_instance, "Properties", &(_instance.Properties), formDiv, probe)
		case "StartRatio":
			FormDivBasicFieldToField(&(_instance.StartRatio), formDiv)
		case "EndRatio":
			FormDivBasicFieldToField(&(_instance.EndRatio), formDiv)
		case "StartOrientation":
			FormDivEnumStringFieldToField(&(_instance.StartOrientation), formDiv)
		case "EndOrientation":
			FormDivEnumStringFieldToField(&(_instance.EndOrientation), formDiv)
		case "CornerOffsetRatio":
			FormDivBasicFieldToField(&(_instance.CornerOffsetRatio), formDiv)
		case "IsHidden":
			FormDivBasicFieldToField(&(_instance.IsHidden), formDiv)
		case "IsPresentationOverridden":
			FormDivBasicFieldToField(&(_instance.IsPresentationOverridden), formDiv)
		case "Stroke":
			FormDivBasicFieldToField(&(_instance.Stroke), formDiv)
		case "StrokeWidth":
			FormDivBasicFieldToField(&(_instance.StrokeWidth), formDiv)
		case "StrokeOpacity":
			FormDivBasicFieldToField(&(_instance.StrokeOpacity), formDiv)
		case "StrokeDashArray":
			FormDivBasicFieldToField(&(_instance.StrokeDashArray), formDiv)
		case "FontSize":
			FormDivBasicFieldToField(&(_instance.FontSize), formDiv)
		case "FontColor":
			FormDivBasicFieldToField(&(_instance.FontColor), formDiv)
		case "Diagram:Connection_Shapes":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "Connection_Shapes", func(owner *models.Diagram) *[]*models.ConnectionShape { return &owner.Connection_Shapes })
		}
	}
}

func __gong__New__ControlPointShapeFormCallback(
	_instance *models.ControlPointShape,
	probe *Probe,
	formGroup *form.FormGroup,
) (controlpointshapeFormCallback *FormCallback[*models.ControlPointShape]) {
	return NewFormCallback(
		_instance,
		probe,
		formGroup,
		saveControlPointShapeFields,
	)
}

type ControlPointShapeFormCallback = FormCallback[*models.ControlPointShape]

func saveControlPointShapeFields(
	_instance *models.ControlPointShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		// insertion point per field
		case "Name":
			FormDivBasicFieldToField(&(_instance.Name), formDiv)
		case "AbsX":
			FormDivBasicFieldToField(&(_instance.AbsX), formDiv)
		case "AbsY":
			FormDivBasicFieldToField(&(_instance.AbsY), formDiv)
		case "HasAbsCoords":
			FormDivBasicFieldToField(&(_instance.HasAbsCoords), formDiv)
		case "X_Relative":
			FormDivBasicFieldToField(&(_instance.X_Relative), formDiv)
		case "Y_Relative":
			FormDivBasicFieldToField(&(_instance.Y_Relative), formDiv)
		case "IsStartShapeTheClosestShape":
			FormDivBasicFieldToField(&(_instance.IsStartShapeTheClosestShape), formDiv)
		case "ConnectionShape:ControlPointShapes":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "ControlPointShapes", func(owner *models.ConnectionShape) *[]*models.ControlPointShape { return &owner.ControlPointShapes })
		}
	}
}

func __gong__New__DiagramFormCallback(
	_instance *models.Diagram,
	probe *Probe,
	formGroup *form.FormGroup,
) (diagramFormCallback *FormCallback[*models.Diagram]) {
	return NewFormCallback(
		_instance,
		probe,
		formGroup,
		saveDiagramFields,
	)
}

type DiagramFormCallback = FormCallback[*models.Diagram]

func saveDiagramFields(
	_instance *models.Diagram,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		// insertion point per field
		case "Name":
			FormDivBasicFieldToField(&(_instance.Name), formDiv)
		case "ArchimateID":
			FormDivBasicFieldToField(&(_instance.ArchimateID), formDiv)
		case "DiagramKind":
			FormDivEnumStringFieldToField(&(_instance.DiagramKind), formDiv)
		case "Viewpoint":
			FormDivEnumStringFieldToField(&(_instance.Viewpoint), formDiv)
		case "ConnectionRouterType":
			FormDivBasicFieldToField(&(_instance.ConnectionRouterType), formDiv)
		case "Background":
			FormDivBasicFieldToField(&(_instance.Background), formDiv)
		case "Documentation":
			FormDivBasicFieldToField(&(_instance.Documentation), formDiv)
		case "Properties":
			FormDivSliceOfPointersToField(_instance, "Properties", &(_instance.Properties), formDiv, probe)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&(_instance.ComputedPrefix), formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&(_instance.IsExpanded), formDiv)
		case "IsChecked":
			FormDivBasicFieldToField(&(_instance.IsChecked), formDiv)
		case "IsEditable_":
			FormDivBasicFieldToField(&(_instance.IsEditable_), formDiv)
		case "IsShowPrefix":
			FormDivBasicFieldToField(&(_instance.IsShowPrefix), formDiv)
		case "IsInAutoLayoutMode":
			FormDivBasicFieldToField(&(_instance.IsInAutoLayoutMode), formDiv)
		case "Width":
			FormDivBasicFieldToField(&(_instance.Width), formDiv)
		case "Height":
			FormDivBasicFieldToField(&(_instance.Height), formDiv)
		case "DefaultBoxWidth":
			FormDivBasicFieldToField(&(_instance.DefaultBoxWidth), formDiv)
		case "DefaultBoxHeigth":
			FormDivBasicFieldToField(&(_instance.DefaultBoxHeigth), formDiv)
		case "Elements":
			FormDivSliceOfPointersToField(_instance, "Elements", &(_instance.Elements), formDiv, probe)
		case "Element_Shapes":
			FormDivSliceOfPointersToField(_instance, "Element_Shapes", &(_instance.Element_Shapes), formDiv, probe)
		case "Group_Shapes":
			FormDivSliceOfPointersToField(_instance, "Group_Shapes", &(_instance.Group_Shapes), formDiv, probe)
		case "Note_Shapes":
			FormDivSliceOfPointersToField(_instance, "Note_Shapes", &(_instance.Note_Shapes), formDiv, probe)
		case "Relationships":
			FormDivSliceOfPointersToField(_instance, "Relationships", &(_instance.Relationships), formDiv, probe)
		case "Connection_Shapes":
			FormDivSliceOfPointersToField(_instance, "Connection_Shapes", &(_instance.Connection_Shapes), formDiv, probe)
		case "IsStrategyNodeExpanded":
			FormDivBasicFieldToField(&(_instance.IsStrategyNodeExpanded), formDiv)
		case "IsBusinessNodeExpanded":
			FormDivBasicFieldToField(&(_instance.IsBusinessNodeExpanded), formDiv)
		case "IsApplicationNodeExpanded":
			FormDivBasicFieldToField(&(_instance.IsApplicationNodeExpanded), formDiv)
		case "IsTechnologyNodeExpanded":
			FormDivBasicFieldToField(&(_instance.IsTechnologyNodeExpanded), formDiv)
		case "IsPhysicalNodeExpanded":
			FormDivBasicFieldToField(&(_instance.IsPhysicalNodeExpanded), formDiv)
		case "IsMotivationNodeExpanded":
			FormDivBasicFieldToField(&(_instance.IsMotivationNodeExpanded), formDiv)
		case "IsImplementationNodeExpanded":
			FormDivBasicFieldToField(&(_instance.IsImplementationNodeExpanded), formDiv)
		case "IsOtherNodeExpanded":
			FormDivBasicFieldToField(&(_instance.IsOtherNodeExpanded), formDiv)
		case "IsRelationshipsNodeExpanded":
			FormDivBasicFieldToField(&(_instance.IsRelationshipsNodeExpanded), formDiv)
		case "IsAnnotationsNodeExpanded":
			FormDivBasicFieldToField(&(_instance.IsAnnotationsNodeExpanded), formDiv)
		case "ElementsWhoseNodeIsExpanded":
			FormDivSliceOfPointersToField(_instance, "ElementsWhoseNodeIsExpanded", &(_instance.ElementsWhoseNodeIsExpanded), formDiv, probe)
		case "Folder:Diagrams":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "Diagrams", func(owner *models.Folder) *[]*models.Diagram { return &owner.Diagrams })
		case "Folder:DiagramsWhoseNodeIsExpanded":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "DiagramsWhoseNodeIsExpanded", func(owner *models.Folder) *[]*models.Diagram { return &owner.DiagramsWhoseNodeIsExpanded })
		case "Library:Diagrams":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "Diagrams", func(owner *models.Library) *[]*models.Diagram { return &owner.Diagrams })
		case "Library:DiagramsWhoseNodeIsExpanded":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "DiagramsWhoseNodeIsExpanded", func(owner *models.Library) *[]*models.Diagram { return &owner.DiagramsWhoseNodeIsExpanded })
		}
	}
}

func __gong__New__DiagramGroupShapeFormCallback(
	_instance *models.DiagramGroupShape,
	probe *Probe,
	formGroup *form.FormGroup,
) (diagramgroupshapeFormCallback *FormCallback[*models.DiagramGroupShape]) {
	return NewFormCallback(
		_instance,
		probe,
		formGroup,
		saveDiagramGroupShapeFields,
	)
}

type DiagramGroupShapeFormCallback = FormCallback[*models.DiagramGroupShape]

func saveDiagramGroupShapeFields(
	_instance *models.DiagramGroupShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		// insertion point per field
		case "Name":
			FormDivBasicFieldToField(&(_instance.Name), formDiv)
		case "ArchimateID":
			FormDivBasicFieldToField(&(_instance.ArchimateID), formDiv)
		case "Label":
			FormDivBasicFieldToField(&(_instance.Label), formDiv)
		case "Documentation":
			FormDivBasicFieldToField(&(_instance.Documentation), formDiv)
		case "ParentGroupShape":
			FormDivSelectFieldToField(&(_instance.ParentGroupShape), probe.stageOfInterest, formDiv)
		case "ParentElementShape":
			FormDivSelectFieldToField(&(_instance.ParentElementShape), probe.stageOfInterest, formDiv)
		case "BorderType":
			FormDivBasicFieldToField(&(_instance.BorderType), formDiv)
		case "TextAlignment":
			FormDivBasicFieldToField(&(_instance.TextAlignment), formDiv)
		case "TextPosition":
			FormDivBasicFieldToField(&(_instance.TextPosition), formDiv)
		case "IsLocked":
			FormDivBasicFieldToField(&(_instance.IsLocked), formDiv)
		case "Properties":
			FormDivSliceOfPointersToField(_instance, "Properties", &(_instance.Properties), formDiv, probe)
		case "X":
			FormDivBasicFieldToField(&(_instance.X), formDiv)
		case "Y":
			FormDivBasicFieldToField(&(_instance.Y), formDiv)
		case "Width":
			FormDivBasicFieldToField(&(_instance.Width), formDiv)
		case "Height":
			FormDivBasicFieldToField(&(_instance.Height), formDiv)
		case "IsHidden":
			FormDivBasicFieldToField(&(_instance.IsHidden), formDiv)
		case "IsPresentationOverridden":
			FormDivBasicFieldToField(&(_instance.IsPresentationOverridden), formDiv)
		case "Color":
			FormDivBasicFieldToField(&(_instance.Color), formDiv)
		case "FillOpacity":
			FormDivBasicFieldToField(&(_instance.FillOpacity), formDiv)
		case "Stroke":
			FormDivBasicFieldToField(&(_instance.Stroke), formDiv)
		case "StrokeWidth":
			FormDivBasicFieldToField(&(_instance.StrokeWidth), formDiv)
		case "StrokeOpacity":
			FormDivBasicFieldToField(&(_instance.StrokeOpacity), formDiv)
		case "StrokeDashArray":
			FormDivBasicFieldToField(&(_instance.StrokeDashArray), formDiv)
		case "RX":
			FormDivBasicFieldToField(&(_instance.RX), formDiv)
		case "FontSize":
			FormDivBasicFieldToField(&(_instance.FontSize), formDiv)
		case "FontWeight":
			FormDivBasicFieldToField(&(_instance.FontWeight), formDiv)
		case "FontColor":
			FormDivBasicFieldToField(&(_instance.FontColor), formDiv)
		case "Diagram:Group_Shapes":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "Group_Shapes", func(owner *models.Diagram) *[]*models.DiagramGroupShape { return &owner.Group_Shapes })
		}
	}
}

func __gong__New__DiagramNoteShapeFormCallback(
	_instance *models.DiagramNoteShape,
	probe *Probe,
	formGroup *form.FormGroup,
) (diagramnoteshapeFormCallback *FormCallback[*models.DiagramNoteShape]) {
	return NewFormCallback(
		_instance,
		probe,
		formGroup,
		saveDiagramNoteShapeFields,
	)
}

type DiagramNoteShapeFormCallback = FormCallback[*models.DiagramNoteShape]

func saveDiagramNoteShapeFields(
	_instance *models.DiagramNoteShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		// insertion point per field
		case "Name":
			FormDivBasicFieldToField(&(_instance.Name), formDiv)
		case "ArchimateID":
			FormDivBasicFieldToField(&(_instance.ArchimateID), formDiv)
		case "VisualKind":
			FormDivEnumStringFieldToField(&(_instance.VisualKind), formDiv)
		case "Content":
			FormDivBasicFieldToField(&(_instance.Content), formDiv)
		case "Notes":
			FormDivBasicFieldToField(&(_instance.Notes), formDiv)
		case "ReferencedDiagram":
			FormDivSelectFieldToField(&(_instance.ReferencedDiagram), probe.stageOfInterest, formDiv)
		case "ParentGroupShape":
			FormDivSelectFieldToField(&(_instance.ParentGroupShape), probe.stageOfInterest, formDiv)
		case "ParentElementShape":
			FormDivSelectFieldToField(&(_instance.ParentElementShape), probe.stageOfInterest, formDiv)
		case "BorderType":
			FormDivBasicFieldToField(&(_instance.BorderType), formDiv)
		case "TextAlignment":
			FormDivBasicFieldToField(&(_instance.TextAlignment), formDiv)
		case "TextPosition":
			FormDivBasicFieldToField(&(_instance.TextPosition), formDiv)
		case "IsLocked":
			FormDivBasicFieldToField(&(_instance.IsLocked), formDiv)
		case "ImagePath":
			FormDivBasicFieldToField(&(_instance.ImagePath), formDiv)
		case "Properties":
			FormDivSliceOfPointersToField(_instance, "Properties", &(_instance.Properties), formDiv, probe)
		case "X":
			FormDivBasicFieldToField(&(_instance.X), formDiv)
		case "Y":
			FormDivBasicFieldToField(&(_instance.Y), formDiv)
		case "Width":
			FormDivBasicFieldToField(&(_instance.Width), formDiv)
		case "Height":
			FormDivBasicFieldToField(&(_instance.Height), formDiv)
		case "IsHidden":
			FormDivBasicFieldToField(&(_instance.IsHidden), formDiv)
		case "IsPresentationOverridden":
			FormDivBasicFieldToField(&(_instance.IsPresentationOverridden), formDiv)
		case "Color":
			FormDivBasicFieldToField(&(_instance.Color), formDiv)
		case "FillOpacity":
			FormDivBasicFieldToField(&(_instance.FillOpacity), formDiv)
		case "Stroke":
			FormDivBasicFieldToField(&(_instance.Stroke), formDiv)
		case "StrokeWidth":
			FormDivBasicFieldToField(&(_instance.StrokeWidth), formDiv)
		case "StrokeOpacity":
			FormDivBasicFieldToField(&(_instance.StrokeOpacity), formDiv)
		case "StrokeDashArray":
			FormDivBasicFieldToField(&(_instance.StrokeDashArray), formDiv)
		case "RX":
			FormDivBasicFieldToField(&(_instance.RX), formDiv)
		case "FontSize":
			FormDivBasicFieldToField(&(_instance.FontSize), formDiv)
		case "FontWeight":
			FormDivBasicFieldToField(&(_instance.FontWeight), formDiv)
		case "FontColor":
			FormDivBasicFieldToField(&(_instance.FontColor), formDiv)
		case "Diagram:Note_Shapes":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "Note_Shapes", func(owner *models.Diagram) *[]*models.DiagramNoteShape { return &owner.Note_Shapes })
		}
	}
}

func __gong__New__ElementShapeFormCallback(
	_instance *models.ElementShape,
	probe *Probe,
	formGroup *form.FormGroup,
) (elementshapeFormCallback *FormCallback[*models.ElementShape]) {
	return NewFormCallback(
		_instance,
		probe,
		formGroup,
		saveElementShapeFields,
	)
}

type ElementShapeFormCallback = FormCallback[*models.ElementShape]

func saveElementShapeFields(
	_instance *models.ElementShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		// insertion point per field
		case "Name":
			FormDivBasicFieldToField(&(_instance.Name), formDiv)
		case "ArchimateID":
			FormDivBasicFieldToField(&(_instance.ArchimateID), formDiv)
		case "Element":
			FormDivSelectFieldToField(&(_instance.Element), probe.stageOfInterest, formDiv)
		case "ParentElementShape":
			FormDivSelectFieldToField(&(_instance.ParentElementShape), probe.stageOfInterest, formDiv)
		case "ParentGroupShape":
			FormDivSelectFieldToField(&(_instance.ParentGroupShape), probe.stageOfInterest, formDiv)
		case "TextAlignment":
			FormDivBasicFieldToField(&(_instance.TextAlignment), formDiv)
		case "TextPosition":
			FormDivBasicFieldToField(&(_instance.TextPosition), formDiv)
		case "FigureType":
			FormDivBasicFieldToField(&(_instance.FigureType), formDiv)
		case "Properties":
			FormDivSliceOfPointersToField(_instance, "Properties", &(_instance.Properties), formDiv, probe)
		case "X":
			FormDivBasicFieldToField(&(_instance.X), formDiv)
		case "Y":
			FormDivBasicFieldToField(&(_instance.Y), formDiv)
		case "Width":
			FormDivBasicFieldToField(&(_instance.Width), formDiv)
		case "Height":
			FormDivBasicFieldToField(&(_instance.Height), formDiv)
		case "IsHidden":
			FormDivBasicFieldToField(&(_instance.IsHidden), formDiv)
		case "IsPresentationOverridden":
			FormDivBasicFieldToField(&(_instance.IsPresentationOverridden), formDiv)
		case "Color":
			FormDivBasicFieldToField(&(_instance.Color), formDiv)
		case "FillOpacity":
			FormDivBasicFieldToField(&(_instance.FillOpacity), formDiv)
		case "Stroke":
			FormDivBasicFieldToField(&(_instance.Stroke), formDiv)
		case "StrokeWidth":
			FormDivBasicFieldToField(&(_instance.StrokeWidth), formDiv)
		case "StrokeOpacity":
			FormDivBasicFieldToField(&(_instance.StrokeOpacity), formDiv)
		case "StrokeDashArray":
			FormDivBasicFieldToField(&(_instance.StrokeDashArray), formDiv)
		case "RX":
			FormDivBasicFieldToField(&(_instance.RX), formDiv)
		case "FontSize":
			FormDivBasicFieldToField(&(_instance.FontSize), formDiv)
		case "FontWeight":
			FormDivBasicFieldToField(&(_instance.FontWeight), formDiv)
		case "FontColor":
			FormDivBasicFieldToField(&(_instance.FontColor), formDiv)
		case "IsLayoutDirectionDifferent":
			FormDivBasicFieldToField(&(_instance.IsLayoutDirectionDifferent), formDiv)
		case "Diagram:Element_Shapes":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "Element_Shapes", func(owner *models.Diagram) *[]*models.ElementShape { return &owner.Element_Shapes })
		}
	}
}

func __gong__New__FolderFormCallback(
	_instance *models.Folder,
	probe *Probe,
	formGroup *form.FormGroup,
) (folderFormCallback *FormCallback[*models.Folder]) {
	return NewFormCallback(
		_instance,
		probe,
		formGroup,
		saveFolderFields,
	)
}

type FolderFormCallback = FormCallback[*models.Folder]

func saveFolderFields(
	_instance *models.Folder,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		// insertion point per field
		case "Name":
			FormDivBasicFieldToField(&(_instance.Name), formDiv)
		case "ArchimateID":
			FormDivBasicFieldToField(&(_instance.ArchimateID), formDiv)
		case "FolderType":
			FormDivEnumStringFieldToField(&(_instance.FolderType), formDiv)
		case "Documentation":
			FormDivBasicFieldToField(&(_instance.Documentation), formDiv)
		case "SubFolders":
			FormDivSliceOfPointersToField(_instance, "SubFolders", &(_instance.SubFolders), formDiv, probe)
		case "Elements":
			FormDivSliceOfPointersToField(_instance, "Elements", &(_instance.Elements), formDiv, probe)
		case "Relationships":
			FormDivSliceOfPointersToField(_instance, "Relationships", &(_instance.Relationships), formDiv, probe)
		case "Diagrams":
			FormDivSliceOfPointersToField(_instance, "Diagrams", &(_instance.Diagrams), formDiv, probe)
		case "Properties":
			FormDivSliceOfPointersToField(_instance, "Properties", &(_instance.Properties), formDiv, probe)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&(_instance.ComputedPrefix), formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&(_instance.IsExpanded), formDiv)
		case "SubFoldersWhoseNodeIsExpanded":
			FormDivSliceOfPointersToField(_instance, "SubFoldersWhoseNodeIsExpanded", &(_instance.SubFoldersWhoseNodeIsExpanded), formDiv, probe)
		case "ElementsWhoseNodeIsExpanded":
			FormDivSliceOfPointersToField(_instance, "ElementsWhoseNodeIsExpanded", &(_instance.ElementsWhoseNodeIsExpanded), formDiv, probe)
		case "RelationshipsWhoseNodeIsExpanded":
			FormDivSliceOfPointersToField(_instance, "RelationshipsWhoseNodeIsExpanded", &(_instance.RelationshipsWhoseNodeIsExpanded), formDiv, probe)
		case "DiagramsWhoseNodeIsExpanded":
			FormDivSliceOfPointersToField(_instance, "DiagramsWhoseNodeIsExpanded", &(_instance.DiagramsWhoseNodeIsExpanded), formDiv, probe)
		case "IsPropertiesNodeExpanded":
			FormDivBasicFieldToField(&(_instance.IsPropertiesNodeExpanded), formDiv)
		case "Folder:SubFolders":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "SubFolders", func(owner *models.Folder) *[]*models.Folder { return &owner.SubFolders })
		case "Folder:SubFoldersWhoseNodeIsExpanded":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "SubFoldersWhoseNodeIsExpanded", func(owner *models.Folder) *[]*models.Folder { return &owner.SubFoldersWhoseNodeIsExpanded })
		case "Library:Folders":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "Folders", func(owner *models.Library) *[]*models.Folder { return &owner.Folders })
		case "Library:FoldersWhoseNodeIsExpanded":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "FoldersWhoseNodeIsExpanded", func(owner *models.Library) *[]*models.Folder { return &owner.FoldersWhoseNodeIsExpanded })
		}
	}
}

func __gong__New__LibraryFormCallback(
	_instance *models.Library,
	probe *Probe,
	formGroup *form.FormGroup,
) (libraryFormCallback *FormCallback[*models.Library]) {
	return NewFormCallback(
		_instance,
		probe,
		formGroup,
		saveLibraryFields,
	)
}

type LibraryFormCallback = FormCallback[*models.Library]

func saveLibraryFields(
	_instance *models.Library,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		// insertion point per field
		case "Name":
			FormDivBasicFieldToField(&(_instance.Name), formDiv)
		case "ArchimateID":
			FormDivBasicFieldToField(&(_instance.ArchimateID), formDiv)
		case "Version":
			FormDivBasicFieldToField(&(_instance.Version), formDiv)
		case "Purpose":
			FormDivBasicFieldToField(&(_instance.Purpose), formDiv)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&(_instance.ComputedPrefix), formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&(_instance.IsExpanded), formDiv)
		case "SubLibraries":
			FormDivSliceOfPointersToField(_instance, "SubLibraries", &(_instance.SubLibraries), formDiv, probe)
		case "Folders":
			FormDivSliceOfPointersToField(_instance, "Folders", &(_instance.Folders), formDiv, probe)
		case "Elements":
			FormDivSliceOfPointersToField(_instance, "Elements", &(_instance.Elements), formDiv, probe)
		case "Relationships":
			FormDivSliceOfPointersToField(_instance, "Relationships", &(_instance.Relationships), formDiv, probe)
		case "Diagrams":
			FormDivSliceOfPointersToField(_instance, "Diagrams", &(_instance.Diagrams), formDiv, probe)
		case "Properties":
			FormDivSliceOfPointersToField(_instance, "Properties", &(_instance.Properties), formDiv, probe)
		case "IsRootLibrary":
			FormDivBasicFieldToField(&(_instance.IsRootLibrary), formDiv)
		case "NbPixPerCharacter":
			FormDivBasicFieldToField(&(_instance.NbPixPerCharacter), formDiv)
		case "LogoSVGFile":
			FormDivBasicFieldToField(&(_instance.LogoSVGFile), formDiv)
		case "IsSubLibrariesNodeExpanded":
			FormDivBasicFieldToField(&(_instance.IsSubLibrariesNodeExpanded), formDiv)
		case "SubLibrariesWhoseNodeIsExpanded":
			FormDivSliceOfPointersToField(_instance, "SubLibrariesWhoseNodeIsExpanded", &(_instance.SubLibrariesWhoseNodeIsExpanded), formDiv, probe)
		case "IsFoldersNodeExpanded":
			FormDivBasicFieldToField(&(_instance.IsFoldersNodeExpanded), formDiv)
		case "FoldersWhoseNodeIsExpanded":
			FormDivSliceOfPointersToField(_instance, "FoldersWhoseNodeIsExpanded", &(_instance.FoldersWhoseNodeIsExpanded), formDiv, probe)
		case "IsElementsNodeExpanded":
			FormDivBasicFieldToField(&(_instance.IsElementsNodeExpanded), formDiv)
		case "ElementsWhoseNodeIsExpanded":
			FormDivSliceOfPointersToField(_instance, "ElementsWhoseNodeIsExpanded", &(_instance.ElementsWhoseNodeIsExpanded), formDiv, probe)
		case "IsRelationshipsNodeExpanded":
			FormDivBasicFieldToField(&(_instance.IsRelationshipsNodeExpanded), formDiv)
		case "RelationshipsWhoseNodeIsExpanded":
			FormDivSliceOfPointersToField(_instance, "RelationshipsWhoseNodeIsExpanded", &(_instance.RelationshipsWhoseNodeIsExpanded), formDiv, probe)
		case "IsDiagramsNodeExpanded":
			FormDivBasicFieldToField(&(_instance.IsDiagramsNodeExpanded), formDiv)
		case "DiagramsWhoseNodeIsExpanded":
			FormDivSliceOfPointersToField(_instance, "DiagramsWhoseNodeIsExpanded", &(_instance.DiagramsWhoseNodeIsExpanded), formDiv, probe)
		case "IsPropertiesNodeExpanded":
			FormDivBasicFieldToField(&(_instance.IsPropertiesNodeExpanded), formDiv)
		case "Library:SubLibraries":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "SubLibraries", func(owner *models.Library) *[]*models.Library { return &owner.SubLibraries })
		case "Library:SubLibrariesWhoseNodeIsExpanded":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "SubLibrariesWhoseNodeIsExpanded", func(owner *models.Library) *[]*models.Library { return &owner.SubLibrariesWhoseNodeIsExpanded })
		}
	}
}

func __gong__New__PropertyFormCallback(
	_instance *models.Property,
	probe *Probe,
	formGroup *form.FormGroup,
) (propertyFormCallback *FormCallback[*models.Property]) {
	return NewFormCallback(
		_instance,
		probe,
		formGroup,
		savePropertyFields,
	)
}

type PropertyFormCallback = FormCallback[*models.Property]

func savePropertyFields(
	_instance *models.Property,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		// insertion point per field
		case "Name":
			FormDivBasicFieldToField(&(_instance.Name), formDiv)
		case "Value":
			FormDivBasicFieldToField(&(_instance.Value), formDiv)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&(_instance.ComputedPrefix), formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&(_instance.IsExpanded), formDiv)
		case "ArchimateElement:Properties":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "Properties", func(owner *models.ArchimateElement) *[]*models.Property { return &owner.Properties })
		case "ConnectionShape:Properties":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "Properties", func(owner *models.ConnectionShape) *[]*models.Property { return &owner.Properties })
		case "Diagram:Properties":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "Properties", func(owner *models.Diagram) *[]*models.Property { return &owner.Properties })
		case "DiagramGroupShape:Properties":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "Properties", func(owner *models.DiagramGroupShape) *[]*models.Property { return &owner.Properties })
		case "DiagramNoteShape:Properties":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "Properties", func(owner *models.DiagramNoteShape) *[]*models.Property { return &owner.Properties })
		case "ElementShape:Properties":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "Properties", func(owner *models.ElementShape) *[]*models.Property { return &owner.Properties })
		case "Folder:Properties":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "Properties", func(owner *models.Folder) *[]*models.Property { return &owner.Properties })
		case "Library:Properties":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "Properties", func(owner *models.Library) *[]*models.Property { return &owner.Properties })
		case "Relationship:Properties":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "Properties", func(owner *models.Relationship) *[]*models.Property { return &owner.Properties })
		}
	}
}

func __gong__New__RelationshipFormCallback(
	_instance *models.Relationship,
	probe *Probe,
	formGroup *form.FormGroup,
) (relationshipFormCallback *FormCallback[*models.Relationship]) {
	return NewFormCallback(
		_instance,
		probe,
		formGroup,
		saveRelationshipFields,
	)
}

type RelationshipFormCallback = FormCallback[*models.Relationship]

func saveRelationshipFields(
	_instance *models.Relationship,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		// insertion point per field
		case "Name":
			FormDivBasicFieldToField(&(_instance.Name), formDiv)
		case "ArchimateID":
			FormDivBasicFieldToField(&(_instance.ArchimateID), formDiv)
		case "RelationshipType":
			FormDivEnumStringFieldToField(&(_instance.RelationshipType), formDiv)
		case "Source":
			FormDivSelectFieldToField(&(_instance.Source), probe.stageOfInterest, formDiv)
		case "Target":
			FormDivSelectFieldToField(&(_instance.Target), probe.stageOfInterest, formDiv)
		case "SourceRelationship":
			FormDivSelectFieldToField(&(_instance.SourceRelationship), probe.stageOfInterest, formDiv)
		case "TargetRelationship":
			FormDivSelectFieldToField(&(_instance.TargetRelationship), probe.stageOfInterest, formDiv)
		case "AccessType":
			FormDivEnumStringFieldToField(&(_instance.AccessType), formDiv)
		case "InfluenceStrength":
			FormDivBasicFieldToField(&(_instance.InfluenceStrength), formDiv)
		case "IsDirected":
			FormDivBasicFieldToField(&(_instance.IsDirected), formDiv)
		case "Specialization":
			FormDivBasicFieldToField(&(_instance.Specialization), formDiv)
		case "Documentation":
			FormDivBasicFieldToField(&(_instance.Documentation), formDiv)
		case "Properties":
			FormDivSliceOfPointersToField(_instance, "Properties", &(_instance.Properties), formDiv, probe)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&(_instance.ComputedPrefix), formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&(_instance.IsExpanded), formDiv)
		case "IsPropertiesNodeExpanded":
			FormDivBasicFieldToField(&(_instance.IsPropertiesNodeExpanded), formDiv)
		case "Diagram:Relationships":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "Relationships", func(owner *models.Diagram) *[]*models.Relationship { return &owner.Relationships })
		case "Folder:Relationships":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "Relationships", func(owner *models.Folder) *[]*models.Relationship { return &owner.Relationships })
		case "Folder:RelationshipsWhoseNodeIsExpanded":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "RelationshipsWhoseNodeIsExpanded", func(owner *models.Folder) *[]*models.Relationship { return &owner.RelationshipsWhoseNodeIsExpanded })
		case "Library:Relationships":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "Relationships", func(owner *models.Library) *[]*models.Relationship { return &owner.Relationships })
		case "Library:RelationshipsWhoseNodeIsExpanded":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "RelationshipsWhoseNodeIsExpanded", func(owner *models.Library) *[]*models.Relationship { return &owner.RelationshipsWhoseNodeIsExpanded })
		}
	}
}

