package models

import (
	"go/ast"
	"go/types"
	"log"
	"strings"
)

// GenerateFieldParser generates Gongfields of owningGongstruct
//
// by using the map_Structname_fieldList for embedded struct fields
// and modelPkg for access existing gongstructs and gongenums
func GenerateFieldParser(
	fieldList *[]*ast.Field,
	owningGongstruct *GongStruct,
	map_Structname_fieldList *map[string]*[]*ast.Field,
	modelPkg *ModelPkg,
	compositeTypeStructName string, // when it is composed
	prefix string, // used in anonymous struct
) {

	for _, field := range *fieldList {

		dirs := extractFieldDirectives(field.Comment, field.Doc)
		if dirs.isIgnoredField {
			for _, fieldNameIdent := range field.Names {
				if ast.IsExported(fieldNameIdent.Name) {
					name := fieldNameIdent.Name
					if prefix != "" {
						name = prefix + "." + name
					}
					owningGongstruct.IgnoredFieldNames = append(owningGongstruct.IgnoredFieldNames, name)
				}
			}
			continue
		}
		isTextArea := dirs.isTextArea
		isBespokeWidth := dirs.isBespokeWidth
		bespokeWidth := dirs.bespokeWidth
		isBespokeHeight := dirs.isBespokeHeight
		bespokeHeight := dirs.bespokeHeight
		bespokeTimeFormat := dirs.bespokeTimeFormat
		isAccordionStart := dirs.isAccordionStart
		accordionName := dirs.accordionName
		isAccordionEnd := dirs.isAccordionEnd
		isTimeFormOnly := dirs.isTimeFormOnly

		if len(field.Names) == 0 {
			// This is the case for struct embeding
			switch embedType := field.Type.(type) {
			case *ast.Ident:
				// log.Println("processing embedded struct ", embedType.Name)
				if _fieldList, ok := (*map_Structname_fieldList)[embedType.Name]; ok {
					GenerateFieldParser(_fieldList,
						owningGongstruct,
						map_Structname_fieldList,
						modelPkg,
						embedType.Name,
						"")
				} else {
					log.Fatalln("Unknown embedded type", embedType.Name)
				}

			case *ast.SelectorExpr:
				// External embedded struct (e.g. x.ToBeImported)
				extractFieldsFromSelectorExpr(embedType, owningGongstruct, modelPkg, prefix)

			default:
			}
			continue
		}

		// parses all field names
		// This can be the case with
		// type Hello struct {
		//    X, Y int
		// }
		initialLen := len(owningGongstruct.Fields)
		for _, fieldNameIdent := range field.Names {
			if !ast.IsExported(fieldNameIdent.Name) {
				continue
			}
			fieldName := fieldNameIdent.Name
			if prefix != "" {
				fieldName = prefix + "." + fieldName
			}
			switch __fieldType := field.Type.(type) {
			case *ast.Ident:
				switch __fieldType.Name {
				case "any":
					// we are interested in meta fields, where there is "//gong:meta" and "any" type
					if field.Doc == nil {
						break
					}
					var isMetaField bool
					for _, comment := range field.Doc.List {
						text := comment.Text
						if strings.HasPrefix(text, "//gong:meta") {
							isMetaField = true
						}
					}
					if !isMetaField {
						break
					}
					gongField :=
						&GongBasicField{
							Name:                fieldName,
							basicKind:           types.UntypedNil,
							BasicKindName:       "any",
							DeclaredType:        "any",
							Index:               len(owningGongstruct.Fields),
							CompositeStructName: compositeTypeStructName,
						}
					owningGongstruct.Fields = append(owningGongstruct.Fields, gongField)
				case "string":
					gongField :=
						&GongBasicField{
							Name:                fieldName,
							basicKind:           types.String,
							BasicKindName:       "string",
							DeclaredType:        "string",
							Index:               len(owningGongstruct.Fields),
							CompositeStructName: compositeTypeStructName,
							IsTextArea:          isTextArea,
							IsBespokeWidth:      isBespokeWidth,
							BespokeWidth:        bespokeWidth,
							IsBespokeHeight:     isBespokeHeight,
							BespokeHeight:       bespokeHeight,
						}
					owningGongstruct.Fields = append(owningGongstruct.Fields, gongField)
				case "int":
					gongField :=
						&GongBasicField{
							Name:                fieldName,
							basicKind:           types.Int,
							BasicKindName:       "int",
							DeclaredType:        "int",
							Index:               len(owningGongstruct.Fields),
							CompositeStructName: compositeTypeStructName,
						}
					owningGongstruct.Fields = append(owningGongstruct.Fields, gongField)
				case "float64":
					gongField :=
						&GongBasicField{
							Name:                fieldName,
							basicKind:           types.Float64,
							BasicKindName:       "float64",
							DeclaredType:        "float64",
							Index:               len(owningGongstruct.Fields),
							CompositeStructName: compositeTypeStructName,
						}
					owningGongstruct.Fields = append(owningGongstruct.Fields, gongField)
				case "bool":
					gongField :=
						&GongBasicField{
							Name:                fieldName,
							basicKind:           types.Bool,
							BasicKindName:       "bool",
							DeclaredType:        "bool",
							Index:               len(owningGongstruct.Fields),
							CompositeStructName: compositeTypeStructName,
						}
					owningGongstruct.Fields = append(owningGongstruct.Fields, gongField)
				default:
					// Check if type is an enum
					if gongEnum, ok := modelPkg.GongEnums[modelPkg.PkgPath+"."+__fieldType.Name]; ok {
						if gongEnum.Type == Int {
							gongField :=
								&GongBasicField{
									Name:                fieldName,
									basicKind:           types.Int,
									BasicKindName:       "int",
									GongEnum:            gongEnum,
									DeclaredType:        modelPkg.PkgPath + "." + __fieldType.Name,
									Index:               len(owningGongstruct.Fields),
									CompositeStructName: compositeTypeStructName,
								}
							owningGongstruct.Fields = append(owningGongstruct.Fields, gongField)
						}
						if gongEnum.Type == String {
							gongField :=
								&GongBasicField{
									Name:                fieldName,
									basicKind:           types.String,
									BasicKindName:       "string",
									GongEnum:            gongEnum,
									DeclaredType:        modelPkg.PkgPath + "." + __fieldType.Name,
									Index:               len(owningGongstruct.Fields),
									CompositeStructName: compositeTypeStructName,
								}
							owningGongstruct.Fields = append(owningGongstruct.Fields, gongField)
						}

					} else if gongIface := resolveFieldGongInterface(modelPkg, owningGongstruct, __fieldType.Name); gongIface != nil {
						gongField := &GongInterfaceField{
							Name:                    fieldName,
							InterfaceName:           __fieldType.Name,
							GongInterface:           gongIface,
							IsSlice:                 false,
							ImplementingGongStructs: gongIface.ImplementingGongStructs,
							LegacyFieldNames:        dirs.legacyFieldNames,
							IsType:                  dirs.isType,
							Index:                   len(owningGongstruct.Fields),
							CompositeStructName:     compositeTypeStructName,
						}
						owningGongstruct.Fields = append(owningGongstruct.Fields, gongField)
					} else {
						// log.Println("Cannot parse field of type ", __fieldType.Name)
					}

				}
			case *ast.SelectorExpr:
				// tries to match "time.Time" // "time.Duration"
				switch __selX := __fieldType.X.(type) {
				case *ast.Ident:
					if __selX.Name == "time" {
						switch __fieldType.Sel.Name {
						case "Time":
							gongField :=
								&GongTimeField{
									Name:                fieldName,
									Index:               len(owningGongstruct.Fields),
									CompositeStructName: compositeTypeStructName,
									BespokeTimeFormat:   bespokeTimeFormat,
									TimeFormOnly:        isTimeFormOnly,
								}
							owningGongstruct.Fields = append(owningGongstruct.Fields, gongField)
						case "Duration":
							gongField :=
								&GongBasicField{
									Name:                fieldName,
									basicKind:           types.Int,
									BasicKindName:       "int",
									GongEnum:            nil,
									DeclaredType:        "time.Duration",
									Index:               len(owningGongstruct.Fields),
									CompositeStructName: compositeTypeStructName,
								}
							owningGongstruct.Fields = append(owningGongstruct.Fields, gongField)
						}
					}
				}

			case *ast.StarExpr:
				// for Pointer to struct
				switch X := __fieldType.X.(type) {
				case *ast.Ident:
					if targetGongstruct, ok := modelPkg.GongStructs[modelPkg.PkgPath+"."+X.Name]; ok {
						gongField :=
							&PointerToGongStructField{
								Name:                fieldName,
								GongStruct:          targetGongstruct,
								Index:               len(owningGongstruct.Fields),
								CompositeStructName: compositeTypeStructName,
								IsType:              dirs.isType,
							}

						if field.Doc != nil {
							for _, comment := range field.Doc.List {
								text := comment.Text
								if strings.HasPrefix(text, "//gong:type") {
									gongField.IsType = true
								}
							}
						}

						owningGongstruct.Fields = append(owningGongstruct.Fields, gongField)
					}
				}
			case *ast.ArrayType:
				if __fieldType.Len != nil {
					break
				}
				// for slice of pointers to struct or slice of interfaces
				switch elt := __fieldType.Elt.(type) {
				case *ast.StarExpr:
					switch X := elt.X.(type) {
					case *ast.Ident:
						if targetGongstruct, ok := modelPkg.GongStructs[modelPkg.PkgPath+"."+X.Name]; ok {
							gongField :=
								&SliceOfPointerToGongStructField{
									Name:                fieldName,
									GongStruct:          targetGongstruct,
									Index:               len(owningGongstruct.Fields),
									CompositeStructName: compositeTypeStructName,
								}
							owningGongstruct.Fields = append(owningGongstruct.Fields, gongField)
						}
					}
				case *ast.Ident:
					if gongIface := resolveFieldGongInterface(modelPkg, owningGongstruct, elt.Name); gongIface != nil {
						gongField := &GongInterfaceField{
							Name:                    fieldName,
							InterfaceName:           elt.Name,
							GongInterface:           gongIface,
							IsSlice:                 true,
							ImplementingGongStructs: gongIface.ImplementingGongStructs,
							LegacyFieldNames:        dirs.legacyFieldNames,
							IsType:                  dirs.isType,
							Index:                   len(owningGongstruct.Fields),
							CompositeStructName:     compositeTypeStructName,
						}
						owningGongstruct.Fields = append(owningGongstruct.Fields, gongField)
					}
				}
			case *ast.StructType:
				// we are in an anonymous struct
				// log.Println("Anonymous struct", fieldName)
				list := __fieldType.Fields.List
				GenerateFieldParser(&list,
					owningGongstruct,
					map_Structname_fieldList,
					modelPkg,
					"",
					fieldName)

			default:
				// log.Println("Field ", fieldName, " of struct ", owningGongstruct.Name, " is not a gong type")
			}
		}

		// populate accordion fields for newly added fields
		for i := initialLen; i < len(owningGongstruct.Fields); i++ {
			switch f := owningGongstruct.Fields[i].(type) {
			case *GongBasicField:
				f.IsAccordionStart = isAccordionStart
				f.AccordionName = accordionName
				f.IsAccordionEnd = isAccordionEnd
			case *GongTimeField:
				f.IsAccordionStart = isAccordionStart
				f.AccordionName = accordionName
				f.IsAccordionEnd = isAccordionEnd
			case *PointerToGongStructField:
				f.IsAccordionStart = isAccordionStart
				f.AccordionName = accordionName
				f.IsAccordionEnd = isAccordionEnd
			case *SliceOfPointerToGongStructField:
				f.IsAccordionStart = isAccordionStart
				f.AccordionName = accordionName
				f.IsAccordionEnd = isAccordionEnd
			case *GongInterfaceField:
				f.IsAccordionStart = isAccordionStart
				f.AccordionName = accordionName
				f.IsAccordionEnd = isAccordionEnd
			}
		}
	}
}

