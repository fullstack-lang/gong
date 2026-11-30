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

// ParseAstOwnDirectory parses only this stage's own file (stage_xsd.go) inside dirPath
func (stage *Stage) ParseAstOwnDirectory(dirPath string, preserveOrder bool) error {
	stageFilePath := filepath.Join(dirPath, "stage_xsd.go")
	if _, err := os.Stat(stageFilePath); os.IsNotExist(err) {
		return nil
	}
	inFile, fset, err := gong_runtime.ParseAstFile(stageFilePath)
	if err != nil {
		return err
	}
	return stage.ParseAstFileFromAst(inFile, fset, preserveOrder)
}

// ParseAstOwnDirectoryFiles parses only this stage's own file (stage_xsd.go) from an in-memory directory map
func (stage *Stage) ParseAstOwnDirectoryFiles(files map[string][]byte, preserveOrder bool) error {
	raw, ok := files["stage_xsd.go"]
	if !ok {
		return nil
	}
	fset := token.NewFileSet()
	inFile, err := parser.ParseFile(fset, "stage_xsd.go", raw, parser.ParseComments)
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
		for _, inst := range tmpStage.GetInstancesByOrder[*All]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*Annotation]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*Attribute]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*AttributeGroup]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*Choice]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*ComplexContent]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*ComplexType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*Documentation]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*Element]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*Enumeration]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*Extension]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*FieldXPath]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*FractionDigit]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*Group]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*Key]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*KeyRef]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*Length]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*List]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*MaxExclusive]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*MaxInclusive]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*MaxLength]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*MinExclusive]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*MinInclusive]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*MinLength]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*Pattern]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*Restriction]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*Schema]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*Selector]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*Sequence]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*SimpleContent]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*SimpleType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*TotalDigit]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*Union]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*Unique]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*WhiteSpace]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*XSDImport]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*XSDInclude]() {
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
		"github.com/fullstack-lang/gong/app/xsd/go/models": true,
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
		case "github.com/fullstack-lang/gong/app/xsd/go/models":
			aliasToCanonical[alias] = "models"
		}
	}
	_ = importPathToFileAlias

	identifierMap := make(map[string]any)

	if stage != nil {
		for _, instance := range stage.GetInstances() {
			identifierMap[instance.GongGetIdentifier(stage)] = instance
			identifierMap[strings.Replace(instance.GongGetIdentifier(stage), "__models__", "__xsd__", 1)] = instance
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
		} else if pkgAlias == "" || pkgAlias == "models" || pkgAlias == "xsd" || len(inFile.Imports) == 0 {
			pkgAlias = "models"
		}
		switch pkgAlias {
		case "models":
			switch ev.StructName {
			case "All":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AllOrder {
							stage.AllOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(All)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "Annotation":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AnnotationOrder {
							stage.AnnotationOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(Annotation)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "Attribute":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AttributeOrder {
							stage.AttributeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(Attribute)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AttributeGroup":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AttributeGroupOrder {
							stage.AttributeGroupOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(AttributeGroup)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "Choice":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.ChoiceOrder {
							stage.ChoiceOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(Choice)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ComplexContent":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.ComplexContentOrder {
							stage.ComplexContentOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(ComplexContent)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ComplexType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.ComplexTypeOrder {
							stage.ComplexTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(ComplexType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "Documentation":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.DocumentationOrder {
							stage.DocumentationOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(Documentation)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "Element":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.ElementOrder {
							stage.ElementOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(Element)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "Enumeration":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.EnumerationOrder {
							stage.EnumerationOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(Enumeration)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "Extension":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.ExtensionOrder {
							stage.ExtensionOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(Extension)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "FieldXPath":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.FieldXPathOrder {
							stage.FieldXPathOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(FieldXPath)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "FractionDigit":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.FractionDigitOrder {
							stage.FractionDigitOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(FractionDigit)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "Group":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.GroupOrder {
							stage.GroupOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(Group)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "Key":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.KeyOrder {
							stage.KeyOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(Key)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "KeyRef":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.KeyRefOrder {
							stage.KeyRefOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(KeyRef)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "Length":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.LengthOrder {
							stage.LengthOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(Length)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "List":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.ListOrder {
							stage.ListOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(List)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "MaxExclusive":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.MaxExclusiveOrder {
							stage.MaxExclusiveOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(MaxExclusive)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "MaxInclusive":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.MaxInclusiveOrder {
							stage.MaxInclusiveOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(MaxInclusive)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "MaxLength":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.MaxLengthOrder {
							stage.MaxLengthOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(MaxLength)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "MinExclusive":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.MinExclusiveOrder {
							stage.MinExclusiveOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(MinExclusive)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "MinInclusive":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.MinInclusiveOrder {
							stage.MinInclusiveOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(MinInclusive)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "MinLength":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.MinLengthOrder {
							stage.MinLengthOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(MinLength)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "Pattern":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.PatternOrder {
							stage.PatternOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(Pattern)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "Restriction":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.RestrictionOrder {
							stage.RestrictionOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(Restriction)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "Schema":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.SchemaOrder {
							stage.SchemaOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(Schema)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "Selector":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.SelectorOrder {
							stage.SelectorOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(Selector)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "Sequence":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.SequenceOrder {
							stage.SequenceOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(Sequence)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "SimpleContent":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.SimpleContentOrder {
							stage.SimpleContentOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(SimpleContent)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "SimpleType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.SimpleTypeOrder {
							stage.SimpleTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(SimpleType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "TotalDigit":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.TotalDigitOrder {
							stage.TotalDigitOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(TotalDigit)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "Union":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.UnionOrder {
							stage.UnionOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(Union)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "Unique":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.UniqueOrder {
							stage.UniqueOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(Unique)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "WhiteSpace":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.WhiteSpaceOrder {
							stage.WhiteSpaceOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(WhiteSpace)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "XSDImport":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.XSDImportOrder {
							stage.XSDImportOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(XSDImport)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "XSDInclude":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.XSDIncludeOrder {
							stage.XSDIncludeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(XSDInclude)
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
		case *All:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *Annotation:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *Attribute:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *AttributeGroup:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *Choice:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *ComplexContent:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *ComplexType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *Documentation:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *Element:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *Enumeration:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *Extension:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *FieldXPath:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *FractionDigit:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *Group:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *Key:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *KeyRef:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *Length:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *List:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *MaxExclusive:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *MaxInclusive:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *MaxLength:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *MinExclusive:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *MinInclusive:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *MinLength:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *Pattern:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *Restriction:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *Schema:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *Selector:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *Sequence:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *SimpleContent:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *SimpleType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *TotalDigit:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *Union:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *Unique:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *WhiteSpace:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *XSDImport:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *XSDInclude:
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
					} else if pkgAlias == "" || pkgAlias == "models" || pkgAlias == "xsd" || len(inFile.Imports) == 0 {
						pkgAlias = "models"
					}

					switch pkgAlias {
			case "models":
				switch typeName {
				case "All":
					identifierMap[ident.Name] = __gong__stageSetInit(new(All), stage, ident.Name, instanceName, preserveOrder)
				case "Annotation":
					identifierMap[ident.Name] = __gong__stageSetInit(new(Annotation), stage, ident.Name, instanceName, preserveOrder)
				case "Attribute":
					identifierMap[ident.Name] = __gong__stageSetInit(new(Attribute), stage, ident.Name, instanceName, preserveOrder)
				case "AttributeGroup":
					identifierMap[ident.Name] = __gong__stageSetInit(new(AttributeGroup), stage, ident.Name, instanceName, preserveOrder)
				case "Choice":
					identifierMap[ident.Name] = __gong__stageSetInit(new(Choice), stage, ident.Name, instanceName, preserveOrder)
				case "ComplexContent":
					identifierMap[ident.Name] = __gong__stageSetInit(new(ComplexContent), stage, ident.Name, instanceName, preserveOrder)
				case "ComplexType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(ComplexType), stage, ident.Name, instanceName, preserveOrder)
				case "Documentation":
					identifierMap[ident.Name] = __gong__stageSetInit(new(Documentation), stage, ident.Name, instanceName, preserveOrder)
				case "Element":
					identifierMap[ident.Name] = __gong__stageSetInit(new(Element), stage, ident.Name, instanceName, preserveOrder)
				case "Enumeration":
					identifierMap[ident.Name] = __gong__stageSetInit(new(Enumeration), stage, ident.Name, instanceName, preserveOrder)
				case "Extension":
					identifierMap[ident.Name] = __gong__stageSetInit(new(Extension), stage, ident.Name, instanceName, preserveOrder)
				case "FieldXPath":
					identifierMap[ident.Name] = __gong__stageSetInit(new(FieldXPath), stage, ident.Name, instanceName, preserveOrder)
				case "FractionDigit":
					identifierMap[ident.Name] = __gong__stageSetInit(new(FractionDigit), stage, ident.Name, instanceName, preserveOrder)
				case "Group":
					identifierMap[ident.Name] = __gong__stageSetInit(new(Group), stage, ident.Name, instanceName, preserveOrder)
				case "Key":
					identifierMap[ident.Name] = __gong__stageSetInit(new(Key), stage, ident.Name, instanceName, preserveOrder)
				case "KeyRef":
					identifierMap[ident.Name] = __gong__stageSetInit(new(KeyRef), stage, ident.Name, instanceName, preserveOrder)
				case "Length":
					identifierMap[ident.Name] = __gong__stageSetInit(new(Length), stage, ident.Name, instanceName, preserveOrder)
				case "List":
					identifierMap[ident.Name] = __gong__stageSetInit(new(List), stage, ident.Name, instanceName, preserveOrder)
				case "MaxExclusive":
					identifierMap[ident.Name] = __gong__stageSetInit(new(MaxExclusive), stage, ident.Name, instanceName, preserveOrder)
				case "MaxInclusive":
					identifierMap[ident.Name] = __gong__stageSetInit(new(MaxInclusive), stage, ident.Name, instanceName, preserveOrder)
				case "MaxLength":
					identifierMap[ident.Name] = __gong__stageSetInit(new(MaxLength), stage, ident.Name, instanceName, preserveOrder)
				case "MinExclusive":
					identifierMap[ident.Name] = __gong__stageSetInit(new(MinExclusive), stage, ident.Name, instanceName, preserveOrder)
				case "MinInclusive":
					identifierMap[ident.Name] = __gong__stageSetInit(new(MinInclusive), stage, ident.Name, instanceName, preserveOrder)
				case "MinLength":
					identifierMap[ident.Name] = __gong__stageSetInit(new(MinLength), stage, ident.Name, instanceName, preserveOrder)
				case "Pattern":
					identifierMap[ident.Name] = __gong__stageSetInit(new(Pattern), stage, ident.Name, instanceName, preserveOrder)
				case "Restriction":
					identifierMap[ident.Name] = __gong__stageSetInit(new(Restriction), stage, ident.Name, instanceName, preserveOrder)
				case "Schema":
					identifierMap[ident.Name] = __gong__stageSetInit(new(Schema), stage, ident.Name, instanceName, preserveOrder)
				case "Selector":
					identifierMap[ident.Name] = __gong__stageSetInit(new(Selector), stage, ident.Name, instanceName, preserveOrder)
				case "Sequence":
					identifierMap[ident.Name] = __gong__stageSetInit(new(Sequence), stage, ident.Name, instanceName, preserveOrder)
				case "SimpleContent":
					identifierMap[ident.Name] = __gong__stageSetInit(new(SimpleContent), stage, ident.Name, instanceName, preserveOrder)
				case "SimpleType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(SimpleType), stage, ident.Name, instanceName, preserveOrder)
				case "TotalDigit":
					identifierMap[ident.Name] = __gong__stageSetInit(new(TotalDigit), stage, ident.Name, instanceName, preserveOrder)
				case "Union":
					identifierMap[ident.Name] = __gong__stageSetInit(new(Union), stage, ident.Name, instanceName, preserveOrder)
				case "Unique":
					identifierMap[ident.Name] = __gong__stageSetInit(new(Unique), stage, ident.Name, instanceName, preserveOrder)
				case "WhiteSpace":
					identifierMap[ident.Name] = __gong__stageSetInit(new(WhiteSpace), stage, ident.Name, instanceName, preserveOrder)
				case "XSDImport":
					identifierMap[ident.Name] = __gong__stageSetInit(new(XSDImport), stage, ident.Name, instanceName, preserveOrder)
				case "XSDInclude":
					identifierMap[ident.Name] = __gong__stageSetInit(new(XSDInclude), stage, ident.Name, instanceName, preserveOrder)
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
				case *All:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Annotation":
						__gong__assignPointer(&inst.Annotation, rhs, identifierMap)
					case "OuterElementName":
						inst.OuterElementName = GongExtractString(rhs)
					case "Sequences":
						__gong__assignSliceOfPointers(&inst.Sequences, rhs, identifierMap)
					case "Alls":
						__gong__assignSliceOfPointers(&inst.Alls, rhs, identifierMap)
					case "Choices":
						__gong__assignSliceOfPointers(&inst.Choices, rhs, identifierMap)
					case "Groups":
						__gong__assignSliceOfPointers(&inst.Groups, rhs, identifierMap)
					case "Elements":
						__gong__assignSliceOfPointers(&inst.Elements, rhs, identifierMap)
					case "Order":
						inst.Order = GongExtractInt(rhs)
					case "Depth":
						inst.Depth = GongExtractInt(rhs)
					case "Parent":
						GongUnmarshallInterface(&inst.Parent, rhs, identifierMap)
					case "Children":
						GongUnmarshallSliceOfInterfaces(&inst.Children, rhs, identifierMap)
					case "MinOccurs":
						inst.MinOccurs = GongExtractString(rhs)
					case "MaxOccurs":
						inst.MaxOccurs = GongExtractString(rhs)
					}
				case *Annotation:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Documentations":
						__gong__assignSliceOfPointers(&inst.Documentations, rhs, identifierMap)
					}
				case *Attribute:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NameXSD":
						inst.NameXSD = GongExtractString(rhs)
					case "Type":
						inst.Type = GongExtractString(rhs)
					case "Annotation":
						__gong__assignPointer(&inst.Annotation, rhs, identifierMap)
					case "HasNameConflict":
						inst.HasNameConflict = GongExtractBool(rhs)
					case "GoIdentifier":
						inst.GoIdentifier = GongExtractString(rhs)
					case "Default":
						inst.Default = GongExtractString(rhs)
					case "Use":
						inst.Use = GongExtractString(rhs)
					case "Form":
						inst.Form = GongExtractString(rhs)
					case "Fixed":
						inst.Fixed = GongExtractString(rhs)
					case "Ref":
						inst.Ref = GongExtractString(rhs)
					case "TargetNamespace":
						inst.TargetNamespace = GongExtractString(rhs)
					case "SimpleType":
						inst.SimpleType = GongExtractString(rhs)
					case "InnerSimpleType":
						__gong__assignPointer(&inst.InnerSimpleType, rhs, identifierMap)
					case "IDXSD":
						inst.IDXSD = GongExtractString(rhs)
					case "Order":
						inst.Order = GongExtractInt(rhs)
					case "Depth":
						inst.Depth = GongExtractInt(rhs)
					case "Parent":
						GongUnmarshallInterface(&inst.Parent, rhs, identifierMap)
					case "Children":
						GongUnmarshallSliceOfInterfaces(&inst.Children, rhs, identifierMap)
					}
				case *AttributeGroup:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NameXSD":
						inst.NameXSD = GongExtractString(rhs)
					case "Annotation":
						__gong__assignPointer(&inst.Annotation, rhs, identifierMap)
					case "HasNameConflict":
						inst.HasNameConflict = GongExtractBool(rhs)
					case "GoIdentifier":
						inst.GoIdentifier = GongExtractString(rhs)
					case "AttributeGroups":
						__gong__assignSliceOfPointers(&inst.AttributeGroups, rhs, identifierMap)
					case "Ref":
						inst.Ref = GongExtractString(rhs)
					case "Attributes":
						__gong__assignSliceOfPointers(&inst.Attributes, rhs, identifierMap)
					case "Order":
						inst.Order = GongExtractInt(rhs)
					case "Depth":
						inst.Depth = GongExtractInt(rhs)
					case "Parent":
						GongUnmarshallInterface(&inst.Parent, rhs, identifierMap)
					case "Children":
						GongUnmarshallSliceOfInterfaces(&inst.Children, rhs, identifierMap)
					}
				case *Choice:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Annotation":
						__gong__assignPointer(&inst.Annotation, rhs, identifierMap)
					case "OuterElementName":
						inst.OuterElementName = GongExtractString(rhs)
					case "Sequences":
						__gong__assignSliceOfPointers(&inst.Sequences, rhs, identifierMap)
					case "Alls":
						__gong__assignSliceOfPointers(&inst.Alls, rhs, identifierMap)
					case "Choices":
						__gong__assignSliceOfPointers(&inst.Choices, rhs, identifierMap)
					case "Groups":
						__gong__assignSliceOfPointers(&inst.Groups, rhs, identifierMap)
					case "Elements":
						__gong__assignSliceOfPointers(&inst.Elements, rhs, identifierMap)
					case "Order":
						inst.Order = GongExtractInt(rhs)
					case "Depth":
						inst.Depth = GongExtractInt(rhs)
					case "Parent":
						GongUnmarshallInterface(&inst.Parent, rhs, identifierMap)
					case "Children":
						GongUnmarshallSliceOfInterfaces(&inst.Children, rhs, identifierMap)
					case "MinOccurs":
						inst.MinOccurs = GongExtractString(rhs)
					case "MaxOccurs":
						inst.MaxOccurs = GongExtractString(rhs)
					case "IsDuplicatedInXSD":
						inst.IsDuplicatedInXSD = GongExtractBool(rhs)
					case "OuterParticle":
						GongUnmarshallInterface(&inst.OuterParticle, rhs, identifierMap)
					}
				case *ComplexContent:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Annotation":
						__gong__assignPointer(&inst.Annotation, rhs, identifierMap)
					case "Mixed":
						inst.Mixed = GongExtractString(rhs)
					case "Extension":
						__gong__assignPointer(&inst.Extension, rhs, identifierMap)
					case "Restriction":
						__gong__assignPointer(&inst.Restriction, rhs, identifierMap)
					}
				case *ComplexType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "HasNameConflict":
						inst.HasNameConflict = GongExtractBool(rhs)
					case "GoIdentifier":
						inst.GoIdentifier = GongExtractString(rhs)
					case "IsAnonymous":
						inst.IsAnonymous = GongExtractBool(rhs)
					case "OuterElement":
						__gong__assignPointer(&inst.OuterElement, rhs, identifierMap)
					case "Annotation":
						__gong__assignPointer(&inst.Annotation, rhs, identifierMap)
					case "NameXSD":
						inst.NameXSD = GongExtractString(rhs)
					case "OuterElementName":
						inst.OuterElementName = GongExtractString(rhs)
					case "Sequences":
						__gong__assignSliceOfPointers(&inst.Sequences, rhs, identifierMap)
					case "Alls":
						__gong__assignSliceOfPointers(&inst.Alls, rhs, identifierMap)
					case "Choices":
						__gong__assignSliceOfPointers(&inst.Choices, rhs, identifierMap)
					case "Groups":
						__gong__assignSliceOfPointers(&inst.Groups, rhs, identifierMap)
					case "Elements":
						__gong__assignSliceOfPointers(&inst.Elements, rhs, identifierMap)
					case "Order":
						inst.Order = GongExtractInt(rhs)
					case "Depth":
						inst.Depth = GongExtractInt(rhs)
					case "Parent":
						GongUnmarshallInterface(&inst.Parent, rhs, identifierMap)
					case "Children":
						GongUnmarshallSliceOfInterfaces(&inst.Children, rhs, identifierMap)
					case "MinOccurs":
						inst.MinOccurs = GongExtractString(rhs)
					case "MaxOccurs":
						inst.MaxOccurs = GongExtractString(rhs)
					case "Extension":
						__gong__assignPointer(&inst.Extension, rhs, identifierMap)
					case "SimpleContent":
						__gong__assignPointer(&inst.SimpleContent, rhs, identifierMap)
					case "ComplexContent":
						__gong__assignPointer(&inst.ComplexContent, rhs, identifierMap)
					case "Attributes":
						__gong__assignSliceOfPointers(&inst.Attributes, rhs, identifierMap)
					case "AttributeGroups":
						__gong__assignSliceOfPointers(&inst.AttributeGroups, rhs, identifierMap)
					case "IsDuplicatedInXSD":
						inst.IsDuplicatedInXSD = GongExtractBool(rhs)
					case "OuterParticle":
						GongUnmarshallInterface(&inst.OuterParticle, rhs, identifierMap)
					}
				case *Documentation:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Text":
						inst.Text = GongExtractString(rhs)
					case "Source":
						inst.Source = GongExtractString(rhs)
					case "Lang":
						inst.Lang = GongExtractString(rhs)
					}
				case *Element:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Order":
						inst.Order = GongExtractInt(rhs)
					case "Depth":
						inst.Depth = GongExtractInt(rhs)
					case "Parent":
						GongUnmarshallInterface(&inst.Parent, rhs, identifierMap)
					case "Children":
						GongUnmarshallSliceOfInterfaces(&inst.Children, rhs, identifierMap)
					case "HasNameConflict":
						inst.HasNameConflict = GongExtractBool(rhs)
					case "GoIdentifier":
						inst.GoIdentifier = GongExtractString(rhs)
					case "Annotation":
						__gong__assignPointer(&inst.Annotation, rhs, identifierMap)
					case "NameXSD":
						inst.NameXSD = GongExtractString(rhs)
					case "Type":
						inst.Type = GongExtractString(rhs)
					case "MinOccurs":
						inst.MinOccurs = GongExtractString(rhs)
					case "MaxOccurs":
						inst.MaxOccurs = GongExtractString(rhs)
					case "Default":
						inst.Default = GongExtractString(rhs)
					case "Fixed":
						inst.Fixed = GongExtractString(rhs)
					case "Nillable":
						inst.Nillable = GongExtractString(rhs)
					case "Ref":
						inst.Ref = GongExtractString(rhs)
					case "Abstract":
						inst.Abstract = GongExtractString(rhs)
					case "Form":
						inst.Form = GongExtractString(rhs)
					case "Block":
						inst.Block = GongExtractString(rhs)
					case "Final":
						inst.Final = GongExtractString(rhs)
					case "SubstitutionGroup":
						inst.SubstitutionGroup = GongExtractString(rhs)
					case "SimpleType":
						__gong__assignPointer(&inst.SimpleType, rhs, identifierMap)
					case "ComplexType":
						__gong__assignPointer(&inst.ComplexType, rhs, identifierMap)
					case "Groups":
						__gong__assignSliceOfPointers(&inst.Groups, rhs, identifierMap)
					case "Keys":
						__gong__assignSliceOfPointers(&inst.Keys, rhs, identifierMap)
					case "Uniques":
						__gong__assignSliceOfPointers(&inst.Uniques, rhs, identifierMap)
					case "KeyRefs":
						__gong__assignSliceOfPointers(&inst.KeyRefs, rhs, identifierMap)
					case "OuterParticle":
						GongUnmarshallInterface(&inst.OuterParticle, rhs, identifierMap)
					case "IsDuplicatedInXSD":
						inst.IsDuplicatedInXSD = GongExtractBool(rhs)
					}
				case *Enumeration:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Annotation":
						__gong__assignPointer(&inst.Annotation, rhs, identifierMap)
					case "Value":
						inst.Value = GongExtractString(rhs)
					}
				case *Extension:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "OuterElementName":
						inst.OuterElementName = GongExtractString(rhs)
					case "Sequences":
						__gong__assignSliceOfPointers(&inst.Sequences, rhs, identifierMap)
					case "Alls":
						__gong__assignSliceOfPointers(&inst.Alls, rhs, identifierMap)
					case "Choices":
						__gong__assignSliceOfPointers(&inst.Choices, rhs, identifierMap)
					case "Groups":
						__gong__assignSliceOfPointers(&inst.Groups, rhs, identifierMap)
					case "Elements":
						__gong__assignSliceOfPointers(&inst.Elements, rhs, identifierMap)
					case "Order":
						inst.Order = GongExtractInt(rhs)
					case "Depth":
						inst.Depth = GongExtractInt(rhs)
					case "Parent":
						GongUnmarshallInterface(&inst.Parent, rhs, identifierMap)
					case "Children":
						GongUnmarshallSliceOfInterfaces(&inst.Children, rhs, identifierMap)
					case "MinOccurs":
						inst.MinOccurs = GongExtractString(rhs)
					case "MaxOccurs":
						inst.MaxOccurs = GongExtractString(rhs)
					case "Base":
						inst.Base = GongExtractString(rhs)
					case "Ref":
						inst.Ref = GongExtractString(rhs)
					case "Attributes":
						__gong__assignSliceOfPointers(&inst.Attributes, rhs, identifierMap)
					case "AttributeGroups":
						__gong__assignSliceOfPointers(&inst.AttributeGroups, rhs, identifierMap)
					}
				case *FieldXPath:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "XPath":
						inst.XPath = GongExtractString(rhs)
					}
				case *FractionDigit:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Annotation":
						__gong__assignPointer(&inst.Annotation, rhs, identifierMap)
					case "Value":
						inst.Value = GongExtractString(rhs)
					}
				case *Group:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Annotation":
						__gong__assignPointer(&inst.Annotation, rhs, identifierMap)
					case "NameXSD":
						inst.NameXSD = GongExtractString(rhs)
					case "Ref":
						inst.Ref = GongExtractString(rhs)
					case "IsAnonymous":
						inst.IsAnonymous = GongExtractBool(rhs)
					case "OuterElement":
						__gong__assignPointer(&inst.OuterElement, rhs, identifierMap)
					case "HasNameConflict":
						inst.HasNameConflict = GongExtractBool(rhs)
					case "GoIdentifier":
						inst.GoIdentifier = GongExtractString(rhs)
					case "OuterElementName":
						inst.OuterElementName = GongExtractString(rhs)
					case "Sequences":
						__gong__assignSliceOfPointers(&inst.Sequences, rhs, identifierMap)
					case "Alls":
						__gong__assignSliceOfPointers(&inst.Alls, rhs, identifierMap)
					case "Choices":
						__gong__assignSliceOfPointers(&inst.Choices, rhs, identifierMap)
					case "Groups":
						__gong__assignSliceOfPointers(&inst.Groups, rhs, identifierMap)
					case "Elements":
						__gong__assignSliceOfPointers(&inst.Elements, rhs, identifierMap)
					case "Order":
						inst.Order = GongExtractInt(rhs)
					case "Depth":
						inst.Depth = GongExtractInt(rhs)
					case "Parent":
						GongUnmarshallInterface(&inst.Parent, rhs, identifierMap)
					case "Children":
						GongUnmarshallSliceOfInterfaces(&inst.Children, rhs, identifierMap)
					case "MinOccurs":
						inst.MinOccurs = GongExtractString(rhs)
					case "MaxOccurs":
						inst.MaxOccurs = GongExtractString(rhs)
					}
				case *Key:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Annotation":
						__gong__assignPointer(&inst.Annotation, rhs, identifierMap)
					case "NameXSD":
						inst.NameXSD = GongExtractString(rhs)
					case "Selector":
						__gong__assignPointer(&inst.Selector, rhs, identifierMap)
					case "Fields":
						__gong__assignSliceOfPointers(&inst.Fields, rhs, identifierMap)
					}
				case *KeyRef:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Annotation":
						__gong__assignPointer(&inst.Annotation, rhs, identifierMap)
					case "NameXSD":
						inst.NameXSD = GongExtractString(rhs)
					case "Refer":
						inst.Refer = GongExtractString(rhs)
					case "Selector":
						__gong__assignPointer(&inst.Selector, rhs, identifierMap)
					case "Fields":
						__gong__assignSliceOfPointers(&inst.Fields, rhs, identifierMap)
					}
				case *Length:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Annotation":
						__gong__assignPointer(&inst.Annotation, rhs, identifierMap)
					case "Value":
						inst.Value = GongExtractString(rhs)
					}
				case *List:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Annotation":
						__gong__assignPointer(&inst.Annotation, rhs, identifierMap)
					case "ItemType":
						inst.ItemType = GongExtractString(rhs)
					case "SimpleType":
						__gong__assignPointer(&inst.SimpleType, rhs, identifierMap)
					}
				case *MaxExclusive:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Annotation":
						__gong__assignPointer(&inst.Annotation, rhs, identifierMap)
					case "Value":
						inst.Value = GongExtractString(rhs)
					}
				case *MaxInclusive:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Annotation":
						__gong__assignPointer(&inst.Annotation, rhs, identifierMap)
					case "Value":
						inst.Value = GongExtractString(rhs)
					}
				case *MaxLength:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Annotation":
						__gong__assignPointer(&inst.Annotation, rhs, identifierMap)
					case "Value":
						inst.Value = GongExtractString(rhs)
					}
				case *MinExclusive:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Annotation":
						__gong__assignPointer(&inst.Annotation, rhs, identifierMap)
					case "Value":
						inst.Value = GongExtractString(rhs)
					}
				case *MinInclusive:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Annotation":
						__gong__assignPointer(&inst.Annotation, rhs, identifierMap)
					case "Value":
						inst.Value = GongExtractString(rhs)
					}
				case *MinLength:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Annotation":
						__gong__assignPointer(&inst.Annotation, rhs, identifierMap)
					case "Value":
						inst.Value = GongExtractString(rhs)
					}
				case *Pattern:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Annotation":
						__gong__assignPointer(&inst.Annotation, rhs, identifierMap)
					case "Value":
						inst.Value = GongExtractString(rhs)
					}
				case *Restriction:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Annotation":
						__gong__assignPointer(&inst.Annotation, rhs, identifierMap)
					case "Base":
						inst.Base = GongExtractString(rhs)
					case "SimpleType":
						__gong__assignPointer(&inst.SimpleType, rhs, identifierMap)
					case "Enumerations":
						__gong__assignSliceOfPointers(&inst.Enumerations, rhs, identifierMap)
					case "MinInclusive":
						__gong__assignPointer(&inst.MinInclusive, rhs, identifierMap)
					case "MaxInclusive":
						__gong__assignPointer(&inst.MaxInclusive, rhs, identifierMap)
					case "MinExclusive":
						__gong__assignPointer(&inst.MinExclusive, rhs, identifierMap)
					case "MaxExclusive":
						__gong__assignPointer(&inst.MaxExclusive, rhs, identifierMap)
					case "Pattern":
						__gong__assignPointer(&inst.Pattern, rhs, identifierMap)
					case "WhiteSpace":
						__gong__assignPointer(&inst.WhiteSpace, rhs, identifierMap)
					case "MinLength":
						__gong__assignPointer(&inst.MinLength, rhs, identifierMap)
					case "MaxLength":
						__gong__assignPointer(&inst.MaxLength, rhs, identifierMap)
					case "Length":
						__gong__assignPointer(&inst.Length, rhs, identifierMap)
					case "TotalDigit":
						__gong__assignPointer(&inst.TotalDigit, rhs, identifierMap)
					case "FractionDigit":
						__gong__assignPointer(&inst.FractionDigit, rhs, identifierMap)
					case "OuterElementName":
						inst.OuterElementName = GongExtractString(rhs)
					case "Sequences":
						__gong__assignSliceOfPointers(&inst.Sequences, rhs, identifierMap)
					case "Alls":
						__gong__assignSliceOfPointers(&inst.Alls, rhs, identifierMap)
					case "Choices":
						__gong__assignSliceOfPointers(&inst.Choices, rhs, identifierMap)
					case "Groups":
						__gong__assignSliceOfPointers(&inst.Groups, rhs, identifierMap)
					case "Elements":
						__gong__assignSliceOfPointers(&inst.Elements, rhs, identifierMap)
					case "Order":
						inst.Order = GongExtractInt(rhs)
					case "Depth":
						inst.Depth = GongExtractInt(rhs)
					case "Parent":
						GongUnmarshallInterface(&inst.Parent, rhs, identifierMap)
					case "Children":
						GongUnmarshallSliceOfInterfaces(&inst.Children, rhs, identifierMap)
					case "MinOccurs":
						inst.MinOccurs = GongExtractString(rhs)
					case "MaxOccurs":
						inst.MaxOccurs = GongExtractString(rhs)
					case "Attributes":
						__gong__assignSliceOfPointers(&inst.Attributes, rhs, identifierMap)
					case "AttributeGroups":
						__gong__assignSliceOfPointers(&inst.AttributeGroups, rhs, identifierMap)
					}
				case *Schema:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Xs":
						inst.Xs = GongExtractString(rhs)
					case "TargetNamespace":
						inst.TargetNamespace = GongExtractString(rhs)
					case "ElementFormDefault":
						inst.ElementFormDefault = GongExtractString(rhs)
					case "AttributeFormDefault":
						inst.AttributeFormDefault = GongExtractString(rhs)
					case "Version":
						inst.Version = GongExtractString(rhs)
					case "FilePath":
						inst.FilePath = GongExtractString(rhs)
					case "PackageName":
						inst.PackageName = GongExtractString(rhs)
					case "PackageRelDir":
						inst.PackageRelDir = GongExtractString(rhs)
					case "IsRootSchema":
						inst.IsRootSchema = GongExtractBool(rhs)
					case "Annotation":
						__gong__assignPointer(&inst.Annotation, rhs, identifierMap)
					case "Imports":
						__gong__assignSliceOfPointers(&inst.Imports, rhs, identifierMap)
					case "Includes":
						__gong__assignSliceOfPointers(&inst.Includes, rhs, identifierMap)
					case "Elements":
						__gong__assignSliceOfPointers(&inst.Elements, rhs, identifierMap)
					case "Attributes":
						__gong__assignSliceOfPointers(&inst.Attributes, rhs, identifierMap)
					case "SimpleTypes":
						__gong__assignSliceOfPointers(&inst.SimpleTypes, rhs, identifierMap)
					case "ComplexTypes":
						__gong__assignSliceOfPointers(&inst.ComplexTypes, rhs, identifierMap)
					case "AttributeGroups":
						__gong__assignSliceOfPointers(&inst.AttributeGroups, rhs, identifierMap)
					case "Groups":
						__gong__assignSliceOfPointers(&inst.Groups, rhs, identifierMap)
					case "Keys":
						__gong__assignSliceOfPointers(&inst.Keys, rhs, identifierMap)
					case "Uniques":
						__gong__assignSliceOfPointers(&inst.Uniques, rhs, identifierMap)
					case "KeyRefs":
						__gong__assignSliceOfPointers(&inst.KeyRefs, rhs, identifierMap)
					case "Order":
						inst.Order = GongExtractInt(rhs)
					case "Depth":
						inst.Depth = GongExtractInt(rhs)
					case "Parent":
						GongUnmarshallInterface(&inst.Parent, rhs, identifierMap)
					case "Children":
						GongUnmarshallSliceOfInterfaces(&inst.Children, rhs, identifierMap)
					}
				case *Selector:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "XPath":
						inst.XPath = GongExtractString(rhs)
					}
				case *Sequence:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Annotation":
						__gong__assignPointer(&inst.Annotation, rhs, identifierMap)
					case "OuterElementName":
						inst.OuterElementName = GongExtractString(rhs)
					case "Sequences":
						__gong__assignSliceOfPointers(&inst.Sequences, rhs, identifierMap)
					case "Alls":
						__gong__assignSliceOfPointers(&inst.Alls, rhs, identifierMap)
					case "Choices":
						__gong__assignSliceOfPointers(&inst.Choices, rhs, identifierMap)
					case "Groups":
						__gong__assignSliceOfPointers(&inst.Groups, rhs, identifierMap)
					case "Elements":
						__gong__assignSliceOfPointers(&inst.Elements, rhs, identifierMap)
					case "Order":
						inst.Order = GongExtractInt(rhs)
					case "Depth":
						inst.Depth = GongExtractInt(rhs)
					case "Parent":
						GongUnmarshallInterface(&inst.Parent, rhs, identifierMap)
					case "Children":
						GongUnmarshallSliceOfInterfaces(&inst.Children, rhs, identifierMap)
					case "MinOccurs":
						inst.MinOccurs = GongExtractString(rhs)
					case "MaxOccurs":
						inst.MaxOccurs = GongExtractString(rhs)
					case "OuterParticle":
						GongUnmarshallInterface(&inst.OuterParticle, rhs, identifierMap)
					}
				case *SimpleContent:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Extension":
						__gong__assignPointer(&inst.Extension, rhs, identifierMap)
					case "Restriction":
						__gong__assignPointer(&inst.Restriction, rhs, identifierMap)
					}
				case *SimpleType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Annotation":
						__gong__assignPointer(&inst.Annotation, rhs, identifierMap)
					case "NameXSD":
						inst.NameXSD = GongExtractString(rhs)
					case "Restriction":
						__gong__assignPointer(&inst.Restriction, rhs, identifierMap)
					case "Union":
						__gong__assignPointer(&inst.Union, rhs, identifierMap)
					case "List":
						__gong__assignPointer(&inst.List, rhs, identifierMap)
					case "HasNameConflict":
						inst.HasNameConflict = GongExtractBool(rhs)
					case "GoIdentifier":
						inst.GoIdentifier = GongExtractString(rhs)
					case "Order":
						inst.Order = GongExtractInt(rhs)
					case "Depth":
						inst.Depth = GongExtractInt(rhs)
					case "Parent":
						GongUnmarshallInterface(&inst.Parent, rhs, identifierMap)
					case "Children":
						GongUnmarshallSliceOfInterfaces(&inst.Children, rhs, identifierMap)
					}
				case *TotalDigit:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Annotation":
						__gong__assignPointer(&inst.Annotation, rhs, identifierMap)
					case "Value":
						inst.Value = GongExtractString(rhs)
					}
				case *Union:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Annotation":
						__gong__assignPointer(&inst.Annotation, rhs, identifierMap)
					case "MemberTypes":
						inst.MemberTypes = GongExtractString(rhs)
					case "SimpleTypes":
						__gong__assignSliceOfPointers(&inst.SimpleTypes, rhs, identifierMap)
					}
				case *Unique:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Annotation":
						__gong__assignPointer(&inst.Annotation, rhs, identifierMap)
					case "NameXSD":
						inst.NameXSD = GongExtractString(rhs)
					case "Selector":
						__gong__assignPointer(&inst.Selector, rhs, identifierMap)
					case "Fields":
						__gong__assignSliceOfPointers(&inst.Fields, rhs, identifierMap)
					}
				case *WhiteSpace:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Annotation":
						__gong__assignPointer(&inst.Annotation, rhs, identifierMap)
					case "Value":
						inst.Value = GongExtractString(rhs)
					}
				case *XSDImport:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Annotation":
						__gong__assignPointer(&inst.Annotation, rhs, identifierMap)
					case "Namespace":
						inst.Namespace = GongExtractString(rhs)
					case "SchemaLocation":
						inst.SchemaLocation = GongExtractString(rhs)
					}
				case *XSDInclude:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Annotation":
						__gong__assignPointer(&inst.Annotation, rhs, identifierMap)
					case "SchemaLocation":
						inst.SchemaLocation = GongExtractString(rhs)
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
type AllUnmarshaller struct{}

func (u *AllUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(All), stage, identifier, instanceName, preserveOrder)
}

func (u *AllUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*All)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Annotation":
		GongUnmarshallPointer(&instance.Annotation, valueExpr, identifierMap)
	case "OuterElementName":
		instance.OuterElementName = GongExtractString(valueExpr)
	case "Sequences":
		GongUnmarshallSliceOfPointers(&instance.Sequences, valueExpr, identifierMap)
	case "Alls":
		GongUnmarshallSliceOfPointers(&instance.Alls, valueExpr, identifierMap)
	case "Choices":
		GongUnmarshallSliceOfPointers(&instance.Choices, valueExpr, identifierMap)
	case "Groups":
		GongUnmarshallSliceOfPointers(&instance.Groups, valueExpr, identifierMap)
	case "Elements":
		GongUnmarshallSliceOfPointers(&instance.Elements, valueExpr, identifierMap)
	case "Order":
		instance.Order = GongExtractInt(valueExpr)
	case "Depth":
		instance.Depth = GongExtractInt(valueExpr)
	case "Parent":
		GongUnmarshallInterface(&instance.Parent, valueExpr, identifierMap)
	case "Children":
		GongUnmarshallSliceOfInterfaces(&instance.Children, valueExpr, identifierMap)
	case "MinOccurs":
		instance.MinOccurs = GongExtractString(valueExpr)
	case "MaxOccurs":
		instance.MaxOccurs = GongExtractString(valueExpr)
	}
	return nil
}

type AnnotationUnmarshaller struct{}

func (u *AnnotationUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(Annotation), stage, identifier, instanceName, preserveOrder)
}

