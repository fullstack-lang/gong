// generated code - do not edit
package aixmfeatures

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
	"github.com/fullstack-lang/gong/app/xsd/tests/aixm/airspace/go/models/aixmdatatypes"
	"github.com/fullstack-lang/gong/app/xsd/tests/aixm/airspace/go/models/aixmabstractgmlobjecttypes"
	"github.com/fullstack-lang/gong/app/xsd/tests/aixm/airspace/go/models/gml"
	"github.com/fullstack-lang/gong/app/xsd/tests/aixm/airspace/go/models/xlink"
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

// ParseAstOwnDirectory parses only this stage's own file (stage_aixmfeatures.go) inside dirPath
func (stage *Stage) ParseAstOwnDirectory(dirPath string, preserveOrder bool) error {
	stageFilePath := filepath.Join(dirPath, "stage_aixmfeatures.go")
	if _, err := os.Stat(stageFilePath); os.IsNotExist(err) {
		return nil
	}
	inFile, fset, err := gong_runtime.ParseAstFile(stageFilePath)
	if err != nil {
		return err
	}
	return stage.ParseAstFileFromAst(inFile, fset, preserveOrder)
}

// ParseAstOwnDirectoryFiles parses only this stage's own file (stage_aixmfeatures.go) from an in-memory directory map
func (stage *Stage) ParseAstOwnDirectoryFiles(files map[string][]byte, preserveOrder bool) error {
	raw, ok := files["stage_aixmfeatures.go"]
	if !ok {
		return nil
	}
	fset := token.NewFileSet()
	inFile, err := parser.ParseFile(fset, "stage_aixmfeatures.go", raw, parser.ParseComments)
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
		for _, inst := range tmpStage.GmlStage.GetInstancesByOrder[*gml.LinearRingType]() {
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
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeAirspaceActivityType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeAirspaceAggregationType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeAirspaceClassificationType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeAirspaceDependencyType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeAirspaceDesignatorType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeAirspaceType]() {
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
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeAuthorityType]() {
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
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeDayType]() {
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
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeGeoBorderType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeMilitaryOperationsType]() {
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
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeRVSMType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeStatusAirspaceType]() {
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
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.TimeType]() {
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
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.ValFLType]() {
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
	if tmpStage != nil && stage != nil {
		for _, inst := range tmpStage.GetInstancesByOrder[*A_extension]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*A_extension_1]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*A_extension_10]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*A_extension_11]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*A_extension_12]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*A_extension_13]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*A_extension_14]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*A_extension_2]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*A_extension_3]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*A_extension_4]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*A_extension_5]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*A_extension_6]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*A_extension_7]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*A_extension_8]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*A_extension_9]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*AbstractPropertiesWithScheduleType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*AircraftCharacteristicPropertyType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*AircraftCharacteristicType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*AirspaceActivationPropertyType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*AirspaceActivationType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*AirspaceGeometryComponentPropertyType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*AirspaceGeometryComponentType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*AirspaceLayerClassPropertyType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*AirspaceLayerClassType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*AirspaceLayerPropertyType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*AirspaceLayerType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*AirspacePropertyType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*AirspaceTimeSlicePropertyType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*AirspaceTimeSliceType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*AirspaceType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*AirspaceVolumeDependencyPropertyType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*AirspaceVolumeDependencyType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*AirspaceVolumePropertyType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*AirspaceVolumeType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*AuthorityForAirspaceTimeSlicePropertyType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*AuthorityForAirspaceTimeSliceType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*AuthorityForAirspaceType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*CurvePropertyType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*CurveType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*ElevatedCurveType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*ElevatedSurfaceType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*GeoBorderTimeSlicePropertyType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*GeoBorderTimeSliceType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*GeoBorderType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*LinguisticNotePropertyType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*LinguisticNoteType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*NotePropertyType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*NoteType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*OrganisationAuthorityPropertyType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*RoutePropertyType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*StandardLevelColumnPropertyType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*SurfacePropertyType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*SurfaceType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*TimesheetPropertyType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*TimesheetType]() {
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
		"github.com/fullstack-lang/gong/app/xsd/tests/aixm/airspace/go/models/xlink": true,
		"github.com/fullstack-lang/gong/app/xsd/tests/aixm/airspace/go/models/gml": true,
		"github.com/fullstack-lang/gong/app/xsd/tests/aixm/airspace/go/models/aixmabstractgmlobjecttypes": true,
		"github.com/fullstack-lang/gong/app/xsd/tests/aixm/airspace/go/models/aixmdatatypes": true,
		"github.com/fullstack-lang/gong/app/xsd/tests/aixm/airspace/go/models/aixmfeatures": true,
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
		case "github.com/fullstack-lang/gong/app/xsd/tests/aixm/airspace/go/models/xlink":
			aliasToCanonical[alias] = "xlink"
		case "github.com/fullstack-lang/gong/app/xsd/tests/aixm/airspace/go/models/gml":
			aliasToCanonical[alias] = "gml"
		case "github.com/fullstack-lang/gong/app/xsd/tests/aixm/airspace/go/models/aixmabstractgmlobjecttypes":
			aliasToCanonical[alias] = "aixmabstractgmlobjecttypes"
		case "github.com/fullstack-lang/gong/app/xsd/tests/aixm/airspace/go/models/aixmdatatypes":
			aliasToCanonical[alias] = "aixmdatatypes"
		case "github.com/fullstack-lang/gong/app/xsd/tests/aixm/airspace/go/models/aixmfeatures":
			aliasToCanonical[alias] = "aixmfeatures"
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
	if stage != nil {
		for _, instance := range stage.GetInstances() {
			identifierMap[instance.GongGetIdentifier(stage)] = instance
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
		} else if pkgAlias == "" || pkgAlias == "aixmfeatures" || pkgAlias == "aixmfeatures" || len(inFile.Imports) == 0 {
			pkgAlias = "aixmfeatures"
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
			case "LinearRingType":
				if ev.IsTombstone {
					if stage.GmlStage != nil {
						stage.GmlStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.GmlStage.LinearRingTypeOrder {
							stage.GmlStage.LinearRingTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(gml.LinearRingType)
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
			case "CodeAirspaceActivityType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeAirspaceActivityTypeOrder {
							stage.AixmdatatypesStage.CodeAirspaceActivityTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeAirspaceActivityType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeAirspaceAggregationType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeAirspaceAggregationTypeOrder {
							stage.AixmdatatypesStage.CodeAirspaceAggregationTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeAirspaceAggregationType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeAirspaceClassificationType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeAirspaceClassificationTypeOrder {
							stage.AixmdatatypesStage.CodeAirspaceClassificationTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeAirspaceClassificationType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeAirspaceDependencyType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeAirspaceDependencyTypeOrder {
							stage.AixmdatatypesStage.CodeAirspaceDependencyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeAirspaceDependencyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeAirspaceDesignatorType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeAirspaceDesignatorTypeOrder {
							stage.AixmdatatypesStage.CodeAirspaceDesignatorTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeAirspaceDesignatorType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeAirspaceType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeAirspaceTypeOrder {
							stage.AixmdatatypesStage.CodeAirspaceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeAirspaceType)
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
			case "CodeAuthorityType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeAuthorityTypeOrder {
							stage.AixmdatatypesStage.CodeAuthorityTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeAuthorityType)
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
			case "CodeGeoBorderType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeGeoBorderTypeOrder {
							stage.AixmdatatypesStage.CodeGeoBorderTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeGeoBorderType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeMilitaryOperationsType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeMilitaryOperationsTypeOrder {
							stage.AixmdatatypesStage.CodeMilitaryOperationsTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeMilitaryOperationsType)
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
			case "CodeStatusAirspaceType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeStatusAirspaceTypeOrder {
							stage.AixmdatatypesStage.CodeStatusAirspaceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeStatusAirspaceType)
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
			case "ValFLType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.ValFLTypeOrder {
							stage.AixmdatatypesStage.ValFLTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.ValFLType)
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
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.A_extensionOrder {
							stage.A_extensionOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(A_extension)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "A_extension_1":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.A_extension_1Order {
							stage.A_extension_1Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(A_extension_1)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "A_extension_10":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.A_extension_10Order {
							stage.A_extension_10Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(A_extension_10)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "A_extension_11":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.A_extension_11Order {
							stage.A_extension_11Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(A_extension_11)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "A_extension_12":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.A_extension_12Order {
							stage.A_extension_12Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(A_extension_12)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "A_extension_13":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.A_extension_13Order {
							stage.A_extension_13Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(A_extension_13)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "A_extension_14":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.A_extension_14Order {
							stage.A_extension_14Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(A_extension_14)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "A_extension_2":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.A_extension_2Order {
							stage.A_extension_2Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(A_extension_2)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "A_extension_3":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.A_extension_3Order {
							stage.A_extension_3Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(A_extension_3)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "A_extension_4":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.A_extension_4Order {
							stage.A_extension_4Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(A_extension_4)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "A_extension_5":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.A_extension_5Order {
							stage.A_extension_5Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(A_extension_5)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "A_extension_6":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.A_extension_6Order {
							stage.A_extension_6Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(A_extension_6)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "A_extension_7":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.A_extension_7Order {
							stage.A_extension_7Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(A_extension_7)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "A_extension_8":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.A_extension_8Order {
							stage.A_extension_8Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(A_extension_8)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "A_extension_9":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.A_extension_9Order {
							stage.A_extension_9Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(A_extension_9)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AbstractPropertiesWithScheduleType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AbstractPropertiesWithScheduleTypeOrder {
							stage.AbstractPropertiesWithScheduleTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(AbstractPropertiesWithScheduleType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AircraftCharacteristicPropertyType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AircraftCharacteristicPropertyTypeOrder {
							stage.AircraftCharacteristicPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(AircraftCharacteristicPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AircraftCharacteristicType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AircraftCharacteristicTypeOrder {
							stage.AircraftCharacteristicTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(AircraftCharacteristicType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AirspaceActivationPropertyType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AirspaceActivationPropertyTypeOrder {
							stage.AirspaceActivationPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(AirspaceActivationPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AirspaceActivationType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AirspaceActivationTypeOrder {
							stage.AirspaceActivationTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(AirspaceActivationType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AirspaceGeometryComponentPropertyType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AirspaceGeometryComponentPropertyTypeOrder {
							stage.AirspaceGeometryComponentPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(AirspaceGeometryComponentPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AirspaceGeometryComponentType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AirspaceGeometryComponentTypeOrder {
							stage.AirspaceGeometryComponentTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(AirspaceGeometryComponentType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AirspaceLayerClassPropertyType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AirspaceLayerClassPropertyTypeOrder {
							stage.AirspaceLayerClassPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(AirspaceLayerClassPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AirspaceLayerClassType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AirspaceLayerClassTypeOrder {
							stage.AirspaceLayerClassTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(AirspaceLayerClassType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AirspaceLayerPropertyType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AirspaceLayerPropertyTypeOrder {
							stage.AirspaceLayerPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(AirspaceLayerPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AirspaceLayerType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AirspaceLayerTypeOrder {
							stage.AirspaceLayerTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(AirspaceLayerType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AirspacePropertyType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AirspacePropertyTypeOrder {
							stage.AirspacePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(AirspacePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AirspaceTimeSlicePropertyType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AirspaceTimeSlicePropertyTypeOrder {
							stage.AirspaceTimeSlicePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(AirspaceTimeSlicePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AirspaceTimeSliceType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AirspaceTimeSliceTypeOrder {
							stage.AirspaceTimeSliceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(AirspaceTimeSliceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AirspaceType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AirspaceTypeOrder {
							stage.AirspaceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(AirspaceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AirspaceVolumeDependencyPropertyType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AirspaceVolumeDependencyPropertyTypeOrder {
							stage.AirspaceVolumeDependencyPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(AirspaceVolumeDependencyPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AirspaceVolumeDependencyType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AirspaceVolumeDependencyTypeOrder {
							stage.AirspaceVolumeDependencyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(AirspaceVolumeDependencyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AirspaceVolumePropertyType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AirspaceVolumePropertyTypeOrder {
							stage.AirspaceVolumePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(AirspaceVolumePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AirspaceVolumeType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AirspaceVolumeTypeOrder {
							stage.AirspaceVolumeTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(AirspaceVolumeType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AuthorityForAirspaceTimeSlicePropertyType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AuthorityForAirspaceTimeSlicePropertyTypeOrder {
							stage.AuthorityForAirspaceTimeSlicePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(AuthorityForAirspaceTimeSlicePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AuthorityForAirspaceTimeSliceType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AuthorityForAirspaceTimeSliceTypeOrder {
							stage.AuthorityForAirspaceTimeSliceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(AuthorityForAirspaceTimeSliceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AuthorityForAirspaceType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AuthorityForAirspaceTypeOrder {
							stage.AuthorityForAirspaceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(AuthorityForAirspaceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CurvePropertyType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.CurvePropertyTypeOrder {
							stage.CurvePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(CurvePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CurveType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.CurveTypeOrder {
							stage.CurveTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(CurveType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ElevatedCurveType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.ElevatedCurveTypeOrder {
							stage.ElevatedCurveTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(ElevatedCurveType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ElevatedSurfaceType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.ElevatedSurfaceTypeOrder {
							stage.ElevatedSurfaceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(ElevatedSurfaceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "GeoBorderTimeSlicePropertyType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.GeoBorderTimeSlicePropertyTypeOrder {
							stage.GeoBorderTimeSlicePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(GeoBorderTimeSlicePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "GeoBorderTimeSliceType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.GeoBorderTimeSliceTypeOrder {
							stage.GeoBorderTimeSliceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(GeoBorderTimeSliceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "GeoBorderType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.GeoBorderTypeOrder {
							stage.GeoBorderTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(GeoBorderType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "LinguisticNotePropertyType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.LinguisticNotePropertyTypeOrder {
							stage.LinguisticNotePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(LinguisticNotePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "LinguisticNoteType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.LinguisticNoteTypeOrder {
							stage.LinguisticNoteTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(LinguisticNoteType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "NotePropertyType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.NotePropertyTypeOrder {
							stage.NotePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(NotePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "NoteType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.NoteTypeOrder {
							stage.NoteTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(NoteType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "OrganisationAuthorityPropertyType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.OrganisationAuthorityPropertyTypeOrder {
							stage.OrganisationAuthorityPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(OrganisationAuthorityPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "RoutePropertyType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.RoutePropertyTypeOrder {
							stage.RoutePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(RoutePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "StandardLevelColumnPropertyType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.StandardLevelColumnPropertyTypeOrder {
							stage.StandardLevelColumnPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(StandardLevelColumnPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "SurfacePropertyType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.SurfacePropertyTypeOrder {
							stage.SurfacePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(SurfacePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "SurfaceType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.SurfaceTypeOrder {
							stage.SurfaceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(SurfaceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "TimesheetPropertyType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.TimesheetPropertyTypeOrder {
							stage.TimesheetPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(TimesheetPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "TimesheetType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.TimesheetTypeOrder {
							stage.TimesheetTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(TimesheetType)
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
		case *gml.LinearRingType:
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
		case *aixmdatatypes.CodeAirspaceActivityType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeAirspaceAggregationType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeAirspaceClassificationType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeAirspaceDependencyType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeAirspaceDesignatorType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeAirspaceType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeAltitudeUseType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeAuthorityType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeCommunicationModeType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeDayType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeEquipmentAntiCollisionType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeGeoBorderType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeMilitaryOperationsType:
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
		case *aixmdatatypes.CodeRVSMType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeStatusAirspaceType:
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
		case *aixmdatatypes.TimeType:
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
		case *aixmdatatypes.ValFLType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.ValSpeedType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.ValWeightType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *A_extension:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *A_extension_1:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *A_extension_10:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *A_extension_11:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *A_extension_12:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *A_extension_13:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *A_extension_14:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *A_extension_2:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *A_extension_3:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *A_extension_4:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *A_extension_5:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *A_extension_6:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *A_extension_7:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *A_extension_8:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *A_extension_9:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *AbstractPropertiesWithScheduleType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *AircraftCharacteristicPropertyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *AircraftCharacteristicType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *AirspaceActivationPropertyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *AirspaceActivationType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *AirspaceGeometryComponentPropertyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *AirspaceGeometryComponentType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *AirspaceLayerClassPropertyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *AirspaceLayerClassType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *AirspaceLayerPropertyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *AirspaceLayerType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *AirspacePropertyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *AirspaceTimeSlicePropertyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *AirspaceTimeSliceType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *AirspaceType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *AirspaceVolumeDependencyPropertyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *AirspaceVolumeDependencyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *AirspaceVolumePropertyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *AirspaceVolumeType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *AuthorityForAirspaceTimeSlicePropertyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *AuthorityForAirspaceTimeSliceType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *AuthorityForAirspaceType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *CurvePropertyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *CurveType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *ElevatedCurveType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *ElevatedSurfaceType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *GeoBorderTimeSlicePropertyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *GeoBorderTimeSliceType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *GeoBorderType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *LinguisticNotePropertyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *LinguisticNoteType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *NotePropertyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *NoteType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *OrganisationAuthorityPropertyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *RoutePropertyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *StandardLevelColumnPropertyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *SurfacePropertyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *SurfaceType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *TimesheetPropertyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *TimesheetType:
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
					} else if pkgAlias == "" || pkgAlias == "aixmfeatures" || pkgAlias == "aixmfeatures" || len(inFile.Imports) == 0 {
						pkgAlias = "aixmfeatures"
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
				case "LinearRingType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(gml.LinearRingType), stage.GmlStage, ident.Name, instanceName, preserveOrder)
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
				case "CodeAirspaceActivityType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeAirspaceActivityType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeAirspaceAggregationType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeAirspaceAggregationType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeAirspaceClassificationType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeAirspaceClassificationType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeAirspaceDependencyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeAirspaceDependencyType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeAirspaceDesignatorType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeAirspaceDesignatorType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeAirspaceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeAirspaceType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeAltitudeUseType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeAltitudeUseType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeAuthorityType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeAuthorityType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeCommunicationModeType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeCommunicationModeType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeDayType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeDayType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeEquipmentAntiCollisionType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeEquipmentAntiCollisionType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeGeoBorderType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeGeoBorderType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeMilitaryOperationsType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeMilitaryOperationsType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeNavigationEquipmentType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeNavigationEquipmentType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeNavigationSpecificationType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeNavigationSpecificationType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeNotePurposeType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeNotePurposeType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeRVSMType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeRVSMType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeStatusAirspaceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeStatusAirspaceType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeTimeEventCombinationType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeTimeEventCombinationType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeTimeEventType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeTimeEventType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeTimeReferenceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeTimeReferenceType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeTransponderType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeTransponderType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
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
				case "TextNameType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.TextNameType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "TextNoteType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.TextNoteType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "TextPropertyNameType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.TextPropertyNameType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "TimeType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.TimeType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "ValDistanceSignedType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.ValDistanceSignedType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "ValDistanceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.ValDistanceType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "ValDistanceVerticalType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.ValDistanceVerticalType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "ValDurationType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.ValDurationType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "ValFLType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.ValFLType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "ValSpeedType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.ValSpeedType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "ValWeightType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.ValWeightType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				}
			case "aixmfeatures":
				switch typeName {
				case "A_extension":
					identifierMap[ident.Name] = __gong__stageSetInit(new(A_extension), stage, ident.Name, instanceName, preserveOrder)
				case "A_extension_1":
					identifierMap[ident.Name] = __gong__stageSetInit(new(A_extension_1), stage, ident.Name, instanceName, preserveOrder)
				case "A_extension_10":
					identifierMap[ident.Name] = __gong__stageSetInit(new(A_extension_10), stage, ident.Name, instanceName, preserveOrder)
				case "A_extension_11":
					identifierMap[ident.Name] = __gong__stageSetInit(new(A_extension_11), stage, ident.Name, instanceName, preserveOrder)
				case "A_extension_12":
					identifierMap[ident.Name] = __gong__stageSetInit(new(A_extension_12), stage, ident.Name, instanceName, preserveOrder)
				case "A_extension_13":
					identifierMap[ident.Name] = __gong__stageSetInit(new(A_extension_13), stage, ident.Name, instanceName, preserveOrder)
				case "A_extension_14":
					identifierMap[ident.Name] = __gong__stageSetInit(new(A_extension_14), stage, ident.Name, instanceName, preserveOrder)
				case "A_extension_2":
					identifierMap[ident.Name] = __gong__stageSetInit(new(A_extension_2), stage, ident.Name, instanceName, preserveOrder)
				case "A_extension_3":
					identifierMap[ident.Name] = __gong__stageSetInit(new(A_extension_3), stage, ident.Name, instanceName, preserveOrder)
				case "A_extension_4":
					identifierMap[ident.Name] = __gong__stageSetInit(new(A_extension_4), stage, ident.Name, instanceName, preserveOrder)
				case "A_extension_5":
					identifierMap[ident.Name] = __gong__stageSetInit(new(A_extension_5), stage, ident.Name, instanceName, preserveOrder)
				case "A_extension_6":
					identifierMap[ident.Name] = __gong__stageSetInit(new(A_extension_6), stage, ident.Name, instanceName, preserveOrder)
				case "A_extension_7":
					identifierMap[ident.Name] = __gong__stageSetInit(new(A_extension_7), stage, ident.Name, instanceName, preserveOrder)
				case "A_extension_8":
					identifierMap[ident.Name] = __gong__stageSetInit(new(A_extension_8), stage, ident.Name, instanceName, preserveOrder)
				case "A_extension_9":
					identifierMap[ident.Name] = __gong__stageSetInit(new(A_extension_9), stage, ident.Name, instanceName, preserveOrder)
				case "AbstractPropertiesWithScheduleType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(AbstractPropertiesWithScheduleType), stage, ident.Name, instanceName, preserveOrder)
				case "AircraftCharacteristicPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(AircraftCharacteristicPropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "AircraftCharacteristicType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(AircraftCharacteristicType), stage, ident.Name, instanceName, preserveOrder)
				case "AirspaceActivationPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(AirspaceActivationPropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "AirspaceActivationType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(AirspaceActivationType), stage, ident.Name, instanceName, preserveOrder)
				case "AirspaceGeometryComponentPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(AirspaceGeometryComponentPropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "AirspaceGeometryComponentType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(AirspaceGeometryComponentType), stage, ident.Name, instanceName, preserveOrder)
				case "AirspaceLayerClassPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(AirspaceLayerClassPropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "AirspaceLayerClassType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(AirspaceLayerClassType), stage, ident.Name, instanceName, preserveOrder)
				case "AirspaceLayerPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(AirspaceLayerPropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "AirspaceLayerType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(AirspaceLayerType), stage, ident.Name, instanceName, preserveOrder)
				case "AirspacePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(AirspacePropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "AirspaceTimeSlicePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(AirspaceTimeSlicePropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "AirspaceTimeSliceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(AirspaceTimeSliceType), stage, ident.Name, instanceName, preserveOrder)
				case "AirspaceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(AirspaceType), stage, ident.Name, instanceName, preserveOrder)
				case "AirspaceVolumeDependencyPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(AirspaceVolumeDependencyPropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "AirspaceVolumeDependencyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(AirspaceVolumeDependencyType), stage, ident.Name, instanceName, preserveOrder)
				case "AirspaceVolumePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(AirspaceVolumePropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "AirspaceVolumeType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(AirspaceVolumeType), stage, ident.Name, instanceName, preserveOrder)
				case "AuthorityForAirspaceTimeSlicePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(AuthorityForAirspaceTimeSlicePropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "AuthorityForAirspaceTimeSliceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(AuthorityForAirspaceTimeSliceType), stage, ident.Name, instanceName, preserveOrder)
				case "AuthorityForAirspaceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(AuthorityForAirspaceType), stage, ident.Name, instanceName, preserveOrder)
				case "CurvePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(CurvePropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "CurveType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(CurveType), stage, ident.Name, instanceName, preserveOrder)
				case "ElevatedCurveType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(ElevatedCurveType), stage, ident.Name, instanceName, preserveOrder)
				case "ElevatedSurfaceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(ElevatedSurfaceType), stage, ident.Name, instanceName, preserveOrder)
				case "GeoBorderTimeSlicePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(GeoBorderTimeSlicePropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "GeoBorderTimeSliceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(GeoBorderTimeSliceType), stage, ident.Name, instanceName, preserveOrder)
				case "GeoBorderType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(GeoBorderType), stage, ident.Name, instanceName, preserveOrder)
				case "LinguisticNotePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(LinguisticNotePropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "LinguisticNoteType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(LinguisticNoteType), stage, ident.Name, instanceName, preserveOrder)
				case "NotePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(NotePropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "NoteType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(NoteType), stage, ident.Name, instanceName, preserveOrder)
				case "OrganisationAuthorityPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(OrganisationAuthorityPropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "RoutePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(RoutePropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "StandardLevelColumnPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(StandardLevelColumnPropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "SurfacePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(SurfacePropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "SurfaceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(SurfaceType), stage, ident.Name, instanceName, preserveOrder)
				case "TimesheetPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(TimesheetPropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "TimesheetType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(TimesheetType), stage, ident.Name, instanceName, preserveOrder)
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
					case "LinearRing":
						__gong__assignPointer(&inst.LinearRing, rhs, identifierMap)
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
						__gong__assignSliceOfPointers(&inst.Pos, rhs, identifierMap)
					case "PointProperty":
						__gong__assignSliceOfPointers(&inst.PointProperty, rhs, identifierMap)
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
						__gong__assignSliceOfPointers(&inst.Pos, rhs, identifierMap)
					case "PointProperty":
						__gong__assignSliceOfPointers(&inst.PointProperty, rhs, identifierMap)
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
				case *gml.LinearRingType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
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
				case *aixmdatatypes.CodeAirspaceActivityType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeAirspaceAggregationType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeAirspaceClassificationType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeAirspaceDependencyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeAirspaceDesignatorType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeAirspaceType:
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
				case *aixmdatatypes.CodeAuthorityType:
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
				case *aixmdatatypes.CodeDayType:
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
				case *aixmdatatypes.CodeGeoBorderType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeMilitaryOperationsType:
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
				case *aixmdatatypes.CodeRVSMType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeStatusAirspaceType:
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
				case *aixmdatatypes.TimeType:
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
				case *aixmdatatypes.ValFLType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Uom":
						inst.Uom = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractInt(rhs)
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
				case *A_extension:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractAirspaceExtension":
						__gong__assignSliceOfPointers(&inst.AbstractAirspaceExtension, rhs, identifierMap)
					}
				case *A_extension_1:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractPropertiesWithScheduleExtension":
						__gong__assignSliceOfPointers(&inst.AbstractPropertiesWithScheduleExtension, rhs, identifierMap)
					case "AbstractAirspaceActivationExtension":
						__gong__assignSliceOfPointers(&inst.AbstractAirspaceActivationExtension, rhs, identifierMap)
					}
				case *A_extension_10:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractLinguisticNoteExtension":
						__gong__assignSliceOfPointers(&inst.AbstractLinguisticNoteExtension, rhs, identifierMap)
					}
				case *A_extension_11:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractNoteExtension":
						__gong__assignSliceOfPointers(&inst.AbstractNoteExtension, rhs, identifierMap)
					}
				case *A_extension_12:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractAircraftCharacteristicExtension":
						__gong__assignSliceOfPointers(&inst.AbstractAircraftCharacteristicExtension, rhs, identifierMap)
					}
				case *A_extension_13:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractAirspaceLayerExtension":
						__gong__assignSliceOfPointers(&inst.AbstractAirspaceLayerExtension, rhs, identifierMap)
					}
				case *A_extension_14:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractTimesheetExtension":
						__gong__assignSliceOfPointers(&inst.AbstractTimesheetExtension, rhs, identifierMap)
					}
				case *A_extension_2:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractAirspaceGeometryComponentExtension":
						__gong__assignSliceOfPointers(&inst.AbstractAirspaceGeometryComponentExtension, rhs, identifierMap)
					}
				case *A_extension_3:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractPropertiesWithScheduleExtension":
						__gong__assignSliceOfPointers(&inst.AbstractPropertiesWithScheduleExtension, rhs, identifierMap)
					case "AbstractAirspaceLayerClassExtension":
						__gong__assignSliceOfPointers(&inst.AbstractAirspaceLayerClassExtension, rhs, identifierMap)
					}
				case *A_extension_4:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractAirspaceVolumeExtension":
						__gong__assignSliceOfPointers(&inst.AbstractAirspaceVolumeExtension, rhs, identifierMap)
					}
				case *A_extension_5:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractAirspaceVolumeDependencyExtension":
						__gong__assignSliceOfPointers(&inst.AbstractAirspaceVolumeDependencyExtension, rhs, identifierMap)
					}
				case *A_extension_6:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractAuthorityForAirspaceExtension":
						__gong__assignSliceOfPointers(&inst.AbstractAuthorityForAirspaceExtension, rhs, identifierMap)
					}
				case *A_extension_7:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractGeoBorderExtension":
						__gong__assignSliceOfPointers(&inst.AbstractGeoBorderExtension, rhs, identifierMap)
					}
				case *A_extension_8:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractElevatedCurveExtension":
						__gong__assignSliceOfPointers(&inst.AbstractElevatedCurveExtension, rhs, identifierMap)
					}
				case *A_extension_9:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractElevatedSurfaceExtension":
						__gong__assignSliceOfPointers(&inst.AbstractElevatedSurfaceExtension, rhs, identifierMap)
					}
				case *AbstractPropertiesWithScheduleType:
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
				case *AircraftCharacteristicPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "AircraftCharacteristic":
						__gong__assignPointer(&inst.AircraftCharacteristic, rhs, identifierMap)
					}
				case *AircraftCharacteristicType:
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
				case *AirspaceActivationPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "AirspaceActivation":
						__gong__assignPointer(&inst.AirspaceActivation, rhs, identifierMap)
					}
				case *AirspaceActivationType:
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
					case "Activity":
						__gong__assignPointer(&inst.Activity, rhs, identifierMap)
					case "Status":
						__gong__assignPointer(&inst.Status, rhs, identifierMap)
					case "Levels":
						__gong__assignSliceOfPointers(&inst.Levels, rhs, identifierMap)
					case "User":
						__gong__assignSliceOfPointers(&inst.User, rhs, identifierMap)
					case "Aircraft":
						__gong__assignSliceOfPointers(&inst.Aircraft, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *AirspaceGeometryComponentPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "AirspaceGeometryComponent":
						__gong__assignPointer(&inst.AirspaceGeometryComponent, rhs, identifierMap)
					}
				case *AirspaceGeometryComponentType:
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
					case "Operation":
						__gong__assignPointer(&inst.Operation, rhs, identifierMap)
					case "OperationSequence":
						__gong__assignPointer(&inst.OperationSequence, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "TheAirspaceVolume":
						__gong__assignPointer(&inst.TheAirspaceVolume, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *AirspaceLayerClassPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "AirspaceLayerClass":
						__gong__assignPointer(&inst.AirspaceLayerClass, rhs, identifierMap)
					}
				case *AirspaceLayerClassType:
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
					case "Classification":
						__gong__assignPointer(&inst.Classification, rhs, identifierMap)
					case "AssociatedLevels":
						__gong__assignSliceOfPointers(&inst.AssociatedLevels, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *AirspaceLayerPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "AirspaceLayer":
						__gong__assignPointer(&inst.AirspaceLayer, rhs, identifierMap)
					}
				case *AirspaceLayerType:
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
					case "DiscreteLevelSeries":
						__gong__assignPointer(&inst.DiscreteLevelSeries, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *AirspacePropertyType:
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
				case *AirspaceTimeSlicePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AirspaceTimeSlice":
						__gong__assignPointer(&inst.AirspaceTimeSlice, rhs, identifierMap)
					}
				case *AirspaceTimeSliceType:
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
					case "LocalType":
						__gong__assignPointer(&inst.LocalType, rhs, identifierMap)
					case "DesignatorICAO":
						__gong__assignPointer(&inst.DesignatorICAO, rhs, identifierMap)
					case "ControlType":
						__gong__assignPointer(&inst.ControlType, rhs, identifierMap)
					case "UpperLowerSeparation":
						__gong__assignPointer(&inst.UpperLowerSeparation, rhs, identifierMap)
					case "Class":
						__gong__assignSliceOfPointers(&inst.Class, rhs, identifierMap)
					case "ProtectedRoute":
						__gong__assignPointer(&inst.ProtectedRoute, rhs, identifierMap)
					case "GeometryComponent":
						__gong__assignSliceOfPointers(&inst.GeometryComponent, rhs, identifierMap)
					case "Activation":
						__gong__assignSliceOfPointers(&inst.Activation, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *AirspaceType:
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
				case *AirspaceVolumeDependencyPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "AirspaceVolumeDependency":
						__gong__assignPointer(&inst.AirspaceVolumeDependency, rhs, identifierMap)
					}
				case *AirspaceVolumeDependencyType:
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
					case "Dependency":
						__gong__assignPointer(&inst.Dependency, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "TheAirspace":
						__gong__assignPointer(&inst.TheAirspace, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *AirspaceVolumePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "AirspaceVolume":
						__gong__assignPointer(&inst.AirspaceVolume, rhs, identifierMap)
					}
				case *AirspaceVolumeType:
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
					case "UpperLimit":
						__gong__assignPointer(&inst.UpperLimit, rhs, identifierMap)
					case "UpperLimitReference":
						__gong__assignPointer(&inst.UpperLimitReference, rhs, identifierMap)
					case "MaximumLimit":
						__gong__assignPointer(&inst.MaximumLimit, rhs, identifierMap)
					case "MaximumLimitReference":
						__gong__assignPointer(&inst.MaximumLimitReference, rhs, identifierMap)
					case "LowerLimit":
						__gong__assignPointer(&inst.LowerLimit, rhs, identifierMap)
					case "LowerLimitReference":
						__gong__assignPointer(&inst.LowerLimitReference, rhs, identifierMap)
					case "MinimumLimit":
						__gong__assignPointer(&inst.MinimumLimit, rhs, identifierMap)
					case "MinimumLimitReference":
						__gong__assignPointer(&inst.MinimumLimitReference, rhs, identifierMap)
					case "Width":
						__gong__assignPointer(&inst.Width, rhs, identifierMap)
					case "HorizontalProjection":
						__gong__assignPointer(&inst.HorizontalProjection, rhs, identifierMap)
					case "Centreline":
						__gong__assignPointer(&inst.Centreline, rhs, identifierMap)
					case "ContributorAirspace":
						__gong__assignPointer(&inst.ContributorAirspace, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *AuthorityForAirspaceTimeSlicePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AuthorityForAirspaceTimeSlice":
						__gong__assignPointer(&inst.AuthorityForAirspaceTimeSlice, rhs, identifierMap)
					}
				case *AuthorityForAirspaceTimeSliceType:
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
					case "ResponsibleOrganisation":
						__gong__assignPointer(&inst.ResponsibleOrganisation, rhs, identifierMap)
					case "AssignedAirspace":
						__gong__assignPointer(&inst.AssignedAirspace, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *AuthorityForAirspaceType:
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
				case *CurvePropertyType:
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
				case *CurveType:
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
				case *ElevatedCurveType:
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
				case *ElevatedSurfaceType:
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
				case *GeoBorderTimeSlicePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "GeoBorderTimeSlice":
						__gong__assignPointer(&inst.GeoBorderTimeSlice, rhs, identifierMap)
					}
				case *GeoBorderTimeSliceType:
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
					case "Border":
						__gong__assignPointer(&inst.Border, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *GeoBorderType:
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
				case *LinguisticNotePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "LinguisticNote":
						__gong__assignPointer(&inst.LinguisticNote, rhs, identifierMap)
					}
				case *LinguisticNoteType:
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
				case *NotePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "Note":
						__gong__assignPointer(&inst.Note, rhs, identifierMap)
					}
				case *NoteType:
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
				case *OrganisationAuthorityPropertyType:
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
				case *RoutePropertyType:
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
				case *StandardLevelColumnPropertyType:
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
				case *SurfacePropertyType:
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
				case *SurfaceType:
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
				case *TimesheetPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "Timesheet":
						__gong__assignPointer(&inst.Timesheet, rhs, identifierMap)
					}
				case *TimesheetType:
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
type A_extensionUnmarshaller struct{}

func (u *A_extensionUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(A_extension), stage, identifier, instanceName, preserveOrder)
}

func (u *A_extensionUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*A_extension)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Owns":
		instance.Owns = GongExtractBool(valueExpr)
	}
	return nil
}

type A_extension_1Unmarshaller struct{}

func (u *A_extension_1Unmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(A_extension_1), stage, identifier, instanceName, preserveOrder)
}

func (u *A_extension_1Unmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*A_extension_1)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Owns":
		instance.Owns = GongExtractBool(valueExpr)
	}
	return nil
}

type A_extension_10Unmarshaller struct{}

func (u *A_extension_10Unmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(A_extension_10), stage, identifier, instanceName, preserveOrder)
}

func (u *A_extension_10Unmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*A_extension_10)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Owns":
		instance.Owns = GongExtractBool(valueExpr)
	}
	return nil
}

type A_extension_11Unmarshaller struct{}

func (u *A_extension_11Unmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(A_extension_11), stage, identifier, instanceName, preserveOrder)
}

func (u *A_extension_11Unmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*A_extension_11)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Owns":
		instance.Owns = GongExtractBool(valueExpr)
	}
	return nil
}

type A_extension_12Unmarshaller struct{}

func (u *A_extension_12Unmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(A_extension_12), stage, identifier, instanceName, preserveOrder)
}

func (u *A_extension_12Unmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*A_extension_12)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Owns":
		instance.Owns = GongExtractBool(valueExpr)
	}
	return nil
}

type A_extension_13Unmarshaller struct{}

func (u *A_extension_13Unmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(A_extension_13), stage, identifier, instanceName, preserveOrder)
}

func (u *A_extension_13Unmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*A_extension_13)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Owns":
		instance.Owns = GongExtractBool(valueExpr)
	}
	return nil
}

type A_extension_14Unmarshaller struct{}

func (u *A_extension_14Unmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(A_extension_14), stage, identifier, instanceName, preserveOrder)
}

func (u *A_extension_14Unmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*A_extension_14)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Owns":
		instance.Owns = GongExtractBool(valueExpr)
	}
	return nil
}

type A_extension_2Unmarshaller struct{}

func (u *A_extension_2Unmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(A_extension_2), stage, identifier, instanceName, preserveOrder)
}

func (u *A_extension_2Unmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*A_extension_2)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Owns":
		instance.Owns = GongExtractBool(valueExpr)
	}
	return nil
}

type A_extension_3Unmarshaller struct{}

func (u *A_extension_3Unmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(A_extension_3), stage, identifier, instanceName, preserveOrder)
}

func (u *A_extension_3Unmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*A_extension_3)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Owns":
		instance.Owns = GongExtractBool(valueExpr)
	}
	return nil
}

type A_extension_4Unmarshaller struct{}

func (u *A_extension_4Unmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(A_extension_4), stage, identifier, instanceName, preserveOrder)
}

func (u *A_extension_4Unmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*A_extension_4)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Owns":
		instance.Owns = GongExtractBool(valueExpr)
	}
	return nil
}

type A_extension_5Unmarshaller struct{}

func (u *A_extension_5Unmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(A_extension_5), stage, identifier, instanceName, preserveOrder)
}

func (u *A_extension_5Unmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*A_extension_5)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Owns":
		instance.Owns = GongExtractBool(valueExpr)
	}
	return nil
}

type A_extension_6Unmarshaller struct{}

func (u *A_extension_6Unmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(A_extension_6), stage, identifier, instanceName, preserveOrder)
}

func (u *A_extension_6Unmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*A_extension_6)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Owns":
		instance.Owns = GongExtractBool(valueExpr)
	}
	return nil
}

type A_extension_7Unmarshaller struct{}

func (u *A_extension_7Unmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(A_extension_7), stage, identifier, instanceName, preserveOrder)
}

func (u *A_extension_7Unmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*A_extension_7)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Owns":
		instance.Owns = GongExtractBool(valueExpr)
	}
	return nil
}

type A_extension_8Unmarshaller struct{}

func (u *A_extension_8Unmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(A_extension_8), stage, identifier, instanceName, preserveOrder)
}

func (u *A_extension_8Unmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*A_extension_8)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Owns":
		instance.Owns = GongExtractBool(valueExpr)
	}
	return nil
}

type A_extension_9Unmarshaller struct{}

func (u *A_extension_9Unmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(A_extension_9), stage, identifier, instanceName, preserveOrder)
}

func (u *A_extension_9Unmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*A_extension_9)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Owns":
		instance.Owns = GongExtractBool(valueExpr)
	}
	return nil
}

type AbstractPropertiesWithScheduleTypeUnmarshaller struct{}

func (u *AbstractPropertiesWithScheduleTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(AbstractPropertiesWithScheduleType), stage, identifier, instanceName, preserveOrder)
}

func (u *AbstractPropertiesWithScheduleTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*AbstractPropertiesWithScheduleType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Id":
		instance.Id = GongExtractString(valueExpr)
	case "Description":
		instance.Description = GongExtractString(valueExpr)
	}
	return nil
}

type AircraftCharacteristicPropertyTypeUnmarshaller struct{}

func (u *AircraftCharacteristicPropertyTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(AircraftCharacteristicPropertyType), stage, identifier, instanceName, preserveOrder)
}

func (u *AircraftCharacteristicPropertyTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*AircraftCharacteristicPropertyType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "NilReason":
		instance.NilReason = GongExtractString(valueExpr)
	case "AircraftCharacteristic":
		GongUnmarshallPointer(&instance.AircraftCharacteristic, valueExpr, identifierMap)
	}
	return nil
}

type AircraftCharacteristicTypeUnmarshaller struct{}

func (u *AircraftCharacteristicTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(AircraftCharacteristicType), stage, identifier, instanceName, preserveOrder)
}

func (u *AircraftCharacteristicTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*AircraftCharacteristicType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Id":
		instance.Id = GongExtractString(valueExpr)
	case "Description":
		instance.Description = GongExtractString(valueExpr)
	case "Annotation":
		GongUnmarshallSliceOfPointers(&instance.Annotation, valueExpr, identifierMap)
	case "Extension":
		GongUnmarshallSliceOfPointers(&instance.Extension, valueExpr, identifierMap)
	}
	return nil
}

type AirspaceActivationPropertyTypeUnmarshaller struct{}

func (u *AirspaceActivationPropertyTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(AirspaceActivationPropertyType), stage, identifier, instanceName, preserveOrder)
}

func (u *AirspaceActivationPropertyTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*AirspaceActivationPropertyType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "NilReason":
		instance.NilReason = GongExtractString(valueExpr)
	case "AirspaceActivation":
		GongUnmarshallPointer(&instance.AirspaceActivation, valueExpr, identifierMap)
	}
	return nil
}

type AirspaceActivationTypeUnmarshaller struct{}

func (u *AirspaceActivationTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(AirspaceActivationType), stage, identifier, instanceName, preserveOrder)
}

func (u *AirspaceActivationTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*AirspaceActivationType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Id":
		instance.Id = GongExtractString(valueExpr)
	case "Description":
		instance.Description = GongExtractString(valueExpr)
	case "TimeInterval":
		GongUnmarshallSliceOfPointers(&instance.TimeInterval, valueExpr, identifierMap)
	case "Annotation":
		GongUnmarshallSliceOfPointers(&instance.Annotation, valueExpr, identifierMap)
	case "SpecialDateAuthority":
		GongUnmarshallSliceOfPointers(&instance.SpecialDateAuthority, valueExpr, identifierMap)
	case "Levels":
		GongUnmarshallSliceOfPointers(&instance.Levels, valueExpr, identifierMap)
	case "User":
		GongUnmarshallSliceOfPointers(&instance.User, valueExpr, identifierMap)
	case "Aircraft":
		GongUnmarshallSliceOfPointers(&instance.Aircraft, valueExpr, identifierMap)
	case "Extension":
		GongUnmarshallSliceOfPointers(&instance.Extension, valueExpr, identifierMap)
	}
	return nil
}

type AirspaceGeometryComponentPropertyTypeUnmarshaller struct{}

func (u *AirspaceGeometryComponentPropertyTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(AirspaceGeometryComponentPropertyType), stage, identifier, instanceName, preserveOrder)
}

func (u *AirspaceGeometryComponentPropertyTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*AirspaceGeometryComponentPropertyType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "NilReason":
		instance.NilReason = GongExtractString(valueExpr)
	case "AirspaceGeometryComponent":
		GongUnmarshallPointer(&instance.AirspaceGeometryComponent, valueExpr, identifierMap)
	}
	return nil
}

type AirspaceGeometryComponentTypeUnmarshaller struct{}

func (u *AirspaceGeometryComponentTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(AirspaceGeometryComponentType), stage, identifier, instanceName, preserveOrder)
}

func (u *AirspaceGeometryComponentTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*AirspaceGeometryComponentType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Id":
		instance.Id = GongExtractString(valueExpr)
	case "Description":
		instance.Description = GongExtractString(valueExpr)
	case "Annotation":
		GongUnmarshallSliceOfPointers(&instance.Annotation, valueExpr, identifierMap)
	case "TheAirspaceVolume":
		GongUnmarshallPointer(&instance.TheAirspaceVolume, valueExpr, identifierMap)
	case "Extension":
		GongUnmarshallSliceOfPointers(&instance.Extension, valueExpr, identifierMap)
	}
	return nil
}

type AirspaceLayerClassPropertyTypeUnmarshaller struct{}

func (u *AirspaceLayerClassPropertyTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(AirspaceLayerClassPropertyType), stage, identifier, instanceName, preserveOrder)
}

func (u *AirspaceLayerClassPropertyTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*AirspaceLayerClassPropertyType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "NilReason":
		instance.NilReason = GongExtractString(valueExpr)
	case "AirspaceLayerClass":
		GongUnmarshallPointer(&instance.AirspaceLayerClass, valueExpr, identifierMap)
	}
	return nil
}

