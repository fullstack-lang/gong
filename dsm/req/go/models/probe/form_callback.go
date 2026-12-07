// generated code - do not edit
package probe

import (
	"log"
	"slices"
	"time"

	form "github.com/fullstack-lang/gong/lib/form/go/models"
	gongprobe "github.com/fullstack-lang/gong/pkg/runtime/probe"

	"github.com/fullstack-lang/gong/dsm/req/go/models"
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
func __gong__New__AttributeDefinitionFormCallback(
	_instance *models.AttributeDefinition,
	probe *Probe,
	formGroup *form.FormGroup,
) (attributedefinitionFormCallback *FormCallback[*models.AttributeDefinition]) {
	return NewFormCallback(
		_instance,
		probe,
		formGroup,
		saveAttributeDefinitionFields,
	)
}

type AttributeDefinitionFormCallback = FormCallback[*models.AttributeDefinition]

func saveAttributeDefinitionFields(
	_instance *models.AttributeDefinition,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		// insertion point per field
		case "Name":
			FormDivBasicFieldToField(&(_instance.Name), formDiv)
		case "Identifier":
			FormDivBasicFieldToField(&(_instance.Identifier), formDiv)
		case "Description":
			FormDivBasicFieldToField(&(_instance.Description), formDiv)
		case "LastChange":
			FormDivBasicFieldToField(&(_instance.LastChange), formDiv)
		case "Datatype":
			FormDivSelectFieldToField(&(_instance.Datatype), probe.stageOfInterest, formDiv)
		case "IsEditable":
			FormDivBasicFieldToField(&(_instance.IsEditable), formDiv)
		case "MultiValued":
			FormDivBasicFieldToField(&(_instance.MultiValued), formDiv)
		case "DefaultValue":
			FormDivBasicFieldToField(&(_instance.DefaultValue), formDiv)
		case "ShowInTable":
			FormDivBasicFieldToField(&(_instance.ShowInTable), formDiv)
		case "ShowInTitle":
			FormDivBasicFieldToField(&(_instance.ShowInTitle), formDiv)
		case "ShowInSubject":
			FormDivBasicFieldToField(&(_instance.ShowInSubject), formDiv)
		case "Rank":
			FormDivBasicFieldToField(&(_instance.Rank), formDiv)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&(_instance.ComputedPrefix), formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&(_instance.IsExpanded), formDiv)
		case "SpecObjectType:SpecAttributes":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "SpecAttributes", func(owner *models.SpecObjectType) *[]*models.AttributeDefinition { return &owner.SpecAttributes })
		case "SpecRelationType:SpecAttributes":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "SpecAttributes", func(owner *models.SpecRelationType) *[]*models.AttributeDefinition { return &owner.SpecAttributes })
		case "SpecificationType:SpecAttributes":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "SpecAttributes", func(owner *models.SpecificationType) *[]*models.AttributeDefinition { return &owner.SpecAttributes })
		}
	}
}

func __gong__New__AttributeValueFormCallback(
	_instance *models.AttributeValue,
	probe *Probe,
	formGroup *form.FormGroup,
) (attributevalueFormCallback *FormCallback[*models.AttributeValue]) {
	return NewFormCallback(
		_instance,
		probe,
		formGroup,
		saveAttributeValueFields,
	)
}

type AttributeValueFormCallback = FormCallback[*models.AttributeValue]

func saveAttributeValueFields(
	_instance *models.AttributeValue,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		// insertion point per field
		case "Name":
			FormDivBasicFieldToField(&(_instance.Name), formDiv)
		case "Definition":
			FormDivSelectFieldToField(&(_instance.Definition), probe.stageOfInterest, formDiv)
		case "StringValue":
			FormDivBasicFieldToField(&(_instance.StringValue), formDiv)
		case "XHTMLValue":
			FormDivBasicFieldToField(&(_instance.XHTMLValue), formDiv)
		case "IntValue":
			FormDivBasicFieldToField(&(_instance.IntValue), formDiv)
		case "RealValue":
			FormDivBasicFieldToField(&(_instance.RealValue), formDiv)
		case "BoolValue":
			FormDivBasicFieldToField(&(_instance.BoolValue), formDiv)
		case "DateValue":
			FormDivBasicFieldToField(&(_instance.DateValue), formDiv)
		case "EnumValues":
			FormDivSliceOfPointersToField(_instance, "EnumValues", &(_instance.EnumValues), formDiv, probe)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&(_instance.ComputedPrefix), formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&(_instance.IsExpanded), formDiv)
		case "SpecObject:Values":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "Values", func(owner *models.SpecObject) *[]*models.AttributeValue { return &owner.Values })
		case "SpecRelation:Values":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "Values", func(owner *models.SpecRelation) *[]*models.AttributeValue { return &owner.Values })
		case "Specification:Values":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "Values", func(owner *models.Specification) *[]*models.AttributeValue { return &owner.Values })
		}
	}
}

