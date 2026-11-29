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

const ModelGongAst2Template = `// generated code - do not edit
package {{PkgGoName}}

import (
	"embed"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	gong_runtime "github.com/fullstack-lang/gong/pkg/runtime"{{ExternalImports}}
)

var (
	_ = errors.New
	_ = os.Stat
	_ = parser.ParseFile
	_ = filepath.Base
	_ = slices.Index[[]int, int]
	_ = strings.Trim
	_ = time.Hour
)

// swagger:ignore
type GONG__ExpressionType = gong_runtime.GONG__ExpressionType

const (
	GONG__STRUCT_INSTANCE      = gong_runtime.GONG__STRUCT_INSTANCE
	GONG__FIELD_OR_CONST_VALUE = gong_runtime.GONG__FIELD_OR_CONST_VALUE
	GONG__FIELD_VALUE          = gong_runtime.GONG__FIELD_VALUE
	GONG__ENUM_CAST_INT        = gong_runtime.GONG__ENUM_CAST_INT
	GONG__ENUM_CAST_STRING     = gong_runtime.GONG__ENUM_CAST_STRING
	GONG__IDENTIFIER_CONST     = gong_runtime.GONG__IDENTIFIER_CONST
)

// ------------------------------------------------------------------------------------------------
// STATIC AST PARSING LOGIC
// ------------------------------------------------------------------------------------------------

// GongModelUnmarshaller abstracts the logic for setting fields on a staged instance
type GongModelUnmarshaller interface {
	// Initialize creates the struct, stages it, and returns the pointer as 'any'
	Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error)

	// UnmarshallField sets a field's value based on the AST expression
	UnmarshallField(stage *Stage, instance GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error
}

type ModelUnmarshaller = GongModelUnmarshaller

// ParseAstDirectory parses the stage file for this model inside dirPath
func (stage *Stage) ParseAstDirectory(dirPath string, preserveOrder bool) error {
	stageFilePath := filepath.Join(dirPath, "{{DirStageFileName}}")
	if _, err := os.Stat(stageFilePath); os.IsNotExist(err) {
		return nil
	}
	inFile, fset, err := gong_runtime.ParseAstFile(stageFilePath)
	if err != nil {
		return err
	}
	return stage.ParseAstFileFromAst(inFile, fset, preserveOrder)
}

// ParseAstDirectoryFiles parses the stage file for this model from an in-memory directory map
func (stage *Stage) ParseAstDirectoryFiles(files map[string][]byte, preserveOrder bool) error {
	raw, ok := files["{{DirStageFileName}}"]
	if !ok {
		return nil
	}
	fset := token.NewFileSet()
	inFile, err := parser.ParseFile(fset, "{{DirStageFileName}}", raw, parser.ParseComments)
	if err != nil {
		return err
	}
	return stage.ParseAstFileFromAst(inFile, fset, preserveOrder)
}

// ParseAstFile Parse pathToFile and stages all instances declared in the file (or directory)
func (stage *Stage) ParseAstFile(pathToFile string, preserveOrder bool) error {
	if gong_runtime.IsDirectoryPath(pathToFile) {
		return stage.ParseAstDirectory(pathToFile, preserveOrder)
	}
	inFile, fset, err := gong_runtime.ParseAstFile(pathToFile)
	if err != nil {
		return err
	}
	return stage.ParseAstFileFromAst(inFile, fset, preserveOrder)
}

// ParseAstEmbeddedFile parses the Go source code from an embedded file
func (stage *Stage) ParseAstEmbeddedFile(directory embed.FS, pathToFile string) error {
	inFile, fset, err := gong_runtime.ParseAstEmbeddedFile(directory, pathToFile, stage.GetName())
	if err != nil {
		return err
	}
	return stage.ParseAstFileFromAst(inFile, fset, false)
}

// ParseAstString parses the Go source code from a string
func (stage *Stage) ParseAstString(blob string, preserveOrder bool) error {
	var inFile *ast.File
	var fset *token.FileSet
	var err error
	if strings.HasPrefix(strings.TrimSpace(blob), "package ") || strings.Contains(blob, "\npackage ") {
		fset = token.NewFileSet()
		inFile, err = parser.ParseFile(fset, "", blob, parser.ParseComments)
		if err != nil {
			return errors.New("Unable to parse " + err.Error())
		}
	} else {
		inFile, fset, err = gong_runtime.ParseAstString(blob)
		if err != nil {
			return err
		}
	}
	return stage.ParseAstFileFromAst(inFile, fset, preserveOrder)
}

// ParseAstFileFromAst traverses the AST and stages instances across stage and its sub-stages
func (stage *Stage) ParseAstFileFromAst(inFile *ast.File, fset *token.FileSet, preserveOrder bool) error {
	gong_runtime.CheckModuleVersion(stage.GetProbeIF(), inFile)

	identifierMap := make(map[string]any)

{{PrepopulateIdentifierMapStatements}}
	aliasToCanonical := make(map[string]string)
	for _, imp := range inFile.Imports {
		p := strings.Trim(imp.Path.Value, "\"` + "`" + `")
		alias := filepath.Base(p)
		if imp.Name != nil {
			alias = imp.Name.Name
		}
		switch p {
{{ImportPathCases}}		}
	}

	ast.Inspect(inFile, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.AssignStmt:
			if len(node.Lhs) < 1 || len(node.Rhs) < 1 {
				return true
			}

			// CASE 1: Initialization ( := )
			if node.Tok == token.DEFINE {
				if ident, ok := node.Lhs[0].(*ast.Ident); ok {
					var pkgAlias string
					var typeName string
					var instanceName string

					ast.Inspect(node.Rhs[0], func(expr ast.Node) bool {
						if compLit, ok := expr.(*ast.CompositeLit); ok {
							if selExpr, ok := compLit.Type.(*ast.SelectorExpr); ok {
								if pkgId, ok := selExpr.X.(*ast.Ident); ok {
									pkgAlias = pkgId.Name
								}
								typeName = selExpr.Sel.Name
								for _, elt := range compLit.Elts {
									if kv, ok := elt.(*ast.KeyValueExpr); ok {
										if k, ok := kv.Key.(*ast.Ident); ok && k.Name == "Name" {
											if v, ok := kv.Value.(*ast.BasicLit); ok {
												instanceName = strings.Trim(v.Value, "\"` + "`" + `")
											}
										}
									}
								}
								return false
							}
						}
						return true
					})

					if canonical, ok := aliasToCanonical[pkgAlias]; ok {
						pkgAlias = canonical
					} else if pkgAlias == "" || pkgAlias == "{{PkgGoName}}" || len(inFile.Imports) == 0 {
						pkgAlias = "{{MainPkgImportAlias}}"
					}

					switch pkgAlias {
{{DefineCases}}					}
				}
				return false
			}

			// CASE 2: Assignment ( = )
			if node.Tok == token.ASSIGN {
				if selExpr, ok := node.Lhs[0].(*ast.SelectorExpr); ok {
					if ident, ok := selExpr.X.(*ast.Ident); ok {
						if instance, exists := identifierMap[ident.Name]; exists {
							fieldName := selExpr.Sel.Name
							rhs := node.Rhs[0]
							switch inst := instance.(type) {
{{AssignCases}}							}
						}
					}
				}
			}
		case *ast.ExprStmt:
			if call, ok := node.X.(*ast.CallExpr); ok {
				if sel, ok := call.Fun.(*ast.SelectorExpr); ok {
					if sel.Sel.Name == "Unstage" {
						if ident, ok := sel.X.(*ast.Ident); ok {
							if instance, ok := identifierMap[ident.Name]; ok {
{{UnstageCases}}							}
						}
					}
					if sel.Sel.Name == "Commit" {
						if ident, ok := sel.X.(*ast.Ident); ok && ident.Name == "stage" {
							if stage.IsInDeltaMode() && stage.GetNavigationMode() != GongNavigationModeNavigating {
								stage.Commit()
							} else {
								stage.ComputeInstancesNb()
								stage.ComputeReferenceAndOrders()
								if stage.OnInitCommitCallback != nil {
									stage.OnInitCommitCallback.BeforeCommit(stage)
								}
								if stage.OnInitCommitFromBackCallback != nil {
									stage.OnInitCommitFromBackCallback.BeforeCommit(stage)
								}
								stage.RunBeforeCommitHooks()
								stage.RunAfterCommitHooks()
							}
						}
					}
				}
			}
		}
		return true
	})

	return nil
}

// --- Generic Helpers for Unmarshallers (delegating to gong_runtime) ---

var GongExtractString = gong_runtime.ExtractString
var GongExtractInt = gong_runtime.ExtractInt
var GongExtractFloat = gong_runtime.ExtractFloat
var GongExtractBool = gong_runtime.ExtractBool
var GongExtractExpr = gong_runtime.ExtractExpr
var GongExtractDate = gong_runtime.ExtractDate

func __gong__extractMiddleUint(input string) (uint, error) {
	return gong_runtime.ExtractMiddleUint(input)
}

func __gong__stageSetInit[P interface {
	SetName(string)
	StageVoid(S)
	StagePreserveOrder(S, uint)
}, S any](instance P, stage S, identifier string, instanceName string, preserveOrder bool) any {
	instance.SetName(instanceName)
	if !preserveOrder {
		instance.StageVoid(stage)
	} else {
		if order, err := __gong__extractMiddleUint(identifier); err != nil {
			log.Println("UnmarshallGongstructStaging: Problem with parsing identifier", identifier)
			instance.StageVoid(stage)
		} else {
			instance.StagePreserveOrder(stage, order)
		}
	}
	return instance
}

func __gong__assignPointer[T any](targetPtr **T, rhs ast.Expr, identifierMap map[string]any) {
	if rIdent, ok := rhs.(*ast.Ident); ok {
		if rIdent.Name == "nil" {
			*targetPtr = nil
			return
		}
		if target, ok := identifierMap[rIdent.Name]; ok {
			if typedTarget, ok := target.(*T); ok {
				*targetPtr = typedTarget
			}
		}
	}
}

func __gong__assignSliceOfPointers[T any](slice *[]*T, rhs ast.Expr, identifierMap map[string]any) {
	if call, ok := rhs.(*ast.CallExpr); ok {
		funcName := ""
		var isSlices bool
		if sel, ok := call.Fun.(*ast.SelectorExpr); ok {
			if ident, ok := sel.X.(*ast.Ident); ok && ident.Name == "slices" {
				isSlices = true
				funcName = sel.Sel.Name
			}
		} else if ident, ok := call.Fun.(*ast.Ident); ok {
			funcName = ident.Name
		}

		if isSlices {
			if funcName == "Delete" && len(call.Args) == 3 {
				start := GongExtractInt(call.Args[1])
				end := GongExtractInt(call.Args[2])
				if end <= len(*slice) {
					*slice = slices.Delete(*slice, start, end)
				}
			} else if funcName == "Insert" && len(call.Args) == 3 {
				index := GongExtractInt(call.Args[1])
				if index <= len(*slice) {
					if rIdent, ok := call.Args[2].(*ast.Ident); ok {
						if target, ok := identifierMap[rIdent.Name]; ok {
							if typedTarget, ok := target.(*T); ok {
								*slice = slices.Insert(*slice, index, typedTarget)
							}
						}
					}
				}
			}
		} else if funcName == "append" && len(call.Args) >= 2 {
			for i := 1; i < len(call.Args); i++ {
				if rIdent, ok := call.Args[i].(*ast.Ident); ok {
					if target, ok := identifierMap[rIdent.Name]; ok {
						if typedTarget, ok := target.(*T); ok {
							*slice = append(*slice, typedTarget)
						}
					}
				}
			}
		}
	}
}

// GongUnmarshallSliceOfPointers handles append, slices.Delete, and slices.Insert for slice fields
func GongUnmarshallSliceOfPointers[T GongstructPtr](
	slice *[]T,
	valueExpr ast.Expr,
	identifierMap map[string]GongstructIF) (err error) {
	return gong_runtime.UnmarshallSliceOfPointers(slice, valueExpr, identifierMap)
}

// GongUnmarshallPointer handles assignment of a single pointer field
func GongUnmarshallPointer[T GongstructPtr](
	ptr *T,
	valueExpr ast.Expr,
	identifierMap map[string]GongstructIF) {
	gong_runtime.UnmarshallPointer(ptr, valueExpr, identifierMap)
}

// GongUnmarshallInterface handles assignment of a scalar interface field without reflect
func GongUnmarshallInterface[T any, M any](
	ptr *T,
	valueExpr ast.Expr,
	identifierMap map[string]M) {
	gong_runtime.UnmarshallPointer(ptr, valueExpr, identifierMap)
}

// GongUnmarshallSliceOfInterfaces handles append, slices.Delete, slices.Insert, and composite literals for slice-of-interface fields
func GongUnmarshallSliceOfInterfaces[T any, M any](
	slice *[]T,
	valueExpr ast.Expr,
	identifierMap map[string]M) (err error) {
	return gong_runtime.UnmarshallSliceOfPointers(slice, valueExpr, identifierMap)
}

// GongUnmarshallEnum handles assignment of enum fields (via SelectorExpr or String fallback)
func GongUnmarshallEnum[T interface{ FromCodeString(string) error }](
	ptr T,
	valueExpr ast.Expr) {
	gong_runtime.UnmarshallEnum(ptr, valueExpr)
}

// GongInitialize initializes a staged instance, sets its name, and stages it
func GongInitialize[P interface {
	GongstructIF
	StagePreserveOrder(stage *Stage, order uint)
}](instance P, stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	instance.SetName(instanceName)
	if !preserveOrder {
		instance.StageVoid(stage)
	} else {
		if newOrder, err := __gong__extractMiddleUint(identifier); err != nil {
			log.Println("UnmarshallGongstructStaging: Problem with parsing identifer", identifier)
			instance.StageVoid(stage)
		} else {
			instance.StagePreserveOrder(stage, newOrder)
		}
	}
	return instance, nil
}

// insertion point per named struct{{` + string(rune(GongAst2Unmarshaller)) + `}}`

