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

// ParseAstOwnDirectory parses only this stage's own file (stage_archimate.go) inside dirPath
func (stage *Stage) ParseAstOwnDirectory(dirPath string, preserveOrder bool) error {
	stageFilePath := filepath.Join(dirPath, "stage_archimate.go")
	if _, err := os.Stat(stageFilePath); os.IsNotExist(err) {
		return nil
	}
	inFile, fset, err := gong_runtime.ParseAstFile(stageFilePath)
	if err != nil {
		return err
	}
	return stage.ParseAstFileFromAst(inFile, fset, preserveOrder)
}

// ParseAstOwnDirectoryFiles parses only this stage's own file (stage_archimate.go) from an in-memory directory map
func (stage *Stage) ParseAstOwnDirectoryFiles(files map[string][]byte, preserveOrder bool) error {
	raw, ok := files["stage_archimate.go"]
	if !ok {
		return nil
	}
	fset := token.NewFileSet()
	inFile, err := parser.ParseFile(fset, "stage_archimate.go", raw, parser.ParseComments)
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
		for _, inst := range tmpStage.GetInstancesByOrder[*ArchimateElement]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*ConnectionShape]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*ControlPointShape]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*Diagram]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*DiagramGroupShape]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*DiagramNoteShape]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*ElementShape]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*Folder]() {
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
		for _, inst := range tmpStage.GetInstancesByOrder[*Property]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*Relationship]() {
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
		"github.com/fullstack-lang/gong/dsm/archimate/go/models": true,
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
		case "github.com/fullstack-lang/gong/dsm/archimate/go/models":
			aliasToCanonical[alias] = "models"
		}
	}
	_ = importPathToFileAlias

	identifierMap := make(map[string]any)

	if stage != nil {
		for _, instance := range stage.GetInstances() {
			identifierMap[instance.GongGetIdentifier(stage)] = instance
			identifierMap[strings.Replace(instance.GongGetIdentifier(stage), "__models__", "__archimate__", 1)] = instance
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
		} else if pkgAlias == "" || pkgAlias == "models" || pkgAlias == "archimate" || len(inFile.Imports) == 0 {
			pkgAlias = "models"
		}
		switch pkgAlias {
		case "models":
			switch ev.StructName {
			case "ArchimateElement":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.ArchimateElementOrder {
							stage.ArchimateElementOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(ArchimateElement)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ConnectionShape":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.ConnectionShapeOrder {
							stage.ConnectionShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(ConnectionShape)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ControlPointShape":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.ControlPointShapeOrder {
							stage.ControlPointShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(ControlPointShape)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "Diagram":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.DiagramOrder {
							stage.DiagramOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(Diagram)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "DiagramGroupShape":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.DiagramGroupShapeOrder {
							stage.DiagramGroupShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(DiagramGroupShape)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "DiagramNoteShape":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.DiagramNoteShapeOrder {
							stage.DiagramNoteShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(DiagramNoteShape)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ElementShape":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.ElementShapeOrder {
							stage.ElementShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(ElementShape)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "Folder":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.FolderOrder {
							stage.FolderOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(Folder)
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
			case "Property":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.PropertyOrder {
							stage.PropertyOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(Property)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "Relationship":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.RelationshipOrder {
							stage.RelationshipOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(Relationship)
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
		case *ArchimateElement:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *ConnectionShape:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *ControlPointShape:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *Diagram:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *DiagramGroupShape:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *DiagramNoteShape:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *ElementShape:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *Folder:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *Library:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *Property:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *Relationship:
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
					} else if pkgAlias == "" || pkgAlias == "models" || pkgAlias == "archimate" || len(inFile.Imports) == 0 {
						pkgAlias = "models"
					}

					switch pkgAlias {
			case "models":
				switch typeName {
				case "ArchimateElement":
					identifierMap[ident.Name] = __gong__stageSetInit(new(ArchimateElement), stage, ident.Name, instanceName, preserveOrder)
				case "ConnectionShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(ConnectionShape), stage, ident.Name, instanceName, preserveOrder)
				case "ControlPointShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(ControlPointShape), stage, ident.Name, instanceName, preserveOrder)
				case "Diagram":
					identifierMap[ident.Name] = __gong__stageSetInit(new(Diagram), stage, ident.Name, instanceName, preserveOrder)
				case "DiagramGroupShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(DiagramGroupShape), stage, ident.Name, instanceName, preserveOrder)
				case "DiagramNoteShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(DiagramNoteShape), stage, ident.Name, instanceName, preserveOrder)
				case "ElementShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(ElementShape), stage, ident.Name, instanceName, preserveOrder)
				case "Folder":
					identifierMap[ident.Name] = __gong__stageSetInit(new(Folder), stage, ident.Name, instanceName, preserveOrder)
				case "Library":
					identifierMap[ident.Name] = __gong__stageSetInit(new(Library), stage, ident.Name, instanceName, preserveOrder)
				case "Property":
					identifierMap[ident.Name] = __gong__stageSetInit(new(Property), stage, ident.Name, instanceName, preserveOrder)
				case "Relationship":
					identifierMap[ident.Name] = __gong__stageSetInit(new(Relationship), stage, ident.Name, instanceName, preserveOrder)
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
				case *ArchimateElement:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "ArchimateID":
						inst.ArchimateID = GongExtractString(rhs)
					case "Layer":
						GongUnmarshallEnum(&inst.Layer, rhs)
					case "ElementType":
						GongUnmarshallEnum(&inst.ElementType, rhs)
					case "JunctionType":
						GongUnmarshallEnum(&inst.JunctionType, rhs)
					case "Specialization":
						inst.Specialization = GongExtractString(rhs)
					case "Documentation":
						inst.Documentation = GongExtractString(rhs)
					case "Properties":
						__gong__assignSliceOfPointers(&inst.Properties, rhs, identifierMap)
					case "ComputedPrefix":
						inst.ComputedPrefix = GongExtractString(rhs)
					case "IsExpanded":
						inst.IsExpanded = GongExtractBool(rhs)
					case "IsPropertiesNodeExpanded":
						inst.IsPropertiesNodeExpanded = GongExtractBool(rhs)
					}
				case *ConnectionShape:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "ArchimateID":
						inst.ArchimateID = GongExtractString(rhs)
					case "Label":
						inst.Label = GongExtractString(rhs)
					case "Documentation":
						inst.Documentation = GongExtractString(rhs)
					case "Relationship":
						__gong__assignPointer(&inst.Relationship, rhs, identifierMap)
					case "SourceElementShape":
						__gong__assignPointer(&inst.SourceElementShape, rhs, identifierMap)
					case "TargetElementShape":
						__gong__assignPointer(&inst.TargetElementShape, rhs, identifierMap)
					case "SourceGroupShape":
						__gong__assignPointer(&inst.SourceGroupShape, rhs, identifierMap)
					case "TargetGroupShape":
						__gong__assignPointer(&inst.TargetGroupShape, rhs, identifierMap)
					case "SourceNoteShape":
						__gong__assignPointer(&inst.SourceNoteShape, rhs, identifierMap)
					case "TargetNoteShape":
						__gong__assignPointer(&inst.TargetNoteShape, rhs, identifierMap)
					case "SourceConnectionShape":
						__gong__assignPointer(&inst.SourceConnectionShape, rhs, identifierMap)
					case "TargetConnectionShape":
						__gong__assignPointer(&inst.TargetConnectionShape, rhs, identifierMap)
					case "IsOrthogonal":
						inst.IsOrthogonal = GongExtractBool(rhs)
					case "LineStyle":
						inst.LineStyle = GongExtractInt(rhs)
					case "TextPosition":
						inst.TextPosition = GongExtractInt(rhs)
					case "ControlPointShapes":
						__gong__assignSliceOfPointers(&inst.ControlPointShapes, rhs, identifierMap)
					case "Properties":
						__gong__assignSliceOfPointers(&inst.Properties, rhs, identifierMap)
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
				case *ControlPointShape:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "AbsX":
						inst.AbsX = GongExtractFloat(rhs)
					case "AbsY":
						inst.AbsY = GongExtractFloat(rhs)
					case "HasAbsCoords":
						inst.HasAbsCoords = GongExtractBool(rhs)
					case "X_Relative":
						inst.X_Relative = GongExtractFloat(rhs)
					case "Y_Relative":
						inst.Y_Relative = GongExtractFloat(rhs)
					case "IsStartShapeTheClosestShape":
						inst.IsStartShapeTheClosestShape = GongExtractBool(rhs)
					}
				case *Diagram:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "ArchimateID":
						inst.ArchimateID = GongExtractString(rhs)
					case "DiagramKind":
						GongUnmarshallEnum(&inst.DiagramKind, rhs)
					case "Viewpoint":
						GongUnmarshallEnum(&inst.Viewpoint, rhs)
					case "ConnectionRouterType":
						inst.ConnectionRouterType = GongExtractString(rhs)
					case "Background":
						inst.Background = GongExtractInt(rhs)
					case "Documentation":
						inst.Documentation = GongExtractString(rhs)
					case "Properties":
						__gong__assignSliceOfPointers(&inst.Properties, rhs, identifierMap)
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
					case "Elements":
						__gong__assignSliceOfPointers(&inst.Elements, rhs, identifierMap)
					case "Element_Shapes":
						__gong__assignSliceOfPointers(&inst.Element_Shapes, rhs, identifierMap)
					case "Group_Shapes":
						__gong__assignSliceOfPointers(&inst.Group_Shapes, rhs, identifierMap)
					case "Note_Shapes":
						__gong__assignSliceOfPointers(&inst.Note_Shapes, rhs, identifierMap)
					case "Relationships":
						__gong__assignSliceOfPointers(&inst.Relationships, rhs, identifierMap)
					case "Connection_Shapes":
						__gong__assignSliceOfPointers(&inst.Connection_Shapes, rhs, identifierMap)
					case "IsStrategyNodeExpanded":
						inst.IsStrategyNodeExpanded = GongExtractBool(rhs)
					case "IsBusinessNodeExpanded":
						inst.IsBusinessNodeExpanded = GongExtractBool(rhs)
					case "IsApplicationNodeExpanded":
						inst.IsApplicationNodeExpanded = GongExtractBool(rhs)
					case "IsTechnologyNodeExpanded":
						inst.IsTechnologyNodeExpanded = GongExtractBool(rhs)
					case "IsPhysicalNodeExpanded":
						inst.IsPhysicalNodeExpanded = GongExtractBool(rhs)
					case "IsMotivationNodeExpanded":
						inst.IsMotivationNodeExpanded = GongExtractBool(rhs)
					case "IsImplementationNodeExpanded":
						inst.IsImplementationNodeExpanded = GongExtractBool(rhs)
					case "IsOtherNodeExpanded":
						inst.IsOtherNodeExpanded = GongExtractBool(rhs)
					case "IsRelationshipsNodeExpanded":
						inst.IsRelationshipsNodeExpanded = GongExtractBool(rhs)
					case "IsAnnotationsNodeExpanded":
						inst.IsAnnotationsNodeExpanded = GongExtractBool(rhs)
					case "ElementsWhoseNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.ElementsWhoseNodeIsExpanded, rhs, identifierMap)
					}
				case *DiagramGroupShape:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "ArchimateID":
						inst.ArchimateID = GongExtractString(rhs)
					case "Label":
						inst.Label = GongExtractString(rhs)
					case "Documentation":
						inst.Documentation = GongExtractString(rhs)
					case "ParentGroupShape":
						__gong__assignPointer(&inst.ParentGroupShape, rhs, identifierMap)
					case "ParentElementShape":
						__gong__assignPointer(&inst.ParentElementShape, rhs, identifierMap)
					case "BorderType":
						inst.BorderType = GongExtractInt(rhs)
					case "TextAlignment":
						inst.TextAlignment = GongExtractInt(rhs)
					case "TextPosition":
						inst.TextPosition = GongExtractInt(rhs)
					case "IsLocked":
						inst.IsLocked = GongExtractBool(rhs)
					case "Properties":
						__gong__assignSliceOfPointers(&inst.Properties, rhs, identifierMap)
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
					}
				case *DiagramNoteShape:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "ArchimateID":
						inst.ArchimateID = GongExtractString(rhs)
					case "VisualKind":
						GongUnmarshallEnum(&inst.VisualKind, rhs)
					case "Content":
						inst.Content = GongExtractString(rhs)
					case "Notes":
						inst.Notes = GongExtractString(rhs)
					case "ReferencedDiagram":
						__gong__assignPointer(&inst.ReferencedDiagram, rhs, identifierMap)
					case "ParentGroupShape":
						__gong__assignPointer(&inst.ParentGroupShape, rhs, identifierMap)
					case "ParentElementShape":
						__gong__assignPointer(&inst.ParentElementShape, rhs, identifierMap)
					case "BorderType":
						inst.BorderType = GongExtractInt(rhs)
					case "TextAlignment":
						inst.TextAlignment = GongExtractInt(rhs)
					case "TextPosition":
						inst.TextPosition = GongExtractInt(rhs)
					case "IsLocked":
						inst.IsLocked = GongExtractBool(rhs)
					case "ImagePath":
						inst.ImagePath = GongExtractString(rhs)
					case "Properties":
						__gong__assignSliceOfPointers(&inst.Properties, rhs, identifierMap)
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
					}
				case *ElementShape:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "ArchimateID":
						inst.ArchimateID = GongExtractString(rhs)
					case "Element":
						__gong__assignPointer(&inst.Element, rhs, identifierMap)
					case "ParentElementShape":
						__gong__assignPointer(&inst.ParentElementShape, rhs, identifierMap)
					case "ParentGroupShape":
						__gong__assignPointer(&inst.ParentGroupShape, rhs, identifierMap)
					case "TextAlignment":
						inst.TextAlignment = GongExtractInt(rhs)
					case "TextPosition":
						inst.TextPosition = GongExtractInt(rhs)
					case "FigureType":
						inst.FigureType = GongExtractInt(rhs)
					case "Properties":
						__gong__assignSliceOfPointers(&inst.Properties, rhs, identifierMap)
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
				case *Folder:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "ArchimateID":
						inst.ArchimateID = GongExtractString(rhs)
					case "FolderType":
						GongUnmarshallEnum(&inst.FolderType, rhs)
					case "Documentation":
						inst.Documentation = GongExtractString(rhs)
					case "SubFolders":
						__gong__assignSliceOfPointers(&inst.SubFolders, rhs, identifierMap)
					case "Elements":
						__gong__assignSliceOfPointers(&inst.Elements, rhs, identifierMap)
					case "Relationships":
						__gong__assignSliceOfPointers(&inst.Relationships, rhs, identifierMap)
					case "Diagrams":
						__gong__assignSliceOfPointers(&inst.Diagrams, rhs, identifierMap)
					case "Properties":
						__gong__assignSliceOfPointers(&inst.Properties, rhs, identifierMap)
					case "ComputedPrefix":
						inst.ComputedPrefix = GongExtractString(rhs)
					case "IsExpanded":
						inst.IsExpanded = GongExtractBool(rhs)
					case "SubFoldersWhoseNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.SubFoldersWhoseNodeIsExpanded, rhs, identifierMap)
					case "ElementsWhoseNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.ElementsWhoseNodeIsExpanded, rhs, identifierMap)
					case "RelationshipsWhoseNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.RelationshipsWhoseNodeIsExpanded, rhs, identifierMap)
					case "DiagramsWhoseNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.DiagramsWhoseNodeIsExpanded, rhs, identifierMap)
					case "IsPropertiesNodeExpanded":
						inst.IsPropertiesNodeExpanded = GongExtractBool(rhs)
					}
				case *Library:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "ArchimateID":
						inst.ArchimateID = GongExtractString(rhs)
					case "Version":
						inst.Version = GongExtractString(rhs)
					case "Purpose":
						inst.Purpose = GongExtractString(rhs)
					case "ComputedPrefix":
						inst.ComputedPrefix = GongExtractString(rhs)
					case "IsExpanded":
						inst.IsExpanded = GongExtractBool(rhs)
					case "SubLibraries":
						__gong__assignSliceOfPointers(&inst.SubLibraries, rhs, identifierMap)
					case "Folders":
						__gong__assignSliceOfPointers(&inst.Folders, rhs, identifierMap)
					case "Elements":
						__gong__assignSliceOfPointers(&inst.Elements, rhs, identifierMap)
					case "Relationships":
						__gong__assignSliceOfPointers(&inst.Relationships, rhs, identifierMap)
					case "Diagrams":
						__gong__assignSliceOfPointers(&inst.Diagrams, rhs, identifierMap)
					case "Properties":
						__gong__assignSliceOfPointers(&inst.Properties, rhs, identifierMap)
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
					case "IsFoldersNodeExpanded":
						inst.IsFoldersNodeExpanded = GongExtractBool(rhs)
					case "FoldersWhoseNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.FoldersWhoseNodeIsExpanded, rhs, identifierMap)
					case "IsElementsNodeExpanded":
						inst.IsElementsNodeExpanded = GongExtractBool(rhs)
					case "ElementsWhoseNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.ElementsWhoseNodeIsExpanded, rhs, identifierMap)
					case "IsRelationshipsNodeExpanded":
						inst.IsRelationshipsNodeExpanded = GongExtractBool(rhs)
					case "RelationshipsWhoseNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.RelationshipsWhoseNodeIsExpanded, rhs, identifierMap)
					case "IsDiagramsNodeExpanded":
						inst.IsDiagramsNodeExpanded = GongExtractBool(rhs)
					case "DiagramsWhoseNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.DiagramsWhoseNodeIsExpanded, rhs, identifierMap)
					case "IsPropertiesNodeExpanded":
						inst.IsPropertiesNodeExpanded = GongExtractBool(rhs)
					}
				case *Property:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Value":
						inst.Value = GongExtractString(rhs)
					case "ComputedPrefix":
						inst.ComputedPrefix = GongExtractString(rhs)
					case "IsExpanded":
						inst.IsExpanded = GongExtractBool(rhs)
					}
				case *Relationship:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "ArchimateID":
						inst.ArchimateID = GongExtractString(rhs)
					case "RelationshipType":
						GongUnmarshallEnum(&inst.RelationshipType, rhs)
					case "Source":
						__gong__assignPointer(&inst.Source, rhs, identifierMap)
					case "Target":
						__gong__assignPointer(&inst.Target, rhs, identifierMap)
					case "SourceRelationship":
						__gong__assignPointer(&inst.SourceRelationship, rhs, identifierMap)
					case "TargetRelationship":
						__gong__assignPointer(&inst.TargetRelationship, rhs, identifierMap)
					case "AccessType":
						GongUnmarshallEnum(&inst.AccessType, rhs)
					case "InfluenceStrength":
						inst.InfluenceStrength = GongExtractString(rhs)
					case "IsDirected":
						inst.IsDirected = GongExtractBool(rhs)
					case "Specialization":
						inst.Specialization = GongExtractString(rhs)
					case "Documentation":
						inst.Documentation = GongExtractString(rhs)
					case "Properties":
						__gong__assignSliceOfPointers(&inst.Properties, rhs, identifierMap)
					case "ComputedPrefix":
						inst.ComputedPrefix = GongExtractString(rhs)
					case "IsExpanded":
						inst.IsExpanded = GongExtractBool(rhs)
					case "IsPropertiesNodeExpanded":
						inst.IsPropertiesNodeExpanded = GongExtractBool(rhs)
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
type ArchimateElementUnmarshaller struct{}

func (u *ArchimateElementUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(ArchimateElement), stage, identifier, instanceName, preserveOrder)
}

func (u *ArchimateElementUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*ArchimateElement)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "ArchimateID":
		instance.ArchimateID = GongExtractString(valueExpr)
	case "Layer":
		GongUnmarshallEnum(&instance.Layer, valueExpr)
	case "ElementType":
		GongUnmarshallEnum(&instance.ElementType, valueExpr)
	case "JunctionType":
		GongUnmarshallEnum(&instance.JunctionType, valueExpr)
	case "Specialization":
		instance.Specialization = GongExtractString(valueExpr)
	case "Documentation":
		instance.Documentation = GongExtractString(valueExpr)
	case "Properties":
		GongUnmarshallSliceOfPointers(&instance.Properties, valueExpr, identifierMap)
	case "ComputedPrefix":
		instance.ComputedPrefix = GongExtractString(valueExpr)
	case "IsExpanded":
		instance.IsExpanded = GongExtractBool(valueExpr)
	case "IsPropertiesNodeExpanded":
		instance.IsPropertiesNodeExpanded = GongExtractBool(valueExpr)
	}
	return nil
}