func __gong__New__DatatypeDefinitionFormCallback(
	_instance *models.DatatypeDefinition,
	probe *Probe,
	formGroup *form.FormGroup,
) (datatypedefinitionFormCallback *FormCallback[*models.DatatypeDefinition]) {
	return NewFormCallback(
		_instance,
		probe,
		formGroup,
		saveDatatypeDefinitionFields,
	)
}

type DatatypeDefinitionFormCallback = FormCallback[*models.DatatypeDefinition]

func saveDatatypeDefinitionFields(
	_instance *models.DatatypeDefinition,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		// insertion point per field
		case "Name":
			FormDivBasicFieldToField(&(_instance.Name), formDiv)
		case "Identifier":
			FormDivBasicFieldToField(&(_instance.Identifier), formDiv)
		case "Description":
			FormDivBasicFieldToField(&(_instance.Description), formDiv)
		case "LastChange":
			FormDivBasicFieldToField(&(_instance.LastChange), formDiv)
		case "Kind":
			FormDivEnumStringFieldToField(&(_instance.Kind), formDiv)
		case "MaxLength":
			FormDivBasicFieldToField(&(_instance.MaxLength), formDiv)
		case "Min":
			FormDivBasicFieldToField(&(_instance.Min), formDiv)
		case "Max":
			FormDivBasicFieldToField(&(_instance.Max), formDiv)
		case "Accuracy":
			FormDivBasicFieldToField(&(_instance.Accuracy), formDiv)
		case "SpecifiedValues":
			FormDivSliceOfPointersToField(_instance, "SpecifiedValues", &(_instance.SpecifiedValues), formDiv, probe)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&(_instance.ComputedPrefix), formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&(_instance.IsExpanded), formDiv)
		case "Library:DatatypeDefinitions":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "DatatypeDefinitions", func(owner *models.Library) *[]*models.DatatypeDefinition { return &owner.DatatypeDefinitions })
		case "Library:DatatypesWhoseNodeIsExpanded":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "DatatypesWhoseNodeIsExpanded", func(owner *models.Library) *[]*models.DatatypeDefinition { return &owner.DatatypesWhoseNodeIsExpanded })
		}
	}
}

func __gong__New__DiagramReqFormCallback(
	_instance *models.DiagramReq,
	probe *Probe,
	formGroup *form.FormGroup,
) (diagramreqFormCallback *FormCallback[*models.DiagramReq]) {
	return NewFormCallback(
		_instance,
		probe,
		formGroup,
		saveDiagramReqFields,
	)
}

type DiagramReqFormCallback = FormCallback[*models.DiagramReq]

func saveDiagramReqFields(
	_instance *models.DiagramReq,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		// insertion point per field
		case "Name":
			FormDivBasicFieldToField(&(_instance.Name), formDiv)
		case "Description":
			FormDivBasicFieldToField(&(_instance.Description), formDiv)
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
		case "SpecObjects":
			FormDivSliceOfPointersToField(_instance, "SpecObjects", &(_instance.SpecObjects), formDiv, probe)
		case "SpecObject_Shapes":
			FormDivSliceOfPointersToField(_instance, "SpecObject_Shapes", &(_instance.SpecObject_Shapes), formDiv, probe)
		case "SpecRelations":
			FormDivSliceOfPointersToField(_instance, "SpecRelations", &(_instance.SpecRelations), formDiv, probe)
		case "SpecRelation_Shapes":
			FormDivSliceOfPointersToField(_instance, "SpecRelation_Shapes", &(_instance.SpecRelation_Shapes), formDiv, probe)
		case "IsSpecObjectsNodeExpanded":
			FormDivBasicFieldToField(&(_instance.IsSpecObjectsNodeExpanded), formDiv)
		case "IsSpecRelationsNodeExpanded":
			FormDivBasicFieldToField(&(_instance.IsSpecRelationsNodeExpanded), formDiv)
		case "Library:Diagrams":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "Diagrams", func(owner *models.Library) *[]*models.DiagramReq { return &owner.Diagrams })
		case "Library:DiagramsWhoseNodeIsExpanded":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "DiagramsWhoseNodeIsExpanded", func(owner *models.Library) *[]*models.DiagramReq { return &owner.DiagramsWhoseNodeIsExpanded })
		}
	}
}

