// generated code - do not edit
package probe

import (
	form "github.com/fullstack-lang/gong/lib/form/go/models"

	"github.com/fullstack-lang/gong/dsm/reqif/go/models"
)

// ux_form updates the current form if there is one
func (probe *Probe) ux_form() {
	var formGroup *form.FormGroup
	for fg := range probe.formStage.FormGroups {
		formGroup = fg
	}
	if formGroup != nil {
		if onSave, ok := formGroup.OnSave.(FormCallbackIF); ok {
			if onSave.GetCreationMode() {
				FillUpFormFromGongstructName(probe, onSave.GetGongstructName(), true)
			} else {
				FillUpFormFromGongstruct(onSave.GetInstance(), probe)
			}
		}
	}
}

func FillUpFormFromGongstructName(
	probe *Probe,
	gongstructName string,
	isNewInstance bool,
) {
	formStage := probe.formStage
	formStage.Reset()

	var prefix string

	if isNewInstance {
		prefix = ""
	} else {
		prefix = ""
	}

	switch gongstructName {
	// insertion point
	case "AttributeDefinition":
		formGroup := (&form.FormGroup{
			Name:  FormName,
			Label: prefix + "AttributeDefinition Form",
		}).Stage(formStage)
		formGroup.OnSave = __gong__New__AttributeDefinitionFormCallback(
			nil,
			probe,
			formGroup,
		)
		attributedefinition := new(models.AttributeDefinition)
		formGroup.HasSuppressButton = !isNewInstance
		FillUpForm(attributedefinition, formGroup, probe)
	case "AttributeValue":
		formGroup := (&form.FormGroup{
			Name:  FormName,
			Label: prefix + "AttributeValue Form",
		}).Stage(formStage)
		formGroup.OnSave = __gong__New__AttributeValueFormCallback(
			nil,
			probe,
			formGroup,
		)
		attributevalue := new(models.AttributeValue)
		formGroup.HasSuppressButton = !isNewInstance
		FillUpForm(attributevalue, formGroup, probe)
	case "DatatypeDefinition":
		formGroup := (&form.FormGroup{
			Name:  FormName,
			Label: prefix + "DatatypeDefinition Form",
		}).Stage(formStage)
		formGroup.OnSave = __gong__New__DatatypeDefinitionFormCallback(
			nil,
			probe,
			formGroup,
		)
		datatypedefinition := new(models.DatatypeDefinition)
		formGroup.HasSuppressButton = !isNewInstance
		FillUpForm(datatypedefinition, formGroup, probe)
	case "DiagramReqIF":
		formGroup := (&form.FormGroup{
			Name:  FormName,
			Label: prefix + "DiagramReqIF Form",
		}).Stage(formStage)
		formGroup.OnSave = __gong__New__DiagramReqIFFormCallback(
			nil,
			probe,
			formGroup,
		)
		diagramreqif := new(models.DiagramReqIF)
		formGroup.HasSuppressButton = !isNewInstance
		FillUpForm(diagramreqif, formGroup, probe)
	case "EnumValue":
		formGroup := (&form.FormGroup{
			Name:  FormName,
			Label: prefix + "EnumValue Form",
		}).Stage(formStage)
		formGroup.OnSave = __gong__New__EnumValueFormCallback(
			nil,
			probe,
			formGroup,
		)
		enumvalue := new(models.EnumValue)
		formGroup.HasSuppressButton = !isNewInstance
		FillUpForm(enumvalue, formGroup, probe)
	case "Library":
		formGroup := (&form.FormGroup{
			Name:  FormName,
			Label: prefix + "Library Form",
		}).Stage(formStage)
		formGroup.OnSave = __gong__New__LibraryFormCallback(
			nil,
			probe,
			formGroup,
		)
		library := new(models.Library)
		formGroup.HasSuppressButton = !isNewInstance
		FillUpForm(library, formGroup, probe)
	case "SpecHierarchy":
		formGroup := (&form.FormGroup{
			Name:  FormName,
			Label: prefix + "SpecHierarchy Form",
		}).Stage(formStage)
		formGroup.OnSave = __gong__New__SpecHierarchyFormCallback(
			nil,
			probe,
			formGroup,
		)
		spechierarchy := new(models.SpecHierarchy)
		formGroup.HasSuppressButton = !isNewInstance
		FillUpForm(spechierarchy, formGroup, probe)
	case "SpecObject":
		formGroup := (&form.FormGroup{
			Name:  FormName,
			Label: prefix + "SpecObject Form",
		}).Stage(formStage)
		formGroup.OnSave = __gong__New__SpecObjectFormCallback(
			nil,
			probe,
			formGroup,
		)
		specobject := new(models.SpecObject)
		formGroup.HasSuppressButton = !isNewInstance
		FillUpForm(specobject, formGroup, probe)
	case "SpecObjectShape":
		formGroup := (&form.FormGroup{
			Name:  FormName,
			Label: prefix + "SpecObjectShape Form",
		}).Stage(formStage)
		formGroup.OnSave = __gong__New__SpecObjectShapeFormCallback(
			nil,
			probe,
			formGroup,
		)
		specobjectshape := new(models.SpecObjectShape)
		formGroup.HasSuppressButton = !isNewInstance
		FillUpForm(specobjectshape, formGroup, probe)
	case "SpecObjectType":
		formGroup := (&form.FormGroup{
			Name:  FormName,
			Label: prefix + "SpecObjectType Form",
		}).Stage(formStage)
		formGroup.OnSave = __gong__New__SpecObjectTypeFormCallback(
			nil,
			probe,
			formGroup,
		)
		specobjecttype := new(models.SpecObjectType)
		formGroup.HasSuppressButton = !isNewInstance
		FillUpForm(specobjecttype, formGroup, probe)
	case "SpecRelation":
		formGroup := (&form.FormGroup{
			Name:  FormName,
			Label: prefix + "SpecRelation Form",
		}).Stage(formStage)
		formGroup.OnSave = __gong__New__SpecRelationFormCallback(
			nil,
			probe,
			formGroup,
		)
		specrelation := new(models.SpecRelation)
		formGroup.HasSuppressButton = !isNewInstance
		FillUpForm(specrelation, formGroup, probe)
	case "SpecRelationShape":
		formGroup := (&form.FormGroup{
			Name:  FormName,
			Label: prefix + "SpecRelationShape Form",
		}).Stage(formStage)
		formGroup.OnSave = __gong__New__SpecRelationShapeFormCallback(
			nil,
			probe,
			formGroup,
		)
		specrelationshape := new(models.SpecRelationShape)
		formGroup.HasSuppressButton = !isNewInstance
		FillUpForm(specrelationshape, formGroup, probe)
	case "SpecRelationType":
		formGroup := (&form.FormGroup{
			Name:  FormName,
			Label: prefix + "SpecRelationType Form",
		}).Stage(formStage)
		formGroup.OnSave = __gong__New__SpecRelationTypeFormCallback(
			nil,
			probe,
			formGroup,
		)
		specrelationtype := new(models.SpecRelationType)
		formGroup.HasSuppressButton = !isNewInstance
		FillUpForm(specrelationtype, formGroup, probe)
	case "Specification":
		formGroup := (&form.FormGroup{
			Name:  FormName,
			Label: prefix + "Specification Form",
		}).Stage(formStage)
		formGroup.OnSave = __gong__New__SpecificationFormCallback(
			nil,
			probe,
			formGroup,
		)
		specification := new(models.Specification)
		formGroup.HasSuppressButton = !isNewInstance
		FillUpForm(specification, formGroup, probe)
	case "SpecificationType":
		formGroup := (&form.FormGroup{
			Name:  FormName,
			Label: prefix + "SpecificationType Form",
		}).Stage(formStage)
		formGroup.OnSave = __gong__New__SpecificationTypeFormCallback(
			nil,
			probe,
			formGroup,
		)
		specificationtype := new(models.SpecificationType)
		formGroup.HasSuppressButton = !isNewInstance
		FillUpForm(specificationtype, formGroup, probe)
	}
	formStage.Commit()
}
