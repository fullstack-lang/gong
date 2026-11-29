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

// ParseAstDirectory parses the stage file for this model inside dirPath
func (stage *Stage) ParseAstDirectory(dirPath string, preserveOrder bool) error {
	stageFilePath := filepath.Join(dirPath, "stage_maplibre.go")
	if _, err := os.Stat(stageFilePath); os.IsNotExist(err) {
		return nil
	}
	inFile, fset, err := gong_runtime.ParseAstFile(stageFilePath)
	if err != nil {
		return err
	}
	return stage.ParseAstFileFromAst(inFile, fset, preserveOrder)
}

// ParseAstDirectoryFiles parses the stage file for this model from an in-memory directory map
func (stage *Stage) ParseAstDirectoryFiles(files map[string][]byte, preserveOrder bool) error {
	raw, ok := files["stage_maplibre.go"]
	if !ok {
		return nil
	}
	fset := token.NewFileSet()
	inFile, err := parser.ParseFile(fset, "stage_maplibre.go", raw, parser.ParseComments)
	if err != nil {
		return err
	}
	return stage.ParseAstFileFromAst(inFile, fset, preserveOrder)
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

	identifierMap := make(map[string]any)

	if stage != nil {
		for _, instance := range stage.GetInstances() {
			identifierMap[instance.GongGetIdentifier(stage)] = instance
		}
	}

	aliasToCanonical := make(map[string]string)
	for _, imp := range inFile.Imports {
		p := strings.Trim(imp.Path.Value, "\"`")
		alias := filepath.Base(p)
		if imp.Name != nil {
			alias = imp.Name.Name
		}
		switch p {
		case "github.com/fullstack-lang/gong/lib/maplibre/go/models":
			aliasToCanonical[alias] = "models"
		}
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
					} else if pkgAlias == "" || pkgAlias == "models" || len(inFile.Imports) == 0 {
						pkgAlias = "models"
					}

					switch pkgAlias {
			case "models":
				switch typeName {
				case "Coordinate":
					identifierMap[ident.Name] = __gong__stageSetInit(new(Coordinate), stage, ident.Name, instanceName, preserveOrder)
				case "Layer":
					identifierMap[ident.Name] = __gong__stageSetInit(new(Layer), stage, ident.Name, instanceName, preserveOrder)
				case "MapView":
					identifierMap[ident.Name] = __gong__stageSetInit(new(MapView), stage, ident.Name, instanceName, preserveOrder)
				case "Marker":
					identifierMap[ident.Name] = __gong__stageSetInit(new(Marker), stage, ident.Name, instanceName, preserveOrder)
				case "Polygon":
					identifierMap[ident.Name] = __gong__stageSetInit(new(Polygon), stage, ident.Name, instanceName, preserveOrder)
				case "Polyline":
					identifierMap[ident.Name] = __gong__stageSetInit(new(Polyline), stage, ident.Name, instanceName, preserveOrder)
				}
					}
				}
				return false
			}

			// CASE 2: Assignment ( = )
			if node.Tok == token.ASSIGN {
				if selExpr, ok := node.Lhs[0].(*ast.SelectorExpr); ok {
					if ident, ok := selExpr.X.(*ast.Ident); ok {
						if instance, exists := identifierMap[ident.Name]; exists {
							fieldName := selExpr.Sel.Name
							rhs := node.Rhs[0]
							switch inst := instance.(type) {
				case *Coordinate:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Longitude":
						inst.Longitude = GongExtractFloat(rhs)
					case "Latitude":
						inst.Latitude = GongExtractFloat(rhs)
					case "Altitude":
						inst.Altitude = GongExtractFloat(rhs)
					}
				case *Layer:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "IsVisible":
						inst.IsVisible = GongExtractBool(rhs)
					case "Polygons":
						__gong__assignSliceOfPointers(&inst.Polygons, rhs, identifierMap)
					case "Polylines":
						__gong__assignSliceOfPointers(&inst.Polylines, rhs, identifierMap)
					case "Markers":
						__gong__assignSliceOfPointers(&inst.Markers, rhs, identifierMap)
					}
				case *MapView:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "StyleURL":
						inst.StyleURL = GongExtractString(rhs)
					case "Longitude":
						inst.Longitude = GongExtractFloat(rhs)
					case "Latitude":
						inst.Latitude = GongExtractFloat(rhs)
					case "Zoom":
						inst.Zoom = GongExtractFloat(rhs)
					case "Pitch":
						inst.Pitch = GongExtractFloat(rhs)
					case "Bearing":
						inst.Bearing = GongExtractFloat(rhs)
					case "Layers":
						__gong__assignSliceOfPointers(&inst.Layers, rhs, identifierMap)
					}
				case *Marker:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Label":
						inst.Label = GongExtractString(rhs)
					case "PopupHTML":
						inst.PopupHTML = GongExtractString(rhs)
					case "Longitude":
						inst.Longitude = GongExtractFloat(rhs)
					case "Latitude":
						inst.Latitude = GongExtractFloat(rhs)
					case "Altitude":
						inst.Altitude = GongExtractFloat(rhs)
					case "SVG":
						inst.SVG = GongExtractString(rhs)
					case "Color":
						inst.Color = GongExtractString(rhs)
					case "Scale":
						inst.Scale = GongExtractFloat(rhs)
					case "Rotation":
						inst.Rotation = GongExtractFloat(rhs)
					case "RotationAlignment":
						GongUnmarshallEnum(&inst.RotationAlignment, rhs)
					case "PitchAlignment":
						GongUnmarshallEnum(&inst.PitchAlignment, rhs)
					case "Anchor":
						GongUnmarshallEnum(&inst.Anchor, rhs)
					case "IsDraggable":
						inst.IsDraggable = GongExtractBool(rhs)
					}
				case *Polygon:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Label":
						inst.Label = GongExtractString(rhs)
					case "PopupHTML":
						inst.PopupHTML = GongExtractString(rhs)
					case "Coordinates":
						__gong__assignSliceOfPointers(&inst.Coordinates, rhs, identifierMap)
					case "FillColor":
						inst.FillColor = GongExtractString(rhs)
					case "FillOpacity":
						inst.FillOpacity = GongExtractFloat(rhs)
					case "StrokeColor":
						inst.StrokeColor = GongExtractString(rhs)
					case "StrokeOpacity":
						inst.StrokeOpacity = GongExtractFloat(rhs)
					case "StrokeWidth":
						inst.StrokeWidth = GongExtractFloat(rhs)
					case "IsExtruded":
						inst.IsExtruded = GongExtractBool(rhs)
					case "BaseAltitude":
						inst.BaseAltitude = GongExtractFloat(rhs)
					case "ExtrusionHeight":
						inst.ExtrusionHeight = GongExtractFloat(rhs)
					}
				case *Polyline:
					switch fieldName {
					case "Name":
						inst.Name = GongExtractString(rhs)
					case "Label":
						inst.Label = GongExtractString(rhs)
					case "PopupHTML":
						inst.PopupHTML = GongExtractString(rhs)
					case "Coordinates":
						__gong__assignSliceOfPointers(&inst.Coordinates, rhs, identifierMap)
					case "StrokeColor":
						inst.StrokeColor = GongExtractString(rhs)
					case "StrokeOpacity":
						inst.StrokeOpacity = GongExtractFloat(rhs)
					case "StrokeWidth":
						inst.StrokeWidth = GongExtractFloat(rhs)
					case "StrokeDashArray":
						inst.StrokeDashArray = GongExtractString(rhs)
					}
							}
						}
					}
				}
			}
		case *ast.ExprStmt:
			if call, ok := node.X.(*ast.CallExpr); ok {
				if sel, ok := call.Fun.(*ast.SelectorExpr); ok {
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

func __gong__assignPointer[T any](targetPtr **T, rhs ast.Expr, identifierMap map[string]any) {
	if rIdent, ok := rhs.(*ast.Ident); ok {
		if rIdent.Name == "nil" {
			*targetPtr = nil
			return
		}
		if target, ok := identifierMap[rIdent.Name]; ok {
			if typedTarget, ok := target.(*T); ok {
				*targetPtr = typedTarget
			}
		}
	}
}

func __gong__assignSliceOfPointers[T any](slice *[]*T, rhs ast.Expr, identifierMap map[string]any) {
	if call, ok := rhs.(*ast.CallExpr); ok {
		funcName := ""
		var isSlices bool
		if sel, ok := call.Fun.(*ast.SelectorExpr); ok {
			if ident, ok := sel.X.(*ast.Ident); ok && ident.Name == "slices" {
				isSlices = true
				funcName = sel.Sel.Name
			}
		} else if ident, ok := call.Fun.(*ast.Ident); ok {
			funcName = ident.Name
		}

		if isSlices {
			if funcName == "Delete" && len(call.Args) == 3 {
				start := GongExtractInt(call.Args[1])
				end := GongExtractInt(call.Args[2])
				if end <= len(*slice) {
					*slice = slices.Delete(*slice, start, end)
				}
			} else if funcName == "Insert" && len(call.Args) == 3 {
				index := GongExtractInt(call.Args[1])
				if index <= len(*slice) {
					if rIdent, ok := call.Args[2].(*ast.Ident); ok {
						if target, ok := identifierMap[rIdent.Name]; ok {
							if typedTarget, ok := target.(*T); ok {
								*slice = slices.Insert(*slice, index, typedTarget)
							}
						}
					}
				}
			}
		} else if funcName == "append" && len(call.Args) >= 2 {
			for i := 1; i < len(call.Args); i++ {
				if rIdent, ok := call.Args[i].(*ast.Ident); ok {
					if target, ok := identifierMap[rIdent.Name]; ok {
						if typedTarget, ok := target.(*T); ok {
							*slice = append(*slice, typedTarget)
						}
					}
				}
			}
		}
	}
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
type CoordinateUnmarshaller struct{}

func (u *CoordinateUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(Coordinate), stage, identifier, instanceName, preserveOrder)
}

func (u *CoordinateUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*Coordinate)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Longitude":
		instance.Longitude = GongExtractFloat(valueExpr)
	case "Latitude":
		instance.Latitude = GongExtractFloat(valueExpr)
	case "Altitude":
		instance.Altitude = GongExtractFloat(valueExpr)
	}
	return nil
}