func __gong__New__EnumValueFormCallback(
	_instance *models.EnumValue,
	probe *Probe,
	formGroup *form.FormGroup,
) (enumvalueFormCallback *FormCallback[*models.EnumValue]) {
	return NewFormCallback(
		_instance,
		probe,
		formGroup,
		saveEnumValueFields,
	)
}

type EnumValueFormCallback = FormCallback[*models.EnumValue]

func saveEnumValueFields(
	_instance *models.EnumValue,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		// insertion point per field
		case "Name":
			FormDivBasicFieldToField(&(_instance.Name), formDiv)
		case "Identifier":
			FormDivBasicFieldToField(&(_instance.Identifier), formDiv)
		case "Description":
			FormDivBasicFieldToField(&(_instance.Description), formDiv)
		case "LastChange":
			FormDivBasicFieldToField(&(_instance.LastChange), formDiv)
		case "Key":
			FormDivBasicFieldToField(&(_instance.Key), formDiv)
		case "OtherContent":
			FormDivBasicFieldToField(&(_instance.OtherContent), formDiv)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&(_instance.ComputedPrefix), formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&(_instance.IsExpanded), formDiv)
		case "AttributeValue:EnumValues":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "EnumValues", func(owner *models.AttributeValue) *[]*models.EnumValue { return &owner.EnumValues })
		case "DatatypeDefinition:SpecifiedValues":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "SpecifiedValues", func(owner *models.DatatypeDefinition) *[]*models.EnumValue { return &owner.SpecifiedValues })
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
		case "Description":
			FormDivBasicFieldToField(&(_instance.Description), formDiv)
		case "Identifier":
			FormDivBasicFieldToField(&(_instance.Identifier), formDiv)
		case "Title":
			FormDivBasicFieldToField(&(_instance.Title), formDiv)
		case "Comment":
			FormDivBasicFieldToField(&(_instance.Comment), formDiv)
		case "CreationTime":
			FormDivBasicFieldToField(&(_instance.CreationTime), formDiv)
		case "RepositoryID":
			FormDivBasicFieldToField(&(_instance.RepositoryID), formDiv)
		case "ReqIFToolID":
			FormDivBasicFieldToField(&(_instance.ReqIFToolID), formDiv)
		case "ReqIFVersion":
			FormDivBasicFieldToField(&(_instance.ReqIFVersion), formDiv)
		case "SourceToolID":
			FormDivBasicFieldToField(&(_instance.SourceToolID), formDiv)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&(_instance.ComputedPrefix), formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&(_instance.IsExpanded), formDiv)
		case "SubLibraries":
			FormDivSliceOfPointersToField(_instance, "SubLibraries", &(_instance.SubLibraries), formDiv, probe)
		case "DatatypeDefinitions":
			FormDivSliceOfPointersToField(_instance, "DatatypeDefinitions", &(_instance.DatatypeDefinitions), formDiv, probe)
		case "SpecObjectTypes":
			FormDivSliceOfPointersToField(_instance, "SpecObjectTypes", &(_instance.SpecObjectTypes), formDiv, probe)
		case "SpecificationTypes":
			FormDivSliceOfPointersToField(_instance, "SpecificationTypes", &(_instance.SpecificationTypes), formDiv, probe)
		case "SpecRelationTypes":
			FormDivSliceOfPointersToField(_instance, "SpecRelationTypes", &(_instance.SpecRelationTypes), formDiv, probe)
		case "SpecObjects":
			FormDivSliceOfPointersToField(_instance, "SpecObjects", &(_instance.SpecObjects), formDiv, probe)
		case "SpecRelations":
			FormDivSliceOfPointersToField(_instance, "SpecRelations", &(_instance.SpecRelations), formDiv, probe)
		case "Specifications":
			FormDivSliceOfPointersToField(_instance, "Specifications", &(_instance.Specifications), formDiv, probe)
		case "Diagrams":
			FormDivSliceOfPointersToField(_instance, "Diagrams", &(_instance.Diagrams), formDiv, probe)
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
		case "IsSpecificationsNodeExpanded":
			FormDivBasicFieldToField(&(_instance.IsSpecificationsNodeExpanded), formDiv)
		case "SpecificationsWhoseNodeIsExpanded":
			FormDivSliceOfPointersToField(_instance, "SpecificationsWhoseNodeIsExpanded", &(_instance.SpecificationsWhoseNodeIsExpanded), formDiv, probe)
		case "IsSpecObjectsNodeExpanded":
			FormDivBasicFieldToField(&(_instance.IsSpecObjectsNodeExpanded), formDiv)
		case "SpecObjectsWhoseNodeIsExpanded":
			FormDivSliceOfPointersToField(_instance, "SpecObjectsWhoseNodeIsExpanded", &(_instance.SpecObjectsWhoseNodeIsExpanded), formDiv, probe)
		case "IsSpecRelationsNodeExpanded":
			FormDivBasicFieldToField(&(_instance.IsSpecRelationsNodeExpanded), formDiv)
		case "SpecRelationsWhoseNodeIsExpanded":
			FormDivSliceOfPointersToField(_instance, "SpecRelationsWhoseNodeIsExpanded", &(_instance.SpecRelationsWhoseNodeIsExpanded), formDiv, probe)
		case "IsSpecTypesNodeExpanded":
			FormDivBasicFieldToField(&(_instance.IsSpecTypesNodeExpanded), formDiv)
		case "SpecObjectTypesNodeExpanded":
			FormDivSliceOfPointersToField(_instance, "SpecObjectTypesNodeExpanded", &(_instance.SpecObjectTypesNodeExpanded), formDiv, probe)
		case "SpecificationTypesExpanded":
			FormDivSliceOfPointersToField(_instance, "SpecificationTypesExpanded", &(_instance.SpecificationTypesExpanded), formDiv, probe)
		case "SpecRelationTypesNodeExpanded":
			FormDivSliceOfPointersToField(_instance, "SpecRelationTypesNodeExpanded", &(_instance.SpecRelationTypesNodeExpanded), formDiv, probe)
		case "IsDatatypesNodeExpanded":
			FormDivBasicFieldToField(&(_instance.IsDatatypesNodeExpanded), formDiv)
		case "DatatypesWhoseNodeIsExpanded":
			FormDivSliceOfPointersToField(_instance, "DatatypesWhoseNodeIsExpanded", &(_instance.DatatypesWhoseNodeIsExpanded), formDiv, probe)
		case "IsDiagramsNodeExpanded":
			FormDivBasicFieldToField(&(_instance.IsDiagramsNodeExpanded), formDiv)
		case "DiagramsWhoseNodeIsExpanded":
			FormDivSliceOfPointersToField(_instance, "DiagramsWhoseNodeIsExpanded", &(_instance.DiagramsWhoseNodeIsExpanded), formDiv, probe)
		case "Library:SubLibraries":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "SubLibraries", func(owner *models.Library) *[]*models.Library { return &owner.SubLibraries })
		case "Library:SubLibrariesWhoseNodeIsExpanded":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "SubLibrariesWhoseNodeIsExpanded", func(owner *models.Library) *[]*models.Library { return &owner.SubLibrariesWhoseNodeIsExpanded })
		}
	}
}