type fieldDirectives struct {
	isIgnoredField    bool
	isTextArea        bool
	isBespokeWidth    bool
	bespokeWidth      int
	isBespokeHeight   bool
	bespokeHeight     int
	bespokeTimeFormat string
	isAccordionStart  bool
	accordionName     string
	isAccordionEnd    bool
	isTimeFormOnly    bool
	isType            bool
	legacyFieldNames  []string
}

func extractFieldDirectives(commentGroups ...*ast.CommentGroup) (d fieldDirectives) {
	for _, cg := range commentGroups {
		if cg == nil {
			continue
		}
		for _, comment := range cg.List {
			text := comment.Text
			if strings.Contains(text, "swagger:ignore") || strings.Contains(text, "gong:ignore") {
				d.isIgnoredField = true
			}
			if strings.Contains(text, "gong:type") {
				d.isType = true
			}
			if idx := strings.Index(text, "gong:legacy"); idx != -1 {
				rest := text[idx+len("gong:legacy"):]
				for _, tok := range strings.FieldsFunc(rest, func(r rune) bool {
					return r == ' ' || r == '\t' || r == ','
				}) {
					if tok != "" && !strings.HasPrefix(tok, "//") {
						d.legacyFieldNames = append(d.legacyFieldNames, tok)
					}
				}
			}
			if strings.Contains(text, "gong:text") {
				d.isTextArea = true
			}
			if strings.Contains(text, "gong:width") {
				if width, err := extractWidthNumber(text); err == nil {
					d.isBespokeWidth = true
					d.bespokeWidth = width
				}
			}
			if strings.Contains(text, "gong:height") {
				if height, err := extractHeightNumber(text); err == nil {
					d.isBespokeHeight = true
					d.bespokeHeight = height
				}
			}
			if strings.Contains(text, "gong:bespoketimeserializeformat") {
				d.bespokeTimeFormat, _ = extractTimeFormat(text)
			}
			if strings.Contains(text, "gong:time-form-only") {
				d.isTimeFormOnly = true
			}
			if strings.Contains(text, "gong:accordion-start") {
				d.isAccordionStart = true
				if name, err := extractAccordionName(text); err == nil {
					d.accordionName = name
				}
			}
			if strings.Contains(text, "gong:accordion-end") {
				d.isAccordionEnd = true
			}
		}
	}
	return d
}

