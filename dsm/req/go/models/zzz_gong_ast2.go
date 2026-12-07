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

// ParseAstOwnDirectory parses only this stage's own file (stage_req.go) inside dirPath
func (stage *Stage) ParseAstOwnDirectory(dirPath string, preserveOrder bool) error {
	stageFilePath := filepath.Join(dirPath, "stage_req.go")
	if _, err := os.Stat(stageFilePath); os.IsNotExist(err) {
		return nil
	}
	inFile, fset, err := gong_runtime.ParseAstFile(stageFilePath)
	if err != nil {
		return err
	}
	return stage.ParseAstFileFromAst(inFile, fset, preserveOrder)
}

// ParseAstOwnDirectoryFiles parses only this stage's own file (stage_req.go) from an in-memory directory map
func (stage *Stage) ParseAstOwnDirectoryFiles(files map[string][]byte, preserveOrder bool) error {
	raw, ok := files["stage_req.go"]
	if !ok {
		return nil
	}
	fset := token.NewFileSet()
	inFile, err := parser.ParseFile(fset, "stage_req.go", raw, parser.ParseComments)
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
	if tmpStage != nil && stage != nil {
		for _, inst := range tmpStage.GetInstancesByOrder[*AttributeDefinition]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*AttributeValue]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*DatatypeDefinition]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*DiagramReq]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*EnumValue]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*Library]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*SpecHierarchy]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*SpecObject]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*SpecObjectShape]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*SpecObjectType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*SpecRelation]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*SpecRelationShape]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*SpecRelationType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*Specification]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*SpecificationType]() {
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
		"github.com/fullstack-lang/gong/dsm/req/go/models": true,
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
	if err := stage.ParseAstOwnDirectory(dirPath, preserveOrder); err != nil {
		return err
	}
	stage.SyncReverseInterfaces()
	return nil
}