func __gong__New__SpecHierarchyFormCallback(
	_instance *models.SpecHierarchy,
	probe *Probe,
	formGroup *form.FormGroup,
) (spechierarchyFormCallback *FormCallback[*models.SpecHierarchy]) {
	return NewFormCallback(
		_instance,
		probe,
		formGroup,
		saveSpecHierarchyFields,
	)
}

type SpecHierarchyFormCallback = FormCallback[*models.SpecHierarchy]

func saveSpecHierarchyFields(
	_instance *models.SpecHierarchy,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		// insertion point per field
		case "Name":
			FormDivBasicFieldToField(&(_instance.Name), formDiv)
		case "Identifier":
			FormDivBasicFieldToField(&(_instance.Identifier), formDiv)
		case "Description":
			FormDivBasicFieldToField(&(_instance.Description), formDiv)
		case "LastChange":
			FormDivBasicFieldToField(&(_instance.LastChange), formDiv)
		case "IsEditable":
			FormDivBasicFieldToField(&(_instance.IsEditable), formDiv)
		case "IsTableInternal":
			FormDivBasicFieldToField(&(_instance.IsTableInternal), formDiv)
		case "Object":
			FormDivSelectFieldToField(&(_instance.Object), probe.stageOfInterest, formDiv)
		case "Children":
			FormDivSliceOfPointersToField(_instance, "Children", &(_instance.Children), formDiv, probe)
		case "IsChildrenNodeExpanded":
			FormDivBasicFieldToField(&(_instance.IsChildrenNodeExpanded), formDiv)
		case "ChildrenWhoseNodeIsExpanded":
			FormDivSliceOfPointersToField(_instance, "ChildrenWhoseNodeIsExpanded", &(_instance.ChildrenWhoseNodeIsExpanded), formDiv, probe)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&(_instance.ComputedPrefix), formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&(_instance.IsExpanded), formDiv)
		case "SpecHierarchy:Children":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "Children", func(owner *models.SpecHierarchy) *[]*models.SpecHierarchy { return &owner.Children })
		case "SpecHierarchy:ChildrenWhoseNodeIsExpanded":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "ChildrenWhoseNodeIsExpanded", func(owner *models.SpecHierarchy) *[]*models.SpecHierarchy { return &owner.ChildrenWhoseNodeIsExpanded })
		case "Specification:Children":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "Children", func(owner *models.Specification) *[]*models.SpecHierarchy { return &owner.Children })
		case "Specification:ChildrenWhoseNodeIsExpanded":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "ChildrenWhoseNodeIsExpanded", func(owner *models.Specification) *[]*models.SpecHierarchy { return &owner.ChildrenWhoseNodeIsExpanded })
		}
	}
}

