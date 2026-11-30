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
	"github.com/fullstack-lang/gong/app/xsd/tests/aixm/procedure/go/models/aixmfeatures"
	"github.com/fullstack-lang/gong/app/xsd/tests/aixm/procedure/go/models/aixmdatatypes"
	"github.com/fullstack-lang/gong/app/xsd/tests/aixm/procedure/go/models/aixmabstractgmlobjecttypes"
	"github.com/fullstack-lang/gong/app/xsd/tests/aixm/procedure/go/models/gml"
	"github.com/fullstack-lang/gong/app/xsd/tests/aixm/procedure/go/models/xlink"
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

// ParseAstOwnDirectory parses only this stage's own file (stage_procedure.go) inside dirPath
func (stage *Stage) ParseAstOwnDirectory(dirPath string, preserveOrder bool) error {
	stageFilePath := filepath.Join(dirPath, "stage_procedure.go")
	if _, err := os.Stat(stageFilePath); os.IsNotExist(err) {
		return nil
	}
	inFile, fset, err := gong_runtime.ParseAstFile(stageFilePath)
	if err != nil {
		return err
	}
	return stage.ParseAstFileFromAst(inFile, fset, preserveOrder)
}

// ParseAstOwnDirectoryFiles parses only this stage's own file (stage_procedure.go) from an in-memory directory map
func (stage *Stage) ParseAstOwnDirectoryFiles(files map[string][]byte, preserveOrder bool) error {
	raw, ok := files["stage_procedure.go"]
	if !ok {
		return nil
	}
	fset := token.NewFileSet()
	inFile, err := parser.ParseFile(fset, "stage_procedure.go", raw, parser.ParseComments)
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
		for _, inst := range tmpStage.GmlStage.GetInstancesByOrder[*gml.AbstractCurveSegmentType]() {
			if exp := tmpStage.GmlStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.GmlStage.IsExternalInstance(inst) {
				ord := tmpStage.GmlStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.GmlStage, 1000000+ord)
				stage.GmlStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GmlStage.GetInstancesByOrder[*gml.AbstractCurveType]() {
			if exp := tmpStage.GmlStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.GmlStage.IsExternalInstance(inst) {
				ord := tmpStage.GmlStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.GmlStage, 1000000+ord)
				stage.GmlStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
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
		for _, inst := range tmpStage.GmlStage.GetInstancesByOrder[*gml.AbstractRingPropertyType]() {
			if exp := tmpStage.GmlStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.GmlStage.IsExternalInstance(inst) {
				ord := tmpStage.GmlStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.GmlStage, 1000000+ord)
				stage.GmlStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GmlStage.GetInstancesByOrder[*gml.AbstractRingType]() {
			if exp := tmpStage.GmlStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.GmlStage.IsExternalInstance(inst) {
				ord := tmpStage.GmlStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.GmlStage, 1000000+ord)
				stage.GmlStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GmlStage.GetInstancesByOrder[*gml.AbstractSurfacePatchType]() {
			if exp := tmpStage.GmlStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.GmlStage.IsExternalInstance(inst) {
				ord := tmpStage.GmlStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.GmlStage, 1000000+ord)
				stage.GmlStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GmlStage.GetInstancesByOrder[*gml.AbstractSurfaceType]() {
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
		for _, inst := range tmpStage.GmlStage.GetInstancesByOrder[*gml.AngleType]() {
			if exp := tmpStage.GmlStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.GmlStage.IsExternalInstance(inst) {
				ord := tmpStage.GmlStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.GmlStage, 1000000+ord)
				stage.GmlStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GmlStage.GetInstancesByOrder[*gml.ArcByCenterPointType]() {
			if exp := tmpStage.GmlStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.GmlStage.IsExternalInstance(inst) {
				ord := tmpStage.GmlStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.GmlStage, 1000000+ord)
				stage.GmlStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GmlStage.GetInstancesByOrder[*gml.ArcStringType]() {
			if exp := tmpStage.GmlStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.GmlStage.IsExternalInstance(inst) {
				ord := tmpStage.GmlStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.GmlStage, 1000000+ord)
				stage.GmlStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GmlStage.GetInstancesByOrder[*gml.ArcType]() {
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
		for _, inst := range tmpStage.GmlStage.GetInstancesByOrder[*gml.CircleByCenterPointType]() {
			if exp := tmpStage.GmlStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.GmlStage.IsExternalInstance(inst) {
				ord := tmpStage.GmlStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.GmlStage, 1000000+ord)
				stage.GmlStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GmlStage.GetInstancesByOrder[*gml.CircleType]() {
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
		for _, inst := range tmpStage.GmlStage.GetInstancesByOrder[*gml.CompositeCurveType]() {
			if exp := tmpStage.GmlStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.GmlStage.IsExternalInstance(inst) {
				ord := tmpStage.GmlStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.GmlStage, 1000000+ord)
				stage.GmlStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GmlStage.GetInstancesByOrder[*gml.CurvePropertyType]() {
			if exp := tmpStage.GmlStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.GmlStage.IsExternalInstance(inst) {
				ord := tmpStage.GmlStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.GmlStage, 1000000+ord)
				stage.GmlStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GmlStage.GetInstancesByOrder[*gml.CurveSegmentArrayPropertyType]() {
			if exp := tmpStage.GmlStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.GmlStage.IsExternalInstance(inst) {
				ord := tmpStage.GmlStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.GmlStage, 1000000+ord)
				stage.GmlStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GmlStage.GetInstancesByOrder[*gml.CurveType]() {
			if exp := tmpStage.GmlStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.GmlStage.IsExternalInstance(inst) {
				ord := tmpStage.GmlStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.GmlStage, 1000000+ord)
				stage.GmlStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GmlStage.GetInstancesByOrder[*gml.DirectPositionListType]() {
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
		for _, inst := range tmpStage.GmlStage.GetInstancesByOrder[*gml.GeodesicStringType]() {
			if exp := tmpStage.GmlStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.GmlStage.IsExternalInstance(inst) {
				ord := tmpStage.GmlStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.GmlStage, 1000000+ord)
				stage.GmlStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GmlStage.GetInstancesByOrder[*gml.GeodesicType]() {
			if exp := tmpStage.GmlStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.GmlStage.IsExternalInstance(inst) {
				ord := tmpStage.GmlStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.GmlStage, 1000000+ord)
				stage.GmlStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GmlStage.GetInstancesByOrder[*gml.LengthType]() {
			if exp := tmpStage.GmlStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.GmlStage.IsExternalInstance(inst) {
				ord := tmpStage.GmlStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.GmlStage, 1000000+ord)
				stage.GmlStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GmlStage.GetInstancesByOrder[*gml.LineStringSegmentType]() {
			if exp := tmpStage.GmlStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.GmlStage.IsExternalInstance(inst) {
				ord := tmpStage.GmlStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.GmlStage, 1000000+ord)
				stage.GmlStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GmlStage.GetInstancesByOrder[*gml.MeasureType]() {
			if exp := tmpStage.GmlStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.GmlStage.IsExternalInstance(inst) {
				ord := tmpStage.GmlStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.GmlStage, 1000000+ord)
				stage.GmlStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GmlStage.GetInstancesByOrder[*gml.OrientableCurveType]() {
			if exp := tmpStage.GmlStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.GmlStage.IsExternalInstance(inst) {
				ord := tmpStage.GmlStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.GmlStage, 1000000+ord)
				stage.GmlStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GmlStage.GetInstancesByOrder[*gml.PointPropertyType]() {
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
		for _, inst := range tmpStage.GmlStage.GetInstancesByOrder[*gml.PolygonPatchType]() {
			if exp := tmpStage.GmlStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.GmlStage.IsExternalInstance(inst) {
				ord := tmpStage.GmlStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.GmlStage, 1000000+ord)
				stage.GmlStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GmlStage.GetInstancesByOrder[*gml.RingType]() {
			if exp := tmpStage.GmlStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.GmlStage.IsExternalInstance(inst) {
				ord := tmpStage.GmlStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.GmlStage, 1000000+ord)
				stage.GmlStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GmlStage.GetInstancesByOrder[*gml.SurfacePatchArrayPropertyType]() {
			if exp := tmpStage.GmlStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.GmlStage.IsExternalInstance(inst) {
				ord := tmpStage.GmlStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.GmlStage, 1000000+ord)
				stage.GmlStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GmlStage.GetInstancesByOrder[*gml.SurfaceType]() {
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
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeATCReportingType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeAerialRefuellingPointType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeAircraftCategoryType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeAircraftEngineNumberType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeAircraftEngineType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeAircraftICAOType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeAircraftType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeAircraftWingspanClassType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeAltitudeAdjustmentType]() {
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
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeApproachEquipmentAdditionalType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeApproachGuidanceType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeApproachPrefixType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeApproachType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeApprovalType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeArcDirectionType]() {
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
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeCommunicationModeType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeCourseType]() {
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
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeDesignStandardType]() {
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
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeDirectionReferenceType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeDirectionTurnType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeEquipmentAntiCollisionType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeEquipmentUnavailableType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeFinalGuidanceType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeFreeFlightType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeHeightReferenceType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeHoldingUsageType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeHoldingUseType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeICAOCountryType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeMilitaryRoutePointType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeMinimaFinalApproachPathType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeMinimumAltitudeType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeMinimumHeightType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeMissedApproachType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeNavigationAreaRestrictionType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeNavigationAreaType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeNavigationEquipmentType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeNavigationSpecificationType]() {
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
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeObstacleAssessmentSurfaceType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeObstructionIdSurfaceZoneType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeProcedureAvailabilityType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeProcedureCodingStandardType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeProcedureDistanceType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeProcedureFixRoleType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeProcedurePhaseType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeRNPType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeRVSMPointRoleType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeRVSMType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeReferencePathIdentifierType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeReferenceRoleType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeRelativePositionType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeRouteIndicatorType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeSafeAltitudeType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeSegmentPathType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeSegmentTerminationType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeSideType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeSpeedReferenceType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeTAAType]() {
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
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeTrajectoryType]() {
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
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeUpperAlphaType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeValueInterpretationType]() {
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
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeWakeTurbulenceType]() {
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
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.NoNumberType]() {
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
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.TextInstructionType]() {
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
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.TextPropertyNameType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.TextSIDSTARDesignatorType]() {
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
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.ValAlarmLimitType]() {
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
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.ValChannelNumberType]() {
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
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.ValHexType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.ValSlopeType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.ValSpeedType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.ValTemperatureType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.ValWeightType]() {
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
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_42]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_43]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_44]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_45]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_46]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_47]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_48]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_49]() {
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
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_50]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_51]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_52]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_53]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_54]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_55]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_56]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_57]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_58]() {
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
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AbstractApproachLegType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AbstractProcedureType]() {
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
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AbstractSegmentLegType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AbstractSegmentPointType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AerialRefuellingPointType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AircraftCharacteristicPropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AircraftCharacteristicType]() {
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
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AltimeterSourcePropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AltitudeAdjustmentPropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AltitudeAdjustmentType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AngleIndicationPropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AngleUsePropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AngleUseType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ApproachAltitudeTablePropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ApproachAltitudeTableType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ApproachConditionPropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ApproachConditionType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ApproachDistanceTablePropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ApproachDistanceTableType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ApproachTimingTablePropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ApproachTimingTableType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ArrivalFeederLegTimeSlicePropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ArrivalFeederLegTimeSliceType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ArrivalFeederLegType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ArrivalLegTimeSlicePropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ArrivalLegTimeSliceType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ArrivalLegType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.CircleSectorPropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.CircleSectorType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.CirclingAreaTimeSlicePropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.CirclingAreaTimeSliceType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.CirclingAreaType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.CirclingRestrictionPropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.CirclingRestrictionType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.CurvePropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.CurveType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.DMEPropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.DepartureArrivalConditionPropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.DepartureArrivalConditionType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.DepartureLegTimeSlicePropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.DepartureLegTimeSliceType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.DepartureLegType]() {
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
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.DistanceIndicationPropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ElevatedCurveType]() {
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
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ElevatedSurfaceType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.EnRouteSegmentPointType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.EquipmentUnavailableAdjustmentColumnPropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.EquipmentUnavailableAdjustmentColumnType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.EquipmentUnavailableAdjustmentPropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.EquipmentUnavailableAdjustmentType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.FASDataBlockPropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.FASDataBlockType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.FinalLegTimeSlicePropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.FinalLegTimeSliceType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.FinalLegType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.FinalProfilePropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.FinalProfileType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.HoldingAssessmentTimeSlicePropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.HoldingAssessmentTimeSliceType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.HoldingAssessmentType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.HoldingPatternDistancePropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.HoldingPatternDistanceType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.HoldingPatternDurationPropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.HoldingPatternDurationType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.HoldingPatternPropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.HoldingPatternTimeSlicePropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.HoldingPatternTimeSliceType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.HoldingPatternType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.HoldingUsePropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.HoldingUseType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.InitialLegTimeSlicePropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.InitialLegTimeSliceType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.InitialLegType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.InstrumentApproachProcedurePropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.InstrumentApproachProcedureTimeSlicePropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.InstrumentApproachProcedureTimeSliceType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.InstrumentApproachProcedureType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.IntermediateLegTimeSlicePropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.IntermediateLegTimeSliceType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.IntermediateLegType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.LandingTakeoffAreaCollectionPropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.LandingTakeoffAreaCollectionType]() {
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
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.MinimaPropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.MinimaType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.MissedApproachGroupPropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.MissedApproachGroupType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.MissedApproachLegTimeSlicePropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.MissedApproachLegTimeSliceType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.MissedApproachLegType]() {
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
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavigationAreaRestrictionTimeSlicePropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavigationAreaRestrictionTimeSliceType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavigationAreaRestrictionType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavigationAreaSectorPropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavigationAreaSectorType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavigationAreaTimeSlicePropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavigationAreaTimeSliceType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavigationAreaType]() {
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
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ObstacleAssessmentAreaPropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ObstacleAssessmentAreaType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ObstaclePlacementPropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ObstaclePlacementType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ObstructionPropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ObstructionType]() {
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
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PointReferencePropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PointReferenceType]() {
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
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ProcedureAvailabilityPropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ProcedureAvailabilityType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ProcedureDMETimeSlicePropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ProcedureDMETimeSliceType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ProcedureDMEType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ProcedurePropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ProcedureTransitionLegPropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ProcedureTransitionLegType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ProcedureTransitionPropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ProcedureTransitionType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.RadarSystemPropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.RadioFrequencyAreaPropertyType]() {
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
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SafeAltitudeAreaPropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SafeAltitudeAreaSectorPropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SafeAltitudeAreaSectorType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SafeAltitudeAreaTimeSlicePropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SafeAltitudeAreaTimeSliceType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SafeAltitudeAreaType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SectorDesignPropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SectorDesignType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SegmentLegPropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SegmentPointPropertyType]() {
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
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.StandardInstrumentArrivalPropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.StandardInstrumentArrivalTimeSlicePropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.StandardInstrumentArrivalTimeSliceType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.StandardInstrumentArrivalType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.StandardInstrumentDeparturePropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.StandardInstrumentDepartureTimeSlicePropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.StandardInstrumentDepartureTimeSliceType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.StandardInstrumentDepartureType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SurfacePropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SurfaceType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.TerminalArrivalAreaSectorPropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.TerminalArrivalAreaSectorType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.TerminalArrivalAreaTimeSlicePropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.TerminalArrivalAreaTimeSliceType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.TerminalArrivalAreaType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.TerminalSegmentPointPropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.TerminalSegmentPointType]() {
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
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.UnplannedHoldingPropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.UnplannedHoldingTimeSlicePropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.UnplannedHoldingTimeSliceType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.UnplannedHoldingType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.VerticalStructurePropertyType]() {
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
		"github.com/fullstack-lang/gong/app/xsd/tests/aixm/procedure/go/models/xlink": true,
		"github.com/fullstack-lang/gong/app/xsd/tests/aixm/procedure/go/models/gml": true,
		"github.com/fullstack-lang/gong/app/xsd/tests/aixm/procedure/go/models/aixmabstractgmlobjecttypes": true,
		"github.com/fullstack-lang/gong/app/xsd/tests/aixm/procedure/go/models/aixmdatatypes": true,
		"github.com/fullstack-lang/gong/app/xsd/tests/aixm/procedure/go/models/aixmfeatures": true,
		"github.com/fullstack-lang/gong/app/xsd/tests/aixm/procedure/go/models": true,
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
		case "github.com/fullstack-lang/gong/app/xsd/tests/aixm/procedure/go/models/xlink":
			aliasToCanonical[alias] = "xlink"
		case "github.com/fullstack-lang/gong/app/xsd/tests/aixm/procedure/go/models/gml":
			aliasToCanonical[alias] = "gml"
		case "github.com/fullstack-lang/gong/app/xsd/tests/aixm/procedure/go/models/aixmabstractgmlobjecttypes":
			aliasToCanonical[alias] = "aixmabstractgmlobjecttypes"
		case "github.com/fullstack-lang/gong/app/xsd/tests/aixm/procedure/go/models/aixmdatatypes":
			aliasToCanonical[alias] = "aixmdatatypes"
		case "github.com/fullstack-lang/gong/app/xsd/tests/aixm/procedure/go/models/aixmfeatures":
			aliasToCanonical[alias] = "aixmfeatures"
		case "github.com/fullstack-lang/gong/app/xsd/tests/aixm/procedure/go/models":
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
			identifierMap[strings.Replace(instance.GongGetIdentifier(stage), "__models__", "__procedure__", 1)] = instance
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
		} else if pkgAlias == "" || pkgAlias == "models" || pkgAlias == "procedure" || len(inFile.Imports) == 0 {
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
			case "AbstractCurveSegmentType":
				if ev.IsTombstone {
					if stage.GmlStage != nil {
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.GmlStage.AbstractCurveSegmentTypeOrder {
							stage.GmlStage.AbstractCurveSegmentTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(gml.AbstractCurveSegmentType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.GmlStage != nil {
						stage.GmlStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AbstractCurveType":
				if ev.IsTombstone {
					if stage.GmlStage != nil {
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.GmlStage.AbstractCurveTypeOrder {
							stage.GmlStage.AbstractCurveTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(gml.AbstractCurveType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.GmlStage != nil {
						stage.GmlStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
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
			case "AbstractRingPropertyType":
				if ev.IsTombstone {
					if stage.GmlStage != nil {
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.GmlStage.AbstractRingPropertyTypeOrder {
							stage.GmlStage.AbstractRingPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(gml.AbstractRingPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.GmlStage != nil {
						stage.GmlStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AbstractRingType":
				if ev.IsTombstone {
					if stage.GmlStage != nil {
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.GmlStage.AbstractRingTypeOrder {
							stage.GmlStage.AbstractRingTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(gml.AbstractRingType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.GmlStage != nil {
						stage.GmlStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AbstractSurfacePatchType":
				if ev.IsTombstone {
					if stage.GmlStage != nil {
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.GmlStage.AbstractSurfacePatchTypeOrder {
							stage.GmlStage.AbstractSurfacePatchTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(gml.AbstractSurfacePatchType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.GmlStage != nil {
						stage.GmlStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AbstractSurfaceType":
				if ev.IsTombstone {
					if stage.GmlStage != nil {
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.GmlStage.AbstractSurfaceTypeOrder {
							stage.GmlStage.AbstractSurfaceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(gml.AbstractSurfaceType)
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
			case "AngleType":
				if ev.IsTombstone {
					if stage.GmlStage != nil {
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.GmlStage.AngleTypeOrder {
							stage.GmlStage.AngleTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(gml.AngleType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.GmlStage != nil {
						stage.GmlStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ArcByCenterPointType":
				if ev.IsTombstone {
					if stage.GmlStage != nil {
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.GmlStage.ArcByCenterPointTypeOrder {
							stage.GmlStage.ArcByCenterPointTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(gml.ArcByCenterPointType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.GmlStage != nil {
						stage.GmlStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ArcStringType":
				if ev.IsTombstone {
					if stage.GmlStage != nil {
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.GmlStage.ArcStringTypeOrder {
							stage.GmlStage.ArcStringTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(gml.ArcStringType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.GmlStage != nil {
						stage.GmlStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ArcType":
				if ev.IsTombstone {
					if stage.GmlStage != nil {
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.GmlStage.ArcTypeOrder {
							stage.GmlStage.ArcTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(gml.ArcType)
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
			case "CircleByCenterPointType":
				if ev.IsTombstone {
					if stage.GmlStage != nil {
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.GmlStage.CircleByCenterPointTypeOrder {
							stage.GmlStage.CircleByCenterPointTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(gml.CircleByCenterPointType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.GmlStage != nil {
						stage.GmlStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CircleType":
				if ev.IsTombstone {
					if stage.GmlStage != nil {
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.GmlStage.CircleTypeOrder {
							stage.GmlStage.CircleTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(gml.CircleType)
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
			case "CompositeCurveType":
				if ev.IsTombstone {
					if stage.GmlStage != nil {
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.GmlStage.CompositeCurveTypeOrder {
							stage.GmlStage.CompositeCurveTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(gml.CompositeCurveType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.GmlStage != nil {
						stage.GmlStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CurvePropertyType":
				if ev.IsTombstone {
					if stage.GmlStage != nil {
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.GmlStage.CurvePropertyTypeOrder {
							stage.GmlStage.CurvePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(gml.CurvePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.GmlStage != nil {
						stage.GmlStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CurveSegmentArrayPropertyType":
				if ev.IsTombstone {
					if stage.GmlStage != nil {
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.GmlStage.CurveSegmentArrayPropertyTypeOrder {
							stage.GmlStage.CurveSegmentArrayPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(gml.CurveSegmentArrayPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.GmlStage != nil {
						stage.GmlStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CurveType":
				if ev.IsTombstone {
					if stage.GmlStage != nil {
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.GmlStage.CurveTypeOrder {
							stage.GmlStage.CurveTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(gml.CurveType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.GmlStage != nil {
						stage.GmlStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "DirectPositionListType":
				if ev.IsTombstone {
					if stage.GmlStage != nil {
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.GmlStage.DirectPositionListTypeOrder {
							stage.GmlStage.DirectPositionListTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(gml.DirectPositionListType)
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
			case "GeodesicStringType":
				if ev.IsTombstone {
					if stage.GmlStage != nil {
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.GmlStage.GeodesicStringTypeOrder {
							stage.GmlStage.GeodesicStringTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(gml.GeodesicStringType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.GmlStage != nil {
						stage.GmlStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "GeodesicType":
				if ev.IsTombstone {
					if stage.GmlStage != nil {
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.GmlStage.GeodesicTypeOrder {
							stage.GmlStage.GeodesicTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(gml.GeodesicType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.GmlStage != nil {
						stage.GmlStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "LengthType":
				if ev.IsTombstone {
					if stage.GmlStage != nil {
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.GmlStage.LengthTypeOrder {
							stage.GmlStage.LengthTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(gml.LengthType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.GmlStage != nil {
						stage.GmlStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "LineStringSegmentType":
				if ev.IsTombstone {
					if stage.GmlStage != nil {
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.GmlStage.LineStringSegmentTypeOrder {
							stage.GmlStage.LineStringSegmentTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(gml.LineStringSegmentType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.GmlStage != nil {
						stage.GmlStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "MeasureType":
				if ev.IsTombstone {
					if stage.GmlStage != nil {
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.GmlStage.MeasureTypeOrder {
							stage.GmlStage.MeasureTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(gml.MeasureType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.GmlStage != nil {
						stage.GmlStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "OrientableCurveType":
				if ev.IsTombstone {
					if stage.GmlStage != nil {
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.GmlStage.OrientableCurveTypeOrder {
							stage.GmlStage.OrientableCurveTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(gml.OrientableCurveType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.GmlStage != nil {
						stage.GmlStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "PointPropertyType":
				if ev.IsTombstone {
					if stage.GmlStage != nil {
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.GmlStage.PointPropertyTypeOrder {
							stage.GmlStage.PointPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(gml.PointPropertyType)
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
			case "PolygonPatchType":
				if ev.IsTombstone {
					if stage.GmlStage != nil {
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.GmlStage.PolygonPatchTypeOrder {
							stage.GmlStage.PolygonPatchTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(gml.PolygonPatchType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.GmlStage != nil {
						stage.GmlStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "RingType":
				if ev.IsTombstone {
					if stage.GmlStage != nil {
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.GmlStage.RingTypeOrder {
							stage.GmlStage.RingTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(gml.RingType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.GmlStage != nil {
						stage.GmlStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "SurfacePatchArrayPropertyType":
				if ev.IsTombstone {
					if stage.GmlStage != nil {
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.GmlStage.SurfacePatchArrayPropertyTypeOrder {
							stage.GmlStage.SurfacePatchArrayPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(gml.SurfacePatchArrayPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.GmlStage != nil {
						stage.GmlStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "SurfaceType":
				if ev.IsTombstone {
					if stage.GmlStage != nil {
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.GmlStage.SurfaceTypeOrder {
							stage.GmlStage.SurfaceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(gml.SurfaceType)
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
			case "CodeATCReportingType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeATCReportingTypeOrder {
							stage.AixmdatatypesStage.CodeATCReportingTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeATCReportingType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeAerialRefuellingPointType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeAerialRefuellingPointTypeOrder {
							stage.AixmdatatypesStage.CodeAerialRefuellingPointTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeAerialRefuellingPointType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeAircraftCategoryType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeAircraftCategoryTypeOrder {
							stage.AixmdatatypesStage.CodeAircraftCategoryTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeAircraftCategoryType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeAircraftEngineNumberType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeAircraftEngineNumberTypeOrder {
							stage.AixmdatatypesStage.CodeAircraftEngineNumberTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeAircraftEngineNumberType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeAircraftEngineType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeAircraftEngineTypeOrder {
							stage.AixmdatatypesStage.CodeAircraftEngineTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeAircraftEngineType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeAircraftICAOType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeAircraftICAOTypeOrder {
							stage.AixmdatatypesStage.CodeAircraftICAOTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeAircraftICAOType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeAircraftType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeAircraftTypeOrder {
							stage.AixmdatatypesStage.CodeAircraftTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeAircraftType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeAircraftWingspanClassType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeAircraftWingspanClassTypeOrder {
							stage.AixmdatatypesStage.CodeAircraftWingspanClassTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeAircraftWingspanClassType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeAltitudeAdjustmentType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeAltitudeAdjustmentTypeOrder {
							stage.AixmdatatypesStage.CodeAltitudeAdjustmentTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeAltitudeAdjustmentType)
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
			case "CodeApproachEquipmentAdditionalType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeApproachEquipmentAdditionalTypeOrder {
							stage.AixmdatatypesStage.CodeApproachEquipmentAdditionalTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeApproachEquipmentAdditionalType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeApproachGuidanceType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeApproachGuidanceTypeOrder {
							stage.AixmdatatypesStage.CodeApproachGuidanceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeApproachGuidanceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeApproachPrefixType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeApproachPrefixTypeOrder {
							stage.AixmdatatypesStage.CodeApproachPrefixTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeApproachPrefixType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeApproachType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeApproachTypeOrder {
							stage.AixmdatatypesStage.CodeApproachTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeApproachType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeApprovalType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeApprovalTypeOrder {
							stage.AixmdatatypesStage.CodeApprovalTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeApprovalType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeArcDirectionType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeArcDirectionTypeOrder {
							stage.AixmdatatypesStage.CodeArcDirectionTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeArcDirectionType)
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
			case "CodeCommunicationModeType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeCommunicationModeTypeOrder {
							stage.AixmdatatypesStage.CodeCommunicationModeTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeCommunicationModeType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeCourseType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeCourseTypeOrder {
							stage.AixmdatatypesStage.CodeCourseTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeCourseType)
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
			case "CodeDesignStandardType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeDesignStandardTypeOrder {
							stage.AixmdatatypesStage.CodeDesignStandardTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeDesignStandardType)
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
			case "CodeDirectionTurnType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeDirectionTurnTypeOrder {
							stage.AixmdatatypesStage.CodeDirectionTurnTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeDirectionTurnType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeEquipmentAntiCollisionType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeEquipmentAntiCollisionTypeOrder {
							stage.AixmdatatypesStage.CodeEquipmentAntiCollisionTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeEquipmentAntiCollisionType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeEquipmentUnavailableType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeEquipmentUnavailableTypeOrder {
							stage.AixmdatatypesStage.CodeEquipmentUnavailableTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeEquipmentUnavailableType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeFinalGuidanceType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeFinalGuidanceTypeOrder {
							stage.AixmdatatypesStage.CodeFinalGuidanceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeFinalGuidanceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeFreeFlightType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeFreeFlightTypeOrder {
							stage.AixmdatatypesStage.CodeFreeFlightTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeFreeFlightType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeHeightReferenceType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeHeightReferenceTypeOrder {
							stage.AixmdatatypesStage.CodeHeightReferenceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeHeightReferenceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeHoldingUsageType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeHoldingUsageTypeOrder {
							stage.AixmdatatypesStage.CodeHoldingUsageTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeHoldingUsageType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeHoldingUseType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeHoldingUseTypeOrder {
							stage.AixmdatatypesStage.CodeHoldingUseTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeHoldingUseType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeICAOCountryType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeICAOCountryTypeOrder {
							stage.AixmdatatypesStage.CodeICAOCountryTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeICAOCountryType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeMilitaryRoutePointType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeMilitaryRoutePointTypeOrder {
							stage.AixmdatatypesStage.CodeMilitaryRoutePointTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeMilitaryRoutePointType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeMinimaFinalApproachPathType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeMinimaFinalApproachPathTypeOrder {
							stage.AixmdatatypesStage.CodeMinimaFinalApproachPathTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeMinimaFinalApproachPathType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeMinimumAltitudeType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeMinimumAltitudeTypeOrder {
							stage.AixmdatatypesStage.CodeMinimumAltitudeTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeMinimumAltitudeType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeMinimumHeightType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeMinimumHeightTypeOrder {
							stage.AixmdatatypesStage.CodeMinimumHeightTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeMinimumHeightType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeMissedApproachType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeMissedApproachTypeOrder {
							stage.AixmdatatypesStage.CodeMissedApproachTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeMissedApproachType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeNavigationAreaRestrictionType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeNavigationAreaRestrictionTypeOrder {
							stage.AixmdatatypesStage.CodeNavigationAreaRestrictionTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeNavigationAreaRestrictionType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeNavigationAreaType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeNavigationAreaTypeOrder {
							stage.AixmdatatypesStage.CodeNavigationAreaTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeNavigationAreaType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeNavigationEquipmentType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeNavigationEquipmentTypeOrder {
							stage.AixmdatatypesStage.CodeNavigationEquipmentTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeNavigationEquipmentType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeNavigationSpecificationType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeNavigationSpecificationTypeOrder {
							stage.AixmdatatypesStage.CodeNavigationSpecificationTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeNavigationSpecificationType)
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
			case "CodeObstacleAssessmentSurfaceType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeObstacleAssessmentSurfaceTypeOrder {
							stage.AixmdatatypesStage.CodeObstacleAssessmentSurfaceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeObstacleAssessmentSurfaceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeObstructionIdSurfaceZoneType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeObstructionIdSurfaceZoneTypeOrder {
							stage.AixmdatatypesStage.CodeObstructionIdSurfaceZoneTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeObstructionIdSurfaceZoneType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeProcedureAvailabilityType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeProcedureAvailabilityTypeOrder {
							stage.AixmdatatypesStage.CodeProcedureAvailabilityTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeProcedureAvailabilityType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeProcedureCodingStandardType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeProcedureCodingStandardTypeOrder {
							stage.AixmdatatypesStage.CodeProcedureCodingStandardTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeProcedureCodingStandardType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeProcedureDistanceType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeProcedureDistanceTypeOrder {
							stage.AixmdatatypesStage.CodeProcedureDistanceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeProcedureDistanceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeProcedureFixRoleType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeProcedureFixRoleTypeOrder {
							stage.AixmdatatypesStage.CodeProcedureFixRoleTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeProcedureFixRoleType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeProcedurePhaseType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeProcedurePhaseTypeOrder {
							stage.AixmdatatypesStage.CodeProcedurePhaseTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeProcedurePhaseType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeRNPType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeRNPTypeOrder {
							stage.AixmdatatypesStage.CodeRNPTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeRNPType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeRVSMPointRoleType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeRVSMPointRoleTypeOrder {
							stage.AixmdatatypesStage.CodeRVSMPointRoleTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeRVSMPointRoleType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeRVSMType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeRVSMTypeOrder {
							stage.AixmdatatypesStage.CodeRVSMTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeRVSMType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeReferencePathIdentifierType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeReferencePathIdentifierTypeOrder {
							stage.AixmdatatypesStage.CodeReferencePathIdentifierTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeReferencePathIdentifierType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeReferenceRoleType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeReferenceRoleTypeOrder {
							stage.AixmdatatypesStage.CodeReferenceRoleTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeReferenceRoleType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeRelativePositionType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeRelativePositionTypeOrder {
							stage.AixmdatatypesStage.CodeRelativePositionTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeRelativePositionType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeRouteIndicatorType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeRouteIndicatorTypeOrder {
							stage.AixmdatatypesStage.CodeRouteIndicatorTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeRouteIndicatorType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeSafeAltitudeType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeSafeAltitudeTypeOrder {
							stage.AixmdatatypesStage.CodeSafeAltitudeTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeSafeAltitudeType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeSegmentPathType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeSegmentPathTypeOrder {
							stage.AixmdatatypesStage.CodeSegmentPathTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeSegmentPathType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeSegmentTerminationType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeSegmentTerminationTypeOrder {
							stage.AixmdatatypesStage.CodeSegmentTerminationTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeSegmentTerminationType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeSideType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeSideTypeOrder {
							stage.AixmdatatypesStage.CodeSideTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeSideType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeSpeedReferenceType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeSpeedReferenceTypeOrder {
							stage.AixmdatatypesStage.CodeSpeedReferenceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeSpeedReferenceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeTAAType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeTAATypeOrder {
							stage.AixmdatatypesStage.CodeTAATypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeTAAType)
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
			case "CodeTrajectoryType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeTrajectoryTypeOrder {
							stage.AixmdatatypesStage.CodeTrajectoryTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeTrajectoryType)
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
			case "CodeUpperAlphaType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeUpperAlphaTypeOrder {
							stage.AixmdatatypesStage.CodeUpperAlphaTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeUpperAlphaType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeValueInterpretationType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeValueInterpretationTypeOrder {
							stage.AixmdatatypesStage.CodeValueInterpretationTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeValueInterpretationType)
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
			case "CodeWakeTurbulenceType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeWakeTurbulenceTypeOrder {
							stage.AixmdatatypesStage.CodeWakeTurbulenceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeWakeTurbulenceType)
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
			case "NoNumberType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.NoNumberTypeOrder {
							stage.AixmdatatypesStage.NoNumberTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.NoNumberType)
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
			case "TextInstructionType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.TextInstructionTypeOrder {
							stage.AixmdatatypesStage.TextInstructionTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.TextInstructionType)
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
			case "TextSIDSTARDesignatorType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.TextSIDSTARDesignatorTypeOrder {
							stage.AixmdatatypesStage.TextSIDSTARDesignatorTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.TextSIDSTARDesignatorType)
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
			case "ValAlarmLimitType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.ValAlarmLimitTypeOrder {
							stage.AixmdatatypesStage.ValAlarmLimitTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.ValAlarmLimitType)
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
			case "ValChannelNumberType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.ValChannelNumberTypeOrder {
							stage.AixmdatatypesStage.ValChannelNumberTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.ValChannelNumberType)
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
			case "ValHexType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.ValHexTypeOrder {
							stage.AixmdatatypesStage.ValHexTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.ValHexType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ValSlopeType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.ValSlopeTypeOrder {
							stage.AixmdatatypesStage.ValSlopeTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.ValSlopeType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ValSpeedType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.ValSpeedTypeOrder {
							stage.AixmdatatypesStage.ValSpeedTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.ValSpeedType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ValTemperatureType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.ValTemperatureTypeOrder {
							stage.AixmdatatypesStage.ValTemperatureTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.ValTemperatureType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ValWeightType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.ValWeightTypeOrder {
							stage.AixmdatatypesStage.ValWeightTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.ValWeightType)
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
			case "A_extension_42":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.A_extension_42Order {
							stage.AixmfeaturesStage.A_extension_42Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.A_extension_42)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "A_extension_43":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.A_extension_43Order {
							stage.AixmfeaturesStage.A_extension_43Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.A_extension_43)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "A_extension_44":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.A_extension_44Order {
							stage.AixmfeaturesStage.A_extension_44Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.A_extension_44)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "A_extension_45":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.A_extension_45Order {
							stage.AixmfeaturesStage.A_extension_45Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.A_extension_45)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "A_extension_46":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.A_extension_46Order {
							stage.AixmfeaturesStage.A_extension_46Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.A_extension_46)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "A_extension_47":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.A_extension_47Order {
							stage.AixmfeaturesStage.A_extension_47Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.A_extension_47)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "A_extension_48":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.A_extension_48Order {
							stage.AixmfeaturesStage.A_extension_48Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.A_extension_48)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "A_extension_49":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.A_extension_49Order {
							stage.AixmfeaturesStage.A_extension_49Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.A_extension_49)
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
			case "A_extension_50":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.A_extension_50Order {
							stage.AixmfeaturesStage.A_extension_50Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.A_extension_50)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "A_extension_51":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.A_extension_51Order {
							stage.AixmfeaturesStage.A_extension_51Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.A_extension_51)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "A_extension_52":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.A_extension_52Order {
							stage.AixmfeaturesStage.A_extension_52Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.A_extension_52)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "A_extension_53":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.A_extension_53Order {
							stage.AixmfeaturesStage.A_extension_53Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.A_extension_53)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "A_extension_54":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.A_extension_54Order {
							stage.AixmfeaturesStage.A_extension_54Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.A_extension_54)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "A_extension_55":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.A_extension_55Order {
							stage.AixmfeaturesStage.A_extension_55Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.A_extension_55)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "A_extension_56":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.A_extension_56Order {
							stage.AixmfeaturesStage.A_extension_56Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.A_extension_56)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "A_extension_57":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.A_extension_57Order {
							stage.AixmfeaturesStage.A_extension_57Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.A_extension_57)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "A_extension_58":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.A_extension_58Order {
							stage.AixmfeaturesStage.A_extension_58Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.A_extension_58)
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
			case "AbstractApproachLegType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.AbstractApproachLegTypeOrder {
							stage.AixmfeaturesStage.AbstractApproachLegTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.AbstractApproachLegType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AbstractProcedureType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.AbstractProcedureTypeOrder {
							stage.AixmfeaturesStage.AbstractProcedureTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.AbstractProcedureType)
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
			case "AbstractSegmentLegType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.AbstractSegmentLegTypeOrder {
							stage.AixmfeaturesStage.AbstractSegmentLegTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.AbstractSegmentLegType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AbstractSegmentPointType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.AbstractSegmentPointTypeOrder {
							stage.AixmfeaturesStage.AbstractSegmentPointTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.AbstractSegmentPointType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AerialRefuellingPointType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.AerialRefuellingPointTypeOrder {
							stage.AixmfeaturesStage.AerialRefuellingPointTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.AerialRefuellingPointType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AircraftCharacteristicPropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.AircraftCharacteristicPropertyTypeOrder {
							stage.AixmfeaturesStage.AircraftCharacteristicPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.AircraftCharacteristicPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AircraftCharacteristicType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.AircraftCharacteristicTypeOrder {
							stage.AixmfeaturesStage.AircraftCharacteristicTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.AircraftCharacteristicType)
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
			case "AltimeterSourcePropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.AltimeterSourcePropertyTypeOrder {
							stage.AixmfeaturesStage.AltimeterSourcePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.AltimeterSourcePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AltitudeAdjustmentPropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.AltitudeAdjustmentPropertyTypeOrder {
							stage.AixmfeaturesStage.AltitudeAdjustmentPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.AltitudeAdjustmentPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AltitudeAdjustmentType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.AltitudeAdjustmentTypeOrder {
							stage.AixmfeaturesStage.AltitudeAdjustmentTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.AltitudeAdjustmentType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AngleIndicationPropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.AngleIndicationPropertyTypeOrder {
							stage.AixmfeaturesStage.AngleIndicationPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.AngleIndicationPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AngleUsePropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.AngleUsePropertyTypeOrder {
							stage.AixmfeaturesStage.AngleUsePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.AngleUsePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AngleUseType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.AngleUseTypeOrder {
							stage.AixmfeaturesStage.AngleUseTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.AngleUseType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ApproachAltitudeTablePropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.ApproachAltitudeTablePropertyTypeOrder {
							stage.AixmfeaturesStage.ApproachAltitudeTablePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.ApproachAltitudeTablePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ApproachAltitudeTableType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.ApproachAltitudeTableTypeOrder {
							stage.AixmfeaturesStage.ApproachAltitudeTableTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.ApproachAltitudeTableType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ApproachConditionPropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.ApproachConditionPropertyTypeOrder {
							stage.AixmfeaturesStage.ApproachConditionPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.ApproachConditionPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ApproachConditionType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.ApproachConditionTypeOrder {
							stage.AixmfeaturesStage.ApproachConditionTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.ApproachConditionType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ApproachDistanceTablePropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.ApproachDistanceTablePropertyTypeOrder {
							stage.AixmfeaturesStage.ApproachDistanceTablePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.ApproachDistanceTablePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ApproachDistanceTableType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.ApproachDistanceTableTypeOrder {
							stage.AixmfeaturesStage.ApproachDistanceTableTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.ApproachDistanceTableType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ApproachTimingTablePropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.ApproachTimingTablePropertyTypeOrder {
							stage.AixmfeaturesStage.ApproachTimingTablePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.ApproachTimingTablePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ApproachTimingTableType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.ApproachTimingTableTypeOrder {
							stage.AixmfeaturesStage.ApproachTimingTableTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.ApproachTimingTableType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ArrivalFeederLegTimeSlicePropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.ArrivalFeederLegTimeSlicePropertyTypeOrder {
							stage.AixmfeaturesStage.ArrivalFeederLegTimeSlicePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.ArrivalFeederLegTimeSlicePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ArrivalFeederLegTimeSliceType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.ArrivalFeederLegTimeSliceTypeOrder {
							stage.AixmfeaturesStage.ArrivalFeederLegTimeSliceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.ArrivalFeederLegTimeSliceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ArrivalFeederLegType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.ArrivalFeederLegTypeOrder {
							stage.AixmfeaturesStage.ArrivalFeederLegTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.ArrivalFeederLegType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ArrivalLegTimeSlicePropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.ArrivalLegTimeSlicePropertyTypeOrder {
							stage.AixmfeaturesStage.ArrivalLegTimeSlicePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.ArrivalLegTimeSlicePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ArrivalLegTimeSliceType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.ArrivalLegTimeSliceTypeOrder {
							stage.AixmfeaturesStage.ArrivalLegTimeSliceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.ArrivalLegTimeSliceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ArrivalLegType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.ArrivalLegTypeOrder {
							stage.AixmfeaturesStage.ArrivalLegTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.ArrivalLegType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CircleSectorPropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.CircleSectorPropertyTypeOrder {
							stage.AixmfeaturesStage.CircleSectorPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.CircleSectorPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CircleSectorType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.CircleSectorTypeOrder {
							stage.AixmfeaturesStage.CircleSectorTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.CircleSectorType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CirclingAreaTimeSlicePropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.CirclingAreaTimeSlicePropertyTypeOrder {
							stage.AixmfeaturesStage.CirclingAreaTimeSlicePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.CirclingAreaTimeSlicePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CirclingAreaTimeSliceType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.CirclingAreaTimeSliceTypeOrder {
							stage.AixmfeaturesStage.CirclingAreaTimeSliceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.CirclingAreaTimeSliceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CirclingAreaType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.CirclingAreaTypeOrder {
							stage.AixmfeaturesStage.CirclingAreaTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.CirclingAreaType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CirclingRestrictionPropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.CirclingRestrictionPropertyTypeOrder {
							stage.AixmfeaturesStage.CirclingRestrictionPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.CirclingRestrictionPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CirclingRestrictionType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.CirclingRestrictionTypeOrder {
							stage.AixmfeaturesStage.CirclingRestrictionTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.CirclingRestrictionType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CurvePropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.CurvePropertyTypeOrder {
							stage.AixmfeaturesStage.CurvePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.CurvePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CurveType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.CurveTypeOrder {
							stage.AixmfeaturesStage.CurveTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.CurveType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "DMEPropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.DMEPropertyTypeOrder {
							stage.AixmfeaturesStage.DMEPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.DMEPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "DepartureArrivalConditionPropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.DepartureArrivalConditionPropertyTypeOrder {
							stage.AixmfeaturesStage.DepartureArrivalConditionPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.DepartureArrivalConditionPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "DepartureArrivalConditionType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.DepartureArrivalConditionTypeOrder {
							stage.AixmfeaturesStage.DepartureArrivalConditionTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.DepartureArrivalConditionType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "DepartureLegTimeSlicePropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.DepartureLegTimeSlicePropertyTypeOrder {
							stage.AixmfeaturesStage.DepartureLegTimeSlicePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.DepartureLegTimeSlicePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "DepartureLegTimeSliceType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.DepartureLegTimeSliceTypeOrder {
							stage.AixmfeaturesStage.DepartureLegTimeSliceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.DepartureLegTimeSliceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "DepartureLegType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.DepartureLegTypeOrder {
							stage.AixmfeaturesStage.DepartureLegTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.DepartureLegType)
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
			case "DistanceIndicationPropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.DistanceIndicationPropertyTypeOrder {
							stage.AixmfeaturesStage.DistanceIndicationPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.DistanceIndicationPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ElevatedCurveType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.ElevatedCurveTypeOrder {
							stage.AixmfeaturesStage.ElevatedCurveTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.ElevatedCurveType)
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
			case "ElevatedSurfaceType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.ElevatedSurfaceTypeOrder {
							stage.AixmfeaturesStage.ElevatedSurfaceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.ElevatedSurfaceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "EnRouteSegmentPointType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.EnRouteSegmentPointTypeOrder {
							stage.AixmfeaturesStage.EnRouteSegmentPointTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.EnRouteSegmentPointType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "EquipmentUnavailableAdjustmentColumnPropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.EquipmentUnavailableAdjustmentColumnPropertyTypeOrder {
							stage.AixmfeaturesStage.EquipmentUnavailableAdjustmentColumnPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.EquipmentUnavailableAdjustmentColumnPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "EquipmentUnavailableAdjustmentColumnType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.EquipmentUnavailableAdjustmentColumnTypeOrder {
							stage.AixmfeaturesStage.EquipmentUnavailableAdjustmentColumnTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.EquipmentUnavailableAdjustmentColumnType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "EquipmentUnavailableAdjustmentPropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.EquipmentUnavailableAdjustmentPropertyTypeOrder {
							stage.AixmfeaturesStage.EquipmentUnavailableAdjustmentPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.EquipmentUnavailableAdjustmentPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "EquipmentUnavailableAdjustmentType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.EquipmentUnavailableAdjustmentTypeOrder {
							stage.AixmfeaturesStage.EquipmentUnavailableAdjustmentTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.EquipmentUnavailableAdjustmentType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "FASDataBlockPropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.FASDataBlockPropertyTypeOrder {
							stage.AixmfeaturesStage.FASDataBlockPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.FASDataBlockPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "FASDataBlockType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.FASDataBlockTypeOrder {
							stage.AixmfeaturesStage.FASDataBlockTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.FASDataBlockType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "FinalLegTimeSlicePropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.FinalLegTimeSlicePropertyTypeOrder {
							stage.AixmfeaturesStage.FinalLegTimeSlicePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.FinalLegTimeSlicePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "FinalLegTimeSliceType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.FinalLegTimeSliceTypeOrder {
							stage.AixmfeaturesStage.FinalLegTimeSliceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.FinalLegTimeSliceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "FinalLegType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.FinalLegTypeOrder {
							stage.AixmfeaturesStage.FinalLegTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.FinalLegType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "FinalProfilePropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.FinalProfilePropertyTypeOrder {
							stage.AixmfeaturesStage.FinalProfilePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.FinalProfilePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "FinalProfileType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.FinalProfileTypeOrder {
							stage.AixmfeaturesStage.FinalProfileTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.FinalProfileType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "HoldingAssessmentTimeSlicePropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.HoldingAssessmentTimeSlicePropertyTypeOrder {
							stage.AixmfeaturesStage.HoldingAssessmentTimeSlicePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.HoldingAssessmentTimeSlicePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "HoldingAssessmentTimeSliceType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.HoldingAssessmentTimeSliceTypeOrder {
							stage.AixmfeaturesStage.HoldingAssessmentTimeSliceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.HoldingAssessmentTimeSliceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "HoldingAssessmentType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.HoldingAssessmentTypeOrder {
							stage.AixmfeaturesStage.HoldingAssessmentTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.HoldingAssessmentType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "HoldingPatternDistancePropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.HoldingPatternDistancePropertyTypeOrder {
							stage.AixmfeaturesStage.HoldingPatternDistancePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.HoldingPatternDistancePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "HoldingPatternDistanceType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.HoldingPatternDistanceTypeOrder {
							stage.AixmfeaturesStage.HoldingPatternDistanceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.HoldingPatternDistanceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "HoldingPatternDurationPropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.HoldingPatternDurationPropertyTypeOrder {
							stage.AixmfeaturesStage.HoldingPatternDurationPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.HoldingPatternDurationPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "HoldingPatternDurationType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.HoldingPatternDurationTypeOrder {
							stage.AixmfeaturesStage.HoldingPatternDurationTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.HoldingPatternDurationType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "HoldingPatternPropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.HoldingPatternPropertyTypeOrder {
							stage.AixmfeaturesStage.HoldingPatternPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.HoldingPatternPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "HoldingPatternTimeSlicePropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.HoldingPatternTimeSlicePropertyTypeOrder {
							stage.AixmfeaturesStage.HoldingPatternTimeSlicePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.HoldingPatternTimeSlicePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "HoldingPatternTimeSliceType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.HoldingPatternTimeSliceTypeOrder {
							stage.AixmfeaturesStage.HoldingPatternTimeSliceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.HoldingPatternTimeSliceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "HoldingPatternType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.HoldingPatternTypeOrder {
							stage.AixmfeaturesStage.HoldingPatternTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.HoldingPatternType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "HoldingUsePropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.HoldingUsePropertyTypeOrder {
							stage.AixmfeaturesStage.HoldingUsePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.HoldingUsePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "HoldingUseType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.HoldingUseTypeOrder {
							stage.AixmfeaturesStage.HoldingUseTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.HoldingUseType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "InitialLegTimeSlicePropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.InitialLegTimeSlicePropertyTypeOrder {
							stage.AixmfeaturesStage.InitialLegTimeSlicePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.InitialLegTimeSlicePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "InitialLegTimeSliceType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.InitialLegTimeSliceTypeOrder {
							stage.AixmfeaturesStage.InitialLegTimeSliceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.InitialLegTimeSliceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "InitialLegType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.InitialLegTypeOrder {
							stage.AixmfeaturesStage.InitialLegTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.InitialLegType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "InstrumentApproachProcedurePropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.InstrumentApproachProcedurePropertyTypeOrder {
							stage.AixmfeaturesStage.InstrumentApproachProcedurePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.InstrumentApproachProcedurePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "InstrumentApproachProcedureTimeSlicePropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.InstrumentApproachProcedureTimeSlicePropertyTypeOrder {
							stage.AixmfeaturesStage.InstrumentApproachProcedureTimeSlicePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.InstrumentApproachProcedureTimeSlicePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "InstrumentApproachProcedureTimeSliceType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.InstrumentApproachProcedureTimeSliceTypeOrder {
							stage.AixmfeaturesStage.InstrumentApproachProcedureTimeSliceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.InstrumentApproachProcedureTimeSliceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "InstrumentApproachProcedureType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.InstrumentApproachProcedureTypeOrder {
							stage.AixmfeaturesStage.InstrumentApproachProcedureTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.InstrumentApproachProcedureType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "IntermediateLegTimeSlicePropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.IntermediateLegTimeSlicePropertyTypeOrder {
							stage.AixmfeaturesStage.IntermediateLegTimeSlicePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.IntermediateLegTimeSlicePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "IntermediateLegTimeSliceType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.IntermediateLegTimeSliceTypeOrder {
							stage.AixmfeaturesStage.IntermediateLegTimeSliceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.IntermediateLegTimeSliceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "IntermediateLegType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.IntermediateLegTypeOrder {
							stage.AixmfeaturesStage.IntermediateLegTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.IntermediateLegType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "LandingTakeoffAreaCollectionPropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.LandingTakeoffAreaCollectionPropertyTypeOrder {
							stage.AixmfeaturesStage.LandingTakeoffAreaCollectionPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.LandingTakeoffAreaCollectionPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "LandingTakeoffAreaCollectionType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.LandingTakeoffAreaCollectionTypeOrder {
							stage.AixmfeaturesStage.LandingTakeoffAreaCollectionTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.LandingTakeoffAreaCollectionType)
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
			case "MinimaPropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.MinimaPropertyTypeOrder {
							stage.AixmfeaturesStage.MinimaPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.MinimaPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "MinimaType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.MinimaTypeOrder {
							stage.AixmfeaturesStage.MinimaTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.MinimaType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "MissedApproachGroupPropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.MissedApproachGroupPropertyTypeOrder {
							stage.AixmfeaturesStage.MissedApproachGroupPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.MissedApproachGroupPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "MissedApproachGroupType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.MissedApproachGroupTypeOrder {
							stage.AixmfeaturesStage.MissedApproachGroupTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.MissedApproachGroupType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "MissedApproachLegTimeSlicePropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.MissedApproachLegTimeSlicePropertyTypeOrder {
							stage.AixmfeaturesStage.MissedApproachLegTimeSlicePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.MissedApproachLegTimeSlicePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "MissedApproachLegTimeSliceType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.MissedApproachLegTimeSliceTypeOrder {
							stage.AixmfeaturesStage.MissedApproachLegTimeSliceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.MissedApproachLegTimeSliceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "MissedApproachLegType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.MissedApproachLegTypeOrder {
							stage.AixmfeaturesStage.MissedApproachLegTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.MissedApproachLegType)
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
			case "NavigationAreaRestrictionTimeSlicePropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.NavigationAreaRestrictionTimeSlicePropertyTypeOrder {
							stage.AixmfeaturesStage.NavigationAreaRestrictionTimeSlicePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.NavigationAreaRestrictionTimeSlicePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "NavigationAreaRestrictionTimeSliceType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.NavigationAreaRestrictionTimeSliceTypeOrder {
							stage.AixmfeaturesStage.NavigationAreaRestrictionTimeSliceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.NavigationAreaRestrictionTimeSliceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "NavigationAreaRestrictionType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.NavigationAreaRestrictionTypeOrder {
							stage.AixmfeaturesStage.NavigationAreaRestrictionTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.NavigationAreaRestrictionType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "NavigationAreaSectorPropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.NavigationAreaSectorPropertyTypeOrder {
							stage.AixmfeaturesStage.NavigationAreaSectorPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.NavigationAreaSectorPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "NavigationAreaSectorType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.NavigationAreaSectorTypeOrder {
							stage.AixmfeaturesStage.NavigationAreaSectorTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.NavigationAreaSectorType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "NavigationAreaTimeSlicePropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.NavigationAreaTimeSlicePropertyTypeOrder {
							stage.AixmfeaturesStage.NavigationAreaTimeSlicePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.NavigationAreaTimeSlicePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "NavigationAreaTimeSliceType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.NavigationAreaTimeSliceTypeOrder {
							stage.AixmfeaturesStage.NavigationAreaTimeSliceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.NavigationAreaTimeSliceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "NavigationAreaType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.NavigationAreaTypeOrder {
							stage.AixmfeaturesStage.NavigationAreaTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.NavigationAreaType)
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
			case "ObstacleAssessmentAreaPropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.ObstacleAssessmentAreaPropertyTypeOrder {
							stage.AixmfeaturesStage.ObstacleAssessmentAreaPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.ObstacleAssessmentAreaPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ObstacleAssessmentAreaType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.ObstacleAssessmentAreaTypeOrder {
							stage.AixmfeaturesStage.ObstacleAssessmentAreaTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.ObstacleAssessmentAreaType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ObstaclePlacementPropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.ObstaclePlacementPropertyTypeOrder {
							stage.AixmfeaturesStage.ObstaclePlacementPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.ObstaclePlacementPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ObstaclePlacementType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.ObstaclePlacementTypeOrder {
							stage.AixmfeaturesStage.ObstaclePlacementTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.ObstaclePlacementType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ObstructionPropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.ObstructionPropertyTypeOrder {
							stage.AixmfeaturesStage.ObstructionPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.ObstructionPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ObstructionType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.ObstructionTypeOrder {
							stage.AixmfeaturesStage.ObstructionTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.ObstructionType)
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
			case "PointReferencePropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.PointReferencePropertyTypeOrder {
							stage.AixmfeaturesStage.PointReferencePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.PointReferencePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "PointReferenceType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.PointReferenceTypeOrder {
							stage.AixmfeaturesStage.PointReferenceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.PointReferenceType)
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
			case "ProcedureAvailabilityPropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.ProcedureAvailabilityPropertyTypeOrder {
							stage.AixmfeaturesStage.ProcedureAvailabilityPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.ProcedureAvailabilityPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ProcedureAvailabilityType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.ProcedureAvailabilityTypeOrder {
							stage.AixmfeaturesStage.ProcedureAvailabilityTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.ProcedureAvailabilityType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ProcedureDMETimeSlicePropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.ProcedureDMETimeSlicePropertyTypeOrder {
							stage.AixmfeaturesStage.ProcedureDMETimeSlicePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.ProcedureDMETimeSlicePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ProcedureDMETimeSliceType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.ProcedureDMETimeSliceTypeOrder {
							stage.AixmfeaturesStage.ProcedureDMETimeSliceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.ProcedureDMETimeSliceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ProcedureDMEType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.ProcedureDMETypeOrder {
							stage.AixmfeaturesStage.ProcedureDMETypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.ProcedureDMEType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ProcedurePropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.ProcedurePropertyTypeOrder {
							stage.AixmfeaturesStage.ProcedurePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.ProcedurePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ProcedureTransitionLegPropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.ProcedureTransitionLegPropertyTypeOrder {
							stage.AixmfeaturesStage.ProcedureTransitionLegPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.ProcedureTransitionLegPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ProcedureTransitionLegType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.ProcedureTransitionLegTypeOrder {
							stage.AixmfeaturesStage.ProcedureTransitionLegTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.ProcedureTransitionLegType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ProcedureTransitionPropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.ProcedureTransitionPropertyTypeOrder {
							stage.AixmfeaturesStage.ProcedureTransitionPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.ProcedureTransitionPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ProcedureTransitionType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.ProcedureTransitionTypeOrder {
							stage.AixmfeaturesStage.ProcedureTransitionTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.ProcedureTransitionType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "RadarSystemPropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.RadarSystemPropertyTypeOrder {
							stage.AixmfeaturesStage.RadarSystemPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.RadarSystemPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "RadioFrequencyAreaPropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.RadioFrequencyAreaPropertyTypeOrder {
							stage.AixmfeaturesStage.RadioFrequencyAreaPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.RadioFrequencyAreaPropertyType)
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
			case "SafeAltitudeAreaPropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.SafeAltitudeAreaPropertyTypeOrder {
							stage.AixmfeaturesStage.SafeAltitudeAreaPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.SafeAltitudeAreaPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "SafeAltitudeAreaSectorPropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.SafeAltitudeAreaSectorPropertyTypeOrder {
							stage.AixmfeaturesStage.SafeAltitudeAreaSectorPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.SafeAltitudeAreaSectorPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "SafeAltitudeAreaSectorType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.SafeAltitudeAreaSectorTypeOrder {
							stage.AixmfeaturesStage.SafeAltitudeAreaSectorTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.SafeAltitudeAreaSectorType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "SafeAltitudeAreaTimeSlicePropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.SafeAltitudeAreaTimeSlicePropertyTypeOrder {
							stage.AixmfeaturesStage.SafeAltitudeAreaTimeSlicePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.SafeAltitudeAreaTimeSlicePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "SafeAltitudeAreaTimeSliceType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.SafeAltitudeAreaTimeSliceTypeOrder {
							stage.AixmfeaturesStage.SafeAltitudeAreaTimeSliceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.SafeAltitudeAreaTimeSliceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "SafeAltitudeAreaType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.SafeAltitudeAreaTypeOrder {
							stage.AixmfeaturesStage.SafeAltitudeAreaTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.SafeAltitudeAreaType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "SectorDesignPropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.SectorDesignPropertyTypeOrder {
							stage.AixmfeaturesStage.SectorDesignPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.SectorDesignPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "SectorDesignType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.SectorDesignTypeOrder {
							stage.AixmfeaturesStage.SectorDesignTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.SectorDesignType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "SegmentLegPropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.SegmentLegPropertyTypeOrder {
							stage.AixmfeaturesStage.SegmentLegPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.SegmentLegPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "SegmentPointPropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.SegmentPointPropertyTypeOrder {
							stage.AixmfeaturesStage.SegmentPointPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.SegmentPointPropertyType)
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
			case "StandardInstrumentArrivalPropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.StandardInstrumentArrivalPropertyTypeOrder {
							stage.AixmfeaturesStage.StandardInstrumentArrivalPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.StandardInstrumentArrivalPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "StandardInstrumentArrivalTimeSlicePropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.StandardInstrumentArrivalTimeSlicePropertyTypeOrder {
							stage.AixmfeaturesStage.StandardInstrumentArrivalTimeSlicePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.StandardInstrumentArrivalTimeSlicePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "StandardInstrumentArrivalTimeSliceType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.StandardInstrumentArrivalTimeSliceTypeOrder {
							stage.AixmfeaturesStage.StandardInstrumentArrivalTimeSliceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.StandardInstrumentArrivalTimeSliceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "StandardInstrumentArrivalType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.StandardInstrumentArrivalTypeOrder {
							stage.AixmfeaturesStage.StandardInstrumentArrivalTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.StandardInstrumentArrivalType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "StandardInstrumentDeparturePropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.StandardInstrumentDeparturePropertyTypeOrder {
							stage.AixmfeaturesStage.StandardInstrumentDeparturePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.StandardInstrumentDeparturePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "StandardInstrumentDepartureTimeSlicePropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.StandardInstrumentDepartureTimeSlicePropertyTypeOrder {
							stage.AixmfeaturesStage.StandardInstrumentDepartureTimeSlicePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.StandardInstrumentDepartureTimeSlicePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "StandardInstrumentDepartureTimeSliceType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.StandardInstrumentDepartureTimeSliceTypeOrder {
							stage.AixmfeaturesStage.StandardInstrumentDepartureTimeSliceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.StandardInstrumentDepartureTimeSliceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "StandardInstrumentDepartureType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.StandardInstrumentDepartureTypeOrder {
							stage.AixmfeaturesStage.StandardInstrumentDepartureTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.StandardInstrumentDepartureType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "SurfacePropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.SurfacePropertyTypeOrder {
							stage.AixmfeaturesStage.SurfacePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.SurfacePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "SurfaceType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.SurfaceTypeOrder {
							stage.AixmfeaturesStage.SurfaceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.SurfaceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "TerminalArrivalAreaSectorPropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.TerminalArrivalAreaSectorPropertyTypeOrder {
							stage.AixmfeaturesStage.TerminalArrivalAreaSectorPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.TerminalArrivalAreaSectorPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "TerminalArrivalAreaSectorType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.TerminalArrivalAreaSectorTypeOrder {
							stage.AixmfeaturesStage.TerminalArrivalAreaSectorTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.TerminalArrivalAreaSectorType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "TerminalArrivalAreaTimeSlicePropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.TerminalArrivalAreaTimeSlicePropertyTypeOrder {
							stage.AixmfeaturesStage.TerminalArrivalAreaTimeSlicePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.TerminalArrivalAreaTimeSlicePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "TerminalArrivalAreaTimeSliceType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.TerminalArrivalAreaTimeSliceTypeOrder {
							stage.AixmfeaturesStage.TerminalArrivalAreaTimeSliceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.TerminalArrivalAreaTimeSliceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "TerminalArrivalAreaType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.TerminalArrivalAreaTypeOrder {
							stage.AixmfeaturesStage.TerminalArrivalAreaTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.TerminalArrivalAreaType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "TerminalSegmentPointPropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.TerminalSegmentPointPropertyTypeOrder {
							stage.AixmfeaturesStage.TerminalSegmentPointPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.TerminalSegmentPointPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "TerminalSegmentPointType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.TerminalSegmentPointTypeOrder {
							stage.AixmfeaturesStage.TerminalSegmentPointTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.TerminalSegmentPointType)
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
			case "UnplannedHoldingPropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.UnplannedHoldingPropertyTypeOrder {
							stage.AixmfeaturesStage.UnplannedHoldingPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.UnplannedHoldingPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "UnplannedHoldingTimeSlicePropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.UnplannedHoldingTimeSlicePropertyTypeOrder {
							stage.AixmfeaturesStage.UnplannedHoldingTimeSlicePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.UnplannedHoldingTimeSlicePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "UnplannedHoldingTimeSliceType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.UnplannedHoldingTimeSliceTypeOrder {
							stage.AixmfeaturesStage.UnplannedHoldingTimeSliceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.UnplannedHoldingTimeSliceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "UnplannedHoldingType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.UnplannedHoldingTypeOrder {
							stage.AixmfeaturesStage.UnplannedHoldingTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.UnplannedHoldingType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "VerticalStructurePropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.VerticalStructurePropertyTypeOrder {
							stage.AixmfeaturesStage.VerticalStructurePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.VerticalStructurePropertyType)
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
		case *gml.AbstractCurveSegmentType:
			if stage.GmlStage != nil {
				__gong__stageExportedInit(preInst, stage.GmlStage, localIdent, expIdent, preserveOrder)
			}
		case *gml.AbstractCurveType:
			if stage.GmlStage != nil {
				__gong__stageExportedInit(preInst, stage.GmlStage, localIdent, expIdent, preserveOrder)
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
		case *gml.AbstractRingPropertyType:
			if stage.GmlStage != nil {
				__gong__stageExportedInit(preInst, stage.GmlStage, localIdent, expIdent, preserveOrder)
			}
		case *gml.AbstractRingType:
			if stage.GmlStage != nil {
				__gong__stageExportedInit(preInst, stage.GmlStage, localIdent, expIdent, preserveOrder)
			}
		case *gml.AbstractSurfacePatchType:
			if stage.GmlStage != nil {
				__gong__stageExportedInit(preInst, stage.GmlStage, localIdent, expIdent, preserveOrder)
			}
		case *gml.AbstractSurfaceType:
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
		case *gml.AngleType:
			if stage.GmlStage != nil {
				__gong__stageExportedInit(preInst, stage.GmlStage, localIdent, expIdent, preserveOrder)
			}
		case *gml.ArcByCenterPointType:
			if stage.GmlStage != nil {
				__gong__stageExportedInit(preInst, stage.GmlStage, localIdent, expIdent, preserveOrder)
			}
		case *gml.ArcStringType:
			if stage.GmlStage != nil {
				__gong__stageExportedInit(preInst, stage.GmlStage, localIdent, expIdent, preserveOrder)
			}
		case *gml.ArcType:
			if stage.GmlStage != nil {
				__gong__stageExportedInit(preInst, stage.GmlStage, localIdent, expIdent, preserveOrder)
			}
		case *gml.BoundingShapeType:
			if stage.GmlStage != nil {
				__gong__stageExportedInit(preInst, stage.GmlStage, localIdent, expIdent, preserveOrder)
			}
		case *gml.CircleByCenterPointType:
			if stage.GmlStage != nil {
				__gong__stageExportedInit(preInst, stage.GmlStage, localIdent, expIdent, preserveOrder)
			}
		case *gml.CircleType:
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
		case *gml.CompositeCurveType:
			if stage.GmlStage != nil {
				__gong__stageExportedInit(preInst, stage.GmlStage, localIdent, expIdent, preserveOrder)
			}
		case *gml.CurvePropertyType:
			if stage.GmlStage != nil {
				__gong__stageExportedInit(preInst, stage.GmlStage, localIdent, expIdent, preserveOrder)
			}
		case *gml.CurveSegmentArrayPropertyType:
			if stage.GmlStage != nil {
				__gong__stageExportedInit(preInst, stage.GmlStage, localIdent, expIdent, preserveOrder)
			}
		case *gml.CurveType:
			if stage.GmlStage != nil {
				__gong__stageExportedInit(preInst, stage.GmlStage, localIdent, expIdent, preserveOrder)
			}
		case *gml.DirectPositionListType:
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
		case *gml.GeodesicStringType:
			if stage.GmlStage != nil {
				__gong__stageExportedInit(preInst, stage.GmlStage, localIdent, expIdent, preserveOrder)
			}
		case *gml.GeodesicType:
			if stage.GmlStage != nil {
				__gong__stageExportedInit(preInst, stage.GmlStage, localIdent, expIdent, preserveOrder)
			}
		case *gml.LengthType:
			if stage.GmlStage != nil {
				__gong__stageExportedInit(preInst, stage.GmlStage, localIdent, expIdent, preserveOrder)
			}
		case *gml.LineStringSegmentType:
			if stage.GmlStage != nil {
				__gong__stageExportedInit(preInst, stage.GmlStage, localIdent, expIdent, preserveOrder)
			}
		case *gml.MeasureType:
			if stage.GmlStage != nil {
				__gong__stageExportedInit(preInst, stage.GmlStage, localIdent, expIdent, preserveOrder)
			}
		case *gml.OrientableCurveType:
			if stage.GmlStage != nil {
				__gong__stageExportedInit(preInst, stage.GmlStage, localIdent, expIdent, preserveOrder)
			}
		case *gml.PointPropertyType:
			if stage.GmlStage != nil {
				__gong__stageExportedInit(preInst, stage.GmlStage, localIdent, expIdent, preserveOrder)
			}
		case *gml.PointType:
			if stage.GmlStage != nil {
				__gong__stageExportedInit(preInst, stage.GmlStage, localIdent, expIdent, preserveOrder)
			}
		case *gml.PolygonPatchType:
			if stage.GmlStage != nil {
				__gong__stageExportedInit(preInst, stage.GmlStage, localIdent, expIdent, preserveOrder)
			}
		case *gml.RingType:
			if stage.GmlStage != nil {
				__gong__stageExportedInit(preInst, stage.GmlStage, localIdent, expIdent, preserveOrder)
			}
		case *gml.SurfacePatchArrayPropertyType:
			if stage.GmlStage != nil {
				__gong__stageExportedInit(preInst, stage.GmlStage, localIdent, expIdent, preserveOrder)
			}
		case *gml.SurfaceType:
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
		case *aixmdatatypes.CodeATCReportingType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeAerialRefuellingPointType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeAircraftCategoryType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeAircraftEngineNumberType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeAircraftEngineType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeAircraftICAOType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeAircraftType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeAircraftWingspanClassType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeAltitudeAdjustmentType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeAltitudeUseType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeApproachEquipmentAdditionalType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeApproachGuidanceType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeApproachPrefixType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeApproachType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeApprovalType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeArcDirectionType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeBearingType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeCommunicationModeType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeCourseType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeDayType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeDesignStandardType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeDesignatedPointDesignatorType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeDirectionReferenceType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeDirectionTurnType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeEquipmentAntiCollisionType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeEquipmentUnavailableType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeFinalGuidanceType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeFreeFlightType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeHeightReferenceType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeHoldingUsageType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeHoldingUseType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeICAOCountryType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeMilitaryRoutePointType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeMinimaFinalApproachPathType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeMinimumAltitudeType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeMinimumHeightType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeMissedApproachType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeNavigationAreaRestrictionType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeNavigationAreaType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeNavigationEquipmentType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeNavigationSpecificationType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeNotePurposeType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeObstacleAssessmentSurfaceType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeObstructionIdSurfaceZoneType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeProcedureAvailabilityType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeProcedureCodingStandardType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeProcedureDistanceType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeProcedureFixRoleType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeProcedurePhaseType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeRNPType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeRVSMPointRoleType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeRVSMType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeReferencePathIdentifierType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeReferenceRoleType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeRelativePositionType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeRouteIndicatorType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeSafeAltitudeType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeSegmentPathType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeSegmentTerminationType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeSideType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeSpeedReferenceType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeTAAType:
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
		case *aixmdatatypes.CodeTrajectoryType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeTransponderType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeUpperAlphaType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeValueInterpretationType:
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
		case *aixmdatatypes.CodeWakeTurbulenceType:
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
		case *aixmdatatypes.NoNumberType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.NoSequenceType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.TextInstructionType:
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
		case *aixmdatatypes.TextPropertyNameType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.TextSIDSTARDesignatorType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.TimeType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.ValAlarmLimitType:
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
		case *aixmdatatypes.ValChannelNumberType:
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
		case *aixmdatatypes.ValHexType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.ValSlopeType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.ValSpeedType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.ValTemperatureType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.ValWeightType:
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
		case *aixmfeatures.A_extension_42:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.A_extension_43:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.A_extension_44:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.A_extension_45:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.A_extension_46:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.A_extension_47:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.A_extension_48:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.A_extension_49:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.A_extension_5:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.A_extension_50:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.A_extension_51:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.A_extension_52:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.A_extension_53:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.A_extension_54:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.A_extension_55:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.A_extension_56:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.A_extension_57:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.A_extension_58:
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
		case *aixmfeatures.AbstractApproachLegType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.AbstractProcedureType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.AbstractPropertiesWithScheduleType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.AbstractSegmentLegType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.AbstractSegmentPointType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.AerialRefuellingPointType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.AircraftCharacteristicPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.AircraftCharacteristicType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.AirportHeliportPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.AltimeterSourcePropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.AltitudeAdjustmentPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.AltitudeAdjustmentType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.AngleIndicationPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.AngleUsePropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.AngleUseType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.ApproachAltitudeTablePropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.ApproachAltitudeTableType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.ApproachConditionPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.ApproachConditionType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.ApproachDistanceTablePropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.ApproachDistanceTableType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.ApproachTimingTablePropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.ApproachTimingTableType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.ArrivalFeederLegTimeSlicePropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.ArrivalFeederLegTimeSliceType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.ArrivalFeederLegType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.ArrivalLegTimeSlicePropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.ArrivalLegTimeSliceType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.ArrivalLegType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.CircleSectorPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.CircleSectorType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.CirclingAreaTimeSlicePropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.CirclingAreaTimeSliceType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.CirclingAreaType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.CirclingRestrictionPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.CirclingRestrictionType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.CurvePropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.CurveType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.DMEPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.DepartureArrivalConditionPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.DepartureArrivalConditionType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.DepartureLegTimeSlicePropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.DepartureLegTimeSliceType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.DepartureLegType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.DesignatedPointPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.DistanceIndicationPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.ElevatedCurveType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.ElevatedPointType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.ElevatedSurfaceType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.EnRouteSegmentPointType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.EquipmentUnavailableAdjustmentColumnPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.EquipmentUnavailableAdjustmentColumnType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.EquipmentUnavailableAdjustmentPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.EquipmentUnavailableAdjustmentType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.FASDataBlockPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.FASDataBlockType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.FinalLegTimeSlicePropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.FinalLegTimeSliceType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.FinalLegType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.FinalProfilePropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.FinalProfileType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.HoldingAssessmentTimeSlicePropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.HoldingAssessmentTimeSliceType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.HoldingAssessmentType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.HoldingPatternDistancePropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.HoldingPatternDistanceType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.HoldingPatternDurationPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.HoldingPatternDurationType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.HoldingPatternPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.HoldingPatternTimeSlicePropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.HoldingPatternTimeSliceType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.HoldingPatternType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.HoldingUsePropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.HoldingUseType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.InitialLegTimeSlicePropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.InitialLegTimeSliceType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.InitialLegType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.InstrumentApproachProcedurePropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.InstrumentApproachProcedureTimeSlicePropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.InstrumentApproachProcedureTimeSliceType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.InstrumentApproachProcedureType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.IntermediateLegTimeSlicePropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.IntermediateLegTimeSliceType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.IntermediateLegType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.LandingTakeoffAreaCollectionPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.LandingTakeoffAreaCollectionType:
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
		case *aixmfeatures.MinimaPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.MinimaType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.MissedApproachGroupPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.MissedApproachGroupType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.MissedApproachLegTimeSlicePropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.MissedApproachLegTimeSliceType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.MissedApproachLegType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.NavaidPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.NavigationAreaRestrictionTimeSlicePropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.NavigationAreaRestrictionTimeSliceType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.NavigationAreaRestrictionType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.NavigationAreaSectorPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.NavigationAreaSectorType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.NavigationAreaTimeSlicePropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.NavigationAreaTimeSliceType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.NavigationAreaType:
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
		case *aixmfeatures.ObstacleAssessmentAreaPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.ObstacleAssessmentAreaType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.ObstaclePlacementPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.ObstaclePlacementType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.ObstructionPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.ObstructionType:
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
		case *aixmfeatures.PointReferencePropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.PointReferenceType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.PointType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.ProcedureAvailabilityPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.ProcedureAvailabilityType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.ProcedureDMETimeSlicePropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.ProcedureDMETimeSliceType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.ProcedureDMEType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.ProcedurePropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.ProcedureTransitionLegPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.ProcedureTransitionLegType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.ProcedureTransitionPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.ProcedureTransitionType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.RadarSystemPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.RadioFrequencyAreaPropertyType:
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
		case *aixmfeatures.SafeAltitudeAreaPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.SafeAltitudeAreaSectorPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.SafeAltitudeAreaSectorType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.SafeAltitudeAreaTimeSlicePropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.SafeAltitudeAreaTimeSliceType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.SafeAltitudeAreaType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.SectorDesignPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.SectorDesignType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.SegmentLegPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.SegmentPointPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.SpecialNavigationSystemPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.StandardInstrumentArrivalPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.StandardInstrumentArrivalTimeSlicePropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.StandardInstrumentArrivalTimeSliceType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.StandardInstrumentArrivalType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.StandardInstrumentDeparturePropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.StandardInstrumentDepartureTimeSlicePropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.StandardInstrumentDepartureTimeSliceType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.StandardInstrumentDepartureType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.SurfacePropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.SurfaceType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.TerminalArrivalAreaSectorPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.TerminalArrivalAreaSectorType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.TerminalArrivalAreaTimeSlicePropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.TerminalArrivalAreaTimeSliceType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.TerminalArrivalAreaType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.TerminalSegmentPointPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.TerminalSegmentPointType:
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
		case *aixmfeatures.UnplannedHoldingPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.UnplannedHoldingTimeSlicePropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.UnplannedHoldingTimeSliceType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.UnplannedHoldingType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.VerticalStructurePropertyType:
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
					} else if pkgAlias == "" || pkgAlias == "models" || pkgAlias == "procedure" || len(inFile.Imports) == 0 {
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
				case "AbstractCurveSegmentType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(gml.AbstractCurveSegmentType), stage.GmlStage, ident.Name, instanceName, preserveOrder)
				case "AbstractCurveType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(gml.AbstractCurveType), stage.GmlStage, ident.Name, instanceName, preserveOrder)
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
				case "AbstractRingPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(gml.AbstractRingPropertyType), stage.GmlStage, ident.Name, instanceName, preserveOrder)
				case "AbstractRingType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(gml.AbstractRingType), stage.GmlStage, ident.Name, instanceName, preserveOrder)
				case "AbstractSurfacePatchType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(gml.AbstractSurfacePatchType), stage.GmlStage, ident.Name, instanceName, preserveOrder)
				case "AbstractSurfaceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(gml.AbstractSurfaceType), stage.GmlStage, ident.Name, instanceName, preserveOrder)
				case "AbstractTimeGeometricPrimitiveType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(gml.AbstractTimeGeometricPrimitiveType), stage.GmlStage, ident.Name, instanceName, preserveOrder)
				case "AbstractTimeObjectType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(gml.AbstractTimeObjectType), stage.GmlStage, ident.Name, instanceName, preserveOrder)
				case "AbstractTimePrimitiveType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(gml.AbstractTimePrimitiveType), stage.GmlStage, ident.Name, instanceName, preserveOrder)
				case "AbstractTimeSliceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(gml.AbstractTimeSliceType), stage.GmlStage, ident.Name, instanceName, preserveOrder)
				case "AngleType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(gml.AngleType), stage.GmlStage, ident.Name, instanceName, preserveOrder)
				case "ArcByCenterPointType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(gml.ArcByCenterPointType), stage.GmlStage, ident.Name, instanceName, preserveOrder)
				case "ArcStringType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(gml.ArcStringType), stage.GmlStage, ident.Name, instanceName, preserveOrder)
				case "ArcType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(gml.ArcType), stage.GmlStage, ident.Name, instanceName, preserveOrder)
				case "BoundingShapeType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(gml.BoundingShapeType), stage.GmlStage, ident.Name, instanceName, preserveOrder)
				case "CircleByCenterPointType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(gml.CircleByCenterPointType), stage.GmlStage, ident.Name, instanceName, preserveOrder)
				case "CircleType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(gml.CircleType), stage.GmlStage, ident.Name, instanceName, preserveOrder)
				case "CodeType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(gml.CodeType), stage.GmlStage, ident.Name, instanceName, preserveOrder)
				case "CodeWithAuthorityType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(gml.CodeWithAuthorityType), stage.GmlStage, ident.Name, instanceName, preserveOrder)
				case "CompositeCurveType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(gml.CompositeCurveType), stage.GmlStage, ident.Name, instanceName, preserveOrder)
				case "CurvePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(gml.CurvePropertyType), stage.GmlStage, ident.Name, instanceName, preserveOrder)
				case "CurveSegmentArrayPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(gml.CurveSegmentArrayPropertyType), stage.GmlStage, ident.Name, instanceName, preserveOrder)
				case "CurveType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(gml.CurveType), stage.GmlStage, ident.Name, instanceName, preserveOrder)
				case "DirectPositionListType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(gml.DirectPositionListType), stage.GmlStage, ident.Name, instanceName, preserveOrder)
				case "DirectPositionType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(gml.DirectPositionType), stage.GmlStage, ident.Name, instanceName, preserveOrder)
				case "DynamicFeatureType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(gml.DynamicFeatureType), stage.GmlStage, ident.Name, instanceName, preserveOrder)
				case "EnvelopeType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(gml.EnvelopeType), stage.GmlStage, ident.Name, instanceName, preserveOrder)
				case "GeodesicStringType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(gml.GeodesicStringType), stage.GmlStage, ident.Name, instanceName, preserveOrder)
				case "GeodesicType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(gml.GeodesicType), stage.GmlStage, ident.Name, instanceName, preserveOrder)
				case "LengthType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(gml.LengthType), stage.GmlStage, ident.Name, instanceName, preserveOrder)
				case "LineStringSegmentType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(gml.LineStringSegmentType), stage.GmlStage, ident.Name, instanceName, preserveOrder)
				case "MeasureType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(gml.MeasureType), stage.GmlStage, ident.Name, instanceName, preserveOrder)
				case "OrientableCurveType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(gml.OrientableCurveType), stage.GmlStage, ident.Name, instanceName, preserveOrder)
				case "PointPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(gml.PointPropertyType), stage.GmlStage, ident.Name, instanceName, preserveOrder)
				case "PointType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(gml.PointType), stage.GmlStage, ident.Name, instanceName, preserveOrder)
				case "PolygonPatchType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(gml.PolygonPatchType), stage.GmlStage, ident.Name, instanceName, preserveOrder)
				case "RingType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(gml.RingType), stage.GmlStage, ident.Name, instanceName, preserveOrder)
				case "SurfacePatchArrayPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(gml.SurfacePatchArrayPropertyType), stage.GmlStage, ident.Name, instanceName, preserveOrder)
				case "SurfaceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(gml.SurfaceType), stage.GmlStage, ident.Name, instanceName, preserveOrder)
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
				case "CodeATCReportingType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeATCReportingType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeAerialRefuellingPointType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeAerialRefuellingPointType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeAircraftCategoryType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeAircraftCategoryType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeAircraftEngineNumberType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeAircraftEngineNumberType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeAircraftEngineType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeAircraftEngineType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeAircraftICAOType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeAircraftICAOType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeAircraftType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeAircraftType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeAircraftWingspanClassType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeAircraftWingspanClassType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeAltitudeAdjustmentType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeAltitudeAdjustmentType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeAltitudeUseType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeAltitudeUseType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeApproachEquipmentAdditionalType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeApproachEquipmentAdditionalType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeApproachGuidanceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeApproachGuidanceType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeApproachPrefixType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeApproachPrefixType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeApproachType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeApproachType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeApprovalType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeApprovalType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeArcDirectionType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeArcDirectionType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeBearingType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeBearingType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeCommunicationModeType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeCommunicationModeType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeCourseType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeCourseType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeDayType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeDayType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeDesignStandardType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeDesignStandardType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeDesignatedPointDesignatorType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeDesignatedPointDesignatorType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeDirectionReferenceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeDirectionReferenceType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeDirectionTurnType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeDirectionTurnType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeEquipmentAntiCollisionType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeEquipmentAntiCollisionType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeEquipmentUnavailableType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeEquipmentUnavailableType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeFinalGuidanceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeFinalGuidanceType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeFreeFlightType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeFreeFlightType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeHeightReferenceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeHeightReferenceType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeHoldingUsageType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeHoldingUsageType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeHoldingUseType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeHoldingUseType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeICAOCountryType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeICAOCountryType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeMilitaryRoutePointType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeMilitaryRoutePointType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeMinimaFinalApproachPathType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeMinimaFinalApproachPathType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeMinimumAltitudeType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeMinimumAltitudeType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeMinimumHeightType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeMinimumHeightType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeMissedApproachType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeMissedApproachType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeNavigationAreaRestrictionType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeNavigationAreaRestrictionType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeNavigationAreaType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeNavigationAreaType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeNavigationEquipmentType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeNavigationEquipmentType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeNavigationSpecificationType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeNavigationSpecificationType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeNotePurposeType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeNotePurposeType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeObstacleAssessmentSurfaceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeObstacleAssessmentSurfaceType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeObstructionIdSurfaceZoneType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeObstructionIdSurfaceZoneType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeProcedureAvailabilityType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeProcedureAvailabilityType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeProcedureCodingStandardType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeProcedureCodingStandardType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeProcedureDistanceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeProcedureDistanceType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeProcedureFixRoleType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeProcedureFixRoleType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeProcedurePhaseType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeProcedurePhaseType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeRNPType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeRNPType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeRVSMPointRoleType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeRVSMPointRoleType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeRVSMType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeRVSMType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeReferencePathIdentifierType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeReferencePathIdentifierType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeReferenceRoleType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeReferenceRoleType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeRelativePositionType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeRelativePositionType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeRouteIndicatorType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeRouteIndicatorType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeSafeAltitudeType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeSafeAltitudeType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeSegmentPathType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeSegmentPathType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeSegmentTerminationType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeSegmentTerminationType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeSideType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeSideType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeSpeedReferenceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeSpeedReferenceType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeTAAType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeTAAType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeTimeEventCombinationType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeTimeEventCombinationType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeTimeEventType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeTimeEventType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeTimeReferenceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeTimeReferenceType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeTrajectoryType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeTrajectoryType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeTransponderType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeTransponderType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeUpperAlphaType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeUpperAlphaType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeValueInterpretationType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeValueInterpretationType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeVerticalDatumType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeVerticalDatumType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeVerticalReferenceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeVerticalReferenceType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeWakeTurbulenceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeWakeTurbulenceType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeYesNoType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeYesNoType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "DateMonthDayType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.DateMonthDayType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "NoNumberType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.NoNumberType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "NoSequenceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.NoSequenceType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "TextInstructionType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.TextInstructionType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "TextNameType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.TextNameType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "TextNoteType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.TextNoteType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "TextPropertyNameType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.TextPropertyNameType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "TextSIDSTARDesignatorType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.TextSIDSTARDesignatorType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "TimeType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.TimeType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "ValAlarmLimitType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.ValAlarmLimitType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "ValAngleType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.ValAngleType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "ValBearingType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.ValBearingType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "ValChannelNumberType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.ValChannelNumberType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "ValDistanceSignedType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.ValDistanceSignedType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "ValDistanceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.ValDistanceType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "ValDistanceVerticalType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.ValDistanceVerticalType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "ValDurationType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.ValDurationType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "ValHexType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.ValHexType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "ValSlopeType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.ValSlopeType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "ValSpeedType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.ValSpeedType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "ValTemperatureType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.ValTemperatureType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "ValWeightType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.ValWeightType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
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
				case "A_extension_42":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.A_extension_42), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "A_extension_43":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.A_extension_43), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "A_extension_44":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.A_extension_44), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "A_extension_45":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.A_extension_45), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "A_extension_46":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.A_extension_46), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "A_extension_47":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.A_extension_47), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "A_extension_48":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.A_extension_48), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "A_extension_49":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.A_extension_49), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "A_extension_5":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.A_extension_5), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "A_extension_50":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.A_extension_50), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "A_extension_51":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.A_extension_51), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "A_extension_52":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.A_extension_52), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "A_extension_53":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.A_extension_53), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "A_extension_54":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.A_extension_54), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "A_extension_55":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.A_extension_55), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "A_extension_56":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.A_extension_56), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "A_extension_57":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.A_extension_57), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "A_extension_58":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.A_extension_58), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "A_extension_6":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.A_extension_6), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "A_extension_7":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.A_extension_7), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "A_extension_8":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.A_extension_8), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "A_extension_9":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.A_extension_9), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "AbstractApproachLegType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.AbstractApproachLegType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "AbstractProcedureType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.AbstractProcedureType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "AbstractPropertiesWithScheduleType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.AbstractPropertiesWithScheduleType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "AbstractSegmentLegType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.AbstractSegmentLegType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "AbstractSegmentPointType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.AbstractSegmentPointType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "AerialRefuellingPointType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.AerialRefuellingPointType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "AircraftCharacteristicPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.AircraftCharacteristicPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "AircraftCharacteristicType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.AircraftCharacteristicType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "AirportHeliportPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.AirportHeliportPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "AltimeterSourcePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.AltimeterSourcePropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "AltitudeAdjustmentPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.AltitudeAdjustmentPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "AltitudeAdjustmentType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.AltitudeAdjustmentType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "AngleIndicationPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.AngleIndicationPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "AngleUsePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.AngleUsePropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "AngleUseType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.AngleUseType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "ApproachAltitudeTablePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.ApproachAltitudeTablePropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "ApproachAltitudeTableType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.ApproachAltitudeTableType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "ApproachConditionPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.ApproachConditionPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "ApproachConditionType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.ApproachConditionType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "ApproachDistanceTablePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.ApproachDistanceTablePropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "ApproachDistanceTableType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.ApproachDistanceTableType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "ApproachTimingTablePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.ApproachTimingTablePropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "ApproachTimingTableType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.ApproachTimingTableType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "ArrivalFeederLegTimeSlicePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.ArrivalFeederLegTimeSlicePropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "ArrivalFeederLegTimeSliceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.ArrivalFeederLegTimeSliceType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "ArrivalFeederLegType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.ArrivalFeederLegType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "ArrivalLegTimeSlicePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.ArrivalLegTimeSlicePropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "ArrivalLegTimeSliceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.ArrivalLegTimeSliceType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "ArrivalLegType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.ArrivalLegType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "CircleSectorPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.CircleSectorPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "CircleSectorType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.CircleSectorType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "CirclingAreaTimeSlicePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.CirclingAreaTimeSlicePropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "CirclingAreaTimeSliceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.CirclingAreaTimeSliceType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "CirclingAreaType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.CirclingAreaType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "CirclingRestrictionPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.CirclingRestrictionPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "CirclingRestrictionType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.CirclingRestrictionType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "CurvePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.CurvePropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "CurveType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.CurveType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "DMEPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.DMEPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "DepartureArrivalConditionPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.DepartureArrivalConditionPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "DepartureArrivalConditionType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.DepartureArrivalConditionType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "DepartureLegTimeSlicePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.DepartureLegTimeSlicePropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "DepartureLegTimeSliceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.DepartureLegTimeSliceType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "DepartureLegType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.DepartureLegType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "DesignatedPointPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.DesignatedPointPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "DistanceIndicationPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.DistanceIndicationPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "ElevatedCurveType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.ElevatedCurveType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "ElevatedPointType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.ElevatedPointType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "ElevatedSurfaceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.ElevatedSurfaceType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "EnRouteSegmentPointType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.EnRouteSegmentPointType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "EquipmentUnavailableAdjustmentColumnPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.EquipmentUnavailableAdjustmentColumnPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "EquipmentUnavailableAdjustmentColumnType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.EquipmentUnavailableAdjustmentColumnType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "EquipmentUnavailableAdjustmentPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.EquipmentUnavailableAdjustmentPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "EquipmentUnavailableAdjustmentType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.EquipmentUnavailableAdjustmentType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "FASDataBlockPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.FASDataBlockPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "FASDataBlockType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.FASDataBlockType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "FinalLegTimeSlicePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.FinalLegTimeSlicePropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "FinalLegTimeSliceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.FinalLegTimeSliceType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "FinalLegType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.FinalLegType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "FinalProfilePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.FinalProfilePropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "FinalProfileType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.FinalProfileType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "HoldingAssessmentTimeSlicePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.HoldingAssessmentTimeSlicePropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "HoldingAssessmentTimeSliceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.HoldingAssessmentTimeSliceType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "HoldingAssessmentType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.HoldingAssessmentType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "HoldingPatternDistancePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.HoldingPatternDistancePropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "HoldingPatternDistanceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.HoldingPatternDistanceType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "HoldingPatternDurationPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.HoldingPatternDurationPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "HoldingPatternDurationType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.HoldingPatternDurationType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "HoldingPatternPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.HoldingPatternPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "HoldingPatternTimeSlicePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.HoldingPatternTimeSlicePropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "HoldingPatternTimeSliceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.HoldingPatternTimeSliceType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "HoldingPatternType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.HoldingPatternType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "HoldingUsePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.HoldingUsePropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "HoldingUseType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.HoldingUseType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "InitialLegTimeSlicePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.InitialLegTimeSlicePropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "InitialLegTimeSliceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.InitialLegTimeSliceType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "InitialLegType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.InitialLegType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "InstrumentApproachProcedurePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.InstrumentApproachProcedurePropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "InstrumentApproachProcedureTimeSlicePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.InstrumentApproachProcedureTimeSlicePropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "InstrumentApproachProcedureTimeSliceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.InstrumentApproachProcedureTimeSliceType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "InstrumentApproachProcedureType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.InstrumentApproachProcedureType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "IntermediateLegTimeSlicePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.IntermediateLegTimeSlicePropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "IntermediateLegTimeSliceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.IntermediateLegTimeSliceType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "IntermediateLegType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.IntermediateLegType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "LandingTakeoffAreaCollectionPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.LandingTakeoffAreaCollectionPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "LandingTakeoffAreaCollectionType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.LandingTakeoffAreaCollectionType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "LinguisticNotePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.LinguisticNotePropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "LinguisticNoteType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.LinguisticNoteType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "MinimaPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.MinimaPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "MinimaType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.MinimaType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "MissedApproachGroupPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.MissedApproachGroupPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "MissedApproachGroupType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.MissedApproachGroupType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "MissedApproachLegTimeSlicePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.MissedApproachLegTimeSlicePropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "MissedApproachLegTimeSliceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.MissedApproachLegTimeSliceType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "MissedApproachLegType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.MissedApproachLegType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "NavaidPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.NavaidPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "NavigationAreaRestrictionTimeSlicePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.NavigationAreaRestrictionTimeSlicePropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "NavigationAreaRestrictionTimeSliceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.NavigationAreaRestrictionTimeSliceType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "NavigationAreaRestrictionType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.NavigationAreaRestrictionType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "NavigationAreaSectorPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.NavigationAreaSectorPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "NavigationAreaSectorType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.NavigationAreaSectorType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "NavigationAreaTimeSlicePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.NavigationAreaTimeSlicePropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "NavigationAreaTimeSliceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.NavigationAreaTimeSliceType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "NavigationAreaType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.NavigationAreaType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "NotePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.NotePropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "NoteType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.NoteType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "ObstacleAssessmentAreaPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.ObstacleAssessmentAreaPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "ObstacleAssessmentAreaType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.ObstacleAssessmentAreaType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "ObstaclePlacementPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.ObstaclePlacementPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "ObstaclePlacementType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.ObstaclePlacementType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "ObstructionPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.ObstructionPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "ObstructionType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.ObstructionType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "OrganisationAuthorityPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.OrganisationAuthorityPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "PointPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.PointPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "PointReferencePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.PointReferencePropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "PointReferenceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.PointReferenceType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "PointType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.PointType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "ProcedureAvailabilityPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.ProcedureAvailabilityPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "ProcedureAvailabilityType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.ProcedureAvailabilityType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "ProcedureDMETimeSlicePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.ProcedureDMETimeSlicePropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "ProcedureDMETimeSliceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.ProcedureDMETimeSliceType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "ProcedureDMEType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.ProcedureDMEType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "ProcedurePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.ProcedurePropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "ProcedureTransitionLegPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.ProcedureTransitionLegPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "ProcedureTransitionLegType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.ProcedureTransitionLegType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "ProcedureTransitionPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.ProcedureTransitionPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "ProcedureTransitionType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.ProcedureTransitionType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "RadarSystemPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.RadarSystemPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "RadioFrequencyAreaPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.RadioFrequencyAreaPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "RunwayCentrelinePointPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.RunwayCentrelinePointPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "RunwayDirectionPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.RunwayDirectionPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "SafeAltitudeAreaPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.SafeAltitudeAreaPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "SafeAltitudeAreaSectorPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.SafeAltitudeAreaSectorPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "SafeAltitudeAreaSectorType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.SafeAltitudeAreaSectorType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "SafeAltitudeAreaTimeSlicePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.SafeAltitudeAreaTimeSlicePropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "SafeAltitudeAreaTimeSliceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.SafeAltitudeAreaTimeSliceType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "SafeAltitudeAreaType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.SafeAltitudeAreaType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "SectorDesignPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.SectorDesignPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "SectorDesignType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.SectorDesignType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "SegmentLegPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.SegmentLegPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "SegmentPointPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.SegmentPointPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "SpecialNavigationSystemPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.SpecialNavigationSystemPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "StandardInstrumentArrivalPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.StandardInstrumentArrivalPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "StandardInstrumentArrivalTimeSlicePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.StandardInstrumentArrivalTimeSlicePropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "StandardInstrumentArrivalTimeSliceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.StandardInstrumentArrivalTimeSliceType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "StandardInstrumentArrivalType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.StandardInstrumentArrivalType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "StandardInstrumentDeparturePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.StandardInstrumentDeparturePropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "StandardInstrumentDepartureTimeSlicePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.StandardInstrumentDepartureTimeSlicePropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "StandardInstrumentDepartureTimeSliceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.StandardInstrumentDepartureTimeSliceType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "StandardInstrumentDepartureType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.StandardInstrumentDepartureType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "SurfacePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.SurfacePropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "SurfaceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.SurfaceType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "TerminalArrivalAreaSectorPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.TerminalArrivalAreaSectorPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "TerminalArrivalAreaSectorType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.TerminalArrivalAreaSectorType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "TerminalArrivalAreaTimeSlicePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.TerminalArrivalAreaTimeSlicePropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "TerminalArrivalAreaTimeSliceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.TerminalArrivalAreaTimeSliceType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "TerminalArrivalAreaType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.TerminalArrivalAreaType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "TerminalSegmentPointPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.TerminalSegmentPointPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "TerminalSegmentPointType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.TerminalSegmentPointType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "TimesheetPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.TimesheetPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "TimesheetType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.TimesheetType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "TouchDownLiftOffPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.TouchDownLiftOffPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "UnplannedHoldingPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.UnplannedHoldingPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "UnplannedHoldingTimeSlicePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.UnplannedHoldingTimeSlicePropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "UnplannedHoldingTimeSliceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.UnplannedHoldingTimeSliceType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "UnplannedHoldingType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.UnplannedHoldingType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "VerticalStructurePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.VerticalStructurePropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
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
				case *gml.AbstractCurveSegmentType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NumDerivativesAtStart":
						inst.NumDerivativesAtStart = GongExtractInt(rhs)
					case "NumDerivativesAtEnd":
						inst.NumDerivativesAtEnd = GongExtractInt(rhs)
					case "NumDerivativeInterior":
						inst.NumDerivativeInterior = GongExtractInt(rhs)
					}
				case *gml.AbstractCurveType:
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
				case *gml.AbstractRingPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Ring":
						__gong__assignPointer(&inst.Ring, rhs, identifierMap)
					}
				case *gml.AbstractRingType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					}
				case *gml.AbstractSurfacePatchType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					}
				case *gml.AbstractSurfaceType:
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
				case *gml.AngleType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *gml.ArcByCenterPointType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NumDerivativesAtStart":
						inst.NumDerivativesAtStart = GongExtractInt(rhs)
					case "NumDerivativesAtEnd":
						inst.NumDerivativesAtEnd = GongExtractInt(rhs)
					case "NumDerivativeInterior":
						inst.NumDerivativeInterior = GongExtractInt(rhs)
					case "Interpolation":
						GongUnmarshallEnum(&inst.Interpolation, rhs)
					case "NumArc":
						inst.NumArc = GongExtractInt(rhs)
					case "Pos":
						__gong__assignPointer(&inst.Pos, rhs, identifierMap)
					case "PointProperty":
						__gong__assignPointer(&inst.PointProperty, rhs, identifierMap)
					case "PosList":
						__gong__assignPointer(&inst.PosList, rhs, identifierMap)
					case "Radius":
						__gong__assignPointer(&inst.Radius, rhs, identifierMap)
					case "StartAngle":
						__gong__assignPointer(&inst.StartAngle, rhs, identifierMap)
					case "EndAngle":
						__gong__assignPointer(&inst.EndAngle, rhs, identifierMap)
					}
				case *gml.ArcStringType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NumDerivativesAtStart":
						inst.NumDerivativesAtStart = GongExtractInt(rhs)
					case "NumDerivativesAtEnd":
						inst.NumDerivativesAtEnd = GongExtractInt(rhs)
					case "NumDerivativeInterior":
						inst.NumDerivativeInterior = GongExtractInt(rhs)
					case "Interpolation":
						GongUnmarshallEnum(&inst.Interpolation, rhs)
					case "NumArc":
						inst.NumArc = GongExtractInt(rhs)
					case "Pos":
						__gong__assignSliceOfPointers(&inst.Pos, rhs, identifierMap)
					case "PointProperty":
						__gong__assignSliceOfPointers(&inst.PointProperty, rhs, identifierMap)
					case "PosList":
						__gong__assignPointer(&inst.PosList, rhs, identifierMap)
					}
				case *gml.ArcType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NumDerivativesAtStart":
						inst.NumDerivativesAtStart = GongExtractInt(rhs)
					case "NumDerivativesAtEnd":
						inst.NumDerivativesAtEnd = GongExtractInt(rhs)
					case "NumDerivativeInterior":
						inst.NumDerivativeInterior = GongExtractInt(rhs)
					case "Interpolation":
						GongUnmarshallEnum(&inst.Interpolation, rhs)
					case "NumArc":
						inst.NumArc = GongExtractInt(rhs)
					case "Pos":
						__gong__assignPointer(&inst.Pos, rhs, identifierMap)
					case "PointProperty":
						__gong__assignPointer(&inst.PointProperty, rhs, identifierMap)
					case "PosList":
						__gong__assignPointer(&inst.PosList, rhs, identifierMap)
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
				case *gml.CircleByCenterPointType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NumDerivativesAtStart":
						inst.NumDerivativesAtStart = GongExtractInt(rhs)
					case "NumDerivativesAtEnd":
						inst.NumDerivativesAtEnd = GongExtractInt(rhs)
					case "NumDerivativeInterior":
						inst.NumDerivativeInterior = GongExtractInt(rhs)
					case "Interpolation":
						GongUnmarshallEnum(&inst.Interpolation, rhs)
					case "NumArc":
						inst.NumArc = GongExtractInt(rhs)
					case "Pos":
						__gong__assignPointer(&inst.Pos, rhs, identifierMap)
					case "PointProperty":
						__gong__assignPointer(&inst.PointProperty, rhs, identifierMap)
					case "PosList":
						__gong__assignPointer(&inst.PosList, rhs, identifierMap)
					case "Radius":
						__gong__assignPointer(&inst.Radius, rhs, identifierMap)
					}
				case *gml.CircleType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NumDerivativesAtStart":
						inst.NumDerivativesAtStart = GongExtractInt(rhs)
					case "NumDerivativesAtEnd":
						inst.NumDerivativesAtEnd = GongExtractInt(rhs)
					case "NumDerivativeInterior":
						inst.NumDerivativeInterior = GongExtractInt(rhs)
					case "Interpolation":
						GongUnmarshallEnum(&inst.Interpolation, rhs)
					case "NumArc":
						inst.NumArc = GongExtractInt(rhs)
					case "Pos":
						__gong__assignSliceOfPointers(&inst.Pos, rhs, identifierMap)
					case "PointProperty":
						__gong__assignSliceOfPointers(&inst.PointProperty, rhs, identifierMap)
					case "PosList":
						__gong__assignPointer(&inst.PosList, rhs, identifierMap)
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
				case *gml.CompositeCurveType:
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
					case "AggregationType":
						inst.AggregationType = GongExtractString(rhs)
					case "CurveMember":
						__gong__assignSliceOfPointers(&inst.CurveMember, rhs, identifierMap)
					}
				case *gml.CurvePropertyType:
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
					case "Curve":
						__gong__assignPointer(&inst.Curve, rhs, identifierMap)
					case "OrientableCurve":
						__gong__assignPointer(&inst.OrientableCurve, rhs, identifierMap)
					case "CompositeCurve":
						__gong__assignPointer(&inst.CompositeCurve, rhs, identifierMap)
					}
				case *gml.CurveSegmentArrayPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "LineStringSegment":
						__gong__assignSliceOfPointers(&inst.LineStringSegment, rhs, identifierMap)
					case "ArcString":
						__gong__assignSliceOfPointers(&inst.ArcString, rhs, identifierMap)
					case "Arc":
						__gong__assignSliceOfPointers(&inst.Arc, rhs, identifierMap)
					case "Circle":
						__gong__assignSliceOfPointers(&inst.Circle, rhs, identifierMap)
					case "ArcByCenterPoint":
						__gong__assignSliceOfPointers(&inst.ArcByCenterPoint, rhs, identifierMap)
					case "CircleByCenterPoint":
						__gong__assignSliceOfPointers(&inst.CircleByCenterPoint, rhs, identifierMap)
					case "GeodesicString":
						__gong__assignSliceOfPointers(&inst.GeodesicString, rhs, identifierMap)
					case "Geodesic":
						__gong__assignSliceOfPointers(&inst.Geodesic, rhs, identifierMap)
					}
				case *gml.CurveType:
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
					case "Segments":
						__gong__assignPointer(&inst.Segments, rhs, identifierMap)
					}
				case *gml.DirectPositionListType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "SrsName":
						inst.SrsName = GongExtractString(rhs)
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
				case *gml.GeodesicStringType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NumDerivativesAtStart":
						inst.NumDerivativesAtStart = GongExtractInt(rhs)
					case "NumDerivativesAtEnd":
						inst.NumDerivativesAtEnd = GongExtractInt(rhs)
					case "NumDerivativeInterior":
						inst.NumDerivativeInterior = GongExtractInt(rhs)
					case "Interpolation":
						GongUnmarshallEnum(&inst.Interpolation, rhs)
					case "PosList":
						__gong__assignPointer(&inst.PosList, rhs, identifierMap)
					case "Pos":
						__gong__assignPointer(&inst.Pos, rhs, identifierMap)
					case "PointProperty":
						__gong__assignPointer(&inst.PointProperty, rhs, identifierMap)
					}
				case *gml.GeodesicType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NumDerivativesAtStart":
						inst.NumDerivativesAtStart = GongExtractInt(rhs)
					case "NumDerivativesAtEnd":
						inst.NumDerivativesAtEnd = GongExtractInt(rhs)
					case "NumDerivativeInterior":
						inst.NumDerivativeInterior = GongExtractInt(rhs)
					case "Interpolation":
						GongUnmarshallEnum(&inst.Interpolation, rhs)
					case "PosList":
						__gong__assignPointer(&inst.PosList, rhs, identifierMap)
					case "Pos":
						__gong__assignPointer(&inst.Pos, rhs, identifierMap)
					case "PointProperty":
						__gong__assignPointer(&inst.PointProperty, rhs, identifierMap)
					}
				case *gml.LengthType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *gml.LineStringSegmentType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NumDerivativesAtStart":
						inst.NumDerivativesAtStart = GongExtractInt(rhs)
					case "NumDerivativesAtEnd":
						inst.NumDerivativesAtEnd = GongExtractInt(rhs)
					case "NumDerivativeInterior":
						inst.NumDerivativeInterior = GongExtractInt(rhs)
					case "Interpolation":
						GongUnmarshallEnum(&inst.Interpolation, rhs)
					case "Pos":
						__gong__assignSliceOfPointers(&inst.Pos, rhs, identifierMap)
					case "PointProperty":
						__gong__assignSliceOfPointers(&inst.PointProperty, rhs, identifierMap)
					case "PosList":
						__gong__assignPointer(&inst.PosList, rhs, identifierMap)
					}
				case *gml.MeasureType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Uom":
						inst.Uom = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractFloat(rhs)
					}
				case *gml.OrientableCurveType:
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
					case "Orientation":
						GongUnmarshallEnum(&inst.Orientation, rhs)
					case "BaseCurve":
						__gong__assignPointer(&inst.BaseCurve, rhs, identifierMap)
					}
				case *gml.PointPropertyType:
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
					case "Point":
						__gong__assignPointer(&inst.Point, rhs, identifierMap)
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
				case *gml.PolygonPatchType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Interpolation":
						GongUnmarshallEnum(&inst.Interpolation, rhs)
					case "Exterior":
						__gong__assignPointer(&inst.Exterior, rhs, identifierMap)
					}
				case *gml.RingType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "AggregationType":
						inst.AggregationType = GongExtractString(rhs)
					case "CurveMember":
						__gong__assignSliceOfPointers(&inst.CurveMember, rhs, identifierMap)
					}
				case *gml.SurfacePatchArrayPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "PolygonPatch":
						__gong__assignSliceOfPointers(&inst.PolygonPatch, rhs, identifierMap)
					}
				case *gml.SurfaceType:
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
					case "Patches":
						__gong__assignPointer(&inst.Patches, rhs, identifierMap)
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
				case *aixmdatatypes.CodeATCReportingType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeAerialRefuellingPointType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeAircraftCategoryType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeAircraftEngineNumberType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeAircraftEngineType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeAircraftICAOType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeAircraftType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeAircraftWingspanClassType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeAltitudeAdjustmentType:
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
				case *aixmdatatypes.CodeApproachEquipmentAdditionalType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeApproachGuidanceType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeApproachPrefixType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeApproachType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeApprovalType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeArcDirectionType:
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
				case *aixmdatatypes.CodeCommunicationModeType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeCourseType:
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
				case *aixmdatatypes.CodeDesignStandardType:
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
				case *aixmdatatypes.CodeDirectionReferenceType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeDirectionTurnType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeEquipmentAntiCollisionType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeEquipmentUnavailableType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeFinalGuidanceType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeFreeFlightType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeHeightReferenceType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeHoldingUsageType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeHoldingUseType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeICAOCountryType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeMilitaryRoutePointType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeMinimaFinalApproachPathType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeMinimumAltitudeType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeMinimumHeightType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeMissedApproachType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeNavigationAreaRestrictionType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeNavigationAreaType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeNavigationEquipmentType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeNavigationSpecificationType:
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
				case *aixmdatatypes.CodeObstacleAssessmentSurfaceType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeObstructionIdSurfaceZoneType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeProcedureAvailabilityType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeProcedureCodingStandardType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeProcedureDistanceType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeProcedureFixRoleType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeProcedurePhaseType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeRNPType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeRVSMPointRoleType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeRVSMType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeReferencePathIdentifierType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeReferenceRoleType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeRelativePositionType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeRouteIndicatorType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeSafeAltitudeType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeSegmentPathType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeSegmentTerminationType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeSideType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeSpeedReferenceType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeTAAType:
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
				case *aixmdatatypes.CodeTrajectoryType:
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
				case *aixmdatatypes.CodeUpperAlphaType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeValueInterpretationType:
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
				case *aixmdatatypes.CodeWakeTurbulenceType:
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
				case *aixmdatatypes.NoNumberType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractInt(rhs)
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
				case *aixmdatatypes.TextInstructionType:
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
				case *aixmdatatypes.TextPropertyNameType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.TextSIDSTARDesignatorType:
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
				case *aixmdatatypes.ValAlarmLimitType:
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
				case *aixmdatatypes.ValChannelNumberType:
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
				case *aixmdatatypes.ValHexType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.ValSlopeType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.ValSpeedType:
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
				case *aixmdatatypes.ValTemperatureType:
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
				case *aixmdatatypes.ValWeightType:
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
				case *aixmfeatures.A_extension:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractSegmentPointExtension":
						__gong__assignSliceOfPointers(&inst.AbstractSegmentPointExtension, rhs, identifierMap)
					case "AbstractAerialRefuellingPointExtension":
						__gong__assignSliceOfPointers(&inst.AbstractAerialRefuellingPointExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_1:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractElevatedCurveExtension":
						__gong__assignSliceOfPointers(&inst.AbstractElevatedCurveExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_10:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractPointReferenceExtension":
						__gong__assignSliceOfPointers(&inst.AbstractPointReferenceExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_11:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractSegmentPointExtension":
						__gong__assignSliceOfPointers(&inst.AbstractSegmentPointExtension, rhs, identifierMap)
					case "AbstractTerminalSegmentPointExtension":
						__gong__assignSliceOfPointers(&inst.AbstractTerminalSegmentPointExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_12:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractLinguisticNoteExtension":
						__gong__assignSliceOfPointers(&inst.AbstractLinguisticNoteExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_13:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractNoteExtension":
						__gong__assignSliceOfPointers(&inst.AbstractNoteExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_14:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractApproachAltitudeTableExtension":
						__gong__assignSliceOfPointers(&inst.AbstractApproachAltitudeTableExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_15:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractApproachConditionExtension":
						__gong__assignSliceOfPointers(&inst.AbstractApproachConditionExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_16:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractApproachDistanceTableExtension":
						__gong__assignSliceOfPointers(&inst.AbstractApproachDistanceTableExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_17:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractApproachTimingTableExtension":
						__gong__assignSliceOfPointers(&inst.AbstractApproachTimingTableExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_18:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractFinalProfileExtension":
						__gong__assignSliceOfPointers(&inst.AbstractFinalProfileExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_19:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractInstrumentApproachProcedureExtension":
						__gong__assignSliceOfPointers(&inst.AbstractInstrumentApproachProcedureExtension, rhs, identifierMap)
					case "AbstractProcedureExtension":
						__gong__assignSliceOfPointers(&inst.AbstractProcedureExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_2:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractElevatedPointExtension":
						__gong__assignSliceOfPointers(&inst.AbstractElevatedPointExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_20:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractMissedApproachGroupExtension":
						__gong__assignSliceOfPointers(&inst.AbstractMissedApproachGroupExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_21:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractTerminalArrivalAreaExtension":
						__gong__assignSliceOfPointers(&inst.AbstractTerminalArrivalAreaExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_22:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractTerminalArrivalAreaSectorExtension":
						__gong__assignSliceOfPointers(&inst.AbstractTerminalArrivalAreaSectorExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_23:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractFASDataBlockExtension":
						__gong__assignSliceOfPointers(&inst.AbstractFASDataBlockExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_24:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractCirclingAreaExtension":
						__gong__assignSliceOfPointers(&inst.AbstractCirclingAreaExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_25:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractPropertiesWithScheduleExtension":
						__gong__assignSliceOfPointers(&inst.AbstractPropertiesWithScheduleExtension, rhs, identifierMap)
					case "AbstractCirclingRestrictionExtension":
						__gong__assignSliceOfPointers(&inst.AbstractCirclingRestrictionExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_26:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractEquipmentUnavailableAdjustmentExtension":
						__gong__assignSliceOfPointers(&inst.AbstractEquipmentUnavailableAdjustmentExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_27:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractEquipmentUnavailableAdjustmentColumnExtension":
						__gong__assignSliceOfPointers(&inst.AbstractEquipmentUnavailableAdjustmentColumnExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_28:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractMinimaExtension":
						__gong__assignSliceOfPointers(&inst.AbstractMinimaExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_29:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractStandardInstrumentArrivalExtension":
						__gong__assignSliceOfPointers(&inst.AbstractStandardInstrumentArrivalExtension, rhs, identifierMap)
					case "AbstractProcedureExtension":
						__gong__assignSliceOfPointers(&inst.AbstractProcedureExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_3:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractElevatedSurfaceExtension":
						__gong__assignSliceOfPointers(&inst.AbstractElevatedSurfaceExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_30:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractDepartureArrivalConditionExtension":
						__gong__assignSliceOfPointers(&inst.AbstractDepartureArrivalConditionExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_31:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractNavigationAreaExtension":
						__gong__assignSliceOfPointers(&inst.AbstractNavigationAreaExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_32:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractNavigationAreaSectorExtension":
						__gong__assignSliceOfPointers(&inst.AbstractNavigationAreaSectorExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_33:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractSectorDesignExtension":
						__gong__assignSliceOfPointers(&inst.AbstractSectorDesignExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_34:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractStandardInstrumentDepartureExtension":
						__gong__assignSliceOfPointers(&inst.AbstractStandardInstrumentDepartureExtension, rhs, identifierMap)
					case "AbstractProcedureExtension":
						__gong__assignSliceOfPointers(&inst.AbstractProcedureExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_35:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractSafeAltitudeAreaExtension":
						__gong__assignSliceOfPointers(&inst.AbstractSafeAltitudeAreaExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_36:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractSafeAltitudeAreaSectorExtension":
						__gong__assignSliceOfPointers(&inst.AbstractSafeAltitudeAreaSectorExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_37:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractArrivalFeederLegExtension":
						__gong__assignSliceOfPointers(&inst.AbstractArrivalFeederLegExtension, rhs, identifierMap)
					case "AbstractApproachLegExtension":
						__gong__assignSliceOfPointers(&inst.AbstractApproachLegExtension, rhs, identifierMap)
					case "AbstractSegmentLegExtension":
						__gong__assignSliceOfPointers(&inst.AbstractSegmentLegExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_38:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractArrivalLegExtension":
						__gong__assignSliceOfPointers(&inst.AbstractArrivalLegExtension, rhs, identifierMap)
					case "AbstractSegmentLegExtension":
						__gong__assignSliceOfPointers(&inst.AbstractSegmentLegExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_39:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractDepartureLegExtension":
						__gong__assignSliceOfPointers(&inst.AbstractDepartureLegExtension, rhs, identifierMap)
					case "AbstractSegmentLegExtension":
						__gong__assignSliceOfPointers(&inst.AbstractSegmentLegExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_4:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractHoldingPatternExtension":
						__gong__assignSliceOfPointers(&inst.AbstractHoldingPatternExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_40:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractFinalLegExtension":
						__gong__assignSliceOfPointers(&inst.AbstractFinalLegExtension, rhs, identifierMap)
					case "AbstractApproachLegExtension":
						__gong__assignSliceOfPointers(&inst.AbstractApproachLegExtension, rhs, identifierMap)
					case "AbstractSegmentLegExtension":
						__gong__assignSliceOfPointers(&inst.AbstractSegmentLegExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_41:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractHoldingUseExtension":
						__gong__assignSliceOfPointers(&inst.AbstractHoldingUseExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_42:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractInitialLegExtension":
						__gong__assignSliceOfPointers(&inst.AbstractInitialLegExtension, rhs, identifierMap)
					case "AbstractApproachLegExtension":
						__gong__assignSliceOfPointers(&inst.AbstractApproachLegExtension, rhs, identifierMap)
					case "AbstractSegmentLegExtension":
						__gong__assignSliceOfPointers(&inst.AbstractSegmentLegExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_43:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractIntermediateLegExtension":
						__gong__assignSliceOfPointers(&inst.AbstractIntermediateLegExtension, rhs, identifierMap)
					case "AbstractApproachLegExtension":
						__gong__assignSliceOfPointers(&inst.AbstractApproachLegExtension, rhs, identifierMap)
					case "AbstractSegmentLegExtension":
						__gong__assignSliceOfPointers(&inst.AbstractSegmentLegExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_44:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractLandingTakeoffAreaCollectionExtension":
						__gong__assignSliceOfPointers(&inst.AbstractLandingTakeoffAreaCollectionExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_45:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractMissedApproachLegExtension":
						__gong__assignSliceOfPointers(&inst.AbstractMissedApproachLegExtension, rhs, identifierMap)
					case "AbstractApproachLegExtension":
						__gong__assignSliceOfPointers(&inst.AbstractApproachLegExtension, rhs, identifierMap)
					case "AbstractSegmentLegExtension":
						__gong__assignSliceOfPointers(&inst.AbstractSegmentLegExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_46:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractNavigationAreaRestrictionExtension":
						__gong__assignSliceOfPointers(&inst.AbstractNavigationAreaRestrictionExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_47:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractProcedureDMEExtension":
						__gong__assignSliceOfPointers(&inst.AbstractProcedureDMEExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_48:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractProcedureTransitionExtension":
						__gong__assignSliceOfPointers(&inst.AbstractProcedureTransitionExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_49:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractProcedureTransitionLegExtension":
						__gong__assignSliceOfPointers(&inst.AbstractProcedureTransitionLegExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_5:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractHoldingPatternDistanceExtension":
						__gong__assignSliceOfPointers(&inst.AbstractHoldingPatternDistanceExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_50:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractPropertiesWithScheduleExtension":
						__gong__assignSliceOfPointers(&inst.AbstractPropertiesWithScheduleExtension, rhs, identifierMap)
					case "AbstractProcedureAvailabilityExtension":
						__gong__assignSliceOfPointers(&inst.AbstractProcedureAvailabilityExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_51:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractAircraftCharacteristicExtension":
						__gong__assignSliceOfPointers(&inst.AbstractAircraftCharacteristicExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_52:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractCircleSectorExtension":
						__gong__assignSliceOfPointers(&inst.AbstractCircleSectorExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_53:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractTimesheetExtension":
						__gong__assignSliceOfPointers(&inst.AbstractTimesheetExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_54:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractAltitudeAdjustmentExtension":
						__gong__assignSliceOfPointers(&inst.AbstractAltitudeAdjustmentExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_55:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractHoldingAssessmentExtension":
						__gong__assignSliceOfPointers(&inst.AbstractHoldingAssessmentExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_56:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractObstacleAssessmentAreaExtension":
						__gong__assignSliceOfPointers(&inst.AbstractObstacleAssessmentAreaExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_57:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractObstaclePlacementExtension":
						__gong__assignSliceOfPointers(&inst.AbstractObstaclePlacementExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_58:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractObstructionExtension":
						__gong__assignSliceOfPointers(&inst.AbstractObstructionExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_6:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractHoldingPatternDurationExtension":
						__gong__assignSliceOfPointers(&inst.AbstractHoldingPatternDurationExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_7:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractUnplannedHoldingExtension":
						__gong__assignSliceOfPointers(&inst.AbstractUnplannedHoldingExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_8:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractAngleUseExtension":
						__gong__assignSliceOfPointers(&inst.AbstractAngleUseExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_9:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractSegmentPointExtension":
						__gong__assignSliceOfPointers(&inst.AbstractSegmentPointExtension, rhs, identifierMap)
					case "AbstractEnRouteSegmentPointExtension":
						__gong__assignSliceOfPointers(&inst.AbstractEnRouteSegmentPointExtension, rhs, identifierMap)
					}
				case *aixmfeatures.AbstractApproachLegType:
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
				case *aixmfeatures.AbstractProcedureType:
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
				case *aixmfeatures.AbstractSegmentLegType:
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
				case *aixmfeatures.AbstractSegmentPointType:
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
				case *aixmfeatures.AerialRefuellingPointType:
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
					case "ReportingATC":
						__gong__assignPointer(&inst.ReportingATC, rhs, identifierMap)
					case "FlyOver":
						__gong__assignPointer(&inst.FlyOver, rhs, identifierMap)
					case "Waypoint":
						__gong__assignPointer(&inst.Waypoint, rhs, identifierMap)
					case "RadarGuidance":
						__gong__assignPointer(&inst.RadarGuidance, rhs, identifierMap)
					case "FacilityMakeup":
						__gong__assignSliceOfPointers(&inst.FacilityMakeup, rhs, identifierMap)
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
					case "ExtendedServiceVolume":
						__gong__assignPointer(&inst.ExtendedServiceVolume, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "Sequence":
						__gong__assignPointer(&inst.Sequence, rhs, identifierMap)
					case "UsageType":
						__gong__assignPointer(&inst.UsageType, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *aixmfeatures.AircraftCharacteristicPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "AircraftCharacteristic":
						__gong__assignPointer(&inst.AircraftCharacteristic, rhs, identifierMap)
					}
				case *aixmfeatures.AircraftCharacteristicType:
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
					case "Engine":
						__gong__assignPointer(&inst.Engine, rhs, identifierMap)
					case "NumberEngine":
						__gong__assignPointer(&inst.NumberEngine, rhs, identifierMap)
					case "TypeAircraftICAO":
						__gong__assignPointer(&inst.TypeAircraftICAO, rhs, identifierMap)
					case "AircraftLandingCategory":
						__gong__assignPointer(&inst.AircraftLandingCategory, rhs, identifierMap)
					case "WingSpan":
						__gong__assignPointer(&inst.WingSpan, rhs, identifierMap)
					case "WingSpanInterpretation":
						__gong__assignPointer(&inst.WingSpanInterpretation, rhs, identifierMap)
					case "ClassWingSpan":
						__gong__assignPointer(&inst.ClassWingSpan, rhs, identifierMap)
					case "Weight":
						__gong__assignPointer(&inst.Weight, rhs, identifierMap)
					case "WeightInterpretation":
						__gong__assignPointer(&inst.WeightInterpretation, rhs, identifierMap)
					case "Passengers":
						__gong__assignPointer(&inst.Passengers, rhs, identifierMap)
					case "PassengersInterpretation":
						__gong__assignPointer(&inst.PassengersInterpretation, rhs, identifierMap)
					case "Speed":
						__gong__assignPointer(&inst.Speed, rhs, identifierMap)
					case "SpeedInterpretation":
						__gong__assignPointer(&inst.SpeedInterpretation, rhs, identifierMap)
					case "WakeTurbulence":
						__gong__assignPointer(&inst.WakeTurbulence, rhs, identifierMap)
					case "NavigationEquipment":
						__gong__assignPointer(&inst.NavigationEquipment, rhs, identifierMap)
					case "NavigationSpecification":
						__gong__assignPointer(&inst.NavigationSpecification, rhs, identifierMap)
					case "VerticalSeparationCapability":
						__gong__assignPointer(&inst.VerticalSeparationCapability, rhs, identifierMap)
					case "AntiCollisionAndSeparationEquipment":
						__gong__assignPointer(&inst.AntiCollisionAndSeparationEquipment, rhs, identifierMap)
					case "CommunicationEquipment":
						__gong__assignPointer(&inst.CommunicationEquipment, rhs, identifierMap)
					case "SurveillanceEquipment":
						__gong__assignPointer(&inst.SurveillanceEquipment, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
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
				case *aixmfeatures.AltimeterSourcePropertyType:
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
				case *aixmfeatures.AltitudeAdjustmentPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "AltitudeAdjustment":
						__gong__assignPointer(&inst.AltitudeAdjustment, rhs, identifierMap)
					}
				case *aixmfeatures.AltitudeAdjustmentType:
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
					case "AltitudeAdjustmentType":
						__gong__assignPointer(&inst.AltitudeAdjustmentType, rhs, identifierMap)
					case "PrimaryAlternateMinimum":
						__gong__assignPointer(&inst.PrimaryAlternateMinimum, rhs, identifierMap)
					case "AltitudeAdjustment":
						__gong__assignPointer(&inst.AltitudeAdjustment, rhs, identifierMap)
					case "LocalRemoteCode":
						__gong__assignPointer(&inst.LocalRemoteCode, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *aixmfeatures.AngleIndicationPropertyType:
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
				case *aixmfeatures.AngleUsePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "AngleUse":
						__gong__assignPointer(&inst.AngleUse, rhs, identifierMap)
					}
				case *aixmfeatures.AngleUseType:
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
					case "AlongCourseGuidance":
						__gong__assignPointer(&inst.AlongCourseGuidance, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "TheAngleIndication":
						__gong__assignPointer(&inst.TheAngleIndication, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *aixmfeatures.ApproachAltitudeTablePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "ApproachAltitudeTable":
						__gong__assignPointer(&inst.ApproachAltitudeTable, rhs, identifierMap)
					}
				case *aixmfeatures.ApproachAltitudeTableType:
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
					case "MeasurementPoint":
						__gong__assignPointer(&inst.MeasurementPoint, rhs, identifierMap)
					case "Altitude":
						__gong__assignPointer(&inst.Altitude, rhs, identifierMap)
					case "AltitudeReference":
						__gong__assignPointer(&inst.AltitudeReference, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *aixmfeatures.ApproachConditionPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "ApproachCondition":
						__gong__assignPointer(&inst.ApproachCondition, rhs, identifierMap)
					}
				case *aixmfeatures.ApproachConditionType:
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
					case "FinalApproachPath":
						__gong__assignPointer(&inst.FinalApproachPath, rhs, identifierMap)
					case "RequiredNavigationPerformance":
						__gong__assignPointer(&inst.RequiredNavigationPerformance, rhs, identifierMap)
					case "ClimbGradient":
						__gong__assignPointer(&inst.ClimbGradient, rhs, identifierMap)
					case "MinimumSet":
						__gong__assignPointer(&inst.MinimumSet, rhs, identifierMap)
					case "CirclingRestriction":
						__gong__assignSliceOfPointers(&inst.CirclingRestriction, rhs, identifierMap)
					case "AircraftCategory":
						__gong__assignSliceOfPointers(&inst.AircraftCategory, rhs, identifierMap)
					case "LandingArea":
						__gong__assignSliceOfPointers(&inst.LandingArea, rhs, identifierMap)
					case "Altimeter":
						__gong__assignPointer(&inst.Altimeter, rhs, identifierMap)
					case "DesignSurface":
						__gong__assignSliceOfPointers(&inst.DesignSurface, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *aixmfeatures.ApproachDistanceTablePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "ApproachDistanceTable":
						__gong__assignPointer(&inst.ApproachDistanceTable, rhs, identifierMap)
					}
				case *aixmfeatures.ApproachDistanceTableType:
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
					case "StartingMeasurementPoint":
						__gong__assignPointer(&inst.StartingMeasurementPoint, rhs, identifierMap)
					case "ValueHAT":
						__gong__assignPointer(&inst.ValueHAT, rhs, identifierMap)
					case "EndingMeasurementPoint":
						__gong__assignPointer(&inst.EndingMeasurementPoint, rhs, identifierMap)
					case "Distance":
						__gong__assignPointer(&inst.Distance, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *aixmfeatures.ApproachTimingTablePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "ApproachTimingTable":
						__gong__assignPointer(&inst.ApproachTimingTable, rhs, identifierMap)
					}
				case *aixmfeatures.ApproachTimingTableType:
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
					case "StartingMeasurementPoint":
						__gong__assignPointer(&inst.StartingMeasurementPoint, rhs, identifierMap)
					case "EndingMeasurementPoint":
						__gong__assignPointer(&inst.EndingMeasurementPoint, rhs, identifierMap)
					case "Time":
						__gong__assignPointer(&inst.Time, rhs, identifierMap)
					case "Speed":
						__gong__assignPointer(&inst.Speed, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *aixmfeatures.ArrivalFeederLegTimeSlicePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "ArrivalFeederLegTimeSlice":
						__gong__assignPointer(&inst.ArrivalFeederLegTimeSlice, rhs, identifierMap)
					}
				case *aixmfeatures.ArrivalFeederLegTimeSliceType:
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
					case "EndConditionDesignator":
						__gong__assignPointer(&inst.EndConditionDesignator, rhs, identifierMap)
					case "LegPath":
						__gong__assignPointer(&inst.LegPath, rhs, identifierMap)
					case "LegTypeARINC":
						__gong__assignPointer(&inst.LegTypeARINC, rhs, identifierMap)
					case "Course":
						__gong__assignPointer(&inst.Course, rhs, identifierMap)
					case "CourseType":
						__gong__assignPointer(&inst.CourseType, rhs, identifierMap)
					case "CourseDirection":
						__gong__assignPointer(&inst.CourseDirection, rhs, identifierMap)
					case "TurnDirection":
						__gong__assignPointer(&inst.TurnDirection, rhs, identifierMap)
					case "SpeedLimit":
						__gong__assignPointer(&inst.SpeedLimit, rhs, identifierMap)
					case "SpeedReference":
						__gong__assignPointer(&inst.SpeedReference, rhs, identifierMap)
					case "SpeedInterpretation":
						__gong__assignPointer(&inst.SpeedInterpretation, rhs, identifierMap)
					case "BankAngle":
						__gong__assignPointer(&inst.BankAngle, rhs, identifierMap)
					case "Length":
						__gong__assignPointer(&inst.Length, rhs, identifierMap)
					case "Duration":
						__gong__assignPointer(&inst.Duration, rhs, identifierMap)
					case "ProcedureTurnRequired":
						__gong__assignPointer(&inst.ProcedureTurnRequired, rhs, identifierMap)
					case "UpperLimitAltitude":
						__gong__assignPointer(&inst.UpperLimitAltitude, rhs, identifierMap)
					case "UpperLimitReference":
						__gong__assignPointer(&inst.UpperLimitReference, rhs, identifierMap)
					case "LowerLimitAltitude":
						__gong__assignPointer(&inst.LowerLimitAltitude, rhs, identifierMap)
					case "LowerLimitReference":
						__gong__assignPointer(&inst.LowerLimitReference, rhs, identifierMap)
					case "AltitudeInterpretation":
						__gong__assignPointer(&inst.AltitudeInterpretation, rhs, identifierMap)
					case "AltitudeOverrideATC":
						__gong__assignPointer(&inst.AltitudeOverrideATC, rhs, identifierMap)
					case "AltitudeOverrideReference":
						__gong__assignPointer(&inst.AltitudeOverrideReference, rhs, identifierMap)
					case "VerticalAngle":
						__gong__assignPointer(&inst.VerticalAngle, rhs, identifierMap)
					case "StartPoint":
						__gong__assignPointer(&inst.StartPoint, rhs, identifierMap)
					case "EndPoint":
						__gong__assignPointer(&inst.EndPoint, rhs, identifierMap)
					case "Trajectory":
						__gong__assignPointer(&inst.Trajectory, rhs, identifierMap)
					case "ArcCentre":
						__gong__assignPointer(&inst.ArcCentre, rhs, identifierMap)
					case "Angle":
						__gong__assignPointer(&inst.Angle, rhs, identifierMap)
					case "Distance":
						__gong__assignPointer(&inst.Distance, rhs, identifierMap)
					case "AircraftCategory":
						__gong__assignSliceOfPointers(&inst.AircraftCategory, rhs, identifierMap)
					case "Holding":
						__gong__assignPointer(&inst.Holding, rhs, identifierMap)
					case "DesignSurface":
						__gong__assignSliceOfPointers(&inst.DesignSurface, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "Approach":
						__gong__assignPointer(&inst.Approach, rhs, identifierMap)
					case "RequiredNavigationPerformance":
						__gong__assignPointer(&inst.RequiredNavigationPerformance, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *aixmfeatures.ArrivalFeederLegType:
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
				case *aixmfeatures.ArrivalLegTimeSlicePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "ArrivalLegTimeSlice":
						__gong__assignPointer(&inst.ArrivalLegTimeSlice, rhs, identifierMap)
					}
				case *aixmfeatures.ArrivalLegTimeSliceType:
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
					case "EndConditionDesignator":
						__gong__assignPointer(&inst.EndConditionDesignator, rhs, identifierMap)
					case "LegPath":
						__gong__assignPointer(&inst.LegPath, rhs, identifierMap)
					case "LegTypeARINC":
						__gong__assignPointer(&inst.LegTypeARINC, rhs, identifierMap)
					case "Course":
						__gong__assignPointer(&inst.Course, rhs, identifierMap)
					case "CourseType":
						__gong__assignPointer(&inst.CourseType, rhs, identifierMap)
					case "CourseDirection":
						__gong__assignPointer(&inst.CourseDirection, rhs, identifierMap)
					case "TurnDirection":
						__gong__assignPointer(&inst.TurnDirection, rhs, identifierMap)
					case "SpeedLimit":
						__gong__assignPointer(&inst.SpeedLimit, rhs, identifierMap)
					case "SpeedReference":
						__gong__assignPointer(&inst.SpeedReference, rhs, identifierMap)
					case "SpeedInterpretation":
						__gong__assignPointer(&inst.SpeedInterpretation, rhs, identifierMap)
					case "BankAngle":
						__gong__assignPointer(&inst.BankAngle, rhs, identifierMap)
					case "Length":
						__gong__assignPointer(&inst.Length, rhs, identifierMap)
					case "Duration":
						__gong__assignPointer(&inst.Duration, rhs, identifierMap)
					case "ProcedureTurnRequired":
						__gong__assignPointer(&inst.ProcedureTurnRequired, rhs, identifierMap)
					case "UpperLimitAltitude":
						__gong__assignPointer(&inst.UpperLimitAltitude, rhs, identifierMap)
					case "UpperLimitReference":
						__gong__assignPointer(&inst.UpperLimitReference, rhs, identifierMap)
					case "LowerLimitAltitude":
						__gong__assignPointer(&inst.LowerLimitAltitude, rhs, identifierMap)
					case "LowerLimitReference":
						__gong__assignPointer(&inst.LowerLimitReference, rhs, identifierMap)
					case "AltitudeInterpretation":
						__gong__assignPointer(&inst.AltitudeInterpretation, rhs, identifierMap)
					case "AltitudeOverrideATC":
						__gong__assignPointer(&inst.AltitudeOverrideATC, rhs, identifierMap)
					case "AltitudeOverrideReference":
						__gong__assignPointer(&inst.AltitudeOverrideReference, rhs, identifierMap)
					case "VerticalAngle":
						__gong__assignPointer(&inst.VerticalAngle, rhs, identifierMap)
					case "StartPoint":
						__gong__assignPointer(&inst.StartPoint, rhs, identifierMap)
					case "EndPoint":
						__gong__assignPointer(&inst.EndPoint, rhs, identifierMap)
					case "Trajectory":
						__gong__assignPointer(&inst.Trajectory, rhs, identifierMap)
					case "ArcCentre":
						__gong__assignPointer(&inst.ArcCentre, rhs, identifierMap)
					case "Angle":
						__gong__assignPointer(&inst.Angle, rhs, identifierMap)
					case "Distance":
						__gong__assignPointer(&inst.Distance, rhs, identifierMap)
					case "AircraftCategory":
						__gong__assignSliceOfPointers(&inst.AircraftCategory, rhs, identifierMap)
					case "Holding":
						__gong__assignPointer(&inst.Holding, rhs, identifierMap)
					case "DesignSurface":
						__gong__assignSliceOfPointers(&inst.DesignSurface, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "RequiredNavigationPerformance":
						__gong__assignPointer(&inst.RequiredNavigationPerformance, rhs, identifierMap)
					case "Arrival":
						__gong__assignPointer(&inst.Arrival, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *aixmfeatures.ArrivalLegType:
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
				case *aixmfeatures.CircleSectorPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "CircleSector":
						__gong__assignPointer(&inst.CircleSector, rhs, identifierMap)
					}
				case *aixmfeatures.CircleSectorType:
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
					case "ArcDirection":
						__gong__assignPointer(&inst.ArcDirection, rhs, identifierMap)
					case "FromAngle":
						__gong__assignPointer(&inst.FromAngle, rhs, identifierMap)
					case "ToAngle":
						__gong__assignPointer(&inst.ToAngle, rhs, identifierMap)
					case "AngleType":
						__gong__assignPointer(&inst.AngleType, rhs, identifierMap)
					case "AngleDirectionReference":
						__gong__assignPointer(&inst.AngleDirectionReference, rhs, identifierMap)
					case "InnerDistance":
						__gong__assignPointer(&inst.InnerDistance, rhs, identifierMap)
					case "OuterDistance":
						__gong__assignPointer(&inst.OuterDistance, rhs, identifierMap)
					case "UpperLimit":
						__gong__assignPointer(&inst.UpperLimit, rhs, identifierMap)
					case "UpperLimitReference":
						__gong__assignPointer(&inst.UpperLimitReference, rhs, identifierMap)
					case "LowerLimit":
						__gong__assignPointer(&inst.LowerLimit, rhs, identifierMap)
					case "LowerLimitReference":
						__gong__assignPointer(&inst.LowerLimitReference, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *aixmfeatures.CirclingAreaTimeSlicePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "CirclingAreaTimeSlice":
						__gong__assignPointer(&inst.CirclingAreaTimeSlice, rhs, identifierMap)
					}
				case *aixmfeatures.CirclingAreaTimeSliceType:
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
					case "Extent":
						__gong__assignPointer(&inst.Extent, rhs, identifierMap)
					case "Approach":
						__gong__assignPointer(&inst.Approach, rhs, identifierMap)
					case "Condition":
						__gong__assignSliceOfPointers(&inst.Condition, rhs, identifierMap)
					case "AircraftCategory":
						__gong__assignPointer(&inst.AircraftCategory, rhs, identifierMap)
					case "DesignSurface":
						__gong__assignSliceOfPointers(&inst.DesignSurface, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *aixmfeatures.CirclingAreaType:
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
				case *aixmfeatures.CirclingRestrictionPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "CirclingRestriction":
						__gong__assignPointer(&inst.CirclingRestriction, rhs, identifierMap)
					}
				case *aixmfeatures.CirclingRestrictionType:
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
					case "SectorDescription":
						__gong__assignPointer(&inst.SectorDescription, rhs, identifierMap)
					case "RestrictionArea":
						__gong__assignPointer(&inst.RestrictionArea, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *aixmfeatures.CurvePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "Curve":
						__gong__assignPointer(&inst.Curve, rhs, identifierMap)
					case "ElevatedCurve":
						__gong__assignPointer(&inst.ElevatedCurve, rhs, identifierMap)
					}
				case *aixmfeatures.CurveType:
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
					case "Segments":
						__gong__assignPointer(&inst.Segments, rhs, identifierMap)
					case "HorizontalAccuracy":
						__gong__assignPointer(&inst.HorizontalAccuracy, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					}
				case *aixmfeatures.DMEPropertyType:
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
				case *aixmfeatures.DepartureArrivalConditionPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "DepartureArrivalCondition":
						__gong__assignPointer(&inst.DepartureArrivalCondition, rhs, identifierMap)
					}
				case *aixmfeatures.DepartureArrivalConditionType:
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
					case "MinimumEnrouteAltitude":
						__gong__assignPointer(&inst.MinimumEnrouteAltitude, rhs, identifierMap)
					case "MinimumCrossingAtEnd":
						__gong__assignPointer(&inst.MinimumCrossingAtEnd, rhs, identifierMap)
					case "MinimumCrossingAtEndReference":
						__gong__assignPointer(&inst.MinimumCrossingAtEndReference, rhs, identifierMap)
					case "MaximumCrossingAtEnd":
						__gong__assignPointer(&inst.MaximumCrossingAtEnd, rhs, identifierMap)
					case "MaximumCrossingAtEndReference":
						__gong__assignPointer(&inst.MaximumCrossingAtEndReference, rhs, identifierMap)
					case "EngineType":
						__gong__assignPointer(&inst.EngineType, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *aixmfeatures.DepartureLegTimeSlicePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "DepartureLegTimeSlice":
						__gong__assignPointer(&inst.DepartureLegTimeSlice, rhs, identifierMap)
					}
				case *aixmfeatures.DepartureLegTimeSliceType:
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
					case "EndConditionDesignator":
						__gong__assignPointer(&inst.EndConditionDesignator, rhs, identifierMap)
					case "LegPath":
						__gong__assignPointer(&inst.LegPath, rhs, identifierMap)
					case "LegTypeARINC":
						__gong__assignPointer(&inst.LegTypeARINC, rhs, identifierMap)
					case "Course":
						__gong__assignPointer(&inst.Course, rhs, identifierMap)
					case "CourseType":
						__gong__assignPointer(&inst.CourseType, rhs, identifierMap)
					case "CourseDirection":
						__gong__assignPointer(&inst.CourseDirection, rhs, identifierMap)
					case "TurnDirection":
						__gong__assignPointer(&inst.TurnDirection, rhs, identifierMap)
					case "SpeedLimit":
						__gong__assignPointer(&inst.SpeedLimit, rhs, identifierMap)
					case "SpeedReference":
						__gong__assignPointer(&inst.SpeedReference, rhs, identifierMap)
					case "SpeedInterpretation":
						__gong__assignPointer(&inst.SpeedInterpretation, rhs, identifierMap)
					case "BankAngle":
						__gong__assignPointer(&inst.BankAngle, rhs, identifierMap)
					case "Length":
						__gong__assignPointer(&inst.Length, rhs, identifierMap)
					case "Duration":
						__gong__assignPointer(&inst.Duration, rhs, identifierMap)
					case "ProcedureTurnRequired":
						__gong__assignPointer(&inst.ProcedureTurnRequired, rhs, identifierMap)
					case "UpperLimitAltitude":
						__gong__assignPointer(&inst.UpperLimitAltitude, rhs, identifierMap)
					case "UpperLimitReference":
						__gong__assignPointer(&inst.UpperLimitReference, rhs, identifierMap)
					case "LowerLimitAltitude":
						__gong__assignPointer(&inst.LowerLimitAltitude, rhs, identifierMap)
					case "LowerLimitReference":
						__gong__assignPointer(&inst.LowerLimitReference, rhs, identifierMap)
					case "AltitudeInterpretation":
						__gong__assignPointer(&inst.AltitudeInterpretation, rhs, identifierMap)
					case "AltitudeOverrideATC":
						__gong__assignPointer(&inst.AltitudeOverrideATC, rhs, identifierMap)
					case "AltitudeOverrideReference":
						__gong__assignPointer(&inst.AltitudeOverrideReference, rhs, identifierMap)
					case "VerticalAngle":
						__gong__assignPointer(&inst.VerticalAngle, rhs, identifierMap)
					case "StartPoint":
						__gong__assignPointer(&inst.StartPoint, rhs, identifierMap)
					case "EndPoint":
						__gong__assignPointer(&inst.EndPoint, rhs, identifierMap)
					case "Trajectory":
						__gong__assignPointer(&inst.Trajectory, rhs, identifierMap)
					case "ArcCentre":
						__gong__assignPointer(&inst.ArcCentre, rhs, identifierMap)
					case "Angle":
						__gong__assignPointer(&inst.Angle, rhs, identifierMap)
					case "Distance":
						__gong__assignPointer(&inst.Distance, rhs, identifierMap)
					case "AircraftCategory":
						__gong__assignSliceOfPointers(&inst.AircraftCategory, rhs, identifierMap)
					case "Holding":
						__gong__assignPointer(&inst.Holding, rhs, identifierMap)
					case "DesignSurface":
						__gong__assignSliceOfPointers(&inst.DesignSurface, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "RequiredNavigationPerformance":
						__gong__assignPointer(&inst.RequiredNavigationPerformance, rhs, identifierMap)
					case "MinimumObstacleClearanceAltitude":
						__gong__assignPointer(&inst.MinimumObstacleClearanceAltitude, rhs, identifierMap)
					case "Departure":
						__gong__assignPointer(&inst.Departure, rhs, identifierMap)
					case "Condition":
						__gong__assignSliceOfPointers(&inst.Condition, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *aixmfeatures.DepartureLegType:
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
				case *aixmfeatures.DistanceIndicationPropertyType:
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
				case *aixmfeatures.ElevatedCurveType:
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
					case "Segments":
						__gong__assignPointer(&inst.Segments, rhs, identifierMap)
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
				case *aixmfeatures.ElevatedSurfaceType:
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
					case "Patches":
						__gong__assignPointer(&inst.Patches, rhs, identifierMap)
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
				case *aixmfeatures.EnRouteSegmentPointType:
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
					case "ReportingATC":
						__gong__assignPointer(&inst.ReportingATC, rhs, identifierMap)
					case "FlyOver":
						__gong__assignPointer(&inst.FlyOver, rhs, identifierMap)
					case "Waypoint":
						__gong__assignPointer(&inst.Waypoint, rhs, identifierMap)
					case "RadarGuidance":
						__gong__assignPointer(&inst.RadarGuidance, rhs, identifierMap)
					case "FacilityMakeup":
						__gong__assignSliceOfPointers(&inst.FacilityMakeup, rhs, identifierMap)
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
					case "ExtendedServiceVolume":
						__gong__assignPointer(&inst.ExtendedServiceVolume, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "RoleFreeFlight":
						__gong__assignPointer(&inst.RoleFreeFlight, rhs, identifierMap)
					case "RoleRVSM":
						__gong__assignPointer(&inst.RoleRVSM, rhs, identifierMap)
					case "TurnRadius":
						__gong__assignPointer(&inst.TurnRadius, rhs, identifierMap)
					case "RoleMilitaryTraining":
						__gong__assignPointer(&inst.RoleMilitaryTraining, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *aixmfeatures.EquipmentUnavailableAdjustmentColumnPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EquipmentUnavailableAdjustmentColumn":
						__gong__assignPointer(&inst.EquipmentUnavailableAdjustmentColumn, rhs, identifierMap)
					}
				case *aixmfeatures.EquipmentUnavailableAdjustmentColumnType:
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
					case "GuidanceEquipment":
						__gong__assignPointer(&inst.GuidanceEquipment, rhs, identifierMap)
					case "LandingSystemLights":
						__gong__assignPointer(&inst.LandingSystemLights, rhs, identifierMap)
					case "EquipmentRVR":
						__gong__assignPointer(&inst.EquipmentRVR, rhs, identifierMap)
					case "VisibilityAdjustment":
						__gong__assignPointer(&inst.VisibilityAdjustment, rhs, identifierMap)
					case "ApproachLightingInoperative":
						__gong__assignPointer(&inst.ApproachLightingInoperative, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *aixmfeatures.EquipmentUnavailableAdjustmentPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EquipmentUnavailableAdjustment":
						__gong__assignPointer(&inst.EquipmentUnavailableAdjustment, rhs, identifierMap)
					}
				case *aixmfeatures.EquipmentUnavailableAdjustmentType:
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
					case "ApproachLightingInoperative":
						__gong__assignPointer(&inst.ApproachLightingInoperative, rhs, identifierMap)
					case "AdjustmentINOPCol":
						__gong__assignSliceOfPointers(&inst.AdjustmentINOPCol, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *aixmfeatures.FASDataBlockPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "FASDataBlock":
						__gong__assignPointer(&inst.FASDataBlock, rhs, identifierMap)
					}
				case *aixmfeatures.FASDataBlockType:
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
					case "HorizontalAlarmLimit":
						__gong__assignPointer(&inst.HorizontalAlarmLimit, rhs, identifierMap)
					case "VerticalAlarmLimit":
						__gong__assignPointer(&inst.VerticalAlarmLimit, rhs, identifierMap)
					case "ThresholdCourseWidth":
						__gong__assignPointer(&inst.ThresholdCourseWidth, rhs, identifierMap)
					case "LengthOffset":
						__gong__assignPointer(&inst.LengthOffset, rhs, identifierMap)
					case "CRCRemainder":
						__gong__assignPointer(&inst.CRCRemainder, rhs, identifierMap)
					case "OperationType":
						__gong__assignPointer(&inst.OperationType, rhs, identifierMap)
					case "ServiceProviderSBAS":
						__gong__assignPointer(&inst.ServiceProviderSBAS, rhs, identifierMap)
					case "ApproachPerformanceDesignator":
						__gong__assignPointer(&inst.ApproachPerformanceDesignator, rhs, identifierMap)
					case "RouteIndicator":
						__gong__assignPointer(&inst.RouteIndicator, rhs, identifierMap)
					case "ReferencePathDataSelector":
						__gong__assignPointer(&inst.ReferencePathDataSelector, rhs, identifierMap)
					case "ReferencePathIdentifier":
						__gong__assignPointer(&inst.ReferencePathIdentifier, rhs, identifierMap)
					case "CodeICAO":
						__gong__assignPointer(&inst.CodeICAO, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *aixmfeatures.FinalLegTimeSlicePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "FinalLegTimeSlice":
						__gong__assignPointer(&inst.FinalLegTimeSlice, rhs, identifierMap)
					}
				case *aixmfeatures.FinalLegTimeSliceType:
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
					case "EndConditionDesignator":
						__gong__assignPointer(&inst.EndConditionDesignator, rhs, identifierMap)
					case "LegPath":
						__gong__assignPointer(&inst.LegPath, rhs, identifierMap)
					case "LegTypeARINC":
						__gong__assignPointer(&inst.LegTypeARINC, rhs, identifierMap)
					case "Course":
						__gong__assignPointer(&inst.Course, rhs, identifierMap)
					case "CourseType":
						__gong__assignPointer(&inst.CourseType, rhs, identifierMap)
					case "CourseDirection":
						__gong__assignPointer(&inst.CourseDirection, rhs, identifierMap)
					case "TurnDirection":
						__gong__assignPointer(&inst.TurnDirection, rhs, identifierMap)
					case "SpeedLimit":
						__gong__assignPointer(&inst.SpeedLimit, rhs, identifierMap)
					case "SpeedReference":
						__gong__assignPointer(&inst.SpeedReference, rhs, identifierMap)
					case "SpeedInterpretation":
						__gong__assignPointer(&inst.SpeedInterpretation, rhs, identifierMap)
					case "BankAngle":
						__gong__assignPointer(&inst.BankAngle, rhs, identifierMap)
					case "Length":
						__gong__assignPointer(&inst.Length, rhs, identifierMap)
					case "Duration":
						__gong__assignPointer(&inst.Duration, rhs, identifierMap)
					case "ProcedureTurnRequired":
						__gong__assignPointer(&inst.ProcedureTurnRequired, rhs, identifierMap)
					case "UpperLimitAltitude":
						__gong__assignPointer(&inst.UpperLimitAltitude, rhs, identifierMap)
					case "UpperLimitReference":
						__gong__assignPointer(&inst.UpperLimitReference, rhs, identifierMap)
					case "LowerLimitAltitude":
						__gong__assignPointer(&inst.LowerLimitAltitude, rhs, identifierMap)
					case "LowerLimitReference":
						__gong__assignPointer(&inst.LowerLimitReference, rhs, identifierMap)
					case "AltitudeInterpretation":
						__gong__assignPointer(&inst.AltitudeInterpretation, rhs, identifierMap)
					case "AltitudeOverrideATC":
						__gong__assignPointer(&inst.AltitudeOverrideATC, rhs, identifierMap)
					case "AltitudeOverrideReference":
						__gong__assignPointer(&inst.AltitudeOverrideReference, rhs, identifierMap)
					case "VerticalAngle":
						__gong__assignPointer(&inst.VerticalAngle, rhs, identifierMap)
					case "StartPoint":
						__gong__assignPointer(&inst.StartPoint, rhs, identifierMap)
					case "EndPoint":
						__gong__assignPointer(&inst.EndPoint, rhs, identifierMap)
					case "Trajectory":
						__gong__assignPointer(&inst.Trajectory, rhs, identifierMap)
					case "ArcCentre":
						__gong__assignPointer(&inst.ArcCentre, rhs, identifierMap)
					case "Angle":
						__gong__assignPointer(&inst.Angle, rhs, identifierMap)
					case "Distance":
						__gong__assignPointer(&inst.Distance, rhs, identifierMap)
					case "AircraftCategory":
						__gong__assignSliceOfPointers(&inst.AircraftCategory, rhs, identifierMap)
					case "Holding":
						__gong__assignPointer(&inst.Holding, rhs, identifierMap)
					case "DesignSurface":
						__gong__assignSliceOfPointers(&inst.DesignSurface, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "Approach":
						__gong__assignPointer(&inst.Approach, rhs, identifierMap)
					case "GuidanceSystem":
						__gong__assignPointer(&inst.GuidanceSystem, rhs, identifierMap)
					case "LandingSystemCategory":
						__gong__assignPointer(&inst.LandingSystemCategory, rhs, identifierMap)
					case "MinimumBaroVnavTemperature":
						__gong__assignPointer(&inst.MinimumBaroVnavTemperature, rhs, identifierMap)
					case "RnpDMEAuthorized":
						__gong__assignPointer(&inst.RnpDMEAuthorized, rhs, identifierMap)
					case "CourseOffsetAngle":
						__gong__assignPointer(&inst.CourseOffsetAngle, rhs, identifierMap)
					case "CourseOffsetSide":
						__gong__assignPointer(&inst.CourseOffsetSide, rhs, identifierMap)
					case "CourseCentrelineDistance":
						__gong__assignPointer(&inst.CourseCentrelineDistance, rhs, identifierMap)
					case "CourseOffsetDistance":
						__gong__assignPointer(&inst.CourseOffsetDistance, rhs, identifierMap)
					case "CourseCentrelineIntersect":
						__gong__assignPointer(&inst.CourseCentrelineIntersect, rhs, identifierMap)
					case "Condition":
						__gong__assignSliceOfPointers(&inst.Condition, rhs, identifierMap)
					case "FinalPathAlignmentPoint_fixDesignatedPoint":
						__gong__assignPointer(&inst.FinalPathAlignmentPoint_fixDesignatedPoint, rhs, identifierMap)
					case "FinalPathAlignmentPoint_navaidSystem":
						__gong__assignPointer(&inst.FinalPathAlignmentPoint_navaidSystem, rhs, identifierMap)
					case "FinalPathAlignmentPoint_position":
						__gong__assignPointer(&inst.FinalPathAlignmentPoint_position, rhs, identifierMap)
					case "FinalPathAlignmentPoint_runwayPoint":
						__gong__assignPointer(&inst.FinalPathAlignmentPoint_runwayPoint, rhs, identifierMap)
					case "FinalPathAlignmentPoint_aimingPoint":
						__gong__assignPointer(&inst.FinalPathAlignmentPoint_aimingPoint, rhs, identifierMap)
					case "FinalPathAlignmentPoint_airportReferencePoint":
						__gong__assignPointer(&inst.FinalPathAlignmentPoint_airportReferencePoint, rhs, identifierMap)
					case "VisualDescentPoint":
						__gong__assignPointer(&inst.VisualDescentPoint, rhs, identifierMap)
					case "FASData":
						__gong__assignPointer(&inst.FASData, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *aixmfeatures.FinalLegType:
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
				case *aixmfeatures.FinalProfilePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "FinalProfile":
						__gong__assignPointer(&inst.FinalProfile, rhs, identifierMap)
					}
				case *aixmfeatures.FinalProfileType:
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
					case "Altitude":
						__gong__assignSliceOfPointers(&inst.Altitude, rhs, identifierMap)
					case "Distance":
						__gong__assignSliceOfPointers(&inst.Distance, rhs, identifierMap)
					case "Timing":
						__gong__assignSliceOfPointers(&inst.Timing, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *aixmfeatures.HoldingAssessmentTimeSlicePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "HoldingAssessmentTimeSlice":
						__gong__assignPointer(&inst.HoldingAssessmentTimeSlice, rhs, identifierMap)
					}
				case *aixmfeatures.HoldingAssessmentTimeSliceType:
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
					case "UpperLimit":
						__gong__assignPointer(&inst.UpperLimit, rhs, identifierMap)
					case "UpperLimitReference":
						__gong__assignPointer(&inst.UpperLimitReference, rhs, identifierMap)
					case "LowerLimit":
						__gong__assignPointer(&inst.LowerLimit, rhs, identifierMap)
					case "LowerLimitReference":
						__gong__assignPointer(&inst.LowerLimitReference, rhs, identifierMap)
					case "SpeedLimit":
						__gong__assignPointer(&inst.SpeedLimit, rhs, identifierMap)
					case "PatternTemplate":
						__gong__assignPointer(&inst.PatternTemplate, rhs, identifierMap)
					case "TurbulentAir":
						__gong__assignPointer(&inst.TurbulentAir, rhs, identifierMap)
					case "LegLengthToward":
						__gong__assignPointer(&inst.LegLengthToward, rhs, identifierMap)
					case "LegLengthAway":
						__gong__assignPointer(&inst.LegLengthAway, rhs, identifierMap)
					case "HoldingPoint":
						__gong__assignPointer(&inst.HoldingPoint, rhs, identifierMap)
					case "UnplannedHolding":
						__gong__assignPointer(&inst.UnplannedHolding, rhs, identifierMap)
					case "AssessedHoldingPattern":
						__gong__assignPointer(&inst.AssessedHoldingPattern, rhs, identifierMap)
					case "ObstacleAssessment":
						__gong__assignSliceOfPointers(&inst.ObstacleAssessment, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *aixmfeatures.HoldingAssessmentType:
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
				case *aixmfeatures.HoldingPatternDistancePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "HoldingPatternDistance":
						__gong__assignPointer(&inst.HoldingPatternDistance, rhs, identifierMap)
					}
				case *aixmfeatures.HoldingPatternDistanceType:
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
					case "Length":
						__gong__assignPointer(&inst.Length, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *aixmfeatures.HoldingPatternDurationPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "HoldingPatternDuration":
						__gong__assignPointer(&inst.HoldingPatternDuration, rhs, identifierMap)
					}
				case *aixmfeatures.HoldingPatternDurationType:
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
					case "Duration":
						__gong__assignPointer(&inst.Duration, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *aixmfeatures.HoldingPatternPropertyType:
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
				case *aixmfeatures.HoldingPatternTimeSlicePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "HoldingPatternTimeSlice":
						__gong__assignPointer(&inst.HoldingPatternTimeSlice, rhs, identifierMap)
					}
				case *aixmfeatures.HoldingPatternTimeSliceType:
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
					case "OutboundCourse":
						__gong__assignPointer(&inst.OutboundCourse, rhs, identifierMap)
					case "OutboundCourseType":
						__gong__assignPointer(&inst.OutboundCourseType, rhs, identifierMap)
					case "InboundCourse":
						__gong__assignPointer(&inst.InboundCourse, rhs, identifierMap)
					case "TurnDirection":
						__gong__assignPointer(&inst.TurnDirection, rhs, identifierMap)
					case "UpperLimit":
						__gong__assignPointer(&inst.UpperLimit, rhs, identifierMap)
					case "UpperLimitReference":
						__gong__assignPointer(&inst.UpperLimitReference, rhs, identifierMap)
					case "LowerLimit":
						__gong__assignPointer(&inst.LowerLimit, rhs, identifierMap)
					case "LowerLimitReference":
						__gong__assignPointer(&inst.LowerLimitReference, rhs, identifierMap)
					case "SpeedLimit":
						__gong__assignPointer(&inst.SpeedLimit, rhs, identifierMap)
					case "Instruction":
						__gong__assignPointer(&inst.Instruction, rhs, identifierMap)
					case "NonStandardHolding":
						__gong__assignPointer(&inst.NonStandardHolding, rhs, identifierMap)
					case "OutboundLegSpan_endPoint":
						__gong__assignPointer(&inst.OutboundLegSpan_endPoint, rhs, identifierMap)
					case "OutboundLegSpan_endDistance":
						__gong__assignPointer(&inst.OutboundLegSpan_endDistance, rhs, identifierMap)
					case "OutboundLegSpan_endTime":
						__gong__assignPointer(&inst.OutboundLegSpan_endTime, rhs, identifierMap)
					case "HoldingPoint":
						__gong__assignPointer(&inst.HoldingPoint, rhs, identifierMap)
					case "Extent":
						__gong__assignPointer(&inst.Extent, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *aixmfeatures.HoldingPatternType:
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
				case *aixmfeatures.HoldingUsePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "HoldingUse":
						__gong__assignPointer(&inst.HoldingUse, rhs, identifierMap)
					}
				case *aixmfeatures.HoldingUseType:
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
					case "HoldingUse":
						__gong__assignPointer(&inst.HoldingUse, rhs, identifierMap)
					case "Instruction":
						__gong__assignPointer(&inst.Instruction, rhs, identifierMap)
					case "InstructedAltitude":
						__gong__assignPointer(&inst.InstructedAltitude, rhs, identifierMap)
					case "InstructionAltitudeReference":
						__gong__assignPointer(&inst.InstructionAltitudeReference, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "TheHoldingPattern":
						__gong__assignPointer(&inst.TheHoldingPattern, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *aixmfeatures.InitialLegTimeSlicePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "InitialLegTimeSlice":
						__gong__assignPointer(&inst.InitialLegTimeSlice, rhs, identifierMap)
					}
				case *aixmfeatures.InitialLegTimeSliceType:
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
					case "EndConditionDesignator":
						__gong__assignPointer(&inst.EndConditionDesignator, rhs, identifierMap)
					case "LegPath":
						__gong__assignPointer(&inst.LegPath, rhs, identifierMap)
					case "LegTypeARINC":
						__gong__assignPointer(&inst.LegTypeARINC, rhs, identifierMap)
					case "Course":
						__gong__assignPointer(&inst.Course, rhs, identifierMap)
					case "CourseType":
						__gong__assignPointer(&inst.CourseType, rhs, identifierMap)
					case "CourseDirection":
						__gong__assignPointer(&inst.CourseDirection, rhs, identifierMap)
					case "TurnDirection":
						__gong__assignPointer(&inst.TurnDirection, rhs, identifierMap)
					case "SpeedLimit":
						__gong__assignPointer(&inst.SpeedLimit, rhs, identifierMap)
					case "SpeedReference":
						__gong__assignPointer(&inst.SpeedReference, rhs, identifierMap)
					case "SpeedInterpretation":
						__gong__assignPointer(&inst.SpeedInterpretation, rhs, identifierMap)
					case "BankAngle":
						__gong__assignPointer(&inst.BankAngle, rhs, identifierMap)
					case "Length":
						__gong__assignPointer(&inst.Length, rhs, identifierMap)
					case "Duration":
						__gong__assignPointer(&inst.Duration, rhs, identifierMap)
					case "ProcedureTurnRequired":
						__gong__assignPointer(&inst.ProcedureTurnRequired, rhs, identifierMap)
					case "UpperLimitAltitude":
						__gong__assignPointer(&inst.UpperLimitAltitude, rhs, identifierMap)
					case "UpperLimitReference":
						__gong__assignPointer(&inst.UpperLimitReference, rhs, identifierMap)
					case "LowerLimitAltitude":
						__gong__assignPointer(&inst.LowerLimitAltitude, rhs, identifierMap)
					case "LowerLimitReference":
						__gong__assignPointer(&inst.LowerLimitReference, rhs, identifierMap)
					case "AltitudeInterpretation":
						__gong__assignPointer(&inst.AltitudeInterpretation, rhs, identifierMap)
					case "AltitudeOverrideATC":
						__gong__assignPointer(&inst.AltitudeOverrideATC, rhs, identifierMap)
					case "AltitudeOverrideReference":
						__gong__assignPointer(&inst.AltitudeOverrideReference, rhs, identifierMap)
					case "VerticalAngle":
						__gong__assignPointer(&inst.VerticalAngle, rhs, identifierMap)
					case "StartPoint":
						__gong__assignPointer(&inst.StartPoint, rhs, identifierMap)
					case "EndPoint":
						__gong__assignPointer(&inst.EndPoint, rhs, identifierMap)
					case "Trajectory":
						__gong__assignPointer(&inst.Trajectory, rhs, identifierMap)
					case "ArcCentre":
						__gong__assignPointer(&inst.ArcCentre, rhs, identifierMap)
					case "Angle":
						__gong__assignPointer(&inst.Angle, rhs, identifierMap)
					case "Distance":
						__gong__assignPointer(&inst.Distance, rhs, identifierMap)
					case "AircraftCategory":
						__gong__assignSliceOfPointers(&inst.AircraftCategory, rhs, identifierMap)
					case "Holding":
						__gong__assignPointer(&inst.Holding, rhs, identifierMap)
					case "DesignSurface":
						__gong__assignSliceOfPointers(&inst.DesignSurface, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "Approach":
						__gong__assignPointer(&inst.Approach, rhs, identifierMap)
					case "RequiredNavigationPerformance":
						__gong__assignPointer(&inst.RequiredNavigationPerformance, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *aixmfeatures.InitialLegType:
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
				case *aixmfeatures.InstrumentApproachProcedurePropertyType:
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
				case *aixmfeatures.InstrumentApproachProcedureTimeSlicePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "InstrumentApproachProcedureTimeSlice":
						__gong__assignPointer(&inst.InstrumentApproachProcedureTimeSlice, rhs, identifierMap)
					}
				case *aixmfeatures.InstrumentApproachProcedureTimeSliceType:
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
					case "CommunicationFailureInstruction":
						__gong__assignPointer(&inst.CommunicationFailureInstruction, rhs, identifierMap)
					case "Instruction":
						__gong__assignPointer(&inst.Instruction, rhs, identifierMap)
					case "DesignCriteria":
						__gong__assignPointer(&inst.DesignCriteria, rhs, identifierMap)
					case "CodingStandard":
						__gong__assignPointer(&inst.CodingStandard, rhs, identifierMap)
					case "FlightChecked":
						__gong__assignPointer(&inst.FlightChecked, rhs, identifierMap)
					case "RNAV":
						__gong__assignPointer(&inst.RNAV, rhs, identifierMap)
					case "Availability":
						__gong__assignSliceOfPointers(&inst.Availability, rhs, identifierMap)
					case "AirportHeliport":
						__gong__assignSliceOfPointers(&inst.AirportHeliport, rhs, identifierMap)
					case "AircraftCharacteristic":
						__gong__assignSliceOfPointers(&inst.AircraftCharacteristic, rhs, identifierMap)
					case "FlightTransition":
						__gong__assignSliceOfPointers(&inst.FlightTransition, rhs, identifierMap)
					case "GuidanceFacility_specialNavigationSystem":
						__gong__assignPointer(&inst.GuidanceFacility_specialNavigationSystem, rhs, identifierMap)
					case "GuidanceFacility_radar":
						__gong__assignPointer(&inst.GuidanceFacility_radar, rhs, identifierMap)
					case "GuidanceFacility_navaid":
						__gong__assignPointer(&inst.GuidanceFacility_navaid, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "SafeAltitude":
						__gong__assignPointer(&inst.SafeAltitude, rhs, identifierMap)
					case "ApproachPrefix":
						__gong__assignPointer(&inst.ApproachPrefix, rhs, identifierMap)
					case "ApproachType":
						__gong__assignPointer(&inst.ApproachType, rhs, identifierMap)
					case "MultipleIdentification":
						__gong__assignPointer(&inst.MultipleIdentification, rhs, identifierMap)
					case "CopterTrack":
						__gong__assignPointer(&inst.CopterTrack, rhs, identifierMap)
					case "CirclingIdentification":
						__gong__assignPointer(&inst.CirclingIdentification, rhs, identifierMap)
					case "CourseReversalInstruction":
						__gong__assignPointer(&inst.CourseReversalInstruction, rhs, identifierMap)
					case "AdditionalEquipment":
						__gong__assignPointer(&inst.AdditionalEquipment, rhs, identifierMap)
					case "ChannelGNSS":
						__gong__assignPointer(&inst.ChannelGNSS, rhs, identifierMap)
					case "WAASReliable":
						__gong__assignPointer(&inst.WAASReliable, rhs, identifierMap)
					case "Landing":
						__gong__assignPointer(&inst.Landing, rhs, identifierMap)
					case "MissedInstruction":
						__gong__assignSliceOfPointers(&inst.MissedInstruction, rhs, identifierMap)
					case "FinalProfile":
						__gong__assignPointer(&inst.FinalProfile, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *aixmfeatures.InstrumentApproachProcedureType:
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
				case *aixmfeatures.IntermediateLegTimeSlicePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "IntermediateLegTimeSlice":
						__gong__assignPointer(&inst.IntermediateLegTimeSlice, rhs, identifierMap)
					}
				case *aixmfeatures.IntermediateLegTimeSliceType:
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
					case "EndConditionDesignator":
						__gong__assignPointer(&inst.EndConditionDesignator, rhs, identifierMap)
					case "LegPath":
						__gong__assignPointer(&inst.LegPath, rhs, identifierMap)
					case "LegTypeARINC":
						__gong__assignPointer(&inst.LegTypeARINC, rhs, identifierMap)
					case "Course":
						__gong__assignPointer(&inst.Course, rhs, identifierMap)
					case "CourseType":
						__gong__assignPointer(&inst.CourseType, rhs, identifierMap)
					case "CourseDirection":
						__gong__assignPointer(&inst.CourseDirection, rhs, identifierMap)
					case "TurnDirection":
						__gong__assignPointer(&inst.TurnDirection, rhs, identifierMap)
					case "SpeedLimit":
						__gong__assignPointer(&inst.SpeedLimit, rhs, identifierMap)
					case "SpeedReference":
						__gong__assignPointer(&inst.SpeedReference, rhs, identifierMap)
					case "SpeedInterpretation":
						__gong__assignPointer(&inst.SpeedInterpretation, rhs, identifierMap)
					case "BankAngle":
						__gong__assignPointer(&inst.BankAngle, rhs, identifierMap)
					case "Length":
						__gong__assignPointer(&inst.Length, rhs, identifierMap)
					case "Duration":
						__gong__assignPointer(&inst.Duration, rhs, identifierMap)
					case "ProcedureTurnRequired":
						__gong__assignPointer(&inst.ProcedureTurnRequired, rhs, identifierMap)
					case "UpperLimitAltitude":
						__gong__assignPointer(&inst.UpperLimitAltitude, rhs, identifierMap)
					case "UpperLimitReference":
						__gong__assignPointer(&inst.UpperLimitReference, rhs, identifierMap)
					case "LowerLimitAltitude":
						__gong__assignPointer(&inst.LowerLimitAltitude, rhs, identifierMap)
					case "LowerLimitReference":
						__gong__assignPointer(&inst.LowerLimitReference, rhs, identifierMap)
					case "AltitudeInterpretation":
						__gong__assignPointer(&inst.AltitudeInterpretation, rhs, identifierMap)
					case "AltitudeOverrideATC":
						__gong__assignPointer(&inst.AltitudeOverrideATC, rhs, identifierMap)
					case "AltitudeOverrideReference":
						__gong__assignPointer(&inst.AltitudeOverrideReference, rhs, identifierMap)
					case "VerticalAngle":
						__gong__assignPointer(&inst.VerticalAngle, rhs, identifierMap)
					case "StartPoint":
						__gong__assignPointer(&inst.StartPoint, rhs, identifierMap)
					case "EndPoint":
						__gong__assignPointer(&inst.EndPoint, rhs, identifierMap)
					case "Trajectory":
						__gong__assignPointer(&inst.Trajectory, rhs, identifierMap)
					case "ArcCentre":
						__gong__assignPointer(&inst.ArcCentre, rhs, identifierMap)
					case "Angle":
						__gong__assignPointer(&inst.Angle, rhs, identifierMap)
					case "Distance":
						__gong__assignPointer(&inst.Distance, rhs, identifierMap)
					case "AircraftCategory":
						__gong__assignSliceOfPointers(&inst.AircraftCategory, rhs, identifierMap)
					case "Holding":
						__gong__assignPointer(&inst.Holding, rhs, identifierMap)
					case "DesignSurface":
						__gong__assignSliceOfPointers(&inst.DesignSurface, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "Approach":
						__gong__assignPointer(&inst.Approach, rhs, identifierMap)
					case "RequiredNavigationPerformance":
						__gong__assignPointer(&inst.RequiredNavigationPerformance, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *aixmfeatures.IntermediateLegType:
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
				case *aixmfeatures.LandingTakeoffAreaCollectionPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "LandingTakeoffAreaCollection":
						__gong__assignPointer(&inst.LandingTakeoffAreaCollection, rhs, identifierMap)
					}
				case *aixmfeatures.LandingTakeoffAreaCollectionType:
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
					case "Runway":
						__gong__assignSliceOfPointers(&inst.Runway, rhs, identifierMap)
					case "TLOF":
						__gong__assignSliceOfPointers(&inst.TLOF, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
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
				case *aixmfeatures.MinimaPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "Minima":
						__gong__assignPointer(&inst.Minima, rhs, identifierMap)
					}
				case *aixmfeatures.MinimaType:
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
					case "Altitude":
						__gong__assignPointer(&inst.Altitude, rhs, identifierMap)
					case "AltitudeCode":
						__gong__assignPointer(&inst.AltitudeCode, rhs, identifierMap)
					case "AltitudeReference":
						__gong__assignPointer(&inst.AltitudeReference, rhs, identifierMap)
					case "Height":
						__gong__assignPointer(&inst.Height, rhs, identifierMap)
					case "MilitaryHeight":
						__gong__assignPointer(&inst.MilitaryHeight, rhs, identifierMap)
					case "RadioHeight":
						__gong__assignPointer(&inst.RadioHeight, rhs, identifierMap)
					case "HeightCode":
						__gong__assignPointer(&inst.HeightCode, rhs, identifierMap)
					case "HeightReference":
						__gong__assignPointer(&inst.HeightReference, rhs, identifierMap)
					case "Visibility":
						__gong__assignPointer(&inst.Visibility, rhs, identifierMap)
					case "MilitaryVisibility":
						__gong__assignPointer(&inst.MilitaryVisibility, rhs, identifierMap)
					case "MandatoryRVR":
						__gong__assignPointer(&inst.MandatoryRVR, rhs, identifierMap)
					case "RemoteAltimeterMinima":
						__gong__assignPointer(&inst.RemoteAltimeterMinima, rhs, identifierMap)
					case "AdjustmentINOP":
						__gong__assignSliceOfPointers(&inst.AdjustmentINOP, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *aixmfeatures.MissedApproachGroupPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "MissedApproachGroup":
						__gong__assignPointer(&inst.MissedApproachGroup, rhs, identifierMap)
					}
				case *aixmfeatures.MissedApproachGroupType:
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
					case "Instruction":
						__gong__assignPointer(&inst.Instruction, rhs, identifierMap)
					case "AlternateClimbInstruction":
						__gong__assignPointer(&inst.AlternateClimbInstruction, rhs, identifierMap)
					case "AlternateClimbAltitude":
						__gong__assignPointer(&inst.AlternateClimbAltitude, rhs, identifierMap)
					case "Altimeter":
						__gong__assignSliceOfPointers(&inst.Altimeter, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *aixmfeatures.MissedApproachLegTimeSlicePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "MissedApproachLegTimeSlice":
						__gong__assignPointer(&inst.MissedApproachLegTimeSlice, rhs, identifierMap)
					}
				case *aixmfeatures.MissedApproachLegTimeSliceType:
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
					case "EndConditionDesignator":
						__gong__assignPointer(&inst.EndConditionDesignator, rhs, identifierMap)
					case "LegPath":
						__gong__assignPointer(&inst.LegPath, rhs, identifierMap)
					case "LegTypeARINC":
						__gong__assignPointer(&inst.LegTypeARINC, rhs, identifierMap)
					case "Course":
						__gong__assignPointer(&inst.Course, rhs, identifierMap)
					case "CourseType":
						__gong__assignPointer(&inst.CourseType, rhs, identifierMap)
					case "CourseDirection":
						__gong__assignPointer(&inst.CourseDirection, rhs, identifierMap)
					case "TurnDirection":
						__gong__assignPointer(&inst.TurnDirection, rhs, identifierMap)
					case "SpeedLimit":
						__gong__assignPointer(&inst.SpeedLimit, rhs, identifierMap)
					case "SpeedReference":
						__gong__assignPointer(&inst.SpeedReference, rhs, identifierMap)
					case "SpeedInterpretation":
						__gong__assignPointer(&inst.SpeedInterpretation, rhs, identifierMap)
					case "BankAngle":
						__gong__assignPointer(&inst.BankAngle, rhs, identifierMap)
					case "Length":
						__gong__assignPointer(&inst.Length, rhs, identifierMap)
					case "Duration":
						__gong__assignPointer(&inst.Duration, rhs, identifierMap)
					case "ProcedureTurnRequired":
						__gong__assignPointer(&inst.ProcedureTurnRequired, rhs, identifierMap)
					case "UpperLimitAltitude":
						__gong__assignPointer(&inst.UpperLimitAltitude, rhs, identifierMap)
					case "UpperLimitReference":
						__gong__assignPointer(&inst.UpperLimitReference, rhs, identifierMap)
					case "LowerLimitAltitude":
						__gong__assignPointer(&inst.LowerLimitAltitude, rhs, identifierMap)
					case "LowerLimitReference":
						__gong__assignPointer(&inst.LowerLimitReference, rhs, identifierMap)
					case "AltitudeInterpretation":
						__gong__assignPointer(&inst.AltitudeInterpretation, rhs, identifierMap)
					case "AltitudeOverrideATC":
						__gong__assignPointer(&inst.AltitudeOverrideATC, rhs, identifierMap)
					case "AltitudeOverrideReference":
						__gong__assignPointer(&inst.AltitudeOverrideReference, rhs, identifierMap)
					case "VerticalAngle":
						__gong__assignPointer(&inst.VerticalAngle, rhs, identifierMap)
					case "StartPoint":
						__gong__assignPointer(&inst.StartPoint, rhs, identifierMap)
					case "EndPoint":
						__gong__assignPointer(&inst.EndPoint, rhs, identifierMap)
					case "Trajectory":
						__gong__assignPointer(&inst.Trajectory, rhs, identifierMap)
					case "ArcCentre":
						__gong__assignPointer(&inst.ArcCentre, rhs, identifierMap)
					case "Angle":
						__gong__assignPointer(&inst.Angle, rhs, identifierMap)
					case "Distance":
						__gong__assignPointer(&inst.Distance, rhs, identifierMap)
					case "AircraftCategory":
						__gong__assignSliceOfPointers(&inst.AircraftCategory, rhs, identifierMap)
					case "Holding":
						__gong__assignPointer(&inst.Holding, rhs, identifierMap)
					case "DesignSurface":
						__gong__assignSliceOfPointers(&inst.DesignSurface, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "Approach":
						__gong__assignPointer(&inst.Approach, rhs, identifierMap)
					case "Type_XSD":
						__gong__assignPointer(&inst.Type_XSD, rhs, identifierMap)
					case "ThresholdAfterMAPT":
						__gong__assignPointer(&inst.ThresholdAfterMAPT, rhs, identifierMap)
					case "HeightMAPT":
						__gong__assignPointer(&inst.HeightMAPT, rhs, identifierMap)
					case "RequiredNavigationPerformance":
						__gong__assignPointer(&inst.RequiredNavigationPerformance, rhs, identifierMap)
					case "Condition":
						__gong__assignSliceOfPointers(&inst.Condition, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *aixmfeatures.MissedApproachLegType:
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
				case *aixmfeatures.NavigationAreaRestrictionTimeSlicePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "NavigationAreaRestrictionTimeSlice":
						__gong__assignPointer(&inst.NavigationAreaRestrictionTimeSlice, rhs, identifierMap)
					}
				case *aixmfeatures.NavigationAreaRestrictionTimeSliceType:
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
					case "Procedure":
						__gong__assignSliceOfPointers(&inst.Procedure, rhs, identifierMap)
					case "DesignSurface":
						__gong__assignPointer(&inst.DesignSurface, rhs, identifierMap)
					case "SectorDefinition":
						__gong__assignPointer(&inst.SectorDefinition, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *aixmfeatures.NavigationAreaRestrictionType:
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
				case *aixmfeatures.NavigationAreaSectorPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "NavigationAreaSector":
						__gong__assignPointer(&inst.NavigationAreaSector, rhs, identifierMap)
					}
				case *aixmfeatures.NavigationAreaSectorType:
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
					case "SectorDefinition":
						__gong__assignPointer(&inst.SectorDefinition, rhs, identifierMap)
					case "SignificantObstacle":
						__gong__assignSliceOfPointers(&inst.SignificantObstacle, rhs, identifierMap)
					case "Extent":
						__gong__assignPointer(&inst.Extent, rhs, identifierMap)
					case "SectorCriteria":
						__gong__assignSliceOfPointers(&inst.SectorCriteria, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *aixmfeatures.NavigationAreaTimeSlicePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "NavigationAreaTimeSlice":
						__gong__assignPointer(&inst.NavigationAreaTimeSlice, rhs, identifierMap)
					}
				case *aixmfeatures.NavigationAreaTimeSliceType:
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
					case "NavigationAreaType":
						__gong__assignPointer(&inst.NavigationAreaType, rhs, identifierMap)
					case "MinimumCeiling":
						__gong__assignPointer(&inst.MinimumCeiling, rhs, identifierMap)
					case "MinimumVisibility":
						__gong__assignPointer(&inst.MinimumVisibility, rhs, identifierMap)
					case "Departure":
						__gong__assignPointer(&inst.Departure, rhs, identifierMap)
					case "Sector":
						__gong__assignSliceOfPointers(&inst.Sector, rhs, identifierMap)
					case "CentrePoint_fixDesignatedPoint":
						__gong__assignPointer(&inst.CentrePoint_fixDesignatedPoint, rhs, identifierMap)
					case "CentrePoint_navaidSystem":
						__gong__assignPointer(&inst.CentrePoint_navaidSystem, rhs, identifierMap)
					case "CentrePoint_position":
						__gong__assignPointer(&inst.CentrePoint_position, rhs, identifierMap)
					case "CentrePoint_runwayPoint":
						__gong__assignPointer(&inst.CentrePoint_runwayPoint, rhs, identifierMap)
					case "CentrePoint_aimingPoint":
						__gong__assignPointer(&inst.CentrePoint_aimingPoint, rhs, identifierMap)
					case "CentrePoint_airportReferencePoint":
						__gong__assignPointer(&inst.CentrePoint_airportReferencePoint, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *aixmfeatures.NavigationAreaType:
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
				case *aixmfeatures.ObstacleAssessmentAreaPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "ObstacleAssessmentArea":
						__gong__assignPointer(&inst.ObstacleAssessmentArea, rhs, identifierMap)
					}
				case *aixmfeatures.ObstacleAssessmentAreaType:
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
					case "SectionNumber":
						__gong__assignPointer(&inst.SectionNumber, rhs, identifierMap)
					case "Slope":
						__gong__assignPointer(&inst.Slope, rhs, identifierMap)
					case "AssessedAltitude":
						__gong__assignPointer(&inst.AssessedAltitude, rhs, identifierMap)
					case "SlopeLowerAltitude":
						__gong__assignPointer(&inst.SlopeLowerAltitude, rhs, identifierMap)
					case "GradientLowHigh":
						__gong__assignPointer(&inst.GradientLowHigh, rhs, identifierMap)
					case "SurfaceZone":
						__gong__assignPointer(&inst.SurfaceZone, rhs, identifierMap)
					case "SafetyRegulation":
						__gong__assignPointer(&inst.SafetyRegulation, rhs, identifierMap)
					case "AircraftCategory":
						__gong__assignSliceOfPointers(&inst.AircraftCategory, rhs, identifierMap)
					case "SignificantObstacle":
						__gong__assignSliceOfPointers(&inst.SignificantObstacle, rhs, identifierMap)
					case "Surface":
						__gong__assignPointer(&inst.Surface, rhs, identifierMap)
					case "StartingCurve":
						__gong__assignPointer(&inst.StartingCurve, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *aixmfeatures.ObstaclePlacementPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "ObstaclePlacement":
						__gong__assignPointer(&inst.ObstaclePlacement, rhs, identifierMap)
					}
				case *aixmfeatures.ObstaclePlacementType:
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
					case "ObstacleBearing":
						__gong__assignPointer(&inst.ObstacleBearing, rhs, identifierMap)
					case "ObstacleDistance":
						__gong__assignPointer(&inst.ObstacleDistance, rhs, identifierMap)
					case "PointType":
						__gong__assignPointer(&inst.PointType, rhs, identifierMap)
					case "ObstaclePlacement":
						__gong__assignPointer(&inst.ObstaclePlacement, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *aixmfeatures.ObstructionPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "Obstruction":
						__gong__assignPointer(&inst.Obstruction, rhs, identifierMap)
					}
				case *aixmfeatures.ObstructionType:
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
					case "RequiredClearance":
						__gong__assignPointer(&inst.RequiredClearance, rhs, identifierMap)
					case "MinimumAltitude":
						__gong__assignPointer(&inst.MinimumAltitude, rhs, identifierMap)
					case "SurfacePenetration":
						__gong__assignPointer(&inst.SurfacePenetration, rhs, identifierMap)
					case "SlopePenetration":
						__gong__assignPointer(&inst.SlopePenetration, rhs, identifierMap)
					case "Controlling":
						__gong__assignPointer(&inst.Controlling, rhs, identifierMap)
					case "CloseIn":
						__gong__assignPointer(&inst.CloseIn, rhs, identifierMap)
					case "TheVerticalStructure":
						__gong__assignPointer(&inst.TheVerticalStructure, rhs, identifierMap)
					case "Adjustment":
						__gong__assignSliceOfPointers(&inst.Adjustment, rhs, identifierMap)
					case "ObstaclePlacement":
						__gong__assignSliceOfPointers(&inst.ObstaclePlacement, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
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
				case *aixmfeatures.PointReferencePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "PointReference":
						__gong__assignPointer(&inst.PointReference, rhs, identifierMap)
					}
				case *aixmfeatures.PointReferenceType:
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
					case "Role":
						__gong__assignPointer(&inst.Role, rhs, identifierMap)
					case "PriorFixTolerance":
						__gong__assignPointer(&inst.PriorFixTolerance, rhs, identifierMap)
					case "PostFixTolerance":
						__gong__assignPointer(&inst.PostFixTolerance, rhs, identifierMap)
					case "Point":
						__gong__assignPointer(&inst.Point, rhs, identifierMap)
					case "FacilityAngle":
						__gong__assignSliceOfPointers(&inst.FacilityAngle, rhs, identifierMap)
					case "FacilityDistance":
						__gong__assignSliceOfPointers(&inst.FacilityDistance, rhs, identifierMap)
					case "FixToleranceArea":
						__gong__assignPointer(&inst.FixToleranceArea, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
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
				case *aixmfeatures.ProcedureAvailabilityPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "ProcedureAvailability":
						__gong__assignPointer(&inst.ProcedureAvailability, rhs, identifierMap)
					}
				case *aixmfeatures.ProcedureAvailabilityType:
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
					case "Status":
						__gong__assignPointer(&inst.Status, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *aixmfeatures.ProcedureDMETimeSlicePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "ProcedureDMETimeSlice":
						__gong__assignPointer(&inst.ProcedureDMETimeSlice, rhs, identifierMap)
					}
				case *aixmfeatures.ProcedureDMETimeSliceType:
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
					case "CriticalDME":
						__gong__assignPointer(&inst.CriticalDME, rhs, identifierMap)
					case "Satisfactory":
						__gong__assignPointer(&inst.Satisfactory, rhs, identifierMap)
					case "DME":
						__gong__assignPointer(&inst.DME, rhs, identifierMap)
					case "SegmentLeg":
						__gong__assignPointer(&inst.SegmentLeg, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *aixmfeatures.ProcedureDMEType:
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
				case *aixmfeatures.ProcedurePropertyType:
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
				case *aixmfeatures.ProcedureTransitionLegPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "ProcedureTransitionLeg":
						__gong__assignPointer(&inst.ProcedureTransitionLeg, rhs, identifierMap)
					}
				case *aixmfeatures.ProcedureTransitionLegType:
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
					case "SeqNumberARINC":
						__gong__assignPointer(&inst.SeqNumberARINC, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "TheSegmentLeg":
						__gong__assignPointer(&inst.TheSegmentLeg, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *aixmfeatures.ProcedureTransitionPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "ProcedureTransition":
						__gong__assignPointer(&inst.ProcedureTransition, rhs, identifierMap)
					}
				case *aixmfeatures.ProcedureTransitionType:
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
					case "TransitionId":
						__gong__assignPointer(&inst.TransitionId, rhs, identifierMap)
					case "Type_XSD":
						__gong__assignPointer(&inst.Type_XSD, rhs, identifierMap)
					case "Instruction":
						__gong__assignPointer(&inst.Instruction, rhs, identifierMap)
					case "VectorHeading":
						__gong__assignPointer(&inst.VectorHeading, rhs, identifierMap)
					case "DepartureRunwayTransition":
						__gong__assignPointer(&inst.DepartureRunwayTransition, rhs, identifierMap)
					case "Trajectory":
						__gong__assignPointer(&inst.Trajectory, rhs, identifierMap)
					case "TransitionLeg":
						__gong__assignSliceOfPointers(&inst.TransitionLeg, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *aixmfeatures.RadarSystemPropertyType:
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
				case *aixmfeatures.RadioFrequencyAreaPropertyType:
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
				case *aixmfeatures.SafeAltitudeAreaPropertyType:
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
				case *aixmfeatures.SafeAltitudeAreaSectorPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "SafeAltitudeAreaSector":
						__gong__assignPointer(&inst.SafeAltitudeAreaSector, rhs, identifierMap)
					}
				case *aixmfeatures.SafeAltitudeAreaSectorType:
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
					case "BufferWidth":
						__gong__assignPointer(&inst.BufferWidth, rhs, identifierMap)
					case "Extent":
						__gong__assignPointer(&inst.Extent, rhs, identifierMap)
					case "SignificantObstacle":
						__gong__assignSliceOfPointers(&inst.SignificantObstacle, rhs, identifierMap)
					case "SectorDefinition":
						__gong__assignPointer(&inst.SectorDefinition, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *aixmfeatures.SafeAltitudeAreaTimeSlicePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "SafeAltitudeAreaTimeSlice":
						__gong__assignPointer(&inst.SafeAltitudeAreaTimeSlice, rhs, identifierMap)
					}
				case *aixmfeatures.SafeAltitudeAreaTimeSliceType:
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
					case "SafeAreaType":
						__gong__assignPointer(&inst.SafeAreaType, rhs, identifierMap)
					case "CentrePoint_fixDesignatedPoint":
						__gong__assignPointer(&inst.CentrePoint_fixDesignatedPoint, rhs, identifierMap)
					case "CentrePoint_navaidSystem":
						__gong__assignPointer(&inst.CentrePoint_navaidSystem, rhs, identifierMap)
					case "CentrePoint_position":
						__gong__assignPointer(&inst.CentrePoint_position, rhs, identifierMap)
					case "CentrePoint_runwayPoint":
						__gong__assignPointer(&inst.CentrePoint_runwayPoint, rhs, identifierMap)
					case "CentrePoint_aimingPoint":
						__gong__assignPointer(&inst.CentrePoint_aimingPoint, rhs, identifierMap)
					case "CentrePoint_airportReferencePoint":
						__gong__assignPointer(&inst.CentrePoint_airportReferencePoint, rhs, identifierMap)
					case "Sector":
						__gong__assignSliceOfPointers(&inst.Sector, rhs, identifierMap)
					case "Location":
						__gong__assignSliceOfPointers(&inst.Location, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *aixmfeatures.SafeAltitudeAreaType:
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
				case *aixmfeatures.SectorDesignPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "SectorDesign":
						__gong__assignPointer(&inst.SectorDesign, rhs, identifierMap)
					}
				case *aixmfeatures.SectorDesignType:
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
					case "TurnDirection":
						__gong__assignPointer(&inst.TurnDirection, rhs, identifierMap)
					case "DesignGradient":
						__gong__assignPointer(&inst.DesignGradient, rhs, identifierMap)
					case "TerminationAltitude":
						__gong__assignPointer(&inst.TerminationAltitude, rhs, identifierMap)
					case "TurnPermitted":
						__gong__assignPointer(&inst.TurnPermitted, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *aixmfeatures.SegmentLegPropertyType:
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
				case *aixmfeatures.SegmentPointPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "AerialRefuellingPoint":
						__gong__assignPointer(&inst.AerialRefuellingPoint, rhs, identifierMap)
					case "EnRouteSegmentPoint":
						__gong__assignPointer(&inst.EnRouteSegmentPoint, rhs, identifierMap)
					case "TerminalSegmentPoint":
						__gong__assignPointer(&inst.TerminalSegmentPoint, rhs, identifierMap)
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
				case *aixmfeatures.StandardInstrumentArrivalPropertyType:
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
				case *aixmfeatures.StandardInstrumentArrivalTimeSlicePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "StandardInstrumentArrivalTimeSlice":
						__gong__assignPointer(&inst.StandardInstrumentArrivalTimeSlice, rhs, identifierMap)
					}
				case *aixmfeatures.StandardInstrumentArrivalTimeSliceType:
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
					case "CommunicationFailureInstruction":
						__gong__assignPointer(&inst.CommunicationFailureInstruction, rhs, identifierMap)
					case "Instruction":
						__gong__assignPointer(&inst.Instruction, rhs, identifierMap)
					case "DesignCriteria":
						__gong__assignPointer(&inst.DesignCriteria, rhs, identifierMap)
					case "CodingStandard":
						__gong__assignPointer(&inst.CodingStandard, rhs, identifierMap)
					case "FlightChecked":
						__gong__assignPointer(&inst.FlightChecked, rhs, identifierMap)
					case "RNAV":
						__gong__assignPointer(&inst.RNAV, rhs, identifierMap)
					case "Availability":
						__gong__assignSliceOfPointers(&inst.Availability, rhs, identifierMap)
					case "AirportHeliport":
						__gong__assignSliceOfPointers(&inst.AirportHeliport, rhs, identifierMap)
					case "AircraftCharacteristic":
						__gong__assignSliceOfPointers(&inst.AircraftCharacteristic, rhs, identifierMap)
					case "FlightTransition":
						__gong__assignSliceOfPointers(&inst.FlightTransition, rhs, identifierMap)
					case "GuidanceFacility_specialNavigationSystem":
						__gong__assignPointer(&inst.GuidanceFacility_specialNavigationSystem, rhs, identifierMap)
					case "GuidanceFacility_radar":
						__gong__assignPointer(&inst.GuidanceFacility_radar, rhs, identifierMap)
					case "GuidanceFacility_navaid":
						__gong__assignPointer(&inst.GuidanceFacility_navaid, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "SafeAltitude":
						__gong__assignPointer(&inst.SafeAltitude, rhs, identifierMap)
					case "Designator":
						__gong__assignPointer(&inst.Designator, rhs, identifierMap)
					case "Arrival":
						__gong__assignPointer(&inst.Arrival, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *aixmfeatures.StandardInstrumentArrivalType:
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
				case *aixmfeatures.StandardInstrumentDeparturePropertyType:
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
				case *aixmfeatures.StandardInstrumentDepartureTimeSlicePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "StandardInstrumentDepartureTimeSlice":
						__gong__assignPointer(&inst.StandardInstrumentDepartureTimeSlice, rhs, identifierMap)
					}
				case *aixmfeatures.StandardInstrumentDepartureTimeSliceType:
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
					case "CommunicationFailureInstruction":
						__gong__assignPointer(&inst.CommunicationFailureInstruction, rhs, identifierMap)
					case "Instruction":
						__gong__assignPointer(&inst.Instruction, rhs, identifierMap)
					case "DesignCriteria":
						__gong__assignPointer(&inst.DesignCriteria, rhs, identifierMap)
					case "CodingStandard":
						__gong__assignPointer(&inst.CodingStandard, rhs, identifierMap)
					case "FlightChecked":
						__gong__assignPointer(&inst.FlightChecked, rhs, identifierMap)
					case "RNAV":
						__gong__assignPointer(&inst.RNAV, rhs, identifierMap)
					case "Availability":
						__gong__assignSliceOfPointers(&inst.Availability, rhs, identifierMap)
					case "AirportHeliport":
						__gong__assignSliceOfPointers(&inst.AirportHeliport, rhs, identifierMap)
					case "AircraftCharacteristic":
						__gong__assignSliceOfPointers(&inst.AircraftCharacteristic, rhs, identifierMap)
					case "FlightTransition":
						__gong__assignSliceOfPointers(&inst.FlightTransition, rhs, identifierMap)
					case "GuidanceFacility_specialNavigationSystem":
						__gong__assignPointer(&inst.GuidanceFacility_specialNavigationSystem, rhs, identifierMap)
					case "GuidanceFacility_radar":
						__gong__assignPointer(&inst.GuidanceFacility_radar, rhs, identifierMap)
					case "GuidanceFacility_navaid":
						__gong__assignPointer(&inst.GuidanceFacility_navaid, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "SafeAltitude":
						__gong__assignPointer(&inst.SafeAltitude, rhs, identifierMap)
					case "Designator":
						__gong__assignPointer(&inst.Designator, rhs, identifierMap)
					case "ContingencyRoute":
						__gong__assignPointer(&inst.ContingencyRoute, rhs, identifierMap)
					case "Takeoff":
						__gong__assignPointer(&inst.Takeoff, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *aixmfeatures.StandardInstrumentDepartureType:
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
				case *aixmfeatures.SurfacePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "Surface":
						__gong__assignPointer(&inst.Surface, rhs, identifierMap)
					case "ElevatedSurface":
						__gong__assignPointer(&inst.ElevatedSurface, rhs, identifierMap)
					}
				case *aixmfeatures.SurfaceType:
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
					case "Patches":
						__gong__assignPointer(&inst.Patches, rhs, identifierMap)
					case "HorizontalAccuracy":
						__gong__assignPointer(&inst.HorizontalAccuracy, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					}
				case *aixmfeatures.TerminalArrivalAreaSectorPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "TerminalArrivalAreaSector":
						__gong__assignPointer(&inst.TerminalArrivalAreaSector, rhs, identifierMap)
					}
				case *aixmfeatures.TerminalArrivalAreaSectorType:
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
					case "FlyByCode":
						__gong__assignPointer(&inst.FlyByCode, rhs, identifierMap)
					case "ProcedureTurnRequired":
						__gong__assignPointer(&inst.ProcedureTurnRequired, rhs, identifierMap)
					case "AltitudeDescription":
						__gong__assignPointer(&inst.AltitudeDescription, rhs, identifierMap)
					case "SectorDefinition":
						__gong__assignPointer(&inst.SectorDefinition, rhs, identifierMap)
					case "Extent":
						__gong__assignPointer(&inst.Extent, rhs, identifierMap)
					case "SignificantObstacle":
						__gong__assignSliceOfPointers(&inst.SignificantObstacle, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *aixmfeatures.TerminalArrivalAreaTimeSlicePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "TerminalArrivalAreaTimeSlice":
						__gong__assignPointer(&inst.TerminalArrivalAreaTimeSlice, rhs, identifierMap)
					}
				case *aixmfeatures.TerminalArrivalAreaTimeSliceType:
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
					case "ArrivalAreaType":
						__gong__assignPointer(&inst.ArrivalAreaType, rhs, identifierMap)
					case "OuterBufferWidth":
						__gong__assignPointer(&inst.OuterBufferWidth, rhs, identifierMap)
					case "LateralBufferWidth":
						__gong__assignPointer(&inst.LateralBufferWidth, rhs, identifierMap)
					case "IF_fixDesignatedPoint":
						__gong__assignPointer(&inst.IF_fixDesignatedPoint, rhs, identifierMap)
					case "IF_navaidSystem":
						__gong__assignPointer(&inst.IF_navaidSystem, rhs, identifierMap)
					case "IF_position":
						__gong__assignPointer(&inst.IF_position, rhs, identifierMap)
					case "IF_runwayPoint":
						__gong__assignPointer(&inst.IF_runwayPoint, rhs, identifierMap)
					case "IF_aimingPoint":
						__gong__assignPointer(&inst.IF_aimingPoint, rhs, identifierMap)
					case "IF_airportReferencePoint":
						__gong__assignPointer(&inst.IF_airportReferencePoint, rhs, identifierMap)
					case "IAF_fixDesignatedPoint":
						__gong__assignPointer(&inst.IAF_fixDesignatedPoint, rhs, identifierMap)
					case "IAF_navaidSystem":
						__gong__assignPointer(&inst.IAF_navaidSystem, rhs, identifierMap)
					case "IAF_position":
						__gong__assignPointer(&inst.IAF_position, rhs, identifierMap)
					case "IAF_runwayPoint":
						__gong__assignPointer(&inst.IAF_runwayPoint, rhs, identifierMap)
					case "IAF_aimingPoint":
						__gong__assignPointer(&inst.IAF_aimingPoint, rhs, identifierMap)
					case "IAF_airportReferencePoint":
						__gong__assignPointer(&inst.IAF_airportReferencePoint, rhs, identifierMap)
					case "Buffer":
						__gong__assignPointer(&inst.Buffer, rhs, identifierMap)
					case "Sector":
						__gong__assignSliceOfPointers(&inst.Sector, rhs, identifierMap)
					case "ApproachRNAV":
						__gong__assignPointer(&inst.ApproachRNAV, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *aixmfeatures.TerminalArrivalAreaType:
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
				case *aixmfeatures.TerminalSegmentPointPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "TerminalSegmentPoint":
						__gong__assignPointer(&inst.TerminalSegmentPoint, rhs, identifierMap)
					}
				case *aixmfeatures.TerminalSegmentPointType:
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
					case "ReportingATC":
						__gong__assignPointer(&inst.ReportingATC, rhs, identifierMap)
					case "FlyOver":
						__gong__assignPointer(&inst.FlyOver, rhs, identifierMap)
					case "Waypoint":
						__gong__assignPointer(&inst.Waypoint, rhs, identifierMap)
					case "RadarGuidance":
						__gong__assignPointer(&inst.RadarGuidance, rhs, identifierMap)
					case "FacilityMakeup":
						__gong__assignSliceOfPointers(&inst.FacilityMakeup, rhs, identifierMap)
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
					case "ExtendedServiceVolume":
						__gong__assignPointer(&inst.ExtendedServiceVolume, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "Role":
						__gong__assignPointer(&inst.Role, rhs, identifierMap)
					case "LeadRadial":
						__gong__assignPointer(&inst.LeadRadial, rhs, identifierMap)
					case "LeadDME":
						__gong__assignPointer(&inst.LeadDME, rhs, identifierMap)
					case "IndicatorFACF":
						__gong__assignPointer(&inst.IndicatorFACF, rhs, identifierMap)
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
				case *aixmfeatures.UnplannedHoldingPropertyType:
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
				case *aixmfeatures.UnplannedHoldingTimeSlicePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "UnplannedHoldingTimeSlice":
						__gong__assignPointer(&inst.UnplannedHoldingTimeSlice, rhs, identifierMap)
					}
				case *aixmfeatures.UnplannedHoldingTimeSliceType:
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
					case "UnplannedHolding":
						__gong__assignPointer(&inst.UnplannedHolding, rhs, identifierMap)
					case "AuthorizedAltitude":
						__gong__assignPointer(&inst.AuthorizedAltitude, rhs, identifierMap)
					case "AltitudeReference":
						__gong__assignPointer(&inst.AltitudeReference, rhs, identifierMap)
					case "ControlledAirspace":
						__gong__assignPointer(&inst.ControlledAirspace, rhs, identifierMap)
					case "HoldingPoint":
						__gong__assignPointer(&inst.HoldingPoint, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *aixmfeatures.UnplannedHoldingType:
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
				case *aixmfeatures.VerticalStructurePropertyType:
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
					case "StandardInstrumentDeparture":
						__gong__assignPointer(&inst.StandardInstrumentDeparture, rhs, identifierMap)
					case "StandardInstrumentArrival":
						__gong__assignPointer(&inst.StandardInstrumentArrival, rhs, identifierMap)
					case "InstrumentApproachProcedure":
						__gong__assignPointer(&inst.InstrumentApproachProcedure, rhs, identifierMap)
					case "NavigationArea":
						__gong__assignPointer(&inst.NavigationArea, rhs, identifierMap)
					case "TerminalArrivalArea":
						__gong__assignPointer(&inst.TerminalArrivalArea, rhs, identifierMap)
					case "CirclingArea":
						__gong__assignPointer(&inst.CirclingArea, rhs, identifierMap)
					case "DepartureLeg":
						__gong__assignPointer(&inst.DepartureLeg, rhs, identifierMap)
					case "ArrivalLeg":
						__gong__assignPointer(&inst.ArrivalLeg, rhs, identifierMap)
					case "ArrivalFeederLeg":
						__gong__assignPointer(&inst.ArrivalFeederLeg, rhs, identifierMap)
					case "InitialLeg":
						__gong__assignPointer(&inst.InitialLeg, rhs, identifierMap)
					case "IntermediateLeg":
						__gong__assignPointer(&inst.IntermediateLeg, rhs, identifierMap)
					case "FinalLeg":
						__gong__assignPointer(&inst.FinalLeg, rhs, identifierMap)
					case "MissedApproachLeg":
						__gong__assignPointer(&inst.MissedApproachLeg, rhs, identifierMap)
					case "ProcedureDME":
						__gong__assignPointer(&inst.ProcedureDME, rhs, identifierMap)
					case "NavigationAreaRestriction":
						__gong__assignPointer(&inst.NavigationAreaRestriction, rhs, identifierMap)
					case "SafeAltitudeArea":
						__gong__assignPointer(&inst.SafeAltitudeArea, rhs, identifierMap)
					case "HoldingPattern":
						__gong__assignPointer(&inst.HoldingPattern, rhs, identifierMap)
					case "UnplannedHolding":
						__gong__assignPointer(&inst.UnplannedHolding, rhs, identifierMap)
					case "HoldingAssessment":
						__gong__assignPointer(&inst.HoldingAssessment, rhs, identifierMap)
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