func (u *AnnotationUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*Annotation)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Documentations":
		GongUnmarshallSliceOfPointers(&instance.Documentations, valueExpr, identifierMap)
	}
	return nil
}

type AttributeUnmarshaller struct{}

func (u *AttributeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(Attribute), stage, identifier, instanceName, preserveOrder)
}

func (u *AttributeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*Attribute)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "NameXSD":
		instance.NameXSD = GongExtractString(valueExpr)
	case "Type":
		instance.Type = GongExtractString(valueExpr)
	case "Annotation":
		GongUnmarshallPointer(&instance.Annotation, valueExpr, identifierMap)
	case "HasNameConflict":
		instance.HasNameConflict = GongExtractBool(valueExpr)
	case "GoIdentifier":
		instance.GoIdentifier = GongExtractString(valueExpr)
	case "Default":
		instance.Default = GongExtractString(valueExpr)
	case "Use":
		instance.Use = GongExtractString(valueExpr)
	case "Form":
		instance.Form = GongExtractString(valueExpr)
	case "Fixed":
		instance.Fixed = GongExtractString(valueExpr)
	case "Ref":
		instance.Ref = GongExtractString(valueExpr)
	case "TargetNamespace":
		instance.TargetNamespace = GongExtractString(valueExpr)
	case "SimpleType":
		instance.SimpleType = GongExtractString(valueExpr)
	case "InnerSimpleType":
		GongUnmarshallPointer(&instance.InnerSimpleType, valueExpr, identifierMap)
	case "IDXSD":
		instance.IDXSD = GongExtractString(valueExpr)
	case "Order":
		instance.Order = GongExtractInt(valueExpr)
	case "Depth":
		instance.Depth = GongExtractInt(valueExpr)
	case "Parent":
		GongUnmarshallInterface(&instance.Parent, valueExpr, identifierMap)
	case "Children":
		GongUnmarshallSliceOfInterfaces(&instance.Children, valueExpr, identifierMap)
	}
	return nil
}