type AirspaceLayerClassTypeUnmarshaller struct{}

func (u *AirspaceLayerClassTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(AirspaceLayerClassType), stage, identifier, instanceName, preserveOrder)
}

func (u *AirspaceLayerClassTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*AirspaceLayerClassType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Id":
		instance.Id = GongExtractString(valueExpr)
	case "Description":
		instance.Description = GongExtractString(valueExpr)
	case "TimeInterval":
		GongUnmarshallSliceOfPointers(&instance.TimeInterval, valueExpr, identifierMap)
	case "Annotation":
		GongUnmarshallSliceOfPointers(&instance.Annotation, valueExpr, identifierMap)
	case "SpecialDateAuthority":
		GongUnmarshallSliceOfPointers(&instance.SpecialDateAuthority, valueExpr, identifierMap)
	case "AssociatedLevels":
		GongUnmarshallSliceOfPointers(&instance.AssociatedLevels, valueExpr, identifierMap)
	case "Extension":
		GongUnmarshallSliceOfPointers(&instance.Extension, valueExpr, identifierMap)
	}
	return nil
}

type AirspaceLayerPropertyTypeUnmarshaller struct{}

func (u *AirspaceLayerPropertyTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(AirspaceLayerPropertyType), stage, identifier, instanceName, preserveOrder)
}

func (u *AirspaceLayerPropertyTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*AirspaceLayerPropertyType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "NilReason":
		instance.NilReason = GongExtractString(valueExpr)
	case "AirspaceLayer":
		GongUnmarshallPointer(&instance.AirspaceLayer, valueExpr, identifierMap)
	}
	return nil
}

type AirspaceLayerTypeUnmarshaller struct{}

func (u *AirspaceLayerTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(AirspaceLayerType), stage, identifier, instanceName, preserveOrder)
}

func (u *AirspaceLayerTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*AirspaceLayerType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Id":
		instance.Id = GongExtractString(valueExpr)
	case "Description":
		instance.Description = GongExtractString(valueExpr)
	case "DiscreteLevelSeries":
		GongUnmarshallPointer(&instance.DiscreteLevelSeries, valueExpr, identifierMap)
	case "Annotation":
		GongUnmarshallSliceOfPointers(&instance.Annotation, valueExpr, identifierMap)
	case "Extension":
		GongUnmarshallSliceOfPointers(&instance.Extension, valueExpr, identifierMap)
	}
	return nil
}

type AirspacePropertyTypeUnmarshaller struct{}

func (u *AirspacePropertyTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(AirspacePropertyType), stage, identifier, instanceName, preserveOrder)
}

func (u *AirspacePropertyTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*AirspacePropertyType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Owns":
		instance.Owns = GongExtractBool(valueExpr)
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

type AirspaceTimeSlicePropertyTypeUnmarshaller struct{}

func (u *AirspaceTimeSlicePropertyTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(AirspaceTimeSlicePropertyType), stage, identifier, instanceName, preserveOrder)
}

func (u *AirspaceTimeSlicePropertyTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*AirspaceTimeSlicePropertyType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Owns":
		instance.Owns = GongExtractBool(valueExpr)
	case "AirspaceTimeSlice":
		GongUnmarshallPointer(&instance.AirspaceTimeSlice, valueExpr, identifierMap)
	}
	return nil
}

type AirspaceTimeSliceTypeUnmarshaller struct{}

func (u *AirspaceTimeSliceTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(AirspaceTimeSliceType), stage, identifier, instanceName, preserveOrder)
}

func (u *AirspaceTimeSliceTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*AirspaceTimeSliceType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Id":
		instance.Id = GongExtractString(valueExpr)
	case "Description":
		instance.Description = GongExtractString(valueExpr)
	case "Interpretation":
		instance.Interpretation = GongExtractString(valueExpr)
	case "SequenceNumber":
		instance.SequenceNumber = GongExtractInt(valueExpr)
	case "CorrectionNumber":
		instance.CorrectionNumber = GongExtractInt(valueExpr)
	case "Class":
		GongUnmarshallSliceOfPointers(&instance.Class, valueExpr, identifierMap)
	case "ProtectedRoute":
		GongUnmarshallPointer(&instance.ProtectedRoute, valueExpr, identifierMap)
	case "GeometryComponent":
		GongUnmarshallSliceOfPointers(&instance.GeometryComponent, valueExpr, identifierMap)
	case "Activation":
		GongUnmarshallSliceOfPointers(&instance.Activation, valueExpr, identifierMap)
	case "Annotation":
		GongUnmarshallSliceOfPointers(&instance.Annotation, valueExpr, identifierMap)
	case "Extension":
		GongUnmarshallSliceOfPointers(&instance.Extension, valueExpr, identifierMap)
	}
	return nil
}

