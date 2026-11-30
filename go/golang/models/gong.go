package models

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

// insertion points are places where the code is
// generated per gong struct
type ModelGongStructInsertionId int

const (
	ModelGongStructInsertionStageFunctions ModelGongStructInsertionId = iota
	ModelGongStructInsertionArrayDefintion
	ModelGongStructInsertionArrayInitialisation
	ModelGongStructInsertionArrayReset
	ModelGongStructInsertionComputeNbInstances

	ModelGongStructInsertionGenericGetReverseFields
	ModelGongStructInsertionGenericGetFieldsFromPointer
	ModelGongStructInsertionGenericGetFieldsHeadersMethod
	ModelGongStructInsertionGenericGetFieldValues
	ModelGongStructInsertionGenericGetFieldValuesFromPointer

	ModelGongStructInsertionGenericReversePointerAssociationsMaps
	ModelGongStructInsertionGenericReverseSliceOfPointersAssociationsMaps

	ModelGongStructInsertionGenericNewInstance
	ModelGongStructInsertionGenericPointerToGongstructName
	ModelGongStructInsertionGenericGetSetFunctions
	ModelGongStructInsertionGenericGetMapFunctions
	ModelGongStructInsertionGenericInstancesSetFromPointerTypeFunctions
	ModelGongStructInsertionGenericInstancesSetFromPointerTypeFunctionsReturnType

	ModelGongStructInsertionGenericGetAssociationNameFunctions

	ModelGongStructInsertionGenericGetGongstructName
	ModelGongStructInsertionMapStringReset

	ModelGongOrderFields
	ModelGongOrderMapsInit
	ModelGongOrderSwitchGet
	ModelGongGetInstanceFromOrder

	ModelGongNamedStructsUnmarshallers

	ModelGongNamedStructSortedOrderInstances

	ModelGongStructResetHard
	ModelGongStructInsertionClearReferences
	ModelGongStructInsertionCompactOrders

	ModelGongStructInsertionStageOps
	ModelGongStructInsertionUnwrapInterface

	ModelGongStructInsertionsNb
)