// ParseAstDirectoryFiles parses the stage file(s) for this model and its sub-stages from an in-memory directory map
func (stage *Stage) ParseAstDirectoryFiles(files map[string][]byte, preserveOrder bool) error {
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
		case "github.com/fullstack-lang/gong/dsm/req/go/models":
			aliasToCanonical[alias] = "models"
		}
	}
	_ = importPathToFileAlias

	identifierMap := make(map[string]any)

	if stage != nil {
		for _, instance := range stage.GetInstances() {
			identifierMap[instance.GongGetIdentifier(stage)] = instance
			identifierMap[strings.Replace(instance.GongGetIdentifier(stage), "__models__", "__req__", 1)] = instance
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
		} else if pkgAlias == "" || pkgAlias == "models" || pkgAlias == "req" || len(inFile.Imports) == 0 {
			pkgAlias = "models"
		}
		switch pkgAlias {
		case "models":
			switch ev.StructName {
			case "AttributeDefinition":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AttributeDefinitionOrder {
							stage.AttributeDefinitionOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(AttributeDefinition)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AttributeValue":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AttributeValueOrder {
							stage.AttributeValueOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(AttributeValue)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "DatatypeDefinition":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.DatatypeDefinitionOrder {
							stage.DatatypeDefinitionOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(DatatypeDefinition)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "DiagramReq":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.DiagramReqOrder {
							stage.DiagramReqOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(DiagramReq)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "EnumValue":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.EnumValueOrder {
							stage.EnumValueOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(EnumValue)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "Library":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.LibraryOrder {
							stage.LibraryOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(Library)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "SpecHierarchy":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.SpecHierarchyOrder {
							stage.SpecHierarchyOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(SpecHierarchy)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "SpecObject":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.SpecObjectOrder {
							stage.SpecObjectOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(SpecObject)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "SpecObjectShape":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.SpecObjectShapeOrder {
							stage.SpecObjectShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(SpecObjectShape)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "SpecObjectType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.SpecObjectTypeOrder {
							stage.SpecObjectTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(SpecObjectType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "SpecRelation":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.SpecRelationOrder {
							stage.SpecRelationOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(SpecRelation)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "SpecRelationShape":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.SpecRelationShapeOrder {
							stage.SpecRelationShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(SpecRelationShape)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "SpecRelationType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.SpecRelationTypeOrder {
							stage.SpecRelationTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(SpecRelationType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "Specification":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.SpecificationOrder {
							stage.SpecificationOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(Specification)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "SpecificationType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.SpecificationTypeOrder {
							stage.SpecificationTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(SpecificationType)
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
		case *AttributeDefinition:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *AttributeValue:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *DatatypeDefinition:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *DiagramReq:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *EnumValue:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *Library:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *SpecHierarchy:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *SpecObject:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *SpecObjectShape:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *SpecObjectType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *SpecRelation:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *SpecRelationShape:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *SpecRelationType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *Specification:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *SpecificationType:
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
					} else if pkgAlias == "" || pkgAlias == "models" || pkgAlias == "req" || len(inFile.Imports) == 0 {
						pkgAlias = "models"
					}

					switch pkgAlias {
			case "models":
				switch typeName {
				case "AttributeDefinition":
					identifierMap[ident.Name] = __gong__stageSetInit(new(AttributeDefinition), stage, ident.Name, instanceName, preserveOrder)
				case "AttributeValue":
					identifierMap[ident.Name] = __gong__stageSetInit(new(AttributeValue), stage, ident.Name, instanceName, preserveOrder)
				case "DatatypeDefinition":
					identifierMap[ident.Name] = __gong__stageSetInit(new(DatatypeDefinition), stage, ident.Name, instanceName, preserveOrder)
				case "DiagramReq":
					identifierMap[ident.Name] = __gong__stageSetInit(new(DiagramReq), stage, ident.Name, instanceName, preserveOrder)
				case "EnumValue":
					identifierMap[ident.Name] = __gong__stageSetInit(new(EnumValue), stage, ident.Name, instanceName, preserveOrder)
				case "Library":
					identifierMap[ident.Name] = __gong__stageSetInit(new(Library), stage, ident.Name, instanceName, preserveOrder)
				case "SpecHierarchy":
					identifierMap[ident.Name] = __gong__stageSetInit(new(SpecHierarchy), stage, ident.Name, instanceName, preserveOrder)
				case "SpecObject":
					identifierMap[ident.Name] = __gong__stageSetInit(new(SpecObject), stage, ident.Name, instanceName, preserveOrder)
				case "SpecObjectShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(SpecObjectShape), stage, ident.Name, instanceName, preserveOrder)
				case "SpecObjectType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(SpecObjectType), stage, ident.Name, instanceName, preserveOrder)
				case "SpecRelation":
					identifierMap[ident.Name] = __gong__stageSetInit(new(SpecRelation), stage, ident.Name, instanceName, preserveOrder)
				case "SpecRelationShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(SpecRelationShape), stage, ident.Name, instanceName, preserveOrder)
				case "SpecRelationType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(SpecRelationType), stage, ident.Name, instanceName, preserveOrder)
				case "Specification":
					identifierMap[ident.Name] = __gong__stageSetInit(new(Specification), stage, ident.Name, instanceName, preserveOrder)
				case "SpecificationType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(SpecificationType), stage, ident.Name, instanceName, preserveOrder)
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
				case *AttributeDefinition:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Identifier":
						inst.Identifier = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "LastChange":
						inst.LastChange = GongExtractString(rhs)
					case "Datatype":
						__gong__assignPointer(&inst.Datatype, rhs, identifierMap)
					case "IsEditable":
						inst.IsEditable = GongExtractBool(rhs)
					case "MultiValued":
						inst.MultiValued = GongExtractBool(rhs)
					case "DefaultValue":
						inst.DefaultValue = GongExtractString(rhs)
					case "ShowInTable":
						inst.ShowInTable = GongExtractBool(rhs)
					case "ShowInTitle":
						inst.ShowInTitle = GongExtractBool(rhs)
					case "ShowInSubject":
						inst.ShowInSubject = GongExtractBool(rhs)
					case "Rank":
						inst.Rank = GongExtractInt(rhs)
					case "ComputedPrefix":
						inst.ComputedPrefix = GongExtractString(rhs)
					case "IsExpanded":
						inst.IsExpanded = GongExtractBool(rhs)
					}
				case *AttributeValue:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Definition":
						__gong__assignPointer(&inst.Definition, rhs, identifierMap)
					case "StringValue":
						inst.StringValue = GongExtractString(rhs)
					case "XHTMLValue":
						inst.XHTMLValue = GongExtractString(rhs)
					case "IntValue":
						inst.IntValue = GongExtractInt(rhs)
					case "RealValue":
						inst.RealValue = GongExtractFloat(rhs)
					case "BoolValue":
						inst.BoolValue = GongExtractBool(rhs)
					case "DateValue":
						inst.DateValue = GongExtractString(rhs)
					case "EnumValues":
						__gong__assignSliceOfPointers(&inst.EnumValues, rhs, identifierMap)
					case "ComputedPrefix":
						inst.ComputedPrefix = GongExtractString(rhs)
					case "IsExpanded":
						inst.IsExpanded = GongExtractBool(rhs)
					}
				case *DatatypeDefinition:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Identifier":
						inst.Identifier = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "LastChange":
						inst.LastChange = GongExtractString(rhs)
					case "Kind":
						GongUnmarshallEnum(&inst.Kind, rhs)
					case "MaxLength":
						inst.MaxLength = GongExtractInt(rhs)
					case "Min":
						inst.Min = GongExtractInt(rhs)
					case "Max":
						inst.Max = GongExtractInt(rhs)
					case "Accuracy":
						inst.Accuracy = GongExtractInt(rhs)
					case "SpecifiedValues":
						__gong__assignSliceOfPointers(&inst.SpecifiedValues, rhs, identifierMap)
					case "ComputedPrefix":
						inst.ComputedPrefix = GongExtractString(rhs)
					case "IsExpanded":
						inst.IsExpanded = GongExtractBool(rhs)
					}
				case *DiagramReq:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "ComputedPrefix":
						inst.ComputedPrefix = GongExtractString(rhs)
					case "IsExpanded":
						inst.IsExpanded = GongExtractBool(rhs)
					case "IsChecked":
						inst.IsChecked = GongExtractBool(rhs)
					case "IsEditable_":
						inst.IsEditable_ = GongExtractBool(rhs)
					case "IsShowPrefix":
						inst.IsShowPrefix = GongExtractBool(rhs)
					case "IsInAutoLayoutMode":
						inst.IsInAutoLayoutMode = GongExtractBool(rhs)
					case "Width":
						inst.Width = GongExtractFloat(rhs)
					case "Height":
						inst.Height = GongExtractFloat(rhs)
					case "DefaultBoxWidth":
						inst.DefaultBoxWidth = GongExtractFloat(rhs)
					case "DefaultBoxHeigth":
						inst.DefaultBoxHeigth = GongExtractFloat(rhs)
					case "SpecObjects":
						__gong__assignSliceOfPointers(&inst.SpecObjects, rhs, identifierMap)
					case "SpecObject_Shapes":
						__gong__assignSliceOfPointers(&inst.SpecObject_Shapes, rhs, identifierMap)
					case "SpecRelations":
						__gong__assignSliceOfPointers(&inst.SpecRelations, rhs, identifierMap)
					case "SpecRelation_Shapes":
						__gong__assignSliceOfPointers(&inst.SpecRelation_Shapes, rhs, identifierMap)
					case "IsSpecObjectsNodeExpanded":
						inst.IsSpecObjectsNodeExpanded = GongExtractBool(rhs)
					case "IsSpecRelationsNodeExpanded":
						inst.IsSpecRelationsNodeExpanded = GongExtractBool(rhs)
					}
				case *EnumValue:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Identifier":
						inst.Identifier = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "LastChange":
						inst.LastChange = GongExtractString(rhs)
					case "Key":
						inst.Key = GongExtractInt(rhs)
					case "OtherContent":
						inst.OtherContent = GongExtractString(rhs)
					case "ComputedPrefix":
						inst.ComputedPrefix = GongExtractString(rhs)
					case "IsExpanded":
						inst.IsExpanded = GongExtractBool(rhs)
					}
				case *Library:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						inst.Identifier = GongExtractString(rhs)
					case "Title":
						inst.Title = GongExtractString(rhs)
					case "Comment":
						inst.Comment = GongExtractString(rhs)
					case "CreationTime":
						inst.CreationTime = GongExtractString(rhs)
					case "RepositoryID":
						inst.RepositoryID = GongExtractString(rhs)
					case "ReqIFToolID":
						inst.ReqIFToolID = GongExtractString(rhs)
					case "ReqIFVersion":
						inst.ReqIFVersion = GongExtractString(rhs)
					case "SourceToolID":
						inst.SourceToolID = GongExtractString(rhs)
					case "ComputedPrefix":
						inst.ComputedPrefix = GongExtractString(rhs)
					case "IsExpanded":
						inst.IsExpanded = GongExtractBool(rhs)
					case "SubLibraries":
						__gong__assignSliceOfPointers(&inst.SubLibraries, rhs, identifierMap)
					case "DatatypeDefinitions":
						__gong__assignSliceOfPointers(&inst.DatatypeDefinitions, rhs, identifierMap)
					case "SpecObjectTypes":
						__gong__assignSliceOfPointers(&inst.SpecObjectTypes, rhs, identifierMap)
					case "SpecificationTypes":
						__gong__assignSliceOfPointers(&inst.SpecificationTypes, rhs, identifierMap)
					case "SpecRelationTypes":
						__gong__assignSliceOfPointers(&inst.SpecRelationTypes, rhs, identifierMap)
					case "SpecObjects":
						__gong__assignSliceOfPointers(&inst.SpecObjects, rhs, identifierMap)
					case "SpecRelations":
						__gong__assignSliceOfPointers(&inst.SpecRelations, rhs, identifierMap)
					case "Specifications":
						__gong__assignSliceOfPointers(&inst.Specifications, rhs, identifierMap)
					case "Diagrams":
						__gong__assignSliceOfPointers(&inst.Diagrams, rhs, identifierMap)
					case "IsRootLibrary":
						inst.IsRootLibrary = GongExtractBool(rhs)
					case "NbPixPerCharacter":
						inst.NbPixPerCharacter = GongExtractFloat(rhs)
					case "LogoSVGFile":
						inst.LogoSVGFile = GongExtractString(rhs)
					case "IsSubLibrariesNodeExpanded":
						inst.IsSubLibrariesNodeExpanded = GongExtractBool(rhs)
					case "SubLibrariesWhoseNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.SubLibrariesWhoseNodeIsExpanded, rhs, identifierMap)
					case "IsSpecificationsNodeExpanded":
						inst.IsSpecificationsNodeExpanded = GongExtractBool(rhs)
					case "SpecificationsWhoseNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.SpecificationsWhoseNodeIsExpanded, rhs, identifierMap)
					case "IsSpecObjectsNodeExpanded":
						inst.IsSpecObjectsNodeExpanded = GongExtractBool(rhs)
					case "SpecObjectsWhoseNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.SpecObjectsWhoseNodeIsExpanded, rhs, identifierMap)
					case "IsSpecRelationsNodeExpanded":
						inst.IsSpecRelationsNodeExpanded = GongExtractBool(rhs)
					case "SpecRelationsWhoseNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.SpecRelationsWhoseNodeIsExpanded, rhs, identifierMap)
					case "IsSpecTypesNodeExpanded":
						inst.IsSpecTypesNodeExpanded = GongExtractBool(rhs)
					case "SpecObjectTypesNodeExpanded":
						__gong__assignSliceOfPointers(&inst.SpecObjectTypesNodeExpanded, rhs, identifierMap)
					case "SpecificationTypesExpanded":
						__gong__assignSliceOfPointers(&inst.SpecificationTypesExpanded, rhs, identifierMap)
					case "SpecRelationTypesNodeExpanded":
						__gong__assignSliceOfPointers(&inst.SpecRelationTypesNodeExpanded, rhs, identifierMap)
					case "IsDatatypesNodeExpanded":
						inst.IsDatatypesNodeExpanded = GongExtractBool(rhs)
					case "DatatypesWhoseNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.DatatypesWhoseNodeIsExpanded, rhs, identifierMap)
					case "IsDiagramsNodeExpanded":
						inst.IsDiagramsNodeExpanded = GongExtractBool(rhs)
					case "DiagramsWhoseNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.DiagramsWhoseNodeIsExpanded, rhs, identifierMap)
					}
				case *SpecHierarchy:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Identifier":
						inst.Identifier = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "LastChange":
						inst.LastChange = GongExtractString(rhs)
					case "IsEditable":
						inst.IsEditable = GongExtractBool(rhs)
					case "IsTableInternal":
						inst.IsTableInternal = GongExtractBool(rhs)
					case "Object":
						__gong__assignPointer(&inst.Object, rhs, identifierMap)
					case "Children":
						__gong__assignSliceOfPointers(&inst.Children, rhs, identifierMap)
					case "IsChildrenNodeExpanded":
						inst.IsChildrenNodeExpanded = GongExtractBool(rhs)
					case "ChildrenWhoseNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.ChildrenWhoseNodeIsExpanded, rhs, identifierMap)
					case "ComputedPrefix":
						inst.ComputedPrefix = GongExtractString(rhs)
					case "IsExpanded":
						inst.IsExpanded = GongExtractBool(rhs)
					}
				case *SpecObject:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Identifier":
						inst.Identifier = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "LastChange":
						inst.LastChange = GongExtractString(rhs)
					case "Type":
						__gong__assignPointer(&inst.Type, rhs, identifierMap)
					case "PUID":
						inst.PUID = GongExtractString(rhs)
					case "ChapterName":
						inst.ChapterName = GongExtractString(rhs)
					case "Text":
						inst.Text = GongExtractString(rhs)
					case "Values":
						__gong__assignSliceOfPointers(&inst.Values, rhs, identifierMap)
					case "IF_to_allocations":
						GongUnmarshallSliceOfInterfaces(&inst.IF_to_allocations, rhs, identifierMap)
					case "IF_to_verifications":
						GongUnmarshallSliceOfInterfaces(&inst.IF_to_verifications, rhs, identifierMap)
					case "ComputedPrefix":
						inst.ComputedPrefix = GongExtractString(rhs)
					case "IsExpanded":
						inst.IsExpanded = GongExtractBool(rhs)
					case "LayoutDirection":
						GongUnmarshallEnum(&inst.LayoutDirection, rhs)
					}
				case *SpecObjectShape:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "SpecObject":
						__gong__assignPointer(&inst.SpecObject, rhs, identifierMap)
					case "X":
						inst.X = GongExtractFloat(rhs)
					case "Y":
						inst.Y = GongExtractFloat(rhs)
					case "Width":
						inst.Width = GongExtractFloat(rhs)
					case "Height":
						inst.Height = GongExtractFloat(rhs)
					case "IsHidden":
						inst.IsHidden = GongExtractBool(rhs)
					case "IsPresentationOverridden":
						inst.IsPresentationOverridden = GongExtractBool(rhs)
					case "Color":
						inst.Color = GongExtractString(rhs)
					case "FillOpacity":
						inst.FillOpacity = GongExtractFloat(rhs)
					case "Stroke":
						inst.Stroke = GongExtractString(rhs)
					case "StrokeWidth":
						inst.StrokeWidth = GongExtractFloat(rhs)
					case "StrokeOpacity":
						inst.StrokeOpacity = GongExtractFloat(rhs)
					case "StrokeDashArray":
						inst.StrokeDashArray = GongExtractString(rhs)
					case "RX":
						inst.RX = GongExtractFloat(rhs)
					case "FontSize":
						inst.FontSize = GongExtractString(rhs)
					case "FontWeight":
						inst.FontWeight = GongExtractString(rhs)
					case "FontColor":
						inst.FontColor = GongExtractString(rhs)
					case "IsLayoutDirectionDifferent":
						inst.IsLayoutDirectionDifferent = GongExtractBool(rhs)
					}
				case *SpecObjectType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Identifier":
						inst.Identifier = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "LastChange":
						inst.LastChange = GongExtractString(rhs)
					case "SpecAttributes":
						__gong__assignSliceOfPointers(&inst.SpecAttributes, rhs, identifierMap)
					case "IsNodeExpanded":
						inst.IsNodeExpanded = GongExtractBool(rhs)
					case "ShowIdentifier":
						inst.ShowIdentifier = GongExtractBool(rhs)
					case "ShowName":
						inst.ShowName = GongExtractBool(rhs)
					case "ShowRelations":
						inst.ShowRelations = GongExtractBool(rhs)
					case "IsHeading":
						inst.IsHeading = GongExtractBool(rhs)
					case "ComputedPrefix":
						inst.ComputedPrefix = GongExtractString(rhs)
					case "IsExpanded":
						inst.IsExpanded = GongExtractBool(rhs)
					}
				case *SpecRelation:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Identifier":
						inst.Identifier = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "LastChange":
						inst.LastChange = GongExtractString(rhs)
					case "Type":
						__gong__assignPointer(&inst.Type, rhs, identifierMap)
					case "Source":
						__gong__assignPointer(&inst.Source, rhs, identifierMap)
					case "Target":
						__gong__assignPointer(&inst.Target, rhs, identifierMap)
					case "Values":
						__gong__assignSliceOfPointers(&inst.Values, rhs, identifierMap)
					case "ComputedPrefix":
						inst.ComputedPrefix = GongExtractString(rhs)
					case "IsExpanded":
						inst.IsExpanded = GongExtractBool(rhs)
					}
				case *SpecRelationShape:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "SpecRelation":
						__gong__assignPointer(&inst.SpecRelation, rhs, identifierMap)
					case "Start":
						__gong__assignPointer(&inst.Start, rhs, identifierMap)
					case "End":
						__gong__assignPointer(&inst.End, rhs, identifierMap)
					case "StartRatio":
						inst.StartRatio = GongExtractFloat(rhs)
					case "EndRatio":
						inst.EndRatio = GongExtractFloat(rhs)
					case "StartOrientation":
						GongUnmarshallEnum(&inst.StartOrientation, rhs)
					case "EndOrientation":
						GongUnmarshallEnum(&inst.EndOrientation, rhs)
					case "CornerOffsetRatio":
						inst.CornerOffsetRatio = GongExtractFloat(rhs)
					case "IsHidden":
						inst.IsHidden = GongExtractBool(rhs)
					case "IsPresentationOverridden":
						inst.IsPresentationOverridden = GongExtractBool(rhs)
					case "Stroke":
						inst.Stroke = GongExtractString(rhs)
					case "StrokeWidth":
						inst.StrokeWidth = GongExtractFloat(rhs)
					case "StrokeOpacity":
						inst.StrokeOpacity = GongExtractFloat(rhs)
					case "StrokeDashArray":
						inst.StrokeDashArray = GongExtractString(rhs)
					case "FontSize":
						inst.FontSize = GongExtractString(rhs)
					case "FontColor":
						inst.FontColor = GongExtractString(rhs)
					}
				case *SpecRelationType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Identifier":
						inst.Identifier = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "LastChange":
						inst.LastChange = GongExtractString(rhs)
					case "SpecAttributes":
						__gong__assignSliceOfPointers(&inst.SpecAttributes, rhs, identifierMap)
					case "ComputedPrefix":
						inst.ComputedPrefix = GongExtractString(rhs)
					case "IsExpanded":
						inst.IsExpanded = GongExtractBool(rhs)
					}
				case *Specification:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Identifier":
						inst.Identifier = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "LastChange":
						inst.LastChange = GongExtractString(rhs)
					case "Type":
						__gong__assignPointer(&inst.Type, rhs, identifierMap)
					case "Children":
						__gong__assignSliceOfPointers(&inst.Children, rhs, identifierMap)
					case "Values":
						__gong__assignSliceOfPointers(&inst.Values, rhs, identifierMap)
					case "IsChildrenNodeExpanded":
						inst.IsChildrenNodeExpanded = GongExtractBool(rhs)
					case "ChildrenWhoseNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.ChildrenWhoseNodeIsExpanded, rhs, identifierMap)
					case "IsNodeExpanded":
						inst.IsNodeExpanded = GongExtractBool(rhs)
					case "IsSelected":
						inst.IsSelected = GongExtractBool(rhs)
					case "IsWithHeadingNumbering":
						inst.IsWithHeadingNumbering = GongExtractBool(rhs)
					case "ComputedPrefix":
						inst.ComputedPrefix = GongExtractString(rhs)
					case "IsExpanded":
						inst.IsExpanded = GongExtractBool(rhs)
					}
				case *SpecificationType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Identifier":
						inst.Identifier = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "LastChange":
						inst.LastChange = GongExtractString(rhs)
					case "SpecAttributes":
						__gong__assignSliceOfPointers(&inst.SpecAttributes, rhs, identifierMap)
					case "ComputedPrefix":
						inst.ComputedPrefix = GongExtractString(rhs)
					case "IsExpanded":
						inst.IsExpanded = GongExtractBool(rhs)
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
type AttributeDefinitionUnmarshaller struct{}

func (u *AttributeDefinitionUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(AttributeDefinition), stage, identifier, instanceName, preserveOrder)
}

func (u *AttributeDefinitionUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*AttributeDefinition)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Identifier":
		instance.Identifier = GongExtractString(valueExpr)
	case "Description":
		instance.Description = GongExtractString(valueExpr)
	case "LastChange":
		instance.LastChange = GongExtractString(valueExpr)
	case "Datatype":
		GongUnmarshallPointer(&instance.Datatype, valueExpr, identifierMap)
	case "IsEditable":
		instance.IsEditable = GongExtractBool(valueExpr)
	case "MultiValued":
		instance.MultiValued = GongExtractBool(valueExpr)
	case "DefaultValue":
		instance.DefaultValue = GongExtractString(valueExpr)
	case "ShowInTable":
		instance.ShowInTable = GongExtractBool(valueExpr)
	case "ShowInTitle":
		instance.ShowInTitle = GongExtractBool(valueExpr)
	case "ShowInSubject":
		instance.ShowInSubject = GongExtractBool(valueExpr)
	case "Rank":
		instance.Rank = GongExtractInt(valueExpr)
	case "ComputedPrefix":
		instance.ComputedPrefix = GongExtractString(valueExpr)
	case "IsExpanded":
		instance.IsExpanded = GongExtractBool(valueExpr)
	}
	return nil
}

