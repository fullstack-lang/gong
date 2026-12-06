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
	capture "github.com/fullstack-lang/gong/dsm/capture/go/models"
	book "github.com/fullstack-lang/gong/dsm/book/go/models"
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

// ParseAstOwnDirectory parses only this stage's own file (stage_mmp.go) inside dirPath
func (stage *Stage) ParseAstOwnDirectory(dirPath string, preserveOrder bool) error {
	stageFilePath := filepath.Join(dirPath, "stage_mmp.go")
	if _, err := os.Stat(stageFilePath); os.IsNotExist(err) {
		return nil
	}
	inFile, fset, err := gong_runtime.ParseAstFile(stageFilePath)
	if err != nil {
		return err
	}
	return stage.ParseAstFileFromAst(inFile, fset, preserveOrder)
}

// ParseAstOwnDirectoryFiles parses only this stage's own file (stage_mmp.go) from an in-memory directory map
func (stage *Stage) ParseAstOwnDirectoryFiles(files map[string][]byte, preserveOrder bool) error {
	raw, ok := files["stage_mmp.go"]
	if !ok {
		return nil
	}
	fset := token.NewFileSet()
	inFile, err := parser.ParseFile(fset, "stage_mmp.go", raw, parser.ParseComments)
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
	if tmpStage.BookStage != nil && stage.BookStage != nil {
		for _, inst := range tmpStage.BookStage.GetInstancesByOrder[*book.Book]() {
			if exp := tmpStage.BookStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.BookStage.IsExternalInstance(inst) {
				ord := tmpStage.BookStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.BookStage, 1000000+ord)
				stage.BookStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.BookStage.GetInstancesByOrder[*book.BookShape]() {
			if exp := tmpStage.BookStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.BookStage.IsExternalInstance(inst) {
				ord := tmpStage.BookStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.BookStage, 1000000+ord)
				stage.BookStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.BookStage.GetInstancesByOrder[*book.Chapter]() {
			if exp := tmpStage.BookStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.BookStage.IsExternalInstance(inst) {
				ord := tmpStage.BookStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.BookStage, 1000000+ord)
				stage.BookStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.BookStage.GetInstancesByOrder[*book.ChapterShape]() {
			if exp := tmpStage.BookStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.BookStage.IsExternalInstance(inst) {
				ord := tmpStage.BookStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.BookStage, 1000000+ord)
				stage.BookStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.BookStage.GetInstancesByOrder[*book.DiagramBook]() {
			if exp := tmpStage.BookStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.BookStage.IsExternalInstance(inst) {
				ord := tmpStage.BookStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.BookStage, 1000000+ord)
				stage.BookStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.BookStage.GetInstancesByOrder[*book.Image]() {
			if exp := tmpStage.BookStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.BookStage.IsExternalInstance(inst) {
				ord := tmpStage.BookStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.BookStage, 1000000+ord)
				stage.BookStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.BookStage.GetInstancesByOrder[*book.ImageShape]() {
			if exp := tmpStage.BookStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.BookStage.IsExternalInstance(inst) {
				ord := tmpStage.BookStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.BookStage, 1000000+ord)
				stage.BookStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.BookStage.GetInstancesByOrder[*book.Library]() {
			if exp := tmpStage.BookStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.BookStage.IsExternalInstance(inst) {
				ord := tmpStage.BookStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.BookStage, 1000000+ord)
				stage.BookStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.BookStage.GetInstancesByOrder[*book.Paragraph]() {
			if exp := tmpStage.BookStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.BookStage.IsExternalInstance(inst) {
				ord := tmpStage.BookStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.BookStage, 1000000+ord)
				stage.BookStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.BookStage.GetInstancesByOrder[*book.ParagraphShape]() {
			if exp := tmpStage.BookStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.BookStage.IsExternalInstance(inst) {
				ord := tmpStage.BookStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.BookStage, 1000000+ord)
				stage.BookStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		stage.BookStage.RecomputeOrders()
		stage.BookStage.ResetMapStrings()
	}
	if tmpStage.CaptureStage != nil && stage.CaptureStage != nil {
		for _, inst := range tmpStage.CaptureStage.GetInstancesByOrder[*capture.AnalysisNeed]() {
			if exp := tmpStage.CaptureStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.CaptureStage.IsExternalInstance(inst) {
				ord := tmpStage.CaptureStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.CaptureStage, 1000000+ord)
				stage.CaptureStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.CaptureStage.GetInstancesByOrder[*capture.Concept]() {
			if exp := tmpStage.CaptureStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.CaptureStage.IsExternalInstance(inst) {
				ord := tmpStage.CaptureStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.CaptureStage, 1000000+ord)
				stage.CaptureStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.CaptureStage.GetInstancesByOrder[*capture.ConceptShape]() {
			if exp := tmpStage.CaptureStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.CaptureStage.IsExternalInstance(inst) {
				ord := tmpStage.CaptureStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.CaptureStage, 1000000+ord)
				stage.CaptureStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.CaptureStage.GetInstancesByOrder[*capture.Concern]() {
			if exp := tmpStage.CaptureStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.CaptureStage.IsExternalInstance(inst) {
				ord := tmpStage.CaptureStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.CaptureStage, 1000000+ord)
				stage.CaptureStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.CaptureStage.GetInstancesByOrder[*capture.ConcernCompositionShape]() {
			if exp := tmpStage.CaptureStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.CaptureStage.IsExternalInstance(inst) {
				ord := tmpStage.CaptureStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.CaptureStage, 1000000+ord)
				stage.CaptureStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.CaptureStage.GetInstancesByOrder[*capture.ConcernInputShape]() {
			if exp := tmpStage.CaptureStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.CaptureStage.IsExternalInstance(inst) {
				ord := tmpStage.CaptureStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.CaptureStage, 1000000+ord)
				stage.CaptureStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.CaptureStage.GetInstancesByOrder[*capture.ConcernOutputShape]() {
			if exp := tmpStage.CaptureStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.CaptureStage.IsExternalInstance(inst) {
				ord := tmpStage.CaptureStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.CaptureStage, 1000000+ord)
				stage.CaptureStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.CaptureStage.GetInstancesByOrder[*capture.ConcernShape]() {
			if exp := tmpStage.CaptureStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.CaptureStage.IsExternalInstance(inst) {
				ord := tmpStage.CaptureStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.CaptureStage, 1000000+ord)
				stage.CaptureStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.CaptureStage.GetInstancesByOrder[*capture.ControlPointShape]() {
			if exp := tmpStage.CaptureStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.CaptureStage.IsExternalInstance(inst) {
				ord := tmpStage.CaptureStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.CaptureStage, 1000000+ord)
				stage.CaptureStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.CaptureStage.GetInstancesByOrder[*capture.Deliverable]() {
			if exp := tmpStage.CaptureStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.CaptureStage.IsExternalInstance(inst) {
				ord := tmpStage.CaptureStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.CaptureStage, 1000000+ord)
				stage.CaptureStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.CaptureStage.GetInstancesByOrder[*capture.DeliverableCompositionShape]() {
			if exp := tmpStage.CaptureStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.CaptureStage.IsExternalInstance(inst) {
				ord := tmpStage.CaptureStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.CaptureStage, 1000000+ord)
				stage.CaptureStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.CaptureStage.GetInstancesByOrder[*capture.DeliverableConceptShape]() {
			if exp := tmpStage.CaptureStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.CaptureStage.IsExternalInstance(inst) {
				ord := tmpStage.CaptureStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.CaptureStage, 1000000+ord)
				stage.CaptureStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.CaptureStage.GetInstancesByOrder[*capture.DeliverableShape]() {
			if exp := tmpStage.CaptureStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.CaptureStage.IsExternalInstance(inst) {
				ord := tmpStage.CaptureStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.CaptureStage, 1000000+ord)
				stage.CaptureStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.CaptureStage.GetInstancesByOrder[*capture.DeliverableViewShape]() {
			if exp := tmpStage.CaptureStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.CaptureStage.IsExternalInstance(inst) {
				ord := tmpStage.CaptureStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.CaptureStage, 1000000+ord)
				stage.CaptureStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.CaptureStage.GetInstancesByOrder[*capture.Diagram]() {
			if exp := tmpStage.CaptureStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.CaptureStage.IsExternalInstance(inst) {
				ord := tmpStage.CaptureStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.CaptureStage, 1000000+ord)
				stage.CaptureStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.CaptureStage.GetInstancesByOrder[*capture.Library]() {
			if exp := tmpStage.CaptureStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.CaptureStage.IsExternalInstance(inst) {
				ord := tmpStage.CaptureStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.CaptureStage, 1000000+ord)
				stage.CaptureStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.CaptureStage.GetInstancesByOrder[*capture.LibraryShape]() {
			if exp := tmpStage.CaptureStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.CaptureStage.IsExternalInstance(inst) {
				ord := tmpStage.CaptureStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.CaptureStage, 1000000+ord)
				stage.CaptureStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.CaptureStage.GetInstancesByOrder[*capture.Note]() {
			if exp := tmpStage.CaptureStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.CaptureStage.IsExternalInstance(inst) {
				ord := tmpStage.CaptureStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.CaptureStage, 1000000+ord)
				stage.CaptureStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.CaptureStage.GetInstancesByOrder[*capture.NoteConceptShape]() {
			if exp := tmpStage.CaptureStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.CaptureStage.IsExternalInstance(inst) {
				ord := tmpStage.CaptureStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.CaptureStage, 1000000+ord)
				stage.CaptureStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.CaptureStage.GetInstancesByOrder[*capture.NoteDeliverableShape]() {
			if exp := tmpStage.CaptureStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.CaptureStage.IsExternalInstance(inst) {
				ord := tmpStage.CaptureStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.CaptureStage, 1000000+ord)
				stage.CaptureStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.CaptureStage.GetInstancesByOrder[*capture.NoteShape]() {
			if exp := tmpStage.CaptureStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.CaptureStage.IsExternalInstance(inst) {
				ord := tmpStage.CaptureStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.CaptureStage, 1000000+ord)
				stage.CaptureStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.CaptureStage.GetInstancesByOrder[*capture.NoteStakeholderShape]() {
			if exp := tmpStage.CaptureStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.CaptureStage.IsExternalInstance(inst) {
				ord := tmpStage.CaptureStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.CaptureStage, 1000000+ord)
				stage.CaptureStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.CaptureStage.GetInstancesByOrder[*capture.NoteTaskShape]() {
			if exp := tmpStage.CaptureStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.CaptureStage.IsExternalInstance(inst) {
				ord := tmpStage.CaptureStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.CaptureStage, 1000000+ord)
				stage.CaptureStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.CaptureStage.GetInstancesByOrder[*capture.NoteViewShape]() {
			if exp := tmpStage.CaptureStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.CaptureStage.IsExternalInstance(inst) {
				ord := tmpStage.CaptureStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.CaptureStage, 1000000+ord)
				stage.CaptureStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.CaptureStage.GetInstancesByOrder[*capture.Requirement]() {
			if exp := tmpStage.CaptureStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.CaptureStage.IsExternalInstance(inst) {
				ord := tmpStage.CaptureStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.CaptureStage, 1000000+ord)
				stage.CaptureStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.CaptureStage.GetInstancesByOrder[*capture.RequirementConceptShape]() {
			if exp := tmpStage.CaptureStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.CaptureStage.IsExternalInstance(inst) {
				ord := tmpStage.CaptureStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.CaptureStage, 1000000+ord)
				stage.CaptureStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.CaptureStage.GetInstancesByOrder[*capture.RequirementConcernShape]() {
			if exp := tmpStage.CaptureStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.CaptureStage.IsExternalInstance(inst) {
				ord := tmpStage.CaptureStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.CaptureStage, 1000000+ord)
				stage.CaptureStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.CaptureStage.GetInstancesByOrder[*capture.RequirementShape]() {
			if exp := tmpStage.CaptureStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.CaptureStage.IsExternalInstance(inst) {
				ord := tmpStage.CaptureStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.CaptureStage, 1000000+ord)
				stage.CaptureStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.CaptureStage.GetInstancesByOrder[*capture.RequirementViewShape]() {
			if exp := tmpStage.CaptureStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.CaptureStage.IsExternalInstance(inst) {
				ord := tmpStage.CaptureStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.CaptureStage, 1000000+ord)
				stage.CaptureStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.CaptureStage.GetInstancesByOrder[*capture.Stakeholder]() {
			if exp := tmpStage.CaptureStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.CaptureStage.IsExternalInstance(inst) {
				ord := tmpStage.CaptureStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.CaptureStage, 1000000+ord)
				stage.CaptureStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.CaptureStage.GetInstancesByOrder[*capture.StakeholderCompositionShape]() {
			if exp := tmpStage.CaptureStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.CaptureStage.IsExternalInstance(inst) {
				ord := tmpStage.CaptureStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.CaptureStage, 1000000+ord)
				stage.CaptureStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.CaptureStage.GetInstancesByOrder[*capture.StakeholderConcernShape]() {
			if exp := tmpStage.CaptureStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.CaptureStage.IsExternalInstance(inst) {
				ord := tmpStage.CaptureStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.CaptureStage, 1000000+ord)
				stage.CaptureStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.CaptureStage.GetInstancesByOrder[*capture.StakeholderShape]() {
			if exp := tmpStage.CaptureStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.CaptureStage.IsExternalInstance(inst) {
				ord := tmpStage.CaptureStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.CaptureStage, 1000000+ord)
				stage.CaptureStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.CaptureStage.GetInstancesByOrder[*capture.SupportLevel]() {
			if exp := tmpStage.CaptureStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.CaptureStage.IsExternalInstance(inst) {
				ord := tmpStage.CaptureStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.CaptureStage, 1000000+ord)
				stage.CaptureStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.CaptureStage.GetInstancesByOrder[*capture.Tool]() {
			if exp := tmpStage.CaptureStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.CaptureStage.IsExternalInstance(inst) {
				ord := tmpStage.CaptureStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.CaptureStage, 1000000+ord)
				stage.CaptureStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.CaptureStage.GetInstancesByOrder[*capture.View]() {
			if exp := tmpStage.CaptureStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.CaptureStage.IsExternalInstance(inst) {
				ord := tmpStage.CaptureStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.CaptureStage, 1000000+ord)
				stage.CaptureStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.CaptureStage.GetInstancesByOrder[*capture.ViewConceptShape]() {
			if exp := tmpStage.CaptureStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.CaptureStage.IsExternalInstance(inst) {
				ord := tmpStage.CaptureStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.CaptureStage, 1000000+ord)
				stage.CaptureStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.CaptureStage.GetInstancesByOrder[*capture.ViewShape]() {
			if exp := tmpStage.CaptureStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.CaptureStage.IsExternalInstance(inst) {
				ord := tmpStage.CaptureStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.CaptureStage, 1000000+ord)
				stage.CaptureStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		stage.CaptureStage.RecomputeOrders()
		stage.CaptureStage.ResetMapStrings()
	}
	if tmpStage != nil && stage != nil {
		for _, inst := range tmpStage.GetInstancesByOrder[*BookTargetBookShape]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*BookTargetChapterShape]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*BookTargetImageShape]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*BookTargetParagraphShape]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*CaptureConceptSet]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*CaptureConceptSetShape]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*CaptureConceptShape]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*CaptureConcernShape]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*CaptureDeliverableShape]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*CaptureDiagramShape]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*CaptureNoteShape]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*CaptureRequirementShape]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*CaptureStakeholderShape]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*CaptureViewShape]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*ContentCorrespondence]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*ContentCorrespondenceShape]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*DiagramCorrespondence]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*DiagramCorrespondenceShape]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*DiagramMmp]() {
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
		"github.com/fullstack-lang/gong/dsm/book/go/models": true,
		"github.com/fullstack-lang/gong/dsm/capture/go/models": true,
		"github.com/fullstack-lang/gong/dsm/mmp/go/models": true,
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
	if stage.BookStage != nil {
		if err := stage.BookStage.ParseAstOwnDirectory(dirPath, preserveOrder); err != nil {
			return err
		}
	}
	if stage.CaptureStage != nil {
		if err := stage.CaptureStage.ParseAstOwnDirectory(dirPath, preserveOrder); err != nil {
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
	if stage.BookStage != nil {
		if err := stage.BookStage.ParseAstOwnDirectoryFiles(files, preserveOrder); err != nil {
			return err
		}
	}
	if stage.CaptureStage != nil {
		if err := stage.CaptureStage.ParseAstOwnDirectoryFiles(files, preserveOrder); err != nil {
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
		case "github.com/fullstack-lang/gong/dsm/book/go/models":
			aliasToCanonical[alias] = "book"
		case "github.com/fullstack-lang/gong/dsm/capture/go/models":
			aliasToCanonical[alias] = "capture"
		case "github.com/fullstack-lang/gong/dsm/mmp/go/models":
			aliasToCanonical[alias] = "models"
		}
	}
	_ = importPathToFileAlias

	identifierMap := make(map[string]any)

	if stage.BookStage != nil {
		for _, instance := range stage.BookStage.GetInstances() {
			identifierMap[strings.Replace(instance.GongGetIdentifier(stage.BookStage), "__models__", "__book__", 1)] = instance
			if expIdent := stage.BookStage.GetInstanceExportIdent(instance); expIdent != "" {
				identifierMap[expIdent] = instance
			}
			if extRef, isExt := stage.BookStage.GetExternalExport(instance); isExt {
				if extRef.Alias != "" {
					identifierMap[extRef.Alias+"."+extRef.ExportIdent] = instance
				}
				if fileAlias, okAlias := importPathToFileAlias[extRef.ImportPath]; okAlias && fileAlias != "" {
					identifierMap[fileAlias+"."+extRef.ExportIdent] = instance
				}
			}
		}
	}
	if stage.CaptureStage != nil {
		for _, instance := range stage.CaptureStage.GetInstances() {
			identifierMap[strings.Replace(instance.GongGetIdentifier(stage.CaptureStage), "__models__", "__capture__", 1)] = instance
			if expIdent := stage.CaptureStage.GetInstanceExportIdent(instance); expIdent != "" {
				identifierMap[expIdent] = instance
			}
			if extRef, isExt := stage.CaptureStage.GetExternalExport(instance); isExt {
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
			identifierMap[strings.Replace(instance.GongGetIdentifier(stage), "__models__", "__mmp__", 1)] = instance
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
		} else if pkgAlias == "" || pkgAlias == "models" || pkgAlias == "mmp" || len(inFile.Imports) == 0 {
			pkgAlias = "models"
		}
		switch pkgAlias {
		case "book":
			switch ev.StructName {
			case "Book":
				if ev.IsTombstone {
					if stage.BookStage != nil {
						stage.BookStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.BookStage.BookOrder {
							stage.BookStage.BookOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(book.Book)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.BookStage != nil {
						stage.BookStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.BookStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "BookShape":
				if ev.IsTombstone {
					if stage.BookStage != nil {
						stage.BookStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.BookStage.BookShapeOrder {
							stage.BookStage.BookShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(book.BookShape)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.BookStage != nil {
						stage.BookStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.BookStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "Chapter":
				if ev.IsTombstone {
					if stage.BookStage != nil {
						stage.BookStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.BookStage.ChapterOrder {
							stage.BookStage.ChapterOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(book.Chapter)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.BookStage != nil {
						stage.BookStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.BookStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ChapterShape":
				if ev.IsTombstone {
					if stage.BookStage != nil {
						stage.BookStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.BookStage.ChapterShapeOrder {
							stage.BookStage.ChapterShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(book.ChapterShape)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.BookStage != nil {
						stage.BookStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.BookStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "DiagramBook":
				if ev.IsTombstone {
					if stage.BookStage != nil {
						stage.BookStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.BookStage.DiagramBookOrder {
							stage.BookStage.DiagramBookOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(book.DiagramBook)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.BookStage != nil {
						stage.BookStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.BookStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "Image":
				if ev.IsTombstone {
					if stage.BookStage != nil {
						stage.BookStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.BookStage.ImageOrder {
							stage.BookStage.ImageOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(book.Image)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.BookStage != nil {
						stage.BookStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.BookStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ImageShape":
				if ev.IsTombstone {
					if stage.BookStage != nil {
						stage.BookStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.BookStage.ImageShapeOrder {
							stage.BookStage.ImageShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(book.ImageShape)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.BookStage != nil {
						stage.BookStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.BookStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "Library":
				if ev.IsTombstone {
					if stage.BookStage != nil {
						stage.BookStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.BookStage.LibraryOrder {
							stage.BookStage.LibraryOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(book.Library)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.BookStage != nil {
						stage.BookStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.BookStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "Paragraph":
				if ev.IsTombstone {
					if stage.BookStage != nil {
						stage.BookStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.BookStage.ParagraphOrder {
							stage.BookStage.ParagraphOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(book.Paragraph)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.BookStage != nil {
						stage.BookStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.BookStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ParagraphShape":
				if ev.IsTombstone {
					if stage.BookStage != nil {
						stage.BookStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.BookStage.ParagraphShapeOrder {
							stage.BookStage.ParagraphShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(book.ParagraphShape)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.BookStage != nil {
						stage.BookStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.BookStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			}
		case "capture":
			switch ev.StructName {
			case "AnalysisNeed":
				if ev.IsTombstone {
					if stage.CaptureStage != nil {
						stage.CaptureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.CaptureStage.AnalysisNeedOrder {
							stage.CaptureStage.AnalysisNeedOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(capture.AnalysisNeed)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.CaptureStage != nil {
						stage.CaptureStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.CaptureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "Concept":
				if ev.IsTombstone {
					if stage.CaptureStage != nil {
						stage.CaptureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.CaptureStage.ConceptOrder {
							stage.CaptureStage.ConceptOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(capture.Concept)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.CaptureStage != nil {
						stage.CaptureStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.CaptureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ConceptShape":
				if ev.IsTombstone {
					if stage.CaptureStage != nil {
						stage.CaptureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.CaptureStage.ConceptShapeOrder {
							stage.CaptureStage.ConceptShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(capture.ConceptShape)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.CaptureStage != nil {
						stage.CaptureStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.CaptureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "Concern":
				if ev.IsTombstone {
					if stage.CaptureStage != nil {
						stage.CaptureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.CaptureStage.ConcernOrder {
							stage.CaptureStage.ConcernOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(capture.Concern)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.CaptureStage != nil {
						stage.CaptureStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.CaptureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ConcernCompositionShape":
				if ev.IsTombstone {
					if stage.CaptureStage != nil {
						stage.CaptureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.CaptureStage.ConcernCompositionShapeOrder {
							stage.CaptureStage.ConcernCompositionShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(capture.ConcernCompositionShape)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.CaptureStage != nil {
						stage.CaptureStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.CaptureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ConcernInputShape":
				if ev.IsTombstone {
					if stage.CaptureStage != nil {
						stage.CaptureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.CaptureStage.ConcernInputShapeOrder {
							stage.CaptureStage.ConcernInputShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(capture.ConcernInputShape)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.CaptureStage != nil {
						stage.CaptureStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.CaptureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ConcernOutputShape":
				if ev.IsTombstone {
					if stage.CaptureStage != nil {
						stage.CaptureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.CaptureStage.ConcernOutputShapeOrder {
							stage.CaptureStage.ConcernOutputShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(capture.ConcernOutputShape)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.CaptureStage != nil {
						stage.CaptureStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.CaptureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ConcernShape":
				if ev.IsTombstone {
					if stage.CaptureStage != nil {
						stage.CaptureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.CaptureStage.ConcernShapeOrder {
							stage.CaptureStage.ConcernShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(capture.ConcernShape)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.CaptureStage != nil {
						stage.CaptureStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.CaptureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ControlPointShape":
				if ev.IsTombstone {
					if stage.CaptureStage != nil {
						stage.CaptureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.CaptureStage.ControlPointShapeOrder {
							stage.CaptureStage.ControlPointShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(capture.ControlPointShape)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.CaptureStage != nil {
						stage.CaptureStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.CaptureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "Deliverable":
				if ev.IsTombstone {
					if stage.CaptureStage != nil {
						stage.CaptureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.CaptureStage.DeliverableOrder {
							stage.CaptureStage.DeliverableOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(capture.Deliverable)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.CaptureStage != nil {
						stage.CaptureStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.CaptureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "DeliverableCompositionShape":
				if ev.IsTombstone {
					if stage.CaptureStage != nil {
						stage.CaptureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.CaptureStage.DeliverableCompositionShapeOrder {
							stage.CaptureStage.DeliverableCompositionShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(capture.DeliverableCompositionShape)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.CaptureStage != nil {
						stage.CaptureStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.CaptureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "DeliverableConceptShape":
				if ev.IsTombstone {
					if stage.CaptureStage != nil {
						stage.CaptureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.CaptureStage.DeliverableConceptShapeOrder {
							stage.CaptureStage.DeliverableConceptShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(capture.DeliverableConceptShape)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.CaptureStage != nil {
						stage.CaptureStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.CaptureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "DeliverableShape":
				if ev.IsTombstone {
					if stage.CaptureStage != nil {
						stage.CaptureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.CaptureStage.DeliverableShapeOrder {
							stage.CaptureStage.DeliverableShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(capture.DeliverableShape)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.CaptureStage != nil {
						stage.CaptureStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.CaptureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "DeliverableViewShape":
				if ev.IsTombstone {
					if stage.CaptureStage != nil {
						stage.CaptureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.CaptureStage.DeliverableViewShapeOrder {
							stage.CaptureStage.DeliverableViewShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(capture.DeliverableViewShape)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.CaptureStage != nil {
						stage.CaptureStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.CaptureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "Diagram":
				if ev.IsTombstone {
					if stage.CaptureStage != nil {
						stage.CaptureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.CaptureStage.DiagramOrder {
							stage.CaptureStage.DiagramOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(capture.Diagram)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.CaptureStage != nil {
						stage.CaptureStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.CaptureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "Library":
				if ev.IsTombstone {
					if stage.CaptureStage != nil {
						stage.CaptureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.CaptureStage.LibraryOrder {
							stage.CaptureStage.LibraryOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(capture.Library)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.CaptureStage != nil {
						stage.CaptureStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.CaptureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "LibraryShape":
				if ev.IsTombstone {
					if stage.CaptureStage != nil {
						stage.CaptureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.CaptureStage.LibraryShapeOrder {
							stage.CaptureStage.LibraryShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(capture.LibraryShape)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.CaptureStage != nil {
						stage.CaptureStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.CaptureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "Note":
				if ev.IsTombstone {
					if stage.CaptureStage != nil {
						stage.CaptureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.CaptureStage.NoteOrder {
							stage.CaptureStage.NoteOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(capture.Note)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.CaptureStage != nil {
						stage.CaptureStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.CaptureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "NoteConceptShape":
				if ev.IsTombstone {
					if stage.CaptureStage != nil {
						stage.CaptureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.CaptureStage.NoteConceptShapeOrder {
							stage.CaptureStage.NoteConceptShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(capture.NoteConceptShape)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.CaptureStage != nil {
						stage.CaptureStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.CaptureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "NoteDeliverableShape":
				if ev.IsTombstone {
					if stage.CaptureStage != nil {
						stage.CaptureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.CaptureStage.NoteDeliverableShapeOrder {
							stage.CaptureStage.NoteDeliverableShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(capture.NoteDeliverableShape)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.CaptureStage != nil {
						stage.CaptureStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.CaptureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "NoteShape":
				if ev.IsTombstone {
					if stage.CaptureStage != nil {
						stage.CaptureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.CaptureStage.NoteShapeOrder {
							stage.CaptureStage.NoteShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(capture.NoteShape)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.CaptureStage != nil {
						stage.CaptureStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.CaptureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "NoteStakeholderShape":
				if ev.IsTombstone {
					if stage.CaptureStage != nil {
						stage.CaptureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.CaptureStage.NoteStakeholderShapeOrder {
							stage.CaptureStage.NoteStakeholderShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(capture.NoteStakeholderShape)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.CaptureStage != nil {
						stage.CaptureStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.CaptureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "NoteTaskShape":
				if ev.IsTombstone {
					if stage.CaptureStage != nil {
						stage.CaptureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.CaptureStage.NoteTaskShapeOrder {
							stage.CaptureStage.NoteTaskShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(capture.NoteTaskShape)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.CaptureStage != nil {
						stage.CaptureStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.CaptureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "NoteViewShape":
				if ev.IsTombstone {
					if stage.CaptureStage != nil {
						stage.CaptureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.CaptureStage.NoteViewShapeOrder {
							stage.CaptureStage.NoteViewShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(capture.NoteViewShape)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.CaptureStage != nil {
						stage.CaptureStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.CaptureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "Requirement":
				if ev.IsTombstone {
					if stage.CaptureStage != nil {
						stage.CaptureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.CaptureStage.RequirementOrder {
							stage.CaptureStage.RequirementOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(capture.Requirement)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.CaptureStage != nil {
						stage.CaptureStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.CaptureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "RequirementConceptShape":
				if ev.IsTombstone {
					if stage.CaptureStage != nil {
						stage.CaptureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.CaptureStage.RequirementConceptShapeOrder {
							stage.CaptureStage.RequirementConceptShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(capture.RequirementConceptShape)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.CaptureStage != nil {
						stage.CaptureStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.CaptureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "RequirementConcernShape":
				if ev.IsTombstone {
					if stage.CaptureStage != nil {
						stage.CaptureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.CaptureStage.RequirementConcernShapeOrder {
							stage.CaptureStage.RequirementConcernShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(capture.RequirementConcernShape)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.CaptureStage != nil {
						stage.CaptureStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.CaptureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "RequirementShape":
				if ev.IsTombstone {
					if stage.CaptureStage != nil {
						stage.CaptureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.CaptureStage.RequirementShapeOrder {
							stage.CaptureStage.RequirementShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(capture.RequirementShape)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.CaptureStage != nil {
						stage.CaptureStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.CaptureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "RequirementViewShape":
				if ev.IsTombstone {
					if stage.CaptureStage != nil {
						stage.CaptureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.CaptureStage.RequirementViewShapeOrder {
							stage.CaptureStage.RequirementViewShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(capture.RequirementViewShape)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.CaptureStage != nil {
						stage.CaptureStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.CaptureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "Stakeholder":
				if ev.IsTombstone {
					if stage.CaptureStage != nil {
						stage.CaptureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.CaptureStage.StakeholderOrder {
							stage.CaptureStage.StakeholderOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(capture.Stakeholder)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.CaptureStage != nil {
						stage.CaptureStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.CaptureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "StakeholderCompositionShape":
				if ev.IsTombstone {
					if stage.CaptureStage != nil {
						stage.CaptureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.CaptureStage.StakeholderCompositionShapeOrder {
							stage.CaptureStage.StakeholderCompositionShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(capture.StakeholderCompositionShape)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.CaptureStage != nil {
						stage.CaptureStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.CaptureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "StakeholderConcernShape":
				if ev.IsTombstone {
					if stage.CaptureStage != nil {
						stage.CaptureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.CaptureStage.StakeholderConcernShapeOrder {
							stage.CaptureStage.StakeholderConcernShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(capture.StakeholderConcernShape)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.CaptureStage != nil {
						stage.CaptureStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.CaptureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "StakeholderShape":
				if ev.IsTombstone {
					if stage.CaptureStage != nil {
						stage.CaptureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.CaptureStage.StakeholderShapeOrder {
							stage.CaptureStage.StakeholderShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(capture.StakeholderShape)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.CaptureStage != nil {
						stage.CaptureStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.CaptureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "SupportLevel":
				if ev.IsTombstone {
					if stage.CaptureStage != nil {
						stage.CaptureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.CaptureStage.SupportLevelOrder {
							stage.CaptureStage.SupportLevelOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(capture.SupportLevel)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.CaptureStage != nil {
						stage.CaptureStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.CaptureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "Tool":
				if ev.IsTombstone {
					if stage.CaptureStage != nil {
						stage.CaptureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.CaptureStage.ToolOrder {
							stage.CaptureStage.ToolOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(capture.Tool)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.CaptureStage != nil {
						stage.CaptureStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.CaptureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "View":
				if ev.IsTombstone {
					if stage.CaptureStage != nil {
						stage.CaptureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.CaptureStage.ViewOrder {
							stage.CaptureStage.ViewOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(capture.View)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.CaptureStage != nil {
						stage.CaptureStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.CaptureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ViewConceptShape":
				if ev.IsTombstone {
					if stage.CaptureStage != nil {
						stage.CaptureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.CaptureStage.ViewConceptShapeOrder {
							stage.CaptureStage.ViewConceptShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(capture.ViewConceptShape)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.CaptureStage != nil {
						stage.CaptureStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.CaptureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ViewShape":
				if ev.IsTombstone {
					if stage.CaptureStage != nil {
						stage.CaptureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.CaptureStage.ViewShapeOrder {
							stage.CaptureStage.ViewShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(capture.ViewShape)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.CaptureStage != nil {
						stage.CaptureStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.CaptureStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			}
		case "models":
			switch ev.StructName {
			case "BookTargetBookShape":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.BookTargetBookShapeOrder {
							stage.BookTargetBookShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(BookTargetBookShape)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "BookTargetChapterShape":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.BookTargetChapterShapeOrder {
							stage.BookTargetChapterShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(BookTargetChapterShape)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "BookTargetImageShape":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.BookTargetImageShapeOrder {
							stage.BookTargetImageShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(BookTargetImageShape)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "BookTargetParagraphShape":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.BookTargetParagraphShapeOrder {
							stage.BookTargetParagraphShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(BookTargetParagraphShape)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CaptureConceptSet":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.CaptureConceptSetOrder {
							stage.CaptureConceptSetOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(CaptureConceptSet)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CaptureConceptSetShape":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.CaptureConceptSetShapeOrder {
							stage.CaptureConceptSetShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(CaptureConceptSetShape)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CaptureConceptShape":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.CaptureConceptShapeOrder {
							stage.CaptureConceptShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(CaptureConceptShape)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CaptureConcernShape":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.CaptureConcernShapeOrder {
							stage.CaptureConcernShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(CaptureConcernShape)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CaptureDeliverableShape":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.CaptureDeliverableShapeOrder {
							stage.CaptureDeliverableShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(CaptureDeliverableShape)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CaptureDiagramShape":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.CaptureDiagramShapeOrder {
							stage.CaptureDiagramShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(CaptureDiagramShape)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CaptureNoteShape":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.CaptureNoteShapeOrder {
							stage.CaptureNoteShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(CaptureNoteShape)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CaptureRequirementShape":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.CaptureRequirementShapeOrder {
							stage.CaptureRequirementShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(CaptureRequirementShape)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CaptureStakeholderShape":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.CaptureStakeholderShapeOrder {
							stage.CaptureStakeholderShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(CaptureStakeholderShape)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CaptureViewShape":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.CaptureViewShapeOrder {
							stage.CaptureViewShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(CaptureViewShape)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ContentCorrespondence":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.ContentCorrespondenceOrder {
							stage.ContentCorrespondenceOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(ContentCorrespondence)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ContentCorrespondenceShape":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.ContentCorrespondenceShapeOrder {
							stage.ContentCorrespondenceShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(ContentCorrespondenceShape)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "DiagramCorrespondence":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.DiagramCorrespondenceOrder {
							stage.DiagramCorrespondenceOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(DiagramCorrespondence)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "DiagramCorrespondenceShape":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.DiagramCorrespondenceShapeOrder {
							stage.DiagramCorrespondenceShapeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(DiagramCorrespondenceShape)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "DiagramMmp":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.DiagramMmpOrder {
							stage.DiagramMmpOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(DiagramMmp)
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
			}
		}
	}

	stagePreAllocated := func(localIdent string, expIdent string) bool {
		preObj, exists := identifierMap[expIdent]
		if !exists || preObj == nil {
			return false
		}
		switch preInst := preObj.(type) {
		case *book.Book:
			if stage.BookStage != nil {
				__gong__stageExportedInit(preInst, stage.BookStage, localIdent, expIdent, preserveOrder)
			}
		case *book.BookShape:
			if stage.BookStage != nil {
				__gong__stageExportedInit(preInst, stage.BookStage, localIdent, expIdent, preserveOrder)
			}
		case *book.Chapter:
			if stage.BookStage != nil {
				__gong__stageExportedInit(preInst, stage.BookStage, localIdent, expIdent, preserveOrder)
			}
		case *book.ChapterShape:
			if stage.BookStage != nil {
				__gong__stageExportedInit(preInst, stage.BookStage, localIdent, expIdent, preserveOrder)
			}
		case *book.DiagramBook:
			if stage.BookStage != nil {
				__gong__stageExportedInit(preInst, stage.BookStage, localIdent, expIdent, preserveOrder)
			}
		case *book.Image:
			if stage.BookStage != nil {
				__gong__stageExportedInit(preInst, stage.BookStage, localIdent, expIdent, preserveOrder)
			}
		case *book.ImageShape:
			if stage.BookStage != nil {
				__gong__stageExportedInit(preInst, stage.BookStage, localIdent, expIdent, preserveOrder)
			}
		case *book.Library:
			if stage.BookStage != nil {
				__gong__stageExportedInit(preInst, stage.BookStage, localIdent, expIdent, preserveOrder)
			}
		case *book.Paragraph:
			if stage.BookStage != nil {
				__gong__stageExportedInit(preInst, stage.BookStage, localIdent, expIdent, preserveOrder)
			}
		case *book.ParagraphShape:
			if stage.BookStage != nil {
				__gong__stageExportedInit(preInst, stage.BookStage, localIdent, expIdent, preserveOrder)
			}
		case *capture.AnalysisNeed:
			if stage.CaptureStage != nil {
				__gong__stageExportedInit(preInst, stage.CaptureStage, localIdent, expIdent, preserveOrder)
			}
		case *capture.Concept:
			if stage.CaptureStage != nil {
				__gong__stageExportedInit(preInst, stage.CaptureStage, localIdent, expIdent, preserveOrder)
			}
		case *capture.ConceptShape:
			if stage.CaptureStage != nil {
				__gong__stageExportedInit(preInst, stage.CaptureStage, localIdent, expIdent, preserveOrder)
			}
		case *capture.Concern:
			if stage.CaptureStage != nil {
				__gong__stageExportedInit(preInst, stage.CaptureStage, localIdent, expIdent, preserveOrder)
			}
		case *capture.ConcernCompositionShape:
			if stage.CaptureStage != nil {
				__gong__stageExportedInit(preInst, stage.CaptureStage, localIdent, expIdent, preserveOrder)
			}
		case *capture.ConcernInputShape:
			if stage.CaptureStage != nil {
				__gong__stageExportedInit(preInst, stage.CaptureStage, localIdent, expIdent, preserveOrder)
			}
		case *capture.ConcernOutputShape:
			if stage.CaptureStage != nil {
				__gong__stageExportedInit(preInst, stage.CaptureStage, localIdent, expIdent, preserveOrder)
			}
		case *capture.ConcernShape:
			if stage.CaptureStage != nil {
				__gong__stageExportedInit(preInst, stage.CaptureStage, localIdent, expIdent, preserveOrder)
			}
		case *capture.ControlPointShape:
			if stage.CaptureStage != nil {
				__gong__stageExportedInit(preInst, stage.CaptureStage, localIdent, expIdent, preserveOrder)
			}
		case *capture.Deliverable:
			if stage.CaptureStage != nil {
				__gong__stageExportedInit(preInst, stage.CaptureStage, localIdent, expIdent, preserveOrder)
			}
		case *capture.DeliverableCompositionShape:
			if stage.CaptureStage != nil {
				__gong__stageExportedInit(preInst, stage.CaptureStage, localIdent, expIdent, preserveOrder)
			}
		case *capture.DeliverableConceptShape:
			if stage.CaptureStage != nil {
				__gong__stageExportedInit(preInst, stage.CaptureStage, localIdent, expIdent, preserveOrder)
			}
		case *capture.DeliverableShape:
			if stage.CaptureStage != nil {
				__gong__stageExportedInit(preInst, stage.CaptureStage, localIdent, expIdent, preserveOrder)
			}
		case *capture.DeliverableViewShape:
			if stage.CaptureStage != nil {
				__gong__stageExportedInit(preInst, stage.CaptureStage, localIdent, expIdent, preserveOrder)
			}
		case *capture.Diagram:
			if stage.CaptureStage != nil {
				__gong__stageExportedInit(preInst, stage.CaptureStage, localIdent, expIdent, preserveOrder)
			}
		case *capture.Library:
			if stage.CaptureStage != nil {
				__gong__stageExportedInit(preInst, stage.CaptureStage, localIdent, expIdent, preserveOrder)
			}
		case *capture.LibraryShape:
			if stage.CaptureStage != nil {
				__gong__stageExportedInit(preInst, stage.CaptureStage, localIdent, expIdent, preserveOrder)
			}
		case *capture.Note:
			if stage.CaptureStage != nil {
				__gong__stageExportedInit(preInst, stage.CaptureStage, localIdent, expIdent, preserveOrder)
			}
		case *capture.NoteConceptShape:
			if stage.CaptureStage != nil {
				__gong__stageExportedInit(preInst, stage.CaptureStage, localIdent, expIdent, preserveOrder)
			}
		case *capture.NoteDeliverableShape:
			if stage.CaptureStage != nil {
				__gong__stageExportedInit(preInst, stage.CaptureStage, localIdent, expIdent, preserveOrder)
			}
		case *capture.NoteShape:
			if stage.CaptureStage != nil {
				__gong__stageExportedInit(preInst, stage.CaptureStage, localIdent, expIdent, preserveOrder)
			}
		case *capture.NoteStakeholderShape:
			if stage.CaptureStage != nil {
				__gong__stageExportedInit(preInst, stage.CaptureStage, localIdent, expIdent, preserveOrder)
			}
		case *capture.NoteTaskShape:
			if stage.CaptureStage != nil {
				__gong__stageExportedInit(preInst, stage.CaptureStage, localIdent, expIdent, preserveOrder)
			}
		case *capture.NoteViewShape:
			if stage.CaptureStage != nil {
				__gong__stageExportedInit(preInst, stage.CaptureStage, localIdent, expIdent, preserveOrder)
			}
		case *capture.Requirement:
			if stage.CaptureStage != nil {
				__gong__stageExportedInit(preInst, stage.CaptureStage, localIdent, expIdent, preserveOrder)
			}
		case *capture.RequirementConceptShape:
			if stage.CaptureStage != nil {
				__gong__stageExportedInit(preInst, stage.CaptureStage, localIdent, expIdent, preserveOrder)
			}
		case *capture.RequirementConcernShape:
			if stage.CaptureStage != nil {
				__gong__stageExportedInit(preInst, stage.CaptureStage, localIdent, expIdent, preserveOrder)
			}
		case *capture.RequirementShape:
			if stage.CaptureStage != nil {
				__gong__stageExportedInit(preInst, stage.CaptureStage, localIdent, expIdent, preserveOrder)
			}
		case *capture.RequirementViewShape:
			if stage.CaptureStage != nil {
				__gong__stageExportedInit(preInst, stage.CaptureStage, localIdent, expIdent, preserveOrder)
			}
		case *capture.Stakeholder:
			if stage.CaptureStage != nil {
				__gong__stageExportedInit(preInst, stage.CaptureStage, localIdent, expIdent, preserveOrder)
			}
		case *capture.StakeholderCompositionShape:
			if stage.CaptureStage != nil {
				__gong__stageExportedInit(preInst, stage.CaptureStage, localIdent, expIdent, preserveOrder)
			}
		case *capture.StakeholderConcernShape:
			if stage.CaptureStage != nil {
				__gong__stageExportedInit(preInst, stage.CaptureStage, localIdent, expIdent, preserveOrder)
			}
		case *capture.StakeholderShape:
			if stage.CaptureStage != nil {
				__gong__stageExportedInit(preInst, stage.CaptureStage, localIdent, expIdent, preserveOrder)
			}
		case *capture.SupportLevel:
			if stage.CaptureStage != nil {
				__gong__stageExportedInit(preInst, stage.CaptureStage, localIdent, expIdent, preserveOrder)
			}
		case *capture.Tool:
			if stage.CaptureStage != nil {
				__gong__stageExportedInit(preInst, stage.CaptureStage, localIdent, expIdent, preserveOrder)
			}
		case *capture.View:
			if stage.CaptureStage != nil {
				__gong__stageExportedInit(preInst, stage.CaptureStage, localIdent, expIdent, preserveOrder)
			}
		case *capture.ViewConceptShape:
			if stage.CaptureStage != nil {
				__gong__stageExportedInit(preInst, stage.CaptureStage, localIdent, expIdent, preserveOrder)
			}
		case *capture.ViewShape:
			if stage.CaptureStage != nil {
				__gong__stageExportedInit(preInst, stage.CaptureStage, localIdent, expIdent, preserveOrder)
			}
		case *BookTargetBookShape:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *BookTargetChapterShape:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *BookTargetImageShape:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *BookTargetParagraphShape:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *CaptureConceptSet:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *CaptureConceptSetShape:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *CaptureConceptShape:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *CaptureConcernShape:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *CaptureDeliverableShape:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *CaptureDiagramShape:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *CaptureNoteShape:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *CaptureRequirementShape:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *CaptureStakeholderShape:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *CaptureViewShape:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *ContentCorrespondence:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *ContentCorrespondenceShape:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *DiagramCorrespondence:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *DiagramCorrespondenceShape:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *DiagramMmp:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *Library:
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
					} else if pkgAlias == "" || pkgAlias == "models" || pkgAlias == "mmp" || len(inFile.Imports) == 0 {
						pkgAlias = "models"
					}

					switch pkgAlias {
			case "book":
				switch typeName {
				case "Book":
					identifierMap[ident.Name] = __gong__stageSetInit(new(book.Book), stage.BookStage, ident.Name, instanceName, preserveOrder)
				case "BookShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(book.BookShape), stage.BookStage, ident.Name, instanceName, preserveOrder)
				case "Chapter":
					identifierMap[ident.Name] = __gong__stageSetInit(new(book.Chapter), stage.BookStage, ident.Name, instanceName, preserveOrder)
				case "ChapterShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(book.ChapterShape), stage.BookStage, ident.Name, instanceName, preserveOrder)
				case "DiagramBook":
					identifierMap[ident.Name] = __gong__stageSetInit(new(book.DiagramBook), stage.BookStage, ident.Name, instanceName, preserveOrder)
				case "Image":
					identifierMap[ident.Name] = __gong__stageSetInit(new(book.Image), stage.BookStage, ident.Name, instanceName, preserveOrder)
				case "ImageShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(book.ImageShape), stage.BookStage, ident.Name, instanceName, preserveOrder)
				case "Library":
					identifierMap[ident.Name] = __gong__stageSetInit(new(book.Library), stage.BookStage, ident.Name, instanceName, preserveOrder)
				case "Paragraph":
					identifierMap[ident.Name] = __gong__stageSetInit(new(book.Paragraph), stage.BookStage, ident.Name, instanceName, preserveOrder)
				case "ParagraphShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(book.ParagraphShape), stage.BookStage, ident.Name, instanceName, preserveOrder)
				}
			case "capture":
				switch typeName {
				case "AnalysisNeed":
					identifierMap[ident.Name] = __gong__stageSetInit(new(capture.AnalysisNeed), stage.CaptureStage, ident.Name, instanceName, preserveOrder)
				case "Concept":
					identifierMap[ident.Name] = __gong__stageSetInit(new(capture.Concept), stage.CaptureStage, ident.Name, instanceName, preserveOrder)
				case "ConceptShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(capture.ConceptShape), stage.CaptureStage, ident.Name, instanceName, preserveOrder)
				case "Concern":
					identifierMap[ident.Name] = __gong__stageSetInit(new(capture.Concern), stage.CaptureStage, ident.Name, instanceName, preserveOrder)
				case "ConcernCompositionShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(capture.ConcernCompositionShape), stage.CaptureStage, ident.Name, instanceName, preserveOrder)
				case "ConcernInputShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(capture.ConcernInputShape), stage.CaptureStage, ident.Name, instanceName, preserveOrder)
				case "ConcernOutputShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(capture.ConcernOutputShape), stage.CaptureStage, ident.Name, instanceName, preserveOrder)
				case "ConcernShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(capture.ConcernShape), stage.CaptureStage, ident.Name, instanceName, preserveOrder)
				case "ControlPointShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(capture.ControlPointShape), stage.CaptureStage, ident.Name, instanceName, preserveOrder)
				case "Deliverable":
					identifierMap[ident.Name] = __gong__stageSetInit(new(capture.Deliverable), stage.CaptureStage, ident.Name, instanceName, preserveOrder)
				case "DeliverableCompositionShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(capture.DeliverableCompositionShape), stage.CaptureStage, ident.Name, instanceName, preserveOrder)
				case "DeliverableConceptShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(capture.DeliverableConceptShape), stage.CaptureStage, ident.Name, instanceName, preserveOrder)
				case "DeliverableShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(capture.DeliverableShape), stage.CaptureStage, ident.Name, instanceName, preserveOrder)
				case "DeliverableViewShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(capture.DeliverableViewShape), stage.CaptureStage, ident.Name, instanceName, preserveOrder)
				case "Diagram":
					identifierMap[ident.Name] = __gong__stageSetInit(new(capture.Diagram), stage.CaptureStage, ident.Name, instanceName, preserveOrder)
				case "Library":
					identifierMap[ident.Name] = __gong__stageSetInit(new(capture.Library), stage.CaptureStage, ident.Name, instanceName, preserveOrder)
				case "LibraryShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(capture.LibraryShape), stage.CaptureStage, ident.Name, instanceName, preserveOrder)
				case "Note":
					identifierMap[ident.Name] = __gong__stageSetInit(new(capture.Note), stage.CaptureStage, ident.Name, instanceName, preserveOrder)
				case "NoteConceptShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(capture.NoteConceptShape), stage.CaptureStage, ident.Name, instanceName, preserveOrder)
				case "NoteDeliverableShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(capture.NoteDeliverableShape), stage.CaptureStage, ident.Name, instanceName, preserveOrder)
				case "NoteShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(capture.NoteShape), stage.CaptureStage, ident.Name, instanceName, preserveOrder)
				case "NoteStakeholderShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(capture.NoteStakeholderShape), stage.CaptureStage, ident.Name, instanceName, preserveOrder)
				case "NoteTaskShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(capture.NoteTaskShape), stage.CaptureStage, ident.Name, instanceName, preserveOrder)
				case "NoteViewShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(capture.NoteViewShape), stage.CaptureStage, ident.Name, instanceName, preserveOrder)
				case "Requirement":
					identifierMap[ident.Name] = __gong__stageSetInit(new(capture.Requirement), stage.CaptureStage, ident.Name, instanceName, preserveOrder)
				case "RequirementConceptShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(capture.RequirementConceptShape), stage.CaptureStage, ident.Name, instanceName, preserveOrder)
				case "RequirementConcernShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(capture.RequirementConcernShape), stage.CaptureStage, ident.Name, instanceName, preserveOrder)
				case "RequirementShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(capture.RequirementShape), stage.CaptureStage, ident.Name, instanceName, preserveOrder)
				case "RequirementViewShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(capture.RequirementViewShape), stage.CaptureStage, ident.Name, instanceName, preserveOrder)
				case "Stakeholder":
					identifierMap[ident.Name] = __gong__stageSetInit(new(capture.Stakeholder), stage.CaptureStage, ident.Name, instanceName, preserveOrder)
				case "StakeholderCompositionShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(capture.StakeholderCompositionShape), stage.CaptureStage, ident.Name, instanceName, preserveOrder)
				case "StakeholderConcernShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(capture.StakeholderConcernShape), stage.CaptureStage, ident.Name, instanceName, preserveOrder)
				case "StakeholderShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(capture.StakeholderShape), stage.CaptureStage, ident.Name, instanceName, preserveOrder)
				case "SupportLevel":
					identifierMap[ident.Name] = __gong__stageSetInit(new(capture.SupportLevel), stage.CaptureStage, ident.Name, instanceName, preserveOrder)
				case "Tool":
					identifierMap[ident.Name] = __gong__stageSetInit(new(capture.Tool), stage.CaptureStage, ident.Name, instanceName, preserveOrder)
				case "View":
					identifierMap[ident.Name] = __gong__stageSetInit(new(capture.View), stage.CaptureStage, ident.Name, instanceName, preserveOrder)
				case "ViewConceptShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(capture.ViewConceptShape), stage.CaptureStage, ident.Name, instanceName, preserveOrder)
				case "ViewShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(capture.ViewShape), stage.CaptureStage, ident.Name, instanceName, preserveOrder)
				}
			case "models":
				switch typeName {
				case "BookTargetBookShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(BookTargetBookShape), stage, ident.Name, instanceName, preserveOrder)
				case "BookTargetChapterShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(BookTargetChapterShape), stage, ident.Name, instanceName, preserveOrder)
				case "BookTargetImageShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(BookTargetImageShape), stage, ident.Name, instanceName, preserveOrder)
				case "BookTargetParagraphShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(BookTargetParagraphShape), stage, ident.Name, instanceName, preserveOrder)
				case "CaptureConceptSet":
					identifierMap[ident.Name] = __gong__stageSetInit(new(CaptureConceptSet), stage, ident.Name, instanceName, preserveOrder)
				case "CaptureConceptSetShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(CaptureConceptSetShape), stage, ident.Name, instanceName, preserveOrder)
				case "CaptureConceptShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(CaptureConceptShape), stage, ident.Name, instanceName, preserveOrder)
				case "CaptureConcernShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(CaptureConcernShape), stage, ident.Name, instanceName, preserveOrder)
				case "CaptureDeliverableShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(CaptureDeliverableShape), stage, ident.Name, instanceName, preserveOrder)
				case "CaptureDiagramShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(CaptureDiagramShape), stage, ident.Name, instanceName, preserveOrder)
				case "CaptureNoteShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(CaptureNoteShape), stage, ident.Name, instanceName, preserveOrder)
				case "CaptureRequirementShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(CaptureRequirementShape), stage, ident.Name, instanceName, preserveOrder)
				case "CaptureStakeholderShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(CaptureStakeholderShape), stage, ident.Name, instanceName, preserveOrder)
				case "CaptureViewShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(CaptureViewShape), stage, ident.Name, instanceName, preserveOrder)
				case "ContentCorrespondence":
					identifierMap[ident.Name] = __gong__stageSetInit(new(ContentCorrespondence), stage, ident.Name, instanceName, preserveOrder)
				case "ContentCorrespondenceShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(ContentCorrespondenceShape), stage, ident.Name, instanceName, preserveOrder)
				case "DiagramCorrespondence":
					identifierMap[ident.Name] = __gong__stageSetInit(new(DiagramCorrespondence), stage, ident.Name, instanceName, preserveOrder)
				case "DiagramCorrespondenceShape":
					identifierMap[ident.Name] = __gong__stageSetInit(new(DiagramCorrespondenceShape), stage, ident.Name, instanceName, preserveOrder)
				case "DiagramMmp":
					identifierMap[ident.Name] = __gong__stageSetInit(new(DiagramMmp), stage, ident.Name, instanceName, preserveOrder)
				case "Library":
					identifierMap[ident.Name] = __gong__stageSetInit(new(Library), stage, ident.Name, instanceName, preserveOrder)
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
				case *book.Book:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Subtitle":
						inst.Subtitle = GongExtractString(rhs)
					case "Authors":
						inst.Authors = GongExtractString(rhs)
					case "VersionInfo":
						inst.VersionInfo = GongExtractString(rhs)
					case "Introduction":
						inst.Introduction = GongExtractString(rhs)
					case "LogoSVG":
						inst.LogoSVG = GongExtractString(rhs)
					case "Chapters":
						__gong__assignSliceOfPointers(&inst.Chapters, rhs, identifierMap)
					case "IF_to_sources":
						GongUnmarshallSliceOfInterfaces(&inst.IF_to_sources, rhs, identifierMap)
					case "IsChaptersNodeExpanded":
						inst.IsChaptersNodeExpanded = GongExtractBool(rhs)
					case "ChaptersWhoseNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.ChaptersWhoseNodeIsExpanded, rhs, identifierMap)
					case "ComputedPrefix":
						inst.ComputedPrefix = GongExtractString(rhs)
					case "IsExpanded":
						inst.IsExpanded = GongExtractBool(rhs)
					case "LayoutDirection":
						GongUnmarshallEnum(&inst.LayoutDirection, rhs)
					}
				case *book.BookShape:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Book":
						__gong__assignPointer(&inst.Book, rhs, identifierMap)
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
				case *book.Chapter:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "PrefixCode":
						inst.PrefixCode = GongExtractString(rhs)
					case "Summary":
						inst.Summary = GongExtractString(rhs)
					case "Paragraphs":
						__gong__assignSliceOfPointers(&inst.Paragraphs, rhs, identifierMap)
					case "Images":
						__gong__assignSliceOfPointers(&inst.Images, rhs, identifierMap)
					case "SubChapters":
						__gong__assignSliceOfPointers(&inst.SubChapters, rhs, identifierMap)
					case "IF_to_sources":
						GongUnmarshallSliceOfInterfaces(&inst.IF_to_sources, rhs, identifierMap)
					case "IsParagraphsNodeExpanded":
						inst.IsParagraphsNodeExpanded = GongExtractBool(rhs)
					case "IsImagesNodeExpanded":
						inst.IsImagesNodeExpanded = GongExtractBool(rhs)
					case "IsSubChaptersNodeExpanded":
						inst.IsSubChaptersNodeExpanded = GongExtractBool(rhs)
					case "ComputedPrefix":
						inst.ComputedPrefix = GongExtractString(rhs)
					case "IsExpanded":
						inst.IsExpanded = GongExtractBool(rhs)
					case "LayoutDirection":
						GongUnmarshallEnum(&inst.LayoutDirection, rhs)
					}
				case *book.ChapterShape:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Chapter":
						__gong__assignPointer(&inst.Chapter, rhs, identifierMap)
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
				case *book.DiagramBook:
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
					case "Books":
						__gong__assignSliceOfPointers(&inst.Books, rhs, identifierMap)
					case "Book_Shapes":
						__gong__assignSliceOfPointers(&inst.Book_Shapes, rhs, identifierMap)
					case "Chapters":
						__gong__assignSliceOfPointers(&inst.Chapters, rhs, identifierMap)
					case "Chapter_Shapes":
						__gong__assignSliceOfPointers(&inst.Chapter_Shapes, rhs, identifierMap)
					case "Paragraphs":
						__gong__assignSliceOfPointers(&inst.Paragraphs, rhs, identifierMap)
					case "Paragraph_Shapes":
						__gong__assignSliceOfPointers(&inst.Paragraph_Shapes, rhs, identifierMap)
					case "Images":
						__gong__assignSliceOfPointers(&inst.Images, rhs, identifierMap)
					case "Image_Shapes":
						__gong__assignSliceOfPointers(&inst.Image_Shapes, rhs, identifierMap)
					case "IsBooksNodeExpanded":
						inst.IsBooksNodeExpanded = GongExtractBool(rhs)
					case "IsChaptersNodeExpanded":
						inst.IsChaptersNodeExpanded = GongExtractBool(rhs)
					case "IsParagraphsNodeExpanded":
						inst.IsParagraphsNodeExpanded = GongExtractBool(rhs)
					case "IsImagesNodeExpanded":
						inst.IsImagesNodeExpanded = GongExtractBool(rhs)
					}
				case *book.Image:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Caption":
						inst.Caption = GongExtractString(rhs)
					case "Format":
						GongUnmarshallEnum(&inst.Format, rhs)
					case "SvgContent":
						inst.SvgContent = GongExtractString(rhs)
					case "Base64Content":
						inst.Base64Content = GongExtractString(rhs)
					case "IF_to_sources":
						GongUnmarshallSliceOfInterfaces(&inst.IF_to_sources, rhs, identifierMap)
					case "ComputedPrefix":
						inst.ComputedPrefix = GongExtractString(rhs)
					case "IsExpanded":
						inst.IsExpanded = GongExtractBool(rhs)
					}
				case *book.ImageShape:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Image":
						__gong__assignPointer(&inst.Image, rhs, identifierMap)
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
				case *book.Library:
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
					case "Books":
						__gong__assignSliceOfPointers(&inst.Books, rhs, identifierMap)
					case "Images":
						__gong__assignSliceOfPointers(&inst.Images, rhs, identifierMap)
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
					case "IsBooksNodeExpanded":
						inst.IsBooksNodeExpanded = GongExtractBool(rhs)
					case "BooksWhoseNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.BooksWhoseNodeIsExpanded, rhs, identifierMap)
					case "IsImagesNodeExpanded":
						inst.IsImagesNodeExpanded = GongExtractBool(rhs)
					case "ImagesWhoseNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.ImagesWhoseNodeIsExpanded, rhs, identifierMap)
					case "IsDiagramsNodeExpanded":
						inst.IsDiagramsNodeExpanded = GongExtractBool(rhs)
					case "DiagramsWhoseNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.DiagramsWhoseNodeIsExpanded, rhs, identifierMap)
					}
				case *book.Paragraph:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "IsShowNameInMarkdown":
						inst.IsShowNameInMarkdown = GongExtractBool(rhs)
					case "Style":
						GongUnmarshallEnum(&inst.Style, rhs)
					case "MarkdownText":
						inst.MarkdownText = GongExtractString(rhs)
					case "Images":
						__gong__assignSliceOfPointers(&inst.Images, rhs, identifierMap)
					case "IF_to_sources":
						GongUnmarshallSliceOfInterfaces(&inst.IF_to_sources, rhs, identifierMap)
					case "IsImagesNodeExpanded":
						inst.IsImagesNodeExpanded = GongExtractBool(rhs)
					case "ComputedPrefix":
						inst.ComputedPrefix = GongExtractString(rhs)
					case "IsExpanded":
						inst.IsExpanded = GongExtractBool(rhs)
					case "LayoutDirection":
						GongUnmarshallEnum(&inst.LayoutDirection, rhs)
					}
				case *book.ParagraphShape:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Paragraph":
						__gong__assignPointer(&inst.Paragraph, rhs, identifierMap)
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
				case *capture.AnalysisNeed:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "ComputedPrefix":
						inst.ComputedPrefix = GongExtractString(rhs)
					case "IsExpanded":
						inst.IsExpanded = GongExtractBool(rhs)
					case "IF_to_book_correspondences":
						GongUnmarshallSliceOfInterfaces(&inst.IF_to_book_correspondences, rhs, identifierMap)
					}
				case *capture.Concept:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "ComputedPrefix":
						inst.ComputedPrefix = GongExtractString(rhs)
					case "IsExpanded":
						inst.IsExpanded = GongExtractBool(rhs)
					case "Tools":
						__gong__assignSliceOfPointers(&inst.Tools, rhs, identifierMap)
					case "IF_to_book_correspondences":
						GongUnmarshallSliceOfInterfaces(&inst.IF_to_book_correspondences, rhs, identifierMap)
					}
				case *capture.ConceptShape:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Concept":
						__gong__assignPointer(&inst.Concept, rhs, identifierMap)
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
				case *capture.Concern:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "IDAirbus":
						inst.IDAirbus = GongExtractString(rhs)
					case "Priority":
						GongUnmarshallEnum(&inst.Priority, rhs)
					case "ComputedPrefix":
						inst.ComputedPrefix = GongExtractString(rhs)
					case "IsExpanded":
						inst.IsExpanded = GongExtractBool(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "SubConcerns":
						__gong__assignSliceOfPointers(&inst.SubConcerns, rhs, identifierMap)
					case "Inputs":
						__gong__assignSliceOfPointers(&inst.Inputs, rhs, identifierMap)
					case "IsInputsNodeExpanded":
						inst.IsInputsNodeExpanded = GongExtractBool(rhs)
					case "Outputs":
						__gong__assignSliceOfPointers(&inst.Outputs, rhs, identifierMap)
					case "IsOutputsNodeExpanded":
						inst.IsOutputsNodeExpanded = GongExtractBool(rhs)
					case "IsWithCompletion":
						inst.IsWithCompletion = GongExtractBool(rhs)
					case "Completion":
						GongUnmarshallEnum(&inst.Completion, rhs)
					case "IF_to_book_correspondences":
						GongUnmarshallSliceOfInterfaces(&inst.IF_to_book_correspondences, rhs, identifierMap)
					}
				case *capture.ConcernCompositionShape:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Concern":
						__gong__assignPointer(&inst.Concern, rhs, identifierMap)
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
				case *capture.ConcernInputShape:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Deliverable":
						__gong__assignPointer(&inst.Deliverable, rhs, identifierMap)
					case "Concern":
						__gong__assignPointer(&inst.Concern, rhs, identifierMap)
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
				case *capture.ConcernOutputShape:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Concern":
						__gong__assignPointer(&inst.Concern, rhs, identifierMap)
					case "Deliverable":
						__gong__assignPointer(&inst.Deliverable, rhs, identifierMap)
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
				case *capture.ConcernShape:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Concern":
						__gong__assignPointer(&inst.Concern, rhs, identifierMap)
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
				case *capture.ControlPointShape:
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
				case *capture.Deliverable:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "ComputedPrefix":
						inst.ComputedPrefix = GongExtractString(rhs)
					case "IsExpanded":
						inst.IsExpanded = GongExtractBool(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "SubDeliverables":
						__gong__assignSliceOfPointers(&inst.SubDeliverables, rhs, identifierMap)
					case "IsProducersNodeExpanded":
						inst.IsProducersNodeExpanded = GongExtractBool(rhs)
					case "IsConsumersNodeExpanded":
						inst.IsConsumersNodeExpanded = GongExtractBool(rhs)
					case "Views":
						__gong__assignSliceOfPointers(&inst.Views, rhs, identifierMap)
					case "Concepts":
						__gong__assignSliceOfPointers(&inst.Concepts, rhs, identifierMap)
					case "IF_to_book_correspondences":
						GongUnmarshallSliceOfInterfaces(&inst.IF_to_book_correspondences, rhs, identifierMap)
					}
				case *capture.DeliverableCompositionShape:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Deliverable":
						__gong__assignPointer(&inst.Deliverable, rhs, identifierMap)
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
				case *capture.DeliverableConceptShape:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Deliverable":
						__gong__assignPointer(&inst.Deliverable, rhs, identifierMap)
					case "Concept":
						__gong__assignPointer(&inst.Concept, rhs, identifierMap)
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
				case *capture.DeliverableShape:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Deliverable":
						__gong__assignPointer(&inst.Deliverable, rhs, identifierMap)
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
				case *capture.DeliverableViewShape:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Deliverable":
						__gong__assignPointer(&inst.Deliverable, rhs, identifierMap)
					case "View":
						__gong__assignPointer(&inst.View, rhs, identifierMap)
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
				case *capture.Diagram:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "ComputedPrefix":
						inst.ComputedPrefix = GongExtractString(rhs)
					case "IsExpanded":
						inst.IsExpanded = GongExtractBool(rhs)
					case "IsChecked":
						inst.IsChecked = GongExtractBool(rhs)
					case "IsEditable_":
						inst.IsEditable_ = GongExtractBool(rhs)
					case "IsShowPivotCorrespondences":
						inst.IsShowPivotCorrespondences = GongExtractBool(rhs)
					case "ShowPrefix":
						inst.ShowPrefix = GongExtractBool(rhs)
					case "IF_to_book_correspondences":
						GongUnmarshallSliceOfInterfaces(&inst.IF_to_book_correspondences, rhs, identifierMap)
					case "DefaultBoxWidth":
						inst.DefaultBoxWidth = GongExtractFloat(rhs)
					case "DefaultBoxHeigth":
						inst.DefaultBoxHeigth = GongExtractFloat(rhs)
					case "Width":
						inst.Width = GongExtractFloat(rhs)
					case "Height":
						inst.Height = GongExtractFloat(rhs)
					case "ConcernsWhoseRequirementsNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.ConcernsWhoseRequirementsNodeIsExpanded, rhs, identifierMap)
					case "IsRequirementsNodeExpanded":
						inst.IsRequirementsNodeExpanded = GongExtractBool(rhs)
					case "IsViewsNodeExpanded":
						inst.IsViewsNodeExpanded = GongExtractBool(rhs)
					case "IsConceptsNodeExpanded":
						inst.IsConceptsNodeExpanded = GongExtractBool(rhs)
					case "Deliverable_Shapes":
						__gong__assignSliceOfPointers(&inst.Deliverable_Shapes, rhs, identifierMap)
					case "DeliverablesWhoseNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.DeliverablesWhoseNodeIsExpanded, rhs, identifierMap)
					case "DeliverablesWhoseViewsNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.DeliverablesWhoseViewsNodeIsExpanded, rhs, identifierMap)
					case "DeliverablesWhoseConceptsNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.DeliverablesWhoseConceptsNodeIsExpanded, rhs, identifierMap)
					case "IsPBSNodeExpanded":
						inst.IsPBSNodeExpanded = GongExtractBool(rhs)
					case "DeliverableComposition_Shapes":
						__gong__assignSliceOfPointers(&inst.DeliverableComposition_Shapes, rhs, identifierMap)
					case "IsConcernsNodeExpanded":
						inst.IsConcernsNodeExpanded = GongExtractBool(rhs)
					case "Concern_Shapes":
						__gong__assignSliceOfPointers(&inst.Concern_Shapes, rhs, identifierMap)
					case "ConcernsWhoseNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.ConcernsWhoseNodeIsExpanded, rhs, identifierMap)
					case "ConcernsWhoseInputNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.ConcernsWhoseInputNodeIsExpanded, rhs, identifierMap)
					case "ConcernsWhoseStakeholderNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.ConcernsWhoseStakeholderNodeIsExpanded, rhs, identifierMap)
					case "ConcernssWhoseOutputNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.ConcernssWhoseOutputNodeIsExpanded, rhs, identifierMap)
					case "ConcernComposition_Shapes":
						__gong__assignSliceOfPointers(&inst.ConcernComposition_Shapes, rhs, identifierMap)
					case "ConcernInputShapes":
						__gong__assignSliceOfPointers(&inst.ConcernInputShapes, rhs, identifierMap)
					case "ConcernOutputShapes":
						__gong__assignSliceOfPointers(&inst.ConcernOutputShapes, rhs, identifierMap)
					case "Note_Shapes":
						__gong__assignSliceOfPointers(&inst.Note_Shapes, rhs, identifierMap)
					case "NotesWhoseNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.NotesWhoseNodeIsExpanded, rhs, identifierMap)
					case "IsNotesNodeExpanded":
						inst.IsNotesNodeExpanded = GongExtractBool(rhs)
					case "NoteDeliverableShapes":
						__gong__assignSliceOfPointers(&inst.NoteDeliverableShapes, rhs, identifierMap)
					case "NoteTaskShapes":
						__gong__assignSliceOfPointers(&inst.NoteTaskShapes, rhs, identifierMap)
					case "NoteResourceShapes":
						__gong__assignSliceOfPointers(&inst.NoteResourceShapes, rhs, identifierMap)
					case "NoteViewShapes":
						__gong__assignSliceOfPointers(&inst.NoteViewShapes, rhs, identifierMap)
					case "NoteConceptShapes":
						__gong__assignSliceOfPointers(&inst.NoteConceptShapes, rhs, identifierMap)
					case "Stakeholder_Shapes":
						__gong__assignSliceOfPointers(&inst.Stakeholder_Shapes, rhs, identifierMap)
					case "ResourcesWhoseNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.ResourcesWhoseNodeIsExpanded, rhs, identifierMap)
					case "IsStakeholdersNodeExpanded":
						inst.IsStakeholdersNodeExpanded = GongExtractBool(rhs)
					case "ResourceComposition_Shapes":
						__gong__assignSliceOfPointers(&inst.ResourceComposition_Shapes, rhs, identifierMap)
					case "StakeholderConcernShapes":
						__gong__assignSliceOfPointers(&inst.StakeholderConcernShapes, rhs, identifierMap)
					case "Requirement_Shapes":
						__gong__assignSliceOfPointers(&inst.Requirement_Shapes, rhs, identifierMap)
					case "RequirementsWhoseNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.RequirementsWhoseNodeIsExpanded, rhs, identifierMap)
					case "RequirementsWhoseConcernsNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.RequirementsWhoseConcernsNodeIsExpanded, rhs, identifierMap)
					case "RequirementsWhoseViewsNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.RequirementsWhoseViewsNodeIsExpanded, rhs, identifierMap)
					case "RequirementsWhoseConceptsNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.RequirementsWhoseConceptsNodeIsExpanded, rhs, identifierMap)
					case "RequirementConcernShapes":
						__gong__assignSliceOfPointers(&inst.RequirementConcernShapes, rhs, identifierMap)
					case "RequirementViewShapes":
						__gong__assignSliceOfPointers(&inst.RequirementViewShapes, rhs, identifierMap)
					case "RequirementConceptShapes":
						__gong__assignSliceOfPointers(&inst.RequirementConceptShapes, rhs, identifierMap)
					case "View_Shapes":
						__gong__assignSliceOfPointers(&inst.View_Shapes, rhs, identifierMap)
					case "ViewsWhoseNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.ViewsWhoseNodeIsExpanded, rhs, identifierMap)
					case "ViewsWhoseDeliverablesNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.ViewsWhoseDeliverablesNodeIsExpanded, rhs, identifierMap)
					case "ViewsWhoseConceptsNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.ViewsWhoseConceptsNodeIsExpanded, rhs, identifierMap)
					case "ViewsWhoseRequirementsNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.ViewsWhoseRequirementsNodeIsExpanded, rhs, identifierMap)
					case "ViewsWhoseNotesNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.ViewsWhoseNotesNodeIsExpanded, rhs, identifierMap)
					case "DeliverableViewShapes":
						__gong__assignSliceOfPointers(&inst.DeliverableViewShapes, rhs, identifierMap)
					case "ViewConceptShapes":
						__gong__assignSliceOfPointers(&inst.ViewConceptShapes, rhs, identifierMap)
					case "Concept_Shapes":
						__gong__assignSliceOfPointers(&inst.Concept_Shapes, rhs, identifierMap)
					case "ConceptsWhoseNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.ConceptsWhoseNodeIsExpanded, rhs, identifierMap)
					case "ConceptsWhoseViewsNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.ConceptsWhoseViewsNodeIsExpanded, rhs, identifierMap)
					case "ConceptsWhoseDeliverablesNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.ConceptsWhoseDeliverablesNodeIsExpanded, rhs, identifierMap)
					case "ConceptsWhoseRequirementsNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.ConceptsWhoseRequirementsNodeIsExpanded, rhs, identifierMap)
					case "ConceptsWhoseNotesNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.ConceptsWhoseNotesNodeIsExpanded, rhs, identifierMap)
					case "DeliverableConceptShapes":
						__gong__assignSliceOfPointers(&inst.DeliverableConceptShapes, rhs, identifierMap)
					case "Library_Shapes":
						__gong__assignSliceOfPointers(&inst.Library_Shapes, rhs, identifierMap)
					case "IsLibrariesNodeExpanded":
						inst.IsLibrariesNodeExpanded = GongExtractBool(rhs)
					case "LibrariesWhoseNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.LibrariesWhoseNodeIsExpanded, rhs, identifierMap)
					}
				case *capture.Library:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "IsRootLibrary":
						inst.IsRootLibrary = GongExtractBool(rhs)
					case "ComputedPrefix":
						inst.ComputedPrefix = GongExtractString(rhs)
					case "IsExpanded":
						inst.IsExpanded = GongExtractBool(rhs)
					case "RootDeliverables":
						__gong__assignSliceOfPointers(&inst.RootDeliverables, rhs, identifierMap)
					case "RootConcerns":
						__gong__assignSliceOfPointers(&inst.RootConcerns, rhs, identifierMap)
					case "RootStakeholders":
						__gong__assignSliceOfPointers(&inst.RootStakeholders, rhs, identifierMap)
					case "RootRequirements":
						__gong__assignSliceOfPointers(&inst.RootRequirements, rhs, identifierMap)
					case "RootViews":
						__gong__assignSliceOfPointers(&inst.RootViews, rhs, identifierMap)
					case "RootConcepts":
						__gong__assignSliceOfPointers(&inst.RootConcepts, rhs, identifierMap)
					case "AnalysisNeeds":
						__gong__assignSliceOfPointers(&inst.AnalysisNeeds, rhs, identifierMap)
					case "Notes":
						__gong__assignSliceOfPointers(&inst.Notes, rhs, identifierMap)
					case "Diagrams":
						__gong__assignSliceOfPointers(&inst.Diagrams, rhs, identifierMap)
					case "SubLibraries":
						__gong__assignSliceOfPointers(&inst.SubLibraries, rhs, identifierMap)
					case "NbPixPerCharacter":
						inst.NbPixPerCharacter = GongExtractFloat(rhs)
					}
				case *capture.LibraryShape:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Library":
						__gong__assignPointer(&inst.Library, rhs, identifierMap)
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
				case *capture.Note:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "ComputedPrefix":
						inst.ComputedPrefix = GongExtractString(rhs)
					case "IsExpanded":
						inst.IsExpanded = GongExtractBool(rhs)
					case "Deliverables":
						__gong__assignSliceOfPointers(&inst.Deliverables, rhs, identifierMap)
					case "Tasks":
						__gong__assignSliceOfPointers(&inst.Tasks, rhs, identifierMap)
					case "Resources":
						__gong__assignSliceOfPointers(&inst.Resources, rhs, identifierMap)
					case "Views":
						__gong__assignSliceOfPointers(&inst.Views, rhs, identifierMap)
					case "Concepts":
						__gong__assignSliceOfPointers(&inst.Concepts, rhs, identifierMap)
					case "IF_to_book_correspondences":
						GongUnmarshallSliceOfInterfaces(&inst.IF_to_book_correspondences, rhs, identifierMap)
					}
				case *capture.NoteConceptShape:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Note":
						__gong__assignPointer(&inst.Note, rhs, identifierMap)
					case "Concept":
						__gong__assignPointer(&inst.Concept, rhs, identifierMap)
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
				case *capture.NoteDeliverableShape:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Note":
						__gong__assignPointer(&inst.Note, rhs, identifierMap)
					case "Deliverable":
						__gong__assignPointer(&inst.Deliverable, rhs, identifierMap)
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
				case *capture.NoteShape:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Note":
						__gong__assignPointer(&inst.Note, rhs, identifierMap)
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
				case *capture.NoteStakeholderShape:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Note":
						__gong__assignPointer(&inst.Note, rhs, identifierMap)
					case "Stakeholder":
						__gong__assignPointer(&inst.Stakeholder, rhs, identifierMap)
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
				case *capture.NoteTaskShape:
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
					case "ControlPointShapes":
						__gong__assignSliceOfPointers(&inst.ControlPointShapes, rhs, identifierMap)
					}
				case *capture.NoteViewShape:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Note":
						__gong__assignPointer(&inst.Note, rhs, identifierMap)
					case "View":
						__gong__assignPointer(&inst.View, rhs, identifierMap)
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
				case *capture.Requirement:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "ComputedPrefix":
						inst.ComputedPrefix = GongExtractString(rhs)
					case "IsExpanded":
						inst.IsExpanded = GongExtractBool(rhs)
					case "SupportLevels":
						__gong__assignSliceOfPointers(&inst.SupportLevels, rhs, identifierMap)
					case "Concerns":
						__gong__assignSliceOfPointers(&inst.Concerns, rhs, identifierMap)
					case "Views":
						__gong__assignSliceOfPointers(&inst.Views, rhs, identifierMap)
					case "Concepts":
						__gong__assignSliceOfPointers(&inst.Concepts, rhs, identifierMap)
					case "IF_to_book_correspondences":
						GongUnmarshallSliceOfInterfaces(&inst.IF_to_book_correspondences, rhs, identifierMap)
					}
				case *capture.RequirementConceptShape:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Requirement":
						__gong__assignPointer(&inst.Requirement, rhs, identifierMap)
					case "Concept":
						__gong__assignPointer(&inst.Concept, rhs, identifierMap)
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
				case *capture.RequirementConcernShape:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Requirement":
						__gong__assignPointer(&inst.Requirement, rhs, identifierMap)
					case "Concern":
						__gong__assignPointer(&inst.Concern, rhs, identifierMap)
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
				case *capture.RequirementShape:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Requirement":
						__gong__assignPointer(&inst.Requirement, rhs, identifierMap)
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
				case *capture.RequirementViewShape:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Requirement":
						__gong__assignPointer(&inst.Requirement, rhs, identifierMap)
					case "View":
						__gong__assignPointer(&inst.View, rhs, identifierMap)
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
				case *capture.Stakeholder:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "IDAirbus":
						inst.IDAirbus = GongExtractString(rhs)
					case "ComputedPrefix":
						inst.ComputedPrefix = GongExtractString(rhs)
					case "IsExpanded":
						inst.IsExpanded = GongExtractBool(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Concerns":
						__gong__assignSliceOfPointers(&inst.Concerns, rhs, identifierMap)
					case "SubStakeholders":
						__gong__assignSliceOfPointers(&inst.SubStakeholders, rhs, identifierMap)
					case "IF_to_book_correspondences":
						GongUnmarshallSliceOfInterfaces(&inst.IF_to_book_correspondences, rhs, identifierMap)
					}
				case *capture.StakeholderCompositionShape:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Stakeholder":
						__gong__assignPointer(&inst.Stakeholder, rhs, identifierMap)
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
				case *capture.StakeholderConcernShape:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Stakeholder":
						__gong__assignPointer(&inst.Stakeholder, rhs, identifierMap)
					case "Concern":
						__gong__assignPointer(&inst.Concern, rhs, identifierMap)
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
				case *capture.StakeholderShape:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Stakeholder":
						__gong__assignPointer(&inst.Stakeholder, rhs, identifierMap)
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
				case *capture.SupportLevel:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Tool":
						__gong__assignPointer(&inst.Tool, rhs, identifierMap)
					}
				case *capture.Tool:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					}
				case *capture.View:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "ComputedPrefix":
						inst.ComputedPrefix = GongExtractString(rhs)
					case "IsExpanded":
						inst.IsExpanded = GongExtractBool(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Concepts":
						__gong__assignSliceOfPointers(&inst.Concepts, rhs, identifierMap)
					case "IF_to_book_correspondences":
						GongUnmarshallSliceOfInterfaces(&inst.IF_to_book_correspondences, rhs, identifierMap)
					}
				case *capture.ViewConceptShape:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "View":
						__gong__assignPointer(&inst.View, rhs, identifierMap)
					case "Concept":
						__gong__assignPointer(&inst.Concept, rhs, identifierMap)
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
				case *capture.ViewShape:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "View":
						__gong__assignPointer(&inst.View, rhs, identifierMap)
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
				case *BookTargetBookShape:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Book":
						__gong__assignPointer(&inst.Book, rhs, identifierMap)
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
				case *BookTargetChapterShape:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Chapter":
						__gong__assignPointer(&inst.Chapter, rhs, identifierMap)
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
				case *BookTargetImageShape:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Image":
						__gong__assignPointer(&inst.Image, rhs, identifierMap)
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
				case *BookTargetParagraphShape:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Paragraph":
						__gong__assignPointer(&inst.Paragraph, rhs, identifierMap)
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
				case *CaptureConceptSet:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Kind":
						GongUnmarshallEnum(&inst.Kind, rhs)
					case "ComputedPrefix":
						inst.ComputedPrefix = GongExtractString(rhs)
					case "IsExpanded":
						inst.IsExpanded = GongExtractBool(rhs)
					}
				case *CaptureConceptSetShape:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "CaptureConceptSet":
						__gong__assignPointer(&inst.CaptureConceptSet, rhs, identifierMap)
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
				case *CaptureConceptShape:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Concept":
						__gong__assignPointer(&inst.Concept, rhs, identifierMap)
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
				case *CaptureConcernShape:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Concern":
						__gong__assignPointer(&inst.Concern, rhs, identifierMap)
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
				case *CaptureDeliverableShape:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Deliverable":
						__gong__assignPointer(&inst.Deliverable, rhs, identifierMap)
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
				case *CaptureDiagramShape:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Diagram":
						__gong__assignPointer(&inst.Diagram, rhs, identifierMap)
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
				case *CaptureNoteShape:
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
					case "IsLayoutDirectionDifferent":
						inst.IsLayoutDirectionDifferent = GongExtractBool(rhs)
					}
				case *CaptureRequirementShape:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Requirement":
						__gong__assignPointer(&inst.Requirement, rhs, identifierMap)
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
				case *CaptureStakeholderShape:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Stakeholder":
						__gong__assignPointer(&inst.Stakeholder, rhs, identifierMap)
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
				case *CaptureViewShape:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "View":
						__gong__assignPointer(&inst.View, rhs, identifierMap)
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
				case *ContentCorrespondence:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Role":
						GongUnmarshallEnum(&inst.Role, rhs)
					case "Rationale":
						inst.Rationale = GongExtractString(rhs)
					case "CaptureConceptSets":
						__gong__assignSliceOfPointers(&inst.CaptureConceptSets, rhs, identifierMap)
					case "CaptureStakeholders":
						__gong__assignSliceOfPointers(&inst.CaptureStakeholders, rhs, identifierMap)
					case "CaptureConcerns":
						__gong__assignSliceOfPointers(&inst.CaptureConcerns, rhs, identifierMap)
					case "CaptureDeliverables":
						__gong__assignSliceOfPointers(&inst.CaptureDeliverables, rhs, identifierMap)
					case "CaptureRequirements":
						__gong__assignSliceOfPointers(&inst.CaptureRequirements, rhs, identifierMap)
					case "CaptureViews":
						__gong__assignSliceOfPointers(&inst.CaptureViews, rhs, identifierMap)
					case "CaptureConcepts":
						__gong__assignSliceOfPointers(&inst.CaptureConcepts, rhs, identifierMap)
					case "CaptureNotes":
						__gong__assignSliceOfPointers(&inst.CaptureNotes, rhs, identifierMap)
					case "TargetBooks":
						__gong__assignSliceOfPointers(&inst.TargetBooks, rhs, identifierMap)
					case "TargetChapters":
						__gong__assignSliceOfPointers(&inst.TargetChapters, rhs, identifierMap)
					case "TargetParagraphs":
						__gong__assignSliceOfPointers(&inst.TargetParagraphs, rhs, identifierMap)
					case "ComputedPrefix":
						inst.ComputedPrefix = GongExtractString(rhs)
					case "IsExpanded":
						inst.IsExpanded = GongExtractBool(rhs)
					}
				case *ContentCorrespondenceShape:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "ContentCorrespondence":
						__gong__assignPointer(&inst.ContentCorrespondence, rhs, identifierMap)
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
				case *DiagramCorrespondence:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "CaptionOverride":
						inst.CaptionOverride = GongExtractString(rhs)
					case "CaptureConceptSets":
						__gong__assignSliceOfPointers(&inst.CaptureConceptSets, rhs, identifierMap)
					case "CaptureDiagrams":
						__gong__assignSliceOfPointers(&inst.CaptureDiagrams, rhs, identifierMap)
					case "TargetImages":
						__gong__assignSliceOfPointers(&inst.TargetImages, rhs, identifierMap)
					case "TargetChapters":
						__gong__assignSliceOfPointers(&inst.TargetChapters, rhs, identifierMap)
					case "ComputedPrefix":
						inst.ComputedPrefix = GongExtractString(rhs)
					case "IsExpanded":
						inst.IsExpanded = GongExtractBool(rhs)
					}
				case *DiagramCorrespondenceShape:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "DiagramCorrespondence":
						__gong__assignPointer(&inst.DiagramCorrespondence, rhs, identifierMap)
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
				case *DiagramMmp:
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
					case "ContentCorrespondences":
						__gong__assignSliceOfPointers(&inst.ContentCorrespondences, rhs, identifierMap)
					case "ContentCorrespondence_Shapes":
						__gong__assignSliceOfPointers(&inst.ContentCorrespondence_Shapes, rhs, identifierMap)
					case "DiagramCorrespondences":
						__gong__assignSliceOfPointers(&inst.DiagramCorrespondences, rhs, identifierMap)
					case "DiagramCorrespondence_Shapes":
						__gong__assignSliceOfPointers(&inst.DiagramCorrespondence_Shapes, rhs, identifierMap)
					case "CaptureConceptSet_Shapes":
						__gong__assignSliceOfPointers(&inst.CaptureConceptSet_Shapes, rhs, identifierMap)
					case "CaptureStakeholder_Shapes":
						__gong__assignSliceOfPointers(&inst.CaptureStakeholder_Shapes, rhs, identifierMap)
					case "CaptureConcern_Shapes":
						__gong__assignSliceOfPointers(&inst.CaptureConcern_Shapes, rhs, identifierMap)
					case "CaptureDeliverable_Shapes":
						__gong__assignSliceOfPointers(&inst.CaptureDeliverable_Shapes, rhs, identifierMap)
					case "CaptureRequirement_Shapes":
						__gong__assignSliceOfPointers(&inst.CaptureRequirement_Shapes, rhs, identifierMap)
					case "CaptureView_Shapes":
						__gong__assignSliceOfPointers(&inst.CaptureView_Shapes, rhs, identifierMap)
					case "CaptureConcept_Shapes":
						__gong__assignSliceOfPointers(&inst.CaptureConcept_Shapes, rhs, identifierMap)
					case "CaptureNote_Shapes":
						__gong__assignSliceOfPointers(&inst.CaptureNote_Shapes, rhs, identifierMap)
					case "CaptureDiagram_Shapes":
						__gong__assignSliceOfPointers(&inst.CaptureDiagram_Shapes, rhs, identifierMap)
					case "BookTargetBook_Shapes":
						__gong__assignSliceOfPointers(&inst.BookTargetBook_Shapes, rhs, identifierMap)
					case "BookTargetChapter_Shapes":
						__gong__assignSliceOfPointers(&inst.BookTargetChapter_Shapes, rhs, identifierMap)
					case "BookTargetParagraph_Shapes":
						__gong__assignSliceOfPointers(&inst.BookTargetParagraph_Shapes, rhs, identifierMap)
					case "BookTargetImage_Shapes":
						__gong__assignSliceOfPointers(&inst.BookTargetImage_Shapes, rhs, identifierMap)
					case "IsCaptureElementsNodeExpanded":
						inst.IsCaptureElementsNodeExpanded = GongExtractBool(rhs)
					case "IsContentCorrespondencesNodeExpanded":
						inst.IsContentCorrespondencesNodeExpanded = GongExtractBool(rhs)
					case "IsDiagramCorrespondencesNodeExpanded":
						inst.IsDiagramCorrespondencesNodeExpanded = GongExtractBool(rhs)
					case "IsBookElementsNodeExpanded":
						inst.IsBookElementsNodeExpanded = GongExtractBool(rhs)
					}
				case *Library:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Language":
						GongUnmarshallEnum(&inst.Language, rhs)
					case "ComputedPrefix":
						inst.ComputedPrefix = GongExtractString(rhs)
					case "IsExpanded":
						inst.IsExpanded = GongExtractBool(rhs)
					case "SubLibraries":
						__gong__assignSliceOfPointers(&inst.SubLibraries, rhs, identifierMap)
					case "CaptureConceptSets":
						__gong__assignSliceOfPointers(&inst.CaptureConceptSets, rhs, identifierMap)
					case "ContentCorrespondences":
						__gong__assignSliceOfPointers(&inst.ContentCorrespondences, rhs, identifierMap)
					case "DiagramCorrespondences":
						__gong__assignSliceOfPointers(&inst.DiagramCorrespondences, rhs, identifierMap)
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
					case "IsConceptSetsNodeExpanded":
						inst.IsConceptSetsNodeExpanded = GongExtractBool(rhs)
					case "IsContentCorrespondencesNodeExpanded":
						inst.IsContentCorrespondencesNodeExpanded = GongExtractBool(rhs)
					case "ContentCorrespondencesWhoseNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.ContentCorrespondencesWhoseNodeIsExpanded, rhs, identifierMap)
					case "IsDiagramCorrespondencesNodeExpanded":
						inst.IsDiagramCorrespondencesNodeExpanded = GongExtractBool(rhs)
					case "DiagramCorrespondencesWhoseNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.DiagramCorrespondencesWhoseNodeIsExpanded, rhs, identifierMap)
					case "IsDiagramsNodeExpanded":
						inst.IsDiagramsNodeExpanded = GongExtractBool(rhs)
					case "DiagramsWhoseNodeIsExpanded":
						__gong__assignSliceOfPointers(&inst.DiagramsWhoseNodeIsExpanded, rhs, identifierMap)
					case "IsCaptureToBookNodeExpanded":
						inst.IsCaptureToBookNodeExpanded = GongExtractBool(rhs)
					case "IsBookToCaptureNodeExpanded":
						inst.IsBookToCaptureNodeExpanded = GongExtractBool(rhs)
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
								if inst, ok := instance.(book.GongstructIF); ok && stage.BookStage != nil {
									inst.UnstageVoid(stage.BookStage)
								}
								if inst, ok := instance.(capture.GongstructIF); ok && stage.CaptureStage != nil {
									inst.UnstageVoid(stage.CaptureStage)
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
	if stage.BookStage != nil {
		stage.BookStage.ResetMapStrings()
	}
	if stage.CaptureStage != nil {
		stage.CaptureStage.ResetMapStrings()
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
type BookTargetBookShapeUnmarshaller struct{}

func (u *BookTargetBookShapeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(BookTargetBookShape), stage, identifier, instanceName, preserveOrder)
}

func (u *BookTargetBookShapeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*BookTargetBookShape)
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

type BookTargetChapterShapeUnmarshaller struct{}

func (u *BookTargetChapterShapeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(BookTargetChapterShape), stage, identifier, instanceName, preserveOrder)
}

func (u *BookTargetChapterShapeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*BookTargetChapterShape)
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

type BookTargetImageShapeUnmarshaller struct{}

func (u *BookTargetImageShapeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(BookTargetImageShape), stage, identifier, instanceName, preserveOrder)
}

func (u *BookTargetImageShapeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*BookTargetImageShape)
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

type BookTargetParagraphShapeUnmarshaller struct{}

func (u *BookTargetParagraphShapeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(BookTargetParagraphShape), stage, identifier, instanceName, preserveOrder)
}

func (u *BookTargetParagraphShapeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*BookTargetParagraphShape)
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

type CaptureConceptSetUnmarshaller struct{}

func (u *CaptureConceptSetUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(CaptureConceptSet), stage, identifier, instanceName, preserveOrder)
}

func (u *CaptureConceptSetUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*CaptureConceptSet)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Kind":
		GongUnmarshallEnum(&instance.Kind, valueExpr)
	case "ComputedPrefix":
		instance.ComputedPrefix = GongExtractString(valueExpr)
	case "IsExpanded":
		instance.IsExpanded = GongExtractBool(valueExpr)
	}
	return nil
}

type CaptureConceptSetShapeUnmarshaller struct{}

func (u *CaptureConceptSetShapeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(CaptureConceptSetShape), stage, identifier, instanceName, preserveOrder)
}

func (u *CaptureConceptSetShapeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*CaptureConceptSetShape)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "CaptureConceptSet":
		GongUnmarshallPointer(&instance.CaptureConceptSet, valueExpr, identifierMap)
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

type CaptureConceptShapeUnmarshaller struct{}

func (u *CaptureConceptShapeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(CaptureConceptShape), stage, identifier, instanceName, preserveOrder)
}

func (u *CaptureConceptShapeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*CaptureConceptShape)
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

type CaptureConcernShapeUnmarshaller struct{}

func (u *CaptureConcernShapeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(CaptureConcernShape), stage, identifier, instanceName, preserveOrder)
}

func (u *CaptureConcernShapeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*CaptureConcernShape)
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

type CaptureDeliverableShapeUnmarshaller struct{}

func (u *CaptureDeliverableShapeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(CaptureDeliverableShape), stage, identifier, instanceName, preserveOrder)
}

func (u *CaptureDeliverableShapeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*CaptureDeliverableShape)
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

type CaptureDiagramShapeUnmarshaller struct{}

func (u *CaptureDiagramShapeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(CaptureDiagramShape), stage, identifier, instanceName, preserveOrder)
}

func (u *CaptureDiagramShapeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*CaptureDiagramShape)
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

type CaptureNoteShapeUnmarshaller struct{}

func (u *CaptureNoteShapeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(CaptureNoteShape), stage, identifier, instanceName, preserveOrder)
}

func (u *CaptureNoteShapeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*CaptureNoteShape)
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

type CaptureRequirementShapeUnmarshaller struct{}

func (u *CaptureRequirementShapeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(CaptureRequirementShape), stage, identifier, instanceName, preserveOrder)
}

func (u *CaptureRequirementShapeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*CaptureRequirementShape)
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

type CaptureStakeholderShapeUnmarshaller struct{}

func (u *CaptureStakeholderShapeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(CaptureStakeholderShape), stage, identifier, instanceName, preserveOrder)
}

func (u *CaptureStakeholderShapeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*CaptureStakeholderShape)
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

type CaptureViewShapeUnmarshaller struct{}

func (u *CaptureViewShapeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(CaptureViewShape), stage, identifier, instanceName, preserveOrder)
}

func (u *CaptureViewShapeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*CaptureViewShape)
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

type ContentCorrespondenceUnmarshaller struct{}

func (u *ContentCorrespondenceUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(ContentCorrespondence), stage, identifier, instanceName, preserveOrder)
}

func (u *ContentCorrespondenceUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*ContentCorrespondence)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Role":
		GongUnmarshallEnum(&instance.Role, valueExpr)
	case "Rationale":
		instance.Rationale = GongExtractString(valueExpr)
	case "CaptureConceptSets":
		GongUnmarshallSliceOfPointers(&instance.CaptureConceptSets, valueExpr, identifierMap)
	case "ComputedPrefix":
		instance.ComputedPrefix = GongExtractString(valueExpr)
	case "IsExpanded":
		instance.IsExpanded = GongExtractBool(valueExpr)
	}
	return nil
}

type ContentCorrespondenceShapeUnmarshaller struct{}

func (u *ContentCorrespondenceShapeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(ContentCorrespondenceShape), stage, identifier, instanceName, preserveOrder)
}

func (u *ContentCorrespondenceShapeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*ContentCorrespondenceShape)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "ContentCorrespondence":
		GongUnmarshallPointer(&instance.ContentCorrespondence, valueExpr, identifierMap)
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

type DiagramCorrespondenceUnmarshaller struct{}

func (u *DiagramCorrespondenceUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(DiagramCorrespondence), stage, identifier, instanceName, preserveOrder)
}

func (u *DiagramCorrespondenceUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*DiagramCorrespondence)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "CaptionOverride":
		instance.CaptionOverride = GongExtractString(valueExpr)
	case "CaptureConceptSets":
		GongUnmarshallSliceOfPointers(&instance.CaptureConceptSets, valueExpr, identifierMap)
	case "ComputedPrefix":
		instance.ComputedPrefix = GongExtractString(valueExpr)
	case "IsExpanded":
		instance.IsExpanded = GongExtractBool(valueExpr)
	}
	return nil
}

type DiagramCorrespondenceShapeUnmarshaller struct{}

func (u *DiagramCorrespondenceShapeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(DiagramCorrespondenceShape), stage, identifier, instanceName, preserveOrder)
}

func (u *DiagramCorrespondenceShapeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*DiagramCorrespondenceShape)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "DiagramCorrespondence":
		GongUnmarshallPointer(&instance.DiagramCorrespondence, valueExpr, identifierMap)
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

type DiagramMmpUnmarshaller struct{}

func (u *DiagramMmpUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(DiagramMmp), stage, identifier, instanceName, preserveOrder)
}

func (u *DiagramMmpUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*DiagramMmp)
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
	case "ContentCorrespondences":
		GongUnmarshallSliceOfPointers(&instance.ContentCorrespondences, valueExpr, identifierMap)
	case "ContentCorrespondence_Shapes":
		GongUnmarshallSliceOfPointers(&instance.ContentCorrespondence_Shapes, valueExpr, identifierMap)
	case "DiagramCorrespondences":
		GongUnmarshallSliceOfPointers(&instance.DiagramCorrespondences, valueExpr, identifierMap)
	case "DiagramCorrespondence_Shapes":
		GongUnmarshallSliceOfPointers(&instance.DiagramCorrespondence_Shapes, valueExpr, identifierMap)
	case "CaptureConceptSet_Shapes":
		GongUnmarshallSliceOfPointers(&instance.CaptureConceptSet_Shapes, valueExpr, identifierMap)
	case "CaptureStakeholder_Shapes":
		GongUnmarshallSliceOfPointers(&instance.CaptureStakeholder_Shapes, valueExpr, identifierMap)
	case "CaptureConcern_Shapes":
		GongUnmarshallSliceOfPointers(&instance.CaptureConcern_Shapes, valueExpr, identifierMap)
	case "CaptureDeliverable_Shapes":
		GongUnmarshallSliceOfPointers(&instance.CaptureDeliverable_Shapes, valueExpr, identifierMap)
	case "CaptureRequirement_Shapes":
		GongUnmarshallSliceOfPointers(&instance.CaptureRequirement_Shapes, valueExpr, identifierMap)
	case "CaptureView_Shapes":
		GongUnmarshallSliceOfPointers(&instance.CaptureView_Shapes, valueExpr, identifierMap)
	case "CaptureConcept_Shapes":
		GongUnmarshallSliceOfPointers(&instance.CaptureConcept_Shapes, valueExpr, identifierMap)
	case "CaptureNote_Shapes":
		GongUnmarshallSliceOfPointers(&instance.CaptureNote_Shapes, valueExpr, identifierMap)
	case "CaptureDiagram_Shapes":
		GongUnmarshallSliceOfPointers(&instance.CaptureDiagram_Shapes, valueExpr, identifierMap)
	case "BookTargetBook_Shapes":
		GongUnmarshallSliceOfPointers(&instance.BookTargetBook_Shapes, valueExpr, identifierMap)
	case "BookTargetChapter_Shapes":
		GongUnmarshallSliceOfPointers(&instance.BookTargetChapter_Shapes, valueExpr, identifierMap)
	case "BookTargetParagraph_Shapes":
		GongUnmarshallSliceOfPointers(&instance.BookTargetParagraph_Shapes, valueExpr, identifierMap)
	case "BookTargetImage_Shapes":
		GongUnmarshallSliceOfPointers(&instance.BookTargetImage_Shapes, valueExpr, identifierMap)
	case "IsCaptureElementsNodeExpanded":
		instance.IsCaptureElementsNodeExpanded = GongExtractBool(valueExpr)
	case "IsContentCorrespondencesNodeExpanded":
		instance.IsContentCorrespondencesNodeExpanded = GongExtractBool(valueExpr)
	case "IsDiagramCorrespondencesNodeExpanded":
		instance.IsDiagramCorrespondencesNodeExpanded = GongExtractBool(valueExpr)
	case "IsBookElementsNodeExpanded":
		instance.IsBookElementsNodeExpanded = GongExtractBool(valueExpr)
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
	case "Language":
		GongUnmarshallEnum(&instance.Language, valueExpr)
	case "ComputedPrefix":
		instance.ComputedPrefix = GongExtractString(valueExpr)
	case "IsExpanded":
		instance.IsExpanded = GongExtractBool(valueExpr)
	case "SubLibraries":
		GongUnmarshallSliceOfPointers(&instance.SubLibraries, valueExpr, identifierMap)
	case "CaptureConceptSets":
		GongUnmarshallSliceOfPointers(&instance.CaptureConceptSets, valueExpr, identifierMap)
	case "ContentCorrespondences":
		GongUnmarshallSliceOfPointers(&instance.ContentCorrespondences, valueExpr, identifierMap)
	case "DiagramCorrespondences":
		GongUnmarshallSliceOfPointers(&instance.DiagramCorrespondences, valueExpr, identifierMap)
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
	case "IsConceptSetsNodeExpanded":
		instance.IsConceptSetsNodeExpanded = GongExtractBool(valueExpr)
	case "IsContentCorrespondencesNodeExpanded":
		instance.IsContentCorrespondencesNodeExpanded = GongExtractBool(valueExpr)
	case "ContentCorrespondencesWhoseNodeIsExpanded":
		GongUnmarshallSliceOfPointers(&instance.ContentCorrespondencesWhoseNodeIsExpanded, valueExpr, identifierMap)
	case "IsDiagramCorrespondencesNodeExpanded":
		instance.IsDiagramCorrespondencesNodeExpanded = GongExtractBool(valueExpr)
	case "DiagramCorrespondencesWhoseNodeIsExpanded":
		GongUnmarshallSliceOfPointers(&instance.DiagramCorrespondencesWhoseNodeIsExpanded, valueExpr, identifierMap)
	case "IsDiagramsNodeExpanded":
		instance.IsDiagramsNodeExpanded = GongExtractBool(valueExpr)
	case "DiagramsWhoseNodeIsExpanded":
		GongUnmarshallSliceOfPointers(&instance.DiagramsWhoseNodeIsExpanded, valueExpr, identifierMap)
	case "IsCaptureToBookNodeExpanded":
		instance.IsCaptureToBookNodeExpanded = GongExtractBool(valueExpr)
	case "IsBookToCaptureNodeExpanded":
		instance.IsBookToCaptureNodeExpanded = GongExtractBool(valueExpr)
	}
	return nil
}