var ModelGongStructSubTemplateCode map[ModelGongStructInsertionId]string = // new line
map[ModelGongStructInsertionId]string{
	ModelGongStructInsertionGenericGetReverseFields: `
func (*{{Structname}}) GongGetReverseFields() []GongReverseField {
	return []GongReverseField{ {{ListOfReverseFields}}
	}
}
`,

	ModelGongStructInsertionGenericGetFieldsHeadersMethod: `
func ({{structname}} *{{Structname}}) GongGetFieldHeaders() (res []GongFieldHeader) {
	// insertion point for list of field headers{{ListOfFieldHeaders}}
	return
}
`,

	ModelGongStructInsertionGenericGetFieldsFromPointer: `
	case *{{Structname}}:{{ListOfFieldHeaders}}`,

	ModelGongStructInsertionGenericGetFieldValues: `
	case {{Structname}}:
		switch fieldName {
		// string value of fields{{StringValueOfFields}}
		}`,

	ModelGongStructInsertionGenericGetFieldValuesFromPointer: `
func ({{structname}} *{{Structname}}) GongGetFieldValue(fieldName string, stage *Stage) (res GongFieldValue) {
	switch fieldName {
	// string value of fields{{StringValueOfFields}}
	}
	return
}
`,

	ModelGongStructInsertionGenericGetGongstructName: `
func ({{structname}} *{{Structname}}) GongGetGongstructName() string {
	return "{{Structname}}"
}
`,
	ModelGongStructInsertionMapStringReset: `
	__gong__rebuildMapString(stage.{{Structname}}s, &stage.{{Structname}}s_mapString)
`,

	ModelGongStructInsertionStageFunctions: `
// Stage puts {{structname}} to the model stage
func ({{structname}} *{{Structname}}) Stage(stage *Stage) *{{Structname}} {
	__gong__stage(stage.{{Structname}}s, stage.{{Structname}}_stagedOrder, stage.{{Structname}}_orderStaged, &stage.{{Structname}}Order, stage.{{Structname}}s_mapString, {{structname}}, {{structname}}.Name)
	return {{structname}}
}

// StagePreserveOrder puts {{structname}} to the model stage, and if the astrtuct
// was not staged before:
//
// - force the order if the order is equal or greater than the stage.{{Structname}}Order
// - update stage.{{Structname}}Order accordingly
func ({{structname}} *{{Structname}}) StagePreserveOrder(stage *Stage, order uint) {
	__gong__stagePreserveOrder(stage.{{Structname}}s, stage.{{Structname}}_stagedOrder, stage.{{Structname}}_orderStaged, &stage.{{Structname}}Order, stage.{{Structname}}s_mapString, {{structname}}, order, {{structname}}.Name)
}

// Unstage removes {{structname}} off the model stage
func ({{structname}} *{{Structname}}) Unstage(stage *Stage) *{{Structname}} {
	__gong__unstage(stage.{{Structname}}s, stage.{{Structname}}s_mapString, {{structname}}, {{structname}}.Name)
	return {{structname}}
}

// UnstageVoid removes {{structname}} off the model stage
func ({{structname}} *{{Structname}}) UnstageVoid(stage *Stage) {
	{{structname}}.Unstage(stage)
}

func ({{structname}} *{{Structname}}) StageVoid(stage *Stage) {
	{{structname}}.Stage(stage)
}

// for satisfaction of GongStruct interface
func ({{structname}} *{{Structname}}) GetName() (res string) {
	if {{structname}} == nil {
		return ""
	}
	return {{structname}}.Name
}

// for satisfaction of GongStruct interface
func ({{structname}} *{{Structname}}) SetName(name string) {
	{{structname}}.Name = name
}
`,

	ModelGongStructInsertionArrayDefintion: `
	{{Structname}}s                map[*{{Structname}}]struct{}
	{{Structname}}s_instance       map[*{{Structname}}]*{{Structname}}
	{{Structname}}s_mapString      map[string]*{{Structname}}
	{{Structname}}Order            uint
	{{Structname}}_stagedOrder     map[*{{Structname}}]uint
	{{Structname}}_orderStaged     map[uint]*{{Structname}}
	{{Structname}}s_reference      map[*{{Structname}}]*{{Structname}}
	{{Structname}}s_referenceOrder map[*{{Structname}}]uint

	// insertion point for slice of pointers maps{{SliceOfPointersReverseMaps}}
	OnAfter{{Structname}}CreateCallback GongOnAfterCreateInterface[{{Structname}}]
	OnAfter{{Structname}}UpdateCallback GongOnAfterUpdateInterface[{{Structname}}]
	OnAfter{{Structname}}DeleteCallback GongOnAfterDeleteInterface[{{Structname}}]
`,

	ModelGongStructInsertionArrayInitialisation: `
		{{Structname}}s:           make(map[*{{Structname}}]struct{}),
		{{Structname}}s_mapString: make(map[string]*{{Structname}}),
`,

	ModelGongStructInsertionArrayReset: `
	__gong__resetStageType(&stage.{{Structname}}s, &stage.{{Structname}}s_mapString, &stage.{{Structname}}_stagedOrder, &stage.{{Structname}}Order)
`,

	ModelGongStructInsertionComputeNbInstances: `
	stage.Map_GongStructName_InstancesNb["{{Structname}}"] = len(stage.{{Structname}}s)`,

	ModelGongStructInsertionGenericReversePointerAssociationsMaps: `
	// reverse maps of direct associations of {{Structname}}
	case {{Structname}}:
		switch fieldname {
		// insertion point for per direct association field{{fieldReversePointerAssociationMapCode}}
		}`,

	ModelGongStructInsertionGenericReverseSliceOfPointersAssociationsMaps: `
	// reverse maps of direct associations of {{Structname}}
	case {{Structname}}:
		switch fieldname {
		// insertion point for per direct association field{{fieldReverseSliceOfPointersAssociationMapCode}}
		}`,

	ModelGongStructInsertionGenericNewInstance: ``,

	ModelGongStructInsertionGenericPointerToGongstructName: ``,

	ModelGongStructInsertionGenericGetSetFunctions: `
	case map[*{{Structname}}]any:
		return any(&stage.{{Structname}}s).(*Type)`,

	ModelGongStructInsertionGenericGetMapFunctions: ``,

	ModelGongStructInsertionGenericInstancesSetFromPointerTypeFunctions: ``,

	ModelGongStructInsertionGenericGetAssociationNameFunctions: `
func ({{Structname}}) GongGetAssociationName() any {
	return &{{Structname}}{{{associationFieldInitialization}}
	}
}
`,

	ModelGongOrderFields: ``,

	ModelGongOrderMapsInit: `
		{{Structname}}_stagedOrder: make(map[*{{Structname}}]uint),
		{{Structname}}_orderStaged: make(map[uint]*{{Structname}}),
		{{Structname}}s_reference:  make(map[*{{Structname}}]*{{Structname}}),
`,
	ModelGongOrderSwitchGet: "",

	ModelGongGetInstanceFromOrder: ``,

	ModelGongNamedStructsUnmarshallers: `
			"{{Structname}}": &{{Structname}}Unmarshaller{},
`,

	ModelGongNamedStructSortedOrderInstances: ``,

	ModelGongStructResetHard: `
	stage.{{Structname}}Order = __gong__recomputeOrder(stage, stage.{{Structname}}_stagedOrder)
`,
	ModelGongStructInsertionClearReferences: `
	__gong__clearReferences(&stage.{{Structname}}s_reference, &stage.{{Structname}}s_instance, &stage.{{Structname}}s_referenceOrder)
`,
	ModelGongStructInsertionCompactOrders: `
	__gong__compactStructOrders(stage, stage.{{Structname}}s, stage.{{Structname}}_stagedOrder, stage.{{Structname}}_orderStaged, &stage.{{Structname}}Order, "{{DirMainPkgAlias}}", "{{Structname}}", keepExportIdents)
`,
	ModelGongStructInsertionStageOps: `
func (*{{Structname}}) GongGetInstancesByOrder(stage *Stage) any {
	return __gong__getStructInstancesByOrder(stage.{{Structname}}s, stage.{{Structname}}_stagedOrder)
}

func (*{{Structname}}) GongGetInstanceFromOrder(stage *Stage, order uint) any {
	return stage.{{Structname}}_orderStaged[order]
}

func (*{{Structname}}) GongGetInstancesMapByName(stage *Stage) any {
	return stage.{{Structname}}s_mapString
}

func (*{{Structname}}) GongGetInstancesSet(stage *Stage) any {
	return &stage.{{Structname}}s
}

func (*{{Structname}}) GongNewInstance() any {
	return new({{Structname}})
}
`,
	ModelGongStructInsertionUnwrapInterface: `
	case *{{Structname}}:
		if inst == nil {
			return nil, false
		}
		return inst, true`,
}