type AttributeGroupUnmarshaller struct{}

func (u *AttributeGroupUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(AttributeGroup), stage, identifier, instanceName, preserveOrder)
}

func (u *AttributeGroupUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*AttributeGroup)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "NameXSD":
		instance.NameXSD = GongExtractString(valueExpr)
	case "Annotation":
		GongUnmarshallPointer(&instance.Annotation, valueExpr, identifierMap)
	case "HasNameConflict":
		instance.HasNameConflict = GongExtractBool(valueExpr)
	case "GoIdentifier":
		instance.GoIdentifier = GongExtractString(valueExpr)
	case "AttributeGroups":
		GongUnmarshallSliceOfPointers(&instance.AttributeGroups, valueExpr, identifierMap)
	case "Ref":
		instance.Ref = GongExtractString(valueExpr)
	case "Attributes":
		GongUnmarshallSliceOfPointers(&instance.Attributes, valueExpr, identifierMap)
	case "Order":
		instance.Order = GongExtractInt(valueExpr)
	case "Depth":
		instance.Depth = GongExtractInt(valueExpr)
	case "Parent":
		GongUnmarshallInterface(&instance.Parent, valueExpr, identifierMap)
	case "Children":
		GongUnmarshallSliceOfInterfaces(&instance.Children, valueExpr, identifierMap)
	}
	return nil
}