func __gong__New__SpecObjectFormCallback(
	_instance *models.SpecObject,
	probe *Probe,
	formGroup *form.FormGroup,
) (specobjectFormCallback *FormCallback[*models.SpecObject]) {
	return NewFormCallback(
		_instance,
		probe,
		formGroup,
		saveSpecObjectFields,
	)
}

type SpecObjectFormCallback = FormCallback[*models.SpecObject]

func saveSpecObjectFields(
	_instance *models.SpecObject,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		// insertion point per field
		case "Name":
			FormDivBasicFieldToField(&(_instance.Name), formDiv)
		case "Identifier":
			FormDivBasicFieldToField(&(_instance.Identifier), formDiv)
		case "Description":
			FormDivBasicFieldToField(&(_instance.Description), formDiv)
		case "LastChange":
			FormDivBasicFieldToField(&(_instance.LastChange), formDiv)
		case "Type":
			FormDivSelectFieldToField(&(_instance.Type), probe.stageOfInterest, formDiv)
		case "PUID":
			FormDivBasicFieldToField(&(_instance.PUID), formDiv)
		case "ChapterName":
			FormDivBasicFieldToField(&(_instance.ChapterName), formDiv)
		case "Text":
			FormDivBasicFieldToField(&(_instance.Text), formDiv)
		case "Values":
			FormDivSliceOfPointersToField(_instance, "Values", &(_instance.Values), formDiv, probe)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&(_instance.ComputedPrefix), formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&(_instance.IsExpanded), formDiv)
		case "LayoutDirection":
			FormDivEnumIntFieldToField(&(_instance.LayoutDirection), formDiv)
		case "DiagramReq:SpecObjects":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "SpecObjects", func(owner *models.DiagramReq) *[]*models.SpecObject { return &owner.SpecObjects })
		case "Library:SpecObjects":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "SpecObjects", func(owner *models.Library) *[]*models.SpecObject { return &owner.SpecObjects })
		case "Library:SpecObjectsWhoseNodeIsExpanded":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "SpecObjectsWhoseNodeIsExpanded", func(owner *models.Library) *[]*models.SpecObject { return &owner.SpecObjectsWhoseNodeIsExpanded })
		}
	}
}