type LayerUnmarshaller struct{}

func (u *LayerUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(Layer), stage, identifier, instanceName, preserveOrder)
}

func (u *LayerUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*Layer)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "IsVisible":
		instance.IsVisible = GongExtractBool(valueExpr)
	case "Polygons":
		GongUnmarshallSliceOfPointers(&instance.Polygons, valueExpr, identifierMap)
	case "Polylines":
		GongUnmarshallSliceOfPointers(&instance.Polylines, valueExpr, identifierMap)
	case "Markers":
		GongUnmarshallSliceOfPointers(&instance.Markers, valueExpr, identifierMap)
	}
	return nil
}

type MapViewUnmarshaller struct{}

func (u *MapViewUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(MapView), stage, identifier, instanceName, preserveOrder)
}

func (u *MapViewUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*MapView)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "StyleURL":
		instance.StyleURL = GongExtractString(valueExpr)
	case "Longitude":
		instance.Longitude = GongExtractFloat(valueExpr)
	case "Latitude":
		instance.Latitude = GongExtractFloat(valueExpr)
	case "Zoom":
		instance.Zoom = GongExtractFloat(valueExpr)
	case "Pitch":
		instance.Pitch = GongExtractFloat(valueExpr)
	case "Bearing":
		instance.Bearing = GongExtractFloat(valueExpr)
	case "Layers":
		GongUnmarshallSliceOfPointers(&instance.Layers, valueExpr, identifierMap)
	}
	return nil
}