type AttributeValueUnmarshaller struct{}

func (u *AttributeValueUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(AttributeValue), stage, identifier, instanceName, preserveOrder)
}

func (u *AttributeValueUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*AttributeValue)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Definition":
		GongUnmarshallPointer(&instance.Definition, valueExpr, identifierMap)
	case "StringValue":
		instance.StringValue = GongExtractString(valueExpr)
	case "XHTMLValue":
		instance.XHTMLValue = GongExtractString(valueExpr)
	case "IntValue":
		instance.IntValue = GongExtractInt(valueExpr)
	case "RealValue":
		instance.RealValue = GongExtractFloat(valueExpr)
	case "BoolValue":
		instance.BoolValue = GongExtractBool(valueExpr)
	case "DateValue":
		instance.DateValue = GongExtractString(valueExpr)
	case "EnumValues":
		GongUnmarshallSliceOfPointers(&instance.EnumValues, valueExpr, identifierMap)
	case "ComputedPrefix":
		instance.ComputedPrefix = GongExtractString(valueExpr)
	case "IsExpanded":
		instance.IsExpanded = GongExtractBool(valueExpr)
	}
	return nil
}

type DatatypeDefinitionUnmarshaller struct{}

func (u *DatatypeDefinitionUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(DatatypeDefinition), stage, identifier, instanceName, preserveOrder)
}