type AirspaceTypeUnmarshaller struct{}

func (u *AirspaceTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(AirspaceType), stage, identifier, instanceName, preserveOrder)
}

func (u *AirspaceTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*AirspaceType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Id":
		instance.Id = GongExtractString(valueExpr)
	case "Description":
		instance.Description = GongExtractString(valueExpr)
	case "TimeSlice":
		GongUnmarshallSliceOfPointers(&instance.TimeSlice, valueExpr, identifierMap)
	}
	return nil
}

type AirspaceVolumeDependencyPropertyTypeUnmarshaller struct{}

func (u *AirspaceVolumeDependencyPropertyTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(AirspaceVolumeDependencyPropertyType), stage, identifier, instanceName, preserveOrder)
}

func (u *AirspaceVolumeDependencyPropertyTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*AirspaceVolumeDependencyPropertyType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "NilReason":
		instance.NilReason = GongExtractString(valueExpr)
	case "AirspaceVolumeDependency":
		GongUnmarshallPointer(&instance.AirspaceVolumeDependency, valueExpr, identifierMap)
	}
	return nil
}

type AirspaceVolumeDependencyTypeUnmarshaller struct{}

func (u *AirspaceVolumeDependencyTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(AirspaceVolumeDependencyType), stage, identifier, instanceName, preserveOrder)
}

func (u *AirspaceVolumeDependencyTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*AirspaceVolumeDependencyType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Id":
		instance.Id = GongExtractString(valueExpr)
	case "Description":
		instance.Description = GongExtractString(valueExpr)
	case "Annotation":
		GongUnmarshallSliceOfPointers(&instance.Annotation, valueExpr, identifierMap)
	case "TheAirspace":
		GongUnmarshallPointer(&instance.TheAirspace, valueExpr, identifierMap)
	case "Extension":
		GongUnmarshallSliceOfPointers(&instance.Extension, valueExpr, identifierMap)
	}
	return nil
}

type AirspaceVolumePropertyTypeUnmarshaller struct{}

func (u *AirspaceVolumePropertyTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(AirspaceVolumePropertyType), stage, identifier, instanceName, preserveOrder)
}

func (u *AirspaceVolumePropertyTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*AirspaceVolumePropertyType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "NilReason":
		instance.NilReason = GongExtractString(valueExpr)
	case "AirspaceVolume":
		GongUnmarshallPointer(&instance.AirspaceVolume, valueExpr, identifierMap)
	}
	return nil
}

type AirspaceVolumeTypeUnmarshaller struct{}

func (u *AirspaceVolumeTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(AirspaceVolumeType), stage, identifier, instanceName, preserveOrder)
}

