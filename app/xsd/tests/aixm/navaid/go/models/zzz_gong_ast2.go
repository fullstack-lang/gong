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
	"github.com/fullstack-lang/gong/app/xsd/tests/aixm/navaid/go/models/aixmfeatures"
	"github.com/fullstack-lang/gong/app/xsd/tests/aixm/navaid/go/models/aixmdatatypes"
	"github.com/fullstack-lang/gong/app/xsd/tests/aixm/navaid/go/models/aixmabstractgmlobjecttypes"
	"github.com/fullstack-lang/gong/app/xsd/tests/aixm/navaid/go/models/gml"
	"github.com/fullstack-lang/gong/app/xsd/tests/aixm/navaid/go/models/xlink"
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

// ParseAstOwnDirectory parses only this stage's own file (stage_navaid.go) inside dirPath
func (stage *Stage) ParseAstOwnDirectory(dirPath string, preserveOrder bool) error {
	stageFilePath := filepath.Join(dirPath, "stage_navaid.go")
	if _, err := os.Stat(stageFilePath); os.IsNotExist(err) {
		return nil
	}
	inFile, fset, err := gong_runtime.ParseAstFile(stageFilePath)
	if err != nil {
		return err
	}
	return stage.ParseAstFileFromAst(inFile, fset, preserveOrder)
}