type ConnectionShapeUnmarshaller struct{}

func (u *ConnectionShapeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(ConnectionShape), stage, identifier, instanceName, preserveOrder)
}

func (u *ConnectionShapeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*ConnectionShape)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "ArchimateID":
		instance.ArchimateID = GongExtractString(valueExpr)
	case "Label":
		instance.Label = GongExtractString(valueExpr)
	case "Documentation":
		instance.Documentation = GongExtractString(valueExpr)
	case "Relationship":
		GongUnmarshallPointer(&instance.Relationship, valueExpr, identifierMap)
	case "SourceElementShape":
		GongUnmarshallPointer(&instance.SourceElementShape, valueExpr, identifierMap)
	case "TargetElementShape":
		GongUnmarshallPointer(&instance.TargetElementShape, valueExpr, identifierMap)
	case "SourceGroupShape":
		GongUnmarshallPointer(&instance.SourceGroupShape, valueExpr, identifierMap)
	case "TargetGroupShape":
		GongUnmarshallPointer(&instance.TargetGroupShape, valueExpr, identifierMap)
	case "SourceNoteShape":
		GongUnmarshallPointer(&instance.SourceNoteShape, valueExpr, identifierMap)
	case "TargetNoteShape":
		GongUnmarshallPointer(&instance.TargetNoteShape, valueExpr, identifierMap)
	case "SourceConnectionShape":
		GongUnmarshallPointer(&instance.SourceConnectionShape, valueExpr, identifierMap)
	case "TargetConnectionShape":
		GongUnmarshallPointer(&instance.TargetConnectionShape, valueExpr, identifierMap)
	case "IsOrthogonal":
		instance.IsOrthogonal = GongExtractBool(valueExpr)
	case "LineStyle":
		instance.LineStyle = GongExtractInt(valueExpr)
	case "TextPosition":
		instance.TextPosition = GongExtractInt(valueExpr)
	case "ControlPointShapes":
		GongUnmarshallSliceOfPointers(&instance.ControlPointShapes, valueExpr, identifierMap)
	case "Properties":
		GongUnmarshallSliceOfPointers(&instance.Properties, valueExpr, identifierMap)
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

