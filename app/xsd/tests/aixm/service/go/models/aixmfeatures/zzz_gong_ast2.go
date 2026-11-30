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
	"github.com/fullstack-lang/gong/app/xsd/tests/aixm/service/go/models/aixmdatatypes"
	"github.com/fullstack-lang/gong/app/xsd/tests/aixm/service/go/models/aixmabstractgmlobjecttypes"
	"github.com/fullstack-lang/gong/app/xsd/tests/aixm/service/go/models/gml"
	"github.com/fullstack-lang/gong/app/xsd/tests/aixm/service/go/models/xlink"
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
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeAircraftGroundServiceType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeAviationStandardsType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeCommunicationChannelType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeCommunicationDirectionType]() {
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
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeFacilityRankingType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeFireFightingType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeFlightDestinationType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeFlightRuleType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeFuelType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeIntensityStandByType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeLanguageType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeLevelSeriesType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeLevelTableDesignatorType]() {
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
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeMilitaryOperationsType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeNitrogenType]() {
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
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeOilType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeOrganisationDesignatorType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeOrganisationHierarchyType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeOrganisationType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeOxygenType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodePassengerServiceType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodePilotControlledLightingType]() {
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
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeRadioEmissionType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeServiceATCType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeServiceATFMType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeServiceGroundControlType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeServiceInformationType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeServiceSARType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeSpecialDateType]() {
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
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeStatusServiceType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeSystemActivationType]() {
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
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeUnitDependencyType]() {
			if exp := tmpStage.AixmdatatypesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmdatatypesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmdatatypesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmdatatypesStage, 1000000+ord)
				stage.AixmdatatypesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.CodeUnitType]() {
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
		for _, inst := range tmpStage.AixmdatatypesStage.GetInstancesByOrder[*aixmdatatypes.NoNumberType]() {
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
		for _, inst := range tmpStage.GetInstancesByOrder[*A_extension_15]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*A_extension_16]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*A_extension_17]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*A_extension_18]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*A_extension_19]() {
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
		for _, inst := range tmpStage.GetInstancesByOrder[*A_extension_20]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*A_extension_21]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*A_extension_22]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*A_extension_23]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*A_extension_24]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*A_extension_25]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*A_extension_26]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*A_extension_27]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*A_extension_28]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*A_extension_29]() {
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
		for _, inst := range tmpStage.GetInstancesByOrder[*A_extension_30]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*A_extension_31]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*A_extension_32]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*A_extension_33]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*A_extension_34]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*A_extension_35]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*A_extension_36]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*A_extension_37]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*A_extension_38]() {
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
		for _, inst := range tmpStage.GetInstancesByOrder[*AbstractAirportGroundServiceType]() {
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
		for _, inst := range tmpStage.GetInstancesByOrder[*AbstractServiceType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*AbstractTrafficSeparationServiceType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*AerialRefuellingPropertyType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*AirTrafficControlServiceTimeSlicePropertyType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*AirTrafficControlServiceTimeSliceType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*AirTrafficControlServiceType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*AirTrafficManagementServiceTimeSlicePropertyType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*AirTrafficManagementServiceTimeSliceType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*AirTrafficManagementServiceType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*AircraftGroundServiceTimeSlicePropertyType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*AircraftGroundServiceTimeSliceType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*AircraftGroundServiceType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*AirportClearanceServiceTimeSlicePropertyType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*AirportClearanceServiceTimeSliceType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*AirportClearanceServiceType]() {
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
		for _, inst := range tmpStage.GetInstancesByOrder[*AirportSuppliesServiceTimeSlicePropertyType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*AirportSuppliesServiceTimeSliceType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*AirportSuppliesServiceType]() {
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
		for _, inst := range tmpStage.GetInstancesByOrder[*CallsignDetailPropertyType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*CallsignDetailType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*ContactInformationPropertyType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*ContactInformationType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*DesignatedPointPropertyType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*DirectionFinderPropertyType]() {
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
		for _, inst := range tmpStage.GetInstancesByOrder[*FireFightingServiceTimeSlicePropertyType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*FireFightingServiceTimeSliceType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*FireFightingServiceType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*FuelPropertyType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*FuelType]() {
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
		for _, inst := range tmpStage.GetInstancesByOrder[*GroundTrafficControlServiceTimeSlicePropertyType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*GroundTrafficControlServiceTimeSliceType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*GroundTrafficControlServiceType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*HoldingPatternPropertyType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*InformationServiceTimeSlicePropertyType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*InformationServiceTimeSliceType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*InformationServiceType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*LightActivationPropertyType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*LightActivationType]() {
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
		for _, inst := range tmpStage.GetInstancesByOrder[*NavaidPropertyType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*NitrogenPropertyType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*NitrogenType]() {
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
		for _, inst := range tmpStage.GetInstancesByOrder[*OilPropertyType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*OilType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*OnlineContactPropertyType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*OnlineContactType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*OrganisationAuthorityAssociationPropertyType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*OrganisationAuthorityAssociationType]() {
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
		for _, inst := range tmpStage.GetInstancesByOrder[*OrganisationAuthorityTimeSlicePropertyType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*OrganisationAuthorityTimeSliceType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*OrganisationAuthorityType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*OxygenPropertyType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*OxygenType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*PassengerServiceTimeSlicePropertyType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*PassengerServiceTimeSliceType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*PassengerServiceType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*PilotControlledLightingTimeSlicePropertyType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*PilotControlledLightingTimeSliceType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*PilotControlledLightingType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*PointPropertyType]() {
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
		for _, inst := range tmpStage.GetInstancesByOrder[*PostalAddressPropertyType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*PostalAddressType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*ProcedurePropertyType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*RadioCommunicationChannelPropertyType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*RadioCommunicationChannelTimeSlicePropertyType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*RadioCommunicationChannelTimeSliceType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*RadioCommunicationChannelType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*RadioCommunicationOperationalStatusPropertyType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*RadioCommunicationOperationalStatusType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*RoutePortionPropertyType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*RoutePortionType]() {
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
		for _, inst := range tmpStage.GetInstancesByOrder[*RunwayCentrelinePointPropertyType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*SearchRescueServiceTimeSlicePropertyType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*SearchRescueServiceTimeSliceType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*SearchRescueServiceType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*ServiceOperationalStatusPropertyType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*ServiceOperationalStatusType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*SpecialDateTimeSlicePropertyType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*SpecialDateTimeSliceType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*SpecialDateType]() {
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
		for _, inst := range tmpStage.GetInstancesByOrder[*StandardLevelColumnTimeSlicePropertyType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*StandardLevelColumnTimeSliceType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*StandardLevelColumnType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*StandardLevelPropertyType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*StandardLevelSectorTimeSlicePropertyType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*StandardLevelSectorTimeSliceType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*StandardLevelSectorType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*StandardLevelTablePropertyType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*StandardLevelTableTimeSlicePropertyType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*StandardLevelTableTimeSliceType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*StandardLevelTableType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*StandardLevelType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*TelephoneContactPropertyType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*TelephoneContactType]() {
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
		for _, inst := range tmpStage.GetInstancesByOrder[*TouchDownLiftOffPropertyType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*UnitAvailabilityPropertyType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*UnitAvailabilityType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*UnitDependencyPropertyType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*UnitDependencyType]() {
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
		for _, inst := range tmpStage.GetInstancesByOrder[*UnitTimeSlicePropertyType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*UnitTimeSliceType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*UnitType]() {
			if exp := tmpStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.IsExternalInstance(inst) {
				ord := tmpStage.GetOrder(inst)
				inst.StagePreserveOrder(stage, 1000000+ord)
				stage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.GetInstancesByOrder[*VORPropertyType]() {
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
		"github.com/fullstack-lang/gong/app/xsd/tests/aixm/service/go/models/xlink": true,
		"github.com/fullstack-lang/gong/app/xsd/tests/aixm/service/go/models/gml": true,
		"github.com/fullstack-lang/gong/app/xsd/tests/aixm/service/go/models/aixmabstractgmlobjecttypes": true,
		"github.com/fullstack-lang/gong/app/xsd/tests/aixm/service/go/models/aixmdatatypes": true,
		"github.com/fullstack-lang/gong/app/xsd/tests/aixm/service/go/models/aixmfeatures": true,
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
		case "github.com/fullstack-lang/gong/app/xsd/tests/aixm/service/go/models/xlink":
			aliasToCanonical[alias] = "xlink"
		case "github.com/fullstack-lang/gong/app/xsd/tests/aixm/service/go/models/gml":
			aliasToCanonical[alias] = "gml"
		case "github.com/fullstack-lang/gong/app/xsd/tests/aixm/service/go/models/aixmabstractgmlobjecttypes":
			aliasToCanonical[alias] = "aixmabstractgmlobjecttypes"
		case "github.com/fullstack-lang/gong/app/xsd/tests/aixm/service/go/models/aixmdatatypes":
			aliasToCanonical[alias] = "aixmdatatypes"
		case "github.com/fullstack-lang/gong/app/xsd/tests/aixm/service/go/models/aixmfeatures":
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
			case "CodeAircraftGroundServiceType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeAircraftGroundServiceTypeOrder {
							stage.AixmdatatypesStage.CodeAircraftGroundServiceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeAircraftGroundServiceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeAviationStandardsType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeAviationStandardsTypeOrder {
							stage.AixmdatatypesStage.CodeAviationStandardsTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeAviationStandardsType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeCommunicationChannelType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeCommunicationChannelTypeOrder {
							stage.AixmdatatypesStage.CodeCommunicationChannelTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeCommunicationChannelType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeCommunicationDirectionType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeCommunicationDirectionTypeOrder {
							stage.AixmdatatypesStage.CodeCommunicationDirectionTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeCommunicationDirectionType)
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
			case "CodeFacilityRankingType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeFacilityRankingTypeOrder {
							stage.AixmdatatypesStage.CodeFacilityRankingTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeFacilityRankingType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeFireFightingType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeFireFightingTypeOrder {
							stage.AixmdatatypesStage.CodeFireFightingTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeFireFightingType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeFlightDestinationType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeFlightDestinationTypeOrder {
							stage.AixmdatatypesStage.CodeFlightDestinationTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeFlightDestinationType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeFlightRuleType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeFlightRuleTypeOrder {
							stage.AixmdatatypesStage.CodeFlightRuleTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeFlightRuleType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeFuelType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeFuelTypeOrder {
							stage.AixmdatatypesStage.CodeFuelTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeFuelType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeIntensityStandByType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeIntensityStandByTypeOrder {
							stage.AixmdatatypesStage.CodeIntensityStandByTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeIntensityStandByType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeLanguageType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeLanguageTypeOrder {
							stage.AixmdatatypesStage.CodeLanguageTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeLanguageType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeLevelSeriesType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeLevelSeriesTypeOrder {
							stage.AixmdatatypesStage.CodeLevelSeriesTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeLevelSeriesType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeLevelTableDesignatorType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeLevelTableDesignatorTypeOrder {
							stage.AixmdatatypesStage.CodeLevelTableDesignatorTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeLevelTableDesignatorType)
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
			case "CodeNitrogenType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeNitrogenTypeOrder {
							stage.AixmdatatypesStage.CodeNitrogenTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeNitrogenType)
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
			case "CodeOilType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeOilTypeOrder {
							stage.AixmdatatypesStage.CodeOilTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeOilType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeOrganisationDesignatorType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeOrganisationDesignatorTypeOrder {
							stage.AixmdatatypesStage.CodeOrganisationDesignatorTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeOrganisationDesignatorType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeOrganisationHierarchyType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeOrganisationHierarchyTypeOrder {
							stage.AixmdatatypesStage.CodeOrganisationHierarchyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeOrganisationHierarchyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeOrganisationType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeOrganisationTypeOrder {
							stage.AixmdatatypesStage.CodeOrganisationTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeOrganisationType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeOxygenType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeOxygenTypeOrder {
							stage.AixmdatatypesStage.CodeOxygenTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeOxygenType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodePassengerServiceType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodePassengerServiceTypeOrder {
							stage.AixmdatatypesStage.CodePassengerServiceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodePassengerServiceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodePilotControlledLightingType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodePilotControlledLightingTypeOrder {
							stage.AixmdatatypesStage.CodePilotControlledLightingTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodePilotControlledLightingType)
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
			case "CodeServiceATCType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeServiceATCTypeOrder {
							stage.AixmdatatypesStage.CodeServiceATCTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeServiceATCType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeServiceATFMType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeServiceATFMTypeOrder {
							stage.AixmdatatypesStage.CodeServiceATFMTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeServiceATFMType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeServiceGroundControlType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeServiceGroundControlTypeOrder {
							stage.AixmdatatypesStage.CodeServiceGroundControlTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeServiceGroundControlType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeServiceInformationType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeServiceInformationTypeOrder {
							stage.AixmdatatypesStage.CodeServiceInformationTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeServiceInformationType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeServiceSARType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeServiceSARTypeOrder {
							stage.AixmdatatypesStage.CodeServiceSARTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeServiceSARType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeSpecialDateType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeSpecialDateTypeOrder {
							stage.AixmdatatypesStage.CodeSpecialDateTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeSpecialDateType)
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
			case "CodeStatusServiceType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeStatusServiceTypeOrder {
							stage.AixmdatatypesStage.CodeStatusServiceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeStatusServiceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeSystemActivationType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeSystemActivationTypeOrder {
							stage.AixmdatatypesStage.CodeSystemActivationTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeSystemActivationType)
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
			case "CodeUnitDependencyType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeUnitDependencyTypeOrder {
							stage.AixmdatatypesStage.CodeUnitDependencyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeUnitDependencyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CodeUnitType":
				if ev.IsTombstone {
					if stage.AixmdatatypesStage != nil {
						stage.AixmdatatypesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmdatatypesStage.CodeUnitTypeOrder {
							stage.AixmdatatypesStage.CodeUnitTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmdatatypes.CodeUnitType)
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
			case "A_extension_15":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.A_extension_15Order {
							stage.A_extension_15Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(A_extension_15)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "A_extension_16":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.A_extension_16Order {
							stage.A_extension_16Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(A_extension_16)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "A_extension_17":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.A_extension_17Order {
							stage.A_extension_17Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(A_extension_17)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "A_extension_18":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.A_extension_18Order {
							stage.A_extension_18Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(A_extension_18)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "A_extension_19":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.A_extension_19Order {
							stage.A_extension_19Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(A_extension_19)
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
			case "A_extension_20":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.A_extension_20Order {
							stage.A_extension_20Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(A_extension_20)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "A_extension_21":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.A_extension_21Order {
							stage.A_extension_21Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(A_extension_21)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "A_extension_22":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.A_extension_22Order {
							stage.A_extension_22Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(A_extension_22)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "A_extension_23":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.A_extension_23Order {
							stage.A_extension_23Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(A_extension_23)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "A_extension_24":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.A_extension_24Order {
							stage.A_extension_24Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(A_extension_24)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "A_extension_25":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.A_extension_25Order {
							stage.A_extension_25Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(A_extension_25)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "A_extension_26":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.A_extension_26Order {
							stage.A_extension_26Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(A_extension_26)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "A_extension_27":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.A_extension_27Order {
							stage.A_extension_27Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(A_extension_27)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "A_extension_28":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.A_extension_28Order {
							stage.A_extension_28Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(A_extension_28)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "A_extension_29":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.A_extension_29Order {
							stage.A_extension_29Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(A_extension_29)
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
			case "A_extension_30":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.A_extension_30Order {
							stage.A_extension_30Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(A_extension_30)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "A_extension_31":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.A_extension_31Order {
							stage.A_extension_31Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(A_extension_31)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "A_extension_32":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.A_extension_32Order {
							stage.A_extension_32Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(A_extension_32)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "A_extension_33":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.A_extension_33Order {
							stage.A_extension_33Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(A_extension_33)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "A_extension_34":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.A_extension_34Order {
							stage.A_extension_34Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(A_extension_34)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "A_extension_35":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.A_extension_35Order {
							stage.A_extension_35Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(A_extension_35)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "A_extension_36":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.A_extension_36Order {
							stage.A_extension_36Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(A_extension_36)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "A_extension_37":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.A_extension_37Order {
							stage.A_extension_37Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(A_extension_37)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "A_extension_38":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.A_extension_38Order {
							stage.A_extension_38Order = ev.Order + 1
						}
					}
				} else {
					ptr := new(A_extension_38)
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
			case "AbstractAirportGroundServiceType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AbstractAirportGroundServiceTypeOrder {
							stage.AbstractAirportGroundServiceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(AbstractAirportGroundServiceType)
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
			case "AbstractServiceType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AbstractServiceTypeOrder {
							stage.AbstractServiceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(AbstractServiceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AbstractTrafficSeparationServiceType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AbstractTrafficSeparationServiceTypeOrder {
							stage.AbstractTrafficSeparationServiceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(AbstractTrafficSeparationServiceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AerialRefuellingPropertyType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AerialRefuellingPropertyTypeOrder {
							stage.AerialRefuellingPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(AerialRefuellingPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AirTrafficControlServiceTimeSlicePropertyType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AirTrafficControlServiceTimeSlicePropertyTypeOrder {
							stage.AirTrafficControlServiceTimeSlicePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(AirTrafficControlServiceTimeSlicePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AirTrafficControlServiceTimeSliceType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AirTrafficControlServiceTimeSliceTypeOrder {
							stage.AirTrafficControlServiceTimeSliceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(AirTrafficControlServiceTimeSliceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AirTrafficControlServiceType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AirTrafficControlServiceTypeOrder {
							stage.AirTrafficControlServiceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(AirTrafficControlServiceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AirTrafficManagementServiceTimeSlicePropertyType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AirTrafficManagementServiceTimeSlicePropertyTypeOrder {
							stage.AirTrafficManagementServiceTimeSlicePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(AirTrafficManagementServiceTimeSlicePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AirTrafficManagementServiceTimeSliceType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AirTrafficManagementServiceTimeSliceTypeOrder {
							stage.AirTrafficManagementServiceTimeSliceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(AirTrafficManagementServiceTimeSliceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AirTrafficManagementServiceType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AirTrafficManagementServiceTypeOrder {
							stage.AirTrafficManagementServiceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(AirTrafficManagementServiceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AircraftGroundServiceTimeSlicePropertyType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AircraftGroundServiceTimeSlicePropertyTypeOrder {
							stage.AircraftGroundServiceTimeSlicePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(AircraftGroundServiceTimeSlicePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AircraftGroundServiceTimeSliceType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AircraftGroundServiceTimeSliceTypeOrder {
							stage.AircraftGroundServiceTimeSliceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(AircraftGroundServiceTimeSliceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AircraftGroundServiceType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AircraftGroundServiceTypeOrder {
							stage.AircraftGroundServiceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(AircraftGroundServiceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AirportClearanceServiceTimeSlicePropertyType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AirportClearanceServiceTimeSlicePropertyTypeOrder {
							stage.AirportClearanceServiceTimeSlicePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(AirportClearanceServiceTimeSlicePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AirportClearanceServiceTimeSliceType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AirportClearanceServiceTimeSliceTypeOrder {
							stage.AirportClearanceServiceTimeSliceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(AirportClearanceServiceTimeSliceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AirportClearanceServiceType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AirportClearanceServiceTypeOrder {
							stage.AirportClearanceServiceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(AirportClearanceServiceType)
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
			case "AirportSuppliesServiceTimeSlicePropertyType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AirportSuppliesServiceTimeSlicePropertyTypeOrder {
							stage.AirportSuppliesServiceTimeSlicePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(AirportSuppliesServiceTimeSlicePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AirportSuppliesServiceTimeSliceType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AirportSuppliesServiceTimeSliceTypeOrder {
							stage.AirportSuppliesServiceTimeSliceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(AirportSuppliesServiceTimeSliceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AirportSuppliesServiceType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AirportSuppliesServiceTypeOrder {
							stage.AirportSuppliesServiceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(AirportSuppliesServiceType)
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
			case "CallsignDetailPropertyType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.CallsignDetailPropertyTypeOrder {
							stage.CallsignDetailPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(CallsignDetailPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CallsignDetailType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.CallsignDetailTypeOrder {
							stage.CallsignDetailTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(CallsignDetailType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ContactInformationPropertyType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.ContactInformationPropertyTypeOrder {
							stage.ContactInformationPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(ContactInformationPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ContactInformationType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.ContactInformationTypeOrder {
							stage.ContactInformationTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(ContactInformationType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "DesignatedPointPropertyType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.DesignatedPointPropertyTypeOrder {
							stage.DesignatedPointPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(DesignatedPointPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "DirectionFinderPropertyType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.DirectionFinderPropertyTypeOrder {
							stage.DirectionFinderPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(DirectionFinderPropertyType)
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
			case "FireFightingServiceTimeSlicePropertyType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.FireFightingServiceTimeSlicePropertyTypeOrder {
							stage.FireFightingServiceTimeSlicePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(FireFightingServiceTimeSlicePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "FireFightingServiceTimeSliceType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.FireFightingServiceTimeSliceTypeOrder {
							stage.FireFightingServiceTimeSliceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(FireFightingServiceTimeSliceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "FireFightingServiceType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.FireFightingServiceTypeOrder {
							stage.FireFightingServiceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(FireFightingServiceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "FuelPropertyType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.FuelPropertyTypeOrder {
							stage.FuelPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(FuelPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "FuelType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.FuelTypeOrder {
							stage.FuelTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(FuelType)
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
			case "GroundTrafficControlServiceTimeSlicePropertyType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.GroundTrafficControlServiceTimeSlicePropertyTypeOrder {
							stage.GroundTrafficControlServiceTimeSlicePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(GroundTrafficControlServiceTimeSlicePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "GroundTrafficControlServiceTimeSliceType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.GroundTrafficControlServiceTimeSliceTypeOrder {
							stage.GroundTrafficControlServiceTimeSliceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(GroundTrafficControlServiceTimeSliceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "GroundTrafficControlServiceType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.GroundTrafficControlServiceTypeOrder {
							stage.GroundTrafficControlServiceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(GroundTrafficControlServiceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "HoldingPatternPropertyType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.HoldingPatternPropertyTypeOrder {
							stage.HoldingPatternPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(HoldingPatternPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "InformationServiceTimeSlicePropertyType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.InformationServiceTimeSlicePropertyTypeOrder {
							stage.InformationServiceTimeSlicePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(InformationServiceTimeSlicePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "InformationServiceTimeSliceType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.InformationServiceTimeSliceTypeOrder {
							stage.InformationServiceTimeSliceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(InformationServiceTimeSliceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "InformationServiceType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.InformationServiceTypeOrder {
							stage.InformationServiceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(InformationServiceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "LightActivationPropertyType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.LightActivationPropertyTypeOrder {
							stage.LightActivationPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(LightActivationPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "LightActivationType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.LightActivationTypeOrder {
							stage.LightActivationTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(LightActivationType)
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
			case "NavaidPropertyType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.NavaidPropertyTypeOrder {
							stage.NavaidPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(NavaidPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "NitrogenPropertyType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.NitrogenPropertyTypeOrder {
							stage.NitrogenPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(NitrogenPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "NitrogenType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.NitrogenTypeOrder {
							stage.NitrogenTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(NitrogenType)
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
			case "OilPropertyType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.OilPropertyTypeOrder {
							stage.OilPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(OilPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "OilType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.OilTypeOrder {
							stage.OilTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(OilType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "OnlineContactPropertyType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.OnlineContactPropertyTypeOrder {
							stage.OnlineContactPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(OnlineContactPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "OnlineContactType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.OnlineContactTypeOrder {
							stage.OnlineContactTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(OnlineContactType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "OrganisationAuthorityAssociationPropertyType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.OrganisationAuthorityAssociationPropertyTypeOrder {
							stage.OrganisationAuthorityAssociationPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(OrganisationAuthorityAssociationPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "OrganisationAuthorityAssociationType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.OrganisationAuthorityAssociationTypeOrder {
							stage.OrganisationAuthorityAssociationTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(OrganisationAuthorityAssociationType)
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
			case "OrganisationAuthorityTimeSlicePropertyType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.OrganisationAuthorityTimeSlicePropertyTypeOrder {
							stage.OrganisationAuthorityTimeSlicePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(OrganisationAuthorityTimeSlicePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "OrganisationAuthorityTimeSliceType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.OrganisationAuthorityTimeSliceTypeOrder {
							stage.OrganisationAuthorityTimeSliceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(OrganisationAuthorityTimeSliceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "OrganisationAuthorityType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.OrganisationAuthorityTypeOrder {
							stage.OrganisationAuthorityTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(OrganisationAuthorityType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "OxygenPropertyType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.OxygenPropertyTypeOrder {
							stage.OxygenPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(OxygenPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "OxygenType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.OxygenTypeOrder {
							stage.OxygenTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(OxygenType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "PassengerServiceTimeSlicePropertyType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.PassengerServiceTimeSlicePropertyTypeOrder {
							stage.PassengerServiceTimeSlicePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(PassengerServiceTimeSlicePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "PassengerServiceTimeSliceType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.PassengerServiceTimeSliceTypeOrder {
							stage.PassengerServiceTimeSliceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(PassengerServiceTimeSliceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "PassengerServiceType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.PassengerServiceTypeOrder {
							stage.PassengerServiceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(PassengerServiceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "PilotControlledLightingTimeSlicePropertyType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.PilotControlledLightingTimeSlicePropertyTypeOrder {
							stage.PilotControlledLightingTimeSlicePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(PilotControlledLightingTimeSlicePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "PilotControlledLightingTimeSliceType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.PilotControlledLightingTimeSliceTypeOrder {
							stage.PilotControlledLightingTimeSliceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(PilotControlledLightingTimeSliceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "PilotControlledLightingType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.PilotControlledLightingTypeOrder {
							stage.PilotControlledLightingTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(PilotControlledLightingType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "PointPropertyType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.PointPropertyTypeOrder {
							stage.PointPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(PointPropertyType)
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
			case "PostalAddressPropertyType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.PostalAddressPropertyTypeOrder {
							stage.PostalAddressPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(PostalAddressPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "PostalAddressType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.PostalAddressTypeOrder {
							stage.PostalAddressTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(PostalAddressType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ProcedurePropertyType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.ProcedurePropertyTypeOrder {
							stage.ProcedurePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(ProcedurePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "RadioCommunicationChannelPropertyType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.RadioCommunicationChannelPropertyTypeOrder {
							stage.RadioCommunicationChannelPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(RadioCommunicationChannelPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "RadioCommunicationChannelTimeSlicePropertyType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.RadioCommunicationChannelTimeSlicePropertyTypeOrder {
							stage.RadioCommunicationChannelTimeSlicePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(RadioCommunicationChannelTimeSlicePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "RadioCommunicationChannelTimeSliceType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.RadioCommunicationChannelTimeSliceTypeOrder {
							stage.RadioCommunicationChannelTimeSliceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(RadioCommunicationChannelTimeSliceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "RadioCommunicationChannelType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.RadioCommunicationChannelTypeOrder {
							stage.RadioCommunicationChannelTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(RadioCommunicationChannelType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "RadioCommunicationOperationalStatusPropertyType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.RadioCommunicationOperationalStatusPropertyTypeOrder {
							stage.RadioCommunicationOperationalStatusPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(RadioCommunicationOperationalStatusPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "RadioCommunicationOperationalStatusType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.RadioCommunicationOperationalStatusTypeOrder {
							stage.RadioCommunicationOperationalStatusTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(RadioCommunicationOperationalStatusType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "RoutePortionPropertyType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.RoutePortionPropertyTypeOrder {
							stage.RoutePortionPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(RoutePortionPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "RoutePortionType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.RoutePortionTypeOrder {
							stage.RoutePortionTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(RoutePortionType)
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
			case "RunwayCentrelinePointPropertyType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.RunwayCentrelinePointPropertyTypeOrder {
							stage.RunwayCentrelinePointPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(RunwayCentrelinePointPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "SearchRescueServiceTimeSlicePropertyType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.SearchRescueServiceTimeSlicePropertyTypeOrder {
							stage.SearchRescueServiceTimeSlicePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(SearchRescueServiceTimeSlicePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "SearchRescueServiceTimeSliceType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.SearchRescueServiceTimeSliceTypeOrder {
							stage.SearchRescueServiceTimeSliceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(SearchRescueServiceTimeSliceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "SearchRescueServiceType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.SearchRescueServiceTypeOrder {
							stage.SearchRescueServiceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(SearchRescueServiceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ServiceOperationalStatusPropertyType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.ServiceOperationalStatusPropertyTypeOrder {
							stage.ServiceOperationalStatusPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(ServiceOperationalStatusPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ServiceOperationalStatusType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.ServiceOperationalStatusTypeOrder {
							stage.ServiceOperationalStatusTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(ServiceOperationalStatusType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "SpecialDateTimeSlicePropertyType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.SpecialDateTimeSlicePropertyTypeOrder {
							stage.SpecialDateTimeSlicePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(SpecialDateTimeSlicePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "SpecialDateTimeSliceType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.SpecialDateTimeSliceTypeOrder {
							stage.SpecialDateTimeSliceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(SpecialDateTimeSliceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "SpecialDateType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.SpecialDateTypeOrder {
							stage.SpecialDateTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(SpecialDateType)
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
			case "StandardLevelColumnTimeSlicePropertyType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.StandardLevelColumnTimeSlicePropertyTypeOrder {
							stage.StandardLevelColumnTimeSlicePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(StandardLevelColumnTimeSlicePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "StandardLevelColumnTimeSliceType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.StandardLevelColumnTimeSliceTypeOrder {
							stage.StandardLevelColumnTimeSliceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(StandardLevelColumnTimeSliceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "StandardLevelColumnType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.StandardLevelColumnTypeOrder {
							stage.StandardLevelColumnTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(StandardLevelColumnType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "StandardLevelPropertyType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.StandardLevelPropertyTypeOrder {
							stage.StandardLevelPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(StandardLevelPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "StandardLevelSectorTimeSlicePropertyType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.StandardLevelSectorTimeSlicePropertyTypeOrder {
							stage.StandardLevelSectorTimeSlicePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(StandardLevelSectorTimeSlicePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "StandardLevelSectorTimeSliceType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.StandardLevelSectorTimeSliceTypeOrder {
							stage.StandardLevelSectorTimeSliceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(StandardLevelSectorTimeSliceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "StandardLevelSectorType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.StandardLevelSectorTypeOrder {
							stage.StandardLevelSectorTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(StandardLevelSectorType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "StandardLevelTablePropertyType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.StandardLevelTablePropertyTypeOrder {
							stage.StandardLevelTablePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(StandardLevelTablePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "StandardLevelTableTimeSlicePropertyType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.StandardLevelTableTimeSlicePropertyTypeOrder {
							stage.StandardLevelTableTimeSlicePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(StandardLevelTableTimeSlicePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "StandardLevelTableTimeSliceType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.StandardLevelTableTimeSliceTypeOrder {
							stage.StandardLevelTableTimeSliceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(StandardLevelTableTimeSliceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "StandardLevelTableType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.StandardLevelTableTypeOrder {
							stage.StandardLevelTableTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(StandardLevelTableType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "StandardLevelType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.StandardLevelTypeOrder {
							stage.StandardLevelTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(StandardLevelType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "TelephoneContactPropertyType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.TelephoneContactPropertyTypeOrder {
							stage.TelephoneContactPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(TelephoneContactPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "TelephoneContactType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.TelephoneContactTypeOrder {
							stage.TelephoneContactTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(TelephoneContactType)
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
			case "TouchDownLiftOffPropertyType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.TouchDownLiftOffPropertyTypeOrder {
							stage.TouchDownLiftOffPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(TouchDownLiftOffPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "UnitAvailabilityPropertyType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.UnitAvailabilityPropertyTypeOrder {
							stage.UnitAvailabilityPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(UnitAvailabilityPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "UnitAvailabilityType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.UnitAvailabilityTypeOrder {
							stage.UnitAvailabilityTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(UnitAvailabilityType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "UnitDependencyPropertyType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.UnitDependencyPropertyTypeOrder {
							stage.UnitDependencyPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(UnitDependencyPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "UnitDependencyType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.UnitDependencyTypeOrder {
							stage.UnitDependencyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(UnitDependencyType)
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
			case "UnitTimeSlicePropertyType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.UnitTimeSlicePropertyTypeOrder {
							stage.UnitTimeSlicePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(UnitTimeSlicePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "UnitTimeSliceType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.UnitTimeSliceTypeOrder {
							stage.UnitTimeSliceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(UnitTimeSliceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "UnitType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.UnitTypeOrder {
							stage.UnitTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(UnitType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage != nil {
						stage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "VORPropertyType":
				if ev.IsTombstone {
					if stage != nil {
						stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.VORPropertyTypeOrder {
							stage.VORPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(VORPropertyType)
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
		case *aixmdatatypes.CodeAircraftGroundServiceType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeAviationStandardsType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeCommunicationChannelType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeCommunicationDirectionType:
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
		case *aixmdatatypes.CodeFacilityRankingType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeFireFightingType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeFlightDestinationType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeFlightRuleType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeFuelType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeIntensityStandByType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeLanguageType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeLevelSeriesType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeLevelTableDesignatorType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeLightIntensityType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeMilitaryOperationsType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeNitrogenType:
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
		case *aixmdatatypes.CodeOilType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeOrganisationDesignatorType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeOrganisationHierarchyType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeOrganisationType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeOxygenType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodePassengerServiceType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodePilotControlledLightingType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeRVSMType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeRadioEmissionType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeServiceATCType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeServiceATFMType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeServiceGroundControlType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeServiceInformationType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeServiceSARType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeSpecialDateType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeStatusOperationsType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeStatusServiceType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeSystemActivationType:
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
		case *aixmdatatypes.CodeUnitDependencyType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeUnitType:
			if stage.AixmdatatypesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmdatatypesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmdatatypes.CodeVerticalDatumType:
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
		case *aixmdatatypes.NoNumberType:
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
		case *A_extension_15:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *A_extension_16:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *A_extension_17:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *A_extension_18:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *A_extension_19:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *A_extension_2:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *A_extension_20:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *A_extension_21:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *A_extension_22:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *A_extension_23:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *A_extension_24:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *A_extension_25:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *A_extension_26:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *A_extension_27:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *A_extension_28:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *A_extension_29:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *A_extension_3:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *A_extension_30:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *A_extension_31:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *A_extension_32:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *A_extension_33:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *A_extension_34:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *A_extension_35:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *A_extension_36:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *A_extension_37:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *A_extension_38:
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
		case *AbstractAirportGroundServiceType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *AbstractPropertiesWithScheduleType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *AbstractServiceType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *AbstractTrafficSeparationServiceType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *AerialRefuellingPropertyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *AirTrafficControlServiceTimeSlicePropertyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *AirTrafficControlServiceTimeSliceType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *AirTrafficControlServiceType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *AirTrafficManagementServiceTimeSlicePropertyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *AirTrafficManagementServiceTimeSliceType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *AirTrafficManagementServiceType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *AircraftGroundServiceTimeSlicePropertyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *AircraftGroundServiceTimeSliceType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *AircraftGroundServiceType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *AirportClearanceServiceTimeSlicePropertyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *AirportClearanceServiceTimeSliceType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *AirportClearanceServiceType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *AirportHeliportPropertyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *AirportSuppliesServiceTimeSlicePropertyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *AirportSuppliesServiceTimeSliceType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *AirportSuppliesServiceType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *AirspacePropertyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *CallsignDetailPropertyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *CallsignDetailType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *ContactInformationPropertyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *ContactInformationType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *DesignatedPointPropertyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *DirectionFinderPropertyType:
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
		case *FireFightingServiceTimeSlicePropertyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *FireFightingServiceTimeSliceType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *FireFightingServiceType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *FuelPropertyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *FuelType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *GroundLightSystemPropertyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *GroundTrafficControlServiceTimeSlicePropertyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *GroundTrafficControlServiceTimeSliceType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *GroundTrafficControlServiceType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *HoldingPatternPropertyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *InformationServiceTimeSlicePropertyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *InformationServiceTimeSliceType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *InformationServiceType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *LightActivationPropertyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *LightActivationType:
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
		case *NavaidPropertyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *NitrogenPropertyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *NitrogenType:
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
		case *OilPropertyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *OilType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *OnlineContactPropertyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *OnlineContactType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *OrganisationAuthorityAssociationPropertyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *OrganisationAuthorityAssociationType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *OrganisationAuthorityPropertyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *OrganisationAuthorityTimeSlicePropertyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *OrganisationAuthorityTimeSliceType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *OrganisationAuthorityType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *OxygenPropertyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *OxygenType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *PassengerServiceTimeSlicePropertyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *PassengerServiceTimeSliceType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *PassengerServiceType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *PilotControlledLightingTimeSlicePropertyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *PilotControlledLightingTimeSliceType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *PilotControlledLightingType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *PointPropertyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *PointType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *PostalAddressPropertyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *PostalAddressType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *ProcedurePropertyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *RadioCommunicationChannelPropertyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *RadioCommunicationChannelTimeSlicePropertyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *RadioCommunicationChannelTimeSliceType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *RadioCommunicationChannelType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *RadioCommunicationOperationalStatusPropertyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *RadioCommunicationOperationalStatusType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *RoutePortionPropertyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *RoutePortionType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *RoutePropertyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *RunwayCentrelinePointPropertyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *SearchRescueServiceTimeSlicePropertyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *SearchRescueServiceTimeSliceType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *SearchRescueServiceType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *ServiceOperationalStatusPropertyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *ServiceOperationalStatusType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *SpecialDateTimeSlicePropertyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *SpecialDateTimeSliceType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *SpecialDateType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *StandardLevelColumnPropertyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *StandardLevelColumnTimeSlicePropertyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *StandardLevelColumnTimeSliceType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *StandardLevelColumnType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *StandardLevelPropertyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *StandardLevelSectorTimeSlicePropertyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *StandardLevelSectorTimeSliceType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *StandardLevelSectorType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *StandardLevelTablePropertyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *StandardLevelTableTimeSlicePropertyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *StandardLevelTableTimeSliceType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *StandardLevelTableType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *StandardLevelType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *TelephoneContactPropertyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *TelephoneContactType:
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
		case *TouchDownLiftOffPropertyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *UnitAvailabilityPropertyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *UnitAvailabilityType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *UnitDependencyPropertyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *UnitDependencyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *UnitPropertyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *UnitTimeSlicePropertyType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *UnitTimeSliceType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *UnitType:
			if stage != nil {
				__gong__stageExportedInit(preInst, stage, localIdent, expIdent, preserveOrder)
			}
		case *VORPropertyType:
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
				case "CodeAircraftGroundServiceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeAircraftGroundServiceType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeAviationStandardsType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeAviationStandardsType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeCommunicationChannelType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeCommunicationChannelType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeCommunicationDirectionType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeCommunicationDirectionType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeCommunicationModeType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeCommunicationModeType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeDayType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeDayType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeFacilityRankingType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeFacilityRankingType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeFireFightingType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeFireFightingType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeFlightDestinationType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeFlightDestinationType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeFlightRuleType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeFlightRuleType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeFuelType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeFuelType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeIntensityStandByType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeIntensityStandByType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeLanguageType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeLanguageType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeLevelSeriesType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeLevelSeriesType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeLevelTableDesignatorType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeLevelTableDesignatorType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeLightIntensityType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeLightIntensityType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeMilitaryOperationsType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeMilitaryOperationsType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeNitrogenType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeNitrogenType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeNorthReferenceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeNorthReferenceType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeNotePurposeType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeNotePurposeType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeOilType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeOilType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeOrganisationDesignatorType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeOrganisationDesignatorType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeOrganisationHierarchyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeOrganisationHierarchyType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeOrganisationType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeOrganisationType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeOxygenType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeOxygenType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodePassengerServiceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodePassengerServiceType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodePilotControlledLightingType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodePilotControlledLightingType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeRVSMType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeRVSMType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeRadioEmissionType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeRadioEmissionType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeServiceATCType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeServiceATCType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeServiceATFMType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeServiceATFMType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeServiceGroundControlType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeServiceGroundControlType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeServiceInformationType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeServiceInformationType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeServiceSARType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeServiceSARType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeSpecialDateType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeSpecialDateType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeStatusOperationsType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeStatusOperationsType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeStatusServiceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeStatusServiceType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeSystemActivationType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeSystemActivationType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeTelecomNetworkType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeTelecomNetworkType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeTimeEventCombinationType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeTimeEventCombinationType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeTimeEventType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeTimeEventType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeTimeReferenceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeTimeReferenceType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeUnitDependencyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeUnitDependencyType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeUnitType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeUnitType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeVerticalDatumType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeVerticalDatumType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "CodeYesNoType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.CodeYesNoType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "DateMonthDayType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.DateMonthDayType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "DateYearType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.DateYearType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "NoNumberType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.NoNumberType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "TextAddressType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.TextAddressType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "TextDesignatorType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.TextDesignatorType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
				case "TextInstructionType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmdatatypes.TextInstructionType), stage.AixmdatatypesStage, ident.Name, instanceName, preserveOrder)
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
				case "A_extension_15":
					identifierMap[ident.Name] = __gong__stageSetInit(new(A_extension_15), stage, ident.Name, instanceName, preserveOrder)
				case "A_extension_16":
					identifierMap[ident.Name] = __gong__stageSetInit(new(A_extension_16), stage, ident.Name, instanceName, preserveOrder)
				case "A_extension_17":
					identifierMap[ident.Name] = __gong__stageSetInit(new(A_extension_17), stage, ident.Name, instanceName, preserveOrder)
				case "A_extension_18":
					identifierMap[ident.Name] = __gong__stageSetInit(new(A_extension_18), stage, ident.Name, instanceName, preserveOrder)
				case "A_extension_19":
					identifierMap[ident.Name] = __gong__stageSetInit(new(A_extension_19), stage, ident.Name, instanceName, preserveOrder)
				case "A_extension_2":
					identifierMap[ident.Name] = __gong__stageSetInit(new(A_extension_2), stage, ident.Name, instanceName, preserveOrder)
				case "A_extension_20":
					identifierMap[ident.Name] = __gong__stageSetInit(new(A_extension_20), stage, ident.Name, instanceName, preserveOrder)
				case "A_extension_21":
					identifierMap[ident.Name] = __gong__stageSetInit(new(A_extension_21), stage, ident.Name, instanceName, preserveOrder)
				case "A_extension_22":
					identifierMap[ident.Name] = __gong__stageSetInit(new(A_extension_22), stage, ident.Name, instanceName, preserveOrder)
				case "A_extension_23":
					identifierMap[ident.Name] = __gong__stageSetInit(new(A_extension_23), stage, ident.Name, instanceName, preserveOrder)
				case "A_extension_24":
					identifierMap[ident.Name] = __gong__stageSetInit(new(A_extension_24), stage, ident.Name, instanceName, preserveOrder)
				case "A_extension_25":
					identifierMap[ident.Name] = __gong__stageSetInit(new(A_extension_25), stage, ident.Name, instanceName, preserveOrder)
				case "A_extension_26":
					identifierMap[ident.Name] = __gong__stageSetInit(new(A_extension_26), stage, ident.Name, instanceName, preserveOrder)
				case "A_extension_27":
					identifierMap[ident.Name] = __gong__stageSetInit(new(A_extension_27), stage, ident.Name, instanceName, preserveOrder)
				case "A_extension_28":
					identifierMap[ident.Name] = __gong__stageSetInit(new(A_extension_28), stage, ident.Name, instanceName, preserveOrder)
				case "A_extension_29":
					identifierMap[ident.Name] = __gong__stageSetInit(new(A_extension_29), stage, ident.Name, instanceName, preserveOrder)
				case "A_extension_3":
					identifierMap[ident.Name] = __gong__stageSetInit(new(A_extension_3), stage, ident.Name, instanceName, preserveOrder)
				case "A_extension_30":
					identifierMap[ident.Name] = __gong__stageSetInit(new(A_extension_30), stage, ident.Name, instanceName, preserveOrder)
				case "A_extension_31":
					identifierMap[ident.Name] = __gong__stageSetInit(new(A_extension_31), stage, ident.Name, instanceName, preserveOrder)
				case "A_extension_32":
					identifierMap[ident.Name] = __gong__stageSetInit(new(A_extension_32), stage, ident.Name, instanceName, preserveOrder)
				case "A_extension_33":
					identifierMap[ident.Name] = __gong__stageSetInit(new(A_extension_33), stage, ident.Name, instanceName, preserveOrder)
				case "A_extension_34":
					identifierMap[ident.Name] = __gong__stageSetInit(new(A_extension_34), stage, ident.Name, instanceName, preserveOrder)
				case "A_extension_35":
					identifierMap[ident.Name] = __gong__stageSetInit(new(A_extension_35), stage, ident.Name, instanceName, preserveOrder)
				case "A_extension_36":
					identifierMap[ident.Name] = __gong__stageSetInit(new(A_extension_36), stage, ident.Name, instanceName, preserveOrder)
				case "A_extension_37":
					identifierMap[ident.Name] = __gong__stageSetInit(new(A_extension_37), stage, ident.Name, instanceName, preserveOrder)
				case "A_extension_38":
					identifierMap[ident.Name] = __gong__stageSetInit(new(A_extension_38), stage, ident.Name, instanceName, preserveOrder)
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
				case "AbstractAirportGroundServiceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(AbstractAirportGroundServiceType), stage, ident.Name, instanceName, preserveOrder)
				case "AbstractPropertiesWithScheduleType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(AbstractPropertiesWithScheduleType), stage, ident.Name, instanceName, preserveOrder)
				case "AbstractServiceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(AbstractServiceType), stage, ident.Name, instanceName, preserveOrder)
				case "AbstractTrafficSeparationServiceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(AbstractTrafficSeparationServiceType), stage, ident.Name, instanceName, preserveOrder)
				case "AerialRefuellingPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(AerialRefuellingPropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "AirTrafficControlServiceTimeSlicePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(AirTrafficControlServiceTimeSlicePropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "AirTrafficControlServiceTimeSliceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(AirTrafficControlServiceTimeSliceType), stage, ident.Name, instanceName, preserveOrder)
				case "AirTrafficControlServiceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(AirTrafficControlServiceType), stage, ident.Name, instanceName, preserveOrder)
				case "AirTrafficManagementServiceTimeSlicePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(AirTrafficManagementServiceTimeSlicePropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "AirTrafficManagementServiceTimeSliceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(AirTrafficManagementServiceTimeSliceType), stage, ident.Name, instanceName, preserveOrder)
				case "AirTrafficManagementServiceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(AirTrafficManagementServiceType), stage, ident.Name, instanceName, preserveOrder)
				case "AircraftGroundServiceTimeSlicePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(AircraftGroundServiceTimeSlicePropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "AircraftGroundServiceTimeSliceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(AircraftGroundServiceTimeSliceType), stage, ident.Name, instanceName, preserveOrder)
				case "AircraftGroundServiceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(AircraftGroundServiceType), stage, ident.Name, instanceName, preserveOrder)
				case "AirportClearanceServiceTimeSlicePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(AirportClearanceServiceTimeSlicePropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "AirportClearanceServiceTimeSliceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(AirportClearanceServiceTimeSliceType), stage, ident.Name, instanceName, preserveOrder)
				case "AirportClearanceServiceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(AirportClearanceServiceType), stage, ident.Name, instanceName, preserveOrder)
				case "AirportHeliportPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(AirportHeliportPropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "AirportSuppliesServiceTimeSlicePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(AirportSuppliesServiceTimeSlicePropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "AirportSuppliesServiceTimeSliceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(AirportSuppliesServiceTimeSliceType), stage, ident.Name, instanceName, preserveOrder)
				case "AirportSuppliesServiceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(AirportSuppliesServiceType), stage, ident.Name, instanceName, preserveOrder)
				case "AirspacePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(AirspacePropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "CallsignDetailPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(CallsignDetailPropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "CallsignDetailType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(CallsignDetailType), stage, ident.Name, instanceName, preserveOrder)
				case "ContactInformationPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(ContactInformationPropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "ContactInformationType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(ContactInformationType), stage, ident.Name, instanceName, preserveOrder)
				case "DesignatedPointPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(DesignatedPointPropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "DirectionFinderPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(DirectionFinderPropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "ElevatedPointPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(ElevatedPointPropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "ElevatedPointType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(ElevatedPointType), stage, ident.Name, instanceName, preserveOrder)
				case "FireFightingServiceTimeSlicePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(FireFightingServiceTimeSlicePropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "FireFightingServiceTimeSliceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(FireFightingServiceTimeSliceType), stage, ident.Name, instanceName, preserveOrder)
				case "FireFightingServiceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(FireFightingServiceType), stage, ident.Name, instanceName, preserveOrder)
				case "FuelPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(FuelPropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "FuelType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(FuelType), stage, ident.Name, instanceName, preserveOrder)
				case "GroundLightSystemPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(GroundLightSystemPropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "GroundTrafficControlServiceTimeSlicePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(GroundTrafficControlServiceTimeSlicePropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "GroundTrafficControlServiceTimeSliceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(GroundTrafficControlServiceTimeSliceType), stage, ident.Name, instanceName, preserveOrder)
				case "GroundTrafficControlServiceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(GroundTrafficControlServiceType), stage, ident.Name, instanceName, preserveOrder)
				case "HoldingPatternPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(HoldingPatternPropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "InformationServiceTimeSlicePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(InformationServiceTimeSlicePropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "InformationServiceTimeSliceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(InformationServiceTimeSliceType), stage, ident.Name, instanceName, preserveOrder)
				case "InformationServiceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(InformationServiceType), stage, ident.Name, instanceName, preserveOrder)
				case "LightActivationPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(LightActivationPropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "LightActivationType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(LightActivationType), stage, ident.Name, instanceName, preserveOrder)
				case "LinguisticNotePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(LinguisticNotePropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "LinguisticNoteType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(LinguisticNoteType), stage, ident.Name, instanceName, preserveOrder)
				case "NavaidPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(NavaidPropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "NitrogenPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(NitrogenPropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "NitrogenType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(NitrogenType), stage, ident.Name, instanceName, preserveOrder)
				case "NotePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(NotePropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "NoteType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(NoteType), stage, ident.Name, instanceName, preserveOrder)
				case "OilPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(OilPropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "OilType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(OilType), stage, ident.Name, instanceName, preserveOrder)
				case "OnlineContactPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(OnlineContactPropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "OnlineContactType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(OnlineContactType), stage, ident.Name, instanceName, preserveOrder)
				case "OrganisationAuthorityAssociationPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(OrganisationAuthorityAssociationPropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "OrganisationAuthorityAssociationType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(OrganisationAuthorityAssociationType), stage, ident.Name, instanceName, preserveOrder)
				case "OrganisationAuthorityPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(OrganisationAuthorityPropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "OrganisationAuthorityTimeSlicePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(OrganisationAuthorityTimeSlicePropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "OrganisationAuthorityTimeSliceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(OrganisationAuthorityTimeSliceType), stage, ident.Name, instanceName, preserveOrder)
				case "OrganisationAuthorityType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(OrganisationAuthorityType), stage, ident.Name, instanceName, preserveOrder)
				case "OxygenPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(OxygenPropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "OxygenType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(OxygenType), stage, ident.Name, instanceName, preserveOrder)
				case "PassengerServiceTimeSlicePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(PassengerServiceTimeSlicePropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "PassengerServiceTimeSliceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(PassengerServiceTimeSliceType), stage, ident.Name, instanceName, preserveOrder)
				case "PassengerServiceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(PassengerServiceType), stage, ident.Name, instanceName, preserveOrder)
				case "PilotControlledLightingTimeSlicePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(PilotControlledLightingTimeSlicePropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "PilotControlledLightingTimeSliceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(PilotControlledLightingTimeSliceType), stage, ident.Name, instanceName, preserveOrder)
				case "PilotControlledLightingType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(PilotControlledLightingType), stage, ident.Name, instanceName, preserveOrder)
				case "PointPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(PointPropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "PointType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(PointType), stage, ident.Name, instanceName, preserveOrder)
				case "PostalAddressPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(PostalAddressPropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "PostalAddressType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(PostalAddressType), stage, ident.Name, instanceName, preserveOrder)
				case "ProcedurePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(ProcedurePropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "RadioCommunicationChannelPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(RadioCommunicationChannelPropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "RadioCommunicationChannelTimeSlicePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(RadioCommunicationChannelTimeSlicePropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "RadioCommunicationChannelTimeSliceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(RadioCommunicationChannelTimeSliceType), stage, ident.Name, instanceName, preserveOrder)
				case "RadioCommunicationChannelType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(RadioCommunicationChannelType), stage, ident.Name, instanceName, preserveOrder)
				case "RadioCommunicationOperationalStatusPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(RadioCommunicationOperationalStatusPropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "RadioCommunicationOperationalStatusType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(RadioCommunicationOperationalStatusType), stage, ident.Name, instanceName, preserveOrder)
				case "RoutePortionPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(RoutePortionPropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "RoutePortionType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(RoutePortionType), stage, ident.Name, instanceName, preserveOrder)
				case "RoutePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(RoutePropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "RunwayCentrelinePointPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(RunwayCentrelinePointPropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "SearchRescueServiceTimeSlicePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(SearchRescueServiceTimeSlicePropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "SearchRescueServiceTimeSliceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(SearchRescueServiceTimeSliceType), stage, ident.Name, instanceName, preserveOrder)
				case "SearchRescueServiceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(SearchRescueServiceType), stage, ident.Name, instanceName, preserveOrder)
				case "ServiceOperationalStatusPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(ServiceOperationalStatusPropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "ServiceOperationalStatusType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(ServiceOperationalStatusType), stage, ident.Name, instanceName, preserveOrder)
				case "SpecialDateTimeSlicePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(SpecialDateTimeSlicePropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "SpecialDateTimeSliceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(SpecialDateTimeSliceType), stage, ident.Name, instanceName, preserveOrder)
				case "SpecialDateType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(SpecialDateType), stage, ident.Name, instanceName, preserveOrder)
				case "StandardLevelColumnPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(StandardLevelColumnPropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "StandardLevelColumnTimeSlicePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(StandardLevelColumnTimeSlicePropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "StandardLevelColumnTimeSliceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(StandardLevelColumnTimeSliceType), stage, ident.Name, instanceName, preserveOrder)
				case "StandardLevelColumnType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(StandardLevelColumnType), stage, ident.Name, instanceName, preserveOrder)
				case "StandardLevelPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(StandardLevelPropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "StandardLevelSectorTimeSlicePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(StandardLevelSectorTimeSlicePropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "StandardLevelSectorTimeSliceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(StandardLevelSectorTimeSliceType), stage, ident.Name, instanceName, preserveOrder)
				case "StandardLevelSectorType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(StandardLevelSectorType), stage, ident.Name, instanceName, preserveOrder)
				case "StandardLevelTablePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(StandardLevelTablePropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "StandardLevelTableTimeSlicePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(StandardLevelTableTimeSlicePropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "StandardLevelTableTimeSliceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(StandardLevelTableTimeSliceType), stage, ident.Name, instanceName, preserveOrder)
				case "StandardLevelTableType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(StandardLevelTableType), stage, ident.Name, instanceName, preserveOrder)
				case "StandardLevelType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(StandardLevelType), stage, ident.Name, instanceName, preserveOrder)
				case "TelephoneContactPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(TelephoneContactPropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "TelephoneContactType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(TelephoneContactType), stage, ident.Name, instanceName, preserveOrder)
				case "TimesheetPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(TimesheetPropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "TimesheetType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(TimesheetType), stage, ident.Name, instanceName, preserveOrder)
				case "TouchDownLiftOffPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(TouchDownLiftOffPropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "UnitAvailabilityPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(UnitAvailabilityPropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "UnitAvailabilityType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(UnitAvailabilityType), stage, ident.Name, instanceName, preserveOrder)
				case "UnitDependencyPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(UnitDependencyPropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "UnitDependencyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(UnitDependencyType), stage, ident.Name, instanceName, preserveOrder)
				case "UnitPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(UnitPropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "UnitTimeSlicePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(UnitTimeSlicePropertyType), stage, ident.Name, instanceName, preserveOrder)
				case "UnitTimeSliceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(UnitTimeSliceType), stage, ident.Name, instanceName, preserveOrder)
				case "UnitType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(UnitType), stage, ident.Name, instanceName, preserveOrder)
				case "VORPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(VORPropertyType), stage, ident.Name, instanceName, preserveOrder)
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
				case *aixmdatatypes.CodeAircraftGroundServiceType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeAviationStandardsType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeCommunicationChannelType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeCommunicationDirectionType:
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
				case *aixmdatatypes.CodeFacilityRankingType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeFireFightingType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeFlightDestinationType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeFlightRuleType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeFuelType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeIntensityStandByType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeLanguageType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeLevelSeriesType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeLevelTableDesignatorType:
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
				case *aixmdatatypes.CodeMilitaryOperationsType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeNitrogenType:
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
				case *aixmdatatypes.CodeOilType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeOrganisationDesignatorType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeOrganisationHierarchyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeOrganisationType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeOxygenType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodePassengerServiceType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodePilotControlledLightingType:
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
				case *aixmdatatypes.CodeRadioEmissionType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeServiceATCType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeServiceATFMType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeServiceGroundControlType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeServiceInformationType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeServiceSARType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeSpecialDateType:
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
				case *aixmdatatypes.CodeStatusServiceType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeSystemActivationType:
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
				case *aixmdatatypes.CodeUnitDependencyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "EnclosedText":
						inst.EnclosedText = GongExtractString(rhs)
					}
				case *aixmdatatypes.CodeUnitType:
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
				case *aixmdatatypes.NoNumberType:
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
				case *A_extension:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractLightActivationExtension":
						__gong__assignSliceOfPointers(&inst.AbstractLightActivationExtension, rhs, identifierMap)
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
					case "AbstractAircraftGroundServiceExtension":
						__gong__assignSliceOfPointers(&inst.AbstractAircraftGroundServiceExtension, rhs, identifierMap)
					case "AbstractAirportGroundServiceExtension":
						__gong__assignSliceOfPointers(&inst.AbstractAirportGroundServiceExtension, rhs, identifierMap)
					case "AbstractServiceExtension":
						__gong__assignSliceOfPointers(&inst.AbstractServiceExtension, rhs, identifierMap)
					}
				case *A_extension_11:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractAirportClearanceServiceExtension":
						__gong__assignSliceOfPointers(&inst.AbstractAirportClearanceServiceExtension, rhs, identifierMap)
					case "AbstractAirportGroundServiceExtension":
						__gong__assignSliceOfPointers(&inst.AbstractAirportGroundServiceExtension, rhs, identifierMap)
					case "AbstractServiceExtension":
						__gong__assignSliceOfPointers(&inst.AbstractServiceExtension, rhs, identifierMap)
					}
				case *A_extension_12:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractAirportSuppliesServiceExtension":
						__gong__assignSliceOfPointers(&inst.AbstractAirportSuppliesServiceExtension, rhs, identifierMap)
					case "AbstractAirportGroundServiceExtension":
						__gong__assignSliceOfPointers(&inst.AbstractAirportGroundServiceExtension, rhs, identifierMap)
					case "AbstractServiceExtension":
						__gong__assignSliceOfPointers(&inst.AbstractServiceExtension, rhs, identifierMap)
					}
				case *A_extension_13:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractAirTrafficControlServiceExtension":
						__gong__assignSliceOfPointers(&inst.AbstractAirTrafficControlServiceExtension, rhs, identifierMap)
					case "AbstractTrafficSeparationServiceExtension":
						__gong__assignSliceOfPointers(&inst.AbstractTrafficSeparationServiceExtension, rhs, identifierMap)
					case "AbstractServiceExtension":
						__gong__assignSliceOfPointers(&inst.AbstractServiceExtension, rhs, identifierMap)
					}
				case *A_extension_14:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractAirTrafficManagementServiceExtension":
						__gong__assignSliceOfPointers(&inst.AbstractAirTrafficManagementServiceExtension, rhs, identifierMap)
					case "AbstractServiceExtension":
						__gong__assignSliceOfPointers(&inst.AbstractServiceExtension, rhs, identifierMap)
					}
				case *A_extension_15:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractCallsignDetailExtension":
						__gong__assignSliceOfPointers(&inst.AbstractCallsignDetailExtension, rhs, identifierMap)
					}
				case *A_extension_16:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractFireFightingServiceExtension":
						__gong__assignSliceOfPointers(&inst.AbstractFireFightingServiceExtension, rhs, identifierMap)
					case "AbstractAirportGroundServiceExtension":
						__gong__assignSliceOfPointers(&inst.AbstractAirportGroundServiceExtension, rhs, identifierMap)
					case "AbstractServiceExtension":
						__gong__assignSliceOfPointers(&inst.AbstractServiceExtension, rhs, identifierMap)
					}
				case *A_extension_17:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractFuelExtension":
						__gong__assignSliceOfPointers(&inst.AbstractFuelExtension, rhs, identifierMap)
					}
				case *A_extension_18:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractGroundTrafficControlServiceExtension":
						__gong__assignSliceOfPointers(&inst.AbstractGroundTrafficControlServiceExtension, rhs, identifierMap)
					case "AbstractTrafficSeparationServiceExtension":
						__gong__assignSliceOfPointers(&inst.AbstractTrafficSeparationServiceExtension, rhs, identifierMap)
					case "AbstractServiceExtension":
						__gong__assignSliceOfPointers(&inst.AbstractServiceExtension, rhs, identifierMap)
					}
				case *A_extension_19:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractInformationServiceExtension":
						__gong__assignSliceOfPointers(&inst.AbstractInformationServiceExtension, rhs, identifierMap)
					case "AbstractServiceExtension":
						__gong__assignSliceOfPointers(&inst.AbstractServiceExtension, rhs, identifierMap)
					}
				case *A_extension_2:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractLinguisticNoteExtension":
						__gong__assignSliceOfPointers(&inst.AbstractLinguisticNoteExtension, rhs, identifierMap)
					}
				case *A_extension_20:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractNitrogenExtension":
						__gong__assignSliceOfPointers(&inst.AbstractNitrogenExtension, rhs, identifierMap)
					}
				case *A_extension_21:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractOilExtension":
						__gong__assignSliceOfPointers(&inst.AbstractOilExtension, rhs, identifierMap)
					}
				case *A_extension_22:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractOxygenExtension":
						__gong__assignSliceOfPointers(&inst.AbstractOxygenExtension, rhs, identifierMap)
					}
				case *A_extension_23:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractPassengerServiceExtension":
						__gong__assignSliceOfPointers(&inst.AbstractPassengerServiceExtension, rhs, identifierMap)
					case "AbstractAirportGroundServiceExtension":
						__gong__assignSliceOfPointers(&inst.AbstractAirportGroundServiceExtension, rhs, identifierMap)
					case "AbstractServiceExtension":
						__gong__assignSliceOfPointers(&inst.AbstractServiceExtension, rhs, identifierMap)
					}
				case *A_extension_24:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractPilotControlledLightingExtension":
						__gong__assignSliceOfPointers(&inst.AbstractPilotControlledLightingExtension, rhs, identifierMap)
					}
				case *A_extension_25:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractRadioCommunicationChannelExtension":
						__gong__assignSliceOfPointers(&inst.AbstractRadioCommunicationChannelExtension, rhs, identifierMap)
					}
				case *A_extension_26:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractPropertiesWithScheduleExtension":
						__gong__assignSliceOfPointers(&inst.AbstractPropertiesWithScheduleExtension, rhs, identifierMap)
					case "AbstractRadioCommunicationOperationalStatusExtension":
						__gong__assignSliceOfPointers(&inst.AbstractRadioCommunicationOperationalStatusExtension, rhs, identifierMap)
					}
				case *A_extension_27:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractSearchRescueServiceExtension":
						__gong__assignSliceOfPointers(&inst.AbstractSearchRescueServiceExtension, rhs, identifierMap)
					case "AbstractServiceExtension":
						__gong__assignSliceOfPointers(&inst.AbstractServiceExtension, rhs, identifierMap)
					}
				case *A_extension_28:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractPropertiesWithScheduleExtension":
						__gong__assignSliceOfPointers(&inst.AbstractPropertiesWithScheduleExtension, rhs, identifierMap)
					case "AbstractServiceOperationalStatusExtension":
						__gong__assignSliceOfPointers(&inst.AbstractServiceOperationalStatusExtension, rhs, identifierMap)
					}
				case *A_extension_29:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractContactInformationExtension":
						__gong__assignSliceOfPointers(&inst.AbstractContactInformationExtension, rhs, identifierMap)
					}
				case *A_extension_3:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractNoteExtension":
						__gong__assignSliceOfPointers(&inst.AbstractNoteExtension, rhs, identifierMap)
					}
				case *A_extension_30:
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
				case *A_extension_31:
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
				case *A_extension_32:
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
				case *A_extension_33:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractSpecialDateExtension":
						__gong__assignSliceOfPointers(&inst.AbstractSpecialDateExtension, rhs, identifierMap)
					}
				case *A_extension_34:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractTimesheetExtension":
						__gong__assignSliceOfPointers(&inst.AbstractTimesheetExtension, rhs, identifierMap)
					}
				case *A_extension_35:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractStandardLevelExtension":
						__gong__assignSliceOfPointers(&inst.AbstractStandardLevelExtension, rhs, identifierMap)
					}
				case *A_extension_36:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractStandardLevelColumnExtension":
						__gong__assignSliceOfPointers(&inst.AbstractStandardLevelColumnExtension, rhs, identifierMap)
					}
				case *A_extension_37:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractStandardLevelSectorExtension":
						__gong__assignSliceOfPointers(&inst.AbstractStandardLevelSectorExtension, rhs, identifierMap)
					}
				case *A_extension_38:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractStandardLevelTableExtension":
						__gong__assignSliceOfPointers(&inst.AbstractStandardLevelTableExtension, rhs, identifierMap)
					}
				case *A_extension_4:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractOrganisationAuthorityExtension":
						__gong__assignSliceOfPointers(&inst.AbstractOrganisationAuthorityExtension, rhs, identifierMap)
					}
				case *A_extension_5:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractOrganisationAuthorityAssociationExtension":
						__gong__assignSliceOfPointers(&inst.AbstractOrganisationAuthorityAssociationExtension, rhs, identifierMap)
					}
				case *A_extension_6:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractUnitExtension":
						__gong__assignSliceOfPointers(&inst.AbstractUnitExtension, rhs, identifierMap)
					}
				case *A_extension_7:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractPropertiesWithScheduleExtension":
						__gong__assignSliceOfPointers(&inst.AbstractPropertiesWithScheduleExtension, rhs, identifierMap)
					case "AbstractUnitAvailabilityExtension":
						__gong__assignSliceOfPointers(&inst.AbstractUnitAvailabilityExtension, rhs, identifierMap)
					}
				case *A_extension_8:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractUnitDependencyExtension":
						__gong__assignSliceOfPointers(&inst.AbstractUnitDependencyExtension, rhs, identifierMap)
					}
				case *A_extension_9:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractRoutePortionExtension":
						__gong__assignSliceOfPointers(&inst.AbstractRoutePortionExtension, rhs, identifierMap)
					}
				case *AbstractAirportGroundServiceType:
					switch fieldName {
					case "Name":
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
				case *AbstractServiceType:
					switch fieldName {
					case "Name":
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
				case *AbstractTrafficSeparationServiceType:
					switch fieldName {
					case "Name":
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
				case *AerialRefuellingPropertyType:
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
				case *AirTrafficControlServiceTimeSlicePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AirTrafficControlServiceTimeSlice":
						__gong__assignPointer(&inst.AirTrafficControlServiceTimeSlice, rhs, identifierMap)
					}
				case *AirTrafficControlServiceTimeSliceType:
					switch fieldName {
					case "Name":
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
					case "FlightOperations":
						__gong__assignPointer(&inst.FlightOperations, rhs, identifierMap)
					case "Rank":
						__gong__assignPointer(&inst.Rank, rhs, identifierMap)
					case "CompliantICAO":
						__gong__assignPointer(&inst.CompliantICAO, rhs, identifierMap)
					case "Location":
						__gong__assignPointer(&inst.Location, rhs, identifierMap)
					case "ServiceProvider":
						__gong__assignPointer(&inst.ServiceProvider, rhs, identifierMap)
					case "Call_sign":
						__gong__assignSliceOfPointers(&inst.Call_sign, rhs, identifierMap)
					case "RadioCommunication":
						__gong__assignSliceOfPointers(&inst.RadioCommunication, rhs, identifierMap)
					case "GroundCommunication":
						__gong__assignSliceOfPointers(&inst.GroundCommunication, rhs, identifierMap)
					case "Availability":
						__gong__assignSliceOfPointers(&inst.Availability, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "RadarAssisted":
						__gong__assignPointer(&inst.RadarAssisted, rhs, identifierMap)
					case "DataLinkEnabled":
						__gong__assignPointer(&inst.DataLinkEnabled, rhs, identifierMap)
					case "DataLinkChannel":
						__gong__assignPointer(&inst.DataLinkChannel, rhs, identifierMap)
					case "Type_XSD":
						__gong__assignPointer(&inst.Type_XSD, rhs, identifierMap)
					case "ClientAirport":
						__gong__assignSliceOfPointers(&inst.ClientAirport, rhs, identifierMap)
					case "ClientAirspace":
						__gong__assignSliceOfPointers(&inst.ClientAirspace, rhs, identifierMap)
					case "ClientRoute":
						__gong__assignSliceOfPointers(&inst.ClientRoute, rhs, identifierMap)
					case "ClientProcedure":
						__gong__assignSliceOfPointers(&inst.ClientProcedure, rhs, identifierMap)
					case "ClientHolding":
						__gong__assignSliceOfPointers(&inst.ClientHolding, rhs, identifierMap)
					case "ClientAerialRefuelling":
						__gong__assignSliceOfPointers(&inst.ClientAerialRefuelling, rhs, identifierMap)
					case "AircraftLocator":
						__gong__assignPointer(&inst.AircraftLocator, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *AirTrafficControlServiceType:
					switch fieldName {
					case "Name":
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
				case *AirTrafficManagementServiceTimeSlicePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AirTrafficManagementServiceTimeSlice":
						__gong__assignPointer(&inst.AirTrafficManagementServiceTimeSlice, rhs, identifierMap)
					}
				case *AirTrafficManagementServiceTimeSliceType:
					switch fieldName {
					case "Name":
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
					case "FlightOperations":
						__gong__assignPointer(&inst.FlightOperations, rhs, identifierMap)
					case "Rank":
						__gong__assignPointer(&inst.Rank, rhs, identifierMap)
					case "CompliantICAO":
						__gong__assignPointer(&inst.CompliantICAO, rhs, identifierMap)
					case "Location":
						__gong__assignPointer(&inst.Location, rhs, identifierMap)
					case "ServiceProvider":
						__gong__assignPointer(&inst.ServiceProvider, rhs, identifierMap)
					case "Call_sign":
						__gong__assignSliceOfPointers(&inst.Call_sign, rhs, identifierMap)
					case "RadioCommunication":
						__gong__assignSliceOfPointers(&inst.RadioCommunication, rhs, identifierMap)
					case "GroundCommunication":
						__gong__assignSliceOfPointers(&inst.GroundCommunication, rhs, identifierMap)
					case "Availability":
						__gong__assignSliceOfPointers(&inst.Availability, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "Type_XSD":
						__gong__assignPointer(&inst.Type_XSD, rhs, identifierMap)
					case "ClientAirspace":
						__gong__assignSliceOfPointers(&inst.ClientAirspace, rhs, identifierMap)
					case "ClientAerialRefuelling":
						__gong__assignSliceOfPointers(&inst.ClientAerialRefuelling, rhs, identifierMap)
					case "ClientRoute":
						__gong__assignSliceOfPointers(&inst.ClientRoute, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *AirTrafficManagementServiceType:
					switch fieldName {
					case "Name":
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
				case *AircraftGroundServiceTimeSlicePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AircraftGroundServiceTimeSlice":
						__gong__assignPointer(&inst.AircraftGroundServiceTimeSlice, rhs, identifierMap)
					}
				case *AircraftGroundServiceTimeSliceType:
					switch fieldName {
					case "Name":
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
					case "FlightOperations":
						__gong__assignPointer(&inst.FlightOperations, rhs, identifierMap)
					case "Rank":
						__gong__assignPointer(&inst.Rank, rhs, identifierMap)
					case "CompliantICAO":
						__gong__assignPointer(&inst.CompliantICAO, rhs, identifierMap)
					case "Location":
						__gong__assignPointer(&inst.Location, rhs, identifierMap)
					case "ServiceProvider":
						__gong__assignPointer(&inst.ServiceProvider, rhs, identifierMap)
					case "Call_sign":
						__gong__assignSliceOfPointers(&inst.Call_sign, rhs, identifierMap)
					case "RadioCommunication":
						__gong__assignSliceOfPointers(&inst.RadioCommunication, rhs, identifierMap)
					case "GroundCommunication":
						__gong__assignSliceOfPointers(&inst.GroundCommunication, rhs, identifierMap)
					case "Availability":
						__gong__assignSliceOfPointers(&inst.Availability, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "AirportHeliport":
						__gong__assignSliceOfPointers(&inst.AirportHeliport, rhs, identifierMap)
					case "Type_XSD":
						__gong__assignPointer(&inst.Type_XSD, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *AircraftGroundServiceType:
					switch fieldName {
					case "Name":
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
				case *AirportClearanceServiceTimeSlicePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AirportClearanceServiceTimeSlice":
						__gong__assignPointer(&inst.AirportClearanceServiceTimeSlice, rhs, identifierMap)
					}
				case *AirportClearanceServiceTimeSliceType:
					switch fieldName {
					case "Name":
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
					case "FlightOperations":
						__gong__assignPointer(&inst.FlightOperations, rhs, identifierMap)
					case "Rank":
						__gong__assignPointer(&inst.Rank, rhs, identifierMap)
					case "CompliantICAO":
						__gong__assignPointer(&inst.CompliantICAO, rhs, identifierMap)
					case "Location":
						__gong__assignPointer(&inst.Location, rhs, identifierMap)
					case "ServiceProvider":
						__gong__assignPointer(&inst.ServiceProvider, rhs, identifierMap)
					case "Call_sign":
						__gong__assignSliceOfPointers(&inst.Call_sign, rhs, identifierMap)
					case "RadioCommunication":
						__gong__assignSliceOfPointers(&inst.RadioCommunication, rhs, identifierMap)
					case "GroundCommunication":
						__gong__assignSliceOfPointers(&inst.GroundCommunication, rhs, identifierMap)
					case "Availability":
						__gong__assignSliceOfPointers(&inst.Availability, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "AirportHeliport":
						__gong__assignSliceOfPointers(&inst.AirportHeliport, rhs, identifierMap)
					case "SnowPlan":
						__gong__assignPointer(&inst.SnowPlan, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *AirportClearanceServiceType:
					switch fieldName {
					case "Name":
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
				case *AirportSuppliesServiceTimeSlicePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AirportSuppliesServiceTimeSlice":
						__gong__assignPointer(&inst.AirportSuppliesServiceTimeSlice, rhs, identifierMap)
					}
				case *AirportSuppliesServiceTimeSliceType:
					switch fieldName {
					case "Name":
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
					case "FlightOperations":
						__gong__assignPointer(&inst.FlightOperations, rhs, identifierMap)
					case "Rank":
						__gong__assignPointer(&inst.Rank, rhs, identifierMap)
					case "CompliantICAO":
						__gong__assignPointer(&inst.CompliantICAO, rhs, identifierMap)
					case "Location":
						__gong__assignPointer(&inst.Location, rhs, identifierMap)
					case "ServiceProvider":
						__gong__assignPointer(&inst.ServiceProvider, rhs, identifierMap)
					case "Call_sign":
						__gong__assignSliceOfPointers(&inst.Call_sign, rhs, identifierMap)
					case "RadioCommunication":
						__gong__assignSliceOfPointers(&inst.RadioCommunication, rhs, identifierMap)
					case "GroundCommunication":
						__gong__assignSliceOfPointers(&inst.GroundCommunication, rhs, identifierMap)
					case "Availability":
						__gong__assignSliceOfPointers(&inst.Availability, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "AirportHeliport":
						__gong__assignSliceOfPointers(&inst.AirportHeliport, rhs, identifierMap)
					case "FuelSupply":
						__gong__assignSliceOfPointers(&inst.FuelSupply, rhs, identifierMap)
					case "OilSupply":
						__gong__assignSliceOfPointers(&inst.OilSupply, rhs, identifierMap)
					case "NitrogenSupply":
						__gong__assignSliceOfPointers(&inst.NitrogenSupply, rhs, identifierMap)
					case "OxygenSupply":
						__gong__assignSliceOfPointers(&inst.OxygenSupply, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *AirportSuppliesServiceType:
					switch fieldName {
					case "Name":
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
				case *CallsignDetailPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "CallsignDetail":
						__gong__assignPointer(&inst.CallsignDetail, rhs, identifierMap)
					}
				case *CallsignDetailType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "CallSign":
						__gong__assignPointer(&inst.CallSign, rhs, identifierMap)
					case "Language":
						__gong__assignPointer(&inst.Language, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *ContactInformationPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "ContactInformation":
						__gong__assignPointer(&inst.ContactInformation, rhs, identifierMap)
					}
				case *ContactInformationType:
					switch fieldName {
					case "Name":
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
				case *DesignatedPointPropertyType:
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
				case *DirectionFinderPropertyType:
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
				case *FireFightingServiceTimeSlicePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "FireFightingServiceTimeSlice":
						__gong__assignPointer(&inst.FireFightingServiceTimeSlice, rhs, identifierMap)
					}
				case *FireFightingServiceTimeSliceType:
					switch fieldName {
					case "Name":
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
					case "FlightOperations":
						__gong__assignPointer(&inst.FlightOperations, rhs, identifierMap)
					case "Rank":
						__gong__assignPointer(&inst.Rank, rhs, identifierMap)
					case "CompliantICAO":
						__gong__assignPointer(&inst.CompliantICAO, rhs, identifierMap)
					case "Location":
						__gong__assignPointer(&inst.Location, rhs, identifierMap)
					case "ServiceProvider":
						__gong__assignPointer(&inst.ServiceProvider, rhs, identifierMap)
					case "Call_sign":
						__gong__assignSliceOfPointers(&inst.Call_sign, rhs, identifierMap)
					case "RadioCommunication":
						__gong__assignSliceOfPointers(&inst.RadioCommunication, rhs, identifierMap)
					case "GroundCommunication":
						__gong__assignSliceOfPointers(&inst.GroundCommunication, rhs, identifierMap)
					case "Availability":
						__gong__assignSliceOfPointers(&inst.Availability, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "AirportHeliport":
						__gong__assignSliceOfPointers(&inst.AirportHeliport, rhs, identifierMap)
					case "Category":
						__gong__assignPointer(&inst.Category, rhs, identifierMap)
					case "Standard":
						__gong__assignPointer(&inst.Standard, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *FireFightingServiceType:
					switch fieldName {
					case "Name":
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
				case *FuelPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "Fuel":
						__gong__assignPointer(&inst.Fuel, rhs, identifierMap)
					}
				case *FuelType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "Category":
						__gong__assignPointer(&inst.Category, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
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
				case *GroundTrafficControlServiceTimeSlicePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "GroundTrafficControlServiceTimeSlice":
						__gong__assignPointer(&inst.GroundTrafficControlServiceTimeSlice, rhs, identifierMap)
					}
				case *GroundTrafficControlServiceTimeSliceType:
					switch fieldName {
					case "Name":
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
					case "FlightOperations":
						__gong__assignPointer(&inst.FlightOperations, rhs, identifierMap)
					case "Rank":
						__gong__assignPointer(&inst.Rank, rhs, identifierMap)
					case "CompliantICAO":
						__gong__assignPointer(&inst.CompliantICAO, rhs, identifierMap)
					case "Location":
						__gong__assignPointer(&inst.Location, rhs, identifierMap)
					case "ServiceProvider":
						__gong__assignPointer(&inst.ServiceProvider, rhs, identifierMap)
					case "Call_sign":
						__gong__assignSliceOfPointers(&inst.Call_sign, rhs, identifierMap)
					case "RadioCommunication":
						__gong__assignSliceOfPointers(&inst.RadioCommunication, rhs, identifierMap)
					case "GroundCommunication":
						__gong__assignSliceOfPointers(&inst.GroundCommunication, rhs, identifierMap)
					case "Availability":
						__gong__assignSliceOfPointers(&inst.Availability, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "RadarAssisted":
						__gong__assignPointer(&inst.RadarAssisted, rhs, identifierMap)
					case "DataLinkEnabled":
						__gong__assignPointer(&inst.DataLinkEnabled, rhs, identifierMap)
					case "DataLinkChannel":
						__gong__assignPointer(&inst.DataLinkChannel, rhs, identifierMap)
					case "Type_XSD":
						__gong__assignPointer(&inst.Type_XSD, rhs, identifierMap)
					case "ClientAirport":
						__gong__assignPointer(&inst.ClientAirport, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *GroundTrafficControlServiceType:
					switch fieldName {
					case "Name":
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
				case *HoldingPatternPropertyType:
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
				case *InformationServiceTimeSlicePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "InformationServiceTimeSlice":
						__gong__assignPointer(&inst.InformationServiceTimeSlice, rhs, identifierMap)
					}
				case *InformationServiceTimeSliceType:
					switch fieldName {
					case "Name":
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
					case "FlightOperations":
						__gong__assignPointer(&inst.FlightOperations, rhs, identifierMap)
					case "Rank":
						__gong__assignPointer(&inst.Rank, rhs, identifierMap)
					case "CompliantICAO":
						__gong__assignPointer(&inst.CompliantICAO, rhs, identifierMap)
					case "Location":
						__gong__assignPointer(&inst.Location, rhs, identifierMap)
					case "ServiceProvider":
						__gong__assignPointer(&inst.ServiceProvider, rhs, identifierMap)
					case "Call_sign":
						__gong__assignSliceOfPointers(&inst.Call_sign, rhs, identifierMap)
					case "RadioCommunication":
						__gong__assignSliceOfPointers(&inst.RadioCommunication, rhs, identifierMap)
					case "GroundCommunication":
						__gong__assignSliceOfPointers(&inst.GroundCommunication, rhs, identifierMap)
					case "Availability":
						__gong__assignSliceOfPointers(&inst.Availability, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "Type_XSD":
						__gong__assignPointer(&inst.Type_XSD, rhs, identifierMap)
					case "Voice":
						__gong__assignPointer(&inst.Voice, rhs, identifierMap)
					case "DataLink":
						__gong__assignPointer(&inst.DataLink, rhs, identifierMap)
					case "Recorded":
						__gong__assignPointer(&inst.Recorded, rhs, identifierMap)
					case "NavaidBroadcast":
						__gong__assignSliceOfPointers(&inst.NavaidBroadcast, rhs, identifierMap)
					case "ClientAirspace":
						__gong__assignSliceOfPointers(&inst.ClientAirspace, rhs, identifierMap)
					case "ClientAirport":
						__gong__assignSliceOfPointers(&inst.ClientAirport, rhs, identifierMap)
					case "ClientRoute":
						__gong__assignSliceOfPointers(&inst.ClientRoute, rhs, identifierMap)
					case "ClientProcedure":
						__gong__assignSliceOfPointers(&inst.ClientProcedure, rhs, identifierMap)
					case "ClientHolding":
						__gong__assignSliceOfPointers(&inst.ClientHolding, rhs, identifierMap)
					case "ClientAerialRefuelling":
						__gong__assignSliceOfPointers(&inst.ClientAerialRefuelling, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *InformationServiceType:
					switch fieldName {
					case "Name":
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
				case *LightActivationPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "LightActivation":
						__gong__assignPointer(&inst.LightActivation, rhs, identifierMap)
					}
				case *LightActivationType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "Clicks":
						__gong__assignPointer(&inst.Clicks, rhs, identifierMap)
					case "IntensityLevel":
						__gong__assignPointer(&inst.IntensityLevel, rhs, identifierMap)
					case "Activation":
						__gong__assignPointer(&inst.Activation, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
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
				case *NavaidPropertyType:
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
				case *NitrogenPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "Nitrogen":
						__gong__assignPointer(&inst.Nitrogen, rhs, identifierMap)
					}
				case *NitrogenType:
					switch fieldName {
					case "Name":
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
				case *OilPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "Oil":
						__gong__assignPointer(&inst.Oil, rhs, identifierMap)
					}
				case *OilType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "Category":
						__gong__assignPointer(&inst.Category, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *OnlineContactPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "OnlineContact":
						__gong__assignPointer(&inst.OnlineContact, rhs, identifierMap)
					}
				case *OnlineContactType:
					switch fieldName {
					case "Name":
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
				case *OrganisationAuthorityAssociationPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "OrganisationAuthorityAssociation":
						__gong__assignPointer(&inst.OrganisationAuthorityAssociation, rhs, identifierMap)
					}
				case *OrganisationAuthorityAssociationType:
					switch fieldName {
					case "Name":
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
				case *OrganisationAuthorityTimeSlicePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "OrganisationAuthorityTimeSlice":
						__gong__assignPointer(&inst.OrganisationAuthorityTimeSlice, rhs, identifierMap)
					}
				case *OrganisationAuthorityTimeSliceType:
					switch fieldName {
					case "Name":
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
					case "Military":
						__gong__assignPointer(&inst.Military, rhs, identifierMap)
					case "Contact":
						__gong__assignSliceOfPointers(&inst.Contact, rhs, identifierMap)
					case "RelatedOrganisationAuthority":
						__gong__assignSliceOfPointers(&inst.RelatedOrganisationAuthority, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *OrganisationAuthorityType:
					switch fieldName {
					case "Name":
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
				case *OxygenPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "Oxygen":
						__gong__assignPointer(&inst.Oxygen, rhs, identifierMap)
					}
				case *OxygenType:
					switch fieldName {
					case "Name":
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
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *PassengerServiceTimeSlicePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "PassengerServiceTimeSlice":
						__gong__assignPointer(&inst.PassengerServiceTimeSlice, rhs, identifierMap)
					}
				case *PassengerServiceTimeSliceType:
					switch fieldName {
					case "Name":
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
					case "FlightOperations":
						__gong__assignPointer(&inst.FlightOperations, rhs, identifierMap)
					case "Rank":
						__gong__assignPointer(&inst.Rank, rhs, identifierMap)
					case "CompliantICAO":
						__gong__assignPointer(&inst.CompliantICAO, rhs, identifierMap)
					case "Location":
						__gong__assignPointer(&inst.Location, rhs, identifierMap)
					case "ServiceProvider":
						__gong__assignPointer(&inst.ServiceProvider, rhs, identifierMap)
					case "Call_sign":
						__gong__assignSliceOfPointers(&inst.Call_sign, rhs, identifierMap)
					case "RadioCommunication":
						__gong__assignSliceOfPointers(&inst.RadioCommunication, rhs, identifierMap)
					case "GroundCommunication":
						__gong__assignSliceOfPointers(&inst.GroundCommunication, rhs, identifierMap)
					case "Availability":
						__gong__assignSliceOfPointers(&inst.Availability, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "AirportHeliport":
						__gong__assignSliceOfPointers(&inst.AirportHeliport, rhs, identifierMap)
					case "Type_XSD":
						__gong__assignPointer(&inst.Type_XSD, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *PassengerServiceType:
					switch fieldName {
					case "Name":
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
				case *PilotControlledLightingTimeSlicePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "PilotControlledLightingTimeSlice":
						__gong__assignPointer(&inst.PilotControlledLightingTimeSlice, rhs, identifierMap)
					}
				case *PilotControlledLightingTimeSliceType:
					switch fieldName {
					case "Name":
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
					case "Duration":
						__gong__assignPointer(&inst.Duration, rhs, identifierMap)
					case "IntensitySteps":
						__gong__assignPointer(&inst.IntensitySteps, rhs, identifierMap)
					case "StandByIntensity":
						__gong__assignPointer(&inst.StandByIntensity, rhs, identifierMap)
					case "RadioFrequency":
						__gong__assignPointer(&inst.RadioFrequency, rhs, identifierMap)
					case "ActivationInstruction":
						__gong__assignPointer(&inst.ActivationInstruction, rhs, identifierMap)
					case "ControlledLightIntensity":
						__gong__assignSliceOfPointers(&inst.ControlledLightIntensity, rhs, identifierMap)
					case "ActivatedGroundLighting":
						__gong__assignSliceOfPointers(&inst.ActivatedGroundLighting, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *PilotControlledLightingType:
					switch fieldName {
					case "Name":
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
				case *PointPropertyType:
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
				case *PostalAddressPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "PostalAddress":
						__gong__assignPointer(&inst.PostalAddress, rhs, identifierMap)
					}
				case *PostalAddressType:
					switch fieldName {
					case "Name":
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
				case *ProcedurePropertyType:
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
				case *RadioCommunicationChannelPropertyType:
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
				case *RadioCommunicationChannelTimeSlicePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "RadioCommunicationChannelTimeSlice":
						__gong__assignPointer(&inst.RadioCommunicationChannelTimeSlice, rhs, identifierMap)
					}
				case *RadioCommunicationChannelTimeSliceType:
					switch fieldName {
					case "Name":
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
					case "Mode":
						__gong__assignPointer(&inst.Mode, rhs, identifierMap)
					case "Rank":
						__gong__assignPointer(&inst.Rank, rhs, identifierMap)
					case "FrequencyTransmission":
						__gong__assignPointer(&inst.FrequencyTransmission, rhs, identifierMap)
					case "FrequencyReception":
						__gong__assignPointer(&inst.FrequencyReception, rhs, identifierMap)
					case "Channel":
						__gong__assignPointer(&inst.Channel, rhs, identifierMap)
					case "Logon":
						__gong__assignPointer(&inst.Logon, rhs, identifierMap)
					case "EmissionType":
						__gong__assignPointer(&inst.EmissionType, rhs, identifierMap)
					case "SelectiveCall":
						__gong__assignPointer(&inst.SelectiveCall, rhs, identifierMap)
					case "FlightChecked":
						__gong__assignPointer(&inst.FlightChecked, rhs, identifierMap)
					case "TrafficDirection":
						__gong__assignPointer(&inst.TrafficDirection, rhs, identifierMap)
					case "Location":
						__gong__assignSliceOfPointers(&inst.Location, rhs, identifierMap)
					case "Availability":
						__gong__assignSliceOfPointers(&inst.Availability, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *RadioCommunicationChannelType:
					switch fieldName {
					case "Name":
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
				case *RadioCommunicationOperationalStatusPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "RadioCommunicationOperationalStatus":
						__gong__assignPointer(&inst.RadioCommunicationOperationalStatus, rhs, identifierMap)
					}
				case *RadioCommunicationOperationalStatusType:
					switch fieldName {
					case "Name":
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
				case *RoutePortionPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "RoutePortion":
						__gong__assignPointer(&inst.RoutePortion, rhs, identifierMap)
					}
				case *RoutePortionType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "Start_fixDesignatedPoint":
						__gong__assignPointer(&inst.Start_fixDesignatedPoint, rhs, identifierMap)
					case "Start_navaidSystem":
						__gong__assignPointer(&inst.Start_navaidSystem, rhs, identifierMap)
					case "Start_position":
						__gong__assignPointer(&inst.Start_position, rhs, identifierMap)
					case "Start_runwayPoint":
						__gong__assignPointer(&inst.Start_runwayPoint, rhs, identifierMap)
					case "Start_aimingPoint":
						__gong__assignPointer(&inst.Start_aimingPoint, rhs, identifierMap)
					case "Start_airportReferencePoint":
						__gong__assignPointer(&inst.Start_airportReferencePoint, rhs, identifierMap)
					case "IntermediatePoint_fixDesignatedPoint":
						__gong__assignPointer(&inst.IntermediatePoint_fixDesignatedPoint, rhs, identifierMap)
					case "IntermediatePoint_navaidSystem":
						__gong__assignPointer(&inst.IntermediatePoint_navaidSystem, rhs, identifierMap)
					case "IntermediatePoint_position":
						__gong__assignPointer(&inst.IntermediatePoint_position, rhs, identifierMap)
					case "IntermediatePoint_runwayPoint":
						__gong__assignPointer(&inst.IntermediatePoint_runwayPoint, rhs, identifierMap)
					case "IntermediatePoint_aimingPoint":
						__gong__assignPointer(&inst.IntermediatePoint_aimingPoint, rhs, identifierMap)
					case "IntermediatePoint_airportReferencePoint":
						__gong__assignPointer(&inst.IntermediatePoint_airportReferencePoint, rhs, identifierMap)
					case "ReferencedRoute":
						__gong__assignPointer(&inst.ReferencedRoute, rhs, identifierMap)
					case "End_fixDesignatedPoint":
						__gong__assignPointer(&inst.End_fixDesignatedPoint, rhs, identifierMap)
					case "End_navaidSystem":
						__gong__assignPointer(&inst.End_navaidSystem, rhs, identifierMap)
					case "End_position":
						__gong__assignPointer(&inst.End_position, rhs, identifierMap)
					case "End_runwayPoint":
						__gong__assignPointer(&inst.End_runwayPoint, rhs, identifierMap)
					case "End_aimingPoint":
						__gong__assignPointer(&inst.End_aimingPoint, rhs, identifierMap)
					case "End_airportReferencePoint":
						__gong__assignPointer(&inst.End_airportReferencePoint, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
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
				case *RunwayCentrelinePointPropertyType:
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
				case *SearchRescueServiceTimeSlicePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "SearchRescueServiceTimeSlice":
						__gong__assignPointer(&inst.SearchRescueServiceTimeSlice, rhs, identifierMap)
					}
				case *SearchRescueServiceTimeSliceType:
					switch fieldName {
					case "Name":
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
					case "FlightOperations":
						__gong__assignPointer(&inst.FlightOperations, rhs, identifierMap)
					case "Rank":
						__gong__assignPointer(&inst.Rank, rhs, identifierMap)
					case "CompliantICAO":
						__gong__assignPointer(&inst.CompliantICAO, rhs, identifierMap)
					case "Location":
						__gong__assignPointer(&inst.Location, rhs, identifierMap)
					case "ServiceProvider":
						__gong__assignPointer(&inst.ServiceProvider, rhs, identifierMap)
					case "Call_sign":
						__gong__assignSliceOfPointers(&inst.Call_sign, rhs, identifierMap)
					case "RadioCommunication":
						__gong__assignSliceOfPointers(&inst.RadioCommunication, rhs, identifierMap)
					case "GroundCommunication":
						__gong__assignSliceOfPointers(&inst.GroundCommunication, rhs, identifierMap)
					case "Availability":
						__gong__assignSliceOfPointers(&inst.Availability, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "Type_XSD":
						__gong__assignPointer(&inst.Type_XSD, rhs, identifierMap)
					case "ClientAirspace":
						__gong__assignSliceOfPointers(&inst.ClientAirspace, rhs, identifierMap)
					case "ClientRoute":
						__gong__assignSliceOfPointers(&inst.ClientRoute, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *SearchRescueServiceType:
					switch fieldName {
					case "Name":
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
				case *ServiceOperationalStatusPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "ServiceOperationalStatus":
						__gong__assignPointer(&inst.ServiceOperationalStatus, rhs, identifierMap)
					}
				case *ServiceOperationalStatusType:
					switch fieldName {
					case "Name":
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
				case *SpecialDateTimeSlicePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "SpecialDateTimeSlice":
						__gong__assignPointer(&inst.SpecialDateTimeSlice, rhs, identifierMap)
					}
				case *SpecialDateTimeSliceType:
					switch fieldName {
					case "Name":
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
					case "DateDay":
						__gong__assignPointer(&inst.DateDay, rhs, identifierMap)
					case "DateYear":
						__gong__assignPointer(&inst.DateYear, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "Authority":
						__gong__assignPointer(&inst.Authority, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *SpecialDateType:
					switch fieldName {
					case "Name":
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
				case *StandardLevelColumnTimeSlicePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "StandardLevelColumnTimeSlice":
						__gong__assignPointer(&inst.StandardLevelColumnTimeSlice, rhs, identifierMap)
					}
				case *StandardLevelColumnTimeSliceType:
					switch fieldName {
					case "Name":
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
					case "Series":
						__gong__assignPointer(&inst.Series, rhs, identifierMap)
					case "UnitOfMeasurement":
						inst.UnitOfMeasurement = GongExtractString(rhs)
					case "Separation":
						__gong__assignPointer(&inst.Separation, rhs, identifierMap)
					case "Level":
						__gong__assignSliceOfPointers(&inst.Level, rhs, identifierMap)
					case "LevelTable":
						__gong__assignPointer(&inst.LevelTable, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *StandardLevelColumnType:
					switch fieldName {
					case "Name":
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
				case *StandardLevelPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "StandardLevel":
						__gong__assignPointer(&inst.StandardLevel, rhs, identifierMap)
					}
				case *StandardLevelSectorTimeSlicePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "StandardLevelSectorTimeSlice":
						__gong__assignPointer(&inst.StandardLevelSectorTimeSlice, rhs, identifierMap)
					}
				case *StandardLevelSectorTimeSliceType:
					switch fieldName {
					case "Name":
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
					case "FlightRule":
						__gong__assignPointer(&inst.FlightRule, rhs, identifierMap)
					case "FromTrack":
						__gong__assignPointer(&inst.FromTrack, rhs, identifierMap)
					case "ToTrack":
						__gong__assignPointer(&inst.ToTrack, rhs, identifierMap)
					case "AngleType":
						__gong__assignPointer(&inst.AngleType, rhs, identifierMap)
					case "ApplicableAirspace":
						__gong__assignSliceOfPointers(&inst.ApplicableAirspace, rhs, identifierMap)
					case "ApplicableLevelColumn":
						__gong__assignPointer(&inst.ApplicableLevelColumn, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *StandardLevelSectorType:
					switch fieldName {
					case "Name":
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
				case *StandardLevelTablePropertyType:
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
				case *StandardLevelTableTimeSlicePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "StandardLevelTableTimeSlice":
						__gong__assignPointer(&inst.StandardLevelTableTimeSlice, rhs, identifierMap)
					}
				case *StandardLevelTableTimeSliceType:
					switch fieldName {
					case "Name":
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
					case "StandardICAO":
						__gong__assignPointer(&inst.StandardICAO, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *StandardLevelTableType:
					switch fieldName {
					case "Name":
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
				case *StandardLevelType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Id":
						inst.Id = GongExtractString(rhs)
					case "Description":
						inst.Description = GongExtractString(rhs)
					case "Identifier":
						__gong__assignPointer(&inst.Identifier, rhs, identifierMap)
					case "NameXSD":
						__gong__assignSliceOfPointers(&inst.NameXSD, rhs, identifierMap)
					case "VerticalDistance":
						__gong__assignPointer(&inst.VerticalDistance, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *TelephoneContactPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "TelephoneContact":
						__gong__assignPointer(&inst.TelephoneContact, rhs, identifierMap)
					}
				case *TelephoneContactType:
					switch fieldName {
					case "Name":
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
				case *TouchDownLiftOffPropertyType:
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
				case *UnitAvailabilityPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "UnitAvailability":
						__gong__assignPointer(&inst.UnitAvailability, rhs, identifierMap)
					}
				case *UnitAvailabilityType:
					switch fieldName {
					case "Name":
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
				case *UnitDependencyPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "UnitDependency":
						__gong__assignPointer(&inst.UnitDependency, rhs, identifierMap)
					}
				case *UnitDependencyType:
					switch fieldName {
					case "Name":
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
					case "TheUnit":
						__gong__assignPointer(&inst.TheUnit, rhs, identifierMap)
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
				case *UnitTimeSlicePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "UnitTimeSlice":
						__gong__assignPointer(&inst.UnitTimeSlice, rhs, identifierMap)
					}
				case *UnitTimeSliceType:
					switch fieldName {
					case "Name":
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
					case "CompliantICAO":
						__gong__assignPointer(&inst.CompliantICAO, rhs, identifierMap)
					case "Designator":
						__gong__assignPointer(&inst.Designator, rhs, identifierMap)
					case "Military":
						__gong__assignPointer(&inst.Military, rhs, identifierMap)
					case "Position":
						__gong__assignPointer(&inst.Position, rhs, identifierMap)
					case "AirportLocation":
						__gong__assignPointer(&inst.AirportLocation, rhs, identifierMap)
					case "OwnerOrganisation":
						__gong__assignPointer(&inst.OwnerOrganisation, rhs, identifierMap)
					case "Contact":
						__gong__assignSliceOfPointers(&inst.Contact, rhs, identifierMap)
					case "RelatedUnit":
						__gong__assignSliceOfPointers(&inst.RelatedUnit, rhs, identifierMap)
					case "Availability":
						__gong__assignSliceOfPointers(&inst.Availability, rhs, identifierMap)
					case "Annotation":
						__gong__assignSliceOfPointers(&inst.Annotation, rhs, identifierMap)
					case "Extension":
						__gong__assignSliceOfPointers(&inst.Extension, rhs, identifierMap)
					}
				case *UnitType:
					switch fieldName {
					case "Name":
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
				case *VORPropertyType:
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

type A_extension_15Unmarshaller struct{}

func (u *A_extension_15Unmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(A_extension_15), stage, identifier, instanceName, preserveOrder)
}

func (u *A_extension_15Unmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*A_extension_15)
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

type A_extension_16Unmarshaller struct{}

func (u *A_extension_16Unmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(A_extension_16), stage, identifier, instanceName, preserveOrder)
}

func (u *A_extension_16Unmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*A_extension_16)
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

type A_extension_17Unmarshaller struct{}

func (u *A_extension_17Unmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(A_extension_17), stage, identifier, instanceName, preserveOrder)
}

func (u *A_extension_17Unmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*A_extension_17)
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

type A_extension_18Unmarshaller struct{}

func (u *A_extension_18Unmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(A_extension_18), stage, identifier, instanceName, preserveOrder)
}

func (u *A_extension_18Unmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*A_extension_18)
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

type A_extension_19Unmarshaller struct{}

func (u *A_extension_19Unmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(A_extension_19), stage, identifier, instanceName, preserveOrder)
}

func (u *A_extension_19Unmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*A_extension_19)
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

type A_extension_20Unmarshaller struct{}

func (u *A_extension_20Unmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(A_extension_20), stage, identifier, instanceName, preserveOrder)
}

func (u *A_extension_20Unmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*A_extension_20)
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

type A_extension_21Unmarshaller struct{}

func (u *A_extension_21Unmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(A_extension_21), stage, identifier, instanceName, preserveOrder)
}

func (u *A_extension_21Unmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*A_extension_21)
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

type A_extension_22Unmarshaller struct{}

func (u *A_extension_22Unmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(A_extension_22), stage, identifier, instanceName, preserveOrder)
}

func (u *A_extension_22Unmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*A_extension_22)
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

type A_extension_23Unmarshaller struct{}

func (u *A_extension_23Unmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(A_extension_23), stage, identifier, instanceName, preserveOrder)
}

func (u *A_extension_23Unmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*A_extension_23)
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

type A_extension_24Unmarshaller struct{}

func (u *A_extension_24Unmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(A_extension_24), stage, identifier, instanceName, preserveOrder)
}

func (u *A_extension_24Unmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*A_extension_24)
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

type A_extension_25Unmarshaller struct{}

func (u *A_extension_25Unmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(A_extension_25), stage, identifier, instanceName, preserveOrder)
}

func (u *A_extension_25Unmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*A_extension_25)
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

type A_extension_26Unmarshaller struct{}

func (u *A_extension_26Unmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(A_extension_26), stage, identifier, instanceName, preserveOrder)
}

func (u *A_extension_26Unmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*A_extension_26)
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

type A_extension_27Unmarshaller struct{}

func (u *A_extension_27Unmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(A_extension_27), stage, identifier, instanceName, preserveOrder)
}

func (u *A_extension_27Unmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*A_extension_27)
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

type A_extension_28Unmarshaller struct{}

func (u *A_extension_28Unmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(A_extension_28), stage, identifier, instanceName, preserveOrder)
}

func (u *A_extension_28Unmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*A_extension_28)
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

type A_extension_29Unmarshaller struct{}

func (u *A_extension_29Unmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(A_extension_29), stage, identifier, instanceName, preserveOrder)
}

func (u *A_extension_29Unmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*A_extension_29)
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

type A_extension_30Unmarshaller struct{}

func (u *A_extension_30Unmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(A_extension_30), stage, identifier, instanceName, preserveOrder)
}

func (u *A_extension_30Unmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*A_extension_30)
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

type A_extension_31Unmarshaller struct{}

func (u *A_extension_31Unmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(A_extension_31), stage, identifier, instanceName, preserveOrder)
}

func (u *A_extension_31Unmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*A_extension_31)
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

type A_extension_32Unmarshaller struct{}

func (u *A_extension_32Unmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(A_extension_32), stage, identifier, instanceName, preserveOrder)
}

func (u *A_extension_32Unmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*A_extension_32)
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

type A_extension_33Unmarshaller struct{}

func (u *A_extension_33Unmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(A_extension_33), stage, identifier, instanceName, preserveOrder)
}

func (u *A_extension_33Unmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*A_extension_33)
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

type A_extension_34Unmarshaller struct{}

func (u *A_extension_34Unmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(A_extension_34), stage, identifier, instanceName, preserveOrder)
}

func (u *A_extension_34Unmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*A_extension_34)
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

type A_extension_35Unmarshaller struct{}

func (u *A_extension_35Unmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(A_extension_35), stage, identifier, instanceName, preserveOrder)
}

func (u *A_extension_35Unmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*A_extension_35)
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

type A_extension_36Unmarshaller struct{}

func (u *A_extension_36Unmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(A_extension_36), stage, identifier, instanceName, preserveOrder)
}

func (u *A_extension_36Unmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*A_extension_36)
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

type A_extension_37Unmarshaller struct{}

func (u *A_extension_37Unmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(A_extension_37), stage, identifier, instanceName, preserveOrder)
}

func (u *A_extension_37Unmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*A_extension_37)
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

type A_extension_38Unmarshaller struct{}

func (u *A_extension_38Unmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(A_extension_38), stage, identifier, instanceName, preserveOrder)
}

func (u *A_extension_38Unmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*A_extension_38)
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

type AbstractAirportGroundServiceTypeUnmarshaller struct{}

func (u *AbstractAirportGroundServiceTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(AbstractAirportGroundServiceType), stage, identifier, instanceName, preserveOrder)
}

func (u *AbstractAirportGroundServiceTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*AbstractAirportGroundServiceType)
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

type AbstractServiceTypeUnmarshaller struct{}

func (u *AbstractServiceTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(AbstractServiceType), stage, identifier, instanceName, preserveOrder)
}

func (u *AbstractServiceTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*AbstractServiceType)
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

type AbstractTrafficSeparationServiceTypeUnmarshaller struct{}

func (u *AbstractTrafficSeparationServiceTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(AbstractTrafficSeparationServiceType), stage, identifier, instanceName, preserveOrder)
}

func (u *AbstractTrafficSeparationServiceTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*AbstractTrafficSeparationServiceType)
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

type AerialRefuellingPropertyTypeUnmarshaller struct{}

func (u *AerialRefuellingPropertyTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(AerialRefuellingPropertyType), stage, identifier, instanceName, preserveOrder)
}

func (u *AerialRefuellingPropertyTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*AerialRefuellingPropertyType)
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

type AirTrafficControlServiceTimeSlicePropertyTypeUnmarshaller struct{}

func (u *AirTrafficControlServiceTimeSlicePropertyTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(AirTrafficControlServiceTimeSlicePropertyType), stage, identifier, instanceName, preserveOrder)
}

func (u *AirTrafficControlServiceTimeSlicePropertyTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*AirTrafficControlServiceTimeSlicePropertyType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Owns":
		instance.Owns = GongExtractBool(valueExpr)
	case "AirTrafficControlServiceTimeSlice":
		GongUnmarshallPointer(&instance.AirTrafficControlServiceTimeSlice, valueExpr, identifierMap)
	}
	return nil
}

type AirTrafficControlServiceTimeSliceTypeUnmarshaller struct{}

func (u *AirTrafficControlServiceTimeSliceTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(AirTrafficControlServiceTimeSliceType), stage, identifier, instanceName, preserveOrder)
}

func (u *AirTrafficControlServiceTimeSliceTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*AirTrafficControlServiceTimeSliceType)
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
	case "Location":
		GongUnmarshallPointer(&instance.Location, valueExpr, identifierMap)
	case "ServiceProvider":
		GongUnmarshallPointer(&instance.ServiceProvider, valueExpr, identifierMap)
	case "Call_sign":
		GongUnmarshallSliceOfPointers(&instance.Call_sign, valueExpr, identifierMap)
	case "RadioCommunication":
		GongUnmarshallSliceOfPointers(&instance.RadioCommunication, valueExpr, identifierMap)
	case "GroundCommunication":
		GongUnmarshallSliceOfPointers(&instance.GroundCommunication, valueExpr, identifierMap)
	case "Availability":
		GongUnmarshallSliceOfPointers(&instance.Availability, valueExpr, identifierMap)
	case "Annotation":
		GongUnmarshallSliceOfPointers(&instance.Annotation, valueExpr, identifierMap)
	case "ClientAirport":
		GongUnmarshallSliceOfPointers(&instance.ClientAirport, valueExpr, identifierMap)
	case "ClientAirspace":
		GongUnmarshallSliceOfPointers(&instance.ClientAirspace, valueExpr, identifierMap)
	case "ClientRoute":
		GongUnmarshallSliceOfPointers(&instance.ClientRoute, valueExpr, identifierMap)
	case "ClientProcedure":
		GongUnmarshallSliceOfPointers(&instance.ClientProcedure, valueExpr, identifierMap)
	case "ClientHolding":
		GongUnmarshallSliceOfPointers(&instance.ClientHolding, valueExpr, identifierMap)
	case "ClientAerialRefuelling":
		GongUnmarshallSliceOfPointers(&instance.ClientAerialRefuelling, valueExpr, identifierMap)
	case "AircraftLocator":
		GongUnmarshallPointer(&instance.AircraftLocator, valueExpr, identifierMap)
	case "Extension":
		GongUnmarshallSliceOfPointers(&instance.Extension, valueExpr, identifierMap)
	}
	return nil
}

type AirTrafficControlServiceTypeUnmarshaller struct{}

func (u *AirTrafficControlServiceTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(AirTrafficControlServiceType), stage, identifier, instanceName, preserveOrder)
}

func (u *AirTrafficControlServiceTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*AirTrafficControlServiceType)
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

type AirTrafficManagementServiceTimeSlicePropertyTypeUnmarshaller struct{}

func (u *AirTrafficManagementServiceTimeSlicePropertyTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(AirTrafficManagementServiceTimeSlicePropertyType), stage, identifier, instanceName, preserveOrder)
}

func (u *AirTrafficManagementServiceTimeSlicePropertyTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*AirTrafficManagementServiceTimeSlicePropertyType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Owns":
		instance.Owns = GongExtractBool(valueExpr)
	case "AirTrafficManagementServiceTimeSlice":
		GongUnmarshallPointer(&instance.AirTrafficManagementServiceTimeSlice, valueExpr, identifierMap)
	}
	return nil
}

type AirTrafficManagementServiceTimeSliceTypeUnmarshaller struct{}

func (u *AirTrafficManagementServiceTimeSliceTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(AirTrafficManagementServiceTimeSliceType), stage, identifier, instanceName, preserveOrder)
}

func (u *AirTrafficManagementServiceTimeSliceTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*AirTrafficManagementServiceTimeSliceType)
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
	case "Location":
		GongUnmarshallPointer(&instance.Location, valueExpr, identifierMap)
	case "ServiceProvider":
		GongUnmarshallPointer(&instance.ServiceProvider, valueExpr, identifierMap)
	case "Call_sign":
		GongUnmarshallSliceOfPointers(&instance.Call_sign, valueExpr, identifierMap)
	case "RadioCommunication":
		GongUnmarshallSliceOfPointers(&instance.RadioCommunication, valueExpr, identifierMap)
	case "GroundCommunication":
		GongUnmarshallSliceOfPointers(&instance.GroundCommunication, valueExpr, identifierMap)
	case "Availability":
		GongUnmarshallSliceOfPointers(&instance.Availability, valueExpr, identifierMap)
	case "Annotation":
		GongUnmarshallSliceOfPointers(&instance.Annotation, valueExpr, identifierMap)
	case "ClientAirspace":
		GongUnmarshallSliceOfPointers(&instance.ClientAirspace, valueExpr, identifierMap)
	case "ClientAerialRefuelling":
		GongUnmarshallSliceOfPointers(&instance.ClientAerialRefuelling, valueExpr, identifierMap)
	case "ClientRoute":
		GongUnmarshallSliceOfPointers(&instance.ClientRoute, valueExpr, identifierMap)
	case "Extension":
		GongUnmarshallSliceOfPointers(&instance.Extension, valueExpr, identifierMap)
	}
	return nil
}

type AirTrafficManagementServiceTypeUnmarshaller struct{}

func (u *AirTrafficManagementServiceTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(AirTrafficManagementServiceType), stage, identifier, instanceName, preserveOrder)
}

func (u *AirTrafficManagementServiceTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*AirTrafficManagementServiceType)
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

type AircraftGroundServiceTimeSlicePropertyTypeUnmarshaller struct{}

func (u *AircraftGroundServiceTimeSlicePropertyTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(AircraftGroundServiceTimeSlicePropertyType), stage, identifier, instanceName, preserveOrder)
}

func (u *AircraftGroundServiceTimeSlicePropertyTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*AircraftGroundServiceTimeSlicePropertyType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Owns":
		instance.Owns = GongExtractBool(valueExpr)
	case "AircraftGroundServiceTimeSlice":
		GongUnmarshallPointer(&instance.AircraftGroundServiceTimeSlice, valueExpr, identifierMap)
	}
	return nil
}

type AircraftGroundServiceTimeSliceTypeUnmarshaller struct{}

func (u *AircraftGroundServiceTimeSliceTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(AircraftGroundServiceTimeSliceType), stage, identifier, instanceName, preserveOrder)
}

func (u *AircraftGroundServiceTimeSliceTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*AircraftGroundServiceTimeSliceType)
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
	case "Location":
		GongUnmarshallPointer(&instance.Location, valueExpr, identifierMap)
	case "ServiceProvider":
		GongUnmarshallPointer(&instance.ServiceProvider, valueExpr, identifierMap)
	case "Call_sign":
		GongUnmarshallSliceOfPointers(&instance.Call_sign, valueExpr, identifierMap)
	case "RadioCommunication":
		GongUnmarshallSliceOfPointers(&instance.RadioCommunication, valueExpr, identifierMap)
	case "GroundCommunication":
		GongUnmarshallSliceOfPointers(&instance.GroundCommunication, valueExpr, identifierMap)
	case "Availability":
		GongUnmarshallSliceOfPointers(&instance.Availability, valueExpr, identifierMap)
	case "Annotation":
		GongUnmarshallSliceOfPointers(&instance.Annotation, valueExpr, identifierMap)
	case "AirportHeliport":
		GongUnmarshallSliceOfPointers(&instance.AirportHeliport, valueExpr, identifierMap)
	case "Extension":
		GongUnmarshallSliceOfPointers(&instance.Extension, valueExpr, identifierMap)
	}
	return nil
}

type AircraftGroundServiceTypeUnmarshaller struct{}

func (u *AircraftGroundServiceTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(AircraftGroundServiceType), stage, identifier, instanceName, preserveOrder)
}

func (u *AircraftGroundServiceTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*AircraftGroundServiceType)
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

type AirportClearanceServiceTimeSlicePropertyTypeUnmarshaller struct{}

func (u *AirportClearanceServiceTimeSlicePropertyTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(AirportClearanceServiceTimeSlicePropertyType), stage, identifier, instanceName, preserveOrder)
}

func (u *AirportClearanceServiceTimeSlicePropertyTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*AirportClearanceServiceTimeSlicePropertyType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Owns":
		instance.Owns = GongExtractBool(valueExpr)
	case "AirportClearanceServiceTimeSlice":
		GongUnmarshallPointer(&instance.AirportClearanceServiceTimeSlice, valueExpr, identifierMap)
	}
	return nil
}

type AirportClearanceServiceTimeSliceTypeUnmarshaller struct{}

func (u *AirportClearanceServiceTimeSliceTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(AirportClearanceServiceTimeSliceType), stage, identifier, instanceName, preserveOrder)
}

func (u *AirportClearanceServiceTimeSliceTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*AirportClearanceServiceTimeSliceType)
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
	case "Location":
		GongUnmarshallPointer(&instance.Location, valueExpr, identifierMap)
	case "ServiceProvider":
		GongUnmarshallPointer(&instance.ServiceProvider, valueExpr, identifierMap)
	case "Call_sign":
		GongUnmarshallSliceOfPointers(&instance.Call_sign, valueExpr, identifierMap)
	case "RadioCommunication":
		GongUnmarshallSliceOfPointers(&instance.RadioCommunication, valueExpr, identifierMap)
	case "GroundCommunication":
		GongUnmarshallSliceOfPointers(&instance.GroundCommunication, valueExpr, identifierMap)
	case "Availability":
		GongUnmarshallSliceOfPointers(&instance.Availability, valueExpr, identifierMap)
	case "Annotation":
		GongUnmarshallSliceOfPointers(&instance.Annotation, valueExpr, identifierMap)
	case "AirportHeliport":
		GongUnmarshallSliceOfPointers(&instance.AirportHeliport, valueExpr, identifierMap)
	case "Extension":
		GongUnmarshallSliceOfPointers(&instance.Extension, valueExpr, identifierMap)
	}
	return nil
}

type AirportClearanceServiceTypeUnmarshaller struct{}

func (u *AirportClearanceServiceTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(AirportClearanceServiceType), stage, identifier, instanceName, preserveOrder)
}

func (u *AirportClearanceServiceTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*AirportClearanceServiceType)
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

type AirportSuppliesServiceTimeSlicePropertyTypeUnmarshaller struct{}

func (u *AirportSuppliesServiceTimeSlicePropertyTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(AirportSuppliesServiceTimeSlicePropertyType), stage, identifier, instanceName, preserveOrder)
}

func (u *AirportSuppliesServiceTimeSlicePropertyTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*AirportSuppliesServiceTimeSlicePropertyType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Owns":
		instance.Owns = GongExtractBool(valueExpr)
	case "AirportSuppliesServiceTimeSlice":
		GongUnmarshallPointer(&instance.AirportSuppliesServiceTimeSlice, valueExpr, identifierMap)
	}
	return nil
}

type AirportSuppliesServiceTimeSliceTypeUnmarshaller struct{}

func (u *AirportSuppliesServiceTimeSliceTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(AirportSuppliesServiceTimeSliceType), stage, identifier, instanceName, preserveOrder)
}

func (u *AirportSuppliesServiceTimeSliceTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*AirportSuppliesServiceTimeSliceType)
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
	case "Location":
		GongUnmarshallPointer(&instance.Location, valueExpr, identifierMap)
	case "ServiceProvider":
		GongUnmarshallPointer(&instance.ServiceProvider, valueExpr, identifierMap)
	case "Call_sign":
		GongUnmarshallSliceOfPointers(&instance.Call_sign, valueExpr, identifierMap)
	case "RadioCommunication":
		GongUnmarshallSliceOfPointers(&instance.RadioCommunication, valueExpr, identifierMap)
	case "GroundCommunication":
		GongUnmarshallSliceOfPointers(&instance.GroundCommunication, valueExpr, identifierMap)
	case "Availability":
		GongUnmarshallSliceOfPointers(&instance.Availability, valueExpr, identifierMap)
	case "Annotation":
		GongUnmarshallSliceOfPointers(&instance.Annotation, valueExpr, identifierMap)
	case "AirportHeliport":
		GongUnmarshallSliceOfPointers(&instance.AirportHeliport, valueExpr, identifierMap)
	case "FuelSupply":
		GongUnmarshallSliceOfPointers(&instance.FuelSupply, valueExpr, identifierMap)
	case "OilSupply":
		GongUnmarshallSliceOfPointers(&instance.OilSupply, valueExpr, identifierMap)
	case "NitrogenSupply":
		GongUnmarshallSliceOfPointers(&instance.NitrogenSupply, valueExpr, identifierMap)
	case "OxygenSupply":
		GongUnmarshallSliceOfPointers(&instance.OxygenSupply, valueExpr, identifierMap)
	case "Extension":
		GongUnmarshallSliceOfPointers(&instance.Extension, valueExpr, identifierMap)
	}
	return nil
}

type AirportSuppliesServiceTypeUnmarshaller struct{}

func (u *AirportSuppliesServiceTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(AirportSuppliesServiceType), stage, identifier, instanceName, preserveOrder)
}

func (u *AirportSuppliesServiceTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*AirportSuppliesServiceType)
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

type CallsignDetailPropertyTypeUnmarshaller struct{}

func (u *CallsignDetailPropertyTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(CallsignDetailPropertyType), stage, identifier, instanceName, preserveOrder)
}

func (u *CallsignDetailPropertyTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*CallsignDetailPropertyType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "NilReason":
		instance.NilReason = GongExtractString(valueExpr)
	case "CallsignDetail":
		GongUnmarshallPointer(&instance.CallsignDetail, valueExpr, identifierMap)
	}
	return nil
}

type CallsignDetailTypeUnmarshaller struct{}

func (u *CallsignDetailTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(CallsignDetailType), stage, identifier, instanceName, preserveOrder)
}

func (u *CallsignDetailTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*CallsignDetailType)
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

type ContactInformationPropertyTypeUnmarshaller struct{}

func (u *ContactInformationPropertyTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(ContactInformationPropertyType), stage, identifier, instanceName, preserveOrder)
}

func (u *ContactInformationPropertyTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*ContactInformationPropertyType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "NilReason":
		instance.NilReason = GongExtractString(valueExpr)
	case "ContactInformation":
		GongUnmarshallPointer(&instance.ContactInformation, valueExpr, identifierMap)
	}
	return nil
}

type ContactInformationTypeUnmarshaller struct{}

func (u *ContactInformationTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(ContactInformationType), stage, identifier, instanceName, preserveOrder)
}

func (u *ContactInformationTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*ContactInformationType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Id":
		instance.Id = GongExtractString(valueExpr)
	case "Description":
		instance.Description = GongExtractString(valueExpr)
	case "Address":
		GongUnmarshallSliceOfPointers(&instance.Address, valueExpr, identifierMap)
	case "NetworkNode":
		GongUnmarshallSliceOfPointers(&instance.NetworkNode, valueExpr, identifierMap)
	case "PhoneFax":
		GongUnmarshallSliceOfPointers(&instance.PhoneFax, valueExpr, identifierMap)
	case "Annotation":
		GongUnmarshallSliceOfPointers(&instance.Annotation, valueExpr, identifierMap)
	case "Extension":
		GongUnmarshallSliceOfPointers(&instance.Extension, valueExpr, identifierMap)
	}
	return nil
}

type DesignatedPointPropertyTypeUnmarshaller struct{}

func (u *DesignatedPointPropertyTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(DesignatedPointPropertyType), stage, identifier, instanceName, preserveOrder)
}

func (u *DesignatedPointPropertyTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*DesignatedPointPropertyType)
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

type DirectionFinderPropertyTypeUnmarshaller struct{}

func (u *DirectionFinderPropertyTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(DirectionFinderPropertyType), stage, identifier, instanceName, preserveOrder)
}

func (u *DirectionFinderPropertyTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*DirectionFinderPropertyType)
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

type FireFightingServiceTimeSlicePropertyTypeUnmarshaller struct{}

func (u *FireFightingServiceTimeSlicePropertyTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(FireFightingServiceTimeSlicePropertyType), stage, identifier, instanceName, preserveOrder)
}

func (u *FireFightingServiceTimeSlicePropertyTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*FireFightingServiceTimeSlicePropertyType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Owns":
		instance.Owns = GongExtractBool(valueExpr)
	case "FireFightingServiceTimeSlice":
		GongUnmarshallPointer(&instance.FireFightingServiceTimeSlice, valueExpr, identifierMap)
	}
	return nil
}

type FireFightingServiceTimeSliceTypeUnmarshaller struct{}

func (u *FireFightingServiceTimeSliceTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(FireFightingServiceTimeSliceType), stage, identifier, instanceName, preserveOrder)
}

func (u *FireFightingServiceTimeSliceTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*FireFightingServiceTimeSliceType)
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
	case "Location":
		GongUnmarshallPointer(&instance.Location, valueExpr, identifierMap)
	case "ServiceProvider":
		GongUnmarshallPointer(&instance.ServiceProvider, valueExpr, identifierMap)
	case "Call_sign":
		GongUnmarshallSliceOfPointers(&instance.Call_sign, valueExpr, identifierMap)
	case "RadioCommunication":
		GongUnmarshallSliceOfPointers(&instance.RadioCommunication, valueExpr, identifierMap)
	case "GroundCommunication":
		GongUnmarshallSliceOfPointers(&instance.GroundCommunication, valueExpr, identifierMap)
	case "Availability":
		GongUnmarshallSliceOfPointers(&instance.Availability, valueExpr, identifierMap)
	case "Annotation":
		GongUnmarshallSliceOfPointers(&instance.Annotation, valueExpr, identifierMap)
	case "AirportHeliport":
		GongUnmarshallSliceOfPointers(&instance.AirportHeliport, valueExpr, identifierMap)
	case "Extension":
		GongUnmarshallSliceOfPointers(&instance.Extension, valueExpr, identifierMap)
	}
	return nil
}

type FireFightingServiceTypeUnmarshaller struct{}

func (u *FireFightingServiceTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(FireFightingServiceType), stage, identifier, instanceName, preserveOrder)
}

func (u *FireFightingServiceTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*FireFightingServiceType)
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

type FuelPropertyTypeUnmarshaller struct{}

func (u *FuelPropertyTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(FuelPropertyType), stage, identifier, instanceName, preserveOrder)
}

func (u *FuelPropertyTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*FuelPropertyType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "NilReason":
		instance.NilReason = GongExtractString(valueExpr)
	case "Fuel":
		GongUnmarshallPointer(&instance.Fuel, valueExpr, identifierMap)
	}
	return nil
}

type FuelTypeUnmarshaller struct{}

func (u *FuelTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(FuelType), stage, identifier, instanceName, preserveOrder)
}

func (u *FuelTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*FuelType)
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

type GroundTrafficControlServiceTimeSlicePropertyTypeUnmarshaller struct{}

func (u *GroundTrafficControlServiceTimeSlicePropertyTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(GroundTrafficControlServiceTimeSlicePropertyType), stage, identifier, instanceName, preserveOrder)
}

func (u *GroundTrafficControlServiceTimeSlicePropertyTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*GroundTrafficControlServiceTimeSlicePropertyType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Owns":
		instance.Owns = GongExtractBool(valueExpr)
	case "GroundTrafficControlServiceTimeSlice":
		GongUnmarshallPointer(&instance.GroundTrafficControlServiceTimeSlice, valueExpr, identifierMap)
	}
	return nil
}

type GroundTrafficControlServiceTimeSliceTypeUnmarshaller struct{}

func (u *GroundTrafficControlServiceTimeSliceTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(GroundTrafficControlServiceTimeSliceType), stage, identifier, instanceName, preserveOrder)
}

func (u *GroundTrafficControlServiceTimeSliceTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*GroundTrafficControlServiceTimeSliceType)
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
	case "Location":
		GongUnmarshallPointer(&instance.Location, valueExpr, identifierMap)
	case "ServiceProvider":
		GongUnmarshallPointer(&instance.ServiceProvider, valueExpr, identifierMap)
	case "Call_sign":
		GongUnmarshallSliceOfPointers(&instance.Call_sign, valueExpr, identifierMap)
	case "RadioCommunication":
		GongUnmarshallSliceOfPointers(&instance.RadioCommunication, valueExpr, identifierMap)
	case "GroundCommunication":
		GongUnmarshallSliceOfPointers(&instance.GroundCommunication, valueExpr, identifierMap)
	case "Availability":
		GongUnmarshallSliceOfPointers(&instance.Availability, valueExpr, identifierMap)
	case "Annotation":
		GongUnmarshallSliceOfPointers(&instance.Annotation, valueExpr, identifierMap)
	case "ClientAirport":
		GongUnmarshallPointer(&instance.ClientAirport, valueExpr, identifierMap)
	case "Extension":
		GongUnmarshallSliceOfPointers(&instance.Extension, valueExpr, identifierMap)
	}
	return nil
}

type GroundTrafficControlServiceTypeUnmarshaller struct{}

func (u *GroundTrafficControlServiceTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(GroundTrafficControlServiceType), stage, identifier, instanceName, preserveOrder)
}

func (u *GroundTrafficControlServiceTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*GroundTrafficControlServiceType)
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

type HoldingPatternPropertyTypeUnmarshaller struct{}

func (u *HoldingPatternPropertyTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(HoldingPatternPropertyType), stage, identifier, instanceName, preserveOrder)
}

func (u *HoldingPatternPropertyTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*HoldingPatternPropertyType)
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

type InformationServiceTimeSlicePropertyTypeUnmarshaller struct{}

func (u *InformationServiceTimeSlicePropertyTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(InformationServiceTimeSlicePropertyType), stage, identifier, instanceName, preserveOrder)
}

func (u *InformationServiceTimeSlicePropertyTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*InformationServiceTimeSlicePropertyType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Owns":
		instance.Owns = GongExtractBool(valueExpr)
	case "InformationServiceTimeSlice":
		GongUnmarshallPointer(&instance.InformationServiceTimeSlice, valueExpr, identifierMap)
	}
	return nil
}

type InformationServiceTimeSliceTypeUnmarshaller struct{}

func (u *InformationServiceTimeSliceTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(InformationServiceTimeSliceType), stage, identifier, instanceName, preserveOrder)
}

func (u *InformationServiceTimeSliceTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*InformationServiceTimeSliceType)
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
	case "Location":
		GongUnmarshallPointer(&instance.Location, valueExpr, identifierMap)
	case "ServiceProvider":
		GongUnmarshallPointer(&instance.ServiceProvider, valueExpr, identifierMap)
	case "Call_sign":
		GongUnmarshallSliceOfPointers(&instance.Call_sign, valueExpr, identifierMap)
	case "RadioCommunication":
		GongUnmarshallSliceOfPointers(&instance.RadioCommunication, valueExpr, identifierMap)
	case "GroundCommunication":
		GongUnmarshallSliceOfPointers(&instance.GroundCommunication, valueExpr, identifierMap)
	case "Availability":
		GongUnmarshallSliceOfPointers(&instance.Availability, valueExpr, identifierMap)
	case "Annotation":
		GongUnmarshallSliceOfPointers(&instance.Annotation, valueExpr, identifierMap)
	case "NavaidBroadcast":
		GongUnmarshallSliceOfPointers(&instance.NavaidBroadcast, valueExpr, identifierMap)
	case "ClientAirspace":
		GongUnmarshallSliceOfPointers(&instance.ClientAirspace, valueExpr, identifierMap)
	case "ClientAirport":
		GongUnmarshallSliceOfPointers(&instance.ClientAirport, valueExpr, identifierMap)
	case "ClientRoute":
		GongUnmarshallSliceOfPointers(&instance.ClientRoute, valueExpr, identifierMap)
	case "ClientProcedure":
		GongUnmarshallSliceOfPointers(&instance.ClientProcedure, valueExpr, identifierMap)
	case "ClientHolding":
		GongUnmarshallSliceOfPointers(&instance.ClientHolding, valueExpr, identifierMap)
	case "ClientAerialRefuelling":
		GongUnmarshallSliceOfPointers(&instance.ClientAerialRefuelling, valueExpr, identifierMap)
	case "Extension":
		GongUnmarshallSliceOfPointers(&instance.Extension, valueExpr, identifierMap)
	}
	return nil
}

type InformationServiceTypeUnmarshaller struct{}

func (u *InformationServiceTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(InformationServiceType), stage, identifier, instanceName, preserveOrder)
}

func (u *InformationServiceTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*InformationServiceType)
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

type LightActivationPropertyTypeUnmarshaller struct{}

func (u *LightActivationPropertyTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(LightActivationPropertyType), stage, identifier, instanceName, preserveOrder)
}

func (u *LightActivationPropertyTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*LightActivationPropertyType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "NilReason":
		instance.NilReason = GongExtractString(valueExpr)
	case "LightActivation":
		GongUnmarshallPointer(&instance.LightActivation, valueExpr, identifierMap)
	}
	return nil
}

type LightActivationTypeUnmarshaller struct{}

func (u *LightActivationTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(LightActivationType), stage, identifier, instanceName, preserveOrder)
}

func (u *LightActivationTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*LightActivationType)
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

type NavaidPropertyTypeUnmarshaller struct{}

func (u *NavaidPropertyTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(NavaidPropertyType), stage, identifier, instanceName, preserveOrder)
}

func (u *NavaidPropertyTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*NavaidPropertyType)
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

type NitrogenPropertyTypeUnmarshaller struct{}

func (u *NitrogenPropertyTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(NitrogenPropertyType), stage, identifier, instanceName, preserveOrder)
}

func (u *NitrogenPropertyTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*NitrogenPropertyType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "NilReason":
		instance.NilReason = GongExtractString(valueExpr)
	case "Nitrogen":
		GongUnmarshallPointer(&instance.Nitrogen, valueExpr, identifierMap)
	}
	return nil
}

type NitrogenTypeUnmarshaller struct{}

func (u *NitrogenTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(NitrogenType), stage, identifier, instanceName, preserveOrder)
}

func (u *NitrogenTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*NitrogenType)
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

type OilPropertyTypeUnmarshaller struct{}

func (u *OilPropertyTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(OilPropertyType), stage, identifier, instanceName, preserveOrder)
}

func (u *OilPropertyTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*OilPropertyType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "NilReason":
		instance.NilReason = GongExtractString(valueExpr)
	case "Oil":
		GongUnmarshallPointer(&instance.Oil, valueExpr, identifierMap)
	}
	return nil
}

type OilTypeUnmarshaller struct{}

func (u *OilTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(OilType), stage, identifier, instanceName, preserveOrder)
}

func (u *OilTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*OilType)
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

type OnlineContactPropertyTypeUnmarshaller struct{}

func (u *OnlineContactPropertyTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(OnlineContactPropertyType), stage, identifier, instanceName, preserveOrder)
}

func (u *OnlineContactPropertyTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*OnlineContactPropertyType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "NilReason":
		instance.NilReason = GongExtractString(valueExpr)
	case "OnlineContact":
		GongUnmarshallPointer(&instance.OnlineContact, valueExpr, identifierMap)
	}
	return nil
}

type OnlineContactTypeUnmarshaller struct{}

func (u *OnlineContactTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(OnlineContactType), stage, identifier, instanceName, preserveOrder)
}

func (u *OnlineContactTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*OnlineContactType)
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

type OrganisationAuthorityAssociationPropertyTypeUnmarshaller struct{}

func (u *OrganisationAuthorityAssociationPropertyTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(OrganisationAuthorityAssociationPropertyType), stage, identifier, instanceName, preserveOrder)
}

func (u *OrganisationAuthorityAssociationPropertyTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*OrganisationAuthorityAssociationPropertyType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "NilReason":
		instance.NilReason = GongExtractString(valueExpr)
	case "OrganisationAuthorityAssociation":
		GongUnmarshallPointer(&instance.OrganisationAuthorityAssociation, valueExpr, identifierMap)
	}
	return nil
}

type OrganisationAuthorityAssociationTypeUnmarshaller struct{}

func (u *OrganisationAuthorityAssociationTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(OrganisationAuthorityAssociationType), stage, identifier, instanceName, preserveOrder)
}

func (u *OrganisationAuthorityAssociationTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*OrganisationAuthorityAssociationType)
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
	case "TheOrganisationAuthority":
		GongUnmarshallPointer(&instance.TheOrganisationAuthority, valueExpr, identifierMap)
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

type OrganisationAuthorityTimeSlicePropertyTypeUnmarshaller struct{}

func (u *OrganisationAuthorityTimeSlicePropertyTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(OrganisationAuthorityTimeSlicePropertyType), stage, identifier, instanceName, preserveOrder)
}

func (u *OrganisationAuthorityTimeSlicePropertyTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*OrganisationAuthorityTimeSlicePropertyType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Owns":
		instance.Owns = GongExtractBool(valueExpr)
	case "OrganisationAuthorityTimeSlice":
		GongUnmarshallPointer(&instance.OrganisationAuthorityTimeSlice, valueExpr, identifierMap)
	}
	return nil
}

type OrganisationAuthorityTimeSliceTypeUnmarshaller struct{}

func (u *OrganisationAuthorityTimeSliceTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(OrganisationAuthorityTimeSliceType), stage, identifier, instanceName, preserveOrder)
}

func (u *OrganisationAuthorityTimeSliceTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*OrganisationAuthorityTimeSliceType)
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
	case "Contact":
		GongUnmarshallSliceOfPointers(&instance.Contact, valueExpr, identifierMap)
	case "RelatedOrganisationAuthority":
		GongUnmarshallSliceOfPointers(&instance.RelatedOrganisationAuthority, valueExpr, identifierMap)
	case "Annotation":
		GongUnmarshallSliceOfPointers(&instance.Annotation, valueExpr, identifierMap)
	case "Extension":
		GongUnmarshallSliceOfPointers(&instance.Extension, valueExpr, identifierMap)
	}
	return nil
}

type OrganisationAuthorityTypeUnmarshaller struct{}

func (u *OrganisationAuthorityTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(OrganisationAuthorityType), stage, identifier, instanceName, preserveOrder)
}

func (u *OrganisationAuthorityTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*OrganisationAuthorityType)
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

type OxygenPropertyTypeUnmarshaller struct{}

func (u *OxygenPropertyTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(OxygenPropertyType), stage, identifier, instanceName, preserveOrder)
}

func (u *OxygenPropertyTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*OxygenPropertyType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "NilReason":
		instance.NilReason = GongExtractString(valueExpr)
	case "Oxygen":
		GongUnmarshallPointer(&instance.Oxygen, valueExpr, identifierMap)
	}
	return nil
}

type OxygenTypeUnmarshaller struct{}

func (u *OxygenTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(OxygenType), stage, identifier, instanceName, preserveOrder)
}

func (u *OxygenTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*OxygenType)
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

type PassengerServiceTimeSlicePropertyTypeUnmarshaller struct{}

func (u *PassengerServiceTimeSlicePropertyTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(PassengerServiceTimeSlicePropertyType), stage, identifier, instanceName, preserveOrder)
}

func (u *PassengerServiceTimeSlicePropertyTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*PassengerServiceTimeSlicePropertyType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Owns":
		instance.Owns = GongExtractBool(valueExpr)
	case "PassengerServiceTimeSlice":
		GongUnmarshallPointer(&instance.PassengerServiceTimeSlice, valueExpr, identifierMap)
	}
	return nil
}

type PassengerServiceTimeSliceTypeUnmarshaller struct{}

func (u *PassengerServiceTimeSliceTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(PassengerServiceTimeSliceType), stage, identifier, instanceName, preserveOrder)
}

func (u *PassengerServiceTimeSliceTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*PassengerServiceTimeSliceType)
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
	case "Location":
		GongUnmarshallPointer(&instance.Location, valueExpr, identifierMap)
	case "ServiceProvider":
		GongUnmarshallPointer(&instance.ServiceProvider, valueExpr, identifierMap)
	case "Call_sign":
		GongUnmarshallSliceOfPointers(&instance.Call_sign, valueExpr, identifierMap)
	case "RadioCommunication":
		GongUnmarshallSliceOfPointers(&instance.RadioCommunication, valueExpr, identifierMap)
	case "GroundCommunication":
		GongUnmarshallSliceOfPointers(&instance.GroundCommunication, valueExpr, identifierMap)
	case "Availability":
		GongUnmarshallSliceOfPointers(&instance.Availability, valueExpr, identifierMap)
	case "Annotation":
		GongUnmarshallSliceOfPointers(&instance.Annotation, valueExpr, identifierMap)
	case "AirportHeliport":
		GongUnmarshallSliceOfPointers(&instance.AirportHeliport, valueExpr, identifierMap)
	case "Extension":
		GongUnmarshallSliceOfPointers(&instance.Extension, valueExpr, identifierMap)
	}
	return nil
}

type PassengerServiceTypeUnmarshaller struct{}

func (u *PassengerServiceTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(PassengerServiceType), stage, identifier, instanceName, preserveOrder)
}

func (u *PassengerServiceTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*PassengerServiceType)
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

type PilotControlledLightingTimeSlicePropertyTypeUnmarshaller struct{}

func (u *PilotControlledLightingTimeSlicePropertyTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(PilotControlledLightingTimeSlicePropertyType), stage, identifier, instanceName, preserveOrder)
}

func (u *PilotControlledLightingTimeSlicePropertyTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*PilotControlledLightingTimeSlicePropertyType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Owns":
		instance.Owns = GongExtractBool(valueExpr)
	case "PilotControlledLightingTimeSlice":
		GongUnmarshallPointer(&instance.PilotControlledLightingTimeSlice, valueExpr, identifierMap)
	}
	return nil
}

type PilotControlledLightingTimeSliceTypeUnmarshaller struct{}

func (u *PilotControlledLightingTimeSliceTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(PilotControlledLightingTimeSliceType), stage, identifier, instanceName, preserveOrder)
}

func (u *PilotControlledLightingTimeSliceTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*PilotControlledLightingTimeSliceType)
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
	case "ControlledLightIntensity":
		GongUnmarshallSliceOfPointers(&instance.ControlledLightIntensity, valueExpr, identifierMap)
	case "ActivatedGroundLighting":
		GongUnmarshallSliceOfPointers(&instance.ActivatedGroundLighting, valueExpr, identifierMap)
	case "Annotation":
		GongUnmarshallSliceOfPointers(&instance.Annotation, valueExpr, identifierMap)
	case "Extension":
		GongUnmarshallSliceOfPointers(&instance.Extension, valueExpr, identifierMap)
	}
	return nil
}

type PilotControlledLightingTypeUnmarshaller struct{}

func (u *PilotControlledLightingTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(PilotControlledLightingType), stage, identifier, instanceName, preserveOrder)
}

func (u *PilotControlledLightingTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*PilotControlledLightingType)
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

type PointPropertyTypeUnmarshaller struct{}

func (u *PointPropertyTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(PointPropertyType), stage, identifier, instanceName, preserveOrder)
}

func (u *PointPropertyTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*PointPropertyType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "NilReason":
		instance.NilReason = GongExtractString(valueExpr)
	case "Point":
		GongUnmarshallPointer(&instance.Point, valueExpr, identifierMap)
	case "ElevatedPoint":
		GongUnmarshallPointer(&instance.ElevatedPoint, valueExpr, identifierMap)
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

type PostalAddressPropertyTypeUnmarshaller struct{}

func (u *PostalAddressPropertyTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(PostalAddressPropertyType), stage, identifier, instanceName, preserveOrder)
}

func (u *PostalAddressPropertyTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*PostalAddressPropertyType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "NilReason":
		instance.NilReason = GongExtractString(valueExpr)
	case "PostalAddress":
		GongUnmarshallPointer(&instance.PostalAddress, valueExpr, identifierMap)
	}
	return nil
}

type PostalAddressTypeUnmarshaller struct{}

func (u *PostalAddressTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(PostalAddressType), stage, identifier, instanceName, preserveOrder)
}

func (u *PostalAddressTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*PostalAddressType)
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

type ProcedurePropertyTypeUnmarshaller struct{}

func (u *ProcedurePropertyTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(ProcedurePropertyType), stage, identifier, instanceName, preserveOrder)
}

func (u *ProcedurePropertyTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*ProcedurePropertyType)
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

type RadioCommunicationChannelPropertyTypeUnmarshaller struct{}

func (u *RadioCommunicationChannelPropertyTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(RadioCommunicationChannelPropertyType), stage, identifier, instanceName, preserveOrder)
}

func (u *RadioCommunicationChannelPropertyTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*RadioCommunicationChannelPropertyType)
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

type RadioCommunicationChannelTimeSlicePropertyTypeUnmarshaller struct{}

func (u *RadioCommunicationChannelTimeSlicePropertyTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(RadioCommunicationChannelTimeSlicePropertyType), stage, identifier, instanceName, preserveOrder)
}

func (u *RadioCommunicationChannelTimeSlicePropertyTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*RadioCommunicationChannelTimeSlicePropertyType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Owns":
		instance.Owns = GongExtractBool(valueExpr)
	case "RadioCommunicationChannelTimeSlice":
		GongUnmarshallPointer(&instance.RadioCommunicationChannelTimeSlice, valueExpr, identifierMap)
	}
	return nil
}

type RadioCommunicationChannelTimeSliceTypeUnmarshaller struct{}

func (u *RadioCommunicationChannelTimeSliceTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(RadioCommunicationChannelTimeSliceType), stage, identifier, instanceName, preserveOrder)
}

func (u *RadioCommunicationChannelTimeSliceTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*RadioCommunicationChannelTimeSliceType)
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
	case "Location":
		GongUnmarshallSliceOfPointers(&instance.Location, valueExpr, identifierMap)
	case "Availability":
		GongUnmarshallSliceOfPointers(&instance.Availability, valueExpr, identifierMap)
	case "Annotation":
		GongUnmarshallSliceOfPointers(&instance.Annotation, valueExpr, identifierMap)
	case "Extension":
		GongUnmarshallSliceOfPointers(&instance.Extension, valueExpr, identifierMap)
	}
	return nil
}

type RadioCommunicationChannelTypeUnmarshaller struct{}

func (u *RadioCommunicationChannelTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(RadioCommunicationChannelType), stage, identifier, instanceName, preserveOrder)
}

func (u *RadioCommunicationChannelTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*RadioCommunicationChannelType)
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

type RadioCommunicationOperationalStatusPropertyTypeUnmarshaller struct{}

func (u *RadioCommunicationOperationalStatusPropertyTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(RadioCommunicationOperationalStatusPropertyType), stage, identifier, instanceName, preserveOrder)
}

func (u *RadioCommunicationOperationalStatusPropertyTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*RadioCommunicationOperationalStatusPropertyType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "NilReason":
		instance.NilReason = GongExtractString(valueExpr)
	case "RadioCommunicationOperationalStatus":
		GongUnmarshallPointer(&instance.RadioCommunicationOperationalStatus, valueExpr, identifierMap)
	}
	return nil
}

type RadioCommunicationOperationalStatusTypeUnmarshaller struct{}

func (u *RadioCommunicationOperationalStatusTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(RadioCommunicationOperationalStatusType), stage, identifier, instanceName, preserveOrder)
}

func (u *RadioCommunicationOperationalStatusTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*RadioCommunicationOperationalStatusType)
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

type RoutePortionPropertyTypeUnmarshaller struct{}

func (u *RoutePortionPropertyTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(RoutePortionPropertyType), stage, identifier, instanceName, preserveOrder)
}

func (u *RoutePortionPropertyTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*RoutePortionPropertyType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "NilReason":
		instance.NilReason = GongExtractString(valueExpr)
	case "RoutePortion":
		GongUnmarshallPointer(&instance.RoutePortion, valueExpr, identifierMap)
	}
	return nil
}

type RoutePortionTypeUnmarshaller struct{}

func (u *RoutePortionTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(RoutePortionType), stage, identifier, instanceName, preserveOrder)
}

func (u *RoutePortionTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*RoutePortionType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Id":
		instance.Id = GongExtractString(valueExpr)
	case "Description":
		instance.Description = GongExtractString(valueExpr)
	case "Start_fixDesignatedPoint":
		GongUnmarshallPointer(&instance.Start_fixDesignatedPoint, valueExpr, identifierMap)
	case "Start_navaidSystem":
		GongUnmarshallPointer(&instance.Start_navaidSystem, valueExpr, identifierMap)
	case "Start_position":
		GongUnmarshallPointer(&instance.Start_position, valueExpr, identifierMap)
	case "Start_runwayPoint":
		GongUnmarshallPointer(&instance.Start_runwayPoint, valueExpr, identifierMap)
	case "Start_aimingPoint":
		GongUnmarshallPointer(&instance.Start_aimingPoint, valueExpr, identifierMap)
	case "Start_airportReferencePoint":
		GongUnmarshallPointer(&instance.Start_airportReferencePoint, valueExpr, identifierMap)
	case "IntermediatePoint_fixDesignatedPoint":
		GongUnmarshallPointer(&instance.IntermediatePoint_fixDesignatedPoint, valueExpr, identifierMap)
	case "IntermediatePoint_navaidSystem":
		GongUnmarshallPointer(&instance.IntermediatePoint_navaidSystem, valueExpr, identifierMap)
	case "IntermediatePoint_position":
		GongUnmarshallPointer(&instance.IntermediatePoint_position, valueExpr, identifierMap)
	case "IntermediatePoint_runwayPoint":
		GongUnmarshallPointer(&instance.IntermediatePoint_runwayPoint, valueExpr, identifierMap)
	case "IntermediatePoint_aimingPoint":
		GongUnmarshallPointer(&instance.IntermediatePoint_aimingPoint, valueExpr, identifierMap)
	case "IntermediatePoint_airportReferencePoint":
		GongUnmarshallPointer(&instance.IntermediatePoint_airportReferencePoint, valueExpr, identifierMap)
	case "ReferencedRoute":
		GongUnmarshallPointer(&instance.ReferencedRoute, valueExpr, identifierMap)
	case "End_fixDesignatedPoint":
		GongUnmarshallPointer(&instance.End_fixDesignatedPoint, valueExpr, identifierMap)
	case "End_navaidSystem":
		GongUnmarshallPointer(&instance.End_navaidSystem, valueExpr, identifierMap)
	case "End_position":
		GongUnmarshallPointer(&instance.End_position, valueExpr, identifierMap)
	case "End_runwayPoint":
		GongUnmarshallPointer(&instance.End_runwayPoint, valueExpr, identifierMap)
	case "End_aimingPoint":
		GongUnmarshallPointer(&instance.End_aimingPoint, valueExpr, identifierMap)
	case "End_airportReferencePoint":
		GongUnmarshallPointer(&instance.End_airportReferencePoint, valueExpr, identifierMap)
	case "Annotation":
		GongUnmarshallSliceOfPointers(&instance.Annotation, valueExpr, identifierMap)
	case "Extension":
		GongUnmarshallSliceOfPointers(&instance.Extension, valueExpr, identifierMap)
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

type RunwayCentrelinePointPropertyTypeUnmarshaller struct{}

func (u *RunwayCentrelinePointPropertyTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(RunwayCentrelinePointPropertyType), stage, identifier, instanceName, preserveOrder)
}

func (u *RunwayCentrelinePointPropertyTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*RunwayCentrelinePointPropertyType)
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

type SearchRescueServiceTimeSlicePropertyTypeUnmarshaller struct{}

func (u *SearchRescueServiceTimeSlicePropertyTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(SearchRescueServiceTimeSlicePropertyType), stage, identifier, instanceName, preserveOrder)
}

func (u *SearchRescueServiceTimeSlicePropertyTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*SearchRescueServiceTimeSlicePropertyType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Owns":
		instance.Owns = GongExtractBool(valueExpr)
	case "SearchRescueServiceTimeSlice":
		GongUnmarshallPointer(&instance.SearchRescueServiceTimeSlice, valueExpr, identifierMap)
	}
	return nil
}

type SearchRescueServiceTimeSliceTypeUnmarshaller struct{}

func (u *SearchRescueServiceTimeSliceTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(SearchRescueServiceTimeSliceType), stage, identifier, instanceName, preserveOrder)
}

func (u *SearchRescueServiceTimeSliceTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*SearchRescueServiceTimeSliceType)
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
	case "Location":
		GongUnmarshallPointer(&instance.Location, valueExpr, identifierMap)
	case "ServiceProvider":
		GongUnmarshallPointer(&instance.ServiceProvider, valueExpr, identifierMap)
	case "Call_sign":
		GongUnmarshallSliceOfPointers(&instance.Call_sign, valueExpr, identifierMap)
	case "RadioCommunication":
		GongUnmarshallSliceOfPointers(&instance.RadioCommunication, valueExpr, identifierMap)
	case "GroundCommunication":
		GongUnmarshallSliceOfPointers(&instance.GroundCommunication, valueExpr, identifierMap)
	case "Availability":
		GongUnmarshallSliceOfPointers(&instance.Availability, valueExpr, identifierMap)
	case "Annotation":
		GongUnmarshallSliceOfPointers(&instance.Annotation, valueExpr, identifierMap)
	case "ClientAirspace":
		GongUnmarshallSliceOfPointers(&instance.ClientAirspace, valueExpr, identifierMap)
	case "ClientRoute":
		GongUnmarshallSliceOfPointers(&instance.ClientRoute, valueExpr, identifierMap)
	case "Extension":
		GongUnmarshallSliceOfPointers(&instance.Extension, valueExpr, identifierMap)
	}
	return nil
}

type SearchRescueServiceTypeUnmarshaller struct{}

func (u *SearchRescueServiceTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(SearchRescueServiceType), stage, identifier, instanceName, preserveOrder)
}

func (u *SearchRescueServiceTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*SearchRescueServiceType)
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

type ServiceOperationalStatusPropertyTypeUnmarshaller struct{}

func (u *ServiceOperationalStatusPropertyTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(ServiceOperationalStatusPropertyType), stage, identifier, instanceName, preserveOrder)
}

func (u *ServiceOperationalStatusPropertyTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*ServiceOperationalStatusPropertyType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "NilReason":
		instance.NilReason = GongExtractString(valueExpr)
	case "ServiceOperationalStatus":
		GongUnmarshallPointer(&instance.ServiceOperationalStatus, valueExpr, identifierMap)
	}
	return nil
}

type ServiceOperationalStatusTypeUnmarshaller struct{}

func (u *ServiceOperationalStatusTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(ServiceOperationalStatusType), stage, identifier, instanceName, preserveOrder)
}

func (u *ServiceOperationalStatusTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*ServiceOperationalStatusType)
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

type SpecialDateTimeSlicePropertyTypeUnmarshaller struct{}

func (u *SpecialDateTimeSlicePropertyTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(SpecialDateTimeSlicePropertyType), stage, identifier, instanceName, preserveOrder)
}

func (u *SpecialDateTimeSlicePropertyTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*SpecialDateTimeSlicePropertyType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Owns":
		instance.Owns = GongExtractBool(valueExpr)
	case "SpecialDateTimeSlice":
		GongUnmarshallPointer(&instance.SpecialDateTimeSlice, valueExpr, identifierMap)
	}
	return nil
}

type SpecialDateTimeSliceTypeUnmarshaller struct{}

func (u *SpecialDateTimeSliceTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(SpecialDateTimeSliceType), stage, identifier, instanceName, preserveOrder)
}

func (u *SpecialDateTimeSliceTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*SpecialDateTimeSliceType)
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
	case "Annotation":
		GongUnmarshallSliceOfPointers(&instance.Annotation, valueExpr, identifierMap)
	case "Authority":
		GongUnmarshallPointer(&instance.Authority, valueExpr, identifierMap)
	case "Extension":
		GongUnmarshallSliceOfPointers(&instance.Extension, valueExpr, identifierMap)
	}
	return nil
}

type SpecialDateTypeUnmarshaller struct{}

func (u *SpecialDateTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(SpecialDateType), stage, identifier, instanceName, preserveOrder)
}

func (u *SpecialDateTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*SpecialDateType)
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

type StandardLevelColumnTimeSlicePropertyTypeUnmarshaller struct{}

func (u *StandardLevelColumnTimeSlicePropertyTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(StandardLevelColumnTimeSlicePropertyType), stage, identifier, instanceName, preserveOrder)
}

func (u *StandardLevelColumnTimeSlicePropertyTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*StandardLevelColumnTimeSlicePropertyType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Owns":
		instance.Owns = GongExtractBool(valueExpr)
	case "StandardLevelColumnTimeSlice":
		GongUnmarshallPointer(&instance.StandardLevelColumnTimeSlice, valueExpr, identifierMap)
	}
	return nil
}

type StandardLevelColumnTimeSliceTypeUnmarshaller struct{}

func (u *StandardLevelColumnTimeSliceTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(StandardLevelColumnTimeSliceType), stage, identifier, instanceName, preserveOrder)
}

func (u *StandardLevelColumnTimeSliceTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*StandardLevelColumnTimeSliceType)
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
	case "UnitOfMeasurement":
		instance.UnitOfMeasurement = GongExtractString(valueExpr)
	case "Level":
		GongUnmarshallSliceOfPointers(&instance.Level, valueExpr, identifierMap)
	case "LevelTable":
		GongUnmarshallPointer(&instance.LevelTable, valueExpr, identifierMap)
	case "Annotation":
		GongUnmarshallSliceOfPointers(&instance.Annotation, valueExpr, identifierMap)
	case "Extension":
		GongUnmarshallSliceOfPointers(&instance.Extension, valueExpr, identifierMap)
	}
	return nil
}

type StandardLevelColumnTypeUnmarshaller struct{}

func (u *StandardLevelColumnTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(StandardLevelColumnType), stage, identifier, instanceName, preserveOrder)
}

func (u *StandardLevelColumnTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*StandardLevelColumnType)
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

type StandardLevelPropertyTypeUnmarshaller struct{}

func (u *StandardLevelPropertyTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(StandardLevelPropertyType), stage, identifier, instanceName, preserveOrder)
}

func (u *StandardLevelPropertyTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*StandardLevelPropertyType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "NilReason":
		instance.NilReason = GongExtractString(valueExpr)
	case "StandardLevel":
		GongUnmarshallPointer(&instance.StandardLevel, valueExpr, identifierMap)
	}
	return nil
}

type StandardLevelSectorTimeSlicePropertyTypeUnmarshaller struct{}

func (u *StandardLevelSectorTimeSlicePropertyTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(StandardLevelSectorTimeSlicePropertyType), stage, identifier, instanceName, preserveOrder)
}

func (u *StandardLevelSectorTimeSlicePropertyTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*StandardLevelSectorTimeSlicePropertyType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Owns":
		instance.Owns = GongExtractBool(valueExpr)
	case "StandardLevelSectorTimeSlice":
		GongUnmarshallPointer(&instance.StandardLevelSectorTimeSlice, valueExpr, identifierMap)
	}
	return nil
}

type StandardLevelSectorTimeSliceTypeUnmarshaller struct{}

func (u *StandardLevelSectorTimeSliceTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(StandardLevelSectorTimeSliceType), stage, identifier, instanceName, preserveOrder)
}

func (u *StandardLevelSectorTimeSliceTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*StandardLevelSectorTimeSliceType)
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
	case "ApplicableAirspace":
		GongUnmarshallSliceOfPointers(&instance.ApplicableAirspace, valueExpr, identifierMap)
	case "ApplicableLevelColumn":
		GongUnmarshallPointer(&instance.ApplicableLevelColumn, valueExpr, identifierMap)
	case "Annotation":
		GongUnmarshallSliceOfPointers(&instance.Annotation, valueExpr, identifierMap)
	case "Extension":
		GongUnmarshallSliceOfPointers(&instance.Extension, valueExpr, identifierMap)
	}
	return nil
}

type StandardLevelSectorTypeUnmarshaller struct{}

func (u *StandardLevelSectorTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(StandardLevelSectorType), stage, identifier, instanceName, preserveOrder)
}