type ChoiceUnmarshaller struct{}

func (u *ChoiceUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(Choice), stage, identifier, instanceName, preserveOrder)
}

func (u *ChoiceUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*Choice)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Annotation":
		GongUnmarshallPointer(&instance.Annotation, valueExpr, identifierMap)
	case "OuterElementName":
		instance.OuterElementName = GongExtractString(valueExpr)
	case "Sequences":
		GongUnmarshallSliceOfPointers(&instance.Sequences, valueExpr, identifierMap)
	case "Alls":
		GongUnmarshallSliceOfPointers(&instance.Alls, valueExpr, identifierMap)
	case "Choices":
		GongUnmarshallSliceOfPointers(&instance.Choices, valueExpr, identifierMap)
	case "Groups":
		GongUnmarshallSliceOfPointers(&instance.Groups, valueExpr, identifierMap)
	case "Elements":
		GongUnmarshallSliceOfPointers(&instance.Elements, valueExpr, identifierMap)
	case "Order":
		instance.Order = GongExtractInt(valueExpr)
	case "Depth":
		instance.Depth = GongExtractInt(valueExpr)
	case "Parent":
		GongUnmarshallInterface(&instance.Parent, valueExpr, identifierMap)
	case "Children":
		GongUnmarshallSliceOfInterfaces(&instance.Children, valueExpr, identifierMap)
	case "MinOccurs":
		instance.MinOccurs = GongExtractString(valueExpr)
	case "MaxOccurs":
		instance.MaxOccurs = GongExtractString(valueExpr)
	case "IsDuplicatedInXSD":
		instance.IsDuplicatedInXSD = GongExtractBool(valueExpr)
	case "OuterParticle":
		GongUnmarshallInterface(&instance.OuterParticle, valueExpr, identifierMap)
	}
	return nil
}