func __gong__New__SpecObjectShapeFormCallback(
	_instance *models.SpecObjectShape,
	probe *Probe,
	formGroup *form.FormGroup,
) (specobjectshapeFormCallback *FormCallback[*models.SpecObjectShape]) {
	return NewFormCallback(
		_instance,
		probe,
		formGroup,
		saveSpecObjectShapeFields,
	)
}

type SpecObjectShapeFormCallback = FormCallback[*models.SpecObjectShape]

func saveSpecObjectShapeFields(
	_instance *models.SpecObjectShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		// insertion point per field
		case "Name":
			FormDivBasicFieldToField(&(_instance.Name), formDiv)
		case "SpecObject":
			FormDivSelectFieldToField(&(_instance.SpecObject), probe.stageOfInterest, formDiv)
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
		case "DiagramReq:SpecObject_Shapes":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "SpecObject_Shapes", func(owner *models.DiagramReq) *[]*models.SpecObjectShape { return &owner.SpecObject_Shapes })
		}
	}
}

func __gong__New__SpecObjectTypeFormCallback(
	_instance *models.SpecObjectType,
	probe *Probe,
	formGroup *form.FormGroup,
) (specobjecttypeFormCallback *FormCallback[*models.SpecObjectType]) {
	return NewFormCallback(
		_instance,
		probe,
		formGroup,
		saveSpecObjectTypeFields,
	)
}

type SpecObjectTypeFormCallback = FormCallback[*models.SpecObjectType]

func saveSpecObjectTypeFields(
	_instance *models.SpecObjectType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		// insertion point per field
		case "Name":
			FormDivBasicFieldToField(&(_instance.Name), formDiv)
		case "Identifier":
			FormDivBasicFieldToField(&(_instance.Identifier), formDiv)
		case "Description":
			FormDivBasicFieldToField(&(_instance.Description), formDiv)
		case "LastChange":
			FormDivBasicFieldToField(&(_instance.LastChange), formDiv)
		case "SpecAttributes":
			FormDivSliceOfPointersToField(_instance, "SpecAttributes", &(_instance.SpecAttributes), formDiv, probe)
		case "IsNodeExpanded":
			FormDivBasicFieldToField(&(_instance.IsNodeExpanded), formDiv)
		case "ShowIdentifier":
			FormDivBasicFieldToField(&(_instance.ShowIdentifier), formDiv)
		case "ShowName":
			FormDivBasicFieldToField(&(_instance.ShowName), formDiv)
		case "ShowRelations":
			FormDivBasicFieldToField(&(_instance.ShowRelations), formDiv)
		case "IsHeading":
			FormDivBasicFieldToField(&(_instance.IsHeading), formDiv)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&(_instance.ComputedPrefix), formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&(_instance.IsExpanded), formDiv)
		case "Library:SpecObjectTypes":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "SpecObjectTypes", func(owner *models.Library) *[]*models.SpecObjectType { return &owner.SpecObjectTypes })
		case "Library:SpecObjectTypesNodeExpanded":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "SpecObjectTypesNodeExpanded", func(owner *models.Library) *[]*models.SpecObjectType { return &owner.SpecObjectTypesNodeExpanded })
		}
	}
}

func __gong__New__SpecRelationFormCallback(
	_instance *models.SpecRelation,
	probe *Probe,
	formGroup *form.FormGroup,
) (specrelationFormCallback *FormCallback[*models.SpecRelation]) {
	return NewFormCallback(
		_instance,
		probe,
		formGroup,
		saveSpecRelationFields,
	)
}

type SpecRelationFormCallback = FormCallback[*models.SpecRelation]