type ControlPointShapeUnmarshaller struct{}

func (u *ControlPointShapeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(ControlPointShape), stage, identifier, instanceName, preserveOrder)
}

func (u *ControlPointShapeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*ControlPointShape)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "AbsX":
		instance.AbsX = GongExtractFloat(valueExpr)
	case "AbsY":
		instance.AbsY = GongExtractFloat(valueExpr)
	case "HasAbsCoords":
		instance.HasAbsCoords = GongExtractBool(valueExpr)
	case "X_Relative":
		instance.X_Relative = GongExtractFloat(valueExpr)
	case "Y_Relative":
		instance.Y_Relative = GongExtractFloat(valueExpr)
	case "IsStartShapeTheClosestShape":
		instance.IsStartShapeTheClosestShape = GongExtractBool(valueExpr)
	}
	return nil
}

type DiagramUnmarshaller struct{}

func (u *DiagramUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(Diagram), stage, identifier, instanceName, preserveOrder)
}

func (u *DiagramUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*Diagram)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "ArchimateID":
		instance.ArchimateID = GongExtractString(valueExpr)
	case "DiagramKind":
		GongUnmarshallEnum(&instance.DiagramKind, valueExpr)
	case "Viewpoint":
		GongUnmarshallEnum(&instance.Viewpoint, valueExpr)
	case "ConnectionRouterType":
		instance.ConnectionRouterType = GongExtractString(valueExpr)
	case "Background":
		instance.Background = GongExtractInt(valueExpr)
	case "Documentation":
		instance.Documentation = GongExtractString(valueExpr)
	case "Properties":
		GongUnmarshallSliceOfPointers(&instance.Properties, valueExpr, identifierMap)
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
	case "Elements":
		GongUnmarshallSliceOfPointers(&instance.Elements, valueExpr, identifierMap)
	case "Element_Shapes":
		GongUnmarshallSliceOfPointers(&instance.Element_Shapes, valueExpr, identifierMap)
	case "Group_Shapes":
		GongUnmarshallSliceOfPointers(&instance.Group_Shapes, valueExpr, identifierMap)
	case "Note_Shapes":
		GongUnmarshallSliceOfPointers(&instance.Note_Shapes, valueExpr, identifierMap)
	case "Relationships":
		GongUnmarshallSliceOfPointers(&instance.Relationships, valueExpr, identifierMap)
	case "Connection_Shapes":
		GongUnmarshallSliceOfPointers(&instance.Connection_Shapes, valueExpr, identifierMap)
	case "IsStrategyNodeExpanded":
		instance.IsStrategyNodeExpanded = GongExtractBool(valueExpr)
	case "IsBusinessNodeExpanded":
		instance.IsBusinessNodeExpanded = GongExtractBool(valueExpr)
	case "IsApplicationNodeExpanded":
		instance.IsApplicationNodeExpanded = GongExtractBool(valueExpr)
	case "IsTechnologyNodeExpanded":
		instance.IsTechnologyNodeExpanded = GongExtractBool(valueExpr)
	case "IsPhysicalNodeExpanded":
		instance.IsPhysicalNodeExpanded = GongExtractBool(valueExpr)
	case "IsMotivationNodeExpanded":
		instance.IsMotivationNodeExpanded = GongExtractBool(valueExpr)
	case "IsImplementationNodeExpanded":
		instance.IsImplementationNodeExpanded = GongExtractBool(valueExpr)
	case "IsOtherNodeExpanded":
		instance.IsOtherNodeExpanded = GongExtractBool(valueExpr)
	case "IsRelationshipsNodeExpanded":
		instance.IsRelationshipsNodeExpanded = GongExtractBool(valueExpr)
	case "IsAnnotationsNodeExpanded":
		instance.IsAnnotationsNodeExpanded = GongExtractBool(valueExpr)
	case "ElementsWhoseNodeIsExpanded":
		GongUnmarshallSliceOfPointers(&instance.ElementsWhoseNodeIsExpanded, valueExpr, identifierMap)
	}
	return nil
}

