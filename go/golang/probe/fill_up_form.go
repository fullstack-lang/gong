package probe

import (
	"fmt"
	"go/types"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/fullstack-lang/gong/go/models"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

const FillUpFormTemplate = `// generated code - do not edit
package probe

import (
	"strings"

	form "github.com/fullstack-lang/gong/lib/form/go/models"

	"{{PkgPathRoot}}/models"
)

const FormName = "Form"

var _ = strings.Join

func FillUpForm(
	instance any,
	formGroup *form.FormGroup,
	probe *Probe,
) {

	switch instanceWithInferedType := any(instance).(type) {
	// insertion point{{` + string(rune(ButtonImplPerGongstructCallToFormGenerator)) + `}}
	default:
		_ = instanceWithInferedType
	}
}
{{InterfaceCandidateHelpers}}`

type FillUpFormInsertionId int

const (
	ButtonImplPerGongstructCallToFormGenerator FillUpFormInsertionId = iota
	FillUpFormInsertionNb
)

var FillUpFormSubTemplateCode map[FillUpFormInsertionId]string = // new line
map[FillUpFormInsertionId]string{
	ButtonImplPerGongstructCallToFormGenerator: `
	case *models.{{Structname}}:
		// insertion point{{fieldToFormCode}}
`,
}

type ButtonImplSubTemplateId int

const (
	ButtonImplSubTmplBasicField ButtonImplSubTemplateId = iota
	// ButtonImplFileFieldSubTmplSetBasicFieldInt
	ButtonImplSubTmplBasicFieldEnumString
	ButtonImplSubTmplBasicFieldEnumInt
	// ButtonImplFileFieldSubTmplSetBasicFieldFloat64
	// ButtonImplFileFieldSubTmplSetBasicFieldString
	// ButtonImplFileFieldSubTmplSetBasicFieldStringDocLink
	// ButtonImplFileFieldSubTmplSetTimeField
	ButtonImplSubTmplPointerField
	ButtonImplSubTmplSliceOfPointersField
	ButtonImplSubTmplInterfaceField
	ButtonImplSubTmplSliceOfInterfacesField
	ButtonImplSubTmplSliceOfPointersReversePointer
	ButtonImplSubTmplAccordionStart
	ButtonImplSubTmplAccordionEnd
	ButtonImplSubTmplDivider
)

var ButtonImplFileFieldFieldSubTemplateCode map[ButtonImplSubTemplateId]string = // declaration of the sub templates
map[ButtonImplSubTemplateId]string{

	ButtonImplSubTmplBasicField: `
		BasicFieldtoForm("{{FieldName}}", instanceWithInferedType.{{FieldName}}, instanceWithInferedType, probe.formStage, formGroup,
			{{isTextArea}}, {{isBespokeWidth}}, {{bespokeWidth}}, {{isBespokeHeight}}, {{bespokeHeight}}, {{isTimeFormOnly}})`,
	ButtonImplSubTmplBasicFieldEnumString: `
		EnumTypeStringToForm("{{FieldName}}", instanceWithInferedType.{{FieldName}}, instanceWithInferedType, probe.formStage, formGroup)`,
	ButtonImplSubTmplBasicFieldEnumInt: `
		EnumTypeIntToForm("{{FieldName}}", instanceWithInferedType.{{FieldName}}, instanceWithInferedType, probe.formStage, formGroup)`,
	ButtonImplSubTmplPointerField: `
		AssociationFieldToForm("{{FieldName}}", instanceWithInferedType.{{FieldName}}, formGroup, probe)`,
	ButtonImplSubTmplSliceOfPointersField: `
		AssociationSliceToForm("{{FieldName}}", instanceWithInferedType, &instanceWithInferedType.{{FieldName}}, formGroup, probe)`,
	ButtonImplSubTmplInterfaceField: `
		InterfaceFieldToForm("{{FieldName}}", instanceWithInferedType.{{FieldName}}, __gong__getCandidates_{{InterfaceName}}, "{{InterfaceName}}", formGroup, probe)`,
	ButtonImplSubTmplSliceOfInterfacesField: `
		InterfaceSliceToForm("{{FieldName}}", instanceWithInferedType, &instanceWithInferedType.{{FieldName}}, __gong__getCandidates_{{InterfaceName}}, "{{InterfaceName}}", formGroup, probe)`,
	ButtonImplSubTmplSliceOfPointersReversePointer: `
		AssociationReverseSliceToForm(
			"{{AssocStructName}}",
			"{{FieldName}}",
			instanceWithInferedType,
			formGroup,
			probe,
			func(owner *models.{{AssocStructName}}) []*models.{{Structname}} {
				return owner.{{FieldName}}
			})`,
	ButtonImplSubTmplAccordionStart: `
		formGroup.FormDivs = append(formGroup.FormDivs, (&form.FormDiv{
			Name:       "",
			IsAStartAccordionGroup: true,
			AccordionGroupName: "{{AccordionName}}",
		}).Stage(probe.formStage))`,
	ButtonImplSubTmplAccordionEnd: `
		formGroup.FormDivs = append(formGroup.FormDivs, (&form.FormDiv{
			Name:       "",
			IsAEndAccordionGroup:   true,
		}).Stage(probe.formStage))`,
	ButtonImplSubTmplDivider: `
		formDivDivider := (&form.FormDiv{
			Name:       "",
			IsADivider: true,
		}).Stage(probe.formStage)
		formGroup.FormDivs = append(formGroup.FormDivs, formDivDivider)`,
}

func CodeGeneratorFillUpForm(
	modelPkg *models.ModelPkg,
	pkgName string,
	pkgPath string,
	pkgGoPath string) {

	// generate the typescript file
	codeGO := FillUpFormTemplate

	subStructCodes := make(map[FillUpFormInsertionId]string)
	for subStructTemplate := range FillUpFormSubTemplateCode {
		subStructCodes[subStructTemplate] = ""
	}

	// sort gong structs per name (for reproductibility)
	gongStructs := []*models.GongStruct{}
	for _, _struct := range modelPkg.GongStructs {
		gongStructs = append(gongStructs, _struct)
	}
	sort.Slice(gongStructs[:], func(i, j int) bool {
		return gongStructs[i].Name < gongStructs[j].Name
	})

	for _, gongStruct := range gongStructs {

		if !gongStruct.HasNameField() {
			continue
		}

		for subStructTemplate := range FillUpFormSubTemplateCode {

			fieldToFormCode := ""

			for _, field := range gongStruct.Fields {

				var abstractField *models.AbstractField
				switch field := field.(type) {
				case *models.GongBasicField:
					abstractField = &field.AbstractField
				case *models.GongTimeField:
					abstractField = &field.AbstractField
				case *models.PointerToGongStructField:
					abstractField = &field.AbstractField
				case *models.SliceOfPointerToGongStructField:
					abstractField = &field.AbstractField
				case *models.GongInterfaceField:
					abstractField = &field.AbstractField
				}
				if abstractField != nil {
					if abstractField.IsAccordionStart {
						fieldToFormCode += models.Replace1(
							ButtonImplFileFieldFieldSubTemplateCode[ButtonImplSubTmplAccordionStart],
							"{{AccordionName}}", abstractField.AccordionName)
					}
				}

				switch field := field.(type) {
				case *models.GongBasicField:

					switch field.GetBasicKind() {
					case types.String, types.Bool, types.Float64, types.Int, types.Int64:
						if field.GongEnum == nil {
							var isTextArea = "false"
							if field.IsTextArea {
								isTextArea = "true"
							}
							var isBespokeWidth = "false"
							var bespokeWidth int
							if field.IsBespokeWidth {
								isBespokeWidth = "true"
								bespokeWidth = field.BespokeWidth
							}
							var isBespokeHeight = "false"
							var bespokeHeight int
							if field.IsBespokeHeight {
								isBespokeHeight = "true"
								bespokeHeight = field.BespokeHeight
							}
							fieldToFormCode += models.Replace7(
								ButtonImplFileFieldFieldSubTemplateCode[ButtonImplSubTmplBasicField],
								"{{FieldName}}", field.Name,
								"{{isTextArea}}", isTextArea,
								"{{isBespokeWidth}}", isBespokeWidth,
								"{{bespokeWidth}}", fmt.Sprintf("%d", bespokeWidth),
								"{{isBespokeHeight}}", isBespokeHeight,
								"{{bespokeHeight}}", fmt.Sprintf("%d", bespokeHeight),
								"{{isTimeFormOnly}}", "false",
							)
						} else {
							if field.GongEnum.Type == models.Int {
								fieldToFormCode += models.Replace1(
									ButtonImplFileFieldFieldSubTemplateCode[ButtonImplSubTmplBasicFieldEnumInt],
									"{{FieldName}}", field.Name)
							} else {
								fieldToFormCode += models.Replace1(
									ButtonImplFileFieldFieldSubTemplateCode[ButtonImplSubTmplBasicFieldEnumString],
									"{{FieldName}}", field.Name)
							}
						}
					default:
					}
				case *models.GongTimeField:
					fieldToFormCode += models.Replace7(
						ButtonImplFileFieldFieldSubTemplateCode[ButtonImplSubTmplBasicField],
						"{{FieldName}}", field.Name,
						"{{isTextArea}}", "false",
						"{{isBespokeWidth}}", "false",
						"{{bespokeWidth}}", fmt.Sprintf("%d", 0),
						"{{isBespokeHeight}}", "false",
						"{{bespokeHeight}}", fmt.Sprintf("%d", 0),
						"{{isTimeFormOnly}}", fmt.Sprintf("%t", field.TimeFormOnly),
					)

				case *models.PointerToGongStructField:
					fieldToFormCode += models.Replace1(
						ButtonImplFileFieldFieldSubTemplateCode[ButtonImplSubTmplPointerField],
						"{{FieldName}}", field.Name)
				case *models.SliceOfPointerToGongStructField:
					fieldToFormCode += models.Replace1(
						ButtonImplFileFieldFieldSubTemplateCode[ButtonImplSubTmplSliceOfPointersField],
						"{{FieldName}}", field.Name)
				case *models.GongInterfaceField:
					if len(field.ImplementingGongStructs) == 0 {
						if !field.IsSlice {
							fieldToFormCode += fmt.Sprintf(`
		if instanceWithInferedType.%s != nil {
			var __revVal string
			if __inst, ok := models.GongUnwrapInterface(instanceWithInferedType.%s); ok {
				__revVal = __inst.GetName()
			} else if __named, ok := any(instanceWithInferedType.%s).(interface{ GetName() string }); ok {
				__revVal = __named.GetName()
			}
			__div := (&form.FormDiv{Name: "%s"}).Stage(probe.formStage)
			formGroup.FormDivs = append(formGroup.FormDivs, __div)
			__fld := (&form.FormField{
				Name:       "%s",
				Label:      "%s",
				IsDisabled: true,
				FormFieldString: (&form.FormFieldString{
					Name:  "%s",
					Value: __revVal,
				}).Stage(probe.formStage),
			}).Stage(probe.formStage)
			__div.FormFields = append(__div.FormFields, __fld)
		}`, field.Name, field.Name, field.Name, field.Name, field.Name, field.Name, field.Name)
						} else {
							fieldToFormCode += fmt.Sprintf(`
		if len(instanceWithInferedType.%s) > 0 {
			var __revNames []string
			for _, __raw := range instanceWithInferedType.%s {
				if __inst, ok := models.GongUnwrapInterface(__raw); ok {
					__revNames = append(__revNames, __inst.GetName())
				} else if __raw != nil {
					if __named, ok := any(__raw).(interface{ GetName() string }); ok {
						__revNames = append(__revNames, __named.GetName())
					}
				}
			}
			if len(__revNames) > 0 {
				__div := (&form.FormDiv{Name: "%s"}).Stage(probe.formStage)
				formGroup.FormDivs = append(formGroup.FormDivs, __div)
				__fld := (&form.FormField{
					Name:       "%s",
					Label:      "%s",
					IsDisabled: true,
					FormFieldString: (&form.FormFieldString{
						Name:  "%s",
						Value: strings.Join(__revNames, ", "),
					}).Stage(probe.formStage),
				}).Stage(probe.formStage)
				__div.FormFields = append(__div.FormFields, __fld)
			}
		}`, field.Name, field.Name, field.Name, field.Name, field.Name, field.Name)
						}
					} else if !field.IsSlice {
						fieldToFormCode += models.Replace2(
							ButtonImplFileFieldFieldSubTemplateCode[ButtonImplSubTmplInterfaceField],
							"{{FieldName}}", field.Name,
							"{{InterfaceName}}", field.InterfaceName)
					} else {
						fieldToFormCode += models.Replace2(
							ButtonImplFileFieldFieldSubTemplateCode[ButtonImplSubTmplSliceOfInterfacesField],
							"{{FieldName}}", field.Name,
							"{{InterfaceName}}", field.InterfaceName)
					}
				default:
				}

				if abstractField != nil {
					if abstractField.IsAccordionEnd {
						fieldToFormCode += ButtonImplFileFieldFieldSubTemplateCode[ButtonImplSubTmplAccordionEnd]
					}
				}

			}

			fieldToFormCode += ButtonImplFileFieldFieldSubTemplateCode[ButtonImplSubTmplDivider]

			//
			// Parse all fields from other structs that points to this struct
			//
			for _, __struct := range gongStructs {
				for _, field := range __struct.Fields {
					switch field := field.(type) {
					case *models.SliceOfPointerToGongStructField:

						if field.GongStruct == gongStruct {
							fieldToFormCode += models.Replace2(
								ButtonImplFileFieldFieldSubTemplateCode[ButtonImplSubTmplSliceOfPointersReversePointer],
								"{{AssocStructName}}", __struct.Name,
								"{{FieldName}}", field.GetName())
						}
					}
				}
			}

			fieldToFormCode = models.Replace2(fieldToFormCode,
				"{{structname}}", strings.ToLower(gongStruct.Name),
				"{{Structname}}", gongStruct.Name)

			generatedCodeFromSubTemplate := models.Replace3(FillUpFormSubTemplateCode[subStructTemplate],
				"{{structname}}", strings.ToLower(gongStruct.Name),
				"{{Structname}}", gongStruct.Name,
				"{{fieldToFormCode}}", fieldToFormCode)

			subStructCodes[subStructTemplate] += generatedCodeFromSubTemplate
		}

	}

	// substitutes {{<<insertionPerStructId points>>}} stuff with generated code
	for insertionPerStructId := range FillUpFormInsertionNb {
		toReplace := "{{" + string(rune(insertionPerStructId)) + "}}"
		codeGO = strings.ReplaceAll(codeGO, toReplace, subStructCodes[insertionPerStructId])
	}

	// Generate __gong__getCandidates_<InterfaceName> helpers for distinct GongInterfaceFields
	interfaceImpls := make(map[string][]*models.GongStruct)
	for _, gongStruct := range gongStructs {
		if !gongStruct.HasNameField() {
			continue
		}
		for _, field := range gongStruct.Fields {
			if gif, ok := field.(*models.GongInterfaceField); ok && len(gif.ImplementingGongStructs) > 0 {
				interfaceImpls[gif.InterfaceName] = gif.ImplementingGongStructs
			}
		}
	}
	var ifaceNames []string
	for ifaceName := range interfaceImpls {
		ifaceNames = append(ifaceNames, ifaceName)
	}
	sort.Strings(ifaceNames)

	var candidateHelpers strings.Builder
	for _, ifaceName := range ifaceNames {
		candidateHelpers.WriteString(fmt.Sprintf("\nfunc __gong__getCandidates_%s(stage *models.Stage) (res []models.%s) {", ifaceName, ifaceName))
		for _, impl := range interfaceImpls[ifaceName] {
			candidateHelpers.WriteString(fmt.Sprintf("\n\tfor _, inst := range stage.GetInstancesByOrder[*models.%s]() {\n\t\tres = append(res, inst)\n\t}", impl.Name))
		}
		candidateHelpers.WriteString("\n\treturn\n}\n")
	}

	caserEnglish := cases.Title(language.English)
	codeGO = models.Replace6(codeGO,
		"{{PkgName}}", pkgName,
		"{{TitlePkgName}}", caserEnglish.String(pkgName),
		"{{pkgname}}", strings.ToLower(pkgName),
		"	 | ", "	", // for the replacement of the of the first bar in the Gongstruct Type def
		"{{PkgPathRoot}}", strings.ReplaceAll(pkgGoPath, "/models", ""),
		"{{InterfaceCandidateHelpers}}", candidateHelpers.String(),
	)

	file, err := os.Create(filepath.Join(pkgPath, "probe/fill_up_form.go"))
	if err != nil {
		log.Panic(err)
	}
	defer file.Close()
	fmt.Fprint(file, codeGO)

}