type MarkerUnmarshaller struct{}

func (u *MarkerUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(Marker), stage, identifier, instanceName, preserveOrder)
}

func (u *MarkerUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*Marker)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Label":
		instance.Label = GongExtractString(valueExpr)
	case "PopupHTML":
		instance.PopupHTML = GongExtractString(valueExpr)
	case "Longitude":
		instance.Longitude = GongExtractFloat(valueExpr)
	case "Latitude":
		instance.Latitude = GongExtractFloat(valueExpr)
	case "Altitude":
		instance.Altitude = GongExtractFloat(valueExpr)
	case "SVG":
		instance.SVG = GongExtractString(valueExpr)
	case "Color":
		instance.Color = GongExtractString(valueExpr)
	case "Scale":
		instance.Scale = GongExtractFloat(valueExpr)
	case "Rotation":
		instance.Rotation = GongExtractFloat(valueExpr)
	case "RotationAlignment":
		GongUnmarshallEnum(&instance.RotationAlignment, valueExpr)
	case "PitchAlignment":
		GongUnmarshallEnum(&instance.PitchAlignment, valueExpr)
	case "Anchor":
		GongUnmarshallEnum(&instance.Anchor, valueExpr)
	case "IsDraggable":
		instance.IsDraggable = GongExtractBool(valueExpr)
	}
	return nil
}

