// generated code - do not edit
package probe

import (
	"strings"

	form "github.com/fullstack-lang/gong/lib/form/go/models"

	"github.com/fullstack-lang/gong/go/models"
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
	case *models.GongBasicField:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("BasicKindName", instanceWithInferedType.BasicKindName, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationFieldToForm("GongEnum", instanceWithInferedType.GongEnum, formGroup, probe)
		BasicFieldtoForm("DeclaredType", instanceWithInferedType.DeclaredType, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("CompositeStructName", instanceWithInferedType.CompositeStructName, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		formGroup.FormDivs = append(formGroup.FormDivs, (&form.FormDiv{
			Name:       "",
			IsAStartAccordionGroup: true,
			AccordionGroupName: "",
		}).Stage(probe.formStage))
		BasicFieldtoForm("IsAccordionStart", instanceWithInferedType.IsAccordionStart, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		formGroup.FormDivs = append(formGroup.FormDivs, (&form.FormDiv{
			Name:       "",
			IsAEndAccordionGroup:   true,
		}).Stage(probe.formStage))
		BasicFieldtoForm("AccordionName", instanceWithInferedType.AccordionName, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsAccordionEnd", instanceWithInferedType.IsAccordionEnd, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Index", instanceWithInferedType.Index, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsTextArea", instanceWithInferedType.IsTextArea, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsBespokeWidth", instanceWithInferedType.IsBespokeWidth, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("BespokeWidth", instanceWithInferedType.BespokeWidth, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsBespokeHeight", instanceWithInferedType.IsBespokeHeight, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("BespokeHeight", instanceWithInferedType.BespokeHeight, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"GongStruct",
			"GongBasicFields",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.GongStruct) []*models.GongBasicField {
				return owner.GongBasicFields
			})

	case *models.GongEnum:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		EnumTypeIntToForm("Type", instanceWithInferedType.Type, instanceWithInferedType, probe.formStage, formGroup)
		AssociationSliceToForm("GongEnumValues", instanceWithInferedType, &instanceWithInferedType.GongEnumValues, formGroup, probe)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)

	case *models.GongEnumValue:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Value", instanceWithInferedType.Value, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"GongEnum",
			"GongEnumValues",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.GongEnum) []*models.GongEnumValue {
				return owner.GongEnumValues
			})

	case *models.GongInterface:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationFieldToForm("ModelPkg", instanceWithInferedType.ModelPkg, formGroup, probe)
		AssociationSliceToForm("ImplementingGongStructs", instanceWithInferedType, &instanceWithInferedType.ImplementingGongStructs, formGroup, probe)
		AssociationSliceToForm("GongInterfaceMethods", instanceWithInferedType, &instanceWithInferedType.GongInterfaceMethods, formGroup, probe)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)

	case *models.GongInterfaceField:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("InterfaceName", instanceWithInferedType.InterfaceName, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationFieldToForm("GongInterface", instanceWithInferedType.GongInterface, formGroup, probe)
		BasicFieldtoForm("IsSlice", instanceWithInferedType.IsSlice, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationSliceToForm("ImplementingGongStructs", instanceWithInferedType, &instanceWithInferedType.ImplementingGongStructs, formGroup, probe)
		BasicFieldtoForm("IsType", instanceWithInferedType.IsType, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Index", instanceWithInferedType.Index, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("CompositeStructName", instanceWithInferedType.CompositeStructName, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		formGroup.FormDivs = append(formGroup.FormDivs, (&form.FormDiv{
			Name:       "",
			IsAStartAccordionGroup: true,
			AccordionGroupName: "",
		}).Stage(probe.formStage))
		BasicFieldtoForm("IsAccordionStart", instanceWithInferedType.IsAccordionStart, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		formGroup.FormDivs = append(formGroup.FormDivs, (&form.FormDiv{
			Name:       "",
			IsAEndAccordionGroup:   true,
		}).Stage(probe.formStage))
		BasicFieldtoForm("AccordionName", instanceWithInferedType.AccordionName, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsAccordionEnd", instanceWithInferedType.IsAccordionEnd, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"GongStruct",
			"GongInterfaceFields",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.GongStruct) []*models.GongInterfaceField {
				return owner.GongInterfaceFields
			})

	case *models.GongInterfaceMethod:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Signature", instanceWithInferedType.Signature, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"GongInterface",
			"GongInterfaceMethods",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.GongInterface) []*models.GongInterfaceMethod {
				return owner.GongInterfaceMethods
			})

	case *models.GongLink:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Recv", instanceWithInferedType.Recv, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("ImportPath", instanceWithInferedType.ImportPath, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"GongNote",
			"Links",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.GongNote) []*models.GongLink {
				return owner.Links
			})

	case *models.GongNote:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Body", instanceWithInferedType.Body, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("BodyHTML", instanceWithInferedType.BodyHTML, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationSliceToForm("Links", instanceWithInferedType, &instanceWithInferedType.Links, formGroup, probe)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)

	case *models.GongStruct:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationSliceToForm("GongBasicFields", instanceWithInferedType, &instanceWithInferedType.GongBasicFields, formGroup, probe)
		AssociationSliceToForm("GongTimeFields", instanceWithInferedType, &instanceWithInferedType.GongTimeFields, formGroup, probe)
		AssociationSliceToForm("PointerToGongStructFields", instanceWithInferedType, &instanceWithInferedType.PointerToGongStructFields, formGroup, probe)
		AssociationSliceToForm("SliceOfPointerToGongStructFields", instanceWithInferedType, &instanceWithInferedType.SliceOfPointerToGongStructFields, formGroup, probe)
		AssociationSliceToForm("GongInterfaceFields", instanceWithInferedType, &instanceWithInferedType.GongInterfaceFields, formGroup, probe)
		BasicFieldtoForm("HasOnAfterUpdateSignature", instanceWithInferedType.HasOnAfterUpdateSignature, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsIgnoredForFront", instanceWithInferedType.IsIgnoredForFront, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsOmittedForMarshalling", instanceWithInferedType.IsOmittedForMarshalling, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsExported", instanceWithInferedType.IsExported, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"GongInterface",
			"ImplementingGongStructs",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.GongInterface) []*models.GongStruct {
				return owner.ImplementingGongStructs
			})
		AssociationReverseSliceToForm(
			"GongInterfaceField",
			"ImplementingGongStructs",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.GongInterfaceField) []*models.GongStruct {
				return owner.ImplementingGongStructs
			})

	case *models.GongTimeField:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Index", instanceWithInferedType.Index, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("CompositeStructName", instanceWithInferedType.CompositeStructName, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		formGroup.FormDivs = append(formGroup.FormDivs, (&form.FormDiv{
			Name:       "",
			IsAStartAccordionGroup: true,
			AccordionGroupName: "",
		}).Stage(probe.formStage))
		BasicFieldtoForm("IsAccordionStart", instanceWithInferedType.IsAccordionStart, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		formGroup.FormDivs = append(formGroup.FormDivs, (&form.FormDiv{
			Name:       "",
			IsAEndAccordionGroup:   true,
		}).Stage(probe.formStage))
		BasicFieldtoForm("AccordionName", instanceWithInferedType.AccordionName, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsAccordionEnd", instanceWithInferedType.IsAccordionEnd, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("BespokeTimeFormat", instanceWithInferedType.BespokeTimeFormat, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("TimeFormOnly", instanceWithInferedType.TimeFormOnly, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"GongStruct",
			"GongTimeFields",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.GongStruct) []*models.GongTimeField {
				return owner.GongTimeFields
			})

	case *models.MetaReference:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)

	case *models.ModelPkg:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("PkgGoName", instanceWithInferedType.PkgGoName, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("PkgPath", instanceWithInferedType.PkgPath, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("PathToGoSubDirectory", instanceWithInferedType.PathToGoSubDirectory, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("OrmPkgGenPath", instanceWithInferedType.OrmPkgGenPath, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("DbOrmPkgGenPath", instanceWithInferedType.DbOrmPkgGenPath, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("DbLiteOrmPkgGenPath", instanceWithInferedType.DbLiteOrmPkgGenPath, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("DbPkgGenPath", instanceWithInferedType.DbPkgGenPath, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("ControllersPkgGenPath", instanceWithInferedType.ControllersPkgGenPath, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("FullstackPkgGenPath", instanceWithInferedType.FullstackPkgGenPath, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("StackPkgGenPath", instanceWithInferedType.StackPkgGenPath, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("Level1StackPkgGenPath", instanceWithInferedType.Level1StackPkgGenPath, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("StaticPkgGenPath", instanceWithInferedType.StaticPkgGenPath, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("ProbePkgGenPath", instanceWithInferedType.ProbePkgGenPath, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("NgWorkspacePath", instanceWithInferedType.NgWorkspacePath, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("NgWorkspaceName", instanceWithInferedType.NgWorkspaceName, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("NgDataLibrarySourceCodeDirectory", instanceWithInferedType.NgDataLibrarySourceCodeDirectory, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("NgSpecificLibrarySourceCodeDirectory", instanceWithInferedType.NgSpecificLibrarySourceCodeDirectory, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("MaterialLibDatamodelTargetPath", instanceWithInferedType.MaterialLibDatamodelTargetPath, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)

	case *models.PointerToGongStructField:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationFieldToForm("GongStruct", instanceWithInferedType.GongStruct, formGroup, probe)
		BasicFieldtoForm("Index", instanceWithInferedType.Index, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("CompositeStructName", instanceWithInferedType.CompositeStructName, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		formGroup.FormDivs = append(formGroup.FormDivs, (&form.FormDiv{
			Name:       "",
			IsAStartAccordionGroup: true,
			AccordionGroupName: "",
		}).Stage(probe.formStage))
		BasicFieldtoForm("IsAccordionStart", instanceWithInferedType.IsAccordionStart, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		formGroup.FormDivs = append(formGroup.FormDivs, (&form.FormDiv{
			Name:       "",
			IsAEndAccordionGroup:   true,
		}).Stage(probe.formStage))
		BasicFieldtoForm("AccordionName", instanceWithInferedType.AccordionName, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsAccordionEnd", instanceWithInferedType.IsAccordionEnd, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsType", instanceWithInferedType.IsType, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"GongStruct",
			"PointerToGongStructFields",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.GongStruct) []*models.PointerToGongStructField {
				return owner.PointerToGongStructFields
			})

	case *models.SliceOfPointerToGongStructField:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationFieldToForm("GongStruct", instanceWithInferedType.GongStruct, formGroup, probe)
		BasicFieldtoForm("Index", instanceWithInferedType.Index, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("CompositeStructName", instanceWithInferedType.CompositeStructName, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		formGroup.FormDivs = append(formGroup.FormDivs, (&form.FormDiv{
			Name:       "",
			IsAStartAccordionGroup: true,
			AccordionGroupName: "",
		}).Stage(probe.formStage))
		BasicFieldtoForm("IsAccordionStart", instanceWithInferedType.IsAccordionStart, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		formGroup.FormDivs = append(formGroup.FormDivs, (&form.FormDiv{
			Name:       "",
			IsAEndAccordionGroup:   true,
		}).Stage(probe.formStage))
		BasicFieldtoForm("AccordionName", instanceWithInferedType.AccordionName, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsAccordionEnd", instanceWithInferedType.IsAccordionEnd, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"GongStruct",
			"SliceOfPointerToGongStructFields",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.GongStruct) []*models.SliceOfPointerToGongStructField {
				return owner.SliceOfPointerToGongStructFields
			})

	case *models.StageSetField:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("PackageName", instanceWithInferedType.PackageName, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("PackagePath", instanceWithInferedType.PackagePath, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("IsLocal", instanceWithInferedType.IsLocal, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		BasicFieldtoForm("ImportAlias", instanceWithInferedType.ImportAlias, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)
		AssociationReverseSliceToForm(
			"StageSetModel",
			"Fields",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.StageSetModel) []*models.StageSetField {
				return owner.Fields
			})

	case *models.StageSetModel:
		// insertion point
		BasicFieldtoForm("Name", instanceWithInferedType.Name, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		AssociationSliceToForm("Fields", instanceWithInferedType, &instanceWithInferedType.Fields, formGroup, probe)
		BasicFieldtoForm("IsManual", instanceWithInferedType.IsManual, instanceWithInferedType, probe.formStage, formGroup,
			false, false, 0, false, 0, false)
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)

	default:
		_ = instanceWithInferedType
	}
}