type ComplexContentUnmarshaller struct{}

func (u *ComplexContentUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(ComplexContent), stage, identifier, instanceName, preserveOrder)
}

func (u *ComplexContentUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*ComplexContent)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Annotation":
		GongUnmarshallPointer(&instance.Annotation, valueExpr, identifierMap)
	case "Mixed":
		instance.Mixed = GongExtractString(valueExpr)
	case "Extension":
		GongUnmarshallPointer(&instance.Extension, valueExpr, identifierMap)
	case "Restriction":
		GongUnmarshallPointer(&instance.Restriction, valueExpr, identifierMap)
	}
	return nil
}

type ComplexTypeUnmarshaller struct{}

func (u *ComplexTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(ComplexType), stage, identifier, instanceName, preserveOrder)
}

func (u *ComplexTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*ComplexType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "HasNameConflict":
		instance.HasNameConflict = GongExtractBool(valueExpr)
	case "GoIdentifier":
		instance.GoIdentifier = GongExtractString(valueExpr)
	case "IsAnonymous":
		instance.IsAnonymous = GongExtractBool(valueExpr)
	case "OuterElement":
		GongUnmarshallPointer(&instance.OuterElement, valueExpr, identifierMap)
	case "Annotation":
		GongUnmarshallPointer(&instance.Annotation, valueExpr, identifierMap)
	case "NameXSD":
		instance.NameXSD = GongExtractString(valueExpr)
	case "OuterElementName":
		instance.OuterElementName = GongExtractString(valueExpr)
	case "Sequences":
		GongUnmarshallSliceOfPointers(&instance.Sequences, valueExpr, identifierMap)
	case "Alls":
		GongUnmarshallSliceOfPointers(&instance.Alls, valueExpr, identifierMap)
	case "Choices":
		GongUnmarshallSliceOfPointers(&instance.Choices, valueExpr, identifierMap)
	case "Groups":
		GongUnmarshallSliceOfPointers(&instance.Groups, valueExpr, identifierMap)
	case "Elements":
		GongUnmarshallSliceOfPointers(&instance.Elements, valueExpr, identifierMap)
	case "Order":
		instance.Order = GongExtractInt(valueExpr)
	case "Depth":
		instance.Depth = GongExtractInt(valueExpr)
	case "Parent":
		GongUnmarshallInterface(&instance.Parent, valueExpr, identifierMap)
	case "Children":
		GongUnmarshallSliceOfInterfaces(&instance.Children, valueExpr, identifierMap)
	case "MinOccurs":
		instance.MinOccurs = GongExtractString(valueExpr)
	case "MaxOccurs":
		instance.MaxOccurs = GongExtractString(valueExpr)
	case "Extension":
		GongUnmarshallPointer(&instance.Extension, valueExpr, identifierMap)
	case "SimpleContent":
		GongUnmarshallPointer(&instance.SimpleContent, valueExpr, identifierMap)
	case "ComplexContent":
		GongUnmarshallPointer(&instance.ComplexContent, valueExpr, identifierMap)
	case "Attributes":
		GongUnmarshallSliceOfPointers(&instance.Attributes, valueExpr, identifierMap)
	case "AttributeGroups":
		GongUnmarshallSliceOfPointers(&instance.AttributeGroups, valueExpr, identifierMap)
	case "IsDuplicatedInXSD":
		instance.IsDuplicatedInXSD = GongExtractBool(valueExpr)
	case "OuterParticle":
		GongUnmarshallInterface(&instance.OuterParticle, valueExpr, identifierMap)
	}
	return nil
}

