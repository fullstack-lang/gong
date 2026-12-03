// generated code - do not edit
package aixmfeatures

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime/debug"
	"sort"
	"strings"
	"time"

	gong_runtime "github.com/fullstack-lang/gong/pkg/runtime"
)

var (
	_ = filepath.Join
	_ = sort.Slice
	_ = time.Hour
	_ = gong_runtime.IsDirectoryPath
)

const GongIdentifiersDecls = `
	{{Identifier}} := (&aixmfeatures.{{GeneratedStructName}}{Name: {{GeneratedFieldNameValue}}}).Stage(stage)`

const GongUnstageStmt = `
	{{Identifier}}.Unstage(stage)`


const GongStringInitStatement = `
	{{Identifier}}.{{GeneratedFieldName}} = {{GeneratedFieldNameValue}}`

const GongMetaFieldStructInitStatement = `
	{{Identifier}}.{{GeneratedFieldName}} = ` + `{{GeneratedFieldNameValue}}`

const GongStringEnumInitStatement = `
	{{Identifier}}.{{GeneratedFieldName}} = {{GeneratedFieldNameValue}}`

const GongNumberInitStatement = `
	{{Identifier}}.{{GeneratedFieldName}} = {{GeneratedFieldNameValue}}`

const GongPointerFieldInitStatement = `
	{{Identifier}}.{{GeneratedFieldName}} = {{GeneratedFieldNameValue}}`

const GongSliceOfPointersFieldInitStatement = `
	{{Identifier}}.{{GeneratedFieldName}} = append({{Identifier}}.{{GeneratedFieldName}}, {{GeneratedFieldNameValue}})`

const GongTimeInitStatement = `
	{{Identifier}}.{{GeneratedFieldName}}, _ = time.Parse("2006-01-02 15:04:05.999999999 -0700 MST", "{{GeneratedFieldNameValue}}")`

// __gong__toRawStringLiteral formats a string into safe Go source code,
// using backticks to preserve newlines and readability.
func __gong__toRawStringLiteral(s string) string {
	// Step 1: Replace every backtick with a closing backtick,
	// a double-quoted backtick, and an opening backtick.
	escaped := strings.ReplaceAll(s, "`", "` + \"`\" + `")

	// Step 2: Wrap the entire resulting string in backticks.
	result := "`" + escaped + "`"

	// Step 3: Clean up any empty raw strings (``) at the boundaries
	// just in case your original string started or ended with a backtick.
	result = strings.ReplaceAll(result, "`` + ", "")
	result = strings.ReplaceAll(result, " + ``", "")

	return result
}

func __gong__marshallString[T ~string](ident, fieldName string, val T) string {
	res := strings.ReplaceAll(GongStringInitStatement, "{{Identifier}}", ident)
	res = strings.ReplaceAll(res, "{{GeneratedFieldName}}", fieldName)
	return strings.ReplaceAll(res, "{{GeneratedFieldNameValue}}", __gong__toRawStringLiteral(string(val)))
}

func __gong__marshallInt[T ~int | ~int8 | ~int16 | ~int32 | ~int64 | ~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64](ident, fieldName string, val T) string {
	res := strings.ReplaceAll(GongNumberInitStatement, "{{Identifier}}", ident)
	res = strings.ReplaceAll(res, "{{GeneratedFieldName}}", fieldName)
	return strings.ReplaceAll(res, "{{GeneratedFieldNameValue}}", fmt.Sprintf("%d", val))
}

func __gong__marshallBool[T ~bool](ident, fieldName string, val T) string {
	res := strings.ReplaceAll(GongNumberInitStatement, "{{Identifier}}", ident)
	res = strings.ReplaceAll(res, "{{GeneratedFieldName}}", fieldName)
	return strings.ReplaceAll(res, "{{GeneratedFieldNameValue}}", fmt.Sprintf("%t", val))
}

func __gong__marshallFloat[T ~float32 | ~float64](ident, fieldName string, val T) string {
	res := strings.ReplaceAll(GongNumberInitStatement, "{{Identifier}}", ident)
	res = strings.ReplaceAll(res, "{{GeneratedFieldName}}", fieldName)
	return strings.ReplaceAll(res, "{{GeneratedFieldNameValue}}", fmt.Sprintf("%f", val))
}

func __gong__marshallTime(ident, fieldName, valStr string) string {
	res := strings.ReplaceAll(GongTimeInitStatement, "{{Identifier}}", ident)
	res = strings.ReplaceAll(res, "{{GeneratedFieldName}}", fieldName)
	return strings.ReplaceAll(res, "{{GeneratedFieldNameValue}}", valStr)
}

func __gong__marshallPointer(ident, fieldName, targetIdent string) string {
	res := strings.ReplaceAll(GongPointerFieldInitStatement, "{{Identifier}}", ident)
	res = strings.ReplaceAll(res, "{{GeneratedFieldName}}", fieldName)
	return strings.ReplaceAll(res, "{{GeneratedFieldNameValue}}", targetIdent)
}

func __gong__marshallSliceOfPointers(ident, fieldName, targetIdent string) string {
	res := strings.ReplaceAll(GongSliceOfPointersFieldInitStatement, "{{Identifier}}", ident)
	res = strings.ReplaceAll(res, "{{GeneratedFieldName}}", fieldName)
	return strings.ReplaceAll(res, "{{GeneratedFieldNameValue}}", targetIdent)
}

func __gong__marshallEnumString(ident, fieldName, codeStr string) string {
	val := "\"\""
	if codeStr != "" {
		val = "models." + codeStr
	}
	res := strings.ReplaceAll(GongStringEnumInitStatement, "{{Identifier}}", ident)
	res = strings.ReplaceAll(res, "{{GeneratedFieldName}}", fieldName)
	return strings.ReplaceAll(res, "{{GeneratedFieldNameValue}}", val)
}

func __gong__marshallEnumInt(ident, fieldName, codeStr string) string {
	val := "0"
	if codeStr != "" {
		val = "models." + codeStr
	}
	res := strings.ReplaceAll(GongNumberInitStatement, "{{Identifier}}", ident)
	res = strings.ReplaceAll(res, "{{GeneratedFieldName}}", fieldName)
	return strings.ReplaceAll(res, "{{GeneratedFieldNameValue}}", val)
}

func __gong__marshallMeta(ident, fieldName, val string) string {
	res := strings.ReplaceAll(GongMetaFieldStructInitStatement, "{{Identifier}}", ident)
	res = strings.ReplaceAll(res, "{{GeneratedFieldName}}", fieldName)
	return strings.ReplaceAll(res, "{{GeneratedFieldNameValue}}", val)
}

// __gong__sortStageSetInstances sorts instances by their staged order
func __gong__sortStageSetInstances[T comparable](instances map[T]struct{}, orderMap map[T]uint) []T {
	ordered := make([]T, 0, len(instances))
	for inst := range instances {
		ordered = append(ordered, inst)
	}
	sort.Slice(ordered, func(i, j int) bool {
		return orderMap[ordered[i]] < orderMap[ordered[j]]
	})
	return ordered
}

// MarshallFile marshall the stage content into a file as an instanciation into a stage
// according to the marshalling policy of the stage.
//
// In GongMarshallingAppendCommit mode, it will append the last commit to the file.
// In other modes, it will rewrite the entire file.
func (stage *Stage) MarshallFile(filename string, args ...string) {
	if gong_runtime.IsDirectoryPath(filename) {
		if err := stage.MarshallDirectory(filename); err != nil {
			log.Fatal(err.Error())
		}
		return
	}

	if stage.GetGongMarshallingMode() == GongMarshallingAppendCommit {
		contentBytes, err := os.ReadFile(filename)

		// if the file does not exist, marshall the full stage
		if os.IsNotExist(err) {
			file, createErr := os.Create(filename)
			if createErr != nil {
				log.Fatal(createErr.Error())
			}
			defer file.Close()
			stage.Marshall(file, args...)
			return
		}
		if err != nil {
			log.Fatal(err.Error())
		}

		content := string(contentBytes)

		if stage.IsSquashing() {
			// we squash: we want to clear the current function body
			// and let the append logic write the squashed commit
			const fnSig = "func _(stage *aixmfeatures.Stage) {"
			if before, _, ok := strings.Cut(content, fnSig); ok {
				content = before + fnSig + "\n}\n"
			}
		}

		if stage.IsApplyingBackwardCommit() {
			// we are going backward, we need to remove the last forward commit from the file

			// because commitsBehind has been incremented before the call to this function
			// the index of the commit to remove is len(forwardCommits) - commitsBehind
			forwardCommits := stage.GetForwardCommits()
			commitIndexToRemove := len(forwardCommits) - stage.GetCommitsBehind()

			if commitIndexToRemove < 0 || commitIndexToRemove >= len(forwardCommits) {
				return // Should not happen if history is consistent
			}

			commitToRemove := forwardCommits[commitIndexToRemove]

			lastIndex := strings.LastIndex(content, commitToRemove+"\n")
			if lastIndex != -1 {
				newContent := content[:lastIndex] + content[lastIndex+len(commitToRemove)+1:]
				err = os.WriteFile(filename, []byte(newContent), 0644)
				if err != nil {
					log.Fatal(err.Error())
				}
			} else {
				lastIndex = strings.LastIndex(content, commitToRemove)
				if lastIndex != -1 {
					newContent := content[:lastIndex] + content[lastIndex+len(commitToRemove):]
					err = os.WriteFile(filename, []byte(newContent), 0644)
					if err != nil {
						log.Fatal(err.Error())
					}
				} else {
					// The commit block was not found. This typically happens for the initial
					// commit which is formatted differently (the lines after func _(stage *models.Stage) {).
					// We rewrite the entire file with the current (rewound) stage state to safely remove it.
					file, createErr := os.Create(filename)
					if createErr != nil {
						log.Fatal(createErr.Error())
					}
					defer file.Close()
					stage.Marshall(file, args...)
				}
			}
			return // we are done for the backward case
		}

		if stage.IsApplyingForwardCommit() {
			// bypass the modified check
		} else if !stage.IsModified() {
			return
		}

		forwardCommits := stage.GetForwardCommits()
		if len(forwardCommits) == 0 {
			return // nothing to do
		}

		activeCommits := len(forwardCommits) - stage.GetCommitsBehind()
		if activeCommits <= 0 {
			return
		}
		forwardCommit := forwardCommits[activeCommits-1]

		// append before the ending brace of the func
		lastBrace := strings.LastIndex(content, "}")
		if lastBrace == -1 {
			// if no brace, something is wrong with the file, so we rewrite it
			file, createErr := os.Create(filename)
			if createErr != nil {
				log.Fatal(createErr.Error())
			}
			defer file.Close()
			stage.Marshall(file, args...)
			return
		}

		contentBeforeBrace := content[:lastBrace]
		trimmedContentBeforeBrace := strings.TrimSpace(contentBeforeBrace)
		emptyBody := stage.IsSquashing() ||
			strings.HasSuffix(trimmedContentBeforeBrace, "func _(stage *aixmfeatures.Stage) {") ||
			strings.HasSuffix(trimmedContentBeforeBrace, "// insertion point for setup of pointers") ||
			strings.HasSuffix(trimmedContentBeforeBrace, "// Phase 3: Pointer Setups (Intra-stage and Cross-stage pointers)\n\t// ------------------------------------------------------------------------")

		// check if the file ends with stage.Commit() before the brace
		if !emptyBody && !strings.HasSuffix(trimmedContentBeforeBrace, "stage.Commit()") {
			contentBeforeBrace = contentBeforeBrace + "\n\tstage.Commit()\n"
		}

		// insert the commit statements before the last brace
		newContent := contentBeforeBrace + forwardCommit + "\n" + content[lastBrace:]

		err = os.WriteFile(filename, []byte(newContent), 0644)
		if err != nil {
			log.Fatal(err.Error())
		}

	} else {
		file, err := os.Create(filename)
		if err != nil {
			log.Fatal(err.Error())
		}
		defer file.Close()

		stage.Marshall(file, args...)
	}
}

// Marshall marshall the stage content into the file as an instanciation into a stage
func (stage *Stage) Marshall(file *os.File, args ...string) {

	name := file.Name()

	if !strings.HasSuffix(name, ".go") {
		log.Println(name + " is not a go filename")
	}

	log.Printf("Marshalling %s", name)

	res, err := stage.MarshallToString(args...)
	if err != nil {
		log.Fatalln("Error marshalling to string:", err)
	}

	fmt.Fprintln(file, res)
}

// MarshallToString marshall the stage content into a string
func (stage *Stage) MarshallToString(args ...string) (res string, err error) {
	packageName := "main"
	modelsPackageName := "github.com/fullstack-lang/gong/app/xsd/tests/aixm/airspace/go/models/aixmfeatures"
	if len(args) == 1 {
		packageName = args[0]
	} else if len(args) >= 2 {
		if args[0] != "" {
			modelsPackageName = args[0]
		}
		packageName = args[1]
	}

	var declarations strings.Builder
	var values strings.Builder
	var pointers strings.Builder
	var lastStageDecl string
	var lastStageVal string
	var lastStagePtr string
	_ = lastStageDecl
	_ = lastStageVal
	_ = lastStagePtr

	if stage.XlinkStage != nil {
		for _, xlink_schemaelement := range __gong__sortStageSetInstances(stage.XlinkStage.Xlink_SchemaElements, stage.XlinkStage.Xlink_SchemaElement_stagedOrder) {
			if lastStageDecl != "XlinkStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "XlinkStage"
			}
			xlink_schemaelementIdent := xlink_schemaelement.GongGetIdentifier(stage.XlinkStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&xlink.Xlink_SchemaElement{Name: %s}).Stage(stage.XlinkStage)", xlink_schemaelementIdent, __gong__toRawStringLiteral(xlink_schemaelement.Name)))
			if lastStageVal != "XlinkStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "XlinkStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", xlink_schemaelementIdent, __gong__toRawStringLiteral(xlink_schemaelement.Name)))
		}
	}
	if stage.GmlStage != nil {
		for _, abstractcurvesegmenttype := range __gong__sortStageSetInstances(stage.GmlStage.AbstractCurveSegmentTypes, stage.GmlStage.AbstractCurveSegmentType_stagedOrder) {
			if lastStageDecl != "GmlStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "GmlStage"
			}
			abstractcurvesegmenttypeIdent := abstractcurvesegmenttype.GongGetIdentifier(stage.GmlStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&gml.AbstractCurveSegmentType{Name: %s}).Stage(stage.GmlStage)", abstractcurvesegmenttypeIdent, __gong__toRawStringLiteral(abstractcurvesegmenttype.Name)))
			if lastStageVal != "GmlStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "GmlStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", abstractcurvesegmenttypeIdent, __gong__toRawStringLiteral(abstractcurvesegmenttype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NumDerivativesAtStart = %d", abstractcurvesegmenttypeIdent, abstractcurvesegmenttype.NumDerivativesAtStart))
			values.WriteString(fmt.Sprintf("\n\t%s.NumDerivativesAtEnd = %d", abstractcurvesegmenttypeIdent, abstractcurvesegmenttype.NumDerivativesAtEnd))
			values.WriteString(fmt.Sprintf("\n\t%s.NumDerivativeInterior = %d", abstractcurvesegmenttypeIdent, abstractcurvesegmenttype.NumDerivativeInterior))
		}
	}
	if stage.GmlStage != nil {
		for _, abstractcurvetype := range __gong__sortStageSetInstances(stage.GmlStage.AbstractCurveTypes, stage.GmlStage.AbstractCurveType_stagedOrder) {
			if lastStageDecl != "GmlStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "GmlStage"
			}
			abstractcurvetypeIdent := abstractcurvetype.GongGetIdentifier(stage.GmlStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&gml.AbstractCurveType{Name: %s}).Stage(stage.GmlStage)", abstractcurvetypeIdent, __gong__toRawStringLiteral(abstractcurvetype.Name)))
			if lastStageVal != "GmlStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "GmlStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", abstractcurvetypeIdent, __gong__toRawStringLiteral(abstractcurvetype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", abstractcurvetypeIdent, __gong__toRawStringLiteral(abstractcurvetype.Id)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", abstractcurvetypeIdent, __gong__toRawStringLiteral(abstractcurvetype.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.SrsName = %s", abstractcurvetypeIdent, __gong__toRawStringLiteral(abstractcurvetype.SrsName)))
			if abstractcurvetype.Identifier != nil {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := abstractcurvetype.Identifier.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", abstractcurvetypeIdent, targetIdent))
			}
			for _, elem := range abstractcurvetype.NameXSD {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := elem.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.NameXSD = append(%s.NameXSD, %s)", abstractcurvetypeIdent, abstractcurvetypeIdent, targetIdent))
			}
		}
	}
	if stage.GmlStage != nil {
		for _, abstractfeaturemembertype := range __gong__sortStageSetInstances(stage.GmlStage.AbstractFeatureMemberTypes, stage.GmlStage.AbstractFeatureMemberType_stagedOrder) {
			if lastStageDecl != "GmlStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "GmlStage"
			}
			abstractfeaturemembertypeIdent := abstractfeaturemembertype.GongGetIdentifier(stage.GmlStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&gml.AbstractFeatureMemberType{Name: %s}).Stage(stage.GmlStage)", abstractfeaturemembertypeIdent, __gong__toRawStringLiteral(abstractfeaturemembertype.Name)))
			if lastStageVal != "GmlStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "GmlStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", abstractfeaturemembertypeIdent, __gong__toRawStringLiteral(abstractfeaturemembertype.Name)))
		}
	}
	if stage.GmlStage != nil {
		for _, abstractfeaturetype := range __gong__sortStageSetInstances(stage.GmlStage.AbstractFeatureTypes, stage.GmlStage.AbstractFeatureType_stagedOrder) {
			if lastStageDecl != "GmlStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "GmlStage"
			}
			abstractfeaturetypeIdent := abstractfeaturetype.GongGetIdentifier(stage.GmlStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&gml.AbstractFeatureType{Name: %s}).Stage(stage.GmlStage)", abstractfeaturetypeIdent, __gong__toRawStringLiteral(abstractfeaturetype.Name)))
			if lastStageVal != "GmlStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "GmlStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", abstractfeaturetypeIdent, __gong__toRawStringLiteral(abstractfeaturetype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", abstractfeaturetypeIdent, __gong__toRawStringLiteral(abstractfeaturetype.Id)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", abstractfeaturetypeIdent, __gong__toRawStringLiteral(abstractfeaturetype.Description)))
			if abstractfeaturetype.Identifier != nil {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := abstractfeaturetype.Identifier.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", abstractfeaturetypeIdent, targetIdent))
			}
			for _, elem := range abstractfeaturetype.NameXSD {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := elem.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.NameXSD = append(%s.NameXSD, %s)", abstractfeaturetypeIdent, abstractfeaturetypeIdent, targetIdent))
			}
			if abstractfeaturetype.BoundedBy != nil {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := abstractfeaturetype.BoundedBy.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.BoundedBy = %s", abstractfeaturetypeIdent, targetIdent))
			}
		}
	}
	if stage.GmlStage != nil {
		for _, abstractgmltype := range __gong__sortStageSetInstances(stage.GmlStage.AbstractGMLTypes, stage.GmlStage.AbstractGMLType_stagedOrder) {
			if lastStageDecl != "GmlStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "GmlStage"
			}
			abstractgmltypeIdent := abstractgmltype.GongGetIdentifier(stage.GmlStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&gml.AbstractGMLType{Name: %s}).Stage(stage.GmlStage)", abstractgmltypeIdent, __gong__toRawStringLiteral(abstractgmltype.Name)))
			if lastStageVal != "GmlStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "GmlStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", abstractgmltypeIdent, __gong__toRawStringLiteral(abstractgmltype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", abstractgmltypeIdent, __gong__toRawStringLiteral(abstractgmltype.Id)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", abstractgmltypeIdent, __gong__toRawStringLiteral(abstractgmltype.Description)))
			if abstractgmltype.Identifier != nil {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := abstractgmltype.Identifier.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", abstractgmltypeIdent, targetIdent))
			}
			for _, elem := range abstractgmltype.NameXSD {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := elem.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.NameXSD = append(%s.NameXSD, %s)", abstractgmltypeIdent, abstractgmltypeIdent, targetIdent))
			}
		}
	}
	if stage.GmlStage != nil {
		for _, abstractgeometricprimitivetype := range __gong__sortStageSetInstances(stage.GmlStage.AbstractGeometricPrimitiveTypes, stage.GmlStage.AbstractGeometricPrimitiveType_stagedOrder) {
			if lastStageDecl != "GmlStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "GmlStage"
			}
			abstractgeometricprimitivetypeIdent := abstractgeometricprimitivetype.GongGetIdentifier(stage.GmlStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&gml.AbstractGeometricPrimitiveType{Name: %s}).Stage(stage.GmlStage)", abstractgeometricprimitivetypeIdent, __gong__toRawStringLiteral(abstractgeometricprimitivetype.Name)))
			if lastStageVal != "GmlStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "GmlStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", abstractgeometricprimitivetypeIdent, __gong__toRawStringLiteral(abstractgeometricprimitivetype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", abstractgeometricprimitivetypeIdent, __gong__toRawStringLiteral(abstractgeometricprimitivetype.Id)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", abstractgeometricprimitivetypeIdent, __gong__toRawStringLiteral(abstractgeometricprimitivetype.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.SrsName = %s", abstractgeometricprimitivetypeIdent, __gong__toRawStringLiteral(abstractgeometricprimitivetype.SrsName)))
			if abstractgeometricprimitivetype.Identifier != nil {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := abstractgeometricprimitivetype.Identifier.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", abstractgeometricprimitivetypeIdent, targetIdent))
			}
			for _, elem := range abstractgeometricprimitivetype.NameXSD {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := elem.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.NameXSD = append(%s.NameXSD, %s)", abstractgeometricprimitivetypeIdent, abstractgeometricprimitivetypeIdent, targetIdent))
			}
		}
	}
	if stage.GmlStage != nil {
		for _, abstractgeometrytype := range __gong__sortStageSetInstances(stage.GmlStage.AbstractGeometryTypes, stage.GmlStage.AbstractGeometryType_stagedOrder) {
			if lastStageDecl != "GmlStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "GmlStage"
			}
			abstractgeometrytypeIdent := abstractgeometrytype.GongGetIdentifier(stage.GmlStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&gml.AbstractGeometryType{Name: %s}).Stage(stage.GmlStage)", abstractgeometrytypeIdent, __gong__toRawStringLiteral(abstractgeometrytype.Name)))
			if lastStageVal != "GmlStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "GmlStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", abstractgeometrytypeIdent, __gong__toRawStringLiteral(abstractgeometrytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", abstractgeometrytypeIdent, __gong__toRawStringLiteral(abstractgeometrytype.Id)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", abstractgeometrytypeIdent, __gong__toRawStringLiteral(abstractgeometrytype.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.SrsName = %s", abstractgeometrytypeIdent, __gong__toRawStringLiteral(abstractgeometrytype.SrsName)))
			if abstractgeometrytype.Identifier != nil {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := abstractgeometrytype.Identifier.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", abstractgeometrytypeIdent, targetIdent))
			}
			for _, elem := range abstractgeometrytype.NameXSD {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := elem.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.NameXSD = append(%s.NameXSD, %s)", abstractgeometrytypeIdent, abstractgeometrytypeIdent, targetIdent))
			}
		}
	}
	if stage.GmlStage != nil {
		for _, abstractmetadatapropertytype := range __gong__sortStageSetInstances(stage.GmlStage.AbstractMetadataPropertyTypes, stage.GmlStage.AbstractMetadataPropertyType_stagedOrder) {
			if lastStageDecl != "GmlStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "GmlStage"
			}
			abstractmetadatapropertytypeIdent := abstractmetadatapropertytype.GongGetIdentifier(stage.GmlStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&gml.AbstractMetadataPropertyType{Name: %s}).Stage(stage.GmlStage)", abstractmetadatapropertytypeIdent, __gong__toRawStringLiteral(abstractmetadatapropertytype.Name)))
			if lastStageVal != "GmlStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "GmlStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", abstractmetadatapropertytypeIdent, __gong__toRawStringLiteral(abstractmetadatapropertytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Owns = %t", abstractmetadatapropertytypeIdent, abstractmetadatapropertytype.Owns))
		}
	}
	if stage.GmlStage != nil {
		for _, abstractringpropertytype := range __gong__sortStageSetInstances(stage.GmlStage.AbstractRingPropertyTypes, stage.GmlStage.AbstractRingPropertyType_stagedOrder) {
			if lastStageDecl != "GmlStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "GmlStage"
			}
			abstractringpropertytypeIdent := abstractringpropertytype.GongGetIdentifier(stage.GmlStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&gml.AbstractRingPropertyType{Name: %s}).Stage(stage.GmlStage)", abstractringpropertytypeIdent, __gong__toRawStringLiteral(abstractringpropertytype.Name)))
			if lastStageVal != "GmlStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "GmlStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", abstractringpropertytypeIdent, __gong__toRawStringLiteral(abstractringpropertytype.Name)))
			if abstractringpropertytype.Ring != nil {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := abstractringpropertytype.Ring.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Ring = %s", abstractringpropertytypeIdent, targetIdent))
			}
			if abstractringpropertytype.LinearRing != nil {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := abstractringpropertytype.LinearRing.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.LinearRing = %s", abstractringpropertytypeIdent, targetIdent))
			}
		}
	}
	if stage.GmlStage != nil {
		for _, abstractringtype := range __gong__sortStageSetInstances(stage.GmlStage.AbstractRingTypes, stage.GmlStage.AbstractRingType_stagedOrder) {
			if lastStageDecl != "GmlStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "GmlStage"
			}
			abstractringtypeIdent := abstractringtype.GongGetIdentifier(stage.GmlStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&gml.AbstractRingType{Name: %s}).Stage(stage.GmlStage)", abstractringtypeIdent, __gong__toRawStringLiteral(abstractringtype.Name)))
			if lastStageVal != "GmlStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "GmlStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", abstractringtypeIdent, __gong__toRawStringLiteral(abstractringtype.Name)))
		}
	}
	if stage.GmlStage != nil {
		for _, abstractsurfacepatchtype := range __gong__sortStageSetInstances(stage.GmlStage.AbstractSurfacePatchTypes, stage.GmlStage.AbstractSurfacePatchType_stagedOrder) {
			if lastStageDecl != "GmlStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "GmlStage"
			}
			abstractsurfacepatchtypeIdent := abstractsurfacepatchtype.GongGetIdentifier(stage.GmlStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&gml.AbstractSurfacePatchType{Name: %s}).Stage(stage.GmlStage)", abstractsurfacepatchtypeIdent, __gong__toRawStringLiteral(abstractsurfacepatchtype.Name)))
			if lastStageVal != "GmlStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "GmlStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", abstractsurfacepatchtypeIdent, __gong__toRawStringLiteral(abstractsurfacepatchtype.Name)))
		}
	}
	if stage.GmlStage != nil {
		for _, abstractsurfacetype := range __gong__sortStageSetInstances(stage.GmlStage.AbstractSurfaceTypes, stage.GmlStage.AbstractSurfaceType_stagedOrder) {
			if lastStageDecl != "GmlStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "GmlStage"
			}
			abstractsurfacetypeIdent := abstractsurfacetype.GongGetIdentifier(stage.GmlStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&gml.AbstractSurfaceType{Name: %s}).Stage(stage.GmlStage)", abstractsurfacetypeIdent, __gong__toRawStringLiteral(abstractsurfacetype.Name)))
			if lastStageVal != "GmlStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "GmlStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", abstractsurfacetypeIdent, __gong__toRawStringLiteral(abstractsurfacetype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", abstractsurfacetypeIdent, __gong__toRawStringLiteral(abstractsurfacetype.Id)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", abstractsurfacetypeIdent, __gong__toRawStringLiteral(abstractsurfacetype.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.SrsName = %s", abstractsurfacetypeIdent, __gong__toRawStringLiteral(abstractsurfacetype.SrsName)))
			if abstractsurfacetype.Identifier != nil {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := abstractsurfacetype.Identifier.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", abstractsurfacetypeIdent, targetIdent))
			}
			for _, elem := range abstractsurfacetype.NameXSD {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := elem.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.NameXSD = append(%s.NameXSD, %s)", abstractsurfacetypeIdent, abstractsurfacetypeIdent, targetIdent))
			}
		}
	}
	if stage.GmlStage != nil {
		for _, abstracttimegeometricprimitivetype := range __gong__sortStageSetInstances(stage.GmlStage.AbstractTimeGeometricPrimitiveTypes, stage.GmlStage.AbstractTimeGeometricPrimitiveType_stagedOrder) {
			if lastStageDecl != "GmlStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "GmlStage"
			}
			abstracttimegeometricprimitivetypeIdent := abstracttimegeometricprimitivetype.GongGetIdentifier(stage.GmlStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&gml.AbstractTimeGeometricPrimitiveType{Name: %s}).Stage(stage.GmlStage)", abstracttimegeometricprimitivetypeIdent, __gong__toRawStringLiteral(abstracttimegeometricprimitivetype.Name)))
			if lastStageVal != "GmlStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "GmlStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", abstracttimegeometricprimitivetypeIdent, __gong__toRawStringLiteral(abstracttimegeometricprimitivetype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", abstracttimegeometricprimitivetypeIdent, __gong__toRawStringLiteral(abstracttimegeometricprimitivetype.Id)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", abstracttimegeometricprimitivetypeIdent, __gong__toRawStringLiteral(abstracttimegeometricprimitivetype.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.Frame = %s", abstracttimegeometricprimitivetypeIdent, __gong__toRawStringLiteral(abstracttimegeometricprimitivetype.Frame)))
			if abstracttimegeometricprimitivetype.Identifier != nil {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := abstracttimegeometricprimitivetype.Identifier.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", abstracttimegeometricprimitivetypeIdent, targetIdent))
			}
			for _, elem := range abstracttimegeometricprimitivetype.NameXSD {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := elem.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.NameXSD = append(%s.NameXSD, %s)", abstracttimegeometricprimitivetypeIdent, abstracttimegeometricprimitivetypeIdent, targetIdent))
			}
		}
	}
	if stage.GmlStage != nil {
		for _, abstracttimeobjecttype := range __gong__sortStageSetInstances(stage.GmlStage.AbstractTimeObjectTypes, stage.GmlStage.AbstractTimeObjectType_stagedOrder) {
			if lastStageDecl != "GmlStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "GmlStage"
			}
			abstracttimeobjecttypeIdent := abstracttimeobjecttype.GongGetIdentifier(stage.GmlStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&gml.AbstractTimeObjectType{Name: %s}).Stage(stage.GmlStage)", abstracttimeobjecttypeIdent, __gong__toRawStringLiteral(abstracttimeobjecttype.Name)))
			if lastStageVal != "GmlStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "GmlStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", abstracttimeobjecttypeIdent, __gong__toRawStringLiteral(abstracttimeobjecttype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", abstracttimeobjecttypeIdent, __gong__toRawStringLiteral(abstracttimeobjecttype.Id)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", abstracttimeobjecttypeIdent, __gong__toRawStringLiteral(abstracttimeobjecttype.Description)))
			if abstracttimeobjecttype.Identifier != nil {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := abstracttimeobjecttype.Identifier.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", abstracttimeobjecttypeIdent, targetIdent))
			}
			for _, elem := range abstracttimeobjecttype.NameXSD {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := elem.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.NameXSD = append(%s.NameXSD, %s)", abstracttimeobjecttypeIdent, abstracttimeobjecttypeIdent, targetIdent))
			}
		}
	}
	if stage.GmlStage != nil {
		for _, abstracttimeprimitivetype := range __gong__sortStageSetInstances(stage.GmlStage.AbstractTimePrimitiveTypes, stage.GmlStage.AbstractTimePrimitiveType_stagedOrder) {
			if lastStageDecl != "GmlStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "GmlStage"
			}
			abstracttimeprimitivetypeIdent := abstracttimeprimitivetype.GongGetIdentifier(stage.GmlStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&gml.AbstractTimePrimitiveType{Name: %s}).Stage(stage.GmlStage)", abstracttimeprimitivetypeIdent, __gong__toRawStringLiteral(abstracttimeprimitivetype.Name)))
			if lastStageVal != "GmlStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "GmlStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", abstracttimeprimitivetypeIdent, __gong__toRawStringLiteral(abstracttimeprimitivetype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", abstracttimeprimitivetypeIdent, __gong__toRawStringLiteral(abstracttimeprimitivetype.Id)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", abstracttimeprimitivetypeIdent, __gong__toRawStringLiteral(abstracttimeprimitivetype.Description)))
			if abstracttimeprimitivetype.Identifier != nil {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := abstracttimeprimitivetype.Identifier.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", abstracttimeprimitivetypeIdent, targetIdent))
			}
			for _, elem := range abstracttimeprimitivetype.NameXSD {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := elem.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.NameXSD = append(%s.NameXSD, %s)", abstracttimeprimitivetypeIdent, abstracttimeprimitivetypeIdent, targetIdent))
			}
		}
	}
	if stage.GmlStage != nil {
		for _, abstracttimeslicetype := range __gong__sortStageSetInstances(stage.GmlStage.AbstractTimeSliceTypes, stage.GmlStage.AbstractTimeSliceType_stagedOrder) {
			if lastStageDecl != "GmlStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "GmlStage"
			}
			abstracttimeslicetypeIdent := abstracttimeslicetype.GongGetIdentifier(stage.GmlStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&gml.AbstractTimeSliceType{Name: %s}).Stage(stage.GmlStage)", abstracttimeslicetypeIdent, __gong__toRawStringLiteral(abstracttimeslicetype.Name)))
			if lastStageVal != "GmlStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "GmlStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", abstracttimeslicetypeIdent, __gong__toRawStringLiteral(abstracttimeslicetype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", abstracttimeslicetypeIdent, __gong__toRawStringLiteral(abstracttimeslicetype.Id)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", abstracttimeslicetypeIdent, __gong__toRawStringLiteral(abstracttimeslicetype.Description)))
			if abstracttimeslicetype.Identifier != nil {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := abstracttimeslicetype.Identifier.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", abstracttimeslicetypeIdent, targetIdent))
			}
			for _, elem := range abstracttimeslicetype.NameXSD {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := elem.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.NameXSD = append(%s.NameXSD, %s)", abstracttimeslicetypeIdent, abstracttimeslicetypeIdent, targetIdent))
			}
			if abstracttimeslicetype.ValidTime != nil {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := abstracttimeslicetype.ValidTime.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ValidTime = %s", abstracttimeslicetypeIdent, targetIdent))
			}
		}
	}
	if stage.GmlStage != nil {
		for _, angletype := range __gong__sortStageSetInstances(stage.GmlStage.AngleTypes, stage.GmlStage.AngleType_stagedOrder) {
			if lastStageDecl != "GmlStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "GmlStage"
			}
			angletypeIdent := angletype.GongGetIdentifier(stage.GmlStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&gml.AngleType{Name: %s}).Stage(stage.GmlStage)", angletypeIdent, __gong__toRawStringLiteral(angletype.Name)))
			if lastStageVal != "GmlStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "GmlStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", angletypeIdent, __gong__toRawStringLiteral(angletype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.EnclosedText = %s", angletypeIdent, __gong__toRawStringLiteral(angletype.EnclosedText)))
		}
	}
	if stage.GmlStage != nil {
		for _, arcbycenterpointtype := range __gong__sortStageSetInstances(stage.GmlStage.ArcByCenterPointTypes, stage.GmlStage.ArcByCenterPointType_stagedOrder) {
			if lastStageDecl != "GmlStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "GmlStage"
			}
			arcbycenterpointtypeIdent := arcbycenterpointtype.GongGetIdentifier(stage.GmlStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&gml.ArcByCenterPointType{Name: %s}).Stage(stage.GmlStage)", arcbycenterpointtypeIdent, __gong__toRawStringLiteral(arcbycenterpointtype.Name)))
			if lastStageVal != "GmlStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "GmlStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", arcbycenterpointtypeIdent, __gong__toRawStringLiteral(arcbycenterpointtype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NumDerivativesAtStart = %d", arcbycenterpointtypeIdent, arcbycenterpointtype.NumDerivativesAtStart))
			values.WriteString(fmt.Sprintf("\n\t%s.NumDerivativesAtEnd = %d", arcbycenterpointtypeIdent, arcbycenterpointtype.NumDerivativesAtEnd))
			values.WriteString(fmt.Sprintf("\n\t%s.NumDerivativeInterior = %d", arcbycenterpointtypeIdent, arcbycenterpointtype.NumDerivativeInterior))
			if arcbycenterpointtype.Interpolation.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.Interpolation = gml.%s", arcbycenterpointtypeIdent, arcbycenterpointtype.Interpolation.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.Interpolation = \"\"", arcbycenterpointtypeIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.NumArc = %d", arcbycenterpointtypeIdent, arcbycenterpointtype.NumArc))
			if arcbycenterpointtype.Pos != nil {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := arcbycenterpointtype.Pos.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Pos = %s", arcbycenterpointtypeIdent, targetIdent))
			}
			if arcbycenterpointtype.PointProperty != nil {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := arcbycenterpointtype.PointProperty.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.PointProperty = %s", arcbycenterpointtypeIdent, targetIdent))
			}
			if arcbycenterpointtype.PosList != nil {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := arcbycenterpointtype.PosList.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.PosList = %s", arcbycenterpointtypeIdent, targetIdent))
			}
			if arcbycenterpointtype.Radius != nil {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := arcbycenterpointtype.Radius.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Radius = %s", arcbycenterpointtypeIdent, targetIdent))
			}
			if arcbycenterpointtype.StartAngle != nil {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := arcbycenterpointtype.StartAngle.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.StartAngle = %s", arcbycenterpointtypeIdent, targetIdent))
			}
			if arcbycenterpointtype.EndAngle != nil {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := arcbycenterpointtype.EndAngle.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.EndAngle = %s", arcbycenterpointtypeIdent, targetIdent))
			}
		}
	}
	if stage.GmlStage != nil {
		for _, arcstringtype := range __gong__sortStageSetInstances(stage.GmlStage.ArcStringTypes, stage.GmlStage.ArcStringType_stagedOrder) {
			if lastStageDecl != "GmlStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "GmlStage"
			}
			arcstringtypeIdent := arcstringtype.GongGetIdentifier(stage.GmlStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&gml.ArcStringType{Name: %s}).Stage(stage.GmlStage)", arcstringtypeIdent, __gong__toRawStringLiteral(arcstringtype.Name)))
			if lastStageVal != "GmlStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "GmlStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", arcstringtypeIdent, __gong__toRawStringLiteral(arcstringtype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NumDerivativesAtStart = %d", arcstringtypeIdent, arcstringtype.NumDerivativesAtStart))
			values.WriteString(fmt.Sprintf("\n\t%s.NumDerivativesAtEnd = %d", arcstringtypeIdent, arcstringtype.NumDerivativesAtEnd))
			values.WriteString(fmt.Sprintf("\n\t%s.NumDerivativeInterior = %d", arcstringtypeIdent, arcstringtype.NumDerivativeInterior))
			if arcstringtype.Interpolation.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.Interpolation = gml.%s", arcstringtypeIdent, arcstringtype.Interpolation.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.Interpolation = \"\"", arcstringtypeIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.NumArc = %d", arcstringtypeIdent, arcstringtype.NumArc))
			for _, elem := range arcstringtype.Pos {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := elem.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Pos = append(%s.Pos, %s)", arcstringtypeIdent, arcstringtypeIdent, targetIdent))
			}
			for _, elem := range arcstringtype.PointProperty {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := elem.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.PointProperty = append(%s.PointProperty, %s)", arcstringtypeIdent, arcstringtypeIdent, targetIdent))
			}
			if arcstringtype.PosList != nil {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := arcstringtype.PosList.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.PosList = %s", arcstringtypeIdent, targetIdent))
			}
		}
	}
	if stage.GmlStage != nil {
		for _, arctype := range __gong__sortStageSetInstances(stage.GmlStage.ArcTypes, stage.GmlStage.ArcType_stagedOrder) {
			if lastStageDecl != "GmlStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "GmlStage"
			}
			arctypeIdent := arctype.GongGetIdentifier(stage.GmlStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&gml.ArcType{Name: %s}).Stage(stage.GmlStage)", arctypeIdent, __gong__toRawStringLiteral(arctype.Name)))
			if lastStageVal != "GmlStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "GmlStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", arctypeIdent, __gong__toRawStringLiteral(arctype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NumDerivativesAtStart = %d", arctypeIdent, arctype.NumDerivativesAtStart))
			values.WriteString(fmt.Sprintf("\n\t%s.NumDerivativesAtEnd = %d", arctypeIdent, arctype.NumDerivativesAtEnd))
			values.WriteString(fmt.Sprintf("\n\t%s.NumDerivativeInterior = %d", arctypeIdent, arctype.NumDerivativeInterior))
			if arctype.Interpolation.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.Interpolation = gml.%s", arctypeIdent, arctype.Interpolation.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.Interpolation = \"\"", arctypeIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.NumArc = %d", arctypeIdent, arctype.NumArc))
			if arctype.Pos != nil {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := arctype.Pos.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Pos = %s", arctypeIdent, targetIdent))
			}
			if arctype.PointProperty != nil {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := arctype.PointProperty.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.PointProperty = %s", arctypeIdent, targetIdent))
			}
			if arctype.PosList != nil {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := arctype.PosList.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.PosList = %s", arctypeIdent, targetIdent))
			}
		}
	}
	if stage.GmlStage != nil {
		for _, boundingshapetype := range __gong__sortStageSetInstances(stage.GmlStage.BoundingShapeTypes, stage.GmlStage.BoundingShapeType_stagedOrder) {
			if lastStageDecl != "GmlStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "GmlStage"
			}
			boundingshapetypeIdent := boundingshapetype.GongGetIdentifier(stage.GmlStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&gml.BoundingShapeType{Name: %s}).Stage(stage.GmlStage)", boundingshapetypeIdent, __gong__toRawStringLiteral(boundingshapetype.Name)))
			if lastStageVal != "GmlStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "GmlStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", boundingshapetypeIdent, __gong__toRawStringLiteral(boundingshapetype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", boundingshapetypeIdent, __gong__toRawStringLiteral(boundingshapetype.NilReason)))
			if boundingshapetype.Envelope != nil {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := boundingshapetype.Envelope.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Envelope = %s", boundingshapetypeIdent, targetIdent))
			}
		}
	}
	if stage.GmlStage != nil {
		for _, circlebycenterpointtype := range __gong__sortStageSetInstances(stage.GmlStage.CircleByCenterPointTypes, stage.GmlStage.CircleByCenterPointType_stagedOrder) {
			if lastStageDecl != "GmlStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "GmlStage"
			}
			circlebycenterpointtypeIdent := circlebycenterpointtype.GongGetIdentifier(stage.GmlStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&gml.CircleByCenterPointType{Name: %s}).Stage(stage.GmlStage)", circlebycenterpointtypeIdent, __gong__toRawStringLiteral(circlebycenterpointtype.Name)))
			if lastStageVal != "GmlStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "GmlStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", circlebycenterpointtypeIdent, __gong__toRawStringLiteral(circlebycenterpointtype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NumDerivativesAtStart = %d", circlebycenterpointtypeIdent, circlebycenterpointtype.NumDerivativesAtStart))
			values.WriteString(fmt.Sprintf("\n\t%s.NumDerivativesAtEnd = %d", circlebycenterpointtypeIdent, circlebycenterpointtype.NumDerivativesAtEnd))
			values.WriteString(fmt.Sprintf("\n\t%s.NumDerivativeInterior = %d", circlebycenterpointtypeIdent, circlebycenterpointtype.NumDerivativeInterior))
			if circlebycenterpointtype.Interpolation.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.Interpolation = gml.%s", circlebycenterpointtypeIdent, circlebycenterpointtype.Interpolation.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.Interpolation = \"\"", circlebycenterpointtypeIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.NumArc = %d", circlebycenterpointtypeIdent, circlebycenterpointtype.NumArc))
			if circlebycenterpointtype.Pos != nil {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := circlebycenterpointtype.Pos.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Pos = %s", circlebycenterpointtypeIdent, targetIdent))
			}
			if circlebycenterpointtype.PointProperty != nil {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := circlebycenterpointtype.PointProperty.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.PointProperty = %s", circlebycenterpointtypeIdent, targetIdent))
			}
			if circlebycenterpointtype.PosList != nil {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := circlebycenterpointtype.PosList.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.PosList = %s", circlebycenterpointtypeIdent, targetIdent))
			}
			if circlebycenterpointtype.Radius != nil {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := circlebycenterpointtype.Radius.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Radius = %s", circlebycenterpointtypeIdent, targetIdent))
			}
		}
	}
	if stage.GmlStage != nil {
		for _, circletype := range __gong__sortStageSetInstances(stage.GmlStage.CircleTypes, stage.GmlStage.CircleType_stagedOrder) {
			if lastStageDecl != "GmlStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "GmlStage"
			}
			circletypeIdent := circletype.GongGetIdentifier(stage.GmlStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&gml.CircleType{Name: %s}).Stage(stage.GmlStage)", circletypeIdent, __gong__toRawStringLiteral(circletype.Name)))
			if lastStageVal != "GmlStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "GmlStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", circletypeIdent, __gong__toRawStringLiteral(circletype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NumDerivativesAtStart = %d", circletypeIdent, circletype.NumDerivativesAtStart))
			values.WriteString(fmt.Sprintf("\n\t%s.NumDerivativesAtEnd = %d", circletypeIdent, circletype.NumDerivativesAtEnd))
			values.WriteString(fmt.Sprintf("\n\t%s.NumDerivativeInterior = %d", circletypeIdent, circletype.NumDerivativeInterior))
			if circletype.Interpolation.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.Interpolation = gml.%s", circletypeIdent, circletype.Interpolation.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.Interpolation = \"\"", circletypeIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.NumArc = %d", circletypeIdent, circletype.NumArc))
			for _, elem := range circletype.Pos {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := elem.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Pos = append(%s.Pos, %s)", circletypeIdent, circletypeIdent, targetIdent))
			}
			for _, elem := range circletype.PointProperty {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := elem.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.PointProperty = append(%s.PointProperty, %s)", circletypeIdent, circletypeIdent, targetIdent))
			}
			if circletype.PosList != nil {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := circletype.PosList.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.PosList = %s", circletypeIdent, targetIdent))
			}
		}
	}
	if stage.GmlStage != nil {
		for _, codetype := range __gong__sortStageSetInstances(stage.GmlStage.CodeTypes, stage.GmlStage.CodeType_stagedOrder) {
			if lastStageDecl != "GmlStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "GmlStage"
			}
			codetypeIdent := codetype.GongGetIdentifier(stage.GmlStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&gml.CodeType{Name: %s}).Stage(stage.GmlStage)", codetypeIdent, __gong__toRawStringLiteral(codetype.Name)))
			if lastStageVal != "GmlStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "GmlStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", codetypeIdent, __gong__toRawStringLiteral(codetype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.CodeSpace = %s", codetypeIdent, __gong__toRawStringLiteral(codetype.CodeSpace)))
			values.WriteString(fmt.Sprintf("\n\t%s.EnclosedText = %s", codetypeIdent, __gong__toRawStringLiteral(codetype.EnclosedText)))
		}
	}
	if stage.GmlStage != nil {
		for _, codewithauthoritytype := range __gong__sortStageSetInstances(stage.GmlStage.CodeWithAuthorityTypes, stage.GmlStage.CodeWithAuthorityType_stagedOrder) {
			if lastStageDecl != "GmlStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "GmlStage"
			}
			codewithauthoritytypeIdent := codewithauthoritytype.GongGetIdentifier(stage.GmlStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&gml.CodeWithAuthorityType{Name: %s}).Stage(stage.GmlStage)", codewithauthoritytypeIdent, __gong__toRawStringLiteral(codewithauthoritytype.Name)))
			if lastStageVal != "GmlStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "GmlStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", codewithauthoritytypeIdent, __gong__toRawStringLiteral(codewithauthoritytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.CodeSpace = %s", codewithauthoritytypeIdent, __gong__toRawStringLiteral(codewithauthoritytype.CodeSpace)))
			values.WriteString(fmt.Sprintf("\n\t%s.EnclosedText = %s", codewithauthoritytypeIdent, __gong__toRawStringLiteral(codewithauthoritytype.EnclosedText)))
		}
	}
	if stage.GmlStage != nil {
		for _, compositecurvetype := range __gong__sortStageSetInstances(stage.GmlStage.CompositeCurveTypes, stage.GmlStage.CompositeCurveType_stagedOrder) {
			if lastStageDecl != "GmlStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "GmlStage"
			}
			compositecurvetypeIdent := compositecurvetype.GongGetIdentifier(stage.GmlStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&gml.CompositeCurveType{Name: %s}).Stage(stage.GmlStage)", compositecurvetypeIdent, __gong__toRawStringLiteral(compositecurvetype.Name)))
			if lastStageVal != "GmlStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "GmlStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", compositecurvetypeIdent, __gong__toRawStringLiteral(compositecurvetype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", compositecurvetypeIdent, __gong__toRawStringLiteral(compositecurvetype.Id)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", compositecurvetypeIdent, __gong__toRawStringLiteral(compositecurvetype.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.SrsName = %s", compositecurvetypeIdent, __gong__toRawStringLiteral(compositecurvetype.SrsName)))
			values.WriteString(fmt.Sprintf("\n\t%s.AggregationType = %s", compositecurvetypeIdent, __gong__toRawStringLiteral(compositecurvetype.AggregationType)))
			if compositecurvetype.Identifier != nil {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := compositecurvetype.Identifier.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", compositecurvetypeIdent, targetIdent))
			}
			for _, elem := range compositecurvetype.NameXSD {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := elem.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.NameXSD = append(%s.NameXSD, %s)", compositecurvetypeIdent, compositecurvetypeIdent, targetIdent))
			}
			for _, elem := range compositecurvetype.CurveMember {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := elem.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.CurveMember = append(%s.CurveMember, %s)", compositecurvetypeIdent, compositecurvetypeIdent, targetIdent))
			}
		}
	}
	if stage.GmlStage != nil {
		for _, curvepropertytype := range __gong__sortStageSetInstances(stage.GmlStage.CurvePropertyTypes, stage.GmlStage.CurvePropertyType_stagedOrder) {
			if lastStageDecl != "GmlStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "GmlStage"
			}
			curvepropertytypeIdent := curvepropertytype.GongGetIdentifier(stage.GmlStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&gml.CurvePropertyType{Name: %s}).Stage(stage.GmlStage)", curvepropertytypeIdent, __gong__toRawStringLiteral(curvepropertytype.Name)))
			if lastStageVal != "GmlStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "GmlStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", curvepropertytypeIdent, __gong__toRawStringLiteral(curvepropertytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", curvepropertytypeIdent, __gong__toRawStringLiteral(curvepropertytype.NilReason)))
			values.WriteString(fmt.Sprintf("\n\t%s.Type_XSD = %s", curvepropertytypeIdent, __gong__toRawStringLiteral(curvepropertytype.Type_XSD)))
			values.WriteString(fmt.Sprintf("\n\t%s.Href = %s", curvepropertytypeIdent, __gong__toRawStringLiteral(curvepropertytype.Href)))
			values.WriteString(fmt.Sprintf("\n\t%s.Role = %s", curvepropertytypeIdent, __gong__toRawStringLiteral(curvepropertytype.Role)))
			values.WriteString(fmt.Sprintf("\n\t%s.Arcrole = %s", curvepropertytypeIdent, __gong__toRawStringLiteral(curvepropertytype.Arcrole)))
			values.WriteString(fmt.Sprintf("\n\t%s.Title = %s", curvepropertytypeIdent, __gong__toRawStringLiteral(curvepropertytype.Title)))
			values.WriteString(fmt.Sprintf("\n\t%s.Show = %s", curvepropertytypeIdent, __gong__toRawStringLiteral(curvepropertytype.Show)))
			values.WriteString(fmt.Sprintf("\n\t%s.Actuate = %s", curvepropertytypeIdent, __gong__toRawStringLiteral(curvepropertytype.Actuate)))
			if curvepropertytype.Curve != nil {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := curvepropertytype.Curve.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Curve = %s", curvepropertytypeIdent, targetIdent))
			}
			if curvepropertytype.OrientableCurve != nil {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := curvepropertytype.OrientableCurve.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.OrientableCurve = %s", curvepropertytypeIdent, targetIdent))
			}
			if curvepropertytype.CompositeCurve != nil {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := curvepropertytype.CompositeCurve.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.CompositeCurve = %s", curvepropertytypeIdent, targetIdent))
			}
		}
	}
	if stage.GmlStage != nil {
		for _, curvesegmentarraypropertytype := range __gong__sortStageSetInstances(stage.GmlStage.CurveSegmentArrayPropertyTypes, stage.GmlStage.CurveSegmentArrayPropertyType_stagedOrder) {
			if lastStageDecl != "GmlStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "GmlStage"
			}
			curvesegmentarraypropertytypeIdent := curvesegmentarraypropertytype.GongGetIdentifier(stage.GmlStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&gml.CurveSegmentArrayPropertyType{Name: %s}).Stage(stage.GmlStage)", curvesegmentarraypropertytypeIdent, __gong__toRawStringLiteral(curvesegmentarraypropertytype.Name)))
			if lastStageVal != "GmlStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "GmlStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", curvesegmentarraypropertytypeIdent, __gong__toRawStringLiteral(curvesegmentarraypropertytype.Name)))
			for _, elem := range curvesegmentarraypropertytype.LineStringSegment {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := elem.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.LineStringSegment = append(%s.LineStringSegment, %s)", curvesegmentarraypropertytypeIdent, curvesegmentarraypropertytypeIdent, targetIdent))
			}
			for _, elem := range curvesegmentarraypropertytype.ArcString {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := elem.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ArcString = append(%s.ArcString, %s)", curvesegmentarraypropertytypeIdent, curvesegmentarraypropertytypeIdent, targetIdent))
			}
			for _, elem := range curvesegmentarraypropertytype.Arc {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := elem.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Arc = append(%s.Arc, %s)", curvesegmentarraypropertytypeIdent, curvesegmentarraypropertytypeIdent, targetIdent))
			}
			for _, elem := range curvesegmentarraypropertytype.Circle {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := elem.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Circle = append(%s.Circle, %s)", curvesegmentarraypropertytypeIdent, curvesegmentarraypropertytypeIdent, targetIdent))
			}
			for _, elem := range curvesegmentarraypropertytype.ArcByCenterPoint {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := elem.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ArcByCenterPoint = append(%s.ArcByCenterPoint, %s)", curvesegmentarraypropertytypeIdent, curvesegmentarraypropertytypeIdent, targetIdent))
			}
			for _, elem := range curvesegmentarraypropertytype.CircleByCenterPoint {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := elem.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.CircleByCenterPoint = append(%s.CircleByCenterPoint, %s)", curvesegmentarraypropertytypeIdent, curvesegmentarraypropertytypeIdent, targetIdent))
			}
			for _, elem := range curvesegmentarraypropertytype.GeodesicString {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := elem.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.GeodesicString = append(%s.GeodesicString, %s)", curvesegmentarraypropertytypeIdent, curvesegmentarraypropertytypeIdent, targetIdent))
			}
			for _, elem := range curvesegmentarraypropertytype.Geodesic {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := elem.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Geodesic = append(%s.Geodesic, %s)", curvesegmentarraypropertytypeIdent, curvesegmentarraypropertytypeIdent, targetIdent))
			}
		}
	}
	if stage.GmlStage != nil {
		for _, curvetype := range __gong__sortStageSetInstances(stage.GmlStage.CurveTypes, stage.GmlStage.CurveType_stagedOrder) {
			if lastStageDecl != "GmlStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "GmlStage"
			}
			curvetypeIdent := curvetype.GongGetIdentifier(stage.GmlStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&gml.CurveType{Name: %s}).Stage(stage.GmlStage)", curvetypeIdent, __gong__toRawStringLiteral(curvetype.Name)))
			if lastStageVal != "GmlStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "GmlStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", curvetypeIdent, __gong__toRawStringLiteral(curvetype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", curvetypeIdent, __gong__toRawStringLiteral(curvetype.Id)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", curvetypeIdent, __gong__toRawStringLiteral(curvetype.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.SrsName = %s", curvetypeIdent, __gong__toRawStringLiteral(curvetype.SrsName)))
			if curvetype.Identifier != nil {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := curvetype.Identifier.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", curvetypeIdent, targetIdent))
			}
			for _, elem := range curvetype.NameXSD {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := elem.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.NameXSD = append(%s.NameXSD, %s)", curvetypeIdent, curvetypeIdent, targetIdent))
			}
			if curvetype.Segments != nil {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := curvetype.Segments.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Segments = %s", curvetypeIdent, targetIdent))
			}
		}
	}
	if stage.GmlStage != nil {
		for _, directpositionlisttype := range __gong__sortStageSetInstances(stage.GmlStage.DirectPositionListTypes, stage.GmlStage.DirectPositionListType_stagedOrder) {
			if lastStageDecl != "GmlStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "GmlStage"
			}
			directpositionlisttypeIdent := directpositionlisttype.GongGetIdentifier(stage.GmlStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&gml.DirectPositionListType{Name: %s}).Stage(stage.GmlStage)", directpositionlisttypeIdent, __gong__toRawStringLiteral(directpositionlisttype.Name)))
			if lastStageVal != "GmlStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "GmlStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", directpositionlisttypeIdent, __gong__toRawStringLiteral(directpositionlisttype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.SrsName = %s", directpositionlisttypeIdent, __gong__toRawStringLiteral(directpositionlisttype.SrsName)))
			values.WriteString(fmt.Sprintf("\n\t%s.EnclosedText = %s", directpositionlisttypeIdent, __gong__toRawStringLiteral(directpositionlisttype.EnclosedText)))
		}
	}
	if stage.GmlStage != nil {
		for _, directpositiontype := range __gong__sortStageSetInstances(stage.GmlStage.DirectPositionTypes, stage.GmlStage.DirectPositionType_stagedOrder) {
			if lastStageDecl != "GmlStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "GmlStage"
			}
			directpositiontypeIdent := directpositiontype.GongGetIdentifier(stage.GmlStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&gml.DirectPositionType{Name: %s}).Stage(stage.GmlStage)", directpositiontypeIdent, __gong__toRawStringLiteral(directpositiontype.Name)))
			if lastStageVal != "GmlStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "GmlStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", directpositiontypeIdent, __gong__toRawStringLiteral(directpositiontype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.SrsName = %s", directpositiontypeIdent, __gong__toRawStringLiteral(directpositiontype.SrsName)))
			values.WriteString(fmt.Sprintf("\n\t%s.EnclosedText = %s", directpositiontypeIdent, __gong__toRawStringLiteral(directpositiontype.EnclosedText)))
		}
	}
	if stage.GmlStage != nil {
		for _, dynamicfeaturetype := range __gong__sortStageSetInstances(stage.GmlStage.DynamicFeatureTypes, stage.GmlStage.DynamicFeatureType_stagedOrder) {
			if lastStageDecl != "GmlStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "GmlStage"
			}
			dynamicfeaturetypeIdent := dynamicfeaturetype.GongGetIdentifier(stage.GmlStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&gml.DynamicFeatureType{Name: %s}).Stage(stage.GmlStage)", dynamicfeaturetypeIdent, __gong__toRawStringLiteral(dynamicfeaturetype.Name)))
			if lastStageVal != "GmlStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "GmlStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", dynamicfeaturetypeIdent, __gong__toRawStringLiteral(dynamicfeaturetype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", dynamicfeaturetypeIdent, __gong__toRawStringLiteral(dynamicfeaturetype.Id)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", dynamicfeaturetypeIdent, __gong__toRawStringLiteral(dynamicfeaturetype.Description)))
			if dynamicfeaturetype.Identifier != nil {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := dynamicfeaturetype.Identifier.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", dynamicfeaturetypeIdent, targetIdent))
			}
			for _, elem := range dynamicfeaturetype.NameXSD {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := elem.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.NameXSD = append(%s.NameXSD, %s)", dynamicfeaturetypeIdent, dynamicfeaturetypeIdent, targetIdent))
			}
			if dynamicfeaturetype.BoundedBy != nil {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := dynamicfeaturetype.BoundedBy.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.BoundedBy = %s", dynamicfeaturetypeIdent, targetIdent))
			}
		}
	}
	if stage.GmlStage != nil {
		for _, envelopetype := range __gong__sortStageSetInstances(stage.GmlStage.EnvelopeTypes, stage.GmlStage.EnvelopeType_stagedOrder) {
			if lastStageDecl != "GmlStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "GmlStage"
			}
			envelopetypeIdent := envelopetype.GongGetIdentifier(stage.GmlStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&gml.EnvelopeType{Name: %s}).Stage(stage.GmlStage)", envelopetypeIdent, __gong__toRawStringLiteral(envelopetype.Name)))
			if lastStageVal != "GmlStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "GmlStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", envelopetypeIdent, __gong__toRawStringLiteral(envelopetype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.SrsName = %s", envelopetypeIdent, __gong__toRawStringLiteral(envelopetype.SrsName)))
			if envelopetype.LowerCorner != nil {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := envelopetype.LowerCorner.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.LowerCorner = %s", envelopetypeIdent, targetIdent))
			}
			if envelopetype.UpperCorner != nil {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := envelopetype.UpperCorner.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.UpperCorner = %s", envelopetypeIdent, targetIdent))
			}
		}
	}
	if stage.GmlStage != nil {
		for _, geodesicstringtype := range __gong__sortStageSetInstances(stage.GmlStage.GeodesicStringTypes, stage.GmlStage.GeodesicStringType_stagedOrder) {
			if lastStageDecl != "GmlStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "GmlStage"
			}
			geodesicstringtypeIdent := geodesicstringtype.GongGetIdentifier(stage.GmlStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&gml.GeodesicStringType{Name: %s}).Stage(stage.GmlStage)", geodesicstringtypeIdent, __gong__toRawStringLiteral(geodesicstringtype.Name)))
			if lastStageVal != "GmlStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "GmlStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", geodesicstringtypeIdent, __gong__toRawStringLiteral(geodesicstringtype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NumDerivativesAtStart = %d", geodesicstringtypeIdent, geodesicstringtype.NumDerivativesAtStart))
			values.WriteString(fmt.Sprintf("\n\t%s.NumDerivativesAtEnd = %d", geodesicstringtypeIdent, geodesicstringtype.NumDerivativesAtEnd))
			values.WriteString(fmt.Sprintf("\n\t%s.NumDerivativeInterior = %d", geodesicstringtypeIdent, geodesicstringtype.NumDerivativeInterior))
			if geodesicstringtype.Interpolation.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.Interpolation = gml.%s", geodesicstringtypeIdent, geodesicstringtype.Interpolation.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.Interpolation = \"\"", geodesicstringtypeIdent))
			}
			if geodesicstringtype.PosList != nil {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := geodesicstringtype.PosList.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.PosList = %s", geodesicstringtypeIdent, targetIdent))
			}
			for _, elem := range geodesicstringtype.Pos {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := elem.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Pos = append(%s.Pos, %s)", geodesicstringtypeIdent, geodesicstringtypeIdent, targetIdent))
			}
			for _, elem := range geodesicstringtype.PointProperty {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := elem.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.PointProperty = append(%s.PointProperty, %s)", geodesicstringtypeIdent, geodesicstringtypeIdent, targetIdent))
			}
		}
	}
	if stage.GmlStage != nil {
		for _, geodesictype := range __gong__sortStageSetInstances(stage.GmlStage.GeodesicTypes, stage.GmlStage.GeodesicType_stagedOrder) {
			if lastStageDecl != "GmlStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "GmlStage"
			}
			geodesictypeIdent := geodesictype.GongGetIdentifier(stage.GmlStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&gml.GeodesicType{Name: %s}).Stage(stage.GmlStage)", geodesictypeIdent, __gong__toRawStringLiteral(geodesictype.Name)))
			if lastStageVal != "GmlStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "GmlStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", geodesictypeIdent, __gong__toRawStringLiteral(geodesictype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NumDerivativesAtStart = %d", geodesictypeIdent, geodesictype.NumDerivativesAtStart))
			values.WriteString(fmt.Sprintf("\n\t%s.NumDerivativesAtEnd = %d", geodesictypeIdent, geodesictype.NumDerivativesAtEnd))
			values.WriteString(fmt.Sprintf("\n\t%s.NumDerivativeInterior = %d", geodesictypeIdent, geodesictype.NumDerivativeInterior))
			if geodesictype.Interpolation.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.Interpolation = gml.%s", geodesictypeIdent, geodesictype.Interpolation.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.Interpolation = \"\"", geodesictypeIdent))
			}
			if geodesictype.PosList != nil {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := geodesictype.PosList.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.PosList = %s", geodesictypeIdent, targetIdent))
			}
			for _, elem := range geodesictype.Pos {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := elem.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Pos = append(%s.Pos, %s)", geodesictypeIdent, geodesictypeIdent, targetIdent))
			}
			for _, elem := range geodesictype.PointProperty {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := elem.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.PointProperty = append(%s.PointProperty, %s)", geodesictypeIdent, geodesictypeIdent, targetIdent))
			}
		}
	}
	if stage.GmlStage != nil {
		for _, lengthtype := range __gong__sortStageSetInstances(stage.GmlStage.LengthTypes, stage.GmlStage.LengthType_stagedOrder) {
			if lastStageDecl != "GmlStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "GmlStage"
			}
			lengthtypeIdent := lengthtype.GongGetIdentifier(stage.GmlStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&gml.LengthType{Name: %s}).Stage(stage.GmlStage)", lengthtypeIdent, __gong__toRawStringLiteral(lengthtype.Name)))
			if lastStageVal != "GmlStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "GmlStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", lengthtypeIdent, __gong__toRawStringLiteral(lengthtype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.EnclosedText = %s", lengthtypeIdent, __gong__toRawStringLiteral(lengthtype.EnclosedText)))
		}
	}
	if stage.GmlStage != nil {
		for _, linestringsegmenttype := range __gong__sortStageSetInstances(stage.GmlStage.LineStringSegmentTypes, stage.GmlStage.LineStringSegmentType_stagedOrder) {
			if lastStageDecl != "GmlStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "GmlStage"
			}
			linestringsegmenttypeIdent := linestringsegmenttype.GongGetIdentifier(stage.GmlStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&gml.LineStringSegmentType{Name: %s}).Stage(stage.GmlStage)", linestringsegmenttypeIdent, __gong__toRawStringLiteral(linestringsegmenttype.Name)))
			if lastStageVal != "GmlStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "GmlStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", linestringsegmenttypeIdent, __gong__toRawStringLiteral(linestringsegmenttype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NumDerivativesAtStart = %d", linestringsegmenttypeIdent, linestringsegmenttype.NumDerivativesAtStart))
			values.WriteString(fmt.Sprintf("\n\t%s.NumDerivativesAtEnd = %d", linestringsegmenttypeIdent, linestringsegmenttype.NumDerivativesAtEnd))
			values.WriteString(fmt.Sprintf("\n\t%s.NumDerivativeInterior = %d", linestringsegmenttypeIdent, linestringsegmenttype.NumDerivativeInterior))
			if linestringsegmenttype.Interpolation.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.Interpolation = gml.%s", linestringsegmenttypeIdent, linestringsegmenttype.Interpolation.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.Interpolation = \"\"", linestringsegmenttypeIdent))
			}
			for _, elem := range linestringsegmenttype.Pos {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := elem.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Pos = append(%s.Pos, %s)", linestringsegmenttypeIdent, linestringsegmenttypeIdent, targetIdent))
			}
			for _, elem := range linestringsegmenttype.PointProperty {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := elem.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.PointProperty = append(%s.PointProperty, %s)", linestringsegmenttypeIdent, linestringsegmenttypeIdent, targetIdent))
			}
			if linestringsegmenttype.PosList != nil {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := linestringsegmenttype.PosList.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.PosList = %s", linestringsegmenttypeIdent, targetIdent))
			}
		}
	}
	if stage.GmlStage != nil {
		for _, linearringtype := range __gong__sortStageSetInstances(stage.GmlStage.LinearRingTypes, stage.GmlStage.LinearRingType_stagedOrder) {
			if lastStageDecl != "GmlStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "GmlStage"
			}
			linearringtypeIdent := linearringtype.GongGetIdentifier(stage.GmlStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&gml.LinearRingType{Name: %s}).Stage(stage.GmlStage)", linearringtypeIdent, __gong__toRawStringLiteral(linearringtype.Name)))
			if lastStageVal != "GmlStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "GmlStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", linearringtypeIdent, __gong__toRawStringLiteral(linearringtype.Name)))
			for _, elem := range linearringtype.Pos {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := elem.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Pos = append(%s.Pos, %s)", linearringtypeIdent, linearringtypeIdent, targetIdent))
			}
			for _, elem := range linearringtype.PointProperty {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := elem.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.PointProperty = append(%s.PointProperty, %s)", linearringtypeIdent, linearringtypeIdent, targetIdent))
			}
			if linearringtype.PosList != nil {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := linearringtype.PosList.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.PosList = %s", linearringtypeIdent, targetIdent))
			}
		}
	}
	if stage.GmlStage != nil {
		for _, measuretype := range __gong__sortStageSetInstances(stage.GmlStage.MeasureTypes, stage.GmlStage.MeasureType_stagedOrder) {
			if lastStageDecl != "GmlStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "GmlStage"
			}
			measuretypeIdent := measuretype.GongGetIdentifier(stage.GmlStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&gml.MeasureType{Name: %s}).Stage(stage.GmlStage)", measuretypeIdent, __gong__toRawStringLiteral(measuretype.Name)))
			if lastStageVal != "GmlStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "GmlStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", measuretypeIdent, __gong__toRawStringLiteral(measuretype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Uom = %s", measuretypeIdent, __gong__toRawStringLiteral(measuretype.Uom)))
			values.WriteString(fmt.Sprintf("\n\t%s.EnclosedText = %f", measuretypeIdent, measuretype.EnclosedText))
		}
	}
	if stage.GmlStage != nil {
		for _, orientablecurvetype := range __gong__sortStageSetInstances(stage.GmlStage.OrientableCurveTypes, stage.GmlStage.OrientableCurveType_stagedOrder) {
			if lastStageDecl != "GmlStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "GmlStage"
			}
			orientablecurvetypeIdent := orientablecurvetype.GongGetIdentifier(stage.GmlStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&gml.OrientableCurveType{Name: %s}).Stage(stage.GmlStage)", orientablecurvetypeIdent, __gong__toRawStringLiteral(orientablecurvetype.Name)))
			if lastStageVal != "GmlStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "GmlStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", orientablecurvetypeIdent, __gong__toRawStringLiteral(orientablecurvetype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", orientablecurvetypeIdent, __gong__toRawStringLiteral(orientablecurvetype.Id)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", orientablecurvetypeIdent, __gong__toRawStringLiteral(orientablecurvetype.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.SrsName = %s", orientablecurvetypeIdent, __gong__toRawStringLiteral(orientablecurvetype.SrsName)))
			if orientablecurvetype.Orientation.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.Orientation = gml.%s", orientablecurvetypeIdent, orientablecurvetype.Orientation.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.Orientation = \"\"", orientablecurvetypeIdent))
			}
			if orientablecurvetype.Identifier != nil {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := orientablecurvetype.Identifier.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", orientablecurvetypeIdent, targetIdent))
			}
			for _, elem := range orientablecurvetype.NameXSD {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := elem.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.NameXSD = append(%s.NameXSD, %s)", orientablecurvetypeIdent, orientablecurvetypeIdent, targetIdent))
			}
			if orientablecurvetype.BaseCurve != nil {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := orientablecurvetype.BaseCurve.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.BaseCurve = %s", orientablecurvetypeIdent, targetIdent))
			}
		}
	}
	if stage.GmlStage != nil {
		for _, pointpropertytype := range __gong__sortStageSetInstances(stage.GmlStage.PointPropertyTypes, stage.GmlStage.PointPropertyType_stagedOrder) {
			if lastStageDecl != "GmlStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "GmlStage"
			}
			pointpropertytypeIdent := pointpropertytype.GongGetIdentifier(stage.GmlStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&gml.PointPropertyType{Name: %s}).Stage(stage.GmlStage)", pointpropertytypeIdent, __gong__toRawStringLiteral(pointpropertytype.Name)))
			if lastStageVal != "GmlStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "GmlStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", pointpropertytypeIdent, __gong__toRawStringLiteral(pointpropertytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", pointpropertytypeIdent, __gong__toRawStringLiteral(pointpropertytype.NilReason)))
			values.WriteString(fmt.Sprintf("\n\t%s.Type_XSD = %s", pointpropertytypeIdent, __gong__toRawStringLiteral(pointpropertytype.Type_XSD)))
			values.WriteString(fmt.Sprintf("\n\t%s.Href = %s", pointpropertytypeIdent, __gong__toRawStringLiteral(pointpropertytype.Href)))
			values.WriteString(fmt.Sprintf("\n\t%s.Role = %s", pointpropertytypeIdent, __gong__toRawStringLiteral(pointpropertytype.Role)))
			values.WriteString(fmt.Sprintf("\n\t%s.Arcrole = %s", pointpropertytypeIdent, __gong__toRawStringLiteral(pointpropertytype.Arcrole)))
			values.WriteString(fmt.Sprintf("\n\t%s.Title = %s", pointpropertytypeIdent, __gong__toRawStringLiteral(pointpropertytype.Title)))
			values.WriteString(fmt.Sprintf("\n\t%s.Show = %s", pointpropertytypeIdent, __gong__toRawStringLiteral(pointpropertytype.Show)))
			values.WriteString(fmt.Sprintf("\n\t%s.Actuate = %s", pointpropertytypeIdent, __gong__toRawStringLiteral(pointpropertytype.Actuate)))
			if pointpropertytype.Point != nil {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := pointpropertytype.Point.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Point = %s", pointpropertytypeIdent, targetIdent))
			}
		}
	}
	if stage.GmlStage != nil {
		for _, pointtype := range __gong__sortStageSetInstances(stage.GmlStage.PointTypes, stage.GmlStage.PointType_stagedOrder) {
			if lastStageDecl != "GmlStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "GmlStage"
			}
			pointtypeIdent := pointtype.GongGetIdentifier(stage.GmlStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&gml.PointType{Name: %s}).Stage(stage.GmlStage)", pointtypeIdent, __gong__toRawStringLiteral(pointtype.Name)))
			if lastStageVal != "GmlStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "GmlStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", pointtypeIdent, __gong__toRawStringLiteral(pointtype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", pointtypeIdent, __gong__toRawStringLiteral(pointtype.Id)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", pointtypeIdent, __gong__toRawStringLiteral(pointtype.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.SrsName = %s", pointtypeIdent, __gong__toRawStringLiteral(pointtype.SrsName)))
			if pointtype.Identifier != nil {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := pointtype.Identifier.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", pointtypeIdent, targetIdent))
			}
			for _, elem := range pointtype.NameXSD {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := elem.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.NameXSD = append(%s.NameXSD, %s)", pointtypeIdent, pointtypeIdent, targetIdent))
			}
			if pointtype.Pos != nil {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := pointtype.Pos.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Pos = %s", pointtypeIdent, targetIdent))
			}
		}
	}
	if stage.GmlStage != nil {
		for _, polygonpatchtype := range __gong__sortStageSetInstances(stage.GmlStage.PolygonPatchTypes, stage.GmlStage.PolygonPatchType_stagedOrder) {
			if lastStageDecl != "GmlStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "GmlStage"
			}
			polygonpatchtypeIdent := polygonpatchtype.GongGetIdentifier(stage.GmlStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&gml.PolygonPatchType{Name: %s}).Stage(stage.GmlStage)", polygonpatchtypeIdent, __gong__toRawStringLiteral(polygonpatchtype.Name)))
			if lastStageVal != "GmlStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "GmlStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", polygonpatchtypeIdent, __gong__toRawStringLiteral(polygonpatchtype.Name)))
			if polygonpatchtype.Interpolation.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.Interpolation = gml.%s", polygonpatchtypeIdent, polygonpatchtype.Interpolation.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.Interpolation = \"\"", polygonpatchtypeIdent))
			}
			if polygonpatchtype.Exterior != nil {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := polygonpatchtype.Exterior.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Exterior = %s", polygonpatchtypeIdent, targetIdent))
			}
		}
	}
	if stage.GmlStage != nil {
		for _, ringtype := range __gong__sortStageSetInstances(stage.GmlStage.RingTypes, stage.GmlStage.RingType_stagedOrder) {
			if lastStageDecl != "GmlStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "GmlStage"
			}
			ringtypeIdent := ringtype.GongGetIdentifier(stage.GmlStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&gml.RingType{Name: %s}).Stage(stage.GmlStage)", ringtypeIdent, __gong__toRawStringLiteral(ringtype.Name)))
			if lastStageVal != "GmlStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "GmlStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", ringtypeIdent, __gong__toRawStringLiteral(ringtype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.AggregationType = %s", ringtypeIdent, __gong__toRawStringLiteral(ringtype.AggregationType)))
			for _, elem := range ringtype.CurveMember {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := elem.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.CurveMember = append(%s.CurveMember, %s)", ringtypeIdent, ringtypeIdent, targetIdent))
			}
		}
	}
	if stage.GmlStage != nil {
		for _, surfacepatcharraypropertytype := range __gong__sortStageSetInstances(stage.GmlStage.SurfacePatchArrayPropertyTypes, stage.GmlStage.SurfacePatchArrayPropertyType_stagedOrder) {
			if lastStageDecl != "GmlStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "GmlStage"
			}
			surfacepatcharraypropertytypeIdent := surfacepatcharraypropertytype.GongGetIdentifier(stage.GmlStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&gml.SurfacePatchArrayPropertyType{Name: %s}).Stage(stage.GmlStage)", surfacepatcharraypropertytypeIdent, __gong__toRawStringLiteral(surfacepatcharraypropertytype.Name)))
			if lastStageVal != "GmlStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "GmlStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", surfacepatcharraypropertytypeIdent, __gong__toRawStringLiteral(surfacepatcharraypropertytype.Name)))
			for _, elem := range surfacepatcharraypropertytype.PolygonPatch {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := elem.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.PolygonPatch = append(%s.PolygonPatch, %s)", surfacepatcharraypropertytypeIdent, surfacepatcharraypropertytypeIdent, targetIdent))
			}
		}
	}
	if stage.GmlStage != nil {
		for _, surfacetype := range __gong__sortStageSetInstances(stage.GmlStage.SurfaceTypes, stage.GmlStage.SurfaceType_stagedOrder) {
			if lastStageDecl != "GmlStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "GmlStage"
			}
			surfacetypeIdent := surfacetype.GongGetIdentifier(stage.GmlStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&gml.SurfaceType{Name: %s}).Stage(stage.GmlStage)", surfacetypeIdent, __gong__toRawStringLiteral(surfacetype.Name)))
			if lastStageVal != "GmlStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "GmlStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", surfacetypeIdent, __gong__toRawStringLiteral(surfacetype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", surfacetypeIdent, __gong__toRawStringLiteral(surfacetype.Id)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", surfacetypeIdent, __gong__toRawStringLiteral(surfacetype.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.SrsName = %s", surfacetypeIdent, __gong__toRawStringLiteral(surfacetype.SrsName)))
			if surfacetype.Identifier != nil {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := surfacetype.Identifier.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", surfacetypeIdent, targetIdent))
			}
			for _, elem := range surfacetype.NameXSD {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := elem.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.NameXSD = append(%s.NameXSD, %s)", surfacetypeIdent, surfacetypeIdent, targetIdent))
			}
			if surfacetype.Patches != nil {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := surfacetype.Patches.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Patches = %s", surfacetypeIdent, targetIdent))
			}
		}
	}
	if stage.GmlStage != nil {
		for _, timeinstanttype := range __gong__sortStageSetInstances(stage.GmlStage.TimeInstantTypes, stage.GmlStage.TimeInstantType_stagedOrder) {
			if lastStageDecl != "GmlStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "GmlStage"
			}
			timeinstanttypeIdent := timeinstanttype.GongGetIdentifier(stage.GmlStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&gml.TimeInstantType{Name: %s}).Stage(stage.GmlStage)", timeinstanttypeIdent, __gong__toRawStringLiteral(timeinstanttype.Name)))
			if lastStageVal != "GmlStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "GmlStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", timeinstanttypeIdent, __gong__toRawStringLiteral(timeinstanttype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", timeinstanttypeIdent, __gong__toRawStringLiteral(timeinstanttype.Id)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", timeinstanttypeIdent, __gong__toRawStringLiteral(timeinstanttype.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.Frame = %s", timeinstanttypeIdent, __gong__toRawStringLiteral(timeinstanttype.Frame)))
			if timeinstanttype.Identifier != nil {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := timeinstanttype.Identifier.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", timeinstanttypeIdent, targetIdent))
			}
			for _, elem := range timeinstanttype.NameXSD {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := elem.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.NameXSD = append(%s.NameXSD, %s)", timeinstanttypeIdent, timeinstanttypeIdent, targetIdent))
			}
			if timeinstanttype.TimePosition != nil {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := timeinstanttype.TimePosition.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.TimePosition = %s", timeinstanttypeIdent, targetIdent))
			}
		}
	}
	if stage.GmlStage != nil {
		for _, timeperiodtype := range __gong__sortStageSetInstances(stage.GmlStage.TimePeriodTypes, stage.GmlStage.TimePeriodType_stagedOrder) {
			if lastStageDecl != "GmlStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "GmlStage"
			}
			timeperiodtypeIdent := timeperiodtype.GongGetIdentifier(stage.GmlStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&gml.TimePeriodType{Name: %s}).Stage(stage.GmlStage)", timeperiodtypeIdent, __gong__toRawStringLiteral(timeperiodtype.Name)))
			if lastStageVal != "GmlStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "GmlStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", timeperiodtypeIdent, __gong__toRawStringLiteral(timeperiodtype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", timeperiodtypeIdent, __gong__toRawStringLiteral(timeperiodtype.Id)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", timeperiodtypeIdent, __gong__toRawStringLiteral(timeperiodtype.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.Frame = %s", timeperiodtypeIdent, __gong__toRawStringLiteral(timeperiodtype.Frame)))
			if timeperiodtype.Identifier != nil {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := timeperiodtype.Identifier.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", timeperiodtypeIdent, targetIdent))
			}
			for _, elem := range timeperiodtype.NameXSD {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := elem.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.NameXSD = append(%s.NameXSD, %s)", timeperiodtypeIdent, timeperiodtypeIdent, targetIdent))
			}
			if timeperiodtype.BeginPosition != nil {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := timeperiodtype.BeginPosition.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.BeginPosition = %s", timeperiodtypeIdent, targetIdent))
			}
			if timeperiodtype.EndPosition != nil {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := timeperiodtype.EndPosition.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.EndPosition = %s", timeperiodtypeIdent, targetIdent))
			}
		}
	}
	if stage.GmlStage != nil {
		for _, timepositiontype := range __gong__sortStageSetInstances(stage.GmlStage.TimePositionTypes, stage.GmlStage.TimePositionType_stagedOrder) {
			if lastStageDecl != "GmlStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "GmlStage"
			}
			timepositiontypeIdent := timepositiontype.GongGetIdentifier(stage.GmlStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&gml.TimePositionType{Name: %s}).Stage(stage.GmlStage)", timepositiontypeIdent, __gong__toRawStringLiteral(timepositiontype.Name)))
			if lastStageVal != "GmlStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "GmlStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", timepositiontypeIdent, __gong__toRawStringLiteral(timepositiontype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Frame = %s", timepositiontypeIdent, __gong__toRawStringLiteral(timepositiontype.Frame)))
			if timepositiontype.IndeterminatePosition.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.IndeterminatePosition = gml.%s", timepositiontypeIdent, timepositiontype.IndeterminatePosition.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.IndeterminatePosition = \"\"", timepositiontypeIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.EnclosedText = %s", timepositiontypeIdent, __gong__toRawStringLiteral(timepositiontype.EnclosedText)))
		}
	}
	if stage.GmlStage != nil {
		for _, timeprimitivepropertytype := range __gong__sortStageSetInstances(stage.GmlStage.TimePrimitivePropertyTypes, stage.GmlStage.TimePrimitivePropertyType_stagedOrder) {
			if lastStageDecl != "GmlStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "GmlStage"
			}
			timeprimitivepropertytypeIdent := timeprimitivepropertytype.GongGetIdentifier(stage.GmlStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&gml.TimePrimitivePropertyType{Name: %s}).Stage(stage.GmlStage)", timeprimitivepropertytypeIdent, __gong__toRawStringLiteral(timeprimitivepropertytype.Name)))
			if lastStageVal != "GmlStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "GmlStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", timeprimitivepropertytypeIdent, __gong__toRawStringLiteral(timeprimitivepropertytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", timeprimitivepropertytypeIdent, __gong__toRawStringLiteral(timeprimitivepropertytype.NilReason)))
			values.WriteString(fmt.Sprintf("\n\t%s.Type_XSD = %s", timeprimitivepropertytypeIdent, __gong__toRawStringLiteral(timeprimitivepropertytype.Type_XSD)))
			values.WriteString(fmt.Sprintf("\n\t%s.Href = %s", timeprimitivepropertytypeIdent, __gong__toRawStringLiteral(timeprimitivepropertytype.Href)))
			values.WriteString(fmt.Sprintf("\n\t%s.Role = %s", timeprimitivepropertytypeIdent, __gong__toRawStringLiteral(timeprimitivepropertytype.Role)))
			values.WriteString(fmt.Sprintf("\n\t%s.Arcrole = %s", timeprimitivepropertytypeIdent, __gong__toRawStringLiteral(timeprimitivepropertytype.Arcrole)))
			values.WriteString(fmt.Sprintf("\n\t%s.Title = %s", timeprimitivepropertytypeIdent, __gong__toRawStringLiteral(timeprimitivepropertytype.Title)))
			values.WriteString(fmt.Sprintf("\n\t%s.Show = %s", timeprimitivepropertytypeIdent, __gong__toRawStringLiteral(timeprimitivepropertytype.Show)))
			values.WriteString(fmt.Sprintf("\n\t%s.Actuate = %s", timeprimitivepropertytypeIdent, __gong__toRawStringLiteral(timeprimitivepropertytype.Actuate)))
			if timeprimitivepropertytype.TimeInstant != nil {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := timeprimitivepropertytype.TimeInstant.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.TimeInstant = %s", timeprimitivepropertytypeIdent, targetIdent))
			}
			if timeprimitivepropertytype.TimePeriod != nil {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := timeprimitivepropertytype.TimePeriod.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.TimePeriod = %s", timeprimitivepropertytypeIdent, targetIdent))
			}
		}
	}
	if stage.AixmabstractgmlobjecttypesStage != nil {
		for _, abstractaixmfeaturebasetype := range __gong__sortStageSetInstances(stage.AixmabstractgmlobjecttypesStage.AbstractAIXMFeatureBaseTypes, stage.AixmabstractgmlobjecttypesStage.AbstractAIXMFeatureBaseType_stagedOrder) {
			if lastStageDecl != "AixmabstractgmlobjecttypesStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "AixmabstractgmlobjecttypesStage"
			}
			abstractaixmfeaturebasetypeIdent := abstractaixmfeaturebasetype.GongGetIdentifier(stage.AixmabstractgmlobjecttypesStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmabstractgmlobjecttypes.AbstractAIXMFeatureBaseType{Name: %s}).Stage(stage.AixmabstractgmlobjecttypesStage)", abstractaixmfeaturebasetypeIdent, __gong__toRawStringLiteral(abstractaixmfeaturebasetype.Name)))
			if lastStageVal != "AixmabstractgmlobjecttypesStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "AixmabstractgmlobjecttypesStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", abstractaixmfeaturebasetypeIdent, __gong__toRawStringLiteral(abstractaixmfeaturebasetype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", abstractaixmfeaturebasetypeIdent, __gong__toRawStringLiteral(abstractaixmfeaturebasetype.Id)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", abstractaixmfeaturebasetypeIdent, __gong__toRawStringLiteral(abstractaixmfeaturebasetype.Description)))
			if abstractaixmfeaturebasetype.Identifier != nil {
				if lastStagePtr != "AixmabstractgmlobjecttypesStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "AixmabstractgmlobjecttypesStage"
				}
				targetIdent := abstractaixmfeaturebasetype.Identifier.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", abstractaixmfeaturebasetypeIdent, targetIdent))
			}
			for _, elem := range abstractaixmfeaturebasetype.NameXSD {
				if lastStagePtr != "AixmabstractgmlobjecttypesStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "AixmabstractgmlobjecttypesStage"
				}
				targetIdent := elem.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.NameXSD = append(%s.NameXSD, %s)", abstractaixmfeaturebasetypeIdent, abstractaixmfeaturebasetypeIdent, targetIdent))
			}
			if abstractaixmfeaturebasetype.BoundedBy != nil {
				if lastStagePtr != "AixmabstractgmlobjecttypesStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "AixmabstractgmlobjecttypesStage"
				}
				targetIdent := abstractaixmfeaturebasetype.BoundedBy.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.BoundedBy = %s", abstractaixmfeaturebasetypeIdent, targetIdent))
			}
		}
	}
	if stage.AixmabstractgmlobjecttypesStage != nil {
		for _, abstractaixmfeaturetype := range __gong__sortStageSetInstances(stage.AixmabstractgmlobjecttypesStage.AbstractAIXMFeatureTypes, stage.AixmabstractgmlobjecttypesStage.AbstractAIXMFeatureType_stagedOrder) {
			if lastStageDecl != "AixmabstractgmlobjecttypesStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "AixmabstractgmlobjecttypesStage"
			}
			abstractaixmfeaturetypeIdent := abstractaixmfeaturetype.GongGetIdentifier(stage.AixmabstractgmlobjecttypesStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmabstractgmlobjecttypes.AbstractAIXMFeatureType{Name: %s}).Stage(stage.AixmabstractgmlobjecttypesStage)", abstractaixmfeaturetypeIdent, __gong__toRawStringLiteral(abstractaixmfeaturetype.Name)))
			if lastStageVal != "AixmabstractgmlobjecttypesStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "AixmabstractgmlobjecttypesStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", abstractaixmfeaturetypeIdent, __gong__toRawStringLiteral(abstractaixmfeaturetype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", abstractaixmfeaturetypeIdent, __gong__toRawStringLiteral(abstractaixmfeaturetype.Id)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", abstractaixmfeaturetypeIdent, __gong__toRawStringLiteral(abstractaixmfeaturetype.Description)))
			if abstractaixmfeaturetype.Identifier != nil {
				if lastStagePtr != "AixmabstractgmlobjecttypesStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "AixmabstractgmlobjecttypesStage"
				}
				targetIdent := abstractaixmfeaturetype.Identifier.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", abstractaixmfeaturetypeIdent, targetIdent))
			}
			for _, elem := range abstractaixmfeaturetype.NameXSD {
				if lastStagePtr != "AixmabstractgmlobjecttypesStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "AixmabstractgmlobjecttypesStage"
				}
				targetIdent := elem.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.NameXSD = append(%s.NameXSD, %s)", abstractaixmfeaturetypeIdent, abstractaixmfeaturetypeIdent, targetIdent))
			}
			if abstractaixmfeaturetype.BoundedBy != nil {
				if lastStagePtr != "AixmabstractgmlobjecttypesStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "AixmabstractgmlobjecttypesStage"
				}
				targetIdent := abstractaixmfeaturetype.BoundedBy.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.BoundedBy = %s", abstractaixmfeaturetypeIdent, targetIdent))
			}
			if abstractaixmfeaturetype.FeatureMetadata != nil {
				if lastStagePtr != "AixmabstractgmlobjecttypesStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "AixmabstractgmlobjecttypesStage"
				}
				targetIdent := abstractaixmfeaturetype.FeatureMetadata.GongGetIdentifier(stage.AixmabstractgmlobjecttypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.FeatureMetadata = %s", abstractaixmfeaturetypeIdent, targetIdent))
			}
		}
	}
	if stage.AixmabstractgmlobjecttypesStage != nil {
		for _, abstractaixmmessagebasetype := range __gong__sortStageSetInstances(stage.AixmabstractgmlobjecttypesStage.AbstractAIXMMessageBaseTypes, stage.AixmabstractgmlobjecttypesStage.AbstractAIXMMessageBaseType_stagedOrder) {
			if lastStageDecl != "AixmabstractgmlobjecttypesStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "AixmabstractgmlobjecttypesStage"
			}
			abstractaixmmessagebasetypeIdent := abstractaixmmessagebasetype.GongGetIdentifier(stage.AixmabstractgmlobjecttypesStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmabstractgmlobjecttypes.AbstractAIXMMessageBaseType{Name: %s}).Stage(stage.AixmabstractgmlobjecttypesStage)", abstractaixmmessagebasetypeIdent, __gong__toRawStringLiteral(abstractaixmmessagebasetype.Name)))
			if lastStageVal != "AixmabstractgmlobjecttypesStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "AixmabstractgmlobjecttypesStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", abstractaixmmessagebasetypeIdent, __gong__toRawStringLiteral(abstractaixmmessagebasetype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", abstractaixmmessagebasetypeIdent, __gong__toRawStringLiteral(abstractaixmmessagebasetype.Id)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", abstractaixmmessagebasetypeIdent, __gong__toRawStringLiteral(abstractaixmmessagebasetype.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.SequenceNumber = %d", abstractaixmmessagebasetypeIdent, abstractaixmmessagebasetype.SequenceNumber))
			if abstractaixmmessagebasetype.Identifier != nil {
				if lastStagePtr != "AixmabstractgmlobjecttypesStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "AixmabstractgmlobjecttypesStage"
				}
				targetIdent := abstractaixmmessagebasetype.Identifier.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", abstractaixmmessagebasetypeIdent, targetIdent))
			}
			for _, elem := range abstractaixmmessagebasetype.NameXSD {
				if lastStagePtr != "AixmabstractgmlobjecttypesStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "AixmabstractgmlobjecttypesStage"
				}
				targetIdent := elem.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.NameXSD = append(%s.NameXSD, %s)", abstractaixmmessagebasetypeIdent, abstractaixmmessagebasetypeIdent, targetIdent))
			}
			if abstractaixmmessagebasetype.BoundedBy != nil {
				if lastStagePtr != "AixmabstractgmlobjecttypesStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "AixmabstractgmlobjecttypesStage"
				}
				targetIdent := abstractaixmmessagebasetype.BoundedBy.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.BoundedBy = %s", abstractaixmmessagebasetypeIdent, targetIdent))
			}
			if abstractaixmmessagebasetype.MessageMetadata != nil {
				if lastStagePtr != "AixmabstractgmlobjecttypesStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "AixmabstractgmlobjecttypesStage"
				}
				targetIdent := abstractaixmmessagebasetype.MessageMetadata.GongGetIdentifier(stage.AixmabstractgmlobjecttypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.MessageMetadata = %s", abstractaixmmessagebasetypeIdent, targetIdent))
			}
		}
	}
	if stage.AixmabstractgmlobjecttypesStage != nil {
		for _, abstractaixmmessagetype := range __gong__sortStageSetInstances(stage.AixmabstractgmlobjecttypesStage.AbstractAIXMMessageTypes, stage.AixmabstractgmlobjecttypesStage.AbstractAIXMMessageType_stagedOrder) {
			if lastStageDecl != "AixmabstractgmlobjecttypesStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "AixmabstractgmlobjecttypesStage"
			}
			abstractaixmmessagetypeIdent := abstractaixmmessagetype.GongGetIdentifier(stage.AixmabstractgmlobjecttypesStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmabstractgmlobjecttypes.AbstractAIXMMessageType{Name: %s}).Stage(stage.AixmabstractgmlobjecttypesStage)", abstractaixmmessagetypeIdent, __gong__toRawStringLiteral(abstractaixmmessagetype.Name)))
			if lastStageVal != "AixmabstractgmlobjecttypesStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "AixmabstractgmlobjecttypesStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", abstractaixmmessagetypeIdent, __gong__toRawStringLiteral(abstractaixmmessagetype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", abstractaixmmessagetypeIdent, __gong__toRawStringLiteral(abstractaixmmessagetype.Id)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", abstractaixmmessagetypeIdent, __gong__toRawStringLiteral(abstractaixmmessagetype.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.SequenceNumber = %d", abstractaixmmessagetypeIdent, abstractaixmmessagetype.SequenceNumber))
			values.WriteString(fmt.Sprintf("\n\t%s.AggregationType = %s", abstractaixmmessagetypeIdent, __gong__toRawStringLiteral(abstractaixmmessagetype.AggregationType)))
			if abstractaixmmessagetype.Identifier != nil {
				if lastStagePtr != "AixmabstractgmlobjecttypesStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "AixmabstractgmlobjecttypesStage"
				}
				targetIdent := abstractaixmmessagetype.Identifier.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", abstractaixmmessagetypeIdent, targetIdent))
			}
			for _, elem := range abstractaixmmessagetype.NameXSD {
				if lastStagePtr != "AixmabstractgmlobjecttypesStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "AixmabstractgmlobjecttypesStage"
				}
				targetIdent := elem.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.NameXSD = append(%s.NameXSD, %s)", abstractaixmmessagetypeIdent, abstractaixmmessagetypeIdent, targetIdent))
			}
			if abstractaixmmessagetype.BoundedBy != nil {
				if lastStagePtr != "AixmabstractgmlobjecttypesStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "AixmabstractgmlobjecttypesStage"
				}
				targetIdent := abstractaixmmessagetype.BoundedBy.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.BoundedBy = %s", abstractaixmmessagetypeIdent, targetIdent))
			}
			if abstractaixmmessagetype.MessageMetadata != nil {
				if lastStagePtr != "AixmabstractgmlobjecttypesStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "AixmabstractgmlobjecttypesStage"
				}
				targetIdent := abstractaixmmessagetype.MessageMetadata.GongGetIdentifier(stage.AixmabstractgmlobjecttypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.MessageMetadata = %s", abstractaixmmessagetypeIdent, targetIdent))
			}
		}
	}
	if stage.AixmabstractgmlobjecttypesStage != nil {
		for _, abstractaixmobjecttype := range __gong__sortStageSetInstances(stage.AixmabstractgmlobjecttypesStage.AbstractAIXMObjectTypes, stage.AixmabstractgmlobjecttypesStage.AbstractAIXMObjectType_stagedOrder) {
			if lastStageDecl != "AixmabstractgmlobjecttypesStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "AixmabstractgmlobjecttypesStage"
			}
			abstractaixmobjecttypeIdent := abstractaixmobjecttype.GongGetIdentifier(stage.AixmabstractgmlobjecttypesStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmabstractgmlobjecttypes.AbstractAIXMObjectType{Name: %s}).Stage(stage.AixmabstractgmlobjecttypesStage)", abstractaixmobjecttypeIdent, __gong__toRawStringLiteral(abstractaixmobjecttype.Name)))
			if lastStageVal != "AixmabstractgmlobjecttypesStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "AixmabstractgmlobjecttypesStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", abstractaixmobjecttypeIdent, __gong__toRawStringLiteral(abstractaixmobjecttype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", abstractaixmobjecttypeIdent, __gong__toRawStringLiteral(abstractaixmobjecttype.Id)))
		}
	}
	if stage.AixmabstractgmlobjecttypesStage != nil {
		for _, abstractaixmpropertytype := range __gong__sortStageSetInstances(stage.AixmabstractgmlobjecttypesStage.AbstractAIXMPropertyTypes, stage.AixmabstractgmlobjecttypesStage.AbstractAIXMPropertyType_stagedOrder) {
			if lastStageDecl != "AixmabstractgmlobjecttypesStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "AixmabstractgmlobjecttypesStage"
			}
			abstractaixmpropertytypeIdent := abstractaixmpropertytype.GongGetIdentifier(stage.AixmabstractgmlobjecttypesStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmabstractgmlobjecttypes.AbstractAIXMPropertyType{Name: %s}).Stage(stage.AixmabstractgmlobjecttypesStage)", abstractaixmpropertytypeIdent, __gong__toRawStringLiteral(abstractaixmpropertytype.Name)))
			if lastStageVal != "AixmabstractgmlobjecttypesStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "AixmabstractgmlobjecttypesStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", abstractaixmpropertytypeIdent, __gong__toRawStringLiteral(abstractaixmpropertytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", abstractaixmpropertytypeIdent, __gong__toRawStringLiteral(abstractaixmpropertytype.NilReason)))
		}
	}
	if stage.AixmabstractgmlobjecttypesStage != nil {
		for _, abstractaixmtimeslicebasetype := range __gong__sortStageSetInstances(stage.AixmabstractgmlobjecttypesStage.AbstractAIXMTimeSliceBaseTypes, stage.AixmabstractgmlobjecttypesStage.AbstractAIXMTimeSliceBaseType_stagedOrder) {
			if lastStageDecl != "AixmabstractgmlobjecttypesStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "AixmabstractgmlobjecttypesStage"
			}
			abstractaixmtimeslicebasetypeIdent := abstractaixmtimeslicebasetype.GongGetIdentifier(stage.AixmabstractgmlobjecttypesStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmabstractgmlobjecttypes.AbstractAIXMTimeSliceBaseType{Name: %s}).Stage(stage.AixmabstractgmlobjecttypesStage)", abstractaixmtimeslicebasetypeIdent, __gong__toRawStringLiteral(abstractaixmtimeslicebasetype.Name)))
			if lastStageVal != "AixmabstractgmlobjecttypesStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "AixmabstractgmlobjecttypesStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", abstractaixmtimeslicebasetypeIdent, __gong__toRawStringLiteral(abstractaixmtimeslicebasetype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", abstractaixmtimeslicebasetypeIdent, __gong__toRawStringLiteral(abstractaixmtimeslicebasetype.Id)))
			if abstractaixmtimeslicebasetype.ValidTime != nil {
				if lastStagePtr != "AixmabstractgmlobjecttypesStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "AixmabstractgmlobjecttypesStage"
				}
				targetIdent := abstractaixmtimeslicebasetype.ValidTime.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ValidTime = %s", abstractaixmtimeslicebasetypeIdent, targetIdent))
			}
		}
	}
	if stage.AixmabstractgmlobjecttypesStage != nil {
		for _, abstractaixmtimeslicetype := range __gong__sortStageSetInstances(stage.AixmabstractgmlobjecttypesStage.AbstractAIXMTimeSliceTypes, stage.AixmabstractgmlobjecttypesStage.AbstractAIXMTimeSliceType_stagedOrder) {
			if lastStageDecl != "AixmabstractgmlobjecttypesStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "AixmabstractgmlobjecttypesStage"
			}
			abstractaixmtimeslicetypeIdent := abstractaixmtimeslicetype.GongGetIdentifier(stage.AixmabstractgmlobjecttypesStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmabstractgmlobjecttypes.AbstractAIXMTimeSliceType{Name: %s}).Stage(stage.AixmabstractgmlobjecttypesStage)", abstractaixmtimeslicetypeIdent, __gong__toRawStringLiteral(abstractaixmtimeslicetype.Name)))
			if lastStageVal != "AixmabstractgmlobjecttypesStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "AixmabstractgmlobjecttypesStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", abstractaixmtimeslicetypeIdent, __gong__toRawStringLiteral(abstractaixmtimeslicetype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", abstractaixmtimeslicetypeIdent, __gong__toRawStringLiteral(abstractaixmtimeslicetype.Id)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", abstractaixmtimeslicetypeIdent, __gong__toRawStringLiteral(abstractaixmtimeslicetype.Description)))
			if abstractaixmtimeslicetype.Interpretation.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.Interpretation = aixmabstractgmlobjecttypes.%s", abstractaixmtimeslicetypeIdent, abstractaixmtimeslicetype.Interpretation.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.Interpretation = \"\"", abstractaixmtimeslicetypeIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.SequenceNumber = %d", abstractaixmtimeslicetypeIdent, abstractaixmtimeslicetype.SequenceNumber))
			values.WriteString(fmt.Sprintf("\n\t%s.CorrectionNumber = %d", abstractaixmtimeslicetypeIdent, abstractaixmtimeslicetype.CorrectionNumber))
			if abstractaixmtimeslicetype.Identifier != nil {
				if lastStagePtr != "AixmabstractgmlobjecttypesStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "AixmabstractgmlobjecttypesStage"
				}
				targetIdent := abstractaixmtimeslicetype.Identifier.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", abstractaixmtimeslicetypeIdent, targetIdent))
			}
			for _, elem := range abstractaixmtimeslicetype.NameXSD {
				if lastStagePtr != "AixmabstractgmlobjecttypesStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "AixmabstractgmlobjecttypesStage"
				}
				targetIdent := elem.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.NameXSD = append(%s.NameXSD, %s)", abstractaixmtimeslicetypeIdent, abstractaixmtimeslicetypeIdent, targetIdent))
			}
			if abstractaixmtimeslicetype.ValidTime != nil {
				if lastStagePtr != "AixmabstractgmlobjecttypesStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "AixmabstractgmlobjecttypesStage"
				}
				targetIdent := abstractaixmtimeslicetype.ValidTime.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ValidTime = %s", abstractaixmtimeslicetypeIdent, targetIdent))
			}
			if abstractaixmtimeslicetype.TimeSliceMetadata != nil {
				if lastStagePtr != "AixmabstractgmlobjecttypesStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "AixmabstractgmlobjecttypesStage"
				}
				targetIdent := abstractaixmtimeslicetype.TimeSliceMetadata.GongGetIdentifier(stage.AixmabstractgmlobjecttypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.TimeSliceMetadata = %s", abstractaixmtimeslicetypeIdent, targetIdent))
			}
			if abstractaixmtimeslicetype.FeatureLifetime != nil {
				if lastStagePtr != "AixmabstractgmlobjecttypesStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "AixmabstractgmlobjecttypesStage"
				}
				targetIdent := abstractaixmtimeslicetype.FeatureLifetime.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.FeatureLifetime = %s", abstractaixmtimeslicetypeIdent, targetIdent))
			}
		}
	}
	if stage.AixmabstractgmlobjecttypesStage != nil {
		for _, abstractextensiontype := range __gong__sortStageSetInstances(stage.AixmabstractgmlobjecttypesStage.AbstractExtensionTypes, stage.AixmabstractgmlobjecttypesStage.AbstractExtensionType_stagedOrder) {
			if lastStageDecl != "AixmabstractgmlobjecttypesStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "AixmabstractgmlobjecttypesStage"
			}
			abstractextensiontypeIdent := abstractextensiontype.GongGetIdentifier(stage.AixmabstractgmlobjecttypesStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmabstractgmlobjecttypes.AbstractExtensionType{Name: %s}).Stage(stage.AixmabstractgmlobjecttypesStage)", abstractextensiontypeIdent, __gong__toRawStringLiteral(abstractextensiontype.Name)))
			if lastStageVal != "AixmabstractgmlobjecttypesStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "AixmabstractgmlobjecttypesStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", abstractextensiontypeIdent, __gong__toRawStringLiteral(abstractextensiontype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", abstractextensiontypeIdent, __gong__toRawStringLiteral(abstractextensiontype.Id)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", abstractextensiontypeIdent, __gong__toRawStringLiteral(abstractextensiontype.Description)))
			if abstractextensiontype.Identifier != nil {
				if lastStagePtr != "AixmabstractgmlobjecttypesStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "AixmabstractgmlobjecttypesStage"
				}
				targetIdent := abstractextensiontype.Identifier.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", abstractextensiontypeIdent, targetIdent))
			}
			for _, elem := range abstractextensiontype.NameXSD {
				if lastStagePtr != "AixmabstractgmlobjecttypesStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "AixmabstractgmlobjecttypesStage"
				}
				targetIdent := elem.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.NameXSD = append(%s.NameXSD, %s)", abstractextensiontypeIdent, abstractextensiontypeIdent, targetIdent))
			}
		}
	}
	if stage.AixmabstractgmlobjecttypesStage != nil {
		for _, featuremetadatapropertytype := range __gong__sortStageSetInstances(stage.AixmabstractgmlobjecttypesStage.FeatureMetadataPropertyTypes, stage.AixmabstractgmlobjecttypesStage.FeatureMetadataPropertyType_stagedOrder) {
			if lastStageDecl != "AixmabstractgmlobjecttypesStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "AixmabstractgmlobjecttypesStage"
			}
			featuremetadatapropertytypeIdent := featuremetadatapropertytype.GongGetIdentifier(stage.AixmabstractgmlobjecttypesStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmabstractgmlobjecttypes.FeatureMetadataPropertyType{Name: %s}).Stage(stage.AixmabstractgmlobjecttypesStage)", featuremetadatapropertytypeIdent, __gong__toRawStringLiteral(featuremetadatapropertytype.Name)))
			if lastStageVal != "AixmabstractgmlobjecttypesStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "AixmabstractgmlobjecttypesStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", featuremetadatapropertytypeIdent, __gong__toRawStringLiteral(featuremetadatapropertytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Owns = %t", featuremetadatapropertytypeIdent, featuremetadatapropertytype.Owns))
		}
	}
	if stage.AixmabstractgmlobjecttypesStage != nil {
		for _, featuretimeslicemetadatapropertytype := range __gong__sortStageSetInstances(stage.AixmabstractgmlobjecttypesStage.FeatureTimeSliceMetadataPropertyTypes, stage.AixmabstractgmlobjecttypesStage.FeatureTimeSliceMetadataPropertyType_stagedOrder) {
			if lastStageDecl != "AixmabstractgmlobjecttypesStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "AixmabstractgmlobjecttypesStage"
			}
			featuretimeslicemetadatapropertytypeIdent := featuretimeslicemetadatapropertytype.GongGetIdentifier(stage.AixmabstractgmlobjecttypesStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmabstractgmlobjecttypes.FeatureTimeSliceMetadataPropertyType{Name: %s}).Stage(stage.AixmabstractgmlobjecttypesStage)", featuretimeslicemetadatapropertytypeIdent, __gong__toRawStringLiteral(featuretimeslicemetadatapropertytype.Name)))
			if lastStageVal != "AixmabstractgmlobjecttypesStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "AixmabstractgmlobjecttypesStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", featuretimeslicemetadatapropertytypeIdent, __gong__toRawStringLiteral(featuretimeslicemetadatapropertytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Owns = %t", featuretimeslicemetadatapropertytypeIdent, featuretimeslicemetadatapropertytype.Owns))
		}
	}
	if stage.AixmabstractgmlobjecttypesStage != nil {
		for _, messagemetadatapropertytype := range __gong__sortStageSetInstances(stage.AixmabstractgmlobjecttypesStage.MessageMetadataPropertyTypes, stage.AixmabstractgmlobjecttypesStage.MessageMetadataPropertyType_stagedOrder) {
			if lastStageDecl != "AixmabstractgmlobjecttypesStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "AixmabstractgmlobjecttypesStage"
			}
			messagemetadatapropertytypeIdent := messagemetadatapropertytype.GongGetIdentifier(stage.AixmabstractgmlobjecttypesStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmabstractgmlobjecttypes.MessageMetadataPropertyType{Name: %s}).Stage(stage.AixmabstractgmlobjecttypesStage)", messagemetadatapropertytypeIdent, __gong__toRawStringLiteral(messagemetadatapropertytype.Name)))
			if lastStageVal != "AixmabstractgmlobjecttypesStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "AixmabstractgmlobjecttypesStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", messagemetadatapropertytypeIdent, __gong__toRawStringLiteral(messagemetadatapropertytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Owns = %t", messagemetadatapropertytypeIdent, messagemetadatapropertytype.Owns))
		}
	}
	if stage.AixmdatatypesStage != nil {
		for _, codeaircraftcategorytype := range __gong__sortStageSetInstances(stage.AixmdatatypesStage.CodeAircraftCategoryTypes, stage.AixmdatatypesStage.CodeAircraftCategoryType_stagedOrder) {
			if lastStageDecl != "AixmdatatypesStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "AixmdatatypesStage"
			}
			codeaircraftcategorytypeIdent := codeaircraftcategorytype.GongGetIdentifier(stage.AixmdatatypesStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmdatatypes.CodeAircraftCategoryType{Name: %s}).Stage(stage.AixmdatatypesStage)", codeaircraftcategorytypeIdent, __gong__toRawStringLiteral(codeaircraftcategorytype.Name)))
			if lastStageVal != "AixmdatatypesStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "AixmdatatypesStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", codeaircraftcategorytypeIdent, __gong__toRawStringLiteral(codeaircraftcategorytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", codeaircraftcategorytypeIdent, __gong__toRawStringLiteral(codeaircraftcategorytype.NilReason)))
			values.WriteString(fmt.Sprintf("\n\t%s.EnclosedText = %s", codeaircraftcategorytypeIdent, __gong__toRawStringLiteral(codeaircraftcategorytype.EnclosedText)))
		}
	}
	if stage.AixmdatatypesStage != nil {
		for _, codeaircraftenginenumbertype := range __gong__sortStageSetInstances(stage.AixmdatatypesStage.CodeAircraftEngineNumberTypes, stage.AixmdatatypesStage.CodeAircraftEngineNumberType_stagedOrder) {
			if lastStageDecl != "AixmdatatypesStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "AixmdatatypesStage"
			}
			codeaircraftenginenumbertypeIdent := codeaircraftenginenumbertype.GongGetIdentifier(stage.AixmdatatypesStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmdatatypes.CodeAircraftEngineNumberType{Name: %s}).Stage(stage.AixmdatatypesStage)", codeaircraftenginenumbertypeIdent, __gong__toRawStringLiteral(codeaircraftenginenumbertype.Name)))
			if lastStageVal != "AixmdatatypesStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "AixmdatatypesStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", codeaircraftenginenumbertypeIdent, __gong__toRawStringLiteral(codeaircraftenginenumbertype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", codeaircraftenginenumbertypeIdent, __gong__toRawStringLiteral(codeaircraftenginenumbertype.NilReason)))
			values.WriteString(fmt.Sprintf("\n\t%s.EnclosedText = %s", codeaircraftenginenumbertypeIdent, __gong__toRawStringLiteral(codeaircraftenginenumbertype.EnclosedText)))
		}
	}
	if stage.AixmdatatypesStage != nil {
		for _, codeaircraftenginetype := range __gong__sortStageSetInstances(stage.AixmdatatypesStage.CodeAircraftEngineTypes, stage.AixmdatatypesStage.CodeAircraftEngineType_stagedOrder) {
			if lastStageDecl != "AixmdatatypesStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "AixmdatatypesStage"
			}
			codeaircraftenginetypeIdent := codeaircraftenginetype.GongGetIdentifier(stage.AixmdatatypesStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmdatatypes.CodeAircraftEngineType{Name: %s}).Stage(stage.AixmdatatypesStage)", codeaircraftenginetypeIdent, __gong__toRawStringLiteral(codeaircraftenginetype.Name)))
			if lastStageVal != "AixmdatatypesStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "AixmdatatypesStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", codeaircraftenginetypeIdent, __gong__toRawStringLiteral(codeaircraftenginetype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", codeaircraftenginetypeIdent, __gong__toRawStringLiteral(codeaircraftenginetype.NilReason)))
			values.WriteString(fmt.Sprintf("\n\t%s.EnclosedText = %s", codeaircraftenginetypeIdent, __gong__toRawStringLiteral(codeaircraftenginetype.EnclosedText)))
		}
	}
	if stage.AixmdatatypesStage != nil {
		for _, codeaircrafticaotype := range __gong__sortStageSetInstances(stage.AixmdatatypesStage.CodeAircraftICAOTypes, stage.AixmdatatypesStage.CodeAircraftICAOType_stagedOrder) {
			if lastStageDecl != "AixmdatatypesStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "AixmdatatypesStage"
			}
			codeaircrafticaotypeIdent := codeaircrafticaotype.GongGetIdentifier(stage.AixmdatatypesStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmdatatypes.CodeAircraftICAOType{Name: %s}).Stage(stage.AixmdatatypesStage)", codeaircrafticaotypeIdent, __gong__toRawStringLiteral(codeaircrafticaotype.Name)))
			if lastStageVal != "AixmdatatypesStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "AixmdatatypesStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", codeaircrafticaotypeIdent, __gong__toRawStringLiteral(codeaircrafticaotype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", codeaircrafticaotypeIdent, __gong__toRawStringLiteral(codeaircrafticaotype.NilReason)))
			values.WriteString(fmt.Sprintf("\n\t%s.EnclosedText = %s", codeaircrafticaotypeIdent, __gong__toRawStringLiteral(codeaircrafticaotype.EnclosedText)))
		}
	}
	if stage.AixmdatatypesStage != nil {
		for _, codeaircrafttype := range __gong__sortStageSetInstances(stage.AixmdatatypesStage.CodeAircraftTypes, stage.AixmdatatypesStage.CodeAircraftType_stagedOrder) {
			if lastStageDecl != "AixmdatatypesStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "AixmdatatypesStage"
			}
			codeaircrafttypeIdent := codeaircrafttype.GongGetIdentifier(stage.AixmdatatypesStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmdatatypes.CodeAircraftType{Name: %s}).Stage(stage.AixmdatatypesStage)", codeaircrafttypeIdent, __gong__toRawStringLiteral(codeaircrafttype.Name)))
			if lastStageVal != "AixmdatatypesStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "AixmdatatypesStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", codeaircrafttypeIdent, __gong__toRawStringLiteral(codeaircrafttype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", codeaircrafttypeIdent, __gong__toRawStringLiteral(codeaircrafttype.NilReason)))
			values.WriteString(fmt.Sprintf("\n\t%s.EnclosedText = %s", codeaircrafttypeIdent, __gong__toRawStringLiteral(codeaircrafttype.EnclosedText)))
		}
	}
	if stage.AixmdatatypesStage != nil {
		for _, codeaircraftwingspanclasstype := range __gong__sortStageSetInstances(stage.AixmdatatypesStage.CodeAircraftWingspanClassTypes, stage.AixmdatatypesStage.CodeAircraftWingspanClassType_stagedOrder) {
			if lastStageDecl != "AixmdatatypesStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "AixmdatatypesStage"
			}
			codeaircraftwingspanclasstypeIdent := codeaircraftwingspanclasstype.GongGetIdentifier(stage.AixmdatatypesStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmdatatypes.CodeAircraftWingspanClassType{Name: %s}).Stage(stage.AixmdatatypesStage)", codeaircraftwingspanclasstypeIdent, __gong__toRawStringLiteral(codeaircraftwingspanclasstype.Name)))
			if lastStageVal != "AixmdatatypesStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "AixmdatatypesStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", codeaircraftwingspanclasstypeIdent, __gong__toRawStringLiteral(codeaircraftwingspanclasstype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", codeaircraftwingspanclasstypeIdent, __gong__toRawStringLiteral(codeaircraftwingspanclasstype.NilReason)))
			values.WriteString(fmt.Sprintf("\n\t%s.EnclosedText = %s", codeaircraftwingspanclasstypeIdent, __gong__toRawStringLiteral(codeaircraftwingspanclasstype.EnclosedText)))
		}
	}
	if stage.AixmdatatypesStage != nil {
		for _, codeairspaceactivitytype := range __gong__sortStageSetInstances(stage.AixmdatatypesStage.CodeAirspaceActivityTypes, stage.AixmdatatypesStage.CodeAirspaceActivityType_stagedOrder) {
			if lastStageDecl != "AixmdatatypesStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "AixmdatatypesStage"
			}
			codeairspaceactivitytypeIdent := codeairspaceactivitytype.GongGetIdentifier(stage.AixmdatatypesStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmdatatypes.CodeAirspaceActivityType{Name: %s}).Stage(stage.AixmdatatypesStage)", codeairspaceactivitytypeIdent, __gong__toRawStringLiteral(codeairspaceactivitytype.Name)))
			if lastStageVal != "AixmdatatypesStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "AixmdatatypesStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", codeairspaceactivitytypeIdent, __gong__toRawStringLiteral(codeairspaceactivitytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", codeairspaceactivitytypeIdent, __gong__toRawStringLiteral(codeairspaceactivitytype.NilReason)))
			values.WriteString(fmt.Sprintf("\n\t%s.EnclosedText = %s", codeairspaceactivitytypeIdent, __gong__toRawStringLiteral(codeairspaceactivitytype.EnclosedText)))
		}
	}
	if stage.AixmdatatypesStage != nil {
		for _, codeairspaceaggregationtype := range __gong__sortStageSetInstances(stage.AixmdatatypesStage.CodeAirspaceAggregationTypes, stage.AixmdatatypesStage.CodeAirspaceAggregationType_stagedOrder) {
			if lastStageDecl != "AixmdatatypesStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "AixmdatatypesStage"
			}
			codeairspaceaggregationtypeIdent := codeairspaceaggregationtype.GongGetIdentifier(stage.AixmdatatypesStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmdatatypes.CodeAirspaceAggregationType{Name: %s}).Stage(stage.AixmdatatypesStage)", codeairspaceaggregationtypeIdent, __gong__toRawStringLiteral(codeairspaceaggregationtype.Name)))
			if lastStageVal != "AixmdatatypesStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "AixmdatatypesStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", codeairspaceaggregationtypeIdent, __gong__toRawStringLiteral(codeairspaceaggregationtype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", codeairspaceaggregationtypeIdent, __gong__toRawStringLiteral(codeairspaceaggregationtype.NilReason)))
			values.WriteString(fmt.Sprintf("\n\t%s.EnclosedText = %s", codeairspaceaggregationtypeIdent, __gong__toRawStringLiteral(codeairspaceaggregationtype.EnclosedText)))
		}
	}
	if stage.AixmdatatypesStage != nil {
		for _, codeairspaceclassificationtype := range __gong__sortStageSetInstances(stage.AixmdatatypesStage.CodeAirspaceClassificationTypes, stage.AixmdatatypesStage.CodeAirspaceClassificationType_stagedOrder) {
			if lastStageDecl != "AixmdatatypesStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "AixmdatatypesStage"
			}
			codeairspaceclassificationtypeIdent := codeairspaceclassificationtype.GongGetIdentifier(stage.AixmdatatypesStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmdatatypes.CodeAirspaceClassificationType{Name: %s}).Stage(stage.AixmdatatypesStage)", codeairspaceclassificationtypeIdent, __gong__toRawStringLiteral(codeairspaceclassificationtype.Name)))
			if lastStageVal != "AixmdatatypesStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "AixmdatatypesStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", codeairspaceclassificationtypeIdent, __gong__toRawStringLiteral(codeairspaceclassificationtype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", codeairspaceclassificationtypeIdent, __gong__toRawStringLiteral(codeairspaceclassificationtype.NilReason)))
			values.WriteString(fmt.Sprintf("\n\t%s.EnclosedText = %s", codeairspaceclassificationtypeIdent, __gong__toRawStringLiteral(codeairspaceclassificationtype.EnclosedText)))
		}
	}
	if stage.AixmdatatypesStage != nil {
		for _, codeairspacedependencytype := range __gong__sortStageSetInstances(stage.AixmdatatypesStage.CodeAirspaceDependencyTypes, stage.AixmdatatypesStage.CodeAirspaceDependencyType_stagedOrder) {
			if lastStageDecl != "AixmdatatypesStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "AixmdatatypesStage"
			}
			codeairspacedependencytypeIdent := codeairspacedependencytype.GongGetIdentifier(stage.AixmdatatypesStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmdatatypes.CodeAirspaceDependencyType{Name: %s}).Stage(stage.AixmdatatypesStage)", codeairspacedependencytypeIdent, __gong__toRawStringLiteral(codeairspacedependencytype.Name)))
			if lastStageVal != "AixmdatatypesStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "AixmdatatypesStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", codeairspacedependencytypeIdent, __gong__toRawStringLiteral(codeairspacedependencytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", codeairspacedependencytypeIdent, __gong__toRawStringLiteral(codeairspacedependencytype.NilReason)))
			values.WriteString(fmt.Sprintf("\n\t%s.EnclosedText = %s", codeairspacedependencytypeIdent, __gong__toRawStringLiteral(codeairspacedependencytype.EnclosedText)))
		}
	}
	if stage.AixmdatatypesStage != nil {
		for _, codeairspacedesignatortype := range __gong__sortStageSetInstances(stage.AixmdatatypesStage.CodeAirspaceDesignatorTypes, stage.AixmdatatypesStage.CodeAirspaceDesignatorType_stagedOrder) {
			if lastStageDecl != "AixmdatatypesStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "AixmdatatypesStage"
			}
			codeairspacedesignatortypeIdent := codeairspacedesignatortype.GongGetIdentifier(stage.AixmdatatypesStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmdatatypes.CodeAirspaceDesignatorType{Name: %s}).Stage(stage.AixmdatatypesStage)", codeairspacedesignatortypeIdent, __gong__toRawStringLiteral(codeairspacedesignatortype.Name)))
			if lastStageVal != "AixmdatatypesStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "AixmdatatypesStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", codeairspacedesignatortypeIdent, __gong__toRawStringLiteral(codeairspacedesignatortype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", codeairspacedesignatortypeIdent, __gong__toRawStringLiteral(codeairspacedesignatortype.NilReason)))
			values.WriteString(fmt.Sprintf("\n\t%s.EnclosedText = %s", codeairspacedesignatortypeIdent, __gong__toRawStringLiteral(codeairspacedesignatortype.EnclosedText)))
		}
	}
	if stage.AixmdatatypesStage != nil {
		for _, codeairspacetype := range __gong__sortStageSetInstances(stage.AixmdatatypesStage.CodeAirspaceTypes, stage.AixmdatatypesStage.CodeAirspaceType_stagedOrder) {
			if lastStageDecl != "AixmdatatypesStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "AixmdatatypesStage"
			}
			codeairspacetypeIdent := codeairspacetype.GongGetIdentifier(stage.AixmdatatypesStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmdatatypes.CodeAirspaceType{Name: %s}).Stage(stage.AixmdatatypesStage)", codeairspacetypeIdent, __gong__toRawStringLiteral(codeairspacetype.Name)))
			if lastStageVal != "AixmdatatypesStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "AixmdatatypesStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", codeairspacetypeIdent, __gong__toRawStringLiteral(codeairspacetype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", codeairspacetypeIdent, __gong__toRawStringLiteral(codeairspacetype.NilReason)))
			values.WriteString(fmt.Sprintf("\n\t%s.EnclosedText = %s", codeairspacetypeIdent, __gong__toRawStringLiteral(codeairspacetype.EnclosedText)))
		}
	}
	if stage.AixmdatatypesStage != nil {
		for _, codealtitudeusetype := range __gong__sortStageSetInstances(stage.AixmdatatypesStage.CodeAltitudeUseTypes, stage.AixmdatatypesStage.CodeAltitudeUseType_stagedOrder) {
			if lastStageDecl != "AixmdatatypesStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "AixmdatatypesStage"
			}
			codealtitudeusetypeIdent := codealtitudeusetype.GongGetIdentifier(stage.AixmdatatypesStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmdatatypes.CodeAltitudeUseType{Name: %s}).Stage(stage.AixmdatatypesStage)", codealtitudeusetypeIdent, __gong__toRawStringLiteral(codealtitudeusetype.Name)))
			if lastStageVal != "AixmdatatypesStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "AixmdatatypesStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", codealtitudeusetypeIdent, __gong__toRawStringLiteral(codealtitudeusetype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", codealtitudeusetypeIdent, __gong__toRawStringLiteral(codealtitudeusetype.NilReason)))
			values.WriteString(fmt.Sprintf("\n\t%s.EnclosedText = %s", codealtitudeusetypeIdent, __gong__toRawStringLiteral(codealtitudeusetype.EnclosedText)))
		}
	}
	if stage.AixmdatatypesStage != nil {
		for _, codeauthoritytype := range __gong__sortStageSetInstances(stage.AixmdatatypesStage.CodeAuthorityTypes, stage.AixmdatatypesStage.CodeAuthorityType_stagedOrder) {
			if lastStageDecl != "AixmdatatypesStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "AixmdatatypesStage"
			}
			codeauthoritytypeIdent := codeauthoritytype.GongGetIdentifier(stage.AixmdatatypesStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmdatatypes.CodeAuthorityType{Name: %s}).Stage(stage.AixmdatatypesStage)", codeauthoritytypeIdent, __gong__toRawStringLiteral(codeauthoritytype.Name)))
			if lastStageVal != "AixmdatatypesStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "AixmdatatypesStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", codeauthoritytypeIdent, __gong__toRawStringLiteral(codeauthoritytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", codeauthoritytypeIdent, __gong__toRawStringLiteral(codeauthoritytype.NilReason)))
			values.WriteString(fmt.Sprintf("\n\t%s.EnclosedText = %s", codeauthoritytypeIdent, __gong__toRawStringLiteral(codeauthoritytype.EnclosedText)))
		}
	}
	if stage.AixmdatatypesStage != nil {
		for _, codecommunicationmodetype := range __gong__sortStageSetInstances(stage.AixmdatatypesStage.CodeCommunicationModeTypes, stage.AixmdatatypesStage.CodeCommunicationModeType_stagedOrder) {
			if lastStageDecl != "AixmdatatypesStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "AixmdatatypesStage"
			}
			codecommunicationmodetypeIdent := codecommunicationmodetype.GongGetIdentifier(stage.AixmdatatypesStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmdatatypes.CodeCommunicationModeType{Name: %s}).Stage(stage.AixmdatatypesStage)", codecommunicationmodetypeIdent, __gong__toRawStringLiteral(codecommunicationmodetype.Name)))
			if lastStageVal != "AixmdatatypesStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "AixmdatatypesStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", codecommunicationmodetypeIdent, __gong__toRawStringLiteral(codecommunicationmodetype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", codecommunicationmodetypeIdent, __gong__toRawStringLiteral(codecommunicationmodetype.NilReason)))
			values.WriteString(fmt.Sprintf("\n\t%s.EnclosedText = %s", codecommunicationmodetypeIdent, __gong__toRawStringLiteral(codecommunicationmodetype.EnclosedText)))
		}
	}
	if stage.AixmdatatypesStage != nil {
		for _, codedaytype := range __gong__sortStageSetInstances(stage.AixmdatatypesStage.CodeDayTypes, stage.AixmdatatypesStage.CodeDayType_stagedOrder) {
			if lastStageDecl != "AixmdatatypesStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "AixmdatatypesStage"
			}
			codedaytypeIdent := codedaytype.GongGetIdentifier(stage.AixmdatatypesStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmdatatypes.CodeDayType{Name: %s}).Stage(stage.AixmdatatypesStage)", codedaytypeIdent, __gong__toRawStringLiteral(codedaytype.Name)))
			if lastStageVal != "AixmdatatypesStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "AixmdatatypesStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", codedaytypeIdent, __gong__toRawStringLiteral(codedaytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", codedaytypeIdent, __gong__toRawStringLiteral(codedaytype.NilReason)))
			values.WriteString(fmt.Sprintf("\n\t%s.EnclosedText = %s", codedaytypeIdent, __gong__toRawStringLiteral(codedaytype.EnclosedText)))
		}
	}
	if stage.AixmdatatypesStage != nil {
		for _, codeequipmentanticollisiontype := range __gong__sortStageSetInstances(stage.AixmdatatypesStage.CodeEquipmentAntiCollisionTypes, stage.AixmdatatypesStage.CodeEquipmentAntiCollisionType_stagedOrder) {
			if lastStageDecl != "AixmdatatypesStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "AixmdatatypesStage"
			}
			codeequipmentanticollisiontypeIdent := codeequipmentanticollisiontype.GongGetIdentifier(stage.AixmdatatypesStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmdatatypes.CodeEquipmentAntiCollisionType{Name: %s}).Stage(stage.AixmdatatypesStage)", codeequipmentanticollisiontypeIdent, __gong__toRawStringLiteral(codeequipmentanticollisiontype.Name)))
			if lastStageVal != "AixmdatatypesStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "AixmdatatypesStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", codeequipmentanticollisiontypeIdent, __gong__toRawStringLiteral(codeequipmentanticollisiontype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", codeequipmentanticollisiontypeIdent, __gong__toRawStringLiteral(codeequipmentanticollisiontype.NilReason)))
			values.WriteString(fmt.Sprintf("\n\t%s.EnclosedText = %s", codeequipmentanticollisiontypeIdent, __gong__toRawStringLiteral(codeequipmentanticollisiontype.EnclosedText)))
		}
	}
	if stage.AixmdatatypesStage != nil {
		for _, codegeobordertype := range __gong__sortStageSetInstances(stage.AixmdatatypesStage.CodeGeoBorderTypes, stage.AixmdatatypesStage.CodeGeoBorderType_stagedOrder) {
			if lastStageDecl != "AixmdatatypesStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "AixmdatatypesStage"
			}
			codegeobordertypeIdent := codegeobordertype.GongGetIdentifier(stage.AixmdatatypesStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmdatatypes.CodeGeoBorderType{Name: %s}).Stage(stage.AixmdatatypesStage)", codegeobordertypeIdent, __gong__toRawStringLiteral(codegeobordertype.Name)))
			if lastStageVal != "AixmdatatypesStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "AixmdatatypesStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", codegeobordertypeIdent, __gong__toRawStringLiteral(codegeobordertype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", codegeobordertypeIdent, __gong__toRawStringLiteral(codegeobordertype.NilReason)))
			values.WriteString(fmt.Sprintf("\n\t%s.EnclosedText = %s", codegeobordertypeIdent, __gong__toRawStringLiteral(codegeobordertype.EnclosedText)))
		}
	}
	if stage.AixmdatatypesStage != nil {
		for _, codemilitaryoperationstype := range __gong__sortStageSetInstances(stage.AixmdatatypesStage.CodeMilitaryOperationsTypes, stage.AixmdatatypesStage.CodeMilitaryOperationsType_stagedOrder) {
			if lastStageDecl != "AixmdatatypesStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "AixmdatatypesStage"
			}
			codemilitaryoperationstypeIdent := codemilitaryoperationstype.GongGetIdentifier(stage.AixmdatatypesStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmdatatypes.CodeMilitaryOperationsType{Name: %s}).Stage(stage.AixmdatatypesStage)", codemilitaryoperationstypeIdent, __gong__toRawStringLiteral(codemilitaryoperationstype.Name)))
			if lastStageVal != "AixmdatatypesStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "AixmdatatypesStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", codemilitaryoperationstypeIdent, __gong__toRawStringLiteral(codemilitaryoperationstype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", codemilitaryoperationstypeIdent, __gong__toRawStringLiteral(codemilitaryoperationstype.NilReason)))
			values.WriteString(fmt.Sprintf("\n\t%s.EnclosedText = %s", codemilitaryoperationstypeIdent, __gong__toRawStringLiteral(codemilitaryoperationstype.EnclosedText)))
		}
	}
	if stage.AixmdatatypesStage != nil {
		for _, codenavigationequipmenttype := range __gong__sortStageSetInstances(stage.AixmdatatypesStage.CodeNavigationEquipmentTypes, stage.AixmdatatypesStage.CodeNavigationEquipmentType_stagedOrder) {
			if lastStageDecl != "AixmdatatypesStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "AixmdatatypesStage"
			}
			codenavigationequipmenttypeIdent := codenavigationequipmenttype.GongGetIdentifier(stage.AixmdatatypesStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmdatatypes.CodeNavigationEquipmentType{Name: %s}).Stage(stage.AixmdatatypesStage)", codenavigationequipmenttypeIdent, __gong__toRawStringLiteral(codenavigationequipmenttype.Name)))
			if lastStageVal != "AixmdatatypesStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "AixmdatatypesStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", codenavigationequipmenttypeIdent, __gong__toRawStringLiteral(codenavigationequipmenttype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", codenavigationequipmenttypeIdent, __gong__toRawStringLiteral(codenavigationequipmenttype.NilReason)))
			values.WriteString(fmt.Sprintf("\n\t%s.EnclosedText = %s", codenavigationequipmenttypeIdent, __gong__toRawStringLiteral(codenavigationequipmenttype.EnclosedText)))
		}
	}
	if stage.AixmdatatypesStage != nil {
		for _, codenavigationspecificationtype := range __gong__sortStageSetInstances(stage.AixmdatatypesStage.CodeNavigationSpecificationTypes, stage.AixmdatatypesStage.CodeNavigationSpecificationType_stagedOrder) {
			if lastStageDecl != "AixmdatatypesStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "AixmdatatypesStage"
			}
			codenavigationspecificationtypeIdent := codenavigationspecificationtype.GongGetIdentifier(stage.AixmdatatypesStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmdatatypes.CodeNavigationSpecificationType{Name: %s}).Stage(stage.AixmdatatypesStage)", codenavigationspecificationtypeIdent, __gong__toRawStringLiteral(codenavigationspecificationtype.Name)))
			if lastStageVal != "AixmdatatypesStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "AixmdatatypesStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", codenavigationspecificationtypeIdent, __gong__toRawStringLiteral(codenavigationspecificationtype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", codenavigationspecificationtypeIdent, __gong__toRawStringLiteral(codenavigationspecificationtype.NilReason)))
			values.WriteString(fmt.Sprintf("\n\t%s.EnclosedText = %s", codenavigationspecificationtypeIdent, __gong__toRawStringLiteral(codenavigationspecificationtype.EnclosedText)))
		}
	}
	if stage.AixmdatatypesStage != nil {
		for _, codenotepurposetype := range __gong__sortStageSetInstances(stage.AixmdatatypesStage.CodeNotePurposeTypes, stage.AixmdatatypesStage.CodeNotePurposeType_stagedOrder) {
			if lastStageDecl != "AixmdatatypesStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "AixmdatatypesStage"
			}
			codenotepurposetypeIdent := codenotepurposetype.GongGetIdentifier(stage.AixmdatatypesStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmdatatypes.CodeNotePurposeType{Name: %s}).Stage(stage.AixmdatatypesStage)", codenotepurposetypeIdent, __gong__toRawStringLiteral(codenotepurposetype.Name)))
			if lastStageVal != "AixmdatatypesStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "AixmdatatypesStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", codenotepurposetypeIdent, __gong__toRawStringLiteral(codenotepurposetype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", codenotepurposetypeIdent, __gong__toRawStringLiteral(codenotepurposetype.NilReason)))
			values.WriteString(fmt.Sprintf("\n\t%s.EnclosedText = %s", codenotepurposetypeIdent, __gong__toRawStringLiteral(codenotepurposetype.EnclosedText)))
		}
	}
	if stage.AixmdatatypesStage != nil {
		for _, codervsmtype := range __gong__sortStageSetInstances(stage.AixmdatatypesStage.CodeRVSMTypes, stage.AixmdatatypesStage.CodeRVSMType_stagedOrder) {
			if lastStageDecl != "AixmdatatypesStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "AixmdatatypesStage"
			}
			codervsmtypeIdent := codervsmtype.GongGetIdentifier(stage.AixmdatatypesStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmdatatypes.CodeRVSMType{Name: %s}).Stage(stage.AixmdatatypesStage)", codervsmtypeIdent, __gong__toRawStringLiteral(codervsmtype.Name)))
			if lastStageVal != "AixmdatatypesStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "AixmdatatypesStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", codervsmtypeIdent, __gong__toRawStringLiteral(codervsmtype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", codervsmtypeIdent, __gong__toRawStringLiteral(codervsmtype.NilReason)))
			values.WriteString(fmt.Sprintf("\n\t%s.EnclosedText = %s", codervsmtypeIdent, __gong__toRawStringLiteral(codervsmtype.EnclosedText)))
		}
	}
	if stage.AixmdatatypesStage != nil {
		for _, codestatusairspacetype := range __gong__sortStageSetInstances(stage.AixmdatatypesStage.CodeStatusAirspaceTypes, stage.AixmdatatypesStage.CodeStatusAirspaceType_stagedOrder) {
			if lastStageDecl != "AixmdatatypesStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "AixmdatatypesStage"
			}
			codestatusairspacetypeIdent := codestatusairspacetype.GongGetIdentifier(stage.AixmdatatypesStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmdatatypes.CodeStatusAirspaceType{Name: %s}).Stage(stage.AixmdatatypesStage)", codestatusairspacetypeIdent, __gong__toRawStringLiteral(codestatusairspacetype.Name)))
			if lastStageVal != "AixmdatatypesStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "AixmdatatypesStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", codestatusairspacetypeIdent, __gong__toRawStringLiteral(codestatusairspacetype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", codestatusairspacetypeIdent, __gong__toRawStringLiteral(codestatusairspacetype.NilReason)))
			values.WriteString(fmt.Sprintf("\n\t%s.EnclosedText = %s", codestatusairspacetypeIdent, __gong__toRawStringLiteral(codestatusairspacetype.EnclosedText)))
		}
	}
	if stage.AixmdatatypesStage != nil {
		for _, codetimeeventcombinationtype := range __gong__sortStageSetInstances(stage.AixmdatatypesStage.CodeTimeEventCombinationTypes, stage.AixmdatatypesStage.CodeTimeEventCombinationType_stagedOrder) {
			if lastStageDecl != "AixmdatatypesStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "AixmdatatypesStage"
			}
			codetimeeventcombinationtypeIdent := codetimeeventcombinationtype.GongGetIdentifier(stage.AixmdatatypesStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmdatatypes.CodeTimeEventCombinationType{Name: %s}).Stage(stage.AixmdatatypesStage)", codetimeeventcombinationtypeIdent, __gong__toRawStringLiteral(codetimeeventcombinationtype.Name)))
			if lastStageVal != "AixmdatatypesStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "AixmdatatypesStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", codetimeeventcombinationtypeIdent, __gong__toRawStringLiteral(codetimeeventcombinationtype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", codetimeeventcombinationtypeIdent, __gong__toRawStringLiteral(codetimeeventcombinationtype.NilReason)))
			values.WriteString(fmt.Sprintf("\n\t%s.EnclosedText = %s", codetimeeventcombinationtypeIdent, __gong__toRawStringLiteral(codetimeeventcombinationtype.EnclosedText)))
		}
	}
	if stage.AixmdatatypesStage != nil {
		for _, codetimeeventtype := range __gong__sortStageSetInstances(stage.AixmdatatypesStage.CodeTimeEventTypes, stage.AixmdatatypesStage.CodeTimeEventType_stagedOrder) {
			if lastStageDecl != "AixmdatatypesStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "AixmdatatypesStage"
			}
			codetimeeventtypeIdent := codetimeeventtype.GongGetIdentifier(stage.AixmdatatypesStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmdatatypes.CodeTimeEventType{Name: %s}).Stage(stage.AixmdatatypesStage)", codetimeeventtypeIdent, __gong__toRawStringLiteral(codetimeeventtype.Name)))
			if lastStageVal != "AixmdatatypesStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "AixmdatatypesStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", codetimeeventtypeIdent, __gong__toRawStringLiteral(codetimeeventtype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", codetimeeventtypeIdent, __gong__toRawStringLiteral(codetimeeventtype.NilReason)))
			values.WriteString(fmt.Sprintf("\n\t%s.EnclosedText = %s", codetimeeventtypeIdent, __gong__toRawStringLiteral(codetimeeventtype.EnclosedText)))
		}
	}
	if stage.AixmdatatypesStage != nil {
		for _, codetimereferencetype := range __gong__sortStageSetInstances(stage.AixmdatatypesStage.CodeTimeReferenceTypes, stage.AixmdatatypesStage.CodeTimeReferenceType_stagedOrder) {
			if lastStageDecl != "AixmdatatypesStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "AixmdatatypesStage"
			}
			codetimereferencetypeIdent := codetimereferencetype.GongGetIdentifier(stage.AixmdatatypesStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmdatatypes.CodeTimeReferenceType{Name: %s}).Stage(stage.AixmdatatypesStage)", codetimereferencetypeIdent, __gong__toRawStringLiteral(codetimereferencetype.Name)))
			if lastStageVal != "AixmdatatypesStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "AixmdatatypesStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", codetimereferencetypeIdent, __gong__toRawStringLiteral(codetimereferencetype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", codetimereferencetypeIdent, __gong__toRawStringLiteral(codetimereferencetype.NilReason)))
			values.WriteString(fmt.Sprintf("\n\t%s.EnclosedText = %s", codetimereferencetypeIdent, __gong__toRawStringLiteral(codetimereferencetype.EnclosedText)))
		}
	}
	if stage.AixmdatatypesStage != nil {
		for _, codetranspondertype := range __gong__sortStageSetInstances(stage.AixmdatatypesStage.CodeTransponderTypes, stage.AixmdatatypesStage.CodeTransponderType_stagedOrder) {
			if lastStageDecl != "AixmdatatypesStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "AixmdatatypesStage"
			}
			codetranspondertypeIdent := codetranspondertype.GongGetIdentifier(stage.AixmdatatypesStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmdatatypes.CodeTransponderType{Name: %s}).Stage(stage.AixmdatatypesStage)", codetranspondertypeIdent, __gong__toRawStringLiteral(codetranspondertype.Name)))
			if lastStageVal != "AixmdatatypesStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "AixmdatatypesStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", codetranspondertypeIdent, __gong__toRawStringLiteral(codetranspondertype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", codetranspondertypeIdent, __gong__toRawStringLiteral(codetranspondertype.NilReason)))
			values.WriteString(fmt.Sprintf("\n\t%s.EnclosedText = %s", codetranspondertypeIdent, __gong__toRawStringLiteral(codetranspondertype.EnclosedText)))
		}
	}
	if stage.AixmdatatypesStage != nil {
		for _, codevalueinterpretationtype := range __gong__sortStageSetInstances(stage.AixmdatatypesStage.CodeValueInterpretationTypes, stage.AixmdatatypesStage.CodeValueInterpretationType_stagedOrder) {
			if lastStageDecl != "AixmdatatypesStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "AixmdatatypesStage"
			}
			codevalueinterpretationtypeIdent := codevalueinterpretationtype.GongGetIdentifier(stage.AixmdatatypesStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmdatatypes.CodeValueInterpretationType{Name: %s}).Stage(stage.AixmdatatypesStage)", codevalueinterpretationtypeIdent, __gong__toRawStringLiteral(codevalueinterpretationtype.Name)))
			if lastStageVal != "AixmdatatypesStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "AixmdatatypesStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", codevalueinterpretationtypeIdent, __gong__toRawStringLiteral(codevalueinterpretationtype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", codevalueinterpretationtypeIdent, __gong__toRawStringLiteral(codevalueinterpretationtype.NilReason)))
			values.WriteString(fmt.Sprintf("\n\t%s.EnclosedText = %s", codevalueinterpretationtypeIdent, __gong__toRawStringLiteral(codevalueinterpretationtype.EnclosedText)))
		}
	}
	if stage.AixmdatatypesStage != nil {
		for _, codeverticaldatumtype := range __gong__sortStageSetInstances(stage.AixmdatatypesStage.CodeVerticalDatumTypes, stage.AixmdatatypesStage.CodeVerticalDatumType_stagedOrder) {
			if lastStageDecl != "AixmdatatypesStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "AixmdatatypesStage"
			}
			codeverticaldatumtypeIdent := codeverticaldatumtype.GongGetIdentifier(stage.AixmdatatypesStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmdatatypes.CodeVerticalDatumType{Name: %s}).Stage(stage.AixmdatatypesStage)", codeverticaldatumtypeIdent, __gong__toRawStringLiteral(codeverticaldatumtype.Name)))
			if lastStageVal != "AixmdatatypesStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "AixmdatatypesStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", codeverticaldatumtypeIdent, __gong__toRawStringLiteral(codeverticaldatumtype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", codeverticaldatumtypeIdent, __gong__toRawStringLiteral(codeverticaldatumtype.NilReason)))
			values.WriteString(fmt.Sprintf("\n\t%s.EnclosedText = %s", codeverticaldatumtypeIdent, __gong__toRawStringLiteral(codeverticaldatumtype.EnclosedText)))
		}
	}
	if stage.AixmdatatypesStage != nil {
		for _, codeverticalreferencetype := range __gong__sortStageSetInstances(stage.AixmdatatypesStage.CodeVerticalReferenceTypes, stage.AixmdatatypesStage.CodeVerticalReferenceType_stagedOrder) {
			if lastStageDecl != "AixmdatatypesStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "AixmdatatypesStage"
			}
			codeverticalreferencetypeIdent := codeverticalreferencetype.GongGetIdentifier(stage.AixmdatatypesStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmdatatypes.CodeVerticalReferenceType{Name: %s}).Stage(stage.AixmdatatypesStage)", codeverticalreferencetypeIdent, __gong__toRawStringLiteral(codeverticalreferencetype.Name)))
			if lastStageVal != "AixmdatatypesStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "AixmdatatypesStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", codeverticalreferencetypeIdent, __gong__toRawStringLiteral(codeverticalreferencetype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", codeverticalreferencetypeIdent, __gong__toRawStringLiteral(codeverticalreferencetype.NilReason)))
			values.WriteString(fmt.Sprintf("\n\t%s.EnclosedText = %s", codeverticalreferencetypeIdent, __gong__toRawStringLiteral(codeverticalreferencetype.EnclosedText)))
		}
	}
	if stage.AixmdatatypesStage != nil {
		for _, codewaketurbulencetype := range __gong__sortStageSetInstances(stage.AixmdatatypesStage.CodeWakeTurbulenceTypes, stage.AixmdatatypesStage.CodeWakeTurbulenceType_stagedOrder) {
			if lastStageDecl != "AixmdatatypesStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "AixmdatatypesStage"
			}
			codewaketurbulencetypeIdent := codewaketurbulencetype.GongGetIdentifier(stage.AixmdatatypesStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmdatatypes.CodeWakeTurbulenceType{Name: %s}).Stage(stage.AixmdatatypesStage)", codewaketurbulencetypeIdent, __gong__toRawStringLiteral(codewaketurbulencetype.Name)))
			if lastStageVal != "AixmdatatypesStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "AixmdatatypesStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", codewaketurbulencetypeIdent, __gong__toRawStringLiteral(codewaketurbulencetype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", codewaketurbulencetypeIdent, __gong__toRawStringLiteral(codewaketurbulencetype.NilReason)))
			values.WriteString(fmt.Sprintf("\n\t%s.EnclosedText = %s", codewaketurbulencetypeIdent, __gong__toRawStringLiteral(codewaketurbulencetype.EnclosedText)))
		}
	}
	if stage.AixmdatatypesStage != nil {
		for _, codeyesnotype := range __gong__sortStageSetInstances(stage.AixmdatatypesStage.CodeYesNoTypes, stage.AixmdatatypesStage.CodeYesNoType_stagedOrder) {
			if lastStageDecl != "AixmdatatypesStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "AixmdatatypesStage"
			}
			codeyesnotypeIdent := codeyesnotype.GongGetIdentifier(stage.AixmdatatypesStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmdatatypes.CodeYesNoType{Name: %s}).Stage(stage.AixmdatatypesStage)", codeyesnotypeIdent, __gong__toRawStringLiteral(codeyesnotype.Name)))
			if lastStageVal != "AixmdatatypesStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "AixmdatatypesStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", codeyesnotypeIdent, __gong__toRawStringLiteral(codeyesnotype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", codeyesnotypeIdent, __gong__toRawStringLiteral(codeyesnotype.NilReason)))
			values.WriteString(fmt.Sprintf("\n\t%s.EnclosedText = %s", codeyesnotypeIdent, __gong__toRawStringLiteral(codeyesnotype.EnclosedText)))
		}
	}
	if stage.AixmdatatypesStage != nil {
		for _, datemonthdaytype := range __gong__sortStageSetInstances(stage.AixmdatatypesStage.DateMonthDayTypes, stage.AixmdatatypesStage.DateMonthDayType_stagedOrder) {
			if lastStageDecl != "AixmdatatypesStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "AixmdatatypesStage"
			}
			datemonthdaytypeIdent := datemonthdaytype.GongGetIdentifier(stage.AixmdatatypesStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmdatatypes.DateMonthDayType{Name: %s}).Stage(stage.AixmdatatypesStage)", datemonthdaytypeIdent, __gong__toRawStringLiteral(datemonthdaytype.Name)))
			if lastStageVal != "AixmdatatypesStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "AixmdatatypesStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", datemonthdaytypeIdent, __gong__toRawStringLiteral(datemonthdaytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", datemonthdaytypeIdent, __gong__toRawStringLiteral(datemonthdaytype.NilReason)))
			values.WriteString(fmt.Sprintf("\n\t%s.EnclosedText = %s", datemonthdaytypeIdent, __gong__toRawStringLiteral(datemonthdaytype.EnclosedText)))
		}
	}
	if stage.AixmdatatypesStage != nil {
		for _, nonumbertype := range __gong__sortStageSetInstances(stage.AixmdatatypesStage.NoNumberTypes, stage.AixmdatatypesStage.NoNumberType_stagedOrder) {
			if lastStageDecl != "AixmdatatypesStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "AixmdatatypesStage"
			}
			nonumbertypeIdent := nonumbertype.GongGetIdentifier(stage.AixmdatatypesStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmdatatypes.NoNumberType{Name: %s}).Stage(stage.AixmdatatypesStage)", nonumbertypeIdent, __gong__toRawStringLiteral(nonumbertype.Name)))
			if lastStageVal != "AixmdatatypesStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "AixmdatatypesStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", nonumbertypeIdent, __gong__toRawStringLiteral(nonumbertype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", nonumbertypeIdent, __gong__toRawStringLiteral(nonumbertype.NilReason)))
			values.WriteString(fmt.Sprintf("\n\t%s.EnclosedText = %d", nonumbertypeIdent, nonumbertype.EnclosedText))
		}
	}
	if stage.AixmdatatypesStage != nil {
		for _, nosequencetype := range __gong__sortStageSetInstances(stage.AixmdatatypesStage.NoSequenceTypes, stage.AixmdatatypesStage.NoSequenceType_stagedOrder) {
			if lastStageDecl != "AixmdatatypesStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "AixmdatatypesStage"
			}
			nosequencetypeIdent := nosequencetype.GongGetIdentifier(stage.AixmdatatypesStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmdatatypes.NoSequenceType{Name: %s}).Stage(stage.AixmdatatypesStage)", nosequencetypeIdent, __gong__toRawStringLiteral(nosequencetype.Name)))
			if lastStageVal != "AixmdatatypesStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "AixmdatatypesStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", nosequencetypeIdent, __gong__toRawStringLiteral(nosequencetype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", nosequencetypeIdent, __gong__toRawStringLiteral(nosequencetype.NilReason)))
			values.WriteString(fmt.Sprintf("\n\t%s.EnclosedText = %d", nosequencetypeIdent, nosequencetype.EnclosedText))
		}
	}
	if stage.AixmdatatypesStage != nil {
		for _, textnametype := range __gong__sortStageSetInstances(stage.AixmdatatypesStage.TextNameTypes, stage.AixmdatatypesStage.TextNameType_stagedOrder) {
			if lastStageDecl != "AixmdatatypesStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "AixmdatatypesStage"
			}
			textnametypeIdent := textnametype.GongGetIdentifier(stage.AixmdatatypesStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmdatatypes.TextNameType{Name: %s}).Stage(stage.AixmdatatypesStage)", textnametypeIdent, __gong__toRawStringLiteral(textnametype.Name)))
			if lastStageVal != "AixmdatatypesStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "AixmdatatypesStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", textnametypeIdent, __gong__toRawStringLiteral(textnametype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", textnametypeIdent, __gong__toRawStringLiteral(textnametype.NilReason)))
			values.WriteString(fmt.Sprintf("\n\t%s.EnclosedText = %s", textnametypeIdent, __gong__toRawStringLiteral(textnametype.EnclosedText)))
		}
	}
	if stage.AixmdatatypesStage != nil {
		for _, textnotetype := range __gong__sortStageSetInstances(stage.AixmdatatypesStage.TextNoteTypes, stage.AixmdatatypesStage.TextNoteType_stagedOrder) {
			if lastStageDecl != "AixmdatatypesStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "AixmdatatypesStage"
			}
			textnotetypeIdent := textnotetype.GongGetIdentifier(stage.AixmdatatypesStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmdatatypes.TextNoteType{Name: %s}).Stage(stage.AixmdatatypesStage)", textnotetypeIdent, __gong__toRawStringLiteral(textnotetype.Name)))
			if lastStageVal != "AixmdatatypesStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "AixmdatatypesStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", textnotetypeIdent, __gong__toRawStringLiteral(textnotetype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", textnotetypeIdent, __gong__toRawStringLiteral(textnotetype.NilReason)))
			values.WriteString(fmt.Sprintf("\n\t%s.Lang = %s", textnotetypeIdent, __gong__toRawStringLiteral(textnotetype.Lang)))
			values.WriteString(fmt.Sprintf("\n\t%s.EnclosedText = %s", textnotetypeIdent, __gong__toRawStringLiteral(textnotetype.EnclosedText)))
		}
	}
	if stage.AixmdatatypesStage != nil {
		for _, textpropertynametype := range __gong__sortStageSetInstances(stage.AixmdatatypesStage.TextPropertyNameTypes, stage.AixmdatatypesStage.TextPropertyNameType_stagedOrder) {
			if lastStageDecl != "AixmdatatypesStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "AixmdatatypesStage"
			}
			textpropertynametypeIdent := textpropertynametype.GongGetIdentifier(stage.AixmdatatypesStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmdatatypes.TextPropertyNameType{Name: %s}).Stage(stage.AixmdatatypesStage)", textpropertynametypeIdent, __gong__toRawStringLiteral(textpropertynametype.Name)))
			if lastStageVal != "AixmdatatypesStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "AixmdatatypesStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", textpropertynametypeIdent, __gong__toRawStringLiteral(textpropertynametype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", textpropertynametypeIdent, __gong__toRawStringLiteral(textpropertynametype.NilReason)))
			values.WriteString(fmt.Sprintf("\n\t%s.EnclosedText = %s", textpropertynametypeIdent, __gong__toRawStringLiteral(textpropertynametype.EnclosedText)))
		}
	}
	if stage.AixmdatatypesStage != nil {
		for _, timetype := range __gong__sortStageSetInstances(stage.AixmdatatypesStage.TimeTypes, stage.AixmdatatypesStage.TimeType_stagedOrder) {
			if lastStageDecl != "AixmdatatypesStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "AixmdatatypesStage"
			}
			timetypeIdent := timetype.GongGetIdentifier(stage.AixmdatatypesStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmdatatypes.TimeType{Name: %s}).Stage(stage.AixmdatatypesStage)", timetypeIdent, __gong__toRawStringLiteral(timetype.Name)))
			if lastStageVal != "AixmdatatypesStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "AixmdatatypesStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", timetypeIdent, __gong__toRawStringLiteral(timetype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", timetypeIdent, __gong__toRawStringLiteral(timetype.NilReason)))
			values.WriteString(fmt.Sprintf("\n\t%s.EnclosedText = %s", timetypeIdent, __gong__toRawStringLiteral(timetype.EnclosedText)))
		}
	}
	if stage.AixmdatatypesStage != nil {
		for _, valdistancesignedtype := range __gong__sortStageSetInstances(stage.AixmdatatypesStage.ValDistanceSignedTypes, stage.AixmdatatypesStage.ValDistanceSignedType_stagedOrder) {
			if lastStageDecl != "AixmdatatypesStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "AixmdatatypesStage"
			}
			valdistancesignedtypeIdent := valdistancesignedtype.GongGetIdentifier(stage.AixmdatatypesStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmdatatypes.ValDistanceSignedType{Name: %s}).Stage(stage.AixmdatatypesStage)", valdistancesignedtypeIdent, __gong__toRawStringLiteral(valdistancesignedtype.Name)))
			if lastStageVal != "AixmdatatypesStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "AixmdatatypesStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", valdistancesignedtypeIdent, __gong__toRawStringLiteral(valdistancesignedtype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Uom = %s", valdistancesignedtypeIdent, __gong__toRawStringLiteral(valdistancesignedtype.Uom)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", valdistancesignedtypeIdent, __gong__toRawStringLiteral(valdistancesignedtype.NilReason)))
			values.WriteString(fmt.Sprintf("\n\t%s.EnclosedText = %s", valdistancesignedtypeIdent, __gong__toRawStringLiteral(valdistancesignedtype.EnclosedText)))
		}
	}
	if stage.AixmdatatypesStage != nil {
		for _, valdistancetype := range __gong__sortStageSetInstances(stage.AixmdatatypesStage.ValDistanceTypes, stage.AixmdatatypesStage.ValDistanceType_stagedOrder) {
			if lastStageDecl != "AixmdatatypesStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "AixmdatatypesStage"
			}
			valdistancetypeIdent := valdistancetype.GongGetIdentifier(stage.AixmdatatypesStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmdatatypes.ValDistanceType{Name: %s}).Stage(stage.AixmdatatypesStage)", valdistancetypeIdent, __gong__toRawStringLiteral(valdistancetype.Name)))
			if lastStageVal != "AixmdatatypesStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "AixmdatatypesStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", valdistancetypeIdent, __gong__toRawStringLiteral(valdistancetype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Uom = %s", valdistancetypeIdent, __gong__toRawStringLiteral(valdistancetype.Uom)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", valdistancetypeIdent, __gong__toRawStringLiteral(valdistancetype.NilReason)))
			values.WriteString(fmt.Sprintf("\n\t%s.EnclosedText = %s", valdistancetypeIdent, __gong__toRawStringLiteral(valdistancetype.EnclosedText)))
		}
	}
	if stage.AixmdatatypesStage != nil {
		for _, valdistanceverticaltype := range __gong__sortStageSetInstances(stage.AixmdatatypesStage.ValDistanceVerticalTypes, stage.AixmdatatypesStage.ValDistanceVerticalType_stagedOrder) {
			if lastStageDecl != "AixmdatatypesStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "AixmdatatypesStage"
			}
			valdistanceverticaltypeIdent := valdistanceverticaltype.GongGetIdentifier(stage.AixmdatatypesStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmdatatypes.ValDistanceVerticalType{Name: %s}).Stage(stage.AixmdatatypesStage)", valdistanceverticaltypeIdent, __gong__toRawStringLiteral(valdistanceverticaltype.Name)))
			if lastStageVal != "AixmdatatypesStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "AixmdatatypesStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", valdistanceverticaltypeIdent, __gong__toRawStringLiteral(valdistanceverticaltype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Uom = %s", valdistanceverticaltypeIdent, __gong__toRawStringLiteral(valdistanceverticaltype.Uom)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", valdistanceverticaltypeIdent, __gong__toRawStringLiteral(valdistanceverticaltype.NilReason)))
			values.WriteString(fmt.Sprintf("\n\t%s.EnclosedText = %s", valdistanceverticaltypeIdent, __gong__toRawStringLiteral(valdistanceverticaltype.EnclosedText)))
		}
	}
	if stage.AixmdatatypesStage != nil {
		for _, valdurationtype := range __gong__sortStageSetInstances(stage.AixmdatatypesStage.ValDurationTypes, stage.AixmdatatypesStage.ValDurationType_stagedOrder) {
			if lastStageDecl != "AixmdatatypesStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "AixmdatatypesStage"
			}
			valdurationtypeIdent := valdurationtype.GongGetIdentifier(stage.AixmdatatypesStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmdatatypes.ValDurationType{Name: %s}).Stage(stage.AixmdatatypesStage)", valdurationtypeIdent, __gong__toRawStringLiteral(valdurationtype.Name)))
			if lastStageVal != "AixmdatatypesStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "AixmdatatypesStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", valdurationtypeIdent, __gong__toRawStringLiteral(valdurationtype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Uom = %s", valdurationtypeIdent, __gong__toRawStringLiteral(valdurationtype.Uom)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", valdurationtypeIdent, __gong__toRawStringLiteral(valdurationtype.NilReason)))
			values.WriteString(fmt.Sprintf("\n\t%s.EnclosedText = %s", valdurationtypeIdent, __gong__toRawStringLiteral(valdurationtype.EnclosedText)))
		}
	}
	if stage.AixmdatatypesStage != nil {
		for _, valfltype := range __gong__sortStageSetInstances(stage.AixmdatatypesStage.ValFLTypes, stage.AixmdatatypesStage.ValFLType_stagedOrder) {
			if lastStageDecl != "AixmdatatypesStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "AixmdatatypesStage"
			}
			valfltypeIdent := valfltype.GongGetIdentifier(stage.AixmdatatypesStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmdatatypes.ValFLType{Name: %s}).Stage(stage.AixmdatatypesStage)", valfltypeIdent, __gong__toRawStringLiteral(valfltype.Name)))
			if lastStageVal != "AixmdatatypesStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "AixmdatatypesStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", valfltypeIdent, __gong__toRawStringLiteral(valfltype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Uom = %s", valfltypeIdent, __gong__toRawStringLiteral(valfltype.Uom)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", valfltypeIdent, __gong__toRawStringLiteral(valfltype.NilReason)))
			values.WriteString(fmt.Sprintf("\n\t%s.EnclosedText = %d", valfltypeIdent, valfltype.EnclosedText))
		}
	}
	if stage.AixmdatatypesStage != nil {
		for _, valspeedtype := range __gong__sortStageSetInstances(stage.AixmdatatypesStage.ValSpeedTypes, stage.AixmdatatypesStage.ValSpeedType_stagedOrder) {
			if lastStageDecl != "AixmdatatypesStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "AixmdatatypesStage"
			}
			valspeedtypeIdent := valspeedtype.GongGetIdentifier(stage.AixmdatatypesStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmdatatypes.ValSpeedType{Name: %s}).Stage(stage.AixmdatatypesStage)", valspeedtypeIdent, __gong__toRawStringLiteral(valspeedtype.Name)))
			if lastStageVal != "AixmdatatypesStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "AixmdatatypesStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", valspeedtypeIdent, __gong__toRawStringLiteral(valspeedtype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Uom = %s", valspeedtypeIdent, __gong__toRawStringLiteral(valspeedtype.Uom)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", valspeedtypeIdent, __gong__toRawStringLiteral(valspeedtype.NilReason)))
			values.WriteString(fmt.Sprintf("\n\t%s.EnclosedText = %s", valspeedtypeIdent, __gong__toRawStringLiteral(valspeedtype.EnclosedText)))
		}
	}
	if stage.AixmdatatypesStage != nil {
		for _, valweighttype := range __gong__sortStageSetInstances(stage.AixmdatatypesStage.ValWeightTypes, stage.AixmdatatypesStage.ValWeightType_stagedOrder) {
			if lastStageDecl != "AixmdatatypesStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "AixmdatatypesStage"
			}
			valweighttypeIdent := valweighttype.GongGetIdentifier(stage.AixmdatatypesStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmdatatypes.ValWeightType{Name: %s}).Stage(stage.AixmdatatypesStage)", valweighttypeIdent, __gong__toRawStringLiteral(valweighttype.Name)))
			if lastStageVal != "AixmdatatypesStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "AixmdatatypesStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", valweighttypeIdent, __gong__toRawStringLiteral(valweighttype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Uom = %s", valweighttypeIdent, __gong__toRawStringLiteral(valweighttype.Uom)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", valweighttypeIdent, __gong__toRawStringLiteral(valweighttype.NilReason)))
			values.WriteString(fmt.Sprintf("\n\t%s.EnclosedText = %s", valweighttypeIdent, __gong__toRawStringLiteral(valweighttype.EnclosedText)))
		}
	}
	if stage != nil {
		for _, a_extension := range __gong__sortStageSetInstances(stage.A_extensions, stage.A_extension_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			a_extensionIdent := a_extension.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.A_extension{Name: %s}).Stage(stage)", a_extensionIdent, __gong__toRawStringLiteral(a_extension.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", a_extensionIdent, __gong__toRawStringLiteral(a_extension.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Owns = %t", a_extensionIdent, a_extension.Owns))
			for _, elem := range a_extension.AbstractAirspaceExtension {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage.AixmabstractgmlobjecttypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.AbstractAirspaceExtension = append(%s.AbstractAirspaceExtension, %s)", a_extensionIdent, a_extensionIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, a_extension_1 := range __gong__sortStageSetInstances(stage.A_extension_1s, stage.A_extension_1_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			a_extension_1Ident := a_extension_1.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.A_extension_1{Name: %s}).Stage(stage)", a_extension_1Ident, __gong__toRawStringLiteral(a_extension_1.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", a_extension_1Ident, __gong__toRawStringLiteral(a_extension_1.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Owns = %t", a_extension_1Ident, a_extension_1.Owns))
			for _, elem := range a_extension_1.AbstractPropertiesWithScheduleExtension {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage.AixmabstractgmlobjecttypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.AbstractPropertiesWithScheduleExtension = append(%s.AbstractPropertiesWithScheduleExtension, %s)", a_extension_1Ident, a_extension_1Ident, targetIdent))
			}
			for _, elem := range a_extension_1.AbstractAirspaceActivationExtension {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage.AixmabstractgmlobjecttypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.AbstractAirspaceActivationExtension = append(%s.AbstractAirspaceActivationExtension, %s)", a_extension_1Ident, a_extension_1Ident, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, a_extension_10 := range __gong__sortStageSetInstances(stage.A_extension_10s, stage.A_extension_10_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			a_extension_10Ident := a_extension_10.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.A_extension_10{Name: %s}).Stage(stage)", a_extension_10Ident, __gong__toRawStringLiteral(a_extension_10.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", a_extension_10Ident, __gong__toRawStringLiteral(a_extension_10.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Owns = %t", a_extension_10Ident, a_extension_10.Owns))
			for _, elem := range a_extension_10.AbstractLinguisticNoteExtension {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage.AixmabstractgmlobjecttypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.AbstractLinguisticNoteExtension = append(%s.AbstractLinguisticNoteExtension, %s)", a_extension_10Ident, a_extension_10Ident, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, a_extension_11 := range __gong__sortStageSetInstances(stage.A_extension_11s, stage.A_extension_11_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			a_extension_11Ident := a_extension_11.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.A_extension_11{Name: %s}).Stage(stage)", a_extension_11Ident, __gong__toRawStringLiteral(a_extension_11.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", a_extension_11Ident, __gong__toRawStringLiteral(a_extension_11.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Owns = %t", a_extension_11Ident, a_extension_11.Owns))
			for _, elem := range a_extension_11.AbstractNoteExtension {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage.AixmabstractgmlobjecttypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.AbstractNoteExtension = append(%s.AbstractNoteExtension, %s)", a_extension_11Ident, a_extension_11Ident, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, a_extension_12 := range __gong__sortStageSetInstances(stage.A_extension_12s, stage.A_extension_12_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			a_extension_12Ident := a_extension_12.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.A_extension_12{Name: %s}).Stage(stage)", a_extension_12Ident, __gong__toRawStringLiteral(a_extension_12.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", a_extension_12Ident, __gong__toRawStringLiteral(a_extension_12.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Owns = %t", a_extension_12Ident, a_extension_12.Owns))
			for _, elem := range a_extension_12.AbstractAircraftCharacteristicExtension {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage.AixmabstractgmlobjecttypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.AbstractAircraftCharacteristicExtension = append(%s.AbstractAircraftCharacteristicExtension, %s)", a_extension_12Ident, a_extension_12Ident, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, a_extension_13 := range __gong__sortStageSetInstances(stage.A_extension_13s, stage.A_extension_13_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			a_extension_13Ident := a_extension_13.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.A_extension_13{Name: %s}).Stage(stage)", a_extension_13Ident, __gong__toRawStringLiteral(a_extension_13.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", a_extension_13Ident, __gong__toRawStringLiteral(a_extension_13.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Owns = %t", a_extension_13Ident, a_extension_13.Owns))
			for _, elem := range a_extension_13.AbstractAirspaceLayerExtension {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage.AixmabstractgmlobjecttypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.AbstractAirspaceLayerExtension = append(%s.AbstractAirspaceLayerExtension, %s)", a_extension_13Ident, a_extension_13Ident, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, a_extension_14 := range __gong__sortStageSetInstances(stage.A_extension_14s, stage.A_extension_14_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			a_extension_14Ident := a_extension_14.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.A_extension_14{Name: %s}).Stage(stage)", a_extension_14Ident, __gong__toRawStringLiteral(a_extension_14.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", a_extension_14Ident, __gong__toRawStringLiteral(a_extension_14.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Owns = %t", a_extension_14Ident, a_extension_14.Owns))
			for _, elem := range a_extension_14.AbstractTimesheetExtension {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage.AixmabstractgmlobjecttypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.AbstractTimesheetExtension = append(%s.AbstractTimesheetExtension, %s)", a_extension_14Ident, a_extension_14Ident, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, a_extension_2 := range __gong__sortStageSetInstances(stage.A_extension_2s, stage.A_extension_2_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			a_extension_2Ident := a_extension_2.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.A_extension_2{Name: %s}).Stage(stage)", a_extension_2Ident, __gong__toRawStringLiteral(a_extension_2.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", a_extension_2Ident, __gong__toRawStringLiteral(a_extension_2.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Owns = %t", a_extension_2Ident, a_extension_2.Owns))
			for _, elem := range a_extension_2.AbstractAirspaceGeometryComponentExtension {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage.AixmabstractgmlobjecttypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.AbstractAirspaceGeometryComponentExtension = append(%s.AbstractAirspaceGeometryComponentExtension, %s)", a_extension_2Ident, a_extension_2Ident, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, a_extension_3 := range __gong__sortStageSetInstances(stage.A_extension_3s, stage.A_extension_3_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			a_extension_3Ident := a_extension_3.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.A_extension_3{Name: %s}).Stage(stage)", a_extension_3Ident, __gong__toRawStringLiteral(a_extension_3.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", a_extension_3Ident, __gong__toRawStringLiteral(a_extension_3.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Owns = %t", a_extension_3Ident, a_extension_3.Owns))
			for _, elem := range a_extension_3.AbstractPropertiesWithScheduleExtension {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage.AixmabstractgmlobjecttypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.AbstractPropertiesWithScheduleExtension = append(%s.AbstractPropertiesWithScheduleExtension, %s)", a_extension_3Ident, a_extension_3Ident, targetIdent))
			}
			for _, elem := range a_extension_3.AbstractAirspaceLayerClassExtension {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage.AixmabstractgmlobjecttypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.AbstractAirspaceLayerClassExtension = append(%s.AbstractAirspaceLayerClassExtension, %s)", a_extension_3Ident, a_extension_3Ident, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, a_extension_4 := range __gong__sortStageSetInstances(stage.A_extension_4s, stage.A_extension_4_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			a_extension_4Ident := a_extension_4.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.A_extension_4{Name: %s}).Stage(stage)", a_extension_4Ident, __gong__toRawStringLiteral(a_extension_4.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", a_extension_4Ident, __gong__toRawStringLiteral(a_extension_4.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Owns = %t", a_extension_4Ident, a_extension_4.Owns))
			for _, elem := range a_extension_4.AbstractAirspaceVolumeExtension {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage.AixmabstractgmlobjecttypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.AbstractAirspaceVolumeExtension = append(%s.AbstractAirspaceVolumeExtension, %s)", a_extension_4Ident, a_extension_4Ident, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, a_extension_5 := range __gong__sortStageSetInstances(stage.A_extension_5s, stage.A_extension_5_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			a_extension_5Ident := a_extension_5.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.A_extension_5{Name: %s}).Stage(stage)", a_extension_5Ident, __gong__toRawStringLiteral(a_extension_5.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", a_extension_5Ident, __gong__toRawStringLiteral(a_extension_5.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Owns = %t", a_extension_5Ident, a_extension_5.Owns))
			for _, elem := range a_extension_5.AbstractAirspaceVolumeDependencyExtension {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage.AixmabstractgmlobjecttypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.AbstractAirspaceVolumeDependencyExtension = append(%s.AbstractAirspaceVolumeDependencyExtension, %s)", a_extension_5Ident, a_extension_5Ident, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, a_extension_6 := range __gong__sortStageSetInstances(stage.A_extension_6s, stage.A_extension_6_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			a_extension_6Ident := a_extension_6.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.A_extension_6{Name: %s}).Stage(stage)", a_extension_6Ident, __gong__toRawStringLiteral(a_extension_6.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", a_extension_6Ident, __gong__toRawStringLiteral(a_extension_6.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Owns = %t", a_extension_6Ident, a_extension_6.Owns))
			for _, elem := range a_extension_6.AbstractAuthorityForAirspaceExtension {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage.AixmabstractgmlobjecttypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.AbstractAuthorityForAirspaceExtension = append(%s.AbstractAuthorityForAirspaceExtension, %s)", a_extension_6Ident, a_extension_6Ident, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, a_extension_7 := range __gong__sortStageSetInstances(stage.A_extension_7s, stage.A_extension_7_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			a_extension_7Ident := a_extension_7.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.A_extension_7{Name: %s}).Stage(stage)", a_extension_7Ident, __gong__toRawStringLiteral(a_extension_7.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", a_extension_7Ident, __gong__toRawStringLiteral(a_extension_7.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Owns = %t", a_extension_7Ident, a_extension_7.Owns))
			for _, elem := range a_extension_7.AbstractGeoBorderExtension {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage.AixmabstractgmlobjecttypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.AbstractGeoBorderExtension = append(%s.AbstractGeoBorderExtension, %s)", a_extension_7Ident, a_extension_7Ident, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, a_extension_8 := range __gong__sortStageSetInstances(stage.A_extension_8s, stage.A_extension_8_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			a_extension_8Ident := a_extension_8.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.A_extension_8{Name: %s}).Stage(stage)", a_extension_8Ident, __gong__toRawStringLiteral(a_extension_8.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", a_extension_8Ident, __gong__toRawStringLiteral(a_extension_8.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Owns = %t", a_extension_8Ident, a_extension_8.Owns))
			for _, elem := range a_extension_8.AbstractElevatedCurveExtension {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage.AixmabstractgmlobjecttypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.AbstractElevatedCurveExtension = append(%s.AbstractElevatedCurveExtension, %s)", a_extension_8Ident, a_extension_8Ident, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, a_extension_9 := range __gong__sortStageSetInstances(stage.A_extension_9s, stage.A_extension_9_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			a_extension_9Ident := a_extension_9.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.A_extension_9{Name: %s}).Stage(stage)", a_extension_9Ident, __gong__toRawStringLiteral(a_extension_9.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", a_extension_9Ident, __gong__toRawStringLiteral(a_extension_9.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Owns = %t", a_extension_9Ident, a_extension_9.Owns))
			for _, elem := range a_extension_9.AbstractElevatedSurfaceExtension {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage.AixmabstractgmlobjecttypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.AbstractElevatedSurfaceExtension = append(%s.AbstractElevatedSurfaceExtension, %s)", a_extension_9Ident, a_extension_9Ident, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, abstractpropertieswithscheduletype := range __gong__sortStageSetInstances(stage.AbstractPropertiesWithScheduleTypes, stage.AbstractPropertiesWithScheduleType_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			abstractpropertieswithscheduletypeIdent := abstractpropertieswithscheduletype.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.AbstractPropertiesWithScheduleType{Name: %s}).Stage(stage)", abstractpropertieswithscheduletypeIdent, __gong__toRawStringLiteral(abstractpropertieswithscheduletype.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", abstractpropertieswithscheduletypeIdent, __gong__toRawStringLiteral(abstractpropertieswithscheduletype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", abstractpropertieswithscheduletypeIdent, __gong__toRawStringLiteral(abstractpropertieswithscheduletype.Id)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", abstractpropertieswithscheduletypeIdent, __gong__toRawStringLiteral(abstractpropertieswithscheduletype.Description)))
			if abstractpropertieswithscheduletype.Identifier != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := abstractpropertieswithscheduletype.Identifier.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", abstractpropertieswithscheduletypeIdent, targetIdent))
			}
			for _, elem := range abstractpropertieswithscheduletype.NameXSD {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.NameXSD = append(%s.NameXSD, %s)", abstractpropertieswithscheduletypeIdent, abstractpropertieswithscheduletypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, aircraftcharacteristicpropertytype := range __gong__sortStageSetInstances(stage.AircraftCharacteristicPropertyTypes, stage.AircraftCharacteristicPropertyType_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			aircraftcharacteristicpropertytypeIdent := aircraftcharacteristicpropertytype.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.AircraftCharacteristicPropertyType{Name: %s}).Stage(stage)", aircraftcharacteristicpropertytypeIdent, __gong__toRawStringLiteral(aircraftcharacteristicpropertytype.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", aircraftcharacteristicpropertytypeIdent, __gong__toRawStringLiteral(aircraftcharacteristicpropertytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", aircraftcharacteristicpropertytypeIdent, __gong__toRawStringLiteral(aircraftcharacteristicpropertytype.NilReason)))
			if aircraftcharacteristicpropertytype.AircraftCharacteristic != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := aircraftcharacteristicpropertytype.AircraftCharacteristic.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.AircraftCharacteristic = %s", aircraftcharacteristicpropertytypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, aircraftcharacteristictype := range __gong__sortStageSetInstances(stage.AircraftCharacteristicTypes, stage.AircraftCharacteristicType_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			aircraftcharacteristictypeIdent := aircraftcharacteristictype.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.AircraftCharacteristicType{Name: %s}).Stage(stage)", aircraftcharacteristictypeIdent, __gong__toRawStringLiteral(aircraftcharacteristictype.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", aircraftcharacteristictypeIdent, __gong__toRawStringLiteral(aircraftcharacteristictype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", aircraftcharacteristictypeIdent, __gong__toRawStringLiteral(aircraftcharacteristictype.Id)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", aircraftcharacteristictypeIdent, __gong__toRawStringLiteral(aircraftcharacteristictype.Description)))
			if aircraftcharacteristictype.Identifier != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := aircraftcharacteristictype.Identifier.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", aircraftcharacteristictypeIdent, targetIdent))
			}
			for _, elem := range aircraftcharacteristictype.NameXSD {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.NameXSD = append(%s.NameXSD, %s)", aircraftcharacteristictypeIdent, aircraftcharacteristictypeIdent, targetIdent))
			}
			if aircraftcharacteristictype.Type_XSD != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := aircraftcharacteristictype.Type_XSD.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Type_XSD = %s", aircraftcharacteristictypeIdent, targetIdent))
			}
			if aircraftcharacteristictype.Engine != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := aircraftcharacteristictype.Engine.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Engine = %s", aircraftcharacteristictypeIdent, targetIdent))
			}
			if aircraftcharacteristictype.NumberEngine != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := aircraftcharacteristictype.NumberEngine.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.NumberEngine = %s", aircraftcharacteristictypeIdent, targetIdent))
			}
			if aircraftcharacteristictype.TypeAircraftICAO != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := aircraftcharacteristictype.TypeAircraftICAO.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.TypeAircraftICAO = %s", aircraftcharacteristictypeIdent, targetIdent))
			}
			if aircraftcharacteristictype.AircraftLandingCategory != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := aircraftcharacteristictype.AircraftLandingCategory.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.AircraftLandingCategory = %s", aircraftcharacteristictypeIdent, targetIdent))
			}
			if aircraftcharacteristictype.WingSpan != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := aircraftcharacteristictype.WingSpan.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.WingSpan = %s", aircraftcharacteristictypeIdent, targetIdent))
			}
			if aircraftcharacteristictype.WingSpanInterpretation != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := aircraftcharacteristictype.WingSpanInterpretation.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.WingSpanInterpretation = %s", aircraftcharacteristictypeIdent, targetIdent))
			}
			if aircraftcharacteristictype.ClassWingSpan != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := aircraftcharacteristictype.ClassWingSpan.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ClassWingSpan = %s", aircraftcharacteristictypeIdent, targetIdent))
			}
			if aircraftcharacteristictype.Weight != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := aircraftcharacteristictype.Weight.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Weight = %s", aircraftcharacteristictypeIdent, targetIdent))
			}
			if aircraftcharacteristictype.WeightInterpretation != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := aircraftcharacteristictype.WeightInterpretation.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.WeightInterpretation = %s", aircraftcharacteristictypeIdent, targetIdent))
			}
			if aircraftcharacteristictype.Passengers != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := aircraftcharacteristictype.Passengers.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Passengers = %s", aircraftcharacteristictypeIdent, targetIdent))
			}
			if aircraftcharacteristictype.PassengersInterpretation != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := aircraftcharacteristictype.PassengersInterpretation.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.PassengersInterpretation = %s", aircraftcharacteristictypeIdent, targetIdent))
			}
			if aircraftcharacteristictype.Speed != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := aircraftcharacteristictype.Speed.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Speed = %s", aircraftcharacteristictypeIdent, targetIdent))
			}
			if aircraftcharacteristictype.SpeedInterpretation != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := aircraftcharacteristictype.SpeedInterpretation.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.SpeedInterpretation = %s", aircraftcharacteristictypeIdent, targetIdent))
			}
			if aircraftcharacteristictype.WakeTurbulence != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := aircraftcharacteristictype.WakeTurbulence.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.WakeTurbulence = %s", aircraftcharacteristictypeIdent, targetIdent))
			}
			if aircraftcharacteristictype.NavigationEquipment != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := aircraftcharacteristictype.NavigationEquipment.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.NavigationEquipment = %s", aircraftcharacteristictypeIdent, targetIdent))
			}
			if aircraftcharacteristictype.NavigationSpecification != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := aircraftcharacteristictype.NavigationSpecification.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.NavigationSpecification = %s", aircraftcharacteristictypeIdent, targetIdent))
			}
			if aircraftcharacteristictype.VerticalSeparationCapability != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := aircraftcharacteristictype.VerticalSeparationCapability.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.VerticalSeparationCapability = %s", aircraftcharacteristictypeIdent, targetIdent))
			}
			if aircraftcharacteristictype.AntiCollisionAndSeparationEquipment != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := aircraftcharacteristictype.AntiCollisionAndSeparationEquipment.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.AntiCollisionAndSeparationEquipment = %s", aircraftcharacteristictypeIdent, targetIdent))
			}
			if aircraftcharacteristictype.CommunicationEquipment != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := aircraftcharacteristictype.CommunicationEquipment.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.CommunicationEquipment = %s", aircraftcharacteristictypeIdent, targetIdent))
			}
			if aircraftcharacteristictype.SurveillanceEquipment != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := aircraftcharacteristictype.SurveillanceEquipment.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.SurveillanceEquipment = %s", aircraftcharacteristictypeIdent, targetIdent))
			}
			for _, elem := range aircraftcharacteristictype.Annotation {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Annotation = append(%s.Annotation, %s)", aircraftcharacteristictypeIdent, aircraftcharacteristictypeIdent, targetIdent))
			}
			for _, elem := range aircraftcharacteristictype.Extension {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Extension = append(%s.Extension, %s)", aircraftcharacteristictypeIdent, aircraftcharacteristictypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, airspaceactivationpropertytype := range __gong__sortStageSetInstances(stage.AirspaceActivationPropertyTypes, stage.AirspaceActivationPropertyType_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			airspaceactivationpropertytypeIdent := airspaceactivationpropertytype.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.AirspaceActivationPropertyType{Name: %s}).Stage(stage)", airspaceactivationpropertytypeIdent, __gong__toRawStringLiteral(airspaceactivationpropertytype.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", airspaceactivationpropertytypeIdent, __gong__toRawStringLiteral(airspaceactivationpropertytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", airspaceactivationpropertytypeIdent, __gong__toRawStringLiteral(airspaceactivationpropertytype.NilReason)))
			if airspaceactivationpropertytype.AirspaceActivation != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := airspaceactivationpropertytype.AirspaceActivation.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.AirspaceActivation = %s", airspaceactivationpropertytypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, airspaceactivationtype := range __gong__sortStageSetInstances(stage.AirspaceActivationTypes, stage.AirspaceActivationType_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			airspaceactivationtypeIdent := airspaceactivationtype.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.AirspaceActivationType{Name: %s}).Stage(stage)", airspaceactivationtypeIdent, __gong__toRawStringLiteral(airspaceactivationtype.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", airspaceactivationtypeIdent, __gong__toRawStringLiteral(airspaceactivationtype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", airspaceactivationtypeIdent, __gong__toRawStringLiteral(airspaceactivationtype.Id)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", airspaceactivationtypeIdent, __gong__toRawStringLiteral(airspaceactivationtype.Description)))
			if airspaceactivationtype.Identifier != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := airspaceactivationtype.Identifier.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", airspaceactivationtypeIdent, targetIdent))
			}
			for _, elem := range airspaceactivationtype.NameXSD {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.NameXSD = append(%s.NameXSD, %s)", airspaceactivationtypeIdent, airspaceactivationtypeIdent, targetIdent))
			}
			for _, elem := range airspaceactivationtype.TimeInterval {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.TimeInterval = append(%s.TimeInterval, %s)", airspaceactivationtypeIdent, airspaceactivationtypeIdent, targetIdent))
			}
			for _, elem := range airspaceactivationtype.Annotation {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Annotation = append(%s.Annotation, %s)", airspaceactivationtypeIdent, airspaceactivationtypeIdent, targetIdent))
			}
			for _, elem := range airspaceactivationtype.SpecialDateAuthority {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.SpecialDateAuthority = append(%s.SpecialDateAuthority, %s)", airspaceactivationtypeIdent, airspaceactivationtypeIdent, targetIdent))
			}
			if airspaceactivationtype.Activity != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := airspaceactivationtype.Activity.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Activity = %s", airspaceactivationtypeIdent, targetIdent))
			}
			if airspaceactivationtype.Status != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := airspaceactivationtype.Status.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Status = %s", airspaceactivationtypeIdent, targetIdent))
			}
			for _, elem := range airspaceactivationtype.Levels {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Levels = append(%s.Levels, %s)", airspaceactivationtypeIdent, airspaceactivationtypeIdent, targetIdent))
			}
			for _, elem := range airspaceactivationtype.User {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.User = append(%s.User, %s)", airspaceactivationtypeIdent, airspaceactivationtypeIdent, targetIdent))
			}
			for _, elem := range airspaceactivationtype.Aircraft {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Aircraft = append(%s.Aircraft, %s)", airspaceactivationtypeIdent, airspaceactivationtypeIdent, targetIdent))
			}
			for _, elem := range airspaceactivationtype.Extension {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Extension = append(%s.Extension, %s)", airspaceactivationtypeIdent, airspaceactivationtypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, airspacegeometrycomponentpropertytype := range __gong__sortStageSetInstances(stage.AirspaceGeometryComponentPropertyTypes, stage.AirspaceGeometryComponentPropertyType_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			airspacegeometrycomponentpropertytypeIdent := airspacegeometrycomponentpropertytype.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.AirspaceGeometryComponentPropertyType{Name: %s}).Stage(stage)", airspacegeometrycomponentpropertytypeIdent, __gong__toRawStringLiteral(airspacegeometrycomponentpropertytype.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", airspacegeometrycomponentpropertytypeIdent, __gong__toRawStringLiteral(airspacegeometrycomponentpropertytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", airspacegeometrycomponentpropertytypeIdent, __gong__toRawStringLiteral(airspacegeometrycomponentpropertytype.NilReason)))
			if airspacegeometrycomponentpropertytype.AirspaceGeometryComponent != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := airspacegeometrycomponentpropertytype.AirspaceGeometryComponent.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.AirspaceGeometryComponent = %s", airspacegeometrycomponentpropertytypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, airspacegeometrycomponenttype := range __gong__sortStageSetInstances(stage.AirspaceGeometryComponentTypes, stage.AirspaceGeometryComponentType_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			airspacegeometrycomponenttypeIdent := airspacegeometrycomponenttype.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.AirspaceGeometryComponentType{Name: %s}).Stage(stage)", airspacegeometrycomponenttypeIdent, __gong__toRawStringLiteral(airspacegeometrycomponenttype.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", airspacegeometrycomponenttypeIdent, __gong__toRawStringLiteral(airspacegeometrycomponenttype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", airspacegeometrycomponenttypeIdent, __gong__toRawStringLiteral(airspacegeometrycomponenttype.Id)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", airspacegeometrycomponenttypeIdent, __gong__toRawStringLiteral(airspacegeometrycomponenttype.Description)))
			if airspacegeometrycomponenttype.Identifier != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := airspacegeometrycomponenttype.Identifier.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", airspacegeometrycomponenttypeIdent, targetIdent))
			}
			for _, elem := range airspacegeometrycomponenttype.NameXSD {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.NameXSD = append(%s.NameXSD, %s)", airspacegeometrycomponenttypeIdent, airspacegeometrycomponenttypeIdent, targetIdent))
			}
			if airspacegeometrycomponenttype.Operation != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := airspacegeometrycomponenttype.Operation.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Operation = %s", airspacegeometrycomponenttypeIdent, targetIdent))
			}
			if airspacegeometrycomponenttype.OperationSequence != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := airspacegeometrycomponenttype.OperationSequence.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.OperationSequence = %s", airspacegeometrycomponenttypeIdent, targetIdent))
			}
			for _, elem := range airspacegeometrycomponenttype.Annotation {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Annotation = append(%s.Annotation, %s)", airspacegeometrycomponenttypeIdent, airspacegeometrycomponenttypeIdent, targetIdent))
			}
			if airspacegeometrycomponenttype.TheAirspaceVolume != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := airspacegeometrycomponenttype.TheAirspaceVolume.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.TheAirspaceVolume = %s", airspacegeometrycomponenttypeIdent, targetIdent))
			}
			for _, elem := range airspacegeometrycomponenttype.Extension {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Extension = append(%s.Extension, %s)", airspacegeometrycomponenttypeIdent, airspacegeometrycomponenttypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, airspacelayerclasspropertytype := range __gong__sortStageSetInstances(stage.AirspaceLayerClassPropertyTypes, stage.AirspaceLayerClassPropertyType_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			airspacelayerclasspropertytypeIdent := airspacelayerclasspropertytype.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.AirspaceLayerClassPropertyType{Name: %s}).Stage(stage)", airspacelayerclasspropertytypeIdent, __gong__toRawStringLiteral(airspacelayerclasspropertytype.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", airspacelayerclasspropertytypeIdent, __gong__toRawStringLiteral(airspacelayerclasspropertytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", airspacelayerclasspropertytypeIdent, __gong__toRawStringLiteral(airspacelayerclasspropertytype.NilReason)))
			if airspacelayerclasspropertytype.AirspaceLayerClass != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := airspacelayerclasspropertytype.AirspaceLayerClass.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.AirspaceLayerClass = %s", airspacelayerclasspropertytypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, airspacelayerclasstype := range __gong__sortStageSetInstances(stage.AirspaceLayerClassTypes, stage.AirspaceLayerClassType_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			airspacelayerclasstypeIdent := airspacelayerclasstype.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.AirspaceLayerClassType{Name: %s}).Stage(stage)", airspacelayerclasstypeIdent, __gong__toRawStringLiteral(airspacelayerclasstype.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", airspacelayerclasstypeIdent, __gong__toRawStringLiteral(airspacelayerclasstype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", airspacelayerclasstypeIdent, __gong__toRawStringLiteral(airspacelayerclasstype.Id)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", airspacelayerclasstypeIdent, __gong__toRawStringLiteral(airspacelayerclasstype.Description)))
			if airspacelayerclasstype.Identifier != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := airspacelayerclasstype.Identifier.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", airspacelayerclasstypeIdent, targetIdent))
			}
			for _, elem := range airspacelayerclasstype.NameXSD {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.NameXSD = append(%s.NameXSD, %s)", airspacelayerclasstypeIdent, airspacelayerclasstypeIdent, targetIdent))
			}
			for _, elem := range airspacelayerclasstype.TimeInterval {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.TimeInterval = append(%s.TimeInterval, %s)", airspacelayerclasstypeIdent, airspacelayerclasstypeIdent, targetIdent))
			}
			for _, elem := range airspacelayerclasstype.Annotation {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Annotation = append(%s.Annotation, %s)", airspacelayerclasstypeIdent, airspacelayerclasstypeIdent, targetIdent))
			}
			for _, elem := range airspacelayerclasstype.SpecialDateAuthority {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.SpecialDateAuthority = append(%s.SpecialDateAuthority, %s)", airspacelayerclasstypeIdent, airspacelayerclasstypeIdent, targetIdent))
			}
			if airspacelayerclasstype.Classification != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := airspacelayerclasstype.Classification.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Classification = %s", airspacelayerclasstypeIdent, targetIdent))
			}
			for _, elem := range airspacelayerclasstype.AssociatedLevels {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.AssociatedLevels = append(%s.AssociatedLevels, %s)", airspacelayerclasstypeIdent, airspacelayerclasstypeIdent, targetIdent))
			}
			for _, elem := range airspacelayerclasstype.Extension {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Extension = append(%s.Extension, %s)", airspacelayerclasstypeIdent, airspacelayerclasstypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, airspacelayerpropertytype := range __gong__sortStageSetInstances(stage.AirspaceLayerPropertyTypes, stage.AirspaceLayerPropertyType_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			airspacelayerpropertytypeIdent := airspacelayerpropertytype.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.AirspaceLayerPropertyType{Name: %s}).Stage(stage)", airspacelayerpropertytypeIdent, __gong__toRawStringLiteral(airspacelayerpropertytype.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", airspacelayerpropertytypeIdent, __gong__toRawStringLiteral(airspacelayerpropertytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", airspacelayerpropertytypeIdent, __gong__toRawStringLiteral(airspacelayerpropertytype.NilReason)))
			if airspacelayerpropertytype.AirspaceLayer != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := airspacelayerpropertytype.AirspaceLayer.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.AirspaceLayer = %s", airspacelayerpropertytypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, airspacelayertype := range __gong__sortStageSetInstances(stage.AirspaceLayerTypes, stage.AirspaceLayerType_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			airspacelayertypeIdent := airspacelayertype.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.AirspaceLayerType{Name: %s}).Stage(stage)", airspacelayertypeIdent, __gong__toRawStringLiteral(airspacelayertype.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", airspacelayertypeIdent, __gong__toRawStringLiteral(airspacelayertype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", airspacelayertypeIdent, __gong__toRawStringLiteral(airspacelayertype.Id)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", airspacelayertypeIdent, __gong__toRawStringLiteral(airspacelayertype.Description)))
			if airspacelayertype.Identifier != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := airspacelayertype.Identifier.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", airspacelayertypeIdent, targetIdent))
			}
			for _, elem := range airspacelayertype.NameXSD {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.NameXSD = append(%s.NameXSD, %s)", airspacelayertypeIdent, airspacelayertypeIdent, targetIdent))
			}
			if airspacelayertype.UpperLimit != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := airspacelayertype.UpperLimit.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.UpperLimit = %s", airspacelayertypeIdent, targetIdent))
			}
			if airspacelayertype.UpperLimitReference != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := airspacelayertype.UpperLimitReference.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.UpperLimitReference = %s", airspacelayertypeIdent, targetIdent))
			}
			if airspacelayertype.LowerLimit != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := airspacelayertype.LowerLimit.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.LowerLimit = %s", airspacelayertypeIdent, targetIdent))
			}
			if airspacelayertype.LowerLimitReference != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := airspacelayertype.LowerLimitReference.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.LowerLimitReference = %s", airspacelayertypeIdent, targetIdent))
			}
			if airspacelayertype.AltitudeInterpretation != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := airspacelayertype.AltitudeInterpretation.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.AltitudeInterpretation = %s", airspacelayertypeIdent, targetIdent))
			}
			if airspacelayertype.DiscreteLevelSeries != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := airspacelayertype.DiscreteLevelSeries.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.DiscreteLevelSeries = %s", airspacelayertypeIdent, targetIdent))
			}
			for _, elem := range airspacelayertype.Annotation {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Annotation = append(%s.Annotation, %s)", airspacelayertypeIdent, airspacelayertypeIdent, targetIdent))
			}
			for _, elem := range airspacelayertype.Extension {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Extension = append(%s.Extension, %s)", airspacelayertypeIdent, airspacelayertypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, airspacepropertytype := range __gong__sortStageSetInstances(stage.AirspacePropertyTypes, stage.AirspacePropertyType_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			airspacepropertytypeIdent := airspacepropertytype.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.AirspacePropertyType{Name: %s}).Stage(stage)", airspacepropertytypeIdent, __gong__toRawStringLiteral(airspacepropertytype.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", airspacepropertytypeIdent, __gong__toRawStringLiteral(airspacepropertytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Owns = %t", airspacepropertytypeIdent, airspacepropertytype.Owns))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", airspacepropertytypeIdent, __gong__toRawStringLiteral(airspacepropertytype.NilReason)))
			values.WriteString(fmt.Sprintf("\n\t%s.Type_XSD = %s", airspacepropertytypeIdent, __gong__toRawStringLiteral(airspacepropertytype.Type_XSD)))
			values.WriteString(fmt.Sprintf("\n\t%s.Href = %s", airspacepropertytypeIdent, __gong__toRawStringLiteral(airspacepropertytype.Href)))
			values.WriteString(fmt.Sprintf("\n\t%s.Role = %s", airspacepropertytypeIdent, __gong__toRawStringLiteral(airspacepropertytype.Role)))
			values.WriteString(fmt.Sprintf("\n\t%s.Arcrole = %s", airspacepropertytypeIdent, __gong__toRawStringLiteral(airspacepropertytype.Arcrole)))
			values.WriteString(fmt.Sprintf("\n\t%s.Title = %s", airspacepropertytypeIdent, __gong__toRawStringLiteral(airspacepropertytype.Title)))
			values.WriteString(fmt.Sprintf("\n\t%s.Show = %s", airspacepropertytypeIdent, __gong__toRawStringLiteral(airspacepropertytype.Show)))
			values.WriteString(fmt.Sprintf("\n\t%s.Actuate = %s", airspacepropertytypeIdent, __gong__toRawStringLiteral(airspacepropertytype.Actuate)))
		}
	}
	if stage != nil {
		for _, airspacetimeslicepropertytype := range __gong__sortStageSetInstances(stage.AirspaceTimeSlicePropertyTypes, stage.AirspaceTimeSlicePropertyType_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			airspacetimeslicepropertytypeIdent := airspacetimeslicepropertytype.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.AirspaceTimeSlicePropertyType{Name: %s}).Stage(stage)", airspacetimeslicepropertytypeIdent, __gong__toRawStringLiteral(airspacetimeslicepropertytype.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", airspacetimeslicepropertytypeIdent, __gong__toRawStringLiteral(airspacetimeslicepropertytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Owns = %t", airspacetimeslicepropertytypeIdent, airspacetimeslicepropertytype.Owns))
			if airspacetimeslicepropertytype.AirspaceTimeSlice != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := airspacetimeslicepropertytype.AirspaceTimeSlice.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.AirspaceTimeSlice = %s", airspacetimeslicepropertytypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, airspacetimeslicetype := range __gong__sortStageSetInstances(stage.AirspaceTimeSliceTypes, stage.AirspaceTimeSliceType_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			airspacetimeslicetypeIdent := airspacetimeslicetype.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.AirspaceTimeSliceType{Name: %s}).Stage(stage)", airspacetimeslicetypeIdent, __gong__toRawStringLiteral(airspacetimeslicetype.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", airspacetimeslicetypeIdent, __gong__toRawStringLiteral(airspacetimeslicetype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", airspacetimeslicetypeIdent, __gong__toRawStringLiteral(airspacetimeslicetype.Id)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", airspacetimeslicetypeIdent, __gong__toRawStringLiteral(airspacetimeslicetype.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.Interpretation = %s", airspacetimeslicetypeIdent, __gong__toRawStringLiteral(airspacetimeslicetype.Interpretation)))
			values.WriteString(fmt.Sprintf("\n\t%s.SequenceNumber = %d", airspacetimeslicetypeIdent, airspacetimeslicetype.SequenceNumber))
			values.WriteString(fmt.Sprintf("\n\t%s.CorrectionNumber = %d", airspacetimeslicetypeIdent, airspacetimeslicetype.CorrectionNumber))
			if airspacetimeslicetype.Identifier != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := airspacetimeslicetype.Identifier.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", airspacetimeslicetypeIdent, targetIdent))
			}
			for _, elem := range airspacetimeslicetype.NameXSD {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.NameXSD = append(%s.NameXSD, %s)", airspacetimeslicetypeIdent, airspacetimeslicetypeIdent, targetIdent))
			}
			if airspacetimeslicetype.ValidTime != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := airspacetimeslicetype.ValidTime.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ValidTime = %s", airspacetimeslicetypeIdent, targetIdent))
			}
			if airspacetimeslicetype.TimeSliceMetadata != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := airspacetimeslicetype.TimeSliceMetadata.GongGetIdentifier(stage.AixmabstractgmlobjecttypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.TimeSliceMetadata = %s", airspacetimeslicetypeIdent, targetIdent))
			}
			if airspacetimeslicetype.FeatureLifetime != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := airspacetimeslicetype.FeatureLifetime.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.FeatureLifetime = %s", airspacetimeslicetypeIdent, targetIdent))
			}
			if airspacetimeslicetype.Type_XSD != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := airspacetimeslicetype.Type_XSD.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Type_XSD = %s", airspacetimeslicetypeIdent, targetIdent))
			}
			if airspacetimeslicetype.Designator != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := airspacetimeslicetype.Designator.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Designator = %s", airspacetimeslicetypeIdent, targetIdent))
			}
			if airspacetimeslicetype.LocalType != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := airspacetimeslicetype.LocalType.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.LocalType = %s", airspacetimeslicetypeIdent, targetIdent))
			}
			if airspacetimeslicetype.DesignatorICAO != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := airspacetimeslicetype.DesignatorICAO.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.DesignatorICAO = %s", airspacetimeslicetypeIdent, targetIdent))
			}
			if airspacetimeslicetype.ControlType != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := airspacetimeslicetype.ControlType.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ControlType = %s", airspacetimeslicetypeIdent, targetIdent))
			}
			if airspacetimeslicetype.UpperLowerSeparation != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := airspacetimeslicetype.UpperLowerSeparation.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.UpperLowerSeparation = %s", airspacetimeslicetypeIdent, targetIdent))
			}
			for _, elem := range airspacetimeslicetype.Class {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Class = append(%s.Class, %s)", airspacetimeslicetypeIdent, airspacetimeslicetypeIdent, targetIdent))
			}
			if airspacetimeslicetype.ProtectedRoute != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := airspacetimeslicetype.ProtectedRoute.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ProtectedRoute = %s", airspacetimeslicetypeIdent, targetIdent))
			}
			for _, elem := range airspacetimeslicetype.GeometryComponent {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.GeometryComponent = append(%s.GeometryComponent, %s)", airspacetimeslicetypeIdent, airspacetimeslicetypeIdent, targetIdent))
			}
			for _, elem := range airspacetimeslicetype.Activation {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Activation = append(%s.Activation, %s)", airspacetimeslicetypeIdent, airspacetimeslicetypeIdent, targetIdent))
			}
			for _, elem := range airspacetimeslicetype.Annotation {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Annotation = append(%s.Annotation, %s)", airspacetimeslicetypeIdent, airspacetimeslicetypeIdent, targetIdent))
			}
			for _, elem := range airspacetimeslicetype.Extension {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Extension = append(%s.Extension, %s)", airspacetimeslicetypeIdent, airspacetimeslicetypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, airspacetype := range __gong__sortStageSetInstances(stage.AirspaceTypes, stage.AirspaceType_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			airspacetypeIdent := airspacetype.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.AirspaceType{Name: %s}).Stage(stage)", airspacetypeIdent, __gong__toRawStringLiteral(airspacetype.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", airspacetypeIdent, __gong__toRawStringLiteral(airspacetype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", airspacetypeIdent, __gong__toRawStringLiteral(airspacetype.Id)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", airspacetypeIdent, __gong__toRawStringLiteral(airspacetype.Description)))
			if airspacetype.Identifier != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := airspacetype.Identifier.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", airspacetypeIdent, targetIdent))
			}
			for _, elem := range airspacetype.NameXSD {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.NameXSD = append(%s.NameXSD, %s)", airspacetypeIdent, airspacetypeIdent, targetIdent))
			}
			if airspacetype.BoundedBy != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := airspacetype.BoundedBy.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.BoundedBy = %s", airspacetypeIdent, targetIdent))
			}
			if airspacetype.FeatureMetadata != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := airspacetype.FeatureMetadata.GongGetIdentifier(stage.AixmabstractgmlobjecttypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.FeatureMetadata = %s", airspacetypeIdent, targetIdent))
			}
			for _, elem := range airspacetype.TimeSlice {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.TimeSlice = append(%s.TimeSlice, %s)", airspacetypeIdent, airspacetypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, airspacevolumedependencypropertytype := range __gong__sortStageSetInstances(stage.AirspaceVolumeDependencyPropertyTypes, stage.AirspaceVolumeDependencyPropertyType_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			airspacevolumedependencypropertytypeIdent := airspacevolumedependencypropertytype.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.AirspaceVolumeDependencyPropertyType{Name: %s}).Stage(stage)", airspacevolumedependencypropertytypeIdent, __gong__toRawStringLiteral(airspacevolumedependencypropertytype.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", airspacevolumedependencypropertytypeIdent, __gong__toRawStringLiteral(airspacevolumedependencypropertytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", airspacevolumedependencypropertytypeIdent, __gong__toRawStringLiteral(airspacevolumedependencypropertytype.NilReason)))
			if airspacevolumedependencypropertytype.AirspaceVolumeDependency != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := airspacevolumedependencypropertytype.AirspaceVolumeDependency.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.AirspaceVolumeDependency = %s", airspacevolumedependencypropertytypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, airspacevolumedependencytype := range __gong__sortStageSetInstances(stage.AirspaceVolumeDependencyTypes, stage.AirspaceVolumeDependencyType_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			airspacevolumedependencytypeIdent := airspacevolumedependencytype.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.AirspaceVolumeDependencyType{Name: %s}).Stage(stage)", airspacevolumedependencytypeIdent, __gong__toRawStringLiteral(airspacevolumedependencytype.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", airspacevolumedependencytypeIdent, __gong__toRawStringLiteral(airspacevolumedependencytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", airspacevolumedependencytypeIdent, __gong__toRawStringLiteral(airspacevolumedependencytype.Id)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", airspacevolumedependencytypeIdent, __gong__toRawStringLiteral(airspacevolumedependencytype.Description)))
			if airspacevolumedependencytype.Identifier != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := airspacevolumedependencytype.Identifier.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", airspacevolumedependencytypeIdent, targetIdent))
			}
			for _, elem := range airspacevolumedependencytype.NameXSD {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.NameXSD = append(%s.NameXSD, %s)", airspacevolumedependencytypeIdent, airspacevolumedependencytypeIdent, targetIdent))
			}
			if airspacevolumedependencytype.Dependency != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := airspacevolumedependencytype.Dependency.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Dependency = %s", airspacevolumedependencytypeIdent, targetIdent))
			}
			for _, elem := range airspacevolumedependencytype.Annotation {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Annotation = append(%s.Annotation, %s)", airspacevolumedependencytypeIdent, airspacevolumedependencytypeIdent, targetIdent))
			}
			if airspacevolumedependencytype.TheAirspace != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := airspacevolumedependencytype.TheAirspace.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.TheAirspace = %s", airspacevolumedependencytypeIdent, targetIdent))
			}
			for _, elem := range airspacevolumedependencytype.Extension {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Extension = append(%s.Extension, %s)", airspacevolumedependencytypeIdent, airspacevolumedependencytypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, airspacevolumepropertytype := range __gong__sortStageSetInstances(stage.AirspaceVolumePropertyTypes, stage.AirspaceVolumePropertyType_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			airspacevolumepropertytypeIdent := airspacevolumepropertytype.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.AirspaceVolumePropertyType{Name: %s}).Stage(stage)", airspacevolumepropertytypeIdent, __gong__toRawStringLiteral(airspacevolumepropertytype.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", airspacevolumepropertytypeIdent, __gong__toRawStringLiteral(airspacevolumepropertytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", airspacevolumepropertytypeIdent, __gong__toRawStringLiteral(airspacevolumepropertytype.NilReason)))
			if airspacevolumepropertytype.AirspaceVolume != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := airspacevolumepropertytype.AirspaceVolume.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.AirspaceVolume = %s", airspacevolumepropertytypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, airspacevolumetype := range __gong__sortStageSetInstances(stage.AirspaceVolumeTypes, stage.AirspaceVolumeType_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			airspacevolumetypeIdent := airspacevolumetype.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.AirspaceVolumeType{Name: %s}).Stage(stage)", airspacevolumetypeIdent, __gong__toRawStringLiteral(airspacevolumetype.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", airspacevolumetypeIdent, __gong__toRawStringLiteral(airspacevolumetype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", airspacevolumetypeIdent, __gong__toRawStringLiteral(airspacevolumetype.Id)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", airspacevolumetypeIdent, __gong__toRawStringLiteral(airspacevolumetype.Description)))
			if airspacevolumetype.Identifier != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := airspacevolumetype.Identifier.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", airspacevolumetypeIdent, targetIdent))
			}
			for _, elem := range airspacevolumetype.NameXSD {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.NameXSD = append(%s.NameXSD, %s)", airspacevolumetypeIdent, airspacevolumetypeIdent, targetIdent))
			}
			if airspacevolumetype.UpperLimit != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := airspacevolumetype.UpperLimit.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.UpperLimit = %s", airspacevolumetypeIdent, targetIdent))
			}
			if airspacevolumetype.UpperLimitReference != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := airspacevolumetype.UpperLimitReference.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.UpperLimitReference = %s", airspacevolumetypeIdent, targetIdent))
			}
			if airspacevolumetype.MaximumLimit != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := airspacevolumetype.MaximumLimit.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.MaximumLimit = %s", airspacevolumetypeIdent, targetIdent))
			}
			if airspacevolumetype.MaximumLimitReference != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := airspacevolumetype.MaximumLimitReference.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.MaximumLimitReference = %s", airspacevolumetypeIdent, targetIdent))
			}
			if airspacevolumetype.LowerLimit != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := airspacevolumetype.LowerLimit.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.LowerLimit = %s", airspacevolumetypeIdent, targetIdent))
			}
			if airspacevolumetype.LowerLimitReference != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := airspacevolumetype.LowerLimitReference.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.LowerLimitReference = %s", airspacevolumetypeIdent, targetIdent))
			}
			if airspacevolumetype.MinimumLimit != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := airspacevolumetype.MinimumLimit.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.MinimumLimit = %s", airspacevolumetypeIdent, targetIdent))
			}
			if airspacevolumetype.MinimumLimitReference != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := airspacevolumetype.MinimumLimitReference.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.MinimumLimitReference = %s", airspacevolumetypeIdent, targetIdent))
			}
			if airspacevolumetype.Width != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := airspacevolumetype.Width.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Width = %s", airspacevolumetypeIdent, targetIdent))
			}
			if airspacevolumetype.HorizontalProjection != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := airspacevolumetype.HorizontalProjection.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.HorizontalProjection = %s", airspacevolumetypeIdent, targetIdent))
			}
			if airspacevolumetype.Centreline != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := airspacevolumetype.Centreline.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Centreline = %s", airspacevolumetypeIdent, targetIdent))
			}
			if airspacevolumetype.ContributorAirspace != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := airspacevolumetype.ContributorAirspace.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ContributorAirspace = %s", airspacevolumetypeIdent, targetIdent))
			}
			for _, elem := range airspacevolumetype.Annotation {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Annotation = append(%s.Annotation, %s)", airspacevolumetypeIdent, airspacevolumetypeIdent, targetIdent))
			}
			for _, elem := range airspacevolumetype.Extension {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Extension = append(%s.Extension, %s)", airspacevolumetypeIdent, airspacevolumetypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, authorityforairspacetimeslicepropertytype := range __gong__sortStageSetInstances(stage.AuthorityForAirspaceTimeSlicePropertyTypes, stage.AuthorityForAirspaceTimeSlicePropertyType_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			authorityforairspacetimeslicepropertytypeIdent := authorityforairspacetimeslicepropertytype.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.AuthorityForAirspaceTimeSlicePropertyType{Name: %s}).Stage(stage)", authorityforairspacetimeslicepropertytypeIdent, __gong__toRawStringLiteral(authorityforairspacetimeslicepropertytype.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", authorityforairspacetimeslicepropertytypeIdent, __gong__toRawStringLiteral(authorityforairspacetimeslicepropertytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Owns = %t", authorityforairspacetimeslicepropertytypeIdent, authorityforairspacetimeslicepropertytype.Owns))
			if authorityforairspacetimeslicepropertytype.AuthorityForAirspaceTimeSlice != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := authorityforairspacetimeslicepropertytype.AuthorityForAirspaceTimeSlice.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.AuthorityForAirspaceTimeSlice = %s", authorityforairspacetimeslicepropertytypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, authorityforairspacetimeslicetype := range __gong__sortStageSetInstances(stage.AuthorityForAirspaceTimeSliceTypes, stage.AuthorityForAirspaceTimeSliceType_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			authorityforairspacetimeslicetypeIdent := authorityforairspacetimeslicetype.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.AuthorityForAirspaceTimeSliceType{Name: %s}).Stage(stage)", authorityforairspacetimeslicetypeIdent, __gong__toRawStringLiteral(authorityforairspacetimeslicetype.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", authorityforairspacetimeslicetypeIdent, __gong__toRawStringLiteral(authorityforairspacetimeslicetype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", authorityforairspacetimeslicetypeIdent, __gong__toRawStringLiteral(authorityforairspacetimeslicetype.Id)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", authorityforairspacetimeslicetypeIdent, __gong__toRawStringLiteral(authorityforairspacetimeslicetype.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.Interpretation = %s", authorityforairspacetimeslicetypeIdent, __gong__toRawStringLiteral(authorityforairspacetimeslicetype.Interpretation)))
			values.WriteString(fmt.Sprintf("\n\t%s.SequenceNumber = %d", authorityforairspacetimeslicetypeIdent, authorityforairspacetimeslicetype.SequenceNumber))
			values.WriteString(fmt.Sprintf("\n\t%s.CorrectionNumber = %d", authorityforairspacetimeslicetypeIdent, authorityforairspacetimeslicetype.CorrectionNumber))
			if authorityforairspacetimeslicetype.Identifier != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := authorityforairspacetimeslicetype.Identifier.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", authorityforairspacetimeslicetypeIdent, targetIdent))
			}
			for _, elem := range authorityforairspacetimeslicetype.NameXSD {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.NameXSD = append(%s.NameXSD, %s)", authorityforairspacetimeslicetypeIdent, authorityforairspacetimeslicetypeIdent, targetIdent))
			}
			if authorityforairspacetimeslicetype.ValidTime != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := authorityforairspacetimeslicetype.ValidTime.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ValidTime = %s", authorityforairspacetimeslicetypeIdent, targetIdent))
			}
			if authorityforairspacetimeslicetype.TimeSliceMetadata != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := authorityforairspacetimeslicetype.TimeSliceMetadata.GongGetIdentifier(stage.AixmabstractgmlobjecttypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.TimeSliceMetadata = %s", authorityforairspacetimeslicetypeIdent, targetIdent))
			}
			if authorityforairspacetimeslicetype.FeatureLifetime != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := authorityforairspacetimeslicetype.FeatureLifetime.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.FeatureLifetime = %s", authorityforairspacetimeslicetypeIdent, targetIdent))
			}
			if authorityforairspacetimeslicetype.Type_XSD != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := authorityforairspacetimeslicetype.Type_XSD.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Type_XSD = %s", authorityforairspacetimeslicetypeIdent, targetIdent))
			}
			if authorityforairspacetimeslicetype.ResponsibleOrganisation != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := authorityforairspacetimeslicetype.ResponsibleOrganisation.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ResponsibleOrganisation = %s", authorityforairspacetimeslicetypeIdent, targetIdent))
			}
			if authorityforairspacetimeslicetype.AssignedAirspace != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := authorityforairspacetimeslicetype.AssignedAirspace.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.AssignedAirspace = %s", authorityforairspacetimeslicetypeIdent, targetIdent))
			}
			for _, elem := range authorityforairspacetimeslicetype.Annotation {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Annotation = append(%s.Annotation, %s)", authorityforairspacetimeslicetypeIdent, authorityforairspacetimeslicetypeIdent, targetIdent))
			}
			for _, elem := range authorityforairspacetimeslicetype.Extension {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Extension = append(%s.Extension, %s)", authorityforairspacetimeslicetypeIdent, authorityforairspacetimeslicetypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, authorityforairspacetype := range __gong__sortStageSetInstances(stage.AuthorityForAirspaceTypes, stage.AuthorityForAirspaceType_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			authorityforairspacetypeIdent := authorityforairspacetype.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.AuthorityForAirspaceType{Name: %s}).Stage(stage)", authorityforairspacetypeIdent, __gong__toRawStringLiteral(authorityforairspacetype.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", authorityforairspacetypeIdent, __gong__toRawStringLiteral(authorityforairspacetype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", authorityforairspacetypeIdent, __gong__toRawStringLiteral(authorityforairspacetype.Id)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", authorityforairspacetypeIdent, __gong__toRawStringLiteral(authorityforairspacetype.Description)))
			if authorityforairspacetype.Identifier != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := authorityforairspacetype.Identifier.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", authorityforairspacetypeIdent, targetIdent))
			}
			for _, elem := range authorityforairspacetype.NameXSD {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.NameXSD = append(%s.NameXSD, %s)", authorityforairspacetypeIdent, authorityforairspacetypeIdent, targetIdent))
			}
			if authorityforairspacetype.BoundedBy != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := authorityforairspacetype.BoundedBy.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.BoundedBy = %s", authorityforairspacetypeIdent, targetIdent))
			}
			if authorityforairspacetype.FeatureMetadata != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := authorityforairspacetype.FeatureMetadata.GongGetIdentifier(stage.AixmabstractgmlobjecttypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.FeatureMetadata = %s", authorityforairspacetypeIdent, targetIdent))
			}
			for _, elem := range authorityforairspacetype.TimeSlice {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.TimeSlice = append(%s.TimeSlice, %s)", authorityforairspacetypeIdent, authorityforairspacetypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, curvepropertytype := range __gong__sortStageSetInstances(stage.CurvePropertyTypes, stage.CurvePropertyType_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			curvepropertytypeIdent := curvepropertytype.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.CurvePropertyType{Name: %s}).Stage(stage)", curvepropertytypeIdent, __gong__toRawStringLiteral(curvepropertytype.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", curvepropertytypeIdent, __gong__toRawStringLiteral(curvepropertytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", curvepropertytypeIdent, __gong__toRawStringLiteral(curvepropertytype.NilReason)))
			if curvepropertytype.Curve != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := curvepropertytype.Curve.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Curve = %s", curvepropertytypeIdent, targetIdent))
			}
			if curvepropertytype.ElevatedCurve != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := curvepropertytype.ElevatedCurve.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ElevatedCurve = %s", curvepropertytypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, curvetype := range __gong__sortStageSetInstances(stage.CurveTypes, stage.CurveType_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			curvetypeIdent := curvetype.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.CurveType{Name: %s}).Stage(stage)", curvetypeIdent, __gong__toRawStringLiteral(curvetype.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", curvetypeIdent, __gong__toRawStringLiteral(curvetype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", curvetypeIdent, __gong__toRawStringLiteral(curvetype.Id)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", curvetypeIdent, __gong__toRawStringLiteral(curvetype.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.SrsName = %s", curvetypeIdent, __gong__toRawStringLiteral(curvetype.SrsName)))
			if curvetype.Identifier != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := curvetype.Identifier.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", curvetypeIdent, targetIdent))
			}
			for _, elem := range curvetype.NameXSD {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.NameXSD = append(%s.NameXSD, %s)", curvetypeIdent, curvetypeIdent, targetIdent))
			}
			if curvetype.Segments != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := curvetype.Segments.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Segments = %s", curvetypeIdent, targetIdent))
			}
			if curvetype.HorizontalAccuracy != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := curvetype.HorizontalAccuracy.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.HorizontalAccuracy = %s", curvetypeIdent, targetIdent))
			}
			for _, elem := range curvetype.Annotation {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Annotation = append(%s.Annotation, %s)", curvetypeIdent, curvetypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, elevatedcurvetype := range __gong__sortStageSetInstances(stage.ElevatedCurveTypes, stage.ElevatedCurveType_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			elevatedcurvetypeIdent := elevatedcurvetype.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.ElevatedCurveType{Name: %s}).Stage(stage)", elevatedcurvetypeIdent, __gong__toRawStringLiteral(elevatedcurvetype.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", elevatedcurvetypeIdent, __gong__toRawStringLiteral(elevatedcurvetype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", elevatedcurvetypeIdent, __gong__toRawStringLiteral(elevatedcurvetype.Id)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", elevatedcurvetypeIdent, __gong__toRawStringLiteral(elevatedcurvetype.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.SrsName = %s", elevatedcurvetypeIdent, __gong__toRawStringLiteral(elevatedcurvetype.SrsName)))
			if elevatedcurvetype.Identifier != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elevatedcurvetype.Identifier.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", elevatedcurvetypeIdent, targetIdent))
			}
			for _, elem := range elevatedcurvetype.NameXSD {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.NameXSD = append(%s.NameXSD, %s)", elevatedcurvetypeIdent, elevatedcurvetypeIdent, targetIdent))
			}
			if elevatedcurvetype.Segments != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elevatedcurvetype.Segments.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Segments = %s", elevatedcurvetypeIdent, targetIdent))
			}
			if elevatedcurvetype.HorizontalAccuracy != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elevatedcurvetype.HorizontalAccuracy.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.HorizontalAccuracy = %s", elevatedcurvetypeIdent, targetIdent))
			}
			for _, elem := range elevatedcurvetype.Annotation {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Annotation = append(%s.Annotation, %s)", elevatedcurvetypeIdent, elevatedcurvetypeIdent, targetIdent))
			}
			if elevatedcurvetype.Elevation != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elevatedcurvetype.Elevation.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Elevation = %s", elevatedcurvetypeIdent, targetIdent))
			}
			if elevatedcurvetype.GeoidUndulation != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elevatedcurvetype.GeoidUndulation.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.GeoidUndulation = %s", elevatedcurvetypeIdent, targetIdent))
			}
			if elevatedcurvetype.VerticalDatum != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elevatedcurvetype.VerticalDatum.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.VerticalDatum = %s", elevatedcurvetypeIdent, targetIdent))
			}
			if elevatedcurvetype.VerticalAccuracy != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elevatedcurvetype.VerticalAccuracy.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.VerticalAccuracy = %s", elevatedcurvetypeIdent, targetIdent))
			}
			for _, elem := range elevatedcurvetype.Extension {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Extension = append(%s.Extension, %s)", elevatedcurvetypeIdent, elevatedcurvetypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, elevatedsurfacetype := range __gong__sortStageSetInstances(stage.ElevatedSurfaceTypes, stage.ElevatedSurfaceType_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			elevatedsurfacetypeIdent := elevatedsurfacetype.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.ElevatedSurfaceType{Name: %s}).Stage(stage)", elevatedsurfacetypeIdent, __gong__toRawStringLiteral(elevatedsurfacetype.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", elevatedsurfacetypeIdent, __gong__toRawStringLiteral(elevatedsurfacetype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", elevatedsurfacetypeIdent, __gong__toRawStringLiteral(elevatedsurfacetype.Id)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", elevatedsurfacetypeIdent, __gong__toRawStringLiteral(elevatedsurfacetype.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.SrsName = %s", elevatedsurfacetypeIdent, __gong__toRawStringLiteral(elevatedsurfacetype.SrsName)))
			if elevatedsurfacetype.Identifier != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elevatedsurfacetype.Identifier.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", elevatedsurfacetypeIdent, targetIdent))
			}
			for _, elem := range elevatedsurfacetype.NameXSD {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.NameXSD = append(%s.NameXSD, %s)", elevatedsurfacetypeIdent, elevatedsurfacetypeIdent, targetIdent))
			}
			if elevatedsurfacetype.Patches != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elevatedsurfacetype.Patches.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Patches = %s", elevatedsurfacetypeIdent, targetIdent))
			}
			if elevatedsurfacetype.HorizontalAccuracy != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elevatedsurfacetype.HorizontalAccuracy.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.HorizontalAccuracy = %s", elevatedsurfacetypeIdent, targetIdent))
			}
			for _, elem := range elevatedsurfacetype.Annotation {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Annotation = append(%s.Annotation, %s)", elevatedsurfacetypeIdent, elevatedsurfacetypeIdent, targetIdent))
			}
			if elevatedsurfacetype.Elevation != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elevatedsurfacetype.Elevation.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Elevation = %s", elevatedsurfacetypeIdent, targetIdent))
			}
			if elevatedsurfacetype.GeoidUndulation != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elevatedsurfacetype.GeoidUndulation.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.GeoidUndulation = %s", elevatedsurfacetypeIdent, targetIdent))
			}
			if elevatedsurfacetype.VerticalDatum != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elevatedsurfacetype.VerticalDatum.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.VerticalDatum = %s", elevatedsurfacetypeIdent, targetIdent))
			}
			if elevatedsurfacetype.VerticalAccuracy != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elevatedsurfacetype.VerticalAccuracy.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.VerticalAccuracy = %s", elevatedsurfacetypeIdent, targetIdent))
			}
			for _, elem := range elevatedsurfacetype.Extension {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Extension = append(%s.Extension, %s)", elevatedsurfacetypeIdent, elevatedsurfacetypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, geobordertimeslicepropertytype := range __gong__sortStageSetInstances(stage.GeoBorderTimeSlicePropertyTypes, stage.GeoBorderTimeSlicePropertyType_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			geobordertimeslicepropertytypeIdent := geobordertimeslicepropertytype.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.GeoBorderTimeSlicePropertyType{Name: %s}).Stage(stage)", geobordertimeslicepropertytypeIdent, __gong__toRawStringLiteral(geobordertimeslicepropertytype.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", geobordertimeslicepropertytypeIdent, __gong__toRawStringLiteral(geobordertimeslicepropertytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Owns = %t", geobordertimeslicepropertytypeIdent, geobordertimeslicepropertytype.Owns))
			if geobordertimeslicepropertytype.GeoBorderTimeSlice != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := geobordertimeslicepropertytype.GeoBorderTimeSlice.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.GeoBorderTimeSlice = %s", geobordertimeslicepropertytypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, geobordertimeslicetype := range __gong__sortStageSetInstances(stage.GeoBorderTimeSliceTypes, stage.GeoBorderTimeSliceType_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			geobordertimeslicetypeIdent := geobordertimeslicetype.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.GeoBorderTimeSliceType{Name: %s}).Stage(stage)", geobordertimeslicetypeIdent, __gong__toRawStringLiteral(geobordertimeslicetype.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", geobordertimeslicetypeIdent, __gong__toRawStringLiteral(geobordertimeslicetype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", geobordertimeslicetypeIdent, __gong__toRawStringLiteral(geobordertimeslicetype.Id)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", geobordertimeslicetypeIdent, __gong__toRawStringLiteral(geobordertimeslicetype.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.Interpretation = %s", geobordertimeslicetypeIdent, __gong__toRawStringLiteral(geobordertimeslicetype.Interpretation)))
			values.WriteString(fmt.Sprintf("\n\t%s.SequenceNumber = %d", geobordertimeslicetypeIdent, geobordertimeslicetype.SequenceNumber))
			values.WriteString(fmt.Sprintf("\n\t%s.CorrectionNumber = %d", geobordertimeslicetypeIdent, geobordertimeslicetype.CorrectionNumber))
			if geobordertimeslicetype.Identifier != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := geobordertimeslicetype.Identifier.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", geobordertimeslicetypeIdent, targetIdent))
			}
			for _, elem := range geobordertimeslicetype.NameXSD {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.NameXSD = append(%s.NameXSD, %s)", geobordertimeslicetypeIdent, geobordertimeslicetypeIdent, targetIdent))
			}
			if geobordertimeslicetype.ValidTime != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := geobordertimeslicetype.ValidTime.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ValidTime = %s", geobordertimeslicetypeIdent, targetIdent))
			}
			if geobordertimeslicetype.TimeSliceMetadata != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := geobordertimeslicetype.TimeSliceMetadata.GongGetIdentifier(stage.AixmabstractgmlobjecttypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.TimeSliceMetadata = %s", geobordertimeslicetypeIdent, targetIdent))
			}
			if geobordertimeslicetype.FeatureLifetime != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := geobordertimeslicetype.FeatureLifetime.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.FeatureLifetime = %s", geobordertimeslicetypeIdent, targetIdent))
			}
			if geobordertimeslicetype.Type_XSD != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := geobordertimeslicetype.Type_XSD.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Type_XSD = %s", geobordertimeslicetypeIdent, targetIdent))
			}
			if geobordertimeslicetype.Border != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := geobordertimeslicetype.Border.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Border = %s", geobordertimeslicetypeIdent, targetIdent))
			}
			for _, elem := range geobordertimeslicetype.Annotation {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Annotation = append(%s.Annotation, %s)", geobordertimeslicetypeIdent, geobordertimeslicetypeIdent, targetIdent))
			}
			for _, elem := range geobordertimeslicetype.Extension {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Extension = append(%s.Extension, %s)", geobordertimeslicetypeIdent, geobordertimeslicetypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, geobordertype := range __gong__sortStageSetInstances(stage.GeoBorderTypes, stage.GeoBorderType_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			geobordertypeIdent := geobordertype.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.GeoBorderType{Name: %s}).Stage(stage)", geobordertypeIdent, __gong__toRawStringLiteral(geobordertype.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", geobordertypeIdent, __gong__toRawStringLiteral(geobordertype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", geobordertypeIdent, __gong__toRawStringLiteral(geobordertype.Id)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", geobordertypeIdent, __gong__toRawStringLiteral(geobordertype.Description)))
			if geobordertype.Identifier != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := geobordertype.Identifier.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", geobordertypeIdent, targetIdent))
			}
			for _, elem := range geobordertype.NameXSD {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.NameXSD = append(%s.NameXSD, %s)", geobordertypeIdent, geobordertypeIdent, targetIdent))
			}
			if geobordertype.BoundedBy != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := geobordertype.BoundedBy.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.BoundedBy = %s", geobordertypeIdent, targetIdent))
			}
			if geobordertype.FeatureMetadata != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := geobordertype.FeatureMetadata.GongGetIdentifier(stage.AixmabstractgmlobjecttypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.FeatureMetadata = %s", geobordertypeIdent, targetIdent))
			}
			for _, elem := range geobordertype.TimeSlice {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.TimeSlice = append(%s.TimeSlice, %s)", geobordertypeIdent, geobordertypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, linguisticnotepropertytype := range __gong__sortStageSetInstances(stage.LinguisticNotePropertyTypes, stage.LinguisticNotePropertyType_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			linguisticnotepropertytypeIdent := linguisticnotepropertytype.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.LinguisticNotePropertyType{Name: %s}).Stage(stage)", linguisticnotepropertytypeIdent, __gong__toRawStringLiteral(linguisticnotepropertytype.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", linguisticnotepropertytypeIdent, __gong__toRawStringLiteral(linguisticnotepropertytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", linguisticnotepropertytypeIdent, __gong__toRawStringLiteral(linguisticnotepropertytype.NilReason)))
			if linguisticnotepropertytype.LinguisticNote != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := linguisticnotepropertytype.LinguisticNote.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.LinguisticNote = %s", linguisticnotepropertytypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, linguisticnotetype := range __gong__sortStageSetInstances(stage.LinguisticNoteTypes, stage.LinguisticNoteType_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			linguisticnotetypeIdent := linguisticnotetype.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.LinguisticNoteType{Name: %s}).Stage(stage)", linguisticnotetypeIdent, __gong__toRawStringLiteral(linguisticnotetype.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", linguisticnotetypeIdent, __gong__toRawStringLiteral(linguisticnotetype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", linguisticnotetypeIdent, __gong__toRawStringLiteral(linguisticnotetype.Id)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", linguisticnotetypeIdent, __gong__toRawStringLiteral(linguisticnotetype.Description)))
			if linguisticnotetype.Identifier != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := linguisticnotetype.Identifier.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", linguisticnotetypeIdent, targetIdent))
			}
			for _, elem := range linguisticnotetype.NameXSD {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.NameXSD = append(%s.NameXSD, %s)", linguisticnotetypeIdent, linguisticnotetypeIdent, targetIdent))
			}
			if linguisticnotetype.Note != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := linguisticnotetype.Note.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Note = %s", linguisticnotetypeIdent, targetIdent))
			}
			for _, elem := range linguisticnotetype.Extension {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Extension = append(%s.Extension, %s)", linguisticnotetypeIdent, linguisticnotetypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, notepropertytype := range __gong__sortStageSetInstances(stage.NotePropertyTypes, stage.NotePropertyType_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			notepropertytypeIdent := notepropertytype.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.NotePropertyType{Name: %s}).Stage(stage)", notepropertytypeIdent, __gong__toRawStringLiteral(notepropertytype.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", notepropertytypeIdent, __gong__toRawStringLiteral(notepropertytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", notepropertytypeIdent, __gong__toRawStringLiteral(notepropertytype.NilReason)))
			if notepropertytype.Note != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := notepropertytype.Note.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Note = %s", notepropertytypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, notetype := range __gong__sortStageSetInstances(stage.NoteTypes, stage.NoteType_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			notetypeIdent := notetype.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.NoteType{Name: %s}).Stage(stage)", notetypeIdent, __gong__toRawStringLiteral(notetype.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", notetypeIdent, __gong__toRawStringLiteral(notetype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", notetypeIdent, __gong__toRawStringLiteral(notetype.Id)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", notetypeIdent, __gong__toRawStringLiteral(notetype.Description)))
			if notetype.Identifier != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := notetype.Identifier.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", notetypeIdent, targetIdent))
			}
			for _, elem := range notetype.NameXSD {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.NameXSD = append(%s.NameXSD, %s)", notetypeIdent, notetypeIdent, targetIdent))
			}
			if notetype.PropertyName != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := notetype.PropertyName.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.PropertyName = %s", notetypeIdent, targetIdent))
			}
			if notetype.Purpose != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := notetype.Purpose.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Purpose = %s", notetypeIdent, targetIdent))
			}
			for _, elem := range notetype.TranslatedNote {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.TranslatedNote = append(%s.TranslatedNote, %s)", notetypeIdent, notetypeIdent, targetIdent))
			}
			for _, elem := range notetype.Extension {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Extension = append(%s.Extension, %s)", notetypeIdent, notetypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, organisationauthoritypropertytype := range __gong__sortStageSetInstances(stage.OrganisationAuthorityPropertyTypes, stage.OrganisationAuthorityPropertyType_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			organisationauthoritypropertytypeIdent := organisationauthoritypropertytype.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.OrganisationAuthorityPropertyType{Name: %s}).Stage(stage)", organisationauthoritypropertytypeIdent, __gong__toRawStringLiteral(organisationauthoritypropertytype.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", organisationauthoritypropertytypeIdent, __gong__toRawStringLiteral(organisationauthoritypropertytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Owns = %t", organisationauthoritypropertytypeIdent, organisationauthoritypropertytype.Owns))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", organisationauthoritypropertytypeIdent, __gong__toRawStringLiteral(organisationauthoritypropertytype.NilReason)))
			values.WriteString(fmt.Sprintf("\n\t%s.Type_XSD = %s", organisationauthoritypropertytypeIdent, __gong__toRawStringLiteral(organisationauthoritypropertytype.Type_XSD)))
			values.WriteString(fmt.Sprintf("\n\t%s.Href = %s", organisationauthoritypropertytypeIdent, __gong__toRawStringLiteral(organisationauthoritypropertytype.Href)))
			values.WriteString(fmt.Sprintf("\n\t%s.Role = %s", organisationauthoritypropertytypeIdent, __gong__toRawStringLiteral(organisationauthoritypropertytype.Role)))
			values.WriteString(fmt.Sprintf("\n\t%s.Arcrole = %s", organisationauthoritypropertytypeIdent, __gong__toRawStringLiteral(organisationauthoritypropertytype.Arcrole)))
			values.WriteString(fmt.Sprintf("\n\t%s.Title = %s", organisationauthoritypropertytypeIdent, __gong__toRawStringLiteral(organisationauthoritypropertytype.Title)))
			values.WriteString(fmt.Sprintf("\n\t%s.Show = %s", organisationauthoritypropertytypeIdent, __gong__toRawStringLiteral(organisationauthoritypropertytype.Show)))
			values.WriteString(fmt.Sprintf("\n\t%s.Actuate = %s", organisationauthoritypropertytypeIdent, __gong__toRawStringLiteral(organisationauthoritypropertytype.Actuate)))
		}
	}
	if stage != nil {
		for _, routepropertytype := range __gong__sortStageSetInstances(stage.RoutePropertyTypes, stage.RoutePropertyType_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			routepropertytypeIdent := routepropertytype.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.RoutePropertyType{Name: %s}).Stage(stage)", routepropertytypeIdent, __gong__toRawStringLiteral(routepropertytype.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", routepropertytypeIdent, __gong__toRawStringLiteral(routepropertytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Owns = %t", routepropertytypeIdent, routepropertytype.Owns))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", routepropertytypeIdent, __gong__toRawStringLiteral(routepropertytype.NilReason)))
			values.WriteString(fmt.Sprintf("\n\t%s.Type_XSD = %s", routepropertytypeIdent, __gong__toRawStringLiteral(routepropertytype.Type_XSD)))
			values.WriteString(fmt.Sprintf("\n\t%s.Href = %s", routepropertytypeIdent, __gong__toRawStringLiteral(routepropertytype.Href)))
			values.WriteString(fmt.Sprintf("\n\t%s.Role = %s", routepropertytypeIdent, __gong__toRawStringLiteral(routepropertytype.Role)))
			values.WriteString(fmt.Sprintf("\n\t%s.Arcrole = %s", routepropertytypeIdent, __gong__toRawStringLiteral(routepropertytype.Arcrole)))
			values.WriteString(fmt.Sprintf("\n\t%s.Title = %s", routepropertytypeIdent, __gong__toRawStringLiteral(routepropertytype.Title)))
			values.WriteString(fmt.Sprintf("\n\t%s.Show = %s", routepropertytypeIdent, __gong__toRawStringLiteral(routepropertytype.Show)))
			values.WriteString(fmt.Sprintf("\n\t%s.Actuate = %s", routepropertytypeIdent, __gong__toRawStringLiteral(routepropertytype.Actuate)))
		}
	}
	if stage != nil {
		for _, standardlevelcolumnpropertytype := range __gong__sortStageSetInstances(stage.StandardLevelColumnPropertyTypes, stage.StandardLevelColumnPropertyType_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			standardlevelcolumnpropertytypeIdent := standardlevelcolumnpropertytype.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.StandardLevelColumnPropertyType{Name: %s}).Stage(stage)", standardlevelcolumnpropertytypeIdent, __gong__toRawStringLiteral(standardlevelcolumnpropertytype.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", standardlevelcolumnpropertytypeIdent, __gong__toRawStringLiteral(standardlevelcolumnpropertytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Owns = %t", standardlevelcolumnpropertytypeIdent, standardlevelcolumnpropertytype.Owns))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", standardlevelcolumnpropertytypeIdent, __gong__toRawStringLiteral(standardlevelcolumnpropertytype.NilReason)))
			values.WriteString(fmt.Sprintf("\n\t%s.Type_XSD = %s", standardlevelcolumnpropertytypeIdent, __gong__toRawStringLiteral(standardlevelcolumnpropertytype.Type_XSD)))
			values.WriteString(fmt.Sprintf("\n\t%s.Href = %s", standardlevelcolumnpropertytypeIdent, __gong__toRawStringLiteral(standardlevelcolumnpropertytype.Href)))
			values.WriteString(fmt.Sprintf("\n\t%s.Role = %s", standardlevelcolumnpropertytypeIdent, __gong__toRawStringLiteral(standardlevelcolumnpropertytype.Role)))
			values.WriteString(fmt.Sprintf("\n\t%s.Arcrole = %s", standardlevelcolumnpropertytypeIdent, __gong__toRawStringLiteral(standardlevelcolumnpropertytype.Arcrole)))
			values.WriteString(fmt.Sprintf("\n\t%s.Title = %s", standardlevelcolumnpropertytypeIdent, __gong__toRawStringLiteral(standardlevelcolumnpropertytype.Title)))
			values.WriteString(fmt.Sprintf("\n\t%s.Show = %s", standardlevelcolumnpropertytypeIdent, __gong__toRawStringLiteral(standardlevelcolumnpropertytype.Show)))
			values.WriteString(fmt.Sprintf("\n\t%s.Actuate = %s", standardlevelcolumnpropertytypeIdent, __gong__toRawStringLiteral(standardlevelcolumnpropertytype.Actuate)))
		}
	}
	if stage != nil {
		for _, surfacepropertytype := range __gong__sortStageSetInstances(stage.SurfacePropertyTypes, stage.SurfacePropertyType_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			surfacepropertytypeIdent := surfacepropertytype.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.SurfacePropertyType{Name: %s}).Stage(stage)", surfacepropertytypeIdent, __gong__toRawStringLiteral(surfacepropertytype.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", surfacepropertytypeIdent, __gong__toRawStringLiteral(surfacepropertytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", surfacepropertytypeIdent, __gong__toRawStringLiteral(surfacepropertytype.NilReason)))
			if surfacepropertytype.Surface != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := surfacepropertytype.Surface.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Surface = %s", surfacepropertytypeIdent, targetIdent))
			}
			if surfacepropertytype.ElevatedSurface != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := surfacepropertytype.ElevatedSurface.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ElevatedSurface = %s", surfacepropertytypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, surfacetype := range __gong__sortStageSetInstances(stage.SurfaceTypes, stage.SurfaceType_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			surfacetypeIdent := surfacetype.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.SurfaceType{Name: %s}).Stage(stage)", surfacetypeIdent, __gong__toRawStringLiteral(surfacetype.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", surfacetypeIdent, __gong__toRawStringLiteral(surfacetype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", surfacetypeIdent, __gong__toRawStringLiteral(surfacetype.Id)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", surfacetypeIdent, __gong__toRawStringLiteral(surfacetype.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.SrsName = %s", surfacetypeIdent, __gong__toRawStringLiteral(surfacetype.SrsName)))
			if surfacetype.Identifier != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := surfacetype.Identifier.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", surfacetypeIdent, targetIdent))
			}
			for _, elem := range surfacetype.NameXSD {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.NameXSD = append(%s.NameXSD, %s)", surfacetypeIdent, surfacetypeIdent, targetIdent))
			}
			if surfacetype.Patches != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := surfacetype.Patches.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Patches = %s", surfacetypeIdent, targetIdent))
			}
			if surfacetype.HorizontalAccuracy != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := surfacetype.HorizontalAccuracy.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.HorizontalAccuracy = %s", surfacetypeIdent, targetIdent))
			}
			for _, elem := range surfacetype.Annotation {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Annotation = append(%s.Annotation, %s)", surfacetypeIdent, surfacetypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, timesheetpropertytype := range __gong__sortStageSetInstances(stage.TimesheetPropertyTypes, stage.TimesheetPropertyType_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			timesheetpropertytypeIdent := timesheetpropertytype.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.TimesheetPropertyType{Name: %s}).Stage(stage)", timesheetpropertytypeIdent, __gong__toRawStringLiteral(timesheetpropertytype.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", timesheetpropertytypeIdent, __gong__toRawStringLiteral(timesheetpropertytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", timesheetpropertytypeIdent, __gong__toRawStringLiteral(timesheetpropertytype.NilReason)))
			if timesheetpropertytype.Timesheet != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := timesheetpropertytype.Timesheet.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Timesheet = %s", timesheetpropertytypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, timesheettype := range __gong__sortStageSetInstances(stage.TimesheetTypes, stage.TimesheetType_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			timesheettypeIdent := timesheettype.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.TimesheetType{Name: %s}).Stage(stage)", timesheettypeIdent, __gong__toRawStringLiteral(timesheettype.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", timesheettypeIdent, __gong__toRawStringLiteral(timesheettype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", timesheettypeIdent, __gong__toRawStringLiteral(timesheettype.Id)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", timesheettypeIdent, __gong__toRawStringLiteral(timesheettype.Description)))
			if timesheettype.Identifier != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := timesheettype.Identifier.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", timesheettypeIdent, targetIdent))
			}
			for _, elem := range timesheettype.NameXSD {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.NameXSD = append(%s.NameXSD, %s)", timesheettypeIdent, timesheettypeIdent, targetIdent))
			}
			if timesheettype.TimeReference != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := timesheettype.TimeReference.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.TimeReference = %s", timesheettypeIdent, targetIdent))
			}
			if timesheettype.StartDate != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := timesheettype.StartDate.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.StartDate = %s", timesheettypeIdent, targetIdent))
			}
			if timesheettype.EndDate != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := timesheettype.EndDate.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.EndDate = %s", timesheettypeIdent, targetIdent))
			}
			if timesheettype.Day != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := timesheettype.Day.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Day = %s", timesheettypeIdent, targetIdent))
			}
			if timesheettype.DayTil != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := timesheettype.DayTil.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.DayTil = %s", timesheettypeIdent, targetIdent))
			}
			if timesheettype.StartTime != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := timesheettype.StartTime.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.StartTime = %s", timesheettypeIdent, targetIdent))
			}
			if timesheettype.StartEvent != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := timesheettype.StartEvent.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.StartEvent = %s", timesheettypeIdent, targetIdent))
			}
			if timesheettype.StartTimeRelativeEvent != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := timesheettype.StartTimeRelativeEvent.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.StartTimeRelativeEvent = %s", timesheettypeIdent, targetIdent))
			}
			if timesheettype.StartEventInterpretation != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := timesheettype.StartEventInterpretation.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.StartEventInterpretation = %s", timesheettypeIdent, targetIdent))
			}
			if timesheettype.EndTime != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := timesheettype.EndTime.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.EndTime = %s", timesheettypeIdent, targetIdent))
			}
			if timesheettype.EndEvent != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := timesheettype.EndEvent.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.EndEvent = %s", timesheettypeIdent, targetIdent))
			}
			if timesheettype.EndTimeRelativeEvent != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := timesheettype.EndTimeRelativeEvent.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.EndTimeRelativeEvent = %s", timesheettypeIdent, targetIdent))
			}
			if timesheettype.EndEventInterpretation != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := timesheettype.EndEventInterpretation.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.EndEventInterpretation = %s", timesheettypeIdent, targetIdent))
			}
			if timesheettype.DaylightSavingAdjust != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := timesheettype.DaylightSavingAdjust.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.DaylightSavingAdjust = %s", timesheettypeIdent, targetIdent))
			}
			if timesheettype.Excluded != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := timesheettype.Excluded.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Excluded = %s", timesheettypeIdent, targetIdent))
			}
			for _, elem := range timesheettype.Annotation {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Annotation = append(%s.Annotation, %s)", timesheettypeIdent, timesheettypeIdent, targetIdent))
			}
			for _, elem := range timesheettype.Extension {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Extension = append(%s.Extension, %s)", timesheettypeIdent, timesheettypeIdent, targetIdent))
			}
		}
	}

	var goModuleVersion string
	if buildInfo, ok := debug.ReadBuildInfo(); ok {
		goModuleVersion = buildInfo.Main.Version
	}

	goModuleVersionWithoutDirty := strings.ReplaceAll(goModuleVersion, "+dirty", "")
	if goModuleVersionWithoutDirty == "" || goModuleVersionWithoutDirty == "(devel)" {
		goModuleVersionWithoutDirty = "latest"
	}

	var metaImports strings.Builder
	var metaDummies strings.Builder
	if len(stage.MetaPackageImports) > 0 {
		for _, imp := range stage.MetaPackageImports {
			metaImports.WriteString(fmt.Sprintf("\n\t%s %s", imp.Alias, imp.Path))
			metaDummies.WriteString(fmt.Sprintf("\nvar _ %s.Stage", imp.Alias))
		}
	} else if stage.MetaPackageImportAlias != "" {
		metaImports.WriteString(fmt.Sprintf("\n\t%s %s", stage.MetaPackageImportAlias, stage.MetaPackageImportPath))
		metaDummies.WriteString(fmt.Sprintf("\nvar _ %s.Stage", stage.MetaPackageImportAlias))
	}

	res = fmt.Sprintf(`// file generated by gong
// go module version: %s
/* to edit this file with the default probe, use the command
go run github.com/fullstack-lang/gong/app/xsd/tests/aixm/airspace/go/models/aixmfeatures/probe/cmd/probe@%s stage.go
*/
package %s

import (
	"slices"
	"time"

	"github.com/fullstack-lang/gong/app/xsd/tests/aixm/airspace/go/models/aixmfeatures"
	"github.com/fullstack-lang/gong/app/xsd/tests/aixm/airspace/go/models/aixmdatatypes"
	"github.com/fullstack-lang/gong/app/xsd/tests/aixm/airspace/go/models/aixmabstractgmlobjecttypes"
	"github.com/fullstack-lang/gong/app/xsd/tests/aixm/airspace/go/models/gml"
	"github.com/fullstack-lang/gong/app/xsd/tests/aixm/airspace/go/models/xlink"%s
)

var (
	_ time.Time
	_ = slices.Index[[]int, int]

	_ *aixmfeatures.Stage
	_ *aixmdatatypes.Stage
	_ *aixmabstractgmlobjecttypes.Stage
	_ *gml.Stage
	_ *xlink.Stage
)%s

// function will stage objects across all coordinated stages
func _(stage *aixmfeatures.Stage) {

	// ------------------------------------------------------------------------
	// Phase 1: Declarations (in topological order: leaves first)
	// ------------------------------------------------------------------------%s

	// ------------------------------------------------------------------------
	// Phase 2: Value Initializations
	// ------------------------------------------------------------------------%s

	// ------------------------------------------------------------------------
	// Phase 3: Pointer Setups (Intra-stage and Cross-stage pointers)
	// ------------------------------------------------------------------------%s
}
`, goModuleVersion, goModuleVersionWithoutDirty, packageName, metaImports.String(), metaDummies.String(), declarations.String(), values.String(), pointers.String())

	if modelsPackageName != "" && modelsPackageName != "github.com/fullstack-lang/gong/app/xsd/tests/aixm/airspace/go/models/aixmfeatures" {
		res = strings.ReplaceAll(res, "\"github.com/fullstack-lang/gong/app/xsd/tests/aixm/airspace/go/models/aixmfeatures\"", fmt.Sprintf("%q", modelsPackageName))
	}

	return res, nil
}

// GongGetExportIdentifier returns the package-level E__... (or alias.E__...) identifier for inst.
func (stage *Stage) GongGetExportIdentifier(inst GongstructIF) string {
	if inst == nil {
		return "nil"
	}
	if ext, ok := stage.GetExternalExport(inst); ok {
		if ext.Alias != "" {
			return ext.Alias + "." + ext.ExportIdent
		}
		return ext.ExportIdent
	}
	if custom := stage.GetInstanceExportIdent(inst); custom != "" {
		return custom
	}
	ident := gong_runtime.FormatExportIdentifier("aixmfeatures", inst.GongGetGongstructName(), inst.GongGetOrder(stage))
	stage.SetInstanceExportIdent(inst, ident)
	return ident
}

// MarshallOwnDirectory marshals only this stage's own file (stage_aixmfeatures.go) into dirPath
// and returns external persistence data import paths -> sourceDirs referenced by this stage.
func (stage *Stage) MarshallOwnDirectory(dirPath string) (map[string]string, error) {
	if err := os.MkdirAll(dirPath, 0755); err != nil {
		return nil, err
	}
	stageFilePath := filepath.Join(dirPath, "stage_aixmfeatures.go")
	if !stage.IsSuppressingTombstones() {
		for _, ev := range gong_runtime.ScanDiskFileExportedVars(stageFilePath) {
			stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
		}
	}
	code, extImportDirs, err := stage.MarshallOwnDirectoryCode("data", nil)
	if err != nil {
		return nil, err
	}
	if err := os.WriteFile(stageFilePath, []byte(code), 0644); err != nil {
		return nil, err
	}
	return extImportDirs, nil
}

// MarshallDirectory marshals the stage (and any coordinated sub-stages) into dirPath as a Go module
// directory containing per-stage stage_*.go files exposing Stage<Model>() functions
// (and go.mod unless skipped via skipGoMod or stage.SetSkipGoMod(true)).
func (stage *Stage) MarshallDirectory(dirPath string, skipGoMod ...bool) error {
	skip := stage.GetSkipGoMod()
	if len(skipGoMod) > 0 {
		skip = skipGoMod[0]
	}
	if err := os.MkdirAll(dirPath, 0755); err != nil {
		return err
	}

	stage.SyncReverseInterfaces()

	modPaths := append([]string{}, []string{"github.com/fullstack-lang/gong"}...)
	extraReplaces := make(map[string]string)
	collectExtImportMod := func(impPath string, srcDir string) {
		if impPath == "" {
			return
		}
		if srcDir != "" {
			if mDir, mPath := gong_runtime.FindNearestGoMod(srcDir); mPath != "" {
				modPaths = append(modPaths, mPath)
				if mDir != "" {
					extraReplaces[mPath] = mDir
				}
				return
			}
		}
		modPaths = append(modPaths, impPath)
	}
	_ = collectExtImportMod

	forced_XlinkStage := make(map[any]bool)
	forced_GmlStage := make(map[any]bool)
	forced_AixmabstractgmlobjecttypesStage := make(map[any]bool)
	forced_AixmdatatypesStage := make(map[any]bool)
	if stage.AixmabstractgmlobjecttypesStage != nil && stage.GmlStage != nil {
		for inst := range stage.AixmabstractgmlobjecttypesStage.AbstractAIXMFeatureBaseTypes {
			if inst.Identifier != nil && !stage.GmlStage.IsExternalInstance(inst.Identifier) {
				forced_GmlStage[inst.Identifier] = true
			}
		}
	}
	if stage.AixmabstractgmlobjecttypesStage != nil && stage.GmlStage != nil {
		for inst := range stage.AixmabstractgmlobjecttypesStage.AbstractAIXMFeatureBaseTypes {
			for _, elem := range inst.NameXSD {
				if elem != nil && !stage.GmlStage.IsExternalInstance(elem) {
					forced_GmlStage[elem] = true
				}
			}
		}
	}
	if stage.AixmabstractgmlobjecttypesStage != nil && stage.GmlStage != nil {
		for inst := range stage.AixmabstractgmlobjecttypesStage.AbstractAIXMFeatureBaseTypes {
			if inst.BoundedBy != nil && !stage.GmlStage.IsExternalInstance(inst.BoundedBy) {
				forced_GmlStage[inst.BoundedBy] = true
			}
		}
	}
	if stage.AixmabstractgmlobjecttypesStage != nil && stage.GmlStage != nil {
		for inst := range stage.AixmabstractgmlobjecttypesStage.AbstractAIXMFeatureTypes {
			if inst.Identifier != nil && !stage.GmlStage.IsExternalInstance(inst.Identifier) {
				forced_GmlStage[inst.Identifier] = true
			}
		}
	}
	if stage.AixmabstractgmlobjecttypesStage != nil && stage.GmlStage != nil {
		for inst := range stage.AixmabstractgmlobjecttypesStage.AbstractAIXMFeatureTypes {
			for _, elem := range inst.NameXSD {
				if elem != nil && !stage.GmlStage.IsExternalInstance(elem) {
					forced_GmlStage[elem] = true
				}
			}
		}
	}
	if stage.AixmabstractgmlobjecttypesStage != nil && stage.GmlStage != nil {
		for inst := range stage.AixmabstractgmlobjecttypesStage.AbstractAIXMFeatureTypes {
			if inst.BoundedBy != nil && !stage.GmlStage.IsExternalInstance(inst.BoundedBy) {
				forced_GmlStage[inst.BoundedBy] = true
			}
		}
	}
	if stage.AixmabstractgmlobjecttypesStage != nil && stage.GmlStage != nil {
		for inst := range stage.AixmabstractgmlobjecttypesStage.AbstractAIXMMessageBaseTypes {
			if inst.Identifier != nil && !stage.GmlStage.IsExternalInstance(inst.Identifier) {
				forced_GmlStage[inst.Identifier] = true
			}
		}
	}
	if stage.AixmabstractgmlobjecttypesStage != nil && stage.GmlStage != nil {
		for inst := range stage.AixmabstractgmlobjecttypesStage.AbstractAIXMMessageBaseTypes {
			for _, elem := range inst.NameXSD {
				if elem != nil && !stage.GmlStage.IsExternalInstance(elem) {
					forced_GmlStage[elem] = true
				}
			}
		}
	}
	if stage.AixmabstractgmlobjecttypesStage != nil && stage.GmlStage != nil {
		for inst := range stage.AixmabstractgmlobjecttypesStage.AbstractAIXMMessageBaseTypes {
			if inst.BoundedBy != nil && !stage.GmlStage.IsExternalInstance(inst.BoundedBy) {
				forced_GmlStage[inst.BoundedBy] = true
			}
		}
	}
	if stage.AixmabstractgmlobjecttypesStage != nil && stage.GmlStage != nil {
		for inst := range stage.AixmabstractgmlobjecttypesStage.AbstractAIXMMessageTypes {
			if inst.Identifier != nil && !stage.GmlStage.IsExternalInstance(inst.Identifier) {
				forced_GmlStage[inst.Identifier] = true
			}
		}
	}
	if stage.AixmabstractgmlobjecttypesStage != nil && stage.GmlStage != nil {
		for inst := range stage.AixmabstractgmlobjecttypesStage.AbstractAIXMMessageTypes {
			for _, elem := range inst.NameXSD {
				if elem != nil && !stage.GmlStage.IsExternalInstance(elem) {
					forced_GmlStage[elem] = true
				}
			}
		}
	}
	if stage.AixmabstractgmlobjecttypesStage != nil && stage.GmlStage != nil {
		for inst := range stage.AixmabstractgmlobjecttypesStage.AbstractAIXMMessageTypes {
			if inst.BoundedBy != nil && !stage.GmlStage.IsExternalInstance(inst.BoundedBy) {
				forced_GmlStage[inst.BoundedBy] = true
			}
		}
	}
	if stage.AixmabstractgmlobjecttypesStage != nil && stage.GmlStage != nil {
		for inst := range stage.AixmabstractgmlobjecttypesStage.AbstractAIXMTimeSliceBaseTypes {
			if inst.ValidTime != nil && !stage.GmlStage.IsExternalInstance(inst.ValidTime) {
				forced_GmlStage[inst.ValidTime] = true
			}
		}
	}
	if stage.AixmabstractgmlobjecttypesStage != nil && stage.GmlStage != nil {
		for inst := range stage.AixmabstractgmlobjecttypesStage.AbstractAIXMTimeSliceTypes {
			if inst.Identifier != nil && !stage.GmlStage.IsExternalInstance(inst.Identifier) {
				forced_GmlStage[inst.Identifier] = true
			}
		}
	}
	if stage.AixmabstractgmlobjecttypesStage != nil && stage.GmlStage != nil {
		for inst := range stage.AixmabstractgmlobjecttypesStage.AbstractAIXMTimeSliceTypes {
			for _, elem := range inst.NameXSD {
				if elem != nil && !stage.GmlStage.IsExternalInstance(elem) {
					forced_GmlStage[elem] = true
				}
			}
		}
	}
	if stage.AixmabstractgmlobjecttypesStage != nil && stage.GmlStage != nil {
		for inst := range stage.AixmabstractgmlobjecttypesStage.AbstractAIXMTimeSliceTypes {
			if inst.ValidTime != nil && !stage.GmlStage.IsExternalInstance(inst.ValidTime) {
				forced_GmlStage[inst.ValidTime] = true
			}
		}
	}
	if stage.AixmabstractgmlobjecttypesStage != nil && stage.GmlStage != nil {
		for inst := range stage.AixmabstractgmlobjecttypesStage.AbstractAIXMTimeSliceTypes {
			if inst.FeatureLifetime != nil && !stage.GmlStage.IsExternalInstance(inst.FeatureLifetime) {
				forced_GmlStage[inst.FeatureLifetime] = true
			}
		}
	}
	if stage.AixmabstractgmlobjecttypesStage != nil && stage.GmlStage != nil {
		for inst := range stage.AixmabstractgmlobjecttypesStage.AbstractExtensionTypes {
			if inst.Identifier != nil && !stage.GmlStage.IsExternalInstance(inst.Identifier) {
				forced_GmlStage[inst.Identifier] = true
			}
		}
	}
	if stage.AixmabstractgmlobjecttypesStage != nil && stage.GmlStage != nil {
		for inst := range stage.AixmabstractgmlobjecttypesStage.AbstractExtensionTypes {
			for _, elem := range inst.NameXSD {
				if elem != nil && !stage.GmlStage.IsExternalInstance(elem) {
					forced_GmlStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmabstractgmlobjecttypesStage != nil {
		for inst := range stage.A_extensions {
			for _, elem := range inst.AbstractAirspaceExtension {
				if elem != nil && !stage.AixmabstractgmlobjecttypesStage.IsExternalInstance(elem) {
					forced_AixmabstractgmlobjecttypesStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmabstractgmlobjecttypesStage != nil {
		for inst := range stage.A_extension_1s {
			for _, elem := range inst.AbstractPropertiesWithScheduleExtension {
				if elem != nil && !stage.AixmabstractgmlobjecttypesStage.IsExternalInstance(elem) {
					forced_AixmabstractgmlobjecttypesStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmabstractgmlobjecttypesStage != nil {
		for inst := range stage.A_extension_1s {
			for _, elem := range inst.AbstractAirspaceActivationExtension {
				if elem != nil && !stage.AixmabstractgmlobjecttypesStage.IsExternalInstance(elem) {
					forced_AixmabstractgmlobjecttypesStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmabstractgmlobjecttypesStage != nil {
		for inst := range stage.A_extension_10s {
			for _, elem := range inst.AbstractLinguisticNoteExtension {
				if elem != nil && !stage.AixmabstractgmlobjecttypesStage.IsExternalInstance(elem) {
					forced_AixmabstractgmlobjecttypesStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmabstractgmlobjecttypesStage != nil {
		for inst := range stage.A_extension_11s {
			for _, elem := range inst.AbstractNoteExtension {
				if elem != nil && !stage.AixmabstractgmlobjecttypesStage.IsExternalInstance(elem) {
					forced_AixmabstractgmlobjecttypesStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmabstractgmlobjecttypesStage != nil {
		for inst := range stage.A_extension_12s {
			for _, elem := range inst.AbstractAircraftCharacteristicExtension {
				if elem != nil && !stage.AixmabstractgmlobjecttypesStage.IsExternalInstance(elem) {
					forced_AixmabstractgmlobjecttypesStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmabstractgmlobjecttypesStage != nil {
		for inst := range stage.A_extension_13s {
			for _, elem := range inst.AbstractAirspaceLayerExtension {
				if elem != nil && !stage.AixmabstractgmlobjecttypesStage.IsExternalInstance(elem) {
					forced_AixmabstractgmlobjecttypesStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmabstractgmlobjecttypesStage != nil {
		for inst := range stage.A_extension_14s {
			for _, elem := range inst.AbstractTimesheetExtension {
				if elem != nil && !stage.AixmabstractgmlobjecttypesStage.IsExternalInstance(elem) {
					forced_AixmabstractgmlobjecttypesStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmabstractgmlobjecttypesStage != nil {
		for inst := range stage.A_extension_2s {
			for _, elem := range inst.AbstractAirspaceGeometryComponentExtension {
				if elem != nil && !stage.AixmabstractgmlobjecttypesStage.IsExternalInstance(elem) {
					forced_AixmabstractgmlobjecttypesStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmabstractgmlobjecttypesStage != nil {
		for inst := range stage.A_extension_3s {
			for _, elem := range inst.AbstractPropertiesWithScheduleExtension {
				if elem != nil && !stage.AixmabstractgmlobjecttypesStage.IsExternalInstance(elem) {
					forced_AixmabstractgmlobjecttypesStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmabstractgmlobjecttypesStage != nil {
		for inst := range stage.A_extension_3s {
			for _, elem := range inst.AbstractAirspaceLayerClassExtension {
				if elem != nil && !stage.AixmabstractgmlobjecttypesStage.IsExternalInstance(elem) {
					forced_AixmabstractgmlobjecttypesStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmabstractgmlobjecttypesStage != nil {
		for inst := range stage.A_extension_4s {
			for _, elem := range inst.AbstractAirspaceVolumeExtension {
				if elem != nil && !stage.AixmabstractgmlobjecttypesStage.IsExternalInstance(elem) {
					forced_AixmabstractgmlobjecttypesStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmabstractgmlobjecttypesStage != nil {
		for inst := range stage.A_extension_5s {
			for _, elem := range inst.AbstractAirspaceVolumeDependencyExtension {
				if elem != nil && !stage.AixmabstractgmlobjecttypesStage.IsExternalInstance(elem) {
					forced_AixmabstractgmlobjecttypesStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmabstractgmlobjecttypesStage != nil {
		for inst := range stage.A_extension_6s {
			for _, elem := range inst.AbstractAuthorityForAirspaceExtension {
				if elem != nil && !stage.AixmabstractgmlobjecttypesStage.IsExternalInstance(elem) {
					forced_AixmabstractgmlobjecttypesStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmabstractgmlobjecttypesStage != nil {
		for inst := range stage.A_extension_7s {
			for _, elem := range inst.AbstractGeoBorderExtension {
				if elem != nil && !stage.AixmabstractgmlobjecttypesStage.IsExternalInstance(elem) {
					forced_AixmabstractgmlobjecttypesStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmabstractgmlobjecttypesStage != nil {
		for inst := range stage.A_extension_8s {
			for _, elem := range inst.AbstractElevatedCurveExtension {
				if elem != nil && !stage.AixmabstractgmlobjecttypesStage.IsExternalInstance(elem) {
					forced_AixmabstractgmlobjecttypesStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmabstractgmlobjecttypesStage != nil {
		for inst := range stage.A_extension_9s {
			for _, elem := range inst.AbstractElevatedSurfaceExtension {
				if elem != nil && !stage.AixmabstractgmlobjecttypesStage.IsExternalInstance(elem) {
					forced_AixmabstractgmlobjecttypesStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.AbstractPropertiesWithScheduleTypes {
			if inst.Identifier != nil && !stage.GmlStage.IsExternalInstance(inst.Identifier) {
				forced_GmlStage[inst.Identifier] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.AbstractPropertiesWithScheduleTypes {
			for _, elem := range inst.NameXSD {
				if elem != nil && !stage.GmlStage.IsExternalInstance(elem) {
					forced_GmlStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.AircraftCharacteristicTypes {
			if inst.Identifier != nil && !stage.GmlStage.IsExternalInstance(inst.Identifier) {
				forced_GmlStage[inst.Identifier] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.AircraftCharacteristicTypes {
			for _, elem := range inst.NameXSD {
				if elem != nil && !stage.GmlStage.IsExternalInstance(elem) {
					forced_GmlStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AircraftCharacteristicTypes {
			if inst.Type_XSD != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.Type_XSD) {
				forced_AixmdatatypesStage[inst.Type_XSD] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AircraftCharacteristicTypes {
			if inst.Engine != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.Engine) {
				forced_AixmdatatypesStage[inst.Engine] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AircraftCharacteristicTypes {
			if inst.NumberEngine != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.NumberEngine) {
				forced_AixmdatatypesStage[inst.NumberEngine] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AircraftCharacteristicTypes {
			if inst.TypeAircraftICAO != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.TypeAircraftICAO) {
				forced_AixmdatatypesStage[inst.TypeAircraftICAO] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AircraftCharacteristicTypes {
			if inst.AircraftLandingCategory != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.AircraftLandingCategory) {
				forced_AixmdatatypesStage[inst.AircraftLandingCategory] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AircraftCharacteristicTypes {
			if inst.WingSpan != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.WingSpan) {
				forced_AixmdatatypesStage[inst.WingSpan] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AircraftCharacteristicTypes {
			if inst.WingSpanInterpretation != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.WingSpanInterpretation) {
				forced_AixmdatatypesStage[inst.WingSpanInterpretation] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AircraftCharacteristicTypes {
			if inst.ClassWingSpan != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.ClassWingSpan) {
				forced_AixmdatatypesStage[inst.ClassWingSpan] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AircraftCharacteristicTypes {
			if inst.Weight != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.Weight) {
				forced_AixmdatatypesStage[inst.Weight] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AircraftCharacteristicTypes {
			if inst.WeightInterpretation != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.WeightInterpretation) {
				forced_AixmdatatypesStage[inst.WeightInterpretation] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AircraftCharacteristicTypes {
			if inst.Passengers != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.Passengers) {
				forced_AixmdatatypesStage[inst.Passengers] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AircraftCharacteristicTypes {
			if inst.PassengersInterpretation != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.PassengersInterpretation) {
				forced_AixmdatatypesStage[inst.PassengersInterpretation] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AircraftCharacteristicTypes {
			if inst.Speed != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.Speed) {
				forced_AixmdatatypesStage[inst.Speed] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AircraftCharacteristicTypes {
			if inst.SpeedInterpretation != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.SpeedInterpretation) {
				forced_AixmdatatypesStage[inst.SpeedInterpretation] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AircraftCharacteristicTypes {
			if inst.WakeTurbulence != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.WakeTurbulence) {
				forced_AixmdatatypesStage[inst.WakeTurbulence] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AircraftCharacteristicTypes {
			if inst.NavigationEquipment != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.NavigationEquipment) {
				forced_AixmdatatypesStage[inst.NavigationEquipment] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AircraftCharacteristicTypes {
			if inst.NavigationSpecification != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.NavigationSpecification) {
				forced_AixmdatatypesStage[inst.NavigationSpecification] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AircraftCharacteristicTypes {
			if inst.VerticalSeparationCapability != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.VerticalSeparationCapability) {
				forced_AixmdatatypesStage[inst.VerticalSeparationCapability] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AircraftCharacteristicTypes {
			if inst.AntiCollisionAndSeparationEquipment != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.AntiCollisionAndSeparationEquipment) {
				forced_AixmdatatypesStage[inst.AntiCollisionAndSeparationEquipment] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AircraftCharacteristicTypes {
			if inst.CommunicationEquipment != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.CommunicationEquipment) {
				forced_AixmdatatypesStage[inst.CommunicationEquipment] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AircraftCharacteristicTypes {
			if inst.SurveillanceEquipment != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.SurveillanceEquipment) {
				forced_AixmdatatypesStage[inst.SurveillanceEquipment] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.AirspaceActivationTypes {
			if inst.Identifier != nil && !stage.GmlStage.IsExternalInstance(inst.Identifier) {
				forced_GmlStage[inst.Identifier] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.AirspaceActivationTypes {
			for _, elem := range inst.NameXSD {
				if elem != nil && !stage.GmlStage.IsExternalInstance(elem) {
					forced_GmlStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AirspaceActivationTypes {
			if inst.Activity != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.Activity) {
				forced_AixmdatatypesStage[inst.Activity] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AirspaceActivationTypes {
			if inst.Status != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.Status) {
				forced_AixmdatatypesStage[inst.Status] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.AirspaceGeometryComponentTypes {
			if inst.Identifier != nil && !stage.GmlStage.IsExternalInstance(inst.Identifier) {
				forced_GmlStage[inst.Identifier] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.AirspaceGeometryComponentTypes {
			for _, elem := range inst.NameXSD {
				if elem != nil && !stage.GmlStage.IsExternalInstance(elem) {
					forced_GmlStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AirspaceGeometryComponentTypes {
			if inst.Operation != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.Operation) {
				forced_AixmdatatypesStage[inst.Operation] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AirspaceGeometryComponentTypes {
			if inst.OperationSequence != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.OperationSequence) {
				forced_AixmdatatypesStage[inst.OperationSequence] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.AirspaceLayerClassTypes {
			if inst.Identifier != nil && !stage.GmlStage.IsExternalInstance(inst.Identifier) {
				forced_GmlStage[inst.Identifier] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.AirspaceLayerClassTypes {
			for _, elem := range inst.NameXSD {
				if elem != nil && !stage.GmlStage.IsExternalInstance(elem) {
					forced_GmlStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AirspaceLayerClassTypes {
			if inst.Classification != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.Classification) {
				forced_AixmdatatypesStage[inst.Classification] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.AirspaceLayerTypes {
			if inst.Identifier != nil && !stage.GmlStage.IsExternalInstance(inst.Identifier) {
				forced_GmlStage[inst.Identifier] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.AirspaceLayerTypes {
			for _, elem := range inst.NameXSD {
				if elem != nil && !stage.GmlStage.IsExternalInstance(elem) {
					forced_GmlStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AirspaceLayerTypes {
			if inst.UpperLimit != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.UpperLimit) {
				forced_AixmdatatypesStage[inst.UpperLimit] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AirspaceLayerTypes {
			if inst.UpperLimitReference != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.UpperLimitReference) {
				forced_AixmdatatypesStage[inst.UpperLimitReference] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AirspaceLayerTypes {
			if inst.LowerLimit != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.LowerLimit) {
				forced_AixmdatatypesStage[inst.LowerLimit] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AirspaceLayerTypes {
			if inst.LowerLimitReference != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.LowerLimitReference) {
				forced_AixmdatatypesStage[inst.LowerLimitReference] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AirspaceLayerTypes {
			if inst.AltitudeInterpretation != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.AltitudeInterpretation) {
				forced_AixmdatatypesStage[inst.AltitudeInterpretation] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.AirspaceTimeSliceTypes {
			if inst.Identifier != nil && !stage.GmlStage.IsExternalInstance(inst.Identifier) {
				forced_GmlStage[inst.Identifier] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.AirspaceTimeSliceTypes {
			for _, elem := range inst.NameXSD {
				if elem != nil && !stage.GmlStage.IsExternalInstance(elem) {
					forced_GmlStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.AirspaceTimeSliceTypes {
			if inst.ValidTime != nil && !stage.GmlStage.IsExternalInstance(inst.ValidTime) {
				forced_GmlStage[inst.ValidTime] = true
			}
		}
	}
	if stage != nil && stage.AixmabstractgmlobjecttypesStage != nil {
		for inst := range stage.AirspaceTimeSliceTypes {
			if inst.TimeSliceMetadata != nil && !stage.AixmabstractgmlobjecttypesStage.IsExternalInstance(inst.TimeSliceMetadata) {
				forced_AixmabstractgmlobjecttypesStage[inst.TimeSliceMetadata] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.AirspaceTimeSliceTypes {
			if inst.FeatureLifetime != nil && !stage.GmlStage.IsExternalInstance(inst.FeatureLifetime) {
				forced_GmlStage[inst.FeatureLifetime] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AirspaceTimeSliceTypes {
			if inst.Type_XSD != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.Type_XSD) {
				forced_AixmdatatypesStage[inst.Type_XSD] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AirspaceTimeSliceTypes {
			if inst.Designator != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.Designator) {
				forced_AixmdatatypesStage[inst.Designator] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AirspaceTimeSliceTypes {
			if inst.LocalType != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.LocalType) {
				forced_AixmdatatypesStage[inst.LocalType] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AirspaceTimeSliceTypes {
			if inst.DesignatorICAO != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.DesignatorICAO) {
				forced_AixmdatatypesStage[inst.DesignatorICAO] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AirspaceTimeSliceTypes {
			if inst.ControlType != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.ControlType) {
				forced_AixmdatatypesStage[inst.ControlType] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AirspaceTimeSliceTypes {
			if inst.UpperLowerSeparation != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.UpperLowerSeparation) {
				forced_AixmdatatypesStage[inst.UpperLowerSeparation] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.AirspaceTypes {
			if inst.Identifier != nil && !stage.GmlStage.IsExternalInstance(inst.Identifier) {
				forced_GmlStage[inst.Identifier] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.AirspaceTypes {
			for _, elem := range inst.NameXSD {
				if elem != nil && !stage.GmlStage.IsExternalInstance(elem) {
					forced_GmlStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.AirspaceTypes {
			if inst.BoundedBy != nil && !stage.GmlStage.IsExternalInstance(inst.BoundedBy) {
				forced_GmlStage[inst.BoundedBy] = true
			}
		}
	}
	if stage != nil && stage.AixmabstractgmlobjecttypesStage != nil {
		for inst := range stage.AirspaceTypes {
			if inst.FeatureMetadata != nil && !stage.AixmabstractgmlobjecttypesStage.IsExternalInstance(inst.FeatureMetadata) {
				forced_AixmabstractgmlobjecttypesStage[inst.FeatureMetadata] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.AirspaceVolumeDependencyTypes {
			if inst.Identifier != nil && !stage.GmlStage.IsExternalInstance(inst.Identifier) {
				forced_GmlStage[inst.Identifier] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.AirspaceVolumeDependencyTypes {
			for _, elem := range inst.NameXSD {
				if elem != nil && !stage.GmlStage.IsExternalInstance(elem) {
					forced_GmlStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AirspaceVolumeDependencyTypes {
			if inst.Dependency != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.Dependency) {
				forced_AixmdatatypesStage[inst.Dependency] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.AirspaceVolumeTypes {
			if inst.Identifier != nil && !stage.GmlStage.IsExternalInstance(inst.Identifier) {
				forced_GmlStage[inst.Identifier] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.AirspaceVolumeTypes {
			for _, elem := range inst.NameXSD {
				if elem != nil && !stage.GmlStage.IsExternalInstance(elem) {
					forced_GmlStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AirspaceVolumeTypes {
			if inst.UpperLimit != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.UpperLimit) {
				forced_AixmdatatypesStage[inst.UpperLimit] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AirspaceVolumeTypes {
			if inst.UpperLimitReference != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.UpperLimitReference) {
				forced_AixmdatatypesStage[inst.UpperLimitReference] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AirspaceVolumeTypes {
			if inst.MaximumLimit != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.MaximumLimit) {
				forced_AixmdatatypesStage[inst.MaximumLimit] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AirspaceVolumeTypes {
			if inst.MaximumLimitReference != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.MaximumLimitReference) {
				forced_AixmdatatypesStage[inst.MaximumLimitReference] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AirspaceVolumeTypes {
			if inst.LowerLimit != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.LowerLimit) {
				forced_AixmdatatypesStage[inst.LowerLimit] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AirspaceVolumeTypes {
			if inst.LowerLimitReference != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.LowerLimitReference) {
				forced_AixmdatatypesStage[inst.LowerLimitReference] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AirspaceVolumeTypes {
			if inst.MinimumLimit != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.MinimumLimit) {
				forced_AixmdatatypesStage[inst.MinimumLimit] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AirspaceVolumeTypes {
			if inst.MinimumLimitReference != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.MinimumLimitReference) {
				forced_AixmdatatypesStage[inst.MinimumLimitReference] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AirspaceVolumeTypes {
			if inst.Width != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.Width) {
				forced_AixmdatatypesStage[inst.Width] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.AuthorityForAirspaceTimeSliceTypes {
			if inst.Identifier != nil && !stage.GmlStage.IsExternalInstance(inst.Identifier) {
				forced_GmlStage[inst.Identifier] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.AuthorityForAirspaceTimeSliceTypes {
			for _, elem := range inst.NameXSD {
				if elem != nil && !stage.GmlStage.IsExternalInstance(elem) {
					forced_GmlStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.AuthorityForAirspaceTimeSliceTypes {
			if inst.ValidTime != nil && !stage.GmlStage.IsExternalInstance(inst.ValidTime) {
				forced_GmlStage[inst.ValidTime] = true
			}
		}
	}
	if stage != nil && stage.AixmabstractgmlobjecttypesStage != nil {
		for inst := range stage.AuthorityForAirspaceTimeSliceTypes {
			if inst.TimeSliceMetadata != nil && !stage.AixmabstractgmlobjecttypesStage.IsExternalInstance(inst.TimeSliceMetadata) {
				forced_AixmabstractgmlobjecttypesStage[inst.TimeSliceMetadata] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.AuthorityForAirspaceTimeSliceTypes {
			if inst.FeatureLifetime != nil && !stage.GmlStage.IsExternalInstance(inst.FeatureLifetime) {
				forced_GmlStage[inst.FeatureLifetime] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AuthorityForAirspaceTimeSliceTypes {
			if inst.Type_XSD != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.Type_XSD) {
				forced_AixmdatatypesStage[inst.Type_XSD] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.AuthorityForAirspaceTypes {
			if inst.Identifier != nil && !stage.GmlStage.IsExternalInstance(inst.Identifier) {
				forced_GmlStage[inst.Identifier] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.AuthorityForAirspaceTypes {
			for _, elem := range inst.NameXSD {
				if elem != nil && !stage.GmlStage.IsExternalInstance(elem) {
					forced_GmlStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.AuthorityForAirspaceTypes {
			if inst.BoundedBy != nil && !stage.GmlStage.IsExternalInstance(inst.BoundedBy) {
				forced_GmlStage[inst.BoundedBy] = true
			}
		}
	}
	if stage != nil && stage.AixmabstractgmlobjecttypesStage != nil {
		for inst := range stage.AuthorityForAirspaceTypes {
			if inst.FeatureMetadata != nil && !stage.AixmabstractgmlobjecttypesStage.IsExternalInstance(inst.FeatureMetadata) {
				forced_AixmabstractgmlobjecttypesStage[inst.FeatureMetadata] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.CurveTypes {
			if inst.Identifier != nil && !stage.GmlStage.IsExternalInstance(inst.Identifier) {
				forced_GmlStage[inst.Identifier] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.CurveTypes {
			for _, elem := range inst.NameXSD {
				if elem != nil && !stage.GmlStage.IsExternalInstance(elem) {
					forced_GmlStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.CurveTypes {
			if inst.Segments != nil && !stage.GmlStage.IsExternalInstance(inst.Segments) {
				forced_GmlStage[inst.Segments] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.CurveTypes {
			if inst.HorizontalAccuracy != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.HorizontalAccuracy) {
				forced_AixmdatatypesStage[inst.HorizontalAccuracy] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.ElevatedCurveTypes {
			if inst.Identifier != nil && !stage.GmlStage.IsExternalInstance(inst.Identifier) {
				forced_GmlStage[inst.Identifier] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.ElevatedCurveTypes {
			for _, elem := range inst.NameXSD {
				if elem != nil && !stage.GmlStage.IsExternalInstance(elem) {
					forced_GmlStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.ElevatedCurveTypes {
			if inst.Segments != nil && !stage.GmlStage.IsExternalInstance(inst.Segments) {
				forced_GmlStage[inst.Segments] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.ElevatedCurveTypes {
			if inst.HorizontalAccuracy != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.HorizontalAccuracy) {
				forced_AixmdatatypesStage[inst.HorizontalAccuracy] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.ElevatedCurveTypes {
			if inst.Elevation != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.Elevation) {
				forced_AixmdatatypesStage[inst.Elevation] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.ElevatedCurveTypes {
			if inst.GeoidUndulation != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.GeoidUndulation) {
				forced_AixmdatatypesStage[inst.GeoidUndulation] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.ElevatedCurveTypes {
			if inst.VerticalDatum != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.VerticalDatum) {
				forced_AixmdatatypesStage[inst.VerticalDatum] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.ElevatedCurveTypes {
			if inst.VerticalAccuracy != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.VerticalAccuracy) {
				forced_AixmdatatypesStage[inst.VerticalAccuracy] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.ElevatedSurfaceTypes {
			if inst.Identifier != nil && !stage.GmlStage.IsExternalInstance(inst.Identifier) {
				forced_GmlStage[inst.Identifier] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.ElevatedSurfaceTypes {
			for _, elem := range inst.NameXSD {
				if elem != nil && !stage.GmlStage.IsExternalInstance(elem) {
					forced_GmlStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.ElevatedSurfaceTypes {
			if inst.Patches != nil && !stage.GmlStage.IsExternalInstance(inst.Patches) {
				forced_GmlStage[inst.Patches] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.ElevatedSurfaceTypes {
			if inst.HorizontalAccuracy != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.HorizontalAccuracy) {
				forced_AixmdatatypesStage[inst.HorizontalAccuracy] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.ElevatedSurfaceTypes {
			if inst.Elevation != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.Elevation) {
				forced_AixmdatatypesStage[inst.Elevation] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.ElevatedSurfaceTypes {
			if inst.GeoidUndulation != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.GeoidUndulation) {
				forced_AixmdatatypesStage[inst.GeoidUndulation] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.ElevatedSurfaceTypes {
			if inst.VerticalDatum != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.VerticalDatum) {
				forced_AixmdatatypesStage[inst.VerticalDatum] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.ElevatedSurfaceTypes {
			if inst.VerticalAccuracy != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.VerticalAccuracy) {
				forced_AixmdatatypesStage[inst.VerticalAccuracy] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.GeoBorderTimeSliceTypes {
			if inst.Identifier != nil && !stage.GmlStage.IsExternalInstance(inst.Identifier) {
				forced_GmlStage[inst.Identifier] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.GeoBorderTimeSliceTypes {
			for _, elem := range inst.NameXSD {
				if elem != nil && !stage.GmlStage.IsExternalInstance(elem) {
					forced_GmlStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.GeoBorderTimeSliceTypes {
			if inst.ValidTime != nil && !stage.GmlStage.IsExternalInstance(inst.ValidTime) {
				forced_GmlStage[inst.ValidTime] = true
			}
		}
	}
	if stage != nil && stage.AixmabstractgmlobjecttypesStage != nil {
		for inst := range stage.GeoBorderTimeSliceTypes {
			if inst.TimeSliceMetadata != nil && !stage.AixmabstractgmlobjecttypesStage.IsExternalInstance(inst.TimeSliceMetadata) {
				forced_AixmabstractgmlobjecttypesStage[inst.TimeSliceMetadata] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.GeoBorderTimeSliceTypes {
			if inst.FeatureLifetime != nil && !stage.GmlStage.IsExternalInstance(inst.FeatureLifetime) {
				forced_GmlStage[inst.FeatureLifetime] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.GeoBorderTimeSliceTypes {
			if inst.Type_XSD != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.Type_XSD) {
				forced_AixmdatatypesStage[inst.Type_XSD] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.GeoBorderTypes {
			if inst.Identifier != nil && !stage.GmlStage.IsExternalInstance(inst.Identifier) {
				forced_GmlStage[inst.Identifier] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.GeoBorderTypes {
			for _, elem := range inst.NameXSD {
				if elem != nil && !stage.GmlStage.IsExternalInstance(elem) {
					forced_GmlStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.GeoBorderTypes {
			if inst.BoundedBy != nil && !stage.GmlStage.IsExternalInstance(inst.BoundedBy) {
				forced_GmlStage[inst.BoundedBy] = true
			}
		}
	}
	if stage != nil && stage.AixmabstractgmlobjecttypesStage != nil {
		for inst := range stage.GeoBorderTypes {
			if inst.FeatureMetadata != nil && !stage.AixmabstractgmlobjecttypesStage.IsExternalInstance(inst.FeatureMetadata) {
				forced_AixmabstractgmlobjecttypesStage[inst.FeatureMetadata] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.LinguisticNoteTypes {
			if inst.Identifier != nil && !stage.GmlStage.IsExternalInstance(inst.Identifier) {
				forced_GmlStage[inst.Identifier] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.LinguisticNoteTypes {
			for _, elem := range inst.NameXSD {
				if elem != nil && !stage.GmlStage.IsExternalInstance(elem) {
					forced_GmlStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.LinguisticNoteTypes {
			if inst.Note != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.Note) {
				forced_AixmdatatypesStage[inst.Note] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.NoteTypes {
			if inst.Identifier != nil && !stage.GmlStage.IsExternalInstance(inst.Identifier) {
				forced_GmlStage[inst.Identifier] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.NoteTypes {
			for _, elem := range inst.NameXSD {
				if elem != nil && !stage.GmlStage.IsExternalInstance(elem) {
					forced_GmlStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.NoteTypes {
			if inst.PropertyName != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.PropertyName) {
				forced_AixmdatatypesStage[inst.PropertyName] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.NoteTypes {
			if inst.Purpose != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.Purpose) {
				forced_AixmdatatypesStage[inst.Purpose] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.SurfaceTypes {
			if inst.Identifier != nil && !stage.GmlStage.IsExternalInstance(inst.Identifier) {
				forced_GmlStage[inst.Identifier] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.SurfaceTypes {
			for _, elem := range inst.NameXSD {
				if elem != nil && !stage.GmlStage.IsExternalInstance(elem) {
					forced_GmlStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.SurfaceTypes {
			if inst.Patches != nil && !stage.GmlStage.IsExternalInstance(inst.Patches) {
				forced_GmlStage[inst.Patches] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.SurfaceTypes {
			if inst.HorizontalAccuracy != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.HorizontalAccuracy) {
				forced_AixmdatatypesStage[inst.HorizontalAccuracy] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.TimesheetTypes {
			if inst.Identifier != nil && !stage.GmlStage.IsExternalInstance(inst.Identifier) {
				forced_GmlStage[inst.Identifier] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.TimesheetTypes {
			for _, elem := range inst.NameXSD {
				if elem != nil && !stage.GmlStage.IsExternalInstance(elem) {
					forced_GmlStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.TimesheetTypes {
			if inst.TimeReference != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.TimeReference) {
				forced_AixmdatatypesStage[inst.TimeReference] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.TimesheetTypes {
			if inst.StartDate != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.StartDate) {
				forced_AixmdatatypesStage[inst.StartDate] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.TimesheetTypes {
			if inst.EndDate != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.EndDate) {
				forced_AixmdatatypesStage[inst.EndDate] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.TimesheetTypes {
			if inst.Day != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.Day) {
				forced_AixmdatatypesStage[inst.Day] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.TimesheetTypes {
			if inst.DayTil != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.DayTil) {
				forced_AixmdatatypesStage[inst.DayTil] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.TimesheetTypes {
			if inst.StartTime != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.StartTime) {
				forced_AixmdatatypesStage[inst.StartTime] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.TimesheetTypes {
			if inst.StartEvent != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.StartEvent) {
				forced_AixmdatatypesStage[inst.StartEvent] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.TimesheetTypes {
			if inst.StartTimeRelativeEvent != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.StartTimeRelativeEvent) {
				forced_AixmdatatypesStage[inst.StartTimeRelativeEvent] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.TimesheetTypes {
			if inst.StartEventInterpretation != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.StartEventInterpretation) {
				forced_AixmdatatypesStage[inst.StartEventInterpretation] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.TimesheetTypes {
			if inst.EndTime != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.EndTime) {
				forced_AixmdatatypesStage[inst.EndTime] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.TimesheetTypes {
			if inst.EndEvent != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.EndEvent) {
				forced_AixmdatatypesStage[inst.EndEvent] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.TimesheetTypes {
			if inst.EndTimeRelativeEvent != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.EndTimeRelativeEvent) {
				forced_AixmdatatypesStage[inst.EndTimeRelativeEvent] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.TimesheetTypes {
			if inst.EndEventInterpretation != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.EndEventInterpretation) {
				forced_AixmdatatypesStage[inst.EndEventInterpretation] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.TimesheetTypes {
			if inst.DaylightSavingAdjust != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.DaylightSavingAdjust) {
				forced_AixmdatatypesStage[inst.DaylightSavingAdjust] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.TimesheetTypes {
			if inst.Excluded != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.Excluded) {
				forced_AixmdatatypesStage[inst.Excluded] = true
			}
		}
	}
	if stage.XlinkStage != nil {
		stage.XlinkStage.SetForcedExportInstances(forced_XlinkStage)
		defer stage.XlinkStage.SetForcedExportInstances(nil)
	}
	if stage.GmlStage != nil {
		stage.GmlStage.SetForcedExportInstances(forced_GmlStage)
		defer stage.GmlStage.SetForcedExportInstances(nil)
	}
	if stage.AixmabstractgmlobjecttypesStage != nil {
		stage.AixmabstractgmlobjecttypesStage.SetForcedExportInstances(forced_AixmabstractgmlobjecttypesStage)
		defer stage.AixmabstractgmlobjecttypesStage.SetForcedExportInstances(nil)
	}
	if stage.AixmdatatypesStage != nil {
		stage.AixmdatatypesStage.SetForcedExportInstances(forced_AixmdatatypesStage)
		defer stage.AixmdatatypesStage.SetForcedExportInstances(nil)
	}

	if stage.XlinkStage != nil {
		subFile := filepath.Join(dirPath, stage.XlinkStage.GetDirStageFileName())
		_, statErr := os.Stat(subFile)
		if stage.XlinkStage.HasLocalInstances() || len(stage.XlinkStage.GetKnownExportsMap()) > 0 || statErr == nil {
			subImports, errSub := stage.XlinkStage.MarshallOwnDirectory(dirPath)
			if errSub != nil {
				return errSub
			}
			for impP, srcD := range subImports {
				collectExtImportMod(impP, srcD)
			}
		}
	}
	if stage.GmlStage != nil {
		subFile := filepath.Join(dirPath, stage.GmlStage.GetDirStageFileName())
		_, statErr := os.Stat(subFile)
		if stage.GmlStage.HasLocalInstances() || len(stage.GmlStage.GetKnownExportsMap()) > 0 || statErr == nil {
			subImports, errSub := stage.GmlStage.MarshallOwnDirectory(dirPath)
			if errSub != nil {
				return errSub
			}
			for impP, srcD := range subImports {
				collectExtImportMod(impP, srcD)
			}
		}
	}
	if stage.AixmabstractgmlobjecttypesStage != nil {
		subFile := filepath.Join(dirPath, stage.AixmabstractgmlobjecttypesStage.GetDirStageFileName())
		_, statErr := os.Stat(subFile)
		if stage.AixmabstractgmlobjecttypesStage.HasLocalInstances() || len(stage.AixmabstractgmlobjecttypesStage.GetKnownExportsMap()) > 0 || statErr == nil {
			subImports, errSub := stage.AixmabstractgmlobjecttypesStage.MarshallOwnDirectory(dirPath)
			if errSub != nil {
				return errSub
			}
			for impP, srcD := range subImports {
				collectExtImportMod(impP, srcD)
			}
		}
	}
	if stage.AixmdatatypesStage != nil {
		subFile := filepath.Join(dirPath, stage.AixmdatatypesStage.GetDirStageFileName())
		_, statErr := os.Stat(subFile)
		if stage.AixmdatatypesStage.HasLocalInstances() || len(stage.AixmdatatypesStage.GetKnownExportsMap()) > 0 || statErr == nil {
			subImports, errSub := stage.AixmdatatypesStage.MarshallOwnDirectory(dirPath)
			if errSub != nil {
				return errSub
			}
			for impP, srcD := range subImports {
				collectExtImportMod(impP, srcD)
			}
		}
	}
	ownImports, err := stage.MarshallOwnDirectory(dirPath)
	if err != nil {
		return err
	}
	for impP, srcD := range ownImports {
		collectExtImportMod(impP, srcD)
	}

	if !skip {
		goModChanged, errMod := gong_runtime.EnsureMultiDataGoMod(dirPath, modPaths, extraReplaces)
		if errMod != nil {
			return errMod
		}
		gong_runtime.FinalizeDataGoMod(dirPath, goModChanged)
	}
	return nil
}

// SquashDirectory performs a whole-directory / module-level Squash on dirPath:
// cleans dangling intra-stage and cross-stage pointers, removes all unreferenced nil tombstones,
// compacts local instance orders atomically across coordinated stages, clears delta history,
// rewrites per-stage files, and verifies cross-stage consistency across dirPath.
func (stage *Stage) SquashDirectory(dirPath string, skipGoMod ...bool) error {
	stage.Clean()

	managedFiles := make(map[string]bool)
	managedFiles["stage_aixmfeatures.go"] = true
	if stage.XlinkStage != nil {
		managedFiles[stage.XlinkStage.GetDirStageFileName()] = true
	}
	if stage.GmlStage != nil {
		managedFiles[stage.GmlStage.GetDirStageFileName()] = true
	}
	if stage.AixmabstractgmlobjecttypesStage != nil {
		managedFiles[stage.AixmabstractgmlobjecttypesStage.GetDirStageFileName()] = true
	}
	if stage.AixmdatatypesStage != nil {
		managedFiles[stage.AixmdatatypesStage.GetDirStageFileName()] = true
	}

	keepRefs := gong_runtime.CollectReferencedExportIdentsInDir(dirPath, managedFiles)
	stage.GongCompactForSquash(make(map[any]bool), keepRefs)

	stage.SetSuppressTombstones(true, keepRefs)
	defer stage.SetSuppressTombstones(false, nil)
	if stage.XlinkStage != nil {
		stage.XlinkStage.SetSuppressTombstones(true, keepRefs)
		defer stage.XlinkStage.SetSuppressTombstones(false, nil)
	}
	if stage.GmlStage != nil {
		stage.GmlStage.SetSuppressTombstones(true, keepRefs)
		defer stage.GmlStage.SetSuppressTombstones(false, nil)
	}
	if stage.AixmabstractgmlobjecttypesStage != nil {
		stage.AixmabstractgmlobjecttypesStage.SetSuppressTombstones(true, keepRefs)
		defer stage.AixmabstractgmlobjecttypesStage.SetSuppressTombstones(false, nil)
	}
	if stage.AixmdatatypesStage != nil {
		stage.AixmdatatypesStage.SetSuppressTombstones(true, keepRefs)
		defer stage.AixmdatatypesStage.SetSuppressTombstones(false, nil)
	}

	stage.GongSquashSubStages(make(map[any]bool))
	stage.StageCore.SquashCore()
	stage.ComputeInstancesNb()
	stage.ComputeReferenceAndOrders()
	stage.StageCore.EndSquash()

	if err := stage.MarshallDirectory(dirPath, skipGoMod...); err != nil {
		return err
	}
	return gong_runtime.VerifyDirectoryConsistency(dirPath)
}

// SquashDirectoryFiles performs an in-memory module-level Squash (suitable for WASM and RAM workflows).
func (stage *Stage) SquashDirectoryFiles(dirName string, existingFiles map[string][]byte, skipGoMod ...bool) (map[string][]byte, error) {
	stage.Clean()

	managedFiles := make(map[string]bool)
	managedFiles["stage_aixmfeatures.go"] = true
	if stage.XlinkStage != nil {
		managedFiles[stage.XlinkStage.GetDirStageFileName()] = true
	}
	if stage.GmlStage != nil {
		managedFiles[stage.GmlStage.GetDirStageFileName()] = true
	}
	if stage.AixmabstractgmlobjecttypesStage != nil {
		managedFiles[stage.AixmabstractgmlobjecttypesStage.GetDirStageFileName()] = true
	}
	if stage.AixmdatatypesStage != nil {
		managedFiles[stage.AixmdatatypesStage.GetDirStageFileName()] = true
	}

	keepRefs := gong_runtime.CollectReferencedExportIdentsInFiles(existingFiles, managedFiles)
	stage.GongCompactForSquash(make(map[any]bool), keepRefs)

	stage.SetSuppressTombstones(true, keepRefs)
	defer stage.SetSuppressTombstones(false, nil)
	if stage.XlinkStage != nil {
		stage.XlinkStage.SetSuppressTombstones(true, keepRefs)
		defer stage.XlinkStage.SetSuppressTombstones(false, nil)
	}
	if stage.GmlStage != nil {
		stage.GmlStage.SetSuppressTombstones(true, keepRefs)
		defer stage.GmlStage.SetSuppressTombstones(false, nil)
	}
	if stage.AixmabstractgmlobjecttypesStage != nil {
		stage.AixmabstractgmlobjecttypesStage.SetSuppressTombstones(true, keepRefs)
		defer stage.AixmabstractgmlobjecttypesStage.SetSuppressTombstones(false, nil)
	}
	if stage.AixmdatatypesStage != nil {
		stage.AixmdatatypesStage.SetSuppressTombstones(true, keepRefs)
		defer stage.AixmdatatypesStage.SetSuppressTombstones(false, nil)
	}

	stage.GongSquashSubStages(make(map[any]bool))
	stage.StageCore.SquashCore()
	stage.ComputeInstancesNb()
	stage.ComputeReferenceAndOrders()
	stage.StageCore.EndSquash()

	var existingGoMod []byte
	if existingFiles != nil {
		existingGoMod = existingFiles["go.mod"]
	}
	outFiles, err := stage.MarshallDirectoryFiles(dirName, existingGoMod, skipGoMod...)
	if err != nil {
		return nil, err
	}

	merged := make(map[string][]byte)
	for k, v := range existingFiles {
		merged[k] = v
	}
	for k, v := range outFiles {
		merged[k] = v
	}
	if err := gong_runtime.VerifyDirectoryFilesConsistency(merged); err != nil {
		return nil, err
	}
	return outFiles, nil
}

// GetDirStageFileName returns the canonical stage file name for directory persistence.
func (stage *Stage) GetDirStageFileName() string {
	return "stage_aixmfeatures.go"
}

// MarshallDirectoryFiles marshals the stage (and coordinated sub-stages) in memory as directory files
// (stage_aixmfeatures.go, sub-stage files, and optionally go.mod), suitable for both native and WASM bridges.
func (stage *Stage) MarshallDirectoryFiles(dirName string, existingGoMod []byte, skipGoMod ...bool) (map[string][]byte, error) {
	skip := stage.GetSkipGoMod()
	if len(skipGoMod) > 0 {
		skip = skipGoMod[0]
	}

	stage.SyncReverseInterfaces()

	files := make(map[string][]byte)
	modPaths := append([]string{}, []string{"github.com/fullstack-lang/gong"}...)
	extraReplaces := make(map[string]string)
	collectExtImportMod := func(impPath string, srcDir string) {
		if impPath == "" {
			return
		}
		if srcDir != "" {
			if mDir, mPath := gong_runtime.FindNearestGoMod(srcDir); mPath != "" {
				modPaths = append(modPaths, mPath)
				if mDir != "" {
					extraReplaces[mPath] = mDir
				}
				return
			}
		}
		modPaths = append(modPaths, impPath)
	}
	_ = collectExtImportMod

	forced_XlinkStage := make(map[any]bool)
	forced_GmlStage := make(map[any]bool)
	forced_AixmabstractgmlobjecttypesStage := make(map[any]bool)
	forced_AixmdatatypesStage := make(map[any]bool)
	if stage.AixmabstractgmlobjecttypesStage != nil && stage.GmlStage != nil {
		for inst := range stage.AixmabstractgmlobjecttypesStage.AbstractAIXMFeatureBaseTypes {
			if inst.Identifier != nil && !stage.GmlStage.IsExternalInstance(inst.Identifier) {
				forced_GmlStage[inst.Identifier] = true
			}
		}
	}
	if stage.AixmabstractgmlobjecttypesStage != nil && stage.GmlStage != nil {
		for inst := range stage.AixmabstractgmlobjecttypesStage.AbstractAIXMFeatureBaseTypes {
			for _, elem := range inst.NameXSD {
				if elem != nil && !stage.GmlStage.IsExternalInstance(elem) {
					forced_GmlStage[elem] = true
				}
			}
		}
	}
	if stage.AixmabstractgmlobjecttypesStage != nil && stage.GmlStage != nil {
		for inst := range stage.AixmabstractgmlobjecttypesStage.AbstractAIXMFeatureBaseTypes {
			if inst.BoundedBy != nil && !stage.GmlStage.IsExternalInstance(inst.BoundedBy) {
				forced_GmlStage[inst.BoundedBy] = true
			}
		}
	}
	if stage.AixmabstractgmlobjecttypesStage != nil && stage.GmlStage != nil {
		for inst := range stage.AixmabstractgmlobjecttypesStage.AbstractAIXMFeatureTypes {
			if inst.Identifier != nil && !stage.GmlStage.IsExternalInstance(inst.Identifier) {
				forced_GmlStage[inst.Identifier] = true
			}
		}
	}
	if stage.AixmabstractgmlobjecttypesStage != nil && stage.GmlStage != nil {
		for inst := range stage.AixmabstractgmlobjecttypesStage.AbstractAIXMFeatureTypes {
			for _, elem := range inst.NameXSD {
				if elem != nil && !stage.GmlStage.IsExternalInstance(elem) {
					forced_GmlStage[elem] = true
				}
			}
		}
	}
	if stage.AixmabstractgmlobjecttypesStage != nil && stage.GmlStage != nil {
		for inst := range stage.AixmabstractgmlobjecttypesStage.AbstractAIXMFeatureTypes {
			if inst.BoundedBy != nil && !stage.GmlStage.IsExternalInstance(inst.BoundedBy) {
				forced_GmlStage[inst.BoundedBy] = true
			}
		}
	}
	if stage.AixmabstractgmlobjecttypesStage != nil && stage.GmlStage != nil {
		for inst := range stage.AixmabstractgmlobjecttypesStage.AbstractAIXMMessageBaseTypes {
			if inst.Identifier != nil && !stage.GmlStage.IsExternalInstance(inst.Identifier) {
				forced_GmlStage[inst.Identifier] = true
			}
		}
	}
	if stage.AixmabstractgmlobjecttypesStage != nil && stage.GmlStage != nil {
		for inst := range stage.AixmabstractgmlobjecttypesStage.AbstractAIXMMessageBaseTypes {
			for _, elem := range inst.NameXSD {
				if elem != nil && !stage.GmlStage.IsExternalInstance(elem) {
					forced_GmlStage[elem] = true
				}
			}
		}
	}
	if stage.AixmabstractgmlobjecttypesStage != nil && stage.GmlStage != nil {
		for inst := range stage.AixmabstractgmlobjecttypesStage.AbstractAIXMMessageBaseTypes {
			if inst.BoundedBy != nil && !stage.GmlStage.IsExternalInstance(inst.BoundedBy) {
				forced_GmlStage[inst.BoundedBy] = true
			}
		}
	}
	if stage.AixmabstractgmlobjecttypesStage != nil && stage.GmlStage != nil {
		for inst := range stage.AixmabstractgmlobjecttypesStage.AbstractAIXMMessageTypes {
			if inst.Identifier != nil && !stage.GmlStage.IsExternalInstance(inst.Identifier) {
				forced_GmlStage[inst.Identifier] = true
			}
		}
	}
	if stage.AixmabstractgmlobjecttypesStage != nil && stage.GmlStage != nil {
		for inst := range stage.AixmabstractgmlobjecttypesStage.AbstractAIXMMessageTypes {
			for _, elem := range inst.NameXSD {
				if elem != nil && !stage.GmlStage.IsExternalInstance(elem) {
					forced_GmlStage[elem] = true
				}
			}
		}
	}
	if stage.AixmabstractgmlobjecttypesStage != nil && stage.GmlStage != nil {
		for inst := range stage.AixmabstractgmlobjecttypesStage.AbstractAIXMMessageTypes {
			if inst.BoundedBy != nil && !stage.GmlStage.IsExternalInstance(inst.BoundedBy) {
				forced_GmlStage[inst.BoundedBy] = true
			}
		}
	}
	if stage.AixmabstractgmlobjecttypesStage != nil && stage.GmlStage != nil {
		for inst := range stage.AixmabstractgmlobjecttypesStage.AbstractAIXMTimeSliceBaseTypes {
			if inst.ValidTime != nil && !stage.GmlStage.IsExternalInstance(inst.ValidTime) {
				forced_GmlStage[inst.ValidTime] = true
			}
		}
	}
	if stage.AixmabstractgmlobjecttypesStage != nil && stage.GmlStage != nil {
		for inst := range stage.AixmabstractgmlobjecttypesStage.AbstractAIXMTimeSliceTypes {
			if inst.Identifier != nil && !stage.GmlStage.IsExternalInstance(inst.Identifier) {
				forced_GmlStage[inst.Identifier] = true
			}
		}
	}
	if stage.AixmabstractgmlobjecttypesStage != nil && stage.GmlStage != nil {
		for inst := range stage.AixmabstractgmlobjecttypesStage.AbstractAIXMTimeSliceTypes {
			for _, elem := range inst.NameXSD {
				if elem != nil && !stage.GmlStage.IsExternalInstance(elem) {
					forced_GmlStage[elem] = true
				}
			}
		}
	}
	if stage.AixmabstractgmlobjecttypesStage != nil && stage.GmlStage != nil {
		for inst := range stage.AixmabstractgmlobjecttypesStage.AbstractAIXMTimeSliceTypes {
			if inst.ValidTime != nil && !stage.GmlStage.IsExternalInstance(inst.ValidTime) {
				forced_GmlStage[inst.ValidTime] = true
			}
		}
	}
	if stage.AixmabstractgmlobjecttypesStage != nil && stage.GmlStage != nil {
		for inst := range stage.AixmabstractgmlobjecttypesStage.AbstractAIXMTimeSliceTypes {
			if inst.FeatureLifetime != nil && !stage.GmlStage.IsExternalInstance(inst.FeatureLifetime) {
				forced_GmlStage[inst.FeatureLifetime] = true
			}
		}
	}
	if stage.AixmabstractgmlobjecttypesStage != nil && stage.GmlStage != nil {
		for inst := range stage.AixmabstractgmlobjecttypesStage.AbstractExtensionTypes {
			if inst.Identifier != nil && !stage.GmlStage.IsExternalInstance(inst.Identifier) {
				forced_GmlStage[inst.Identifier] = true
			}
		}
	}
	if stage.AixmabstractgmlobjecttypesStage != nil && stage.GmlStage != nil {
		for inst := range stage.AixmabstractgmlobjecttypesStage.AbstractExtensionTypes {
			for _, elem := range inst.NameXSD {
				if elem != nil && !stage.GmlStage.IsExternalInstance(elem) {
					forced_GmlStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmabstractgmlobjecttypesStage != nil {
		for inst := range stage.A_extensions {
			for _, elem := range inst.AbstractAirspaceExtension {
				if elem != nil && !stage.AixmabstractgmlobjecttypesStage.IsExternalInstance(elem) {
					forced_AixmabstractgmlobjecttypesStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmabstractgmlobjecttypesStage != nil {
		for inst := range stage.A_extension_1s {
			for _, elem := range inst.AbstractPropertiesWithScheduleExtension {
				if elem != nil && !stage.AixmabstractgmlobjecttypesStage.IsExternalInstance(elem) {
					forced_AixmabstractgmlobjecttypesStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmabstractgmlobjecttypesStage != nil {
		for inst := range stage.A_extension_1s {
			for _, elem := range inst.AbstractAirspaceActivationExtension {
				if elem != nil && !stage.AixmabstractgmlobjecttypesStage.IsExternalInstance(elem) {
					forced_AixmabstractgmlobjecttypesStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmabstractgmlobjecttypesStage != nil {
		for inst := range stage.A_extension_10s {
			for _, elem := range inst.AbstractLinguisticNoteExtension {
				if elem != nil && !stage.AixmabstractgmlobjecttypesStage.IsExternalInstance(elem) {
					forced_AixmabstractgmlobjecttypesStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmabstractgmlobjecttypesStage != nil {
		for inst := range stage.A_extension_11s {
			for _, elem := range inst.AbstractNoteExtension {
				if elem != nil && !stage.AixmabstractgmlobjecttypesStage.IsExternalInstance(elem) {
					forced_AixmabstractgmlobjecttypesStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmabstractgmlobjecttypesStage != nil {
		for inst := range stage.A_extension_12s {
			for _, elem := range inst.AbstractAircraftCharacteristicExtension {
				if elem != nil && !stage.AixmabstractgmlobjecttypesStage.IsExternalInstance(elem) {
					forced_AixmabstractgmlobjecttypesStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmabstractgmlobjecttypesStage != nil {
		for inst := range stage.A_extension_13s {
			for _, elem := range inst.AbstractAirspaceLayerExtension {
				if elem != nil && !stage.AixmabstractgmlobjecttypesStage.IsExternalInstance(elem) {
					forced_AixmabstractgmlobjecttypesStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmabstractgmlobjecttypesStage != nil {
		for inst := range stage.A_extension_14s {
			for _, elem := range inst.AbstractTimesheetExtension {
				if elem != nil && !stage.AixmabstractgmlobjecttypesStage.IsExternalInstance(elem) {
					forced_AixmabstractgmlobjecttypesStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmabstractgmlobjecttypesStage != nil {
		for inst := range stage.A_extension_2s {
			for _, elem := range inst.AbstractAirspaceGeometryComponentExtension {
				if elem != nil && !stage.AixmabstractgmlobjecttypesStage.IsExternalInstance(elem) {
					forced_AixmabstractgmlobjecttypesStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmabstractgmlobjecttypesStage != nil {
		for inst := range stage.A_extension_3s {
			for _, elem := range inst.AbstractPropertiesWithScheduleExtension {
				if elem != nil && !stage.AixmabstractgmlobjecttypesStage.IsExternalInstance(elem) {
					forced_AixmabstractgmlobjecttypesStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmabstractgmlobjecttypesStage != nil {
		for inst := range stage.A_extension_3s {
			for _, elem := range inst.AbstractAirspaceLayerClassExtension {
				if elem != nil && !stage.AixmabstractgmlobjecttypesStage.IsExternalInstance(elem) {
					forced_AixmabstractgmlobjecttypesStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmabstractgmlobjecttypesStage != nil {
		for inst := range stage.A_extension_4s {
			for _, elem := range inst.AbstractAirspaceVolumeExtension {
				if elem != nil && !stage.AixmabstractgmlobjecttypesStage.IsExternalInstance(elem) {
					forced_AixmabstractgmlobjecttypesStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmabstractgmlobjecttypesStage != nil {
		for inst := range stage.A_extension_5s {
			for _, elem := range inst.AbstractAirspaceVolumeDependencyExtension {
				if elem != nil && !stage.AixmabstractgmlobjecttypesStage.IsExternalInstance(elem) {
					forced_AixmabstractgmlobjecttypesStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmabstractgmlobjecttypesStage != nil {
		for inst := range stage.A_extension_6s {
			for _, elem := range inst.AbstractAuthorityForAirspaceExtension {
				if elem != nil && !stage.AixmabstractgmlobjecttypesStage.IsExternalInstance(elem) {
					forced_AixmabstractgmlobjecttypesStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmabstractgmlobjecttypesStage != nil {
		for inst := range stage.A_extension_7s {
			for _, elem := range inst.AbstractGeoBorderExtension {
				if elem != nil && !stage.AixmabstractgmlobjecttypesStage.IsExternalInstance(elem) {
					forced_AixmabstractgmlobjecttypesStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmabstractgmlobjecttypesStage != nil {
		for inst := range stage.A_extension_8s {
			for _, elem := range inst.AbstractElevatedCurveExtension {
				if elem != nil && !stage.AixmabstractgmlobjecttypesStage.IsExternalInstance(elem) {
					forced_AixmabstractgmlobjecttypesStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmabstractgmlobjecttypesStage != nil {
		for inst := range stage.A_extension_9s {
			for _, elem := range inst.AbstractElevatedSurfaceExtension {
				if elem != nil && !stage.AixmabstractgmlobjecttypesStage.IsExternalInstance(elem) {
					forced_AixmabstractgmlobjecttypesStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.AbstractPropertiesWithScheduleTypes {
			if inst.Identifier != nil && !stage.GmlStage.IsExternalInstance(inst.Identifier) {
				forced_GmlStage[inst.Identifier] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.AbstractPropertiesWithScheduleTypes {
			for _, elem := range inst.NameXSD {
				if elem != nil && !stage.GmlStage.IsExternalInstance(elem) {
					forced_GmlStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.AircraftCharacteristicTypes {
			if inst.Identifier != nil && !stage.GmlStage.IsExternalInstance(inst.Identifier) {
				forced_GmlStage[inst.Identifier] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.AircraftCharacteristicTypes {
			for _, elem := range inst.NameXSD {
				if elem != nil && !stage.GmlStage.IsExternalInstance(elem) {
					forced_GmlStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AircraftCharacteristicTypes {
			if inst.Type_XSD != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.Type_XSD) {
				forced_AixmdatatypesStage[inst.Type_XSD] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AircraftCharacteristicTypes {
			if inst.Engine != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.Engine) {
				forced_AixmdatatypesStage[inst.Engine] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AircraftCharacteristicTypes {
			if inst.NumberEngine != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.NumberEngine) {
				forced_AixmdatatypesStage[inst.NumberEngine] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AircraftCharacteristicTypes {
			if inst.TypeAircraftICAO != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.TypeAircraftICAO) {
				forced_AixmdatatypesStage[inst.TypeAircraftICAO] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AircraftCharacteristicTypes {
			if inst.AircraftLandingCategory != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.AircraftLandingCategory) {
				forced_AixmdatatypesStage[inst.AircraftLandingCategory] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AircraftCharacteristicTypes {
			if inst.WingSpan != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.WingSpan) {
				forced_AixmdatatypesStage[inst.WingSpan] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AircraftCharacteristicTypes {
			if inst.WingSpanInterpretation != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.WingSpanInterpretation) {
				forced_AixmdatatypesStage[inst.WingSpanInterpretation] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AircraftCharacteristicTypes {
			if inst.ClassWingSpan != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.ClassWingSpan) {
				forced_AixmdatatypesStage[inst.ClassWingSpan] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AircraftCharacteristicTypes {
			if inst.Weight != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.Weight) {
				forced_AixmdatatypesStage[inst.Weight] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AircraftCharacteristicTypes {
			if inst.WeightInterpretation != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.WeightInterpretation) {
				forced_AixmdatatypesStage[inst.WeightInterpretation] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AircraftCharacteristicTypes {
			if inst.Passengers != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.Passengers) {
				forced_AixmdatatypesStage[inst.Passengers] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AircraftCharacteristicTypes {
			if inst.PassengersInterpretation != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.PassengersInterpretation) {
				forced_AixmdatatypesStage[inst.PassengersInterpretation] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AircraftCharacteristicTypes {
			if inst.Speed != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.Speed) {
				forced_AixmdatatypesStage[inst.Speed] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AircraftCharacteristicTypes {
			if inst.SpeedInterpretation != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.SpeedInterpretation) {
				forced_AixmdatatypesStage[inst.SpeedInterpretation] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AircraftCharacteristicTypes {
			if inst.WakeTurbulence != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.WakeTurbulence) {
				forced_AixmdatatypesStage[inst.WakeTurbulence] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AircraftCharacteristicTypes {
			if inst.NavigationEquipment != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.NavigationEquipment) {
				forced_AixmdatatypesStage[inst.NavigationEquipment] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AircraftCharacteristicTypes {
			if inst.NavigationSpecification != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.NavigationSpecification) {
				forced_AixmdatatypesStage[inst.NavigationSpecification] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AircraftCharacteristicTypes {
			if inst.VerticalSeparationCapability != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.VerticalSeparationCapability) {
				forced_AixmdatatypesStage[inst.VerticalSeparationCapability] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AircraftCharacteristicTypes {
			if inst.AntiCollisionAndSeparationEquipment != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.AntiCollisionAndSeparationEquipment) {
				forced_AixmdatatypesStage[inst.AntiCollisionAndSeparationEquipment] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AircraftCharacteristicTypes {
			if inst.CommunicationEquipment != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.CommunicationEquipment) {
				forced_AixmdatatypesStage[inst.CommunicationEquipment] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AircraftCharacteristicTypes {
			if inst.SurveillanceEquipment != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.SurveillanceEquipment) {
				forced_AixmdatatypesStage[inst.SurveillanceEquipment] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.AirspaceActivationTypes {
			if inst.Identifier != nil && !stage.GmlStage.IsExternalInstance(inst.Identifier) {
				forced_GmlStage[inst.Identifier] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.AirspaceActivationTypes {
			for _, elem := range inst.NameXSD {
				if elem != nil && !stage.GmlStage.IsExternalInstance(elem) {
					forced_GmlStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AirspaceActivationTypes {
			if inst.Activity != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.Activity) {
				forced_AixmdatatypesStage[inst.Activity] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AirspaceActivationTypes {
			if inst.Status != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.Status) {
				forced_AixmdatatypesStage[inst.Status] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.AirspaceGeometryComponentTypes {
			if inst.Identifier != nil && !stage.GmlStage.IsExternalInstance(inst.Identifier) {
				forced_GmlStage[inst.Identifier] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.AirspaceGeometryComponentTypes {
			for _, elem := range inst.NameXSD {
				if elem != nil && !stage.GmlStage.IsExternalInstance(elem) {
					forced_GmlStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AirspaceGeometryComponentTypes {
			if inst.Operation != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.Operation) {
				forced_AixmdatatypesStage[inst.Operation] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AirspaceGeometryComponentTypes {
			if inst.OperationSequence != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.OperationSequence) {
				forced_AixmdatatypesStage[inst.OperationSequence] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.AirspaceLayerClassTypes {
			if inst.Identifier != nil && !stage.GmlStage.IsExternalInstance(inst.Identifier) {
				forced_GmlStage[inst.Identifier] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.AirspaceLayerClassTypes {
			for _, elem := range inst.NameXSD {
				if elem != nil && !stage.GmlStage.IsExternalInstance(elem) {
					forced_GmlStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AirspaceLayerClassTypes {
			if inst.Classification != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.Classification) {
				forced_AixmdatatypesStage[inst.Classification] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.AirspaceLayerTypes {
			if inst.Identifier != nil && !stage.GmlStage.IsExternalInstance(inst.Identifier) {
				forced_GmlStage[inst.Identifier] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.AirspaceLayerTypes {
			for _, elem := range inst.NameXSD {
				if elem != nil && !stage.GmlStage.IsExternalInstance(elem) {
					forced_GmlStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AirspaceLayerTypes {
			if inst.UpperLimit != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.UpperLimit) {
				forced_AixmdatatypesStage[inst.UpperLimit] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AirspaceLayerTypes {
			if inst.UpperLimitReference != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.UpperLimitReference) {
				forced_AixmdatatypesStage[inst.UpperLimitReference] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AirspaceLayerTypes {
			if inst.LowerLimit != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.LowerLimit) {
				forced_AixmdatatypesStage[inst.LowerLimit] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AirspaceLayerTypes {
			if inst.LowerLimitReference != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.LowerLimitReference) {
				forced_AixmdatatypesStage[inst.LowerLimitReference] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AirspaceLayerTypes {
			if inst.AltitudeInterpretation != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.AltitudeInterpretation) {
				forced_AixmdatatypesStage[inst.AltitudeInterpretation] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.AirspaceTimeSliceTypes {
			if inst.Identifier != nil && !stage.GmlStage.IsExternalInstance(inst.Identifier) {
				forced_GmlStage[inst.Identifier] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.AirspaceTimeSliceTypes {
			for _, elem := range inst.NameXSD {
				if elem != nil && !stage.GmlStage.IsExternalInstance(elem) {
					forced_GmlStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.AirspaceTimeSliceTypes {
			if inst.ValidTime != nil && !stage.GmlStage.IsExternalInstance(inst.ValidTime) {
				forced_GmlStage[inst.ValidTime] = true
			}
		}
	}
	if stage != nil && stage.AixmabstractgmlobjecttypesStage != nil {
		for inst := range stage.AirspaceTimeSliceTypes {
			if inst.TimeSliceMetadata != nil && !stage.AixmabstractgmlobjecttypesStage.IsExternalInstance(inst.TimeSliceMetadata) {
				forced_AixmabstractgmlobjecttypesStage[inst.TimeSliceMetadata] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.AirspaceTimeSliceTypes {
			if inst.FeatureLifetime != nil && !stage.GmlStage.IsExternalInstance(inst.FeatureLifetime) {
				forced_GmlStage[inst.FeatureLifetime] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AirspaceTimeSliceTypes {
			if inst.Type_XSD != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.Type_XSD) {
				forced_AixmdatatypesStage[inst.Type_XSD] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AirspaceTimeSliceTypes {
			if inst.Designator != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.Designator) {
				forced_AixmdatatypesStage[inst.Designator] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AirspaceTimeSliceTypes {
			if inst.LocalType != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.LocalType) {
				forced_AixmdatatypesStage[inst.LocalType] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AirspaceTimeSliceTypes {
			if inst.DesignatorICAO != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.DesignatorICAO) {
				forced_AixmdatatypesStage[inst.DesignatorICAO] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AirspaceTimeSliceTypes {
			if inst.ControlType != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.ControlType) {
				forced_AixmdatatypesStage[inst.ControlType] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AirspaceTimeSliceTypes {
			if inst.UpperLowerSeparation != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.UpperLowerSeparation) {
				forced_AixmdatatypesStage[inst.UpperLowerSeparation] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.AirspaceTypes {
			if inst.Identifier != nil && !stage.GmlStage.IsExternalInstance(inst.Identifier) {
				forced_GmlStage[inst.Identifier] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.AirspaceTypes {
			for _, elem := range inst.NameXSD {
				if elem != nil && !stage.GmlStage.IsExternalInstance(elem) {
					forced_GmlStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.AirspaceTypes {
			if inst.BoundedBy != nil && !stage.GmlStage.IsExternalInstance(inst.BoundedBy) {
				forced_GmlStage[inst.BoundedBy] = true
			}
		}
	}
	if stage != nil && stage.AixmabstractgmlobjecttypesStage != nil {
		for inst := range stage.AirspaceTypes {
			if inst.FeatureMetadata != nil && !stage.AixmabstractgmlobjecttypesStage.IsExternalInstance(inst.FeatureMetadata) {
				forced_AixmabstractgmlobjecttypesStage[inst.FeatureMetadata] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.AirspaceVolumeDependencyTypes {
			if inst.Identifier != nil && !stage.GmlStage.IsExternalInstance(inst.Identifier) {
				forced_GmlStage[inst.Identifier] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.AirspaceVolumeDependencyTypes {
			for _, elem := range inst.NameXSD {
				if elem != nil && !stage.GmlStage.IsExternalInstance(elem) {
					forced_GmlStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AirspaceVolumeDependencyTypes {
			if inst.Dependency != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.Dependency) {
				forced_AixmdatatypesStage[inst.Dependency] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.AirspaceVolumeTypes {
			if inst.Identifier != nil && !stage.GmlStage.IsExternalInstance(inst.Identifier) {
				forced_GmlStage[inst.Identifier] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.AirspaceVolumeTypes {
			for _, elem := range inst.NameXSD {
				if elem != nil && !stage.GmlStage.IsExternalInstance(elem) {
					forced_GmlStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AirspaceVolumeTypes {
			if inst.UpperLimit != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.UpperLimit) {
				forced_AixmdatatypesStage[inst.UpperLimit] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AirspaceVolumeTypes {
			if inst.UpperLimitReference != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.UpperLimitReference) {
				forced_AixmdatatypesStage[inst.UpperLimitReference] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AirspaceVolumeTypes {
			if inst.MaximumLimit != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.MaximumLimit) {
				forced_AixmdatatypesStage[inst.MaximumLimit] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AirspaceVolumeTypes {
			if inst.MaximumLimitReference != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.MaximumLimitReference) {
				forced_AixmdatatypesStage[inst.MaximumLimitReference] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AirspaceVolumeTypes {
			if inst.LowerLimit != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.LowerLimit) {
				forced_AixmdatatypesStage[inst.LowerLimit] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AirspaceVolumeTypes {
			if inst.LowerLimitReference != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.LowerLimitReference) {
				forced_AixmdatatypesStage[inst.LowerLimitReference] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AirspaceVolumeTypes {
			if inst.MinimumLimit != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.MinimumLimit) {
				forced_AixmdatatypesStage[inst.MinimumLimit] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AirspaceVolumeTypes {
			if inst.MinimumLimitReference != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.MinimumLimitReference) {
				forced_AixmdatatypesStage[inst.MinimumLimitReference] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AirspaceVolumeTypes {
			if inst.Width != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.Width) {
				forced_AixmdatatypesStage[inst.Width] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.AuthorityForAirspaceTimeSliceTypes {
			if inst.Identifier != nil && !stage.GmlStage.IsExternalInstance(inst.Identifier) {
				forced_GmlStage[inst.Identifier] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.AuthorityForAirspaceTimeSliceTypes {
			for _, elem := range inst.NameXSD {
				if elem != nil && !stage.GmlStage.IsExternalInstance(elem) {
					forced_GmlStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.AuthorityForAirspaceTimeSliceTypes {
			if inst.ValidTime != nil && !stage.GmlStage.IsExternalInstance(inst.ValidTime) {
				forced_GmlStage[inst.ValidTime] = true
			}
		}
	}
	if stage != nil && stage.AixmabstractgmlobjecttypesStage != nil {
		for inst := range stage.AuthorityForAirspaceTimeSliceTypes {
			if inst.TimeSliceMetadata != nil && !stage.AixmabstractgmlobjecttypesStage.IsExternalInstance(inst.TimeSliceMetadata) {
				forced_AixmabstractgmlobjecttypesStage[inst.TimeSliceMetadata] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.AuthorityForAirspaceTimeSliceTypes {
			if inst.FeatureLifetime != nil && !stage.GmlStage.IsExternalInstance(inst.FeatureLifetime) {
				forced_GmlStage[inst.FeatureLifetime] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AuthorityForAirspaceTimeSliceTypes {
			if inst.Type_XSD != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.Type_XSD) {
				forced_AixmdatatypesStage[inst.Type_XSD] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.AuthorityForAirspaceTypes {
			if inst.Identifier != nil && !stage.GmlStage.IsExternalInstance(inst.Identifier) {
				forced_GmlStage[inst.Identifier] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.AuthorityForAirspaceTypes {
			for _, elem := range inst.NameXSD {
				if elem != nil && !stage.GmlStage.IsExternalInstance(elem) {
					forced_GmlStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.AuthorityForAirspaceTypes {
			if inst.BoundedBy != nil && !stage.GmlStage.IsExternalInstance(inst.BoundedBy) {
				forced_GmlStage[inst.BoundedBy] = true
			}
		}
	}
	if stage != nil && stage.AixmabstractgmlobjecttypesStage != nil {
		for inst := range stage.AuthorityForAirspaceTypes {
			if inst.FeatureMetadata != nil && !stage.AixmabstractgmlobjecttypesStage.IsExternalInstance(inst.FeatureMetadata) {
				forced_AixmabstractgmlobjecttypesStage[inst.FeatureMetadata] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.CurveTypes {
			if inst.Identifier != nil && !stage.GmlStage.IsExternalInstance(inst.Identifier) {
				forced_GmlStage[inst.Identifier] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.CurveTypes {
			for _, elem := range inst.NameXSD {
				if elem != nil && !stage.GmlStage.IsExternalInstance(elem) {
					forced_GmlStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.CurveTypes {
			if inst.Segments != nil && !stage.GmlStage.IsExternalInstance(inst.Segments) {
				forced_GmlStage[inst.Segments] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.CurveTypes {
			if inst.HorizontalAccuracy != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.HorizontalAccuracy) {
				forced_AixmdatatypesStage[inst.HorizontalAccuracy] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.ElevatedCurveTypes {
			if inst.Identifier != nil && !stage.GmlStage.IsExternalInstance(inst.Identifier) {
				forced_GmlStage[inst.Identifier] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.ElevatedCurveTypes {
			for _, elem := range inst.NameXSD {
				if elem != nil && !stage.GmlStage.IsExternalInstance(elem) {
					forced_GmlStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.ElevatedCurveTypes {
			if inst.Segments != nil && !stage.GmlStage.IsExternalInstance(inst.Segments) {
				forced_GmlStage[inst.Segments] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.ElevatedCurveTypes {
			if inst.HorizontalAccuracy != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.HorizontalAccuracy) {
				forced_AixmdatatypesStage[inst.HorizontalAccuracy] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.ElevatedCurveTypes {
			if inst.Elevation != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.Elevation) {
				forced_AixmdatatypesStage[inst.Elevation] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.ElevatedCurveTypes {
			if inst.GeoidUndulation != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.GeoidUndulation) {
				forced_AixmdatatypesStage[inst.GeoidUndulation] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.ElevatedCurveTypes {
			if inst.VerticalDatum != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.VerticalDatum) {
				forced_AixmdatatypesStage[inst.VerticalDatum] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.ElevatedCurveTypes {
			if inst.VerticalAccuracy != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.VerticalAccuracy) {
				forced_AixmdatatypesStage[inst.VerticalAccuracy] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.ElevatedSurfaceTypes {
			if inst.Identifier != nil && !stage.GmlStage.IsExternalInstance(inst.Identifier) {
				forced_GmlStage[inst.Identifier] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.ElevatedSurfaceTypes {
			for _, elem := range inst.NameXSD {
				if elem != nil && !stage.GmlStage.IsExternalInstance(elem) {
					forced_GmlStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.ElevatedSurfaceTypes {
			if inst.Patches != nil && !stage.GmlStage.IsExternalInstance(inst.Patches) {
				forced_GmlStage[inst.Patches] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.ElevatedSurfaceTypes {
			if inst.HorizontalAccuracy != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.HorizontalAccuracy) {
				forced_AixmdatatypesStage[inst.HorizontalAccuracy] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.ElevatedSurfaceTypes {
			if inst.Elevation != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.Elevation) {
				forced_AixmdatatypesStage[inst.Elevation] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.ElevatedSurfaceTypes {
			if inst.GeoidUndulation != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.GeoidUndulation) {
				forced_AixmdatatypesStage[inst.GeoidUndulation] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.ElevatedSurfaceTypes {
			if inst.VerticalDatum != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.VerticalDatum) {
				forced_AixmdatatypesStage[inst.VerticalDatum] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.ElevatedSurfaceTypes {
			if inst.VerticalAccuracy != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.VerticalAccuracy) {
				forced_AixmdatatypesStage[inst.VerticalAccuracy] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.GeoBorderTimeSliceTypes {
			if inst.Identifier != nil && !stage.GmlStage.IsExternalInstance(inst.Identifier) {
				forced_GmlStage[inst.Identifier] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.GeoBorderTimeSliceTypes {
			for _, elem := range inst.NameXSD {
				if elem != nil && !stage.GmlStage.IsExternalInstance(elem) {
					forced_GmlStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.GeoBorderTimeSliceTypes {
			if inst.ValidTime != nil && !stage.GmlStage.IsExternalInstance(inst.ValidTime) {
				forced_GmlStage[inst.ValidTime] = true
			}
		}
	}
	if stage != nil && stage.AixmabstractgmlobjecttypesStage != nil {
		for inst := range stage.GeoBorderTimeSliceTypes {
			if inst.TimeSliceMetadata != nil && !stage.AixmabstractgmlobjecttypesStage.IsExternalInstance(inst.TimeSliceMetadata) {
				forced_AixmabstractgmlobjecttypesStage[inst.TimeSliceMetadata] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.GeoBorderTimeSliceTypes {
			if inst.FeatureLifetime != nil && !stage.GmlStage.IsExternalInstance(inst.FeatureLifetime) {
				forced_GmlStage[inst.FeatureLifetime] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.GeoBorderTimeSliceTypes {
			if inst.Type_XSD != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.Type_XSD) {
				forced_AixmdatatypesStage[inst.Type_XSD] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.GeoBorderTypes {
			if inst.Identifier != nil && !stage.GmlStage.IsExternalInstance(inst.Identifier) {
				forced_GmlStage[inst.Identifier] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.GeoBorderTypes {
			for _, elem := range inst.NameXSD {
				if elem != nil && !stage.GmlStage.IsExternalInstance(elem) {
					forced_GmlStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.GeoBorderTypes {
			if inst.BoundedBy != nil && !stage.GmlStage.IsExternalInstance(inst.BoundedBy) {
				forced_GmlStage[inst.BoundedBy] = true
			}
		}
	}
	if stage != nil && stage.AixmabstractgmlobjecttypesStage != nil {
		for inst := range stage.GeoBorderTypes {
			if inst.FeatureMetadata != nil && !stage.AixmabstractgmlobjecttypesStage.IsExternalInstance(inst.FeatureMetadata) {
				forced_AixmabstractgmlobjecttypesStage[inst.FeatureMetadata] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.LinguisticNoteTypes {
			if inst.Identifier != nil && !stage.GmlStage.IsExternalInstance(inst.Identifier) {
				forced_GmlStage[inst.Identifier] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.LinguisticNoteTypes {
			for _, elem := range inst.NameXSD {
				if elem != nil && !stage.GmlStage.IsExternalInstance(elem) {
					forced_GmlStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.LinguisticNoteTypes {
			if inst.Note != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.Note) {
				forced_AixmdatatypesStage[inst.Note] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.NoteTypes {
			if inst.Identifier != nil && !stage.GmlStage.IsExternalInstance(inst.Identifier) {
				forced_GmlStage[inst.Identifier] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.NoteTypes {
			for _, elem := range inst.NameXSD {
				if elem != nil && !stage.GmlStage.IsExternalInstance(elem) {
					forced_GmlStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.NoteTypes {
			if inst.PropertyName != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.PropertyName) {
				forced_AixmdatatypesStage[inst.PropertyName] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.NoteTypes {
			if inst.Purpose != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.Purpose) {
				forced_AixmdatatypesStage[inst.Purpose] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.SurfaceTypes {
			if inst.Identifier != nil && !stage.GmlStage.IsExternalInstance(inst.Identifier) {
				forced_GmlStage[inst.Identifier] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.SurfaceTypes {
			for _, elem := range inst.NameXSD {
				if elem != nil && !stage.GmlStage.IsExternalInstance(elem) {
					forced_GmlStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.SurfaceTypes {
			if inst.Patches != nil && !stage.GmlStage.IsExternalInstance(inst.Patches) {
				forced_GmlStage[inst.Patches] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.SurfaceTypes {
			if inst.HorizontalAccuracy != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.HorizontalAccuracy) {
				forced_AixmdatatypesStage[inst.HorizontalAccuracy] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.TimesheetTypes {
			if inst.Identifier != nil && !stage.GmlStage.IsExternalInstance(inst.Identifier) {
				forced_GmlStage[inst.Identifier] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.TimesheetTypes {
			for _, elem := range inst.NameXSD {
				if elem != nil && !stage.GmlStage.IsExternalInstance(elem) {
					forced_GmlStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.TimesheetTypes {
			if inst.TimeReference != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.TimeReference) {
				forced_AixmdatatypesStage[inst.TimeReference] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.TimesheetTypes {
			if inst.StartDate != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.StartDate) {
				forced_AixmdatatypesStage[inst.StartDate] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.TimesheetTypes {
			if inst.EndDate != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.EndDate) {
				forced_AixmdatatypesStage[inst.EndDate] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.TimesheetTypes {
			if inst.Day != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.Day) {
				forced_AixmdatatypesStage[inst.Day] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.TimesheetTypes {
			if inst.DayTil != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.DayTil) {
				forced_AixmdatatypesStage[inst.DayTil] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.TimesheetTypes {
			if inst.StartTime != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.StartTime) {
				forced_AixmdatatypesStage[inst.StartTime] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.TimesheetTypes {
			if inst.StartEvent != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.StartEvent) {
				forced_AixmdatatypesStage[inst.StartEvent] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.TimesheetTypes {
			if inst.StartTimeRelativeEvent != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.StartTimeRelativeEvent) {
				forced_AixmdatatypesStage[inst.StartTimeRelativeEvent] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.TimesheetTypes {
			if inst.StartEventInterpretation != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.StartEventInterpretation) {
				forced_AixmdatatypesStage[inst.StartEventInterpretation] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.TimesheetTypes {
			if inst.EndTime != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.EndTime) {
				forced_AixmdatatypesStage[inst.EndTime] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.TimesheetTypes {
			if inst.EndEvent != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.EndEvent) {
				forced_AixmdatatypesStage[inst.EndEvent] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.TimesheetTypes {
			if inst.EndTimeRelativeEvent != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.EndTimeRelativeEvent) {
				forced_AixmdatatypesStage[inst.EndTimeRelativeEvent] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.TimesheetTypes {
			if inst.EndEventInterpretation != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.EndEventInterpretation) {
				forced_AixmdatatypesStage[inst.EndEventInterpretation] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.TimesheetTypes {
			if inst.DaylightSavingAdjust != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.DaylightSavingAdjust) {
				forced_AixmdatatypesStage[inst.DaylightSavingAdjust] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.TimesheetTypes {
			if inst.Excluded != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.Excluded) {
				forced_AixmdatatypesStage[inst.Excluded] = true
			}
		}
	}
	if stage.XlinkStage != nil {
		stage.XlinkStage.SetForcedExportInstances(forced_XlinkStage)
		defer stage.XlinkStage.SetForcedExportInstances(nil)
	}
	if stage.GmlStage != nil {
		stage.GmlStage.SetForcedExportInstances(forced_GmlStage)
		defer stage.GmlStage.SetForcedExportInstances(nil)
	}
	if stage.AixmabstractgmlobjecttypesStage != nil {
		stage.AixmabstractgmlobjecttypesStage.SetForcedExportInstances(forced_AixmabstractgmlobjecttypesStage)
		defer stage.AixmabstractgmlobjecttypesStage.SetForcedExportInstances(nil)
	}
	if stage.AixmdatatypesStage != nil {
		stage.AixmdatatypesStage.SetForcedExportInstances(forced_AixmdatatypesStage)
		defer stage.AixmdatatypesStage.SetForcedExportInstances(nil)
	}

	if stage.XlinkStage != nil {
		if stage.XlinkStage.HasLocalInstances() || len(stage.XlinkStage.GetKnownExportsMap()) > 0 {
			subCode, subImports, errSub := stage.XlinkStage.MarshallOwnDirectoryCode("data", nil)
			if errSub != nil {
				return nil, errSub
			}
			files[stage.XlinkStage.GetDirStageFileName()] = []byte(subCode)
			for impP, srcD := range subImports {
				collectExtImportMod(impP, srcD)
			}
		}
	}
	if stage.GmlStage != nil {
		if stage.GmlStage.HasLocalInstances() || len(stage.GmlStage.GetKnownExportsMap()) > 0 {
			subCode, subImports, errSub := stage.GmlStage.MarshallOwnDirectoryCode("data", nil)
			if errSub != nil {
				return nil, errSub
			}
			files[stage.GmlStage.GetDirStageFileName()] = []byte(subCode)
			for impP, srcD := range subImports {
				collectExtImportMod(impP, srcD)
			}
		}
	}
	if stage.AixmabstractgmlobjecttypesStage != nil {
		if stage.AixmabstractgmlobjecttypesStage.HasLocalInstances() || len(stage.AixmabstractgmlobjecttypesStage.GetKnownExportsMap()) > 0 {
			subCode, subImports, errSub := stage.AixmabstractgmlobjecttypesStage.MarshallOwnDirectoryCode("data", nil)
			if errSub != nil {
				return nil, errSub
			}
			files[stage.AixmabstractgmlobjecttypesStage.GetDirStageFileName()] = []byte(subCode)
			for impP, srcD := range subImports {
				collectExtImportMod(impP, srcD)
			}
		}
	}
	if stage.AixmdatatypesStage != nil {
		if stage.AixmdatatypesStage.HasLocalInstances() || len(stage.AixmdatatypesStage.GetKnownExportsMap()) > 0 {
			subCode, subImports, errSub := stage.AixmdatatypesStage.MarshallOwnDirectoryCode("data", nil)
			if errSub != nil {
				return nil, errSub
			}
			files[stage.AixmdatatypesStage.GetDirStageFileName()] = []byte(subCode)
			for impP, srcD := range subImports {
				collectExtImportMod(impP, srcD)
			}
		}
	}
	code, ownImports, err := stage.MarshallOwnDirectoryCode("data", nil)
	if err != nil {
		return nil, err
	}
	files["stage_aixmfeatures.go"] = []byte(code)
	for impP, srcD := range ownImports {
		collectExtImportMod(impP, srcD)
	}

	if !skip {
		if dirName == "" {
			dirName = "gong_data"
		}
		formattedGoMod, _, err := gong_runtime.BuildMultiDataGoMod(dirName, modPaths, extraReplaces, existingGoMod)
		if err != nil {
			return nil, err
		}
		if len(formattedGoMod) > 0 {
			files["go.mod"] = formattedGoMod
		}
	}

	return files, nil
}

// MarshallToDirectoryString marshals this stage's own content into a Go source file string
// suitable for directory-based module persistence (exposing StageAixmfeatures).
func (stage *Stage) MarshallToDirectoryString(packageName string) (res string, err error) {
	res, _, err = stage.MarshallOwnDirectoryCode(packageName, nil)
	return res, err
}

// MarshallOwnDirectoryCode marshals this stage's own content and returns both the Go source code
// and any external persistence data import paths -> sourceDirs referenced by pointers.
func (stage *Stage) MarshallOwnDirectoryCode(packageName string, existingFileBytes []byte) (res string, extImportDirs map[string]string, err error) {
	if packageName == "" {
		packageName = "data"
	}
	if len(existingFileBytes) > 0 && !stage.IsSuppressingTombstones() {
		for _, ev := range gong_runtime.ScanBytesExportedVars("stage_aixmfeatures.go", existingFileBytes) {
			stage.RecordKnownExport(ev.Ident, ev.StructName, ev.Order)
		}
	}

	var exportedVars strings.Builder
	var declarations strings.Builder
	var values strings.Builder
	var pointers strings.Builder
	var epilogue strings.Builder
	activeExportIdents := make(map[string]bool)
	extDataImports := make(map[string]string)
	extDataImportDirs := make(map[string]string)
	hasExportedStaged := false
	_ = activeExportIdents
	_ = extDataImports
	_ = extDataImportDirs
	_ = hasExportedStaged

	if stage != nil {
		for _, a_extension := range __gong__sortStageSetInstances(stage.A_extensions, stage.A_extension_stagedOrder) {
			if stage.IsExternalInstance(a_extension) {
				continue
			}
			a_extensionIdent := a_extension.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(a_extension)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(a_extension)
				stage.RecordKnownExport(expIdent, "A_extension", a_extension.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &aixmfeatures.A_extension{Name: %s}", expIdent, __gong__toRawStringLiteral(a_extension.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", a_extensionIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.A_extension{Name: %s}).Stage(stage)", a_extensionIdent, __gong__toRawStringLiteral(a_extension.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", a_extensionIdent, __gong__toRawStringLiteral(a_extension.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Owns = %t", a_extensionIdent, a_extension.Owns))
			for _, elem := range a_extension.AbstractAirspaceExtension {
				if elem == nil {
					continue
				}
				if stage.AixmabstractgmlobjecttypesStage != nil {
					if extRef, isExt := stage.AixmabstractgmlobjecttypesStage.GetExternalExport(elem); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmabstractgmlobjecttypesStage.GongGetExportIdentifier(elem)
					pointers.WriteString(fmt.Sprintf("\n\t%s.AbstractAirspaceExtension = append(%s.AbstractAirspaceExtension, %s)", a_extensionIdent, a_extensionIdent, targetIdent))
				}
			}
		}
	}
	if stage != nil {
		for _, a_extension_1 := range __gong__sortStageSetInstances(stage.A_extension_1s, stage.A_extension_1_stagedOrder) {
			if stage.IsExternalInstance(a_extension_1) {
				continue
			}
			a_extension_1Ident := a_extension_1.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(a_extension_1)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(a_extension_1)
				stage.RecordKnownExport(expIdent, "A_extension_1", a_extension_1.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &aixmfeatures.A_extension_1{Name: %s}", expIdent, __gong__toRawStringLiteral(a_extension_1.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", a_extension_1Ident, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.A_extension_1{Name: %s}).Stage(stage)", a_extension_1Ident, __gong__toRawStringLiteral(a_extension_1.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", a_extension_1Ident, __gong__toRawStringLiteral(a_extension_1.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Owns = %t", a_extension_1Ident, a_extension_1.Owns))
			for _, elem := range a_extension_1.AbstractPropertiesWithScheduleExtension {
				if elem == nil {
					continue
				}
				if stage.AixmabstractgmlobjecttypesStage != nil {
					if extRef, isExt := stage.AixmabstractgmlobjecttypesStage.GetExternalExport(elem); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmabstractgmlobjecttypesStage.GongGetExportIdentifier(elem)
					pointers.WriteString(fmt.Sprintf("\n\t%s.AbstractPropertiesWithScheduleExtension = append(%s.AbstractPropertiesWithScheduleExtension, %s)", a_extension_1Ident, a_extension_1Ident, targetIdent))
				}
			}
			for _, elem := range a_extension_1.AbstractAirspaceActivationExtension {
				if elem == nil {
					continue
				}
				if stage.AixmabstractgmlobjecttypesStage != nil {
					if extRef, isExt := stage.AixmabstractgmlobjecttypesStage.GetExternalExport(elem); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmabstractgmlobjecttypesStage.GongGetExportIdentifier(elem)
					pointers.WriteString(fmt.Sprintf("\n\t%s.AbstractAirspaceActivationExtension = append(%s.AbstractAirspaceActivationExtension, %s)", a_extension_1Ident, a_extension_1Ident, targetIdent))
				}
			}
		}
	}
	if stage != nil {
		for _, a_extension_10 := range __gong__sortStageSetInstances(stage.A_extension_10s, stage.A_extension_10_stagedOrder) {
			if stage.IsExternalInstance(a_extension_10) {
				continue
			}
			a_extension_10Ident := a_extension_10.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(a_extension_10)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(a_extension_10)
				stage.RecordKnownExport(expIdent, "A_extension_10", a_extension_10.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &aixmfeatures.A_extension_10{Name: %s}", expIdent, __gong__toRawStringLiteral(a_extension_10.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", a_extension_10Ident, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.A_extension_10{Name: %s}).Stage(stage)", a_extension_10Ident, __gong__toRawStringLiteral(a_extension_10.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", a_extension_10Ident, __gong__toRawStringLiteral(a_extension_10.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Owns = %t", a_extension_10Ident, a_extension_10.Owns))
			for _, elem := range a_extension_10.AbstractLinguisticNoteExtension {
				if elem == nil {
					continue
				}
				if stage.AixmabstractgmlobjecttypesStage != nil {
					if extRef, isExt := stage.AixmabstractgmlobjecttypesStage.GetExternalExport(elem); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmabstractgmlobjecttypesStage.GongGetExportIdentifier(elem)
					pointers.WriteString(fmt.Sprintf("\n\t%s.AbstractLinguisticNoteExtension = append(%s.AbstractLinguisticNoteExtension, %s)", a_extension_10Ident, a_extension_10Ident, targetIdent))
				}
			}
		}
	}
	if stage != nil {
		for _, a_extension_11 := range __gong__sortStageSetInstances(stage.A_extension_11s, stage.A_extension_11_stagedOrder) {
			if stage.IsExternalInstance(a_extension_11) {
				continue
			}
			a_extension_11Ident := a_extension_11.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(a_extension_11)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(a_extension_11)
				stage.RecordKnownExport(expIdent, "A_extension_11", a_extension_11.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &aixmfeatures.A_extension_11{Name: %s}", expIdent, __gong__toRawStringLiteral(a_extension_11.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", a_extension_11Ident, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.A_extension_11{Name: %s}).Stage(stage)", a_extension_11Ident, __gong__toRawStringLiteral(a_extension_11.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", a_extension_11Ident, __gong__toRawStringLiteral(a_extension_11.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Owns = %t", a_extension_11Ident, a_extension_11.Owns))
			for _, elem := range a_extension_11.AbstractNoteExtension {
				if elem == nil {
					continue
				}
				if stage.AixmabstractgmlobjecttypesStage != nil {
					if extRef, isExt := stage.AixmabstractgmlobjecttypesStage.GetExternalExport(elem); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmabstractgmlobjecttypesStage.GongGetExportIdentifier(elem)
					pointers.WriteString(fmt.Sprintf("\n\t%s.AbstractNoteExtension = append(%s.AbstractNoteExtension, %s)", a_extension_11Ident, a_extension_11Ident, targetIdent))
				}
			}
		}
	}
	if stage != nil {
		for _, a_extension_12 := range __gong__sortStageSetInstances(stage.A_extension_12s, stage.A_extension_12_stagedOrder) {
			if stage.IsExternalInstance(a_extension_12) {
				continue
			}
			a_extension_12Ident := a_extension_12.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(a_extension_12)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(a_extension_12)
				stage.RecordKnownExport(expIdent, "A_extension_12", a_extension_12.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &aixmfeatures.A_extension_12{Name: %s}", expIdent, __gong__toRawStringLiteral(a_extension_12.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", a_extension_12Ident, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.A_extension_12{Name: %s}).Stage(stage)", a_extension_12Ident, __gong__toRawStringLiteral(a_extension_12.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", a_extension_12Ident, __gong__toRawStringLiteral(a_extension_12.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Owns = %t", a_extension_12Ident, a_extension_12.Owns))
			for _, elem := range a_extension_12.AbstractAircraftCharacteristicExtension {
				if elem == nil {
					continue
				}
				if stage.AixmabstractgmlobjecttypesStage != nil {
					if extRef, isExt := stage.AixmabstractgmlobjecttypesStage.GetExternalExport(elem); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmabstractgmlobjecttypesStage.GongGetExportIdentifier(elem)
					pointers.WriteString(fmt.Sprintf("\n\t%s.AbstractAircraftCharacteristicExtension = append(%s.AbstractAircraftCharacteristicExtension, %s)", a_extension_12Ident, a_extension_12Ident, targetIdent))
				}
			}
		}
	}
	if stage != nil {
		for _, a_extension_13 := range __gong__sortStageSetInstances(stage.A_extension_13s, stage.A_extension_13_stagedOrder) {
			if stage.IsExternalInstance(a_extension_13) {
				continue
			}
			a_extension_13Ident := a_extension_13.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(a_extension_13)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(a_extension_13)
				stage.RecordKnownExport(expIdent, "A_extension_13", a_extension_13.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &aixmfeatures.A_extension_13{Name: %s}", expIdent, __gong__toRawStringLiteral(a_extension_13.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", a_extension_13Ident, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.A_extension_13{Name: %s}).Stage(stage)", a_extension_13Ident, __gong__toRawStringLiteral(a_extension_13.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", a_extension_13Ident, __gong__toRawStringLiteral(a_extension_13.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Owns = %t", a_extension_13Ident, a_extension_13.Owns))
			for _, elem := range a_extension_13.AbstractAirspaceLayerExtension {
				if elem == nil {
					continue
				}
				if stage.AixmabstractgmlobjecttypesStage != nil {
					if extRef, isExt := stage.AixmabstractgmlobjecttypesStage.GetExternalExport(elem); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmabstractgmlobjecttypesStage.GongGetExportIdentifier(elem)
					pointers.WriteString(fmt.Sprintf("\n\t%s.AbstractAirspaceLayerExtension = append(%s.AbstractAirspaceLayerExtension, %s)", a_extension_13Ident, a_extension_13Ident, targetIdent))
				}
			}
		}
	}
	if stage != nil {
		for _, a_extension_14 := range __gong__sortStageSetInstances(stage.A_extension_14s, stage.A_extension_14_stagedOrder) {
			if stage.IsExternalInstance(a_extension_14) {
				continue
			}
			a_extension_14Ident := a_extension_14.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(a_extension_14)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(a_extension_14)
				stage.RecordKnownExport(expIdent, "A_extension_14", a_extension_14.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &aixmfeatures.A_extension_14{Name: %s}", expIdent, __gong__toRawStringLiteral(a_extension_14.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", a_extension_14Ident, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.A_extension_14{Name: %s}).Stage(stage)", a_extension_14Ident, __gong__toRawStringLiteral(a_extension_14.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", a_extension_14Ident, __gong__toRawStringLiteral(a_extension_14.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Owns = %t", a_extension_14Ident, a_extension_14.Owns))
			for _, elem := range a_extension_14.AbstractTimesheetExtension {
				if elem == nil {
					continue
				}
				if stage.AixmabstractgmlobjecttypesStage != nil {
					if extRef, isExt := stage.AixmabstractgmlobjecttypesStage.GetExternalExport(elem); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmabstractgmlobjecttypesStage.GongGetExportIdentifier(elem)
					pointers.WriteString(fmt.Sprintf("\n\t%s.AbstractTimesheetExtension = append(%s.AbstractTimesheetExtension, %s)", a_extension_14Ident, a_extension_14Ident, targetIdent))
				}
			}
		}
	}
	if stage != nil {
		for _, a_extension_2 := range __gong__sortStageSetInstances(stage.A_extension_2s, stage.A_extension_2_stagedOrder) {
			if stage.IsExternalInstance(a_extension_2) {
				continue
			}
			a_extension_2Ident := a_extension_2.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(a_extension_2)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(a_extension_2)
				stage.RecordKnownExport(expIdent, "A_extension_2", a_extension_2.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &aixmfeatures.A_extension_2{Name: %s}", expIdent, __gong__toRawStringLiteral(a_extension_2.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", a_extension_2Ident, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.A_extension_2{Name: %s}).Stage(stage)", a_extension_2Ident, __gong__toRawStringLiteral(a_extension_2.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", a_extension_2Ident, __gong__toRawStringLiteral(a_extension_2.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Owns = %t", a_extension_2Ident, a_extension_2.Owns))
			for _, elem := range a_extension_2.AbstractAirspaceGeometryComponentExtension {
				if elem == nil {
					continue
				}
				if stage.AixmabstractgmlobjecttypesStage != nil {
					if extRef, isExt := stage.AixmabstractgmlobjecttypesStage.GetExternalExport(elem); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmabstractgmlobjecttypesStage.GongGetExportIdentifier(elem)
					pointers.WriteString(fmt.Sprintf("\n\t%s.AbstractAirspaceGeometryComponentExtension = append(%s.AbstractAirspaceGeometryComponentExtension, %s)", a_extension_2Ident, a_extension_2Ident, targetIdent))
				}
			}
		}
	}
	if stage != nil {
		for _, a_extension_3 := range __gong__sortStageSetInstances(stage.A_extension_3s, stage.A_extension_3_stagedOrder) {
			if stage.IsExternalInstance(a_extension_3) {
				continue
			}
			a_extension_3Ident := a_extension_3.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(a_extension_3)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(a_extension_3)
				stage.RecordKnownExport(expIdent, "A_extension_3", a_extension_3.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &aixmfeatures.A_extension_3{Name: %s}", expIdent, __gong__toRawStringLiteral(a_extension_3.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", a_extension_3Ident, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.A_extension_3{Name: %s}).Stage(stage)", a_extension_3Ident, __gong__toRawStringLiteral(a_extension_3.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", a_extension_3Ident, __gong__toRawStringLiteral(a_extension_3.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Owns = %t", a_extension_3Ident, a_extension_3.Owns))
			for _, elem := range a_extension_3.AbstractPropertiesWithScheduleExtension {
				if elem == nil {
					continue
				}
				if stage.AixmabstractgmlobjecttypesStage != nil {
					if extRef, isExt := stage.AixmabstractgmlobjecttypesStage.GetExternalExport(elem); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmabstractgmlobjecttypesStage.GongGetExportIdentifier(elem)
					pointers.WriteString(fmt.Sprintf("\n\t%s.AbstractPropertiesWithScheduleExtension = append(%s.AbstractPropertiesWithScheduleExtension, %s)", a_extension_3Ident, a_extension_3Ident, targetIdent))
				}
			}
			for _, elem := range a_extension_3.AbstractAirspaceLayerClassExtension {
				if elem == nil {
					continue
				}
				if stage.AixmabstractgmlobjecttypesStage != nil {
					if extRef, isExt := stage.AixmabstractgmlobjecttypesStage.GetExternalExport(elem); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmabstractgmlobjecttypesStage.GongGetExportIdentifier(elem)
					pointers.WriteString(fmt.Sprintf("\n\t%s.AbstractAirspaceLayerClassExtension = append(%s.AbstractAirspaceLayerClassExtension, %s)", a_extension_3Ident, a_extension_3Ident, targetIdent))
				}
			}
		}
	}
	if stage != nil {
		for _, a_extension_4 := range __gong__sortStageSetInstances(stage.A_extension_4s, stage.A_extension_4_stagedOrder) {
			if stage.IsExternalInstance(a_extension_4) {
				continue
			}
			a_extension_4Ident := a_extension_4.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(a_extension_4)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(a_extension_4)
				stage.RecordKnownExport(expIdent, "A_extension_4", a_extension_4.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &aixmfeatures.A_extension_4{Name: %s}", expIdent, __gong__toRawStringLiteral(a_extension_4.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", a_extension_4Ident, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.A_extension_4{Name: %s}).Stage(stage)", a_extension_4Ident, __gong__toRawStringLiteral(a_extension_4.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", a_extension_4Ident, __gong__toRawStringLiteral(a_extension_4.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Owns = %t", a_extension_4Ident, a_extension_4.Owns))
			for _, elem := range a_extension_4.AbstractAirspaceVolumeExtension {
				if elem == nil {
					continue
				}
				if stage.AixmabstractgmlobjecttypesStage != nil {
					if extRef, isExt := stage.AixmabstractgmlobjecttypesStage.GetExternalExport(elem); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmabstractgmlobjecttypesStage.GongGetExportIdentifier(elem)
					pointers.WriteString(fmt.Sprintf("\n\t%s.AbstractAirspaceVolumeExtension = append(%s.AbstractAirspaceVolumeExtension, %s)", a_extension_4Ident, a_extension_4Ident, targetIdent))
				}
			}
		}
	}
	if stage != nil {
		for _, a_extension_5 := range __gong__sortStageSetInstances(stage.A_extension_5s, stage.A_extension_5_stagedOrder) {
			if stage.IsExternalInstance(a_extension_5) {
				continue
			}
			a_extension_5Ident := a_extension_5.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(a_extension_5)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(a_extension_5)
				stage.RecordKnownExport(expIdent, "A_extension_5", a_extension_5.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &aixmfeatures.A_extension_5{Name: %s}", expIdent, __gong__toRawStringLiteral(a_extension_5.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", a_extension_5Ident, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.A_extension_5{Name: %s}).Stage(stage)", a_extension_5Ident, __gong__toRawStringLiteral(a_extension_5.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", a_extension_5Ident, __gong__toRawStringLiteral(a_extension_5.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Owns = %t", a_extension_5Ident, a_extension_5.Owns))
			for _, elem := range a_extension_5.AbstractAirspaceVolumeDependencyExtension {
				if elem == nil {
					continue
				}
				if stage.AixmabstractgmlobjecttypesStage != nil {
					if extRef, isExt := stage.AixmabstractgmlobjecttypesStage.GetExternalExport(elem); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmabstractgmlobjecttypesStage.GongGetExportIdentifier(elem)
					pointers.WriteString(fmt.Sprintf("\n\t%s.AbstractAirspaceVolumeDependencyExtension = append(%s.AbstractAirspaceVolumeDependencyExtension, %s)", a_extension_5Ident, a_extension_5Ident, targetIdent))
				}
			}
		}
	}
	if stage != nil {
		for _, a_extension_6 := range __gong__sortStageSetInstances(stage.A_extension_6s, stage.A_extension_6_stagedOrder) {
			if stage.IsExternalInstance(a_extension_6) {
				continue
			}
			a_extension_6Ident := a_extension_6.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(a_extension_6)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(a_extension_6)
				stage.RecordKnownExport(expIdent, "A_extension_6", a_extension_6.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &aixmfeatures.A_extension_6{Name: %s}", expIdent, __gong__toRawStringLiteral(a_extension_6.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", a_extension_6Ident, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.A_extension_6{Name: %s}).Stage(stage)", a_extension_6Ident, __gong__toRawStringLiteral(a_extension_6.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", a_extension_6Ident, __gong__toRawStringLiteral(a_extension_6.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Owns = %t", a_extension_6Ident, a_extension_6.Owns))
			for _, elem := range a_extension_6.AbstractAuthorityForAirspaceExtension {
				if elem == nil {
					continue
				}
				if stage.AixmabstractgmlobjecttypesStage != nil {
					if extRef, isExt := stage.AixmabstractgmlobjecttypesStage.GetExternalExport(elem); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmabstractgmlobjecttypesStage.GongGetExportIdentifier(elem)
					pointers.WriteString(fmt.Sprintf("\n\t%s.AbstractAuthorityForAirspaceExtension = append(%s.AbstractAuthorityForAirspaceExtension, %s)", a_extension_6Ident, a_extension_6Ident, targetIdent))
				}
			}
		}
	}
	if stage != nil {
		for _, a_extension_7 := range __gong__sortStageSetInstances(stage.A_extension_7s, stage.A_extension_7_stagedOrder) {
			if stage.IsExternalInstance(a_extension_7) {
				continue
			}
			a_extension_7Ident := a_extension_7.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(a_extension_7)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(a_extension_7)
				stage.RecordKnownExport(expIdent, "A_extension_7", a_extension_7.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &aixmfeatures.A_extension_7{Name: %s}", expIdent, __gong__toRawStringLiteral(a_extension_7.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", a_extension_7Ident, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.A_extension_7{Name: %s}).Stage(stage)", a_extension_7Ident, __gong__toRawStringLiteral(a_extension_7.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", a_extension_7Ident, __gong__toRawStringLiteral(a_extension_7.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Owns = %t", a_extension_7Ident, a_extension_7.Owns))
			for _, elem := range a_extension_7.AbstractGeoBorderExtension {
				if elem == nil {
					continue
				}
				if stage.AixmabstractgmlobjecttypesStage != nil {
					if extRef, isExt := stage.AixmabstractgmlobjecttypesStage.GetExternalExport(elem); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmabstractgmlobjecttypesStage.GongGetExportIdentifier(elem)
					pointers.WriteString(fmt.Sprintf("\n\t%s.AbstractGeoBorderExtension = append(%s.AbstractGeoBorderExtension, %s)", a_extension_7Ident, a_extension_7Ident, targetIdent))
				}
			}
		}
	}
	if stage != nil {
		for _, a_extension_8 := range __gong__sortStageSetInstances(stage.A_extension_8s, stage.A_extension_8_stagedOrder) {
			if stage.IsExternalInstance(a_extension_8) {
				continue
			}
			a_extension_8Ident := a_extension_8.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(a_extension_8)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(a_extension_8)
				stage.RecordKnownExport(expIdent, "A_extension_8", a_extension_8.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &aixmfeatures.A_extension_8{Name: %s}", expIdent, __gong__toRawStringLiteral(a_extension_8.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", a_extension_8Ident, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.A_extension_8{Name: %s}).Stage(stage)", a_extension_8Ident, __gong__toRawStringLiteral(a_extension_8.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", a_extension_8Ident, __gong__toRawStringLiteral(a_extension_8.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Owns = %t", a_extension_8Ident, a_extension_8.Owns))
			for _, elem := range a_extension_8.AbstractElevatedCurveExtension {
				if elem == nil {
					continue
				}
				if stage.AixmabstractgmlobjecttypesStage != nil {
					if extRef, isExt := stage.AixmabstractgmlobjecttypesStage.GetExternalExport(elem); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmabstractgmlobjecttypesStage.GongGetExportIdentifier(elem)
					pointers.WriteString(fmt.Sprintf("\n\t%s.AbstractElevatedCurveExtension = append(%s.AbstractElevatedCurveExtension, %s)", a_extension_8Ident, a_extension_8Ident, targetIdent))
				}
			}
		}
	}
	if stage != nil {
		for _, a_extension_9 := range __gong__sortStageSetInstances(stage.A_extension_9s, stage.A_extension_9_stagedOrder) {
			if stage.IsExternalInstance(a_extension_9) {
				continue
			}
			a_extension_9Ident := a_extension_9.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(a_extension_9)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(a_extension_9)
				stage.RecordKnownExport(expIdent, "A_extension_9", a_extension_9.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &aixmfeatures.A_extension_9{Name: %s}", expIdent, __gong__toRawStringLiteral(a_extension_9.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", a_extension_9Ident, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.A_extension_9{Name: %s}).Stage(stage)", a_extension_9Ident, __gong__toRawStringLiteral(a_extension_9.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", a_extension_9Ident, __gong__toRawStringLiteral(a_extension_9.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Owns = %t", a_extension_9Ident, a_extension_9.Owns))
			for _, elem := range a_extension_9.AbstractElevatedSurfaceExtension {
				if elem == nil {
					continue
				}
				if stage.AixmabstractgmlobjecttypesStage != nil {
					if extRef, isExt := stage.AixmabstractgmlobjecttypesStage.GetExternalExport(elem); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmabstractgmlobjecttypesStage.GongGetExportIdentifier(elem)
					pointers.WriteString(fmt.Sprintf("\n\t%s.AbstractElevatedSurfaceExtension = append(%s.AbstractElevatedSurfaceExtension, %s)", a_extension_9Ident, a_extension_9Ident, targetIdent))
				}
			}
		}
	}
	if stage != nil {
		for _, abstractpropertieswithscheduletype := range __gong__sortStageSetInstances(stage.AbstractPropertiesWithScheduleTypes, stage.AbstractPropertiesWithScheduleType_stagedOrder) {
			if stage.IsExternalInstance(abstractpropertieswithscheduletype) {
				continue
			}
			abstractpropertieswithscheduletypeIdent := abstractpropertieswithscheduletype.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(abstractpropertieswithscheduletype)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(abstractpropertieswithscheduletype)
				stage.RecordKnownExport(expIdent, "AbstractPropertiesWithScheduleType", abstractpropertieswithscheduletype.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &aixmfeatures.AbstractPropertiesWithScheduleType{Name: %s}", expIdent, __gong__toRawStringLiteral(abstractpropertieswithscheduletype.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", abstractpropertieswithscheduletypeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.AbstractPropertiesWithScheduleType{Name: %s}).Stage(stage)", abstractpropertieswithscheduletypeIdent, __gong__toRawStringLiteral(abstractpropertieswithscheduletype.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", abstractpropertieswithscheduletypeIdent, __gong__toRawStringLiteral(abstractpropertieswithscheduletype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", abstractpropertieswithscheduletypeIdent, __gong__toRawStringLiteral(abstractpropertieswithscheduletype.Id)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", abstractpropertieswithscheduletypeIdent, __gong__toRawStringLiteral(abstractpropertieswithscheduletype.Description)))
			if abstractpropertieswithscheduletype.Identifier != nil {
				if stage.GmlStage != nil {
					if extRef, isExt := stage.GmlStage.GetExternalExport(abstractpropertieswithscheduletype.Identifier); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.GmlStage.GongGetExportIdentifier(abstractpropertieswithscheduletype.Identifier)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", abstractpropertieswithscheduletypeIdent, targetIdent))
				}
			}
			for _, elem := range abstractpropertieswithscheduletype.NameXSD {
				if elem == nil {
					continue
				}
				if stage.GmlStage != nil {
					if extRef, isExt := stage.GmlStage.GetExternalExport(elem); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.GmlStage.GongGetExportIdentifier(elem)
					pointers.WriteString(fmt.Sprintf("\n\t%s.NameXSD = append(%s.NameXSD, %s)", abstractpropertieswithscheduletypeIdent, abstractpropertieswithscheduletypeIdent, targetIdent))
				}
			}
		}
	}
	if stage != nil {
		for _, aircraftcharacteristicpropertytype := range __gong__sortStageSetInstances(stage.AircraftCharacteristicPropertyTypes, stage.AircraftCharacteristicPropertyType_stagedOrder) {
			if stage.IsExternalInstance(aircraftcharacteristicpropertytype) {
				continue
			}
			aircraftcharacteristicpropertytypeIdent := aircraftcharacteristicpropertytype.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(aircraftcharacteristicpropertytype)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(aircraftcharacteristicpropertytype)
				stage.RecordKnownExport(expIdent, "AircraftCharacteristicPropertyType", aircraftcharacteristicpropertytype.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &aixmfeatures.AircraftCharacteristicPropertyType{Name: %s}", expIdent, __gong__toRawStringLiteral(aircraftcharacteristicpropertytype.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", aircraftcharacteristicpropertytypeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.AircraftCharacteristicPropertyType{Name: %s}).Stage(stage)", aircraftcharacteristicpropertytypeIdent, __gong__toRawStringLiteral(aircraftcharacteristicpropertytype.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", aircraftcharacteristicpropertytypeIdent, __gong__toRawStringLiteral(aircraftcharacteristicpropertytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", aircraftcharacteristicpropertytypeIdent, __gong__toRawStringLiteral(aircraftcharacteristicpropertytype.NilReason)))
			if aircraftcharacteristicpropertytype.AircraftCharacteristic != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(aircraftcharacteristicpropertytype.AircraftCharacteristic); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(aircraftcharacteristicpropertytype.AircraftCharacteristic)
				} else {
					targetIdent = aircraftcharacteristicpropertytype.AircraftCharacteristic.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.AircraftCharacteristic = %s", aircraftcharacteristicpropertytypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, aircraftcharacteristictype := range __gong__sortStageSetInstances(stage.AircraftCharacteristicTypes, stage.AircraftCharacteristicType_stagedOrder) {
			if stage.IsExternalInstance(aircraftcharacteristictype) {
				continue
			}
			aircraftcharacteristictypeIdent := aircraftcharacteristictype.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(aircraftcharacteristictype)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(aircraftcharacteristictype)
				stage.RecordKnownExport(expIdent, "AircraftCharacteristicType", aircraftcharacteristictype.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &aixmfeatures.AircraftCharacteristicType{Name: %s}", expIdent, __gong__toRawStringLiteral(aircraftcharacteristictype.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", aircraftcharacteristictypeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.AircraftCharacteristicType{Name: %s}).Stage(stage)", aircraftcharacteristictypeIdent, __gong__toRawStringLiteral(aircraftcharacteristictype.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", aircraftcharacteristictypeIdent, __gong__toRawStringLiteral(aircraftcharacteristictype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", aircraftcharacteristictypeIdent, __gong__toRawStringLiteral(aircraftcharacteristictype.Id)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", aircraftcharacteristictypeIdent, __gong__toRawStringLiteral(aircraftcharacteristictype.Description)))
			if aircraftcharacteristictype.Identifier != nil {
				if stage.GmlStage != nil {
					if extRef, isExt := stage.GmlStage.GetExternalExport(aircraftcharacteristictype.Identifier); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.GmlStage.GongGetExportIdentifier(aircraftcharacteristictype.Identifier)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", aircraftcharacteristictypeIdent, targetIdent))
				}
			}
			for _, elem := range aircraftcharacteristictype.NameXSD {
				if elem == nil {
					continue
				}
				if stage.GmlStage != nil {
					if extRef, isExt := stage.GmlStage.GetExternalExport(elem); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.GmlStage.GongGetExportIdentifier(elem)
					pointers.WriteString(fmt.Sprintf("\n\t%s.NameXSD = append(%s.NameXSD, %s)", aircraftcharacteristictypeIdent, aircraftcharacteristictypeIdent, targetIdent))
				}
			}
			if aircraftcharacteristictype.Type_XSD != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(aircraftcharacteristictype.Type_XSD); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(aircraftcharacteristictype.Type_XSD)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Type_XSD = %s", aircraftcharacteristictypeIdent, targetIdent))
				}
			}
			if aircraftcharacteristictype.Engine != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(aircraftcharacteristictype.Engine); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(aircraftcharacteristictype.Engine)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Engine = %s", aircraftcharacteristictypeIdent, targetIdent))
				}
			}
			if aircraftcharacteristictype.NumberEngine != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(aircraftcharacteristictype.NumberEngine); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(aircraftcharacteristictype.NumberEngine)
					pointers.WriteString(fmt.Sprintf("\n\t%s.NumberEngine = %s", aircraftcharacteristictypeIdent, targetIdent))
				}
			}
			if aircraftcharacteristictype.TypeAircraftICAO != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(aircraftcharacteristictype.TypeAircraftICAO); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(aircraftcharacteristictype.TypeAircraftICAO)
					pointers.WriteString(fmt.Sprintf("\n\t%s.TypeAircraftICAO = %s", aircraftcharacteristictypeIdent, targetIdent))
				}
			}
			if aircraftcharacteristictype.AircraftLandingCategory != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(aircraftcharacteristictype.AircraftLandingCategory); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(aircraftcharacteristictype.AircraftLandingCategory)
					pointers.WriteString(fmt.Sprintf("\n\t%s.AircraftLandingCategory = %s", aircraftcharacteristictypeIdent, targetIdent))
				}
			}
			if aircraftcharacteristictype.WingSpan != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(aircraftcharacteristictype.WingSpan); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(aircraftcharacteristictype.WingSpan)
					pointers.WriteString(fmt.Sprintf("\n\t%s.WingSpan = %s", aircraftcharacteristictypeIdent, targetIdent))
				}
			}
			if aircraftcharacteristictype.WingSpanInterpretation != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(aircraftcharacteristictype.WingSpanInterpretation); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(aircraftcharacteristictype.WingSpanInterpretation)
					pointers.WriteString(fmt.Sprintf("\n\t%s.WingSpanInterpretation = %s", aircraftcharacteristictypeIdent, targetIdent))
				}
			}
			if aircraftcharacteristictype.ClassWingSpan != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(aircraftcharacteristictype.ClassWingSpan); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(aircraftcharacteristictype.ClassWingSpan)
					pointers.WriteString(fmt.Sprintf("\n\t%s.ClassWingSpan = %s", aircraftcharacteristictypeIdent, targetIdent))
				}
			}
			if aircraftcharacteristictype.Weight != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(aircraftcharacteristictype.Weight); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(aircraftcharacteristictype.Weight)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Weight = %s", aircraftcharacteristictypeIdent, targetIdent))
				}
			}
			if aircraftcharacteristictype.WeightInterpretation != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(aircraftcharacteristictype.WeightInterpretation); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(aircraftcharacteristictype.WeightInterpretation)
					pointers.WriteString(fmt.Sprintf("\n\t%s.WeightInterpretation = %s", aircraftcharacteristictypeIdent, targetIdent))
				}
			}
			if aircraftcharacteristictype.Passengers != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(aircraftcharacteristictype.Passengers); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(aircraftcharacteristictype.Passengers)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Passengers = %s", aircraftcharacteristictypeIdent, targetIdent))
				}
			}
			if aircraftcharacteristictype.PassengersInterpretation != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(aircraftcharacteristictype.PassengersInterpretation); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(aircraftcharacteristictype.PassengersInterpretation)
					pointers.WriteString(fmt.Sprintf("\n\t%s.PassengersInterpretation = %s", aircraftcharacteristictypeIdent, targetIdent))
				}
			}
			if aircraftcharacteristictype.Speed != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(aircraftcharacteristictype.Speed); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(aircraftcharacteristictype.Speed)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Speed = %s", aircraftcharacteristictypeIdent, targetIdent))
				}
			}
			if aircraftcharacteristictype.SpeedInterpretation != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(aircraftcharacteristictype.SpeedInterpretation); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(aircraftcharacteristictype.SpeedInterpretation)
					pointers.WriteString(fmt.Sprintf("\n\t%s.SpeedInterpretation = %s", aircraftcharacteristictypeIdent, targetIdent))
				}
			}
			if aircraftcharacteristictype.WakeTurbulence != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(aircraftcharacteristictype.WakeTurbulence); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(aircraftcharacteristictype.WakeTurbulence)
					pointers.WriteString(fmt.Sprintf("\n\t%s.WakeTurbulence = %s", aircraftcharacteristictypeIdent, targetIdent))
				}
			}
			if aircraftcharacteristictype.NavigationEquipment != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(aircraftcharacteristictype.NavigationEquipment); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(aircraftcharacteristictype.NavigationEquipment)
					pointers.WriteString(fmt.Sprintf("\n\t%s.NavigationEquipment = %s", aircraftcharacteristictypeIdent, targetIdent))
				}
			}
			if aircraftcharacteristictype.NavigationSpecification != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(aircraftcharacteristictype.NavigationSpecification); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(aircraftcharacteristictype.NavigationSpecification)
					pointers.WriteString(fmt.Sprintf("\n\t%s.NavigationSpecification = %s", aircraftcharacteristictypeIdent, targetIdent))
				}
			}
			if aircraftcharacteristictype.VerticalSeparationCapability != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(aircraftcharacteristictype.VerticalSeparationCapability); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(aircraftcharacteristictype.VerticalSeparationCapability)
					pointers.WriteString(fmt.Sprintf("\n\t%s.VerticalSeparationCapability = %s", aircraftcharacteristictypeIdent, targetIdent))
				}
			}
			if aircraftcharacteristictype.AntiCollisionAndSeparationEquipment != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(aircraftcharacteristictype.AntiCollisionAndSeparationEquipment); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(aircraftcharacteristictype.AntiCollisionAndSeparationEquipment)
					pointers.WriteString(fmt.Sprintf("\n\t%s.AntiCollisionAndSeparationEquipment = %s", aircraftcharacteristictypeIdent, targetIdent))
				}
			}
			if aircraftcharacteristictype.CommunicationEquipment != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(aircraftcharacteristictype.CommunicationEquipment); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(aircraftcharacteristictype.CommunicationEquipment)
					pointers.WriteString(fmt.Sprintf("\n\t%s.CommunicationEquipment = %s", aircraftcharacteristictypeIdent, targetIdent))
				}
			}
			if aircraftcharacteristictype.SurveillanceEquipment != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(aircraftcharacteristictype.SurveillanceEquipment); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(aircraftcharacteristictype.SurveillanceEquipment)
					pointers.WriteString(fmt.Sprintf("\n\t%s.SurveillanceEquipment = %s", aircraftcharacteristictypeIdent, targetIdent))
				}
			}
			for _, elem := range aircraftcharacteristictype.Annotation {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = elem.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Annotation = append(%s.Annotation, %s)", aircraftcharacteristictypeIdent, aircraftcharacteristictypeIdent, targetIdent))
			}
			for _, elem := range aircraftcharacteristictype.Extension {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = elem.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Extension = append(%s.Extension, %s)", aircraftcharacteristictypeIdent, aircraftcharacteristictypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, airspaceactivationpropertytype := range __gong__sortStageSetInstances(stage.AirspaceActivationPropertyTypes, stage.AirspaceActivationPropertyType_stagedOrder) {
			if stage.IsExternalInstance(airspaceactivationpropertytype) {
				continue
			}
			airspaceactivationpropertytypeIdent := airspaceactivationpropertytype.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(airspaceactivationpropertytype)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(airspaceactivationpropertytype)
				stage.RecordKnownExport(expIdent, "AirspaceActivationPropertyType", airspaceactivationpropertytype.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &aixmfeatures.AirspaceActivationPropertyType{Name: %s}", expIdent, __gong__toRawStringLiteral(airspaceactivationpropertytype.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", airspaceactivationpropertytypeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.AirspaceActivationPropertyType{Name: %s}).Stage(stage)", airspaceactivationpropertytypeIdent, __gong__toRawStringLiteral(airspaceactivationpropertytype.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", airspaceactivationpropertytypeIdent, __gong__toRawStringLiteral(airspaceactivationpropertytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", airspaceactivationpropertytypeIdent, __gong__toRawStringLiteral(airspaceactivationpropertytype.NilReason)))
			if airspaceactivationpropertytype.AirspaceActivation != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(airspaceactivationpropertytype.AirspaceActivation); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(airspaceactivationpropertytype.AirspaceActivation)
				} else {
					targetIdent = airspaceactivationpropertytype.AirspaceActivation.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.AirspaceActivation = %s", airspaceactivationpropertytypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, airspaceactivationtype := range __gong__sortStageSetInstances(stage.AirspaceActivationTypes, stage.AirspaceActivationType_stagedOrder) {
			if stage.IsExternalInstance(airspaceactivationtype) {
				continue
			}
			airspaceactivationtypeIdent := airspaceactivationtype.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(airspaceactivationtype)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(airspaceactivationtype)
				stage.RecordKnownExport(expIdent, "AirspaceActivationType", airspaceactivationtype.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &aixmfeatures.AirspaceActivationType{Name: %s}", expIdent, __gong__toRawStringLiteral(airspaceactivationtype.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", airspaceactivationtypeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.AirspaceActivationType{Name: %s}).Stage(stage)", airspaceactivationtypeIdent, __gong__toRawStringLiteral(airspaceactivationtype.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", airspaceactivationtypeIdent, __gong__toRawStringLiteral(airspaceactivationtype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", airspaceactivationtypeIdent, __gong__toRawStringLiteral(airspaceactivationtype.Id)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", airspaceactivationtypeIdent, __gong__toRawStringLiteral(airspaceactivationtype.Description)))
			if airspaceactivationtype.Identifier != nil {
				if stage.GmlStage != nil {
					if extRef, isExt := stage.GmlStage.GetExternalExport(airspaceactivationtype.Identifier); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.GmlStage.GongGetExportIdentifier(airspaceactivationtype.Identifier)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", airspaceactivationtypeIdent, targetIdent))
				}
			}
			for _, elem := range airspaceactivationtype.NameXSD {
				if elem == nil {
					continue
				}
				if stage.GmlStage != nil {
					if extRef, isExt := stage.GmlStage.GetExternalExport(elem); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.GmlStage.GongGetExportIdentifier(elem)
					pointers.WriteString(fmt.Sprintf("\n\t%s.NameXSD = append(%s.NameXSD, %s)", airspaceactivationtypeIdent, airspaceactivationtypeIdent, targetIdent))
				}
			}
			for _, elem := range airspaceactivationtype.TimeInterval {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = elem.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.TimeInterval = append(%s.TimeInterval, %s)", airspaceactivationtypeIdent, airspaceactivationtypeIdent, targetIdent))
			}
			for _, elem := range airspaceactivationtype.Annotation {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = elem.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Annotation = append(%s.Annotation, %s)", airspaceactivationtypeIdent, airspaceactivationtypeIdent, targetIdent))
			}
			for _, elem := range airspaceactivationtype.SpecialDateAuthority {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = elem.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.SpecialDateAuthority = append(%s.SpecialDateAuthority, %s)", airspaceactivationtypeIdent, airspaceactivationtypeIdent, targetIdent))
			}
			if airspaceactivationtype.Activity != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(airspaceactivationtype.Activity); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(airspaceactivationtype.Activity)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Activity = %s", airspaceactivationtypeIdent, targetIdent))
				}
			}
			if airspaceactivationtype.Status != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(airspaceactivationtype.Status); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(airspaceactivationtype.Status)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Status = %s", airspaceactivationtypeIdent, targetIdent))
				}
			}
			for _, elem := range airspaceactivationtype.Levels {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = elem.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Levels = append(%s.Levels, %s)", airspaceactivationtypeIdent, airspaceactivationtypeIdent, targetIdent))
			}
			for _, elem := range airspaceactivationtype.User {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = elem.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.User = append(%s.User, %s)", airspaceactivationtypeIdent, airspaceactivationtypeIdent, targetIdent))
			}
			for _, elem := range airspaceactivationtype.Aircraft {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = elem.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Aircraft = append(%s.Aircraft, %s)", airspaceactivationtypeIdent, airspaceactivationtypeIdent, targetIdent))
			}
			for _, elem := range airspaceactivationtype.Extension {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = elem.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Extension = append(%s.Extension, %s)", airspaceactivationtypeIdent, airspaceactivationtypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, airspacegeometrycomponentpropertytype := range __gong__sortStageSetInstances(stage.AirspaceGeometryComponentPropertyTypes, stage.AirspaceGeometryComponentPropertyType_stagedOrder) {
			if stage.IsExternalInstance(airspacegeometrycomponentpropertytype) {
				continue
			}
			airspacegeometrycomponentpropertytypeIdent := airspacegeometrycomponentpropertytype.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(airspacegeometrycomponentpropertytype)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(airspacegeometrycomponentpropertytype)
				stage.RecordKnownExport(expIdent, "AirspaceGeometryComponentPropertyType", airspacegeometrycomponentpropertytype.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &aixmfeatures.AirspaceGeometryComponentPropertyType{Name: %s}", expIdent, __gong__toRawStringLiteral(airspacegeometrycomponentpropertytype.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", airspacegeometrycomponentpropertytypeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.AirspaceGeometryComponentPropertyType{Name: %s}).Stage(stage)", airspacegeometrycomponentpropertytypeIdent, __gong__toRawStringLiteral(airspacegeometrycomponentpropertytype.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", airspacegeometrycomponentpropertytypeIdent, __gong__toRawStringLiteral(airspacegeometrycomponentpropertytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", airspacegeometrycomponentpropertytypeIdent, __gong__toRawStringLiteral(airspacegeometrycomponentpropertytype.NilReason)))
			if airspacegeometrycomponentpropertytype.AirspaceGeometryComponent != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(airspacegeometrycomponentpropertytype.AirspaceGeometryComponent); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(airspacegeometrycomponentpropertytype.AirspaceGeometryComponent)
				} else {
					targetIdent = airspacegeometrycomponentpropertytype.AirspaceGeometryComponent.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.AirspaceGeometryComponent = %s", airspacegeometrycomponentpropertytypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, airspacegeometrycomponenttype := range __gong__sortStageSetInstances(stage.AirspaceGeometryComponentTypes, stage.AirspaceGeometryComponentType_stagedOrder) {
			if stage.IsExternalInstance(airspacegeometrycomponenttype) {
				continue
			}
			airspacegeometrycomponenttypeIdent := airspacegeometrycomponenttype.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(airspacegeometrycomponenttype)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(airspacegeometrycomponenttype)
				stage.RecordKnownExport(expIdent, "AirspaceGeometryComponentType", airspacegeometrycomponenttype.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &aixmfeatures.AirspaceGeometryComponentType{Name: %s}", expIdent, __gong__toRawStringLiteral(airspacegeometrycomponenttype.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", airspacegeometrycomponenttypeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.AirspaceGeometryComponentType{Name: %s}).Stage(stage)", airspacegeometrycomponenttypeIdent, __gong__toRawStringLiteral(airspacegeometrycomponenttype.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", airspacegeometrycomponenttypeIdent, __gong__toRawStringLiteral(airspacegeometrycomponenttype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", airspacegeometrycomponenttypeIdent, __gong__toRawStringLiteral(airspacegeometrycomponenttype.Id)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", airspacegeometrycomponenttypeIdent, __gong__toRawStringLiteral(airspacegeometrycomponenttype.Description)))
			if airspacegeometrycomponenttype.Identifier != nil {
				if stage.GmlStage != nil {
					if extRef, isExt := stage.GmlStage.GetExternalExport(airspacegeometrycomponenttype.Identifier); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.GmlStage.GongGetExportIdentifier(airspacegeometrycomponenttype.Identifier)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", airspacegeometrycomponenttypeIdent, targetIdent))
				}
			}
			for _, elem := range airspacegeometrycomponenttype.NameXSD {
				if elem == nil {
					continue
				}
				if stage.GmlStage != nil {
					if extRef, isExt := stage.GmlStage.GetExternalExport(elem); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.GmlStage.GongGetExportIdentifier(elem)
					pointers.WriteString(fmt.Sprintf("\n\t%s.NameXSD = append(%s.NameXSD, %s)", airspacegeometrycomponenttypeIdent, airspacegeometrycomponenttypeIdent, targetIdent))
				}
			}
			if airspacegeometrycomponenttype.Operation != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(airspacegeometrycomponenttype.Operation); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(airspacegeometrycomponenttype.Operation)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Operation = %s", airspacegeometrycomponenttypeIdent, targetIdent))
				}
			}
			if airspacegeometrycomponenttype.OperationSequence != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(airspacegeometrycomponenttype.OperationSequence); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(airspacegeometrycomponenttype.OperationSequence)
					pointers.WriteString(fmt.Sprintf("\n\t%s.OperationSequence = %s", airspacegeometrycomponenttypeIdent, targetIdent))
				}
			}
			for _, elem := range airspacegeometrycomponenttype.Annotation {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = elem.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Annotation = append(%s.Annotation, %s)", airspacegeometrycomponenttypeIdent, airspacegeometrycomponenttypeIdent, targetIdent))
			}
			if airspacegeometrycomponenttype.TheAirspaceVolume != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(airspacegeometrycomponenttype.TheAirspaceVolume); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(airspacegeometrycomponenttype.TheAirspaceVolume)
				} else {
					targetIdent = airspacegeometrycomponenttype.TheAirspaceVolume.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.TheAirspaceVolume = %s", airspacegeometrycomponenttypeIdent, targetIdent))
			}
			for _, elem := range airspacegeometrycomponenttype.Extension {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = elem.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Extension = append(%s.Extension, %s)", airspacegeometrycomponenttypeIdent, airspacegeometrycomponenttypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, airspacelayerclasspropertytype := range __gong__sortStageSetInstances(stage.AirspaceLayerClassPropertyTypes, stage.AirspaceLayerClassPropertyType_stagedOrder) {
			if stage.IsExternalInstance(airspacelayerclasspropertytype) {
				continue
			}
			airspacelayerclasspropertytypeIdent := airspacelayerclasspropertytype.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(airspacelayerclasspropertytype)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(airspacelayerclasspropertytype)
				stage.RecordKnownExport(expIdent, "AirspaceLayerClassPropertyType", airspacelayerclasspropertytype.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &aixmfeatures.AirspaceLayerClassPropertyType{Name: %s}", expIdent, __gong__toRawStringLiteral(airspacelayerclasspropertytype.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", airspacelayerclasspropertytypeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.AirspaceLayerClassPropertyType{Name: %s}).Stage(stage)", airspacelayerclasspropertytypeIdent, __gong__toRawStringLiteral(airspacelayerclasspropertytype.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", airspacelayerclasspropertytypeIdent, __gong__toRawStringLiteral(airspacelayerclasspropertytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", airspacelayerclasspropertytypeIdent, __gong__toRawStringLiteral(airspacelayerclasspropertytype.NilReason)))
			if airspacelayerclasspropertytype.AirspaceLayerClass != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(airspacelayerclasspropertytype.AirspaceLayerClass); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(airspacelayerclasspropertytype.AirspaceLayerClass)
				} else {
					targetIdent = airspacelayerclasspropertytype.AirspaceLayerClass.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.AirspaceLayerClass = %s", airspacelayerclasspropertytypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, airspacelayerclasstype := range __gong__sortStageSetInstances(stage.AirspaceLayerClassTypes, stage.AirspaceLayerClassType_stagedOrder) {
			if stage.IsExternalInstance(airspacelayerclasstype) {
				continue
			}
			airspacelayerclasstypeIdent := airspacelayerclasstype.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(airspacelayerclasstype)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(airspacelayerclasstype)
				stage.RecordKnownExport(expIdent, "AirspaceLayerClassType", airspacelayerclasstype.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &aixmfeatures.AirspaceLayerClassType{Name: %s}", expIdent, __gong__toRawStringLiteral(airspacelayerclasstype.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", airspacelayerclasstypeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.AirspaceLayerClassType{Name: %s}).Stage(stage)", airspacelayerclasstypeIdent, __gong__toRawStringLiteral(airspacelayerclasstype.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", airspacelayerclasstypeIdent, __gong__toRawStringLiteral(airspacelayerclasstype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", airspacelayerclasstypeIdent, __gong__toRawStringLiteral(airspacelayerclasstype.Id)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", airspacelayerclasstypeIdent, __gong__toRawStringLiteral(airspacelayerclasstype.Description)))
			if airspacelayerclasstype.Identifier != nil {
				if stage.GmlStage != nil {
					if extRef, isExt := stage.GmlStage.GetExternalExport(airspacelayerclasstype.Identifier); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.GmlStage.GongGetExportIdentifier(airspacelayerclasstype.Identifier)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", airspacelayerclasstypeIdent, targetIdent))
				}
			}
			for _, elem := range airspacelayerclasstype.NameXSD {
				if elem == nil {
					continue
				}
				if stage.GmlStage != nil {
					if extRef, isExt := stage.GmlStage.GetExternalExport(elem); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.GmlStage.GongGetExportIdentifier(elem)
					pointers.WriteString(fmt.Sprintf("\n\t%s.NameXSD = append(%s.NameXSD, %s)", airspacelayerclasstypeIdent, airspacelayerclasstypeIdent, targetIdent))
				}
			}
			for _, elem := range airspacelayerclasstype.TimeInterval {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = elem.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.TimeInterval = append(%s.TimeInterval, %s)", airspacelayerclasstypeIdent, airspacelayerclasstypeIdent, targetIdent))
			}
			for _, elem := range airspacelayerclasstype.Annotation {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = elem.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Annotation = append(%s.Annotation, %s)", airspacelayerclasstypeIdent, airspacelayerclasstypeIdent, targetIdent))
			}
			for _, elem := range airspacelayerclasstype.SpecialDateAuthority {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = elem.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.SpecialDateAuthority = append(%s.SpecialDateAuthority, %s)", airspacelayerclasstypeIdent, airspacelayerclasstypeIdent, targetIdent))
			}
			if airspacelayerclasstype.Classification != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(airspacelayerclasstype.Classification); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(airspacelayerclasstype.Classification)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Classification = %s", airspacelayerclasstypeIdent, targetIdent))
				}
			}
			for _, elem := range airspacelayerclasstype.AssociatedLevels {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = elem.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.AssociatedLevels = append(%s.AssociatedLevels, %s)", airspacelayerclasstypeIdent, airspacelayerclasstypeIdent, targetIdent))
			}
			for _, elem := range airspacelayerclasstype.Extension {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = elem.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Extension = append(%s.Extension, %s)", airspacelayerclasstypeIdent, airspacelayerclasstypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, airspacelayerpropertytype := range __gong__sortStageSetInstances(stage.AirspaceLayerPropertyTypes, stage.AirspaceLayerPropertyType_stagedOrder) {
			if stage.IsExternalInstance(airspacelayerpropertytype) {
				continue
			}
			airspacelayerpropertytypeIdent := airspacelayerpropertytype.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(airspacelayerpropertytype)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(airspacelayerpropertytype)
				stage.RecordKnownExport(expIdent, "AirspaceLayerPropertyType", airspacelayerpropertytype.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &aixmfeatures.AirspaceLayerPropertyType{Name: %s}", expIdent, __gong__toRawStringLiteral(airspacelayerpropertytype.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", airspacelayerpropertytypeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.AirspaceLayerPropertyType{Name: %s}).Stage(stage)", airspacelayerpropertytypeIdent, __gong__toRawStringLiteral(airspacelayerpropertytype.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", airspacelayerpropertytypeIdent, __gong__toRawStringLiteral(airspacelayerpropertytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", airspacelayerpropertytypeIdent, __gong__toRawStringLiteral(airspacelayerpropertytype.NilReason)))
			if airspacelayerpropertytype.AirspaceLayer != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(airspacelayerpropertytype.AirspaceLayer); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(airspacelayerpropertytype.AirspaceLayer)
				} else {
					targetIdent = airspacelayerpropertytype.AirspaceLayer.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.AirspaceLayer = %s", airspacelayerpropertytypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, airspacelayertype := range __gong__sortStageSetInstances(stage.AirspaceLayerTypes, stage.AirspaceLayerType_stagedOrder) {
			if stage.IsExternalInstance(airspacelayertype) {
				continue
			}
			airspacelayertypeIdent := airspacelayertype.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(airspacelayertype)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(airspacelayertype)
				stage.RecordKnownExport(expIdent, "AirspaceLayerType", airspacelayertype.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &aixmfeatures.AirspaceLayerType{Name: %s}", expIdent, __gong__toRawStringLiteral(airspacelayertype.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", airspacelayertypeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.AirspaceLayerType{Name: %s}).Stage(stage)", airspacelayertypeIdent, __gong__toRawStringLiteral(airspacelayertype.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", airspacelayertypeIdent, __gong__toRawStringLiteral(airspacelayertype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", airspacelayertypeIdent, __gong__toRawStringLiteral(airspacelayertype.Id)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", airspacelayertypeIdent, __gong__toRawStringLiteral(airspacelayertype.Description)))
			if airspacelayertype.Identifier != nil {
				if stage.GmlStage != nil {
					if extRef, isExt := stage.GmlStage.GetExternalExport(airspacelayertype.Identifier); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.GmlStage.GongGetExportIdentifier(airspacelayertype.Identifier)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", airspacelayertypeIdent, targetIdent))
				}
			}
			for _, elem := range airspacelayertype.NameXSD {
				if elem == nil {
					continue
				}
				if stage.GmlStage != nil {
					if extRef, isExt := stage.GmlStage.GetExternalExport(elem); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.GmlStage.GongGetExportIdentifier(elem)
					pointers.WriteString(fmt.Sprintf("\n\t%s.NameXSD = append(%s.NameXSD, %s)", airspacelayertypeIdent, airspacelayertypeIdent, targetIdent))
				}
			}
			if airspacelayertype.UpperLimit != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(airspacelayertype.UpperLimit); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(airspacelayertype.UpperLimit)
					pointers.WriteString(fmt.Sprintf("\n\t%s.UpperLimit = %s", airspacelayertypeIdent, targetIdent))
				}
			}
			if airspacelayertype.UpperLimitReference != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(airspacelayertype.UpperLimitReference); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(airspacelayertype.UpperLimitReference)
					pointers.WriteString(fmt.Sprintf("\n\t%s.UpperLimitReference = %s", airspacelayertypeIdent, targetIdent))
				}
			}
			if airspacelayertype.LowerLimit != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(airspacelayertype.LowerLimit); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(airspacelayertype.LowerLimit)
					pointers.WriteString(fmt.Sprintf("\n\t%s.LowerLimit = %s", airspacelayertypeIdent, targetIdent))
				}
			}
			if airspacelayertype.LowerLimitReference != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(airspacelayertype.LowerLimitReference); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(airspacelayertype.LowerLimitReference)
					pointers.WriteString(fmt.Sprintf("\n\t%s.LowerLimitReference = %s", airspacelayertypeIdent, targetIdent))
				}
			}
			if airspacelayertype.AltitudeInterpretation != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(airspacelayertype.AltitudeInterpretation); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(airspacelayertype.AltitudeInterpretation)
					pointers.WriteString(fmt.Sprintf("\n\t%s.AltitudeInterpretation = %s", airspacelayertypeIdent, targetIdent))
				}
			}
			if airspacelayertype.DiscreteLevelSeries != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(airspacelayertype.DiscreteLevelSeries); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(airspacelayertype.DiscreteLevelSeries)
				} else {
					targetIdent = airspacelayertype.DiscreteLevelSeries.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.DiscreteLevelSeries = %s", airspacelayertypeIdent, targetIdent))
			}
			for _, elem := range airspacelayertype.Annotation {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = elem.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Annotation = append(%s.Annotation, %s)", airspacelayertypeIdent, airspacelayertypeIdent, targetIdent))
			}
			for _, elem := range airspacelayertype.Extension {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = elem.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Extension = append(%s.Extension, %s)", airspacelayertypeIdent, airspacelayertypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, airspacepropertytype := range __gong__sortStageSetInstances(stage.AirspacePropertyTypes, stage.AirspacePropertyType_stagedOrder) {
			if stage.IsExternalInstance(airspacepropertytype) {
				continue
			}
			airspacepropertytypeIdent := airspacepropertytype.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(airspacepropertytype)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(airspacepropertytype)
				stage.RecordKnownExport(expIdent, "AirspacePropertyType", airspacepropertytype.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &aixmfeatures.AirspacePropertyType{Name: %s}", expIdent, __gong__toRawStringLiteral(airspacepropertytype.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", airspacepropertytypeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.AirspacePropertyType{Name: %s}).Stage(stage)", airspacepropertytypeIdent, __gong__toRawStringLiteral(airspacepropertytype.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", airspacepropertytypeIdent, __gong__toRawStringLiteral(airspacepropertytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Owns = %t", airspacepropertytypeIdent, airspacepropertytype.Owns))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", airspacepropertytypeIdent, __gong__toRawStringLiteral(airspacepropertytype.NilReason)))
			values.WriteString(fmt.Sprintf("\n\t%s.Type_XSD = %s", airspacepropertytypeIdent, __gong__toRawStringLiteral(airspacepropertytype.Type_XSD)))
			values.WriteString(fmt.Sprintf("\n\t%s.Href = %s", airspacepropertytypeIdent, __gong__toRawStringLiteral(airspacepropertytype.Href)))
			values.WriteString(fmt.Sprintf("\n\t%s.Role = %s", airspacepropertytypeIdent, __gong__toRawStringLiteral(airspacepropertytype.Role)))
			values.WriteString(fmt.Sprintf("\n\t%s.Arcrole = %s", airspacepropertytypeIdent, __gong__toRawStringLiteral(airspacepropertytype.Arcrole)))
			values.WriteString(fmt.Sprintf("\n\t%s.Title = %s", airspacepropertytypeIdent, __gong__toRawStringLiteral(airspacepropertytype.Title)))
			values.WriteString(fmt.Sprintf("\n\t%s.Show = %s", airspacepropertytypeIdent, __gong__toRawStringLiteral(airspacepropertytype.Show)))
			values.WriteString(fmt.Sprintf("\n\t%s.Actuate = %s", airspacepropertytypeIdent, __gong__toRawStringLiteral(airspacepropertytype.Actuate)))
		}
	}
	if stage != nil {
		for _, airspacetimeslicepropertytype := range __gong__sortStageSetInstances(stage.AirspaceTimeSlicePropertyTypes, stage.AirspaceTimeSlicePropertyType_stagedOrder) {
			if stage.IsExternalInstance(airspacetimeslicepropertytype) {
				continue
			}
			airspacetimeslicepropertytypeIdent := airspacetimeslicepropertytype.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(airspacetimeslicepropertytype)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(airspacetimeslicepropertytype)
				stage.RecordKnownExport(expIdent, "AirspaceTimeSlicePropertyType", airspacetimeslicepropertytype.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &aixmfeatures.AirspaceTimeSlicePropertyType{Name: %s}", expIdent, __gong__toRawStringLiteral(airspacetimeslicepropertytype.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", airspacetimeslicepropertytypeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.AirspaceTimeSlicePropertyType{Name: %s}).Stage(stage)", airspacetimeslicepropertytypeIdent, __gong__toRawStringLiteral(airspacetimeslicepropertytype.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", airspacetimeslicepropertytypeIdent, __gong__toRawStringLiteral(airspacetimeslicepropertytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Owns = %t", airspacetimeslicepropertytypeIdent, airspacetimeslicepropertytype.Owns))
			if airspacetimeslicepropertytype.AirspaceTimeSlice != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(airspacetimeslicepropertytype.AirspaceTimeSlice); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(airspacetimeslicepropertytype.AirspaceTimeSlice)
				} else {
					targetIdent = airspacetimeslicepropertytype.AirspaceTimeSlice.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.AirspaceTimeSlice = %s", airspacetimeslicepropertytypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, airspacetimeslicetype := range __gong__sortStageSetInstances(stage.AirspaceTimeSliceTypes, stage.AirspaceTimeSliceType_stagedOrder) {
			if stage.IsExternalInstance(airspacetimeslicetype) {
				continue
			}
			airspacetimeslicetypeIdent := airspacetimeslicetype.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(airspacetimeslicetype)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(airspacetimeslicetype)
				stage.RecordKnownExport(expIdent, "AirspaceTimeSliceType", airspacetimeslicetype.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &aixmfeatures.AirspaceTimeSliceType{Name: %s}", expIdent, __gong__toRawStringLiteral(airspacetimeslicetype.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", airspacetimeslicetypeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.AirspaceTimeSliceType{Name: %s}).Stage(stage)", airspacetimeslicetypeIdent, __gong__toRawStringLiteral(airspacetimeslicetype.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", airspacetimeslicetypeIdent, __gong__toRawStringLiteral(airspacetimeslicetype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", airspacetimeslicetypeIdent, __gong__toRawStringLiteral(airspacetimeslicetype.Id)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", airspacetimeslicetypeIdent, __gong__toRawStringLiteral(airspacetimeslicetype.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.Interpretation = %s", airspacetimeslicetypeIdent, __gong__toRawStringLiteral(airspacetimeslicetype.Interpretation)))
			values.WriteString(fmt.Sprintf("\n\t%s.SequenceNumber = %d", airspacetimeslicetypeIdent, airspacetimeslicetype.SequenceNumber))
			values.WriteString(fmt.Sprintf("\n\t%s.CorrectionNumber = %d", airspacetimeslicetypeIdent, airspacetimeslicetype.CorrectionNumber))
			if airspacetimeslicetype.Identifier != nil {
				if stage.GmlStage != nil {
					if extRef, isExt := stage.GmlStage.GetExternalExport(airspacetimeslicetype.Identifier); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.GmlStage.GongGetExportIdentifier(airspacetimeslicetype.Identifier)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", airspacetimeslicetypeIdent, targetIdent))
				}
			}
			for _, elem := range airspacetimeslicetype.NameXSD {
				if elem == nil {
					continue
				}
				if stage.GmlStage != nil {
					if extRef, isExt := stage.GmlStage.GetExternalExport(elem); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.GmlStage.GongGetExportIdentifier(elem)
					pointers.WriteString(fmt.Sprintf("\n\t%s.NameXSD = append(%s.NameXSD, %s)", airspacetimeslicetypeIdent, airspacetimeslicetypeIdent, targetIdent))
				}
			}
			if airspacetimeslicetype.ValidTime != nil {
				if stage.GmlStage != nil {
					if extRef, isExt := stage.GmlStage.GetExternalExport(airspacetimeslicetype.ValidTime); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.GmlStage.GongGetExportIdentifier(airspacetimeslicetype.ValidTime)
					pointers.WriteString(fmt.Sprintf("\n\t%s.ValidTime = %s", airspacetimeslicetypeIdent, targetIdent))
				}
			}
			if airspacetimeslicetype.TimeSliceMetadata != nil {
				if stage.AixmabstractgmlobjecttypesStage != nil {
					if extRef, isExt := stage.AixmabstractgmlobjecttypesStage.GetExternalExport(airspacetimeslicetype.TimeSliceMetadata); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmabstractgmlobjecttypesStage.GongGetExportIdentifier(airspacetimeslicetype.TimeSliceMetadata)
					pointers.WriteString(fmt.Sprintf("\n\t%s.TimeSliceMetadata = %s", airspacetimeslicetypeIdent, targetIdent))
				}
			}
			if airspacetimeslicetype.FeatureLifetime != nil {
				if stage.GmlStage != nil {
					if extRef, isExt := stage.GmlStage.GetExternalExport(airspacetimeslicetype.FeatureLifetime); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.GmlStage.GongGetExportIdentifier(airspacetimeslicetype.FeatureLifetime)
					pointers.WriteString(fmt.Sprintf("\n\t%s.FeatureLifetime = %s", airspacetimeslicetypeIdent, targetIdent))
				}
			}
			if airspacetimeslicetype.Type_XSD != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(airspacetimeslicetype.Type_XSD); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(airspacetimeslicetype.Type_XSD)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Type_XSD = %s", airspacetimeslicetypeIdent, targetIdent))
				}
			}
			if airspacetimeslicetype.Designator != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(airspacetimeslicetype.Designator); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(airspacetimeslicetype.Designator)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Designator = %s", airspacetimeslicetypeIdent, targetIdent))
				}
			}
			if airspacetimeslicetype.LocalType != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(airspacetimeslicetype.LocalType); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(airspacetimeslicetype.LocalType)
					pointers.WriteString(fmt.Sprintf("\n\t%s.LocalType = %s", airspacetimeslicetypeIdent, targetIdent))
				}
			}
			if airspacetimeslicetype.DesignatorICAO != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(airspacetimeslicetype.DesignatorICAO); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(airspacetimeslicetype.DesignatorICAO)
					pointers.WriteString(fmt.Sprintf("\n\t%s.DesignatorICAO = %s", airspacetimeslicetypeIdent, targetIdent))
				}
			}
			if airspacetimeslicetype.ControlType != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(airspacetimeslicetype.ControlType); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(airspacetimeslicetype.ControlType)
					pointers.WriteString(fmt.Sprintf("\n\t%s.ControlType = %s", airspacetimeslicetypeIdent, targetIdent))
				}
			}
			if airspacetimeslicetype.UpperLowerSeparation != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(airspacetimeslicetype.UpperLowerSeparation); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(airspacetimeslicetype.UpperLowerSeparation)
					pointers.WriteString(fmt.Sprintf("\n\t%s.UpperLowerSeparation = %s", airspacetimeslicetypeIdent, targetIdent))
				}
			}
			for _, elem := range airspacetimeslicetype.Class {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = elem.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Class = append(%s.Class, %s)", airspacetimeslicetypeIdent, airspacetimeslicetypeIdent, targetIdent))
			}
			if airspacetimeslicetype.ProtectedRoute != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(airspacetimeslicetype.ProtectedRoute); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(airspacetimeslicetype.ProtectedRoute)
				} else {
					targetIdent = airspacetimeslicetype.ProtectedRoute.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.ProtectedRoute = %s", airspacetimeslicetypeIdent, targetIdent))
			}
			for _, elem := range airspacetimeslicetype.GeometryComponent {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = elem.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.GeometryComponent = append(%s.GeometryComponent, %s)", airspacetimeslicetypeIdent, airspacetimeslicetypeIdent, targetIdent))
			}
			for _, elem := range airspacetimeslicetype.Activation {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = elem.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Activation = append(%s.Activation, %s)", airspacetimeslicetypeIdent, airspacetimeslicetypeIdent, targetIdent))
			}
			for _, elem := range airspacetimeslicetype.Annotation {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = elem.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Annotation = append(%s.Annotation, %s)", airspacetimeslicetypeIdent, airspacetimeslicetypeIdent, targetIdent))
			}
			for _, elem := range airspacetimeslicetype.Extension {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = elem.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Extension = append(%s.Extension, %s)", airspacetimeslicetypeIdent, airspacetimeslicetypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, airspacetype := range __gong__sortStageSetInstances(stage.AirspaceTypes, stage.AirspaceType_stagedOrder) {
			if stage.IsExternalInstance(airspacetype) {
				continue
			}
			airspacetypeIdent := airspacetype.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(airspacetype)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(airspacetype)
				stage.RecordKnownExport(expIdent, "AirspaceType", airspacetype.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &aixmfeatures.AirspaceType{Name: %s}", expIdent, __gong__toRawStringLiteral(airspacetype.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", airspacetypeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.AirspaceType{Name: %s}).Stage(stage)", airspacetypeIdent, __gong__toRawStringLiteral(airspacetype.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", airspacetypeIdent, __gong__toRawStringLiteral(airspacetype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", airspacetypeIdent, __gong__toRawStringLiteral(airspacetype.Id)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", airspacetypeIdent, __gong__toRawStringLiteral(airspacetype.Description)))
			if airspacetype.Identifier != nil {
				if stage.GmlStage != nil {
					if extRef, isExt := stage.GmlStage.GetExternalExport(airspacetype.Identifier); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.GmlStage.GongGetExportIdentifier(airspacetype.Identifier)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", airspacetypeIdent, targetIdent))
				}
			}
			for _, elem := range airspacetype.NameXSD {
				if elem == nil {
					continue
				}
				if stage.GmlStage != nil {
					if extRef, isExt := stage.GmlStage.GetExternalExport(elem); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.GmlStage.GongGetExportIdentifier(elem)
					pointers.WriteString(fmt.Sprintf("\n\t%s.NameXSD = append(%s.NameXSD, %s)", airspacetypeIdent, airspacetypeIdent, targetIdent))
				}
			}
			if airspacetype.BoundedBy != nil {
				if stage.GmlStage != nil {
					if extRef, isExt := stage.GmlStage.GetExternalExport(airspacetype.BoundedBy); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.GmlStage.GongGetExportIdentifier(airspacetype.BoundedBy)
					pointers.WriteString(fmt.Sprintf("\n\t%s.BoundedBy = %s", airspacetypeIdent, targetIdent))
				}
			}
			if airspacetype.FeatureMetadata != nil {
				if stage.AixmabstractgmlobjecttypesStage != nil {
					if extRef, isExt := stage.AixmabstractgmlobjecttypesStage.GetExternalExport(airspacetype.FeatureMetadata); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmabstractgmlobjecttypesStage.GongGetExportIdentifier(airspacetype.FeatureMetadata)
					pointers.WriteString(fmt.Sprintf("\n\t%s.FeatureMetadata = %s", airspacetypeIdent, targetIdent))
				}
			}
			for _, elem := range airspacetype.TimeSlice {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = elem.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.TimeSlice = append(%s.TimeSlice, %s)", airspacetypeIdent, airspacetypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, airspacevolumedependencypropertytype := range __gong__sortStageSetInstances(stage.AirspaceVolumeDependencyPropertyTypes, stage.AirspaceVolumeDependencyPropertyType_stagedOrder) {
			if stage.IsExternalInstance(airspacevolumedependencypropertytype) {
				continue
			}
			airspacevolumedependencypropertytypeIdent := airspacevolumedependencypropertytype.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(airspacevolumedependencypropertytype)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(airspacevolumedependencypropertytype)
				stage.RecordKnownExport(expIdent, "AirspaceVolumeDependencyPropertyType", airspacevolumedependencypropertytype.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &aixmfeatures.AirspaceVolumeDependencyPropertyType{Name: %s}", expIdent, __gong__toRawStringLiteral(airspacevolumedependencypropertytype.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", airspacevolumedependencypropertytypeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.AirspaceVolumeDependencyPropertyType{Name: %s}).Stage(stage)", airspacevolumedependencypropertytypeIdent, __gong__toRawStringLiteral(airspacevolumedependencypropertytype.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", airspacevolumedependencypropertytypeIdent, __gong__toRawStringLiteral(airspacevolumedependencypropertytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", airspacevolumedependencypropertytypeIdent, __gong__toRawStringLiteral(airspacevolumedependencypropertytype.NilReason)))
			if airspacevolumedependencypropertytype.AirspaceVolumeDependency != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(airspacevolumedependencypropertytype.AirspaceVolumeDependency); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(airspacevolumedependencypropertytype.AirspaceVolumeDependency)
				} else {
					targetIdent = airspacevolumedependencypropertytype.AirspaceVolumeDependency.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.AirspaceVolumeDependency = %s", airspacevolumedependencypropertytypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, airspacevolumedependencytype := range __gong__sortStageSetInstances(stage.AirspaceVolumeDependencyTypes, stage.AirspaceVolumeDependencyType_stagedOrder) {
			if stage.IsExternalInstance(airspacevolumedependencytype) {
				continue
			}
			airspacevolumedependencytypeIdent := airspacevolumedependencytype.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(airspacevolumedependencytype)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(airspacevolumedependencytype)
				stage.RecordKnownExport(expIdent, "AirspaceVolumeDependencyType", airspacevolumedependencytype.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &aixmfeatures.AirspaceVolumeDependencyType{Name: %s}", expIdent, __gong__toRawStringLiteral(airspacevolumedependencytype.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", airspacevolumedependencytypeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.AirspaceVolumeDependencyType{Name: %s}).Stage(stage)", airspacevolumedependencytypeIdent, __gong__toRawStringLiteral(airspacevolumedependencytype.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", airspacevolumedependencytypeIdent, __gong__toRawStringLiteral(airspacevolumedependencytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", airspacevolumedependencytypeIdent, __gong__toRawStringLiteral(airspacevolumedependencytype.Id)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", airspacevolumedependencytypeIdent, __gong__toRawStringLiteral(airspacevolumedependencytype.Description)))
			if airspacevolumedependencytype.Identifier != nil {
				if stage.GmlStage != nil {
					if extRef, isExt := stage.GmlStage.GetExternalExport(airspacevolumedependencytype.Identifier); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.GmlStage.GongGetExportIdentifier(airspacevolumedependencytype.Identifier)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", airspacevolumedependencytypeIdent, targetIdent))
				}
			}
			for _, elem := range airspacevolumedependencytype.NameXSD {
				if elem == nil {
					continue
				}
				if stage.GmlStage != nil {
					if extRef, isExt := stage.GmlStage.GetExternalExport(elem); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.GmlStage.GongGetExportIdentifier(elem)
					pointers.WriteString(fmt.Sprintf("\n\t%s.NameXSD = append(%s.NameXSD, %s)", airspacevolumedependencytypeIdent, airspacevolumedependencytypeIdent, targetIdent))
				}
			}
			if airspacevolumedependencytype.Dependency != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(airspacevolumedependencytype.Dependency); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(airspacevolumedependencytype.Dependency)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Dependency = %s", airspacevolumedependencytypeIdent, targetIdent))
				}
			}
			for _, elem := range airspacevolumedependencytype.Annotation {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = elem.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Annotation = append(%s.Annotation, %s)", airspacevolumedependencytypeIdent, airspacevolumedependencytypeIdent, targetIdent))
			}
			if airspacevolumedependencytype.TheAirspace != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(airspacevolumedependencytype.TheAirspace); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(airspacevolumedependencytype.TheAirspace)
				} else {
					targetIdent = airspacevolumedependencytype.TheAirspace.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.TheAirspace = %s", airspacevolumedependencytypeIdent, targetIdent))
			}
			for _, elem := range airspacevolumedependencytype.Extension {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = elem.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Extension = append(%s.Extension, %s)", airspacevolumedependencytypeIdent, airspacevolumedependencytypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, airspacevolumepropertytype := range __gong__sortStageSetInstances(stage.AirspaceVolumePropertyTypes, stage.AirspaceVolumePropertyType_stagedOrder) {
			if stage.IsExternalInstance(airspacevolumepropertytype) {
				continue
			}
			airspacevolumepropertytypeIdent := airspacevolumepropertytype.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(airspacevolumepropertytype)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(airspacevolumepropertytype)
				stage.RecordKnownExport(expIdent, "AirspaceVolumePropertyType", airspacevolumepropertytype.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &aixmfeatures.AirspaceVolumePropertyType{Name: %s}", expIdent, __gong__toRawStringLiteral(airspacevolumepropertytype.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", airspacevolumepropertytypeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.AirspaceVolumePropertyType{Name: %s}).Stage(stage)", airspacevolumepropertytypeIdent, __gong__toRawStringLiteral(airspacevolumepropertytype.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", airspacevolumepropertytypeIdent, __gong__toRawStringLiteral(airspacevolumepropertytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", airspacevolumepropertytypeIdent, __gong__toRawStringLiteral(airspacevolumepropertytype.NilReason)))
			if airspacevolumepropertytype.AirspaceVolume != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(airspacevolumepropertytype.AirspaceVolume); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(airspacevolumepropertytype.AirspaceVolume)
				} else {
					targetIdent = airspacevolumepropertytype.AirspaceVolume.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.AirspaceVolume = %s", airspacevolumepropertytypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, airspacevolumetype := range __gong__sortStageSetInstances(stage.AirspaceVolumeTypes, stage.AirspaceVolumeType_stagedOrder) {
			if stage.IsExternalInstance(airspacevolumetype) {
				continue
			}
			airspacevolumetypeIdent := airspacevolumetype.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(airspacevolumetype)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(airspacevolumetype)
				stage.RecordKnownExport(expIdent, "AirspaceVolumeType", airspacevolumetype.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &aixmfeatures.AirspaceVolumeType{Name: %s}", expIdent, __gong__toRawStringLiteral(airspacevolumetype.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", airspacevolumetypeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.AirspaceVolumeType{Name: %s}).Stage(stage)", airspacevolumetypeIdent, __gong__toRawStringLiteral(airspacevolumetype.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", airspacevolumetypeIdent, __gong__toRawStringLiteral(airspacevolumetype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", airspacevolumetypeIdent, __gong__toRawStringLiteral(airspacevolumetype.Id)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", airspacevolumetypeIdent, __gong__toRawStringLiteral(airspacevolumetype.Description)))
			if airspacevolumetype.Identifier != nil {
				if stage.GmlStage != nil {
					if extRef, isExt := stage.GmlStage.GetExternalExport(airspacevolumetype.Identifier); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.GmlStage.GongGetExportIdentifier(airspacevolumetype.Identifier)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", airspacevolumetypeIdent, targetIdent))
				}
			}
			for _, elem := range airspacevolumetype.NameXSD {
				if elem == nil {
					continue
				}
				if stage.GmlStage != nil {
					if extRef, isExt := stage.GmlStage.GetExternalExport(elem); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.GmlStage.GongGetExportIdentifier(elem)
					pointers.WriteString(fmt.Sprintf("\n\t%s.NameXSD = append(%s.NameXSD, %s)", airspacevolumetypeIdent, airspacevolumetypeIdent, targetIdent))
				}
			}
			if airspacevolumetype.UpperLimit != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(airspacevolumetype.UpperLimit); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(airspacevolumetype.UpperLimit)
					pointers.WriteString(fmt.Sprintf("\n\t%s.UpperLimit = %s", airspacevolumetypeIdent, targetIdent))
				}
			}
			if airspacevolumetype.UpperLimitReference != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(airspacevolumetype.UpperLimitReference); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(airspacevolumetype.UpperLimitReference)
					pointers.WriteString(fmt.Sprintf("\n\t%s.UpperLimitReference = %s", airspacevolumetypeIdent, targetIdent))
				}
			}
			if airspacevolumetype.MaximumLimit != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(airspacevolumetype.MaximumLimit); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(airspacevolumetype.MaximumLimit)
					pointers.WriteString(fmt.Sprintf("\n\t%s.MaximumLimit = %s", airspacevolumetypeIdent, targetIdent))
				}
			}
			if airspacevolumetype.MaximumLimitReference != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(airspacevolumetype.MaximumLimitReference); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(airspacevolumetype.MaximumLimitReference)
					pointers.WriteString(fmt.Sprintf("\n\t%s.MaximumLimitReference = %s", airspacevolumetypeIdent, targetIdent))
				}
			}
			if airspacevolumetype.LowerLimit != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(airspacevolumetype.LowerLimit); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(airspacevolumetype.LowerLimit)
					pointers.WriteString(fmt.Sprintf("\n\t%s.LowerLimit = %s", airspacevolumetypeIdent, targetIdent))
				}
			}
			if airspacevolumetype.LowerLimitReference != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(airspacevolumetype.LowerLimitReference); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(airspacevolumetype.LowerLimitReference)
					pointers.WriteString(fmt.Sprintf("\n\t%s.LowerLimitReference = %s", airspacevolumetypeIdent, targetIdent))
				}
			}
			if airspacevolumetype.MinimumLimit != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(airspacevolumetype.MinimumLimit); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(airspacevolumetype.MinimumLimit)
					pointers.WriteString(fmt.Sprintf("\n\t%s.MinimumLimit = %s", airspacevolumetypeIdent, targetIdent))
				}
			}
			if airspacevolumetype.MinimumLimitReference != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(airspacevolumetype.MinimumLimitReference); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(airspacevolumetype.MinimumLimitReference)
					pointers.WriteString(fmt.Sprintf("\n\t%s.MinimumLimitReference = %s", airspacevolumetypeIdent, targetIdent))
				}
			}
			if airspacevolumetype.Width != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(airspacevolumetype.Width); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(airspacevolumetype.Width)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Width = %s", airspacevolumetypeIdent, targetIdent))
				}
			}
			if airspacevolumetype.HorizontalProjection != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(airspacevolumetype.HorizontalProjection); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(airspacevolumetype.HorizontalProjection)
				} else {
					targetIdent = airspacevolumetype.HorizontalProjection.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.HorizontalProjection = %s", airspacevolumetypeIdent, targetIdent))
			}
			if airspacevolumetype.Centreline != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(airspacevolumetype.Centreline); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(airspacevolumetype.Centreline)
				} else {
					targetIdent = airspacevolumetype.Centreline.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Centreline = %s", airspacevolumetypeIdent, targetIdent))
			}
			if airspacevolumetype.ContributorAirspace != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(airspacevolumetype.ContributorAirspace); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(airspacevolumetype.ContributorAirspace)
				} else {
					targetIdent = airspacevolumetype.ContributorAirspace.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.ContributorAirspace = %s", airspacevolumetypeIdent, targetIdent))
			}
			for _, elem := range airspacevolumetype.Annotation {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = elem.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Annotation = append(%s.Annotation, %s)", airspacevolumetypeIdent, airspacevolumetypeIdent, targetIdent))
			}
			for _, elem := range airspacevolumetype.Extension {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = elem.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Extension = append(%s.Extension, %s)", airspacevolumetypeIdent, airspacevolumetypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, authorityforairspacetimeslicepropertytype := range __gong__sortStageSetInstances(stage.AuthorityForAirspaceTimeSlicePropertyTypes, stage.AuthorityForAirspaceTimeSlicePropertyType_stagedOrder) {
			if stage.IsExternalInstance(authorityforairspacetimeslicepropertytype) {
				continue
			}
			authorityforairspacetimeslicepropertytypeIdent := authorityforairspacetimeslicepropertytype.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(authorityforairspacetimeslicepropertytype)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(authorityforairspacetimeslicepropertytype)
				stage.RecordKnownExport(expIdent, "AuthorityForAirspaceTimeSlicePropertyType", authorityforairspacetimeslicepropertytype.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &aixmfeatures.AuthorityForAirspaceTimeSlicePropertyType{Name: %s}", expIdent, __gong__toRawStringLiteral(authorityforairspacetimeslicepropertytype.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", authorityforairspacetimeslicepropertytypeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.AuthorityForAirspaceTimeSlicePropertyType{Name: %s}).Stage(stage)", authorityforairspacetimeslicepropertytypeIdent, __gong__toRawStringLiteral(authorityforairspacetimeslicepropertytype.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", authorityforairspacetimeslicepropertytypeIdent, __gong__toRawStringLiteral(authorityforairspacetimeslicepropertytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Owns = %t", authorityforairspacetimeslicepropertytypeIdent, authorityforairspacetimeslicepropertytype.Owns))
			if authorityforairspacetimeslicepropertytype.AuthorityForAirspaceTimeSlice != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(authorityforairspacetimeslicepropertytype.AuthorityForAirspaceTimeSlice); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(authorityforairspacetimeslicepropertytype.AuthorityForAirspaceTimeSlice)
				} else {
					targetIdent = authorityforairspacetimeslicepropertytype.AuthorityForAirspaceTimeSlice.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.AuthorityForAirspaceTimeSlice = %s", authorityforairspacetimeslicepropertytypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, authorityforairspacetimeslicetype := range __gong__sortStageSetInstances(stage.AuthorityForAirspaceTimeSliceTypes, stage.AuthorityForAirspaceTimeSliceType_stagedOrder) {
			if stage.IsExternalInstance(authorityforairspacetimeslicetype) {
				continue
			}
			authorityforairspacetimeslicetypeIdent := authorityforairspacetimeslicetype.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(authorityforairspacetimeslicetype)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(authorityforairspacetimeslicetype)
				stage.RecordKnownExport(expIdent, "AuthorityForAirspaceTimeSliceType", authorityforairspacetimeslicetype.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &aixmfeatures.AuthorityForAirspaceTimeSliceType{Name: %s}", expIdent, __gong__toRawStringLiteral(authorityforairspacetimeslicetype.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", authorityforairspacetimeslicetypeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.AuthorityForAirspaceTimeSliceType{Name: %s}).Stage(stage)", authorityforairspacetimeslicetypeIdent, __gong__toRawStringLiteral(authorityforairspacetimeslicetype.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", authorityforairspacetimeslicetypeIdent, __gong__toRawStringLiteral(authorityforairspacetimeslicetype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", authorityforairspacetimeslicetypeIdent, __gong__toRawStringLiteral(authorityforairspacetimeslicetype.Id)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", authorityforairspacetimeslicetypeIdent, __gong__toRawStringLiteral(authorityforairspacetimeslicetype.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.Interpretation = %s", authorityforairspacetimeslicetypeIdent, __gong__toRawStringLiteral(authorityforairspacetimeslicetype.Interpretation)))
			values.WriteString(fmt.Sprintf("\n\t%s.SequenceNumber = %d", authorityforairspacetimeslicetypeIdent, authorityforairspacetimeslicetype.SequenceNumber))
			values.WriteString(fmt.Sprintf("\n\t%s.CorrectionNumber = %d", authorityforairspacetimeslicetypeIdent, authorityforairspacetimeslicetype.CorrectionNumber))
			if authorityforairspacetimeslicetype.Identifier != nil {
				if stage.GmlStage != nil {
					if extRef, isExt := stage.GmlStage.GetExternalExport(authorityforairspacetimeslicetype.Identifier); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.GmlStage.GongGetExportIdentifier(authorityforairspacetimeslicetype.Identifier)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", authorityforairspacetimeslicetypeIdent, targetIdent))
				}
			}
			for _, elem := range authorityforairspacetimeslicetype.NameXSD {
				if elem == nil {
					continue
				}
				if stage.GmlStage != nil {
					if extRef, isExt := stage.GmlStage.GetExternalExport(elem); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.GmlStage.GongGetExportIdentifier(elem)
					pointers.WriteString(fmt.Sprintf("\n\t%s.NameXSD = append(%s.NameXSD, %s)", authorityforairspacetimeslicetypeIdent, authorityforairspacetimeslicetypeIdent, targetIdent))
				}
			}
			if authorityforairspacetimeslicetype.ValidTime != nil {
				if stage.GmlStage != nil {
					if extRef, isExt := stage.GmlStage.GetExternalExport(authorityforairspacetimeslicetype.ValidTime); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.GmlStage.GongGetExportIdentifier(authorityforairspacetimeslicetype.ValidTime)
					pointers.WriteString(fmt.Sprintf("\n\t%s.ValidTime = %s", authorityforairspacetimeslicetypeIdent, targetIdent))
				}
			}
			if authorityforairspacetimeslicetype.TimeSliceMetadata != nil {
				if stage.AixmabstractgmlobjecttypesStage != nil {
					if extRef, isExt := stage.AixmabstractgmlobjecttypesStage.GetExternalExport(authorityforairspacetimeslicetype.TimeSliceMetadata); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmabstractgmlobjecttypesStage.GongGetExportIdentifier(authorityforairspacetimeslicetype.TimeSliceMetadata)
					pointers.WriteString(fmt.Sprintf("\n\t%s.TimeSliceMetadata = %s", authorityforairspacetimeslicetypeIdent, targetIdent))
				}
			}
			if authorityforairspacetimeslicetype.FeatureLifetime != nil {
				if stage.GmlStage != nil {
					if extRef, isExt := stage.GmlStage.GetExternalExport(authorityforairspacetimeslicetype.FeatureLifetime); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.GmlStage.GongGetExportIdentifier(authorityforairspacetimeslicetype.FeatureLifetime)
					pointers.WriteString(fmt.Sprintf("\n\t%s.FeatureLifetime = %s", authorityforairspacetimeslicetypeIdent, targetIdent))
				}
			}
			if authorityforairspacetimeslicetype.Type_XSD != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(authorityforairspacetimeslicetype.Type_XSD); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(authorityforairspacetimeslicetype.Type_XSD)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Type_XSD = %s", authorityforairspacetimeslicetypeIdent, targetIdent))
				}
			}
			if authorityforairspacetimeslicetype.ResponsibleOrganisation != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(authorityforairspacetimeslicetype.ResponsibleOrganisation); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(authorityforairspacetimeslicetype.ResponsibleOrganisation)
				} else {
					targetIdent = authorityforairspacetimeslicetype.ResponsibleOrganisation.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.ResponsibleOrganisation = %s", authorityforairspacetimeslicetypeIdent, targetIdent))
			}
			if authorityforairspacetimeslicetype.AssignedAirspace != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(authorityforairspacetimeslicetype.AssignedAirspace); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(authorityforairspacetimeslicetype.AssignedAirspace)
				} else {
					targetIdent = authorityforairspacetimeslicetype.AssignedAirspace.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.AssignedAirspace = %s", authorityforairspacetimeslicetypeIdent, targetIdent))
			}
			for _, elem := range authorityforairspacetimeslicetype.Annotation {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = elem.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Annotation = append(%s.Annotation, %s)", authorityforairspacetimeslicetypeIdent, authorityforairspacetimeslicetypeIdent, targetIdent))
			}
			for _, elem := range authorityforairspacetimeslicetype.Extension {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = elem.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Extension = append(%s.Extension, %s)", authorityforairspacetimeslicetypeIdent, authorityforairspacetimeslicetypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, authorityforairspacetype := range __gong__sortStageSetInstances(stage.AuthorityForAirspaceTypes, stage.AuthorityForAirspaceType_stagedOrder) {
			if stage.IsExternalInstance(authorityforairspacetype) {
				continue
			}
			authorityforairspacetypeIdent := authorityforairspacetype.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(authorityforairspacetype)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(authorityforairspacetype)
				stage.RecordKnownExport(expIdent, "AuthorityForAirspaceType", authorityforairspacetype.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &aixmfeatures.AuthorityForAirspaceType{Name: %s}", expIdent, __gong__toRawStringLiteral(authorityforairspacetype.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", authorityforairspacetypeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.AuthorityForAirspaceType{Name: %s}).Stage(stage)", authorityforairspacetypeIdent, __gong__toRawStringLiteral(authorityforairspacetype.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", authorityforairspacetypeIdent, __gong__toRawStringLiteral(authorityforairspacetype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", authorityforairspacetypeIdent, __gong__toRawStringLiteral(authorityforairspacetype.Id)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", authorityforairspacetypeIdent, __gong__toRawStringLiteral(authorityforairspacetype.Description)))
			if authorityforairspacetype.Identifier != nil {
				if stage.GmlStage != nil {
					if extRef, isExt := stage.GmlStage.GetExternalExport(authorityforairspacetype.Identifier); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.GmlStage.GongGetExportIdentifier(authorityforairspacetype.Identifier)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", authorityforairspacetypeIdent, targetIdent))
				}
			}
			for _, elem := range authorityforairspacetype.NameXSD {
				if elem == nil {
					continue
				}
				if stage.GmlStage != nil {
					if extRef, isExt := stage.GmlStage.GetExternalExport(elem); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.GmlStage.GongGetExportIdentifier(elem)
					pointers.WriteString(fmt.Sprintf("\n\t%s.NameXSD = append(%s.NameXSD, %s)", authorityforairspacetypeIdent, authorityforairspacetypeIdent, targetIdent))
				}
			}
			if authorityforairspacetype.BoundedBy != nil {
				if stage.GmlStage != nil {
					if extRef, isExt := stage.GmlStage.GetExternalExport(authorityforairspacetype.BoundedBy); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.GmlStage.GongGetExportIdentifier(authorityforairspacetype.BoundedBy)
					pointers.WriteString(fmt.Sprintf("\n\t%s.BoundedBy = %s", authorityforairspacetypeIdent, targetIdent))
				}
			}
			if authorityforairspacetype.FeatureMetadata != nil {
				if stage.AixmabstractgmlobjecttypesStage != nil {
					if extRef, isExt := stage.AixmabstractgmlobjecttypesStage.GetExternalExport(authorityforairspacetype.FeatureMetadata); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmabstractgmlobjecttypesStage.GongGetExportIdentifier(authorityforairspacetype.FeatureMetadata)
					pointers.WriteString(fmt.Sprintf("\n\t%s.FeatureMetadata = %s", authorityforairspacetypeIdent, targetIdent))
				}
			}
			for _, elem := range authorityforairspacetype.TimeSlice {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = elem.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.TimeSlice = append(%s.TimeSlice, %s)", authorityforairspacetypeIdent, authorityforairspacetypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, curvepropertytype := range __gong__sortStageSetInstances(stage.CurvePropertyTypes, stage.CurvePropertyType_stagedOrder) {
			if stage.IsExternalInstance(curvepropertytype) {
				continue
			}
			curvepropertytypeIdent := curvepropertytype.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(curvepropertytype)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(curvepropertytype)
				stage.RecordKnownExport(expIdent, "CurvePropertyType", curvepropertytype.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &aixmfeatures.CurvePropertyType{Name: %s}", expIdent, __gong__toRawStringLiteral(curvepropertytype.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", curvepropertytypeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.CurvePropertyType{Name: %s}).Stage(stage)", curvepropertytypeIdent, __gong__toRawStringLiteral(curvepropertytype.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", curvepropertytypeIdent, __gong__toRawStringLiteral(curvepropertytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", curvepropertytypeIdent, __gong__toRawStringLiteral(curvepropertytype.NilReason)))
			if curvepropertytype.Curve != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(curvepropertytype.Curve); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(curvepropertytype.Curve)
				} else {
					targetIdent = curvepropertytype.Curve.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Curve = %s", curvepropertytypeIdent, targetIdent))
			}
			if curvepropertytype.ElevatedCurve != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(curvepropertytype.ElevatedCurve); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(curvepropertytype.ElevatedCurve)
				} else {
					targetIdent = curvepropertytype.ElevatedCurve.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.ElevatedCurve = %s", curvepropertytypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, curvetype := range __gong__sortStageSetInstances(stage.CurveTypes, stage.CurveType_stagedOrder) {
			if stage.IsExternalInstance(curvetype) {
				continue
			}
			curvetypeIdent := curvetype.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(curvetype)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(curvetype)
				stage.RecordKnownExport(expIdent, "CurveType", curvetype.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &aixmfeatures.CurveType{Name: %s}", expIdent, __gong__toRawStringLiteral(curvetype.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", curvetypeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.CurveType{Name: %s}).Stage(stage)", curvetypeIdent, __gong__toRawStringLiteral(curvetype.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", curvetypeIdent, __gong__toRawStringLiteral(curvetype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", curvetypeIdent, __gong__toRawStringLiteral(curvetype.Id)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", curvetypeIdent, __gong__toRawStringLiteral(curvetype.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.SrsName = %s", curvetypeIdent, __gong__toRawStringLiteral(curvetype.SrsName)))
			if curvetype.Identifier != nil {
				if stage.GmlStage != nil {
					if extRef, isExt := stage.GmlStage.GetExternalExport(curvetype.Identifier); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.GmlStage.GongGetExportIdentifier(curvetype.Identifier)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", curvetypeIdent, targetIdent))
				}
			}
			for _, elem := range curvetype.NameXSD {
				if elem == nil {
					continue
				}
				if stage.GmlStage != nil {
					if extRef, isExt := stage.GmlStage.GetExternalExport(elem); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.GmlStage.GongGetExportIdentifier(elem)
					pointers.WriteString(fmt.Sprintf("\n\t%s.NameXSD = append(%s.NameXSD, %s)", curvetypeIdent, curvetypeIdent, targetIdent))
				}
			}
			if curvetype.Segments != nil {
				if stage.GmlStage != nil {
					if extRef, isExt := stage.GmlStage.GetExternalExport(curvetype.Segments); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.GmlStage.GongGetExportIdentifier(curvetype.Segments)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Segments = %s", curvetypeIdent, targetIdent))
				}
			}
			if curvetype.HorizontalAccuracy != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(curvetype.HorizontalAccuracy); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(curvetype.HorizontalAccuracy)
					pointers.WriteString(fmt.Sprintf("\n\t%s.HorizontalAccuracy = %s", curvetypeIdent, targetIdent))
				}
			}
			for _, elem := range curvetype.Annotation {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = elem.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Annotation = append(%s.Annotation, %s)", curvetypeIdent, curvetypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, elevatedcurvetype := range __gong__sortStageSetInstances(stage.ElevatedCurveTypes, stage.ElevatedCurveType_stagedOrder) {
			if stage.IsExternalInstance(elevatedcurvetype) {
				continue
			}
			elevatedcurvetypeIdent := elevatedcurvetype.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(elevatedcurvetype)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(elevatedcurvetype)
				stage.RecordKnownExport(expIdent, "ElevatedCurveType", elevatedcurvetype.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &aixmfeatures.ElevatedCurveType{Name: %s}", expIdent, __gong__toRawStringLiteral(elevatedcurvetype.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", elevatedcurvetypeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.ElevatedCurveType{Name: %s}).Stage(stage)", elevatedcurvetypeIdent, __gong__toRawStringLiteral(elevatedcurvetype.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", elevatedcurvetypeIdent, __gong__toRawStringLiteral(elevatedcurvetype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", elevatedcurvetypeIdent, __gong__toRawStringLiteral(elevatedcurvetype.Id)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", elevatedcurvetypeIdent, __gong__toRawStringLiteral(elevatedcurvetype.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.SrsName = %s", elevatedcurvetypeIdent, __gong__toRawStringLiteral(elevatedcurvetype.SrsName)))
			if elevatedcurvetype.Identifier != nil {
				if stage.GmlStage != nil {
					if extRef, isExt := stage.GmlStage.GetExternalExport(elevatedcurvetype.Identifier); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.GmlStage.GongGetExportIdentifier(elevatedcurvetype.Identifier)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", elevatedcurvetypeIdent, targetIdent))
				}
			}
			for _, elem := range elevatedcurvetype.NameXSD {
				if elem == nil {
					continue
				}
				if stage.GmlStage != nil {
					if extRef, isExt := stage.GmlStage.GetExternalExport(elem); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.GmlStage.GongGetExportIdentifier(elem)
					pointers.WriteString(fmt.Sprintf("\n\t%s.NameXSD = append(%s.NameXSD, %s)", elevatedcurvetypeIdent, elevatedcurvetypeIdent, targetIdent))
				}
			}
			if elevatedcurvetype.Segments != nil {
				if stage.GmlStage != nil {
					if extRef, isExt := stage.GmlStage.GetExternalExport(elevatedcurvetype.Segments); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.GmlStage.GongGetExportIdentifier(elevatedcurvetype.Segments)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Segments = %s", elevatedcurvetypeIdent, targetIdent))
				}
			}
			if elevatedcurvetype.HorizontalAccuracy != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(elevatedcurvetype.HorizontalAccuracy); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(elevatedcurvetype.HorizontalAccuracy)
					pointers.WriteString(fmt.Sprintf("\n\t%s.HorizontalAccuracy = %s", elevatedcurvetypeIdent, targetIdent))
				}
			}
			for _, elem := range elevatedcurvetype.Annotation {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = elem.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Annotation = append(%s.Annotation, %s)", elevatedcurvetypeIdent, elevatedcurvetypeIdent, targetIdent))
			}
			if elevatedcurvetype.Elevation != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(elevatedcurvetype.Elevation); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(elevatedcurvetype.Elevation)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Elevation = %s", elevatedcurvetypeIdent, targetIdent))
				}
			}
			if elevatedcurvetype.GeoidUndulation != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(elevatedcurvetype.GeoidUndulation); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(elevatedcurvetype.GeoidUndulation)
					pointers.WriteString(fmt.Sprintf("\n\t%s.GeoidUndulation = %s", elevatedcurvetypeIdent, targetIdent))
				}
			}
			if elevatedcurvetype.VerticalDatum != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(elevatedcurvetype.VerticalDatum); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(elevatedcurvetype.VerticalDatum)
					pointers.WriteString(fmt.Sprintf("\n\t%s.VerticalDatum = %s", elevatedcurvetypeIdent, targetIdent))
				}
			}
			if elevatedcurvetype.VerticalAccuracy != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(elevatedcurvetype.VerticalAccuracy); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(elevatedcurvetype.VerticalAccuracy)
					pointers.WriteString(fmt.Sprintf("\n\t%s.VerticalAccuracy = %s", elevatedcurvetypeIdent, targetIdent))
				}
			}
			for _, elem := range elevatedcurvetype.Extension {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = elem.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Extension = append(%s.Extension, %s)", elevatedcurvetypeIdent, elevatedcurvetypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, elevatedsurfacetype := range __gong__sortStageSetInstances(stage.ElevatedSurfaceTypes, stage.ElevatedSurfaceType_stagedOrder) {
			if stage.IsExternalInstance(elevatedsurfacetype) {
				continue
			}
			elevatedsurfacetypeIdent := elevatedsurfacetype.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(elevatedsurfacetype)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(elevatedsurfacetype)
				stage.RecordKnownExport(expIdent, "ElevatedSurfaceType", elevatedsurfacetype.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &aixmfeatures.ElevatedSurfaceType{Name: %s}", expIdent, __gong__toRawStringLiteral(elevatedsurfacetype.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", elevatedsurfacetypeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.ElevatedSurfaceType{Name: %s}).Stage(stage)", elevatedsurfacetypeIdent, __gong__toRawStringLiteral(elevatedsurfacetype.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", elevatedsurfacetypeIdent, __gong__toRawStringLiteral(elevatedsurfacetype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", elevatedsurfacetypeIdent, __gong__toRawStringLiteral(elevatedsurfacetype.Id)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", elevatedsurfacetypeIdent, __gong__toRawStringLiteral(elevatedsurfacetype.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.SrsName = %s", elevatedsurfacetypeIdent, __gong__toRawStringLiteral(elevatedsurfacetype.SrsName)))
			if elevatedsurfacetype.Identifier != nil {
				if stage.GmlStage != nil {
					if extRef, isExt := stage.GmlStage.GetExternalExport(elevatedsurfacetype.Identifier); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.GmlStage.GongGetExportIdentifier(elevatedsurfacetype.Identifier)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", elevatedsurfacetypeIdent, targetIdent))
				}
			}
			for _, elem := range elevatedsurfacetype.NameXSD {
				if elem == nil {
					continue
				}
				if stage.GmlStage != nil {
					if extRef, isExt := stage.GmlStage.GetExternalExport(elem); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.GmlStage.GongGetExportIdentifier(elem)
					pointers.WriteString(fmt.Sprintf("\n\t%s.NameXSD = append(%s.NameXSD, %s)", elevatedsurfacetypeIdent, elevatedsurfacetypeIdent, targetIdent))
				}
			}
			if elevatedsurfacetype.Patches != nil {
				if stage.GmlStage != nil {
					if extRef, isExt := stage.GmlStage.GetExternalExport(elevatedsurfacetype.Patches); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.GmlStage.GongGetExportIdentifier(elevatedsurfacetype.Patches)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Patches = %s", elevatedsurfacetypeIdent, targetIdent))
				}
			}
			if elevatedsurfacetype.HorizontalAccuracy != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(elevatedsurfacetype.HorizontalAccuracy); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(elevatedsurfacetype.HorizontalAccuracy)
					pointers.WriteString(fmt.Sprintf("\n\t%s.HorizontalAccuracy = %s", elevatedsurfacetypeIdent, targetIdent))
				}
			}
			for _, elem := range elevatedsurfacetype.Annotation {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = elem.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Annotation = append(%s.Annotation, %s)", elevatedsurfacetypeIdent, elevatedsurfacetypeIdent, targetIdent))
			}
			if elevatedsurfacetype.Elevation != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(elevatedsurfacetype.Elevation); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(elevatedsurfacetype.Elevation)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Elevation = %s", elevatedsurfacetypeIdent, targetIdent))
				}
			}
			if elevatedsurfacetype.GeoidUndulation != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(elevatedsurfacetype.GeoidUndulation); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(elevatedsurfacetype.GeoidUndulation)
					pointers.WriteString(fmt.Sprintf("\n\t%s.GeoidUndulation = %s", elevatedsurfacetypeIdent, targetIdent))
				}
			}
			if elevatedsurfacetype.VerticalDatum != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(elevatedsurfacetype.VerticalDatum); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(elevatedsurfacetype.VerticalDatum)
					pointers.WriteString(fmt.Sprintf("\n\t%s.VerticalDatum = %s", elevatedsurfacetypeIdent, targetIdent))
				}
			}
			if elevatedsurfacetype.VerticalAccuracy != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(elevatedsurfacetype.VerticalAccuracy); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(elevatedsurfacetype.VerticalAccuracy)
					pointers.WriteString(fmt.Sprintf("\n\t%s.VerticalAccuracy = %s", elevatedsurfacetypeIdent, targetIdent))
				}
			}
			for _, elem := range elevatedsurfacetype.Extension {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = elem.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Extension = append(%s.Extension, %s)", elevatedsurfacetypeIdent, elevatedsurfacetypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, geobordertimeslicepropertytype := range __gong__sortStageSetInstances(stage.GeoBorderTimeSlicePropertyTypes, stage.GeoBorderTimeSlicePropertyType_stagedOrder) {
			if stage.IsExternalInstance(geobordertimeslicepropertytype) {
				continue
			}
			geobordertimeslicepropertytypeIdent := geobordertimeslicepropertytype.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(geobordertimeslicepropertytype)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(geobordertimeslicepropertytype)
				stage.RecordKnownExport(expIdent, "GeoBorderTimeSlicePropertyType", geobordertimeslicepropertytype.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &aixmfeatures.GeoBorderTimeSlicePropertyType{Name: %s}", expIdent, __gong__toRawStringLiteral(geobordertimeslicepropertytype.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", geobordertimeslicepropertytypeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.GeoBorderTimeSlicePropertyType{Name: %s}).Stage(stage)", geobordertimeslicepropertytypeIdent, __gong__toRawStringLiteral(geobordertimeslicepropertytype.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", geobordertimeslicepropertytypeIdent, __gong__toRawStringLiteral(geobordertimeslicepropertytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Owns = %t", geobordertimeslicepropertytypeIdent, geobordertimeslicepropertytype.Owns))
			if geobordertimeslicepropertytype.GeoBorderTimeSlice != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(geobordertimeslicepropertytype.GeoBorderTimeSlice); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(geobordertimeslicepropertytype.GeoBorderTimeSlice)
				} else {
					targetIdent = geobordertimeslicepropertytype.GeoBorderTimeSlice.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.GeoBorderTimeSlice = %s", geobordertimeslicepropertytypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, geobordertimeslicetype := range __gong__sortStageSetInstances(stage.GeoBorderTimeSliceTypes, stage.GeoBorderTimeSliceType_stagedOrder) {
			if stage.IsExternalInstance(geobordertimeslicetype) {
				continue
			}
			geobordertimeslicetypeIdent := geobordertimeslicetype.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(geobordertimeslicetype)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(geobordertimeslicetype)
				stage.RecordKnownExport(expIdent, "GeoBorderTimeSliceType", geobordertimeslicetype.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &aixmfeatures.GeoBorderTimeSliceType{Name: %s}", expIdent, __gong__toRawStringLiteral(geobordertimeslicetype.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", geobordertimeslicetypeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.GeoBorderTimeSliceType{Name: %s}).Stage(stage)", geobordertimeslicetypeIdent, __gong__toRawStringLiteral(geobordertimeslicetype.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", geobordertimeslicetypeIdent, __gong__toRawStringLiteral(geobordertimeslicetype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", geobordertimeslicetypeIdent, __gong__toRawStringLiteral(geobordertimeslicetype.Id)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", geobordertimeslicetypeIdent, __gong__toRawStringLiteral(geobordertimeslicetype.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.Interpretation = %s", geobordertimeslicetypeIdent, __gong__toRawStringLiteral(geobordertimeslicetype.Interpretation)))
			values.WriteString(fmt.Sprintf("\n\t%s.SequenceNumber = %d", geobordertimeslicetypeIdent, geobordertimeslicetype.SequenceNumber))
			values.WriteString(fmt.Sprintf("\n\t%s.CorrectionNumber = %d", geobordertimeslicetypeIdent, geobordertimeslicetype.CorrectionNumber))
			if geobordertimeslicetype.Identifier != nil {
				if stage.GmlStage != nil {
					if extRef, isExt := stage.GmlStage.GetExternalExport(geobordertimeslicetype.Identifier); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.GmlStage.GongGetExportIdentifier(geobordertimeslicetype.Identifier)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", geobordertimeslicetypeIdent, targetIdent))
				}
			}
			for _, elem := range geobordertimeslicetype.NameXSD {
				if elem == nil {
					continue
				}
				if stage.GmlStage != nil {
					if extRef, isExt := stage.GmlStage.GetExternalExport(elem); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.GmlStage.GongGetExportIdentifier(elem)
					pointers.WriteString(fmt.Sprintf("\n\t%s.NameXSD = append(%s.NameXSD, %s)", geobordertimeslicetypeIdent, geobordertimeslicetypeIdent, targetIdent))
				}
			}
			if geobordertimeslicetype.ValidTime != nil {
				if stage.GmlStage != nil {
					if extRef, isExt := stage.GmlStage.GetExternalExport(geobordertimeslicetype.ValidTime); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.GmlStage.GongGetExportIdentifier(geobordertimeslicetype.ValidTime)
					pointers.WriteString(fmt.Sprintf("\n\t%s.ValidTime = %s", geobordertimeslicetypeIdent, targetIdent))
				}
			}
			if geobordertimeslicetype.TimeSliceMetadata != nil {
				if stage.AixmabstractgmlobjecttypesStage != nil {
					if extRef, isExt := stage.AixmabstractgmlobjecttypesStage.GetExternalExport(geobordertimeslicetype.TimeSliceMetadata); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmabstractgmlobjecttypesStage.GongGetExportIdentifier(geobordertimeslicetype.TimeSliceMetadata)
					pointers.WriteString(fmt.Sprintf("\n\t%s.TimeSliceMetadata = %s", geobordertimeslicetypeIdent, targetIdent))
				}
			}
			if geobordertimeslicetype.FeatureLifetime != nil {
				if stage.GmlStage != nil {
					if extRef, isExt := stage.GmlStage.GetExternalExport(geobordertimeslicetype.FeatureLifetime); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.GmlStage.GongGetExportIdentifier(geobordertimeslicetype.FeatureLifetime)
					pointers.WriteString(fmt.Sprintf("\n\t%s.FeatureLifetime = %s", geobordertimeslicetypeIdent, targetIdent))
				}
			}
			if geobordertimeslicetype.Type_XSD != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(geobordertimeslicetype.Type_XSD); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(geobordertimeslicetype.Type_XSD)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Type_XSD = %s", geobordertimeslicetypeIdent, targetIdent))
				}
			}
			if geobordertimeslicetype.Border != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(geobordertimeslicetype.Border); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(geobordertimeslicetype.Border)
				} else {
					targetIdent = geobordertimeslicetype.Border.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Border = %s", geobordertimeslicetypeIdent, targetIdent))
			}
			for _, elem := range geobordertimeslicetype.Annotation {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = elem.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Annotation = append(%s.Annotation, %s)", geobordertimeslicetypeIdent, geobordertimeslicetypeIdent, targetIdent))
			}
			for _, elem := range geobordertimeslicetype.Extension {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = elem.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Extension = append(%s.Extension, %s)", geobordertimeslicetypeIdent, geobordertimeslicetypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, geobordertype := range __gong__sortStageSetInstances(stage.GeoBorderTypes, stage.GeoBorderType_stagedOrder) {
			if stage.IsExternalInstance(geobordertype) {
				continue
			}
			geobordertypeIdent := geobordertype.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(geobordertype)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(geobordertype)
				stage.RecordKnownExport(expIdent, "GeoBorderType", geobordertype.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &aixmfeatures.GeoBorderType{Name: %s}", expIdent, __gong__toRawStringLiteral(geobordertype.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", geobordertypeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.GeoBorderType{Name: %s}).Stage(stage)", geobordertypeIdent, __gong__toRawStringLiteral(geobordertype.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", geobordertypeIdent, __gong__toRawStringLiteral(geobordertype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", geobordertypeIdent, __gong__toRawStringLiteral(geobordertype.Id)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", geobordertypeIdent, __gong__toRawStringLiteral(geobordertype.Description)))
			if geobordertype.Identifier != nil {
				if stage.GmlStage != nil {
					if extRef, isExt := stage.GmlStage.GetExternalExport(geobordertype.Identifier); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.GmlStage.GongGetExportIdentifier(geobordertype.Identifier)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", geobordertypeIdent, targetIdent))
				}
			}
			for _, elem := range geobordertype.NameXSD {
				if elem == nil {
					continue
				}
				if stage.GmlStage != nil {
					if extRef, isExt := stage.GmlStage.GetExternalExport(elem); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.GmlStage.GongGetExportIdentifier(elem)
					pointers.WriteString(fmt.Sprintf("\n\t%s.NameXSD = append(%s.NameXSD, %s)", geobordertypeIdent, geobordertypeIdent, targetIdent))
				}
			}
			if geobordertype.BoundedBy != nil {
				if stage.GmlStage != nil {
					if extRef, isExt := stage.GmlStage.GetExternalExport(geobordertype.BoundedBy); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.GmlStage.GongGetExportIdentifier(geobordertype.BoundedBy)
					pointers.WriteString(fmt.Sprintf("\n\t%s.BoundedBy = %s", geobordertypeIdent, targetIdent))
				}
			}
			if geobordertype.FeatureMetadata != nil {
				if stage.AixmabstractgmlobjecttypesStage != nil {
					if extRef, isExt := stage.AixmabstractgmlobjecttypesStage.GetExternalExport(geobordertype.FeatureMetadata); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmabstractgmlobjecttypesStage.GongGetExportIdentifier(geobordertype.FeatureMetadata)
					pointers.WriteString(fmt.Sprintf("\n\t%s.FeatureMetadata = %s", geobordertypeIdent, targetIdent))
				}
			}
			for _, elem := range geobordertype.TimeSlice {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = elem.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.TimeSlice = append(%s.TimeSlice, %s)", geobordertypeIdent, geobordertypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, linguisticnotepropertytype := range __gong__sortStageSetInstances(stage.LinguisticNotePropertyTypes, stage.LinguisticNotePropertyType_stagedOrder) {
			if stage.IsExternalInstance(linguisticnotepropertytype) {
				continue
			}
			linguisticnotepropertytypeIdent := linguisticnotepropertytype.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(linguisticnotepropertytype)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(linguisticnotepropertytype)
				stage.RecordKnownExport(expIdent, "LinguisticNotePropertyType", linguisticnotepropertytype.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &aixmfeatures.LinguisticNotePropertyType{Name: %s}", expIdent, __gong__toRawStringLiteral(linguisticnotepropertytype.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", linguisticnotepropertytypeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.LinguisticNotePropertyType{Name: %s}).Stage(stage)", linguisticnotepropertytypeIdent, __gong__toRawStringLiteral(linguisticnotepropertytype.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", linguisticnotepropertytypeIdent, __gong__toRawStringLiteral(linguisticnotepropertytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", linguisticnotepropertytypeIdent, __gong__toRawStringLiteral(linguisticnotepropertytype.NilReason)))
			if linguisticnotepropertytype.LinguisticNote != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(linguisticnotepropertytype.LinguisticNote); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(linguisticnotepropertytype.LinguisticNote)
				} else {
					targetIdent = linguisticnotepropertytype.LinguisticNote.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.LinguisticNote = %s", linguisticnotepropertytypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, linguisticnotetype := range __gong__sortStageSetInstances(stage.LinguisticNoteTypes, stage.LinguisticNoteType_stagedOrder) {
			if stage.IsExternalInstance(linguisticnotetype) {
				continue
			}
			linguisticnotetypeIdent := linguisticnotetype.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(linguisticnotetype)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(linguisticnotetype)
				stage.RecordKnownExport(expIdent, "LinguisticNoteType", linguisticnotetype.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &aixmfeatures.LinguisticNoteType{Name: %s}", expIdent, __gong__toRawStringLiteral(linguisticnotetype.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", linguisticnotetypeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.LinguisticNoteType{Name: %s}).Stage(stage)", linguisticnotetypeIdent, __gong__toRawStringLiteral(linguisticnotetype.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", linguisticnotetypeIdent, __gong__toRawStringLiteral(linguisticnotetype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", linguisticnotetypeIdent, __gong__toRawStringLiteral(linguisticnotetype.Id)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", linguisticnotetypeIdent, __gong__toRawStringLiteral(linguisticnotetype.Description)))
			if linguisticnotetype.Identifier != nil {
				if stage.GmlStage != nil {
					if extRef, isExt := stage.GmlStage.GetExternalExport(linguisticnotetype.Identifier); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.GmlStage.GongGetExportIdentifier(linguisticnotetype.Identifier)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", linguisticnotetypeIdent, targetIdent))
				}
			}
			for _, elem := range linguisticnotetype.NameXSD {
				if elem == nil {
					continue
				}
				if stage.GmlStage != nil {
					if extRef, isExt := stage.GmlStage.GetExternalExport(elem); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.GmlStage.GongGetExportIdentifier(elem)
					pointers.WriteString(fmt.Sprintf("\n\t%s.NameXSD = append(%s.NameXSD, %s)", linguisticnotetypeIdent, linguisticnotetypeIdent, targetIdent))
				}
			}
			if linguisticnotetype.Note != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(linguisticnotetype.Note); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(linguisticnotetype.Note)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Note = %s", linguisticnotetypeIdent, targetIdent))
				}
			}
			for _, elem := range linguisticnotetype.Extension {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = elem.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Extension = append(%s.Extension, %s)", linguisticnotetypeIdent, linguisticnotetypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, notepropertytype := range __gong__sortStageSetInstances(stage.NotePropertyTypes, stage.NotePropertyType_stagedOrder) {
			if stage.IsExternalInstance(notepropertytype) {
				continue
			}
			notepropertytypeIdent := notepropertytype.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(notepropertytype)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(notepropertytype)
				stage.RecordKnownExport(expIdent, "NotePropertyType", notepropertytype.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &aixmfeatures.NotePropertyType{Name: %s}", expIdent, __gong__toRawStringLiteral(notepropertytype.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", notepropertytypeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.NotePropertyType{Name: %s}).Stage(stage)", notepropertytypeIdent, __gong__toRawStringLiteral(notepropertytype.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", notepropertytypeIdent, __gong__toRawStringLiteral(notepropertytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", notepropertytypeIdent, __gong__toRawStringLiteral(notepropertytype.NilReason)))
			if notepropertytype.Note != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(notepropertytype.Note); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(notepropertytype.Note)
				} else {
					targetIdent = notepropertytype.Note.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Note = %s", notepropertytypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, notetype := range __gong__sortStageSetInstances(stage.NoteTypes, stage.NoteType_stagedOrder) {
			if stage.IsExternalInstance(notetype) {
				continue
			}
			notetypeIdent := notetype.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(notetype)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(notetype)
				stage.RecordKnownExport(expIdent, "NoteType", notetype.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &aixmfeatures.NoteType{Name: %s}", expIdent, __gong__toRawStringLiteral(notetype.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", notetypeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.NoteType{Name: %s}).Stage(stage)", notetypeIdent, __gong__toRawStringLiteral(notetype.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", notetypeIdent, __gong__toRawStringLiteral(notetype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", notetypeIdent, __gong__toRawStringLiteral(notetype.Id)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", notetypeIdent, __gong__toRawStringLiteral(notetype.Description)))
			if notetype.Identifier != nil {
				if stage.GmlStage != nil {
					if extRef, isExt := stage.GmlStage.GetExternalExport(notetype.Identifier); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.GmlStage.GongGetExportIdentifier(notetype.Identifier)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", notetypeIdent, targetIdent))
				}
			}
			for _, elem := range notetype.NameXSD {
				if elem == nil {
					continue
				}
				if stage.GmlStage != nil {
					if extRef, isExt := stage.GmlStage.GetExternalExport(elem); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.GmlStage.GongGetExportIdentifier(elem)
					pointers.WriteString(fmt.Sprintf("\n\t%s.NameXSD = append(%s.NameXSD, %s)", notetypeIdent, notetypeIdent, targetIdent))
				}
			}
			if notetype.PropertyName != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(notetype.PropertyName); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(notetype.PropertyName)
					pointers.WriteString(fmt.Sprintf("\n\t%s.PropertyName = %s", notetypeIdent, targetIdent))
				}
			}
			if notetype.Purpose != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(notetype.Purpose); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(notetype.Purpose)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Purpose = %s", notetypeIdent, targetIdent))
				}
			}
			for _, elem := range notetype.TranslatedNote {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = elem.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.TranslatedNote = append(%s.TranslatedNote, %s)", notetypeIdent, notetypeIdent, targetIdent))
			}
			for _, elem := range notetype.Extension {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = elem.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Extension = append(%s.Extension, %s)", notetypeIdent, notetypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, organisationauthoritypropertytype := range __gong__sortStageSetInstances(stage.OrganisationAuthorityPropertyTypes, stage.OrganisationAuthorityPropertyType_stagedOrder) {
			if stage.IsExternalInstance(organisationauthoritypropertytype) {
				continue
			}
			organisationauthoritypropertytypeIdent := organisationauthoritypropertytype.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(organisationauthoritypropertytype)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(organisationauthoritypropertytype)
				stage.RecordKnownExport(expIdent, "OrganisationAuthorityPropertyType", organisationauthoritypropertytype.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &aixmfeatures.OrganisationAuthorityPropertyType{Name: %s}", expIdent, __gong__toRawStringLiteral(organisationauthoritypropertytype.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", organisationauthoritypropertytypeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.OrganisationAuthorityPropertyType{Name: %s}).Stage(stage)", organisationauthoritypropertytypeIdent, __gong__toRawStringLiteral(organisationauthoritypropertytype.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", organisationauthoritypropertytypeIdent, __gong__toRawStringLiteral(organisationauthoritypropertytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Owns = %t", organisationauthoritypropertytypeIdent, organisationauthoritypropertytype.Owns))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", organisationauthoritypropertytypeIdent, __gong__toRawStringLiteral(organisationauthoritypropertytype.NilReason)))
			values.WriteString(fmt.Sprintf("\n\t%s.Type_XSD = %s", organisationauthoritypropertytypeIdent, __gong__toRawStringLiteral(organisationauthoritypropertytype.Type_XSD)))
			values.WriteString(fmt.Sprintf("\n\t%s.Href = %s", organisationauthoritypropertytypeIdent, __gong__toRawStringLiteral(organisationauthoritypropertytype.Href)))
			values.WriteString(fmt.Sprintf("\n\t%s.Role = %s", organisationauthoritypropertytypeIdent, __gong__toRawStringLiteral(organisationauthoritypropertytype.Role)))
			values.WriteString(fmt.Sprintf("\n\t%s.Arcrole = %s", organisationauthoritypropertytypeIdent, __gong__toRawStringLiteral(organisationauthoritypropertytype.Arcrole)))
			values.WriteString(fmt.Sprintf("\n\t%s.Title = %s", organisationauthoritypropertytypeIdent, __gong__toRawStringLiteral(organisationauthoritypropertytype.Title)))
			values.WriteString(fmt.Sprintf("\n\t%s.Show = %s", organisationauthoritypropertytypeIdent, __gong__toRawStringLiteral(organisationauthoritypropertytype.Show)))
			values.WriteString(fmt.Sprintf("\n\t%s.Actuate = %s", organisationauthoritypropertytypeIdent, __gong__toRawStringLiteral(organisationauthoritypropertytype.Actuate)))
		}
	}
	if stage != nil {
		for _, routepropertytype := range __gong__sortStageSetInstances(stage.RoutePropertyTypes, stage.RoutePropertyType_stagedOrder) {
			if stage.IsExternalInstance(routepropertytype) {
				continue
			}
			routepropertytypeIdent := routepropertytype.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(routepropertytype)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(routepropertytype)
				stage.RecordKnownExport(expIdent, "RoutePropertyType", routepropertytype.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &aixmfeatures.RoutePropertyType{Name: %s}", expIdent, __gong__toRawStringLiteral(routepropertytype.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", routepropertytypeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.RoutePropertyType{Name: %s}).Stage(stage)", routepropertytypeIdent, __gong__toRawStringLiteral(routepropertytype.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", routepropertytypeIdent, __gong__toRawStringLiteral(routepropertytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Owns = %t", routepropertytypeIdent, routepropertytype.Owns))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", routepropertytypeIdent, __gong__toRawStringLiteral(routepropertytype.NilReason)))
			values.WriteString(fmt.Sprintf("\n\t%s.Type_XSD = %s", routepropertytypeIdent, __gong__toRawStringLiteral(routepropertytype.Type_XSD)))
			values.WriteString(fmt.Sprintf("\n\t%s.Href = %s", routepropertytypeIdent, __gong__toRawStringLiteral(routepropertytype.Href)))
			values.WriteString(fmt.Sprintf("\n\t%s.Role = %s", routepropertytypeIdent, __gong__toRawStringLiteral(routepropertytype.Role)))
			values.WriteString(fmt.Sprintf("\n\t%s.Arcrole = %s", routepropertytypeIdent, __gong__toRawStringLiteral(routepropertytype.Arcrole)))
			values.WriteString(fmt.Sprintf("\n\t%s.Title = %s", routepropertytypeIdent, __gong__toRawStringLiteral(routepropertytype.Title)))
			values.WriteString(fmt.Sprintf("\n\t%s.Show = %s", routepropertytypeIdent, __gong__toRawStringLiteral(routepropertytype.Show)))
			values.WriteString(fmt.Sprintf("\n\t%s.Actuate = %s", routepropertytypeIdent, __gong__toRawStringLiteral(routepropertytype.Actuate)))
		}
	}
	if stage != nil {
		for _, standardlevelcolumnpropertytype := range __gong__sortStageSetInstances(stage.StandardLevelColumnPropertyTypes, stage.StandardLevelColumnPropertyType_stagedOrder) {
			if stage.IsExternalInstance(standardlevelcolumnpropertytype) {
				continue
			}
			standardlevelcolumnpropertytypeIdent := standardlevelcolumnpropertytype.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(standardlevelcolumnpropertytype)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(standardlevelcolumnpropertytype)
				stage.RecordKnownExport(expIdent, "StandardLevelColumnPropertyType", standardlevelcolumnpropertytype.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &aixmfeatures.StandardLevelColumnPropertyType{Name: %s}", expIdent, __gong__toRawStringLiteral(standardlevelcolumnpropertytype.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", standardlevelcolumnpropertytypeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.StandardLevelColumnPropertyType{Name: %s}).Stage(stage)", standardlevelcolumnpropertytypeIdent, __gong__toRawStringLiteral(standardlevelcolumnpropertytype.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", standardlevelcolumnpropertytypeIdent, __gong__toRawStringLiteral(standardlevelcolumnpropertytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Owns = %t", standardlevelcolumnpropertytypeIdent, standardlevelcolumnpropertytype.Owns))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", standardlevelcolumnpropertytypeIdent, __gong__toRawStringLiteral(standardlevelcolumnpropertytype.NilReason)))
			values.WriteString(fmt.Sprintf("\n\t%s.Type_XSD = %s", standardlevelcolumnpropertytypeIdent, __gong__toRawStringLiteral(standardlevelcolumnpropertytype.Type_XSD)))
			values.WriteString(fmt.Sprintf("\n\t%s.Href = %s", standardlevelcolumnpropertytypeIdent, __gong__toRawStringLiteral(standardlevelcolumnpropertytype.Href)))
			values.WriteString(fmt.Sprintf("\n\t%s.Role = %s", standardlevelcolumnpropertytypeIdent, __gong__toRawStringLiteral(standardlevelcolumnpropertytype.Role)))
			values.WriteString(fmt.Sprintf("\n\t%s.Arcrole = %s", standardlevelcolumnpropertytypeIdent, __gong__toRawStringLiteral(standardlevelcolumnpropertytype.Arcrole)))
			values.WriteString(fmt.Sprintf("\n\t%s.Title = %s", standardlevelcolumnpropertytypeIdent, __gong__toRawStringLiteral(standardlevelcolumnpropertytype.Title)))
			values.WriteString(fmt.Sprintf("\n\t%s.Show = %s", standardlevelcolumnpropertytypeIdent, __gong__toRawStringLiteral(standardlevelcolumnpropertytype.Show)))
			values.WriteString(fmt.Sprintf("\n\t%s.Actuate = %s", standardlevelcolumnpropertytypeIdent, __gong__toRawStringLiteral(standardlevelcolumnpropertytype.Actuate)))
		}
	}
	if stage != nil {
		for _, surfacepropertytype := range __gong__sortStageSetInstances(stage.SurfacePropertyTypes, stage.SurfacePropertyType_stagedOrder) {
			if stage.IsExternalInstance(surfacepropertytype) {
				continue
			}
			surfacepropertytypeIdent := surfacepropertytype.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(surfacepropertytype)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(surfacepropertytype)
				stage.RecordKnownExport(expIdent, "SurfacePropertyType", surfacepropertytype.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &aixmfeatures.SurfacePropertyType{Name: %s}", expIdent, __gong__toRawStringLiteral(surfacepropertytype.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", surfacepropertytypeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.SurfacePropertyType{Name: %s}).Stage(stage)", surfacepropertytypeIdent, __gong__toRawStringLiteral(surfacepropertytype.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", surfacepropertytypeIdent, __gong__toRawStringLiteral(surfacepropertytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", surfacepropertytypeIdent, __gong__toRawStringLiteral(surfacepropertytype.NilReason)))
			if surfacepropertytype.Surface != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(surfacepropertytype.Surface); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(surfacepropertytype.Surface)
				} else {
					targetIdent = surfacepropertytype.Surface.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Surface = %s", surfacepropertytypeIdent, targetIdent))
			}
			if surfacepropertytype.ElevatedSurface != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(surfacepropertytype.ElevatedSurface); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(surfacepropertytype.ElevatedSurface)
				} else {
					targetIdent = surfacepropertytype.ElevatedSurface.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.ElevatedSurface = %s", surfacepropertytypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, surfacetype := range __gong__sortStageSetInstances(stage.SurfaceTypes, stage.SurfaceType_stagedOrder) {
			if stage.IsExternalInstance(surfacetype) {
				continue
			}
			surfacetypeIdent := surfacetype.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(surfacetype)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(surfacetype)
				stage.RecordKnownExport(expIdent, "SurfaceType", surfacetype.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &aixmfeatures.SurfaceType{Name: %s}", expIdent, __gong__toRawStringLiteral(surfacetype.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", surfacetypeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.SurfaceType{Name: %s}).Stage(stage)", surfacetypeIdent, __gong__toRawStringLiteral(surfacetype.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", surfacetypeIdent, __gong__toRawStringLiteral(surfacetype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", surfacetypeIdent, __gong__toRawStringLiteral(surfacetype.Id)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", surfacetypeIdent, __gong__toRawStringLiteral(surfacetype.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.SrsName = %s", surfacetypeIdent, __gong__toRawStringLiteral(surfacetype.SrsName)))
			if surfacetype.Identifier != nil {
				if stage.GmlStage != nil {
					if extRef, isExt := stage.GmlStage.GetExternalExport(surfacetype.Identifier); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.GmlStage.GongGetExportIdentifier(surfacetype.Identifier)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", surfacetypeIdent, targetIdent))
				}
			}
			for _, elem := range surfacetype.NameXSD {
				if elem == nil {
					continue
				}
				if stage.GmlStage != nil {
					if extRef, isExt := stage.GmlStage.GetExternalExport(elem); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.GmlStage.GongGetExportIdentifier(elem)
					pointers.WriteString(fmt.Sprintf("\n\t%s.NameXSD = append(%s.NameXSD, %s)", surfacetypeIdent, surfacetypeIdent, targetIdent))
				}
			}
			if surfacetype.Patches != nil {
				if stage.GmlStage != nil {
					if extRef, isExt := stage.GmlStage.GetExternalExport(surfacetype.Patches); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.GmlStage.GongGetExportIdentifier(surfacetype.Patches)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Patches = %s", surfacetypeIdent, targetIdent))
				}
			}
			if surfacetype.HorizontalAccuracy != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(surfacetype.HorizontalAccuracy); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(surfacetype.HorizontalAccuracy)
					pointers.WriteString(fmt.Sprintf("\n\t%s.HorizontalAccuracy = %s", surfacetypeIdent, targetIdent))
				}
			}
			for _, elem := range surfacetype.Annotation {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = elem.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Annotation = append(%s.Annotation, %s)", surfacetypeIdent, surfacetypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, timesheetpropertytype := range __gong__sortStageSetInstances(stage.TimesheetPropertyTypes, stage.TimesheetPropertyType_stagedOrder) {
			if stage.IsExternalInstance(timesheetpropertytype) {
				continue
			}
			timesheetpropertytypeIdent := timesheetpropertytype.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(timesheetpropertytype)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(timesheetpropertytype)
				stage.RecordKnownExport(expIdent, "TimesheetPropertyType", timesheetpropertytype.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &aixmfeatures.TimesheetPropertyType{Name: %s}", expIdent, __gong__toRawStringLiteral(timesheetpropertytype.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", timesheetpropertytypeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.TimesheetPropertyType{Name: %s}).Stage(stage)", timesheetpropertytypeIdent, __gong__toRawStringLiteral(timesheetpropertytype.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", timesheetpropertytypeIdent, __gong__toRawStringLiteral(timesheetpropertytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", timesheetpropertytypeIdent, __gong__toRawStringLiteral(timesheetpropertytype.NilReason)))
			if timesheetpropertytype.Timesheet != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(timesheetpropertytype.Timesheet); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(timesheetpropertytype.Timesheet)
				} else {
					targetIdent = timesheetpropertytype.Timesheet.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Timesheet = %s", timesheetpropertytypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, timesheettype := range __gong__sortStageSetInstances(stage.TimesheetTypes, stage.TimesheetType_stagedOrder) {
			if stage.IsExternalInstance(timesheettype) {
				continue
			}
			timesheettypeIdent := timesheettype.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(timesheettype)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(timesheettype)
				stage.RecordKnownExport(expIdent, "TimesheetType", timesheettype.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &aixmfeatures.TimesheetType{Name: %s}", expIdent, __gong__toRawStringLiteral(timesheettype.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", timesheettypeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.TimesheetType{Name: %s}).Stage(stage)", timesheettypeIdent, __gong__toRawStringLiteral(timesheettype.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", timesheettypeIdent, __gong__toRawStringLiteral(timesheettype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", timesheettypeIdent, __gong__toRawStringLiteral(timesheettype.Id)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", timesheettypeIdent, __gong__toRawStringLiteral(timesheettype.Description)))
			if timesheettype.Identifier != nil {
				if stage.GmlStage != nil {
					if extRef, isExt := stage.GmlStage.GetExternalExport(timesheettype.Identifier); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.GmlStage.GongGetExportIdentifier(timesheettype.Identifier)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", timesheettypeIdent, targetIdent))
				}
			}
			for _, elem := range timesheettype.NameXSD {
				if elem == nil {
					continue
				}
				if stage.GmlStage != nil {
					if extRef, isExt := stage.GmlStage.GetExternalExport(elem); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.GmlStage.GongGetExportIdentifier(elem)
					pointers.WriteString(fmt.Sprintf("\n\t%s.NameXSD = append(%s.NameXSD, %s)", timesheettypeIdent, timesheettypeIdent, targetIdent))
				}
			}
			if timesheettype.TimeReference != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(timesheettype.TimeReference); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(timesheettype.TimeReference)
					pointers.WriteString(fmt.Sprintf("\n\t%s.TimeReference = %s", timesheettypeIdent, targetIdent))
				}
			}
			if timesheettype.StartDate != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(timesheettype.StartDate); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(timesheettype.StartDate)
					pointers.WriteString(fmt.Sprintf("\n\t%s.StartDate = %s", timesheettypeIdent, targetIdent))
				}
			}
			if timesheettype.EndDate != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(timesheettype.EndDate); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(timesheettype.EndDate)
					pointers.WriteString(fmt.Sprintf("\n\t%s.EndDate = %s", timesheettypeIdent, targetIdent))
				}
			}
			if timesheettype.Day != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(timesheettype.Day); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(timesheettype.Day)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Day = %s", timesheettypeIdent, targetIdent))
				}
			}
			if timesheettype.DayTil != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(timesheettype.DayTil); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(timesheettype.DayTil)
					pointers.WriteString(fmt.Sprintf("\n\t%s.DayTil = %s", timesheettypeIdent, targetIdent))
				}
			}
			if timesheettype.StartTime != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(timesheettype.StartTime); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(timesheettype.StartTime)
					pointers.WriteString(fmt.Sprintf("\n\t%s.StartTime = %s", timesheettypeIdent, targetIdent))
				}
			}
			if timesheettype.StartEvent != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(timesheettype.StartEvent); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(timesheettype.StartEvent)
					pointers.WriteString(fmt.Sprintf("\n\t%s.StartEvent = %s", timesheettypeIdent, targetIdent))
				}
			}
			if timesheettype.StartTimeRelativeEvent != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(timesheettype.StartTimeRelativeEvent); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(timesheettype.StartTimeRelativeEvent)
					pointers.WriteString(fmt.Sprintf("\n\t%s.StartTimeRelativeEvent = %s", timesheettypeIdent, targetIdent))
				}
			}
			if timesheettype.StartEventInterpretation != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(timesheettype.StartEventInterpretation); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(timesheettype.StartEventInterpretation)
					pointers.WriteString(fmt.Sprintf("\n\t%s.StartEventInterpretation = %s", timesheettypeIdent, targetIdent))
				}
			}
			if timesheettype.EndTime != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(timesheettype.EndTime); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(timesheettype.EndTime)
					pointers.WriteString(fmt.Sprintf("\n\t%s.EndTime = %s", timesheettypeIdent, targetIdent))
				}
			}
			if timesheettype.EndEvent != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(timesheettype.EndEvent); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(timesheettype.EndEvent)
					pointers.WriteString(fmt.Sprintf("\n\t%s.EndEvent = %s", timesheettypeIdent, targetIdent))
				}
			}
			if timesheettype.EndTimeRelativeEvent != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(timesheettype.EndTimeRelativeEvent); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(timesheettype.EndTimeRelativeEvent)
					pointers.WriteString(fmt.Sprintf("\n\t%s.EndTimeRelativeEvent = %s", timesheettypeIdent, targetIdent))
				}
			}
			if timesheettype.EndEventInterpretation != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(timesheettype.EndEventInterpretation); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(timesheettype.EndEventInterpretation)
					pointers.WriteString(fmt.Sprintf("\n\t%s.EndEventInterpretation = %s", timesheettypeIdent, targetIdent))
				}
			}
			if timesheettype.DaylightSavingAdjust != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(timesheettype.DaylightSavingAdjust); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(timesheettype.DaylightSavingAdjust)
					pointers.WriteString(fmt.Sprintf("\n\t%s.DaylightSavingAdjust = %s", timesheettypeIdent, targetIdent))
				}
			}
			if timesheettype.Excluded != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(timesheettype.Excluded); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(timesheettype.Excluded)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Excluded = %s", timesheettypeIdent, targetIdent))
				}
			}
			for _, elem := range timesheettype.Annotation {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = elem.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Annotation = append(%s.Annotation, %s)", timesheettypeIdent, timesheettypeIdent, targetIdent))
			}
			for _, elem := range timesheettype.Extension {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = elem.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Extension = append(%s.Extension, %s)", timesheettypeIdent, timesheettypeIdent, targetIdent))
			}
		}
	}
	validLocalStructs := map[string]bool{"A_extension": true, "A_extension_1": true, "A_extension_10": true, "A_extension_11": true, "A_extension_12": true, "A_extension_13": true, "A_extension_14": true, "A_extension_2": true, "A_extension_3": true, "A_extension_4": true, "A_extension_5": true, "A_extension_6": true, "A_extension_7": true, "A_extension_8": true, "A_extension_9": true, "AbstractPropertiesWithScheduleType": true, "AircraftCharacteristicPropertyType": true, "AircraftCharacteristicType": true, "AirspaceActivationPropertyType": true, "AirspaceActivationType": true, "AirspaceGeometryComponentPropertyType": true, "AirspaceGeometryComponentType": true, "AirspaceLayerClassPropertyType": true, "AirspaceLayerClassType": true, "AirspaceLayerPropertyType": true, "AirspaceLayerType": true, "AirspacePropertyType": true, "AirspaceTimeSlicePropertyType": true, "AirspaceTimeSliceType": true, "AirspaceType": true, "AirspaceVolumeDependencyPropertyType": true, "AirspaceVolumeDependencyType": true, "AirspaceVolumePropertyType": true, "AirspaceVolumeType": true, "AuthorityForAirspaceTimeSlicePropertyType": true, "AuthorityForAirspaceTimeSliceType": true, "AuthorityForAirspaceType": true, "CurvePropertyType": true, "CurveType": true, "ElevatedCurveType": true, "ElevatedSurfaceType": true, "GeoBorderTimeSlicePropertyType": true, "GeoBorderTimeSliceType": true, "GeoBorderType": true, "LinguisticNotePropertyType": true, "LinguisticNoteType": true, "NotePropertyType": true, "NoteType": true, "OrganisationAuthorityPropertyType": true, "RoutePropertyType": true, "StandardLevelColumnPropertyType": true, "SurfacePropertyType": true, "SurfaceType": true, "TimesheetPropertyType": true, "TimesheetType": true}
	if stage != nil {
		var tombstones []gong_runtime.KnownExportInfo
		for _, ke := range stage.GetKnownExportsMap() {
			if !activeExportIdents[ke.ExportIdent] && validLocalStructs[ke.StructName] && stage.ShouldEmitTombstone(ke.ExportIdent) {
				tombstones = append(tombstones, ke)
			}
		}
		sort.Slice(tombstones, func(i, j int) bool {
			if tombstones[i].StructName != tombstones[j].StructName {
				return tombstones[i].StructName < tombstones[j].StructName
			}
			if tombstones[i].Order != tombstones[j].Order {
				return tombstones[i].Order < tombstones[j].Order
			}
			return tombstones[i].ExportIdent < tombstones[j].ExportIdent
		})
		for _, ke := range tombstones {
			exportedVars.WriteString(fmt.Sprintf("\n// Deprecated: unstaged\nvar %s *aixmfeatures.%s = nil", ke.ExportIdent, ke.StructName))
		}
	}
	if hasExportedStaged {
		epilogue.WriteString("\n\n\tstage.ResetMapStrings()")
	}
	var extImportsBlock strings.Builder
	if len(extDataImports) > 0 {
		var impPaths []string
		for p := range extDataImports {
			impPaths = append(impPaths, p)
		}
		sort.Strings(impPaths)
		for _, p := range impPaths {
			a := extDataImports[p]
			if a != "" {
				extImportsBlock.WriteString(fmt.Sprintf("\n\t%s %q", a, p))
			} else {
				extImportsBlock.WriteString(fmt.Sprintf("\n\t%q", p))
			}
		}
	}
	exportedVarsSection := ""
	if exportedVars.Len() > 0 {
		exportedVarsSection = "\n" + exportedVars.String()
	}

	var goModuleVersion string
	if buildInfo, ok := debug.ReadBuildInfo(); ok {
		goModuleVersion = buildInfo.Main.Version
	}

	var metaImports strings.Builder
	var metaDummies strings.Builder
	if len(stage.MetaPackageImports) > 0 {
		for _, imp := range stage.MetaPackageImports {
			metaImports.WriteString(fmt.Sprintf("\n\t%s %s", imp.Alias, imp.Path))
			metaDummies.WriteString(fmt.Sprintf("\nvar _ %s.Stage", imp.Alias))
		}
	} else if stage.MetaPackageImportAlias != "" {
		metaImports.WriteString(fmt.Sprintf("\n\t%s %s", stage.MetaPackageImportAlias, stage.MetaPackageImportPath))
		metaDummies.WriteString(fmt.Sprintf("\nvar _ %s.Stage", stage.MetaPackageImportAlias))
	}

	res = fmt.Sprintf(`// file generated by gong
// go module version: %s
package %s

import (
	"slices"
	"time"

	"github.com/fullstack-lang/gong/app/xsd/tests/aixm/airspace/go/models/aixmfeatures"
	"github.com/fullstack-lang/gong/app/xsd/tests/aixm/airspace/go/models/aixmdatatypes"
	"github.com/fullstack-lang/gong/app/xsd/tests/aixm/airspace/go/models/aixmabstractgmlobjecttypes"
	"github.com/fullstack-lang/gong/app/xsd/tests/aixm/airspace/go/models/gml"
	"github.com/fullstack-lang/gong/app/xsd/tests/aixm/airspace/go/models/xlink"%s%s
)

var (
	_ time.Time
	_ = slices.Index[[]int, int]

	_ *aixmfeatures.Stage
	_ *aixmdatatypes.Stage
	_ *aixmabstractgmlobjecttypes.Stage
	_ *gml.Stage
	_ *xlink.Stage
)%s%s

// StageAixmfeatures stages objects into stage
func StageAixmfeatures(stage *aixmfeatures.Stage) {

	// ------------------------------------------------------------------------
	// Phase 1: Declarations (in topological order: leaves first)
	// ------------------------------------------------------------------------%s

	// ------------------------------------------------------------------------
	// Phase 2: Value Initializations
	// ------------------------------------------------------------------------%s

	// ------------------------------------------------------------------------
	// Phase 3: Pointer Setups (Intra-stage and Cross-stage pointers)
	// ------------------------------------------------------------------------%s%s
}
`, goModuleVersion, packageName, extImportsBlock.String(), metaImports.String(), metaDummies.String(), exportedVarsSection, declarations.String(), values.String(), pointers.String(), epilogue.String())

	return res, extDataImportDirs, nil
}

// insertion point for marshall field methods
func (a_extension *A_extension) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := a_extension.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", a_extension.Name)
	case "Owns":
		res = __gong__marshallBool(ident, "Owns", a_extension.Owns)

	default:
		log.Panicf("Unknown field %s for Gongstruct A_extension", fieldName)
	}
	return
}

func (a_extension_1 *A_extension_1) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := a_extension_1.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", a_extension_1.Name)
	case "Owns":
		res = __gong__marshallBool(ident, "Owns", a_extension_1.Owns)

	default:
		log.Panicf("Unknown field %s for Gongstruct A_extension_1", fieldName)
	}
	return
}

func (a_extension_10 *A_extension_10) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := a_extension_10.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", a_extension_10.Name)
	case "Owns":
		res = __gong__marshallBool(ident, "Owns", a_extension_10.Owns)

	default:
		log.Panicf("Unknown field %s for Gongstruct A_extension_10", fieldName)
	}
	return
}

func (a_extension_11 *A_extension_11) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := a_extension_11.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", a_extension_11.Name)
	case "Owns":
		res = __gong__marshallBool(ident, "Owns", a_extension_11.Owns)

	default:
		log.Panicf("Unknown field %s for Gongstruct A_extension_11", fieldName)
	}
	return
}

func (a_extension_12 *A_extension_12) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := a_extension_12.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", a_extension_12.Name)
	case "Owns":
		res = __gong__marshallBool(ident, "Owns", a_extension_12.Owns)

	default:
		log.Panicf("Unknown field %s for Gongstruct A_extension_12", fieldName)
	}
	return
}

func (a_extension_13 *A_extension_13) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := a_extension_13.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", a_extension_13.Name)
	case "Owns":
		res = __gong__marshallBool(ident, "Owns", a_extension_13.Owns)

	default:
		log.Panicf("Unknown field %s for Gongstruct A_extension_13", fieldName)
	}
	return
}

func (a_extension_14 *A_extension_14) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := a_extension_14.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", a_extension_14.Name)
	case "Owns":
		res = __gong__marshallBool(ident, "Owns", a_extension_14.Owns)

	default:
		log.Panicf("Unknown field %s for Gongstruct A_extension_14", fieldName)
	}
	return
}

func (a_extension_2 *A_extension_2) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := a_extension_2.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", a_extension_2.Name)
	case "Owns":
		res = __gong__marshallBool(ident, "Owns", a_extension_2.Owns)

	default:
		log.Panicf("Unknown field %s for Gongstruct A_extension_2", fieldName)
	}
	return
}

func (a_extension_3 *A_extension_3) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := a_extension_3.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", a_extension_3.Name)
	case "Owns":
		res = __gong__marshallBool(ident, "Owns", a_extension_3.Owns)

	default:
		log.Panicf("Unknown field %s for Gongstruct A_extension_3", fieldName)
	}
	return
}

func (a_extension_4 *A_extension_4) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := a_extension_4.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", a_extension_4.Name)
	case "Owns":
		res = __gong__marshallBool(ident, "Owns", a_extension_4.Owns)

	default:
		log.Panicf("Unknown field %s for Gongstruct A_extension_4", fieldName)
	}
	return
}

func (a_extension_5 *A_extension_5) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := a_extension_5.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", a_extension_5.Name)
	case "Owns":
		res = __gong__marshallBool(ident, "Owns", a_extension_5.Owns)

	default:
		log.Panicf("Unknown field %s for Gongstruct A_extension_5", fieldName)
	}
	return
}

func (a_extension_6 *A_extension_6) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := a_extension_6.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", a_extension_6.Name)
	case "Owns":
		res = __gong__marshallBool(ident, "Owns", a_extension_6.Owns)

	default:
		log.Panicf("Unknown field %s for Gongstruct A_extension_6", fieldName)
	}
	return
}

func (a_extension_7 *A_extension_7) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := a_extension_7.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", a_extension_7.Name)
	case "Owns":
		res = __gong__marshallBool(ident, "Owns", a_extension_7.Owns)

	default:
		log.Panicf("Unknown field %s for Gongstruct A_extension_7", fieldName)
	}
	return
}

func (a_extension_8 *A_extension_8) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := a_extension_8.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", a_extension_8.Name)
	case "Owns":
		res = __gong__marshallBool(ident, "Owns", a_extension_8.Owns)

	default:
		log.Panicf("Unknown field %s for Gongstruct A_extension_8", fieldName)
	}
	return
}

func (a_extension_9 *A_extension_9) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := a_extension_9.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", a_extension_9.Name)
	case "Owns":
		res = __gong__marshallBool(ident, "Owns", a_extension_9.Owns)

	default:
		log.Panicf("Unknown field %s for Gongstruct A_extension_9", fieldName)
	}
	return
}

func (abstractpropertieswithscheduletype *AbstractPropertiesWithScheduleType) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := abstractpropertieswithscheduletype.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", abstractpropertieswithscheduletype.Name)
	case "Id":
		res = __gong__marshallString(ident, "Id", abstractpropertieswithscheduletype.Id)
	case "Description":
		res = __gong__marshallString(ident, "Description", abstractpropertieswithscheduletype.Description)

	default:
		log.Panicf("Unknown field %s for Gongstruct AbstractPropertiesWithScheduleType", fieldName)
	}
	return
}

func (aircraftcharacteristicpropertytype *AircraftCharacteristicPropertyType) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := aircraftcharacteristicpropertytype.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", aircraftcharacteristicpropertytype.Name)
	case "NilReason":
		res = __gong__marshallString(ident, "NilReason", aircraftcharacteristicpropertytype.NilReason)

	case "AircraftCharacteristic":
		if aircraftcharacteristicpropertytype.AircraftCharacteristic != nil {
			res = __gong__marshallPointer(ident, "AircraftCharacteristic", aircraftcharacteristicpropertytype.AircraftCharacteristic.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "AircraftCharacteristic", "nil")
		}
	default:
		log.Panicf("Unknown field %s for Gongstruct AircraftCharacteristicPropertyType", fieldName)
	}
	return
}

func (aircraftcharacteristictype *AircraftCharacteristicType) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := aircraftcharacteristictype.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", aircraftcharacteristictype.Name)
	case "Id":
		res = __gong__marshallString(ident, "Id", aircraftcharacteristictype.Id)
	case "Description":
		res = __gong__marshallString(ident, "Description", aircraftcharacteristictype.Description)

	case "Annotation":
		var sb strings.Builder
		for _, _notepropertytype := range aircraftcharacteristictype.Annotation {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Annotation", _notepropertytype.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "Extension":
		var sb strings.Builder
		for _, _a_extension_12 := range aircraftcharacteristictype.Extension {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Extension", _a_extension_12.GongGetIdentifier(stage)))
		}
		res = sb.String()
	default:
		log.Panicf("Unknown field %s for Gongstruct AircraftCharacteristicType", fieldName)
	}
	return
}

func (airspaceactivationpropertytype *AirspaceActivationPropertyType) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := airspaceactivationpropertytype.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", airspaceactivationpropertytype.Name)
	case "NilReason":
		res = __gong__marshallString(ident, "NilReason", airspaceactivationpropertytype.NilReason)

	case "AirspaceActivation":
		if airspaceactivationpropertytype.AirspaceActivation != nil {
			res = __gong__marshallPointer(ident, "AirspaceActivation", airspaceactivationpropertytype.AirspaceActivation.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "AirspaceActivation", "nil")
		}
	default:
		log.Panicf("Unknown field %s for Gongstruct AirspaceActivationPropertyType", fieldName)
	}
	return
}

func (airspaceactivationtype *AirspaceActivationType) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := airspaceactivationtype.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", airspaceactivationtype.Name)
	case "Id":
		res = __gong__marshallString(ident, "Id", airspaceactivationtype.Id)
	case "Description":
		res = __gong__marshallString(ident, "Description", airspaceactivationtype.Description)

	case "TimeInterval":
		var sb strings.Builder
		for _, _timesheetpropertytype := range airspaceactivationtype.TimeInterval {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "TimeInterval", _timesheetpropertytype.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "Annotation":
		var sb strings.Builder
		for _, _notepropertytype := range airspaceactivationtype.Annotation {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Annotation", _notepropertytype.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "SpecialDateAuthority":
		var sb strings.Builder
		for _, _organisationauthoritypropertytype := range airspaceactivationtype.SpecialDateAuthority {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "SpecialDateAuthority", _organisationauthoritypropertytype.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "Levels":
		var sb strings.Builder
		for _, _airspacelayerpropertytype := range airspaceactivationtype.Levels {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Levels", _airspacelayerpropertytype.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "User":
		var sb strings.Builder
		for _, _organisationauthoritypropertytype := range airspaceactivationtype.User {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "User", _organisationauthoritypropertytype.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "Aircraft":
		var sb strings.Builder
		for _, _aircraftcharacteristicpropertytype := range airspaceactivationtype.Aircraft {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Aircraft", _aircraftcharacteristicpropertytype.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "Extension":
		var sb strings.Builder
		for _, _a_extension_1 := range airspaceactivationtype.Extension {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Extension", _a_extension_1.GongGetIdentifier(stage)))
		}
		res = sb.String()
	default:
		log.Panicf("Unknown field %s for Gongstruct AirspaceActivationType", fieldName)
	}
	return
}

func (airspacegeometrycomponentpropertytype *AirspaceGeometryComponentPropertyType) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := airspacegeometrycomponentpropertytype.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", airspacegeometrycomponentpropertytype.Name)
	case "NilReason":
		res = __gong__marshallString(ident, "NilReason", airspacegeometrycomponentpropertytype.NilReason)

	case "AirspaceGeometryComponent":
		if airspacegeometrycomponentpropertytype.AirspaceGeometryComponent != nil {
			res = __gong__marshallPointer(ident, "AirspaceGeometryComponent", airspacegeometrycomponentpropertytype.AirspaceGeometryComponent.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "AirspaceGeometryComponent", "nil")
		}
	default:
		log.Panicf("Unknown field %s for Gongstruct AirspaceGeometryComponentPropertyType", fieldName)
	}
	return
}

func (airspacegeometrycomponenttype *AirspaceGeometryComponentType) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := airspacegeometrycomponenttype.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", airspacegeometrycomponenttype.Name)
	case "Id":
		res = __gong__marshallString(ident, "Id", airspacegeometrycomponenttype.Id)
	case "Description":
		res = __gong__marshallString(ident, "Description", airspacegeometrycomponenttype.Description)

	case "Annotation":
		var sb strings.Builder
		for _, _notepropertytype := range airspacegeometrycomponenttype.Annotation {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Annotation", _notepropertytype.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "TheAirspaceVolume":
		if airspacegeometrycomponenttype.TheAirspaceVolume != nil {
			res = __gong__marshallPointer(ident, "TheAirspaceVolume", airspacegeometrycomponenttype.TheAirspaceVolume.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "TheAirspaceVolume", "nil")
		}
	case "Extension":
		var sb strings.Builder
		for _, _a_extension_2 := range airspacegeometrycomponenttype.Extension {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Extension", _a_extension_2.GongGetIdentifier(stage)))
		}
		res = sb.String()
	default:
		log.Panicf("Unknown field %s for Gongstruct AirspaceGeometryComponentType", fieldName)
	}
	return
}

func (airspacelayerclasspropertytype *AirspaceLayerClassPropertyType) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := airspacelayerclasspropertytype.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", airspacelayerclasspropertytype.Name)
	case "NilReason":
		res = __gong__marshallString(ident, "NilReason", airspacelayerclasspropertytype.NilReason)

	case "AirspaceLayerClass":
		if airspacelayerclasspropertytype.AirspaceLayerClass != nil {
			res = __gong__marshallPointer(ident, "AirspaceLayerClass", airspacelayerclasspropertytype.AirspaceLayerClass.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "AirspaceLayerClass", "nil")
		}
	default:
		log.Panicf("Unknown field %s for Gongstruct AirspaceLayerClassPropertyType", fieldName)
	}
	return
}

func (airspacelayerclasstype *AirspaceLayerClassType) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := airspacelayerclasstype.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", airspacelayerclasstype.Name)
	case "Id":
		res = __gong__marshallString(ident, "Id", airspacelayerclasstype.Id)
	case "Description":
		res = __gong__marshallString(ident, "Description", airspacelayerclasstype.Description)

	case "TimeInterval":
		var sb strings.Builder
		for _, _timesheetpropertytype := range airspacelayerclasstype.TimeInterval {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "TimeInterval", _timesheetpropertytype.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "Annotation":
		var sb strings.Builder
		for _, _notepropertytype := range airspacelayerclasstype.Annotation {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Annotation", _notepropertytype.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "SpecialDateAuthority":
		var sb strings.Builder
		for _, _organisationauthoritypropertytype := range airspacelayerclasstype.SpecialDateAuthority {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "SpecialDateAuthority", _organisationauthoritypropertytype.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "AssociatedLevels":
		var sb strings.Builder
		for _, _airspacelayerpropertytype := range airspacelayerclasstype.AssociatedLevels {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "AssociatedLevels", _airspacelayerpropertytype.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "Extension":
		var sb strings.Builder
		for _, _a_extension_3 := range airspacelayerclasstype.Extension {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Extension", _a_extension_3.GongGetIdentifier(stage)))
		}
		res = sb.String()
	default:
		log.Panicf("Unknown field %s for Gongstruct AirspaceLayerClassType", fieldName)
	}
	return
}

func (airspacelayerpropertytype *AirspaceLayerPropertyType) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := airspacelayerpropertytype.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", airspacelayerpropertytype.Name)
	case "NilReason":
		res = __gong__marshallString(ident, "NilReason", airspacelayerpropertytype.NilReason)

	case "AirspaceLayer":
		if airspacelayerpropertytype.AirspaceLayer != nil {
			res = __gong__marshallPointer(ident, "AirspaceLayer", airspacelayerpropertytype.AirspaceLayer.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "AirspaceLayer", "nil")
		}
	default:
		log.Panicf("Unknown field %s for Gongstruct AirspaceLayerPropertyType", fieldName)
	}
	return
}

func (airspacelayertype *AirspaceLayerType) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := airspacelayertype.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", airspacelayertype.Name)
	case "Id":
		res = __gong__marshallString(ident, "Id", airspacelayertype.Id)
	case "Description":
		res = __gong__marshallString(ident, "Description", airspacelayertype.Description)

	case "DiscreteLevelSeries":
		if airspacelayertype.DiscreteLevelSeries != nil {
			res = __gong__marshallPointer(ident, "DiscreteLevelSeries", airspacelayertype.DiscreteLevelSeries.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "DiscreteLevelSeries", "nil")
		}
	case "Annotation":
		var sb strings.Builder
		for _, _notepropertytype := range airspacelayertype.Annotation {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Annotation", _notepropertytype.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "Extension":
		var sb strings.Builder
		for _, _a_extension_13 := range airspacelayertype.Extension {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Extension", _a_extension_13.GongGetIdentifier(stage)))
		}
		res = sb.String()
	default:
		log.Panicf("Unknown field %s for Gongstruct AirspaceLayerType", fieldName)
	}
	return
}

func (airspacepropertytype *AirspacePropertyType) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := airspacepropertytype.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", airspacepropertytype.Name)
	case "Owns":
		res = __gong__marshallBool(ident, "Owns", airspacepropertytype.Owns)
	case "NilReason":
		res = __gong__marshallString(ident, "NilReason", airspacepropertytype.NilReason)
	case "Type_XSD":
		res = __gong__marshallString(ident, "Type_XSD", airspacepropertytype.Type_XSD)
	case "Href":
		res = __gong__marshallString(ident, "Href", airspacepropertytype.Href)
	case "Role":
		res = __gong__marshallString(ident, "Role", airspacepropertytype.Role)
	case "Arcrole":
		res = __gong__marshallString(ident, "Arcrole", airspacepropertytype.Arcrole)
	case "Title":
		res = __gong__marshallString(ident, "Title", airspacepropertytype.Title)
	case "Show":
		res = __gong__marshallString(ident, "Show", airspacepropertytype.Show)
	case "Actuate":
		res = __gong__marshallString(ident, "Actuate", airspacepropertytype.Actuate)

	default:
		log.Panicf("Unknown field %s for Gongstruct AirspacePropertyType", fieldName)
	}
	return
}

func (airspacetimeslicepropertytype *AirspaceTimeSlicePropertyType) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := airspacetimeslicepropertytype.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", airspacetimeslicepropertytype.Name)
	case "Owns":
		res = __gong__marshallBool(ident, "Owns", airspacetimeslicepropertytype.Owns)

	case "AirspaceTimeSlice":
		if airspacetimeslicepropertytype.AirspaceTimeSlice != nil {
			res = __gong__marshallPointer(ident, "AirspaceTimeSlice", airspacetimeslicepropertytype.AirspaceTimeSlice.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "AirspaceTimeSlice", "nil")
		}
	default:
		log.Panicf("Unknown field %s for Gongstruct AirspaceTimeSlicePropertyType", fieldName)
	}
	return
}

func (airspacetimeslicetype *AirspaceTimeSliceType) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := airspacetimeslicetype.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", airspacetimeslicetype.Name)
	case "Id":
		res = __gong__marshallString(ident, "Id", airspacetimeslicetype.Id)
	case "Description":
		res = __gong__marshallString(ident, "Description", airspacetimeslicetype.Description)
	case "Interpretation":
		res = __gong__marshallString(ident, "Interpretation", airspacetimeslicetype.Interpretation)
	case "SequenceNumber":
		res = __gong__marshallInt(ident, "SequenceNumber", airspacetimeslicetype.SequenceNumber)
	case "CorrectionNumber":
		res = __gong__marshallInt(ident, "CorrectionNumber", airspacetimeslicetype.CorrectionNumber)

	case "Class":
		var sb strings.Builder
		for _, _airspacelayerclasspropertytype := range airspacetimeslicetype.Class {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Class", _airspacelayerclasspropertytype.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "ProtectedRoute":
		if airspacetimeslicetype.ProtectedRoute != nil {
			res = __gong__marshallPointer(ident, "ProtectedRoute", airspacetimeslicetype.ProtectedRoute.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "ProtectedRoute", "nil")
		}
	case "GeometryComponent":
		var sb strings.Builder
		for _, _airspacegeometrycomponentpropertytype := range airspacetimeslicetype.GeometryComponent {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "GeometryComponent", _airspacegeometrycomponentpropertytype.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "Activation":
		var sb strings.Builder
		for _, _airspaceactivationpropertytype := range airspacetimeslicetype.Activation {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Activation", _airspaceactivationpropertytype.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "Annotation":
		var sb strings.Builder
		for _, _notepropertytype := range airspacetimeslicetype.Annotation {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Annotation", _notepropertytype.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "Extension":
		var sb strings.Builder
		for _, _a_extension := range airspacetimeslicetype.Extension {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Extension", _a_extension.GongGetIdentifier(stage)))
		}
		res = sb.String()
	default:
		log.Panicf("Unknown field %s for Gongstruct AirspaceTimeSliceType", fieldName)
	}
	return
}

func (airspacetype *AirspaceType) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := airspacetype.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", airspacetype.Name)
	case "Id":
		res = __gong__marshallString(ident, "Id", airspacetype.Id)
	case "Description":
		res = __gong__marshallString(ident, "Description", airspacetype.Description)

	case "TimeSlice":
		var sb strings.Builder
		for _, _airspacetimeslicepropertytype := range airspacetype.TimeSlice {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "TimeSlice", _airspacetimeslicepropertytype.GongGetIdentifier(stage)))
		}
		res = sb.String()
	default:
		log.Panicf("Unknown field %s for Gongstruct AirspaceType", fieldName)
	}
	return
}

func (airspacevolumedependencypropertytype *AirspaceVolumeDependencyPropertyType) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := airspacevolumedependencypropertytype.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", airspacevolumedependencypropertytype.Name)
	case "NilReason":
		res = __gong__marshallString(ident, "NilReason", airspacevolumedependencypropertytype.NilReason)

	case "AirspaceVolumeDependency":
		if airspacevolumedependencypropertytype.AirspaceVolumeDependency != nil {
			res = __gong__marshallPointer(ident, "AirspaceVolumeDependency", airspacevolumedependencypropertytype.AirspaceVolumeDependency.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "AirspaceVolumeDependency", "nil")
		}
	default:
		log.Panicf("Unknown field %s for Gongstruct AirspaceVolumeDependencyPropertyType", fieldName)
	}
	return
}

func (airspacevolumedependencytype *AirspaceVolumeDependencyType) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := airspacevolumedependencytype.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", airspacevolumedependencytype.Name)
	case "Id":
		res = __gong__marshallString(ident, "Id", airspacevolumedependencytype.Id)
	case "Description":
		res = __gong__marshallString(ident, "Description", airspacevolumedependencytype.Description)

	case "Annotation":
		var sb strings.Builder
		for _, _notepropertytype := range airspacevolumedependencytype.Annotation {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Annotation", _notepropertytype.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "TheAirspace":
		if airspacevolumedependencytype.TheAirspace != nil {
			res = __gong__marshallPointer(ident, "TheAirspace", airspacevolumedependencytype.TheAirspace.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "TheAirspace", "nil")
		}
	case "Extension":
		var sb strings.Builder
		for _, _a_extension_5 := range airspacevolumedependencytype.Extension {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Extension", _a_extension_5.GongGetIdentifier(stage)))
		}
		res = sb.String()
	default:
		log.Panicf("Unknown field %s for Gongstruct AirspaceVolumeDependencyType", fieldName)
	}
	return
}

func (airspacevolumepropertytype *AirspaceVolumePropertyType) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := airspacevolumepropertytype.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", airspacevolumepropertytype.Name)
	case "NilReason":
		res = __gong__marshallString(ident, "NilReason", airspacevolumepropertytype.NilReason)

	case "AirspaceVolume":
		if airspacevolumepropertytype.AirspaceVolume != nil {
			res = __gong__marshallPointer(ident, "AirspaceVolume", airspacevolumepropertytype.AirspaceVolume.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "AirspaceVolume", "nil")
		}
	default:
		log.Panicf("Unknown field %s for Gongstruct AirspaceVolumePropertyType", fieldName)
	}
	return
}

func (airspacevolumetype *AirspaceVolumeType) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := airspacevolumetype.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", airspacevolumetype.Name)
	case "Id":
		res = __gong__marshallString(ident, "Id", airspacevolumetype.Id)
	case "Description":
		res = __gong__marshallString(ident, "Description", airspacevolumetype.Description)

	case "HorizontalProjection":
		if airspacevolumetype.HorizontalProjection != nil {
			res = __gong__marshallPointer(ident, "HorizontalProjection", airspacevolumetype.HorizontalProjection.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "HorizontalProjection", "nil")
		}
	case "Centreline":
		if airspacevolumetype.Centreline != nil {
			res = __gong__marshallPointer(ident, "Centreline", airspacevolumetype.Centreline.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "Centreline", "nil")
		}
	case "ContributorAirspace":
		if airspacevolumetype.ContributorAirspace != nil {
			res = __gong__marshallPointer(ident, "ContributorAirspace", airspacevolumetype.ContributorAirspace.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "ContributorAirspace", "nil")
		}
	case "Annotation":
		var sb strings.Builder
		for _, _notepropertytype := range airspacevolumetype.Annotation {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Annotation", _notepropertytype.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "Extension":
		var sb strings.Builder
		for _, _a_extension_4 := range airspacevolumetype.Extension {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Extension", _a_extension_4.GongGetIdentifier(stage)))
		}
		res = sb.String()
	default:
		log.Panicf("Unknown field %s for Gongstruct AirspaceVolumeType", fieldName)
	}
	return
}

func (authorityforairspacetimeslicepropertytype *AuthorityForAirspaceTimeSlicePropertyType) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := authorityforairspacetimeslicepropertytype.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", authorityforairspacetimeslicepropertytype.Name)
	case "Owns":
		res = __gong__marshallBool(ident, "Owns", authorityforairspacetimeslicepropertytype.Owns)

	case "AuthorityForAirspaceTimeSlice":
		if authorityforairspacetimeslicepropertytype.AuthorityForAirspaceTimeSlice != nil {
			res = __gong__marshallPointer(ident, "AuthorityForAirspaceTimeSlice", authorityforairspacetimeslicepropertytype.AuthorityForAirspaceTimeSlice.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "AuthorityForAirspaceTimeSlice", "nil")
		}
	default:
		log.Panicf("Unknown field %s for Gongstruct AuthorityForAirspaceTimeSlicePropertyType", fieldName)
	}
	return
}

func (authorityforairspacetimeslicetype *AuthorityForAirspaceTimeSliceType) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := authorityforairspacetimeslicetype.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", authorityforairspacetimeslicetype.Name)
	case "Id":
		res = __gong__marshallString(ident, "Id", authorityforairspacetimeslicetype.Id)
	case "Description":
		res = __gong__marshallString(ident, "Description", authorityforairspacetimeslicetype.Description)
	case "Interpretation":
		res = __gong__marshallString(ident, "Interpretation", authorityforairspacetimeslicetype.Interpretation)
	case "SequenceNumber":
		res = __gong__marshallInt(ident, "SequenceNumber", authorityforairspacetimeslicetype.SequenceNumber)
	case "CorrectionNumber":
		res = __gong__marshallInt(ident, "CorrectionNumber", authorityforairspacetimeslicetype.CorrectionNumber)

	case "ResponsibleOrganisation":
		if authorityforairspacetimeslicetype.ResponsibleOrganisation != nil {
			res = __gong__marshallPointer(ident, "ResponsibleOrganisation", authorityforairspacetimeslicetype.ResponsibleOrganisation.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "ResponsibleOrganisation", "nil")
		}
	case "AssignedAirspace":
		if authorityforairspacetimeslicetype.AssignedAirspace != nil {
			res = __gong__marshallPointer(ident, "AssignedAirspace", authorityforairspacetimeslicetype.AssignedAirspace.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "AssignedAirspace", "nil")
		}
	case "Annotation":
		var sb strings.Builder
		for _, _notepropertytype := range authorityforairspacetimeslicetype.Annotation {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Annotation", _notepropertytype.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "Extension":
		var sb strings.Builder
		for _, _a_extension_6 := range authorityforairspacetimeslicetype.Extension {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Extension", _a_extension_6.GongGetIdentifier(stage)))
		}
		res = sb.String()
	default:
		log.Panicf("Unknown field %s for Gongstruct AuthorityForAirspaceTimeSliceType", fieldName)
	}
	return
}

func (authorityforairspacetype *AuthorityForAirspaceType) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := authorityforairspacetype.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", authorityforairspacetype.Name)
	case "Id":
		res = __gong__marshallString(ident, "Id", authorityforairspacetype.Id)
	case "Description":
		res = __gong__marshallString(ident, "Description", authorityforairspacetype.Description)

	case "TimeSlice":
		var sb strings.Builder
		for _, _authorityforairspacetimeslicepropertytype := range authorityforairspacetype.TimeSlice {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "TimeSlice", _authorityforairspacetimeslicepropertytype.GongGetIdentifier(stage)))
		}
		res = sb.String()
	default:
		log.Panicf("Unknown field %s for Gongstruct AuthorityForAirspaceType", fieldName)
	}
	return
}

func (curvepropertytype *CurvePropertyType) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := curvepropertytype.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", curvepropertytype.Name)
	case "NilReason":
		res = __gong__marshallString(ident, "NilReason", curvepropertytype.NilReason)

	case "Curve":
		if curvepropertytype.Curve != nil {
			res = __gong__marshallPointer(ident, "Curve", curvepropertytype.Curve.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "Curve", "nil")
		}
	case "ElevatedCurve":
		if curvepropertytype.ElevatedCurve != nil {
			res = __gong__marshallPointer(ident, "ElevatedCurve", curvepropertytype.ElevatedCurve.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "ElevatedCurve", "nil")
		}
	default:
		log.Panicf("Unknown field %s for Gongstruct CurvePropertyType", fieldName)
	}
	return
}

func (curvetype *CurveType) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := curvetype.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", curvetype.Name)
	case "Id":
		res = __gong__marshallString(ident, "Id", curvetype.Id)
	case "Description":
		res = __gong__marshallString(ident, "Description", curvetype.Description)
	case "SrsName":
		res = __gong__marshallString(ident, "SrsName", curvetype.SrsName)

	case "Annotation":
		var sb strings.Builder
		for _, _notepropertytype := range curvetype.Annotation {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Annotation", _notepropertytype.GongGetIdentifier(stage)))
		}
		res = sb.String()
	default:
		log.Panicf("Unknown field %s for Gongstruct CurveType", fieldName)
	}
	return
}

func (elevatedcurvetype *ElevatedCurveType) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := elevatedcurvetype.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", elevatedcurvetype.Name)
	case "Id":
		res = __gong__marshallString(ident, "Id", elevatedcurvetype.Id)
	case "Description":
		res = __gong__marshallString(ident, "Description", elevatedcurvetype.Description)
	case "SrsName":
		res = __gong__marshallString(ident, "SrsName", elevatedcurvetype.SrsName)

	case "Annotation":
		var sb strings.Builder
		for _, _notepropertytype := range elevatedcurvetype.Annotation {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Annotation", _notepropertytype.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "Extension":
		var sb strings.Builder
		for _, _a_extension_8 := range elevatedcurvetype.Extension {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Extension", _a_extension_8.GongGetIdentifier(stage)))
		}
		res = sb.String()
	default:
		log.Panicf("Unknown field %s for Gongstruct ElevatedCurveType", fieldName)
	}
	return
}

func (elevatedsurfacetype *ElevatedSurfaceType) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := elevatedsurfacetype.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", elevatedsurfacetype.Name)
	case "Id":
		res = __gong__marshallString(ident, "Id", elevatedsurfacetype.Id)
	case "Description":
		res = __gong__marshallString(ident, "Description", elevatedsurfacetype.Description)
	case "SrsName":
		res = __gong__marshallString(ident, "SrsName", elevatedsurfacetype.SrsName)

	case "Annotation":
		var sb strings.Builder
		for _, _notepropertytype := range elevatedsurfacetype.Annotation {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Annotation", _notepropertytype.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "Extension":
		var sb strings.Builder
		for _, _a_extension_9 := range elevatedsurfacetype.Extension {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Extension", _a_extension_9.GongGetIdentifier(stage)))
		}
		res = sb.String()
	default:
		log.Panicf("Unknown field %s for Gongstruct ElevatedSurfaceType", fieldName)
	}
	return
}

func (geobordertimeslicepropertytype *GeoBorderTimeSlicePropertyType) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := geobordertimeslicepropertytype.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", geobordertimeslicepropertytype.Name)
	case "Owns":
		res = __gong__marshallBool(ident, "Owns", geobordertimeslicepropertytype.Owns)

	case "GeoBorderTimeSlice":
		if geobordertimeslicepropertytype.GeoBorderTimeSlice != nil {
			res = __gong__marshallPointer(ident, "GeoBorderTimeSlice", geobordertimeslicepropertytype.GeoBorderTimeSlice.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "GeoBorderTimeSlice", "nil")
		}
	default:
		log.Panicf("Unknown field %s for Gongstruct GeoBorderTimeSlicePropertyType", fieldName)
	}
	return
}

func (geobordertimeslicetype *GeoBorderTimeSliceType) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := geobordertimeslicetype.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", geobordertimeslicetype.Name)
	case "Id":
		res = __gong__marshallString(ident, "Id", geobordertimeslicetype.Id)
	case "Description":
		res = __gong__marshallString(ident, "Description", geobordertimeslicetype.Description)
	case "Interpretation":
		res = __gong__marshallString(ident, "Interpretation", geobordertimeslicetype.Interpretation)
	case "SequenceNumber":
		res = __gong__marshallInt(ident, "SequenceNumber", geobordertimeslicetype.SequenceNumber)
	case "CorrectionNumber":
		res = __gong__marshallInt(ident, "CorrectionNumber", geobordertimeslicetype.CorrectionNumber)

	case "Border":
		if geobordertimeslicetype.Border != nil {
			res = __gong__marshallPointer(ident, "Border", geobordertimeslicetype.Border.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "Border", "nil")
		}
	case "Annotation":
		var sb strings.Builder
		for _, _notepropertytype := range geobordertimeslicetype.Annotation {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Annotation", _notepropertytype.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "Extension":
		var sb strings.Builder
		for _, _a_extension_7 := range geobordertimeslicetype.Extension {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Extension", _a_extension_7.GongGetIdentifier(stage)))
		}
		res = sb.String()
	default:
		log.Panicf("Unknown field %s for Gongstruct GeoBorderTimeSliceType", fieldName)
	}
	return
}

func (geobordertype *GeoBorderType) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := geobordertype.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", geobordertype.Name)
	case "Id":
		res = __gong__marshallString(ident, "Id", geobordertype.Id)
	case "Description":
		res = __gong__marshallString(ident, "Description", geobordertype.Description)

	case "TimeSlice":
		var sb strings.Builder
		for _, _geobordertimeslicepropertytype := range geobordertype.TimeSlice {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "TimeSlice", _geobordertimeslicepropertytype.GongGetIdentifier(stage)))
		}
		res = sb.String()
	default:
		log.Panicf("Unknown field %s for Gongstruct GeoBorderType", fieldName)
	}
	return
}

func (linguisticnotepropertytype *LinguisticNotePropertyType) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := linguisticnotepropertytype.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", linguisticnotepropertytype.Name)
	case "NilReason":
		res = __gong__marshallString(ident, "NilReason", linguisticnotepropertytype.NilReason)

	case "LinguisticNote":
		if linguisticnotepropertytype.LinguisticNote != nil {
			res = __gong__marshallPointer(ident, "LinguisticNote", linguisticnotepropertytype.LinguisticNote.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "LinguisticNote", "nil")
		}
	default:
		log.Panicf("Unknown field %s for Gongstruct LinguisticNotePropertyType", fieldName)
	}
	return
}

func (linguisticnotetype *LinguisticNoteType) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := linguisticnotetype.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", linguisticnotetype.Name)
	case "Id":
		res = __gong__marshallString(ident, "Id", linguisticnotetype.Id)
	case "Description":
		res = __gong__marshallString(ident, "Description", linguisticnotetype.Description)

	case "Extension":
		var sb strings.Builder
		for _, _a_extension_10 := range linguisticnotetype.Extension {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Extension", _a_extension_10.GongGetIdentifier(stage)))
		}
		res = sb.String()
	default:
		log.Panicf("Unknown field %s for Gongstruct LinguisticNoteType", fieldName)
	}
	return
}

func (notepropertytype *NotePropertyType) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := notepropertytype.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", notepropertytype.Name)
	case "NilReason":
		res = __gong__marshallString(ident, "NilReason", notepropertytype.NilReason)

	case "Note":
		if notepropertytype.Note != nil {
			res = __gong__marshallPointer(ident, "Note", notepropertytype.Note.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "Note", "nil")
		}
	default:
		log.Panicf("Unknown field %s for Gongstruct NotePropertyType", fieldName)
	}
	return
}

func (notetype *NoteType) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := notetype.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", notetype.Name)
	case "Id":
		res = __gong__marshallString(ident, "Id", notetype.Id)
	case "Description":
		res = __gong__marshallString(ident, "Description", notetype.Description)

	case "TranslatedNote":
		var sb strings.Builder
		for _, _linguisticnotepropertytype := range notetype.TranslatedNote {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "TranslatedNote", _linguisticnotepropertytype.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "Extension":
		var sb strings.Builder
		for _, _a_extension_11 := range notetype.Extension {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Extension", _a_extension_11.GongGetIdentifier(stage)))
		}
		res = sb.String()
	default:
		log.Panicf("Unknown field %s for Gongstruct NoteType", fieldName)
	}
	return
}

func (organisationauthoritypropertytype *OrganisationAuthorityPropertyType) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := organisationauthoritypropertytype.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", organisationauthoritypropertytype.Name)
	case "Owns":
		res = __gong__marshallBool(ident, "Owns", organisationauthoritypropertytype.Owns)
	case "NilReason":
		res = __gong__marshallString(ident, "NilReason", organisationauthoritypropertytype.NilReason)
	case "Type_XSD":
		res = __gong__marshallString(ident, "Type_XSD", organisationauthoritypropertytype.Type_XSD)
	case "Href":
		res = __gong__marshallString(ident, "Href", organisationauthoritypropertytype.Href)
	case "Role":
		res = __gong__marshallString(ident, "Role", organisationauthoritypropertytype.Role)
	case "Arcrole":
		res = __gong__marshallString(ident, "Arcrole", organisationauthoritypropertytype.Arcrole)
	case "Title":
		res = __gong__marshallString(ident, "Title", organisationauthoritypropertytype.Title)
	case "Show":
		res = __gong__marshallString(ident, "Show", organisationauthoritypropertytype.Show)
	case "Actuate":
		res = __gong__marshallString(ident, "Actuate", organisationauthoritypropertytype.Actuate)

	default:
		log.Panicf("Unknown field %s for Gongstruct OrganisationAuthorityPropertyType", fieldName)
	}
	return
}

func (routepropertytype *RoutePropertyType) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := routepropertytype.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", routepropertytype.Name)
	case "Owns":
		res = __gong__marshallBool(ident, "Owns", routepropertytype.Owns)
	case "NilReason":
		res = __gong__marshallString(ident, "NilReason", routepropertytype.NilReason)
	case "Type_XSD":
		res = __gong__marshallString(ident, "Type_XSD", routepropertytype.Type_XSD)
	case "Href":
		res = __gong__marshallString(ident, "Href", routepropertytype.Href)
	case "Role":
		res = __gong__marshallString(ident, "Role", routepropertytype.Role)
	case "Arcrole":
		res = __gong__marshallString(ident, "Arcrole", routepropertytype.Arcrole)
	case "Title":
		res = __gong__marshallString(ident, "Title", routepropertytype.Title)
	case "Show":
		res = __gong__marshallString(ident, "Show", routepropertytype.Show)
	case "Actuate":
		res = __gong__marshallString(ident, "Actuate", routepropertytype.Actuate)

	default:
		log.Panicf("Unknown field %s for Gongstruct RoutePropertyType", fieldName)
	}
	return
}

func (standardlevelcolumnpropertytype *StandardLevelColumnPropertyType) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := standardlevelcolumnpropertytype.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", standardlevelcolumnpropertytype.Name)
	case "Owns":
		res = __gong__marshallBool(ident, "Owns", standardlevelcolumnpropertytype.Owns)
	case "NilReason":
		res = __gong__marshallString(ident, "NilReason", standardlevelcolumnpropertytype.NilReason)
	case "Type_XSD":
		res = __gong__marshallString(ident, "Type_XSD", standardlevelcolumnpropertytype.Type_XSD)
	case "Href":
		res = __gong__marshallString(ident, "Href", standardlevelcolumnpropertytype.Href)
	case "Role":
		res = __gong__marshallString(ident, "Role", standardlevelcolumnpropertytype.Role)
	case "Arcrole":
		res = __gong__marshallString(ident, "Arcrole", standardlevelcolumnpropertytype.Arcrole)
	case "Title":
		res = __gong__marshallString(ident, "Title", standardlevelcolumnpropertytype.Title)
	case "Show":
		res = __gong__marshallString(ident, "Show", standardlevelcolumnpropertytype.Show)
	case "Actuate":
		res = __gong__marshallString(ident, "Actuate", standardlevelcolumnpropertytype.Actuate)

	default:
		log.Panicf("Unknown field %s for Gongstruct StandardLevelColumnPropertyType", fieldName)
	}
	return
}

func (surfacepropertytype *SurfacePropertyType) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := surfacepropertytype.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", surfacepropertytype.Name)
	case "NilReason":
		res = __gong__marshallString(ident, "NilReason", surfacepropertytype.NilReason)

	case "Surface":
		if surfacepropertytype.Surface != nil {
			res = __gong__marshallPointer(ident, "Surface", surfacepropertytype.Surface.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "Surface", "nil")
		}
	case "ElevatedSurface":
		if surfacepropertytype.ElevatedSurface != nil {
			res = __gong__marshallPointer(ident, "ElevatedSurface", surfacepropertytype.ElevatedSurface.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "ElevatedSurface", "nil")
		}
	default:
		log.Panicf("Unknown field %s for Gongstruct SurfacePropertyType", fieldName)
	}
	return
}

func (surfacetype *SurfaceType) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := surfacetype.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", surfacetype.Name)
	case "Id":
		res = __gong__marshallString(ident, "Id", surfacetype.Id)
	case "Description":
		res = __gong__marshallString(ident, "Description", surfacetype.Description)
	case "SrsName":
		res = __gong__marshallString(ident, "SrsName", surfacetype.SrsName)

	case "Annotation":
		var sb strings.Builder
		for _, _notepropertytype := range surfacetype.Annotation {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Annotation", _notepropertytype.GongGetIdentifier(stage)))
		}
		res = sb.String()
	default:
		log.Panicf("Unknown field %s for Gongstruct SurfaceType", fieldName)
	}
	return
}

func (timesheetpropertytype *TimesheetPropertyType) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := timesheetpropertytype.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", timesheetpropertytype.Name)
	case "NilReason":
		res = __gong__marshallString(ident, "NilReason", timesheetpropertytype.NilReason)

	case "Timesheet":
		if timesheetpropertytype.Timesheet != nil {
			res = __gong__marshallPointer(ident, "Timesheet", timesheetpropertytype.Timesheet.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "Timesheet", "nil")
		}
	default:
		log.Panicf("Unknown field %s for Gongstruct TimesheetPropertyType", fieldName)
	}
	return
}

func (timesheettype *TimesheetType) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := timesheettype.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", timesheettype.Name)
	case "Id":
		res = __gong__marshallString(ident, "Id", timesheettype.Id)
	case "Description":
		res = __gong__marshallString(ident, "Description", timesheettype.Description)

	case "Annotation":
		var sb strings.Builder
		for _, _notepropertytype := range timesheettype.Annotation {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Annotation", _notepropertytype.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "Extension":
		var sb strings.Builder
		for _, _a_extension_14 := range timesheettype.Extension {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Extension", _a_extension_14.GongGetIdentifier(stage)))
		}
		res = sb.String()
	default:
		log.Panicf("Unknown field %s for Gongstruct TimesheetType", fieldName)
	}
	return
}

// insertion point for marshall all fields methods
func (a_extension *A_extension) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(a_extension.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(a_extension.GongMarshallField(stage, "Owns"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (a_extension_1 *A_extension_1) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(a_extension_1.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(a_extension_1.GongMarshallField(stage, "Owns"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (a_extension_10 *A_extension_10) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(a_extension_10.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(a_extension_10.GongMarshallField(stage, "Owns"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (a_extension_11 *A_extension_11) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(a_extension_11.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(a_extension_11.GongMarshallField(stage, "Owns"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (a_extension_12 *A_extension_12) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(a_extension_12.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(a_extension_12.GongMarshallField(stage, "Owns"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (a_extension_13 *A_extension_13) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(a_extension_13.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(a_extension_13.GongMarshallField(stage, "Owns"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (a_extension_14 *A_extension_14) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(a_extension_14.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(a_extension_14.GongMarshallField(stage, "Owns"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (a_extension_2 *A_extension_2) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(a_extension_2.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(a_extension_2.GongMarshallField(stage, "Owns"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (a_extension_3 *A_extension_3) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(a_extension_3.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(a_extension_3.GongMarshallField(stage, "Owns"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (a_extension_4 *A_extension_4) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(a_extension_4.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(a_extension_4.GongMarshallField(stage, "Owns"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (a_extension_5 *A_extension_5) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(a_extension_5.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(a_extension_5.GongMarshallField(stage, "Owns"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (a_extension_6 *A_extension_6) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(a_extension_6.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(a_extension_6.GongMarshallField(stage, "Owns"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (a_extension_7 *A_extension_7) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(a_extension_7.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(a_extension_7.GongMarshallField(stage, "Owns"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (a_extension_8 *A_extension_8) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(a_extension_8.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(a_extension_8.GongMarshallField(stage, "Owns"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (a_extension_9 *A_extension_9) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(a_extension_9.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(a_extension_9.GongMarshallField(stage, "Owns"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (abstractpropertieswithscheduletype *AbstractPropertiesWithScheduleType) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(abstractpropertieswithscheduletype.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(abstractpropertieswithscheduletype.GongMarshallField(stage, "Id"))
		initializerStatements.WriteString(abstractpropertieswithscheduletype.GongMarshallField(stage, "Description"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (aircraftcharacteristicpropertytype *AircraftCharacteristicPropertyType) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(aircraftcharacteristicpropertytype.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(aircraftcharacteristicpropertytype.GongMarshallField(stage, "NilReason"))
		pointersInitializesStatements.WriteString(aircraftcharacteristicpropertytype.GongMarshallField(stage, "AircraftCharacteristic"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (aircraftcharacteristictype *AircraftCharacteristicType) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(aircraftcharacteristictype.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(aircraftcharacteristictype.GongMarshallField(stage, "Id"))
		initializerStatements.WriteString(aircraftcharacteristictype.GongMarshallField(stage, "Description"))
		pointersInitializesStatements.WriteString(aircraftcharacteristictype.GongMarshallField(stage, "Annotation"))
		pointersInitializesStatements.WriteString(aircraftcharacteristictype.GongMarshallField(stage, "Extension"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (airspaceactivationpropertytype *AirspaceActivationPropertyType) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(airspaceactivationpropertytype.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(airspaceactivationpropertytype.GongMarshallField(stage, "NilReason"))
		pointersInitializesStatements.WriteString(airspaceactivationpropertytype.GongMarshallField(stage, "AirspaceActivation"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (airspaceactivationtype *AirspaceActivationType) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(airspaceactivationtype.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(airspaceactivationtype.GongMarshallField(stage, "Id"))
		initializerStatements.WriteString(airspaceactivationtype.GongMarshallField(stage, "Description"))
		pointersInitializesStatements.WriteString(airspaceactivationtype.GongMarshallField(stage, "TimeInterval"))
		pointersInitializesStatements.WriteString(airspaceactivationtype.GongMarshallField(stage, "Annotation"))
		pointersInitializesStatements.WriteString(airspaceactivationtype.GongMarshallField(stage, "SpecialDateAuthority"))
		pointersInitializesStatements.WriteString(airspaceactivationtype.GongMarshallField(stage, "Levels"))
		pointersInitializesStatements.WriteString(airspaceactivationtype.GongMarshallField(stage, "User"))
		pointersInitializesStatements.WriteString(airspaceactivationtype.GongMarshallField(stage, "Aircraft"))
		pointersInitializesStatements.WriteString(airspaceactivationtype.GongMarshallField(stage, "Extension"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (airspacegeometrycomponentpropertytype *AirspaceGeometryComponentPropertyType) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(airspacegeometrycomponentpropertytype.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(airspacegeometrycomponentpropertytype.GongMarshallField(stage, "NilReason"))
		pointersInitializesStatements.WriteString(airspacegeometrycomponentpropertytype.GongMarshallField(stage, "AirspaceGeometryComponent"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (airspacegeometrycomponenttype *AirspaceGeometryComponentType) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(airspacegeometrycomponenttype.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(airspacegeometrycomponenttype.GongMarshallField(stage, "Id"))
		initializerStatements.WriteString(airspacegeometrycomponenttype.GongMarshallField(stage, "Description"))
		pointersInitializesStatements.WriteString(airspacegeometrycomponenttype.GongMarshallField(stage, "Annotation"))
		pointersInitializesStatements.WriteString(airspacegeometrycomponenttype.GongMarshallField(stage, "TheAirspaceVolume"))
		pointersInitializesStatements.WriteString(airspacegeometrycomponenttype.GongMarshallField(stage, "Extension"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (airspacelayerclasspropertytype *AirspaceLayerClassPropertyType) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(airspacelayerclasspropertytype.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(airspacelayerclasspropertytype.GongMarshallField(stage, "NilReason"))
		pointersInitializesStatements.WriteString(airspacelayerclasspropertytype.GongMarshallField(stage, "AirspaceLayerClass"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (airspacelayerclasstype *AirspaceLayerClassType) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(airspacelayerclasstype.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(airspacelayerclasstype.GongMarshallField(stage, "Id"))
		initializerStatements.WriteString(airspacelayerclasstype.GongMarshallField(stage, "Description"))
		pointersInitializesStatements.WriteString(airspacelayerclasstype.GongMarshallField(stage, "TimeInterval"))
		pointersInitializesStatements.WriteString(airspacelayerclasstype.GongMarshallField(stage, "Annotation"))
		pointersInitializesStatements.WriteString(airspacelayerclasstype.GongMarshallField(stage, "SpecialDateAuthority"))
		pointersInitializesStatements.WriteString(airspacelayerclasstype.GongMarshallField(stage, "AssociatedLevels"))
		pointersInitializesStatements.WriteString(airspacelayerclasstype.GongMarshallField(stage, "Extension"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (airspacelayerpropertytype *AirspaceLayerPropertyType) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(airspacelayerpropertytype.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(airspacelayerpropertytype.GongMarshallField(stage, "NilReason"))
		pointersInitializesStatements.WriteString(airspacelayerpropertytype.GongMarshallField(stage, "AirspaceLayer"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (airspacelayertype *AirspaceLayerType) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(airspacelayertype.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(airspacelayertype.GongMarshallField(stage, "Id"))
		initializerStatements.WriteString(airspacelayertype.GongMarshallField(stage, "Description"))
		pointersInitializesStatements.WriteString(airspacelayertype.GongMarshallField(stage, "DiscreteLevelSeries"))
		pointersInitializesStatements.WriteString(airspacelayertype.GongMarshallField(stage, "Annotation"))
		pointersInitializesStatements.WriteString(airspacelayertype.GongMarshallField(stage, "Extension"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (airspacepropertytype *AirspacePropertyType) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(airspacepropertytype.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(airspacepropertytype.GongMarshallField(stage, "Owns"))
		initializerStatements.WriteString(airspacepropertytype.GongMarshallField(stage, "NilReason"))
		initializerStatements.WriteString(airspacepropertytype.GongMarshallField(stage, "Type_XSD"))
		initializerStatements.WriteString(airspacepropertytype.GongMarshallField(stage, "Href"))
		initializerStatements.WriteString(airspacepropertytype.GongMarshallField(stage, "Role"))
		initializerStatements.WriteString(airspacepropertytype.GongMarshallField(stage, "Arcrole"))
		initializerStatements.WriteString(airspacepropertytype.GongMarshallField(stage, "Title"))
		initializerStatements.WriteString(airspacepropertytype.GongMarshallField(stage, "Show"))
		initializerStatements.WriteString(airspacepropertytype.GongMarshallField(stage, "Actuate"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (airspacetimeslicepropertytype *AirspaceTimeSlicePropertyType) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(airspacetimeslicepropertytype.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(airspacetimeslicepropertytype.GongMarshallField(stage, "Owns"))
		pointersInitializesStatements.WriteString(airspacetimeslicepropertytype.GongMarshallField(stage, "AirspaceTimeSlice"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (airspacetimeslicetype *AirspaceTimeSliceType) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(airspacetimeslicetype.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(airspacetimeslicetype.GongMarshallField(stage, "Id"))
		initializerStatements.WriteString(airspacetimeslicetype.GongMarshallField(stage, "Description"))
		initializerStatements.WriteString(airspacetimeslicetype.GongMarshallField(stage, "Interpretation"))
		initializerStatements.WriteString(airspacetimeslicetype.GongMarshallField(stage, "SequenceNumber"))
		initializerStatements.WriteString(airspacetimeslicetype.GongMarshallField(stage, "CorrectionNumber"))
		pointersInitializesStatements.WriteString(airspacetimeslicetype.GongMarshallField(stage, "Class"))
		pointersInitializesStatements.WriteString(airspacetimeslicetype.GongMarshallField(stage, "ProtectedRoute"))
		pointersInitializesStatements.WriteString(airspacetimeslicetype.GongMarshallField(stage, "GeometryComponent"))
		pointersInitializesStatements.WriteString(airspacetimeslicetype.GongMarshallField(stage, "Activation"))
		pointersInitializesStatements.WriteString(airspacetimeslicetype.GongMarshallField(stage, "Annotation"))
		pointersInitializesStatements.WriteString(airspacetimeslicetype.GongMarshallField(stage, "Extension"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (airspacetype *AirspaceType) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(airspacetype.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(airspacetype.GongMarshallField(stage, "Id"))
		initializerStatements.WriteString(airspacetype.GongMarshallField(stage, "Description"))
		pointersInitializesStatements.WriteString(airspacetype.GongMarshallField(stage, "TimeSlice"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (airspacevolumedependencypropertytype *AirspaceVolumeDependencyPropertyType) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(airspacevolumedependencypropertytype.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(airspacevolumedependencypropertytype.GongMarshallField(stage, "NilReason"))
		pointersInitializesStatements.WriteString(airspacevolumedependencypropertytype.GongMarshallField(stage, "AirspaceVolumeDependency"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (airspacevolumedependencytype *AirspaceVolumeDependencyType) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(airspacevolumedependencytype.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(airspacevolumedependencytype.GongMarshallField(stage, "Id"))
		initializerStatements.WriteString(airspacevolumedependencytype.GongMarshallField(stage, "Description"))
		pointersInitializesStatements.WriteString(airspacevolumedependencytype.GongMarshallField(stage, "Annotation"))
		pointersInitializesStatements.WriteString(airspacevolumedependencytype.GongMarshallField(stage, "TheAirspace"))
		pointersInitializesStatements.WriteString(airspacevolumedependencytype.GongMarshallField(stage, "Extension"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (airspacevolumepropertytype *AirspaceVolumePropertyType) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(airspacevolumepropertytype.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(airspacevolumepropertytype.GongMarshallField(stage, "NilReason"))
		pointersInitializesStatements.WriteString(airspacevolumepropertytype.GongMarshallField(stage, "AirspaceVolume"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (airspacevolumetype *AirspaceVolumeType) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(airspacevolumetype.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(airspacevolumetype.GongMarshallField(stage, "Id"))
		initializerStatements.WriteString(airspacevolumetype.GongMarshallField(stage, "Description"))
		pointersInitializesStatements.WriteString(airspacevolumetype.GongMarshallField(stage, "HorizontalProjection"))
		pointersInitializesStatements.WriteString(airspacevolumetype.GongMarshallField(stage, "Centreline"))
		pointersInitializesStatements.WriteString(airspacevolumetype.GongMarshallField(stage, "ContributorAirspace"))
		pointersInitializesStatements.WriteString(airspacevolumetype.GongMarshallField(stage, "Annotation"))
		pointersInitializesStatements.WriteString(airspacevolumetype.GongMarshallField(stage, "Extension"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (authorityforairspacetimeslicepropertytype *AuthorityForAirspaceTimeSlicePropertyType) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(authorityforairspacetimeslicepropertytype.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(authorityforairspacetimeslicepropertytype.GongMarshallField(stage, "Owns"))
		pointersInitializesStatements.WriteString(authorityforairspacetimeslicepropertytype.GongMarshallField(stage, "AuthorityForAirspaceTimeSlice"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (authorityforairspacetimeslicetype *AuthorityForAirspaceTimeSliceType) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(authorityforairspacetimeslicetype.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(authorityforairspacetimeslicetype.GongMarshallField(stage, "Id"))
		initializerStatements.WriteString(authorityforairspacetimeslicetype.GongMarshallField(stage, "Description"))
		initializerStatements.WriteString(authorityforairspacetimeslicetype.GongMarshallField(stage, "Interpretation"))
		initializerStatements.WriteString(authorityforairspacetimeslicetype.GongMarshallField(stage, "SequenceNumber"))
		initializerStatements.WriteString(authorityforairspacetimeslicetype.GongMarshallField(stage, "CorrectionNumber"))
		pointersInitializesStatements.WriteString(authorityforairspacetimeslicetype.GongMarshallField(stage, "ResponsibleOrganisation"))
		pointersInitializesStatements.WriteString(authorityforairspacetimeslicetype.GongMarshallField(stage, "AssignedAirspace"))
		pointersInitializesStatements.WriteString(authorityforairspacetimeslicetype.GongMarshallField(stage, "Annotation"))
		pointersInitializesStatements.WriteString(authorityforairspacetimeslicetype.GongMarshallField(stage, "Extension"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (authorityforairspacetype *AuthorityForAirspaceType) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(authorityforairspacetype.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(authorityforairspacetype.GongMarshallField(stage, "Id"))
		initializerStatements.WriteString(authorityforairspacetype.GongMarshallField(stage, "Description"))
		pointersInitializesStatements.WriteString(authorityforairspacetype.GongMarshallField(stage, "TimeSlice"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (curvepropertytype *CurvePropertyType) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(curvepropertytype.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(curvepropertytype.GongMarshallField(stage, "NilReason"))
		pointersInitializesStatements.WriteString(curvepropertytype.GongMarshallField(stage, "Curve"))
		pointersInitializesStatements.WriteString(curvepropertytype.GongMarshallField(stage, "ElevatedCurve"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (curvetype *CurveType) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(curvetype.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(curvetype.GongMarshallField(stage, "Id"))
		initializerStatements.WriteString(curvetype.GongMarshallField(stage, "Description"))
		initializerStatements.WriteString(curvetype.GongMarshallField(stage, "SrsName"))
		pointersInitializesStatements.WriteString(curvetype.GongMarshallField(stage, "Annotation"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (elevatedcurvetype *ElevatedCurveType) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(elevatedcurvetype.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(elevatedcurvetype.GongMarshallField(stage, "Id"))
		initializerStatements.WriteString(elevatedcurvetype.GongMarshallField(stage, "Description"))
		initializerStatements.WriteString(elevatedcurvetype.GongMarshallField(stage, "SrsName"))
		pointersInitializesStatements.WriteString(elevatedcurvetype.GongMarshallField(stage, "Annotation"))
		pointersInitializesStatements.WriteString(elevatedcurvetype.GongMarshallField(stage, "Extension"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (elevatedsurfacetype *ElevatedSurfaceType) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(elevatedsurfacetype.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(elevatedsurfacetype.GongMarshallField(stage, "Id"))
		initializerStatements.WriteString(elevatedsurfacetype.GongMarshallField(stage, "Description"))
		initializerStatements.WriteString(elevatedsurfacetype.GongMarshallField(stage, "SrsName"))
		pointersInitializesStatements.WriteString(elevatedsurfacetype.GongMarshallField(stage, "Annotation"))
		pointersInitializesStatements.WriteString(elevatedsurfacetype.GongMarshallField(stage, "Extension"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (geobordertimeslicepropertytype *GeoBorderTimeSlicePropertyType) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(geobordertimeslicepropertytype.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(geobordertimeslicepropertytype.GongMarshallField(stage, "Owns"))
		pointersInitializesStatements.WriteString(geobordertimeslicepropertytype.GongMarshallField(stage, "GeoBorderTimeSlice"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (geobordertimeslicetype *GeoBorderTimeSliceType) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(geobordertimeslicetype.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(geobordertimeslicetype.GongMarshallField(stage, "Id"))
		initializerStatements.WriteString(geobordertimeslicetype.GongMarshallField(stage, "Description"))
		initializerStatements.WriteString(geobordertimeslicetype.GongMarshallField(stage, "Interpretation"))
		initializerStatements.WriteString(geobordertimeslicetype.GongMarshallField(stage, "SequenceNumber"))
		initializerStatements.WriteString(geobordertimeslicetype.GongMarshallField(stage, "CorrectionNumber"))
		pointersInitializesStatements.WriteString(geobordertimeslicetype.GongMarshallField(stage, "Border"))
		pointersInitializesStatements.WriteString(geobordertimeslicetype.GongMarshallField(stage, "Annotation"))
		pointersInitializesStatements.WriteString(geobordertimeslicetype.GongMarshallField(stage, "Extension"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (geobordertype *GeoBorderType) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(geobordertype.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(geobordertype.GongMarshallField(stage, "Id"))
		initializerStatements.WriteString(geobordertype.GongMarshallField(stage, "Description"))
		pointersInitializesStatements.WriteString(geobordertype.GongMarshallField(stage, "TimeSlice"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (linguisticnotepropertytype *LinguisticNotePropertyType) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(linguisticnotepropertytype.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(linguisticnotepropertytype.GongMarshallField(stage, "NilReason"))
		pointersInitializesStatements.WriteString(linguisticnotepropertytype.GongMarshallField(stage, "LinguisticNote"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (linguisticnotetype *LinguisticNoteType) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(linguisticnotetype.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(linguisticnotetype.GongMarshallField(stage, "Id"))
		initializerStatements.WriteString(linguisticnotetype.GongMarshallField(stage, "Description"))
		pointersInitializesStatements.WriteString(linguisticnotetype.GongMarshallField(stage, "Extension"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (notepropertytype *NotePropertyType) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(notepropertytype.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(notepropertytype.GongMarshallField(stage, "NilReason"))
		pointersInitializesStatements.WriteString(notepropertytype.GongMarshallField(stage, "Note"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (notetype *NoteType) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(notetype.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(notetype.GongMarshallField(stage, "Id"))
		initializerStatements.WriteString(notetype.GongMarshallField(stage, "Description"))
		pointersInitializesStatements.WriteString(notetype.GongMarshallField(stage, "TranslatedNote"))
		pointersInitializesStatements.WriteString(notetype.GongMarshallField(stage, "Extension"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (organisationauthoritypropertytype *OrganisationAuthorityPropertyType) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(organisationauthoritypropertytype.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(organisationauthoritypropertytype.GongMarshallField(stage, "Owns"))
		initializerStatements.WriteString(organisationauthoritypropertytype.GongMarshallField(stage, "NilReason"))
		initializerStatements.WriteString(organisationauthoritypropertytype.GongMarshallField(stage, "Type_XSD"))
		initializerStatements.WriteString(organisationauthoritypropertytype.GongMarshallField(stage, "Href"))
		initializerStatements.WriteString(organisationauthoritypropertytype.GongMarshallField(stage, "Role"))
		initializerStatements.WriteString(organisationauthoritypropertytype.GongMarshallField(stage, "Arcrole"))
		initializerStatements.WriteString(organisationauthoritypropertytype.GongMarshallField(stage, "Title"))
		initializerStatements.WriteString(organisationauthoritypropertytype.GongMarshallField(stage, "Show"))
		initializerStatements.WriteString(organisationauthoritypropertytype.GongMarshallField(stage, "Actuate"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (routepropertytype *RoutePropertyType) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(routepropertytype.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(routepropertytype.GongMarshallField(stage, "Owns"))
		initializerStatements.WriteString(routepropertytype.GongMarshallField(stage, "NilReason"))
		initializerStatements.WriteString(routepropertytype.GongMarshallField(stage, "Type_XSD"))
		initializerStatements.WriteString(routepropertytype.GongMarshallField(stage, "Href"))
		initializerStatements.WriteString(routepropertytype.GongMarshallField(stage, "Role"))
		initializerStatements.WriteString(routepropertytype.GongMarshallField(stage, "Arcrole"))
		initializerStatements.WriteString(routepropertytype.GongMarshallField(stage, "Title"))
		initializerStatements.WriteString(routepropertytype.GongMarshallField(stage, "Show"))
		initializerStatements.WriteString(routepropertytype.GongMarshallField(stage, "Actuate"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (standardlevelcolumnpropertytype *StandardLevelColumnPropertyType) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(standardlevelcolumnpropertytype.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(standardlevelcolumnpropertytype.GongMarshallField(stage, "Owns"))
		initializerStatements.WriteString(standardlevelcolumnpropertytype.GongMarshallField(stage, "NilReason"))
		initializerStatements.WriteString(standardlevelcolumnpropertytype.GongMarshallField(stage, "Type_XSD"))
		initializerStatements.WriteString(standardlevelcolumnpropertytype.GongMarshallField(stage, "Href"))
		initializerStatements.WriteString(standardlevelcolumnpropertytype.GongMarshallField(stage, "Role"))
		initializerStatements.WriteString(standardlevelcolumnpropertytype.GongMarshallField(stage, "Arcrole"))
		initializerStatements.WriteString(standardlevelcolumnpropertytype.GongMarshallField(stage, "Title"))
		initializerStatements.WriteString(standardlevelcolumnpropertytype.GongMarshallField(stage, "Show"))
		initializerStatements.WriteString(standardlevelcolumnpropertytype.GongMarshallField(stage, "Actuate"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (surfacepropertytype *SurfacePropertyType) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(surfacepropertytype.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(surfacepropertytype.GongMarshallField(stage, "NilReason"))
		pointersInitializesStatements.WriteString(surfacepropertytype.GongMarshallField(stage, "Surface"))
		pointersInitializesStatements.WriteString(surfacepropertytype.GongMarshallField(stage, "ElevatedSurface"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (surfacetype *SurfaceType) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(surfacetype.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(surfacetype.GongMarshallField(stage, "Id"))
		initializerStatements.WriteString(surfacetype.GongMarshallField(stage, "Description"))
		initializerStatements.WriteString(surfacetype.GongMarshallField(stage, "SrsName"))
		pointersInitializesStatements.WriteString(surfacetype.GongMarshallField(stage, "Annotation"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (timesheetpropertytype *TimesheetPropertyType) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(timesheetpropertytype.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(timesheetpropertytype.GongMarshallField(stage, "NilReason"))
		pointersInitializesStatements.WriteString(timesheetpropertytype.GongMarshallField(stage, "Timesheet"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (timesheettype *TimesheetType) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(timesheettype.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(timesheettype.GongMarshallField(stage, "Id"))
		initializerStatements.WriteString(timesheettype.GongMarshallField(stage, "Description"))
		pointersInitializesStatements.WriteString(timesheettype.GongMarshallField(stage, "Annotation"))
		pointersInitializesStatements.WriteString(timesheettype.GongMarshallField(stage, "Extension"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