func (u *DatatypeDefinitionUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*DatatypeDefinition)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Identifier":
		instance.Identifier = GongExtractString(valueExpr)
	case "Description":
		instance.Description = GongExtractString(valueExpr)
	case "LastChange":
		instance.LastChange = GongExtractString(valueExpr)
	case "Kind":
		GongUnmarshallEnum(&instance.Kind, valueExpr)
	case "MaxLength":
		instance.MaxLength = GongExtractInt(valueExpr)
	case "Min":
		instance.Min = GongExtractInt(valueExpr)
	case "Max":
		instance.Max = GongExtractInt(valueExpr)
	case "Accuracy":
		instance.Accuracy = GongExtractInt(valueExpr)
	case "SpecifiedValues":
		GongUnmarshallSliceOfPointers(&instance.SpecifiedValues, valueExpr, identifierMap)
	case "ComputedPrefix":
		instance.ComputedPrefix = GongExtractString(valueExpr)
	case "IsExpanded":
		instance.IsExpanded = GongExtractBool(valueExpr)
	}
	return nil
}

type DiagramReqUnmarshaller struct{}

func (u *DiagramReqUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(DiagramReq), stage, identifier, instanceName, preserveOrder)
}

func (u *DiagramReqUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*DiagramReq)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Description":
		instance.Description = GongExtractString(valueExpr)
	case "ComputedPrefix":
		instance.ComputedPrefix = GongExtractString(valueExpr)
	case "IsExpanded":
		instance.IsExpanded = GongExtractBool(valueExpr)
	case "IsChecked":
		instance.IsChecked = GongExtractBool(valueExpr)
	case "IsEditable_":
		instance.IsEditable_ = GongExtractBool(valueExpr)
	case "IsShowPrefix":
		instance.IsShowPrefix = GongExtractBool(valueExpr)
	case "IsInAutoLayoutMode":
		instance.IsInAutoLayoutMode = GongExtractBool(valueExpr)
	case "Width":
		instance.Width = GongExtractFloat(valueExpr)
	case "Height":
		instance.Height = GongExtractFloat(valueExpr)
	case "DefaultBoxWidth":
		instance.DefaultBoxWidth = GongExtractFloat(valueExpr)
	case "DefaultBoxHeigth":
		instance.DefaultBoxHeigth = GongExtractFloat(valueExpr)
	case "SpecObjects":
		GongUnmarshallSliceOfPointers(&instance.SpecObjects, valueExpr, identifierMap)
	case "SpecObject_Shapes":
		GongUnmarshallSliceOfPointers(&instance.SpecObject_Shapes, valueExpr, identifierMap)
	case "SpecRelations":
		GongUnmarshallSliceOfPointers(&instance.SpecRelations, valueExpr, identifierMap)
	case "SpecRelation_Shapes":
		GongUnmarshallSliceOfPointers(&instance.SpecRelation_Shapes, valueExpr, identifierMap)
	case "IsSpecObjectsNodeExpanded":
		instance.IsSpecObjectsNodeExpanded = GongExtractBool(valueExpr)
	case "IsSpecRelationsNodeExpanded":
		instance.IsSpecRelationsNodeExpanded = GongExtractBool(valueExpr)
	}
	return nil
}