type DocumentationUnmarshaller struct{}

func (u *DocumentationUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(Documentation), stage, identifier, instanceName, preserveOrder)
}

func (u *DocumentationUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*Documentation)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Text":
		instance.Text = GongExtractString(valueExpr)
	case "Source":
		instance.Source = GongExtractString(valueExpr)
	case "Lang":
		instance.Lang = GongExtractString(valueExpr)
	}
	return nil
}

type ElementUnmarshaller struct{}

func (u *ElementUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(Element), stage, identifier, instanceName, preserveOrder)
}

func (u *ElementUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*Element)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Order":
		instance.Order = GongExtractInt(valueExpr)
	case "Depth":
		instance.Depth = GongExtractInt(valueExpr)
	case "Parent":
		GongUnmarshallInterface(&instance.Parent, valueExpr, identifierMap)
	case "Children":
		GongUnmarshallSliceOfInterfaces(&instance.Children, valueExpr, identifierMap)
	case "HasNameConflict":
		instance.HasNameConflict = GongExtractBool(valueExpr)
	case "GoIdentifier":
		instance.GoIdentifier = GongExtractString(valueExpr)
	case "Annotation":
		GongUnmarshallPointer(&instance.Annotation, valueExpr, identifierMap)
	case "NameXSD":
		instance.NameXSD = GongExtractString(valueExpr)
	case "Type":
		instance.Type = GongExtractString(valueExpr)
	case "MinOccurs":
		instance.MinOccurs = GongExtractString(valueExpr)
	case "MaxOccurs":
		instance.MaxOccurs = GongExtractString(valueExpr)
	case "Default":
		instance.Default = GongExtractString(valueExpr)
	case "Fixed":
		instance.Fixed = GongExtractString(valueExpr)
	case "Nillable":
		instance.Nillable = GongExtractString(valueExpr)
	case "Ref":
		instance.Ref = GongExtractString(valueExpr)
	case "Abstract":
		instance.Abstract = GongExtractString(valueExpr)
	case "Form":
		instance.Form = GongExtractString(valueExpr)
	case "Block":
		instance.Block = GongExtractString(valueExpr)
	case "Final":
		instance.Final = GongExtractString(valueExpr)
	case "SubstitutionGroup":
		instance.SubstitutionGroup = GongExtractString(valueExpr)
	case "SimpleType":
		GongUnmarshallPointer(&instance.SimpleType, valueExpr, identifierMap)
	case "ComplexType":
		GongUnmarshallPointer(&instance.ComplexType, valueExpr, identifierMap)
	case "Groups":
		GongUnmarshallSliceOfPointers(&instance.Groups, valueExpr, identifierMap)
	case "Keys":
		GongUnmarshallSliceOfPointers(&instance.Keys, valueExpr, identifierMap)
	case "Uniques":
		GongUnmarshallSliceOfPointers(&instance.Uniques, valueExpr, identifierMap)
	case "KeyRefs":
		GongUnmarshallSliceOfPointers(&instance.KeyRefs, valueExpr, identifierMap)
	case "OuterParticle":
		GongUnmarshallInterface(&instance.OuterParticle, valueExpr, identifierMap)
	case "IsDuplicatedInXSD":
		instance.IsDuplicatedInXSD = GongExtractBool(valueExpr)
	}
	return nil
}

type EnumerationUnmarshaller struct{}

func (u *EnumerationUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(Enumeration), stage, identifier, instanceName, preserveOrder)
}

func (u *EnumerationUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*Enumeration)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Annotation":
		GongUnmarshallPointer(&instance.Annotation, valueExpr, identifierMap)
	case "Value":
		instance.Value = GongExtractString(valueExpr)
	}
	return nil
}

type ExtensionUnmarshaller struct{}

func (u *ExtensionUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(Extension), stage, identifier, instanceName, preserveOrder)
}

func (u *ExtensionUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*Extension)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "OuterElementName":
		instance.OuterElementName = GongExtractString(valueExpr)
	case "Sequences":
		GongUnmarshallSliceOfPointers(&instance.Sequences, valueExpr, identifierMap)
	case "Alls":
		GongUnmarshallSliceOfPointers(&instance.Alls, valueExpr, identifierMap)
	case "Choices":
		GongUnmarshallSliceOfPointers(&instance.Choices, valueExpr, identifierMap)
	case "Groups":
		GongUnmarshallSliceOfPointers(&instance.Groups, valueExpr, identifierMap)
	case "Elements":
		GongUnmarshallSliceOfPointers(&instance.Elements, valueExpr, identifierMap)
	case "Order":
		instance.Order = GongExtractInt(valueExpr)
	case "Depth":
		instance.Depth = GongExtractInt(valueExpr)
	case "Parent":
		GongUnmarshallInterface(&instance.Parent, valueExpr, identifierMap)
	case "Children":
		GongUnmarshallSliceOfInterfaces(&instance.Children, valueExpr, identifierMap)
	case "MinOccurs":
		instance.MinOccurs = GongExtractString(valueExpr)
	case "MaxOccurs":
		instance.MaxOccurs = GongExtractString(valueExpr)
	case "Base":
		instance.Base = GongExtractString(valueExpr)
	case "Ref":
		instance.Ref = GongExtractString(valueExpr)
	case "Attributes":
		GongUnmarshallSliceOfPointers(&instance.Attributes, valueExpr, identifierMap)
	case "AttributeGroups":
		GongUnmarshallSliceOfPointers(&instance.AttributeGroups, valueExpr, identifierMap)
	}
	return nil
}

type FieldXPathUnmarshaller struct{}

func (u *FieldXPathUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(FieldXPath), stage, identifier, instanceName, preserveOrder)
}

func (u *FieldXPathUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*FieldXPath)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "XPath":
		instance.XPath = GongExtractString(valueExpr)
	}
	return nil
}

type FractionDigitUnmarshaller struct{}

func (u *FractionDigitUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(FractionDigit), stage, identifier, instanceName, preserveOrder)
}

func (u *FractionDigitUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*FractionDigit)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Annotation":
		GongUnmarshallPointer(&instance.Annotation, valueExpr, identifierMap)
	case "Value":
		instance.Value = GongExtractString(valueExpr)
	}
	return nil
}

type GroupUnmarshaller struct{}

func (u *GroupUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(Group), stage, identifier, instanceName, preserveOrder)
}