type DiagramGroupShapeUnmarshaller struct{}

func (u *DiagramGroupShapeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(DiagramGroupShape), stage, identifier, instanceName, preserveOrder)
}

func (u *DiagramGroupShapeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*DiagramGroupShape)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "ArchimateID":
		instance.ArchimateID = GongExtractString(valueExpr)
	case "Label":
		instance.Label = GongExtractString(valueExpr)
	case "Documentation":
		instance.Documentation = GongExtractString(valueExpr)
	case "ParentGroupShape":
		GongUnmarshallPointer(&instance.ParentGroupShape, valueExpr, identifierMap)
	case "ParentElementShape":
		GongUnmarshallPointer(&instance.ParentElementShape, valueExpr, identifierMap)
	case "BorderType":
		instance.BorderType = GongExtractInt(valueExpr)
	case "TextAlignment":
		instance.TextAlignment = GongExtractInt(valueExpr)
	case "TextPosition":
		instance.TextPosition = GongExtractInt(valueExpr)
	case "IsLocked":
		instance.IsLocked = GongExtractBool(valueExpr)
	case "Properties":
		GongUnmarshallSliceOfPointers(&instance.Properties, valueExpr, identifierMap)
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
	}
	return nil
}

type DiagramNoteShapeUnmarshaller struct{}