type PolygonUnmarshaller struct{}

func (u *PolygonUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(Polygon), stage, identifier, instanceName, preserveOrder)
}

func (u *PolygonUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*Polygon)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Label":
		instance.Label = GongExtractString(valueExpr)
	case "PopupHTML":
		instance.PopupHTML = GongExtractString(valueExpr)
	case "Coordinates":
		GongUnmarshallSliceOfPointers(&instance.Coordinates, valueExpr, identifierMap)
	case "FillColor":
		instance.FillColor = GongExtractString(valueExpr)
	case "FillOpacity":
		instance.FillOpacity = GongExtractFloat(valueExpr)
	case "StrokeColor":
		instance.StrokeColor = GongExtractString(valueExpr)
	case "StrokeOpacity":
		instance.StrokeOpacity = GongExtractFloat(valueExpr)
	case "StrokeWidth":
		instance.StrokeWidth = GongExtractFloat(valueExpr)
	case "IsExtruded":
		instance.IsExtruded = GongExtractBool(valueExpr)
	case "BaseAltitude":
		instance.BaseAltitude = GongExtractFloat(valueExpr)
	case "ExtrusionHeight":
		instance.ExtrusionHeight = GongExtractFloat(valueExpr)
	}
	return nil
}

type PolylineUnmarshaller struct{}

func (u *PolylineUnmarshaller) Initialize(stage *Stage, identifier string, instanceName string, preserveOrder bool) (GongstructIF, error) {
	return GongInitialize(new(Polyline), stage, identifier, instanceName, preserveOrder)
}

func (u *PolylineUnmarshaller) UnmarshallField(stage *Stage, i GongstructIF, fieldName string, valueExpr ast.Expr, identifierMap map[string]GongstructIF) error {
	instance := i.(*Polyline)
	_ = instance
	switch fieldName {
	// insertion point per field
	case "Name":
		instance.Name = GongExtractString(valueExpr)
	case "Label":
		instance.Label = GongExtractString(valueExpr)
	case "PopupHTML":
		instance.PopupHTML = GongExtractString(valueExpr)
	case "Coordinates":
		GongUnmarshallSliceOfPointers(&instance.Coordinates, valueExpr, identifierMap)
	case "StrokeColor":
		instance.StrokeColor = GongExtractString(valueExpr)
	case "StrokeOpacity":
		instance.StrokeOpacity = GongExtractFloat(valueExpr)
	case "StrokeWidth":
		instance.StrokeWidth = GongExtractFloat(valueExpr)
	case "StrokeDashArray":
		instance.StrokeDashArray = GongExtractString(valueExpr)
	}
	return nil
}