func (u *GroupUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*Group)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Annotation":
		GongUnmarshallPointer(&instance.Annotation, valueExpr, identifierMap)
	case "NameXSD":
		instance.NameXSD = GongExtractString(valueExpr)
	case "Ref":
		instance.Ref = GongExtractString(valueExpr)
	case "IsAnonymous":
		instance.IsAnonymous = GongExtractBool(valueExpr)
	case "OuterElement":
		GongUnmarshallPointer(&instance.OuterElement, valueExpr, identifierMap)
	case "HasNameConflict":
		instance.HasNameConflict = GongExtractBool(valueExpr)
	case "GoIdentifier":
		instance.GoIdentifier = GongExtractString(valueExpr)
	case "OuterElementName":
		instance.OuterElementName = GongExtractString(valueExpr)
	case "Sequences":
		GongUnmarshallSliceOfPointers(&instance.Sequences, valueExpr, identifierMap)
	case "Alls":
		GongUnmarshallSliceOfPointers(&instance.Alls, valueExpr, identifierMap)
	case "Choices":
		GongUnmarshallSliceOfPointers(&instance.Choices, valueExpr, identifierMap)
	case "Groups":
		GongUnmarshallSliceOfPointers(&instance.Groups, valueExpr, identifierMap)
	case "Elements":
		GongUnmarshallSliceOfPointers(&instance.Elements, valueExpr, identifierMap)
	case "Order":
		instance.Order = GongExtractInt(valueExpr)
	case "Depth":
		instance.Depth = GongExtractInt(valueExpr)
	case "Parent":
		GongUnmarshallInterface(&instance.Parent, valueExpr, identifierMap)
	case "Children":
		GongUnmarshallSliceOfInterfaces(&instance.Children, valueExpr, identifierMap)
	case "MinOccurs":
		instance.MinOccurs = GongExtractString(valueExpr)
	case "MaxOccurs":
		instance.MaxOccurs = GongExtractString(valueExpr)
	}
	return nil
}

type KeyUnmarshaller struct{}

func (u *KeyUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(Key), stage, identifier, instanceName, preserveOrder)
}

func (u *KeyUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*Key)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Annotation":
		GongUnmarshallPointer(&instance.Annotation, valueExpr, identifierMap)
	case "NameXSD":
		instance.NameXSD = GongExtractString(valueExpr)
	case "Selector":
		GongUnmarshallPointer(&instance.Selector, valueExpr, identifierMap)
	case "Fields":
		GongUnmarshallSliceOfPointers(&instance.Fields, valueExpr, identifierMap)
	}
	return nil
}

type KeyRefUnmarshaller struct{}

func (u *KeyRefUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(KeyRef), stage, identifier, instanceName, preserveOrder)
}

func (u *KeyRefUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*KeyRef)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Annotation":
		GongUnmarshallPointer(&instance.Annotation, valueExpr, identifierMap)
	case "NameXSD":
		instance.NameXSD = GongExtractString(valueExpr)
	case "Refer":
		instance.Refer = GongExtractString(valueExpr)
	case "Selector":
		GongUnmarshallPointer(&instance.Selector, valueExpr, identifierMap)
	case "Fields":
		GongUnmarshallSliceOfPointers(&instance.Fields, valueExpr, identifierMap)
	}
	return nil
}

type LengthUnmarshaller struct{}

func (u *LengthUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(Length), stage, identifier, instanceName, preserveOrder)
}

func (u *LengthUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*Length)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Annotation":
		GongUnmarshallPointer(&instance.Annotation, valueExpr, identifierMap)
	case "Value":
		instance.Value = GongExtractString(valueExpr)
	}
	return nil
}

type ListUnmarshaller struct{}

func (u *ListUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(List), stage, identifier, instanceName, preserveOrder)
}

func (u *ListUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*List)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Annotation":
		GongUnmarshallPointer(&instance.Annotation, valueExpr, identifierMap)
	case "ItemType":
		instance.ItemType = GongExtractString(valueExpr)
	case "SimpleType":
		GongUnmarshallPointer(&instance.SimpleType, valueExpr, identifierMap)
	}
	return nil
}

type MaxExclusiveUnmarshaller struct{}

func (u *MaxExclusiveUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(MaxExclusive), stage, identifier, instanceName, preserveOrder)
}

func (u *MaxExclusiveUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*MaxExclusive)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Annotation":
		GongUnmarshallPointer(&instance.Annotation, valueExpr, identifierMap)
	case "Value":
		instance.Value = GongExtractString(valueExpr)
	}
	return nil
}

type MaxInclusiveUnmarshaller struct{}

func (u *MaxInclusiveUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(MaxInclusive), stage, identifier, instanceName, preserveOrder)
}

func (u *MaxInclusiveUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*MaxInclusive)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Annotation":
		GongUnmarshallPointer(&instance.Annotation, valueExpr, identifierMap)
	case "Value":
		instance.Value = GongExtractString(valueExpr)
	}
	return nil
}

type MaxLengthUnmarshaller struct{}

func (u *MaxLengthUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(MaxLength), stage, identifier, instanceName, preserveOrder)
}

func (u *MaxLengthUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*MaxLength)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Annotation":
		GongUnmarshallPointer(&instance.Annotation, valueExpr, identifierMap)
	case "Value":
		instance.Value = GongExtractString(valueExpr)
	}
	return nil
}

type MinExclusiveUnmarshaller struct{}

func (u *MinExclusiveUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(MinExclusive), stage, identifier, instanceName, preserveOrder)
}

func (u *MinExclusiveUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*MinExclusive)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Annotation":
		GongUnmarshallPointer(&instance.Annotation, valueExpr, identifierMap)
	case "Value":
		instance.Value = GongExtractString(valueExpr)
	}
	return nil
}

type MinInclusiveUnmarshaller struct{}

func (u *MinInclusiveUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(MinInclusive), stage, identifier, instanceName, preserveOrder)
}

func (u *MinInclusiveUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*MinInclusive)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Annotation":
		GongUnmarshallPointer(&instance.Annotation, valueExpr, identifierMap)
	case "Value":
		instance.Value = GongExtractString(valueExpr)
	}
	return nil
}

type MinLengthUnmarshaller struct{}

func (u *MinLengthUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(MinLength), stage, identifier, instanceName, preserveOrder)
}

func (u *MinLengthUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*MinLength)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Annotation":
		GongUnmarshallPointer(&instance.Annotation, valueExpr, identifierMap)
	case "Value":
		instance.Value = GongExtractString(valueExpr)
	}
	return nil
}

type PatternUnmarshaller struct{}

func (u *PatternUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(Pattern), stage, identifier, instanceName, preserveOrder)
}

func (u *PatternUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*Pattern)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Annotation":
		GongUnmarshallPointer(&instance.Annotation, valueExpr, identifierMap)
	case "Value":
		instance.Value = GongExtractString(valueExpr)
	}
	return nil
}

type RestrictionUnmarshaller struct{}

func (u *RestrictionUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(Restriction), stage, identifier, instanceName, preserveOrder)
}

func (u *RestrictionUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*Restriction)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Annotation":
		GongUnmarshallPointer(&instance.Annotation, valueExpr, identifierMap)
	case "Base":
		instance.Base = GongExtractString(valueExpr)
	case "SimpleType":
		GongUnmarshallPointer(&instance.SimpleType, valueExpr, identifierMap)
	case "Enumerations":
		GongUnmarshallSliceOfPointers(&instance.Enumerations, valueExpr, identifierMap)
	case "MinInclusive":
		GongUnmarshallPointer(&instance.MinInclusive, valueExpr, identifierMap)
	case "MaxInclusive":
		GongUnmarshallPointer(&instance.MaxInclusive, valueExpr, identifierMap)
	case "MinExclusive":
		GongUnmarshallPointer(&instance.MinExclusive, valueExpr, identifierMap)
	case "MaxExclusive":
		GongUnmarshallPointer(&instance.MaxExclusive, valueExpr, identifierMap)
	case "Pattern":
		GongUnmarshallPointer(&instance.Pattern, valueExpr, identifierMap)
	case "WhiteSpace":
		GongUnmarshallPointer(&instance.WhiteSpace, valueExpr, identifierMap)
	case "MinLength":
		GongUnmarshallPointer(&instance.MinLength, valueExpr, identifierMap)
	case "MaxLength":
		GongUnmarshallPointer(&instance.MaxLength, valueExpr, identifierMap)
	case "Length":
		GongUnmarshallPointer(&instance.Length, valueExpr, identifierMap)
	case "TotalDigit":
		GongUnmarshallPointer(&instance.TotalDigit, valueExpr, identifierMap)
	case "FractionDigit":
		GongUnmarshallPointer(&instance.FractionDigit, valueExpr, identifierMap)
	case "OuterElementName":
		instance.OuterElementName = GongExtractString(valueExpr)
	case "Sequences":
		GongUnmarshallSliceOfPointers(&instance.Sequences, valueExpr, identifierMap)
	case "Alls":
		GongUnmarshallSliceOfPointers(&instance.Alls, valueExpr, identifierMap)
	case "Choices":
		GongUnmarshallSliceOfPointers(&instance.Choices, valueExpr, identifierMap)
	case "Groups":
		GongUnmarshallSliceOfPointers(&instance.Groups, valueExpr, identifierMap)
	case "Elements":
		GongUnmarshallSliceOfPointers(&instance.Elements, valueExpr, identifierMap)
	case "Order":
		instance.Order = GongExtractInt(valueExpr)
	case "Depth":
		instance.Depth = GongExtractInt(valueExpr)
	case "Parent":
		GongUnmarshallInterface(&instance.Parent, valueExpr, identifierMap)
	case "Children":
		GongUnmarshallSliceOfInterfaces(&instance.Children, valueExpr, identifierMap)
	case "MinOccurs":
		instance.MinOccurs = GongExtractString(valueExpr)
	case "MaxOccurs":
		instance.MaxOccurs = GongExtractString(valueExpr)
	case "Attributes":
		GongUnmarshallSliceOfPointers(&instance.Attributes, valueExpr, identifierMap)
	case "AttributeGroups":
		GongUnmarshallSliceOfPointers(&instance.AttributeGroups, valueExpr, identifierMap)
	}
	return nil
}