func (u *AirspaceVolumeTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*AirspaceVolumeType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Id":
		instance.Id = GongExtractString(valueExpr)
	case "Description":
		instance.Description = GongExtractString(valueExpr)
	case "HorizontalProjection":
		GongUnmarshallPointer(&instance.HorizontalProjection, valueExpr, identifierMap)
	case "Centreline":
		GongUnmarshallPointer(&instance.Centreline, valueExpr, identifierMap)
	case "ContributorAirspace":
		GongUnmarshallPointer(&instance.ContributorAirspace, valueExpr, identifierMap)
	case "Annotation":
		GongUnmarshallSliceOfPointers(&instance.Annotation, valueExpr, identifierMap)
	case "Extension":
		GongUnmarshallSliceOfPointers(&instance.Extension, valueExpr, identifierMap)
	}
	return nil
}

type AuthorityForAirspaceTimeSlicePropertyTypeUnmarshaller struct{}

func (u *AuthorityForAirspaceTimeSlicePropertyTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(AuthorityForAirspaceTimeSlicePropertyType), stage, identifier, instanceName, preserveOrder)
}

func (u *AuthorityForAirspaceTimeSlicePropertyTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*AuthorityForAirspaceTimeSlicePropertyType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Owns":
		instance.Owns = GongExtractBool(valueExpr)
	case "AuthorityForAirspaceTimeSlice":
		GongUnmarshallPointer(&instance.AuthorityForAirspaceTimeSlice, valueExpr, identifierMap)
	}
	return nil
}

type AuthorityForAirspaceTimeSliceTypeUnmarshaller struct{}

func (u *AuthorityForAirspaceTimeSliceTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(AuthorityForAirspaceTimeSliceType), stage, identifier, instanceName, preserveOrder)
}

func (u *AuthorityForAirspaceTimeSliceTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*AuthorityForAirspaceTimeSliceType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Id":
		instance.Id = GongExtractString(valueExpr)
	case "Description":
		instance.Description = GongExtractString(valueExpr)
	case "Interpretation":
		instance.Interpretation = GongExtractString(valueExpr)
	case "SequenceNumber":
		instance.SequenceNumber = GongExtractInt(valueExpr)
	case "CorrectionNumber":
		instance.CorrectionNumber = GongExtractInt(valueExpr)
	case "ResponsibleOrganisation":
		GongUnmarshallPointer(&instance.ResponsibleOrganisation, valueExpr, identifierMap)
	case "AssignedAirspace":
		GongUnmarshallPointer(&instance.AssignedAirspace, valueExpr, identifierMap)
	case "Annotation":
		GongUnmarshallSliceOfPointers(&instance.Annotation, valueExpr, identifierMap)
	case "Extension":
		GongUnmarshallSliceOfPointers(&instance.Extension, valueExpr, identifierMap)
	}
	return nil
}

type AuthorityForAirspaceTypeUnmarshaller struct{}

func (u *AuthorityForAirspaceTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(AuthorityForAirspaceType), stage, identifier, instanceName, preserveOrder)
}

func (u *AuthorityForAirspaceTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*AuthorityForAirspaceType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Id":
		instance.Id = GongExtractString(valueExpr)
	case "Description":
		instance.Description = GongExtractString(valueExpr)
	case "TimeSlice":
		GongUnmarshallSliceOfPointers(&instance.TimeSlice, valueExpr, identifierMap)
	}
	return nil
}

type CurvePropertyTypeUnmarshaller struct{}

func (u *CurvePropertyTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(CurvePropertyType), stage, identifier, instanceName, preserveOrder)
}

func (u *CurvePropertyTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*CurvePropertyType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "NilReason":
		instance.NilReason = GongExtractString(valueExpr)
	case "Curve":
		GongUnmarshallPointer(&instance.Curve, valueExpr, identifierMap)
	case "ElevatedCurve":
		GongUnmarshallPointer(&instance.ElevatedCurve, valueExpr, identifierMap)
	}
	return nil
}

type CurveTypeUnmarshaller struct{}

func (u *CurveTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(CurveType), stage, identifier, instanceName, preserveOrder)
}

func (u *CurveTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*CurveType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Id":
		instance.Id = GongExtractString(valueExpr)
	case "Description":
		instance.Description = GongExtractString(valueExpr)
	case "SrsName":
		instance.SrsName = GongExtractString(valueExpr)
	case "Annotation":
		GongUnmarshallSliceOfPointers(&instance.Annotation, valueExpr, identifierMap)
	}
	return nil
}

type ElevatedCurveTypeUnmarshaller struct{}

func (u *ElevatedCurveTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(ElevatedCurveType), stage, identifier, instanceName, preserveOrder)
}