func extractFieldsFromSelectorExpr(
	selExpr *ast.SelectorExpr,
	owningGongstruct *GongStruct,
	modelPkg *ModelPkg,
	prefix string,
) {
	if modelPkg.TypesInfo == nil {
		return
	}

	var structType *types.Struct
	compositeName := selExpr.Sel.Name

	if tv, ok := modelPkg.TypesInfo.Types[selExpr]; ok && tv.Type != nil {
		t := tv.Type
		if ptr, ok := t.(*types.Pointer); ok {
			t = ptr.Elem()
		}
		if named, ok := t.(*types.Named); ok {
			if st, ok := named.Underlying().(*types.Struct); ok {
				structType = st
			}
		}
	}
	if structType == nil && modelPkg.TypesInfo.Uses != nil {
		if obj := modelPkg.TypesInfo.Uses[selExpr.Sel]; obj != nil {
			t := obj.Type()
			if ptr, ok := t.(*types.Pointer); ok {
				t = ptr.Elem()
			}
			if named, ok := t.(*types.Named); ok {
				if st, ok := named.Underlying().(*types.Struct); ok {
					structType = st
				}
			}
		}
	}

	if structType != nil {
		extractFieldsFromTypesStruct(structType, owningGongstruct, modelPkg, compositeName, prefix)
	}
}

