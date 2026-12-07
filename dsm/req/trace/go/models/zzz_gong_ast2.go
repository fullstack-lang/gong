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
	req "github.com/fullstack-lang/gong/dsm/req/go/models"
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

// ParseAstOwnDirectory parses only this stage's own file (stage_trace.go) inside dirPath
func (stage *Stage) ParseAstOwnDirectory(dirPath string, preserveOrder bool) error {
	stageFilePath := filepath.Join(dirPath, "stage_trace.go")
	if _, err := os.Stat(stageFilePath); os.IsNotExist(err) {
		return nil
	}
	inFile, fset, err := gong_runtime.ParseAstFile(stageFilePath)
	if err != nil {
		return err
	}
	return stage.ParseAstFileFromAst(inFile, fset, preserveOrder)
}

// ParseAstOwnDirectoryFiles parses only this stage's own file (stage_trace.go) from an in-memory directory map
func (stage *Stage) ParseAstOwnDirectoryFiles(files map[string][]byte, preserveOrder bool) error {
	raw, ok := files["stage_trace.go"]
	if !ok {
		return nil
	}
	fset := token.NewFileSet()
	inFile, err := parser.ParseFile(fset, "stage_trace.go", raw, parser.ParseComments)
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
	if tmpStage.ReqStage != nil && stage.ReqStage != nil {
		for _, inst := range tmpStage.ReqStage.GetInstancesByOrder[*req.AttributeDefinition]() {
			if exp := tmpStage.ReqStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.ReqStage.IsExternalInstance(inst) {
				ord := tmpStage.ReqStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.ReqStage, 1000000+ord)
				stage.ReqStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.ReqStage.GetInstancesByOrder[*req.AttributeValue]() {
			if exp := tmpStage.ReqStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.ReqStage.IsExternalInstance(inst) {
				ord := tmpStage.ReqStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.ReqStage, 1000000+ord)
				stage.ReqStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.ReqStage.GetInstancesByOrder[*req.DatatypeDefinition]() {
			if exp := tmpStage.ReqStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.ReqStage.IsExternalInstance(inst) {
				ord := tmpStage.ReqStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.ReqStage, 1000000+ord)
				stage.ReqStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.ReqStage.GetInstancesByOrder[*req.DiagramReq]() {
			if exp := tmpStage.ReqStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.ReqStage.IsExternalInstance(inst) {
				ord := tmpStage.ReqStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.ReqStage, 1000000+ord)
				stage.ReqStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.ReqStage.GetInstancesByOrder[*req.EnumValue]() {
			if exp := tmpStage.ReqStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.ReqStage.IsExternalInstance(inst) {
				ord := tmpStage.ReqStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.ReqStage, 1000000+ord)
				stage.ReqStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.ReqStage.GetInstancesByOrder[*req.Library]() {
			if exp := tmpStage.ReqStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.ReqStage.IsExternalInstance(inst) {
				ord := tmpStage.ReqStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.ReqStage, 1000000+ord)
				stage.ReqStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.ReqStage.GetInstancesByOrder[*req.SpecHierarchy]() {
			if exp := tmpStage.ReqStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.ReqStage.IsExternalInstance(inst) {
				ord := tmpStage.ReqStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.ReqStage, 1000000+ord)
				stage.ReqStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.ReqStage.GetInstancesByOrder[*req.SpecObject]() {
			if exp := tmpStage.ReqStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.ReqStage.IsExternalInstance(inst) {
				ord := tmpStage.ReqStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.ReqStage, 1000000+ord)
				stage.ReqStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.ReqStage.GetInstancesByOrder[*req.SpecObjectShape]() {
			if exp := tmpStage.ReqStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.ReqStage.IsExternalInstance(inst) {
				ord := tmpStage.ReqStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.ReqStage, 1000000+ord)
				stage.ReqStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.ReqStage.GetInstancesByOrder[*req.SpecObjectType]() {
			if exp := tmpStage.ReqStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.ReqStage.IsExternalInstance(inst) {
				ord := tmpStage.ReqStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.ReqStage, 1000000+ord)
				stage.ReqStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.ReqStage.GetInstancesByOrder[*req.SpecRelation]() {
			if exp := tmpStage.ReqStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.ReqStage.IsExternalInstance(inst) {
				ord := tmpStage.ReqStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.ReqStage, 1000000+ord)
				stage.ReqStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.ReqStage.GetInstancesByOrder[*req.SpecRelationShape]() {
			if exp := tmpStage.ReqStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.ReqStage.IsExternalInstance(inst) {
				ord := tmpStage.ReqStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.ReqStage, 1000000+ord)
				stage.ReqStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.ReqStage.GetInstancesByOrder[*req.SpecRelationType]() {
			if exp := tmpStage.ReqStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.ReqStage.IsExternalInstance(inst) {
				ord := tmpStage.ReqStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.ReqStage, 1000000+ord)
				stage.ReqStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.ReqStage.GetInstancesByOrder[*req.Specification]() {
			if exp := tmpStage.ReqStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.ReqStage.IsExternalInstance(inst) {
				ord := tmpStage.ReqStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.ReqStage, 1000000+ord)
				stage.ReqStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.ReqStage.GetInstancesByOrder[*req.SpecificationType]() {
			if exp := tmpStage.ReqStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.ReqStage.IsExternalInstance(inst) {
				ord := tmpStage.ReqStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.ReqStage, 1000000+ord)
				stage.ReqStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		stage.ReqStage.RecomputeOrders()
		stage.ReqStage.ResetMapStrings()
	}
	if tmpStage != nil && stage != nil {
		for _, inst := range tmpStage.GetInstancesByOrder[*ArchitecturalAllocation]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*VerificationCase]() {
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
		"github.com/fullstack-lang/gong/dsm/req/trace/go/models": true,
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
	if stage.ReqStage != nil {
		if err := stage.ReqStage.ParseAstOwnDirectory(dirPath, preserveOrder); err != nil {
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
	if stage.ReqStage != nil {
		if err := stage.ReqStage.ParseAstOwnDirectoryFiles(files, preserveOrder); err != nil {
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
		case "github.com/fullstack-lang/gong/dsm/req/go/models":
			aliasToCanonical[alias] = "req"
		case "github.com/fullstack-lang/gong/dsm/req/trace/go/models":
			aliasToCanonical[alias] = "models"
		}
	}
	_ = importPathToFileAlias

	identifierMap := make(map[string]any)

	if stage.ReqStage != nil {
		for _, instance := range stage.ReqStage.GetInstances() {
			identifierMap[strings.Replace(instance.GongGetIdentifier(stage.ReqStage), "__models__", "__req__", 1)] = instance
			if expIdent := stage.ReqStage.GetInstanceExportIdent(instance); expIdent != "" {
				identifierMap[expIdent] = instance
			}
			if extRef, isExt := stage.ReqStage.GetExternalExport(instance); isExt {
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
			identifierMap[strings.Replace(instance.GongGetIdentifier(stage), "__models__", "__trace__", 1)] = instance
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
		} else if pkgAlias == "" || pkgAlias == "models" || pkgAlias == "trace" || len(inFile.Imports) == 0 {
			pkgAlias = "models"
		}
		switch pkgAlias {
		case "req":
			switch ev.StructName {
			case "AttributeDefinition":
				if ev.IsTombstone {
					if stage.ReqStage != nil {
						stage.ReqStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.ReqStage.AttributeDefinitionOrder {
							stage.ReqStage.AttributeDefinitionOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(req.AttributeDefinition)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.ReqStage != nil {
						stage.ReqStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.ReqStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AttributeValue":
				if ev.IsTombstone {
					if stage.ReqStage != nil {
						stage.ReqStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.ReqStage.AttributeValueOrder {
							stage.ReqStage.AttributeValueOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(req.AttributeValue)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.ReqStage != nil {
						stage.ReqStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.ReqStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "DatatypeDefinition":
				if ev.IsTombstone {
					if stage.ReqStage != nil {
						stage.ReqStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.ReqStage.DatatypeDefinitionOrder {
							stage.ReqStage.DatatypeDefinitionOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(req.DatatypeDefinition)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.ReqStage != nil {
						stage.ReqStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.ReqStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "DiagramReq":
				if ev.IsTombstone {
					if stage.ReqStage != nil {
						stage.ReqStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.ReqStage.DiagramReqOrder {
							stage.ReqStage.DiagramReqOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(req.DiagramReq)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.ReqStage != nil {
						stage.ReqStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.ReqStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "EnumValue":
				if ev.IsTombstone {
					if stage.ReqStage != nil {
						stage.ReqStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.ReqStage.EnumValueOrder {
							stage.ReqStage.EnumValueOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(req.EnumValue)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.ReqStage != nil {
						stage.ReqStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.ReqStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "Library":
				if ev.IsTombstone {
					if stage.ReqStage != nil {
						stage.ReqStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.ReqStage.LibraryOrder {
							stage.ReqStage.LibraryOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(req.Library)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.ReqStage != nil {
						stage.ReqStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.ReqStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "SpecHierarchy":
				if ev.IsTombstone {
					if stage.ReqStage != nil {
						stage.ReqStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.ReqStage.SpecHierarchyOrder {
							stage.ReqStage.SpecHierarchyOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(req.SpecHierarchy)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.ReqStage != nil {
						stage.ReqStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.ReqStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "SpecObject":
				if ev.IsTombstone {
					if stage.ReqStage != nil {
						stage.ReqStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.ReqStage.SpecObjectOrder {
							stage.ReqStage.SpecObjectOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(req.SpecObject)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.ReqStage != nil {
						stage.ReqStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.ReqStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "SpecObjectShape":
				if ev.IsTombstone {
					if stage.ReqStage != nil {
						stage.ReqStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.ReqStage.SpecObjectShapeOrder {
							stage.ReqStage.SpecObjectShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(req.SpecObjectShape)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.ReqStage != nil {
						stage.ReqStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.ReqStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "SpecObjectType":
				if ev.IsTombstone {
					if stage.ReqStage != nil {
						stage.ReqStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.ReqStage.SpecObjectTypeOrder {
							stage.ReqStage.SpecObjectTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(req.SpecObjectType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.ReqStage != nil {
						stage.ReqStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.ReqStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "SpecRelation":
				if ev.IsTombstone {
					if stage.ReqStage != nil {
						stage.ReqStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.ReqStage.SpecRelationOrder {
							stage.ReqStage.SpecRelationOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(req.SpecRelation)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.ReqStage != nil {
						stage.ReqStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.ReqStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "SpecRelationShape":
				if ev.IsTombstone {
					if stage.ReqStage != nil {
						stage.ReqStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.ReqStage.SpecRelationShapeOrder {
							stage.ReqStage.SpecRelationShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(req.SpecRelationShape)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.ReqStage != nil {
						stage.ReqStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.ReqStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "SpecRelationType":
				if ev.IsTombstone {
					if stage.ReqStage != nil {
						stage.ReqStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.ReqStage.SpecRelationTypeOrder {
							stage.ReqStage.SpecRelationTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(req.SpecRelationType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.ReqStage != nil {
						stage.ReqStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.ReqStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "Specification":
				if ev.IsTombstone {
					if stage.ReqStage != nil {
						stage.ReqStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.ReqStage.SpecificationOrder {
							stage.ReqStage.SpecificationOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(req.Specification)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.ReqStage != nil {
						stage.ReqStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.ReqStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "SpecificationType":
				if ev.IsTombstone {
					if stage.ReqStage != nil {
						stage.ReqStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.ReqStage.SpecificationTypeOrder {
							stage.ReqStage.SpecificationTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(req.SpecificationType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.ReqStage != nil {
						stage.ReqStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.ReqStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			}
		case "models":
			switch ev.StructName {
			case "ArchitecturalAllocation":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.ArchitecturalAllocationOrder {
							stage.ArchitecturalAllocationOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(ArchitecturalAllocation)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "VerificationCase":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.VerificationCaseOrder {
							stage.VerificationCaseOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(VerificationCase)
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
		case *req.AttributeDefinition:
			if stage.ReqStage != nil {
				__gong__stageExportedInit(preInst, stage.ReqStage, localIdent, expIdent, preserveOrder)
			}
		case *req.AttributeValue:
			if stage.ReqStage != nil {
				__gong__stageExportedInit(preInst, stage.ReqStage, localIdent, expIdent, preserveOrder)
			}
		case *req.DatatypeDefinition:
			if stage.ReqStage != nil {
				__gong__stageExportedInit(preInst, stage.ReqStage, localIdent, expIdent, preserveOrder)
			}
		case *req.DiagramReq:
			if stage.ReqStage != nil {
				__gong__stageExportedInit(preInst, stage.ReqStage, localIdent, expIdent, preserveOrder)
			}
		case *req.EnumValue:
			if stage.ReqStage != nil {
				__gong__stageExportedInit(preInst, stage.ReqStage, localIdent, expIdent, preserveOrder)
			}
		case *req.Library:
			if stage.ReqStage != nil {
				__gong__stageExportedInit(preInst, stage.ReqStage, localIdent, expIdent, preserveOrder)
			}
		case *req.SpecHierarchy:
			if stage.ReqStage != nil {
				__gong__stageExportedInit(preInst, stage.ReqStage, localIdent, expIdent, preserveOrder)
			}
		case *req.SpecObject:
			if stage.ReqStage != nil {
				__gong__stageExportedInit(preInst, stage.ReqStage, localIdent, expIdent, preserveOrder)
			}
		case *req.SpecObjectShape:
			if stage.ReqStage != nil {
				__gong__stageExportedInit(preInst, stage.ReqStage, localIdent, expIdent, preserveOrder)
			}
		case *req.SpecObjectType:
			if stage.ReqStage != nil {
				__gong__stageExportedInit(preInst, stage.ReqStage, localIdent, expIdent, preserveOrder)
			}
		case *req.SpecRelation:
			if stage.ReqStage != nil {
				__gong__stageExportedInit(preInst, stage.ReqStage, localIdent, expIdent, preserveOrder)
			}
		case *req.SpecRelationShape:
			if stage.ReqStage != nil {
				__gong__stageExportedInit(preInst, stage.ReqStage, localIdent, expIdent, preserveOrder)
			}
		case *req.SpecRelationType:
			if stage.ReqStage != nil {
				__gong__stageExportedInit(preInst, stage.ReqStage, localIdent, expIdent, preserveOrder)
			}
		case *req.Specification:
			if stage.ReqStage != nil {
				__gong__stageExportedInit(preInst, stage.ReqStage, localIdent, expIdent, preserveOrder)
			}
		case *req.SpecificationType:
			if stage.ReqStage != nil {
				__gong__stageExportedInit(preInst, stage.ReqStage, localIdent, expIdent, preserveOrder)
			}
		case *ArchitecturalAllocation:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *VerificationCase:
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
					} else if pkgAlias == "" || pkgAlias == "models" || pkgAlias == "trace" || len(inFile.Imports) == 0 {
						pkgAlias = "models"
					}

					switch pkgAlias {
			case "req":
				switch typeName {
				case "AttributeDefinition":
					identifierMap[ident.Name] = __gong__stageSetInit(new(req.AttributeDefinition), stage.ReqStage, ident.Name, instanceName, preserveOrder)
				case "AttributeValue":
					identifierMap[ident.Name] = __gong__stageSetInit(new(req.AttributeValue), stage.ReqStage, ident.Name, instanceName, preserveOrder)
				case "DatatypeDefinition":
					identifierMap[ident.Name] = __gong__stageSetInit(new(req.DatatypeDefinition), stage.ReqStage, ident.Name, instanceName, preserveOrder)
				case "DiagramReq":
					identifierMap[ident.Name] = __gong__stageSetInit(new(req.DiagramReq), stage.ReqStage, ident.Name, instanceName, preserveOrder)
				case "EnumValue":
					identifierMap[ident.Name] = __gong__stageSetInit(new(req.EnumValue), stage.ReqStage, ident.Name, instanceName, preserveOrder)
				case "Library":
					identifierMap[ident.Name] = __gong__stageSetInit(new(req.Library), stage.ReqStage, ident.Name, instanceName, preserveOrder)
				case "SpecHierarchy":
					identifierMap[ident.Name] = __gong__stageSetInit(new(req.SpecHierarchy), stage.ReqStage, ident.Name, instanceName, preserveOrder)
				case "SpecObject":
					identifierMap[ident.Name] = __gong__stageSetInit(new(req.SpecObject), stage.ReqStage, ident.Name, instanceName, preserveOrder)
				case "SpecObjectShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(req.SpecObjectShape), stage.ReqStage, ident.Name, instanceName, preserveOrder)
				case "SpecObjectType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(req.SpecObjectType), stage.ReqStage, ident.Name, instanceName, preserveOrder)
				case "SpecRelation":
					identifierMap[ident.Name] = __gong__stageSetInit(new(req.SpecRelation), stage.ReqStage, ident.Name, instanceName, preserveOrder)
				case "SpecRelationShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(req.SpecRelationShape), stage.ReqStage, ident.Name, instanceName, preserveOrder)
				case "SpecRelationType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(req.SpecRelationType), stage.ReqStage, ident.Name, instanceName, preserveOrder)
				case "Specification":
					identifierMap[ident.Name] = __gong__stageSetInit(new(req.Specification), stage.ReqStage, ident.Name, instanceName, preserveOrder)
				case "SpecificationType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(req.SpecificationType), stage.ReqStage, ident.Name, instanceName, preserveOrder)
				}
			case "models":
				switch typeName {
				case "ArchitecturalAllocation":
					identifierMap[ident.Name] = __gong__stageSetInit(new(ArchitecturalAllocation), stage, ident.Name, instanceName, preserveOrder)
				case "VerificationCase":
					identifierMap[ident.Name] = __gong__stageSetInit(new(VerificationCase), stage, ident.Name, instanceName, preserveOrder)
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
				case *req.AttributeDefinition:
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
				case *req.AttributeValue:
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
				case *req.DatatypeDefinition:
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
				case *req.DiagramReq:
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
				case *req.EnumValue:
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
				case *req.Library:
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
				case *req.SpecHierarchy:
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
				case *req.SpecObject:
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
				case *req.SpecObjectShape:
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
				case *req.SpecObjectType:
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
				case *req.SpecRelation:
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
				case *req.SpecRelationShape:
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
				case *req.SpecRelationType:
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
				case *req.Specification:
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
				case *req.SpecificationType:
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
				case *ArchitecturalAllocation:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Subsystem":
						inst.Subsystem = GongExtractString(rhs)
					case "Rationale":
						inst.Rationale = GongExtractString(rhs)
					case "Requirement":
						__gong__assignPointer(&inst.Requirement, rhs, identifierMap)
					}
				case *VerificationCase:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Method":
						GongUnmarshallEnum(&inst.Method, rhs)
					case "Procedure":
						inst.Procedure = GongExtractString(rhs)
					case "VerifiedRequirements":
						__gong__assignSliceOfPointers(&inst.VerifiedRequirements, rhs, identifierMap)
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
								if inst, ok := instance.(req.GongstructIF); ok && stage.ReqStage != nil {
									inst.UnstageVoid(stage.ReqStage)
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
	if stage.ReqStage != nil {
		stage.ReqStage.ResetMapStrings()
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
type ArchitecturalAllocationUnmarshaller struct{}

func (u *ArchitecturalAllocationUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(ArchitecturalAllocation), stage, identifier, instanceName, preserveOrder)
}

func (u *ArchitecturalAllocationUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*ArchitecturalAllocation)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Subsystem":
		instance.Subsystem = GongExtractString(valueExpr)
	case "Rationale":
		instance.Rationale = GongExtractString(valueExpr)
	}
	return nil
}

type VerificationCaseUnmarshaller struct{}

func (u *VerificationCaseUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(VerificationCase), stage, identifier, instanceName, preserveOrder)
}

func (u *VerificationCaseUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*VerificationCase)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Method":
		GongUnmarshallEnum(&instance.Method, valueExpr)
	case "Procedure":
		instance.Procedure = GongExtractString(valueExpr)
	}
	return nil
}