func (u *ElevatedCurveTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*ElevatedCurveType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Id":
		instance.Id = GongExtractString(valueExpr)
	case "Description":
		instance.Description = GongExtractString(valueExpr)
	case "SrsName":
		instance.SrsName = GongExtractString(valueExpr)
	case "Annotation":
		GongUnmarshallSliceOfPointers(&instance.Annotation, valueExpr, identifierMap)
	case "Extension":
		GongUnmarshallSliceOfPointers(&instance.Extension, valueExpr, identifierMap)
	}
	return nil
}

type ElevatedSurfaceTypeUnmarshaller struct{}

func (u *ElevatedSurfaceTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(ElevatedSurfaceType), stage, identifier, instanceName, preserveOrder)
}

func (u *ElevatedSurfaceTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*ElevatedSurfaceType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Id":
		instance.Id = GongExtractString(valueExpr)
	case "Description":
		instance.Description = GongExtractString(valueExpr)
	case "SrsName":
		instance.SrsName = GongExtractString(valueExpr)
	case "Annotation":
		GongUnmarshallSliceOfPointers(&instance.Annotation, valueExpr, identifierMap)
	case "Extension":
		GongUnmarshallSliceOfPointers(&instance.Extension, valueExpr, identifierMap)
	}
	return nil
}

type GeoBorderTimeSlicePropertyTypeUnmarshaller struct{}

func (u *GeoBorderTimeSlicePropertyTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(GeoBorderTimeSlicePropertyType), stage, identifier, instanceName, preserveOrder)
}

func (u *GeoBorderTimeSlicePropertyTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*GeoBorderTimeSlicePropertyType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Owns":
		instance.Owns = GongExtractBool(valueExpr)
	case "GeoBorderTimeSlice":
		GongUnmarshallPointer(&instance.GeoBorderTimeSlice, valueExpr, identifierMap)
	}
	return nil
}

type GeoBorderTimeSliceTypeUnmarshaller struct{}

func (u *GeoBorderTimeSliceTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(GeoBorderTimeSliceType), stage, identifier, instanceName, preserveOrder)
}

func (u *GeoBorderTimeSliceTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*GeoBorderTimeSliceType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Id":
		instance.Id = GongExtractString(valueExpr)
	case "Description":
		instance.Description = GongExtractString(valueExpr)
	case "Interpretation":
		instance.Interpretation = GongExtractString(valueExpr)
	case "SequenceNumber":
		instance.SequenceNumber = GongExtractInt(valueExpr)
	case "CorrectionNumber":
		instance.CorrectionNumber = GongExtractInt(valueExpr)
	case "Border":
		GongUnmarshallPointer(&instance.Border, valueExpr, identifierMap)
	case "Annotation":
		GongUnmarshallSliceOfPointers(&instance.Annotation, valueExpr, identifierMap)
	case "Extension":
		GongUnmarshallSliceOfPointers(&instance.Extension, valueExpr, identifierMap)
	}
	return nil
}

type GeoBorderTypeUnmarshaller struct{}

func (u *GeoBorderTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(GeoBorderType), stage, identifier, instanceName, preserveOrder)
}

func (u *GeoBorderTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*GeoBorderType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Id":
		instance.Id = GongExtractString(valueExpr)
	case "Description":
		instance.Description = GongExtractString(valueExpr)
	case "TimeSlice":
		GongUnmarshallSliceOfPointers(&instance.TimeSlice, valueExpr, identifierMap)
	}
	return nil
}

type LinguisticNotePropertyTypeUnmarshaller struct{}

func (u *LinguisticNotePropertyTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(LinguisticNotePropertyType), stage, identifier, instanceName, preserveOrder)
}

func (u *LinguisticNotePropertyTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*LinguisticNotePropertyType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "NilReason":
		instance.NilReason = GongExtractString(valueExpr)
	case "LinguisticNote":
		GongUnmarshallPointer(&instance.LinguisticNote, valueExpr, identifierMap)
	}
	return nil
}

type LinguisticNoteTypeUnmarshaller struct{}

func (u *LinguisticNoteTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(LinguisticNoteType), stage, identifier, instanceName, preserveOrder)
}

func (u *LinguisticNoteTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*LinguisticNoteType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Id":
		instance.Id = GongExtractString(valueExpr)
	case "Description":
		instance.Description = GongExtractString(valueExpr)
	case "Extension":
		GongUnmarshallSliceOfPointers(&instance.Extension, valueExpr, identifierMap)
	}
	return nil
}

type NotePropertyTypeUnmarshaller struct{}

func (u *NotePropertyTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(NotePropertyType), stage, identifier, instanceName, preserveOrder)
}

func (u *NotePropertyTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*NotePropertyType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "NilReason":
		instance.NilReason = GongExtractString(valueExpr)
	case "Note":
		GongUnmarshallPointer(&instance.Note, valueExpr, identifierMap)
	}
	return nil
}

type NoteTypeUnmarshaller struct{}

func (u *NoteTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(NoteType), stage, identifier, instanceName, preserveOrder)
}

func (u *NoteTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*NoteType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Id":
		instance.Id = GongExtractString(valueExpr)
	case "Description":
		instance.Description = GongExtractString(valueExpr)
	case "TranslatedNote":
		GongUnmarshallSliceOfPointers(&instance.TranslatedNote, valueExpr, identifierMap)
	case "Extension":
		GongUnmarshallSliceOfPointers(&instance.Extension, valueExpr, identifierMap)
	}
	return nil
}

type OrganisationAuthorityPropertyTypeUnmarshaller struct{}

func (u *OrganisationAuthorityPropertyTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(OrganisationAuthorityPropertyType), stage, identifier, instanceName, preserveOrder)
}

func (u *OrganisationAuthorityPropertyTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*OrganisationAuthorityPropertyType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Owns":
		instance.Owns = GongExtractBool(valueExpr)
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

type RoutePropertyTypeUnmarshaller struct{}

func (u *RoutePropertyTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(RoutePropertyType), stage, identifier, instanceName, preserveOrder)
}

func (u *RoutePropertyTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*RoutePropertyType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Owns":
		instance.Owns = GongExtractBool(valueExpr)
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

type StandardLevelColumnPropertyTypeUnmarshaller struct{}

func (u *StandardLevelColumnPropertyTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(StandardLevelColumnPropertyType), stage, identifier, instanceName, preserveOrder)
}

func (u *StandardLevelColumnPropertyTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*StandardLevelColumnPropertyType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Owns":
		instance.Owns = GongExtractBool(valueExpr)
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

type SurfacePropertyTypeUnmarshaller struct{}

func (u *SurfacePropertyTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(SurfacePropertyType), stage, identifier, instanceName, preserveOrder)
}

func (u *SurfacePropertyTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*SurfacePropertyType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "NilReason":
		instance.NilReason = GongExtractString(valueExpr)
	case "Surface":
		GongUnmarshallPointer(&instance.Surface, valueExpr, identifierMap)
	case "ElevatedSurface":
		GongUnmarshallPointer(&instance.ElevatedSurface, valueExpr, identifierMap)
	}
	return nil
}

type SurfaceTypeUnmarshaller struct{}

func (u *SurfaceTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(SurfaceType), stage, identifier, instanceName, preserveOrder)
}

func (u *SurfaceTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*SurfaceType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Id":
		instance.Id = GongExtractString(valueExpr)
	case "Description":
		instance.Description = GongExtractString(valueExpr)
	case "SrsName":
		instance.SrsName = GongExtractString(valueExpr)
	case "Annotation":
		GongUnmarshallSliceOfPointers(&instance.Annotation, valueExpr, identifierMap)
	}
	return nil
}

type TimesheetPropertyTypeUnmarshaller struct{}

func (u *TimesheetPropertyTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(TimesheetPropertyType), stage, identifier, instanceName, preserveOrder)
}

func (u *TimesheetPropertyTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*TimesheetPropertyType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "NilReason":
		instance.NilReason = GongExtractString(valueExpr)
	case "Timesheet":
		GongUnmarshallPointer(&instance.Timesheet, valueExpr, identifierMap)
	}
	return nil
}

type TimesheetTypeUnmarshaller struct{}

func (u *TimesheetTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(TimesheetType), stage, identifier, instanceName, preserveOrder)
}

func (u *TimesheetTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*TimesheetType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Id":
		instance.Id = GongExtractString(valueExpr)
	case "Description":
		instance.Description = GongExtractString(valueExpr)
	case "Annotation":
		GongUnmarshallSliceOfPointers(&instance.Annotation, valueExpr, identifierMap)
	case "Extension":
		GongUnmarshallSliceOfPointers(&instance.Extension, valueExpr, identifierMap)
	}
	return nil
}