func (u *StandardLevelSectorTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*StandardLevelSectorType)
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

type StandardLevelTablePropertyTypeUnmarshaller struct{}

func (u *StandardLevelTablePropertyTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(StandardLevelTablePropertyType), stage, identifier, instanceName, preserveOrder)
}

func (u *StandardLevelTablePropertyTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*StandardLevelTablePropertyType)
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

type StandardLevelTableTimeSlicePropertyTypeUnmarshaller struct{}

func (u *StandardLevelTableTimeSlicePropertyTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(StandardLevelTableTimeSlicePropertyType), stage, identifier, instanceName, preserveOrder)
}

func (u *StandardLevelTableTimeSlicePropertyTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*StandardLevelTableTimeSlicePropertyType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Owns":
		instance.Owns = GongExtractBool(valueExpr)
	case "StandardLevelTableTimeSlice":
		GongUnmarshallPointer(&instance.StandardLevelTableTimeSlice, valueExpr, identifierMap)
	}
	return nil
}

type StandardLevelTableTimeSliceTypeUnmarshaller struct{}

func (u *StandardLevelTableTimeSliceTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(StandardLevelTableTimeSliceType), stage, identifier, instanceName, preserveOrder)
}

func (u *StandardLevelTableTimeSliceTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*StandardLevelTableTimeSliceType)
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
	case "Annotation":
		GongUnmarshallSliceOfPointers(&instance.Annotation, valueExpr, identifierMap)
	case "Extension":
		GongUnmarshallSliceOfPointers(&instance.Extension, valueExpr, identifierMap)
	}
	return nil
}