// ParseAstOwnDirectoryFiles parses only this stage's own file (stage_navaid.go) from an in-memory directory map
func (stage *Stage) ParseAstOwnDirectoryFiles(files map[string][]byte, preserveOrder bool) error {
	raw, ok := files["stage_navaid.go"]
	if !ok {
		return nil
	}
	fset := token.NewFileSet()
	inFile, err := parser.ParseFile(fset, "stage_navaid.go", raw, parser.ParseComments)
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
	if tmpStage.XlinkStage != nil && stage.XlinkStage != nil {
		for _, inst := range tmpStage.XlinkStage.GetInstancesByOrder[*xlink.Xlink_SchemaElement]() {
			if exp := tmpStage.XlinkStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.XlinkStage.IsExternalInstance(inst) {
				ord := tmpStage.XlinkStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.XlinkStage, 1000000+ord)
				stage.XlinkStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		stage.XlinkStage.RecomputeOrders()
		stage.XlinkStage.ResetMapStrings()
	}
	if tmpStage.GmlStage != nil && stage.GmlStage != nil {
		for _, inst := range tmpStage.GmlStage.GetInstancesByOrder[*gml.AbstractFeatureMemberType]() {
			if exp := tmpStage.GmlStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.GmlStage.IsExternalInstance(inst) {
				ord := tmpStage.GmlStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.GmlStage, 1000000+ord)
				stage.GmlStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GmlStage.GetInstancesByOrder[*gml.AbstractFeatureType]() {
			if exp := tmpStage.GmlStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.GmlStage.IsExternalInstance(inst) {
				ord := tmpStage.GmlStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.GmlStage, 1000000+ord)
				stage.GmlStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GmlStage.GetInstancesByOrder[*gml.AbstractGMLType]() {
			if exp := tmpStage.GmlStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.GmlStage.IsExternalInstance(inst) {
				ord := tmpStage.GmlStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.GmlStage, 1000000+ord)
				stage.GmlStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GmlStage.GetInstancesByOrder[*gml.AbstractGeometricPrimitiveType]() {
			if exp := tmpStage.GmlStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.GmlStage.IsExternalInstance(inst) {
				ord := tmpStage.GmlStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.GmlStage, 1000000+ord)
				stage.GmlStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GmlStage.GetInstancesByOrder[*gml.AbstractGeometryType]() {
			if exp := tmpStage.GmlStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.GmlStage.IsExternalInstance(inst) {
				ord := tmpStage.GmlStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.GmlStage, 1000000+ord)
				stage.GmlStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GmlStage.GetInstancesByOrder[*gml.AbstractMetadataPropertyType]() {
			if exp := tmpStage.GmlStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.GmlStage.IsExternalInstance(inst) {
				ord := tmpStage.GmlStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.GmlStage, 1000000+ord)
				stage.GmlStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GmlStage.GetInstancesByOrder[*gml.AbstractTimeGeometricPrimitiveType]() {
			if exp := tmpStage.GmlStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.GmlStage.IsExternalInstance(inst) {
				ord := tmpStage.GmlStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.GmlStage, 1000000+ord)
				stage.GmlStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GmlStage.GetInstancesByOrder[*gml.AbstractTimeObjectType]() {
			if exp := tmpStage.GmlStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.GmlStage.IsExternalInstance(inst) {
				ord := tmpStage.GmlStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.GmlStage, 1000000+ord)
				stage.GmlStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GmlStage.GetInstancesByOrder[*gml.AbstractTimePrimitiveType]() {
			if exp := tmpStage.GmlStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.GmlStage.IsExternalInstance(inst) {
				ord := tmpStage.GmlStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.GmlStage, 1000000+ord)
				stage.GmlStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GmlStage.GetInstancesByOrder[*gml.AbstractTimeSliceType]() {
			if exp := tmpStage.GmlStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.GmlStage.IsExternalInstance(inst) {
				ord := tmpStage.GmlStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.GmlStage, 1000000+ord)
				stage.GmlStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GmlStage.GetInstancesByOrder[*gml.BoundingShapeType]() {
			if exp := tmpStage.GmlStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.GmlStage.IsExternalInstance(inst) {
				ord := tmpStage.GmlStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.GmlStage, 1000000+ord)
				stage.GmlStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GmlStage.GetInstancesByOrder[*gml.CodeType]() {
			if exp := tmpStage.GmlStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.GmlStage.IsExternalInstance(inst) {
				ord := tmpStage.GmlStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.GmlStage, 1000000+ord)
				stage.GmlStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GmlStage.GetInstancesByOrder[*gml.CodeWithAuthorityType]() {
			if exp := tmpStage.GmlStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.GmlStage.IsExternalInstance(inst) {
				ord := tmpStage.GmlStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.GmlStage, 1000000+ord)
				stage.GmlStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GmlStage.GetInstancesByOrder[*gml.DirectPositionType]() {
			if exp := tmpStage.GmlStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.GmlStage.IsExternalInstance(inst) {
				ord := tmpStage.GmlStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.GmlStage, 1000000+ord)
				stage.GmlStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GmlStage.GetInstancesByOrder[*gml.DynamicFeatureType]() {
			if exp := tmpStage.GmlStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.GmlStage.IsExternalInstance(inst) {
				ord := tmpStage.GmlStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.GmlStage, 1000000+ord)
				stage.GmlStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GmlStage.GetInstancesByOrder[*gml.EnvelopeType]() {
			if exp := tmpStage.GmlStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.GmlStage.IsExternalInstance(inst) {
				ord := tmpStage.GmlStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.GmlStage, 1000000+ord)
				stage.GmlStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GmlStage.GetInstancesByOrder[*gml.PointType]() {
			if exp := tmpStage.GmlStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.GmlStage.IsExternalInstance(inst) {
				ord := tmpStage.GmlStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.GmlStage, 1000000+ord)
				stage.GmlStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GmlStage.GetInstancesByOrder[*gml.TimeInstantType]() {
			if exp := tmpStage.GmlStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.GmlStage.IsExternalInstance(inst) {
				ord := tmpStage.GmlStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.GmlStage, 1000000+ord)
				stage.GmlStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GmlStage.GetInstancesByOrder[*gml.TimePeriodType]() {
			if exp := tmpStage.GmlStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.GmlStage.IsExternalInstance(inst) {
				ord := tmpStage.GmlStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.GmlStage, 1000000+ord)
				stage.GmlStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GmlStage.GetInstancesByOrder[*gml.TimePositionType]() {
			if exp := tmpStage.GmlStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.GmlStage.IsExternalInstance(inst) {
				ord := tmpStage.GmlStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.GmlStage, 1000000+ord)
				stage.GmlStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GmlStage.GetInstancesByOrder[*gml.TimePrimitivePropertyType]() {
			if exp := tmpStage.GmlStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.GmlStage.IsExternalInstance(inst) {
				ord := tmpStage.GmlStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.GmlStage, 1000000+ord)
				stage.GmlStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		stage.GmlStage.RecomputeOrders()
		stage.GmlStage.ResetMapStrings()
	}
	if tmpStage.AixmabstractgmlobjecttypesStage != nil && stage.AixmabstractgmlobjecttypesStage != nil {
		for _, inst := range tmpStage.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractAIXMFeatureBaseType]() {
			if exp := tmpStage.AixmabstractgmlobjecttypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmabstractgmlobjecttypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmabstractgmlobjecttypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmabstractgmlobjecttypesStage, 1000000+ord)
				stage.AixmabstractgmlobjecttypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractAIXMFeatureType]() {
			if exp := tmpStage.AixmabstractgmlobjecttypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmabstractgmlobjecttypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmabstractgmlobjecttypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmabstractgmlobjecttypesStage, 1000000+ord)
				stage.AixmabstractgmlobjecttypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractAIXMMessageBaseType]() {
			if exp := tmpStage.AixmabstractgmlobjecttypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmabstractgmlobjecttypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmabstractgmlobjecttypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmabstractgmlobjecttypesStage, 1000000+ord)
				stage.AixmabstractgmlobjecttypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractAIXMMessageType]() {
			if exp := tmpStage.AixmabstractgmlobjecttypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmabstractgmlobjecttypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmabstractgmlobjecttypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmabstractgmlobjecttypesStage, 1000000+ord)
				stage.AixmabstractgmlobjecttypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractAIXMObjectType]() {
			if exp := tmpStage.AixmabstractgmlobjecttypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmabstractgmlobjecttypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmabstractgmlobjecttypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmabstractgmlobjecttypesStage, 1000000+ord)
				stage.AixmabstractgmlobjecttypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractAIXMPropertyType]() {
			if exp := tmpStage.AixmabstractgmlobjecttypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmabstractgmlobjecttypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmabstractgmlobjecttypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmabstractgmlobjecttypesStage, 1000000+ord)
				stage.AixmabstractgmlobjecttypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractAIXMTimeSliceBaseType]() {
			if exp := tmpStage.AixmabstractgmlobjecttypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmabstractgmlobjecttypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmabstractgmlobjecttypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmabstractgmlobjecttypesStage, 1000000+ord)
				stage.AixmabstractgmlobjecttypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractAIXMTimeSliceType]() {
			if exp := tmpStage.AixmabstractgmlobjecttypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmabstractgmlobjecttypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmabstractgmlobjecttypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmabstractgmlobjecttypesStage, 1000000+ord)
				stage.AixmabstractgmlobjecttypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.AbstractExtensionType]() {
			if exp := tmpStage.AixmabstractgmlobjecttypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmabstractgmlobjecttypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmabstractgmlobjecttypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmabstractgmlobjecttypesStage, 1000000+ord)
				stage.AixmabstractgmlobjecttypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.FeatureMetadataPropertyType]() {
			if exp := tmpStage.AixmabstractgmlobjecttypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmabstractgmlobjecttypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmabstractgmlobjecttypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmabstractgmlobjecttypesStage, 1000000+ord)
				stage.AixmabstractgmlobjecttypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.FeatureTimeSliceMetadataPropertyType]() {
			if exp := tmpStage.AixmabstractgmlobjecttypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmabstractgmlobjecttypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmabstractgmlobjecttypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmabstractgmlobjecttypesStage, 1000000+ord)
				stage.AixmabstractgmlobjecttypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmabstractgmlobjecttypesStage.GetInstancesByOrder[*aixmabstractgmlobjecttypes.MessageMetadataPropertyType]() {
			if exp := tmpStage.AixmabstractgmlobjecttypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmabstractgmlobjecttypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmabstractgmlobjecttypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmabstractgmlobjecttypesStage, 1000000+ord)
				stage.AixmabstractgmlobjecttypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		stage.AixmabstractgmlobjecttypesStage.RecomputeOrders()
		stage.AixmabstractgmlobjecttypesStage.ResetMapStrings()
	}
	if tmpStage.AixmdatatypesStage != nil && stage.AixmdatatypesStage != nil {
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeAirspacePointPositionType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeAirspacePointRoleType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeAltitudeUseType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeAuralMorseType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeAuthorityRoleType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeBearingType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeCardinalDirectionType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeCheckpointCategoryType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeCourseQualityILSType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeDMEChannelType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeDMEType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeDayType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeDesignatedPointDesignatorType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeDesignatedPointType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeDirectionReferenceType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeDistanceIndicationType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeEmissionBandType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeILSBackCourseType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeIntegrityLevelILSType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeMLSAzimuthType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeMLSChannelType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeMarkerBeaconSignalType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeNDBUsageType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeNavaidDesignatorType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeNavaidPurposeType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeNavaidServiceType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeNorthReferenceType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeNotePurposeType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodePARType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodePositionInILSType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodePrimaryRadarType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeRadarServiceType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeRadioEmissionType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeRadioSignalType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeReflectorType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeSignalPerformanceILSType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeSpecialNavigationChainDesignatorType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeSpecialNavigationStationType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeSpecialNavigationSystemType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeStandbyPowerType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeStatusNavaidType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeTACANChannelType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeTelecomNetworkType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeTimeEventCombinationType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeTimeEventType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeTimeReferenceType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeTransponderType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeVORType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeVerticalDatumType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeVerticalReferenceType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeYesNoType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.DateMonthDayType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.DateYearType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.NoSequenceType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.TextAddressType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.TextDesignatorType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.TextNameType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.TextNoteType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.TextPhoneType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.TextPropertyNameType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.TimeType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.ValAngleType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.ValBearingType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.ValDistanceSignedType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.ValDistanceType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.ValDistanceVerticalType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.ValDurationType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.ValFrequencyType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.ValMagneticVariationType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		stage.AixmdatatypesStage.RecomputeOrders()
		stage.AixmdatatypesStage.ResetMapStrings()
	}
	if tmpStage.AixmfeaturesStage != nil && stage.AixmfeaturesStage != nil {
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_1]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_10]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_11]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_12]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_13]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_14]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_15]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_16]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_17]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_18]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_19]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_2]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_20]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_21]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_22]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_23]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_24]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_25]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_26]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_27]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_28]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_29]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_3]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_30]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_31]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_32]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_33]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_34]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_35]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_36]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_37]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_38]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_39]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_4]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_40]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_41]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_5]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_6]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_7]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_8]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_9]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AbstractNavaidEquipmentType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AbstractNavigationSystemCheckpointType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AbstractPropertiesWithScheduleType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AbstractRadarEquipmentType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AbstractSurveillanceRadarType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AirportHeliportPropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AirspacePropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AngleIndicationTimeSlicePropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AngleIndicationTimeSliceType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AngleIndicationType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AuthorityForNavaidEquipmentPropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AuthorityForNavaidEquipmentType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AuthorityForSpecialNavigationStationPropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AuthorityForSpecialNavigationStationType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AuthorityForSpecialNavigationSystemPropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AuthorityForSpecialNavigationSystemType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AzimuthTimeSlicePropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AzimuthTimeSliceType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AzimuthType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.CheckpointINSTimeSlicePropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.CheckpointINSTimeSliceType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.CheckpointINSType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.CheckpointVORTimeSlicePropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.CheckpointVORTimeSliceType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.CheckpointVORType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ContactInformationPropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ContactInformationType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.DMETimeSlicePropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.DMETimeSliceType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.DMEType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.DesignatedPointPropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.DesignatedPointTimeSlicePropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.DesignatedPointTimeSliceType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.DesignatedPointType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.DirectionFinderTimeSlicePropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.DirectionFinderTimeSliceType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.DirectionFinderType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.DistanceIndicationTimeSlicePropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.DistanceIndicationTimeSliceType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.DistanceIndicationType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ElevatedPointPropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ElevatedPointType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ElevationTimeSlicePropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ElevationTimeSliceType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ElevationType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.GlidepathTimeSlicePropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.GlidepathTimeSliceType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.GlidepathType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.InformationServicePropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.LinguisticNotePropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.LinguisticNoteType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.LocalizerTimeSlicePropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.LocalizerTimeSliceType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.LocalizerType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.MarkerBeaconTimeSlicePropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.MarkerBeaconTimeSliceType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.MarkerBeaconType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NDBTimeSlicePropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NDBTimeSliceType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NDBType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidComponentPropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidComponentType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidEquipmentMonitoringPropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidEquipmentMonitoringType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidEquipmentPropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidOperationalStatusPropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidOperationalStatusType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidPropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidTimeSlicePropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidTimeSliceType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NotePropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NoteType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.OnlineContactPropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.OnlineContactType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.OrganisationAuthorityPropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PointPropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PointType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PostalAddressPropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PostalAddressType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PrecisionApproachRadarTimeSlicePropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PrecisionApproachRadarTimeSliceType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PrecisionApproachRadarType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PrimarySurveillanceRadarTimeSlicePropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PrimarySurveillanceRadarTimeSliceType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PrimarySurveillanceRadarType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.RadarComponentPropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.RadarComponentType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.RadarEquipmentPropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.RadarSystemTimeSlicePropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.RadarSystemTimeSliceType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.RadarSystemType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ReflectorPropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ReflectorType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.RunwayCentrelinePointPropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.RunwayDirectionPropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.RunwayPropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SDFTimeSlicePropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SDFTimeSliceType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SDFType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SecondarySurveillanceRadarTimeSlicePropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SecondarySurveillanceRadarTimeSliceType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SecondarySurveillanceRadarType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SignificantPointInAirspaceTimeSlicePropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SignificantPointInAirspaceTimeSliceType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SignificantPointInAirspaceType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SpecialNavigationStationStatusPropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SpecialNavigationStationStatusType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SpecialNavigationStationTimeSlicePropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SpecialNavigationStationTimeSliceType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SpecialNavigationStationType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SpecialNavigationSystemPropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SpecialNavigationSystemTimeSlicePropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SpecialNavigationSystemTimeSliceType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SpecialNavigationSystemType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SurveillanceGroundStationPropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SurveillanceGroundStationType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.TACANTimeSlicePropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.TACANTimeSliceType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.TACANType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.TelephoneContactPropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.TelephoneContactType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.TimesheetPropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.TimesheetType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.TouchDownLiftOffPropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.UnitPropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.VORPropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.VORTimeSlicePropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.VORTimeSliceType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.VORType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		stage.AixmfeaturesStage.RecomputeOrders()
		stage.AixmfeaturesStage.ResetMapStrings()
	}
	if tmpStage != nil && stage != nil {
		for _, inst := range tmpStage.GetInstancesByOrder[*AIXMBasicMessage]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*AIXMBasicMessageType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*BasicMessageMemberAIXMPropertyType]() {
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
		"github.com/fullstack-lang/gong/app/xsd/tests/aixm/navaid/go/models/xlink": true,
		"github.com/fullstack-lang/gong/app/xsd/tests/aixm/navaid/go/models/gml": true,
		"github.com/fullstack-lang/gong/app/xsd/tests/aixm/navaid/go/models/aixmabstractgmlobjecttypes": true,
		"github.com/fullstack-lang/gong/app/xsd/tests/aixm/navaid/go/models/aixmdatatypes": true,
		"github.com/fullstack-lang/gong/app/xsd/tests/aixm/navaid/go/models/aixmfeatures": true,
		"github.com/fullstack-lang/gong/app/xsd/tests/aixm/navaid/go/models": true,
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
	if stage.XlinkStage != nil {
		if err := stage.XlinkStage.ParseAstOwnDirectory(dirPath, preserveOrder); err != nil {
			return err
		}
	}
	if stage.GmlStage != nil {
		if err := stage.GmlStage.ParseAstOwnDirectory(dirPath, preserveOrder); err != nil {
			return err
		}
	}
	if stage.AixmabstractgmlobjecttypesStage != nil {
		if err := stage.AixmabstractgmlobjecttypesStage.ParseAstOwnDirectory(dirPath, preserveOrder); err != nil {
			return err
		}
	}
	if stage.AixmdatatypesStage != nil {
		if err := stage.AixmdatatypesStage.ParseAstOwnDirectory(dirPath, preserveOrder); err != nil {
			return err
		}
	}
	if stage.AixmfeaturesStage != nil {
		if err := stage.AixmfeaturesStage.ParseAstOwnDirectory(dirPath, preserveOrder); err != nil {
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
	if stage.XlinkStage != nil {
		if err := stage.XlinkStage.ParseAstOwnDirectoryFiles(files, preserveOrder); err != nil {
			return err
		}
	}
	if stage.GmlStage != nil {
		if err := stage.GmlStage.ParseAstOwnDirectoryFiles(files, preserveOrder); err != nil {
			return err
		}
	}
	if stage.AixmabstractgmlobjecttypesStage != nil {
		if err := stage.AixmabstractgmlobjecttypesStage.ParseAstOwnDirectoryFiles(files, preserveOrder); err != nil {
			return err
		}
	}
	if stage.AixmdatatypesStage != nil {
		if err := stage.AixmdatatypesStage.ParseAstOwnDirectoryFiles(files, preserveOrder); err != nil {
			return err
		}
	}
	if stage.AixmfeaturesStage != nil {
		if err := stage.AixmfeaturesStage.ParseAstOwnDirectoryFiles(files, preserveOrder); err != nil {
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
		case "github.com/fullstack-lang/gong/app/xsd/tests/aixm/navaid/go/models/xlink":
			aliasToCanonical[alias] = "xlink"
		case "github.com/fullstack-lang/gong/app/xsd/tests/aixm/navaid/go/models/gml":
			aliasToCanonical[alias] = "gml"
		case "github.com/fullstack-lang/gong/app/xsd/tests/aixm/navaid/go/models/aixmabstractgmlobjecttypes":
			aliasToCanonical[alias] = "aixmabstractgmlobjecttypes"
		case "github.com/fullstack-lang/gong/app/xsd/tests/aixm/navaid/go/models/aixmdatatypes":
			aliasToCanonical[alias] = "aixmdatatypes"
		case "github.com/fullstack-lang/gong/app/xsd/tests/aixm/navaid/go/models/aixmfeatures":
			aliasToCanonical[alias] = "aixmfeatures"
		case "github.com/fullstack-lang/gong/app/xsd/tests/aixm/navaid/go/models":
			aliasToCanonical[alias] = "models"
		}
	}
	_ = importPathToFileAlias

	identifierMap := make(map[string]any)

	if stage.XlinkStage != nil {
		for _, instance := range stage.XlinkStage.GetInstances() {
			identifierMap[instance.GongGetIdentifier(stage.XlinkStage)] = instance
			if expIdent := stage.XlinkStage.GetInstanceExportIdent(instance); expIdent != "" {
				identifierMap[expIdent] = instance
			}
			if extRef, isExt := stage.XlinkStage.GetExternalExport(instance); isExt {
				if extRef.Alias != "" {
					identifierMap[extRef.Alias+"."+extRef.ExportIdent] = instance
				}
				if fileAlias, okAlias := importPathToFileAlias[extRef.ImportPath]; okAlias && fileAlias != "" {
					identifierMap[fileAlias+"."+extRef.ExportIdent] = instance
				}
			}
		}
	}
	if stage.GmlStage != nil {
		for _, instance := range stage.GmlStage.GetInstances() {
			identifierMap[instance.GongGetIdentifier(stage.GmlStage)] = instance
			if expIdent := stage.GmlStage.GetInstanceExportIdent(instance); expIdent != "" {
				identifierMap[expIdent] = instance
			}
			if extRef, isExt := stage.GmlStage.GetExternalExport(instance); isExt {
				if extRef.Alias != "" {
					identifierMap[extRef.Alias+"."+extRef.ExportIdent] = instance
				}
				if fileAlias, okAlias := importPathToFileAlias[extRef.ImportPath]; okAlias && fileAlias != "" {
					identifierMap[fileAlias+"."+extRef.ExportIdent] = instance
				}
			}
		}
	}
	if stage.AixmabstractgmlobjecttypesStage != nil {
		for _, instance := range stage.AixmabstractgmlobjecttypesStage.GetInstances() {
			identifierMap[instance.GongGetIdentifier(stage.AixmabstractgmlobjecttypesStage)] = instance
			if expIdent := stage.AixmabstractgmlobjecttypesStage.GetInstanceExportIdent(instance); expIdent != "" {
				identifierMap[expIdent] = instance
			}
			if extRef, isExt := stage.AixmabstractgmlobjecttypesStage.GetExternalExport(instance); isExt {
				if extRef.Alias != "" {
					identifierMap[extRef.Alias+"."+extRef.ExportIdent] = instance
				}
				if fileAlias, okAlias := importPathToFileAlias[extRef.ImportPath]; okAlias && fileAlias != "" {
					identifierMap[fileAlias+"."+extRef.ExportIdent] = instance
				}
			}
		}
	}
	if stage.AixmdatatypesStage != nil {
		for _, instance := range stage.AixmdatatypesStage.GetInstances() {
			identifierMap[instance.GongGetIdentifier(stage.AixmdatatypesStage)] = instance
			if expIdent := stage.AixmdatatypesStage.GetInstanceExportIdent(instance); expIdent != "" {
				identifierMap[expIdent] = instance
			}
			if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(instance); isExt {
				if extRef.Alias != "" {
					identifierMap[extRef.Alias+"."+extRef.ExportIdent] = instance
				}
				if fileAlias, okAlias := importPathToFileAlias[extRef.ImportPath]; okAlias && fileAlias != "" {
					identifierMap[fileAlias+"."+extRef.ExportIdent] = instance
				}
			}
		}
	}
	if stage.AixmfeaturesStage != nil {
		for _, instance := range stage.AixmfeaturesStage.GetInstances() {
			identifierMap[instance.GongGetIdentifier(stage.AixmfeaturesStage)] = instance
			if expIdent := stage.AixmfeaturesStage.GetInstanceExportIdent(instance); expIdent != "" {
				identifierMap[expIdent] = instance
			}
			if extRef, isExt := stage.AixmfeaturesStage.GetExternalExport(instance); isExt {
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
			identifierMap[strings.Replace(instance.GongGetIdentifier(stage), "__models__", "__navaid__", 1)] = instance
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
		} else if pkgAlias == "" || pkgAlias == "models" || pkgAlias == "navaid" || len(inFile.Imports) == 0 {
			pkgAlias = "models"
		}
		switch pkgAlias {
		case "xlink":
			switch ev.StructName {
			case "Xlink_SchemaElement":
				if ev.IsTombstone {
					if stage.XlinkStage != nil {
						stage.XlinkStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.XlinkStage.Xlink_SchemaElementOrder {
							stage.XlinkStage.Xlink_SchemaElementOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(xlink.Xlink_SchemaElement)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.XlinkStage != nil {
						stage.XlinkStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.XlinkStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			}
		case "gml":
			switch ev.StructName {
			case "AbstractFeatureMemberType":
				if ev.IsTombstone {
					if stage.GmlStage != nil {
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.GmlStage.AbstractFeatureMemberTypeOrder {
							stage.GmlStage.AbstractFeatureMemberTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(gml.AbstractFeatureMemberType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.GmlStage != nil {
						stage.GmlStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AbstractFeatureType":
				if ev.IsTombstone {
					if stage.GmlStage != nil {
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.GmlStage.AbstractFeatureTypeOrder {
							stage.GmlStage.AbstractFeatureTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(gml.AbstractFeatureType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.GmlStage != nil {
						stage.GmlStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AbstractGMLType":
				if ev.IsTombstone {
					if stage.GmlStage != nil {
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.GmlStage.AbstractGMLTypeOrder {
							stage.GmlStage.AbstractGMLTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(gml.AbstractGMLType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.GmlStage != nil {
						stage.GmlStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AbstractGeometricPrimitiveType":
				if ev.IsTombstone {
					if stage.GmlStage != nil {
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.GmlStage.AbstractGeometricPrimitiveTypeOrder {
							stage.GmlStage.AbstractGeometricPrimitiveTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(gml.AbstractGeometricPrimitiveType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.GmlStage != nil {
						stage.GmlStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AbstractGeometryType":
				if ev.IsTombstone {
					if stage.GmlStage != nil {
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.GmlStage.AbstractGeometryTypeOrder {
							stage.GmlStage.AbstractGeometryTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(gml.AbstractGeometryType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.GmlStage != nil {
						stage.GmlStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AbstractMetadataPropertyType":
				if ev.IsTombstone {
					if stage.GmlStage != nil {
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.GmlStage.AbstractMetadataPropertyTypeOrder {
							stage.GmlStage.AbstractMetadataPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(gml.AbstractMetadataPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.GmlStage != nil {
						stage.GmlStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AbstractTimeGeometricPrimitiveType":
				if ev.IsTombstone {
					if stage.GmlStage != nil {
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.GmlStage.AbstractTimeGeometricPrimitiveTypeOrder {
							stage.GmlStage.AbstractTimeGeometricPrimitiveTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(gml.AbstractTimeGeometricPrimitiveType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.GmlStage != nil {
						stage.GmlStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AbstractTimeObjectType":
				if ev.IsTombstone {
					if stage.GmlStage != nil {
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.GmlStage.AbstractTimeObjectTypeOrder {
							stage.GmlStage.AbstractTimeObjectTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(gml.AbstractTimeObjectType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.GmlStage != nil {
						stage.GmlStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AbstractTimePrimitiveType":
				if ev.IsTombstone {
					if stage.GmlStage != nil {
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.GmlStage.AbstractTimePrimitiveTypeOrder {
							stage.GmlStage.AbstractTimePrimitiveTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(gml.AbstractTimePrimitiveType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.GmlStage != nil {
						stage.GmlStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AbstractTimeSliceType":
				if ev.IsTombstone {
					if stage.GmlStage != nil {
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.GmlStage.AbstractTimeSliceTypeOrder {
							stage.GmlStage.AbstractTimeSliceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(gml.AbstractTimeSliceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.GmlStage != nil {
						stage.GmlStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "BoundingShapeType":
				if ev.IsTombstone {
					if stage.GmlStage != nil {
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.GmlStage.BoundingShapeTypeOrder {
							stage.GmlStage.BoundingShapeTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(gml.BoundingShapeType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.GmlStage != nil {
						stage.GmlStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeType":
				if ev.IsTombstone {
					if stage.GmlStage != nil {
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.GmlStage.CodeTypeOrder {
							stage.GmlStage.CodeTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(gml.CodeType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.GmlStage != nil {
						stage.GmlStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeWithAuthorityType":
				if ev.IsTombstone {
					if stage.GmlStage != nil {
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.GmlStage.CodeWithAuthorityTypeOrder {
							stage.GmlStage.CodeWithAuthorityTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(gml.CodeWithAuthorityType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.GmlStage != nil {
						stage.GmlStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "DirectPositionType":
				if ev.IsTombstone {
					if stage.GmlStage != nil {
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.GmlStage.DirectPositionTypeOrder {
							stage.GmlStage.DirectPositionTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(gml.DirectPositionType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.GmlStage != nil {
						stage.GmlStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "DynamicFeatureType":
				if ev.IsTombstone {
					if stage.GmlStage != nil {
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.GmlStage.DynamicFeatureTypeOrder {
							stage.GmlStage.DynamicFeatureTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(gml.DynamicFeatureType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.GmlStage != nil {
						stage.GmlStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "EnvelopeType":
				if ev.IsTombstone {
					if stage.GmlStage != nil {
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.GmlStage.EnvelopeTypeOrder {
							stage.GmlStage.EnvelopeTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(gml.EnvelopeType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.GmlStage != nil {
						stage.GmlStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "PointType":
				if ev.IsTombstone {
					if stage.GmlStage != nil {
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.GmlStage.PointTypeOrder {
							stage.GmlStage.PointTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(gml.PointType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.GmlStage != nil {
						stage.GmlStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "TimeInstantType":
				if ev.IsTombstone {
					if stage.GmlStage != nil {
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.GmlStage.TimeInstantTypeOrder {
							stage.GmlStage.TimeInstantTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(gml.TimeInstantType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.GmlStage != nil {
						stage.GmlStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "TimePeriodType":
				if ev.IsTombstone {
					if stage.GmlStage != nil {
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.GmlStage.TimePeriodTypeOrder {
							stage.GmlStage.TimePeriodTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(gml.TimePeriodType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.GmlStage != nil {
						stage.GmlStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "TimePositionType":
				if ev.IsTombstone {
					if stage.GmlStage != nil {
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.GmlStage.TimePositionTypeOrder {
							stage.GmlStage.TimePositionTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(gml.TimePositionType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.GmlStage != nil {
						stage.GmlStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "TimePrimitivePropertyType":
				if ev.IsTombstone {
					if stage.GmlStage != nil {
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.GmlStage.TimePrimitivePropertyTypeOrder {
							stage.GmlStage.TimePrimitivePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(gml.TimePrimitivePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.GmlStage != nil {
						stage.GmlStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			}
		case "aixmabstractgmlobjecttypes":
			switch ev.StructName {
			case "AbstractAIXMFeatureBaseType":
				if ev.IsTombstone {
					if stage.AixmabstractgmlobjecttypesStage != nil {
						stage.AixmabstractgmlobjecttypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmabstractgmlobjecttypesStage.AbstractAIXMFeatureBaseTypeOrder {
							stage.AixmabstractgmlobjecttypesStage.AbstractAIXMFeatureBaseTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmabstractgmlobjecttypes.AbstractAIXMFeatureBaseType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmabstractgmlobjecttypesStage != nil {
						stage.AixmabstractgmlobjecttypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmabstractgmlobjecttypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AbstractAIXMFeatureType":
				if ev.IsTombstone {
					if stage.AixmabstractgmlobjecttypesStage != nil {
						stage.AixmabstractgmlobjecttypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmabstractgmlobjecttypesStage.AbstractAIXMFeatureTypeOrder {
							stage.AixmabstractgmlobjecttypesStage.AbstractAIXMFeatureTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmabstractgmlobjecttypes.AbstractAIXMFeatureType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmabstractgmlobjecttypesStage != nil {
						stage.AixmabstractgmlobjecttypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmabstractgmlobjecttypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AbstractAIXMMessageBaseType":
				if ev.IsTombstone {
					if stage.AixmabstractgmlobjecttypesStage != nil {
						stage.AixmabstractgmlobjecttypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmabstractgmlobjecttypesStage.AbstractAIXMMessageBaseTypeOrder {
							stage.AixmabstractgmlobjecttypesStage.AbstractAIXMMessageBaseTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmabstractgmlobjecttypes.AbstractAIXMMessageBaseType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmabstractgmlobjecttypesStage != nil {
						stage.AixmabstractgmlobjecttypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmabstractgmlobjecttypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AbstractAIXMMessageType":
				if ev.IsTombstone {
					if stage.AixmabstractgmlobjecttypesStage != nil {
						stage.AixmabstractgmlobjecttypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmabstractgmlobjecttypesStage.AbstractAIXMMessageTypeOrder {
							stage.AixmabstractgmlobjecttypesStage.AbstractAIXMMessageTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmabstractgmlobjecttypes.AbstractAIXMMessageType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmabstractgmlobjecttypesStage != nil {
						stage.AixmabstractgmlobjecttypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmabstractgmlobjecttypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AbstractAIXMObjectType":
				if ev.IsTombstone {
					if stage.AixmabstractgmlobjecttypesStage != nil {
						stage.AixmabstractgmlobjecttypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmabstractgmlobjecttypesStage.AbstractAIXMObjectTypeOrder {
							stage.AixmabstractgmlobjecttypesStage.AbstractAIXMObjectTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmabstractgmlobjecttypes.AbstractAIXMObjectType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmabstractgmlobjecttypesStage != nil {
						stage.AixmabstractgmlobjecttypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmabstractgmlobjecttypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AbstractAIXMPropertyType":
				if ev.IsTombstone {
					if stage.AixmabstractgmlobjecttypesStage != nil {
						stage.AixmabstractgmlobjecttypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmabstractgmlobjecttypesStage.AbstractAIXMPropertyTypeOrder {
							stage.AixmabstractgmlobjecttypesStage.AbstractAIXMPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmabstractgmlobjecttypes.AbstractAIXMPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmabstractgmlobjecttypesStage != nil {
						stage.AixmabstractgmlobjecttypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmabstractgmlobjecttypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AbstractAIXMTimeSliceBaseType":
				if ev.IsTombstone {
					if stage.AixmabstractgmlobjecttypesStage != nil {
						stage.AixmabstractgmlobjecttypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmabstractgmlobjecttypesStage.AbstractAIXMTimeSliceBaseTypeOrder {
							stage.AixmabstractgmlobjecttypesStage.AbstractAIXMTimeSliceBaseTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmabstractgmlobjecttypes.AbstractAIXMTimeSliceBaseType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmabstractgmlobjecttypesStage != nil {
						stage.AixmabstractgmlobjecttypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmabstractgmlobjecttypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AbstractAIXMTimeSliceType":
				if ev.IsTombstone {
					if stage.AixmabstractgmlobjecttypesStage != nil {
						stage.AixmabstractgmlobjecttypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmabstractgmlobjecttypesStage.AbstractAIXMTimeSliceTypeOrder {
							stage.AixmabstractgmlobjecttypesStage.AbstractAIXMTimeSliceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmabstractgmlobjecttypes.AbstractAIXMTimeSliceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmabstractgmlobjecttypesStage != nil {
						stage.AixmabstractgmlobjecttypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmabstractgmlobjecttypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AbstractExtensionType":
				if ev.IsTombstone {
					if stage.AixmabstractgmlobjecttypesStage != nil {
						stage.AixmabstractgmlobjecttypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmabstractgmlobjecttypesStage.AbstractExtensionTypeOrder {
							stage.AixmabstractgmlobjecttypesStage.AbstractExtensionTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmabstractgmlobjecttypes.AbstractExtensionType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmabstractgmlobjecttypesStage != nil {
						stage.AixmabstractgmlobjecttypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmabstractgmlobjecttypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "FeatureMetadataPropertyType":
				if ev.IsTombstone {
					if stage.AixmabstractgmlobjecttypesStage != nil {
						stage.AixmabstractgmlobjecttypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmabstractgmlobjecttypesStage.FeatureMetadataPropertyTypeOrder {
							stage.AixmabstractgmlobjecttypesStage.FeatureMetadataPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmabstractgmlobjecttypes.FeatureMetadataPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmabstractgmlobjecttypesStage != nil {
						stage.AixmabstractgmlobjecttypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmabstractgmlobjecttypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "FeatureTimeSliceMetadataPropertyType":
				if ev.IsTombstone {
					if stage.AixmabstractgmlobjecttypesStage != nil {
						stage.AixmabstractgmlobjecttypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmabstractgmlobjecttypesStage.FeatureTimeSliceMetadataPropertyTypeOrder {
							stage.AixmabstractgmlobjecttypesStage.FeatureTimeSliceMetadataPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmabstractgmlobjecttypes.FeatureTimeSliceMetadataPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmabstractgmlobjecttypesStage != nil {
						stage.AixmabstractgmlobjecttypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmabstractgmlobjecttypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "MessageMetadataPropertyType":
				if ev.IsTombstone {
					if stage.AixmabstractgmlobjecttypesStage != nil {
						stage.AixmabstractgmlobjecttypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmabstractgmlobjecttypesStage.MessageMetadataPropertyTypeOrder {
							stage.AixmabstractgmlobjecttypesStage.MessageMetadataPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmabstractgmlobjecttypes.MessageMetadataPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmabstractgmlobjecttypesStage != nil {
						stage.AixmabstractgmlobjecttypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmabstractgmlobjecttypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			}
		case "aixmdatatypes":
			switch ev.StructName {
			case "CodeAirspacePointPositionType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeAirspacePointPositionTypeOrder {
							stage.AixmdatatypesStage.CodeAirspacePointPositionTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeAirspacePointPositionType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeAirspacePointRoleType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeAirspacePointRoleTypeOrder {
							stage.AixmdatatypesStage.CodeAirspacePointRoleTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeAirspacePointRoleType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeAltitudeUseType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeAltitudeUseTypeOrder {
							stage.AixmdatatypesStage.CodeAltitudeUseTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeAltitudeUseType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeAuralMorseType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeAuralMorseTypeOrder {
							stage.AixmdatatypesStage.CodeAuralMorseTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeAuralMorseType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeAuthorityRoleType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeAuthorityRoleTypeOrder {
							stage.AixmdatatypesStage.CodeAuthorityRoleTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeAuthorityRoleType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeBearingType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeBearingTypeOrder {
							stage.AixmdatatypesStage.CodeBearingTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeBearingType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeCardinalDirectionType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeCardinalDirectionTypeOrder {
							stage.AixmdatatypesStage.CodeCardinalDirectionTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeCardinalDirectionType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeCheckpointCategoryType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeCheckpointCategoryTypeOrder {
							stage.AixmdatatypesStage.CodeCheckpointCategoryTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeCheckpointCategoryType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeCourseQualityILSType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeCourseQualityILSTypeOrder {
							stage.AixmdatatypesStage.CodeCourseQualityILSTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeCourseQualityILSType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeDMEChannelType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeDMEChannelTypeOrder {
							stage.AixmdatatypesStage.CodeDMEChannelTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeDMEChannelType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeDMEType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeDMETypeOrder {
							stage.AixmdatatypesStage.CodeDMETypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeDMEType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeDayType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeDayTypeOrder {
							stage.AixmdatatypesStage.CodeDayTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeDayType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeDesignatedPointDesignatorType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeDesignatedPointDesignatorTypeOrder {
							stage.AixmdatatypesStage.CodeDesignatedPointDesignatorTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeDesignatedPointDesignatorType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeDesignatedPointType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeDesignatedPointTypeOrder {
							stage.AixmdatatypesStage.CodeDesignatedPointTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeDesignatedPointType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeDirectionReferenceType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeDirectionReferenceTypeOrder {
							stage.AixmdatatypesStage.CodeDirectionReferenceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeDirectionReferenceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeDistanceIndicationType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeDistanceIndicationTypeOrder {
							stage.AixmdatatypesStage.CodeDistanceIndicationTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeDistanceIndicationType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeEmissionBandType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeEmissionBandTypeOrder {
							stage.AixmdatatypesStage.CodeEmissionBandTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeEmissionBandType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeILSBackCourseType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeILSBackCourseTypeOrder {
							stage.AixmdatatypesStage.CodeILSBackCourseTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeILSBackCourseType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeIntegrityLevelILSType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeIntegrityLevelILSTypeOrder {
							stage.AixmdatatypesStage.CodeIntegrityLevelILSTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeIntegrityLevelILSType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeMLSAzimuthType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeMLSAzimuthTypeOrder {
							stage.AixmdatatypesStage.CodeMLSAzimuthTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeMLSAzimuthType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeMLSChannelType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeMLSChannelTypeOrder {
							stage.AixmdatatypesStage.CodeMLSChannelTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeMLSChannelType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeMarkerBeaconSignalType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeMarkerBeaconSignalTypeOrder {
							stage.AixmdatatypesStage.CodeMarkerBeaconSignalTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeMarkerBeaconSignalType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeNDBUsageType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeNDBUsageTypeOrder {
							stage.AixmdatatypesStage.CodeNDBUsageTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeNDBUsageType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeNavaidDesignatorType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeNavaidDesignatorTypeOrder {
							stage.AixmdatatypesStage.CodeNavaidDesignatorTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeNavaidDesignatorType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeNavaidPurposeType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeNavaidPurposeTypeOrder {
							stage.AixmdatatypesStage.CodeNavaidPurposeTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeNavaidPurposeType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeNavaidServiceType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeNavaidServiceTypeOrder {
							stage.AixmdatatypesStage.CodeNavaidServiceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeNavaidServiceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeNorthReferenceType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeNorthReferenceTypeOrder {
							stage.AixmdatatypesStage.CodeNorthReferenceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeNorthReferenceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeNotePurposeType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeNotePurposeTypeOrder {
							stage.AixmdatatypesStage.CodeNotePurposeTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeNotePurposeType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodePARType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodePARTypeOrder {
							stage.AixmdatatypesStage.CodePARTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodePARType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodePositionInILSType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodePositionInILSTypeOrder {
							stage.AixmdatatypesStage.CodePositionInILSTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodePositionInILSType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodePrimaryRadarType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodePrimaryRadarTypeOrder {
							stage.AixmdatatypesStage.CodePrimaryRadarTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodePrimaryRadarType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeRadarServiceType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeRadarServiceTypeOrder {
							stage.AixmdatatypesStage.CodeRadarServiceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeRadarServiceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeRadioEmissionType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeRadioEmissionTypeOrder {
							stage.AixmdatatypesStage.CodeRadioEmissionTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeRadioEmissionType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeRadioSignalType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeRadioSignalTypeOrder {
							stage.AixmdatatypesStage.CodeRadioSignalTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeRadioSignalType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeReflectorType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeReflectorTypeOrder {
							stage.AixmdatatypesStage.CodeReflectorTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeReflectorType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeSignalPerformanceILSType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeSignalPerformanceILSTypeOrder {
							stage.AixmdatatypesStage.CodeSignalPerformanceILSTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeSignalPerformanceILSType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeSpecialNavigationChainDesignatorType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeSpecialNavigationChainDesignatorTypeOrder {
							stage.AixmdatatypesStage.CodeSpecialNavigationChainDesignatorTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeSpecialNavigationChainDesignatorType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeSpecialNavigationStationType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeSpecialNavigationStationTypeOrder {
							stage.AixmdatatypesStage.CodeSpecialNavigationStationTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeSpecialNavigationStationType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeSpecialNavigationSystemType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeSpecialNavigationSystemTypeOrder {
							stage.AixmdatatypesStage.CodeSpecialNavigationSystemTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeSpecialNavigationSystemType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeStandbyPowerType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeStandbyPowerTypeOrder {
							stage.AixmdatatypesStage.CodeStandbyPowerTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeStandbyPowerType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeStatusNavaidType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeStatusNavaidTypeOrder {
							stage.AixmdatatypesStage.CodeStatusNavaidTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeStatusNavaidType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeTACANChannelType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeTACANChannelTypeOrder {
							stage.AixmdatatypesStage.CodeTACANChannelTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeTACANChannelType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeTelecomNetworkType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeTelecomNetworkTypeOrder {
							stage.AixmdatatypesStage.CodeTelecomNetworkTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeTelecomNetworkType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeTimeEventCombinationType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeTimeEventCombinationTypeOrder {
							stage.AixmdatatypesStage.CodeTimeEventCombinationTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeTimeEventCombinationType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeTimeEventType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeTimeEventTypeOrder {
							stage.AixmdatatypesStage.CodeTimeEventTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeTimeEventType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeTimeReferenceType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeTimeReferenceTypeOrder {
							stage.AixmdatatypesStage.CodeTimeReferenceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeTimeReferenceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeTransponderType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeTransponderTypeOrder {
							stage.AixmdatatypesStage.CodeTransponderTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeTransponderType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeVORType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeVORTypeOrder {
							stage.AixmdatatypesStage.CodeVORTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeVORType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeVerticalDatumType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeVerticalDatumTypeOrder {
							stage.AixmdatatypesStage.CodeVerticalDatumTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeVerticalDatumType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeVerticalReferenceType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeVerticalReferenceTypeOrder {
							stage.AixmdatatypesStage.CodeVerticalReferenceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeVerticalReferenceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeYesNoType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeYesNoTypeOrder {
							stage.AixmdatatypesStage.CodeYesNoTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeYesNoType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "DateMonthDayType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.DateMonthDayTypeOrder {
							stage.AixmdatatypesStage.DateMonthDayTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.DateMonthDayType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "DateYearType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.DateYearTypeOrder {
							stage.AixmdatatypesStage.DateYearTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.DateYearType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "NoSequenceType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.NoSequenceTypeOrder {
							stage.AixmdatatypesStage.NoSequenceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.NoSequenceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "TextAddressType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.TextAddressTypeOrder {
							stage.AixmdatatypesStage.TextAddressTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.TextAddressType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "TextDesignatorType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.TextDesignatorTypeOrder {
							stage.AixmdatatypesStage.TextDesignatorTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.TextDesignatorType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "TextNameType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.TextNameTypeOrder {
							stage.AixmdatatypesStage.TextNameTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.TextNameType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "TextNoteType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.TextNoteTypeOrder {
							stage.AixmdatatypesStage.TextNoteTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.TextNoteType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "TextPhoneType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.TextPhoneTypeOrder {
							stage.AixmdatatypesStage.TextPhoneTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.TextPhoneType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "TextPropertyNameType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.TextPropertyNameTypeOrder {
							stage.AixmdatatypesStage.TextPropertyNameTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.TextPropertyNameType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "TimeType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.TimeTypeOrder {
							stage.AixmdatatypesStage.TimeTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.TimeType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ValAngleType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.ValAngleTypeOrder {
							stage.AixmdatatypesStage.ValAngleTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.ValAngleType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ValBearingType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.ValBearingTypeOrder {
							stage.AixmdatatypesStage.ValBearingTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.ValBearingType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ValDistanceSignedType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.ValDistanceSignedTypeOrder {
							stage.AixmdatatypesStage.ValDistanceSignedTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.ValDistanceSignedType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ValDistanceType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.ValDistanceTypeOrder {
							stage.AixmdatatypesStage.ValDistanceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.ValDistanceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ValDistanceVerticalType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.ValDistanceVerticalTypeOrder {
							stage.AixmdatatypesStage.ValDistanceVerticalTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.ValDistanceVerticalType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ValDurationType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.ValDurationTypeOrder {
							stage.AixmdatatypesStage.ValDurationTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.ValDurationType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ValFrequencyType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.ValFrequencyTypeOrder {
							stage.AixmdatatypesStage.ValFrequencyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.ValFrequencyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ValMagneticVariationType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.ValMagneticVariationTypeOrder {
							stage.AixmdatatypesStage.ValMagneticVariationTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.ValMagneticVariationType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			}
		case "aixmfeatures":
			switch ev.StructName {
			case "A_extension":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.A_extensionOrder {
							stage.AixmfeaturesStage.A_extensionOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.A_extension)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "A_extension_1":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.A_extension_1Order {
							stage.AixmfeaturesStage.A_extension_1Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.A_extension_1)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "A_extension_10":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.A_extension_10Order {
							stage.AixmfeaturesStage.A_extension_10Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.A_extension_10)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "A_extension_11":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.A_extension_11Order {
							stage.AixmfeaturesStage.A_extension_11Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.A_extension_11)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "A_extension_12":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.A_extension_12Order {
							stage.AixmfeaturesStage.A_extension_12Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.A_extension_12)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "A_extension_13":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.A_extension_13Order {
							stage.AixmfeaturesStage.A_extension_13Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.A_extension_13)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "A_extension_14":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.A_extension_14Order {
							stage.AixmfeaturesStage.A_extension_14Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.A_extension_14)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "A_extension_15":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.A_extension_15Order {
							stage.AixmfeaturesStage.A_extension_15Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.A_extension_15)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "A_extension_16":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.A_extension_16Order {
							stage.AixmfeaturesStage.A_extension_16Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.A_extension_16)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "A_extension_17":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.A_extension_17Order {
							stage.AixmfeaturesStage.A_extension_17Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.A_extension_17)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "A_extension_18":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.A_extension_18Order {
							stage.AixmfeaturesStage.A_extension_18Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.A_extension_18)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "A_extension_19":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.A_extension_19Order {
							stage.AixmfeaturesStage.A_extension_19Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.A_extension_19)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "A_extension_2":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.A_extension_2Order {
							stage.AixmfeaturesStage.A_extension_2Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.A_extension_2)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "A_extension_20":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.A_extension_20Order {
							stage.AixmfeaturesStage.A_extension_20Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.A_extension_20)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "A_extension_21":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.A_extension_21Order {
							stage.AixmfeaturesStage.A_extension_21Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.A_extension_21)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "A_extension_22":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.A_extension_22Order {
							stage.AixmfeaturesStage.A_extension_22Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.A_extension_22)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "A_extension_23":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.A_extension_23Order {
							stage.AixmfeaturesStage.A_extension_23Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.A_extension_23)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "A_extension_24":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.A_extension_24Order {
							stage.AixmfeaturesStage.A_extension_24Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.A_extension_24)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "A_extension_25":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.A_extension_25Order {
							stage.AixmfeaturesStage.A_extension_25Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.A_extension_25)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "A_extension_26":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.A_extension_26Order {
							stage.AixmfeaturesStage.A_extension_26Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.A_extension_26)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "A_extension_27":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.A_extension_27Order {
							stage.AixmfeaturesStage.A_extension_27Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.A_extension_27)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "A_extension_28":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.A_extension_28Order {
							stage.AixmfeaturesStage.A_extension_28Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.A_extension_28)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "A_extension_29":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.A_extension_29Order {
							stage.AixmfeaturesStage.A_extension_29Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.A_extension_29)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "A_extension_3":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.A_extension_3Order {
							stage.AixmfeaturesStage.A_extension_3Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.A_extension_3)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "A_extension_30":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.A_extension_30Order {
							stage.AixmfeaturesStage.A_extension_30Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.A_extension_30)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "A_extension_31":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.A_extension_31Order {
							stage.AixmfeaturesStage.A_extension_31Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.A_extension_31)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "A_extension_32":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.A_extension_32Order {
							stage.AixmfeaturesStage.A_extension_32Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.A_extension_32)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "A_extension_33":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.A_extension_33Order {
							stage.AixmfeaturesStage.A_extension_33Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.A_extension_33)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "A_extension_34":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.A_extension_34Order {
							stage.AixmfeaturesStage.A_extension_34Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.A_extension_34)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "A_extension_35":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.A_extension_35Order {
							stage.AixmfeaturesStage.A_extension_35Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.A_extension_35)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "A_extension_36":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.A_extension_36Order {
							stage.AixmfeaturesStage.A_extension_36Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.A_extension_36)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "A_extension_37":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.A_extension_37Order {
							stage.AixmfeaturesStage.A_extension_37Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.A_extension_37)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "A_extension_38":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.A_extension_38Order {
							stage.AixmfeaturesStage.A_extension_38Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.A_extension_38)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "A_extension_39":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.A_extension_39Order {
							stage.AixmfeaturesStage.A_extension_39Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.A_extension_39)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "A_extension_4":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.A_extension_4Order {
							stage.AixmfeaturesStage.A_extension_4Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.A_extension_4)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "A_extension_40":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.A_extension_40Order {
							stage.AixmfeaturesStage.A_extension_40Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.A_extension_40)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "A_extension_41":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.A_extension_41Order {
							stage.AixmfeaturesStage.A_extension_41Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.A_extension_41)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "A_extension_5":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.A_extension_5Order {
							stage.AixmfeaturesStage.A_extension_5Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.A_extension_5)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "A_extension_6":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.A_extension_6Order {
							stage.AixmfeaturesStage.A_extension_6Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.A_extension_6)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "A_extension_7":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.A_extension_7Order {
							stage.AixmfeaturesStage.A_extension_7Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.A_extension_7)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "A_extension_8":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.A_extension_8Order {
							stage.AixmfeaturesStage.A_extension_8Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.A_extension_8)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "A_extension_9":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.A_extension_9Order {
							stage.AixmfeaturesStage.A_extension_9Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.A_extension_9)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AbstractNavaidEquipmentType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.AbstractNavaidEquipmentTypeOrder {
							stage.AixmfeaturesStage.AbstractNavaidEquipmentTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.AbstractNavaidEquipmentType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AbstractNavigationSystemCheckpointType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.AbstractNavigationSystemCheckpointTypeOrder {
							stage.AixmfeaturesStage.AbstractNavigationSystemCheckpointTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.AbstractNavigationSystemCheckpointType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AbstractPropertiesWithScheduleType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.AbstractPropertiesWithScheduleTypeOrder {
							stage.AixmfeaturesStage.AbstractPropertiesWithScheduleTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.AbstractPropertiesWithScheduleType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AbstractRadarEquipmentType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.AbstractRadarEquipmentTypeOrder {
							stage.AixmfeaturesStage.AbstractRadarEquipmentTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.AbstractRadarEquipmentType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AbstractSurveillanceRadarType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.AbstractSurveillanceRadarTypeOrder {
							stage.AixmfeaturesStage.AbstractSurveillanceRadarTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.AbstractSurveillanceRadarType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AirportHeliportPropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.AirportHeliportPropertyTypeOrder {
							stage.AixmfeaturesStage.AirportHeliportPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.AirportHeliportPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AirspacePropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.AirspacePropertyTypeOrder {
							stage.AixmfeaturesStage.AirspacePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.AirspacePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AngleIndicationTimeSlicePropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.AngleIndicationTimeSlicePropertyTypeOrder {
							stage.AixmfeaturesStage.AngleIndicationTimeSlicePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.AngleIndicationTimeSlicePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AngleIndicationTimeSliceType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.AngleIndicationTimeSliceTypeOrder {
							stage.AixmfeaturesStage.AngleIndicationTimeSliceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.AngleIndicationTimeSliceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AngleIndicationType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.AngleIndicationTypeOrder {
							stage.AixmfeaturesStage.AngleIndicationTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.AngleIndicationType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AuthorityForNavaidEquipmentPropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.AuthorityForNavaidEquipmentPropertyTypeOrder {
							stage.AixmfeaturesStage.AuthorityForNavaidEquipmentPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.AuthorityForNavaidEquipmentPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AuthorityForNavaidEquipmentType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.AuthorityForNavaidEquipmentTypeOrder {
							stage.AixmfeaturesStage.AuthorityForNavaidEquipmentTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.AuthorityForNavaidEquipmentType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AuthorityForSpecialNavigationStationPropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.AuthorityForSpecialNavigationStationPropertyTypeOrder {
							stage.AixmfeaturesStage.AuthorityForSpecialNavigationStationPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.AuthorityForSpecialNavigationStationPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AuthorityForSpecialNavigationStationType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.AuthorityForSpecialNavigationStationTypeOrder {
							stage.AixmfeaturesStage.AuthorityForSpecialNavigationStationTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.AuthorityForSpecialNavigationStationType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AuthorityForSpecialNavigationSystemPropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.AuthorityForSpecialNavigationSystemPropertyTypeOrder {
							stage.AixmfeaturesStage.AuthorityForSpecialNavigationSystemPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.AuthorityForSpecialNavigationSystemPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AuthorityForSpecialNavigationSystemType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.AuthorityForSpecialNavigationSystemTypeOrder {
							stage.AixmfeaturesStage.AuthorityForSpecialNavigationSystemTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.AuthorityForSpecialNavigationSystemType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AzimuthTimeSlicePropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.AzimuthTimeSlicePropertyTypeOrder {
							stage.AixmfeaturesStage.AzimuthTimeSlicePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.AzimuthTimeSlicePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AzimuthTimeSliceType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.AzimuthTimeSliceTypeOrder {
							stage.AixmfeaturesStage.AzimuthTimeSliceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.AzimuthTimeSliceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AzimuthType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.AzimuthTypeOrder {
							stage.AixmfeaturesStage.AzimuthTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.AzimuthType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CheckpointINSTimeSlicePropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.CheckpointINSTimeSlicePropertyTypeOrder {
							stage.AixmfeaturesStage.CheckpointINSTimeSlicePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.CheckpointINSTimeSlicePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CheckpointINSTimeSliceType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.CheckpointINSTimeSliceTypeOrder {
							stage.AixmfeaturesStage.CheckpointINSTimeSliceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.CheckpointINSTimeSliceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CheckpointINSType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.CheckpointINSTypeOrder {
							stage.AixmfeaturesStage.CheckpointINSTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.CheckpointINSType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CheckpointVORTimeSlicePropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.CheckpointVORTimeSlicePropertyTypeOrder {
							stage.AixmfeaturesStage.CheckpointVORTimeSlicePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.CheckpointVORTimeSlicePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CheckpointVORTimeSliceType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.CheckpointVORTimeSliceTypeOrder {
							stage.AixmfeaturesStage.CheckpointVORTimeSliceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.CheckpointVORTimeSliceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CheckpointVORType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.CheckpointVORTypeOrder {
							stage.AixmfeaturesStage.CheckpointVORTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.CheckpointVORType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ContactInformationPropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.ContactInformationPropertyTypeOrder {
							stage.AixmfeaturesStage.ContactInformationPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.ContactInformationPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ContactInformationType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.ContactInformationTypeOrder {
							stage.AixmfeaturesStage.ContactInformationTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.ContactInformationType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "DMETimeSlicePropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.DMETimeSlicePropertyTypeOrder {
							stage.AixmfeaturesStage.DMETimeSlicePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.DMETimeSlicePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "DMETimeSliceType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.DMETimeSliceTypeOrder {
							stage.AixmfeaturesStage.DMETimeSliceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.DMETimeSliceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "DMEType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.DMETypeOrder {
							stage.AixmfeaturesStage.DMETypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.DMEType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "DesignatedPointPropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.DesignatedPointPropertyTypeOrder {
							stage.AixmfeaturesStage.DesignatedPointPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.DesignatedPointPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "DesignatedPointTimeSlicePropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.DesignatedPointTimeSlicePropertyTypeOrder {
							stage.AixmfeaturesStage.DesignatedPointTimeSlicePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.DesignatedPointTimeSlicePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "DesignatedPointTimeSliceType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.DesignatedPointTimeSliceTypeOrder {
							stage.AixmfeaturesStage.DesignatedPointTimeSliceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.DesignatedPointTimeSliceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "DesignatedPointType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.DesignatedPointTypeOrder {
							stage.AixmfeaturesStage.DesignatedPointTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.DesignatedPointType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "DirectionFinderTimeSlicePropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.DirectionFinderTimeSlicePropertyTypeOrder {
							stage.AixmfeaturesStage.DirectionFinderTimeSlicePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.DirectionFinderTimeSlicePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "DirectionFinderTimeSliceType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.DirectionFinderTimeSliceTypeOrder {
							stage.AixmfeaturesStage.DirectionFinderTimeSliceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.DirectionFinderTimeSliceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "DirectionFinderType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.DirectionFinderTypeOrder {
							stage.AixmfeaturesStage.DirectionFinderTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.DirectionFinderType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "DistanceIndicationTimeSlicePropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.DistanceIndicationTimeSlicePropertyTypeOrder {
							stage.AixmfeaturesStage.DistanceIndicationTimeSlicePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.DistanceIndicationTimeSlicePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "DistanceIndicationTimeSliceType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.DistanceIndicationTimeSliceTypeOrder {
							stage.AixmfeaturesStage.DistanceIndicationTimeSliceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.DistanceIndicationTimeSliceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "DistanceIndicationType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.DistanceIndicationTypeOrder {
							stage.AixmfeaturesStage.DistanceIndicationTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.DistanceIndicationType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ElevatedPointPropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.ElevatedPointPropertyTypeOrder {
							stage.AixmfeaturesStage.ElevatedPointPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.ElevatedPointPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ElevatedPointType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.ElevatedPointTypeOrder {
							stage.AixmfeaturesStage.ElevatedPointTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.ElevatedPointType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ElevationTimeSlicePropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.ElevationTimeSlicePropertyTypeOrder {
							stage.AixmfeaturesStage.ElevationTimeSlicePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.ElevationTimeSlicePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ElevationTimeSliceType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.ElevationTimeSliceTypeOrder {
							stage.AixmfeaturesStage.ElevationTimeSliceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.ElevationTimeSliceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ElevationType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.ElevationTypeOrder {
							stage.AixmfeaturesStage.ElevationTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.ElevationType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "GlidepathTimeSlicePropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.GlidepathTimeSlicePropertyTypeOrder {
							stage.AixmfeaturesStage.GlidepathTimeSlicePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.GlidepathTimeSlicePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "GlidepathTimeSliceType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.GlidepathTimeSliceTypeOrder {
							stage.AixmfeaturesStage.GlidepathTimeSliceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.GlidepathTimeSliceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "GlidepathType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.GlidepathTypeOrder {
							stage.AixmfeaturesStage.GlidepathTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.GlidepathType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "InformationServicePropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.InformationServicePropertyTypeOrder {
							stage.AixmfeaturesStage.InformationServicePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.InformationServicePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "LinguisticNotePropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.LinguisticNotePropertyTypeOrder {
							stage.AixmfeaturesStage.LinguisticNotePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.LinguisticNotePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "LinguisticNoteType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.LinguisticNoteTypeOrder {
							stage.AixmfeaturesStage.LinguisticNoteTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.LinguisticNoteType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "LocalizerTimeSlicePropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.LocalizerTimeSlicePropertyTypeOrder {
							stage.AixmfeaturesStage.LocalizerTimeSlicePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.LocalizerTimeSlicePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "LocalizerTimeSliceType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.LocalizerTimeSliceTypeOrder {
							stage.AixmfeaturesStage.LocalizerTimeSliceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.LocalizerTimeSliceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "LocalizerType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.LocalizerTypeOrder {
							stage.AixmfeaturesStage.LocalizerTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.LocalizerType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "MarkerBeaconTimeSlicePropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.MarkerBeaconTimeSlicePropertyTypeOrder {
							stage.AixmfeaturesStage.MarkerBeaconTimeSlicePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.MarkerBeaconTimeSlicePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "MarkerBeaconTimeSliceType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.MarkerBeaconTimeSliceTypeOrder {
							stage.AixmfeaturesStage.MarkerBeaconTimeSliceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.MarkerBeaconTimeSliceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "MarkerBeaconType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.MarkerBeaconTypeOrder {
							stage.AixmfeaturesStage.MarkerBeaconTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.MarkerBeaconType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "NDBTimeSlicePropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.NDBTimeSlicePropertyTypeOrder {
							stage.AixmfeaturesStage.NDBTimeSlicePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.NDBTimeSlicePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "NDBTimeSliceType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.NDBTimeSliceTypeOrder {
							stage.AixmfeaturesStage.NDBTimeSliceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.NDBTimeSliceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "NDBType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.NDBTypeOrder {
							stage.AixmfeaturesStage.NDBTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.NDBType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "NavaidComponentPropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.NavaidComponentPropertyTypeOrder {
							stage.AixmfeaturesStage.NavaidComponentPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.NavaidComponentPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "NavaidComponentType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.NavaidComponentTypeOrder {
							stage.AixmfeaturesStage.NavaidComponentTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.NavaidComponentType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "NavaidEquipmentMonitoringPropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.NavaidEquipmentMonitoringPropertyTypeOrder {
							stage.AixmfeaturesStage.NavaidEquipmentMonitoringPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.NavaidEquipmentMonitoringPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "NavaidEquipmentMonitoringType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.NavaidEquipmentMonitoringTypeOrder {
							stage.AixmfeaturesStage.NavaidEquipmentMonitoringTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.NavaidEquipmentMonitoringType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "NavaidEquipmentPropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.NavaidEquipmentPropertyTypeOrder {
							stage.AixmfeaturesStage.NavaidEquipmentPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.NavaidEquipmentPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "NavaidOperationalStatusPropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.NavaidOperationalStatusPropertyTypeOrder {
							stage.AixmfeaturesStage.NavaidOperationalStatusPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.NavaidOperationalStatusPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "NavaidOperationalStatusType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.NavaidOperationalStatusTypeOrder {
							stage.AixmfeaturesStage.NavaidOperationalStatusTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.NavaidOperationalStatusType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "NavaidPropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.NavaidPropertyTypeOrder {
							stage.AixmfeaturesStage.NavaidPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.NavaidPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "NavaidTimeSlicePropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.NavaidTimeSlicePropertyTypeOrder {
							stage.AixmfeaturesStage.NavaidTimeSlicePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.NavaidTimeSlicePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "NavaidTimeSliceType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.NavaidTimeSliceTypeOrder {
							stage.AixmfeaturesStage.NavaidTimeSliceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.NavaidTimeSliceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "NavaidType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.NavaidTypeOrder {
							stage.AixmfeaturesStage.NavaidTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.NavaidType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "NotePropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.NotePropertyTypeOrder {
							stage.AixmfeaturesStage.NotePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.NotePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "NoteType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.NoteTypeOrder {
							stage.AixmfeaturesStage.NoteTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.NoteType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "OnlineContactPropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.OnlineContactPropertyTypeOrder {
							stage.AixmfeaturesStage.OnlineContactPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.OnlineContactPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "OnlineContactType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.OnlineContactTypeOrder {
							stage.AixmfeaturesStage.OnlineContactTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.OnlineContactType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "OrganisationAuthorityPropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.OrganisationAuthorityPropertyTypeOrder {
							stage.AixmfeaturesStage.OrganisationAuthorityPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.OrganisationAuthorityPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "PointPropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.PointPropertyTypeOrder {
							stage.AixmfeaturesStage.PointPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.PointPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "PointType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.PointTypeOrder {
							stage.AixmfeaturesStage.PointTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.PointType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "PostalAddressPropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.PostalAddressPropertyTypeOrder {
							stage.AixmfeaturesStage.PostalAddressPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.PostalAddressPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "PostalAddressType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.PostalAddressTypeOrder {
							stage.AixmfeaturesStage.PostalAddressTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.PostalAddressType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "PrecisionApproachRadarTimeSlicePropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.PrecisionApproachRadarTimeSlicePropertyTypeOrder {
							stage.AixmfeaturesStage.PrecisionApproachRadarTimeSlicePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.PrecisionApproachRadarTimeSlicePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "PrecisionApproachRadarTimeSliceType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.PrecisionApproachRadarTimeSliceTypeOrder {
							stage.AixmfeaturesStage.PrecisionApproachRadarTimeSliceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.PrecisionApproachRadarTimeSliceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "PrecisionApproachRadarType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.PrecisionApproachRadarTypeOrder {
							stage.AixmfeaturesStage.PrecisionApproachRadarTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.PrecisionApproachRadarType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "PrimarySurveillanceRadarTimeSlicePropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.PrimarySurveillanceRadarTimeSlicePropertyTypeOrder {
							stage.AixmfeaturesStage.PrimarySurveillanceRadarTimeSlicePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.PrimarySurveillanceRadarTimeSlicePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "PrimarySurveillanceRadarTimeSliceType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.PrimarySurveillanceRadarTimeSliceTypeOrder {
							stage.AixmfeaturesStage.PrimarySurveillanceRadarTimeSliceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.PrimarySurveillanceRadarTimeSliceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "PrimarySurveillanceRadarType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.PrimarySurveillanceRadarTypeOrder {
							stage.AixmfeaturesStage.PrimarySurveillanceRadarTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.PrimarySurveillanceRadarType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "RadarComponentPropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.RadarComponentPropertyTypeOrder {
							stage.AixmfeaturesStage.RadarComponentPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.RadarComponentPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "RadarComponentType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.RadarComponentTypeOrder {
							stage.AixmfeaturesStage.RadarComponentTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.RadarComponentType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "RadarEquipmentPropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.RadarEquipmentPropertyTypeOrder {
							stage.AixmfeaturesStage.RadarEquipmentPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.RadarEquipmentPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "RadarSystemTimeSlicePropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.RadarSystemTimeSlicePropertyTypeOrder {
							stage.AixmfeaturesStage.RadarSystemTimeSlicePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.RadarSystemTimeSlicePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "RadarSystemTimeSliceType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.RadarSystemTimeSliceTypeOrder {
							stage.AixmfeaturesStage.RadarSystemTimeSliceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.RadarSystemTimeSliceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "RadarSystemType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.RadarSystemTypeOrder {
							stage.AixmfeaturesStage.RadarSystemTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.RadarSystemType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ReflectorPropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.ReflectorPropertyTypeOrder {
							stage.AixmfeaturesStage.ReflectorPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.ReflectorPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ReflectorType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.ReflectorTypeOrder {
							stage.AixmfeaturesStage.ReflectorTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.ReflectorType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "RunwayCentrelinePointPropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.RunwayCentrelinePointPropertyTypeOrder {
							stage.AixmfeaturesStage.RunwayCentrelinePointPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.RunwayCentrelinePointPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "RunwayDirectionPropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.RunwayDirectionPropertyTypeOrder {
							stage.AixmfeaturesStage.RunwayDirectionPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.RunwayDirectionPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "RunwayPropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.RunwayPropertyTypeOrder {
							stage.AixmfeaturesStage.RunwayPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.RunwayPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "SDFTimeSlicePropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.SDFTimeSlicePropertyTypeOrder {
							stage.AixmfeaturesStage.SDFTimeSlicePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.SDFTimeSlicePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "SDFTimeSliceType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.SDFTimeSliceTypeOrder {
							stage.AixmfeaturesStage.SDFTimeSliceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.SDFTimeSliceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "SDFType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.SDFTypeOrder {
							stage.AixmfeaturesStage.SDFTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.SDFType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "SecondarySurveillanceRadarTimeSlicePropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.SecondarySurveillanceRadarTimeSlicePropertyTypeOrder {
							stage.AixmfeaturesStage.SecondarySurveillanceRadarTimeSlicePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.SecondarySurveillanceRadarTimeSlicePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "SecondarySurveillanceRadarTimeSliceType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.SecondarySurveillanceRadarTimeSliceTypeOrder {
							stage.AixmfeaturesStage.SecondarySurveillanceRadarTimeSliceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.SecondarySurveillanceRadarTimeSliceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "SecondarySurveillanceRadarType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.SecondarySurveillanceRadarTypeOrder {
							stage.AixmfeaturesStage.SecondarySurveillanceRadarTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.SecondarySurveillanceRadarType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "SignificantPointInAirspaceTimeSlicePropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.SignificantPointInAirspaceTimeSlicePropertyTypeOrder {
							stage.AixmfeaturesStage.SignificantPointInAirspaceTimeSlicePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.SignificantPointInAirspaceTimeSlicePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "SignificantPointInAirspaceTimeSliceType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.SignificantPointInAirspaceTimeSliceTypeOrder {
							stage.AixmfeaturesStage.SignificantPointInAirspaceTimeSliceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.SignificantPointInAirspaceTimeSliceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "SignificantPointInAirspaceType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.SignificantPointInAirspaceTypeOrder {
							stage.AixmfeaturesStage.SignificantPointInAirspaceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.SignificantPointInAirspaceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "SpecialNavigationStationStatusPropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.SpecialNavigationStationStatusPropertyTypeOrder {
							stage.AixmfeaturesStage.SpecialNavigationStationStatusPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.SpecialNavigationStationStatusPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "SpecialNavigationStationStatusType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.SpecialNavigationStationStatusTypeOrder {
							stage.AixmfeaturesStage.SpecialNavigationStationStatusTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.SpecialNavigationStationStatusType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "SpecialNavigationStationTimeSlicePropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.SpecialNavigationStationTimeSlicePropertyTypeOrder {
							stage.AixmfeaturesStage.SpecialNavigationStationTimeSlicePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.SpecialNavigationStationTimeSlicePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "SpecialNavigationStationTimeSliceType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.SpecialNavigationStationTimeSliceTypeOrder {
							stage.AixmfeaturesStage.SpecialNavigationStationTimeSliceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.SpecialNavigationStationTimeSliceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "SpecialNavigationStationType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.SpecialNavigationStationTypeOrder {
							stage.AixmfeaturesStage.SpecialNavigationStationTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.SpecialNavigationStationType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "SpecialNavigationSystemPropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.SpecialNavigationSystemPropertyTypeOrder {
							stage.AixmfeaturesStage.SpecialNavigationSystemPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.SpecialNavigationSystemPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "SpecialNavigationSystemTimeSlicePropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.SpecialNavigationSystemTimeSlicePropertyTypeOrder {
							stage.AixmfeaturesStage.SpecialNavigationSystemTimeSlicePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.SpecialNavigationSystemTimeSlicePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "SpecialNavigationSystemTimeSliceType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.SpecialNavigationSystemTimeSliceTypeOrder {
							stage.AixmfeaturesStage.SpecialNavigationSystemTimeSliceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.SpecialNavigationSystemTimeSliceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "SpecialNavigationSystemType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.SpecialNavigationSystemTypeOrder {
							stage.AixmfeaturesStage.SpecialNavigationSystemTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.SpecialNavigationSystemType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "SurveillanceGroundStationPropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.SurveillanceGroundStationPropertyTypeOrder {
							stage.AixmfeaturesStage.SurveillanceGroundStationPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.SurveillanceGroundStationPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "SurveillanceGroundStationType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.SurveillanceGroundStationTypeOrder {
							stage.AixmfeaturesStage.SurveillanceGroundStationTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.SurveillanceGroundStationType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "TACANTimeSlicePropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.TACANTimeSlicePropertyTypeOrder {
							stage.AixmfeaturesStage.TACANTimeSlicePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.TACANTimeSlicePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "TACANTimeSliceType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.TACANTimeSliceTypeOrder {
							stage.AixmfeaturesStage.TACANTimeSliceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.TACANTimeSliceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "TACANType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.TACANTypeOrder {
							stage.AixmfeaturesStage.TACANTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.TACANType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "TelephoneContactPropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.TelephoneContactPropertyTypeOrder {
							stage.AixmfeaturesStage.TelephoneContactPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.TelephoneContactPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "TelephoneContactType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.TelephoneContactTypeOrder {
							stage.AixmfeaturesStage.TelephoneContactTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.TelephoneContactType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "TimesheetPropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.TimesheetPropertyTypeOrder {
							stage.AixmfeaturesStage.TimesheetPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.TimesheetPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "TimesheetType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.TimesheetTypeOrder {
							stage.AixmfeaturesStage.TimesheetTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.TimesheetType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "TouchDownLiftOffPropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.TouchDownLiftOffPropertyTypeOrder {
							stage.AixmfeaturesStage.TouchDownLiftOffPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.TouchDownLiftOffPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "UnitPropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.UnitPropertyTypeOrder {
							stage.AixmfeaturesStage.UnitPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.UnitPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "VORPropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.VORPropertyTypeOrder {
							stage.AixmfeaturesStage.VORPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.VORPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "VORTimeSlicePropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.VORTimeSlicePropertyTypeOrder {
							stage.AixmfeaturesStage.VORTimeSlicePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.VORTimeSlicePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "VORTimeSliceType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.VORTimeSliceTypeOrder {
							stage.AixmfeaturesStage.VORTimeSliceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.VORTimeSliceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "VORType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.VORTypeOrder {
							stage.AixmfeaturesStage.VORTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.VORType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			}
		case "models":
			switch ev.StructName {
			case "AIXMBasicMessage":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AIXMBasicMessageOrder {
							stage.AIXMBasicMessageOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(AIXMBasicMessage)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AIXMBasicMessageType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AIXMBasicMessageTypeOrder {
							stage.AIXMBasicMessageTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(AIXMBasicMessageType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "BasicMessageMemberAIXMPropertyType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.BasicMessageMemberAIXMPropertyTypeOrder {
							stage.BasicMessageMemberAIXMPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(BasicMessageMemberAIXMPropertyType)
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
		case *xlink.Xlink_SchemaElement:
			if stage.XlinkStage != nil {
				__gong__stageExportedInit(preInst, stage.XlinkStage, localIdent, expIdent, preserveOrder)
			}
		case *gml.AbstractFeatureMemberType:
			if stage.GmlStage != nil {
				__gong__stageExportedInit(preInst, stage.GmlStage, localIdent, expIdent, preserveOrder)
			}
		case *gml.AbstractFeatureType:
			if stage.GmlStage != nil {
				__gong__stageExportedInit(preInst, stage.GmlStage, localIdent, expIdent, preserveOrder)
			}
		case *gml.AbstractGMLType:
			if stage.GmlStage != nil {
				__gong__stageExportedInit(preInst, stage.GmlStage, localIdent, expIdent, preserveOrder)
			}
		case *gml.AbstractGeometricPrimitiveType:
			if stage.GmlStage != nil {
				__gong__stageExportedInit(preInst, stage.GmlStage, localIdent, expIdent, preserveOrder)
			}
		case *gml.AbstractGeometryType:
			if stage.GmlStage != nil {
				__gong__stageExportedInit(preInst, stage.GmlStage, localIdent, expIdent, preserveOrder)
			}
		case *gml.AbstractMetadataPropertyType:
			if stage.GmlStage != nil {
				__gong__stageExportedInit(preInst, stage.GmlStage, localIdent, expIdent, preserveOrder)
			}
		case *gml.AbstractTimeGeometricPrimitiveType:
			if stage.GmlStage != nil {
				__gong__stageExportedInit(preInst, stage.GmlStage, localIdent, expIdent, preserveOrder)
			}
		case *gml.AbstractTimeObjectType:
			if stage.GmlStage != nil {
				__gong__stageExportedInit(preInst, stage.GmlStage, localIdent, expIdent, preserveOrder)
			}
		case *gml.AbstractTimePrimitiveType:
			if stage.GmlStage != nil {
				__gong__stageExportedInit(preInst, stage.GmlStage, localIdent, expIdent, preserveOrder)
			}
		case *gml.AbstractTimeSliceType:
			if stage.GmlStage != nil {
				__gong__stageExportedInit(preInst, stage.GmlStage, localIdent, expIdent, preserveOrder)
			}
		case *gml.BoundingShapeType:
			if stage.GmlStage != nil {
				__gong__stageExportedInit(preInst, stage.GmlStage, localIdent, expIdent, preserveOrder)
			}
		case *gml.CodeType:
			if stage.GmlStage != nil {
				__gong__stageExportedInit(preInst, stage.GmlStage, localIdent, expIdent, preserveOrder)
			}
		case *gml.CodeWithAuthorityType:
			if stage.GmlStage != nil {
				__gong__stageExportedInit(preInst, stage.GmlStage, localIdent, expIdent, preserveOrder)
			}
		case *gml.DirectPositionType:
			if stage.GmlStage != nil {
				__gong__stageExportedInit(preInst, stage.GmlStage, localIdent, expIdent, preserveOrder)
			}
		case *gml.DynamicFeatureType:
			if stage.GmlStage != nil {
				__gong__stageExportedInit(preInst, stage.GmlStage, localIdent, expIdent, preserveOrder)
			}
		case *gml.EnvelopeType:
			if stage.GmlStage != nil {
				__gong__stageExportedInit(preInst, stage.GmlStage, localIdent, expIdent, preserveOrder)
			}
		case *gml.PointType:
			if stage.GmlStage != nil {
				__gong__stageExportedInit(preInst, stage.GmlStage, localIdent, expIdent, preserveOrder)
			}
		case *gml.TimeInstantType:
			if stage.GmlStage != nil {
				__gong__stageExportedInit(preInst, stage.GmlStage, localIdent, expIdent, preserveOrder)
			}
		case *gml.TimePeriodType:
			if stage.GmlStage != nil {
				__gong__stageExportedInit(preInst, stage.GmlStage, localIdent, expIdent, preserveOrder)
			}
		case *gml.TimePositionType:
			if stage.GmlStage != nil {
				__gong__stageExportedInit(preInst, stage.GmlStage, localIdent, expIdent, preserveOrder)
			}
		case *gml.TimePrimitivePropertyType:
			if stage.GmlStage != nil {
				__gong__stageExportedInit(preInst, stage.GmlStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmabstractgmlobjecttypes.AbstractAIXMFeatureBaseType:
			if stage.AixmabstractgmlobjecttypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmabstractgmlobjecttypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmabstractgmlobjecttypes.AbstractAIXMFeatureType:
			if stage.AixmabstractgmlobjecttypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmabstractgmlobjecttypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmabstractgmlobjecttypes.AbstractAIXMMessageBaseType:
			if stage.AixmabstractgmlobjecttypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmabstractgmlobjecttypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmabstractgmlobjecttypes.AbstractAIXMMessageType:
			if stage.AixmabstractgmlobjecttypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmabstractgmlobjecttypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmabstractgmlobjecttypes.AbstractAIXMObjectType:
			if stage.AixmabstractgmlobjecttypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmabstractgmlobjecttypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmabstractgmlobjecttypes.AbstractAIXMPropertyType:
			if stage.AixmabstractgmlobjecttypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmabstractgmlobjecttypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmabstractgmlobjecttypes.AbstractAIXMTimeSliceBaseType:
			if stage.AixmabstractgmlobjecttypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmabstractgmlobjecttypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmabstractgmlobjecttypes.AbstractAIXMTimeSliceType:
			if stage.AixmabstractgmlobjecttypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmabstractgmlobjecttypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmabstractgmlobjecttypes.AbstractExtensionType:
			if stage.AixmabstractgmlobjecttypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmabstractgmlobjecttypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmabstractgmlobjecttypes.FeatureMetadataPropertyType:
			if stage.AixmabstractgmlobjecttypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmabstractgmlobjecttypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmabstractgmlobjecttypes.FeatureTimeSliceMetadataPropertyType:
			if stage.AixmabstractgmlobjecttypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmabstractgmlobjecttypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmabstractgmlobjecttypes.MessageMetadataPropertyType:
			if stage.AixmabstractgmlobjecttypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmabstractgmlobjecttypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeAirspacePointPositionType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeAirspacePointRoleType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeAltitudeUseType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeAuralMorseType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeAuthorityRoleType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeBearingType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeCardinalDirectionType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeCheckpointCategoryType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeCourseQualityILSType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeDMEChannelType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeDMEType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeDayType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeDesignatedPointDesignatorType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeDesignatedPointType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeDirectionReferenceType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeDistanceIndicationType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeEmissionBandType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeILSBackCourseType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeIntegrityLevelILSType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeMLSAzimuthType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeMLSChannelType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeMarkerBeaconSignalType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeNDBUsageType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeNavaidDesignatorType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeNavaidPurposeType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeNavaidServiceType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeNorthReferenceType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeNotePurposeType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodePARType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodePositionInILSType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodePrimaryRadarType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeRadarServiceType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeRadioEmissionType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeRadioSignalType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeReflectorType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeSignalPerformanceILSType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeSpecialNavigationChainDesignatorType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeSpecialNavigationStationType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeSpecialNavigationSystemType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeStandbyPowerType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeStatusNavaidType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeTACANChannelType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeTelecomNetworkType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeTimeEventCombinationType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeTimeEventType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeTimeReferenceType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeTransponderType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeVORType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeVerticalDatumType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeVerticalReferenceType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeYesNoType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.DateMonthDayType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.DateYearType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.NoSequenceType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.TextAddressType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.TextDesignatorType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.TextNameType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.TextNoteType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.TextPhoneType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.TextPropertyNameType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.TimeType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.ValAngleType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.ValBearingType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.ValDistanceSignedType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.ValDistanceType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.ValDistanceVerticalType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.ValDurationType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.ValFrequencyType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.ValMagneticVariationType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.A_extension:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.A_extension_1:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.A_extension_10:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.A_extension_11:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.A_extension_12:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.A_extension_13:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.A_extension_14:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.A_extension_15:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.A_extension_16:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.A_extension_17:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.A_extension_18:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.A_extension_19:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.A_extension_2:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.A_extension_20:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.A_extension_21:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.A_extension_22:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.A_extension_23:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.A_extension_24:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.A_extension_25:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.A_extension_26:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.A_extension_27:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.A_extension_28:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.A_extension_29:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.A_extension_3:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.A_extension_30:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.A_extension_31:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.A_extension_32:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.A_extension_33:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.A_extension_34:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.A_extension_35:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.A_extension_36:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.A_extension_37:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.A_extension_38:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.A_extension_39:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.A_extension_4:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.A_extension_40:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.A_extension_41:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.A_extension_5:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.A_extension_6:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.A_extension_7:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.A_extension_8:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.A_extension_9:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.AbstractNavaidEquipmentType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.AbstractNavigationSystemCheckpointType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.AbstractPropertiesWithScheduleType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.AbstractRadarEquipmentType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.AbstractSurveillanceRadarType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.AirportHeliportPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.AirspacePropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.AngleIndicationTimeSlicePropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.AngleIndicationTimeSliceType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.AngleIndicationType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.AuthorityForNavaidEquipmentPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.AuthorityForNavaidEquipmentType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.AuthorityForSpecialNavigationStationPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.AuthorityForSpecialNavigationStationType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.AuthorityForSpecialNavigationSystemPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.AuthorityForSpecialNavigationSystemType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.AzimuthTimeSlicePropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.AzimuthTimeSliceType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.AzimuthType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.CheckpointINSTimeSlicePropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.CheckpointINSTimeSliceType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.CheckpointINSType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.CheckpointVORTimeSlicePropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.CheckpointVORTimeSliceType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.CheckpointVORType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.ContactInformationPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.ContactInformationType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.DMETimeSlicePropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.DMETimeSliceType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.DMEType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.DesignatedPointPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.DesignatedPointTimeSlicePropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.DesignatedPointTimeSliceType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.DesignatedPointType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.DirectionFinderTimeSlicePropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.DirectionFinderTimeSliceType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.DirectionFinderType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.DistanceIndicationTimeSlicePropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.DistanceIndicationTimeSliceType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.DistanceIndicationType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.ElevatedPointPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.ElevatedPointType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.ElevationTimeSlicePropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.ElevationTimeSliceType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.ElevationType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.GlidepathTimeSlicePropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.GlidepathTimeSliceType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.GlidepathType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.InformationServicePropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.LinguisticNotePropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.LinguisticNoteType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.LocalizerTimeSlicePropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.LocalizerTimeSliceType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.LocalizerType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.MarkerBeaconTimeSlicePropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.MarkerBeaconTimeSliceType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.MarkerBeaconType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.NDBTimeSlicePropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.NDBTimeSliceType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.NDBType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.NavaidComponentPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.NavaidComponentType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.NavaidEquipmentMonitoringPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.NavaidEquipmentMonitoringType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.NavaidEquipmentPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.NavaidOperationalStatusPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.NavaidOperationalStatusType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.NavaidPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.NavaidTimeSlicePropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.NavaidTimeSliceType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.NavaidType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.NotePropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.NoteType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.OnlineContactPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.OnlineContactType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.OrganisationAuthorityPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.PointPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.PointType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.PostalAddressPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.PostalAddressType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.PrecisionApproachRadarTimeSlicePropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.PrecisionApproachRadarTimeSliceType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.PrecisionApproachRadarType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.PrimarySurveillanceRadarTimeSlicePropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.PrimarySurveillanceRadarTimeSliceType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.PrimarySurveillanceRadarType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.RadarComponentPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.RadarComponentType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.RadarEquipmentPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.RadarSystemTimeSlicePropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.RadarSystemTimeSliceType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.RadarSystemType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.ReflectorPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.ReflectorType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.RunwayCentrelinePointPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.RunwayDirectionPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.RunwayPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.SDFTimeSlicePropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.SDFTimeSliceType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.SDFType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.SecondarySurveillanceRadarTimeSlicePropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.SecondarySurveillanceRadarTimeSliceType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.SecondarySurveillanceRadarType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.SignificantPointInAirspaceTimeSlicePropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.SignificantPointInAirspaceTimeSliceType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.SignificantPointInAirspaceType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.SpecialNavigationStationStatusPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.SpecialNavigationStationStatusType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.SpecialNavigationStationTimeSlicePropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.SpecialNavigationStationTimeSliceType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.SpecialNavigationStationType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.SpecialNavigationSystemPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.SpecialNavigationSystemTimeSlicePropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.SpecialNavigationSystemTimeSliceType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.SpecialNavigationSystemType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.SurveillanceGroundStationPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.SurveillanceGroundStationType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.TACANTimeSlicePropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.TACANTimeSliceType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.TACANType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.TelephoneContactPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.TelephoneContactType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.TimesheetPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.TimesheetType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.TouchDownLiftOffPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.UnitPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.VORPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.VORTimeSlicePropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.VORTimeSliceType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.VORType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *AIXMBasicMessage:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *AIXMBasicMessageType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *BasicMessageMemberAIXMPropertyType:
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
					} else if pkgAlias == "" || pkgAlias == "models" || pkgAlias == "navaid" || len(inFile.Imports) == 0 {
						pkgAlias = "models"
					}

					switch pkgAlias {
			case "xlink":
				switch typeName {
				case "Xlink_SchemaElement":
					identifierMap[ident.Name] = __gong__stageSetInit(new(xlink.Xlink_SchemaElement), stage.XlinkStage, ident.Name, instanceName, preserveOrder)
				}
			case "gml":
				switch typeName {
				case "AbstractFeatureMemberType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(gml.AbstractFeatureMemberType), stage.GmlStage, ident.Name, instanceName, preserveOrder)
				case "AbstractFeatureType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(gml.AbstractFeatureType), stage.GmlStage, ident.Name, instanceName, preserveOrder)
				case "AbstractGMLType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(gml.AbstractGMLType), stage.GmlStage, ident.Name, instanceName, preserveOrder)
				case "AbstractGeometricPrimitiveType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(gml.AbstractGeometricPrimitiveType), stage.GmlStage, ident.Name, instanceName, preserveOrder)
				case "AbstractGeometryType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(gml.AbstractGeometryType), stage.GmlStage, ident.Name, instanceName, preserveOrder)
				case "AbstractMetadataPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(gml.AbstractMetadataPropertyType), stage.GmlStage, ident.Name, instanceName, preserveOrder)
				case "AbstractTimeGeometricPrimitiveType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(gml.AbstractTimeGeometricPrimitiveType), stage.GmlStage, ident.Name, instanceName, preserveOrder)
				case "AbstractTimeObjectType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(gml.AbstractTimeObjectType), stage.GmlStage, ident.Name, instanceName, preserveOrder)
				case "AbstractTimePrimitiveType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(gml.AbstractTimePrimitiveType), stage.GmlStage, ident.Name, instanceName, preserveOrder)
				case "AbstractTimeSliceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(gml.AbstractTimeSliceType), stage.GmlStage, ident.Name, instanceName, preserveOrder)
				case "BoundingShapeType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(gml.BoundingShapeType), stage.GmlStage, ident.Name, instanceName, preserveOrder)
				case "CodeType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(gml.CodeType), stage.GmlStage, ident.Name, instanceName, preserveOrder)
				case "CodeWithAuthorityType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(gml.CodeWithAuthorityType), stage.GmlStage, ident.Name, instanceName, preserveOrder)
				case "DirectPositionType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(gml.DirectPositionType), stage.GmlStage, ident.Name, instanceName, preserveOrder)
				case "DynamicFeatureType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(gml.DynamicFeatureType), stage.GmlStage, ident.Name, instanceName, preserveOrder)
				case "EnvelopeType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(gml.EnvelopeType), stage.GmlStage, ident.Name, instanceName, preserveOrder)
				case "PointType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(gml.PointType), stage.GmlStage, ident.Name, instanceName, preserveOrder)
				case "TimeInstantType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(gml.TimeInstantType), stage.GmlStage, ident.Name, instanceName, preserveOrder)
				case "TimePeriodType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(gml.TimePeriodType), stage.GmlStage, ident.Name, instanceName, preserveOrder)
				case "TimePositionType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(gml.TimePositionType), stage.GmlStage, ident.Name, instanceName, preserveOrder)
				case "TimePrimitivePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(gml.TimePrimitivePropertyType), stage.GmlStage, ident.Name, instanceName, preserveOrder)
				}
			case "aixmabstractgmlobjecttypes":
				switch typeName {
				case "AbstractAIXMFeatureBaseType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmabstractgmlobjecttypes.AbstractAIXMFeatureBaseType), stage.AixmabstractgmlobjecttypesStage, ident.Name, instanceName, preserveOrder)
				case "AbstractAIXMFeatureType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmabstractgmlobjecttypes.AbstractAIXMFeatureType), stage.AixmabstractgmlobjecttypesStage, ident.Name, instanceName, preserveOrder)
				case "AbstractAIXMMessageBaseType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmabstractgmlobjecttypes.AbstractAIXMMessageBaseType), stage.AixmabstractgmlobjecttypesStage, ident.Name, instanceName, preserveOrder)
				case "AbstractAIXMMessageType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmabstractgmlobjecttypes.AbstractAIXMMessageType), stage.AixmabstractgmlobjecttypesStage, ident.Name, instanceName, preserveOrder)
				case "AbstractAIXMObjectType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmabstractgmlobjecttypes.AbstractAIXMObjectType), stage.AixmabstractgmlobjecttypesStage, ident.Name, instanceName, preserveOrder)
				case "AbstractAIXMPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmabstractgmlobjecttypes.AbstractAIXMPropertyType), stage.AixmabstractgmlobjecttypesStage, ident.Name, instanceName, preserveOrder)
				case "AbstractAIXMTimeSliceBaseType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmabstractgmlobjecttypes.AbstractAIXMTimeSliceBaseType), stage.AixmabstractgmlobjecttypesStage, ident.Name, instanceName, preserveOrder)
				case "AbstractAIXMTimeSliceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmabstractgmlobjecttypes.AbstractAIXMTimeSliceType), stage.AixmabstractgmlobjecttypesStage, ident.Name, instanceName, preserveOrder)
				case "AbstractExtensionType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmabstractgmlobjecttypes.AbstractExtensionType), stage.AixmabstractgmlobjecttypesStage, ident.Name, instanceName, preserveOrder)
				case "FeatureMetadataPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmabstractgmlobjecttypes.FeatureMetadataPropertyType), stage.AixmabstractgmlobjecttypesStage, ident.Name, instanceName, preserveOrder)
				case "FeatureTimeSliceMetadataPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmabstractgmlobjecttypes.FeatureTimeSliceMetadataPropertyType), stage.AixmabstractgmlobjecttypesStage, ident.Name, instanceName, preserveOrder)
				case "MessageMetadataPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmabstractgmlobjecttypes.MessageMetadataPropertyType), stage.AixmabstractgmlobjecttypesStage, ident.Name, instanceName, preserveOrder)
				}
			case "aixmdatatypes":
				switch typeName {
				case "CodeAirspacePointPositionType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeAirspacePointPositionType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeAirspacePointRoleType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeAirspacePointRoleType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeAltitudeUseType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeAltitudeUseType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeAuralMorseType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeAuralMorseType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeAuthorityRoleType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeAuthorityRoleType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeBearingType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeBearingType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeCardinalDirectionType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeCardinalDirectionType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeCheckpointCategoryType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeCheckpointCategoryType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeCourseQualityILSType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeCourseQualityILSType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeDMEChannelType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeDMEChannelType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeDMEType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeDMEType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeDayType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeDayType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeDesignatedPointDesignatorType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeDesignatedPointDesignatorType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeDesignatedPointType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeDesignatedPointType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeDirectionReferenceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeDirectionReferenceType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeDistanceIndicationType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeDistanceIndicationType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeEmissionBandType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeEmissionBandType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeILSBackCourseType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeILSBackCourseType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeIntegrityLevelILSType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeIntegrityLevelILSType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeMLSAzimuthType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeMLSAzimuthType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeMLSChannelType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeMLSChannelType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeMarkerBeaconSignalType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeMarkerBeaconSignalType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeNDBUsageType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeNDBUsageType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeNavaidDesignatorType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeNavaidDesignatorType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeNavaidPurposeType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeNavaidPurposeType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeNavaidServiceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeNavaidServiceType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeNorthReferenceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeNorthReferenceType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeNotePurposeType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeNotePurposeType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodePARType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodePARType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodePositionInILSType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodePositionInILSType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodePrimaryRadarType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodePrimaryRadarType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeRadarServiceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeRadarServiceType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeRadioEmissionType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeRadioEmissionType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeRadioSignalType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeRadioSignalType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeReflectorType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeReflectorType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeSignalPerformanceILSType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeSignalPerformanceILSType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeSpecialNavigationChainDesignatorType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeSpecialNavigationChainDesignatorType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeSpecialNavigationStationType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeSpecialNavigationStationType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeSpecialNavigationSystemType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeSpecialNavigationSystemType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeStandbyPowerType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeStandbyPowerType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeStatusNavaidType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeStatusNavaidType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeTACANChannelType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeTACANChannelType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeTelecomNetworkType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeTelecomNetworkType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeTimeEventCombinationType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeTimeEventCombinationType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeTimeEventType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeTimeEventType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeTimeReferenceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeTimeReferenceType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeTransponderType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeTransponderType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeVORType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeVORType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeVerticalDatumType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeVerticalDatumType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeVerticalReferenceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeVerticalReferenceType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeYesNoType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeYesNoType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "DateMonthDayType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.DateMonthDayType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "DateYearType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.DateYearType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "NoSequenceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.NoSequenceType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "TextAddressType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.TextAddressType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "TextDesignatorType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.TextDesignatorType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "TextNameType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.TextNameType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "TextNoteType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.TextNoteType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "TextPhoneType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.TextPhoneType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "TextPropertyNameType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.TextPropertyNameType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "TimeType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.TimeType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "ValAngleType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.ValAngleType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "ValBearingType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.ValBearingType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "ValDistanceSignedType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.ValDistanceSignedType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "ValDistanceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.ValDistanceType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "ValDistanceVerticalType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.ValDistanceVerticalType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "ValDurationType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.ValDurationType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "ValFrequencyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.ValFrequencyType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "ValMagneticVariationType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.ValMagneticVariationType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				}
			case "aixmfeatures":
				switch typeName {
				case "A_extension":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.A_extension), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "A_extension_1":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.A_extension_1), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "A_extension_10":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.A_extension_10), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "A_extension_11":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.A_extension_11), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "A_extension_12":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.A_extension_12), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "A_extension_13":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.A_extension_13), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "A_extension_14":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.A_extension_14), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "A_extension_15":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.A_extension_15), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "A_extension_16":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.A_extension_16), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "A_extension_17":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.A_extension_17), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "A_extension_18":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.A_extension_18), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "A_extension_19":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.A_extension_19), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "A_extension_2":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.A_extension_2), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "A_extension_20":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.A_extension_20), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "A_extension_21":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.A_extension_21), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "A_extension_22":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.A_extension_22), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "A_extension_23":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.A_extension_23), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "A_extension_24":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.A_extension_24), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "A_extension_25":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.A_extension_25), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "A_extension_26":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.A_extension_26), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "A_extension_27":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.A_extension_27), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "A_extension_28":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.A_extension_28), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "A_extension_29":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.A_extension_29), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "A_extension_3":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.A_extension_3), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "A_extension_30":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.A_extension_30), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "A_extension_31":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.A_extension_31), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "A_extension_32":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.A_extension_32), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "A_extension_33":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.A_extension_33), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "A_extension_34":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.A_extension_34), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "A_extension_35":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.A_extension_35), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "A_extension_36":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.A_extension_36), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "A_extension_37":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.A_extension_37), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "A_extension_38":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.A_extension_38), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "A_extension_39":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.A_extension_39), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "A_extension_4":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.A_extension_4), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "A_extension_40":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.A_extension_40), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "A_extension_41":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.A_extension_41), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "A_extension_5":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.A_extension_5), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "A_extension_6":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.A_extension_6), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "A_extension_7":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.A_extension_7), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "A_extension_8":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.A_extension_8), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "A_extension_9":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.A_extension_9), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "AbstractNavaidEquipmentType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.AbstractNavaidEquipmentType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "AbstractNavigationSystemCheckpointType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.AbstractNavigationSystemCheckpointType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "AbstractPropertiesWithScheduleType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.AbstractPropertiesWithScheduleType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "AbstractRadarEquipmentType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.AbstractRadarEquipmentType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "AbstractSurveillanceRadarType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.AbstractSurveillanceRadarType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "AirportHeliportPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.AirportHeliportPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "AirspacePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.AirspacePropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "AngleIndicationTimeSlicePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.AngleIndicationTimeSlicePropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "AngleIndicationTimeSliceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.AngleIndicationTimeSliceType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "AngleIndicationType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.AngleIndicationType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "AuthorityForNavaidEquipmentPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.AuthorityForNavaidEquipmentPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "AuthorityForNavaidEquipmentType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.AuthorityForNavaidEquipmentType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "AuthorityForSpecialNavigationStationPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.AuthorityForSpecialNavigationStationPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "AuthorityForSpecialNavigationStationType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.AuthorityForSpecialNavigationStationType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "AuthorityForSpecialNavigationSystemPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.AuthorityForSpecialNavigationSystemPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "AuthorityForSpecialNavigationSystemType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.AuthorityForSpecialNavigationSystemType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "AzimuthTimeSlicePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.AzimuthTimeSlicePropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "AzimuthTimeSliceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.AzimuthTimeSliceType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "AzimuthType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.AzimuthType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "CheckpointINSTimeSlicePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.CheckpointINSTimeSlicePropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "CheckpointINSTimeSliceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.CheckpointINSTimeSliceType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "CheckpointINSType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.CheckpointINSType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "CheckpointVORTimeSlicePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.CheckpointVORTimeSlicePropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "CheckpointVORTimeSliceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.CheckpointVORTimeSliceType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "CheckpointVORType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.CheckpointVORType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "ContactInformationPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.ContactInformationPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "ContactInformationType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.ContactInformationType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "DMETimeSlicePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.DMETimeSlicePropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "DMETimeSliceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.DMETimeSliceType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "DMEType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.DMEType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "DesignatedPointPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.DesignatedPointPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "DesignatedPointTimeSlicePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.DesignatedPointTimeSlicePropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "DesignatedPointTimeSliceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.DesignatedPointTimeSliceType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "DesignatedPointType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.DesignatedPointType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "DirectionFinderTimeSlicePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.DirectionFinderTimeSlicePropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "DirectionFinderTimeSliceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.DirectionFinderTimeSliceType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "DirectionFinderType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.DirectionFinderType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "DistanceIndicationTimeSlicePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.DistanceIndicationTimeSlicePropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "DistanceIndicationTimeSliceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.DistanceIndicationTimeSliceType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "DistanceIndicationType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.DistanceIndicationType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "ElevatedPointPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.ElevatedPointPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "ElevatedPointType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.ElevatedPointType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "ElevationTimeSlicePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.ElevationTimeSlicePropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "ElevationTimeSliceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.ElevationTimeSliceType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "ElevationType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.ElevationType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "GlidepathTimeSlicePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.GlidepathTimeSlicePropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "GlidepathTimeSliceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.GlidepathTimeSliceType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "GlidepathType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.GlidepathType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "InformationServicePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.InformationServicePropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "LinguisticNotePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.LinguisticNotePropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "LinguisticNoteType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.LinguisticNoteType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "LocalizerTimeSlicePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.LocalizerTimeSlicePropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "LocalizerTimeSliceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.LocalizerTimeSliceType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "LocalizerType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.LocalizerType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "MarkerBeaconTimeSlicePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.MarkerBeaconTimeSlicePropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "MarkerBeaconTimeSliceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.MarkerBeaconTimeSliceType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "MarkerBeaconType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.MarkerBeaconType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "NDBTimeSlicePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.NDBTimeSlicePropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "NDBTimeSliceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.NDBTimeSliceType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "NDBType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.NDBType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "NavaidComponentPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.NavaidComponentPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "NavaidComponentType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.NavaidComponentType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "NavaidEquipmentMonitoringPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.NavaidEquipmentMonitoringPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "NavaidEquipmentMonitoringType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.NavaidEquipmentMonitoringType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "NavaidEquipmentPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.NavaidEquipmentPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "NavaidOperationalStatusPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.NavaidOperationalStatusPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "NavaidOperationalStatusType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.NavaidOperationalStatusType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "NavaidPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.NavaidPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "NavaidTimeSlicePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.NavaidTimeSlicePropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "NavaidTimeSliceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.NavaidTimeSliceType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "NavaidType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.NavaidType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "NotePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.NotePropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "NoteType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.NoteType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "OnlineContactPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.OnlineContactPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "OnlineContactType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.OnlineContactType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "OrganisationAuthorityPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.OrganisationAuthorityPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "PointPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.PointPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "PointType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.PointType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "PostalAddressPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.PostalAddressPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "PostalAddressType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.PostalAddressType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "PrecisionApproachRadarTimeSlicePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.PrecisionApproachRadarTimeSlicePropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "PrecisionApproachRadarTimeSliceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.PrecisionApproachRadarTimeSliceType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "PrecisionApproachRadarType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.PrecisionApproachRadarType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "PrimarySurveillanceRadarTimeSlicePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.PrimarySurveillanceRadarTimeSlicePropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "PrimarySurveillanceRadarTimeSliceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.PrimarySurveillanceRadarTimeSliceType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "PrimarySurveillanceRadarType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.PrimarySurveillanceRadarType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "RadarComponentPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.RadarComponentPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "RadarComponentType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.RadarComponentType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "RadarEquipmentPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.RadarEquipmentPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "RadarSystemTimeSlicePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.RadarSystemTimeSlicePropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "RadarSystemTimeSliceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.RadarSystemTimeSliceType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "RadarSystemType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.RadarSystemType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "ReflectorPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.ReflectorPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "ReflectorType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.ReflectorType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "RunwayCentrelinePointPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.RunwayCentrelinePointPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "RunwayDirectionPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.RunwayDirectionPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "RunwayPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.RunwayPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "SDFTimeSlicePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.SDFTimeSlicePropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "SDFTimeSliceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.SDFTimeSliceType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "SDFType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.SDFType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "SecondarySurveillanceRadarTimeSlicePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.SecondarySurveillanceRadarTimeSlicePropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "SecondarySurveillanceRadarTimeSliceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.SecondarySurveillanceRadarTimeSliceType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "SecondarySurveillanceRadarType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.SecondarySurveillanceRadarType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "SignificantPointInAirspaceTimeSlicePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.SignificantPointInAirspaceTimeSlicePropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "SignificantPointInAirspaceTimeSliceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.SignificantPointInAirspaceTimeSliceType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "SignificantPointInAirspaceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.SignificantPointInAirspaceType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "SpecialNavigationStationStatusPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.SpecialNavigationStationStatusPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "SpecialNavigationStationStatusType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.SpecialNavigationStationStatusType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "SpecialNavigationStationTimeSlicePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.SpecialNavigationStationTimeSlicePropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "SpecialNavigationStationTimeSliceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.SpecialNavigationStationTimeSliceType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "SpecialNavigationStationType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.SpecialNavigationStationType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "SpecialNavigationSystemPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.SpecialNavigationSystemPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "SpecialNavigationSystemTimeSlicePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.SpecialNavigationSystemTimeSlicePropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "SpecialNavigationSystemTimeSliceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.SpecialNavigationSystemTimeSliceType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "SpecialNavigationSystemType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.SpecialNavigationSystemType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "SurveillanceGroundStationPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.SurveillanceGroundStationPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "SurveillanceGroundStationType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.SurveillanceGroundStationType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "TACANTimeSlicePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.TACANTimeSlicePropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "TACANTimeSliceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.TACANTimeSliceType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "TACANType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.TACANType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "TelephoneContactPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.TelephoneContactPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "TelephoneContactType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.TelephoneContactType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "TimesheetPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.TimesheetPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "TimesheetType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.TimesheetType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "TouchDownLiftOffPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.TouchDownLiftOffPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "UnitPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.UnitPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "VORPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.VORPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "VORTimeSlicePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.VORTimeSlicePropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "VORTimeSliceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.VORTimeSliceType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "VORType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.VORType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				}
			case "models":
				switch typeName {
				case "AIXMBasicMessage":
					identifierMap[ident.Name] = __gong__stageSetInit(new(AIXMBasicMessage), stage, ident.Name, instanceName, preserveOrder)
				case "AIXMBasicMessageType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(AIXMBasicMessageType), stage, ident.Name, instanceName, preserveOrder)
				case "BasicMessageMemberAIXMPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(BasicMessageMemberAIXMPropertyType), stage, ident.Name, instanceName, preserveOrder)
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
				case *xlink.Xlink_SchemaElement:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					}
				case *gml.AbstractFeatureMemberType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					}
				case *gml.AbstractFeatureType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "BoundedBy":
						__gong__assignPointer(&inst.BoundedBy, rhs, identifierMap)
					}
				case *gml.AbstractGMLType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					}
				case *gml.AbstractGeometricPrimitiveType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "SrsName":
						inst.SrsName = GongExtractString(rhs)
					}
				case *gml.AbstractGeometryType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "SrsName":
						inst.SrsName = GongExtractString(rhs)
					}
				case *gml.AbstractMetadataPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					}
				case *gml.AbstractTimeGeometricPrimitiveType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "Frame":
						inst.Frame = GongExtractString(rhs)
					}
				case *gml.AbstractTimeObjectType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					}
				case *gml.AbstractTimePrimitiveType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					}
				case *gml.AbstractTimeSliceType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "ValidTime":
						__gong__assignPointer(&inst.ValidTime, rhs, identifierMap)
					}
				case *gml.BoundingShapeType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "Envelope":
						__gong__assignPointer(&inst.Envelope, rhs, identifierMap)
					}
				case *gml.CodeType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "CodeSpace":
						inst.CodeSpace = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *gml.CodeWithAuthorityType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "CodeSpace":
						inst.CodeSpace = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *gml.DirectPositionType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "SrsName":
						inst.SrsName = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *gml.DynamicFeatureType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "BoundedBy":
						__gong__assignPointer(&inst.BoundedBy, rhs, identifierMap)
					}
				case *gml.EnvelopeType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "SrsName":
						inst.SrsName = GongExtractString(rhs)
					case "LowerCorner":
						__gong__assignPointer(&inst.LowerCorner, rhs, identifierMap)
					case "UpperCorner":
						__gong__assignPointer(&inst.UpperCorner, rhs, identifierMap)
					}
				case *gml.PointType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "SrsName":
						inst.SrsName = GongExtractString(rhs)
					case "Pos":
						__gong__assignPointer(&inst.Pos, rhs, identifierMap)
					}
				case *gml.TimeInstantType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "Frame":
						inst.Frame = GongExtractString(rhs)
					case "TimePosition":
						__gong__assignPointer(&inst.TimePosition, rhs, identifierMap)
					}
				case *gml.TimePeriodType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "Frame":
						inst.Frame = GongExtractString(rhs)
					case "BeginPosition":
						__gong__assignPointer(&inst.BeginPosition, rhs, identifierMap)
					case "EndPosition":
						__gong__assignPointer(&inst.EndPosition, rhs, identifierMap)
					}
				case *gml.TimePositionType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Frame":
						inst.Frame = GongExtractString(rhs)
					case "IndeterminatePosition":
						GongUnmarshallEnum(&inst.IndeterminatePosition, rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *gml.TimePrimitivePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "Type_XSD":
						inst.Type_XSD = GongExtractString(rhs)
					case "Href":
						inst.Href = GongExtractString(rhs)
					case "Role":
						inst.Role = GongExtractString(rhs)
					case "Arcrole":
						inst.Arcrole = GongExtractString(rhs)
					case "Title":
						inst.Title = GongExtractString(rhs)
					case "Show":
						inst.Show = GongExtractString(rhs)
					case "Actuate":
						inst.Actuate = GongExtractString(rhs)
					case "TimeInstant":
						__gong__assignPointer(&inst.TimeInstant, rhs, identifierMap)
					case "TimePeriod":
						__gong__assignPointer(&inst.TimePeriod, rhs, identifierMap)
					}
				case *aixmabstractgmlobjecttypes.AbstractAIXMFeatureBaseType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "BoundedBy":
						__gong__assignPointer(&inst.BoundedBy, rhs, identifierMap)
					}
				case *aixmabstractgmlobjecttypes.AbstractAIXMFeatureType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "BoundedBy":
						__gong__assignPointer(&inst.BoundedBy, rhs, identifierMap)
					case "FeatureMetadata":
						__gong__assignPointer(&inst.FeatureMetadata, rhs, identifierMap)
					}
				case *aixmabstractgmlobjecttypes.AbstractAIXMMessageBaseType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "BoundedBy":
						__gong__assignPointer(&inst.BoundedBy, rhs, identifierMap)
					case "SequenceNumber":
						inst.SequenceNumber = GongExtractInt(rhs)
					case "MessageMetadata":
						__gong__assignPointer(&inst.MessageMetadata, rhs, identifierMap)
					}
				case *aixmabstractgmlobjecttypes.AbstractAIXMMessageType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "BoundedBy":
						__gong__assignPointer(&inst.BoundedBy, rhs, identifierMap)
					case "SequenceNumber":
						inst.SequenceNumber = GongExtractInt(rhs)
					case "MessageMetadata":
						__gong__assignPointer(&inst.MessageMetadata, rhs, identifierMap)
					case "AggregationType":
						inst.AggregationType = GongExtractString(rhs)
					}
				case *aixmabstractgmlobjecttypes.AbstractAIXMObjectType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					}
				case *aixmabstractgmlobjecttypes.AbstractAIXMPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					}
				case *aixmabstractgmlobjecttypes.AbstractAIXMTimeSliceBaseType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "ValidTime":
						__gong__assignPointer(&inst.ValidTime, rhs, identifierMap)
					}
				case *aixmabstractgmlobjecttypes.AbstractAIXMTimeSliceType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "ValidTime":
						__gong__assignPointer(&inst.ValidTime, rhs, identifierMap)
					case "Interpretation":
						GongUnmarshallEnum(&inst.Interpretation, rhs)
					case "SequenceNumber":
						inst.SequenceNumber = GongExtractInt(rhs)
					case "CorrectionNumber":
						inst.CorrectionNumber = GongExtractInt(rhs)
					case "TimeSliceMetadata":
						__gong__assignPointer(&inst.TimeSliceMetadata, rhs, identifierMap)
					case "FeatureLifetime":
						__gong__assignPointer(&inst.FeatureLifetime, rhs, identifierMap)
					}
				case *aixmabstractgmlobjecttypes.AbstractExtensionType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					}
				case *aixmabstractgmlobjecttypes.FeatureMetadataPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					}
				case *aixmabstractgmlobjecttypes.FeatureTimeSliceMetadataPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					}
				case *aixmabstractgmlobjecttypes.MessageMetadataPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					}
				case *aixmdatatypes.CodeAirspacePointPositionType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeAirspacePointRoleType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeAltitudeUseType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeAuralMorseType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeAuthorityRoleType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeBearingType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeCardinalDirectionType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeCheckpointCategoryType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeCourseQualityILSType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeDMEChannelType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeDMEType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeDayType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeDesignatedPointDesignatorType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeDesignatedPointType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeDirectionReferenceType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeDistanceIndicationType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeEmissionBandType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeILSBackCourseType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeIntegrityLevelILSType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeMLSAzimuthType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeMLSChannelType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeMarkerBeaconSignalType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeNDBUsageType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeNavaidDesignatorType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeNavaidPurposeType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeNavaidServiceType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeNorthReferenceType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeNotePurposeType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodePARType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodePositionInILSType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodePrimaryRadarType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeRadarServiceType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeRadioEmissionType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeRadioSignalType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeReflectorType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeSignalPerformanceILSType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeSpecialNavigationChainDesignatorType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeSpecialNavigationStationType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeSpecialNavigationSystemType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeStandbyPowerType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeStatusNavaidType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeTACANChannelType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeTelecomNetworkType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeTimeEventCombinationType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeTimeEventType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeTimeReferenceType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeTransponderType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeVORType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeVerticalDatumType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeVerticalReferenceType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeYesNoType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.DateMonthDayType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.DateYearType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.NoSequenceType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractInt(rhs)
					}
				case *aixmdatatypes.TextAddressType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.TextDesignatorType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.TextNameType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.TextNoteType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "Lang":
						inst.Lang = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.TextPhoneType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.TextPropertyNameType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.TimeType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.ValAngleType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.ValBearingType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.ValDistanceSignedType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Uom":
						inst.Uom = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.ValDistanceType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Uom":
						inst.Uom = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.ValDistanceVerticalType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Uom":
						inst.Uom = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.ValDurationType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Uom":
						inst.Uom = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.ValFrequencyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Uom":
						inst.Uom = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.ValMagneticVariationType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmfeatures.A_extension:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractElevatedPointExtension":
						__gong__assignSliceOfPointers(&inst.AbstractElevatedPointExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_1:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractAuthorityForNavaidEquipmentExtension":
						__gong__assignSliceOfPointers(&inst.AbstractAuthorityForNavaidEquipmentExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_10:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractGlidepathExtension":
						__gong__assignSliceOfPointers(&inst.AbstractGlidepathExtension, rhs, identifierMap)
					case "AbstractNavaidEquipmentExtension":
						__gong__assignSliceOfPointers(&inst.AbstractNavaidEquipmentExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_11:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractLocalizerExtension":
						__gong__assignSliceOfPointers(&inst.AbstractLocalizerExtension, rhs, identifierMap)
					case "AbstractNavaidEquipmentExtension":
						__gong__assignSliceOfPointers(&inst.AbstractNavaidEquipmentExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_12:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractMarkerBeaconExtension":
						__gong__assignSliceOfPointers(&inst.AbstractMarkerBeaconExtension, rhs, identifierMap)
					case "AbstractNavaidEquipmentExtension":
						__gong__assignSliceOfPointers(&inst.AbstractNavaidEquipmentExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_13:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractNavaidExtension":
						__gong__assignSliceOfPointers(&inst.AbstractNavaidExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_14:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractNavaidComponentExtension":
						__gong__assignSliceOfPointers(&inst.AbstractNavaidComponentExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_15:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractPropertiesWithScheduleExtension":
						__gong__assignSliceOfPointers(&inst.AbstractPropertiesWithScheduleExtension, rhs, identifierMap)
					case "AbstractNavaidEquipmentMonitoringExtension":
						__gong__assignSliceOfPointers(&inst.AbstractNavaidEquipmentMonitoringExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_16:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractPropertiesWithScheduleExtension":
						__gong__assignSliceOfPointers(&inst.AbstractPropertiesWithScheduleExtension, rhs, identifierMap)
					case "AbstractNavaidOperationalStatusExtension":
						__gong__assignSliceOfPointers(&inst.AbstractNavaidOperationalStatusExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_17:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractNDBExtension":
						__gong__assignSliceOfPointers(&inst.AbstractNDBExtension, rhs, identifierMap)
					case "AbstractNavaidEquipmentExtension":
						__gong__assignSliceOfPointers(&inst.AbstractNavaidEquipmentExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_18:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractSDFExtension":
						__gong__assignSliceOfPointers(&inst.AbstractSDFExtension, rhs, identifierMap)
					case "AbstractNavaidEquipmentExtension":
						__gong__assignSliceOfPointers(&inst.AbstractNavaidEquipmentExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_19:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractSpecialNavigationStationExtension":
						__gong__assignSliceOfPointers(&inst.AbstractSpecialNavigationStationExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_2:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractAuthorityForSpecialNavigationStationExtension":
						__gong__assignSliceOfPointers(&inst.AbstractAuthorityForSpecialNavigationStationExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_20:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractPropertiesWithScheduleExtension":
						__gong__assignSliceOfPointers(&inst.AbstractPropertiesWithScheduleExtension, rhs, identifierMap)
					case "AbstractSpecialNavigationStationStatusExtension":
						__gong__assignSliceOfPointers(&inst.AbstractSpecialNavigationStationStatusExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_21:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractSpecialNavigationSystemExtension":
						__gong__assignSliceOfPointers(&inst.AbstractSpecialNavigationSystemExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_22:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractTACANExtension":
						__gong__assignSliceOfPointers(&inst.AbstractTACANExtension, rhs, identifierMap)
					case "AbstractNavaidEquipmentExtension":
						__gong__assignSliceOfPointers(&inst.AbstractNavaidEquipmentExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_23:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractVORExtension":
						__gong__assignSliceOfPointers(&inst.AbstractVORExtension, rhs, identifierMap)
					case "AbstractNavaidEquipmentExtension":
						__gong__assignSliceOfPointers(&inst.AbstractNavaidEquipmentExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_24:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractAngleIndicationExtension":
						__gong__assignSliceOfPointers(&inst.AbstractAngleIndicationExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_25:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractDistanceIndicationExtension":
						__gong__assignSliceOfPointers(&inst.AbstractDistanceIndicationExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_26:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractDesignatedPointExtension":
						__gong__assignSliceOfPointers(&inst.AbstractDesignatedPointExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_27:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractSignificantPointInAirspaceExtension":
						__gong__assignSliceOfPointers(&inst.AbstractSignificantPointInAirspaceExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_28:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractLinguisticNoteExtension":
						__gong__assignSliceOfPointers(&inst.AbstractLinguisticNoteExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_29:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractNoteExtension":
						__gong__assignSliceOfPointers(&inst.AbstractNoteExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_3:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractAuthorityForSpecialNavigationSystemExtension":
						__gong__assignSliceOfPointers(&inst.AbstractAuthorityForSpecialNavigationSystemExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_30:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractContactInformationExtension":
						__gong__assignSliceOfPointers(&inst.AbstractContactInformationExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_31:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractPropertiesWithScheduleExtension":
						__gong__assignSliceOfPointers(&inst.AbstractPropertiesWithScheduleExtension, rhs, identifierMap)
					case "AbstractOnlineContactExtension":
						__gong__assignSliceOfPointers(&inst.AbstractOnlineContactExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_32:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractPropertiesWithScheduleExtension":
						__gong__assignSliceOfPointers(&inst.AbstractPropertiesWithScheduleExtension, rhs, identifierMap)
					case "AbstractPostalAddressExtension":
						__gong__assignSliceOfPointers(&inst.AbstractPostalAddressExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_33:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractPropertiesWithScheduleExtension":
						__gong__assignSliceOfPointers(&inst.AbstractPropertiesWithScheduleExtension, rhs, identifierMap)
					case "AbstractTelephoneContactExtension":
						__gong__assignSliceOfPointers(&inst.AbstractTelephoneContactExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_34:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractTimesheetExtension":
						__gong__assignSliceOfPointers(&inst.AbstractTimesheetExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_35:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractPrecisionApproachRadarExtension":
						__gong__assignSliceOfPointers(&inst.AbstractPrecisionApproachRadarExtension, rhs, identifierMap)
					case "AbstractRadarEquipmentExtension":
						__gong__assignSliceOfPointers(&inst.AbstractRadarEquipmentExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_36:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractPrimarySurveillanceRadarExtension":
						__gong__assignSliceOfPointers(&inst.AbstractPrimarySurveillanceRadarExtension, rhs, identifierMap)
					case "AbstractSurveillanceRadarExtension":
						__gong__assignSliceOfPointers(&inst.AbstractSurveillanceRadarExtension, rhs, identifierMap)
					case "AbstractRadarEquipmentExtension":
						__gong__assignSliceOfPointers(&inst.AbstractRadarEquipmentExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_37:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractRadarComponentExtension":
						__gong__assignSliceOfPointers(&inst.AbstractRadarComponentExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_38:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractRadarSystemExtension":
						__gong__assignSliceOfPointers(&inst.AbstractRadarSystemExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_39:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractReflectorExtension":
						__gong__assignSliceOfPointers(&inst.AbstractReflectorExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_4:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractAzimuthExtension":
						__gong__assignSliceOfPointers(&inst.AbstractAzimuthExtension, rhs, identifierMap)
					case "AbstractNavaidEquipmentExtension":
						__gong__assignSliceOfPointers(&inst.AbstractNavaidEquipmentExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_40:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractSecondarySurveillanceRadarExtension":
						__gong__assignSliceOfPointers(&inst.AbstractSecondarySurveillanceRadarExtension, rhs, identifierMap)
					case "AbstractSurveillanceRadarExtension":
						__gong__assignSliceOfPointers(&inst.AbstractSurveillanceRadarExtension, rhs, identifierMap)
					case "AbstractRadarEquipmentExtension":
						__gong__assignSliceOfPointers(&inst.AbstractRadarEquipmentExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_41:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractSurveillanceGroundStationExtension":
						__gong__assignSliceOfPointers(&inst.AbstractSurveillanceGroundStationExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_5:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractCheckpointINSExtension":
						__gong__assignSliceOfPointers(&inst.AbstractCheckpointINSExtension, rhs, identifierMap)
					case "AbstractNavigationSystemCheckpointExtension":
						__gong__assignSliceOfPointers(&inst.AbstractNavigationSystemCheckpointExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_6:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractCheckpointVORExtension":
						__gong__assignSliceOfPointers(&inst.AbstractCheckpointVORExtension, rhs, identifierMap)
					case "AbstractNavigationSystemCheckpointExtension":
						__gong__assignSliceOfPointers(&inst.AbstractNavigationSystemCheckpointExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_7:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractDirectionFinderExtension":
						__gong__assignSliceOfPointers(&inst.AbstractDirectionFinderExtension, rhs, identifierMap)
					case "AbstractNavaidEquipmentExtension":
						__gong__assignSliceOfPointers(&inst.AbstractNavaidEquipmentExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_8:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractDMEExtension":
						__gong__assignSliceOfPointers(&inst.AbstractDMEExtension, rhs, identifierMap)
					case "AbstractNavaidEquipmentExtension":
						__gong__assignSliceOfPointers(&inst.AbstractNavaidEquipmentExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_9:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractElevationExtension":
						__gong__assignSliceOfPointers(&inst.AbstractElevationExtension, rhs, identifierMap)
					case "AbstractNavaidEquipmentExtension":
						__gong__assignSliceOfPointers(&inst.AbstractNavaidEquipmentExtension, rhs, identifierMap)
					}
				case *aixmfeatures.AbstractNavaidEquipmentType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "BoundedBy":
						__gong__assignPointer(&inst.BoundedBy, rhs, identifierMap)
					case "FeatureMetadata":
						__gong__assignPointer(&inst.FeatureMetadata, rhs, identifierMap)
					}
				case *aixmfeatures.AbstractNavigationSystemCheckpointType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "BoundedBy":
						__gong__assignPointer(&inst.BoundedBy, rhs, identifierMap)
					case "FeatureMetadata":
						__gong__assignPointer(&inst.FeatureMetadata, rhs, identifierMap)
					}
				case *aixmfeatures.AbstractPropertiesWithScheduleType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					}
				case *aixmfeatures.AbstractRadarEquipmentType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "BoundedBy":
						__gong__assignPointer(&inst.BoundedBy, rhs, identifierMap)
					case "FeatureMetadata":
						__gong__assignPointer(&inst.FeatureMetadata, rhs, identifierMap)
					}
				case *aixmfeatures.AbstractSurveillanceRadarType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "BoundedBy":
						__gong__assignPointer(&inst.BoundedBy, rhs, identifierMap)
					case "FeatureMetadata":
						__gong__assignPointer(&inst.FeatureMetadata, rhs, identifierMap)
					}
				case *aixmfeatures.AirportHeliportPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "Type_XSD":
						inst.Type_XSD = GongExtractString(rhs)
					case "Href":
						inst.Href = GongExtractString(rhs)
					case "Role":
						inst.Role = GongExtractString(rhs)
					case "Arcrole":
						inst.Arcrole = GongExtractString(rhs)
					case "Title":
						inst.Title = GongExtractString(rhs)
					case "Show":
						inst.Show = GongExtractString(rhs)
					case "Actuate":
						inst.Actuate = GongExtractString(rhs)
					}
				case *aixmfeatures.AirspacePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "Type_XSD":
						inst.Type_XSD = GongExtractString(rhs)
					case "Href":
						inst.Href = GongExtractString(rhs)
					case "Role":
						inst.Role = GongExtractString(rhs)
					case "Arcrole":
						inst.Arcrole = GongExtractString(rhs)
					case "Title":
						inst.Title = GongExtractString(rhs)
					case "Show":
						inst.Show = GongExtractString(rhs)
					case "Actuate":
						inst.Actuate = GongExtractString(rhs)
					}
				case *aixmfeatures.AngleIndicationTimeSlicePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AngleIndicationTimeSlice":
						__gong__assignPointer(&inst.AngleIndicationTimeSlice, rhs, identifierMap)
					}
				case *aixmfeatures.AngleIndicationTimeSliceType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "ValidTime":
						__gong__assignPointer(&inst.ValidTime, rhs, identifierMap)
					case "Interpretation":
						inst.Interpretation = GongExtractString(rhs)
					case "SequenceNumber":
						inst.SequenceNumber = GongExtractInt(rhs)
					case "CorrectionNumber":
						inst.CorrectionNumber = GongExtractInt(rhs)
					case "TimeSliceMetadata":
						__gong__assignPointer(&inst.TimeSliceMetadata, rhs, identifierMap)
					case "FeatureLifetime":
						__gong__assignPointer(&inst.FeatureLifetime, rhs, identifierMap)
					case "Angle":
						__gong__assignPointer(&inst.Angle, rhs, identifierMap)
					case "AngleType":
						__gong__assignPointer(&inst.AngleType, rhs, identifierMap)
					case "IndicationDirection":
						__gong__assignPointer(&inst.IndicationDirection, rhs, identifierMap)
					case "TrueAngle":
						__gong__assignPointer(&inst.TrueAngle, rhs, identifierMap)
					case "CardinalDirection":
						__gong__assignPointer(&inst.CardinalDirection, rhs, identifierMap)
					case "MinimumReceptionAltitude":
						__gong__assignPointer(&inst.MinimumReceptionAltitude, rhs, identifierMap)
					case "Fix":
						__gong__assignPointer(&inst.Fix, rhs, identifierMap)
					case "PointChoice_fixDesignatedPoint":
						__gong__assignPointer(&inst.PointChoice_fixDesignatedPoint, rhs, identifierMap)
					case "PointChoice_navaidSystem":
						__gong__assignPointer(&inst.PointChoice_navaidSystem, rhs, identifierMap)
					case "PointChoice_position":
						__gong__assignPointer(&inst.PointChoice_position, rhs, identifierMap)
					case "PointChoice_runwayPoint":
						__gong__assignPointer(&inst.PointChoice_runwayPoint, rhs, identifierMap)
					case "PointChoice_aimingPoint":
						__gong__assignPointer(&inst.PointChoice_aimingPoint, rhs, identifierMap)
					case "PointChoice_airportReferencePoint":
						__gong__assignPointer(&inst.PointChoice_airportReferencePoint, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *aixmfeatures.AngleIndicationType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "BoundedBy":
						__gong__assignPointer(&inst.BoundedBy, rhs, identifierMap)
					case "FeatureMetadata":
						__gong__assignPointer(&inst.FeatureMetadata, rhs, identifierMap)
					case "TimeSlice":
						__gong__assignSliceOfPointers(&inst.TimeSlice, rhs, identifierMap)
					}
				case *aixmfeatures.AuthorityForNavaidEquipmentPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "AuthorityForNavaidEquipment":
						__gong__assignPointer(&inst.AuthorityForNavaidEquipment, rhs, identifierMap)
					}
				case *aixmfeatures.AuthorityForNavaidEquipmentType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "Type_XSD":
						__gong__assignPointer(&inst.Type_XSD, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "TheOrganisationAuthority":
						__gong__assignPointer(&inst.TheOrganisationAuthority, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *aixmfeatures.AuthorityForSpecialNavigationStationPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "AuthorityForSpecialNavigationStation":
						__gong__assignPointer(&inst.AuthorityForSpecialNavigationStation, rhs, identifierMap)
					}
				case *aixmfeatures.AuthorityForSpecialNavigationStationType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "Type_XSD":
						__gong__assignPointer(&inst.Type_XSD, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "TheOrganisationAuthority":
						__gong__assignPointer(&inst.TheOrganisationAuthority, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *aixmfeatures.AuthorityForSpecialNavigationSystemPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "AuthorityForSpecialNavigationSystem":
						__gong__assignPointer(&inst.AuthorityForSpecialNavigationSystem, rhs, identifierMap)
					}
				case *aixmfeatures.AuthorityForSpecialNavigationSystemType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "Type_XSD":
						__gong__assignPointer(&inst.Type_XSD, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "TheOrganisationAuthority":
						__gong__assignPointer(&inst.TheOrganisationAuthority, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *aixmfeatures.AzimuthTimeSlicePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AzimuthTimeSlice":
						__gong__assignPointer(&inst.AzimuthTimeSlice, rhs, identifierMap)
					}
				case *aixmfeatures.AzimuthTimeSliceType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "ValidTime":
						__gong__assignPointer(&inst.ValidTime, rhs, identifierMap)
					case "Interpretation":
						inst.Interpretation = GongExtractString(rhs)
					case "SequenceNumber":
						inst.SequenceNumber = GongExtractInt(rhs)
					case "CorrectionNumber":
						inst.CorrectionNumber = GongExtractInt(rhs)
					case "TimeSliceMetadata":
						__gong__assignPointer(&inst.TimeSliceMetadata, rhs, identifierMap)
					case "FeatureLifetime":
						__gong__assignPointer(&inst.FeatureLifetime, rhs, identifierMap)
					case "Designator":
						__gong__assignPointer(&inst.Designator, rhs, identifierMap)
					case "EmissionClass":
						__gong__assignPointer(&inst.EmissionClass, rhs, identifierMap)
					case "Mobile":
						__gong__assignPointer(&inst.Mobile, rhs, identifierMap)
					case "MagneticVariation":
						__gong__assignPointer(&inst.MagneticVariation, rhs, identifierMap)
					case "MagneticVariationAccuracy":
						__gong__assignPointer(&inst.MagneticVariationAccuracy, rhs, identifierMap)
					case "DateMagneticVariation":
						__gong__assignPointer(&inst.DateMagneticVariation, rhs, identifierMap)
					case "FlightChecked":
						__gong__assignPointer(&inst.FlightChecked, rhs, identifierMap)
					case "Location":
						__gong__assignPointer(&inst.Location, rhs, identifierMap)
					case "Authority":
						__gong__assignSliceOfPointers(&inst.Authority, rhs, identifierMap)
					case "Monitoring":
						__gong__assignSliceOfPointers(&inst.Monitoring, rhs, identifierMap)
					case "Availability":
						__gong__assignSliceOfPointers(&inst.Availability, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "Type_XSD":
						__gong__assignPointer(&inst.Type_XSD, rhs, identifierMap)
					case "TrueBearing":
						__gong__assignPointer(&inst.TrueBearing, rhs, identifierMap)
					case "TrueBearingAccuracy":
						__gong__assignPointer(&inst.TrueBearingAccuracy, rhs, identifierMap)
					case "MagneticBearing":
						__gong__assignPointer(&inst.MagneticBearing, rhs, identifierMap)
					case "AngleProportionalLeft":
						__gong__assignPointer(&inst.AngleProportionalLeft, rhs, identifierMap)
					case "AngleProportionalRight":
						__gong__assignPointer(&inst.AngleProportionalRight, rhs, identifierMap)
					case "AngleCoverLeft":
						__gong__assignPointer(&inst.AngleCoverLeft, rhs, identifierMap)
					case "AngleCoverRight":
						__gong__assignPointer(&inst.AngleCoverRight, rhs, identifierMap)
					case "Channel":
						__gong__assignPointer(&inst.Channel, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *aixmfeatures.AzimuthType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "BoundedBy":
						__gong__assignPointer(&inst.BoundedBy, rhs, identifierMap)
					case "FeatureMetadata":
						__gong__assignPointer(&inst.FeatureMetadata, rhs, identifierMap)
					case "TimeSlice":
						__gong__assignSliceOfPointers(&inst.TimeSlice, rhs, identifierMap)
					}
				case *aixmfeatures.CheckpointINSTimeSlicePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "CheckpointINSTimeSlice":
						__gong__assignPointer(&inst.CheckpointINSTimeSlice, rhs, identifierMap)
					}
				case *aixmfeatures.CheckpointINSTimeSliceType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "ValidTime":
						__gong__assignPointer(&inst.ValidTime, rhs, identifierMap)
					case "Interpretation":
						inst.Interpretation = GongExtractString(rhs)
					case "SequenceNumber":
						inst.SequenceNumber = GongExtractInt(rhs)
					case "CorrectionNumber":
						inst.CorrectionNumber = GongExtractInt(rhs)
					case "TimeSliceMetadata":
						__gong__assignPointer(&inst.TimeSliceMetadata, rhs, identifierMap)
					case "FeatureLifetime":
						__gong__assignPointer(&inst.FeatureLifetime, rhs, identifierMap)
					case "Category":
						__gong__assignPointer(&inst.Category, rhs, identifierMap)
					case "UpperLimit":
						__gong__assignPointer(&inst.UpperLimit, rhs, identifierMap)
					case "UpperLimitReference":
						__gong__assignPointer(&inst.UpperLimitReference, rhs, identifierMap)
					case "LowerLimit":
						__gong__assignPointer(&inst.LowerLimit, rhs, identifierMap)
					case "LowerLimitReference":
						__gong__assignPointer(&inst.LowerLimitReference, rhs, identifierMap)
					case "AltitudeInterpretation":
						__gong__assignPointer(&inst.AltitudeInterpretation, rhs, identifierMap)
					case "Distance":
						__gong__assignPointer(&inst.Distance, rhs, identifierMap)
					case "Angle":
						__gong__assignPointer(&inst.Angle, rhs, identifierMap)
					case "Position":
						__gong__assignPointer(&inst.Position, rhs, identifierMap)
					case "AirportHeliport":
						__gong__assignPointer(&inst.AirportHeliport, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *aixmfeatures.CheckpointINSType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "BoundedBy":
						__gong__assignPointer(&inst.BoundedBy, rhs, identifierMap)
					case "FeatureMetadata":
						__gong__assignPointer(&inst.FeatureMetadata, rhs, identifierMap)
					case "TimeSlice":
						__gong__assignSliceOfPointers(&inst.TimeSlice, rhs, identifierMap)
					}
				case *aixmfeatures.CheckpointVORTimeSlicePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "CheckpointVORTimeSlice":
						__gong__assignPointer(&inst.CheckpointVORTimeSlice, rhs, identifierMap)
					}
				case *aixmfeatures.CheckpointVORTimeSliceType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "ValidTime":
						__gong__assignPointer(&inst.ValidTime, rhs, identifierMap)
					case "Interpretation":
						inst.Interpretation = GongExtractString(rhs)
					case "SequenceNumber":
						inst.SequenceNumber = GongExtractInt(rhs)
					case "CorrectionNumber":
						inst.CorrectionNumber = GongExtractInt(rhs)
					case "TimeSliceMetadata":
						__gong__assignPointer(&inst.TimeSliceMetadata, rhs, identifierMap)
					case "FeatureLifetime":
						__gong__assignPointer(&inst.FeatureLifetime, rhs, identifierMap)
					case "Category":
						__gong__assignPointer(&inst.Category, rhs, identifierMap)
					case "UpperLimit":
						__gong__assignPointer(&inst.UpperLimit, rhs, identifierMap)
					case "UpperLimitReference":
						__gong__assignPointer(&inst.UpperLimitReference, rhs, identifierMap)
					case "LowerLimit":
						__gong__assignPointer(&inst.LowerLimit, rhs, identifierMap)
					case "LowerLimitReference":
						__gong__assignPointer(&inst.LowerLimitReference, rhs, identifierMap)
					case "AltitudeInterpretation":
						__gong__assignPointer(&inst.AltitudeInterpretation, rhs, identifierMap)
					case "Distance":
						__gong__assignPointer(&inst.Distance, rhs, identifierMap)
					case "Angle":
						__gong__assignPointer(&inst.Angle, rhs, identifierMap)
					case "Position":
						__gong__assignPointer(&inst.Position, rhs, identifierMap)
					case "AirportHeliport":
						__gong__assignPointer(&inst.AirportHeliport, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "CheckPointFacility":
						__gong__assignPointer(&inst.CheckPointFacility, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *aixmfeatures.CheckpointVORType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "BoundedBy":
						__gong__assignPointer(&inst.BoundedBy, rhs, identifierMap)
					case "FeatureMetadata":
						__gong__assignPointer(&inst.FeatureMetadata, rhs, identifierMap)
					case "TimeSlice":
						__gong__assignSliceOfPointers(&inst.TimeSlice, rhs, identifierMap)
					}
				case *aixmfeatures.ContactInformationPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "ContactInformation":
						__gong__assignPointer(&inst.ContactInformation, rhs, identifierMap)
					}
				case *aixmfeatures.ContactInformationType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "Title":
						__gong__assignPointer(&inst.Title, rhs, identifierMap)
					case "Address":
						__gong__assignSliceOfPointers(&inst.Address, rhs, identifierMap)
					case "NetworkNode":
						__gong__assignSliceOfPointers(&inst.NetworkNode, rhs, identifierMap)
					case "PhoneFax":
						__gong__assignSliceOfPointers(&inst.PhoneFax, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *aixmfeatures.DMETimeSlicePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "DMETimeSlice":
						__gong__assignPointer(&inst.DMETimeSlice, rhs, identifierMap)
					}
				case *aixmfeatures.DMETimeSliceType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "ValidTime":
						__gong__assignPointer(&inst.ValidTime, rhs, identifierMap)
					case "Interpretation":
						inst.Interpretation = GongExtractString(rhs)
					case "SequenceNumber":
						inst.SequenceNumber = GongExtractInt(rhs)
					case "CorrectionNumber":
						inst.CorrectionNumber = GongExtractInt(rhs)
					case "TimeSliceMetadata":
						__gong__assignPointer(&inst.TimeSliceMetadata, rhs, identifierMap)
					case "FeatureLifetime":
						__gong__assignPointer(&inst.FeatureLifetime, rhs, identifierMap)
					case "Designator":
						__gong__assignPointer(&inst.Designator, rhs, identifierMap)
					case "EmissionClass":
						__gong__assignPointer(&inst.EmissionClass, rhs, identifierMap)
					case "Mobile":
						__gong__assignPointer(&inst.Mobile, rhs, identifierMap)
					case "MagneticVariation":
						__gong__assignPointer(&inst.MagneticVariation, rhs, identifierMap)
					case "MagneticVariationAccuracy":
						__gong__assignPointer(&inst.MagneticVariationAccuracy, rhs, identifierMap)
					case "DateMagneticVariation":
						__gong__assignPointer(&inst.DateMagneticVariation, rhs, identifierMap)
					case "FlightChecked":
						__gong__assignPointer(&inst.FlightChecked, rhs, identifierMap)
					case "Location":
						__gong__assignPointer(&inst.Location, rhs, identifierMap)
					case "Authority":
						__gong__assignSliceOfPointers(&inst.Authority, rhs, identifierMap)
					case "Monitoring":
						__gong__assignSliceOfPointers(&inst.Monitoring, rhs, identifierMap)
					case "Availability":
						__gong__assignSliceOfPointers(&inst.Availability, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "Type_XSD":
						__gong__assignPointer(&inst.Type_XSD, rhs, identifierMap)
					case "Channel":
						__gong__assignPointer(&inst.Channel, rhs, identifierMap)
					case "GhostFrequency":
						__gong__assignPointer(&inst.GhostFrequency, rhs, identifierMap)
					case "Displace":
						__gong__assignPointer(&inst.Displace, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *aixmfeatures.DMEType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "BoundedBy":
						__gong__assignPointer(&inst.BoundedBy, rhs, identifierMap)
					case "FeatureMetadata":
						__gong__assignPointer(&inst.FeatureMetadata, rhs, identifierMap)
					case "TimeSlice":
						__gong__assignSliceOfPointers(&inst.TimeSlice, rhs, identifierMap)
					}
				case *aixmfeatures.DesignatedPointPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "Type_XSD":
						inst.Type_XSD = GongExtractString(rhs)
					case "Href":
						inst.Href = GongExtractString(rhs)
					case "Role":
						inst.Role = GongExtractString(rhs)
					case "Arcrole":
						inst.Arcrole = GongExtractString(rhs)
					case "Title":
						inst.Title = GongExtractString(rhs)
					case "Show":
						inst.Show = GongExtractString(rhs)
					case "Actuate":
						inst.Actuate = GongExtractString(rhs)
					}
				case *aixmfeatures.DesignatedPointTimeSlicePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "DesignatedPointTimeSlice":
						__gong__assignPointer(&inst.DesignatedPointTimeSlice, rhs, identifierMap)
					}
				case *aixmfeatures.DesignatedPointTimeSliceType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "ValidTime":
						__gong__assignPointer(&inst.ValidTime, rhs, identifierMap)
					case "Interpretation":
						inst.Interpretation = GongExtractString(rhs)
					case "SequenceNumber":
						inst.SequenceNumber = GongExtractInt(rhs)
					case "CorrectionNumber":
						inst.CorrectionNumber = GongExtractInt(rhs)
					case "TimeSliceMetadata":
						__gong__assignPointer(&inst.TimeSliceMetadata, rhs, identifierMap)
					case "FeatureLifetime":
						__gong__assignPointer(&inst.FeatureLifetime, rhs, identifierMap)
					case "Designator":
						__gong__assignPointer(&inst.Designator, rhs, identifierMap)
					case "Type_XSD":
						__gong__assignPointer(&inst.Type_XSD, rhs, identifierMap)
					case "Location":
						__gong__assignPointer(&inst.Location, rhs, identifierMap)
					case "AimingPoint":
						__gong__assignPointer(&inst.AimingPoint, rhs, identifierMap)
					case "AirportHeliport":
						__gong__assignPointer(&inst.AirportHeliport, rhs, identifierMap)
					case "RunwayPoint":
						__gong__assignPointer(&inst.RunwayPoint, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *aixmfeatures.DesignatedPointType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "BoundedBy":
						__gong__assignPointer(&inst.BoundedBy, rhs, identifierMap)
					case "FeatureMetadata":
						__gong__assignPointer(&inst.FeatureMetadata, rhs, identifierMap)
					case "TimeSlice":
						__gong__assignSliceOfPointers(&inst.TimeSlice, rhs, identifierMap)
					}
				case *aixmfeatures.DirectionFinderTimeSlicePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "DirectionFinderTimeSlice":
						__gong__assignPointer(&inst.DirectionFinderTimeSlice, rhs, identifierMap)
					}
				case *aixmfeatures.DirectionFinderTimeSliceType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "ValidTime":
						__gong__assignPointer(&inst.ValidTime, rhs, identifierMap)
					case "Interpretation":
						inst.Interpretation = GongExtractString(rhs)
					case "SequenceNumber":
						inst.SequenceNumber = GongExtractInt(rhs)
					case "CorrectionNumber":
						inst.CorrectionNumber = GongExtractInt(rhs)
					case "TimeSliceMetadata":
						__gong__assignPointer(&inst.TimeSliceMetadata, rhs, identifierMap)
					case "FeatureLifetime":
						__gong__assignPointer(&inst.FeatureLifetime, rhs, identifierMap)
					case "Designator":
						__gong__assignPointer(&inst.Designator, rhs, identifierMap)
					case "EmissionClass":
						__gong__assignPointer(&inst.EmissionClass, rhs, identifierMap)
					case "Mobile":
						__gong__assignPointer(&inst.Mobile, rhs, identifierMap)
					case "MagneticVariation":
						__gong__assignPointer(&inst.MagneticVariation, rhs, identifierMap)
					case "MagneticVariationAccuracy":
						__gong__assignPointer(&inst.MagneticVariationAccuracy, rhs, identifierMap)
					case "DateMagneticVariation":
						__gong__assignPointer(&inst.DateMagneticVariation, rhs, identifierMap)
					case "FlightChecked":
						__gong__assignPointer(&inst.FlightChecked, rhs, identifierMap)
					case "Location":
						__gong__assignPointer(&inst.Location, rhs, identifierMap)
					case "Authority":
						__gong__assignSliceOfPointers(&inst.Authority, rhs, identifierMap)
					case "Monitoring":
						__gong__assignSliceOfPointers(&inst.Monitoring, rhs, identifierMap)
					case "Availability":
						__gong__assignSliceOfPointers(&inst.Availability, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "Doppler":
						__gong__assignPointer(&inst.Doppler, rhs, identifierMap)
					case "InformationProvision":
						__gong__assignSliceOfPointers(&inst.InformationProvision, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *aixmfeatures.DirectionFinderType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "BoundedBy":
						__gong__assignPointer(&inst.BoundedBy, rhs, identifierMap)
					case "FeatureMetadata":
						__gong__assignPointer(&inst.FeatureMetadata, rhs, identifierMap)
					case "TimeSlice":
						__gong__assignSliceOfPointers(&inst.TimeSlice, rhs, identifierMap)
					}
				case *aixmfeatures.DistanceIndicationTimeSlicePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "DistanceIndicationTimeSlice":
						__gong__assignPointer(&inst.DistanceIndicationTimeSlice, rhs, identifierMap)
					}
				case *aixmfeatures.DistanceIndicationTimeSliceType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "ValidTime":
						__gong__assignPointer(&inst.ValidTime, rhs, identifierMap)
					case "Interpretation":
						inst.Interpretation = GongExtractString(rhs)
					case "SequenceNumber":
						inst.SequenceNumber = GongExtractInt(rhs)
					case "CorrectionNumber":
						inst.CorrectionNumber = GongExtractInt(rhs)
					case "TimeSliceMetadata":
						__gong__assignPointer(&inst.TimeSliceMetadata, rhs, identifierMap)
					case "FeatureLifetime":
						__gong__assignPointer(&inst.FeatureLifetime, rhs, identifierMap)
					case "Distance":
						__gong__assignPointer(&inst.Distance, rhs, identifierMap)
					case "MinimumReceptionAltitude":
						__gong__assignPointer(&inst.MinimumReceptionAltitude, rhs, identifierMap)
					case "Type_XSD":
						__gong__assignPointer(&inst.Type_XSD, rhs, identifierMap)
					case "Fix":
						__gong__assignPointer(&inst.Fix, rhs, identifierMap)
					case "PointChoice_fixDesignatedPoint":
						__gong__assignPointer(&inst.PointChoice_fixDesignatedPoint, rhs, identifierMap)
					case "PointChoice_navaidSystem":
						__gong__assignPointer(&inst.PointChoice_navaidSystem, rhs, identifierMap)
					case "PointChoice_position":
						__gong__assignPointer(&inst.PointChoice_position, rhs, identifierMap)
					case "PointChoice_runwayPoint":
						__gong__assignPointer(&inst.PointChoice_runwayPoint, rhs, identifierMap)
					case "PointChoice_aimingPoint":
						__gong__assignPointer(&inst.PointChoice_aimingPoint, rhs, identifierMap)
					case "PointChoice_airportReferencePoint":
						__gong__assignPointer(&inst.PointChoice_airportReferencePoint, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *aixmfeatures.DistanceIndicationType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "BoundedBy":
						__gong__assignPointer(&inst.BoundedBy, rhs, identifierMap)
					case "FeatureMetadata":
						__gong__assignPointer(&inst.FeatureMetadata, rhs, identifierMap)
					case "TimeSlice":
						__gong__assignSliceOfPointers(&inst.TimeSlice, rhs, identifierMap)
					}
				case *aixmfeatures.ElevatedPointPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "ElevatedPoint":
						__gong__assignPointer(&inst.ElevatedPoint, rhs, identifierMap)
					}
				case *aixmfeatures.ElevatedPointType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "SrsName":
						inst.SrsName = GongExtractString(rhs)
					case "Pos":
						__gong__assignPointer(&inst.Pos, rhs, identifierMap)
					case "HorizontalAccuracy":
						__gong__assignPointer(&inst.HorizontalAccuracy, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "Elevation":
						__gong__assignPointer(&inst.Elevation, rhs, identifierMap)
					case "GeoidUndulation":
						__gong__assignPointer(&inst.GeoidUndulation, rhs, identifierMap)
					case "VerticalDatum":
						__gong__assignPointer(&inst.VerticalDatum, rhs, identifierMap)
					case "VerticalAccuracy":
						__gong__assignPointer(&inst.VerticalAccuracy, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *aixmfeatures.ElevationTimeSlicePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "ElevationTimeSlice":
						__gong__assignPointer(&inst.ElevationTimeSlice, rhs, identifierMap)
					}
				case *aixmfeatures.ElevationTimeSliceType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "ValidTime":
						__gong__assignPointer(&inst.ValidTime, rhs, identifierMap)
					case "Interpretation":
						inst.Interpretation = GongExtractString(rhs)
					case "SequenceNumber":
						inst.SequenceNumber = GongExtractInt(rhs)
					case "CorrectionNumber":
						inst.CorrectionNumber = GongExtractInt(rhs)
					case "TimeSliceMetadata":
						__gong__assignPointer(&inst.TimeSliceMetadata, rhs, identifierMap)
					case "FeatureLifetime":
						__gong__assignPointer(&inst.FeatureLifetime, rhs, identifierMap)
					case "Designator":
						__gong__assignPointer(&inst.Designator, rhs, identifierMap)
					case "EmissionClass":
						__gong__assignPointer(&inst.EmissionClass, rhs, identifierMap)
					case "Mobile":
						__gong__assignPointer(&inst.Mobile, rhs, identifierMap)
					case "MagneticVariation":
						__gong__assignPointer(&inst.MagneticVariation, rhs, identifierMap)
					case "MagneticVariationAccuracy":
						__gong__assignPointer(&inst.MagneticVariationAccuracy, rhs, identifierMap)
					case "DateMagneticVariation":
						__gong__assignPointer(&inst.DateMagneticVariation, rhs, identifierMap)
					case "FlightChecked":
						__gong__assignPointer(&inst.FlightChecked, rhs, identifierMap)
					case "Location":
						__gong__assignPointer(&inst.Location, rhs, identifierMap)
					case "Authority":
						__gong__assignSliceOfPointers(&inst.Authority, rhs, identifierMap)
					case "Monitoring":
						__gong__assignSliceOfPointers(&inst.Monitoring, rhs, identifierMap)
					case "Availability":
						__gong__assignSliceOfPointers(&inst.Availability, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "AngleNominal":
						__gong__assignPointer(&inst.AngleNominal, rhs, identifierMap)
					case "AngleMinimum":
						__gong__assignPointer(&inst.AngleMinimum, rhs, identifierMap)
					case "AngleSpan":
						__gong__assignPointer(&inst.AngleSpan, rhs, identifierMap)
					case "AngleAccuracy":
						__gong__assignPointer(&inst.AngleAccuracy, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *aixmfeatures.ElevationType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "BoundedBy":
						__gong__assignPointer(&inst.BoundedBy, rhs, identifierMap)
					case "FeatureMetadata":
						__gong__assignPointer(&inst.FeatureMetadata, rhs, identifierMap)
					case "TimeSlice":
						__gong__assignSliceOfPointers(&inst.TimeSlice, rhs, identifierMap)
					}
				case *aixmfeatures.GlidepathTimeSlicePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "GlidepathTimeSlice":
						__gong__assignPointer(&inst.GlidepathTimeSlice, rhs, identifierMap)
					}
				case *aixmfeatures.GlidepathTimeSliceType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "ValidTime":
						__gong__assignPointer(&inst.ValidTime, rhs, identifierMap)
					case "Interpretation":
						inst.Interpretation = GongExtractString(rhs)
					case "SequenceNumber":
						inst.SequenceNumber = GongExtractInt(rhs)
					case "CorrectionNumber":
						inst.CorrectionNumber = GongExtractInt(rhs)
					case "TimeSliceMetadata":
						__gong__assignPointer(&inst.TimeSliceMetadata, rhs, identifierMap)
					case "FeatureLifetime":
						__gong__assignPointer(&inst.FeatureLifetime, rhs, identifierMap)
					case "Designator":
						__gong__assignPointer(&inst.Designator, rhs, identifierMap)
					case "EmissionClass":
						__gong__assignPointer(&inst.EmissionClass, rhs, identifierMap)
					case "Mobile":
						__gong__assignPointer(&inst.Mobile, rhs, identifierMap)
					case "MagneticVariation":
						__gong__assignPointer(&inst.MagneticVariation, rhs, identifierMap)
					case "MagneticVariationAccuracy":
						__gong__assignPointer(&inst.MagneticVariationAccuracy, rhs, identifierMap)
					case "DateMagneticVariation":
						__gong__assignPointer(&inst.DateMagneticVariation, rhs, identifierMap)
					case "FlightChecked":
						__gong__assignPointer(&inst.FlightChecked, rhs, identifierMap)
					case "Location":
						__gong__assignPointer(&inst.Location, rhs, identifierMap)
					case "Authority":
						__gong__assignSliceOfPointers(&inst.Authority, rhs, identifierMap)
					case "Monitoring":
						__gong__assignSliceOfPointers(&inst.Monitoring, rhs, identifierMap)
					case "Availability":
						__gong__assignSliceOfPointers(&inst.Availability, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "Frequency":
						__gong__assignPointer(&inst.Frequency, rhs, identifierMap)
					case "Slope":
						__gong__assignPointer(&inst.Slope, rhs, identifierMap)
					case "AngleAccuracy":
						__gong__assignPointer(&inst.AngleAccuracy, rhs, identifierMap)
					case "Rdh":
						__gong__assignPointer(&inst.Rdh, rhs, identifierMap)
					case "RdhAccuracy":
						__gong__assignPointer(&inst.RdhAccuracy, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *aixmfeatures.GlidepathType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "BoundedBy":
						__gong__assignPointer(&inst.BoundedBy, rhs, identifierMap)
					case "FeatureMetadata":
						__gong__assignPointer(&inst.FeatureMetadata, rhs, identifierMap)
					case "TimeSlice":
						__gong__assignSliceOfPointers(&inst.TimeSlice, rhs, identifierMap)
					}
				case *aixmfeatures.InformationServicePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "Type_XSD":
						inst.Type_XSD = GongExtractString(rhs)
					case "Href":
						inst.Href = GongExtractString(rhs)
					case "Role":
						inst.Role = GongExtractString(rhs)
					case "Arcrole":
						inst.Arcrole = GongExtractString(rhs)
					case "Title":
						inst.Title = GongExtractString(rhs)
					case "Show":
						inst.Show = GongExtractString(rhs)
					case "Actuate":
						inst.Actuate = GongExtractString(rhs)
					}
				case *aixmfeatures.LinguisticNotePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "LinguisticNote":
						__gong__assignPointer(&inst.LinguisticNote, rhs, identifierMap)
					}
				case *aixmfeatures.LinguisticNoteType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "Note":
						__gong__assignPointer(&inst.Note, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *aixmfeatures.LocalizerTimeSlicePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "LocalizerTimeSlice":
						__gong__assignPointer(&inst.LocalizerTimeSlice, rhs, identifierMap)
					}
				case *aixmfeatures.LocalizerTimeSliceType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "ValidTime":
						__gong__assignPointer(&inst.ValidTime, rhs, identifierMap)
					case "Interpretation":
						inst.Interpretation = GongExtractString(rhs)
					case "SequenceNumber":
						inst.SequenceNumber = GongExtractInt(rhs)
					case "CorrectionNumber":
						inst.CorrectionNumber = GongExtractInt(rhs)
					case "TimeSliceMetadata":
						__gong__assignPointer(&inst.TimeSliceMetadata, rhs, identifierMap)
					case "FeatureLifetime":
						__gong__assignPointer(&inst.FeatureLifetime, rhs, identifierMap)
					case "Designator":
						__gong__assignPointer(&inst.Designator, rhs, identifierMap)
					case "EmissionClass":
						__gong__assignPointer(&inst.EmissionClass, rhs, identifierMap)
					case "Mobile":
						__gong__assignPointer(&inst.Mobile, rhs, identifierMap)
					case "MagneticVariation":
						__gong__assignPointer(&inst.MagneticVariation, rhs, identifierMap)
					case "MagneticVariationAccuracy":
						__gong__assignPointer(&inst.MagneticVariationAccuracy, rhs, identifierMap)
					case "DateMagneticVariation":
						__gong__assignPointer(&inst.DateMagneticVariation, rhs, identifierMap)
					case "FlightChecked":
						__gong__assignPointer(&inst.FlightChecked, rhs, identifierMap)
					case "Location":
						__gong__assignPointer(&inst.Location, rhs, identifierMap)
					case "Authority":
						__gong__assignSliceOfPointers(&inst.Authority, rhs, identifierMap)
					case "Monitoring":
						__gong__assignSliceOfPointers(&inst.Monitoring, rhs, identifierMap)
					case "Availability":
						__gong__assignSliceOfPointers(&inst.Availability, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "Frequency":
						__gong__assignPointer(&inst.Frequency, rhs, identifierMap)
					case "MagneticBearing":
						__gong__assignPointer(&inst.MagneticBearing, rhs, identifierMap)
					case "MagneticBearingAccuracy":
						__gong__assignPointer(&inst.MagneticBearingAccuracy, rhs, identifierMap)
					case "TrueBearing":
						__gong__assignPointer(&inst.TrueBearing, rhs, identifierMap)
					case "TrueBearingAccuracy":
						__gong__assignPointer(&inst.TrueBearingAccuracy, rhs, identifierMap)
					case "Declination":
						__gong__assignPointer(&inst.Declination, rhs, identifierMap)
					case "WidthCourse":
						__gong__assignPointer(&inst.WidthCourse, rhs, identifierMap)
					case "WidthCourseAccuracy":
						__gong__assignPointer(&inst.WidthCourseAccuracy, rhs, identifierMap)
					case "BackCourseUsable":
						__gong__assignPointer(&inst.BackCourseUsable, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *aixmfeatures.LocalizerType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "BoundedBy":
						__gong__assignPointer(&inst.BoundedBy, rhs, identifierMap)
					case "FeatureMetadata":
						__gong__assignPointer(&inst.FeatureMetadata, rhs, identifierMap)
					case "TimeSlice":
						__gong__assignSliceOfPointers(&inst.TimeSlice, rhs, identifierMap)
					}
				case *aixmfeatures.MarkerBeaconTimeSlicePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "MarkerBeaconTimeSlice":
						__gong__assignPointer(&inst.MarkerBeaconTimeSlice, rhs, identifierMap)
					}
				case *aixmfeatures.MarkerBeaconTimeSliceType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "ValidTime":
						__gong__assignPointer(&inst.ValidTime, rhs, identifierMap)
					case "Interpretation":
						inst.Interpretation = GongExtractString(rhs)
					case "SequenceNumber":
						inst.SequenceNumber = GongExtractInt(rhs)
					case "CorrectionNumber":
						inst.CorrectionNumber = GongExtractInt(rhs)
					case "TimeSliceMetadata":
						__gong__assignPointer(&inst.TimeSliceMetadata, rhs, identifierMap)
					case "FeatureLifetime":
						__gong__assignPointer(&inst.FeatureLifetime, rhs, identifierMap)
					case "Designator":
						__gong__assignPointer(&inst.Designator, rhs, identifierMap)
					case "EmissionClass":
						__gong__assignPointer(&inst.EmissionClass, rhs, identifierMap)
					case "Mobile":
						__gong__assignPointer(&inst.Mobile, rhs, identifierMap)
					case "MagneticVariation":
						__gong__assignPointer(&inst.MagneticVariation, rhs, identifierMap)
					case "MagneticVariationAccuracy":
						__gong__assignPointer(&inst.MagneticVariationAccuracy, rhs, identifierMap)
					case "DateMagneticVariation":
						__gong__assignPointer(&inst.DateMagneticVariation, rhs, identifierMap)
					case "FlightChecked":
						__gong__assignPointer(&inst.FlightChecked, rhs, identifierMap)
					case "Location":
						__gong__assignPointer(&inst.Location, rhs, identifierMap)
					case "Authority":
						__gong__assignSliceOfPointers(&inst.Authority, rhs, identifierMap)
					case "Monitoring":
						__gong__assignSliceOfPointers(&inst.Monitoring, rhs, identifierMap)
					case "Availability":
						__gong__assignSliceOfPointers(&inst.Availability, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "Class":
						__gong__assignPointer(&inst.Class, rhs, identifierMap)
					case "Frequency":
						__gong__assignPointer(&inst.Frequency, rhs, identifierMap)
					case "AxisBearing":
						__gong__assignPointer(&inst.AxisBearing, rhs, identifierMap)
					case "AuralMorseCode":
						__gong__assignPointer(&inst.AuralMorseCode, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *aixmfeatures.MarkerBeaconType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "BoundedBy":
						__gong__assignPointer(&inst.BoundedBy, rhs, identifierMap)
					case "FeatureMetadata":
						__gong__assignPointer(&inst.FeatureMetadata, rhs, identifierMap)
					case "TimeSlice":
						__gong__assignSliceOfPointers(&inst.TimeSlice, rhs, identifierMap)
					}
				case *aixmfeatures.NDBTimeSlicePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "NDBTimeSlice":
						__gong__assignPointer(&inst.NDBTimeSlice, rhs, identifierMap)
					}
				case *aixmfeatures.NDBTimeSliceType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "ValidTime":
						__gong__assignPointer(&inst.ValidTime, rhs, identifierMap)
					case "Interpretation":
						inst.Interpretation = GongExtractString(rhs)
					case "SequenceNumber":
						inst.SequenceNumber = GongExtractInt(rhs)
					case "CorrectionNumber":
						inst.CorrectionNumber = GongExtractInt(rhs)
					case "TimeSliceMetadata":
						__gong__assignPointer(&inst.TimeSliceMetadata, rhs, identifierMap)
					case "FeatureLifetime":
						__gong__assignPointer(&inst.FeatureLifetime, rhs, identifierMap)
					case "Designator":
						__gong__assignPointer(&inst.Designator, rhs, identifierMap)
					case "EmissionClass":
						__gong__assignPointer(&inst.EmissionClass, rhs, identifierMap)
					case "Mobile":
						__gong__assignPointer(&inst.Mobile, rhs, identifierMap)
					case "MagneticVariation":
						__gong__assignPointer(&inst.MagneticVariation, rhs, identifierMap)
					case "MagneticVariationAccuracy":
						__gong__assignPointer(&inst.MagneticVariationAccuracy, rhs, identifierMap)
					case "DateMagneticVariation":
						__gong__assignPointer(&inst.DateMagneticVariation, rhs, identifierMap)
					case "FlightChecked":
						__gong__assignPointer(&inst.FlightChecked, rhs, identifierMap)
					case "Location":
						__gong__assignPointer(&inst.Location, rhs, identifierMap)
					case "Authority":
						__gong__assignSliceOfPointers(&inst.Authority, rhs, identifierMap)
					case "Monitoring":
						__gong__assignSliceOfPointers(&inst.Monitoring, rhs, identifierMap)
					case "Availability":
						__gong__assignSliceOfPointers(&inst.Availability, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "Frequency":
						__gong__assignPointer(&inst.Frequency, rhs, identifierMap)
					case "Class":
						__gong__assignPointer(&inst.Class, rhs, identifierMap)
					case "EmissionBand":
						__gong__assignPointer(&inst.EmissionBand, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *aixmfeatures.NDBType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "BoundedBy":
						__gong__assignPointer(&inst.BoundedBy, rhs, identifierMap)
					case "FeatureMetadata":
						__gong__assignPointer(&inst.FeatureMetadata, rhs, identifierMap)
					case "TimeSlice":
						__gong__assignSliceOfPointers(&inst.TimeSlice, rhs, identifierMap)
					}
				case *aixmfeatures.NavaidComponentPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "NavaidComponent":
						__gong__assignPointer(&inst.NavaidComponent, rhs, identifierMap)
					}
				case *aixmfeatures.NavaidComponentType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "CollocationGroup":
						__gong__assignPointer(&inst.CollocationGroup, rhs, identifierMap)
					case "MarkerPosition":
						__gong__assignPointer(&inst.MarkerPosition, rhs, identifierMap)
					case "ProvidesNavigableLocation":
						__gong__assignPointer(&inst.ProvidesNavigableLocation, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "TheNavaidEquipment":
						__gong__assignPointer(&inst.TheNavaidEquipment, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *aixmfeatures.NavaidEquipmentMonitoringPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "NavaidEquipmentMonitoring":
						__gong__assignPointer(&inst.NavaidEquipmentMonitoring, rhs, identifierMap)
					}
				case *aixmfeatures.NavaidEquipmentMonitoringType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "TimeInterval":
						__gong__assignSliceOfPointers(&inst.TimeInterval, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "SpecialDateAuthority":
						__gong__assignSliceOfPointers(&inst.SpecialDateAuthority, rhs, identifierMap)
					case "Monitored":
						__gong__assignPointer(&inst.Monitored, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *aixmfeatures.NavaidEquipmentPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "Type_XSD":
						inst.Type_XSD = GongExtractString(rhs)
					case "Href":
						inst.Href = GongExtractString(rhs)
					case "Role":
						inst.Role = GongExtractString(rhs)
					case "Arcrole":
						inst.Arcrole = GongExtractString(rhs)
					case "Title":
						inst.Title = GongExtractString(rhs)
					case "Show":
						inst.Show = GongExtractString(rhs)
					case "Actuate":
						inst.Actuate = GongExtractString(rhs)
					}
				case *aixmfeatures.NavaidOperationalStatusPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "NavaidOperationalStatus":
						__gong__assignPointer(&inst.NavaidOperationalStatus, rhs, identifierMap)
					}
				case *aixmfeatures.NavaidOperationalStatusType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "TimeInterval":
						__gong__assignSliceOfPointers(&inst.TimeInterval, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "SpecialDateAuthority":
						__gong__assignSliceOfPointers(&inst.SpecialDateAuthority, rhs, identifierMap)
					case "OperationalStatus":
						__gong__assignPointer(&inst.OperationalStatus, rhs, identifierMap)
					case "SignalType":
						__gong__assignPointer(&inst.SignalType, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *aixmfeatures.NavaidPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "Type_XSD":
						inst.Type_XSD = GongExtractString(rhs)
					case "Href":
						inst.Href = GongExtractString(rhs)
					case "Role":
						inst.Role = GongExtractString(rhs)
					case "Arcrole":
						inst.Arcrole = GongExtractString(rhs)
					case "Title":
						inst.Title = GongExtractString(rhs)
					case "Show":
						inst.Show = GongExtractString(rhs)
					case "Actuate":
						inst.Actuate = GongExtractString(rhs)
					}
				case *aixmfeatures.NavaidTimeSlicePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "NavaidTimeSlice":
						__gong__assignPointer(&inst.NavaidTimeSlice, rhs, identifierMap)
					}
				case *aixmfeatures.NavaidTimeSliceType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "ValidTime":
						__gong__assignPointer(&inst.ValidTime, rhs, identifierMap)
					case "Interpretation":
						inst.Interpretation = GongExtractString(rhs)
					case "SequenceNumber":
						inst.SequenceNumber = GongExtractInt(rhs)
					case "CorrectionNumber":
						inst.CorrectionNumber = GongExtractInt(rhs)
					case "TimeSliceMetadata":
						__gong__assignPointer(&inst.TimeSliceMetadata, rhs, identifierMap)
					case "FeatureLifetime":
						__gong__assignPointer(&inst.FeatureLifetime, rhs, identifierMap)
					case "Type_XSD":
						__gong__assignPointer(&inst.Type_XSD, rhs, identifierMap)
					case "Designator":
						__gong__assignPointer(&inst.Designator, rhs, identifierMap)
					case "FlightChecked":
						__gong__assignPointer(&inst.FlightChecked, rhs, identifierMap)
					case "Purpose":
						__gong__assignPointer(&inst.Purpose, rhs, identifierMap)
					case "SignalPerformance":
						__gong__assignPointer(&inst.SignalPerformance, rhs, identifierMap)
					case "CourseQuality":
						__gong__assignPointer(&inst.CourseQuality, rhs, identifierMap)
					case "IntegrityLevel":
						__gong__assignPointer(&inst.IntegrityLevel, rhs, identifierMap)
					case "TouchDownLiftOff":
						__gong__assignSliceOfPointers(&inst.TouchDownLiftOff, rhs, identifierMap)
					case "NavaidEquipment":
						__gong__assignSliceOfPointers(&inst.NavaidEquipment, rhs, identifierMap)
					case "Location":
						__gong__assignPointer(&inst.Location, rhs, identifierMap)
					case "RunwayDirection":
						__gong__assignSliceOfPointers(&inst.RunwayDirection, rhs, identifierMap)
					case "ServedAirport":
						__gong__assignSliceOfPointers(&inst.ServedAirport, rhs, identifierMap)
					case "Availability":
						__gong__assignSliceOfPointers(&inst.Availability, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *aixmfeatures.NavaidType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "BoundedBy":
						__gong__assignPointer(&inst.BoundedBy, rhs, identifierMap)
					case "FeatureMetadata":
						__gong__assignPointer(&inst.FeatureMetadata, rhs, identifierMap)
					case "TimeSlice":
						__gong__assignSliceOfPointers(&inst.TimeSlice, rhs, identifierMap)
					}
				case *aixmfeatures.NotePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "Note":
						__gong__assignPointer(&inst.Note, rhs, identifierMap)
					}
				case *aixmfeatures.NoteType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "PropertyName":
						__gong__assignPointer(&inst.PropertyName, rhs, identifierMap)
					case "Purpose":
						__gong__assignPointer(&inst.Purpose, rhs, identifierMap)
					case "TranslatedNote":
						__gong__assignSliceOfPointers(&inst.TranslatedNote, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *aixmfeatures.OnlineContactPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "OnlineContact":
						__gong__assignPointer(&inst.OnlineContact, rhs, identifierMap)
					}
				case *aixmfeatures.OnlineContactType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "TimeInterval":
						__gong__assignSliceOfPointers(&inst.TimeInterval, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "SpecialDateAuthority":
						__gong__assignSliceOfPointers(&inst.SpecialDateAuthority, rhs, identifierMap)
					case "Network":
						__gong__assignPointer(&inst.Network, rhs, identifierMap)
					case "Linkage":
						__gong__assignPointer(&inst.Linkage, rhs, identifierMap)
					case "Protocol":
						__gong__assignPointer(&inst.Protocol, rhs, identifierMap)
					case "EMail":
						__gong__assignPointer(&inst.EMail, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *aixmfeatures.OrganisationAuthorityPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "Type_XSD":
						inst.Type_XSD = GongExtractString(rhs)
					case "Href":
						inst.Href = GongExtractString(rhs)
					case "Role":
						inst.Role = GongExtractString(rhs)
					case "Arcrole":
						inst.Arcrole = GongExtractString(rhs)
					case "Title":
						inst.Title = GongExtractString(rhs)
					case "Show":
						inst.Show = GongExtractString(rhs)
					case "Actuate":
						inst.Actuate = GongExtractString(rhs)
					}
				case *aixmfeatures.PointPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "Point":
						__gong__assignPointer(&inst.Point, rhs, identifierMap)
					case "ElevatedPoint":
						__gong__assignPointer(&inst.ElevatedPoint, rhs, identifierMap)
					}
				case *aixmfeatures.PointType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "SrsName":
						inst.SrsName = GongExtractString(rhs)
					case "Pos":
						__gong__assignPointer(&inst.Pos, rhs, identifierMap)
					case "HorizontalAccuracy":
						__gong__assignPointer(&inst.HorizontalAccuracy, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					}
				case *aixmfeatures.PostalAddressPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "PostalAddress":
						__gong__assignPointer(&inst.PostalAddress, rhs, identifierMap)
					}
				case *aixmfeatures.PostalAddressType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "TimeInterval":
						__gong__assignSliceOfPointers(&inst.TimeInterval, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "SpecialDateAuthority":
						__gong__assignSliceOfPointers(&inst.SpecialDateAuthority, rhs, identifierMap)
					case "DeliveryPoint":
						__gong__assignPointer(&inst.DeliveryPoint, rhs, identifierMap)
					case "City":
						__gong__assignPointer(&inst.City, rhs, identifierMap)
					case "AdministrativeArea":
						__gong__assignPointer(&inst.AdministrativeArea, rhs, identifierMap)
					case "PostalCode":
						__gong__assignPointer(&inst.PostalCode, rhs, identifierMap)
					case "Country":
						__gong__assignPointer(&inst.Country, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *aixmfeatures.PrecisionApproachRadarTimeSlicePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "PrecisionApproachRadarTimeSlice":
						__gong__assignPointer(&inst.PrecisionApproachRadarTimeSlice, rhs, identifierMap)
					}
				case *aixmfeatures.PrecisionApproachRadarTimeSliceType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "ValidTime":
						__gong__assignPointer(&inst.ValidTime, rhs, identifierMap)
					case "Interpretation":
						inst.Interpretation = GongExtractString(rhs)
					case "SequenceNumber":
						inst.SequenceNumber = GongExtractInt(rhs)
					case "CorrectionNumber":
						inst.CorrectionNumber = GongExtractInt(rhs)
					case "TimeSliceMetadata":
						__gong__assignPointer(&inst.TimeSliceMetadata, rhs, identifierMap)
					case "FeatureLifetime":
						__gong__assignPointer(&inst.FeatureLifetime, rhs, identifierMap)
					case "SerialNumber":
						__gong__assignPointer(&inst.SerialNumber, rhs, identifierMap)
					case "Range_XSD":
						__gong__assignPointer(&inst.Range_XSD, rhs, identifierMap)
					case "RangeAccuracy":
						__gong__assignPointer(&inst.RangeAccuracy, rhs, identifierMap)
					case "DualChannel":
						__gong__assignPointer(&inst.DualChannel, rhs, identifierMap)
					case "MovingTargetIndicator":
						__gong__assignPointer(&inst.MovingTargetIndicator, rhs, identifierMap)
					case "StandbyPower":
						__gong__assignPointer(&inst.StandbyPower, rhs, identifierMap)
					case "Digital":
						__gong__assignPointer(&inst.Digital, rhs, identifierMap)
					case "MilitaryUseOnly":
						__gong__assignPointer(&inst.MilitaryUseOnly, rhs, identifierMap)
					case "SpecialUseOnly":
						__gong__assignPointer(&inst.SpecialUseOnly, rhs, identifierMap)
					case "SpecialAircraftOnly":
						__gong__assignPointer(&inst.SpecialAircraftOnly, rhs, identifierMap)
					case "MagneticVariation":
						__gong__assignPointer(&inst.MagneticVariation, rhs, identifierMap)
					case "MagneticVariationAccuracy":
						__gong__assignPointer(&inst.MagneticVariationAccuracy, rhs, identifierMap)
					case "DateMagneticVariation":
						__gong__assignPointer(&inst.DateMagneticVariation, rhs, identifierMap)
					case "Contact":
						__gong__assignSliceOfPointers(&inst.Contact, rhs, identifierMap)
					case "Location":
						__gong__assignPointer(&inst.Location, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "PrecisionApproachRadarType":
						__gong__assignPointer(&inst.PrecisionApproachRadarType, rhs, identifierMap)
					case "Slope":
						__gong__assignPointer(&inst.Slope, rhs, identifierMap)
					case "SlopeAccuracy":
						__gong__assignPointer(&inst.SlopeAccuracy, rhs, identifierMap)
					case "Reflector":
						__gong__assignSliceOfPointers(&inst.Reflector, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *aixmfeatures.PrecisionApproachRadarType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "BoundedBy":
						__gong__assignPointer(&inst.BoundedBy, rhs, identifierMap)
					case "FeatureMetadata":
						__gong__assignPointer(&inst.FeatureMetadata, rhs, identifierMap)
					case "TimeSlice":
						__gong__assignSliceOfPointers(&inst.TimeSlice, rhs, identifierMap)
					}
				case *aixmfeatures.PrimarySurveillanceRadarTimeSlicePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "PrimarySurveillanceRadarTimeSlice":
						__gong__assignPointer(&inst.PrimarySurveillanceRadarTimeSlice, rhs, identifierMap)
					}
				case *aixmfeatures.PrimarySurveillanceRadarTimeSliceType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "ValidTime":
						__gong__assignPointer(&inst.ValidTime, rhs, identifierMap)
					case "Interpretation":
						inst.Interpretation = GongExtractString(rhs)
					case "SequenceNumber":
						inst.SequenceNumber = GongExtractInt(rhs)
					case "CorrectionNumber":
						inst.CorrectionNumber = GongExtractInt(rhs)
					case "TimeSliceMetadata":
						__gong__assignPointer(&inst.TimeSliceMetadata, rhs, identifierMap)
					case "FeatureLifetime":
						__gong__assignPointer(&inst.FeatureLifetime, rhs, identifierMap)
					case "SerialNumber":
						__gong__assignPointer(&inst.SerialNumber, rhs, identifierMap)
					case "Range_XSD":
						__gong__assignPointer(&inst.Range_XSD, rhs, identifierMap)
					case "RangeAccuracy":
						__gong__assignPointer(&inst.RangeAccuracy, rhs, identifierMap)
					case "DualChannel":
						__gong__assignPointer(&inst.DualChannel, rhs, identifierMap)
					case "MovingTargetIndicator":
						__gong__assignPointer(&inst.MovingTargetIndicator, rhs, identifierMap)
					case "StandbyPower":
						__gong__assignPointer(&inst.StandbyPower, rhs, identifierMap)
					case "Digital":
						__gong__assignPointer(&inst.Digital, rhs, identifierMap)
					case "MilitaryUseOnly":
						__gong__assignPointer(&inst.MilitaryUseOnly, rhs, identifierMap)
					case "SpecialUseOnly":
						__gong__assignPointer(&inst.SpecialUseOnly, rhs, identifierMap)
					case "SpecialAircraftOnly":
						__gong__assignPointer(&inst.SpecialAircraftOnly, rhs, identifierMap)
					case "MagneticVariation":
						__gong__assignPointer(&inst.MagneticVariation, rhs, identifierMap)
					case "MagneticVariationAccuracy":
						__gong__assignPointer(&inst.MagneticVariationAccuracy, rhs, identifierMap)
					case "DateMagneticVariation":
						__gong__assignPointer(&inst.DateMagneticVariation, rhs, identifierMap)
					case "Contact":
						__gong__assignSliceOfPointers(&inst.Contact, rhs, identifierMap)
					case "Location":
						__gong__assignPointer(&inst.Location, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "VerticalCoverageAltitude":
						__gong__assignPointer(&inst.VerticalCoverageAltitude, rhs, identifierMap)
					case "VerticalCoverageDistance":
						__gong__assignPointer(&inst.VerticalCoverageDistance, rhs, identifierMap)
					case "VerticalCoverageAzimuth":
						__gong__assignPointer(&inst.VerticalCoverageAzimuth, rhs, identifierMap)
					case "AntennaTiltFixed":
						__gong__assignPointer(&inst.AntennaTiltFixed, rhs, identifierMap)
					case "TiltAngle":
						__gong__assignPointer(&inst.TiltAngle, rhs, identifierMap)
					case "AutomatedRadarTerminalSystem":
						__gong__assignPointer(&inst.AutomatedRadarTerminalSystem, rhs, identifierMap)
					case "GroundStation":
						__gong__assignSliceOfPointers(&inst.GroundStation, rhs, identifierMap)
					case "Type_XSD":
						__gong__assignPointer(&inst.Type_XSD, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *aixmfeatures.PrimarySurveillanceRadarType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "BoundedBy":
						__gong__assignPointer(&inst.BoundedBy, rhs, identifierMap)
					case "FeatureMetadata":
						__gong__assignPointer(&inst.FeatureMetadata, rhs, identifierMap)
					case "TimeSlice":
						__gong__assignSliceOfPointers(&inst.TimeSlice, rhs, identifierMap)
					}
				case *aixmfeatures.RadarComponentPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "RadarComponent":
						__gong__assignPointer(&inst.RadarComponent, rhs, identifierMap)
					}
				case *aixmfeatures.RadarComponentType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "CollocationGroup":
						__gong__assignPointer(&inst.CollocationGroup, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "TheRadarEquipment":
						__gong__assignPointer(&inst.TheRadarEquipment, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *aixmfeatures.RadarEquipmentPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "Type_XSD":
						inst.Type_XSD = GongExtractString(rhs)
					case "Href":
						inst.Href = GongExtractString(rhs)
					case "Role":
						inst.Role = GongExtractString(rhs)
					case "Arcrole":
						inst.Arcrole = GongExtractString(rhs)
					case "Title":
						inst.Title = GongExtractString(rhs)
					case "Show":
						inst.Show = GongExtractString(rhs)
					case "Actuate":
						inst.Actuate = GongExtractString(rhs)
					}
				case *aixmfeatures.RadarSystemTimeSlicePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "RadarSystemTimeSlice":
						__gong__assignPointer(&inst.RadarSystemTimeSlice, rhs, identifierMap)
					}
				case *aixmfeatures.RadarSystemTimeSliceType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "ValidTime":
						__gong__assignPointer(&inst.ValidTime, rhs, identifierMap)
					case "Interpretation":
						inst.Interpretation = GongExtractString(rhs)
					case "SequenceNumber":
						inst.SequenceNumber = GongExtractInt(rhs)
					case "CorrectionNumber":
						inst.CorrectionNumber = GongExtractInt(rhs)
					case "TimeSliceMetadata":
						__gong__assignPointer(&inst.TimeSliceMetadata, rhs, identifierMap)
					case "FeatureLifetime":
						__gong__assignPointer(&inst.FeatureLifetime, rhs, identifierMap)
					case "Type_XSD":
						__gong__assignPointer(&inst.Type_XSD, rhs, identifierMap)
					case "Model":
						__gong__assignPointer(&inst.Model, rhs, identifierMap)
					case "GeneralTerrainMonitor":
						__gong__assignPointer(&inst.GeneralTerrainMonitor, rhs, identifierMap)
					case "BroadcastIdentifier":
						__gong__assignPointer(&inst.BroadcastIdentifier, rhs, identifierMap)
					case "RadarEquipment":
						__gong__assignSliceOfPointers(&inst.RadarEquipment, rhs, identifierMap)
					case "Office":
						__gong__assignSliceOfPointers(&inst.Office, rhs, identifierMap)
					case "AirportHeliport":
						__gong__assignPointer(&inst.AirportHeliport, rhs, identifierMap)
					case "PARRunway":
						__gong__assignSliceOfPointers(&inst.PARRunway, rhs, identifierMap)
					case "Location":
						__gong__assignPointer(&inst.Location, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *aixmfeatures.RadarSystemType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "BoundedBy":
						__gong__assignPointer(&inst.BoundedBy, rhs, identifierMap)
					case "FeatureMetadata":
						__gong__assignPointer(&inst.FeatureMetadata, rhs, identifierMap)
					case "TimeSlice":
						__gong__assignSliceOfPointers(&inst.TimeSlice, rhs, identifierMap)
					}
				case *aixmfeatures.ReflectorPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "Reflector":
						__gong__assignPointer(&inst.Reflector, rhs, identifierMap)
					}
				case *aixmfeatures.ReflectorType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "Type_XSD":
						__gong__assignPointer(&inst.Type_XSD, rhs, identifierMap)
					case "TouchdownReflector":
						__gong__assignPointer(&inst.TouchdownReflector, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *aixmfeatures.RunwayCentrelinePointPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "Type_XSD":
						inst.Type_XSD = GongExtractString(rhs)
					case "Href":
						inst.Href = GongExtractString(rhs)
					case "Role":
						inst.Role = GongExtractString(rhs)
					case "Arcrole":
						inst.Arcrole = GongExtractString(rhs)
					case "Title":
						inst.Title = GongExtractString(rhs)
					case "Show":
						inst.Show = GongExtractString(rhs)
					case "Actuate":
						inst.Actuate = GongExtractString(rhs)
					}
				case *aixmfeatures.RunwayDirectionPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "Type_XSD":
						inst.Type_XSD = GongExtractString(rhs)
					case "Href":
						inst.Href = GongExtractString(rhs)
					case "Role":
						inst.Role = GongExtractString(rhs)
					case "Arcrole":
						inst.Arcrole = GongExtractString(rhs)
					case "Title":
						inst.Title = GongExtractString(rhs)
					case "Show":
						inst.Show = GongExtractString(rhs)
					case "Actuate":
						inst.Actuate = GongExtractString(rhs)
					}
				case *aixmfeatures.RunwayPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "Type_XSD":
						inst.Type_XSD = GongExtractString(rhs)
					case "Href":
						inst.Href = GongExtractString(rhs)
					case "Role":
						inst.Role = GongExtractString(rhs)
					case "Arcrole":
						inst.Arcrole = GongExtractString(rhs)
					case "Title":
						inst.Title = GongExtractString(rhs)
					case "Show":
						inst.Show = GongExtractString(rhs)
					case "Actuate":
						inst.Actuate = GongExtractString(rhs)
					}
				case *aixmfeatures.SDFTimeSlicePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "SDFTimeSlice":
						__gong__assignPointer(&inst.SDFTimeSlice, rhs, identifierMap)
					}
				case *aixmfeatures.SDFTimeSliceType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "ValidTime":
						__gong__assignPointer(&inst.ValidTime, rhs, identifierMap)
					case "Interpretation":
						inst.Interpretation = GongExtractString(rhs)
					case "SequenceNumber":
						inst.SequenceNumber = GongExtractInt(rhs)
					case "CorrectionNumber":
						inst.CorrectionNumber = GongExtractInt(rhs)
					case "TimeSliceMetadata":
						__gong__assignPointer(&inst.TimeSliceMetadata, rhs, identifierMap)
					case "FeatureLifetime":
						__gong__assignPointer(&inst.FeatureLifetime, rhs, identifierMap)
					case "Designator":
						__gong__assignPointer(&inst.Designator, rhs, identifierMap)
					case "EmissionClass":
						__gong__assignPointer(&inst.EmissionClass, rhs, identifierMap)
					case "Mobile":
						__gong__assignPointer(&inst.Mobile, rhs, identifierMap)
					case "MagneticVariation":
						__gong__assignPointer(&inst.MagneticVariation, rhs, identifierMap)
					case "MagneticVariationAccuracy":
						__gong__assignPointer(&inst.MagneticVariationAccuracy, rhs, identifierMap)
					case "DateMagneticVariation":
						__gong__assignPointer(&inst.DateMagneticVariation, rhs, identifierMap)
					case "FlightChecked":
						__gong__assignPointer(&inst.FlightChecked, rhs, identifierMap)
					case "Location":
						__gong__assignPointer(&inst.Location, rhs, identifierMap)
					case "Authority":
						__gong__assignSliceOfPointers(&inst.Authority, rhs, identifierMap)
					case "Monitoring":
						__gong__assignSliceOfPointers(&inst.Monitoring, rhs, identifierMap)
					case "Availability":
						__gong__assignSliceOfPointers(&inst.Availability, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "Frequency":
						__gong__assignPointer(&inst.Frequency, rhs, identifierMap)
					case "MagneticBearing":
						__gong__assignPointer(&inst.MagneticBearing, rhs, identifierMap)
					case "TrueBearing":
						__gong__assignPointer(&inst.TrueBearing, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *aixmfeatures.SDFType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "BoundedBy":
						__gong__assignPointer(&inst.BoundedBy, rhs, identifierMap)
					case "FeatureMetadata":
						__gong__assignPointer(&inst.FeatureMetadata, rhs, identifierMap)
					case "TimeSlice":
						__gong__assignSliceOfPointers(&inst.TimeSlice, rhs, identifierMap)
					}
				case *aixmfeatures.SecondarySurveillanceRadarTimeSlicePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "SecondarySurveillanceRadarTimeSlice":
						__gong__assignPointer(&inst.SecondarySurveillanceRadarTimeSlice, rhs, identifierMap)
					}
				case *aixmfeatures.SecondarySurveillanceRadarTimeSliceType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "ValidTime":
						__gong__assignPointer(&inst.ValidTime, rhs, identifierMap)
					case "Interpretation":
						inst.Interpretation = GongExtractString(rhs)
					case "SequenceNumber":
						inst.SequenceNumber = GongExtractInt(rhs)
					case "CorrectionNumber":
						inst.CorrectionNumber = GongExtractInt(rhs)
					case "TimeSliceMetadata":
						__gong__assignPointer(&inst.TimeSliceMetadata, rhs, identifierMap)
					case "FeatureLifetime":
						__gong__assignPointer(&inst.FeatureLifetime, rhs, identifierMap)
					case "SerialNumber":
						__gong__assignPointer(&inst.SerialNumber, rhs, identifierMap)
					case "Range_XSD":
						__gong__assignPointer(&inst.Range_XSD, rhs, identifierMap)
					case "RangeAccuracy":
						__gong__assignPointer(&inst.RangeAccuracy, rhs, identifierMap)
					case "DualChannel":
						__gong__assignPointer(&inst.DualChannel, rhs, identifierMap)
					case "MovingTargetIndicator":
						__gong__assignPointer(&inst.MovingTargetIndicator, rhs, identifierMap)
					case "StandbyPower":
						__gong__assignPointer(&inst.StandbyPower, rhs, identifierMap)
					case "Digital":
						__gong__assignPointer(&inst.Digital, rhs, identifierMap)
					case "MilitaryUseOnly":
						__gong__assignPointer(&inst.MilitaryUseOnly, rhs, identifierMap)
					case "SpecialUseOnly":
						__gong__assignPointer(&inst.SpecialUseOnly, rhs, identifierMap)
					case "SpecialAircraftOnly":
						__gong__assignPointer(&inst.SpecialAircraftOnly, rhs, identifierMap)
					case "MagneticVariation":
						__gong__assignPointer(&inst.MagneticVariation, rhs, identifierMap)
					case "MagneticVariationAccuracy":
						__gong__assignPointer(&inst.MagneticVariationAccuracy, rhs, identifierMap)
					case "DateMagneticVariation":
						__gong__assignPointer(&inst.DateMagneticVariation, rhs, identifierMap)
					case "Contact":
						__gong__assignSliceOfPointers(&inst.Contact, rhs, identifierMap)
					case "Location":
						__gong__assignPointer(&inst.Location, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "VerticalCoverageAltitude":
						__gong__assignPointer(&inst.VerticalCoverageAltitude, rhs, identifierMap)
					case "VerticalCoverageDistance":
						__gong__assignPointer(&inst.VerticalCoverageDistance, rhs, identifierMap)
					case "VerticalCoverageAzimuth":
						__gong__assignPointer(&inst.VerticalCoverageAzimuth, rhs, identifierMap)
					case "AntennaTiltFixed":
						__gong__assignPointer(&inst.AntennaTiltFixed, rhs, identifierMap)
					case "TiltAngle":
						__gong__assignPointer(&inst.TiltAngle, rhs, identifierMap)
					case "AutomatedRadarTerminalSystem":
						__gong__assignPointer(&inst.AutomatedRadarTerminalSystem, rhs, identifierMap)
					case "GroundStation":
						__gong__assignSliceOfPointers(&inst.GroundStation, rhs, identifierMap)
					case "Transponder":
						__gong__assignPointer(&inst.Transponder, rhs, identifierMap)
					case "Autonomous":
						__gong__assignPointer(&inst.Autonomous, rhs, identifierMap)
					case "Monopulse":
						__gong__assignPointer(&inst.Monopulse, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *aixmfeatures.SecondarySurveillanceRadarType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "BoundedBy":
						__gong__assignPointer(&inst.BoundedBy, rhs, identifierMap)
					case "FeatureMetadata":
						__gong__assignPointer(&inst.FeatureMetadata, rhs, identifierMap)
					case "TimeSlice":
						__gong__assignSliceOfPointers(&inst.TimeSlice, rhs, identifierMap)
					}
				case *aixmfeatures.SignificantPointInAirspaceTimeSlicePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "SignificantPointInAirspaceTimeSlice":
						__gong__assignPointer(&inst.SignificantPointInAirspaceTimeSlice, rhs, identifierMap)
					}
				case *aixmfeatures.SignificantPointInAirspaceTimeSliceType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "ValidTime":
						__gong__assignPointer(&inst.ValidTime, rhs, identifierMap)
					case "Interpretation":
						inst.Interpretation = GongExtractString(rhs)
					case "SequenceNumber":
						inst.SequenceNumber = GongExtractInt(rhs)
					case "CorrectionNumber":
						inst.CorrectionNumber = GongExtractInt(rhs)
					case "TimeSliceMetadata":
						__gong__assignPointer(&inst.TimeSliceMetadata, rhs, identifierMap)
					case "FeatureLifetime":
						__gong__assignPointer(&inst.FeatureLifetime, rhs, identifierMap)
					case "Type_XSD":
						__gong__assignPointer(&inst.Type_XSD, rhs, identifierMap)
					case "RelativeLocation":
						__gong__assignPointer(&inst.RelativeLocation, rhs, identifierMap)
					case "ContainingAirspace":
						__gong__assignPointer(&inst.ContainingAirspace, rhs, identifierMap)
					case "Location_fixDesignatedPoint":
						__gong__assignPointer(&inst.Location_fixDesignatedPoint, rhs, identifierMap)
					case "Location_navaidSystem":
						__gong__assignPointer(&inst.Location_navaidSystem, rhs, identifierMap)
					case "Location_position":
						__gong__assignPointer(&inst.Location_position, rhs, identifierMap)
					case "Location_runwayPoint":
						__gong__assignPointer(&inst.Location_runwayPoint, rhs, identifierMap)
					case "Location_aimingPoint":
						__gong__assignPointer(&inst.Location_aimingPoint, rhs, identifierMap)
					case "Location_airportReferencePoint":
						__gong__assignPointer(&inst.Location_airportReferencePoint, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *aixmfeatures.SignificantPointInAirspaceType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "BoundedBy":
						__gong__assignPointer(&inst.BoundedBy, rhs, identifierMap)
					case "FeatureMetadata":
						__gong__assignPointer(&inst.FeatureMetadata, rhs, identifierMap)
					case "TimeSlice":
						__gong__assignSliceOfPointers(&inst.TimeSlice, rhs, identifierMap)
					}
				case *aixmfeatures.SpecialNavigationStationStatusPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "SpecialNavigationStationStatus":
						__gong__assignPointer(&inst.SpecialNavigationStationStatus, rhs, identifierMap)
					}
				case *aixmfeatures.SpecialNavigationStationStatusType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "TimeInterval":
						__gong__assignSliceOfPointers(&inst.TimeInterval, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "SpecialDateAuthority":
						__gong__assignSliceOfPointers(&inst.SpecialDateAuthority, rhs, identifierMap)
					case "OperationalStatus":
						__gong__assignPointer(&inst.OperationalStatus, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *aixmfeatures.SpecialNavigationStationTimeSlicePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "SpecialNavigationStationTimeSlice":
						__gong__assignPointer(&inst.SpecialNavigationStationTimeSlice, rhs, identifierMap)
					}
				case *aixmfeatures.SpecialNavigationStationTimeSliceType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "ValidTime":
						__gong__assignPointer(&inst.ValidTime, rhs, identifierMap)
					case "Interpretation":
						inst.Interpretation = GongExtractString(rhs)
					case "SequenceNumber":
						inst.SequenceNumber = GongExtractInt(rhs)
					case "CorrectionNumber":
						inst.CorrectionNumber = GongExtractInt(rhs)
					case "TimeSliceMetadata":
						__gong__assignPointer(&inst.TimeSliceMetadata, rhs, identifierMap)
					case "FeatureLifetime":
						__gong__assignPointer(&inst.FeatureLifetime, rhs, identifierMap)
					case "Type_XSD":
						__gong__assignPointer(&inst.Type_XSD, rhs, identifierMap)
					case "Frequency":
						__gong__assignPointer(&inst.Frequency, rhs, identifierMap)
					case "Emission":
						__gong__assignPointer(&inst.Emission, rhs, identifierMap)
					case "SystemChain":
						__gong__assignPointer(&inst.SystemChain, rhs, identifierMap)
					case "ResponsibleOrganisation":
						__gong__assignPointer(&inst.ResponsibleOrganisation, rhs, identifierMap)
					case "Position":
						__gong__assignPointer(&inst.Position, rhs, identifierMap)
					case "Availability":
						__gong__assignSliceOfPointers(&inst.Availability, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *aixmfeatures.SpecialNavigationStationType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "BoundedBy":
						__gong__assignPointer(&inst.BoundedBy, rhs, identifierMap)
					case "FeatureMetadata":
						__gong__assignPointer(&inst.FeatureMetadata, rhs, identifierMap)
					case "TimeSlice":
						__gong__assignSliceOfPointers(&inst.TimeSlice, rhs, identifierMap)
					}
				case *aixmfeatures.SpecialNavigationSystemPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "Type_XSD":
						inst.Type_XSD = GongExtractString(rhs)
					case "Href":
						inst.Href = GongExtractString(rhs)
					case "Role":
						inst.Role = GongExtractString(rhs)
					case "Arcrole":
						inst.Arcrole = GongExtractString(rhs)
					case "Title":
						inst.Title = GongExtractString(rhs)
					case "Show":
						inst.Show = GongExtractString(rhs)
					case "Actuate":
						inst.Actuate = GongExtractString(rhs)
					}
				case *aixmfeatures.SpecialNavigationSystemTimeSlicePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "SpecialNavigationSystemTimeSlice":
						__gong__assignPointer(&inst.SpecialNavigationSystemTimeSlice, rhs, identifierMap)
					}
				case *aixmfeatures.SpecialNavigationSystemTimeSliceType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "ValidTime":
						__gong__assignPointer(&inst.ValidTime, rhs, identifierMap)
					case "Interpretation":
						inst.Interpretation = GongExtractString(rhs)
					case "SequenceNumber":
						inst.SequenceNumber = GongExtractInt(rhs)
					case "CorrectionNumber":
						inst.CorrectionNumber = GongExtractInt(rhs)
					case "TimeSliceMetadata":
						__gong__assignPointer(&inst.TimeSliceMetadata, rhs, identifierMap)
					case "FeatureLifetime":
						__gong__assignPointer(&inst.FeatureLifetime, rhs, identifierMap)
					case "Type_XSD":
						__gong__assignPointer(&inst.Type_XSD, rhs, identifierMap)
					case "Designator":
						__gong__assignPointer(&inst.Designator, rhs, identifierMap)
					case "ResponsibleOrganisation":
						__gong__assignPointer(&inst.ResponsibleOrganisation, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *aixmfeatures.SpecialNavigationSystemType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "BoundedBy":
						__gong__assignPointer(&inst.BoundedBy, rhs, identifierMap)
					case "FeatureMetadata":
						__gong__assignPointer(&inst.FeatureMetadata, rhs, identifierMap)
					case "TimeSlice":
						__gong__assignSliceOfPointers(&inst.TimeSlice, rhs, identifierMap)
					}
				case *aixmfeatures.SurveillanceGroundStationPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "SurveillanceGroundStation":
						__gong__assignPointer(&inst.SurveillanceGroundStation, rhs, identifierMap)
					}
				case *aixmfeatures.SurveillanceGroundStationType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "VideoMap":
						__gong__assignPointer(&inst.VideoMap, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "TheUnit":
						__gong__assignPointer(&inst.TheUnit, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *aixmfeatures.TACANTimeSlicePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "TACANTimeSlice":
						__gong__assignPointer(&inst.TACANTimeSlice, rhs, identifierMap)
					}
				case *aixmfeatures.TACANTimeSliceType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "ValidTime":
						__gong__assignPointer(&inst.ValidTime, rhs, identifierMap)
					case "Interpretation":
						inst.Interpretation = GongExtractString(rhs)
					case "SequenceNumber":
						inst.SequenceNumber = GongExtractInt(rhs)
					case "CorrectionNumber":
						inst.CorrectionNumber = GongExtractInt(rhs)
					case "TimeSliceMetadata":
						__gong__assignPointer(&inst.TimeSliceMetadata, rhs, identifierMap)
					case "FeatureLifetime":
						__gong__assignPointer(&inst.FeatureLifetime, rhs, identifierMap)
					case "Designator":
						__gong__assignPointer(&inst.Designator, rhs, identifierMap)
					case "EmissionClass":
						__gong__assignPointer(&inst.EmissionClass, rhs, identifierMap)
					case "Mobile":
						__gong__assignPointer(&inst.Mobile, rhs, identifierMap)
					case "MagneticVariation":
						__gong__assignPointer(&inst.MagneticVariation, rhs, identifierMap)
					case "MagneticVariationAccuracy":
						__gong__assignPointer(&inst.MagneticVariationAccuracy, rhs, identifierMap)
					case "DateMagneticVariation":
						__gong__assignPointer(&inst.DateMagneticVariation, rhs, identifierMap)
					case "FlightChecked":
						__gong__assignPointer(&inst.FlightChecked, rhs, identifierMap)
					case "Location":
						__gong__assignPointer(&inst.Location, rhs, identifierMap)
					case "Authority":
						__gong__assignSliceOfPointers(&inst.Authority, rhs, identifierMap)
					case "Monitoring":
						__gong__assignSliceOfPointers(&inst.Monitoring, rhs, identifierMap)
					case "Availability":
						__gong__assignSliceOfPointers(&inst.Availability, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "Channel":
						__gong__assignPointer(&inst.Channel, rhs, identifierMap)
					case "Declination":
						__gong__assignPointer(&inst.Declination, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *aixmfeatures.TACANType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "BoundedBy":
						__gong__assignPointer(&inst.BoundedBy, rhs, identifierMap)
					case "FeatureMetadata":
						__gong__assignPointer(&inst.FeatureMetadata, rhs, identifierMap)
					case "TimeSlice":
						__gong__assignSliceOfPointers(&inst.TimeSlice, rhs, identifierMap)
					}
				case *aixmfeatures.TelephoneContactPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "TelephoneContact":
						__gong__assignPointer(&inst.TelephoneContact, rhs, identifierMap)
					}
				case *aixmfeatures.TelephoneContactType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "TimeInterval":
						__gong__assignSliceOfPointers(&inst.TimeInterval, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "SpecialDateAuthority":
						__gong__assignSliceOfPointers(&inst.SpecialDateAuthority, rhs, identifierMap)
					case "Voice":
						__gong__assignPointer(&inst.Voice, rhs, identifierMap)
					case "Facsimile":
						__gong__assignPointer(&inst.Facsimile, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *aixmfeatures.TimesheetPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "Timesheet":
						__gong__assignPointer(&inst.Timesheet, rhs, identifierMap)
					}
				case *aixmfeatures.TimesheetType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "TimeReference":
						__gong__assignPointer(&inst.TimeReference, rhs, identifierMap)
					case "StartDate":
						__gong__assignPointer(&inst.StartDate, rhs, identifierMap)
					case "EndDate":
						__gong__assignPointer(&inst.EndDate, rhs, identifierMap)
					case "Day":
						__gong__assignPointer(&inst.Day, rhs, identifierMap)
					case "DayTil":
						__gong__assignPointer(&inst.DayTil, rhs, identifierMap)
					case "StartTime":
						__gong__assignPointer(&inst.StartTime, rhs, identifierMap)
					case "StartEvent":
						__gong__assignPointer(&inst.StartEvent, rhs, identifierMap)
					case "StartTimeRelativeEvent":
						__gong__assignPointer(&inst.StartTimeRelativeEvent, rhs, identifierMap)
					case "StartEventInterpretation":
						__gong__assignPointer(&inst.StartEventInterpretation, rhs, identifierMap)
					case "EndTime":
						__gong__assignPointer(&inst.EndTime, rhs, identifierMap)
					case "EndEvent":
						__gong__assignPointer(&inst.EndEvent, rhs, identifierMap)
					case "EndTimeRelativeEvent":
						__gong__assignPointer(&inst.EndTimeRelativeEvent, rhs, identifierMap)
					case "EndEventInterpretation":
						__gong__assignPointer(&inst.EndEventInterpretation, rhs, identifierMap)
					case "DaylightSavingAdjust":
						__gong__assignPointer(&inst.DaylightSavingAdjust, rhs, identifierMap)
					case "Excluded":
						__gong__assignPointer(&inst.Excluded, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *aixmfeatures.TouchDownLiftOffPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "Type_XSD":
						inst.Type_XSD = GongExtractString(rhs)
					case "Href":
						inst.Href = GongExtractString(rhs)
					case "Role":
						inst.Role = GongExtractString(rhs)
					case "Arcrole":
						inst.Arcrole = GongExtractString(rhs)
					case "Title":
						inst.Title = GongExtractString(rhs)
					case "Show":
						inst.Show = GongExtractString(rhs)
					case "Actuate":
						inst.Actuate = GongExtractString(rhs)
					}
				case *aixmfeatures.UnitPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "Type_XSD":
						inst.Type_XSD = GongExtractString(rhs)
					case "Href":
						inst.Href = GongExtractString(rhs)
					case "Role":
						inst.Role = GongExtractString(rhs)
					case "Arcrole":
						inst.Arcrole = GongExtractString(rhs)
					case "Title":
						inst.Title = GongExtractString(rhs)
					case "Show":
						inst.Show = GongExtractString(rhs)
					case "Actuate":
						inst.Actuate = GongExtractString(rhs)
					}
				case *aixmfeatures.VORPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "Type_XSD":
						inst.Type_XSD = GongExtractString(rhs)
					case "Href":
						inst.Href = GongExtractString(rhs)
					case "Role":
						inst.Role = GongExtractString(rhs)
					case "Arcrole":
						inst.Arcrole = GongExtractString(rhs)
					case "Title":
						inst.Title = GongExtractString(rhs)
					case "Show":
						inst.Show = GongExtractString(rhs)
					case "Actuate":
						inst.Actuate = GongExtractString(rhs)
					}
				case *aixmfeatures.VORTimeSlicePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "VORTimeSlice":
						__gong__assignPointer(&inst.VORTimeSlice, rhs, identifierMap)
					}
				case *aixmfeatures.VORTimeSliceType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "ValidTime":
						__gong__assignPointer(&inst.ValidTime, rhs, identifierMap)
					case "Interpretation":
						inst.Interpretation = GongExtractString(rhs)
					case "SequenceNumber":
						inst.SequenceNumber = GongExtractInt(rhs)
					case "CorrectionNumber":
						inst.CorrectionNumber = GongExtractInt(rhs)
					case "TimeSliceMetadata":
						__gong__assignPointer(&inst.TimeSliceMetadata, rhs, identifierMap)
					case "FeatureLifetime":
						__gong__assignPointer(&inst.FeatureLifetime, rhs, identifierMap)
					case "Designator":
						__gong__assignPointer(&inst.Designator, rhs, identifierMap)
					case "EmissionClass":
						__gong__assignPointer(&inst.EmissionClass, rhs, identifierMap)
					case "Mobile":
						__gong__assignPointer(&inst.Mobile, rhs, identifierMap)
					case "MagneticVariation":
						__gong__assignPointer(&inst.MagneticVariation, rhs, identifierMap)
					case "MagneticVariationAccuracy":
						__gong__assignPointer(&inst.MagneticVariationAccuracy, rhs, identifierMap)
					case "DateMagneticVariation":
						__gong__assignPointer(&inst.DateMagneticVariation, rhs, identifierMap)
					case "FlightChecked":
						__gong__assignPointer(&inst.FlightChecked, rhs, identifierMap)
					case "Location":
						__gong__assignPointer(&inst.Location, rhs, identifierMap)
					case "Authority":
						__gong__assignSliceOfPointers(&inst.Authority, rhs, identifierMap)
					case "Monitoring":
						__gong__assignSliceOfPointers(&inst.Monitoring, rhs, identifierMap)
					case "Availability":
						__gong__assignSliceOfPointers(&inst.Availability, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "Type_XSD":
						__gong__assignPointer(&inst.Type_XSD, rhs, identifierMap)
					case "Frequency":
						__gong__assignPointer(&inst.Frequency, rhs, identifierMap)
					case "ZeroBearingDirection":
						__gong__assignPointer(&inst.ZeroBearingDirection, rhs, identifierMap)
					case "Declination":
						__gong__assignPointer(&inst.Declination, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *aixmfeatures.VORType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "BoundedBy":
						__gong__assignPointer(&inst.BoundedBy, rhs, identifierMap)
					case "FeatureMetadata":
						__gong__assignPointer(&inst.FeatureMetadata, rhs, identifierMap)
					case "TimeSlice":
						__gong__assignSliceOfPointers(&inst.TimeSlice, rhs, identifierMap)
					}
				case *AIXMBasicMessage:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "BoundedBy":
						__gong__assignPointer(&inst.BoundedBy, rhs, identifierMap)
					case "SequenceNumber":
						inst.SequenceNumber = GongExtractInt(rhs)
					case "MessageMetadata":
						__gong__assignPointer(&inst.MessageMetadata, rhs, identifierMap)
					case "AggregationType":
						inst.AggregationType = GongExtractString(rhs)
					case "HasMember":
						__gong__assignSliceOfPointers(&inst.HasMember, rhs, identifierMap)
					}
				case *AIXMBasicMessageType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "BoundedBy":
						__gong__assignPointer(&inst.BoundedBy, rhs, identifierMap)
					case "SequenceNumber":
						inst.SequenceNumber = GongExtractInt(rhs)
					case "MessageMetadata":
						__gong__assignPointer(&inst.MessageMetadata, rhs, identifierMap)
					case "AggregationType":
						inst.AggregationType = GongExtractString(rhs)
					case "HasMember":
						__gong__assignSliceOfPointers(&inst.HasMember, rhs, identifierMap)
					}
				case *BasicMessageMemberAIXMPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "Type_XSD":
						inst.Type_XSD = GongExtractString(rhs)
					case "Href":
						inst.Href = GongExtractString(rhs)
					case "Role":
						inst.Role = GongExtractString(rhs)
					case "Arcrole":
						inst.Arcrole = GongExtractString(rhs)
					case "Title":
						inst.Title = GongExtractString(rhs)
					case "Show":
						inst.Show = GongExtractString(rhs)
					case "Actuate":
						inst.Actuate = GongExtractString(rhs)
					case "Navaid":
						__gong__assignPointer(&inst.Navaid, rhs, identifierMap)
					case "VOR":
						__gong__assignPointer(&inst.VOR, rhs, identifierMap)
					case "DME":
						__gong__assignPointer(&inst.DME, rhs, identifierMap)
					case "TACAN":
						__gong__assignPointer(&inst.TACAN, rhs, identifierMap)
					case "NDB":
						__gong__assignPointer(&inst.NDB, rhs, identifierMap)
					case "Localizer":
						__gong__assignPointer(&inst.Localizer, rhs, identifierMap)
					case "Glidepath":
						__gong__assignPointer(&inst.Glidepath, rhs, identifierMap)
					case "MarkerBeacon":
						__gong__assignPointer(&inst.MarkerBeacon, rhs, identifierMap)
					case "SDF":
						__gong__assignPointer(&inst.SDF, rhs, identifierMap)
					case "DirectionFinder":
						__gong__assignPointer(&inst.DirectionFinder, rhs, identifierMap)
					case "Azimuth":
						__gong__assignPointer(&inst.Azimuth, rhs, identifierMap)
					case "Elevation":
						__gong__assignPointer(&inst.Elevation, rhs, identifierMap)
					case "CheckpointVOR":
						__gong__assignPointer(&inst.CheckpointVOR, rhs, identifierMap)
					case "CheckpointINS":
						__gong__assignPointer(&inst.CheckpointINS, rhs, identifierMap)
					case "SpecialNavigationSystem":
						__gong__assignPointer(&inst.SpecialNavigationSystem, rhs, identifierMap)
					case "SpecialNavigationStation":
						__gong__assignPointer(&inst.SpecialNavigationStation, rhs, identifierMap)
					case "DesignatedPoint":
						__gong__assignPointer(&inst.DesignatedPoint, rhs, identifierMap)
					case "SignificantPointInAirspace":
						__gong__assignPointer(&inst.SignificantPointInAirspace, rhs, identifierMap)
					case "AngleIndication":
						__gong__assignPointer(&inst.AngleIndication, rhs, identifierMap)
					case "DistanceIndication":
						__gong__assignPointer(&inst.DistanceIndication, rhs, identifierMap)
					case "RadarSystem":
						__gong__assignPointer(&inst.RadarSystem, rhs, identifierMap)
					case "PrimarySurveillanceRadar":
						__gong__assignPointer(&inst.PrimarySurveillanceRadar, rhs, identifierMap)
					case "SecondarySurveillanceRadar":
						__gong__assignPointer(&inst.SecondarySurveillanceRadar, rhs, identifierMap)
					case "PrecisionApproachRadar":
						__gong__assignPointer(&inst.PrecisionApproachRadar, rhs, identifierMap)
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
								if inst, ok := instance.(xlink.GongstructIF); ok && stage.XlinkStage != nil {
									inst.UnstageVoid(stage.XlinkStage)
								}
								if inst, ok := instance.(gml.GongstructIF); ok && stage.GmlStage != nil {
									inst.UnstageVoid(stage.GmlStage)
								}
								if inst, ok := instance.(aixmabstractgmlobjecttypes.GongstructIF); ok && stage.AixmabstractgmlobjecttypesStage != nil {
									inst.UnstageVoid(stage.AixmabstractgmlobjecttypesStage)
								}
								if inst, ok := instance.(aixmdatatypes.GongstructIF); ok && stage.AixmdatatypesStage != nil {
									inst.UnstageVoid(stage.AixmdatatypesStage)
								}
								if inst, ok := instance.(aixmfeatures.GongstructIF); ok && stage.AixmfeaturesStage != nil {
									inst.UnstageVoid(stage.AixmfeaturesStage)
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
	if stage.XlinkStage != nil {
		stage.XlinkStage.ResetMapStrings()
	}
	if stage.GmlStage != nil {
		stage.GmlStage.ResetMapStrings()
	}
	if stage.AixmabstractgmlobjecttypesStage != nil {
		stage.AixmabstractgmlobjecttypesStage.ResetMapStrings()
	}
	if stage.AixmdatatypesStage != nil {
		stage.AixmdatatypesStage.ResetMapStrings()
	}
	if stage.AixmfeaturesStage != nil {
		stage.AixmfeaturesStage.ResetMapStrings()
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
type AIXMBasicMessageUnmarshaller struct{}

func (u *AIXMBasicMessageUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(AIXMBasicMessage), stage, identifier, instanceName, preserveOrder)
}

func (u *AIXMBasicMessageUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*AIXMBasicMessage)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Id":
		instance.Id = GongExtractString(valueExpr)
	case "Description":
		instance.Description = GongExtractString(valueExpr)
	case "SequenceNumber":
		instance.SequenceNumber = GongExtractInt(valueExpr)
	case "AggregationType":
		instance.AggregationType = GongExtractString(valueExpr)
	case "HasMember":
		GongUnmarshallSliceOfPointers(&instance.HasMember, valueExpr, identifierMap)
	}
	return nil
}

type AIXMBasicMessageTypeUnmarshaller struct{}

func (u *AIXMBasicMessageTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(AIXMBasicMessageType), stage, identifier, instanceName, preserveOrder)
}

func (u *AIXMBasicMessageTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*AIXMBasicMessageType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Id":
		instance.Id = GongExtractString(valueExpr)
	case "Description":
		instance.Description = GongExtractString(valueExpr)
	case "SequenceNumber":
		instance.SequenceNumber = GongExtractInt(valueExpr)
	case "AggregationType":
		instance.AggregationType = GongExtractString(valueExpr)
	case "HasMember":
		GongUnmarshallSliceOfPointers(&instance.HasMember, valueExpr, identifierMap)
	}
	return nil
}

type BasicMessageMemberAIXMPropertyTypeUnmarshaller struct{}

func (u *BasicMessageMemberAIXMPropertyTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(BasicMessageMemberAIXMPropertyType), stage, identifier, instanceName, preserveOrder)
}

func (u *BasicMessageMemberAIXMPropertyTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*BasicMessageMemberAIXMPropertyType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "NilReason":
		instance.NilReason = GongExtractString(valueExpr)
	case "Type_XSD":
		instance.Type_XSD = GongExtractString(valueExpr)
	case "Href":
		instance.Href = GongExtractString(valueExpr)
	case "Role":
		instance.Role = GongExtractString(valueExpr)
	case "Arcrole":
		instance.Arcrole = GongExtractString(valueExpr)
	case "Title":
		instance.Title = GongExtractString(valueExpr)
	case "Show":
		instance.Show = GongExtractString(valueExpr)
	case "Actuate":
		instance.Actuate = GongExtractString(valueExpr)
	}
	return nil
}
