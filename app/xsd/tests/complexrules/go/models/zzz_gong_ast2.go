// generated code - do not edit
package models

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

	gong_runtime "github.com/fullstack-lang/gong/pkg/runtime"
	"github.com/fullstack-lang/gong/app/xsd/tests/complexrules/go/models/refs"
	"github.com/fullstack-lang/gong/app/xsd/tests/complexrules/go/models/common"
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

// ParseAstOwnDirectory parses only this stage's own file (stage_complexrules.go) inside dirPath
func (stage *Stage) ParseAstOwnDirectory(dirPath string, preserveOrder bool) error {
	stageFilePath := filepath.Join(dirPath, "stage_complexrules.go")
	if _, err := os.Stat(stageFilePath); os.IsNotExist(err) {
		return nil
	}
	inFile, fset, err := gong_runtime.ParseAstFile(stageFilePath)
	if err != nil {
		return err
	}
	return stage.ParseAstFileFromAst(inFile, fset, preserveOrder)
}

// ParseAstOwnDirectoryFiles parses only this stage's own file (stage_complexrules.go) from an in-memory directory map
func (stage *Stage) ParseAstOwnDirectoryFiles(files map[string][]byte, preserveOrder bool) error {
	raw, ok := files["stage_complexrules.go"]
	if !ok {
		return nil
	}
	fset := token.NewFileSet()
	inFile, err := parser.ParseFile(fset, "stage_complexrules.go", raw, parser.ParseComments)
	if err != nil {
		return err
	}
	return stage.ParseAstFileFromAst(inFile, fset, preserveOrder)
}

