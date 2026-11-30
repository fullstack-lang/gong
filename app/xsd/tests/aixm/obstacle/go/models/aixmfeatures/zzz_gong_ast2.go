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
	"github.com/fullstack-lang/gong/app/xsd/tests/aixm/obstacle/go/models/aixmdatatypes"
	"github.com/fullstack-lang/gong/app/xsd/tests/aixm/obstacle/go/models/aixmabstractgmlobjecttypes"
	"github.com/fullstack-lang/gong/app/xsd/tests/aixm/obstacle/go/models/gml"
	"github.com/fullstack-lang/gong/app/xsd/tests/aixm/obstacle/go/models/xlink"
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
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeColourType]() {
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
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeGroundLightingType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeLightIntensityType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeLightSourceType]() {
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
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeObstacleAreaType]() {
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
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeStatusConstructionType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeStatusOperationsType]() {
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
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeVerticalDatumType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeVerticalStructureMarkingType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeVerticalStructureMaterialType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeVerticalStructureType]() {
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
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.ValLightIntensityType]() {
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
		for _, inst := range tmpStage.GetInstancesByOrder[*AeronauticalGroundLightTimeSlicePropertyType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*AeronauticalGroundLightTimeSliceType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*AeronauticalGroundLightType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*AirportHeliportPropertyType]() {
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
		for _, inst := range tmpStage.GetInstancesByOrder[*ElevatedCurvePropertyType]() {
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
		for _, inst := range tmpStage.GetInstancesByOrder[*ElevatedPointPropertyType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*ElevatedPointType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*ElevatedSurfacePropertyType]() {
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
		for _, inst := range tmpStage.GetInstancesByOrder[*GroundLightSystemPropertyType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*LightElementPropertyType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*LightElementStatusPropertyType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*LightElementStatusType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*LightElementType]() {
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
		for _, inst := range tmpStage.GetInstancesByOrder[*MarkerBeaconPropertyType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*NavaidEquipmentPropertyType]() {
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
		for _, inst := range tmpStage.GetInstancesByOrder[*ObstacleAreaTimeSlicePropertyType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*ObstacleAreaTimeSliceType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*ObstacleAreaType]() {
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
		for _, inst := range tmpStage.GetInstancesByOrder[*PassengerServicePropertyType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*PointType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*RunwayDirectionPropertyType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*ServicePropertyType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*SpecialNavigationStationPropertyType]() {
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
		for _, inst := range tmpStage.GetInstancesByOrder[*UnitPropertyType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*VerticalStructureLightingStatusPropertyType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*VerticalStructureLightingStatusType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*VerticalStructurePartPropertyType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*VerticalStructurePartType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*VerticalStructurePropertyType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*VerticalStructureTimeSlicePropertyType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*VerticalStructureTimeSliceType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*VerticalStructureType]() {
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
		"github.com/fullstack-lang/gong/app/xsd/tests/aixm/obstacle/go/models/xlink": true,
		"github.com/fullstack-lang/gong/app/xsd/tests/aixm/obstacle/go/models/gml": true,
		"github.com/fullstack-lang/gong/app/xsd/tests/aixm/obstacle/go/models/aixmabstractgmlobjecttypes": true,
		"github.com/fullstack-lang/gong/app/xsd/tests/aixm/obstacle/go/models/aixmdatatypes": true,
		"github.com/fullstack-lang/gong/app/xsd/tests/aixm/obstacle/go/models/aixmfeatures": true,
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
		case "github.com/fullstack-lang/gong/app/xsd/tests/aixm/obstacle/go/models/xlink":
			aliasToCanonical[alias] = "xlink"
		case "github.com/fullstack-lang/gong/app/xsd/tests/aixm/obstacle/go/models/gml":
			aliasToCanonical[alias] = "gml"
		case "github.com/fullstack-lang/gong/app/xsd/tests/aixm/obstacle/go/models/aixmabstractgmlobjecttypes":
			aliasToCanonical[alias] = "aixmabstractgmlobjecttypes"
		case "github.com/fullstack-lang/gong/app/xsd/tests/aixm/obstacle/go/models/aixmdatatypes":
			aliasToCanonical[alias] = "aixmdatatypes"
		case "github.com/fullstack-lang/gong/app/xsd/tests/aixm/obstacle/go/models/aixmfeatures":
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
			case "CodeColourType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeColourTypeOrder {
							stage.AixmdatatypesStage.CodeColourTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeColourType)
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
			case "CodeGroundLightingType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeGroundLightingTypeOrder {
							stage.AixmdatatypesStage.CodeGroundLightingTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeGroundLightingType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeLightIntensityType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeLightIntensityTypeOrder {
							stage.AixmdatatypesStage.CodeLightIntensityTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeLightIntensityType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeLightSourceType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeLightSourceTypeOrder {
							stage.AixmdatatypesStage.CodeLightSourceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeLightSourceType)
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
			case "CodeObstacleAreaType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeObstacleAreaTypeOrder {
							stage.AixmdatatypesStage.CodeObstacleAreaTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeObstacleAreaType)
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
			case "CodeStatusConstructionType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeStatusConstructionTypeOrder {
							stage.AixmdatatypesStage.CodeStatusConstructionTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeStatusConstructionType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeStatusOperationsType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeStatusOperationsTypeOrder {
							stage.AixmdatatypesStage.CodeStatusOperationsTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeStatusOperationsType)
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
			case "CodeVerticalStructureMarkingType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeVerticalStructureMarkingTypeOrder {
							stage.AixmdatatypesStage.CodeVerticalStructureMarkingTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeVerticalStructureMarkingType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeVerticalStructureMaterialType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeVerticalStructureMaterialTypeOrder {
							stage.AixmdatatypesStage.CodeVerticalStructureMaterialTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeVerticalStructureMaterialType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeVerticalStructureType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeVerticalStructureTypeOrder {
							stage.AixmdatatypesStage.CodeVerticalStructureTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeVerticalStructureType)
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
			case "ValLightIntensityType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.ValLightIntensityTypeOrder {
							stage.AixmdatatypesStage.ValLightIntensityTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.ValLightIntensityType)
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
			case "AeronauticalGroundLightTimeSlicePropertyType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AeronauticalGroundLightTimeSlicePropertyTypeOrder {
							stage.AeronauticalGroundLightTimeSlicePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(AeronauticalGroundLightTimeSlicePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AeronauticalGroundLightTimeSliceType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AeronauticalGroundLightTimeSliceTypeOrder {
							stage.AeronauticalGroundLightTimeSliceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(AeronauticalGroundLightTimeSliceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AeronauticalGroundLightType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AeronauticalGroundLightTypeOrder {
							stage.AeronauticalGroundLightTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(AeronauticalGroundLightType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AirportHeliportPropertyType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AirportHeliportPropertyTypeOrder {
							stage.AirportHeliportPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(AirportHeliportPropertyType)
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
			case "ElevatedCurvePropertyType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.ElevatedCurvePropertyTypeOrder {
							stage.ElevatedCurvePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(ElevatedCurvePropertyType)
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
			case "ElevatedPointPropertyType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.ElevatedPointPropertyTypeOrder {
							stage.ElevatedPointPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(ElevatedPointPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ElevatedPointType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.ElevatedPointTypeOrder {
							stage.ElevatedPointTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(ElevatedPointType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ElevatedSurfacePropertyType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.ElevatedSurfacePropertyTypeOrder {
							stage.ElevatedSurfacePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(ElevatedSurfacePropertyType)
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
			case "GroundLightSystemPropertyType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.GroundLightSystemPropertyTypeOrder {
							stage.GroundLightSystemPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(GroundLightSystemPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "LightElementPropertyType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.LightElementPropertyTypeOrder {
							stage.LightElementPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(LightElementPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "LightElementStatusPropertyType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.LightElementStatusPropertyTypeOrder {
							stage.LightElementStatusPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(LightElementStatusPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "LightElementStatusType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.LightElementStatusTypeOrder {
							stage.LightElementStatusTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(LightElementStatusType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "LightElementType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.LightElementTypeOrder {
							stage.LightElementTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(LightElementType)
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
			case "MarkerBeaconPropertyType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.MarkerBeaconPropertyTypeOrder {
							stage.MarkerBeaconPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(MarkerBeaconPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "NavaidEquipmentPropertyType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.NavaidEquipmentPropertyTypeOrder {
							stage.NavaidEquipmentPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(NavaidEquipmentPropertyType)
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
			case "ObstacleAreaTimeSlicePropertyType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.ObstacleAreaTimeSlicePropertyTypeOrder {
							stage.ObstacleAreaTimeSlicePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(ObstacleAreaTimeSlicePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ObstacleAreaTimeSliceType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.ObstacleAreaTimeSliceTypeOrder {
							stage.ObstacleAreaTimeSliceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(ObstacleAreaTimeSliceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ObstacleAreaType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.ObstacleAreaTypeOrder {
							stage.ObstacleAreaTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(ObstacleAreaType)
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
			case "PassengerServicePropertyType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.PassengerServicePropertyTypeOrder {
							stage.PassengerServicePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(PassengerServicePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "PointType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.PointTypeOrder {
							stage.PointTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(PointType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "RunwayDirectionPropertyType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.RunwayDirectionPropertyTypeOrder {
							stage.RunwayDirectionPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(RunwayDirectionPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ServicePropertyType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.ServicePropertyTypeOrder {
							stage.ServicePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(ServicePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "SpecialNavigationStationPropertyType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.SpecialNavigationStationPropertyTypeOrder {
							stage.SpecialNavigationStationPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(SpecialNavigationStationPropertyType)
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
			case "UnitPropertyType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.UnitPropertyTypeOrder {
							stage.UnitPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(UnitPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "VerticalStructureLightingStatusPropertyType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.VerticalStructureLightingStatusPropertyTypeOrder {
							stage.VerticalStructureLightingStatusPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(VerticalStructureLightingStatusPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "VerticalStructureLightingStatusType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.VerticalStructureLightingStatusTypeOrder {
							stage.VerticalStructureLightingStatusTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(VerticalStructureLightingStatusType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "VerticalStructurePartPropertyType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.VerticalStructurePartPropertyTypeOrder {
							stage.VerticalStructurePartPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(VerticalStructurePartPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "VerticalStructurePartType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.VerticalStructurePartTypeOrder {
							stage.VerticalStructurePartTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(VerticalStructurePartType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "VerticalStructurePropertyType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.VerticalStructurePropertyTypeOrder {
							stage.VerticalStructurePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(VerticalStructurePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "VerticalStructureTimeSlicePropertyType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.VerticalStructureTimeSlicePropertyTypeOrder {
							stage.VerticalStructureTimeSlicePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(VerticalStructureTimeSlicePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "VerticalStructureTimeSliceType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.VerticalStructureTimeSliceTypeOrder {
							stage.VerticalStructureTimeSliceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(VerticalStructureTimeSliceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "VerticalStructureType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.VerticalStructureTypeOrder {
							stage.VerticalStructureTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(VerticalStructureType)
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
		case *aixmdatatypes.CodeColourType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeDayType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeGroundLightingType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeLightIntensityType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeLightSourceType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeNotePurposeType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeObstacleAreaType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeObstacleAssessmentSurfaceType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeStatusConstructionType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeStatusOperationsType:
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
		case *aixmdatatypes.CodeVerticalDatumType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeVerticalStructureMarkingType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeVerticalStructureMaterialType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeVerticalStructureType:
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
		case *aixmdatatypes.ValLightIntensityType:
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
		case *AeronauticalGroundLightTimeSlicePropertyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *AeronauticalGroundLightTimeSliceType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *AeronauticalGroundLightType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *AirportHeliportPropertyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *CurveType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *ElevatedCurvePropertyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *ElevatedCurveType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *ElevatedPointPropertyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *ElevatedPointType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *ElevatedSurfacePropertyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *ElevatedSurfaceType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *GroundLightSystemPropertyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *LightElementPropertyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *LightElementStatusPropertyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *LightElementStatusType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *LightElementType:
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
		case *MarkerBeaconPropertyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *NavaidEquipmentPropertyType:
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
		case *ObstacleAreaTimeSlicePropertyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *ObstacleAreaTimeSliceType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *ObstacleAreaType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *OrganisationAuthorityPropertyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *PassengerServicePropertyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *PointType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *RunwayDirectionPropertyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *ServicePropertyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *SpecialNavigationStationPropertyType:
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
		case *UnitPropertyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *VerticalStructureLightingStatusPropertyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *VerticalStructureLightingStatusType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *VerticalStructurePartPropertyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *VerticalStructurePartType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *VerticalStructurePropertyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *VerticalStructureTimeSlicePropertyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *VerticalStructureTimeSliceType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *VerticalStructureType:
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
				case "CodeColourType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeColourType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeDayType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeDayType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeGroundLightingType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeGroundLightingType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeLightIntensityType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeLightIntensityType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeLightSourceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeLightSourceType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeNotePurposeType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeNotePurposeType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeObstacleAreaType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeObstacleAreaType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeObstacleAssessmentSurfaceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeObstacleAssessmentSurfaceType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeStatusConstructionType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeStatusConstructionType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeStatusOperationsType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeStatusOperationsType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeTimeEventCombinationType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeTimeEventCombinationType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeTimeEventType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeTimeEventType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeTimeReferenceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeTimeReferenceType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeVerticalDatumType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeVerticalDatumType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeVerticalStructureMarkingType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeVerticalStructureMarkingType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeVerticalStructureMaterialType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeVerticalStructureMaterialType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeVerticalStructureType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeVerticalStructureType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeYesNoType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeYesNoType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "DateMonthDayType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.DateMonthDayType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "TextDesignatorType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.TextDesignatorType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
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
				case "ValLightIntensityType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.ValLightIntensityType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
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
				case "AeronauticalGroundLightTimeSlicePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(AeronauticalGroundLightTimeSlicePropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "AeronauticalGroundLightTimeSliceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(AeronauticalGroundLightTimeSliceType), stage, ident.Name, instanceName, preserveOrder)
				case "AeronauticalGroundLightType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(AeronauticalGroundLightType), stage, ident.Name, instanceName, preserveOrder)
				case "AirportHeliportPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(AirportHeliportPropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "CurveType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(CurveType), stage, ident.Name, instanceName, preserveOrder)
				case "ElevatedCurvePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(ElevatedCurvePropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "ElevatedCurveType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(ElevatedCurveType), stage, ident.Name, instanceName, preserveOrder)
				case "ElevatedPointPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(ElevatedPointPropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "ElevatedPointType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(ElevatedPointType), stage, ident.Name, instanceName, preserveOrder)
				case "ElevatedSurfacePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(ElevatedSurfacePropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "ElevatedSurfaceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(ElevatedSurfaceType), stage, ident.Name, instanceName, preserveOrder)
				case "GroundLightSystemPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(GroundLightSystemPropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "LightElementPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(LightElementPropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "LightElementStatusPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(LightElementStatusPropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "LightElementStatusType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(LightElementStatusType), stage, ident.Name, instanceName, preserveOrder)
				case "LightElementType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(LightElementType), stage, ident.Name, instanceName, preserveOrder)
				case "LinguisticNotePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(LinguisticNotePropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "LinguisticNoteType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(LinguisticNoteType), stage, ident.Name, instanceName, preserveOrder)
				case "MarkerBeaconPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(MarkerBeaconPropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "NavaidEquipmentPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(NavaidEquipmentPropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "NotePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(NotePropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "NoteType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(NoteType), stage, ident.Name, instanceName, preserveOrder)
				case "ObstacleAreaTimeSlicePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(ObstacleAreaTimeSlicePropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "ObstacleAreaTimeSliceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(ObstacleAreaTimeSliceType), stage, ident.Name, instanceName, preserveOrder)
				case "ObstacleAreaType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(ObstacleAreaType), stage, ident.Name, instanceName, preserveOrder)
				case "OrganisationAuthorityPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(OrganisationAuthorityPropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "PassengerServicePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(PassengerServicePropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "PointType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(PointType), stage, ident.Name, instanceName, preserveOrder)
				case "RunwayDirectionPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(RunwayDirectionPropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "ServicePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(ServicePropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "SpecialNavigationStationPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(SpecialNavigationStationPropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "SurfacePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(SurfacePropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "SurfaceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(SurfaceType), stage, ident.Name, instanceName, preserveOrder)
				case "TimesheetPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(TimesheetPropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "TimesheetType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(TimesheetType), stage, ident.Name, instanceName, preserveOrder)
				case "UnitPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(UnitPropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "VerticalStructureLightingStatusPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(VerticalStructureLightingStatusPropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "VerticalStructureLightingStatusType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(VerticalStructureLightingStatusType), stage, ident.Name, instanceName, preserveOrder)
				case "VerticalStructurePartPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(VerticalStructurePartPropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "VerticalStructurePartType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(VerticalStructurePartType), stage, ident.Name, instanceName, preserveOrder)
				case "VerticalStructurePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(VerticalStructurePropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "VerticalStructureTimeSlicePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(VerticalStructureTimeSlicePropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "VerticalStructureTimeSliceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(VerticalStructureTimeSliceType), stage, ident.Name, instanceName, preserveOrder)
				case "VerticalStructureType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(VerticalStructureType), stage, ident.Name, instanceName, preserveOrder)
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
				case *aixmdatatypes.CodeColourType:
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
				case *aixmdatatypes.CodeGroundLightingType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeLightIntensityType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeLightSourceType:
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
				case *aixmdatatypes.CodeObstacleAreaType:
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
				case *aixmdatatypes.CodeStatusConstructionType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeStatusOperationsType:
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
				case *aixmdatatypes.CodeVerticalDatumType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeVerticalStructureMarkingType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeVerticalStructureMaterialType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeVerticalStructureType:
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
				case *aixmdatatypes.ValLightIntensityType:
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
					case "AbstractElevatedCurveExtension":
						__gong__assignSliceOfPointers(&inst.AbstractElevatedCurveExtension, rhs, identifierMap)
					}
				case *A_extension_1:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractElevatedPointExtension":
						__gong__assignSliceOfPointers(&inst.AbstractElevatedPointExtension, rhs, identifierMap)
					}
				case *A_extension_10:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractLightElementExtension":
						__gong__assignSliceOfPointers(&inst.AbstractLightElementExtension, rhs, identifierMap)
					}
				case *A_extension_11:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractPropertiesWithScheduleExtension":
						__gong__assignSliceOfPointers(&inst.AbstractPropertiesWithScheduleExtension, rhs, identifierMap)
					case "AbstractLightElementStatusExtension":
						__gong__assignSliceOfPointers(&inst.AbstractLightElementStatusExtension, rhs, identifierMap)
					}
				case *A_extension_12:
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
					case "AbstractElevatedSurfaceExtension":
						__gong__assignSliceOfPointers(&inst.AbstractElevatedSurfaceExtension, rhs, identifierMap)
					}
				case *A_extension_3:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractAeronauticalGroundLightExtension":
						__gong__assignSliceOfPointers(&inst.AbstractAeronauticalGroundLightExtension, rhs, identifierMap)
					}
				case *A_extension_4:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractLinguisticNoteExtension":
						__gong__assignSliceOfPointers(&inst.AbstractLinguisticNoteExtension, rhs, identifierMap)
					}
				case *A_extension_5:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractNoteExtension":
						__gong__assignSliceOfPointers(&inst.AbstractNoteExtension, rhs, identifierMap)
					}
				case *A_extension_6:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractObstacleAreaExtension":
						__gong__assignSliceOfPointers(&inst.AbstractObstacleAreaExtension, rhs, identifierMap)
					}
				case *A_extension_7:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractVerticalStructureExtension":
						__gong__assignSliceOfPointers(&inst.AbstractVerticalStructureExtension, rhs, identifierMap)
					}
				case *A_extension_8:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractPropertiesWithScheduleExtension":
						__gong__assignSliceOfPointers(&inst.AbstractPropertiesWithScheduleExtension, rhs, identifierMap)
					case "AbstractVerticalStructureLightingStatusExtension":
						__gong__assignSliceOfPointers(&inst.AbstractVerticalStructureLightingStatusExtension, rhs, identifierMap)
					}
				case *A_extension_9:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractPropertiesWithScheduleExtension":
						__gong__assignSliceOfPointers(&inst.AbstractPropertiesWithScheduleExtension, rhs, identifierMap)
					case "AbstractVerticalStructurePartExtension":
						__gong__assignSliceOfPointers(&inst.AbstractVerticalStructurePartExtension, rhs, identifierMap)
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
				case *AeronauticalGroundLightTimeSlicePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AeronauticalGroundLightTimeSlice":
						__gong__assignPointer(&inst.AeronauticalGroundLightTimeSlice, rhs, identifierMap)
					}
				case *AeronauticalGroundLightTimeSliceType:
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
					case "Colour":
						__gong__assignPointer(&inst.Colour, rhs, identifierMap)
					case "Flashing":
						__gong__assignPointer(&inst.Flashing, rhs, identifierMap)
					case "StructureBeacon":
						__gong__assignPointer(&inst.StructureBeacon, rhs, identifierMap)
					case "AerodromeBeacon":
						__gong__assignPointer(&inst.AerodromeBeacon, rhs, identifierMap)
					case "Location":
						__gong__assignPointer(&inst.Location, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *AeronauticalGroundLightType:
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
				case *AirportHeliportPropertyType:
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
				case *ElevatedCurvePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "ElevatedCurve":
						__gong__assignPointer(&inst.ElevatedCurve, rhs, identifierMap)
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
				case *ElevatedPointPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "ElevatedPoint":
						__gong__assignPointer(&inst.ElevatedPoint, rhs, identifierMap)
					}
				case *ElevatedPointType:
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
				case *ElevatedSurfacePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "ElevatedSurface":
						__gong__assignPointer(&inst.ElevatedSurface, rhs, identifierMap)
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
				case *GroundLightSystemPropertyType:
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
				case *LightElementPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "LightElement":
						__gong__assignPointer(&inst.LightElement, rhs, identifierMap)
					}
				case *LightElementStatusPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "LightElementStatus":
						__gong__assignPointer(&inst.LightElementStatus, rhs, identifierMap)
					}
				case *LightElementStatusType:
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
				case *LightElementType:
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
					case "Colour":
						__gong__assignPointer(&inst.Colour, rhs, identifierMap)
					case "IntensityLevel":
						__gong__assignPointer(&inst.IntensityLevel, rhs, identifierMap)
					case "Intensity":
						__gong__assignPointer(&inst.Intensity, rhs, identifierMap)
					case "Type_XSD":
						__gong__assignPointer(&inst.Type_XSD, rhs, identifierMap)
					case "Location":
						__gong__assignPointer(&inst.Location, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "Availability":
						__gong__assignSliceOfPointers(&inst.Availability, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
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
				case *MarkerBeaconPropertyType:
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
				case *NavaidEquipmentPropertyType:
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
				case *ObstacleAreaTimeSlicePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "ObstacleAreaTimeSlice":
						__gong__assignPointer(&inst.ObstacleAreaTimeSlice, rhs, identifierMap)
					}
				case *ObstacleAreaTimeSliceType:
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
					case "ObstructionIdSurfaceCondition":
						__gong__assignPointer(&inst.ObstructionIdSurfaceCondition, rhs, identifierMap)
					case "Reference_ownerOrganisation":
						__gong__assignPointer(&inst.Reference_ownerOrganisation, rhs, identifierMap)
					case "Reference_ownerRunway":
						__gong__assignPointer(&inst.Reference_ownerRunway, rhs, identifierMap)
					case "Reference_ownerAirport":
						__gong__assignPointer(&inst.Reference_ownerAirport, rhs, identifierMap)
					case "SurfaceExtent":
						__gong__assignPointer(&inst.SurfaceExtent, rhs, identifierMap)
					case "Obstacle":
						__gong__assignSliceOfPointers(&inst.Obstacle, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *ObstacleAreaType:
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
				case *PassengerServicePropertyType:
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
				case *PointType:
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
				case *RunwayDirectionPropertyType:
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
				case *ServicePropertyType:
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
				case *SpecialNavigationStationPropertyType:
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
				case *UnitPropertyType:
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
				case *VerticalStructureLightingStatusPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "VerticalStructureLightingStatus":
						__gong__assignPointer(&inst.VerticalStructureLightingStatus, rhs, identifierMap)
					}
				case *VerticalStructureLightingStatusType:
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
				case *VerticalStructurePartPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "VerticalStructurePart":
						__gong__assignPointer(&inst.VerticalStructurePart, rhs, identifierMap)
					}
				case *VerticalStructurePartType:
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
					case "VerticalExtent":
						__gong__assignPointer(&inst.VerticalExtent, rhs, identifierMap)
					case "VerticalExtentAccuracy":
						__gong__assignPointer(&inst.VerticalExtentAccuracy, rhs, identifierMap)
					case "Type_XSD":
						__gong__assignPointer(&inst.Type_XSD, rhs, identifierMap)
					case "ConstructionStatus":
						__gong__assignPointer(&inst.ConstructionStatus, rhs, identifierMap)
					case "MarkingPattern":
						__gong__assignPointer(&inst.MarkingPattern, rhs, identifierMap)
					case "MarkingFirstColour":
						__gong__assignPointer(&inst.MarkingFirstColour, rhs, identifierMap)
					case "MarkingSecondColour":
						__gong__assignPointer(&inst.MarkingSecondColour, rhs, identifierMap)
					case "Mobile":
						__gong__assignPointer(&inst.Mobile, rhs, identifierMap)
					case "Frangible":
						__gong__assignPointer(&inst.Frangible, rhs, identifierMap)
					case "VisibleMaterial":
						__gong__assignPointer(&inst.VisibleMaterial, rhs, identifierMap)
					case "Designator":
						__gong__assignPointer(&inst.Designator, rhs, identifierMap)
					case "HorizontalProjection_surfaceExtent":
						__gong__assignPointer(&inst.HorizontalProjection_surfaceExtent, rhs, identifierMap)
					case "HorizontalProjection_linearExtent":
						__gong__assignPointer(&inst.HorizontalProjection_linearExtent, rhs, identifierMap)
					case "HorizontalProjection_location":
						__gong__assignPointer(&inst.HorizontalProjection_location, rhs, identifierMap)
					case "Lighting":
						__gong__assignSliceOfPointers(&inst.Lighting, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *VerticalStructurePropertyType:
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
				case *VerticalStructureTimeSlicePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "VerticalStructureTimeSlice":
						__gong__assignPointer(&inst.VerticalStructureTimeSlice, rhs, identifierMap)
					}
				case *VerticalStructureTimeSliceType:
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
					case "Lighted":
						__gong__assignPointer(&inst.Lighted, rhs, identifierMap)
					case "MarkingICAOStandard":
						__gong__assignPointer(&inst.MarkingICAOStandard, rhs, identifierMap)
					case "Group":
						__gong__assignPointer(&inst.Group, rhs, identifierMap)
					case "Length":
						__gong__assignPointer(&inst.Length, rhs, identifierMap)
					case "Width":
						__gong__assignPointer(&inst.Width, rhs, identifierMap)
					case "Radius":
						__gong__assignPointer(&inst.Radius, rhs, identifierMap)
					case "LightingICAOStandard":
						__gong__assignPointer(&inst.LightingICAOStandard, rhs, identifierMap)
					case "SynchronisedLighting":
						__gong__assignPointer(&inst.SynchronisedLighting, rhs, identifierMap)
					case "Marker":
						__gong__assignPointer(&inst.Marker, rhs, identifierMap)
					case "Part":
						__gong__assignSliceOfPointers(&inst.Part, rhs, identifierMap)
					case "HostedPassengerService":
						__gong__assignSliceOfPointers(&inst.HostedPassengerService, rhs, identifierMap)
					case "SupportedGroundLight":
						__gong__assignSliceOfPointers(&inst.SupportedGroundLight, rhs, identifierMap)
					case "HostedNavaidEquipment":
						__gong__assignSliceOfPointers(&inst.HostedNavaidEquipment, rhs, identifierMap)
					case "HostedSpecialNavStation":
						__gong__assignSliceOfPointers(&inst.HostedSpecialNavStation, rhs, identifierMap)
					case "HostedUnit":
						__gong__assignSliceOfPointers(&inst.HostedUnit, rhs, identifierMap)
					case "HostedOrganisation":
						__gong__assignSliceOfPointers(&inst.HostedOrganisation, rhs, identifierMap)
					case "SupportedService":
						__gong__assignSliceOfPointers(&inst.SupportedService, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "LightingAvailability":
						__gong__assignSliceOfPointers(&inst.LightingAvailability, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *VerticalStructureType:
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

type AeronauticalGroundLightTimeSlicePropertyTypeUnmarshaller struct{}

func (u *AeronauticalGroundLightTimeSlicePropertyTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(AeronauticalGroundLightTimeSlicePropertyType), stage, identifier, instanceName, preserveOrder)
}

func (u *AeronauticalGroundLightTimeSlicePropertyTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*AeronauticalGroundLightTimeSlicePropertyType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Owns":
		instance.Owns = GongExtractBool(valueExpr)
	case "AeronauticalGroundLightTimeSlice":
		GongUnmarshallPointer(&instance.AeronauticalGroundLightTimeSlice, valueExpr, identifierMap)
	}
	return nil
}

type AeronauticalGroundLightTimeSliceTypeUnmarshaller struct{}

func (u *AeronauticalGroundLightTimeSliceTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(AeronauticalGroundLightTimeSliceType), stage, identifier, instanceName, preserveOrder)
}

func (u *AeronauticalGroundLightTimeSliceTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*AeronauticalGroundLightTimeSliceType)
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
	case "StructureBeacon":
		GongUnmarshallPointer(&instance.StructureBeacon, valueExpr, identifierMap)
	case "AerodromeBeacon":
		GongUnmarshallPointer(&instance.AerodromeBeacon, valueExpr, identifierMap)
	case "Location":
		GongUnmarshallPointer(&instance.Location, valueExpr, identifierMap)
	case "Annotation":
		GongUnmarshallSliceOfPointers(&instance.Annotation, valueExpr, identifierMap)
	case "Extension":
		GongUnmarshallSliceOfPointers(&instance.Extension, valueExpr, identifierMap)
	}
	return nil
}

type AeronauticalGroundLightTypeUnmarshaller struct{}

func (u *AeronauticalGroundLightTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(AeronauticalGroundLightType), stage, identifier, instanceName, preserveOrder)
}

func (u *AeronauticalGroundLightTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*AeronauticalGroundLightType)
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

type AirportHeliportPropertyTypeUnmarshaller struct{}

func (u *AirportHeliportPropertyTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(AirportHeliportPropertyType), stage, identifier, instanceName, preserveOrder)
}

func (u *AirportHeliportPropertyTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*AirportHeliportPropertyType)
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

type ElevatedCurvePropertyTypeUnmarshaller struct{}

func (u *ElevatedCurvePropertyTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(ElevatedCurvePropertyType), stage, identifier, instanceName, preserveOrder)
}

func (u *ElevatedCurvePropertyTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*ElevatedCurvePropertyType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "NilReason":
		instance.NilReason = GongExtractString(valueExpr)
	case "ElevatedCurve":
		GongUnmarshallPointer(&instance.ElevatedCurve, valueExpr, identifierMap)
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

type ElevatedPointPropertyTypeUnmarshaller struct{}

func (u *ElevatedPointPropertyTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(ElevatedPointPropertyType), stage, identifier, instanceName, preserveOrder)
}

func (u *ElevatedPointPropertyTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*ElevatedPointPropertyType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "NilReason":
		instance.NilReason = GongExtractString(valueExpr)
	case "ElevatedPoint":
		GongUnmarshallPointer(&instance.ElevatedPoint, valueExpr, identifierMap)
	}
	return nil
}

type ElevatedPointTypeUnmarshaller struct{}

func (u *ElevatedPointTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(ElevatedPointType), stage, identifier, instanceName, preserveOrder)
}

func (u *ElevatedPointTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*ElevatedPointType)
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

type ElevatedSurfacePropertyTypeUnmarshaller struct{}

func (u *ElevatedSurfacePropertyTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(ElevatedSurfacePropertyType), stage, identifier, instanceName, preserveOrder)
}

func (u *ElevatedSurfacePropertyTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*ElevatedSurfacePropertyType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "NilReason":
		instance.NilReason = GongExtractString(valueExpr)
	case "ElevatedSurface":
		GongUnmarshallPointer(&instance.ElevatedSurface, valueExpr, identifierMap)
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

type GroundLightSystemPropertyTypeUnmarshaller struct{}

func (u *GroundLightSystemPropertyTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(GroundLightSystemPropertyType), stage, identifier, instanceName, preserveOrder)
}

func (u *GroundLightSystemPropertyTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*GroundLightSystemPropertyType)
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

type LightElementPropertyTypeUnmarshaller struct{}

func (u *LightElementPropertyTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(LightElementPropertyType), stage, identifier, instanceName, preserveOrder)
}

func (u *LightElementPropertyTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*LightElementPropertyType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "NilReason":
		instance.NilReason = GongExtractString(valueExpr)
	case "LightElement":
		GongUnmarshallPointer(&instance.LightElement, valueExpr, identifierMap)
	}
	return nil
}

type LightElementStatusPropertyTypeUnmarshaller struct{}

func (u *LightElementStatusPropertyTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(LightElementStatusPropertyType), stage, identifier, instanceName, preserveOrder)
}

func (u *LightElementStatusPropertyTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*LightElementStatusPropertyType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "NilReason":
		instance.NilReason = GongExtractString(valueExpr)
	case "LightElementStatus":
		GongUnmarshallPointer(&instance.LightElementStatus, valueExpr, identifierMap)
	}
	return nil
}

type LightElementStatusTypeUnmarshaller struct{}

func (u *LightElementStatusTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(LightElementStatusType), stage, identifier, instanceName, preserveOrder)
}

func (u *LightElementStatusTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*LightElementStatusType)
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
	case "Extension":
		GongUnmarshallSliceOfPointers(&instance.Extension, valueExpr, identifierMap)
	}
	return nil
}

type LightElementTypeUnmarshaller struct{}

func (u *LightElementTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(LightElementType), stage, identifier, instanceName, preserveOrder)
}

func (u *LightElementTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*LightElementType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Id":
		instance.Id = GongExtractString(valueExpr)
	case "Description":
		instance.Description = GongExtractString(valueExpr)
	case "Location":
		GongUnmarshallPointer(&instance.Location, valueExpr, identifierMap)
	case "Annotation":
		GongUnmarshallSliceOfPointers(&instance.Annotation, valueExpr, identifierMap)
	case "Availability":
		GongUnmarshallSliceOfPointers(&instance.Availability, valueExpr, identifierMap)
	case "Extension":
		GongUnmarshallSliceOfPointers(&instance.Extension, valueExpr, identifierMap)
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

type MarkerBeaconPropertyTypeUnmarshaller struct{}

func (u *MarkerBeaconPropertyTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(MarkerBeaconPropertyType), stage, identifier, instanceName, preserveOrder)
}

func (u *MarkerBeaconPropertyTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*MarkerBeaconPropertyType)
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

type NavaidEquipmentPropertyTypeUnmarshaller struct{}

func (u *NavaidEquipmentPropertyTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(NavaidEquipmentPropertyType), stage, identifier, instanceName, preserveOrder)
}

func (u *NavaidEquipmentPropertyTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*NavaidEquipmentPropertyType)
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

type ObstacleAreaTimeSlicePropertyTypeUnmarshaller struct{}

func (u *ObstacleAreaTimeSlicePropertyTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(ObstacleAreaTimeSlicePropertyType), stage, identifier, instanceName, preserveOrder)
}

func (u *ObstacleAreaTimeSlicePropertyTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*ObstacleAreaTimeSlicePropertyType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Owns":
		instance.Owns = GongExtractBool(valueExpr)
	case "ObstacleAreaTimeSlice":
		GongUnmarshallPointer(&instance.ObstacleAreaTimeSlice, valueExpr, identifierMap)
	}
	return nil
}

type ObstacleAreaTimeSliceTypeUnmarshaller struct{}

func (u *ObstacleAreaTimeSliceTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(ObstacleAreaTimeSliceType), stage, identifier, instanceName, preserveOrder)
}

func (u *ObstacleAreaTimeSliceTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*ObstacleAreaTimeSliceType)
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
	case "Reference_ownerOrganisation":
		GongUnmarshallPointer(&instance.Reference_ownerOrganisation, valueExpr, identifierMap)
	case "Reference_ownerRunway":
		GongUnmarshallPointer(&instance.Reference_ownerRunway, valueExpr, identifierMap)
	case "Reference_ownerAirport":
		GongUnmarshallPointer(&instance.Reference_ownerAirport, valueExpr, identifierMap)
	case "SurfaceExtent":
		GongUnmarshallPointer(&instance.SurfaceExtent, valueExpr, identifierMap)
	case "Obstacle":
		GongUnmarshallSliceOfPointers(&instance.Obstacle, valueExpr, identifierMap)
	case "Annotation":
		GongUnmarshallSliceOfPointers(&instance.Annotation, valueExpr, identifierMap)
	case "Extension":
		GongUnmarshallSliceOfPointers(&instance.Extension, valueExpr, identifierMap)
	}
	return nil
}