type GongAst2GongstructInsertionId int

const (
	GongAst2Unmarshaller GongAst2GongstructInsertionId = iota
	GongAst2GongstructInsertionNb
)

var GongAst2GongstructSubTemplateCode map[GongAst2GongstructInsertionId]string = // new line
map[GongAst2GongstructInsertionId]string{
	GongAst2Unmarshaller: `
type {{Structname}}Unmarshaller struct{}

func (u *{{Structname}}Unmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new({{Structname}}), stage, identifier, instanceName, preserveOrder)
}

func (u *{{Structname}}Unmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*{{Structname}})
	_ = instance
	switch fieldName {
	// insertion point per field{{perFieldCode}}
	}
	return nil
}
`,
}

type GongAst2SubTemplateId int

const (
	GongAst2SubTmplStringField GongAst2SubTemplateId = iota
	GongAst2SubTmplIntField
	GongAst2SubTmplFloatField
	GongAst2SubTmplBoolField
	GongAst2SubTmplDateField
	GongAst2SubTmplDurationField
	GongAst2SubTmplBasicFieldEnumString
	GongAst2SubTmplBasicFieldEnumInt
	GongAst2SubTmplPointerToStruct
	GongAst2SubTmplSliceOfPointers
	GongAst2SubTmplInterface
	GongAst2SubTmplInterfaceLegacy
	GongAst2SubTmplSliceOfInterfaces
	GongAst2SubTmplAnyField
)