type EnumValueUnmarshaller struct{}

func (u *EnumValueUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(EnumValue), stage, identifier, instanceName, preserveOrder)
}

func (u *EnumValueUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*EnumValue)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Identifier":
		instance.Identifier = GongExtractString(valueExpr)
	case "Description":
		instance.Description = GongExtractString(valueExpr)
	case "LastChange":
		instance.LastChange = GongExtractString(valueExpr)
	case "Key":
		instance.Key = GongExtractInt(valueExpr)
	case "OtherContent":
		instance.OtherContent = GongExtractString(valueExpr)
	case "ComputedPrefix":
		instance.ComputedPrefix = GongExtractString(valueExpr)
	case "IsExpanded":
		instance.IsExpanded = GongExtractBool(valueExpr)
	}
	return nil
}

type LibraryUnmarshaller struct{}

func (u *LibraryUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(Library), stage, identifier, instanceName, preserveOrder)
}

func (u *LibraryUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*Library)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Description":
		instance.Description = GongExtractString(valueExpr)
	case "Identifier":
		instance.Identifier = GongExtractString(valueExpr)
	case "Title":
		instance.Title = GongExtractString(valueExpr)
	case "Comment":
		instance.Comment = GongExtractString(valueExpr)
	case "CreationTime":
		instance.CreationTime = GongExtractString(valueExpr)
	case "RepositoryID":
		instance.RepositoryID = GongExtractString(valueExpr)
	case "ReqIFToolID":
		instance.ReqIFToolID = GongExtractString(valueExpr)
	case "ReqIFVersion":
		instance.ReqIFVersion = GongExtractString(valueExpr)
	case "SourceToolID":
		instance.SourceToolID = GongExtractString(valueExpr)
	case "ComputedPrefix":
		instance.ComputedPrefix = GongExtractString(valueExpr)
	case "IsExpanded":
		instance.IsExpanded = GongExtractBool(valueExpr)
	case "SubLibraries":
		GongUnmarshallSliceOfPointers(&instance.SubLibraries, valueExpr, identifierMap)
	case "DatatypeDefinitions":
		GongUnmarshallSliceOfPointers(&instance.DatatypeDefinitions, valueExpr, identifierMap)
	case "SpecObjectTypes":
		GongUnmarshallSliceOfPointers(&instance.SpecObjectTypes, valueExpr, identifierMap)
	case "SpecificationTypes":
		GongUnmarshallSliceOfPointers(&instance.SpecificationTypes, valueExpr, identifierMap)
	case "SpecRelationTypes":
		GongUnmarshallSliceOfPointers(&instance.SpecRelationTypes, valueExpr, identifierMap)
	case "SpecObjects":
		GongUnmarshallSliceOfPointers(&instance.SpecObjects, valueExpr, identifierMap)
	case "SpecRelations":
		GongUnmarshallSliceOfPointers(&instance.SpecRelations, valueExpr, identifierMap)
	case "Specifications":
		GongUnmarshallSliceOfPointers(&instance.Specifications, valueExpr, identifierMap)
	case "Diagrams":
		GongUnmarshallSliceOfPointers(&instance.Diagrams, valueExpr, identifierMap)
	case "IsRootLibrary":
		instance.IsRootLibrary = GongExtractBool(valueExpr)
	case "NbPixPerCharacter":
		instance.NbPixPerCharacter = GongExtractFloat(valueExpr)
	case "LogoSVGFile":
		instance.LogoSVGFile = GongExtractString(valueExpr)
	case "IsSubLibrariesNodeExpanded":
		instance.IsSubLibrariesNodeExpanded = GongExtractBool(valueExpr)
	case "SubLibrariesWhoseNodeIsExpanded":
		GongUnmarshallSliceOfPointers(&instance.SubLibrariesWhoseNodeIsExpanded, valueExpr, identifierMap)
	case "IsSpecificationsNodeExpanded":
		instance.IsSpecificationsNodeExpanded = GongExtractBool(valueExpr)
	case "SpecificationsWhoseNodeIsExpanded":
		GongUnmarshallSliceOfPointers(&instance.SpecificationsWhoseNodeIsExpanded, valueExpr, identifierMap)
	case "IsSpecObjectsNodeExpanded":
		instance.IsSpecObjectsNodeExpanded = GongExtractBool(valueExpr)
	case "SpecObjectsWhoseNodeIsExpanded":
		GongUnmarshallSliceOfPointers(&instance.SpecObjectsWhoseNodeIsExpanded, valueExpr, identifierMap)
	case "IsSpecRelationsNodeExpanded":
		instance.IsSpecRelationsNodeExpanded = GongExtractBool(valueExpr)
	case "SpecRelationsWhoseNodeIsExpanded":
		GongUnmarshallSliceOfPointers(&instance.SpecRelationsWhoseNodeIsExpanded, valueExpr, identifierMap)
	case "IsSpecTypesNodeExpanded":
		instance.IsSpecTypesNodeExpanded = GongExtractBool(valueExpr)
	case "SpecObjectTypesNodeExpanded":
		GongUnmarshallSliceOfPointers(&instance.SpecObjectTypesNodeExpanded, valueExpr, identifierMap)
	case "SpecificationTypesExpanded":
		GongUnmarshallSliceOfPointers(&instance.SpecificationTypesExpanded, valueExpr, identifierMap)
	case "SpecRelationTypesNodeExpanded":
		GongUnmarshallSliceOfPointers(&instance.SpecRelationTypesNodeExpanded, valueExpr, identifierMap)
	case "IsDatatypesNodeExpanded":
		instance.IsDatatypesNodeExpanded = GongExtractBool(valueExpr)
	case "DatatypesWhoseNodeIsExpanded":
		GongUnmarshallSliceOfPointers(&instance.DatatypesWhoseNodeIsExpanded, valueExpr, identifierMap)
	case "IsDiagramsNodeExpanded":
		instance.IsDiagramsNodeExpanded = GongExtractBool(valueExpr)
	case "DiagramsWhoseNodeIsExpanded":
		GongUnmarshallSliceOfPointers(&instance.DiagramsWhoseNodeIsExpanded, valueExpr, identifierMap)
	}
	return nil
}