func (u *DiagramNoteShapeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(DiagramNoteShape), stage, identifier, instanceName, preserveOrder)
}

func (u *DiagramNoteShapeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*DiagramNoteShape)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "ArchimateID":
		instance.ArchimateID = GongExtractString(valueExpr)
	case "VisualKind":
		GongUnmarshallEnum(&instance.VisualKind, valueExpr)
	case "Content":
		instance.Content = GongExtractString(valueExpr)
	case "Notes":
		instance.Notes = GongExtractString(valueExpr)
	case "ReferencedDiagram":
		GongUnmarshallPointer(&instance.ReferencedDiagram, valueExpr, identifierMap)
	case "ParentGroupShape":
		GongUnmarshallPointer(&instance.ParentGroupShape, valueExpr, identifierMap)
	case "ParentElementShape":
		GongUnmarshallPointer(&instance.ParentElementShape, valueExpr, identifierMap)
	case "BorderType":
		instance.BorderType = GongExtractInt(valueExpr)
	case "TextAlignment":
		instance.TextAlignment = GongExtractInt(valueExpr)
	case "TextPosition":
		instance.TextPosition = GongExtractInt(valueExpr)
	case "IsLocked":
		instance.IsLocked = GongExtractBool(valueExpr)
	case "ImagePath":
		instance.ImagePath = GongExtractString(valueExpr)
	case "Properties":
		GongUnmarshallSliceOfPointers(&instance.Properties, valueExpr, identifierMap)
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
	}
	return nil
}