type SchemaUnmarshaller struct{}

func (u *SchemaUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(Schema), stage, identifier, instanceName, preserveOrder)
}

func (u *SchemaUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*Schema)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Xs":
		instance.Xs = GongExtractString(valueExpr)
	case "TargetNamespace":
		instance.TargetNamespace = GongExtractString(valueExpr)
	case "ElementFormDefault":
		instance.ElementFormDefault = GongExtractString(valueExpr)
	case "AttributeFormDefault":
		instance.AttributeFormDefault = GongExtractString(valueExpr)
	case "Version":
		instance.Version = GongExtractString(valueExpr)
	case "FilePath":
		instance.FilePath = GongExtractString(valueExpr)
	case "PackageName":
		instance.PackageName = GongExtractString(valueExpr)
	case "PackageRelDir":
		instance.PackageRelDir = GongExtractString(valueExpr)
	case "IsRootSchema":
		instance.IsRootSchema = GongExtractBool(valueExpr)
	case "Annotation":
		GongUnmarshallPointer(&instance.Annotation, valueExpr, identifierMap)
	case "Imports":
		GongUnmarshallSliceOfPointers(&instance.Imports, valueExpr, identifierMap)
	case "Includes":
		GongUnmarshallSliceOfPointers(&instance.Includes, valueExpr, identifierMap)
	case "Elements":
		GongUnmarshallSliceOfPointers(&instance.Elements, valueExpr, identifierMap)
	case "Attributes":
		GongUnmarshallSliceOfPointers(&instance.Attributes, valueExpr, identifierMap)
	case "SimpleTypes":
		GongUnmarshallSliceOfPointers(&instance.SimpleTypes, valueExpr, identifierMap)
	case "ComplexTypes":
		GongUnmarshallSliceOfPointers(&instance.ComplexTypes, valueExpr, identifierMap)
	case "AttributeGroups":
		GongUnmarshallSliceOfPointers(&instance.AttributeGroups, valueExpr, identifierMap)
	case "Groups":
		GongUnmarshallSliceOfPointers(&instance.Groups, valueExpr, identifierMap)
	case "Keys":
		GongUnmarshallSliceOfPointers(&instance.Keys, valueExpr, identifierMap)
	case "Uniques":
		GongUnmarshallSliceOfPointers(&instance.Uniques, valueExpr, identifierMap)
	case "KeyRefs":
		GongUnmarshallSliceOfPointers(&instance.KeyRefs, valueExpr, identifierMap)
	case "Order":
		instance.Order = GongExtractInt(valueExpr)
	case "Depth":
		instance.Depth = GongExtractInt(valueExpr)
	case "Parent":
		GongUnmarshallInterface(&instance.Parent, valueExpr, identifierMap)
	case "Children":
		GongUnmarshallSliceOfInterfaces(&instance.Children, valueExpr, identifierMap)
	}
	return nil
}

type SelectorUnmarshaller struct{}

func (u *SelectorUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(Selector), stage, identifier, instanceName, preserveOrder)
}

func (u *SelectorUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*Selector)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "XPath":
		instance.XPath = GongExtractString(valueExpr)
	}
	return nil
}

type SequenceUnmarshaller struct{}

func (u *SequenceUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(Sequence), stage, identifier, instanceName, preserveOrder)
}

func (u *SequenceUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*Sequence)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Annotation":
		GongUnmarshallPointer(&instance.Annotation, valueExpr, identifierMap)
	case "OuterElementName":
		instance.OuterElementName = GongExtractString(valueExpr)
	case "Sequences":
		GongUnmarshallSliceOfPointers(&instance.Sequences, valueExpr, identifierMap)
	case "Alls":
		GongUnmarshallSliceOfPointers(&instance.Alls, valueExpr, identifierMap)
	case "Choices":
		GongUnmarshallSliceOfPointers(&instance.Choices, valueExpr, identifierMap)
	case "Groups":
		GongUnmarshallSliceOfPointers(&instance.Groups, valueExpr, identifierMap)
	case "Elements":
		GongUnmarshallSliceOfPointers(&instance.Elements, valueExpr, identifierMap)
	case "Order":
		instance.Order = GongExtractInt(valueExpr)
	case "Depth":
		instance.Depth = GongExtractInt(valueExpr)
	case "Parent":
		GongUnmarshallInterface(&instance.Parent, valueExpr, identifierMap)
	case "Children":
		GongUnmarshallSliceOfInterfaces(&instance.Children, valueExpr, identifierMap)
	case "MinOccurs":
		instance.MinOccurs = GongExtractString(valueExpr)
	case "MaxOccurs":
		instance.MaxOccurs = GongExtractString(valueExpr)
	case "OuterParticle":
		GongUnmarshallInterface(&instance.OuterParticle, valueExpr, identifierMap)
	}
	return nil
}

type SimpleContentUnmarshaller struct{}

func (u *SimpleContentUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(SimpleContent), stage, identifier, instanceName, preserveOrder)
}

func (u *SimpleContentUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*SimpleContent)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Extension":
		GongUnmarshallPointer(&instance.Extension, valueExpr, identifierMap)
	case "Restriction":
		GongUnmarshallPointer(&instance.Restriction, valueExpr, identifierMap)
	}
	return nil
}

type SimpleTypeUnmarshaller struct{}

func (u *SimpleTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(SimpleType), stage, identifier, instanceName, preserveOrder)
}

func (u *SimpleTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*SimpleType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Annotation":
		GongUnmarshallPointer(&instance.Annotation, valueExpr, identifierMap)
	case "NameXSD":
		instance.NameXSD = GongExtractString(valueExpr)
	case "Restriction":
		GongUnmarshallPointer(&instance.Restriction, valueExpr, identifierMap)
	case "Union":
		GongUnmarshallPointer(&instance.Union, valueExpr, identifierMap)
	case "List":
		GongUnmarshallPointer(&instance.List, valueExpr, identifierMap)
	case "HasNameConflict":
		instance.HasNameConflict = GongExtractBool(valueExpr)
	case "GoIdentifier":
		instance.GoIdentifier = GongExtractString(valueExpr)
	case "Order":
		instance.Order = GongExtractInt(valueExpr)
	case "Depth":
		instance.Depth = GongExtractInt(valueExpr)
	case "Parent":
		GongUnmarshallInterface(&instance.Parent, valueExpr, identifierMap)
	case "Children":
		GongUnmarshallSliceOfInterfaces(&instance.Children, valueExpr, identifierMap)
	}
	return nil
}

type TotalDigitUnmarshaller struct{}

func (u *TotalDigitUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(TotalDigit), stage, identifier, instanceName, preserveOrder)
}

func (u *TotalDigitUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*TotalDigit)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Annotation":
		GongUnmarshallPointer(&instance.Annotation, valueExpr, identifierMap)
	case "Value":
		instance.Value = GongExtractString(valueExpr)
	}
	return nil
}

type UnionUnmarshaller struct{}

func (u *UnionUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(Union), stage, identifier, instanceName, preserveOrder)
}

func (u *UnionUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*Union)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Annotation":
		GongUnmarshallPointer(&instance.Annotation, valueExpr, identifierMap)
	case "MemberTypes":
		instance.MemberTypes = GongExtractString(valueExpr)
	case "SimpleTypes":
		GongUnmarshallSliceOfPointers(&instance.SimpleTypes, valueExpr, identifierMap)
	}
	return nil
}

type UniqueUnmarshaller struct{}

func (u *UniqueUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(Unique), stage, identifier, instanceName, preserveOrder)
}

func (u *UniqueUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*Unique)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Annotation":
		GongUnmarshallPointer(&instance.Annotation, valueExpr, identifierMap)
	case "NameXSD":
		instance.NameXSD = GongExtractString(valueExpr)
	case "Selector":
		GongUnmarshallPointer(&instance.Selector, valueExpr, identifierMap)
	case "Fields":
		GongUnmarshallSliceOfPointers(&instance.Fields, valueExpr, identifierMap)
	}
	return nil
}

type WhiteSpaceUnmarshaller struct{}

func (u *WhiteSpaceUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(WhiteSpace), stage, identifier, instanceName, preserveOrder)
}

func (u *WhiteSpaceUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*WhiteSpace)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Annotation":
		GongUnmarshallPointer(&instance.Annotation, valueExpr, identifierMap)
	case "Value":
		instance.Value = GongExtractString(valueExpr)
	}
	return nil
}

type XSDImportUnmarshaller struct{}

func (u *XSDImportUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(XSDImport), stage, identifier, instanceName, preserveOrder)
}

func (u *XSDImportUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*XSDImport)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Annotation":
		GongUnmarshallPointer(&instance.Annotation, valueExpr, identifierMap)
	case "Namespace":
		instance.Namespace = GongExtractString(valueExpr)
	case "SchemaLocation":
		instance.SchemaLocation = GongExtractString(valueExpr)
	}
	return nil
}

type XSDIncludeUnmarshaller struct{}

func (u *XSDIncludeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(XSDInclude), stage, identifier, instanceName, preserveOrder)
}

func (u *XSDIncludeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*XSDInclude)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Annotation":
		GongUnmarshallPointer(&instance.Annotation, valueExpr, identifierMap)
	case "SchemaLocation":
		instance.SchemaLocation = GongExtractString(valueExpr)
	}
	return nil
}