var GongAst2FileFieldFieldSubTemplateCode map[GongAst2SubTemplateId]string = // declaration of the sub templates
map[GongAst2SubTemplateId]string{

	GongAst2SubTmplStringField: `
	case "{{FieldName}}":
		instance.{{FieldName}} = GongExtractString(valueExpr)`,
	GongAst2SubTmplDateField: `
	case "{{FieldName}}":
		instance.{{FieldName}} = GongExtractDate(valueExpr)`,
	GongAst2SubTmplDurationField: `
	case "{{FieldName}}":
		instance.{{FieldName}} = time.Duration(GongExtractInt(valueExpr))`,
	GongAst2SubTmplIntField: `
	case "{{FieldName}}":
		instance.{{FieldName}} = GongExtractInt(valueExpr)`,
	GongAst2SubTmplFloatField: `
	case "{{FieldName}}":
		instance.{{FieldName}} = GongExtractFloat(valueExpr)`,
	GongAst2SubTmplBoolField: `
	case "{{FieldName}}":
		instance.{{FieldName}} = GongExtractBool(valueExpr)`,
	GongAst2SubTmplBasicFieldEnumString: `
	case "{{FieldName}}":
		GongUnmarshallEnum(&instance.{{FieldName}}, valueExpr)`,
	GongAst2SubTmplBasicFieldEnumInt: `
	case "{{FieldName}}":
		GongUnmarshallEnum(&instance.{{FieldName}}, valueExpr)`,
	GongAst2SubTmplPointerToStruct: `
	case "{{FieldName}}":
		GongUnmarshallPointer(&instance.{{FieldName}}, valueExpr, identifierMap)`,
	GongAst2SubTmplSliceOfPointers: `
	case "{{FieldName}}":
		GongUnmarshallSliceOfPointers(&instance.{{FieldName}}, valueExpr, identifierMap)`,
	GongAst2SubTmplInterface: `
	case "{{FieldName}}":
		GongUnmarshallInterface(&instance.{{FieldName}}, valueExpr, identifierMap)`,
	GongAst2SubTmplInterfaceLegacy: `
	case "{{LegacyFieldName}}":
		if __id, ok := valueExpr.(*ast.Ident); !ok || __id.Name != "nil" {
			GongUnmarshallInterface(&instance.{{FieldName}}, valueExpr, identifierMap)
		}`,
	GongAst2SubTmplSliceOfInterfaces: `
	case "{{MatchFieldName}}":
		GongUnmarshallSliceOfInterfaces(&instance.{{FieldName}}, valueExpr, identifierMap)`,
	GongAst2SubTmplAnyField: `
	case "{{FieldName}}":
		instance.{{FieldName}} = GongExtractExpr(valueExpr)`,
}