// Sub sub Templates identifiers per gong field
//
// For each gongstruct, a code snippet will be generated from each sub template
type GongFilePerStructSubTemplateId int

const (
	GongFileFieldSubTmplStringFieldName GongFilePerStructSubTemplateId = iota
	GongFileFieldSubTmplReverseField

	GongFileFieldSubTmplStringHeaderFieldBool
	GongFileFieldSubTmplStringHeaderFieldInt
	GongFileFieldSubTmplStringHeaderFieldDate
	GongFileFieldSubTmplStringHeaderFieldIntDuration
	GongFileFieldSubTmplStringHeaderFieldEnumString
	GongFileFieldSubTmplStringHeaderFieldEnumInt
	GongFileFieldSubTmplStringHeaderFieldFloat64
	GongFileFieldSubTmplStringHeaderFieldString
	GongFileFieldSubTmplStringHeaderBasicKindField
	GongFileFieldSubTmplStringHeaderPointerField
	GongFileFieldSubTmplStringHeaderSliceOfPointersField

	GongFileFieldSubTmplStringValueBasicFieldBool
	GongFileFieldSubTmplStringValueBasicFieldInt
	GongFileFieldSubTmplStringValueBasicFieldIntDuration
	GongFileFieldSubTmplStringValueBasicFieldEnumString
	GongFileFieldSubTmplStringValueBasicFieldEnumInt
	GongFileFieldSubTmplStringValueBasicFieldFloat64
	GongFileFieldSubTmplStringValueBasicFieldString
	GongFileFieldSubTmplStringValueTimeField
	GongFileFieldSubTmplStringValueTimeFieldBespokeFormat
	GongFileFieldSubTmplStringValuePointerField
	GongFileFieldSubTmplStringValueSliceOfPointersField
	GongFileFieldSubTmplStringValueInterfaceField
	GongFileFieldSubTmplStringValueSliceOfInterfacesField

	GongFileFieldSubTmplAssociationNamePointerField
	GongFileFieldSubTmplAssociationNameSliceOfPointersField

	GongFileFieldSubTmplPointerFieldPointerAssociationMapFunction
	GongFileFieldSubTmplPointerFieldSliceOfPointersAssociationMapFunction

	GongFileSliceOfPointersReverseMap
)