func saveSpecRelationFields(
	_instance *models.SpecRelation,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		// insertion point per field
		case "Name":
			FormDivBasicFieldToField(&(_instance.Name), formDiv)
		case "Identifier":
			FormDivBasicFieldToField(&(_instance.Identifier), formDiv)
		case "Description":
			FormDivBasicFieldToField(&(_instance.Description), formDiv)
		case "LastChange":
			FormDivBasicFieldToField(&(_instance.LastChange), formDiv)
		case "Type":
			FormDivSelectFieldToField(&(_instance.Type), probe.stageOfInterest, formDiv)
		case "Source":
			FormDivSelectFieldToField(&(_instance.Source), probe.stageOfInterest, formDiv)
		case "Target":
			FormDivSelectFieldToField(&(_instance.Target), probe.stageOfInterest, formDiv)
		case "Values":
			FormDivSliceOfPointersToField(_instance, "Values", &(_instance.Values), formDiv, probe)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&(_instance.ComputedPrefix), formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&(_instance.IsExpanded), formDiv)
		case "DiagramReq:SpecRelations":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "SpecRelations", func(owner *models.DiagramReq) *[]*models.SpecRelation { return &owner.SpecRelations })
		case "Library:SpecRelations":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "SpecRelations", func(owner *models.Library) *[]*models.SpecRelation { return &owner.SpecRelations })
		case "Library:SpecRelationsWhoseNodeIsExpanded":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "SpecRelationsWhoseNodeIsExpanded", func(owner *models.Library) *[]*models.SpecRelation { return &owner.SpecRelationsWhoseNodeIsExpanded })
		}
	}
}

func __gong__New__SpecRelationShapeFormCallback(
	_instance *models.SpecRelationShape,
	probe *Probe,
	formGroup *form.FormGroup,
) (specrelationshapeFormCallback *FormCallback[*models.SpecRelationShape]) {
	return NewFormCallback(
		_instance,
		probe,
		formGroup,
		saveSpecRelationShapeFields,
	)
}

type SpecRelationShapeFormCallback = FormCallback[*models.SpecRelationShape]

func saveSpecRelationShapeFields(
	_instance *models.SpecRelationShape,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		// insertion point per field
		case "Name":
			FormDivBasicFieldToField(&(_instance.Name), formDiv)
		case "SpecRelation":
			FormDivSelectFieldToField(&(_instance.SpecRelation), probe.stageOfInterest, formDiv)
		case "Start":
			FormDivSelectFieldToField(&(_instance.Start), probe.stageOfInterest, formDiv)
		case "End":
			FormDivSelectFieldToField(&(_instance.End), probe.stageOfInterest, formDiv)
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
		case "DiagramReq:SpecRelation_Shapes":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "SpecRelation_Shapes", func(owner *models.DiagramReq) *[]*models.SpecRelationShape { return &owner.SpecRelation_Shapes })
		}
	}
}

func __gong__New__SpecRelationTypeFormCallback(
	_instance *models.SpecRelationType,
	probe *Probe,
	formGroup *form.FormGroup,
) (specrelationtypeFormCallback *FormCallback[*models.SpecRelationType]) {
	return NewFormCallback(
		_instance,
		probe,
		formGroup,
		saveSpecRelationTypeFields,
	)
}

type SpecRelationTypeFormCallback = FormCallback[*models.SpecRelationType]

func saveSpecRelationTypeFields(
	_instance *models.SpecRelationType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		// insertion point per field
		case "Name":
			FormDivBasicFieldToField(&(_instance.Name), formDiv)
		case "Identifier":
			FormDivBasicFieldToField(&(_instance.Identifier), formDiv)
		case "Description":
			FormDivBasicFieldToField(&(_instance.Description), formDiv)
		case "LastChange":
			FormDivBasicFieldToField(&(_instance.LastChange), formDiv)
		case "SpecAttributes":
			FormDivSliceOfPointersToField(_instance, "SpecAttributes", &(_instance.SpecAttributes), formDiv, probe)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&(_instance.ComputedPrefix), formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&(_instance.IsExpanded), formDiv)
		case "Library:SpecRelationTypes":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "SpecRelationTypes", func(owner *models.Library) *[]*models.SpecRelationType { return &owner.SpecRelationTypes })
		case "Library:SpecRelationTypesNodeExpanded":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "SpecRelationTypesNodeExpanded", func(owner *models.Library) *[]*models.SpecRelationType { return &owner.SpecRelationTypesNodeExpanded })
		}
	}
}