type SpecHierarchyUnmarshaller struct{}

func (u *SpecHierarchyUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(SpecHierarchy), stage, identifier, instanceName, preserveOrder)
}

func (u *SpecHierarchyUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*SpecHierarchy)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Identifier":
		instance.Identifier = GongExtractString(valueExpr)
	case "Description":
		instance.Description = GongExtractString(valueExpr)
	case "LastChange":
		instance.LastChange = GongExtractString(valueExpr)
	case "IsEditable":
		instance.IsEditable = GongExtractBool(valueExpr)
	case "IsTableInternal":
		instance.IsTableInternal = GongExtractBool(valueExpr)
	case "Object":
		GongUnmarshallPointer(&instance.Object, valueExpr, identifierMap)
	case "Children":
		GongUnmarshallSliceOfPointers(&instance.Children, valueExpr, identifierMap)
	case "IsChildrenNodeExpanded":
		instance.IsChildrenNodeExpanded = GongExtractBool(valueExpr)
	case "ChildrenWhoseNodeIsExpanded":
		GongUnmarshallSliceOfPointers(&instance.ChildrenWhoseNodeIsExpanded, valueExpr, identifierMap)
	case "ComputedPrefix":
		instance.ComputedPrefix = GongExtractString(valueExpr)
	case "IsExpanded":
		instance.IsExpanded = GongExtractBool(valueExpr)
	}
	return nil
}