// for each sub template code, there is the sub template code
var GongFileFieldFieldSubTemplateCode map[GongFilePerStructSubTemplateId]string = // declaration of the sub templates
map[GongFilePerStructSubTemplateId]string{
	GongFileFieldSubTmplStringFieldName: `"{{FieldName}}"`,

	GongFileFieldSubTmplReverseField: `
		{
			GongstructName: "{{AssocStructName}}",
			Fieldname: "{{FieldName}}",
		},`,
	GongFileFieldSubTmplStringHeaderFieldInt: `
		{
			Name:               "{{FieldName}}",
			GongFieldValueType: GongFieldValueTypeInt,
		},`,
	GongFileFieldSubTmplStringHeaderFieldDate: `
		{
			Name:               "{{FieldName}}",
			GongFieldValueType: GongFieldValueTypeDate,
		},`,
	GongFileFieldSubTmplStringHeaderFieldIntDuration: `
		{
			Name:               "{{FieldName}}",
			GongFieldValueType: GongFieldValueTypeIntDuration,
		},`,
	GongFileFieldSubTmplStringHeaderFieldBool: `
		{
			Name:               "{{FieldName}}",
			GongFieldValueType: GongFieldValueTypeBool,
		},`,
	GongFileFieldSubTmplStringHeaderFieldFloat64: `
		{
			Name:               "{{FieldName}}",
			GongFieldValueType: GongFieldValueTypeFloat,
		},`,
	GongFileFieldSubTmplStringHeaderFieldString: `
		{
			Name:               "{{FieldName}}",
			GongFieldValueType: GongFieldValueTypeString,
		},`,
	GongFileFieldSubTmplStringHeaderFieldEnumString: `
		{
			Name:                 "{{FieldName}}",
			GongFieldValueType:   GongFieldValueTypeString,
			TargetGongstructName: "{{AssocStructName}}",
		},`,
	GongFileFieldSubTmplStringHeaderFieldEnumInt: `
		{
			Name:                 "{{FieldName}}",
			GongFieldValueType:   GongFieldValueTypeInt,
			TargetGongstructName: "{{AssocStructName}}",
		},`,
	GongFileFieldSubTmplStringHeaderBasicKindField: `
		{
			Name:               "{{FieldName}}",
			GongFieldValueType: GongFieldValueTypeBasicKind,
		},`,
	GongFileFieldSubTmplStringHeaderPointerField: `
		{
			Name:                 "{{FieldName}}",
			GongFieldValueType:   GongFieldValueTypePointer,
			TargetGongstructName: "{{AssocStructName}}",
		},`,
	GongFileFieldSubTmplStringHeaderSliceOfPointersField: `
		{
			Name:                 "{{FieldName}}",
			GongFieldValueType:   GongFieldValueTypeSliceOfPointers,
			TargetGongstructName: "{{AssocStructName}}",
		},`,
	GongFileFieldSubTmplStringValueBasicFieldBool: `
	case "{{FieldName}}":
		res.valueString = fmt.Sprintf("%t", {{structname}}.{{FieldName}})
		res.valueBool = {{structname}}.{{FieldName}}
		res.GongFieldValueType = GongFieldValueTypeBool`,
	GongFileFieldSubTmplStringValueBasicFieldInt: `
	case "{{FieldName}}":
		res.valueString = fmt.Sprintf("%d", {{structname}}.{{FieldName}})
		res.valueInt = {{structname}}.{{FieldName}}
		res.GongFieldValueType = GongFieldValueTypeInt`,
	GongFileFieldSubTmplStringValueBasicFieldIntDuration: `
	case "{{FieldName}}":
		if math.Abs({{structname}}.{{FieldName}}.Hours()) >= 24 {
			days := __gong__abs(int(int({{structname}}.{{FieldName}}.Hours()) / 24))
			months := int(days / 31)
			days = days - months*31

			remainingHours := int({{structname}}.{{FieldName}}.Hours()) % 24
			remainingMinutes := int({{structname}}.{{FieldName}}.Minutes()) % 60
			remainingSeconds := int({{structname}}.{{FieldName}}.Seconds()) % 60

			if {{structname}}.{{FieldName}}.Hours() < 0 {
				res.valueString = "- "
			}

			if months > 0 {
				if months > 1 {
					res.valueString = res.valueString + fmt.Sprintf("%d months", months)
				} else {
					res.valueString = res.valueString + fmt.Sprintf("%d month", months)
				}
			}
			if days > 0 {
				if months != 0 {
					res.valueString = res.valueString + ", "
				}
				if days > 1 {
					res.valueString = res.valueString + fmt.Sprintf("%d days", days)
				} else {
					res.valueString = res.valueString + fmt.Sprintf("%d day", days)
				}

			}
			if remainingHours != 0 || remainingMinutes != 0 || remainingSeconds != 0 {
				if days != 0 || (days == 0 && months != 0) {
					res.valueString = res.valueString + ", "
				}
				res.valueString = res.valueString + fmt.Sprintf("%d hours, %d minutes, %d seconds\n", remainingHours, remainingMinutes, remainingSeconds)
			}
		} else {
			res.valueString = fmt.Sprintf("%s\n", {{structname}}.{{FieldName}}.String())
		}`,
	GongFileFieldSubTmplStringValueBasicFieldEnumString: `
	case "{{FieldName}}":
		enum := {{structname}}.{{FieldName}}
		res.valueString = enum.ToCodeString()`,
	GongFileFieldSubTmplStringValueBasicFieldEnumInt: `
	case "{{FieldName}}":
		enum := {{structname}}.{{FieldName}}
		res.valueString = enum.ToCodeString()`,
	GongFileFieldSubTmplStringValueBasicFieldFloat64: `
	case "{{FieldName}}":
		res.valueString = fmt.Sprintf("%f", {{structname}}.{{FieldName}})
		res.valueFloat = {{structname}}.{{FieldName}}
		res.GongFieldValueType = GongFieldValueTypeFloat`,
	GongFileFieldSubTmplStringValueBasicFieldString: `
	case "{{FieldName}}":
		res.valueString = {{structname}}.{{FieldName}}`,
	GongFileFieldSubTmplStringValueTimeField: `
	case "{{FieldName}}":
		res.valueString = {{structname}}.{{FieldName}}.String()`,
	GongFileFieldSubTmplStringValueTimeFieldBespokeFormat: `
	case "{{FieldName}}":
		res.valueString = {{structname}}.{{FieldName}}.Format("{{TimeFormat}}")`,
	GongFileFieldSubTmplStringValuePointerField: `
	case "{{FieldName}}":
		res.GongFieldValueType = GongFieldValueTypePointer
		if {{structname}}.{{FieldName}} != nil {
			res.valueString = {{structname}}.{{FieldName}}.Name
			res.ids = {{structname}}.{{FieldName}}.GongGetUUID(stage)
		}`,
	GongFileFieldSubTmplStringValueSliceOfPointersField: `
	case "{{FieldName}}":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		for idx, __instance__ := range {{structname}}.{{FieldName}} {
			if idx > 0 {
				res.valueString += "\n"
				res.ids += ";"
			}
			res.valueString += __instance__.Name
			res.ids += __instance__.GongGetUUID(stage)
		}`,
	GongFileFieldSubTmplStringValueInterfaceField: `
	case "{{FieldName}}":
		res.GongFieldValueType = GongFieldValueTypePointer
		if __inst__, ok := GongUnwrapInterface({{structname}}.{{FieldName}}); ok {
			res.valueString = __inst__.GetName()
			res.ids = __inst__.GongGetUUID(stage)
		} else if {{structname}}.{{FieldName}} != nil {
			if __named__, ok := any({{structname}}.{{FieldName}}).(interface{ GetName() string }); ok {
				res.valueString = __named__.GetName()
			}
		}`,
	GongFileFieldSubTmplStringValueSliceOfInterfacesField: `
	case "{{FieldName}}":
		res.GongFieldValueType = GongFieldValueTypeSliceOfPointers
		__idx__ := 0
		for _, __raw__ := range {{structname}}.{{FieldName}} {
			if __inst__, ok := GongUnwrapInterface(__raw__); ok {
				if __idx__ > 0 {
					res.valueString += "\n"
					res.ids += ";"
				}
				res.valueString += __inst__.GetName()
				res.ids += __inst__.GongGetUUID(stage)
				__idx__++
			} else if __raw__ != nil {
				if __named__, ok := any(__raw__).(interface{ GetName() string }); ok {
					if __idx__ > 0 {
						res.valueString += "\n"
					}
					res.valueString += __named__.GetName()
					__idx__++
				}
			}
		}`,

	GongFileFieldSubTmplAssociationNamePointerField: `
			{{FieldName}}: &{{AssocStructName}}{Name: "{{FieldName}}"},`,

	GongFileFieldSubTmplAssociationNameSliceOfPointersField: `
			{{FieldName}}: []*{{AssocStructName}}{{Name: "{{FieldName}}"}},`,

	GongFileFieldSubTmplPointerFieldPointerAssociationMapFunction: `
		case "{{FieldName}}":
			res := make(map[*{{AssocStructName}}][]*{{Structname}})
			for {{structname}} := range stage.{{Structname}}s {
				if {{structname}}.{{FieldName}} != nil {
					{{assocstructname}}_ := {{structname}}.{{FieldName}}
					var {{structname}}s []*{{Structname}}
					_, ok := res[{{assocstructname}}_]
					if ok {
						{{structname}}s = res[{{assocstructname}}_]
					} else {
						{{structname}}s = make([]*{{Structname}}, 0)
					}
					{{structname}}s = append({{structname}}s, {{structname}})
					res[{{assocstructname}}_] = {{structname}}s
				}
			}
			return any(res).(map[*End][]*Start)`,

	GongFileSliceOfPointersReverseMap: `
	{{Structname}}_{{FieldName}}_reverseMap map[*{{AssocStructName}}]*{{Structname}}
`,

	GongFileFieldSubTmplPointerFieldSliceOfPointersAssociationMapFunction: `
		case "{{FieldName}}":
			res := make(map[*{{AssocStructName}}][]*{{Structname}})
			for {{structname}} := range stage.{{Structname}}s {
				for _, {{assocstructname}}_ := range {{structname}}.{{FieldName}} {
					res[{{assocstructname}}_] = append(res[{{assocstructname}}_], {{structname}})
				}
			}
			return any(res).(map[*End][]*Start)`,
}