func GongAst2(modelPkg *models.ModelPkg, pkgPath string) {

	codeGO := ModelGongAst2Template

	subStructCodes := make(map[GongAst2GongstructInsertionId]string)
	for subStructTemplate := range GongAst2GongstructSubTemplateCode {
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

		for subStructTemplate := range GongAst2GongstructSubTemplateCode {

			perFieldCode := ""
			for _, field := range gongStruct.Fields {

				switch field := field.(type) {
				case *models.GongBasicField:

					switch field.GetBasicKind() {
					case types.String:
						if field.GongEnum == nil {
							perFieldCode += models.Replace1(
								GongAst2FileFieldFieldSubTemplateCode[GongAst2SubTmplStringField],
								"{{FieldName}}", field.Name)
						} else {
							perFieldCode += models.Replace1(
								GongAst2FileFieldFieldSubTemplateCode[GongAst2SubTmplBasicFieldEnumString],
								"{{FieldName}}", field.Name)
						}
					case types.Int, types.Int8, types.Int16, types.Int32, types.Int64:
						if field.GongEnum != nil {
							perFieldCode += models.Replace1(
								GongAst2FileFieldFieldSubTemplateCode[GongAst2SubTmplBasicFieldEnumInt],
								"{{FieldName}}", field.Name)
							break

						}
						if field.DeclaredType == "time.Duration" {
							perFieldCode += models.Replace1(
								GongAst2FileFieldFieldSubTemplateCode[GongAst2SubTmplDurationField],
								"{{FieldName}}", field.Name)
							continue
						}
						perFieldCode += models.Replace1(
							GongAst2FileFieldFieldSubTemplateCode[GongAst2SubTmplIntField],
							"{{FieldName}}", field.Name)
					case types.Float32, types.Float64:
						perFieldCode += models.Replace1(
							GongAst2FileFieldFieldSubTemplateCode[GongAst2SubTmplFloatField],
							"{{FieldName}}", field.Name)
					case types.Bool:
						perFieldCode += models.Replace1(
							GongAst2FileFieldFieldSubTemplateCode[GongAst2SubTmplBoolField],
							"{{FieldName}}", field.Name)
					case types.UntypedNil:
						perFieldCode += models.Replace1(
							GongAst2FileFieldFieldSubTemplateCode[GongAst2SubTmplAnyField],
							"{{FieldName}}", field.Name)

					default:
					}
				case *models.GongTimeField:
					perFieldCode += models.Replace1(
						GongAst2FileFieldFieldSubTemplateCode[GongAst2SubTmplDateField],
						"{{FieldName}}", field.Name)
				case *models.PointerToGongStructField:
					perFieldCode += models.Replace1(
						GongAst2FileFieldFieldSubTemplateCode[GongAst2SubTmplPointerToStruct],
						"{{FieldName}}", field.Name)
				case *models.SliceOfPointerToGongStructField:
					perFieldCode += models.Replace2(
						GongAst2FileFieldFieldSubTemplateCode[GongAst2SubTmplSliceOfPointers],
						"{{FieldName}}", field.Name,
						"{{AssocStructName}}", field.GongStruct.Name)
				case *models.GongInterfaceField:
					if !field.IsSlice {
						perFieldCode += models.Replace1(
							GongAst2FileFieldFieldSubTemplateCode[GongAst2SubTmplInterface],
							"{{FieldName}}", field.Name)
						for _, legacyName := range field.LegacyFieldNames {
							perFieldCode += models.Replace2(
								GongAst2FileFieldFieldSubTemplateCode[GongAst2SubTmplInterfaceLegacy],
								"{{LegacyFieldName}}", legacyName,
								"{{FieldName}}", field.Name)
						}
					} else {
						perFieldCode += models.Replace2(
							GongAst2FileFieldFieldSubTemplateCode[GongAst2SubTmplSliceOfInterfaces],
							"{{MatchFieldName}}", field.Name,
							"{{FieldName}}", field.Name)
						for _, legacyName := range field.LegacyFieldNames {
							perFieldCode += models.Replace2(
								GongAst2FileFieldFieldSubTemplateCode[GongAst2SubTmplSliceOfInterfaces],
								"{{MatchFieldName}}", legacyName,
								"{{FieldName}}", field.Name)
						}
					}
				default:
				}

			}

			generatedCodeFromSubTemplate := models.Replace3(GongAst2GongstructSubTemplateCode[subStructTemplate],
				"{{structname}}", strings.ToLower(gongStruct.Name),
				"{{Structname}}", gongStruct.Name,

				"{{perFieldCode}}", perFieldCode,
				// "{{cleanOfSliceOfPointers}}", cleanOfSliceOfPointers,
				// "{{cleanOfPointer}}", cleanOfPointer)
			)

			subStructCodes[subStructTemplate] += generatedCodeFromSubTemplate
		}

	}

	// substitutes {{<<insertionPerStructId points>>}} stuff with generated code
	for insertionPerStructId := range GongAst2GongstructInsertionNb {
		toReplace := "{{" + string(rune(insertionPerStructId)) + "}}"
		codeGO = strings.ReplaceAll(codeGO, toReplace, subStructCodes[insertionPerStructId])
	}

	resolved := ResolveSubStages(modelPkg, pkgPath)

	caserEnglish := cases.Title(language.English)
	codeGO = models.Replace(codeGO,
		"{{PkgName}}", modelPkg.Name,
		"{{TitlePkgName}}", caserEnglish.String(modelPkg.Name),
		"{{pkgname}}", strings.ToLower(modelPkg.Name),
		"{{PkgGoName}}", modelPkg.PkgGoName,
		"{{ExternalImports}}", resolved.ExternalImports,
		"{{MainPkgImportAlias}}", resolved.MainPkgImportAlias,
		"{{DirStageFileName}}", resolved.DirStageFileName,
		"{{PrepopulateIdentifierMapStatements}}", resolved.PrepopulateIdentifierMapStatements,
		"{{ImportPathCases}}", resolved.ImportPathCases,
		"{{DefineCases}}", resolved.DefineCases,
		"{{AssignCases}}", resolved.AssignCases,
		"{{UnstageCases}}", resolved.UnstageCases,
		"	 | ", "	", // for the replacement of the of the first bar in the Gongstruct Type def
	)

	file, err := os.Create(filepath.Join(pkgPath, string(models.GeneratedGongAstGo2FilePath)))
	if err != nil {
		log.Panic(err)
	}
	defer file.Close()
	fmt.Fprint(file, codeGO)
}
