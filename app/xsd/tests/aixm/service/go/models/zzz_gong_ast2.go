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
	"github.com/fullstack-lang/gong/app/xsd/tests/aixm/service/go/models/aixmfeatures"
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

// ParseAstOwnDirectory parses only this stage's own file (stage_service.go) inside dirPath
func (stage *Stage) ParseAstOwnDirectory(dirPath string, preserveOrder bool) error {
	stageFilePath := filepath.Join(dirPath, "stage_service.go")
	if _, err := os.Stat(stageFilePath); os.IsNotExist(err) {
		return nil
	}
	inFile, fset, err := gong_runtime.ParseAstFile(stageFilePath)
	if err != nil {
		return err
	}
	return stage.ParseAstFileFromAst(inFile, fset, preserveOrder)
}

// ParseAstOwnDirectoryFiles parses only this stage's own file (stage_service.go) from an in-memory directory map
func (stage *Stage) ParseAstOwnDirectoryFiles(files map[string][]byte, preserveOrder bool) error {
	raw, ok := files["stage_service.go"]
	if !ok {
		return nil
	}
	fset := token.NewFileSet()
	inFile, err := parser.ParseFile(fset, "stage_service.go", raw, parser.ParseComments)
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
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.A_extension_4]() {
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
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AbstractAirportGroundServiceType]() {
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
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AbstractServiceType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AbstractTrafficSeparationServiceType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AerialRefuellingPropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AirTrafficControlServiceTimeSlicePropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AirTrafficControlServiceTimeSliceType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AirTrafficControlServiceType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AirTrafficManagementServiceTimeSlicePropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AirTrafficManagementServiceTimeSliceType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AirTrafficManagementServiceType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AircraftGroundServiceTimeSlicePropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AircraftGroundServiceTimeSliceType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AircraftGroundServiceType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AirportClearanceServiceTimeSlicePropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AirportClearanceServiceTimeSliceType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AirportClearanceServiceType]() {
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
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AirportSuppliesServiceTimeSlicePropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AirportSuppliesServiceTimeSliceType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.AirportSuppliesServiceType]() {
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
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.CallsignDetailPropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.CallsignDetailType]() {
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
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.DesignatedPointPropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.DirectionFinderPropertyType]() {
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
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.FireFightingServiceTimeSlicePropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.FireFightingServiceTimeSliceType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.FireFightingServiceType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.FuelPropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.FuelType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.GroundLightSystemPropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.GroundTrafficControlServiceTimeSlicePropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.GroundTrafficControlServiceTimeSliceType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.GroundTrafficControlServiceType]() {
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
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.InformationServiceTimeSlicePropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.InformationServiceTimeSliceType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.InformationServiceType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.LightActivationPropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.LightActivationType]() {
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
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NavaidPropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NitrogenPropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.NitrogenType]() {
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
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.OilPropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.OilType]() {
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
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.OrganisationAuthorityAssociationPropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.OrganisationAuthorityAssociationType]() {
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
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.OrganisationAuthorityTimeSlicePropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.OrganisationAuthorityTimeSliceType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.OrganisationAuthorityType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.OxygenPropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.OxygenType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PassengerServiceTimeSlicePropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PassengerServiceTimeSliceType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PassengerServiceType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PilotControlledLightingTimeSlicePropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PilotControlledLightingTimeSliceType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.PilotControlledLightingType]() {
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
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ProcedurePropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.RadioCommunicationChannelPropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.RadioCommunicationChannelTimeSlicePropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.RadioCommunicationChannelTimeSliceType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.RadioCommunicationChannelType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.RadioCommunicationOperationalStatusPropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.RadioCommunicationOperationalStatusType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.RoutePortionPropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.RoutePortionType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.RoutePropertyType]() {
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
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SearchRescueServiceTimeSlicePropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SearchRescueServiceTimeSliceType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SearchRescueServiceType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ServiceOperationalStatusPropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.ServiceOperationalStatusType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SpecialDateTimeSlicePropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SpecialDateTimeSliceType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.SpecialDateType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.StandardLevelColumnPropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.StandardLevelColumnTimeSlicePropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.StandardLevelColumnTimeSliceType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.StandardLevelColumnType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.StandardLevelPropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.StandardLevelSectorTimeSlicePropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.StandardLevelSectorTimeSliceType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.StandardLevelSectorType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.StandardLevelTablePropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.StandardLevelTableTimeSlicePropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.StandardLevelTableTimeSliceType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.StandardLevelTableType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.StandardLevelType]() {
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
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.UnitAvailabilityPropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.UnitAvailabilityType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.UnitDependencyPropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.UnitDependencyType]() {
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
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.UnitTimeSlicePropertyType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.UnitTimeSliceType]() {
			if exp := tmpStage.AixmfeaturesStage.GetInstanceExportIdent(inst); exp != "" && !tmpStage.AixmfeaturesStage.IsExternalInstance(inst) {
				ord := tmpStage.AixmfeaturesStage.GetOrder(inst)
				inst.StagePreserveOrder(stage.AixmfeaturesStage, 1000000+ord)
				stage.AixmfeaturesStage.RegisterExternalExport(inst, alias, importPath, exp, dirPath)
			}
		}
		for _, inst := range tmpStage.AixmfeaturesStage.GetInstancesByOrder[*aixmfeatures.UnitType]() {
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
		"github.com/fullstack-lang/gong/app/xsd/tests/aixm/service/go/models/xlink": true,
		"github.com/fullstack-lang/gong/app/xsd/tests/aixm/service/go/models/gml": true,
		"github.com/fullstack-lang/gong/app/xsd/tests/aixm/service/go/models/aixmabstractgmlobjecttypes": true,
		"github.com/fullstack-lang/gong/app/xsd/tests/aixm/service/go/models/aixmdatatypes": true,
		"github.com/fullstack-lang/gong/app/xsd/tests/aixm/service/go/models/aixmfeatures": true,
		"github.com/fullstack-lang/gong/app/xsd/tests/aixm/service/go/models": true,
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
		case "github.com/fullstack-lang/gong/app/xsd/tests/aixm/service/go/models":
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
			identifierMap[strings.Replace(instance.GongGetIdentifier(stage), "__models__", "__service__", 1)] = instance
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
		} else if pkgAlias == "" || pkgAlias == "models" || pkgAlias == "service" || len(inFile.Imports) == 0 {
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
			case "AbstractAirportGroundServiceType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.AbstractAirportGroundServiceTypeOrder {
							stage.AixmfeaturesStage.AbstractAirportGroundServiceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.AbstractAirportGroundServiceType)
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
			case "AbstractServiceType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.AbstractServiceTypeOrder {
							stage.AixmfeaturesStage.AbstractServiceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.AbstractServiceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AbstractTrafficSeparationServiceType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.AbstractTrafficSeparationServiceTypeOrder {
							stage.AixmfeaturesStage.AbstractTrafficSeparationServiceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.AbstractTrafficSeparationServiceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AerialRefuellingPropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.AerialRefuellingPropertyTypeOrder {
							stage.AixmfeaturesStage.AerialRefuellingPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.AerialRefuellingPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AirTrafficControlServiceTimeSlicePropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.AirTrafficControlServiceTimeSlicePropertyTypeOrder {
							stage.AixmfeaturesStage.AirTrafficControlServiceTimeSlicePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.AirTrafficControlServiceTimeSlicePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AirTrafficControlServiceTimeSliceType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.AirTrafficControlServiceTimeSliceTypeOrder {
							stage.AixmfeaturesStage.AirTrafficControlServiceTimeSliceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.AirTrafficControlServiceTimeSliceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AirTrafficControlServiceType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.AirTrafficControlServiceTypeOrder {
							stage.AixmfeaturesStage.AirTrafficControlServiceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.AirTrafficControlServiceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AirTrafficManagementServiceTimeSlicePropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.AirTrafficManagementServiceTimeSlicePropertyTypeOrder {
							stage.AixmfeaturesStage.AirTrafficManagementServiceTimeSlicePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.AirTrafficManagementServiceTimeSlicePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AirTrafficManagementServiceTimeSliceType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.AirTrafficManagementServiceTimeSliceTypeOrder {
							stage.AixmfeaturesStage.AirTrafficManagementServiceTimeSliceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.AirTrafficManagementServiceTimeSliceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AirTrafficManagementServiceType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.AirTrafficManagementServiceTypeOrder {
							stage.AixmfeaturesStage.AirTrafficManagementServiceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.AirTrafficManagementServiceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AircraftGroundServiceTimeSlicePropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.AircraftGroundServiceTimeSlicePropertyTypeOrder {
							stage.AixmfeaturesStage.AircraftGroundServiceTimeSlicePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.AircraftGroundServiceTimeSlicePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AircraftGroundServiceTimeSliceType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.AircraftGroundServiceTimeSliceTypeOrder {
							stage.AixmfeaturesStage.AircraftGroundServiceTimeSliceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.AircraftGroundServiceTimeSliceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AircraftGroundServiceType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.AircraftGroundServiceTypeOrder {
							stage.AixmfeaturesStage.AircraftGroundServiceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.AircraftGroundServiceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AirportClearanceServiceTimeSlicePropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.AirportClearanceServiceTimeSlicePropertyTypeOrder {
							stage.AixmfeaturesStage.AirportClearanceServiceTimeSlicePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.AirportClearanceServiceTimeSlicePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AirportClearanceServiceTimeSliceType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.AirportClearanceServiceTimeSliceTypeOrder {
							stage.AixmfeaturesStage.AirportClearanceServiceTimeSliceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.AirportClearanceServiceTimeSliceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AirportClearanceServiceType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.AirportClearanceServiceTypeOrder {
							stage.AixmfeaturesStage.AirportClearanceServiceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.AirportClearanceServiceType)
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
			case "AirportSuppliesServiceTimeSlicePropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.AirportSuppliesServiceTimeSlicePropertyTypeOrder {
							stage.AixmfeaturesStage.AirportSuppliesServiceTimeSlicePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.AirportSuppliesServiceTimeSlicePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AirportSuppliesServiceTimeSliceType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.AirportSuppliesServiceTimeSliceTypeOrder {
							stage.AixmfeaturesStage.AirportSuppliesServiceTimeSliceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.AirportSuppliesServiceTimeSliceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "AirportSuppliesServiceType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.AirportSuppliesServiceTypeOrder {
							stage.AixmfeaturesStage.AirportSuppliesServiceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.AirportSuppliesServiceType)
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
			case "CallsignDetailPropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.CallsignDetailPropertyTypeOrder {
							stage.AixmfeaturesStage.CallsignDetailPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.CallsignDetailPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "CallsignDetailType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.CallsignDetailTypeOrder {
							stage.AixmfeaturesStage.CallsignDetailTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.CallsignDetailType)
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
			case "DirectionFinderPropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.DirectionFinderPropertyTypeOrder {
							stage.AixmfeaturesStage.DirectionFinderPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.DirectionFinderPropertyType)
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
			case "FireFightingServiceTimeSlicePropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.FireFightingServiceTimeSlicePropertyTypeOrder {
							stage.AixmfeaturesStage.FireFightingServiceTimeSlicePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.FireFightingServiceTimeSlicePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "FireFightingServiceTimeSliceType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.FireFightingServiceTimeSliceTypeOrder {
							stage.AixmfeaturesStage.FireFightingServiceTimeSliceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.FireFightingServiceTimeSliceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "FireFightingServiceType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.FireFightingServiceTypeOrder {
							stage.AixmfeaturesStage.FireFightingServiceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.FireFightingServiceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "FuelPropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.FuelPropertyTypeOrder {
							stage.AixmfeaturesStage.FuelPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.FuelPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "FuelType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.FuelTypeOrder {
							stage.AixmfeaturesStage.FuelTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.FuelType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "GroundLightSystemPropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.GroundLightSystemPropertyTypeOrder {
							stage.AixmfeaturesStage.GroundLightSystemPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.GroundLightSystemPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "GroundTrafficControlServiceTimeSlicePropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.GroundTrafficControlServiceTimeSlicePropertyTypeOrder {
							stage.AixmfeaturesStage.GroundTrafficControlServiceTimeSlicePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.GroundTrafficControlServiceTimeSlicePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "GroundTrafficControlServiceTimeSliceType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.GroundTrafficControlServiceTimeSliceTypeOrder {
							stage.AixmfeaturesStage.GroundTrafficControlServiceTimeSliceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.GroundTrafficControlServiceTimeSliceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "GroundTrafficControlServiceType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.GroundTrafficControlServiceTypeOrder {
							stage.AixmfeaturesStage.GroundTrafficControlServiceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.GroundTrafficControlServiceType)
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
			case "InformationServiceTimeSlicePropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.InformationServiceTimeSlicePropertyTypeOrder {
							stage.AixmfeaturesStage.InformationServiceTimeSlicePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.InformationServiceTimeSlicePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "InformationServiceTimeSliceType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.InformationServiceTimeSliceTypeOrder {
							stage.AixmfeaturesStage.InformationServiceTimeSliceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.InformationServiceTimeSliceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "InformationServiceType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.InformationServiceTypeOrder {
							stage.AixmfeaturesStage.InformationServiceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.InformationServiceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "LightActivationPropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.LightActivationPropertyTypeOrder {
							stage.AixmfeaturesStage.LightActivationPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.LightActivationPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "LightActivationType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.LightActivationTypeOrder {
							stage.AixmfeaturesStage.LightActivationTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.LightActivationType)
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
			case "NitrogenPropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.NitrogenPropertyTypeOrder {
							stage.AixmfeaturesStage.NitrogenPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.NitrogenPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "NitrogenType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.NitrogenTypeOrder {
							stage.AixmfeaturesStage.NitrogenTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.NitrogenType)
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
			case "OilPropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.OilPropertyTypeOrder {
							stage.AixmfeaturesStage.OilPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.OilPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "OilType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.OilTypeOrder {
							stage.AixmfeaturesStage.OilTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.OilType)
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
			case "OrganisationAuthorityAssociationPropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.OrganisationAuthorityAssociationPropertyTypeOrder {
							stage.AixmfeaturesStage.OrganisationAuthorityAssociationPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.OrganisationAuthorityAssociationPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "OrganisationAuthorityAssociationType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.OrganisationAuthorityAssociationTypeOrder {
							stage.AixmfeaturesStage.OrganisationAuthorityAssociationTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.OrganisationAuthorityAssociationType)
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
			case "OrganisationAuthorityTimeSlicePropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.OrganisationAuthorityTimeSlicePropertyTypeOrder {
							stage.AixmfeaturesStage.OrganisationAuthorityTimeSlicePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.OrganisationAuthorityTimeSlicePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "OrganisationAuthorityTimeSliceType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.OrganisationAuthorityTimeSliceTypeOrder {
							stage.AixmfeaturesStage.OrganisationAuthorityTimeSliceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.OrganisationAuthorityTimeSliceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "OrganisationAuthorityType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.OrganisationAuthorityTypeOrder {
							stage.AixmfeaturesStage.OrganisationAuthorityTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.OrganisationAuthorityType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "OxygenPropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.OxygenPropertyTypeOrder {
							stage.AixmfeaturesStage.OxygenPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.OxygenPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "OxygenType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.OxygenTypeOrder {
							stage.AixmfeaturesStage.OxygenTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.OxygenType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "PassengerServiceTimeSlicePropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.PassengerServiceTimeSlicePropertyTypeOrder {
							stage.AixmfeaturesStage.PassengerServiceTimeSlicePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.PassengerServiceTimeSlicePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "PassengerServiceTimeSliceType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.PassengerServiceTimeSliceTypeOrder {
							stage.AixmfeaturesStage.PassengerServiceTimeSliceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.PassengerServiceTimeSliceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "PassengerServiceType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.PassengerServiceTypeOrder {
							stage.AixmfeaturesStage.PassengerServiceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.PassengerServiceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "PilotControlledLightingTimeSlicePropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.PilotControlledLightingTimeSlicePropertyTypeOrder {
							stage.AixmfeaturesStage.PilotControlledLightingTimeSlicePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.PilotControlledLightingTimeSlicePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "PilotControlledLightingTimeSliceType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.PilotControlledLightingTimeSliceTypeOrder {
							stage.AixmfeaturesStage.PilotControlledLightingTimeSliceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.PilotControlledLightingTimeSliceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "PilotControlledLightingType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.PilotControlledLightingTypeOrder {
							stage.AixmfeaturesStage.PilotControlledLightingTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.PilotControlledLightingType)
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
			case "RadioCommunicationChannelPropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.RadioCommunicationChannelPropertyTypeOrder {
							stage.AixmfeaturesStage.RadioCommunicationChannelPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.RadioCommunicationChannelPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "RadioCommunicationChannelTimeSlicePropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.RadioCommunicationChannelTimeSlicePropertyTypeOrder {
							stage.AixmfeaturesStage.RadioCommunicationChannelTimeSlicePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.RadioCommunicationChannelTimeSlicePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "RadioCommunicationChannelTimeSliceType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.RadioCommunicationChannelTimeSliceTypeOrder {
							stage.AixmfeaturesStage.RadioCommunicationChannelTimeSliceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.RadioCommunicationChannelTimeSliceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "RadioCommunicationChannelType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.RadioCommunicationChannelTypeOrder {
							stage.AixmfeaturesStage.RadioCommunicationChannelTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.RadioCommunicationChannelType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "RadioCommunicationOperationalStatusPropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.RadioCommunicationOperationalStatusPropertyTypeOrder {
							stage.AixmfeaturesStage.RadioCommunicationOperationalStatusPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.RadioCommunicationOperationalStatusPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "RadioCommunicationOperationalStatusType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.RadioCommunicationOperationalStatusTypeOrder {
							stage.AixmfeaturesStage.RadioCommunicationOperationalStatusTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.RadioCommunicationOperationalStatusType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "RoutePortionPropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.RoutePortionPropertyTypeOrder {
							stage.AixmfeaturesStage.RoutePortionPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.RoutePortionPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "RoutePortionType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.RoutePortionTypeOrder {
							stage.AixmfeaturesStage.RoutePortionTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.RoutePortionType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "RoutePropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.RoutePropertyTypeOrder {
							stage.AixmfeaturesStage.RoutePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.RoutePropertyType)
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
			case "SearchRescueServiceTimeSlicePropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.SearchRescueServiceTimeSlicePropertyTypeOrder {
							stage.AixmfeaturesStage.SearchRescueServiceTimeSlicePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.SearchRescueServiceTimeSlicePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "SearchRescueServiceTimeSliceType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.SearchRescueServiceTimeSliceTypeOrder {
							stage.AixmfeaturesStage.SearchRescueServiceTimeSliceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.SearchRescueServiceTimeSliceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "SearchRescueServiceType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.SearchRescueServiceTypeOrder {
							stage.AixmfeaturesStage.SearchRescueServiceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.SearchRescueServiceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ServiceOperationalStatusPropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.ServiceOperationalStatusPropertyTypeOrder {
							stage.AixmfeaturesStage.ServiceOperationalStatusPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.ServiceOperationalStatusPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "ServiceOperationalStatusType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.ServiceOperationalStatusTypeOrder {
							stage.AixmfeaturesStage.ServiceOperationalStatusTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.ServiceOperationalStatusType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "SpecialDateTimeSlicePropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.SpecialDateTimeSlicePropertyTypeOrder {
							stage.AixmfeaturesStage.SpecialDateTimeSlicePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.SpecialDateTimeSlicePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "SpecialDateTimeSliceType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.SpecialDateTimeSliceTypeOrder {
							stage.AixmfeaturesStage.SpecialDateTimeSliceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.SpecialDateTimeSliceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "SpecialDateType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.SpecialDateTypeOrder {
							stage.AixmfeaturesStage.SpecialDateTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.SpecialDateType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "StandardLevelColumnPropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.StandardLevelColumnPropertyTypeOrder {
							stage.AixmfeaturesStage.StandardLevelColumnPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.StandardLevelColumnPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "StandardLevelColumnTimeSlicePropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.StandardLevelColumnTimeSlicePropertyTypeOrder {
							stage.AixmfeaturesStage.StandardLevelColumnTimeSlicePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.StandardLevelColumnTimeSlicePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "StandardLevelColumnTimeSliceType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.StandardLevelColumnTimeSliceTypeOrder {
							stage.AixmfeaturesStage.StandardLevelColumnTimeSliceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.StandardLevelColumnTimeSliceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "StandardLevelColumnType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.StandardLevelColumnTypeOrder {
							stage.AixmfeaturesStage.StandardLevelColumnTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.StandardLevelColumnType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "StandardLevelPropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.StandardLevelPropertyTypeOrder {
							stage.AixmfeaturesStage.StandardLevelPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.StandardLevelPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "StandardLevelSectorTimeSlicePropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.StandardLevelSectorTimeSlicePropertyTypeOrder {
							stage.AixmfeaturesStage.StandardLevelSectorTimeSlicePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.StandardLevelSectorTimeSlicePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "StandardLevelSectorTimeSliceType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.StandardLevelSectorTimeSliceTypeOrder {
							stage.AixmfeaturesStage.StandardLevelSectorTimeSliceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.StandardLevelSectorTimeSliceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "StandardLevelSectorType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.StandardLevelSectorTypeOrder {
							stage.AixmfeaturesStage.StandardLevelSectorTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.StandardLevelSectorType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "StandardLevelTablePropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.StandardLevelTablePropertyTypeOrder {
							stage.AixmfeaturesStage.StandardLevelTablePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.StandardLevelTablePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "StandardLevelTableTimeSlicePropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.StandardLevelTableTimeSlicePropertyTypeOrder {
							stage.AixmfeaturesStage.StandardLevelTableTimeSlicePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.StandardLevelTableTimeSlicePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "StandardLevelTableTimeSliceType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.StandardLevelTableTimeSliceTypeOrder {
							stage.AixmfeaturesStage.StandardLevelTableTimeSliceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.StandardLevelTableTimeSliceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "StandardLevelTableType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.StandardLevelTableTypeOrder {
							stage.AixmfeaturesStage.StandardLevelTableTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.StandardLevelTableType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "StandardLevelType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.StandardLevelTypeOrder {
							stage.AixmfeaturesStage.StandardLevelTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.StandardLevelType)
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
			case "UnitAvailabilityPropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.UnitAvailabilityPropertyTypeOrder {
							stage.AixmfeaturesStage.UnitAvailabilityPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.UnitAvailabilityPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "UnitAvailabilityType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.UnitAvailabilityTypeOrder {
							stage.AixmfeaturesStage.UnitAvailabilityTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.UnitAvailabilityType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "UnitDependencyPropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.UnitDependencyPropertyTypeOrder {
							stage.AixmfeaturesStage.UnitDependencyPropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.UnitDependencyPropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "UnitDependencyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.UnitDependencyTypeOrder {
							stage.AixmfeaturesStage.UnitDependencyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.UnitDependencyType)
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
			case "UnitTimeSlicePropertyType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.UnitTimeSlicePropertyTypeOrder {
							stage.AixmfeaturesStage.UnitTimeSlicePropertyTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.UnitTimeSlicePropertyType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "UnitTimeSliceType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.UnitTimeSliceTypeOrder {
							stage.AixmfeaturesStage.UnitTimeSliceTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.UnitTimeSliceType)
					if ev.InstanceName != "" {
						ptr.SetName(ev.InstanceName)
					}
					identifierMap[ev.Ident] = ptr
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.SetInstanceExportIdent(ptr, ev.Ident)
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
					}
				}
			case "UnitType":
				if ev.IsTombstone {
					if stage.AixmfeaturesStage != nil {
						stage.AixmfeaturesStage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
						if ev.HasOrder && ev.Order >= stage.AixmfeaturesStage.UnitTypeOrder {
							stage.AixmfeaturesStage.UnitTypeOrder = ev.Order + 1
						}
					}
				} else {
					ptr := new(aixmfeatures.UnitType)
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
		case *aixmfeatures.A_extension_4:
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
		case *aixmfeatures.AbstractAirportGroundServiceType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.AbstractPropertiesWithScheduleType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.AbstractServiceType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.AbstractTrafficSeparationServiceType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.AerialRefuellingPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.AirTrafficControlServiceTimeSlicePropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.AirTrafficControlServiceTimeSliceType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.AirTrafficControlServiceType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.AirTrafficManagementServiceTimeSlicePropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.AirTrafficManagementServiceTimeSliceType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.AirTrafficManagementServiceType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.AircraftGroundServiceTimeSlicePropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.AircraftGroundServiceTimeSliceType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.AircraftGroundServiceType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.AirportClearanceServiceTimeSlicePropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.AirportClearanceServiceTimeSliceType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.AirportClearanceServiceType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.AirportHeliportPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.AirportSuppliesServiceTimeSlicePropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.AirportSuppliesServiceTimeSliceType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.AirportSuppliesServiceType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.AirspacePropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.CallsignDetailPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.CallsignDetailType:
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
		case *aixmfeatures.DesignatedPointPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.DirectionFinderPropertyType:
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
		case *aixmfeatures.FireFightingServiceTimeSlicePropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.FireFightingServiceTimeSliceType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.FireFightingServiceType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.FuelPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.FuelType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.GroundLightSystemPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.GroundTrafficControlServiceTimeSlicePropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.GroundTrafficControlServiceTimeSliceType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.GroundTrafficControlServiceType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.HoldingPatternPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.InformationServiceTimeSlicePropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.InformationServiceTimeSliceType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.InformationServiceType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.LightActivationPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.LightActivationType:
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
		case *aixmfeatures.NavaidPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.NitrogenPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.NitrogenType:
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
		case *aixmfeatures.OilPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.OilType:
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
		case *aixmfeatures.OrganisationAuthorityAssociationPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.OrganisationAuthorityAssociationType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.OrganisationAuthorityPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.OrganisationAuthorityTimeSlicePropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.OrganisationAuthorityTimeSliceType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.OrganisationAuthorityType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.OxygenPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.OxygenType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.PassengerServiceTimeSlicePropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.PassengerServiceTimeSliceType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.PassengerServiceType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.PilotControlledLightingTimeSlicePropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.PilotControlledLightingTimeSliceType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.PilotControlledLightingType:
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
		case *aixmfeatures.ProcedurePropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.RadioCommunicationChannelPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.RadioCommunicationChannelTimeSlicePropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.RadioCommunicationChannelTimeSliceType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.RadioCommunicationChannelType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.RadioCommunicationOperationalStatusPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.RadioCommunicationOperationalStatusType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.RoutePortionPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.RoutePortionType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.RoutePropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.RunwayCentrelinePointPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.SearchRescueServiceTimeSlicePropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.SearchRescueServiceTimeSliceType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.SearchRescueServiceType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.ServiceOperationalStatusPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.ServiceOperationalStatusType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.SpecialDateTimeSlicePropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.SpecialDateTimeSliceType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.SpecialDateType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.StandardLevelColumnPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.StandardLevelColumnTimeSlicePropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.StandardLevelColumnTimeSliceType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.StandardLevelColumnType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.StandardLevelPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.StandardLevelSectorTimeSlicePropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.StandardLevelSectorTimeSliceType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.StandardLevelSectorType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.StandardLevelTablePropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.StandardLevelTableTimeSlicePropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.StandardLevelTableTimeSliceType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.StandardLevelTableType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.StandardLevelType:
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
		case *aixmfeatures.UnitAvailabilityPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.UnitAvailabilityType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.UnitDependencyPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.UnitDependencyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.UnitPropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.UnitTimeSlicePropertyType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.UnitTimeSliceType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.UnitType:
			if stage.AixmfeaturesStage != nil {
				__gong__stageExportedInit(preInst, stage.AixmfeaturesStage, localIdent, expIdent, preserveOrder)
			}
		case *aixmfeatures.VORPropertyType:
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
					} else if pkgAlias == "" || pkgAlias == "models" || pkgAlias == "service" || len(inFile.Imports) == 0 {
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
				case "A_extension_4":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.A_extension_4), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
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
				case "AbstractAirportGroundServiceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.AbstractAirportGroundServiceType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "AbstractPropertiesWithScheduleType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.AbstractPropertiesWithScheduleType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "AbstractServiceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.AbstractServiceType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "AbstractTrafficSeparationServiceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.AbstractTrafficSeparationServiceType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "AerialRefuellingPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.AerialRefuellingPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "AirTrafficControlServiceTimeSlicePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.AirTrafficControlServiceTimeSlicePropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "AirTrafficControlServiceTimeSliceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.AirTrafficControlServiceTimeSliceType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "AirTrafficControlServiceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.AirTrafficControlServiceType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "AirTrafficManagementServiceTimeSlicePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.AirTrafficManagementServiceTimeSlicePropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "AirTrafficManagementServiceTimeSliceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.AirTrafficManagementServiceTimeSliceType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "AirTrafficManagementServiceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.AirTrafficManagementServiceType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "AircraftGroundServiceTimeSlicePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.AircraftGroundServiceTimeSlicePropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "AircraftGroundServiceTimeSliceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.AircraftGroundServiceTimeSliceType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "AircraftGroundServiceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.AircraftGroundServiceType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "AirportClearanceServiceTimeSlicePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.AirportClearanceServiceTimeSlicePropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "AirportClearanceServiceTimeSliceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.AirportClearanceServiceTimeSliceType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "AirportClearanceServiceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.AirportClearanceServiceType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "AirportHeliportPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.AirportHeliportPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "AirportSuppliesServiceTimeSlicePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.AirportSuppliesServiceTimeSlicePropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "AirportSuppliesServiceTimeSliceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.AirportSuppliesServiceTimeSliceType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "AirportSuppliesServiceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.AirportSuppliesServiceType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "AirspacePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.AirspacePropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "CallsignDetailPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.CallsignDetailPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "CallsignDetailType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.CallsignDetailType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "ContactInformationPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.ContactInformationPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "ContactInformationType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.ContactInformationType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "DesignatedPointPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.DesignatedPointPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "DirectionFinderPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.DirectionFinderPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "ElevatedPointPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.ElevatedPointPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "ElevatedPointType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.ElevatedPointType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "FireFightingServiceTimeSlicePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.FireFightingServiceTimeSlicePropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "FireFightingServiceTimeSliceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.FireFightingServiceTimeSliceType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "FireFightingServiceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.FireFightingServiceType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "FuelPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.FuelPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "FuelType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.FuelType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "GroundLightSystemPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.GroundLightSystemPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "GroundTrafficControlServiceTimeSlicePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.GroundTrafficControlServiceTimeSlicePropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "GroundTrafficControlServiceTimeSliceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.GroundTrafficControlServiceTimeSliceType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "GroundTrafficControlServiceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.GroundTrafficControlServiceType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "HoldingPatternPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.HoldingPatternPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "InformationServiceTimeSlicePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.InformationServiceTimeSlicePropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "InformationServiceTimeSliceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.InformationServiceTimeSliceType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "InformationServiceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.InformationServiceType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "LightActivationPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.LightActivationPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "LightActivationType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.LightActivationType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "LinguisticNotePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.LinguisticNotePropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "LinguisticNoteType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.LinguisticNoteType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "NavaidPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.NavaidPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "NitrogenPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.NitrogenPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "NitrogenType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.NitrogenType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "NotePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.NotePropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "NoteType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.NoteType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "OilPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.OilPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "OilType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.OilType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "OnlineContactPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.OnlineContactPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "OnlineContactType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.OnlineContactType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "OrganisationAuthorityAssociationPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.OrganisationAuthorityAssociationPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "OrganisationAuthorityAssociationType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.OrganisationAuthorityAssociationType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "OrganisationAuthorityPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.OrganisationAuthorityPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "OrganisationAuthorityTimeSlicePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.OrganisationAuthorityTimeSlicePropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "OrganisationAuthorityTimeSliceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.OrganisationAuthorityTimeSliceType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "OrganisationAuthorityType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.OrganisationAuthorityType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "OxygenPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.OxygenPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "OxygenType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.OxygenType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "PassengerServiceTimeSlicePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.PassengerServiceTimeSlicePropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "PassengerServiceTimeSliceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.PassengerServiceTimeSliceType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "PassengerServiceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.PassengerServiceType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "PilotControlledLightingTimeSlicePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.PilotControlledLightingTimeSlicePropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "PilotControlledLightingTimeSliceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.PilotControlledLightingTimeSliceType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "PilotControlledLightingType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.PilotControlledLightingType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "PointPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.PointPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "PointType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.PointType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "PostalAddressPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.PostalAddressPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "PostalAddressType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.PostalAddressType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "ProcedurePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.ProcedurePropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "RadioCommunicationChannelPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.RadioCommunicationChannelPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "RadioCommunicationChannelTimeSlicePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.RadioCommunicationChannelTimeSlicePropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "RadioCommunicationChannelTimeSliceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.RadioCommunicationChannelTimeSliceType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "RadioCommunicationChannelType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.RadioCommunicationChannelType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "RadioCommunicationOperationalStatusPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.RadioCommunicationOperationalStatusPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "RadioCommunicationOperationalStatusType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.RadioCommunicationOperationalStatusType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "RoutePortionPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.RoutePortionPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "RoutePortionType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.RoutePortionType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "RoutePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.RoutePropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "RunwayCentrelinePointPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.RunwayCentrelinePointPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "SearchRescueServiceTimeSlicePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.SearchRescueServiceTimeSlicePropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "SearchRescueServiceTimeSliceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.SearchRescueServiceTimeSliceType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "SearchRescueServiceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.SearchRescueServiceType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "ServiceOperationalStatusPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.ServiceOperationalStatusPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "ServiceOperationalStatusType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.ServiceOperationalStatusType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "SpecialDateTimeSlicePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.SpecialDateTimeSlicePropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "SpecialDateTimeSliceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.SpecialDateTimeSliceType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "SpecialDateType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.SpecialDateType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "StandardLevelColumnPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.StandardLevelColumnPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "StandardLevelColumnTimeSlicePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.StandardLevelColumnTimeSlicePropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "StandardLevelColumnTimeSliceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.StandardLevelColumnTimeSliceType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "StandardLevelColumnType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.StandardLevelColumnType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "StandardLevelPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.StandardLevelPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "StandardLevelSectorTimeSlicePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.StandardLevelSectorTimeSlicePropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "StandardLevelSectorTimeSliceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.StandardLevelSectorTimeSliceType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "StandardLevelSectorType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.StandardLevelSectorType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "StandardLevelTablePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.StandardLevelTablePropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "StandardLevelTableTimeSlicePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.StandardLevelTableTimeSlicePropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "StandardLevelTableTimeSliceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.StandardLevelTableTimeSliceType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "StandardLevelTableType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.StandardLevelTableType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "StandardLevelType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.StandardLevelType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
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
				case "UnitAvailabilityPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.UnitAvailabilityPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "UnitAvailabilityType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.UnitAvailabilityType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "UnitDependencyPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.UnitDependencyPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "UnitDependencyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.UnitDependencyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "UnitPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.UnitPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "UnitTimeSlicePropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.UnitTimeSlicePropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "UnitTimeSliceType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.UnitTimeSliceType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "UnitType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.UnitType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
				case "VORPropertyType":
					identifierMap[ident.Name] = __gong__stageSetInit(new(aixmfeatures.VORPropertyType), stage.AixmfeaturesStage, ident.Name, instanceName, preserveOrder)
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
				case *aixmfeatures.A_extension:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractLightActivationExtension":
						__gong__assignSliceOfPointers(&inst.AbstractLightActivationExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_1:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractElevatedPointExtension":
						__gong__assignSliceOfPointers(&inst.AbstractElevatedPointExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_10:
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
				case *aixmfeatures.A_extension_11:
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
				case *aixmfeatures.A_extension_12:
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
				case *aixmfeatures.A_extension_13:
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
				case *aixmfeatures.A_extension_14:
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
				case *aixmfeatures.A_extension_15:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractCallsignDetailExtension":
						__gong__assignSliceOfPointers(&inst.AbstractCallsignDetailExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_16:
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
				case *aixmfeatures.A_extension_17:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractFuelExtension":
						__gong__assignSliceOfPointers(&inst.AbstractFuelExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_18:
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
				case *aixmfeatures.A_extension_19:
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
				case *aixmfeatures.A_extension_2:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractLinguisticNoteExtension":
						__gong__assignSliceOfPointers(&inst.AbstractLinguisticNoteExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_20:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractNitrogenExtension":
						__gong__assignSliceOfPointers(&inst.AbstractNitrogenExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_21:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractOilExtension":
						__gong__assignSliceOfPointers(&inst.AbstractOilExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_22:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractOxygenExtension":
						__gong__assignSliceOfPointers(&inst.AbstractOxygenExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_23:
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
				case *aixmfeatures.A_extension_24:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractPilotControlledLightingExtension":
						__gong__assignSliceOfPointers(&inst.AbstractPilotControlledLightingExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_25:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractRadioCommunicationChannelExtension":
						__gong__assignSliceOfPointers(&inst.AbstractRadioCommunicationChannelExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_26:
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
				case *aixmfeatures.A_extension_27:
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
				case *aixmfeatures.A_extension_28:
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
				case *aixmfeatures.A_extension_29:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractContactInformationExtension":
						__gong__assignSliceOfPointers(&inst.AbstractContactInformationExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_3:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractNoteExtension":
						__gong__assignSliceOfPointers(&inst.AbstractNoteExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_30:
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
				case *aixmfeatures.A_extension_31:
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
				case *aixmfeatures.A_extension_32:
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
				case *aixmfeatures.A_extension_33:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractSpecialDateExtension":
						__gong__assignSliceOfPointers(&inst.AbstractSpecialDateExtension, rhs, identifierMap)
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
					case "AbstractStandardLevelExtension":
						__gong__assignSliceOfPointers(&inst.AbstractStandardLevelExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_36:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractStandardLevelColumnExtension":
						__gong__assignSliceOfPointers(&inst.AbstractStandardLevelColumnExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_37:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractStandardLevelSectorExtension":
						__gong__assignSliceOfPointers(&inst.AbstractStandardLevelSectorExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_38:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractStandardLevelTableExtension":
						__gong__assignSliceOfPointers(&inst.AbstractStandardLevelTableExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_4:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractOrganisationAuthorityExtension":
						__gong__assignSliceOfPointers(&inst.AbstractOrganisationAuthorityExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_5:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractOrganisationAuthorityAssociationExtension":
						__gong__assignSliceOfPointers(&inst.AbstractOrganisationAuthorityAssociationExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_6:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractUnitExtension":
						__gong__assignSliceOfPointers(&inst.AbstractUnitExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_7:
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
				case *aixmfeatures.A_extension_8:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractUnitDependencyExtension":
						__gong__assignSliceOfPointers(&inst.AbstractUnitDependencyExtension, rhs, identifierMap)
					}
				case *aixmfeatures.A_extension_9:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AbstractRoutePortionExtension":
						__gong__assignSliceOfPointers(&inst.AbstractRoutePortionExtension, rhs, identifierMap)
					}
				case *aixmfeatures.AbstractAirportGroundServiceType:
					switch fieldName {
					case "Name":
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
				case *aixmfeatures.AbstractServiceType:
					switch fieldName {
					case "Name":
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
				case *aixmfeatures.AbstractTrafficSeparationServiceType:
					switch fieldName {
					case "Name":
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
				case *aixmfeatures.AerialRefuellingPropertyType:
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
				case *aixmfeatures.AirTrafficControlServiceTimeSlicePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AirTrafficControlServiceTimeSlice":
						__gong__assignPointer(&inst.AirTrafficControlServiceTimeSlice, rhs, identifierMap)
					}
				case *aixmfeatures.AirTrafficControlServiceTimeSliceType:
					switch fieldName {
					case "Name":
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
				case *aixmfeatures.AirTrafficControlServiceType:
					switch fieldName {
					case "Name":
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
				case *aixmfeatures.AirTrafficManagementServiceTimeSlicePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AirTrafficManagementServiceTimeSlice":
						__gong__assignPointer(&inst.AirTrafficManagementServiceTimeSlice, rhs, identifierMap)
					}
				case *aixmfeatures.AirTrafficManagementServiceTimeSliceType:
					switch fieldName {
					case "Name":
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
				case *aixmfeatures.AirTrafficManagementServiceType:
					switch fieldName {
					case "Name":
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
				case *aixmfeatures.AircraftGroundServiceTimeSlicePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AircraftGroundServiceTimeSlice":
						__gong__assignPointer(&inst.AircraftGroundServiceTimeSlice, rhs, identifierMap)
					}
				case *aixmfeatures.AircraftGroundServiceTimeSliceType:
					switch fieldName {
					case "Name":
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
				case *aixmfeatures.AircraftGroundServiceType:
					switch fieldName {
					case "Name":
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
				case *aixmfeatures.AirportClearanceServiceTimeSlicePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AirportClearanceServiceTimeSlice":
						__gong__assignPointer(&inst.AirportClearanceServiceTimeSlice, rhs, identifierMap)
					}
				case *aixmfeatures.AirportClearanceServiceTimeSliceType:
					switch fieldName {
					case "Name":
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
				case *aixmfeatures.AirportClearanceServiceType:
					switch fieldName {
					case "Name":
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
				case *aixmfeatures.AirportSuppliesServiceTimeSlicePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "AirportSuppliesServiceTimeSlice":
						__gong__assignPointer(&inst.AirportSuppliesServiceTimeSlice, rhs, identifierMap)
					}
				case *aixmfeatures.AirportSuppliesServiceTimeSliceType:
					switch fieldName {
					case "Name":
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
				case *aixmfeatures.AirportSuppliesServiceType:
					switch fieldName {
					case "Name":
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
				case *aixmfeatures.CallsignDetailPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "CallsignDetail":
						__gong__assignPointer(&inst.CallsignDetail, rhs, identifierMap)
					}
				case *aixmfeatures.CallsignDetailType:
					switch fieldName {
					case "Name":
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
				case *aixmfeatures.DirectionFinderPropertyType:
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
				case *aixmfeatures.FireFightingServiceTimeSlicePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "FireFightingServiceTimeSlice":
						__gong__assignPointer(&inst.FireFightingServiceTimeSlice, rhs, identifierMap)
					}
				case *aixmfeatures.FireFightingServiceTimeSliceType:
					switch fieldName {
					case "Name":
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
				case *aixmfeatures.FireFightingServiceType:
					switch fieldName {
					case "Name":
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
				case *aixmfeatures.FuelPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "Fuel":
						__gong__assignPointer(&inst.Fuel, rhs, identifierMap)
					}
				case *aixmfeatures.FuelType:
					switch fieldName {
					case "Name":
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
				case *aixmfeatures.GroundLightSystemPropertyType:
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
				case *aixmfeatures.GroundTrafficControlServiceTimeSlicePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "GroundTrafficControlServiceTimeSlice":
						__gong__assignPointer(&inst.GroundTrafficControlServiceTimeSlice, rhs, identifierMap)
					}
				case *aixmfeatures.GroundTrafficControlServiceTimeSliceType:
					switch fieldName {
					case "Name":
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
				case *aixmfeatures.GroundTrafficControlServiceType:
					switch fieldName {
					case "Name":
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
				case *aixmfeatures.InformationServiceTimeSlicePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "InformationServiceTimeSlice":
						__gong__assignPointer(&inst.InformationServiceTimeSlice, rhs, identifierMap)
					}
				case *aixmfeatures.InformationServiceTimeSliceType:
					switch fieldName {
					case "Name":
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
				case *aixmfeatures.InformationServiceType:
					switch fieldName {
					case "Name":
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
				case *aixmfeatures.LightActivationPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "LightActivation":
						__gong__assignPointer(&inst.LightActivation, rhs, identifierMap)
					}
				case *aixmfeatures.LightActivationType:
					switch fieldName {
					case "Name":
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
				case *aixmfeatures.NitrogenPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "Nitrogen":
						__gong__assignPointer(&inst.Nitrogen, rhs, identifierMap)
					}
				case *aixmfeatures.NitrogenType:
					switch fieldName {
					case "Name":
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
				case *aixmfeatures.OilPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "Oil":
						__gong__assignPointer(&inst.Oil, rhs, identifierMap)
					}
				case *aixmfeatures.OilType:
					switch fieldName {
					case "Name":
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
				case *aixmfeatures.OrganisationAuthorityAssociationPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "OrganisationAuthorityAssociation":
						__gong__assignPointer(&inst.OrganisationAuthorityAssociation, rhs, identifierMap)
					}
				case *aixmfeatures.OrganisationAuthorityAssociationType:
					switch fieldName {
					case "Name":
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
				case *aixmfeatures.OrganisationAuthorityTimeSlicePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "OrganisationAuthorityTimeSlice":
						__gong__assignPointer(&inst.OrganisationAuthorityTimeSlice, rhs, identifierMap)
					}
				case *aixmfeatures.OrganisationAuthorityTimeSliceType:
					switch fieldName {
					case "Name":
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
				case *aixmfeatures.OrganisationAuthorityType:
					switch fieldName {
					case "Name":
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
				case *aixmfeatures.OxygenPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "Oxygen":
						__gong__assignPointer(&inst.Oxygen, rhs, identifierMap)
					}
				case *aixmfeatures.OxygenType:
					switch fieldName {
					case "Name":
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
				case *aixmfeatures.PassengerServiceTimeSlicePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "PassengerServiceTimeSlice":
						__gong__assignPointer(&inst.PassengerServiceTimeSlice, rhs, identifierMap)
					}
				case *aixmfeatures.PassengerServiceTimeSliceType:
					switch fieldName {
					case "Name":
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
				case *aixmfeatures.PassengerServiceType:
					switch fieldName {
					case "Name":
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
				case *aixmfeatures.PilotControlledLightingTimeSlicePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "PilotControlledLightingTimeSlice":
						__gong__assignPointer(&inst.PilotControlledLightingTimeSlice, rhs, identifierMap)
					}
				case *aixmfeatures.PilotControlledLightingTimeSliceType:
					switch fieldName {
					case "Name":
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
				case *aixmfeatures.PilotControlledLightingType:
					switch fieldName {
					case "Name":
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
				case *aixmfeatures.RadioCommunicationChannelPropertyType:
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
				case *aixmfeatures.RadioCommunicationChannelTimeSlicePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "RadioCommunicationChannelTimeSlice":
						__gong__assignPointer(&inst.RadioCommunicationChannelTimeSlice, rhs, identifierMap)
					}
				case *aixmfeatures.RadioCommunicationChannelTimeSliceType:
					switch fieldName {
					case "Name":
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
				case *aixmfeatures.RadioCommunicationChannelType:
					switch fieldName {
					case "Name":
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
				case *aixmfeatures.RadioCommunicationOperationalStatusPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "RadioCommunicationOperationalStatus":
						__gong__assignPointer(&inst.RadioCommunicationOperationalStatus, rhs, identifierMap)
					}
				case *aixmfeatures.RadioCommunicationOperationalStatusType:
					switch fieldName {
					case "Name":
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
				case *aixmfeatures.RoutePortionPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "RoutePortion":
						__gong__assignPointer(&inst.RoutePortion, rhs, identifierMap)
					}
				case *aixmfeatures.RoutePortionType:
					switch fieldName {
					case "Name":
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
				case *aixmfeatures.RoutePropertyType:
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
				case *aixmfeatures.SearchRescueServiceTimeSlicePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "SearchRescueServiceTimeSlice":
						__gong__assignPointer(&inst.SearchRescueServiceTimeSlice, rhs, identifierMap)
					}
				case *aixmfeatures.SearchRescueServiceTimeSliceType:
					switch fieldName {
					case "Name":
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
				case *aixmfeatures.SearchRescueServiceType:
					switch fieldName {
					case "Name":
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
				case *aixmfeatures.ServiceOperationalStatusPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "ServiceOperationalStatus":
						__gong__assignPointer(&inst.ServiceOperationalStatus, rhs, identifierMap)
					}
				case *aixmfeatures.ServiceOperationalStatusType:
					switch fieldName {
					case "Name":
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
				case *aixmfeatures.SpecialDateTimeSlicePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "SpecialDateTimeSlice":
						__gong__assignPointer(&inst.SpecialDateTimeSlice, rhs, identifierMap)
					}
				case *aixmfeatures.SpecialDateTimeSliceType:
					switch fieldName {
					case "Name":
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
				case *aixmfeatures.SpecialDateType:
					switch fieldName {
					case "Name":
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
				case *aixmfeatures.StandardLevelColumnPropertyType:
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
				case *aixmfeatures.StandardLevelColumnTimeSlicePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "StandardLevelColumnTimeSlice":
						__gong__assignPointer(&inst.StandardLevelColumnTimeSlice, rhs, identifierMap)
					}
				case *aixmfeatures.StandardLevelColumnTimeSliceType:
					switch fieldName {
					case "Name":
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
				case *aixmfeatures.StandardLevelColumnType:
					switch fieldName {
					case "Name":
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
				case *aixmfeatures.StandardLevelPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "StandardLevel":
						__gong__assignPointer(&inst.StandardLevel, rhs, identifierMap)
					}
				case *aixmfeatures.StandardLevelSectorTimeSlicePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "StandardLevelSectorTimeSlice":
						__gong__assignPointer(&inst.StandardLevelSectorTimeSlice, rhs, identifierMap)
					}
				case *aixmfeatures.StandardLevelSectorTimeSliceType:
					switch fieldName {
					case "Name":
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
				case *aixmfeatures.StandardLevelSectorType:
					switch fieldName {
					case "Name":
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
				case *aixmfeatures.StandardLevelTablePropertyType:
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
				case *aixmfeatures.StandardLevelTableTimeSlicePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "StandardLevelTableTimeSlice":
						__gong__assignPointer(&inst.StandardLevelTableTimeSlice, rhs, identifierMap)
					}
				case *aixmfeatures.StandardLevelTableTimeSliceType:
					switch fieldName {
					case "Name":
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
				case *aixmfeatures.StandardLevelTableType:
					switch fieldName {
					case "Name":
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
				case *aixmfeatures.StandardLevelType:
					switch fieldName {
					case "Name":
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
				case *aixmfeatures.UnitAvailabilityPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "UnitAvailability":
						__gong__assignPointer(&inst.UnitAvailability, rhs, identifierMap)
					}
				case *aixmfeatures.UnitAvailabilityType:
					switch fieldName {
					case "Name":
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
				case *aixmfeatures.UnitDependencyPropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "NilReason":
						inst.NilReason = GongExtractString(rhs)
					case "UnitDependency":
						__gong__assignPointer(&inst.UnitDependency, rhs, identifierMap)
					}
				case *aixmfeatures.UnitDependencyType:
					switch fieldName {
					case "Name":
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
				case *aixmfeatures.UnitTimeSlicePropertyType:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Owns":
						inst.Owns = GongExtractBool(rhs)
					case "UnitTimeSlice":
						__gong__assignPointer(&inst.UnitTimeSlice, rhs, identifierMap)
					}
				case *aixmfeatures.UnitTimeSliceType:
					switch fieldName {
					case "Name":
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
				case *aixmfeatures.UnitType:
					switch fieldName {
					case "Name":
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
					case "OrganisationAuthority":
						__gong__assignPointer(&inst.OrganisationAuthority, rhs, identifierMap)
					case "Unit":
						__gong__assignPointer(&inst.Unit, rhs, identifierMap)
					case "AirTrafficControlService":
						__gong__assignPointer(&inst.AirTrafficControlService, rhs, identifierMap)
					case "AirTrafficManagementService":
						__gong__assignPointer(&inst.AirTrafficManagementService, rhs, identifierMap)
					case "GroundTrafficControlService":
						__gong__assignPointer(&inst.GroundTrafficControlService, rhs, identifierMap)
					case "InformationService":
						__gong__assignPointer(&inst.InformationService, rhs, identifierMap)
					case "SearchRescueService":
						__gong__assignPointer(&inst.SearchRescueService, rhs, identifierMap)
					case "AircraftGroundService":
						__gong__assignPointer(&inst.AircraftGroundService, rhs, identifierMap)
					case "AirportClearanceService":
						__gong__assignPointer(&inst.AirportClearanceService, rhs, identifierMap)
					case "AirportSuppliesService":
						__gong__assignPointer(&inst.AirportSuppliesService, rhs, identifierMap)
					case "FireFightingService":
						__gong__assignPointer(&inst.FireFightingService, rhs, identifierMap)
					case "PassengerService":
						__gong__assignPointer(&inst.PassengerService, rhs, identifierMap)
					case "PilotControlledLighting":
						__gong__assignPointer(&inst.PilotControlledLighting, rhs, identifierMap)
					case "RadioCommunicationChannel":
						__gong__assignPointer(&inst.RadioCommunicationChannel, rhs, identifierMap)
					case "SpecialDate":
						__gong__assignPointer(&inst.SpecialDate, rhs, identifierMap)
					case "StandardLevelTable":
						__gong__assignPointer(&inst.StandardLevelTable, rhs, identifierMap)
					case "StandardLevelColumn":
						__gong__assignPointer(&inst.StandardLevelColumn, rhs, identifierMap)
					case "StandardLevelSector":
						__gong__assignPointer(&inst.StandardLevelSector, rhs, identifierMap)
					case "StandardLevel":
						__gong__assignPointer(&inst.StandardLevel, rhs, identifierMap)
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