type SpecObjectUnmarshaller struct{}

func (u *SpecObjectUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(SpecObject), stage, identifier, instanceName, preserveOrder)
}

func (u *SpecObjectUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*SpecObject)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Identifier":
		instance.Identifier = GongExtractString(valueExpr)
	case "Description":
		instance.Description = GongExtractString(valueExpr)
	case "LastChange":
		instance.LastChange = GongExtractString(valueExpr)
	case "Type":
		GongUnmarshallPointer(&instance.Type, valueExpr, identifierMap)
	case "PUID":
		instance.PUID = GongExtractString(valueExpr)
	case "ChapterName":
		instance.ChapterName = GongExtractString(valueExpr)
	case "Text":
		instance.Text = GongExtractString(valueExpr)
	case "Values":
		GongUnmarshallSliceOfPointers(&instance.Values, valueExpr, identifierMap)
	case "IF_to_allocations":
		GongUnmarshallSliceOfInterfaces(&instance.IF_to_allocations, valueExpr, identifierMap)
	case "IF_to_verifications":
		GongUnmarshallSliceOfInterfaces(&instance.IF_to_verifications, valueExpr, identifierMap)
	case "ComputedPrefix":
		instance.ComputedPrefix = GongExtractString(valueExpr)
	case "IsExpanded":
		instance.IsExpanded = GongExtractBool(valueExpr)
	case "LayoutDirection":
		GongUnmarshallEnum(&instance.LayoutDirection, valueExpr)
	}
	return nil
}

type SpecObjectShapeUnmarshaller struct{}

func (u *SpecObjectShapeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(SpecObjectShape), stage, identifier, instanceName, preserveOrder)
}

func (u *SpecObjectShapeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*SpecObjectShape)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "SpecObject":
		GongUnmarshallPointer(&instance.SpecObject, valueExpr, identifierMap)
	case "X":
		instance.X = GongExtractFloat(valueExpr)
	case "Y":
		instance.Y = GongExtractFloat(valueExpr)
	case "Width":
		instance.Width = GongExtractFloat(valueExpr)
	case "Height":
		instance.Height = GongExtractFloat(valueExpr)
	case "IsHidden":
		instance.IsHidden = GongExtractBool(valueExpr)
	case "IsPresentationOverridden":
		instance.IsPresentationOverridden = GongExtractBool(valueExpr)
	case "Color":
		instance.Color = GongExtractString(valueExpr)
	case "FillOpacity":
		instance.FillOpacity = GongExtractFloat(valueExpr)
	case "Stroke":
		instance.Stroke = GongExtractString(valueExpr)
	case "StrokeWidth":
		instance.StrokeWidth = GongExtractFloat(valueExpr)
	case "StrokeOpacity":
		instance.StrokeOpacity = GongExtractFloat(valueExpr)
	case "StrokeDashArray":
		instance.StrokeDashArray = GongExtractString(valueExpr)
	case "RX":
		instance.RX = GongExtractFloat(valueExpr)
	case "FontSize":
		instance.FontSize = GongExtractString(valueExpr)
	case "FontWeight":
		instance.FontWeight = GongExtractString(valueExpr)
	case "FontColor":
		instance.FontColor = GongExtractString(valueExpr)
	case "IsLayoutDirectionDifferent":
		instance.IsLayoutDirectionDifferent = GongExtractBool(valueExpr)
	}
	return nil
}

type SpecObjectTypeUnmarshaller struct{}

func (u *SpecObjectTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(SpecObjectType), stage, identifier, instanceName, preserveOrder)
}

func (u *SpecObjectTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*SpecObjectType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Identifier":
		instance.Identifier = GongExtractString(valueExpr)
	case "Description":
		instance.Description = GongExtractString(valueExpr)
	case "LastChange":
		instance.LastChange = GongExtractString(valueExpr)
	case "SpecAttributes":
		GongUnmarshallSliceOfPointers(&instance.SpecAttributes, valueExpr, identifierMap)
	case "IsNodeExpanded":
		instance.IsNodeExpanded = GongExtractBool(valueExpr)
	case "ShowIdentifier":
		instance.ShowIdentifier = GongExtractBool(valueExpr)
	case "ShowName":
		instance.ShowName = GongExtractBool(valueExpr)
	case "ShowRelations":
		instance.ShowRelations = GongExtractBool(valueExpr)
	case "IsHeading":
		instance.IsHeading = GongExtractBool(valueExpr)
	case "ComputedPrefix":
		instance.ComputedPrefix = GongExtractString(valueExpr)
	case "IsExpanded":
		instance.IsExpanded = GongExtractBool(valueExpr)
	}
	return nil
}