func __gong__New__SpecificationFormCallback(
	_instance *models.Specification,
	probe *Probe,
	formGroup *form.FormGroup,
) (specificationFormCallback *FormCallback[*models.Specification]) {
	return NewFormCallback(
		_instance,
		probe,
		formGroup,
		saveSpecificationFields,
	)
}

type SpecificationFormCallback = FormCallback[*models.Specification]

func saveSpecificationFields(
	_instance *models.Specification,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		// insertion point per field
		case "Name":
			FormDivBasicFieldToField(&(_instance.Name), formDiv)
		case "Identifier":
			FormDivBasicFieldToField(&(_instance.Identifier), formDiv)
		case "Description":
			FormDivBasicFieldToField(&(_instance.Description), formDiv)
		case "LastChange":
			FormDivBasicFieldToField(&(_instance.LastChange), formDiv)
		case "Type":
			FormDivSelectFieldToField(&(_instance.Type), probe.stageOfInterest, formDiv)
		case "Children":
			FormDivSliceOfPointersToField(_instance, "Children", &(_instance.Children), formDiv, probe)
		case "Values":
			FormDivSliceOfPointersToField(_instance, "Values", &(_instance.Values), formDiv, probe)
		case "IsChildrenNodeExpanded":
			FormDivBasicFieldToField(&(_instance.IsChildrenNodeExpanded), formDiv)
		case "ChildrenWhoseNodeIsExpanded":
			FormDivSliceOfPointersToField(_instance, "ChildrenWhoseNodeIsExpanded", &(_instance.ChildrenWhoseNodeIsExpanded), formDiv, probe)
		case "IsNodeExpanded":
			FormDivBasicFieldToField(&(_instance.IsNodeExpanded), formDiv)
		case "IsSelected":
			FormDivBasicFieldToField(&(_instance.IsSelected), formDiv)
		case "IsWithHeadingNumbering":
			FormDivBasicFieldToField(&(_instance.IsWithHeadingNumbering), formDiv)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&(_instance.ComputedPrefix), formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&(_instance.IsExpanded), formDiv)
		case "Library:Specifications":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "Specifications", func(owner *models.Library) *[]*models.Specification { return &owner.Specifications })
		case "Library:SpecificationsWhoseNodeIsExpanded":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "SpecificationsWhoseNodeIsExpanded", func(owner *models.Library) *[]*models.Specification { return &owner.SpecificationsWhoseNodeIsExpanded })
		}
	}
}

func __gong__New__SpecificationTypeFormCallback(
	_instance *models.SpecificationType,
	probe *Probe,
	formGroup *form.FormGroup,
) (specificationtypeFormCallback *FormCallback[*models.SpecificationType]) {
	return NewFormCallback(
		_instance,
		probe,
		formGroup,
		saveSpecificationTypeFields,
	)
}

type SpecificationTypeFormCallback = FormCallback[*models.SpecificationType]

func saveSpecificationTypeFields(
	_instance *models.SpecificationType,
	probe *Probe,
	formGroup *form.FormGroup,
) {
	for _, formDiv := range formGroup.FormDivs {
		switch formDiv.Name {
		// insertion point per field
		case "Name":
			FormDivBasicFieldToField(&(_instance.Name), formDiv)
		case "Identifier":
			FormDivBasicFieldToField(&(_instance.Identifier), formDiv)
		case "Description":
			FormDivBasicFieldToField(&(_instance.Description), formDiv)
		case "LastChange":
			FormDivBasicFieldToField(&(_instance.LastChange), formDiv)
		case "SpecAttributes":
			FormDivSliceOfPointersToField(_instance, "SpecAttributes", &(_instance.SpecAttributes), formDiv, probe)
		case "ComputedPrefix":
			FormDivBasicFieldToField(&(_instance.ComputedPrefix), formDiv)
		case "IsExpanded":
			FormDivBasicFieldToField(&(_instance.IsExpanded), formDiv)
		case "Library:SpecificationTypes":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "SpecificationTypes", func(owner *models.Library) *[]*models.SpecificationType { return &owner.SpecificationTypes })
		case "Library:SpecificationTypesExpanded":
			FormDivReverseSliceOfPointersToField(_instance, formDiv, probe, "SpecificationTypesExpanded", func(owner *models.Library) *[]*models.SpecificationType { return &owner.SpecificationTypesExpanded })
		}
	}
}