type StandardLevelTableTypeUnmarshaller struct{}

func (u *StandardLevelTableTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(StandardLevelTableType), stage, identifier, instanceName, preserveOrder)
}

func (u *StandardLevelTableTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*StandardLevelTableType)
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

type StandardLevelTypeUnmarshaller struct{}

func (u *StandardLevelTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(StandardLevelType), stage, identifier, instanceName, preserveOrder)
}

func (u *StandardLevelTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*StandardLevelType)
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

type TelephoneContactPropertyTypeUnmarshaller struct{}

func (u *TelephoneContactPropertyTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(TelephoneContactPropertyType), stage, identifier, instanceName, preserveOrder)
}

func (u *TelephoneContactPropertyTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*TelephoneContactPropertyType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "NilReason":
		instance.NilReason = GongExtractString(valueExpr)
	case "TelephoneContact":
		GongUnmarshallPointer(&instance.TelephoneContact, valueExpr, identifierMap)
	}
	return nil
}

type TelephoneContactTypeUnmarshaller struct{}

func (u *TelephoneContactTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(TelephoneContactType), stage, identifier, instanceName, preserveOrder)
}

func (u *TelephoneContactTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*TelephoneContactType)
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

type TouchDownLiftOffPropertyTypeUnmarshaller struct{}

func (u *TouchDownLiftOffPropertyTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(TouchDownLiftOffPropertyType), stage, identifier, instanceName, preserveOrder)
}

func (u *TouchDownLiftOffPropertyTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*TouchDownLiftOffPropertyType)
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

type UnitAvailabilityPropertyTypeUnmarshaller struct{}

func (u *UnitAvailabilityPropertyTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(UnitAvailabilityPropertyType), stage, identifier, instanceName, preserveOrder)
}

func (u *UnitAvailabilityPropertyTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*UnitAvailabilityPropertyType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "NilReason":
		instance.NilReason = GongExtractString(valueExpr)
	case "UnitAvailability":
		GongUnmarshallPointer(&instance.UnitAvailability, valueExpr, identifierMap)
	}
	return nil
}

type UnitAvailabilityTypeUnmarshaller struct{}

func (u *UnitAvailabilityTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(UnitAvailabilityType), stage, identifier, instanceName, preserveOrder)
}

func (u *UnitAvailabilityTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*UnitAvailabilityType)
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

type UnitDependencyPropertyTypeUnmarshaller struct{}

func (u *UnitDependencyPropertyTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(UnitDependencyPropertyType), stage, identifier, instanceName, preserveOrder)
}

func (u *UnitDependencyPropertyTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*UnitDependencyPropertyType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "NilReason":
		instance.NilReason = GongExtractString(valueExpr)
	case "UnitDependency":
		GongUnmarshallPointer(&instance.UnitDependency, valueExpr, identifierMap)
	}
	return nil
}