func CodeGeneratorModelGong(
	modelPkg *models.ModelPkg,
	pkgName string,
	pkgPath string,
) {
	// generate the typescript file
	codeGO := ModelGongFileTemplate

	subStructCodes := make(map[ModelGongStructInsertionId]string)
	for subStructTemplate := range ModelGongStructSubTemplateCode {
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

		for subStructTemplate := range ModelGongStructSubTemplateCode {

			// replace {{ValuesInitialization}}
			fieldNames := `
		res = []string{`
			fieldHeaders := `
	res = []GongFieldHeader{`
			reverseFields := ``
			fieldStringValues := ``
			fieldReversePointerAssociationMapCode := ``
			fieldReverseSliceOfPointersAssociationMapCode := ``
			associationFieldInitialization := ``
			sliceOfPointersReverseMapStorageCode := ``

			for idx, field := range gongStruct.Fields {

				fieldName := field.GetName()
				fieldNameForReverseMapField := fieldName

				// in case of a field within an anonymous struct, one needs
				// to strip the prefix
				fieldNameSplitted := strings.Split(fieldName, ".")
				isWithinAnonymousStruct := len(fieldNameSplitted) > 1
				if isWithinAnonymousStruct {
					fieldNameForReverseMapField = fieldNameSplitted[0] + "_" + fieldNameSplitted[1]
				}

				switch field := field.(type) {
				case *models.GongBasicField:

					switch field.GetBasicKind() {
					case types.String:
						if field.GongEnum == nil {
							fieldStringValues += models.Replace1(
								GongFileFieldFieldSubTemplateCode[GongFileFieldSubTmplStringValueBasicFieldString],
								"{{FieldName}}", field.Name)
							fieldHeaders += models.Replace1(
								GongFileFieldFieldSubTemplateCode[GongFileFieldSubTmplStringHeaderFieldString],
								"{{FieldName}}", field.GetName())
						} else {
							fieldStringValues += models.Replace1(
								GongFileFieldFieldSubTemplateCode[GongFileFieldSubTmplStringValueBasicFieldEnumString],
								"{{FieldName}}", field.Name)
							fieldHeaders += models.Replace2(
								GongFileFieldFieldSubTemplateCode[GongFileFieldSubTmplStringHeaderFieldEnumString],
								"{{AssocStructName}}", field.GongEnum.GetName(),
								"{{FieldName}}", field.GetName(),
							)
						}
					case types.Bool:
						fieldStringValues += models.Replace1(
							GongFileFieldFieldSubTemplateCode[GongFileFieldSubTmplStringValueBasicFieldBool],
							"{{FieldName}}", field.Name)
						fieldHeaders += models.Replace1(
							GongFileFieldFieldSubTemplateCode[GongFileFieldSubTmplStringHeaderFieldBool],
							"{{FieldName}}", field.GetName())
					case types.Float64:
						fieldStringValues += models.Replace1(
							GongFileFieldFieldSubTemplateCode[GongFileFieldSubTmplStringValueBasicFieldFloat64],
							"{{FieldName}}", field.Name)
						fieldHeaders += models.Replace1(
							GongFileFieldFieldSubTemplateCode[GongFileFieldSubTmplStringHeaderFieldFloat64],
							"{{FieldName}}", field.GetName())
					case types.Int, types.Int64:
						if field.DeclaredType == "time.Duration" {
							fieldStringValues += models.Replace1(
								GongFileFieldFieldSubTemplateCode[GongFileFieldSubTmplStringValueBasicFieldIntDuration],
								"{{FieldName}}", field.Name)
							fieldHeaders += models.Replace1(
								GongFileFieldFieldSubTemplateCode[GongFileFieldSubTmplStringHeaderFieldIntDuration],
								"{{FieldName}}", field.GetName())
							break
						}
						if field.GongEnum == nil {
							fieldStringValues += models.Replace1(
								GongFileFieldFieldSubTemplateCode[GongFileFieldSubTmplStringValueBasicFieldInt],
								"{{FieldName}}", field.Name)
							fieldHeaders += models.Replace1(
								GongFileFieldFieldSubTemplateCode[GongFileFieldSubTmplStringHeaderFieldInt],
								"{{FieldName}}", field.GetName())
							break
						}
						fieldStringValues += models.Replace1(
							GongFileFieldFieldSubTemplateCode[GongFileFieldSubTmplStringValueBasicFieldEnumInt],
							"{{FieldName}}", field.Name)
						fieldHeaders += models.Replace2(
							GongFileFieldFieldSubTemplateCode[GongFileFieldSubTmplStringHeaderFieldEnumInt],
							"{{AssocStructName}}", field.GongEnum.GetName(),
							"{{FieldName}}", field.GetName(),
						)
					default:
						fieldHeaders += models.Replace1(
							GongFileFieldFieldSubTemplateCode[GongFileFieldSubTmplStringHeaderBasicKindField],
							"{{FieldName}}", field.GetName())
					}

				case *models.GongTimeField:
					if field.BespokeTimeFormat == "" {
						fieldStringValues += models.Replace1(
							GongFileFieldFieldSubTemplateCode[GongFileFieldSubTmplStringValueTimeField],
							"{{FieldName}}", field.Name)
					} else {
						fieldStringValues += models.Replace2(
							GongFileFieldFieldSubTemplateCode[GongFileFieldSubTmplStringValueTimeFieldBespokeFormat],
							"{{FieldName}}", field.Name,
							"{{TimeFormat}}", field.BespokeTimeFormat,
						)
					}
					fieldHeaders += models.Replace1(
						GongFileFieldFieldSubTemplateCode[GongFileFieldSubTmplStringHeaderFieldDate],
						"{{FieldName}}", field.GetName())
				case *models.PointerToGongStructField:
					fieldStringValues += models.Replace1(
						GongFileFieldFieldSubTemplateCode[GongFileFieldSubTmplStringValuePointerField],
						"{{FieldName}}", field.Name)
					fieldReversePointerAssociationMapCode += models.Replace3(
						GongFileFieldFieldSubTemplateCode[GongFileFieldSubTmplPointerFieldPointerAssociationMapFunction],
						"{{FieldName}}", field.Name,
						"{{AssocStructName}}", field.GongStruct.Name,
						"{{assocstructname}}", strings.ToLower(field.GongStruct.Name))

					if !isWithinAnonymousStruct {
						associationFieldInitialization += models.Replace3(
							GongFileFieldFieldSubTemplateCode[GongFileFieldSubTmplAssociationNamePointerField],
							"{{FieldName}}", field.Name,
							"{{AssocStructName}}", field.GongStruct.Name,
							"{{assocstructname}}", strings.ToLower(field.GongStruct.Name))
					}
					fieldHeaders += models.Replace2(
						GongFileFieldFieldSubTemplateCode[GongFileFieldSubTmplStringHeaderPointerField],
						"{{AssocStructName}}", field.GongStruct.Name,
						"{{FieldName}}", field.GetName())
				case *models.SliceOfPointerToGongStructField:
					fieldStringValues += models.Replace1(
						GongFileFieldFieldSubTemplateCode[GongFileFieldSubTmplStringValueSliceOfPointersField],
						"{{FieldName}}", field.Name)
					fieldReverseSliceOfPointersAssociationMapCode += models.Replace3(
						GongFileFieldFieldSubTemplateCode[GongFileFieldSubTmplPointerFieldSliceOfPointersAssociationMapFunction],
						"{{FieldName}}", field.Name,
						"{{AssocStructName}}", field.GongStruct.Name,
						"{{assocstructname}}", strings.ToLower(field.GongStruct.Name))

					sliceOfPointersReverseMapStorageCode += models.Replace3(
						GongFileFieldFieldSubTemplateCode[GongFileSliceOfPointersReverseMap],
						"{{FieldName}}", fieldNameForReverseMapField,
						"{{AssocStructName}}", field.GongStruct.Name,
						"{{assocstructname}}", strings.ToLower(field.GongStruct.Name))

					if !isWithinAnonymousStruct {
						associationFieldInitialization += models.Replace3(
							GongFileFieldFieldSubTemplateCode[GongFileFieldSubTmplAssociationNameSliceOfPointersField],
							"{{FieldName}}", field.Name,
							"{{AssocStructName}}", field.GongStruct.Name,
							"{{assocstructname}}", strings.ToLower(field.GongStruct.Name))
					}
					fieldHeaders += models.Replace2(
						GongFileFieldFieldSubTemplateCode[GongFileFieldSubTmplStringHeaderSliceOfPointersField],
						"{{AssocStructName}}", field.GongStruct.Name,
						"{{FieldName}}", field.GetName())
				case *models.GongInterfaceField:
					if !field.IsSlice {
						fieldStringValues += models.Replace1(
							GongFileFieldFieldSubTemplateCode[GongFileFieldSubTmplStringValueInterfaceField],
							"{{FieldName}}", field.Name)
						fieldHeaders += models.Replace2(
							GongFileFieldFieldSubTemplateCode[GongFileFieldSubTmplStringHeaderPointerField],
							"{{AssocStructName}}", field.InterfaceName,
							"{{FieldName}}", field.GetName())
					} else {
						fieldStringValues += models.Replace1(
							GongFileFieldFieldSubTemplateCode[GongFileFieldSubTmplStringValueSliceOfInterfacesField],
							"{{FieldName}}", field.Name)
						fieldHeaders += models.Replace2(
							GongFileFieldFieldSubTemplateCode[GongFileFieldSubTmplStringHeaderSliceOfPointersField],
							"{{AssocStructName}}", field.InterfaceName,
							"{{FieldName}}", field.GetName())
					}
				default:
				}

				if idx > 0 {
					fieldNames += ", "
				}
				fieldNames += models.Replace1(
					GongFileFieldFieldSubTemplateCode[GongFileFieldSubTmplStringFieldName],
					"{{FieldName}}", field.GetName())
			}

			//
			// Parse all fields from other structs that points to this struct
			//
			for _, __struct := range gongStructs {
				for _, field := range __struct.Fields {
					switch field := field.(type) {
					case *models.SliceOfPointerToGongStructField:

						if field.GongStruct == gongStruct {
							reverseFields += models.Replace2(
								GongFileFieldFieldSubTemplateCode[GongFileFieldSubTmplReverseField],
								"{{AssocStructName}}", __struct.Name,
								"{{FieldName}}", field.GetName())
						}
					}
				}
			}

			fieldStringValues = models.Replace2(fieldStringValues,
				"{{structname}}", strings.ToLower(gongStruct.Name),
				"{{Structname}}", gongStruct.Name)

			fieldReversePointerAssociationMapCode = models.Replace2(fieldReversePointerAssociationMapCode,
				"{{structname}}", strings.ToLower(gongStruct.Name),
				"{{Structname}}", gongStruct.Name)

			fieldReverseSliceOfPointersAssociationMapCode = models.Replace2(fieldReverseSliceOfPointersAssociationMapCode,
				"{{structname}}", strings.ToLower(gongStruct.Name),
				"{{Structname}}", gongStruct.Name)

			sliceOfPointersReverseMapStorageCode = models.Replace2(sliceOfPointersReverseMapStorageCode,
				"{{structname}}", strings.ToLower(gongStruct.Name),
				"{{Structname}}", gongStruct.Name)

			fieldNames += `}`
			fieldHeaders += `
	}`


			generatedCodeFromSubTemplate := models.Replace10(ModelGongStructSubTemplateCode[subStructTemplate],
				"{{structname}}", strings.ToLower(gongStruct.Name),
				"{{Structname}}", gongStruct.Name,
				"{{ListOfFieldsName}}", fieldNames,
				"{{ListOfFieldHeaders}}", fieldHeaders,
				"{{ListOfReverseFields}}", reverseFields,
				"{{StringValueOfFields}}", fieldStringValues,
				"{{fieldReversePointerAssociationMapCode}}", fieldReversePointerAssociationMapCode,
				"{{SliceOfPointersReverseMaps}}", sliceOfPointersReverseMapStorageCode,
				"{{fieldReverseSliceOfPointersAssociationMapCode}}", fieldReverseSliceOfPointersAssociationMapCode,
				"{{associationFieldInitialization}}", associationFieldInitialization,
			)

			subStructCodes[subStructTemplate] += generatedCodeFromSubTemplate
		}
	}

	// substitutes {{<<insertionPerStructId points>>}} stuff with generated code
	for insertionPerStructId := range ModelGongStructInsertionsNb {
		toReplace := "{{" + string(rune(insertionPerStructId)) + "}}"
		codeGO = strings.ReplaceAll(codeGO, toReplace, subStructCodes[insertionPerStructId])
	}

	caserEnglish := cases.Title(language.English)
	returnType := "*map[Type]struct{}" // to solve the issue of empty model
	_ = returnType
	if len(modelPkg.GongStructs) == 0 {
		returnType = "any"
	}
	var pkgPathRoot string
	if before, _, ok := strings.Cut(modelPkg.PkgPath, "/go/models"); ok {
		pkgPathRoot = before + "/go"
	} else {
		pkgPathRoot = strings.ReplaceAll(modelPkg.PkgPath, "/models", "")
	}

	resolved := ResolveSubStages(modelPkg, pkgPath)

	codeGO = models.Replace(codeGO,
		"{{PkgName}}", pkgName,
		"{{TitlePkgName}}", caserEnglish.String(pkgName),
		"{{pkgname}}", strings.ReplaceAll(strings.ToLower(pkgName), "-", "_"),
		"	 | ", "	", // for the replacement of the of the first bar in the Gongstruct Type def,
		"{{mapReturnType}}", returnType,
		"{{PkgPathRoot}}", pkgPathRoot,
		"{{PkgPath}}", modelPkg.PkgPath,
		"{{PkgGoName}}", modelPkg.PkgGoName,
		"{{ExternalImports}}", resolved.ExternalImports,
		"{{SubStageFields}}", resolved.SubStageFields,
		"{{NewSubStageStatements}}", resolved.NewSubStageStatements,
		"{{SubStageCommitStatements}}", resolved.CommitStatements,
		"{{SubStageAfterCommitStatements}}", resolved.AfterCommitStatements,
		"{{SubStageCheckoutStatements}}", resolved.CheckoutStatements,
		"{{SubStageResetStatements}}", resolved.ResetStatements,
		"{{SubStageComputeInstancesNbStatements}}", resolved.ComputeInstancesNbStatements,
		"{{SubStageSquashStatements}}", resolved.SquashStatements,
		"{{SubStageCompactStatements}}", resolved.CompactStatements,
		"{{SyncReverseInterfacesStatements}}", resolved.SyncReverseInterfacesStatements,
		"{{DirMainPkgAlias}}", resolved.DirMainPkgAlias,
	)

	file, err := os.Create(filepath.Join(pkgPath, string(models.GeneratedGongGoFilePath)))
	if err != nil {
		log.Panic(err)
	}
	defer file.Close()
	fmt.Fprint(file, codeGO)
}