type ElementShapeUnmarshaller struct{}

func (u *ElementShapeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(ElementShape), stage, identifier, instanceName, preserveOrder)
}

func (u *ElementShapeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*ElementShape)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "ArchimateID":
		instance.ArchimateID = GongExtractString(valueExpr)
	case "Element":
		GongUnmarshallPointer(&instance.Element, valueExpr, identifierMap)
	case "ParentElementShape":
		GongUnmarshallPointer(&instance.ParentElementShape, valueExpr, identifierMap)
	case "ParentGroupShape":
		GongUnmarshallPointer(&instance.ParentGroupShape, valueExpr, identifierMap)
	case "TextAlignment":
		instance.TextAlignment = GongExtractInt(valueExpr)
	case "TextPosition":
		instance.TextPosition = GongExtractInt(valueExpr)
	case "FigureType":
		instance.FigureType = GongExtractInt(valueExpr)
	case "Properties":
		GongUnmarshallSliceOfPointers(&instance.Properties, valueExpr, identifierMap)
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

type FolderUnmarshaller struct{}

func (u *FolderUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(Folder), stage, identifier, instanceName, preserveOrder)
}

func (u *FolderUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*Folder)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "ArchimateID":
		instance.ArchimateID = GongExtractString(valueExpr)
	case "FolderType":
		GongUnmarshallEnum(&instance.FolderType, valueExpr)
	case "Documentation":
		instance.Documentation = GongExtractString(valueExpr)
	case "SubFolders":
		GongUnmarshallSliceOfPointers(&instance.SubFolders, valueExpr, identifierMap)
	case "Elements":
		GongUnmarshallSliceOfPointers(&instance.Elements, valueExpr, identifierMap)
	case "Relationships":
		GongUnmarshallSliceOfPointers(&instance.Relationships, valueExpr, identifierMap)
	case "Diagrams":
		GongUnmarshallSliceOfPointers(&instance.Diagrams, valueExpr, identifierMap)
	case "Properties":
		GongUnmarshallSliceOfPointers(&instance.Properties, valueExpr, identifierMap)
	case "ComputedPrefix":
		instance.ComputedPrefix = GongExtractString(valueExpr)
	case "IsExpanded":
		instance.IsExpanded = GongExtractBool(valueExpr)
	case "SubFoldersWhoseNodeIsExpanded":
		GongUnmarshallSliceOfPointers(&instance.SubFoldersWhoseNodeIsExpanded, valueExpr, identifierMap)
	case "ElementsWhoseNodeIsExpanded":
		GongUnmarshallSliceOfPointers(&instance.ElementsWhoseNodeIsExpanded, valueExpr, identifierMap)
	case "RelationshipsWhoseNodeIsExpanded":
		GongUnmarshallSliceOfPointers(&instance.RelationshipsWhoseNodeIsExpanded, valueExpr, identifierMap)
	case "DiagramsWhoseNodeIsExpanded":
		GongUnmarshallSliceOfPointers(&instance.DiagramsWhoseNodeIsExpanded, valueExpr, identifierMap)
	case "IsPropertiesNodeExpanded":
		instance.IsPropertiesNodeExpanded = GongExtractBool(valueExpr)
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
	case "ArchimateID":
		instance.ArchimateID = GongExtractString(valueExpr)
	case "Version":
		instance.Version = GongExtractString(valueExpr)
	case "Purpose":
		instance.Purpose = GongExtractString(valueExpr)
	case "ComputedPrefix":
		instance.ComputedPrefix = GongExtractString(valueExpr)
	case "IsExpanded":
		instance.IsExpanded = GongExtractBool(valueExpr)
	case "SubLibraries":
		GongUnmarshallSliceOfPointers(&instance.SubLibraries, valueExpr, identifierMap)
	case "Folders":
		GongUnmarshallSliceOfPointers(&instance.Folders, valueExpr, identifierMap)
	case "Elements":
		GongUnmarshallSliceOfPointers(&instance.Elements, valueExpr, identifierMap)
	case "Relationships":
		GongUnmarshallSliceOfPointers(&instance.Relationships, valueExpr, identifierMap)
	case "Diagrams":
		GongUnmarshallSliceOfPointers(&instance.Diagrams, valueExpr, identifierMap)
	case "Properties":
		GongUnmarshallSliceOfPointers(&instance.Properties, valueExpr, identifierMap)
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
	case "IsFoldersNodeExpanded":
		instance.IsFoldersNodeExpanded = GongExtractBool(valueExpr)
	case "FoldersWhoseNodeIsExpanded":
		GongUnmarshallSliceOfPointers(&instance.FoldersWhoseNodeIsExpanded, valueExpr, identifierMap)
	case "IsElementsNodeExpanded":
		instance.IsElementsNodeExpanded = GongExtractBool(valueExpr)
	case "ElementsWhoseNodeIsExpanded":
		GongUnmarshallSliceOfPointers(&instance.ElementsWhoseNodeIsExpanded, valueExpr, identifierMap)
	case "IsRelationshipsNodeExpanded":
		instance.IsRelationshipsNodeExpanded = GongExtractBool(valueExpr)
	case "RelationshipsWhoseNodeIsExpanded":
		GongUnmarshallSliceOfPointers(&instance.RelationshipsWhoseNodeIsExpanded, valueExpr, identifierMap)
	case "IsDiagramsNodeExpanded":
		instance.IsDiagramsNodeExpanded = GongExtractBool(valueExpr)
	case "DiagramsWhoseNodeIsExpanded":
		GongUnmarshallSliceOfPointers(&instance.DiagramsWhoseNodeIsExpanded, valueExpr, identifierMap)
	case "IsPropertiesNodeExpanded":
		instance.IsPropertiesNodeExpanded = GongExtractBool(valueExpr)
	}
	return nil
}