// LoadExternalDataDirectory loads exported E__ instances from an upstream persistence data directory
// and registers them on this stage (and matching sub-stages) as external cross-module references.
func (stage *Stage) LoadExternalDataDirectory(dirPath string, importPath string, alias string) error {
	if alias == "" {
		alias = gong_runtime.SanitizeModuleName(importPath)
	}
	tmpStage := NewStage("")
	if err := tmpStage.ParseAstDirectory(dirPath, true); err != nil {
		return err
	}
	_ = tmpStage
	if tmpStage.CommonStage != nil && stage.CommonStage != nil {
		for _, inst := range tmpStage.CommonStage.GetInstancesByOrder[*common.BaseItemType]() {
			if exp := tmpStage.CommonStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.CommonStage.IsExternalInstance(inst) {
				ord := tmpStage.CommonStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.CommonStage, 1000000+ord)
				stage.CommonStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		stage.CommonStage.RecomputeOrders()
		stage.CommonStage.ResetMapStrings()
	}
	if tmpStage.RefsStage != nil && stage.RefsStage != nil {
		for _, inst := range tmpStage.RefsStage.GetInstancesByOrder[*refs.RefTargetType]() {
			if exp := tmpStage.RefsStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.RefsStage.IsExternalInstance(inst) {
				ord := tmpStage.RefsStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.RefsStage, 1000000+ord)
				stage.RefsStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		stage.RefsStage.RecomputeOrders()
		stage.RefsStage.ResetMapStrings()
	}
	if tmpStage != nil && stage != nil {
		for _, inst := range tmpStage.GetInstancesByOrder[*Catalog]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*DerivedItemType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		stage.RecomputeOrders()
		stage.ResetMapStrings()
	}
	stage.SyncReverseInterfaces()
	return nil
}

// ParseAstDirectory parses the stage file(s) for this model and its coordinated sub-stages inside dirPath,
// resolving any cross-module persistence data imports in topological order (enforcing Dataset DAG acyclicity).
func (stage *Stage) ParseAstDirectory(dirPath string, preserveOrder bool) error {
	nonDataPaths := map[string]bool{
		"github.com/fullstack-lang/gong/app/xsd/tests/complexrules/go/models/common": true,
		"github.com/fullstack-lang/gong/app/xsd/tests/complexrules/go/models/refs": true,
		"github.com/fullstack-lang/gong/app/xsd/tests/complexrules/go/models": true,
	}
	extImports, err := gong_runtime.ResolveDataModuleImports(dirPath, nonDataPaths)
	if err != nil {
		return err
	}
	for _, ext := range extImports {
		if errLoad := stage.LoadExternalDataDirectory(ext.Dir, ext.ImportPath, ext.Alias); errLoad != nil {
			return errLoad
		}
	}
	if stage.CommonStage != nil {
		if err := stage.CommonStage.ParseAstOwnDirectory(dirPath, preserveOrder); err != nil {
			return err
		}
	}
	if stage.RefsStage != nil {
		if err := stage.RefsStage.ParseAstOwnDirectory(dirPath, preserveOrder); err != nil {
			return err
		}
	}
	if err := stage.ParseAstOwnDirectory(dirPath, preserveOrder); err != nil {
		return err
	}
	stage.SyncReverseInterfaces()
	return nil
}

// ParseAstDirectoryFiles parses the stage file(s) for this model and its sub-stages from an in-memory directory map
func (stage *Stage) ParseAstDirectoryFiles(files map[string][]byte, preserveOrder bool) error {
	if stage.CommonStage != nil {
		if err := stage.CommonStage.ParseAstOwnDirectoryFiles(files, preserveOrder); err != nil {
			return err
		}
	}
	if stage.RefsStage != nil {
		if err := stage.RefsStage.ParseAstOwnDirectoryFiles(files, preserveOrder); err != nil {
			return err
		}
	}
	if err := stage.ParseAstOwnDirectoryFiles(files, preserveOrder); err != nil {
		return err
	}
	stage.SyncReverseInterfaces()
	return nil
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

	importPathToFileAlias := make(map[string]string)
	aliasToCanonical := make(map[string]string)
	for _, imp := range inFile.Imports {
		p := strings.Trim(imp.Path.Value, "\"`")
		alias := filepath.Base(p)
		if imp.Name != nil {
			alias = imp.Name.Name
		}
		importPathToFileAlias[p] = alias
		switch p {
		case "github.com/fullstack-lang/gong/app/xsd/tests/complexrules/go/models/common":
			aliasToCanonical[alias] = "common"
		case "github.com/fullstack-lang/gong/app/xsd/tests/complexrules/go/models/refs":
			aliasToCanonical[alias] = "refs"
		case "github.com/fullstack-lang/gong/app/xsd/tests/complexrules/go/models":
			aliasToCanonical[alias] = "models"
		}
	}
	_ = importPathToFileAlias

	identifierMap := make(map[string]any)

	if stage.CommonStage != nil {
		for _, instance := range stage.CommonStage.GetInstances() {
			identifierMap[instance.GongGetIdentifier(stage.CommonStage)] = instance
			if expIdent := stage.CommonStage.GetInstanceExportIdent(instance); expIdent != "" {
				identifierMap[expIdent] = instance
			}
			if extRef, isExt := stage.CommonStage.GetExternalExport(instance); isExt {
				if extRef.Alias != "" {
					identifierMap[extRef.Alias+"."+extRef.ExportIdent] = instance
				}
				if fileAlias, okAlias := importPathToFileAlias[extRef.ImportPath]; okAlias && fileAlias != "" {
					identifierMap[fileAlias+"."+extRef.ExportIdent] = instance
				}
			}
		}
	}
	if stage.RefsStage != nil {
		for _, instance := range stage.RefsStage.GetInstances() {
			identifierMap[instance.GongGetIdentifier(stage.RefsStage)] = instance
			if expIdent := stage.RefsStage.GetInstanceExportIdent(instance); expIdent != "" {
				identifierMap[expIdent] = instance
			}
			if extRef, isExt := stage.RefsStage.GetExternalExport(instance); isExt {
				if extRef.Alias != "" {
					identifierMap[extRef.Alias+"."+extRef.ExportIdent] = instance
				}
				if fileAlias, okAlias := importPathToFileAlias[extRef.ImportPath]; okAlias && fileAlias != "" {
					identifierMap[fileAlias+"."+extRef.ExportIdent] = instance
				}
			}
		}
	}
	if stage != nil {
		for _, instance := range stage.GetInstances() {
			identifierMap[instance.GongGetIdentifier(stage)] = instance
			identifierMap[strings.Replace(instance.GongGetIdentifier(stage), "__models__", "__complexrules__", 1)] = instance
			if expIdent := stage.GetInstanceExportIdent(instance); expIdent != "" {
				identifierMap[expIdent] = instance
			}
			if extRef, isExt := stage.GetExternalExport(instance); isExt {
				if extRef.Alias != "" {
					identifierMap[extRef.Alias+"."+extRef.ExportIdent] = instance
				}
				if fileAlias, okAlias := importPathToFileAlias[extRef.ImportPath]; okAlias && fileAlias != "" {
					identifierMap[fileAlias+"."+extRef.ExportIdent] = instance
				}
			}
		}
	}

	for _, ev := range gong_runtime.ParseFileExportedVars(inFile) {
		pkgAlias := ev.PkgAlias
		if canonical, ok := aliasToCanonical[pkgAlias]; ok {
			pkgAlias = canonical
		} else if pkgAlias == "" || pkgAlias == "models" || pkgAlias == "complexrules" || len(inFile.Imports) == 0 {
			pkgAlias = "models"
		}
		switch pkgAlias {
		case "common":
			switch ev.StructName {
			case "BaseItemType":
				if ev.IsTombstone {
					if stage.CommonStage != nil {
						stage.CommonStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.CommonStage.BaseItemTypeOrder {
							stage.CommonStage.BaseItemTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(common.BaseItemType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.CommonStage != nil {
						stage.CommonStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.CommonStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			}
		case "refs":
			switch ev.StructName {
			case "RefTargetType":
				if ev.IsTombstone {
					if stage.RefsStage != nil {
						stage.RefsStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.RefsStage.RefTargetTypeOrder {
							stage.RefsStage.RefTargetTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(refs.RefTargetType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.RefsStage != nil {
						stage.RefsStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RefsStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			}
		case "models":
			switch ev.StructName {
			case "Catalog":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.CatalogOrder {
							stage.CatalogOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(Catalog)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "DerivedItemType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.DerivedItemTypeOrder {
							stage.DerivedItemTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(DerivedItemType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			}
		}
	}

	stagePreAllocated := func(localIdent string, expIdent string) bool {
		preObj, exists := identifierMap[expIdent]
		if !exists || preObj == nil {
			return false
		}
		switch preInst := preObj.(type) {
		case *common.BaseItemType:
			if stage.CommonStage != nil {
				__gong__stageExportedInit(preInst, stage.CommonStage, localIdent, expIdent, preserveOrder)
			}
		case *refs.RefTargetType:
			if stage.RefsStage != nil {
				__gong__stageExportedInit(preInst, stage.RefsStage, localIdent, expIdent, preserveOrder)
			}
		case *Catalog:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *DerivedItemType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		default:
			_ = preInst
			return false
		}
		if localIdent != "" {
			identifierMap[localIdent] = preObj
		}
		return true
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
					if call, isCall := node.Rhs[0].(*ast.CallExpr); isCall {
						if sel, isSel := call.Fun.(*ast.SelectorExpr); isSel && sel.Sel.Name == "Stage" {
							if recvId, isId := sel.X.(*ast.Ident); isId {
								if stagePreAllocated(ident.Name, recvId.Name) {
									return false
								}
							}
						}
					}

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
												instanceName = strings.Trim(v.Value, "\"`")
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
					} else if pkgAlias == "" || pkgAlias == "models" || pkgAlias == "complexrules" || len(inFile.Imports) == 0 {
						pkgAlias = "models"
					}

					switch pkgAlias {
			case "common":
				switch typeName {
				case "BaseItemType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(common.BaseItemType), stage.CommonStage, ident.Name, instanceName, preserveOrder)
				}
			case "refs":
				switch typeName {
				case "RefTargetType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(refs.RefTargetType), stage.RefsStage, ident.Name, instanceName, preserveOrder)
				}
			case "models":
				switch typeName {
				case "Catalog":
					identifierMap[ident.Name] = __gong__stageSetInit(new(Catalog), stage, ident.Name, instanceName, preserveOrder)
				case "DerivedItemType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(DerivedItemType), stage, ident.Name, instanceName, preserveOrder)
				}
					}
				}
				return false
			}

			// CASE 2: Assignment ( = )
			if node.Tok == token.ASSIGN {
				if selExpr, ok := node.Lhs[0].(*ast.SelectorExpr); ok {
					if lhsKey, isNil, okKey := gong_runtime.ExtractIdentOrSelector(selExpr.X); okKey && !isNil {
						if instance, exists := identifierMap[lhsKey]; exists {
							fieldName := selExpr.Sel.Name
							rhs := node.Rhs[0]
							switch inst := instance.(type) {
				case *common.BaseItemType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Code":
						inst.Code = GongExtractString(rhs)
					case "Score":
						inst.Score = GongExtractString(rhs)
					}
				case *refs.RefTargetType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Status":
						GongUnmarshallEnum(&inst.Status, rhs)
					case "CreatedBy":
						inst.CreatedBy = GongExtractString(rhs)
					case "Label":
						inst.Label = GongExtractString(rhs)
					}
				case *Catalog:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Target":
						__gong__assignSliceOfPointers(&inst.Target, rhs, identifierMap)
					case "Item":
						__gong__assignSliceOfPointers(&inst.Item, rhs, identifierMap)
					}
				case *DerivedItemType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Code":
						inst.Code = GongExtractString(rhs)
					case "Score":
						inst.Score = GongExtractString(rhs)
					case "TargetRef":
						inst.TargetRef = GongExtractString(rhs)
					case "OptionA":
						inst.OptionA = GongExtractString(rhs)
					case "OptionB":
						inst.OptionB = GongExtractInt(rhs)
					}
							}
						}
					}
				}
			}
		case *ast.ExprStmt:
			if call, ok := node.X.(*ast.CallExpr); ok {
				if sel, ok := call.Fun.(*ast.SelectorExpr); ok {
					if sel.Sel.Name == "Stage" {
						if recvId, ok := sel.X.(*ast.Ident); ok {
							stagePreAllocated("", recvId.Name)
						}
					}
					if sel.Sel.Name == "Unstage" {
						if ident, ok := sel.X.(*ast.Ident); ok {
							if instance, ok := identifierMap[ident.Name]; ok {
								if inst, ok := instance.(common.GongstructIF); ok && stage.CommonStage != nil {
									inst.UnstageVoid(stage.CommonStage)
								}
								if inst, ok := instance.(refs.GongstructIF); ok && stage.RefsStage != nil {
									inst.UnstageVoid(stage.RefsStage)
								}
								if inst, ok := instance.(GongstructIF); ok {
									inst.UnstageVoid(stage)
								}
							}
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

	stage.ResetMapStrings()
	if stage.CommonStage != nil {
		stage.CommonStage.ResetMapStrings()
	}
	if stage.RefsStage != nil {
		stage.RefsStage.ResetMapStrings()
	}
	stage.SyncReverseInterfaces()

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

func __gong__stageExportedInit[P interface {
	StageVoid(S)
	StagePreserveOrder(S, uint)
}, S any](instance P, stage S, localIdent string, expIdent string, preserveOrder bool) {
	if !preserveOrder {
		instance.StageVoid(stage)
		return
	}
	if localIdent != "" {
		if order, err := __gong__extractMiddleUint(localIdent); err == nil {
			instance.StagePreserveOrder(stage, order)
			return
		}
	}
	if order, err := __gong__extractMiddleUint(expIdent); err == nil {
		instance.StagePreserveOrder(stage, order)
		return
	}
	instance.StageVoid(stage)
}

func __gong__assignPointer[T any](targetPtr **T, rhs ast.Expr, identifierMap map[string]any) {
	gong_runtime.UnmarshallPointer(targetPtr, rhs, identifierMap)
}

func __gong__assignSliceOfPointers[T any](slice *[]*T, rhs ast.Expr, identifierMap map[string]any) {
	_ = gong_runtime.UnmarshallSliceOfPointers(slice, rhs, identifierMap)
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

// insertion point per named struct
type CatalogUnmarshaller struct{}

func (u *CatalogUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(Catalog), stage, identifier, instanceName, preserveOrder)
}

func (u *CatalogUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*Catalog)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Item":
		GongUnmarshallSliceOfPointers(&instance.Item, valueExpr, identifierMap)
	}
	return nil
}

type DerivedItemTypeUnmarshaller struct{}

func (u *DerivedItemTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(DerivedItemType), stage, identifier, instanceName, preserveOrder)
}

func (u *DerivedItemTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*DerivedItemType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Code":
		instance.Code = GongExtractString(valueExpr)
	case "Score":
		instance.Score = GongExtractString(valueExpr)
	case "TargetRef":
		instance.TargetRef = GongExtractString(valueExpr)
	case "OptionA":
		instance.OptionA = GongExtractString(valueExpr)
	case "OptionB":
		instance.OptionB = GongExtractInt(valueExpr)
	}
	return nil
}