type UnitDependencyTypeUnmarshaller struct{}

func (u *UnitDependencyTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(UnitDependencyType), stage, identifier, instanceName, preserveOrder)
}

func (u *UnitDependencyTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*UnitDependencyType)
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
	case "TheUnit":
		GongUnmarshallPointer(&instance.TheUnit, valueExpr, identifierMap)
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

type UnitTimeSlicePropertyTypeUnmarshaller struct{}

func (u *UnitTimeSlicePropertyTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(UnitTimeSlicePropertyType), stage, identifier, instanceName, preserveOrder)
}

func (u *UnitTimeSlicePropertyTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*UnitTimeSlicePropertyType)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Owns":
		instance.Owns = GongExtractBool(valueExpr)
	case "UnitTimeSlice":
		GongUnmarshallPointer(&instance.UnitTimeSlice, valueExpr, identifierMap)
	}
	return nil
}

type UnitTimeSliceTypeUnmarshaller struct{}

func (u *UnitTimeSliceTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(UnitTimeSliceType), stage, identifier, instanceName, preserveOrder)
}

func (u *UnitTimeSliceTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*UnitTimeSliceType)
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
	case "Position":
		GongUnmarshallPointer(&instance.Position, valueExpr, identifierMap)
	case "AirportLocation":
		GongUnmarshallPointer(&instance.AirportLocation, valueExpr, identifierMap)
	case "OwnerOrganisation":
		GongUnmarshallPointer(&instance.OwnerOrganisation, valueExpr, identifierMap)
	case "Contact":
		GongUnmarshallSliceOfPointers(&instance.Contact, valueExpr, identifierMap)
	case "RelatedUnit":
		GongUnmarshallSliceOfPointers(&instance.RelatedUnit, valueExpr, identifierMap)
	case "Availability":
		GongUnmarshallSliceOfPointers(&instance.Availability, valueExpr, identifierMap)
	case "Annotation":
		GongUnmarshallSliceOfPointers(&instance.Annotation, valueExpr, identifierMap)
	case "Extension":
		GongUnmarshallSliceOfPointers(&instance.Extension, valueExpr, identifierMap)
	}
	return nil
}

type UnitTypeUnmarshaller struct{}

func (u *UnitTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(UnitType), stage, identifier, instanceName, preserveOrder)
}

func (u *UnitTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*UnitType)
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

type VORPropertyTypeUnmarshaller struct{}

func (u *VORPropertyTypeUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(VORPropertyType), stage, identifier, instanceName, preserveOrder)
}

func (u *VORPropertyTypeUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*VORPropertyType)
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