type PropertyUnmarshaller struct{}

func (u *PropertyUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(Property), stage, identifier, instanceName, preserveOrder)
}

func (u *PropertyUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*Property)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Value":
		instance.Value = GongExtractString(valueExpr)
	case "ComputedPrefix":
		instance.ComputedPrefix = GongExtractString(valueExpr)
	case "IsExpanded":
		instance.IsExpanded = GongExtractBool(valueExpr)
	}
	return nil
}

type RelationshipUnmarshaller struct{}

func (u *RelationshipUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(Relationship), stage, identifier, instanceName, preserveOrder)
}

func (u *RelationshipUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*Relationship)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "ArchimateID":
		instance.ArchimateID = GongExtractString(valueExpr)
	case "RelationshipType":
		GongUnmarshallEnum(&instance.RelationshipType, valueExpr)
	case "Source":
		GongUnmarshallPointer(&instance.Source, valueExpr, identifierMap)
	case "Target":
		GongUnmarshallPointer(&instance.Target, valueExpr, identifierMap)
	case "SourceRelationship":
		GongUnmarshallPointer(&instance.SourceRelationship, valueExpr, identifierMap)
	case "TargetRelationship":
		GongUnmarshallPointer(&instance.TargetRelationship, valueExpr, identifierMap)
	case "AccessType":
		GongUnmarshallEnum(&instance.AccessType, valueExpr)
	case "InfluenceStrength":
		instance.InfluenceStrength = GongExtractString(valueExpr)
	case "IsDirected":
		instance.IsDirected = GongExtractBool(valueExpr)
	case "Specialization":
		instance.Specialization = GongExtractString(valueExpr)
	case "Documentation":
		instance.Documentation = GongExtractString(valueExpr)
	case "Properties":
		GongUnmarshallSliceOfPointers(&instance.Properties, valueExpr, identifierMap)
	case "ComputedPrefix":
		instance.ComputedPrefix = GongExtractString(valueExpr)
	case "IsExpanded":
		instance.IsExpanded = GongExtractBool(valueExpr)
	case "IsPropertiesNodeExpanded":
		instance.IsPropertiesNodeExpanded = GongExtractBool(valueExpr)
	}
	return nil
}
