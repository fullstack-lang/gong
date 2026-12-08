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
	structure "github.com/fullstack-lang/gong/dsm/structure/go/models"
	process "github.com/fullstack-lang/gong/dsm/process/go/models"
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

// ParseAstOwnDirectory parses only this stage's own file (stage_archi.go) inside dirPath
func (stage *Stage) ParseAstOwnDirectory(dirPath string, preserveOrder bool) error {
	stageFilePath := filepath.Join(dirPath, "stage_archi.go")
	if _, err := os.Stat(stageFilePath); os.IsNotExist(err) {
		return nil
	}
	inFile, fset, err := gong_runtime.ParseAstFile(stageFilePath)
	if err != nil {
		return err
	}
	return stage.ParseAstFileFromAst(inFile, fset, preserveOrder)
}

// ParseAstOwnDirectoryFiles parses only this stage's own file (stage_archi.go) from an in-memory directory map
func (stage *Stage) ParseAstOwnDirectoryFiles(files map[string][]byte, preserveOrder bool) error {
	raw, ok := files["stage_archi.go"]
	if !ok {
		return nil
	}
	fset := token.NewFileSet()
	inFile, err := parser.ParseFile(fset, "stage_archi.go", raw, parser.ParseComments)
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
	if tmpStage.ProcessStage != nil && stage.ProcessStage != nil {
		for _, inst := range tmpStage.ProcessStage.GetInstancesByOrder[*process.AllocatedProcessShape]() {
			if exp := tmpStage.ProcessStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.ProcessStage.IsExternalInstance(inst) {
				ord := tmpStage.ProcessStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.ProcessStage, 1000000+ord)
				stage.ProcessStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.ProcessStage.GetInstancesByOrder[*process.AllocatedResourceShape]() {
			if exp := tmpStage.ProcessStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.ProcessStage.IsExternalInstance(inst) {
				ord := tmpStage.ProcessStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.ProcessStage, 1000000+ord)
				stage.ProcessStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.ProcessStage.GetInstancesByOrder[*process.ControlFlow]() {
			if exp := tmpStage.ProcessStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.ProcessStage.IsExternalInstance(inst) {
				ord := tmpStage.ProcessStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.ProcessStage, 1000000+ord)
				stage.ProcessStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.ProcessStage.GetInstancesByOrder[*process.ControlFlowShape]() {
			if exp := tmpStage.ProcessStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.ProcessStage.IsExternalInstance(inst) {
				ord := tmpStage.ProcessStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.ProcessStage, 1000000+ord)
				stage.ProcessStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.ProcessStage.GetInstancesByOrder[*process.Data]() {
			if exp := tmpStage.ProcessStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.ProcessStage.IsExternalInstance(inst) {
				ord := tmpStage.ProcessStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.ProcessStage, 1000000+ord)
				stage.ProcessStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.ProcessStage.GetInstancesByOrder[*process.DataFlow]() {
			if exp := tmpStage.ProcessStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.ProcessStage.IsExternalInstance(inst) {
				ord := tmpStage.ProcessStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.ProcessStage, 1000000+ord)
				stage.ProcessStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.ProcessStage.GetInstancesByOrder[*process.DataFlowShape]() {
			if exp := tmpStage.ProcessStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.ProcessStage.IsExternalInstance(inst) {
				ord := tmpStage.ProcessStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.ProcessStage, 1000000+ord)
				stage.ProcessStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.ProcessStage.GetInstancesByOrder[*process.DataShape]() {
			if exp := tmpStage.ProcessStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.ProcessStage.IsExternalInstance(inst) {
				ord := tmpStage.ProcessStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.ProcessStage, 1000000+ord)
				stage.ProcessStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.ProcessStage.GetInstancesByOrder[*process.DataStore]() {
			if exp := tmpStage.ProcessStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.ProcessStage.IsExternalInstance(inst) {
				ord := tmpStage.ProcessStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.ProcessStage, 1000000+ord)
				stage.ProcessStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.ProcessStage.GetInstancesByOrder[*process.DataStoreShape]() {
			if exp := tmpStage.ProcessStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.ProcessStage.IsExternalInstance(inst) {
				ord := tmpStage.ProcessStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.ProcessStage, 1000000+ord)
				stage.ProcessStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.ProcessStage.GetInstancesByOrder[*process.DiagramProcess]() {
			if exp := tmpStage.ProcessStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.ProcessStage.IsExternalInstance(inst) {
				ord := tmpStage.ProcessStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.ProcessStage, 1000000+ord)
				stage.ProcessStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.ProcessStage.GetInstancesByOrder[*process.ExternalParticipant]() {
			if exp := tmpStage.ProcessStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.ProcessStage.IsExternalInstance(inst) {
				ord := tmpStage.ProcessStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.ProcessStage, 1000000+ord)
				stage.ProcessStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.ProcessStage.GetInstancesByOrder[*process.ExternalParticipantShape]() {
			if exp := tmpStage.ProcessStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.ProcessStage.IsExternalInstance(inst) {
				ord := tmpStage.ProcessStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.ProcessStage, 1000000+ord)
				stage.ProcessStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.ProcessStage.GetInstancesByOrder[*process.Library]() {
			if exp := tmpStage.ProcessStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.ProcessStage.IsExternalInstance(inst) {
				ord := tmpStage.ProcessStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.ProcessStage, 1000000+ord)
				stage.ProcessStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.ProcessStage.GetInstancesByOrder[*process.Note]() {
			if exp := tmpStage.ProcessStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.ProcessStage.IsExternalInstance(inst) {
				ord := tmpStage.ProcessStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.ProcessStage, 1000000+ord)
				stage.ProcessStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.ProcessStage.GetInstancesByOrder[*process.NoteControlFlowShape]() {
			if exp := tmpStage.ProcessStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.ProcessStage.IsExternalInstance(inst) {
				ord := tmpStage.ProcessStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.ProcessStage, 1000000+ord)
				stage.ProcessStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.ProcessStage.GetInstancesByOrder[*process.NoteDataFlowShape]() {
			if exp := tmpStage.ProcessStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.ProcessStage.IsExternalInstance(inst) {
				ord := tmpStage.ProcessStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.ProcessStage, 1000000+ord)
				stage.ProcessStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.ProcessStage.GetInstancesByOrder[*process.NoteShape]() {
			if exp := tmpStage.ProcessStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.ProcessStage.IsExternalInstance(inst) {
				ord := tmpStage.ProcessStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.ProcessStage, 1000000+ord)
				stage.ProcessStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.ProcessStage.GetInstancesByOrder[*process.NoteTaskShape]() {
			if exp := tmpStage.ProcessStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.ProcessStage.IsExternalInstance(inst) {
				ord := tmpStage.ProcessStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.ProcessStage, 1000000+ord)
				stage.ProcessStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.ProcessStage.GetInstancesByOrder[*process.Participant]() {
			if exp := tmpStage.ProcessStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.ProcessStage.IsExternalInstance(inst) {
				ord := tmpStage.ProcessStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.ProcessStage, 1000000+ord)
				stage.ProcessStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.ProcessStage.GetInstancesByOrder[*process.ParticipantShape]() {
			if exp := tmpStage.ProcessStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.ProcessStage.IsExternalInstance(inst) {
				ord := tmpStage.ProcessStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.ProcessStage, 1000000+ord)
				stage.ProcessStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.ProcessStage.GetInstancesByOrder[*process.Process]() {
			if exp := tmpStage.ProcessStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.ProcessStage.IsExternalInstance(inst) {
				ord := tmpStage.ProcessStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.ProcessStage, 1000000+ord)
				stage.ProcessStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.ProcessStage.GetInstancesByOrder[*process.ProcessShape]() {
			if exp := tmpStage.ProcessStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.ProcessStage.IsExternalInstance(inst) {
				ord := tmpStage.ProcessStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.ProcessStage, 1000000+ord)
				stage.ProcessStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.ProcessStage.GetInstancesByOrder[*process.Resource]() {
			if exp := tmpStage.ProcessStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.ProcessStage.IsExternalInstance(inst) {
				ord := tmpStage.ProcessStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.ProcessStage, 1000000+ord)
				stage.ProcessStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.ProcessStage.GetInstancesByOrder[*process.Task]() {
			if exp := tmpStage.ProcessStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.ProcessStage.IsExternalInstance(inst) {
				ord := tmpStage.ProcessStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.ProcessStage, 1000000+ord)
				stage.ProcessStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.ProcessStage.GetInstancesByOrder[*process.TaskShape]() {
			if exp := tmpStage.ProcessStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.ProcessStage.IsExternalInstance(inst) {
				ord := tmpStage.ProcessStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.ProcessStage, 1000000+ord)
				stage.ProcessStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		stage.ProcessStage.RecomputeOrders()
		stage.ProcessStage.ResetMapStrings()
	}
	if tmpStage.StructureStage != nil && stage.StructureStage != nil {
		for _, inst := range tmpStage.StructureStage.GetInstancesByOrder[*structure.AllocatedResourceShape]() {
			if exp := tmpStage.StructureStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.StructureStage.IsExternalInstance(inst) {
				ord := tmpStage.StructureStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.StructureStage, 1000000+ord)
				stage.StructureStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.StructureStage.GetInstancesByOrder[*structure.AllocatedSystemShape]() {
			if exp := tmpStage.StructureStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.StructureStage.IsExternalInstance(inst) {
				ord := tmpStage.StructureStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.StructureStage, 1000000+ord)
				stage.StructureStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.StructureStage.GetInstancesByOrder[*structure.ControlFlow]() {
			if exp := tmpStage.StructureStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.StructureStage.IsExternalInstance(inst) {
				ord := tmpStage.StructureStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.StructureStage, 1000000+ord)
				stage.StructureStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.StructureStage.GetInstancesByOrder[*structure.ControlFlowShape]() {
			if exp := tmpStage.StructureStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.StructureStage.IsExternalInstance(inst) {
				ord := tmpStage.StructureStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.StructureStage, 1000000+ord)
				stage.StructureStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.StructureStage.GetInstancesByOrder[*structure.ControlPointShape]() {
			if exp := tmpStage.StructureStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.StructureStage.IsExternalInstance(inst) {
				ord := tmpStage.StructureStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.StructureStage, 1000000+ord)
				stage.StructureStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.StructureStage.GetInstancesByOrder[*structure.Data]() {
			if exp := tmpStage.StructureStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.StructureStage.IsExternalInstance(inst) {
				ord := tmpStage.StructureStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.StructureStage, 1000000+ord)
				stage.StructureStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.StructureStage.GetInstancesByOrder[*structure.DataFlow]() {
			if exp := tmpStage.StructureStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.StructureStage.IsExternalInstance(inst) {
				ord := tmpStage.StructureStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.StructureStage, 1000000+ord)
				stage.StructureStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.StructureStage.GetInstancesByOrder[*structure.DataFlowShape]() {
			if exp := tmpStage.StructureStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.StructureStage.IsExternalInstance(inst) {
				ord := tmpStage.StructureStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.StructureStage, 1000000+ord)
				stage.StructureStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.StructureStage.GetInstancesByOrder[*structure.DataShape]() {
			if exp := tmpStage.StructureStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.StructureStage.IsExternalInstance(inst) {
				ord := tmpStage.StructureStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.StructureStage, 1000000+ord)
				stage.StructureStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.StructureStage.GetInstancesByOrder[*structure.DiagramLayerState]() {
			if exp := tmpStage.StructureStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.StructureStage.IsExternalInstance(inst) {
				ord := tmpStage.StructureStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.StructureStage, 1000000+ord)
				stage.StructureStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.StructureStage.GetInstancesByOrder[*structure.DiagramStructure]() {
			if exp := tmpStage.StructureStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.StructureStage.IsExternalInstance(inst) {
				ord := tmpStage.StructureStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.StructureStage, 1000000+ord)
				stage.StructureStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.StructureStage.GetInstancesByOrder[*structure.ExternalPartShape]() {
			if exp := tmpStage.StructureStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.StructureStage.IsExternalInstance(inst) {
				ord := tmpStage.StructureStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.StructureStage, 1000000+ord)
				stage.StructureStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.StructureStage.GetInstancesByOrder[*structure.LayerDefinition]() {
			if exp := tmpStage.StructureStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.StructureStage.IsExternalInstance(inst) {
				ord := tmpStage.StructureStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.StructureStage, 1000000+ord)
				stage.StructureStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.StructureStage.GetInstancesByOrder[*structure.Library]() {
			if exp := tmpStage.StructureStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.StructureStage.IsExternalInstance(inst) {
				ord := tmpStage.StructureStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.StructureStage, 1000000+ord)
				stage.StructureStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.StructureStage.GetInstancesByOrder[*structure.Note]() {
			if exp := tmpStage.StructureStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.StructureStage.IsExternalInstance(inst) {
				ord := tmpStage.StructureStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.StructureStage, 1000000+ord)
				stage.StructureStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.StructureStage.GetInstancesByOrder[*structure.NoteDataFlowShape]() {
			if exp := tmpStage.StructureStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.StructureStage.IsExternalInstance(inst) {
				ord := tmpStage.StructureStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.StructureStage, 1000000+ord)
				stage.StructureStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.StructureStage.GetInstancesByOrder[*structure.NotePartShape]() {
			if exp := tmpStage.StructureStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.StructureStage.IsExternalInstance(inst) {
				ord := tmpStage.StructureStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.StructureStage, 1000000+ord)
				stage.StructureStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.StructureStage.GetInstancesByOrder[*structure.NotePortShape]() {
			if exp := tmpStage.StructureStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.StructureStage.IsExternalInstance(inst) {
				ord := tmpStage.StructureStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.StructureStage, 1000000+ord)
				stage.StructureStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.StructureStage.GetInstancesByOrder[*structure.NoteShape]() {
			if exp := tmpStage.StructureStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.StructureStage.IsExternalInstance(inst) {
				ord := tmpStage.StructureStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.StructureStage, 1000000+ord)
				stage.StructureStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.StructureStage.GetInstancesByOrder[*structure.Part]() {
			if exp := tmpStage.StructureStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.StructureStage.IsExternalInstance(inst) {
				ord := tmpStage.StructureStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.StructureStage, 1000000+ord)
				stage.StructureStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.StructureStage.GetInstancesByOrder[*structure.PartAnchoredPath]() {
			if exp := tmpStage.StructureStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.StructureStage.IsExternalInstance(inst) {
				ord := tmpStage.StructureStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.StructureStage, 1000000+ord)
				stage.StructureStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.StructureStage.GetInstancesByOrder[*structure.PartShape]() {
			if exp := tmpStage.StructureStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.StructureStage.IsExternalInstance(inst) {
				ord := tmpStage.StructureStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.StructureStage, 1000000+ord)
				stage.StructureStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.StructureStage.GetInstancesByOrder[*structure.Port]() {
			if exp := tmpStage.StructureStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.StructureStage.IsExternalInstance(inst) {
				ord := tmpStage.StructureStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.StructureStage, 1000000+ord)
				stage.StructureStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.StructureStage.GetInstancesByOrder[*structure.PortShape]() {
			if exp := tmpStage.StructureStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.StructureStage.IsExternalInstance(inst) {
				ord := tmpStage.StructureStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.StructureStage, 1000000+ord)
				stage.StructureStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.StructureStage.GetInstancesByOrder[*structure.Protocol]() {
			if exp := tmpStage.StructureStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.StructureStage.IsExternalInstance(inst) {
				ord := tmpStage.StructureStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.StructureStage, 1000000+ord)
				stage.StructureStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.StructureStage.GetInstancesByOrder[*structure.ProtocolLayer]() {
			if exp := tmpStage.StructureStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.StructureStage.IsExternalInstance(inst) {
				ord := tmpStage.StructureStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.StructureStage, 1000000+ord)
				stage.StructureStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.StructureStage.GetInstancesByOrder[*structure.ProtocolLayerShape]() {
			if exp := tmpStage.StructureStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.StructureStage.IsExternalInstance(inst) {
				ord := tmpStage.StructureStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.StructureStage, 1000000+ord)
				stage.StructureStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.StructureStage.GetInstancesByOrder[*structure.ProtocolShape]() {
			if exp := tmpStage.StructureStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.StructureStage.IsExternalInstance(inst) {
				ord := tmpStage.StructureStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.StructureStage, 1000000+ord)
				stage.StructureStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.StructureStage.GetInstancesByOrder[*structure.Resource]() {
			if exp := tmpStage.StructureStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.StructureStage.IsExternalInstance(inst) {
				ord := tmpStage.StructureStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.StructureStage, 1000000+ord)
				stage.StructureStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.StructureStage.GetInstancesByOrder[*structure.SemanticTag]() {
			if exp := tmpStage.StructureStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.StructureStage.IsExternalInstance(inst) {
				ord := tmpStage.StructureStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.StructureStage, 1000000+ord)
				stage.StructureStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.StructureStage.GetInstancesByOrder[*structure.System]() {
			if exp := tmpStage.StructureStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.StructureStage.IsExternalInstance(inst) {
				ord := tmpStage.StructureStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.StructureStage, 1000000+ord)
				stage.StructureStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.StructureStage.GetInstancesByOrder[*structure.SystemShape]() {
			if exp := tmpStage.StructureStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.StructureStage.IsExternalInstance(inst) {
				ord := tmpStage.StructureStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.StructureStage, 1000000+ord)
				stage.StructureStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		stage.StructureStage.RecomputeOrders()
		stage.StructureStage.ResetMapStrings()
	}
	if tmpStage != nil && stage != nil {
		for _, inst := range tmpStage.GetInstancesByOrder[*DataCorrespondence]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*DataCorrespondenceShape]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*DiagramArchi]() {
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
		for _, inst := range tmpStage.GetInstancesByOrder[*ProcessDataShape]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*ProcessParticipantShape]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*ProcessResourceShape]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*ResourceAllocation]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*ResourceAllocationShape]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*StructureDataShape]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*StructurePartShape]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*StructureSystemShape]() {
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
		"github.com/fullstack-lang/gong/dsm/process/go/models": true,
		"github.com/fullstack-lang/gong/dsm/structure/go/models": true,
		"github.com/fullstack-lang/gong/dsm/archi/go/models": true,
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
	if stage.ProcessStage != nil {
		if err := stage.ProcessStage.ParseAstOwnDirectory(dirPath, preserveOrder); err != nil {
			return err
		}
	}
	if stage.StructureStage != nil {
		if err := stage.StructureStage.ParseAstOwnDirectory(dirPath, preserveOrder); err != nil {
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
	if stage.ProcessStage != nil {
		if err := stage.ProcessStage.ParseAstOwnDirectoryFiles(files, preserveOrder); err != nil {
			return err
		}
	}
	if stage.StructureStage != nil {
		if err := stage.StructureStage.ParseAstOwnDirectoryFiles(files, preserveOrder); err != nil {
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
		case "github.com/fullstack-lang/gong/dsm/process/go/models":
			aliasToCanonical[alias] = "process"
		case "github.com/fullstack-lang/gong/dsm/structure/go/models":
			aliasToCanonical[alias] = "structure"
		case "github.com/fullstack-lang/gong/dsm/archi/go/models":
			aliasToCanonical[alias] = "models"
		}
	}
	_ = importPathToFileAlias

	identifierMap := make(map[string]any)

	if stage.ProcessStage != nil {
		for _, instance := range stage.ProcessStage.GetInstances() {
			identifierMap[strings.Replace(instance.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)] = instance
			if expIdent := stage.ProcessStage.GetInstanceExportIdent(instance); expIdent != "" {
				identifierMap[expIdent] = instance
			}
			if extRef, isExt := stage.ProcessStage.GetExternalExport(instance); isExt {
				if extRef.Alias != "" {
					identifierMap[extRef.Alias+"."+extRef.ExportIdent] = instance
				}
				if fileAlias, okAlias := importPathToFileAlias[extRef.ImportPath]; okAlias && fileAlias != "" {
					identifierMap[fileAlias+"."+extRef.ExportIdent] = instance
				}
			}
		}
	}
	if stage.StructureStage != nil {
		for _, instance := range stage.StructureStage.GetInstances() {
			identifierMap[strings.Replace(instance.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)] = instance
			if expIdent := stage.StructureStage.GetInstanceExportIdent(instance); expIdent != "" {
				identifierMap[expIdent] = instance
			}
			if extRef, isExt := stage.StructureStage.GetExternalExport(instance); isExt {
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
			identifierMap[strings.Replace(instance.GongGetIdentifier(stage), "__models__", "__archi__", 1)] = instance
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
		} else if pkgAlias == "" || pkgAlias == "models" || pkgAlias == "archi" || len(inFile.Imports) == 0 {
			pkgAlias = "models"
		}
		switch pkgAlias {
		case "process":
			switch ev.StructName {
			case "AllocatedProcessShape":
				if ev.IsTombstone {
					if stage.ProcessStage != nil {
						stage.ProcessStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.ProcessStage.AllocatedProcessShapeOrder {
							stage.ProcessStage.AllocatedProcessShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(process.AllocatedProcessShape)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.ProcessStage != nil {
						stage.ProcessStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.ProcessStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AllocatedResourceShape":
				if ev.IsTombstone {
					if stage.ProcessStage != nil {
						stage.ProcessStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.ProcessStage.AllocatedResourceShapeOrder {
							stage.ProcessStage.AllocatedResourceShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(process.AllocatedResourceShape)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.ProcessStage != nil {
						stage.ProcessStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.ProcessStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ControlFlow":
				if ev.IsTombstone {
					if stage.ProcessStage != nil {
						stage.ProcessStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.ProcessStage.ControlFlowOrder {
							stage.ProcessStage.ControlFlowOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(process.ControlFlow)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.ProcessStage != nil {
						stage.ProcessStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.ProcessStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ControlFlowShape":
				if ev.IsTombstone {
					if stage.ProcessStage != nil {
						stage.ProcessStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.ProcessStage.ControlFlowShapeOrder {
							stage.ProcessStage.ControlFlowShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(process.ControlFlowShape)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.ProcessStage != nil {
						stage.ProcessStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.ProcessStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "Data":
				if ev.IsTombstone {
					if stage.ProcessStage != nil {
						stage.ProcessStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.ProcessStage.DataOrder {
							stage.ProcessStage.DataOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(process.Data)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.ProcessStage != nil {
						stage.ProcessStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.ProcessStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "DataFlow":
				if ev.IsTombstone {
					if stage.ProcessStage != nil {
						stage.ProcessStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.ProcessStage.DataFlowOrder {
							stage.ProcessStage.DataFlowOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(process.DataFlow)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.ProcessStage != nil {
						stage.ProcessStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.ProcessStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "DataFlowShape":
				if ev.IsTombstone {
					if stage.ProcessStage != nil {
						stage.ProcessStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.ProcessStage.DataFlowShapeOrder {
							stage.ProcessStage.DataFlowShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(process.DataFlowShape)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.ProcessStage != nil {
						stage.ProcessStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.ProcessStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "DataShape":
				if ev.IsTombstone {
					if stage.ProcessStage != nil {
						stage.ProcessStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.ProcessStage.DataShapeOrder {
							stage.ProcessStage.DataShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(process.DataShape)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.ProcessStage != nil {
						stage.ProcessStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.ProcessStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "DataStore":
				if ev.IsTombstone {
					if stage.ProcessStage != nil {
						stage.ProcessStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.ProcessStage.DataStoreOrder {
							stage.ProcessStage.DataStoreOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(process.DataStore)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.ProcessStage != nil {
						stage.ProcessStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.ProcessStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "DataStoreShape":
				if ev.IsTombstone {
					if stage.ProcessStage != nil {
						stage.ProcessStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.ProcessStage.DataStoreShapeOrder {
							stage.ProcessStage.DataStoreShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(process.DataStoreShape)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.ProcessStage != nil {
						stage.ProcessStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.ProcessStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "DiagramProcess":
				if ev.IsTombstone {
					if stage.ProcessStage != nil {
						stage.ProcessStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.ProcessStage.DiagramProcessOrder {
							stage.ProcessStage.DiagramProcessOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(process.DiagramProcess)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.ProcessStage != nil {
						stage.ProcessStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.ProcessStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ExternalParticipant":
				if ev.IsTombstone {
					if stage.ProcessStage != nil {
						stage.ProcessStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.ProcessStage.ExternalParticipantOrder {
							stage.ProcessStage.ExternalParticipantOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(process.ExternalParticipant)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.ProcessStage != nil {
						stage.ProcessStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.ProcessStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ExternalParticipantShape":
				if ev.IsTombstone {
					if stage.ProcessStage != nil {
						stage.ProcessStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.ProcessStage.ExternalParticipantShapeOrder {
							stage.ProcessStage.ExternalParticipantShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(process.ExternalParticipantShape)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.ProcessStage != nil {
						stage.ProcessStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.ProcessStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "Library":
				if ev.IsTombstone {
					if stage.ProcessStage != nil {
						stage.ProcessStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.ProcessStage.LibraryOrder {
							stage.ProcessStage.LibraryOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(process.Library)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.ProcessStage != nil {
						stage.ProcessStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.ProcessStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "Note":
				if ev.IsTombstone {
					if stage.ProcessStage != nil {
						stage.ProcessStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.ProcessStage.NoteOrder {
							stage.ProcessStage.NoteOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(process.Note)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.ProcessStage != nil {
						stage.ProcessStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.ProcessStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "NoteControlFlowShape":
				if ev.IsTombstone {
					if stage.ProcessStage != nil {
						stage.ProcessStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.ProcessStage.NoteControlFlowShapeOrder {
							stage.ProcessStage.NoteControlFlowShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(process.NoteControlFlowShape)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.ProcessStage != nil {
						stage.ProcessStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.ProcessStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "NoteDataFlowShape":
				if ev.IsTombstone {
					if stage.ProcessStage != nil {
						stage.ProcessStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.ProcessStage.NoteDataFlowShapeOrder {
							stage.ProcessStage.NoteDataFlowShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(process.NoteDataFlowShape)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.ProcessStage != nil {
						stage.ProcessStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.ProcessStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "NoteShape":
				if ev.IsTombstone {
					if stage.ProcessStage != nil {
						stage.ProcessStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.ProcessStage.NoteShapeOrder {
							stage.ProcessStage.NoteShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(process.NoteShape)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.ProcessStage != nil {
						stage.ProcessStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.ProcessStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "NoteTaskShape":
				if ev.IsTombstone {
					if stage.ProcessStage != nil {
						stage.ProcessStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.ProcessStage.NoteTaskShapeOrder {
							stage.ProcessStage.NoteTaskShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(process.NoteTaskShape)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.ProcessStage != nil {
						stage.ProcessStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.ProcessStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "Participant":
				if ev.IsTombstone {
					if stage.ProcessStage != nil {
						stage.ProcessStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.ProcessStage.ParticipantOrder {
							stage.ProcessStage.ParticipantOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(process.Participant)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.ProcessStage != nil {
						stage.ProcessStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.ProcessStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ParticipantShape":
				if ev.IsTombstone {
					if stage.ProcessStage != nil {
						stage.ProcessStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.ProcessStage.ParticipantShapeOrder {
							stage.ProcessStage.ParticipantShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(process.ParticipantShape)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.ProcessStage != nil {
						stage.ProcessStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.ProcessStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "Process":
				if ev.IsTombstone {
					if stage.ProcessStage != nil {
						stage.ProcessStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.ProcessStage.ProcessOrder {
							stage.ProcessStage.ProcessOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(process.Process)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.ProcessStage != nil {
						stage.ProcessStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.ProcessStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ProcessShape":
				if ev.IsTombstone {
					if stage.ProcessStage != nil {
						stage.ProcessStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.ProcessStage.ProcessShapeOrder {
							stage.ProcessStage.ProcessShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(process.ProcessShape)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.ProcessStage != nil {
						stage.ProcessStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.ProcessStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "Resource":
				if ev.IsTombstone {
					if stage.ProcessStage != nil {
						stage.ProcessStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.ProcessStage.ResourceOrder {
							stage.ProcessStage.ResourceOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(process.Resource)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.ProcessStage != nil {
						stage.ProcessStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.ProcessStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "Task":
				if ev.IsTombstone {
					if stage.ProcessStage != nil {
						stage.ProcessStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.ProcessStage.TaskOrder {
							stage.ProcessStage.TaskOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(process.Task)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.ProcessStage != nil {
						stage.ProcessStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.ProcessStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "TaskShape":
				if ev.IsTombstone {
					if stage.ProcessStage != nil {
						stage.ProcessStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.ProcessStage.TaskShapeOrder {
							stage.ProcessStage.TaskShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(process.TaskShape)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.ProcessStage != nil {
						stage.ProcessStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.ProcessStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			}
		case "structure":
			switch ev.StructName {
			case "AllocatedResourceShape":
				if ev.IsTombstone {
					if stage.StructureStage != nil {
						stage.StructureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.StructureStage.AllocatedResourceShapeOrder {
							stage.StructureStage.AllocatedResourceShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(structure.AllocatedResourceShape)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.StructureStage != nil {
						stage.StructureStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.StructureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AllocatedSystemShape":
				if ev.IsTombstone {
					if stage.StructureStage != nil {
						stage.StructureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.StructureStage.AllocatedSystemShapeOrder {
							stage.StructureStage.AllocatedSystemShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(structure.AllocatedSystemShape)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.StructureStage != nil {
						stage.StructureStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.StructureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ControlFlow":
				if ev.IsTombstone {
					if stage.StructureStage != nil {
						stage.StructureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.StructureStage.ControlFlowOrder {
							stage.StructureStage.ControlFlowOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(structure.ControlFlow)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.StructureStage != nil {
						stage.StructureStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.StructureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ControlFlowShape":
				if ev.IsTombstone {
					if stage.StructureStage != nil {
						stage.StructureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.StructureStage.ControlFlowShapeOrder {
							stage.StructureStage.ControlFlowShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(structure.ControlFlowShape)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.StructureStage != nil {
						stage.StructureStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.StructureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ControlPointShape":
				if ev.IsTombstone {
					if stage.StructureStage != nil {
						stage.StructureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.StructureStage.ControlPointShapeOrder {
							stage.StructureStage.ControlPointShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(structure.ControlPointShape)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.StructureStage != nil {
						stage.StructureStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.StructureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "Data":
				if ev.IsTombstone {
					if stage.StructureStage != nil {
						stage.StructureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.StructureStage.DataOrder {
							stage.StructureStage.DataOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(structure.Data)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.StructureStage != nil {
						stage.StructureStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.StructureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "DataFlow":
				if ev.IsTombstone {
					if stage.StructureStage != nil {
						stage.StructureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.StructureStage.DataFlowOrder {
							stage.StructureStage.DataFlowOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(structure.DataFlow)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.StructureStage != nil {
						stage.StructureStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.StructureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "DataFlowShape":
				if ev.IsTombstone {
					if stage.StructureStage != nil {
						stage.StructureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.StructureStage.DataFlowShapeOrder {
							stage.StructureStage.DataFlowShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(structure.DataFlowShape)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.StructureStage != nil {
						stage.StructureStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.StructureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "DataShape":
				if ev.IsTombstone {
					if stage.StructureStage != nil {
						stage.StructureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.StructureStage.DataShapeOrder {
							stage.StructureStage.DataShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(structure.DataShape)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.StructureStage != nil {
						stage.StructureStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.StructureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "DiagramLayerState":
				if ev.IsTombstone {
					if stage.StructureStage != nil {
						stage.StructureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.StructureStage.DiagramLayerStateOrder {
							stage.StructureStage.DiagramLayerStateOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(structure.DiagramLayerState)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.StructureStage != nil {
						stage.StructureStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.StructureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "DiagramStructure":
				if ev.IsTombstone {
					if stage.StructureStage != nil {
						stage.StructureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.StructureStage.DiagramStructureOrder {
							stage.StructureStage.DiagramStructureOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(structure.DiagramStructure)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.StructureStage != nil {
						stage.StructureStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.StructureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ExternalPartShape":
				if ev.IsTombstone {
					if stage.StructureStage != nil {
						stage.StructureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.StructureStage.ExternalPartShapeOrder {
							stage.StructureStage.ExternalPartShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(structure.ExternalPartShape)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.StructureStage != nil {
						stage.StructureStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.StructureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "LayerDefinition":
				if ev.IsTombstone {
					if stage.StructureStage != nil {
						stage.StructureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.StructureStage.LayerDefinitionOrder {
							stage.StructureStage.LayerDefinitionOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(structure.LayerDefinition)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.StructureStage != nil {
						stage.StructureStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.StructureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "Library":
				if ev.IsTombstone {
					if stage.StructureStage != nil {
						stage.StructureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.StructureStage.LibraryOrder {
							stage.StructureStage.LibraryOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(structure.Library)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.StructureStage != nil {
						stage.StructureStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.StructureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "Note":
				if ev.IsTombstone {
					if stage.StructureStage != nil {
						stage.StructureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.StructureStage.NoteOrder {
							stage.StructureStage.NoteOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(structure.Note)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.StructureStage != nil {
						stage.StructureStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.StructureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "NoteDataFlowShape":
				if ev.IsTombstone {
					if stage.StructureStage != nil {
						stage.StructureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.StructureStage.NoteDataFlowShapeOrder {
							stage.StructureStage.NoteDataFlowShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(structure.NoteDataFlowShape)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.StructureStage != nil {
						stage.StructureStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.StructureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "NotePartShape":
				if ev.IsTombstone {
					if stage.StructureStage != nil {
						stage.StructureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.StructureStage.NotePartShapeOrder {
							stage.StructureStage.NotePartShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(structure.NotePartShape)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.StructureStage != nil {
						stage.StructureStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.StructureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "NotePortShape":
				if ev.IsTombstone {
					if stage.StructureStage != nil {
						stage.StructureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.StructureStage.NotePortShapeOrder {
							stage.StructureStage.NotePortShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(structure.NotePortShape)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.StructureStage != nil {
						stage.StructureStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.StructureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "NoteShape":
				if ev.IsTombstone {
					if stage.StructureStage != nil {
						stage.StructureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.StructureStage.NoteShapeOrder {
							stage.StructureStage.NoteShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(structure.NoteShape)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.StructureStage != nil {
						stage.StructureStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.StructureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "Part":
				if ev.IsTombstone {
					if stage.StructureStage != nil {
						stage.StructureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.StructureStage.PartOrder {
							stage.StructureStage.PartOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(structure.Part)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.StructureStage != nil {
						stage.StructureStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.StructureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "PartAnchoredPath":
				if ev.IsTombstone {
					if stage.StructureStage != nil {
						stage.StructureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.StructureStage.PartAnchoredPathOrder {
							stage.StructureStage.PartAnchoredPathOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(structure.PartAnchoredPath)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.StructureStage != nil {
						stage.StructureStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.StructureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "PartShape":
				if ev.IsTombstone {
					if stage.StructureStage != nil {
						stage.StructureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.StructureStage.PartShapeOrder {
							stage.StructureStage.PartShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(structure.PartShape)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.StructureStage != nil {
						stage.StructureStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.StructureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "Port":
				if ev.IsTombstone {
					if stage.StructureStage != nil {
						stage.StructureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.StructureStage.PortOrder {
							stage.StructureStage.PortOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(structure.Port)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.StructureStage != nil {
						stage.StructureStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.StructureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "PortShape":
				if ev.IsTombstone {
					if stage.StructureStage != nil {
						stage.StructureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.StructureStage.PortShapeOrder {
							stage.StructureStage.PortShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(structure.PortShape)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.StructureStage != nil {
						stage.StructureStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.StructureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "Protocol":
				if ev.IsTombstone {
					if stage.StructureStage != nil {
						stage.StructureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.StructureStage.ProtocolOrder {
							stage.StructureStage.ProtocolOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(structure.Protocol)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.StructureStage != nil {
						stage.StructureStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.StructureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ProtocolLayer":
				if ev.IsTombstone {
					if stage.StructureStage != nil {
						stage.StructureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.StructureStage.ProtocolLayerOrder {
							stage.StructureStage.ProtocolLayerOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(structure.ProtocolLayer)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.StructureStage != nil {
						stage.StructureStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.StructureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ProtocolLayerShape":
				if ev.IsTombstone {
					if stage.StructureStage != nil {
						stage.StructureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.StructureStage.ProtocolLayerShapeOrder {
							stage.StructureStage.ProtocolLayerShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(structure.ProtocolLayerShape)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.StructureStage != nil {
						stage.StructureStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.StructureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ProtocolShape":
				if ev.IsTombstone {
					if stage.StructureStage != nil {
						stage.StructureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.StructureStage.ProtocolShapeOrder {
							stage.StructureStage.ProtocolShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(structure.ProtocolShape)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.StructureStage != nil {
						stage.StructureStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.StructureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "Resource":
				if ev.IsTombstone {
					if stage.StructureStage != nil {
						stage.StructureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.StructureStage.ResourceOrder {
							stage.StructureStage.ResourceOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(structure.Resource)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.StructureStage != nil {
						stage.StructureStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.StructureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "SemanticTag":
				if ev.IsTombstone {
					if stage.StructureStage != nil {
						stage.StructureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.StructureStage.SemanticTagOrder {
							stage.StructureStage.SemanticTagOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(structure.SemanticTag)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.StructureStage != nil {
						stage.StructureStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.StructureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "System":
				if ev.IsTombstone {
					if stage.StructureStage != nil {
						stage.StructureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.StructureStage.SystemOrder {
							stage.StructureStage.SystemOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(structure.System)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.StructureStage != nil {
						stage.StructureStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.StructureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "SystemShape":
				if ev.IsTombstone {
					if stage.StructureStage != nil {
						stage.StructureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.StructureStage.SystemShapeOrder {
							stage.StructureStage.SystemShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(structure.SystemShape)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.StructureStage != nil {
						stage.StructureStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.StructureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			}
		case "models":
			switch ev.StructName {
			case "DataCorrespondence":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.DataCorrespondenceOrder {
							stage.DataCorrespondenceOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(DataCorrespondence)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "DataCorrespondenceShape":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.DataCorrespondenceShapeOrder {
							stage.DataCorrespondenceShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(DataCorrespondenceShape)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "DiagramArchi":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.DiagramArchiOrder {
							stage.DiagramArchiOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(DiagramArchi)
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
			case "ProcessDataShape":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.ProcessDataShapeOrder {
							stage.ProcessDataShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(ProcessDataShape)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ProcessParticipantShape":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.ProcessParticipantShapeOrder {
							stage.ProcessParticipantShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(ProcessParticipantShape)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ProcessResourceShape":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.ProcessResourceShapeOrder {
							stage.ProcessResourceShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(ProcessResourceShape)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ResourceAllocation":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.ResourceAllocationOrder {
							stage.ResourceAllocationOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(ResourceAllocation)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ResourceAllocationShape":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.ResourceAllocationShapeOrder {
							stage.ResourceAllocationShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(ResourceAllocationShape)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "StructureDataShape":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.StructureDataShapeOrder {
							stage.StructureDataShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(StructureDataShape)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "StructurePartShape":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.StructurePartShapeOrder {
							stage.StructurePartShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(StructurePartShape)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "StructureSystemShape":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.StructureSystemShapeOrder {
							stage.StructureSystemShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(StructureSystemShape)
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
		case *process.AllocatedProcessShape:
			if stage.ProcessStage != nil {
				__gong__stageExportedInit(preInst, stage.ProcessStage, localIdent, expIdent, preserveOrder)
			}
		case *process.AllocatedResourceShape:
			if stage.ProcessStage != nil {
				__gong__stageExportedInit(preInst, stage.ProcessStage, localIdent, expIdent, preserveOrder)
			}
		case *process.ControlFlow:
			if stage.ProcessStage != nil {
				__gong__stageExportedInit(preInst, stage.ProcessStage, localIdent, expIdent, preserveOrder)
			}
		case *process.ControlFlowShape:
			if stage.ProcessStage != nil {
				__gong__stageExportedInit(preInst, stage.ProcessStage, localIdent, expIdent, preserveOrder)
			}
		case *process.Data:
			if stage.ProcessStage != nil {
				__gong__stageExportedInit(preInst, stage.ProcessStage, localIdent, expIdent, preserveOrder)
			}
		case *process.DataFlow:
			if stage.ProcessStage != nil {
				__gong__stageExportedInit(preInst, stage.ProcessStage, localIdent, expIdent, preserveOrder)
			}
		case *process.DataFlowShape:
			if stage.ProcessStage != nil {
				__gong__stageExportedInit(preInst, stage.ProcessStage, localIdent, expIdent, preserveOrder)
			}
		case *process.DataShape:
			if stage.ProcessStage != nil {
				__gong__stageExportedInit(preInst, stage.ProcessStage, localIdent, expIdent, preserveOrder)
			}
		case *process.DataStore:
			if stage.ProcessStage != nil {
				__gong__stageExportedInit(preInst, stage.ProcessStage, localIdent, expIdent, preserveOrder)
			}
		case *process.DataStoreShape:
			if stage.ProcessStage != nil {
				__gong__stageExportedInit(preInst, stage.ProcessStage, localIdent, expIdent, preserveOrder)
			}
		case *process.DiagramProcess:
			if stage.ProcessStage != nil {
				__gong__stageExportedInit(preInst, stage.ProcessStage, localIdent, expIdent, preserveOrder)
			}
		case *process.ExternalParticipant:
			if stage.ProcessStage != nil {
				__gong__stageExportedInit(preInst, stage.ProcessStage, localIdent, expIdent, preserveOrder)
			}
		case *process.ExternalParticipantShape:
			if stage.ProcessStage != nil {
				__gong__stageExportedInit(preInst, stage.ProcessStage, localIdent, expIdent, preserveOrder)
			}
		case *process.Library:
			if stage.ProcessStage != nil {
				__gong__stageExportedInit(preInst, stage.ProcessStage, localIdent, expIdent, preserveOrder)
			}
		case *process.Note:
			if stage.ProcessStage != nil {
				__gong__stageExportedInit(preInst, stage.ProcessStage, localIdent, expIdent, preserveOrder)
			}
		case *process.NoteControlFlowShape:
			if stage.ProcessStage != nil {
				__gong__stageExportedInit(preInst, stage.ProcessStage, localIdent, expIdent, preserveOrder)
			}
		case *process.NoteDataFlowShape:
			if stage.ProcessStage != nil {
				__gong__stageExportedInit(preInst, stage.ProcessStage, localIdent, expIdent, preserveOrder)
			}
		case *process.NoteShape:
			if stage.ProcessStage != nil {
				__gong__stageExportedInit(preInst, stage.ProcessStage, localIdent, expIdent, preserveOrder)
			}
		case *process.NoteTaskShape:
			if stage.ProcessStage != nil {
				__gong__stageExportedInit(preInst, stage.ProcessStage, localIdent, expIdent, preserveOrder)
			}
		case *process.Participant:
			if stage.ProcessStage != nil {
				__gong__stageExportedInit(preInst, stage.ProcessStage, localIdent, expIdent, preserveOrder)
			}
		case *process.ParticipantShape:
			if stage.ProcessStage != nil {
				__gong__stageExportedInit(preInst, stage.ProcessStage, localIdent, expIdent, preserveOrder)
			}
		case *process.Process:
			if stage.ProcessStage != nil {
				__gong__stageExportedInit(preInst, stage.ProcessStage, localIdent, expIdent, preserveOrder)
			}
		case *process.ProcessShape:
			if stage.ProcessStage != nil {
				__gong__stageExportedInit(preInst, stage.ProcessStage, localIdent, expIdent, preserveOrder)
			}
		case *process.Resource:
			if stage.ProcessStage != nil {
				__gong__stageExportedInit(preInst, stage.ProcessStage, localIdent, expIdent, preserveOrder)
			}
		case *process.Task:
			if stage.ProcessStage != nil {
				__gong__stageExportedInit(preInst, stage.ProcessStage, localIdent, expIdent, preserveOrder)
			}
		case *process.TaskShape:
			if stage.ProcessStage != nil {
				__gong__stageExportedInit(preInst, stage.ProcessStage, localIdent, expIdent, preserveOrder)
			}
		case *structure.AllocatedResourceShape:
			if stage.StructureStage != nil {
				__gong__stageExportedInit(preInst, stage.StructureStage, localIdent, expIdent, preserveOrder)
			}
		case *structure.AllocatedSystemShape:
			if stage.StructureStage != nil {
				__gong__stageExportedInit(preInst, stage.StructureStage, localIdent, expIdent, preserveOrder)
			}
		case *structure.ControlFlow:
			if stage.StructureStage != nil {
				__gong__stageExportedInit(preInst, stage.StructureStage, localIdent, expIdent, preserveOrder)
			}
		case *structure.ControlFlowShape:
			if stage.StructureStage != nil {
				__gong__stageExportedInit(preInst, stage.StructureStage, localIdent, expIdent, preserveOrder)
			}
		case *structure.ControlPointShape:
			if stage.StructureStage != nil {
				__gong__stageExportedInit(preInst, stage.StructureStage, localIdent, expIdent, preserveOrder)
			}
		case *structure.Data:
			if stage.StructureStage != nil {
				__gong__stageExportedInit(preInst, stage.StructureStage, localIdent, expIdent, preserveOrder)
			}
		case *structure.DataFlow:
			if stage.StructureStage != nil {
				__gong__stageExportedInit(preInst, stage.StructureStage, localIdent, expIdent, preserveOrder)
			}
		case *structure.DataFlowShape:
			if stage.StructureStage != nil {
				__gong__stageExportedInit(preInst, stage.StructureStage, localIdent, expIdent, preserveOrder)
			}
		case *structure.DataShape:
			if stage.StructureStage != nil {
				__gong__stageExportedInit(preInst, stage.StructureStage, localIdent, expIdent, preserveOrder)
			}
		case *structure.DiagramLayerState:
			if stage.StructureStage != nil {
				__gong__stageExportedInit(preInst, stage.StructureStage, localIdent, expIdent, preserveOrder)
			}
		case *structure.DiagramStructure:
			if stage.StructureStage != nil {
				__gong__stageExportedInit(preInst, stage.StructureStage, localIdent, expIdent, preserveOrder)
			}
		case *structure.ExternalPartShape:
			if stage.StructureStage != nil {
				__gong__stageExportedInit(preInst, stage.StructureStage, localIdent, expIdent, preserveOrder)
			}
		case *structure.LayerDefinition:
			if stage.StructureStage != nil {
				__gong__stageExportedInit(preInst, stage.StructureStage, localIdent, expIdent, preserveOrder)
			}
		case *structure.Library:
			if stage.StructureStage != nil {
				__gong__stageExportedInit(preInst, stage.StructureStage, localIdent, expIdent, preserveOrder)
			}
		case *structure.Note:
			if stage.StructureStage != nil {
				__gong__stageExportedInit(preInst, stage.StructureStage, localIdent, expIdent, preserveOrder)
			}
		case *structure.NoteDataFlowShape:
			if stage.StructureStage != nil {
				__gong__stageExportedInit(preInst, stage.StructureStage, localIdent, expIdent, preserveOrder)
			}
		case *structure.NotePartShape:
			if stage.StructureStage != nil {
				__gong__stageExportedInit(preInst, stage.StructureStage, localIdent, expIdent, preserveOrder)
			}
		case *structure.NotePortShape:
			if stage.StructureStage != nil {
				__gong__stageExportedInit(preInst, stage.StructureStage, localIdent, expIdent, preserveOrder)
			}
		case *structure.NoteShape:
			if stage.StructureStage != nil {
				__gong__stageExportedInit(preInst, stage.StructureStage, localIdent, expIdent, preserveOrder)
			}
		case *structure.Part:
			if stage.StructureStage != nil {
				__gong__stageExportedInit(preInst, stage.StructureStage, localIdent, expIdent, preserveOrder)
			}
		case *structure.PartAnchoredPath:
			if stage.StructureStage != nil {
				__gong__stageExportedInit(preInst, stage.StructureStage, localIdent, expIdent, preserveOrder)
			}
		case *structure.PartShape:
			if stage.StructureStage != nil {
				__gong__stageExportedInit(preInst, stage.StructureStage, localIdent, expIdent, preserveOrder)
			}
		case *structure.Port:
			if stage.StructureStage != nil {
				__gong__stageExportedInit(preInst, stage.StructureStage, localIdent, expIdent, preserveOrder)
			}
		case *structure.PortShape:
			if stage.StructureStage != nil {
				__gong__stageExportedInit(preInst, stage.StructureStage, localIdent, expIdent, preserveOrder)
			}
		case *structure.Protocol:
			if stage.StructureStage != nil {
				__gong__stageExportedInit(preInst, stage.StructureStage, localIdent, expIdent, preserveOrder)
			}
		case *structure.ProtocolLayer:
			if stage.StructureStage != nil {
				__gong__stageExportedInit(preInst, stage.StructureStage, localIdent, expIdent, preserveOrder)
			}
		case *structure.ProtocolLayerShape:
			if stage.StructureStage != nil {
				__gong__stageExportedInit(preInst, stage.StructureStage, localIdent, expIdent, preserveOrder)
			}
		case *structure.ProtocolShape:
			if stage.StructureStage != nil {
				__gong__stageExportedInit(preInst, stage.StructureStage, localIdent, expIdent, preserveOrder)
			}
		case *structure.Resource:
			if stage.StructureStage != nil {
				__gong__stageExportedInit(preInst, stage.StructureStage, localIdent, expIdent, preserveOrder)
			}
		case *structure.SemanticTag:
			if stage.StructureStage != nil {
				__gong__stageExportedInit(preInst, stage.StructureStage, localIdent, expIdent, preserveOrder)
			}
		case *structure.System:
			if stage.StructureStage != nil {
				__gong__stageExportedInit(preInst, stage.StructureStage, localIdent, expIdent, preserveOrder)
			}
		case *structure.SystemShape:
			if stage.StructureStage != nil {
				__gong__stageExportedInit(preInst, stage.StructureStage, localIdent, expIdent, preserveOrder)
			}
		case *DataCorrespondence:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *DataCorrespondenceShape:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *DiagramArchi:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *Library:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *ProcessDataShape:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *ProcessParticipantShape:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *ProcessResourceShape:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *ResourceAllocation:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *ResourceAllocationShape:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *StructureDataShape:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *StructurePartShape:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *StructureSystemShape:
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
					} else if pkgAlias == "" || pkgAlias == "models" || pkgAlias == "archi" || len(inFile.Imports) == 0 {
						pkgAlias = "models"
					}

					switch pkgAlias {
			case "process":
				switch typeName {
				case "AllocatedProcessShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(process.AllocatedProcessShape), stage.ProcessStage, ident.Name, instanceName, preserveOrder)
				case "AllocatedResourceShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(process.AllocatedResourceShape), stage.ProcessStage, ident.Name, instanceName, preserveOrder)
				case "ControlFlow":
					identifierMap[ident.Name] = __gong__stageSetInit(new(process.ControlFlow), stage.ProcessStage, ident.Name, instanceName, preserveOrder)
				case "ControlFlowShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(process.ControlFlowShape), stage.ProcessStage, ident.Name, instanceName, preserveOrder)
				case "Data":
					identifierMap[ident.Name] = __gong__stageSetInit(new(process.Data), stage.ProcessStage, ident.Name, instanceName, preserveOrder)
				case "DataFlow":
					identifierMap[ident.Name] = __gong__stageSetInit(new(process.DataFlow), stage.ProcessStage, ident.Name, instanceName, preserveOrder)
				case "DataFlowShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(process.DataFlowShape), stage.ProcessStage, ident.Name, instanceName, preserveOrder)
				case "DataShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(process.DataShape), stage.ProcessStage, ident.Name, instanceName, preserveOrder)
				case "DataStore":
					identifierMap[ident.Name] = __gong__stageSetInit(new(process.DataStore), stage.ProcessStage, ident.Name, instanceName, preserveOrder)
				case "DataStoreShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(process.DataStoreShape), stage.ProcessStage, ident.Name, instanceName, preserveOrder)
				case "DiagramProcess":
					identifierMap[ident.Name] = __gong__stageSetInit(new(process.DiagramProcess), stage.ProcessStage, ident.Name, instanceName, preserveOrder)
				case "ExternalParticipant":
					identifierMap[ident.Name] = __gong__stageSetInit(new(process.ExternalParticipant), stage.ProcessStage, ident.Name, instanceName, preserveOrder)
				case "ExternalParticipantShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(process.ExternalParticipantShape), stage.ProcessStage, ident.Name, instanceName, preserveOrder)
				case "Library":
					identifierMap[ident.Name] = __gong__stageSetInit(new(process.Library), stage.ProcessStage, ident.Name, instanceName, preserveOrder)
				case "Note":
					identifierMap[ident.Name] = __gong__stageSetInit(new(process.Note), stage.ProcessStage, ident.Name, instanceName, preserveOrder)
				case "NoteControlFlowShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(process.NoteControlFlowShape), stage.ProcessStage, ident.Name, instanceName, preserveOrder)
				case "NoteDataFlowShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(process.NoteDataFlowShape), stage.ProcessStage, ident.Name, instanceName, preserveOrder)
				case "NoteShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(process.NoteShape), stage.ProcessStage, ident.Name, instanceName, preserveOrder)
				case "NoteTaskShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(process.NoteTaskShape), stage.ProcessStage, ident.Name, instanceName, preserveOrder)
				case "Participant":
					identifierMap[ident.Name] = __gong__stageSetInit(new(process.Participant), stage.ProcessStage, ident.Name, instanceName, preserveOrder)
				case "ParticipantShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(process.ParticipantShape), stage.ProcessStage, ident.Name, instanceName, preserveOrder)
				case "Process":
					identifierMap[ident.Name] = __gong__stageSetInit(new(process.Process), stage.ProcessStage, ident.Name, instanceName, preserveOrder)
				case "ProcessShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(process.ProcessShape), stage.ProcessStage, ident.Name, instanceName, preserveOrder)
				case "Resource":
					identifierMap[ident.Name] = __gong__stageSetInit(new(process.Resource), stage.ProcessStage, ident.Name, instanceName, preserveOrder)
				case "Task":
					identifierMap[ident.Name] = __gong__stageSetInit(new(process.Task), stage.ProcessStage, ident.Name, instanceName, preserveOrder)
				case "TaskShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(process.TaskShape), stage.ProcessStage, ident.Name, instanceName, preserveOrder)
				}
			case "structure":
				switch typeName {
				case "AllocatedResourceShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(structure.AllocatedResourceShape), stage.StructureStage, ident.Name, instanceName, preserveOrder)
				case "AllocatedSystemShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(structure.AllocatedSystemShape), stage.StructureStage, ident.Name, instanceName, preserveOrder)
				case "ControlFlow":
					identifierMap[ident.Name] = __gong__stageSetInit(new(structure.ControlFlow), stage.StructureStage, ident.Name, instanceName, preserveOrder)
				case "ControlFlowShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(structure.ControlFlowShape), stage.StructureStage, ident.Name, instanceName, preserveOrder)
				case "ControlPointShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(structure.ControlPointShape), stage.StructureStage, ident.Name, instanceName, preserveOrder)
				case "Data":
					identifierMap[ident.Name] = __gong__stageSetInit(new(structure.Data), stage.StructureStage, ident.Name, instanceName, preserveOrder)
				case "DataFlow":
					identifierMap[ident.Name] = __gong__stageSetInit(new(structure.DataFlow), stage.StructureStage, ident.Name, instanceName, preserveOrder)
				case "DataFlowShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(structure.DataFlowShape), stage.StructureStage, ident.Name, instanceName, preserveOrder)
				case "DataShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(structure.DataShape), stage.StructureStage, ident.Name, instanceName, preserveOrder)
				case "DiagramLayerState":
					identifierMap[ident.Name] = __gong__stageSetInit(new(structure.DiagramLayerState), stage.StructureStage, ident.Name, instanceName, preserveOrder)
				case "DiagramStructure":
					identifierMap[ident.Name] = __gong__stageSetInit(new(structure.DiagramStructure), stage.StructureStage, ident.Name, instanceName, preserveOrder)
				case "ExternalPartShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(structure.ExternalPartShape), stage.StructureStage, ident.Name, instanceName, preserveOrder)
				case "LayerDefinition":
					identifierMap[ident.Name] = __gong__stageSetInit(new(structure.LayerDefinition), stage.StructureStage, ident.Name, instanceName, preserveOrder)
				case "Library":
					identifierMap[ident.Name] = __gong__stageSetInit(new(structure.Library), stage.StructureStage, ident.Name, instanceName, preserveOrder)
				case "Note":
					identifierMap[ident.Name] = __gong__stageSetInit(new(structure.Note), stage.StructureStage, ident.Name, instanceName, preserveOrder)
				case "NoteDataFlowShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(structure.NoteDataFlowShape), stage.StructureStage, ident.Name, instanceName, preserveOrder)
				case "NotePartShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(structure.NotePartShape), stage.StructureStage, ident.Name, instanceName, preserveOrder)
				case "NotePortShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(structure.NotePortShape), stage.StructureStage, ident.Name, instanceName, preserveOrder)
				case "NoteShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(structure.NoteShape), stage.StructureStage, ident.Name, instanceName, preserveOrder)
				case "Part":
					identifierMap[ident.Name] = __gong__stageSetInit(new(structure.Part), stage.StructureStage, ident.Name, instanceName, preserveOrder)
				case "PartAnchoredPath":
					identifierMap[ident.Name] = __gong__stageSetInit(new(structure.PartAnchoredPath), stage.StructureStage, ident.Name, instanceName, preserveOrder)
				case "PartShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(structure.PartShape), stage.StructureStage, ident.Name, instanceName, preserveOrder)
				case "Port":
					identifierMap[ident.Name] = __gong__stageSetInit(new(structure.Port), stage.StructureStage, ident.Name, instanceName, preserveOrder)
				case "PortShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(structure.PortShape), stage.StructureStage, ident.Name, instanceName, preserveOrder)
				case "Protocol":
					identifierMap[ident.Name] = __gong__stageSetInit(new(structure.Protocol), stage.StructureStage, ident.Name, instanceName, preserveOrder)
				case "ProtocolLayer":
					identifierMap[ident.Name] = __gong__stageSetInit(new(structure.ProtocolLayer), stage.StructureStage, ident.Name, instanceName, preserveOrder)
				case "ProtocolLayerShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(structure.ProtocolLayerShape), stage.StructureStage, ident.Name, instanceName, preserveOrder)
				case "ProtocolShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(structure.ProtocolShape), stage.StructureStage, ident.Name, instanceName, preserveOrder)
				case "Resource":
					identifierMap[ident.Name] = __gong__stageSetInit(new(structure.Resource), stage.StructureStage, ident.Name, instanceName, preserveOrder)
				case "SemanticTag":
					identifierMap[ident.Name] = __gong__stageSetInit(new(structure.SemanticTag), stage.StructureStage, ident.Name, instanceName, preserveOrder)
				case "System":
					identifierMap[ident.Name] = __gong__stageSetInit(new(structure.System), stage.StructureStage, ident.Name, instanceName, preserveOrder)
				case "SystemShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(structure.SystemShape), stage.StructureStage, ident.Name, instanceName, preserveOrder)
				}
			case "models":
				switch typeName {
				case "DataCorrespondence":
					identifierMap[ident.Name] = __gong__stageSetInit(new(DataCorrespondence), stage, ident.Name, instanceName, preserveOrder)
				case "DataCorrespondenceShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(DataCorrespondenceShape), stage, ident.Name, instanceName, preserveOrder)
				case "DiagramArchi":
					identifierMap[ident.Name] = __gong__stageSetInit(new(DiagramArchi), stage, ident.Name, instanceName, preserveOrder)
				case "Library":
					identifierMap[ident.Name] = __gong__stageSetInit(new(Library), stage, ident.Name, instanceName, preserveOrder)
				case "ProcessDataShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(ProcessDataShape), stage, ident.Name, instanceName, preserveOrder)
				case "ProcessParticipantShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(ProcessParticipantShape), stage, ident.Name, instanceName, preserveOrder)
				case "ProcessResourceShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(ProcessResourceShape), stage, ident.Name, instanceName, preserveOrder)
				case "ResourceAllocation":
					identifierMap[ident.Name] = __gong__stageSetInit(new(ResourceAllocation), stage, ident.Name, instanceName, preserveOrder)
				case "ResourceAllocationShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(ResourceAllocationShape), stage, ident.Name, instanceName, preserveOrder)
				case "StructureDataShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(StructureDataShape), stage, ident.Name, instanceName, preserveOrder)
				case "StructurePartShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(StructurePartShape), stage, ident.Name, instanceName, preserveOrder)
				case "StructureSystemShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(StructureSystemShape), stage, ident.Name, instanceName, preserveOrder)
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
				case *process.AllocatedProcessShape:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "ExternalParticipant":
						__gong__assignPointer(&inst.ExternalParticipant, rhs, identifierMap)
					case "Process":
						__gong__assignPointer(&inst.Process, rhs, identifierMap)
					}
				case *process.AllocatedResourceShape:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Participant":
						__gong__assignPointer(&inst.Participant, rhs, identifierMap)
					case "ExternalParticipant":
						__gong__assignPointer(&inst.ExternalParticipant, rhs, identifierMap)
					case "Resource":
						__gong__assignPointer(&inst.Resource, rhs, identifierMap)
					}
				case *process.ControlFlow:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Datas":
						__gong__assignSliceOfPointers(&inst.Datas, rhs, identifierMap)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Guard":
						inst.Guard = GongExtractString(rhs)
					case "ComputedPrefix":
						inst.ComputedPrefix = GongExtractString(rhs)
					case "IsExpanded":
						inst.IsExpanded = GongExtractBool(rhs)
					case "Start":
						__gong__assignPointer(&inst.Start, rhs, identifierMap)
					case "End":
						__gong__assignPointer(&inst.End, rhs, identifierMap)
					case "IsDatasNodeExpanded":
						inst.IsDatasNodeExpanded = GongExtractBool(rhs)
					}
				case *process.ControlFlowShape:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "ControlFlow":
						__gong__assignPointer(&inst.ControlFlow, rhs, identifierMap)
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
				case *process.Data:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Acronym":
						inst.Acronym = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "SubDatas":
						__gong__assignSliceOfPointers(&inst.SubDatas, rhs, identifierMap)
					case "IsSubDatasNodeExpanded":
						inst.IsSubDatasNodeExpanded = GongExtractBool(rhs)
					case "ComputedPrefix":
						inst.ComputedPrefix = GongExtractString(rhs)
					case "IsExpanded":
						inst.IsExpanded = GongExtractBool(rhs)
					case "SVG":
						inst.SVG = GongExtractString(rhs)
					case "IsSVG48x48":
						inst.IsSVG48x48 = GongExtractBool(rhs)
					case "IF_to_data_correspondences":
						GongUnmarshallSliceOfInterfaces(&inst.IF_to_data_correspondences, rhs, identifierMap)
					}
				case *process.DataFlow:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Datas":
						__gong__assignSliceOfPointers(&inst.Datas, rhs, identifierMap)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Direction":
						GongUnmarshallEnum(&inst.Direction, rhs)
					case "ComputedPrefix":
						inst.ComputedPrefix = GongExtractString(rhs)
					case "IsExpanded":
						inst.IsExpanded = GongExtractBool(rhs)
					case "Type":
						GongUnmarshallEnum(&inst.Type, rhs)
					case "StartTask":
						__gong__assignPointer(&inst.StartTask, rhs, identifierMap)
					case "EndTask":
						__gong__assignPointer(&inst.EndTask, rhs, identifierMap)
					case "StartParticipant":
						__gong__assignPointer(&inst.StartParticipant, rhs, identifierMap)
					case "EndParticipant":
						__gong__assignPointer(&inst.EndParticipant, rhs, identifierMap)
					case "StartDataStore":
						__gong__assignPointer(&inst.StartDataStore, rhs, identifierMap)
					case "EndDataStore":
						__gong__assignPointer(&inst.EndDataStore, rhs, identifierMap)
					case "IsDatasNodeExpanded":
						inst.IsDatasNodeExpanded = GongExtractBool(rhs)
					}
				case *process.DataFlowShape:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "DataFlow":
						__gong__assignPointer(&inst.DataFlow, rhs, identifierMap)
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
				case *process.DataShape:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Data":
						__gong__assignPointer(&inst.Data, rhs, identifierMap)
					case "DataFlow":
						__gong__assignPointer(&inst.DataFlow, rhs, identifierMap)
					case "ControlFlow":
						__gong__assignPointer(&inst.ControlFlow, rhs, identifierMap)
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
				case *process.DataStore:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Acronym":
						inst.Acronym = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "SubDataStores":
						__gong__assignSliceOfPointers(&inst.SubDataStores, rhs, identifierMap)
					case "IsSubDataStoresNodeExpanded":
						inst.IsSubDataStoresNodeExpanded = GongExtractBool(rhs)
					case "Datas":
						__gong__assignSliceOfPointers(&inst.Datas, rhs, identifierMap)
					case "IsDatasNodeExpanded":
						inst.IsDatasNodeExpanded = GongExtractBool(rhs)
					case "ComputedPrefix":
						inst.ComputedPrefix = GongExtractString(rhs)
					case "IsExpanded":
						inst.IsExpanded = GongExtractBool(rhs)
					case "SVG":
						inst.SVG = GongExtractString(rhs)
					case "IsSVG48x48":
						inst.IsSVG48x48 = GongExtractBool(rhs)
					}
				case *process.DataStoreShape:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "DataStore":
						__gong__assignPointer(&inst.DataStore, rhs, identifierMap)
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
				case *process.DiagramProcess:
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
					case "IsShowPivotCorrespondences":
						inst.IsShowPivotCorrespondences = GongExtractBool(rhs)
					case "DefaultBoxWidth":
						inst.DefaultBoxWidth = GongExtractFloat(rhs)
					case "DefaultBoxHeigth":
						inst.DefaultBoxHeigth = GongExtractFloat(rhs)
					case "Width":
						inst.Width = GongExtractFloat(rhs)
					case "Height":
						inst.Height = GongExtractFloat(rhs)
					case "Process_Shapes":
						__gong__assignSliceOfPointers(&inst.Process_Shapes, rhs, identifierMap)
					case "IsProcesssNodeExpanded":
						inst.IsProcesssNodeExpanded = GongExtractBool(rhs)
					case "ProcesssWhoseNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.ProcesssWhoseNodeIsExpanded, rhs, identifierMap)
					case "Participant_Shapes":
						__gong__assignSliceOfPointers(&inst.Participant_Shapes, rhs, identifierMap)
					case "IsParticipantsNodeExpanded":
						inst.IsParticipantsNodeExpanded = GongExtractBool(rhs)
					case "ParticipantWhoseNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.ParticipantWhoseNodeIsExpanded, rhs, identifierMap)
					case "ExternalParticipant_Shapes":
						__gong__assignSliceOfPointers(&inst.ExternalParticipant_Shapes, rhs, identifierMap)
					case "IsExternalParticipantsNodeExpanded":
						inst.IsExternalParticipantsNodeExpanded = GongExtractBool(rhs)
					case "ExternalParticipantWhoseNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.ExternalParticipantWhoseNodeIsExpanded, rhs, identifierMap)
					case "ExternalParticipantsWhoseOutDataFlowsNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.ExternalParticipantsWhoseOutDataFlowsNodeIsExpanded, rhs, identifierMap)
					case "ExternalParticipantsWhoseInDataFlowsNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.ExternalParticipantsWhoseInDataFlowsNodeIsExpanded, rhs, identifierMap)
					case "TasksWhoseNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.TasksWhoseNodeIsExpanded, rhs, identifierMap)
					case "Task_Shapes":
						__gong__assignSliceOfPointers(&inst.Task_Shapes, rhs, identifierMap)
					case "ControlFlowsWhoseNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.ControlFlowsWhoseNodeIsExpanded, rhs, identifierMap)
					case "ControlFlow_Shapes":
						__gong__assignSliceOfPointers(&inst.ControlFlow_Shapes, rhs, identifierMap)
					case "DataFlowsWhoseNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.DataFlowsWhoseNodeIsExpanded, rhs, identifierMap)
					case "DataFlow_Shapes":
						__gong__assignSliceOfPointers(&inst.DataFlow_Shapes, rhs, identifierMap)
					case "DatasWhoseNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.DatasWhoseNodeIsExpanded, rhs, identifierMap)
					case "Data_Shapes":
						__gong__assignSliceOfPointers(&inst.Data_Shapes, rhs, identifierMap)
					case "DataFlowsWhoseDataNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.DataFlowsWhoseDataNodeIsExpanded, rhs, identifierMap)
					case "ControlFlowsWhoseDataNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.ControlFlowsWhoseDataNodeIsExpanded, rhs, identifierMap)
					case "DataStore_Shapes":
						__gong__assignSliceOfPointers(&inst.DataStore_Shapes, rhs, identifierMap)
					case "DataStoresWhoseNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.DataStoresWhoseNodeIsExpanded, rhs, identifierMap)
					case "IsDataStoresNodeExpanded":
						inst.IsDataStoresNodeExpanded = GongExtractBool(rhs)
					case "DataStoresWhoseOutDataFlowsNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.DataStoresWhoseOutDataFlowsNodeIsExpanded, rhs, identifierMap)
					case "DataStoresWhoseInDataFlowsNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.DataStoresWhoseInDataFlowsNodeIsExpanded, rhs, identifierMap)
					case "AllocatedResourcesWhoseNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.AllocatedResourcesWhoseNodeIsExpanded, rhs, identifierMap)
					case "AllocatedResourceShapes":
						__gong__assignSliceOfPointers(&inst.AllocatedResourceShapes, rhs, identifierMap)
					case "AllocatedProcessesWhoseNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.AllocatedProcessesWhoseNodeIsExpanded, rhs, identifierMap)
					case "AllocatedProcessShapes":
						__gong__assignSliceOfPointers(&inst.AllocatedProcessShapes, rhs, identifierMap)
					case "Note_Shapes":
						__gong__assignSliceOfPointers(&inst.Note_Shapes, rhs, identifierMap)
					case "NotesWhoseNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.NotesWhoseNodeIsExpanded, rhs, identifierMap)
					case "IsNotesNodeExpanded":
						inst.IsNotesNodeExpanded = GongExtractBool(rhs)
					case "NoteTaskShapes":
						__gong__assignSliceOfPointers(&inst.NoteTaskShapes, rhs, identifierMap)
					case "NoteDataFlowShapes":
						__gong__assignSliceOfPointers(&inst.NoteDataFlowShapes, rhs, identifierMap)
					case "NoteControlFlowShapes":
						__gong__assignSliceOfPointers(&inst.NoteControlFlowShapes, rhs, identifierMap)
					}
				case *process.ExternalParticipant:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "IsProcessResource":
						inst.IsProcessResource = GongExtractBool(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "SVG":
						inst.SVG = GongExtractString(rhs)
					case "IsSVG48x48":
						inst.IsSVG48x48 = GongExtractBool(rhs)
					case "Resources":
						__gong__assignSliceOfPointers(&inst.Resources, rhs, identifierMap)
					case "IsResourcesNodeExpanded":
						inst.IsResourcesNodeExpanded = GongExtractBool(rhs)
					case "ComputedPrefix":
						inst.ComputedPrefix = GongExtractString(rhs)
					case "IsExpanded":
						inst.IsExpanded = GongExtractBool(rhs)
					case "Processes":
						__gong__assignSliceOfPointers(&inst.Processes, rhs, identifierMap)
					case "IsProcessesNodeExpanded":
						inst.IsProcessesNodeExpanded = GongExtractBool(rhs)
					}
				case *process.ExternalParticipantShape:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "ExternalParticipant":
						__gong__assignPointer(&inst.ExternalParticipant, rhs, identifierMap)
					case "IsExpanded":
						inst.IsExpanded = GongExtractBool(rhs)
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
					case "TailHeigth":
						inst.TailHeigth = GongExtractFloat(rhs)
					}
				case *process.Library:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "ComputedPrefix":
						inst.ComputedPrefix = GongExtractString(rhs)
					case "IsExpanded":
						inst.IsExpanded = GongExtractBool(rhs)
					case "IsRootLibrary":
						inst.IsRootLibrary = GongExtractBool(rhs)
					case "SubLibraries":
						__gong__assignSliceOfPointers(&inst.SubLibraries, rhs, identifierMap)
					case "IsSubLibrariesNodeExpanded":
						inst.IsSubLibrariesNodeExpanded = GongExtractBool(rhs)
					case "SubLibrariesWhoseNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.SubLibrariesWhoseNodeIsExpanded, rhs, identifierMap)
					case "NbPixPerCharacter":
						inst.NbPixPerCharacter = GongExtractFloat(rhs)
					case "LogoSVGFile":
						inst.LogoSVGFile = GongExtractString(rhs)
					case "RootProcesses":
						__gong__assignSliceOfPointers(&inst.RootProcesses, rhs, identifierMap)
					case "IsProcessesNodeExpanded":
						inst.IsProcessesNodeExpanded = GongExtractBool(rhs)
					case "ProcesssWhoseNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.ProcesssWhoseNodeIsExpanded, rhs, identifierMap)
					case "RootDataFlows":
						__gong__assignSliceOfPointers(&inst.RootDataFlows, rhs, identifierMap)
					case "IsDataFlowsNodeExpanded":
						inst.IsDataFlowsNodeExpanded = GongExtractBool(rhs)
					case "DataFlowsWhoseNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.DataFlowsWhoseNodeIsExpanded, rhs, identifierMap)
					case "ControlFlowsWhoseNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.ControlFlowsWhoseNodeIsExpanded, rhs, identifierMap)
					case "RootDatas":
						__gong__assignSliceOfPointers(&inst.RootDatas, rhs, identifierMap)
					case "IsDatasNodeExpanded":
						inst.IsDatasNodeExpanded = GongExtractBool(rhs)
					case "DatasWhoseNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.DatasWhoseNodeIsExpanded, rhs, identifierMap)
					case "RootDataStores":
						__gong__assignSliceOfPointers(&inst.RootDataStores, rhs, identifierMap)
					case "IsDataStoresNodeExpanded":
						inst.IsDataStoresNodeExpanded = GongExtractBool(rhs)
					case "DataStoresWhoseNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.DataStoresWhoseNodeIsExpanded, rhs, identifierMap)
					case "RootResources":
						__gong__assignSliceOfPointers(&inst.RootResources, rhs, identifierMap)
					case "IsResourcesNodeExpanded":
						inst.IsResourcesNodeExpanded = GongExtractBool(rhs)
					case "ResourcesWhoseNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.ResourcesWhoseNodeIsExpanded, rhs, identifierMap)
					case "ParticipantsWhoseNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.ParticipantsWhoseNodeIsExpanded, rhs, identifierMap)
					case "ExternalParticipantsWhoseNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.ExternalParticipantsWhoseNodeIsExpanded, rhs, identifierMap)
					case "RootNotes":
						__gong__assignSliceOfPointers(&inst.RootNotes, rhs, identifierMap)
					case "IsNotesNodeExpanded":
						inst.IsNotesNodeExpanded = GongExtractBool(rhs)
					case "NotesWhoseNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.NotesWhoseNodeIsExpanded, rhs, identifierMap)
					case "IsExpandedTmp":
						inst.IsExpandedTmp = GongExtractBool(rhs)
					}
				case *process.Note:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "ComputedPrefix":
						inst.ComputedPrefix = GongExtractString(rhs)
					case "IsExpanded":
						inst.IsExpanded = GongExtractBool(rhs)
					case "IsTasksNodeExpanded":
						inst.IsTasksNodeExpanded = GongExtractBool(rhs)
					case "Tasks":
						__gong__assignSliceOfPointers(&inst.Tasks, rhs, identifierMap)
					case "IsDataFlowsNodeExpanded":
						inst.IsDataFlowsNodeExpanded = GongExtractBool(rhs)
					case "DataFlows":
						__gong__assignSliceOfPointers(&inst.DataFlows, rhs, identifierMap)
					case "IsControlFlowsNodeExpanded":
						inst.IsControlFlowsNodeExpanded = GongExtractBool(rhs)
					case "ControlFlows":
						__gong__assignSliceOfPointers(&inst.ControlFlows, rhs, identifierMap)
					}
				case *process.NoteControlFlowShape:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Note":
						__gong__assignPointer(&inst.Note, rhs, identifierMap)
					case "ControlFlow":
						__gong__assignPointer(&inst.ControlFlow, rhs, identifierMap)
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
				case *process.NoteDataFlowShape:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Note":
						__gong__assignPointer(&inst.Note, rhs, identifierMap)
					case "DataFlow":
						__gong__assignPointer(&inst.DataFlow, rhs, identifierMap)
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
				case *process.NoteShape:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Note":
						__gong__assignPointer(&inst.Note, rhs, identifierMap)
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
				case *process.NoteTaskShape:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Note":
						__gong__assignPointer(&inst.Note, rhs, identifierMap)
					case "Task":
						__gong__assignPointer(&inst.Task, rhs, identifierMap)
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
				case *process.Participant:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "IsProcessResource":
						inst.IsProcessResource = GongExtractBool(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "SVG":
						inst.SVG = GongExtractString(rhs)
					case "IsSVG48x48":
						inst.IsSVG48x48 = GongExtractBool(rhs)
					case "Resources":
						__gong__assignSliceOfPointers(&inst.Resources, rhs, identifierMap)
					case "IsResourcesNodeExpanded":
						inst.IsResourcesNodeExpanded = GongExtractBool(rhs)
					case "ComputedPrefix":
						inst.ComputedPrefix = GongExtractString(rhs)
					case "IsExpanded":
						inst.IsExpanded = GongExtractBool(rhs)
					case "IsTasksNodeExpanded":
						inst.IsTasksNodeExpanded = GongExtractBool(rhs)
					case "Tasks":
						__gong__assignSliceOfPointers(&inst.Tasks, rhs, identifierMap)
					case "IsControlFlowsNodeExpanded":
						inst.IsControlFlowsNodeExpanded = GongExtractBool(rhs)
					case "ControlFlows":
						__gong__assignSliceOfPointers(&inst.ControlFlows, rhs, identifierMap)
					case "TaskWhoseOutControlFlowsNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.TaskWhoseOutControlFlowsNodeIsExpanded, rhs, identifierMap)
					case "TaskWhoseInControlFlowsNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.TaskWhoseInControlFlowsNodeIsExpanded, rhs, identifierMap)
					case "IsDataFlowsNodeExpanded":
						inst.IsDataFlowsNodeExpanded = GongExtractBool(rhs)
					case "TaskWhoseOutDataFlowsNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.TaskWhoseOutDataFlowsNodeIsExpanded, rhs, identifierMap)
					case "TaskWhoseInDataFlowsNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.TaskWhoseInDataFlowsNodeIsExpanded, rhs, identifierMap)
					case "IF_to_allocations":
						GongUnmarshallSliceOfInterfaces(&inst.IF_to_allocations, rhs, identifierMap)
					}
				case *process.ParticipantShape:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Participant":
						__gong__assignPointer(&inst.Participant, rhs, identifierMap)
					case "IsExpanded":
						inst.IsExpanded = GongExtractBool(rhs)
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
					case "WidthWeight":
						inst.WidthWeight = GongExtractFloat(rhs)
					}
				case *process.Process:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "ComputedPrefix":
						inst.ComputedPrefix = GongExtractString(rhs)
					case "IsExpanded":
						inst.IsExpanded = GongExtractBool(rhs)
					case "SVG":
						inst.SVG = GongExtractString(rhs)
					case "IsSVG48x48":
						inst.IsSVG48x48 = GongExtractBool(rhs)
					case "DiagramProcesss":
						__gong__assignSliceOfPointers(&inst.DiagramProcesss, rhs, identifierMap)
					case "DiagramProcessWhoseNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.DiagramProcessWhoseNodeIsExpanded, rhs, identifierMap)
					case "IsSubProcessNodeExpanded":
						inst.IsSubProcessNodeExpanded = GongExtractBool(rhs)
					case "SubProcesses":
						__gong__assignSliceOfPointers(&inst.SubProcesses, rhs, identifierMap)
					case "Participants":
						__gong__assignSliceOfPointers(&inst.Participants, rhs, identifierMap)
					case "ParticipantWhoseNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.ParticipantWhoseNodeIsExpanded, rhs, identifierMap)
					case "DataFlows":
						__gong__assignSliceOfPointers(&inst.DataFlows, rhs, identifierMap)
					case "IsDataFlowsNodeExpanded":
						inst.IsDataFlowsNodeExpanded = GongExtractBool(rhs)
					case "ExternalParticipants":
						__gong__assignSliceOfPointers(&inst.ExternalParticipants, rhs, identifierMap)
					case "ExternalParticipantWhoseNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.ExternalParticipantWhoseNodeIsExpanded, rhs, identifierMap)
					}
				case *process.ProcessShape:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Process":
						__gong__assignPointer(&inst.Process, rhs, identifierMap)
					case "IsExpanded":
						inst.IsExpanded = GongExtractBool(rhs)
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
				case *process.Resource:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Acronym":
						inst.Acronym = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "SubResources":
						__gong__assignSliceOfPointers(&inst.SubResources, rhs, identifierMap)
					case "IsSubResourcesNodeExpanded":
						inst.IsSubResourcesNodeExpanded = GongExtractBool(rhs)
					case "ComputedPrefix":
						inst.ComputedPrefix = GongExtractString(rhs)
					case "IsExpanded":
						inst.IsExpanded = GongExtractBool(rhs)
					case "SVG":
						inst.SVG = GongExtractString(rhs)
					case "IsSVG48x48":
						inst.IsSVG48x48 = GongExtractBool(rhs)
					case "IF_to_allocations":
						GongUnmarshallSliceOfInterfaces(&inst.IF_to_allocations, rhs, identifierMap)
					}
				case *process.Task:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "ComputedPrefix":
						inst.ComputedPrefix = GongExtractString(rhs)
					case "IsExpanded":
						inst.IsExpanded = GongExtractBool(rhs)
					case "IsStartTask":
						inst.IsStartTask = GongExtractBool(rhs)
					case "IsEndTask":
						inst.IsEndTask = GongExtractBool(rhs)
					case "IsForkJoin":
						inst.IsForkJoin = GongExtractBool(rhs)
					case "IsDecisionNode":
						inst.IsDecisionNode = GongExtractBool(rhs)
					case "Type":
						__gong__assignPointer(&inst.Type, rhs, identifierMap)
					case "IsTaskNameNotProcessName":
						inst.IsTaskNameNotProcessName = GongExtractBool(rhs)
					}
				case *process.TaskShape:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Task":
						__gong__assignPointer(&inst.Task, rhs, identifierMap)
					case "IsExpanded":
						inst.IsExpanded = GongExtractBool(rhs)
					case "IsVertical":
						inst.IsVertical = GongExtractBool(rhs)
					case "IsNameDisplayed":
						inst.IsNameDisplayed = GongExtractBool(rhs)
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
				case *structure.AllocatedResourceShape:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Part":
						__gong__assignPointer(&inst.Part, rhs, identifierMap)
					case "Resource":
						__gong__assignPointer(&inst.Resource, rhs, identifierMap)
					}
				case *structure.AllocatedSystemShape:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Part":
						__gong__assignPointer(&inst.Part, rhs, identifierMap)
					case "System":
						__gong__assignPointer(&inst.System, rhs, identifierMap)
					}
				case *structure.ControlFlow:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "ComputedPrefix":
						inst.ComputedPrefix = GongExtractString(rhs)
					case "IsExpanded":
						inst.IsExpanded = GongExtractBool(rhs)
					case "Start":
						__gong__assignPointer(&inst.Start, rhs, identifierMap)
					case "End":
						__gong__assignPointer(&inst.End, rhs, identifierMap)
					}
				case *structure.ControlFlowShape:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "ControlFlow":
						__gong__assignPointer(&inst.ControlFlow, rhs, identifierMap)
					case "ParentPartShape":
						__gong__assignPointer(&inst.ParentPartShape, rhs, identifierMap)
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
				case *structure.ControlPointShape:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "X_Relative":
						inst.X_Relative = GongExtractFloat(rhs)
					case "Y_Relative":
						inst.Y_Relative = GongExtractFloat(rhs)
					case "IsStartShapeTheClosestShape":
						inst.IsStartShapeTheClosestShape = GongExtractBool(rhs)
					}
				case *structure.Data:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Acronym":
						inst.Acronym = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "SubDatas":
						__gong__assignSliceOfPointers(&inst.SubDatas, rhs, identifierMap)
					case "IsSubDatasNodeExpanded":
						inst.IsSubDatasNodeExpanded = GongExtractBool(rhs)
					case "ComputedPrefix":
						inst.ComputedPrefix = GongExtractString(rhs)
					case "IsExpanded":
						inst.IsExpanded = GongExtractBool(rhs)
					case "SVG_Path":
						inst.SVG_Path = GongExtractString(rhs)
					case "InverseAppliedScaling":
						inst.InverseAppliedScaling = GongExtractFloat(rhs)
					case "IF_to_data_correspondences":
						GongUnmarshallSliceOfInterfaces(&inst.IF_to_data_correspondences, rhs, identifierMap)
					}
				case *structure.DataFlow:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "StartPort":
						__gong__assignPointer(&inst.StartPort, rhs, identifierMap)
					case "EndPort":
						__gong__assignPointer(&inst.EndPort, rhs, identifierMap)
					case "StartExternalPart":
						__gong__assignPointer(&inst.StartExternalPart, rhs, identifierMap)
					case "EndExternalPart":
						__gong__assignPointer(&inst.EndExternalPart, rhs, identifierMap)
					case "Datas":
						__gong__assignSliceOfPointers(&inst.Datas, rhs, identifierMap)
					case "Protocol":
						__gong__assignPointer(&inst.Protocol, rhs, identifierMap)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Direction":
						GongUnmarshallEnum(&inst.Direction, rhs)
					case "IsDatasNodeExpanded":
						inst.IsDatasNodeExpanded = GongExtractBool(rhs)
					case "IsProtocolNodeExpanded":
						inst.IsProtocolNodeExpanded = GongExtractBool(rhs)
					case "ComputedPrefix":
						inst.ComputedPrefix = GongExtractString(rhs)
					case "IsExpanded":
						inst.IsExpanded = GongExtractBool(rhs)
					case "Type":
						GongUnmarshallEnum(&inst.Type, rhs)
					}
				case *structure.DataFlowShape:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "DataFlow":
						__gong__assignPointer(&inst.DataFlow, rhs, identifierMap)
					case "ParentPartShape":
						__gong__assignPointer(&inst.ParentPartShape, rhs, identifierMap)
					case "StartPortShape":
						__gong__assignPointer(&inst.StartPortShape, rhs, identifierMap)
					case "EndPortShape":
						__gong__assignPointer(&inst.EndPortShape, rhs, identifierMap)
					case "IsProtocolNodeExpanded":
						inst.IsProtocolNodeExpanded = GongExtractBool(rhs)
					case "IsOrthogonal":
						inst.IsOrthogonal = GongExtractBool(rhs)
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
					case "ControlPointShapes":
						__gong__assignSliceOfPointers(&inst.ControlPointShapes, rhs, identifierMap)
					}
				case *structure.DataShape:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Data":
						__gong__assignPointer(&inst.Data, rhs, identifierMap)
					case "DataFlow":
						__gong__assignPointer(&inst.DataFlow, rhs, identifierMap)
					case "DataFlowShape":
						__gong__assignPointer(&inst.DataFlowShape, rhs, identifierMap)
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
				case *structure.DiagramLayerState:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "DiagramStructure":
						__gong__assignPointer(&inst.DiagramStructure, rhs, identifierMap)
					case "LayerDefinition":
						__gong__assignPointer(&inst.LayerDefinition, rhs, identifierMap)
					}
				case *structure.DiagramStructure:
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
					case "IsShowPivotCorrespondences":
						inst.IsShowPivotCorrespondences = GongExtractBool(rhs)
					case "DefaultBoxWidth":
						inst.DefaultBoxWidth = GongExtractFloat(rhs)
					case "DefaultBoxHeigth":
						inst.DefaultBoxHeigth = GongExtractFloat(rhs)
					case "IsWithDiscretePorts":
						inst.IsWithDiscretePorts = GongExtractBool(rhs)
					case "Width":
						inst.Width = GongExtractFloat(rhs)
					case "Height":
						inst.Height = GongExtractFloat(rhs)
					case "System_Shapes":
						__gong__assignSliceOfPointers(&inst.System_Shapes, rhs, identifierMap)
					case "IsSystemsNodeExpanded":
						inst.IsSystemsNodeExpanded = GongExtractBool(rhs)
					case "SystemsWhoseNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.SystemsWhoseNodeIsExpanded, rhs, identifierMap)
					case "Part_Shapes":
						__gong__assignSliceOfPointers(&inst.Part_Shapes, rhs, identifierMap)
					case "IsPartsNodeExpanded":
						inst.IsPartsNodeExpanded = GongExtractBool(rhs)
					case "PartWhoseNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.PartWhoseNodeIsExpanded, rhs, identifierMap)
					case "ExternalPart_Shapes":
						__gong__assignSliceOfPointers(&inst.ExternalPart_Shapes, rhs, identifierMap)
					case "IsExternalPartsNodeExpanded":
						inst.IsExternalPartsNodeExpanded = GongExtractBool(rhs)
					case "ExternalPartWhoseNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.ExternalPartWhoseNodeIsExpanded, rhs, identifierMap)
					case "ExternalPartsWhoseOutDataFlowsNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.ExternalPartsWhoseOutDataFlowsNodeIsExpanded, rhs, identifierMap)
					case "ExternalPartsWhoseInDataFlowsNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.ExternalPartsWhoseInDataFlowsNodeIsExpanded, rhs, identifierMap)
					case "PortsWhoseNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.PortsWhoseNodeIsExpanded, rhs, identifierMap)
					case "Port_Shapes":
						__gong__assignSliceOfPointers(&inst.Port_Shapes, rhs, identifierMap)
					case "ControlFlowsWhoseNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.ControlFlowsWhoseNodeIsExpanded, rhs, identifierMap)
					case "ControlFlow_Shapes":
						__gong__assignSliceOfPointers(&inst.ControlFlow_Shapes, rhs, identifierMap)
					case "DataFlowsWhoseNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.DataFlowsWhoseNodeIsExpanded, rhs, identifierMap)
					case "DataFlow_Shapes":
						__gong__assignSliceOfPointers(&inst.DataFlow_Shapes, rhs, identifierMap)
					case "DatasWhoseNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.DatasWhoseNodeIsExpanded, rhs, identifierMap)
					case "Data_Shapes":
						__gong__assignSliceOfPointers(&inst.Data_Shapes, rhs, identifierMap)
					case "DataFlowsWhoseDataNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.DataFlowsWhoseDataNodeIsExpanded, rhs, identifierMap)
					case "Protocol_Shapes":
						__gong__assignSliceOfPointers(&inst.Protocol_Shapes, rhs, identifierMap)
					case "ProtocolLayer_Shapes":
						__gong__assignSliceOfPointers(&inst.ProtocolLayer_Shapes, rhs, identifierMap)
					case "DataFlowsWhoseProtocolNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.DataFlowsWhoseProtocolNodeIsExpanded, rhs, identifierMap)
					case "AllocatedResourcesWhoseNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.AllocatedResourcesWhoseNodeIsExpanded, rhs, identifierMap)
					case "AllocatedResourceShapes":
						__gong__assignSliceOfPointers(&inst.AllocatedResourceShapes, rhs, identifierMap)
					case "AllocatedSystemesWhoseNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.AllocatedSystemesWhoseNodeIsExpanded, rhs, identifierMap)
					case "AllocatedSystemShapes":
						__gong__assignSliceOfPointers(&inst.AllocatedSystemShapes, rhs, identifierMap)
					case "Note_Shapes":
						__gong__assignSliceOfPointers(&inst.Note_Shapes, rhs, identifierMap)
					case "NotesWhoseNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.NotesWhoseNodeIsExpanded, rhs, identifierMap)
					case "IsNotesNodeExpanded":
						inst.IsNotesNodeExpanded = GongExtractBool(rhs)
					case "NotePortShapes":
						__gong__assignSliceOfPointers(&inst.NotePortShapes, rhs, identifierMap)
					case "NotePartShapes":
						__gong__assignSliceOfPointers(&inst.NotePartShapes, rhs, identifierMap)
					case "NoteDataFlowShapes":
						__gong__assignSliceOfPointers(&inst.NoteDataFlowShapes, rhs, identifierMap)
					}
				case *structure.ExternalPartShape:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Part":
						__gong__assignPointer(&inst.Part, rhs, identifierMap)
					case "IsExpanded":
						inst.IsExpanded = GongExtractBool(rhs)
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
					case "TailHeigth":
						inst.TailHeigth = GongExtractFloat(rhs)
					}
				case *structure.LayerDefinition:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Query":
						__gong__assignSliceOfPointers(&inst.Query, rhs, identifierMap)
					}
				case *structure.Library:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "ComputedPrefix":
						inst.ComputedPrefix = GongExtractString(rhs)
					case "IsExpanded":
						inst.IsExpanded = GongExtractBool(rhs)
					case "IsRootLibrary":
						inst.IsRootLibrary = GongExtractBool(rhs)
					case "IsPortAndDataFlowNamesAutoGenerated":
						inst.IsPortAndDataFlowNamesAutoGenerated = GongExtractBool(rhs)
					case "IsPortAndDataFlowProtocolConsistencyRelaxed":
						inst.IsPortAndDataFlowProtocolConsistencyRelaxed = GongExtractBool(rhs)
					case "SubLibraries":
						__gong__assignSliceOfPointers(&inst.SubLibraries, rhs, identifierMap)
					case "IsSubLibrariesNodeExpanded":
						inst.IsSubLibrariesNodeExpanded = GongExtractBool(rhs)
					case "SubLibrariesWhoseNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.SubLibrariesWhoseNodeIsExpanded, rhs, identifierMap)
					case "NbPixPerCharacter":
						inst.NbPixPerCharacter = GongExtractFloat(rhs)
					case "LogoSVGFile":
						inst.LogoSVGFile = GongExtractString(rhs)
					case "RootSystemes":
						__gong__assignSliceOfPointers(&inst.RootSystemes, rhs, identifierMap)
					case "IsSystemesNodeExpanded":
						inst.IsSystemesNodeExpanded = GongExtractBool(rhs)
					case "SystemsWhoseNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.SystemsWhoseNodeIsExpanded, rhs, identifierMap)
					case "RootDataFlows":
						__gong__assignSliceOfPointers(&inst.RootDataFlows, rhs, identifierMap)
					case "IsDataFlowsNodeExpanded":
						inst.IsDataFlowsNodeExpanded = GongExtractBool(rhs)
					case "DataFlowsWhoseNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.DataFlowsWhoseNodeIsExpanded, rhs, identifierMap)
					case "RootDatas":
						__gong__assignSliceOfPointers(&inst.RootDatas, rhs, identifierMap)
					case "IsDatasNodeExpanded":
						inst.IsDatasNodeExpanded = GongExtractBool(rhs)
					case "DatasWhoseNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.DatasWhoseNodeIsExpanded, rhs, identifierMap)
					case "RootProtocols":
						__gong__assignSliceOfPointers(&inst.RootProtocols, rhs, identifierMap)
					case "IsProtocolsNodeExpanded":
						inst.IsProtocolsNodeExpanded = GongExtractBool(rhs)
					case "ProtocolsWhoseNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.ProtocolsWhoseNodeIsExpanded, rhs, identifierMap)
					case "RootProtocolLayers":
						__gong__assignSliceOfPointers(&inst.RootProtocolLayers, rhs, identifierMap)
					case "IsProtocolLayersNodeExpanded":
						inst.IsProtocolLayersNodeExpanded = GongExtractBool(rhs)
					case "ProtocolLayersWhoseNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.ProtocolLayersWhoseNodeIsExpanded, rhs, identifierMap)
					case "RootResources":
						__gong__assignSliceOfPointers(&inst.RootResources, rhs, identifierMap)
					case "IsResourcesNodeExpanded":
						inst.IsResourcesNodeExpanded = GongExtractBool(rhs)
					case "ResourcesWhoseNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.ResourcesWhoseNodeIsExpanded, rhs, identifierMap)
					case "PartsWhoseNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.PartsWhoseNodeIsExpanded, rhs, identifierMap)
					case "RootNotes":
						__gong__assignSliceOfPointers(&inst.RootNotes, rhs, identifierMap)
					case "IsNotesNodeExpanded":
						inst.IsNotesNodeExpanded = GongExtractBool(rhs)
					case "NotesWhoseNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.NotesWhoseNodeIsExpanded, rhs, identifierMap)
					case "IsExpandedTmp":
						inst.IsExpandedTmp = GongExtractBool(rhs)
					}
				case *structure.Note:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "ComputedPrefix":
						inst.ComputedPrefix = GongExtractString(rhs)
					case "IsExpanded":
						inst.IsExpanded = GongExtractBool(rhs)
					case "IsPartsNodeExpanded":
						inst.IsPartsNodeExpanded = GongExtractBool(rhs)
					case "Parts":
						__gong__assignSliceOfPointers(&inst.Parts, rhs, identifierMap)
					case "IsPortsNodeExpanded":
						inst.IsPortsNodeExpanded = GongExtractBool(rhs)
					case "Ports":
						__gong__assignSliceOfPointers(&inst.Ports, rhs, identifierMap)
					case "IsDataFlowsNodeExpanded":
						inst.IsDataFlowsNodeExpanded = GongExtractBool(rhs)
					case "DataFlows":
						__gong__assignSliceOfPointers(&inst.DataFlows, rhs, identifierMap)
					}
				case *structure.NoteDataFlowShape:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Note":
						__gong__assignPointer(&inst.Note, rhs, identifierMap)
					case "DataFlow":
						__gong__assignPointer(&inst.DataFlow, rhs, identifierMap)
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
				case *structure.NotePartShape:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Note":
						__gong__assignPointer(&inst.Note, rhs, identifierMap)
					case "Part":
						__gong__assignPointer(&inst.Part, rhs, identifierMap)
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
				case *structure.NotePortShape:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Note":
						__gong__assignPointer(&inst.Note, rhs, identifierMap)
					case "Port":
						__gong__assignPointer(&inst.Port, rhs, identifierMap)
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
				case *structure.NoteShape:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Note":
						__gong__assignPointer(&inst.Note, rhs, identifierMap)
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
				case *structure.Part:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Ports":
						__gong__assignSliceOfPointers(&inst.Ports, rhs, identifierMap)
					case "Type":
						__gong__assignPointer(&inst.Type, rhs, identifierMap)
					case "IsControlFlowsNodeExpanded":
						inst.IsControlFlowsNodeExpanded = GongExtractBool(rhs)
					case "ControlFlows":
						__gong__assignSliceOfPointers(&inst.ControlFlows, rhs, identifierMap)
					case "PortWhoseOutControlFlowsNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.PortWhoseOutControlFlowsNodeIsExpanded, rhs, identifierMap)
					case "PortWhoseInControlFlowsNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.PortWhoseInControlFlowsNodeIsExpanded, rhs, identifierMap)
					case "IsDataFlowsNodeExpanded":
						inst.IsDataFlowsNodeExpanded = GongExtractBool(rhs)
					case "PortWhoseOutDataFlowsNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.PortWhoseOutDataFlowsNodeIsExpanded, rhs, identifierMap)
					case "PortWhoseInDataFlowsNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.PortWhoseInDataFlowsNodeIsExpanded, rhs, identifierMap)
					case "PartAnchoredPath":
						__gong__assignSliceOfPointers(&inst.PartAnchoredPath, rhs, identifierMap)
					case "ComputedPrefix":
						inst.ComputedPrefix = GongExtractString(rhs)
					case "IsExpanded":
						inst.IsExpanded = GongExtractBool(rhs)
					case "IsPortsNodeExpanded":
						inst.IsPortsNodeExpanded = GongExtractBool(rhs)
					case "IsTypePartsNodeExpanded":
						inst.IsTypePartsNodeExpanded = GongExtractBool(rhs)
					case "IsTypeDataFlowsNodeExpanded":
						inst.IsTypeDataFlowsNodeExpanded = GongExtractBool(rhs)
					case "IF_to_allocations":
						GongUnmarshallSliceOfInterfaces(&inst.IF_to_allocations, rhs, identifierMap)
					}
				case *structure.PartAnchoredPath:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Definition":
						inst.Definition = GongExtractString(rhs)
					case "X_Offset":
						inst.X_Offset = GongExtractFloat(rhs)
					case "Y_Offset":
						inst.Y_Offset = GongExtractFloat(rhs)
					case "RectAnchorType":
						GongUnmarshallEnum(&inst.RectAnchorType, rhs)
					case "ScalePropotionnally":
						inst.ScalePropotionnally = GongExtractBool(rhs)
					case "AppliedScaling":
						inst.AppliedScaling = GongExtractFloat(rhs)
					case "Color":
						inst.Color = GongExtractString(rhs)
					case "FillOpacity":
						inst.FillOpacity = GongExtractFloat(rhs)
					case "Stroke":
						inst.Stroke = GongExtractString(rhs)
					case "StrokeOpacity":
						inst.StrokeOpacity = GongExtractFloat(rhs)
					case "StrokeWidth":
						inst.StrokeWidth = GongExtractFloat(rhs)
					case "StrokeDashArray":
						inst.StrokeDashArray = GongExtractString(rhs)
					case "StrokeDashArrayWhenSelected":
						inst.StrokeDashArrayWhenSelected = GongExtractString(rhs)
					case "Transform":
						inst.Transform = GongExtractString(rhs)
					}
				case *structure.PartShape:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Part":
						__gong__assignPointer(&inst.Part, rhs, identifierMap)
					case "ParentPartShape":
						__gong__assignPointer(&inst.ParentPartShape, rhs, identifierMap)
					case "IsExpanded":
						inst.IsExpanded = GongExtractBool(rhs)
					case "IsPortsNodeExpanded":
						inst.IsPortsNodeExpanded = GongExtractBool(rhs)
					case "IsControlFlowsNodeExpanded":
						inst.IsControlFlowsNodeExpanded = GongExtractBool(rhs)
					case "IsTypePartsNodeExpanded":
						inst.IsTypePartsNodeExpanded = GongExtractBool(rhs)
					case "IsTypeDataFlowsNodeExpanded":
						inst.IsTypeDataFlowsNodeExpanded = GongExtractBool(rhs)
					case "SubPartsWhoseNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.SubPartsWhoseNodeIsExpanded, rhs, identifierMap)
					case "PortsWhoseNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.PortsWhoseNodeIsExpanded, rhs, identifierMap)
					case "ControlFlowsWhoseNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.ControlFlowsWhoseNodeIsExpanded, rhs, identifierMap)
					case "DataFlowsWhoseNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.DataFlowsWhoseNodeIsExpanded, rhs, identifierMap)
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
				case *structure.Port:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Protocol":
						__gong__assignPointer(&inst.Protocol, rhs, identifierMap)
					case "ComputedPrefix":
						inst.ComputedPrefix = GongExtractString(rhs)
					case "IsExpanded":
						inst.IsExpanded = GongExtractBool(rhs)
					}
				case *structure.PortShape:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Port":
						__gong__assignPointer(&inst.Port, rhs, identifierMap)
					case "IsExpanded":
						inst.IsExpanded = GongExtractBool(rhs)
					case "ParentPartShape":
						__gong__assignPointer(&inst.ParentPartShape, rhs, identifierMap)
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
				case *structure.Protocol:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Acronym":
						inst.Acronym = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "ProtocolLayers":
						__gong__assignSliceOfPointers(&inst.ProtocolLayers, rhs, identifierMap)
					case "IsProtocolLayersNodeExpanded":
						inst.IsProtocolLayersNodeExpanded = GongExtractBool(rhs)
					case "ComputedPrefix":
						inst.ComputedPrefix = GongExtractString(rhs)
					case "IsExpanded":
						inst.IsExpanded = GongExtractBool(rhs)
					}
				case *structure.ProtocolLayer:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Acronym":
						inst.Acronym = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "ComputedPrefix":
						inst.ComputedPrefix = GongExtractString(rhs)
					case "IsExpanded":
						inst.IsExpanded = GongExtractBool(rhs)
					}
				case *structure.ProtocolLayerShape:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "ProtocolLayer":
						__gong__assignPointer(&inst.ProtocolLayer, rhs, identifierMap)
					case "DataFlow":
						__gong__assignPointer(&inst.DataFlow, rhs, identifierMap)
					case "DataFlowShape":
						__gong__assignPointer(&inst.DataFlowShape, rhs, identifierMap)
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
				case *structure.ProtocolShape:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Protocol":
						__gong__assignPointer(&inst.Protocol, rhs, identifierMap)
					case "DataFlow":
						__gong__assignPointer(&inst.DataFlow, rhs, identifierMap)
					case "DataFlowShape":
						__gong__assignPointer(&inst.DataFlowShape, rhs, identifierMap)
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
				case *structure.Resource:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Acronym":
						inst.Acronym = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "ComputedPrefix":
						inst.ComputedPrefix = GongExtractString(rhs)
					case "IsExpanded":
						inst.IsExpanded = GongExtractBool(rhs)
					case "SVG_Path":
						inst.SVG_Path = GongExtractString(rhs)
					case "InverseAppliedScaling":
						inst.InverseAppliedScaling = GongExtractFloat(rhs)
					}
				case *structure.SemanticTag:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Parts":
						__gong__assignSliceOfPointers(&inst.Parts, rhs, identifierMap)
					}
				case *structure.System:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "ComputedPrefix":
						inst.ComputedPrefix = GongExtractString(rhs)
					case "IsExpanded":
						inst.IsExpanded = GongExtractBool(rhs)
					case "SVG_Path":
						inst.SVG_Path = GongExtractString(rhs)
					case "InverseAppliedScaling":
						inst.InverseAppliedScaling = GongExtractFloat(rhs)
					case "DiagramStructures":
						__gong__assignSliceOfPointers(&inst.DiagramStructures, rhs, identifierMap)
					case "DiagramStructureWhoseNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.DiagramStructureWhoseNodeIsExpanded, rhs, identifierMap)
					case "IsSubSystemNodeExpanded":
						inst.IsSubSystemNodeExpanded = GongExtractBool(rhs)
					case "SubSystemes":
						__gong__assignSliceOfPointers(&inst.SubSystemes, rhs, identifierMap)
					case "Parts":
						__gong__assignSliceOfPointers(&inst.Parts, rhs, identifierMap)
					case "PartWhoseNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.PartWhoseNodeIsExpanded, rhs, identifierMap)
					case "DataFlows":
						__gong__assignSliceOfPointers(&inst.DataFlows, rhs, identifierMap)
					case "IsDataFlowsNodeExpanded":
						inst.IsDataFlowsNodeExpanded = GongExtractBool(rhs)
					case "ExternalParts":
						__gong__assignSliceOfPointers(&inst.ExternalParts, rhs, identifierMap)
					case "ExternalPartWhoseNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.ExternalPartWhoseNodeIsExpanded, rhs, identifierMap)
					case "IF_to_allocations":
						GongUnmarshallSliceOfInterfaces(&inst.IF_to_allocations, rhs, identifierMap)
					}
				case *structure.SystemShape:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "System":
						__gong__assignPointer(&inst.System, rhs, identifierMap)
					case "IsExpanded":
						inst.IsExpanded = GongExtractBool(rhs)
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
				case *DataCorrespondence:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "MappingKind":
						GongUnmarshallEnum(&inst.MappingKind, rhs)
					case "TransformationRule":
						inst.TransformationRule = GongExtractString(rhs)
					case "ProcessDatas":
						__gong__assignSliceOfPointers(&inst.ProcessDatas, rhs, identifierMap)
					case "StructureDatas":
						__gong__assignSliceOfPointers(&inst.StructureDatas, rhs, identifierMap)
					case "ComputedPrefix":
						inst.ComputedPrefix = GongExtractString(rhs)
					case "IsExpanded":
						inst.IsExpanded = GongExtractBool(rhs)
					}
				case *DataCorrespondenceShape:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "DataCorrespondence":
						__gong__assignPointer(&inst.DataCorrespondence, rhs, identifierMap)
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
				case *DiagramArchi:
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
					case "ResourceAllocations":
						__gong__assignSliceOfPointers(&inst.ResourceAllocations, rhs, identifierMap)
					case "ResourceAllocation_Shapes":
						__gong__assignSliceOfPointers(&inst.ResourceAllocation_Shapes, rhs, identifierMap)
					case "DataCorrespondences":
						__gong__assignSliceOfPointers(&inst.DataCorrespondences, rhs, identifierMap)
					case "DataCorrespondence_Shapes":
						__gong__assignSliceOfPointers(&inst.DataCorrespondence_Shapes, rhs, identifierMap)
					case "ProcessParticipant_Shapes":
						__gong__assignSliceOfPointers(&inst.ProcessParticipant_Shapes, rhs, identifierMap)
					case "ProcessResource_Shapes":
						__gong__assignSliceOfPointers(&inst.ProcessResource_Shapes, rhs, identifierMap)
					case "ProcessData_Shapes":
						__gong__assignSliceOfPointers(&inst.ProcessData_Shapes, rhs, identifierMap)
					case "StructureSystem_Shapes":
						__gong__assignSliceOfPointers(&inst.StructureSystem_Shapes, rhs, identifierMap)
					case "StructurePart_Shapes":
						__gong__assignSliceOfPointers(&inst.StructurePart_Shapes, rhs, identifierMap)
					case "StructureData_Shapes":
						__gong__assignSliceOfPointers(&inst.StructureData_Shapes, rhs, identifierMap)
					case "IsProcessElementsNodeExpanded":
						inst.IsProcessElementsNodeExpanded = GongExtractBool(rhs)
					case "IsResourceAllocationsNodeExpanded":
						inst.IsResourceAllocationsNodeExpanded = GongExtractBool(rhs)
					case "IsDataCorrespondencesNodeExpanded":
						inst.IsDataCorrespondencesNodeExpanded = GongExtractBool(rhs)
					case "IsStructureElementsNodeExpanded":
						inst.IsStructureElementsNodeExpanded = GongExtractBool(rhs)
					}
				case *Library:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "ComputedPrefix":
						inst.ComputedPrefix = GongExtractString(rhs)
					case "IsExpanded":
						inst.IsExpanded = GongExtractBool(rhs)
					case "SubLibraries":
						__gong__assignSliceOfPointers(&inst.SubLibraries, rhs, identifierMap)
					case "ResourceAllocations":
						__gong__assignSliceOfPointers(&inst.ResourceAllocations, rhs, identifierMap)
					case "DataCorrespondences":
						__gong__assignSliceOfPointers(&inst.DataCorrespondences, rhs, identifierMap)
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
					case "IsResourceAllocationsNodeExpanded":
						inst.IsResourceAllocationsNodeExpanded = GongExtractBool(rhs)
					case "ResourceAllocationsWhoseNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.ResourceAllocationsWhoseNodeIsExpanded, rhs, identifierMap)
					case "IsDataCorrespondencesNodeExpanded":
						inst.IsDataCorrespondencesNodeExpanded = GongExtractBool(rhs)
					case "DataCorrespondencesWhoseNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.DataCorrespondencesWhoseNodeIsExpanded, rhs, identifierMap)
					case "IsDiagramsNodeExpanded":
						inst.IsDiagramsNodeExpanded = GongExtractBool(rhs)
					case "DiagramsWhoseNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.DiagramsWhoseNodeIsExpanded, rhs, identifierMap)
					case "IsStructureToProcessNodeExpanded":
						inst.IsStructureToProcessNodeExpanded = GongExtractBool(rhs)
					case "IsProcessToStructureNodeExpanded":
						inst.IsProcessToStructureNodeExpanded = GongExtractBool(rhs)
					}
				case *ProcessDataShape:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Data":
						__gong__assignPointer(&inst.Data, rhs, identifierMap)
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
				case *ProcessParticipantShape:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Participant":
						__gong__assignPointer(&inst.Participant, rhs, identifierMap)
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
				case *ProcessResourceShape:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Resource":
						__gong__assignPointer(&inst.Resource, rhs, identifierMap)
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
				case *ResourceAllocation:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Role":
						GongUnmarshallEnum(&inst.Role, rhs)
					case "Rationale":
						inst.Rationale = GongExtractString(rhs)
					case "ProcessParticipants":
						__gong__assignSliceOfPointers(&inst.ProcessParticipants, rhs, identifierMap)
					case "ProcessResources":
						__gong__assignSliceOfPointers(&inst.ProcessResources, rhs, identifierMap)
					case "StructureSystems":
						__gong__assignSliceOfPointers(&inst.StructureSystems, rhs, identifierMap)
					case "StructureParts":
						__gong__assignSliceOfPointers(&inst.StructureParts, rhs, identifierMap)
					case "ComputedPrefix":
						inst.ComputedPrefix = GongExtractString(rhs)
					case "IsExpanded":
						inst.IsExpanded = GongExtractBool(rhs)
					}
				case *ResourceAllocationShape:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "ResourceAllocation":
						__gong__assignPointer(&inst.ResourceAllocation, rhs, identifierMap)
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
				case *StructureDataShape:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Data":
						__gong__assignPointer(&inst.Data, rhs, identifierMap)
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
				case *StructurePartShape:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Part":
						__gong__assignPointer(&inst.Part, rhs, identifierMap)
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
				case *StructureSystemShape:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "System":
						__gong__assignPointer(&inst.System, rhs, identifierMap)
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
								if inst, ok := instance.(process.GongstructIF); ok && stage.ProcessStage != nil {
									inst.UnstageVoid(stage.ProcessStage)
								}
								if inst, ok := instance.(structure.GongstructIF); ok && stage.StructureStage != nil {
									inst.UnstageVoid(stage.StructureStage)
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
	if stage.ProcessStage != nil {
		stage.ProcessStage.ResetMapStrings()
	}
	if stage.StructureStage != nil {
		stage.StructureStage.ResetMapStrings()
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
type DataCorrespondenceUnmarshaller struct{}

func (u *DataCorrespondenceUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(DataCorrespondence), stage, identifier, instanceName, preserveOrder)
}

func (u *DataCorrespondenceUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*DataCorrespondence)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "MappingKind":
		GongUnmarshallEnum(&instance.MappingKind, valueExpr)
	case "TransformationRule":
		instance.TransformationRule = GongExtractString(valueExpr)
	case "ComputedPrefix":
		instance.ComputedPrefix = GongExtractString(valueExpr)
	case "IsExpanded":
		instance.IsExpanded = GongExtractBool(valueExpr)
	}
	return nil
}

type DataCorrespondenceShapeUnmarshaller struct{}

func (u *DataCorrespondenceShapeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(DataCorrespondenceShape), stage, identifier, instanceName, preserveOrder)
}

func (u *DataCorrespondenceShapeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*DataCorrespondenceShape)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "DataCorrespondence":
		GongUnmarshallPointer(&instance.DataCorrespondence, valueExpr, identifierMap)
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

type DiagramArchiUnmarshaller struct{}

func (u *DiagramArchiUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(DiagramArchi), stage, identifier, instanceName, preserveOrder)
}

func (u *DiagramArchiUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*DiagramArchi)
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
	case "ResourceAllocations":
		GongUnmarshallSliceOfPointers(&instance.ResourceAllocations, valueExpr, identifierMap)
	case "ResourceAllocation_Shapes":
		GongUnmarshallSliceOfPointers(&instance.ResourceAllocation_Shapes, valueExpr, identifierMap)
	case "DataCorrespondences":
		GongUnmarshallSliceOfPointers(&instance.DataCorrespondences, valueExpr, identifierMap)
	case "DataCorrespondence_Shapes":
		GongUnmarshallSliceOfPointers(&instance.DataCorrespondence_Shapes, valueExpr, identifierMap)
	case "ProcessParticipant_Shapes":
		GongUnmarshallSliceOfPointers(&instance.ProcessParticipant_Shapes, valueExpr, identifierMap)
	case "ProcessResource_Shapes":
		GongUnmarshallSliceOfPointers(&instance.ProcessResource_Shapes, valueExpr, identifierMap)
	case "ProcessData_Shapes":
		GongUnmarshallSliceOfPointers(&instance.ProcessData_Shapes, valueExpr, identifierMap)
	case "StructureSystem_Shapes":
		GongUnmarshallSliceOfPointers(&instance.StructureSystem_Shapes, valueExpr, identifierMap)
	case "StructurePart_Shapes":
		GongUnmarshallSliceOfPointers(&instance.StructurePart_Shapes, valueExpr, identifierMap)
	case "StructureData_Shapes":
		GongUnmarshallSliceOfPointers(&instance.StructureData_Shapes, valueExpr, identifierMap)
	case "IsProcessElementsNodeExpanded":
		instance.IsProcessElementsNodeExpanded = GongExtractBool(valueExpr)
	case "IsResourceAllocationsNodeExpanded":
		instance.IsResourceAllocationsNodeExpanded = GongExtractBool(valueExpr)
	case "IsDataCorrespondencesNodeExpanded":
		instance.IsDataCorrespondencesNodeExpanded = GongExtractBool(valueExpr)
	case "IsStructureElementsNodeExpanded":
		instance.IsStructureElementsNodeExpanded = GongExtractBool(valueExpr)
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
	case "ComputedPrefix":
		instance.ComputedPrefix = GongExtractString(valueExpr)
	case "IsExpanded":
		instance.IsExpanded = GongExtractBool(valueExpr)
	case "SubLibraries":
		GongUnmarshallSliceOfPointers(&instance.SubLibraries, valueExpr, identifierMap)
	case "ResourceAllocations":
		GongUnmarshallSliceOfPointers(&instance.ResourceAllocations, valueExpr, identifierMap)
	case "DataCorrespondences":
		GongUnmarshallSliceOfPointers(&instance.DataCorrespondences, valueExpr, identifierMap)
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
	case "IsResourceAllocationsNodeExpanded":
		instance.IsResourceAllocationsNodeExpanded = GongExtractBool(valueExpr)
	case "ResourceAllocationsWhoseNodeIsExpanded":
		GongUnmarshallSliceOfPointers(&instance.ResourceAllocationsWhoseNodeIsExpanded, valueExpr, identifierMap)
	case "IsDataCorrespondencesNodeExpanded":
		instance.IsDataCorrespondencesNodeExpanded = GongExtractBool(valueExpr)
	case "DataCorrespondencesWhoseNodeIsExpanded":
		GongUnmarshallSliceOfPointers(&instance.DataCorrespondencesWhoseNodeIsExpanded, valueExpr, identifierMap)
	case "IsDiagramsNodeExpanded":
		instance.IsDiagramsNodeExpanded = GongExtractBool(valueExpr)
	case "DiagramsWhoseNodeIsExpanded":
		GongUnmarshallSliceOfPointers(&instance.DiagramsWhoseNodeIsExpanded, valueExpr, identifierMap)
	case "IsStructureToProcessNodeExpanded":
		instance.IsStructureToProcessNodeExpanded = GongExtractBool(valueExpr)
	case "IsProcessToStructureNodeExpanded":
		instance.IsProcessToStructureNodeExpanded = GongExtractBool(valueExpr)
	}
	return nil
}

type ProcessDataShapeUnmarshaller struct{}

func (u *ProcessDataShapeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(ProcessDataShape), stage, identifier, instanceName, preserveOrder)
}

func (u *ProcessDataShapeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*ProcessDataShape)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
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

type ProcessParticipantShapeUnmarshaller struct{}

func (u *ProcessParticipantShapeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(ProcessParticipantShape), stage, identifier, instanceName, preserveOrder)
}

func (u *ProcessParticipantShapeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*ProcessParticipantShape)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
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

type ProcessResourceShapeUnmarshaller struct{}

func (u *ProcessResourceShapeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(ProcessResourceShape), stage, identifier, instanceName, preserveOrder)
}

func (u *ProcessResourceShapeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*ProcessResourceShape)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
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

type ResourceAllocationUnmarshaller struct{}

func (u *ResourceAllocationUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(ResourceAllocation), stage, identifier, instanceName, preserveOrder)
}

func (u *ResourceAllocationUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*ResourceAllocation)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Role":
		GongUnmarshallEnum(&instance.Role, valueExpr)
	case "Rationale":
		instance.Rationale = GongExtractString(valueExpr)
	case "ComputedPrefix":
		instance.ComputedPrefix = GongExtractString(valueExpr)
	case "IsExpanded":
		instance.IsExpanded = GongExtractBool(valueExpr)
	}
	return nil
}

type ResourceAllocationShapeUnmarshaller struct{}

func (u *ResourceAllocationShapeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(ResourceAllocationShape), stage, identifier, instanceName, preserveOrder)
}

func (u *ResourceAllocationShapeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*ResourceAllocationShape)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "ResourceAllocation":
		GongUnmarshallPointer(&instance.ResourceAllocation, valueExpr, identifierMap)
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

type StructureDataShapeUnmarshaller struct{}

func (u *StructureDataShapeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(StructureDataShape), stage, identifier, instanceName, preserveOrder)
}

func (u *StructureDataShapeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*StructureDataShape)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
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

type StructurePartShapeUnmarshaller struct{}

func (u *StructurePartShapeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(StructurePartShape), stage, identifier, instanceName, preserveOrder)
}

func (u *StructurePartShapeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*StructurePartShape)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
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

type StructureSystemShapeUnmarshaller struct{}

func (u *StructureSystemShapeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(StructureSystemShape), stage, identifier, instanceName, preserveOrder)
}

func (u *StructureSystemShapeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*StructureSystemShape)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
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
