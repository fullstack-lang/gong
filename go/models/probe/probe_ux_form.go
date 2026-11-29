// generated code - do not edit
package probe

import (
	form "github.com/fullstack-lang/gong/lib/form/go/models"

	"github.com/fullstack-lang/gong/go/models"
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
	case "GongBasicField":
		formGroup := (&form.FormGroup{
			Name:  FormName,
			Label: prefix + "GongBasicField Form",
		}).Stage(formStage)
		formGroup.OnSave = __gong__New__GongBasicFieldFormCallback(
			nil,
			probe,
			formGroup,
		)
		gongbasicfield := new(models.GongBasicField)
		formGroup.HasSuppressButton = !isNewInstance
		FillUpForm(gongbasicfield, formGroup, probe)
	case "GongEnum":
		formGroup := (&form.FormGroup{
			Name:  FormName,
			Label: prefix + "GongEnum Form",
		}).Stage(formStage)
		formGroup.OnSave = __gong__New__GongEnumFormCallback(
			nil,
			probe,
			formGroup,
		)
		gongenum := new(models.GongEnum)
		formGroup.HasSuppressButton = !isNewInstance
		FillUpForm(gongenum, formGroup, probe)
	case "GongEnumValue":
		formGroup := (&form.FormGroup{
			Name:  FormName,
			Label: prefix + "GongEnumValue Form",
		}).Stage(formStage)
		formGroup.OnSave = __gong__New__GongEnumValueFormCallback(
			nil,
			probe,
			formGroup,
		)
		gongenumvalue := new(models.GongEnumValue)
		formGroup.HasSuppressButton = !isNewInstance
		FillUpForm(gongenumvalue, formGroup, probe)
	case "GongInterface":
		formGroup := (&form.FormGroup{
			Name:  FormName,
			Label: prefix + "GongInterface Form",
		}).Stage(formStage)
		formGroup.OnSave = __gong__New__GongInterfaceFormCallback(
			nil,
			probe,
			formGroup,
		)
		gonginterface := new(models.GongInterface)
		formGroup.HasSuppressButton = !isNewInstance
		FillUpForm(gonginterface, formGroup, probe)
	case "GongInterfaceField":
		formGroup := (&form.FormGroup{
			Name:  FormName,
			Label: prefix + "GongInterfaceField Form",
		}).Stage(formStage)
		formGroup.OnSave = __gong__New__GongInterfaceFieldFormCallback(
			nil,
			probe,
			formGroup,
		)
		gonginterfacefield := new(models.GongInterfaceField)
		formGroup.HasSuppressButton = !isNewInstance
		FillUpForm(gonginterfacefield, formGroup, probe)
	case "GongInterfaceMethod":
		formGroup := (&form.FormGroup{
			Name:  FormName,
			Label: prefix + "GongInterfaceMethod Form",
		}).Stage(formStage)
		formGroup.OnSave = __gong__New__GongInterfaceMethodFormCallback(
			nil,
			probe,
			formGroup,
		)
		gonginterfacemethod := new(models.GongInterfaceMethod)
		formGroup.HasSuppressButton = !isNewInstance
		FillUpForm(gonginterfacemethod, formGroup, probe)
	case "GongLink":
		formGroup := (&form.FormGroup{
			Name:  FormName,
			Label: prefix + "GongLink Form",
		}).Stage(formStage)
		formGroup.OnSave = __gong__New__GongLinkFormCallback(
			nil,
			probe,
			formGroup,
		)
		gonglink := new(models.GongLink)
		formGroup.HasSuppressButton = !isNewInstance
		FillUpForm(gonglink, formGroup, probe)
	case "GongNote":
		formGroup := (&form.FormGroup{
			Name:  FormName,
			Label: prefix + "GongNote Form",
		}).Stage(formStage)
		formGroup.OnSave = __gong__New__GongNoteFormCallback(
			nil,
			probe,
			formGroup,
		)
		gongnote := new(models.GongNote)
		formGroup.HasSuppressButton = !isNewInstance
		FillUpForm(gongnote, formGroup, probe)
	case "GongStruct":
		formGroup := (&form.FormGroup{
			Name:  FormName,
			Label: prefix + "GongStruct Form",
		}).Stage(formStage)
		formGroup.OnSave = __gong__New__GongStructFormCallback(
			nil,
			probe,
			formGroup,
		)
		gongstruct := new(models.GongStruct)
		formGroup.HasSuppressButton = !isNewInstance
		FillUpForm(gongstruct, formGroup, probe)
	case "GongTimeField":
		formGroup := (&form.FormGroup{
			Name:  FormName,
			Label: prefix + "GongTimeField Form",
		}).Stage(formStage)
		formGroup.OnSave = __gong__New__GongTimeFieldFormCallback(
			nil,
			probe,
			formGroup,
		)
		gongtimefield := new(models.GongTimeField)
		formGroup.HasSuppressButton = !isNewInstance
		FillUpForm(gongtimefield, formGroup, probe)
	case "MetaReference":
		formGroup := (&form.FormGroup{
			Name:  FormName,
			Label: prefix + "MetaReference Form",
		}).Stage(formStage)
		formGroup.OnSave = __gong__New__MetaReferenceFormCallback(
			nil,
			probe,
			formGroup,
		)
		metareference := new(models.MetaReference)
		formGroup.HasSuppressButton = !isNewInstance
		FillUpForm(metareference, formGroup, probe)
	case "ModelPkg":
		formGroup := (&form.FormGroup{
			Name:  FormName,
			Label: prefix + "ModelPkg Form",
		}).Stage(formStage)
		formGroup.OnSave = __gong__New__ModelPkgFormCallback(
			nil,
			probe,
			formGroup,
		)
		modelpkg := new(models.ModelPkg)
		formGroup.HasSuppressButton = !isNewInstance
		FillUpForm(modelpkg, formGroup, probe)
	case "PointerToGongStructField":
		formGroup := (&form.FormGroup{
			Name:  FormName,
			Label: prefix + "PointerToGongStructField Form",
		}).Stage(formStage)
		formGroup.OnSave = __gong__New__PointerToGongStructFieldFormCallback(
			nil,
			probe,
			formGroup,
		)
		pointertogongstructfield := new(models.PointerToGongStructField)
		formGroup.HasSuppressButton = !isNewInstance
		FillUpForm(pointertogongstructfield, formGroup, probe)
	case "SliceOfPointerToGongStructField":
		formGroup := (&form.FormGroup{
			Name:  FormName,
			Label: prefix + "SliceOfPointerToGongStructField Form",
		}).Stage(formStage)
		formGroup.OnSave = __gong__New__SliceOfPointerToGongStructFieldFormCallback(
			nil,
			probe,
			formGroup,
		)
		sliceofpointertogongstructfield := new(models.SliceOfPointerToGongStructField)
		formGroup.HasSuppressButton = !isNewInstance
		FillUpForm(sliceofpointertogongstructfield, formGroup, probe)
	case "StageSetField":
		formGroup := (&form.FormGroup{
			Name:  FormName,
			Label: prefix + "StageSetField Form",
		}).Stage(formStage)
		formGroup.OnSave = __gong__New__StageSetFieldFormCallback(
			nil,
			probe,
			formGroup,
		)
		stagesetfield := new(models.StageSetField)
		formGroup.HasSuppressButton = !isNewInstance
		FillUpForm(stagesetfield, formGroup, probe)
	case "StageSetModel":
		formGroup := (&form.FormGroup{
			Name:  FormName,
			Label: prefix + "StageSetModel Form",
		}).Stage(formStage)
		formGroup.OnSave = __gong__New__StageSetModelFormCallback(
			nil,
			probe,
			formGroup,
		)
		stagesetmodel := new(models.StageSetModel)
		formGroup.HasSuppressButton = !isNewInstance
		FillUpForm(stagesetmodel, formGroup, probe)
	}
	formStage.Commit()
}