type SpecRelationUnmarshaller struct{}

func (u *SpecRelationUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(SpecRelation), stage, identifier, instanceName, preserveOrder)
}

func (u *SpecRelationUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*SpecRelation)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Identifier":
		instance.Identifier = GongExtractString(valueExpr)
	case "Description":
		instance.Description = GongExtractString(valueExpr)
	case "LastChange":
		instance.LastChange = GongExtractString(valueExpr)
	case "Type":
		GongUnmarshallPointer(&instance.Type, valueExpr, identifierMap)
	case "Source":
		GongUnmarshallPointer(&instance.Source, valueExpr, identifierMap)
	case "Target":
		GongUnmarshallPointer(&instance.Target, valueExpr, identifierMap)
	case "Values":
		GongUnmarshallSliceOfPointers(&instance.Values, valueExpr, identifierMap)
	case "ComputedPrefix":
		instance.ComputedPrefix = GongExtractString(valueExpr)
	case "IsExpanded":
		instance.IsExpanded = GongExtractBool(valueExpr)
	}
	return nil
}

type SpecRelationShapeUnmarshaller struct{}

func (u *SpecRelationShapeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(SpecRelationShape), stage, identifier, instanceName, preserveOrder)
}

func (u *SpecRelationShapeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*SpecRelationShape)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "SpecRelation":
		GongUnmarshallPointer(&instance.SpecRelation, valueExpr, identifierMap)
	case "Start":
		GongUnmarshallPointer(&instance.Start, valueExpr, identifierMap)
	case "End":
		GongUnmarshallPointer(&instance.End, valueExpr, identifierMap)
	case "StartRatio":
		instance.StartRatio = GongExtractFloat(valueExpr)
	case "EndRatio":
		instance.EndRatio = GongExtractFloat(valueExpr)
	case "StartOrientation":
		GongUnmarshallEnum(&instance.StartOrientation, valueExpr)
	case "EndOrientation":
		GongUnmarshallEnum(&instance.EndOrientation, valueExpr)
	case "CornerOffsetRatio":
		instance.CornerOffsetRatio = GongExtractFloat(valueExpr)
	case "IsHidden":
		instance.IsHidden = GongExtractBool(valueExpr)
	case "IsPresentationOverridden":
		instance.IsPresentationOverridden = GongExtractBool(valueExpr)
	case "Stroke":
		instance.Stroke = GongExtractString(valueExpr)
	case "StrokeWidth":
		instance.StrokeWidth = GongExtractFloat(valueExpr)
	case "StrokeOpacity":
		instance.StrokeOpacity = GongExtractFloat(valueExpr)
	case "StrokeDashArray":
		instance.StrokeDashArray = GongExtractString(valueExpr)
	case "FontSize":
		instance.FontSize = GongExtractString(valueExpr)
	case "FontColor":
		instance.FontColor = GongExtractString(valueExpr)
	}
	return nil
}

type SpecRelationTypeUnmarshaller struct{}

func (u *SpecRelationTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(SpecRelationType), stage, identifier, instanceName, preserveOrder)
}

func (u *SpecRelationTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*SpecRelationType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Identifier":
		instance.Identifier = GongExtractString(valueExpr)
	case "Description":
		instance.Description = GongExtractString(valueExpr)
	case "LastChange":
		instance.LastChange = GongExtractString(valueExpr)
	case "SpecAttributes":
		GongUnmarshallSliceOfPointers(&instance.SpecAttributes, valueExpr, identifierMap)
	case "ComputedPrefix":
		instance.ComputedPrefix = GongExtractString(valueExpr)
	case "IsExpanded":
		instance.IsExpanded = GongExtractBool(valueExpr)
	}
	return nil
}

type SpecificationUnmarshaller struct{}

func (u *SpecificationUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(Specification), stage, identifier, instanceName, preserveOrder)
}

func (u *SpecificationUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*Specification)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Identifier":
		instance.Identifier = GongExtractString(valueExpr)
	case "Description":
		instance.Description = GongExtractString(valueExpr)
	case "LastChange":
		instance.LastChange = GongExtractString(valueExpr)
	case "Type":
		GongUnmarshallPointer(&instance.Type, valueExpr, identifierMap)
	case "Children":
		GongUnmarshallSliceOfPointers(&instance.Children, valueExpr, identifierMap)
	case "Values":
		GongUnmarshallSliceOfPointers(&instance.Values, valueExpr, identifierMap)
	case "IsChildrenNodeExpanded":
		instance.IsChildrenNodeExpanded = GongExtractBool(valueExpr)
	case "ChildrenWhoseNodeIsExpanded":
		GongUnmarshallSliceOfPointers(&instance.ChildrenWhoseNodeIsExpanded, valueExpr, identifierMap)
	case "IsNodeExpanded":
		instance.IsNodeExpanded = GongExtractBool(valueExpr)
	case "IsSelected":
		instance.IsSelected = GongExtractBool(valueExpr)
	case "IsWithHeadingNumbering":
		instance.IsWithHeadingNumbering = GongExtractBool(valueExpr)
	case "ComputedPrefix":
		instance.ComputedPrefix = GongExtractString(valueExpr)
	case "IsExpanded":
		instance.IsExpanded = GongExtractBool(valueExpr)
	}
	return nil
}

type SpecificationTypeUnmarshaller struct{}

func (u *SpecificationTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(SpecificationType), stage, identifier, instanceName, preserveOrder)
}

func (u *SpecificationTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*SpecificationType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Identifier":
		instance.Identifier = GongExtractString(valueExpr)
	case "Description":
		instance.Description = GongExtractString(valueExpr)
	case "LastChange":
		instance.LastChange = GongExtractString(valueExpr)
	case "SpecAttributes":
		GongUnmarshallSliceOfPointers(&instance.SpecAttributes, valueExpr, identifierMap)
	case "ComputedPrefix":
		instance.ComputedPrefix = GongExtractString(valueExpr)
	case "IsExpanded":
		instance.IsExpanded = GongExtractBool(valueExpr)
	}
	return nil
}