type ObstacleAreaTypeUnmarshaller struct{}

func (u *ObstacleAreaTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(ObstacleAreaType), stage, identifier, instanceName, preserveOrder)
}

func (u *ObstacleAreaTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*ObstacleAreaType)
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

type PassengerServicePropertyTypeUnmarshaller struct{}

func (u *PassengerServicePropertyTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(PassengerServicePropertyType), stage, identifier, instanceName, preserveOrder)
}

func (u *PassengerServicePropertyTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*PassengerServicePropertyType)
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

type PointTypeUnmarshaller struct{}

func (u *PointTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(PointType), stage, identifier, instanceName, preserveOrder)
}

func (u *PointTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*PointType)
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

type RunwayDirectionPropertyTypeUnmarshaller struct{}

func (u *RunwayDirectionPropertyTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(RunwayDirectionPropertyType), stage, identifier, instanceName, preserveOrder)
}

func (u *RunwayDirectionPropertyTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*RunwayDirectionPropertyType)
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

type ServicePropertyTypeUnmarshaller struct{}

func (u *ServicePropertyTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(ServicePropertyType), stage, identifier, instanceName, preserveOrder)
}

func (u *ServicePropertyTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*ServicePropertyType)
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

type SpecialNavigationStationPropertyTypeUnmarshaller struct{}

func (u *SpecialNavigationStationPropertyTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(SpecialNavigationStationPropertyType), stage, identifier, instanceName, preserveOrder)
}

func (u *SpecialNavigationStationPropertyTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*SpecialNavigationStationPropertyType)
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

type UnitPropertyTypeUnmarshaller struct{}

func (u *UnitPropertyTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(UnitPropertyType), stage, identifier, instanceName, preserveOrder)
}

func (u *UnitPropertyTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*UnitPropertyType)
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

type VerticalStructureLightingStatusPropertyTypeUnmarshaller struct{}

func (u *VerticalStructureLightingStatusPropertyTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(VerticalStructureLightingStatusPropertyType), stage, identifier, instanceName, preserveOrder)
}

func (u *VerticalStructureLightingStatusPropertyTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*VerticalStructureLightingStatusPropertyType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "NilReason":
		instance.NilReason = GongExtractString(valueExpr)
	case "VerticalStructureLightingStatus":
		GongUnmarshallPointer(&instance.VerticalStructureLightingStatus, valueExpr, identifierMap)
	}
	return nil
}

type VerticalStructureLightingStatusTypeUnmarshaller struct{}

func (u *VerticalStructureLightingStatusTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(VerticalStructureLightingStatusType), stage, identifier, instanceName, preserveOrder)
}

func (u *VerticalStructureLightingStatusTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*VerticalStructureLightingStatusType)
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
	case "Extension":
		GongUnmarshallSliceOfPointers(&instance.Extension, valueExpr, identifierMap)
	}
	return nil
}

type VerticalStructurePartPropertyTypeUnmarshaller struct{}

func (u *VerticalStructurePartPropertyTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(VerticalStructurePartPropertyType), stage, identifier, instanceName, preserveOrder)
}

func (u *VerticalStructurePartPropertyTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*VerticalStructurePartPropertyType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "NilReason":
		instance.NilReason = GongExtractString(valueExpr)
	case "VerticalStructurePart":
		GongUnmarshallPointer(&instance.VerticalStructurePart, valueExpr, identifierMap)
	}
	return nil
}

type VerticalStructurePartTypeUnmarshaller struct{}

func (u *VerticalStructurePartTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(VerticalStructurePartType), stage, identifier, instanceName, preserveOrder)
}

func (u *VerticalStructurePartTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*VerticalStructurePartType)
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
	case "HorizontalProjection_surfaceExtent":
		GongUnmarshallPointer(&instance.HorizontalProjection_surfaceExtent, valueExpr, identifierMap)
	case "HorizontalProjection_linearExtent":
		GongUnmarshallPointer(&instance.HorizontalProjection_linearExtent, valueExpr, identifierMap)
	case "HorizontalProjection_location":
		GongUnmarshallPointer(&instance.HorizontalProjection_location, valueExpr, identifierMap)
	case "Lighting":
		GongUnmarshallSliceOfPointers(&instance.Lighting, valueExpr, identifierMap)
	case "Extension":
		GongUnmarshallSliceOfPointers(&instance.Extension, valueExpr, identifierMap)
	}
	return nil
}