func extractFieldsFromTypesStruct(
	structType *types.Struct,
	owningGongstruct *GongStruct,
	modelPkg *ModelPkg,
	compositeTypeStructName string,
	prefix string,
) {
	for field := range structType.Fields() {
		field := field
		if !field.Exported() {
			continue
		}

		fieldName := field.Name()
		if prefix != "" {
			fieldName = prefix + "." + fieldName
		}

		var alreadyExists bool
		for _, existing := range owningGongstruct.Fields {
			if existing.GetName() == fieldName {
				alreadyExists = true
				break
			}
		}
		if alreadyExists {
			continue
		}

		if field.Anonymous() {
			t := field.Type()
			if ptr, ok := t.(*types.Pointer); ok {
				t = ptr.Elem()
			}
			if named, ok := t.(*types.Named); ok {
				if innerSt, ok := named.Underlying().(*types.Struct); ok {
					extractFieldsFromTypesStruct(innerSt, owningGongstruct, modelPkg, field.Name(), prefix)
				}
			}
			continue
		}

		switch ft := field.Type().(type) {
		case *types.Basic:
			var basicKind types.BasicKind
			var basicKindName string
			switch ft.Kind() {
			case types.String:
				basicKind = types.String
				basicKindName = "string"
			case types.Int, types.Int64, types.Int32, types.Int16, types.Int8:
				basicKind = types.Int
				basicKindName = "int"
			case types.Float64, types.Float32:
				basicKind = types.Float64
				basicKindName = "float64"
			case types.Bool:
				basicKind = types.Bool
				basicKindName = "bool"
			default:
				continue
			}

			gongField := &GongBasicField{
				Name:                fieldName,
				basicKind:           basicKind,
				BasicKindName:       basicKindName,
				DeclaredType:        basicKindName,
				Index:               len(owningGongstruct.Fields),
				CompositeStructName: compositeTypeStructName,
			}
			owningGongstruct.Fields = append(owningGongstruct.Fields, gongField)

		case *types.Named:
			pkg := ft.Obj().Pkg()
			typeName := ft.Obj().Name()
			if pkg != nil && pkg.Path() == "time" && typeName == "Time" {
				gongField := &GongTimeField{
					Name:                fieldName,
					Index:               len(owningGongstruct.Fields),
					CompositeStructName: compositeTypeStructName,
				}
				owningGongstruct.Fields = append(owningGongstruct.Fields, gongField)
			} else if pkg != nil && pkg.Path() == "time" && typeName == "Duration" {
				gongField := &GongBasicField{
					Name:                fieldName,
					basicKind:           types.Int,
					BasicKindName:       "int",
					DeclaredType:        "time.Duration",
					Index:               len(owningGongstruct.Fields),
					CompositeStructName: compositeTypeStructName,
				}
				owningGongstruct.Fields = append(owningGongstruct.Fields, gongField)
			} else {
				// Check for Enum
				var gongEnum *GongEnum
				var ok bool
				if pkg != nil {
					gongEnum, ok = modelPkg.GongEnums[pkg.Path()+"."+typeName]
				}
				if !ok {
					gongEnum, ok = modelPkg.GongEnums[modelPkg.PkgPath+"."+typeName]
				}
				if ok && gongEnum != nil {
					var basicKind types.BasicKind
					var basicKindName string
					if gongEnum.Type == Int {
						basicKind = types.Int
						basicKindName = "int"
					} else {
						basicKind = types.String
						basicKindName = "string"
					}
					gongField := &GongBasicField{
						Name:                fieldName,
						basicKind:           basicKind,
						BasicKindName:       basicKindName,
						GongEnum:            gongEnum,
						DeclaredType:        typeName,
						Index:               len(owningGongstruct.Fields),
						CompositeStructName: compositeTypeStructName,
					}
					owningGongstruct.Fields = append(owningGongstruct.Fields, gongField)
				} else if pkg != nil && pkg.Path() == modelPkg.PkgPath {
					if gongIface := resolveFieldGongInterface(modelPkg, owningGongstruct, typeName); gongIface != nil {
						gongField := &GongInterfaceField{
							Name:                    fieldName,
							InterfaceName:           typeName,
							GongInterface:           gongIface,
							IsSlice:                 false,
							ImplementingGongStructs: gongIface.ImplementingGongStructs,
							Index:                   len(owningGongstruct.Fields),
							CompositeStructName:     compositeTypeStructName,
						}
						owningGongstruct.Fields = append(owningGongstruct.Fields, gongField)
					}
				}
			}

		case *types.Pointer:
			if elemNamed, ok := ft.Elem().(*types.Named); ok {
				targetPkg := elemNamed.Obj().Pkg()
				targetName := elemNamed.Obj().Name()
				var targetGongstruct *GongStruct
				var ok bool
				if targetPkg != nil {
					targetGongstruct, ok = modelPkg.GongStructs[targetPkg.Path()+"."+targetName]
				}
				if !ok {
					targetGongstruct, ok = modelPkg.GongStructs[modelPkg.PkgPath+"."+targetName]
				}
				if ok && targetGongstruct != nil {
					gongField := &PointerToGongStructField{
						Name:                fieldName,
						GongStruct:          targetGongstruct,
						Index:               len(owningGongstruct.Fields),
						CompositeStructName: compositeTypeStructName,
					}
					owningGongstruct.Fields = append(owningGongstruct.Fields, gongField)
				}
			}

		case *types.Slice:
			if ptr, ok := ft.Elem().(*types.Pointer); ok {
				if elemNamed, ok := ptr.Elem().(*types.Named); ok {
					targetPkg := elemNamed.Obj().Pkg()
					targetName := elemNamed.Obj().Name()
					var targetGongstruct *GongStruct
					var ok bool
					if targetPkg != nil {
						targetGongstruct, ok = modelPkg.GongStructs[targetPkg.Path()+"."+targetName]
					}
					if !ok {
						targetGongstruct, ok = modelPkg.GongStructs[modelPkg.PkgPath+"."+targetName]
					}
					if ok && targetGongstruct != nil {
						gongField := &SliceOfPointerToGongStructField{
							Name:                fieldName,
							GongStruct:          targetGongstruct,
							Index:               len(owningGongstruct.Fields),
							CompositeStructName: compositeTypeStructName,
						}
						owningGongstruct.Fields = append(owningGongstruct.Fields, gongField)
					}
				}
			} else if elemNamed, ok := ft.Elem().(*types.Named); ok {
				if elemPkg := elemNamed.Obj().Pkg(); elemPkg != nil && elemPkg.Path() == modelPkg.PkgPath {
					if gongIface := resolveFieldGongInterface(modelPkg, owningGongstruct, elemNamed.Obj().Name()); gongIface != nil {
						gongField := &GongInterfaceField{
							Name:                    fieldName,
							InterfaceName:           elemNamed.Obj().Name(),
							GongInterface:           gongIface,
							IsSlice:                 true,
							ImplementingGongStructs: gongIface.ImplementingGongStructs,
							Index:                   len(owningGongstruct.Fields),
							CompositeStructName:     compositeTypeStructName,
						}
						owningGongstruct.Fields = append(owningGongstruct.Fields, gongField)
					}
				}
			}
		}
	}
}

func resolveFieldGongInterface(modelPkg *ModelPkg, owningGongstruct *GongStruct, interfaceName string) *GongInterface {
	if gi := modelPkg.GetOrRegisterGongInterface(interfaceName); gi != nil {
		return gi
	}
	if owningGongstruct != nil && (owningGongstruct.IsExported || strings.HasPrefix(interfaceName, "IF_")) {
		return modelPkg.GetOrRegisterReverseGongInterface(interfaceName)
	}
	return nil
}