type VerticalStructurePropertyTypeUnmarshaller struct{}

func (u *VerticalStructurePropertyTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(VerticalStructurePropertyType), stage, identifier, instanceName, preserveOrder)
}

func (u *VerticalStructurePropertyTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*VerticalStructurePropertyType)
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

type VerticalStructureTimeSlicePropertyTypeUnmarshaller struct{}

func (u *VerticalStructureTimeSlicePropertyTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(VerticalStructureTimeSlicePropertyType), stage, identifier, instanceName, preserveOrder)
}

func (u *VerticalStructureTimeSlicePropertyTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*VerticalStructureTimeSlicePropertyType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Owns":
		instance.Owns = GongExtractBool(valueExpr)
	case "VerticalStructureTimeSlice":
		GongUnmarshallPointer(&instance.VerticalStructureTimeSlice, valueExpr, identifierMap)
	}
	return nil
}

type VerticalStructureTimeSliceTypeUnmarshaller struct{}

func (u *VerticalStructureTimeSliceTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(VerticalStructureTimeSliceType), stage, identifier, instanceName, preserveOrder)
}

func (u *VerticalStructureTimeSliceTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*VerticalStructureTimeSliceType)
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
	case "Marker":
		GongUnmarshallPointer(&instance.Marker, valueExpr, identifierMap)
	case "Part":
		GongUnmarshallSliceOfPointers(&instance.Part, valueExpr, identifierMap)
	case "HostedPassengerService":
		GongUnmarshallSliceOfPointers(&instance.HostedPassengerService, valueExpr, identifierMap)
	case "SupportedGroundLight":
		GongUnmarshallSliceOfPointers(&instance.SupportedGroundLight, valueExpr, identifierMap)
	case "HostedNavaidEquipment":
		GongUnmarshallSliceOfPointers(&instance.HostedNavaidEquipment, valueExpr, identifierMap)
	case "HostedSpecialNavStation":
		GongUnmarshallSliceOfPointers(&instance.HostedSpecialNavStation, valueExpr, identifierMap)
	case "HostedUnit":
		GongUnmarshallSliceOfPointers(&instance.HostedUnit, valueExpr, identifierMap)
	case "HostedOrganisation":
		GongUnmarshallSliceOfPointers(&instance.HostedOrganisation, valueExpr, identifierMap)
	case "SupportedService":
		GongUnmarshallSliceOfPointers(&instance.SupportedService, valueExpr, identifierMap)
	case "Annotation":
		GongUnmarshallSliceOfPointers(&instance.Annotation, valueExpr, identifierMap)
	case "LightingAvailability":
		GongUnmarshallSliceOfPointers(&instance.LightingAvailability, valueExpr, identifierMap)
	case "Extension":
		GongUnmarshallSliceOfPointers(&instance.Extension, valueExpr, identifierMap)
	}
	return nil
}

type VerticalStructureTypeUnmarshaller struct{}

func (u *VerticalStructureTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(VerticalStructureType), stage, identifier, instanceName, preserveOrder)
}

func (u *VerticalStructureTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*VerticalStructureType)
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
