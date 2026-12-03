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
	modelsPackageName := "github.com/fullstack-lang/gong/app/xsd/tests/aixm/obstacle/go/models/aixmfeatures"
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
			if geodesicstringtype.Pos != nil {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := geodesicstringtype.Pos.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Pos = %s", geodesicstringtypeIdent, targetIdent))
			}
			if geodesicstringtype.PointProperty != nil {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := geodesicstringtype.PointProperty.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.PointProperty = %s", geodesicstringtypeIdent, targetIdent))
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
			if geodesictype.Pos != nil {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := geodesictype.Pos.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Pos = %s", geodesictypeIdent, targetIdent))
			}
			if geodesictype.PointProperty != nil {
				if lastStagePtr != "GmlStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "GmlStage"
				}
				targetIdent := geodesictype.PointProperty.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.PointProperty = %s", geodesictypeIdent, targetIdent))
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
		for _, codecolourtype := range __gong__sortStageSetInstances(stage.AixmdatatypesStage.CodeColourTypes, stage.AixmdatatypesStage.CodeColourType_stagedOrder) {
			if lastStageDecl != "AixmdatatypesStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "AixmdatatypesStage"
			}
			codecolourtypeIdent := codecolourtype.GongGetIdentifier(stage.AixmdatatypesStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmdatatypes.CodeColourType{Name: %s}).Stage(stage.AixmdatatypesStage)", codecolourtypeIdent, __gong__toRawStringLiteral(codecolourtype.Name)))
			if lastStageVal != "AixmdatatypesStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "AixmdatatypesStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", codecolourtypeIdent, __gong__toRawStringLiteral(codecolourtype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", codecolourtypeIdent, __gong__toRawStringLiteral(codecolourtype.NilReason)))
			values.WriteString(fmt.Sprintf("\n\t%s.EnclosedText = %s", codecolourtypeIdent, __gong__toRawStringLiteral(codecolourtype.EnclosedText)))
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
		for _, codegroundlightingtype := range __gong__sortStageSetInstances(stage.AixmdatatypesStage.CodeGroundLightingTypes, stage.AixmdatatypesStage.CodeGroundLightingType_stagedOrder) {
			if lastStageDecl != "AixmdatatypesStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "AixmdatatypesStage"
			}
			codegroundlightingtypeIdent := codegroundlightingtype.GongGetIdentifier(stage.AixmdatatypesStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmdatatypes.CodeGroundLightingType{Name: %s}).Stage(stage.AixmdatatypesStage)", codegroundlightingtypeIdent, __gong__toRawStringLiteral(codegroundlightingtype.Name)))
			if lastStageVal != "AixmdatatypesStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "AixmdatatypesStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", codegroundlightingtypeIdent, __gong__toRawStringLiteral(codegroundlightingtype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", codegroundlightingtypeIdent, __gong__toRawStringLiteral(codegroundlightingtype.NilReason)))
			values.WriteString(fmt.Sprintf("\n\t%s.EnclosedText = %s", codegroundlightingtypeIdent, __gong__toRawStringLiteral(codegroundlightingtype.EnclosedText)))
		}
	}
	if stage.AixmdatatypesStage != nil {
		for _, codelightintensitytype := range __gong__sortStageSetInstances(stage.AixmdatatypesStage.CodeLightIntensityTypes, stage.AixmdatatypesStage.CodeLightIntensityType_stagedOrder) {
			if lastStageDecl != "AixmdatatypesStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "AixmdatatypesStage"
			}
			codelightintensitytypeIdent := codelightintensitytype.GongGetIdentifier(stage.AixmdatatypesStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmdatatypes.CodeLightIntensityType{Name: %s}).Stage(stage.AixmdatatypesStage)", codelightintensitytypeIdent, __gong__toRawStringLiteral(codelightintensitytype.Name)))
			if lastStageVal != "AixmdatatypesStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "AixmdatatypesStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", codelightintensitytypeIdent, __gong__toRawStringLiteral(codelightintensitytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", codelightintensitytypeIdent, __gong__toRawStringLiteral(codelightintensitytype.NilReason)))
			values.WriteString(fmt.Sprintf("\n\t%s.EnclosedText = %s", codelightintensitytypeIdent, __gong__toRawStringLiteral(codelightintensitytype.EnclosedText)))
		}
	}
	if stage.AixmdatatypesStage != nil {
		for _, codelightsourcetype := range __gong__sortStageSetInstances(stage.AixmdatatypesStage.CodeLightSourceTypes, stage.AixmdatatypesStage.CodeLightSourceType_stagedOrder) {
			if lastStageDecl != "AixmdatatypesStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "AixmdatatypesStage"
			}
			codelightsourcetypeIdent := codelightsourcetype.GongGetIdentifier(stage.AixmdatatypesStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmdatatypes.CodeLightSourceType{Name: %s}).Stage(stage.AixmdatatypesStage)", codelightsourcetypeIdent, __gong__toRawStringLiteral(codelightsourcetype.Name)))
			if lastStageVal != "AixmdatatypesStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "AixmdatatypesStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", codelightsourcetypeIdent, __gong__toRawStringLiteral(codelightsourcetype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", codelightsourcetypeIdent, __gong__toRawStringLiteral(codelightsourcetype.NilReason)))
			values.WriteString(fmt.Sprintf("\n\t%s.EnclosedText = %s", codelightsourcetypeIdent, __gong__toRawStringLiteral(codelightsourcetype.EnclosedText)))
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
		for _, codeobstacleareatype := range __gong__sortStageSetInstances(stage.AixmdatatypesStage.CodeObstacleAreaTypes, stage.AixmdatatypesStage.CodeObstacleAreaType_stagedOrder) {
			if lastStageDecl != "AixmdatatypesStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "AixmdatatypesStage"
			}
			codeobstacleareatypeIdent := codeobstacleareatype.GongGetIdentifier(stage.AixmdatatypesStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmdatatypes.CodeObstacleAreaType{Name: %s}).Stage(stage.AixmdatatypesStage)", codeobstacleareatypeIdent, __gong__toRawStringLiteral(codeobstacleareatype.Name)))
			if lastStageVal != "AixmdatatypesStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "AixmdatatypesStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", codeobstacleareatypeIdent, __gong__toRawStringLiteral(codeobstacleareatype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", codeobstacleareatypeIdent, __gong__toRawStringLiteral(codeobstacleareatype.NilReason)))
			values.WriteString(fmt.Sprintf("\n\t%s.EnclosedText = %s", codeobstacleareatypeIdent, __gong__toRawStringLiteral(codeobstacleareatype.EnclosedText)))
		}
	}
	if stage.AixmdatatypesStage != nil {
		for _, codeobstacleassessmentsurfacetype := range __gong__sortStageSetInstances(stage.AixmdatatypesStage.CodeObstacleAssessmentSurfaceTypes, stage.AixmdatatypesStage.CodeObstacleAssessmentSurfaceType_stagedOrder) {
			if lastStageDecl != "AixmdatatypesStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "AixmdatatypesStage"
			}
			codeobstacleassessmentsurfacetypeIdent := codeobstacleassessmentsurfacetype.GongGetIdentifier(stage.AixmdatatypesStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmdatatypes.CodeObstacleAssessmentSurfaceType{Name: %s}).Stage(stage.AixmdatatypesStage)", codeobstacleassessmentsurfacetypeIdent, __gong__toRawStringLiteral(codeobstacleassessmentsurfacetype.Name)))
			if lastStageVal != "AixmdatatypesStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "AixmdatatypesStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", codeobstacleassessmentsurfacetypeIdent, __gong__toRawStringLiteral(codeobstacleassessmentsurfacetype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", codeobstacleassessmentsurfacetypeIdent, __gong__toRawStringLiteral(codeobstacleassessmentsurfacetype.NilReason)))
			values.WriteString(fmt.Sprintf("\n\t%s.EnclosedText = %s", codeobstacleassessmentsurfacetypeIdent, __gong__toRawStringLiteral(codeobstacleassessmentsurfacetype.EnclosedText)))
		}
	}
	if stage.AixmdatatypesStage != nil {
		for _, codestatusconstructiontype := range __gong__sortStageSetInstances(stage.AixmdatatypesStage.CodeStatusConstructionTypes, stage.AixmdatatypesStage.CodeStatusConstructionType_stagedOrder) {
			if lastStageDecl != "AixmdatatypesStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "AixmdatatypesStage"
			}
			codestatusconstructiontypeIdent := codestatusconstructiontype.GongGetIdentifier(stage.AixmdatatypesStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmdatatypes.CodeStatusConstructionType{Name: %s}).Stage(stage.AixmdatatypesStage)", codestatusconstructiontypeIdent, __gong__toRawStringLiteral(codestatusconstructiontype.Name)))
			if lastStageVal != "AixmdatatypesStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "AixmdatatypesStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", codestatusconstructiontypeIdent, __gong__toRawStringLiteral(codestatusconstructiontype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", codestatusconstructiontypeIdent, __gong__toRawStringLiteral(codestatusconstructiontype.NilReason)))
			values.WriteString(fmt.Sprintf("\n\t%s.EnclosedText = %s", codestatusconstructiontypeIdent, __gong__toRawStringLiteral(codestatusconstructiontype.EnclosedText)))
		}
	}
	if stage.AixmdatatypesStage != nil {
		for _, codestatusoperationstype := range __gong__sortStageSetInstances(stage.AixmdatatypesStage.CodeStatusOperationsTypes, stage.AixmdatatypesStage.CodeStatusOperationsType_stagedOrder) {
			if lastStageDecl != "AixmdatatypesStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "AixmdatatypesStage"
			}
			codestatusoperationstypeIdent := codestatusoperationstype.GongGetIdentifier(stage.AixmdatatypesStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmdatatypes.CodeStatusOperationsType{Name: %s}).Stage(stage.AixmdatatypesStage)", codestatusoperationstypeIdent, __gong__toRawStringLiteral(codestatusoperationstype.Name)))
			if lastStageVal != "AixmdatatypesStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "AixmdatatypesStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", codestatusoperationstypeIdent, __gong__toRawStringLiteral(codestatusoperationstype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", codestatusoperationstypeIdent, __gong__toRawStringLiteral(codestatusoperationstype.NilReason)))
			values.WriteString(fmt.Sprintf("\n\t%s.EnclosedText = %s", codestatusoperationstypeIdent, __gong__toRawStringLiteral(codestatusoperationstype.EnclosedText)))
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
		for _, codeverticalstructuremarkingtype := range __gong__sortStageSetInstances(stage.AixmdatatypesStage.CodeVerticalStructureMarkingTypes, stage.AixmdatatypesStage.CodeVerticalStructureMarkingType_stagedOrder) {
			if lastStageDecl != "AixmdatatypesStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "AixmdatatypesStage"
			}
			codeverticalstructuremarkingtypeIdent := codeverticalstructuremarkingtype.GongGetIdentifier(stage.AixmdatatypesStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmdatatypes.CodeVerticalStructureMarkingType{Name: %s}).Stage(stage.AixmdatatypesStage)", codeverticalstructuremarkingtypeIdent, __gong__toRawStringLiteral(codeverticalstructuremarkingtype.Name)))
			if lastStageVal != "AixmdatatypesStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "AixmdatatypesStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", codeverticalstructuremarkingtypeIdent, __gong__toRawStringLiteral(codeverticalstructuremarkingtype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", codeverticalstructuremarkingtypeIdent, __gong__toRawStringLiteral(codeverticalstructuremarkingtype.NilReason)))
			values.WriteString(fmt.Sprintf("\n\t%s.EnclosedText = %s", codeverticalstructuremarkingtypeIdent, __gong__toRawStringLiteral(codeverticalstructuremarkingtype.EnclosedText)))
		}
	}
	if stage.AixmdatatypesStage != nil {
		for _, codeverticalstructurematerialtype := range __gong__sortStageSetInstances(stage.AixmdatatypesStage.CodeVerticalStructureMaterialTypes, stage.AixmdatatypesStage.CodeVerticalStructureMaterialType_stagedOrder) {
			if lastStageDecl != "AixmdatatypesStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "AixmdatatypesStage"
			}
			codeverticalstructurematerialtypeIdent := codeverticalstructurematerialtype.GongGetIdentifier(stage.AixmdatatypesStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmdatatypes.CodeVerticalStructureMaterialType{Name: %s}).Stage(stage.AixmdatatypesStage)", codeverticalstructurematerialtypeIdent, __gong__toRawStringLiteral(codeverticalstructurematerialtype.Name)))
			if lastStageVal != "AixmdatatypesStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "AixmdatatypesStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", codeverticalstructurematerialtypeIdent, __gong__toRawStringLiteral(codeverticalstructurematerialtype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", codeverticalstructurematerialtypeIdent, __gong__toRawStringLiteral(codeverticalstructurematerialtype.NilReason)))
			values.WriteString(fmt.Sprintf("\n\t%s.EnclosedText = %s", codeverticalstructurematerialtypeIdent, __gong__toRawStringLiteral(codeverticalstructurematerialtype.EnclosedText)))
		}
	}
	if stage.AixmdatatypesStage != nil {
		for _, codeverticalstructuretype := range __gong__sortStageSetInstances(stage.AixmdatatypesStage.CodeVerticalStructureTypes, stage.AixmdatatypesStage.CodeVerticalStructureType_stagedOrder) {
			if lastStageDecl != "AixmdatatypesStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "AixmdatatypesStage"
			}
			codeverticalstructuretypeIdent := codeverticalstructuretype.GongGetIdentifier(stage.AixmdatatypesStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmdatatypes.CodeVerticalStructureType{Name: %s}).Stage(stage.AixmdatatypesStage)", codeverticalstructuretypeIdent, __gong__toRawStringLiteral(codeverticalstructuretype.Name)))
			if lastStageVal != "AixmdatatypesStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "AixmdatatypesStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", codeverticalstructuretypeIdent, __gong__toRawStringLiteral(codeverticalstructuretype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", codeverticalstructuretypeIdent, __gong__toRawStringLiteral(codeverticalstructuretype.NilReason)))
			values.WriteString(fmt.Sprintf("\n\t%s.EnclosedText = %s", codeverticalstructuretypeIdent, __gong__toRawStringLiteral(codeverticalstructuretype.EnclosedText)))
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
		for _, textdesignatortype := range __gong__sortStageSetInstances(stage.AixmdatatypesStage.TextDesignatorTypes, stage.AixmdatatypesStage.TextDesignatorType_stagedOrder) {
			if lastStageDecl != "AixmdatatypesStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "AixmdatatypesStage"
			}
			textdesignatortypeIdent := textdesignatortype.GongGetIdentifier(stage.AixmdatatypesStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmdatatypes.TextDesignatorType{Name: %s}).Stage(stage.AixmdatatypesStage)", textdesignatortypeIdent, __gong__toRawStringLiteral(textdesignatortype.Name)))
			if lastStageVal != "AixmdatatypesStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "AixmdatatypesStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", textdesignatortypeIdent, __gong__toRawStringLiteral(textdesignatortype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", textdesignatortypeIdent, __gong__toRawStringLiteral(textdesignatortype.NilReason)))
			values.WriteString(fmt.Sprintf("\n\t%s.EnclosedText = %s", textdesignatortypeIdent, __gong__toRawStringLiteral(textdesignatortype.EnclosedText)))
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
		for _, vallightintensitytype := range __gong__sortStageSetInstances(stage.AixmdatatypesStage.ValLightIntensityTypes, stage.AixmdatatypesStage.ValLightIntensityType_stagedOrder) {
			if lastStageDecl != "AixmdatatypesStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "AixmdatatypesStage"
			}
			vallightintensitytypeIdent := vallightintensitytype.GongGetIdentifier(stage.AixmdatatypesStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmdatatypes.ValLightIntensityType{Name: %s}).Stage(stage.AixmdatatypesStage)", vallightintensitytypeIdent, __gong__toRawStringLiteral(vallightintensitytype.Name)))
			if lastStageVal != "AixmdatatypesStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "AixmdatatypesStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", vallightintensitytypeIdent, __gong__toRawStringLiteral(vallightintensitytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Uom = %s", vallightintensitytypeIdent, __gong__toRawStringLiteral(vallightintensitytype.Uom)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", vallightintensitytypeIdent, __gong__toRawStringLiteral(vallightintensitytype.NilReason)))
			values.WriteString(fmt.Sprintf("\n\t%s.EnclosedText = %s", vallightintensitytypeIdent, __gong__toRawStringLiteral(vallightintensitytype.EnclosedText)))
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
			for _, elem := range a_extension.AbstractElevatedCurveExtension {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage.AixmabstractgmlobjecttypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.AbstractElevatedCurveExtension = append(%s.AbstractElevatedCurveExtension, %s)", a_extensionIdent, a_extensionIdent, targetIdent))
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
			for _, elem := range a_extension_1.AbstractElevatedPointExtension {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage.AixmabstractgmlobjecttypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.AbstractElevatedPointExtension = append(%s.AbstractElevatedPointExtension, %s)", a_extension_1Ident, a_extension_1Ident, targetIdent))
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
			for _, elem := range a_extension_10.AbstractLightElementExtension {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage.AixmabstractgmlobjecttypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.AbstractLightElementExtension = append(%s.AbstractLightElementExtension, %s)", a_extension_10Ident, a_extension_10Ident, targetIdent))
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
			for _, elem := range a_extension_11.AbstractPropertiesWithScheduleExtension {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage.AixmabstractgmlobjecttypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.AbstractPropertiesWithScheduleExtension = append(%s.AbstractPropertiesWithScheduleExtension, %s)", a_extension_11Ident, a_extension_11Ident, targetIdent))
			}
			for _, elem := range a_extension_11.AbstractLightElementStatusExtension {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage.AixmabstractgmlobjecttypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.AbstractLightElementStatusExtension = append(%s.AbstractLightElementStatusExtension, %s)", a_extension_11Ident, a_extension_11Ident, targetIdent))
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
			for _, elem := range a_extension_12.AbstractTimesheetExtension {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage.AixmabstractgmlobjecttypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.AbstractTimesheetExtension = append(%s.AbstractTimesheetExtension, %s)", a_extension_12Ident, a_extension_12Ident, targetIdent))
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
			for _, elem := range a_extension_2.AbstractElevatedSurfaceExtension {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage.AixmabstractgmlobjecttypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.AbstractElevatedSurfaceExtension = append(%s.AbstractElevatedSurfaceExtension, %s)", a_extension_2Ident, a_extension_2Ident, targetIdent))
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
			for _, elem := range a_extension_3.AbstractAeronauticalGroundLightExtension {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage.AixmabstractgmlobjecttypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.AbstractAeronauticalGroundLightExtension = append(%s.AbstractAeronauticalGroundLightExtension, %s)", a_extension_3Ident, a_extension_3Ident, targetIdent))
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
			for _, elem := range a_extension_4.AbstractLinguisticNoteExtension {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage.AixmabstractgmlobjecttypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.AbstractLinguisticNoteExtension = append(%s.AbstractLinguisticNoteExtension, %s)", a_extension_4Ident, a_extension_4Ident, targetIdent))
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
			for _, elem := range a_extension_5.AbstractNoteExtension {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage.AixmabstractgmlobjecttypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.AbstractNoteExtension = append(%s.AbstractNoteExtension, %s)", a_extension_5Ident, a_extension_5Ident, targetIdent))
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
			for _, elem := range a_extension_6.AbstractObstacleAreaExtension {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage.AixmabstractgmlobjecttypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.AbstractObstacleAreaExtension = append(%s.AbstractObstacleAreaExtension, %s)", a_extension_6Ident, a_extension_6Ident, targetIdent))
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
			for _, elem := range a_extension_7.AbstractVerticalStructureExtension {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage.AixmabstractgmlobjecttypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.AbstractVerticalStructureExtension = append(%s.AbstractVerticalStructureExtension, %s)", a_extension_7Ident, a_extension_7Ident, targetIdent))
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
			for _, elem := range a_extension_8.AbstractPropertiesWithScheduleExtension {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage.AixmabstractgmlobjecttypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.AbstractPropertiesWithScheduleExtension = append(%s.AbstractPropertiesWithScheduleExtension, %s)", a_extension_8Ident, a_extension_8Ident, targetIdent))
			}
			for _, elem := range a_extension_8.AbstractVerticalStructureLightingStatusExtension {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage.AixmabstractgmlobjecttypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.AbstractVerticalStructureLightingStatusExtension = append(%s.AbstractVerticalStructureLightingStatusExtension, %s)", a_extension_8Ident, a_extension_8Ident, targetIdent))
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
			for _, elem := range a_extension_9.AbstractPropertiesWithScheduleExtension {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage.AixmabstractgmlobjecttypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.AbstractPropertiesWithScheduleExtension = append(%s.AbstractPropertiesWithScheduleExtension, %s)", a_extension_9Ident, a_extension_9Ident, targetIdent))
			}
			for _, elem := range a_extension_9.AbstractVerticalStructurePartExtension {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage.AixmabstractgmlobjecttypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.AbstractVerticalStructurePartExtension = append(%s.AbstractVerticalStructurePartExtension, %s)", a_extension_9Ident, a_extension_9Ident, targetIdent))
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
		for _, aeronauticalgroundlighttimeslicepropertytype := range __gong__sortStageSetInstances(stage.AeronauticalGroundLightTimeSlicePropertyTypes, stage.AeronauticalGroundLightTimeSlicePropertyType_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			aeronauticalgroundlighttimeslicepropertytypeIdent := aeronauticalgroundlighttimeslicepropertytype.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.AeronauticalGroundLightTimeSlicePropertyType{Name: %s}).Stage(stage)", aeronauticalgroundlighttimeslicepropertytypeIdent, __gong__toRawStringLiteral(aeronauticalgroundlighttimeslicepropertytype.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", aeronauticalgroundlighttimeslicepropertytypeIdent, __gong__toRawStringLiteral(aeronauticalgroundlighttimeslicepropertytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Owns = %t", aeronauticalgroundlighttimeslicepropertytypeIdent, aeronauticalgroundlighttimeslicepropertytype.Owns))
			if aeronauticalgroundlighttimeslicepropertytype.AeronauticalGroundLightTimeSlice != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := aeronauticalgroundlighttimeslicepropertytype.AeronauticalGroundLightTimeSlice.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.AeronauticalGroundLightTimeSlice = %s", aeronauticalgroundlighttimeslicepropertytypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, aeronauticalgroundlighttimeslicetype := range __gong__sortStageSetInstances(stage.AeronauticalGroundLightTimeSliceTypes, stage.AeronauticalGroundLightTimeSliceType_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			aeronauticalgroundlighttimeslicetypeIdent := aeronauticalgroundlighttimeslicetype.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.AeronauticalGroundLightTimeSliceType{Name: %s}).Stage(stage)", aeronauticalgroundlighttimeslicetypeIdent, __gong__toRawStringLiteral(aeronauticalgroundlighttimeslicetype.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", aeronauticalgroundlighttimeslicetypeIdent, __gong__toRawStringLiteral(aeronauticalgroundlighttimeslicetype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", aeronauticalgroundlighttimeslicetypeIdent, __gong__toRawStringLiteral(aeronauticalgroundlighttimeslicetype.Id)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", aeronauticalgroundlighttimeslicetypeIdent, __gong__toRawStringLiteral(aeronauticalgroundlighttimeslicetype.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.Interpretation = %s", aeronauticalgroundlighttimeslicetypeIdent, __gong__toRawStringLiteral(aeronauticalgroundlighttimeslicetype.Interpretation)))
			values.WriteString(fmt.Sprintf("\n\t%s.SequenceNumber = %d", aeronauticalgroundlighttimeslicetypeIdent, aeronauticalgroundlighttimeslicetype.SequenceNumber))
			values.WriteString(fmt.Sprintf("\n\t%s.CorrectionNumber = %d", aeronauticalgroundlighttimeslicetypeIdent, aeronauticalgroundlighttimeslicetype.CorrectionNumber))
			if aeronauticalgroundlighttimeslicetype.Identifier != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := aeronauticalgroundlighttimeslicetype.Identifier.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", aeronauticalgroundlighttimeslicetypeIdent, targetIdent))
			}
			for _, elem := range aeronauticalgroundlighttimeslicetype.NameXSD {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.NameXSD = append(%s.NameXSD, %s)", aeronauticalgroundlighttimeslicetypeIdent, aeronauticalgroundlighttimeslicetypeIdent, targetIdent))
			}
			if aeronauticalgroundlighttimeslicetype.ValidTime != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := aeronauticalgroundlighttimeslicetype.ValidTime.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ValidTime = %s", aeronauticalgroundlighttimeslicetypeIdent, targetIdent))
			}
			if aeronauticalgroundlighttimeslicetype.TimeSliceMetadata != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := aeronauticalgroundlighttimeslicetype.TimeSliceMetadata.GongGetIdentifier(stage.AixmabstractgmlobjecttypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.TimeSliceMetadata = %s", aeronauticalgroundlighttimeslicetypeIdent, targetIdent))
			}
			if aeronauticalgroundlighttimeslicetype.FeatureLifetime != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := aeronauticalgroundlighttimeslicetype.FeatureLifetime.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.FeatureLifetime = %s", aeronauticalgroundlighttimeslicetypeIdent, targetIdent))
			}
			if aeronauticalgroundlighttimeslicetype.Type_XSD != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := aeronauticalgroundlighttimeslicetype.Type_XSD.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Type_XSD = %s", aeronauticalgroundlighttimeslicetypeIdent, targetIdent))
			}
			if aeronauticalgroundlighttimeslicetype.Colour != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := aeronauticalgroundlighttimeslicetype.Colour.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Colour = %s", aeronauticalgroundlighttimeslicetypeIdent, targetIdent))
			}
			if aeronauticalgroundlighttimeslicetype.Flashing != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := aeronauticalgroundlighttimeslicetype.Flashing.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Flashing = %s", aeronauticalgroundlighttimeslicetypeIdent, targetIdent))
			}
			if aeronauticalgroundlighttimeslicetype.StructureBeacon != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := aeronauticalgroundlighttimeslicetype.StructureBeacon.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.StructureBeacon = %s", aeronauticalgroundlighttimeslicetypeIdent, targetIdent))
			}
			if aeronauticalgroundlighttimeslicetype.AerodromeBeacon != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := aeronauticalgroundlighttimeslicetype.AerodromeBeacon.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.AerodromeBeacon = %s", aeronauticalgroundlighttimeslicetypeIdent, targetIdent))
			}
			if aeronauticalgroundlighttimeslicetype.Location != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := aeronauticalgroundlighttimeslicetype.Location.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Location = %s", aeronauticalgroundlighttimeslicetypeIdent, targetIdent))
			}
			for _, elem := range aeronauticalgroundlighttimeslicetype.Annotation {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Annotation = append(%s.Annotation, %s)", aeronauticalgroundlighttimeslicetypeIdent, aeronauticalgroundlighttimeslicetypeIdent, targetIdent))
			}
			for _, elem := range aeronauticalgroundlighttimeslicetype.Extension {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Extension = append(%s.Extension, %s)", aeronauticalgroundlighttimeslicetypeIdent, aeronauticalgroundlighttimeslicetypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, aeronauticalgroundlighttype := range __gong__sortStageSetInstances(stage.AeronauticalGroundLightTypes, stage.AeronauticalGroundLightType_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			aeronauticalgroundlighttypeIdent := aeronauticalgroundlighttype.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.AeronauticalGroundLightType{Name: %s}).Stage(stage)", aeronauticalgroundlighttypeIdent, __gong__toRawStringLiteral(aeronauticalgroundlighttype.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", aeronauticalgroundlighttypeIdent, __gong__toRawStringLiteral(aeronauticalgroundlighttype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", aeronauticalgroundlighttypeIdent, __gong__toRawStringLiteral(aeronauticalgroundlighttype.Id)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", aeronauticalgroundlighttypeIdent, __gong__toRawStringLiteral(aeronauticalgroundlighttype.Description)))
			if aeronauticalgroundlighttype.Identifier != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := aeronauticalgroundlighttype.Identifier.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", aeronauticalgroundlighttypeIdent, targetIdent))
			}
			for _, elem := range aeronauticalgroundlighttype.NameXSD {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.NameXSD = append(%s.NameXSD, %s)", aeronauticalgroundlighttypeIdent, aeronauticalgroundlighttypeIdent, targetIdent))
			}
			if aeronauticalgroundlighttype.BoundedBy != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := aeronauticalgroundlighttype.BoundedBy.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.BoundedBy = %s", aeronauticalgroundlighttypeIdent, targetIdent))
			}
			if aeronauticalgroundlighttype.FeatureMetadata != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := aeronauticalgroundlighttype.FeatureMetadata.GongGetIdentifier(stage.AixmabstractgmlobjecttypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.FeatureMetadata = %s", aeronauticalgroundlighttypeIdent, targetIdent))
			}
			for _, elem := range aeronauticalgroundlighttype.TimeSlice {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.TimeSlice = append(%s.TimeSlice, %s)", aeronauticalgroundlighttypeIdent, aeronauticalgroundlighttypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, airportheliportpropertytype := range __gong__sortStageSetInstances(stage.AirportHeliportPropertyTypes, stage.AirportHeliportPropertyType_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			airportheliportpropertytypeIdent := airportheliportpropertytype.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.AirportHeliportPropertyType{Name: %s}).Stage(stage)", airportheliportpropertytypeIdent, __gong__toRawStringLiteral(airportheliportpropertytype.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", airportheliportpropertytypeIdent, __gong__toRawStringLiteral(airportheliportpropertytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Owns = %t", airportheliportpropertytypeIdent, airportheliportpropertytype.Owns))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", airportheliportpropertytypeIdent, __gong__toRawStringLiteral(airportheliportpropertytype.NilReason)))
			values.WriteString(fmt.Sprintf("\n\t%s.Type_XSD = %s", airportheliportpropertytypeIdent, __gong__toRawStringLiteral(airportheliportpropertytype.Type_XSD)))
			values.WriteString(fmt.Sprintf("\n\t%s.Href = %s", airportheliportpropertytypeIdent, __gong__toRawStringLiteral(airportheliportpropertytype.Href)))
			values.WriteString(fmt.Sprintf("\n\t%s.Role = %s", airportheliportpropertytypeIdent, __gong__toRawStringLiteral(airportheliportpropertytype.Role)))
			values.WriteString(fmt.Sprintf("\n\t%s.Arcrole = %s", airportheliportpropertytypeIdent, __gong__toRawStringLiteral(airportheliportpropertytype.Arcrole)))
			values.WriteString(fmt.Sprintf("\n\t%s.Title = %s", airportheliportpropertytypeIdent, __gong__toRawStringLiteral(airportheliportpropertytype.Title)))
			values.WriteString(fmt.Sprintf("\n\t%s.Show = %s", airportheliportpropertytypeIdent, __gong__toRawStringLiteral(airportheliportpropertytype.Show)))
			values.WriteString(fmt.Sprintf("\n\t%s.Actuate = %s", airportheliportpropertytypeIdent, __gong__toRawStringLiteral(airportheliportpropertytype.Actuate)))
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
		for _, elevatedcurvepropertytype := range __gong__sortStageSetInstances(stage.ElevatedCurvePropertyTypes, stage.ElevatedCurvePropertyType_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			elevatedcurvepropertytypeIdent := elevatedcurvepropertytype.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.ElevatedCurvePropertyType{Name: %s}).Stage(stage)", elevatedcurvepropertytypeIdent, __gong__toRawStringLiteral(elevatedcurvepropertytype.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", elevatedcurvepropertytypeIdent, __gong__toRawStringLiteral(elevatedcurvepropertytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", elevatedcurvepropertytypeIdent, __gong__toRawStringLiteral(elevatedcurvepropertytype.NilReason)))
			if elevatedcurvepropertytype.ElevatedCurve != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elevatedcurvepropertytype.ElevatedCurve.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ElevatedCurve = %s", elevatedcurvepropertytypeIdent, targetIdent))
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
		for _, elevatedpointpropertytype := range __gong__sortStageSetInstances(stage.ElevatedPointPropertyTypes, stage.ElevatedPointPropertyType_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			elevatedpointpropertytypeIdent := elevatedpointpropertytype.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.ElevatedPointPropertyType{Name: %s}).Stage(stage)", elevatedpointpropertytypeIdent, __gong__toRawStringLiteral(elevatedpointpropertytype.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", elevatedpointpropertytypeIdent, __gong__toRawStringLiteral(elevatedpointpropertytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", elevatedpointpropertytypeIdent, __gong__toRawStringLiteral(elevatedpointpropertytype.NilReason)))
			if elevatedpointpropertytype.ElevatedPoint != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elevatedpointpropertytype.ElevatedPoint.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ElevatedPoint = %s", elevatedpointpropertytypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, elevatedpointtype := range __gong__sortStageSetInstances(stage.ElevatedPointTypes, stage.ElevatedPointType_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			elevatedpointtypeIdent := elevatedpointtype.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.ElevatedPointType{Name: %s}).Stage(stage)", elevatedpointtypeIdent, __gong__toRawStringLiteral(elevatedpointtype.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", elevatedpointtypeIdent, __gong__toRawStringLiteral(elevatedpointtype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", elevatedpointtypeIdent, __gong__toRawStringLiteral(elevatedpointtype.Id)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", elevatedpointtypeIdent, __gong__toRawStringLiteral(elevatedpointtype.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.SrsName = %s", elevatedpointtypeIdent, __gong__toRawStringLiteral(elevatedpointtype.SrsName)))
			if elevatedpointtype.Identifier != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elevatedpointtype.Identifier.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", elevatedpointtypeIdent, targetIdent))
			}
			for _, elem := range elevatedpointtype.NameXSD {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.NameXSD = append(%s.NameXSD, %s)", elevatedpointtypeIdent, elevatedpointtypeIdent, targetIdent))
			}
			if elevatedpointtype.Pos != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elevatedpointtype.Pos.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Pos = %s", elevatedpointtypeIdent, targetIdent))
			}
			if elevatedpointtype.HorizontalAccuracy != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elevatedpointtype.HorizontalAccuracy.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.HorizontalAccuracy = %s", elevatedpointtypeIdent, targetIdent))
			}
			for _, elem := range elevatedpointtype.Annotation {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Annotation = append(%s.Annotation, %s)", elevatedpointtypeIdent, elevatedpointtypeIdent, targetIdent))
			}
			if elevatedpointtype.Elevation != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elevatedpointtype.Elevation.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Elevation = %s", elevatedpointtypeIdent, targetIdent))
			}
			if elevatedpointtype.GeoidUndulation != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elevatedpointtype.GeoidUndulation.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.GeoidUndulation = %s", elevatedpointtypeIdent, targetIdent))
			}
			if elevatedpointtype.VerticalDatum != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elevatedpointtype.VerticalDatum.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.VerticalDatum = %s", elevatedpointtypeIdent, targetIdent))
			}
			if elevatedpointtype.VerticalAccuracy != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elevatedpointtype.VerticalAccuracy.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.VerticalAccuracy = %s", elevatedpointtypeIdent, targetIdent))
			}
			for _, elem := range elevatedpointtype.Extension {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Extension = append(%s.Extension, %s)", elevatedpointtypeIdent, elevatedpointtypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, elevatedsurfacepropertytype := range __gong__sortStageSetInstances(stage.ElevatedSurfacePropertyTypes, stage.ElevatedSurfacePropertyType_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			elevatedsurfacepropertytypeIdent := elevatedsurfacepropertytype.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.ElevatedSurfacePropertyType{Name: %s}).Stage(stage)", elevatedsurfacepropertytypeIdent, __gong__toRawStringLiteral(elevatedsurfacepropertytype.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", elevatedsurfacepropertytypeIdent, __gong__toRawStringLiteral(elevatedsurfacepropertytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", elevatedsurfacepropertytypeIdent, __gong__toRawStringLiteral(elevatedsurfacepropertytype.NilReason)))
			if elevatedsurfacepropertytype.ElevatedSurface != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elevatedsurfacepropertytype.ElevatedSurface.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ElevatedSurface = %s", elevatedsurfacepropertytypeIdent, targetIdent))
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
		for _, groundlightsystempropertytype := range __gong__sortStageSetInstances(stage.GroundLightSystemPropertyTypes, stage.GroundLightSystemPropertyType_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			groundlightsystempropertytypeIdent := groundlightsystempropertytype.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.GroundLightSystemPropertyType{Name: %s}).Stage(stage)", groundlightsystempropertytypeIdent, __gong__toRawStringLiteral(groundlightsystempropertytype.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", groundlightsystempropertytypeIdent, __gong__toRawStringLiteral(groundlightsystempropertytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Owns = %t", groundlightsystempropertytypeIdent, groundlightsystempropertytype.Owns))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", groundlightsystempropertytypeIdent, __gong__toRawStringLiteral(groundlightsystempropertytype.NilReason)))
			values.WriteString(fmt.Sprintf("\n\t%s.Type_XSD = %s", groundlightsystempropertytypeIdent, __gong__toRawStringLiteral(groundlightsystempropertytype.Type_XSD)))
			values.WriteString(fmt.Sprintf("\n\t%s.Href = %s", groundlightsystempropertytypeIdent, __gong__toRawStringLiteral(groundlightsystempropertytype.Href)))
			values.WriteString(fmt.Sprintf("\n\t%s.Role = %s", groundlightsystempropertytypeIdent, __gong__toRawStringLiteral(groundlightsystempropertytype.Role)))
			values.WriteString(fmt.Sprintf("\n\t%s.Arcrole = %s", groundlightsystempropertytypeIdent, __gong__toRawStringLiteral(groundlightsystempropertytype.Arcrole)))
			values.WriteString(fmt.Sprintf("\n\t%s.Title = %s", groundlightsystempropertytypeIdent, __gong__toRawStringLiteral(groundlightsystempropertytype.Title)))
			values.WriteString(fmt.Sprintf("\n\t%s.Show = %s", groundlightsystempropertytypeIdent, __gong__toRawStringLiteral(groundlightsystempropertytype.Show)))
			values.WriteString(fmt.Sprintf("\n\t%s.Actuate = %s", groundlightsystempropertytypeIdent, __gong__toRawStringLiteral(groundlightsystempropertytype.Actuate)))
		}
	}
	if stage != nil {
		for _, lightelementpropertytype := range __gong__sortStageSetInstances(stage.LightElementPropertyTypes, stage.LightElementPropertyType_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			lightelementpropertytypeIdent := lightelementpropertytype.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.LightElementPropertyType{Name: %s}).Stage(stage)", lightelementpropertytypeIdent, __gong__toRawStringLiteral(lightelementpropertytype.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", lightelementpropertytypeIdent, __gong__toRawStringLiteral(lightelementpropertytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", lightelementpropertytypeIdent, __gong__toRawStringLiteral(lightelementpropertytype.NilReason)))
			if lightelementpropertytype.LightElement != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := lightelementpropertytype.LightElement.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.LightElement = %s", lightelementpropertytypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, lightelementstatuspropertytype := range __gong__sortStageSetInstances(stage.LightElementStatusPropertyTypes, stage.LightElementStatusPropertyType_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			lightelementstatuspropertytypeIdent := lightelementstatuspropertytype.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.LightElementStatusPropertyType{Name: %s}).Stage(stage)", lightelementstatuspropertytypeIdent, __gong__toRawStringLiteral(lightelementstatuspropertytype.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", lightelementstatuspropertytypeIdent, __gong__toRawStringLiteral(lightelementstatuspropertytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", lightelementstatuspropertytypeIdent, __gong__toRawStringLiteral(lightelementstatuspropertytype.NilReason)))
			if lightelementstatuspropertytype.LightElementStatus != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := lightelementstatuspropertytype.LightElementStatus.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.LightElementStatus = %s", lightelementstatuspropertytypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, lightelementstatustype := range __gong__sortStageSetInstances(stage.LightElementStatusTypes, stage.LightElementStatusType_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			lightelementstatustypeIdent := lightelementstatustype.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.LightElementStatusType{Name: %s}).Stage(stage)", lightelementstatustypeIdent, __gong__toRawStringLiteral(lightelementstatustype.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", lightelementstatustypeIdent, __gong__toRawStringLiteral(lightelementstatustype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", lightelementstatustypeIdent, __gong__toRawStringLiteral(lightelementstatustype.Id)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", lightelementstatustypeIdent, __gong__toRawStringLiteral(lightelementstatustype.Description)))
			if lightelementstatustype.Identifier != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := lightelementstatustype.Identifier.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", lightelementstatustypeIdent, targetIdent))
			}
			for _, elem := range lightelementstatustype.NameXSD {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.NameXSD = append(%s.NameXSD, %s)", lightelementstatustypeIdent, lightelementstatustypeIdent, targetIdent))
			}
			for _, elem := range lightelementstatustype.TimeInterval {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.TimeInterval = append(%s.TimeInterval, %s)", lightelementstatustypeIdent, lightelementstatustypeIdent, targetIdent))
			}
			for _, elem := range lightelementstatustype.Annotation {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Annotation = append(%s.Annotation, %s)", lightelementstatustypeIdent, lightelementstatustypeIdent, targetIdent))
			}
			for _, elem := range lightelementstatustype.SpecialDateAuthority {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.SpecialDateAuthority = append(%s.SpecialDateAuthority, %s)", lightelementstatustypeIdent, lightelementstatustypeIdent, targetIdent))
			}
			if lightelementstatustype.Status != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := lightelementstatustype.Status.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Status = %s", lightelementstatustypeIdent, targetIdent))
			}
			for _, elem := range lightelementstatustype.Extension {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Extension = append(%s.Extension, %s)", lightelementstatustypeIdent, lightelementstatustypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, lightelementtype := range __gong__sortStageSetInstances(stage.LightElementTypes, stage.LightElementType_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			lightelementtypeIdent := lightelementtype.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.LightElementType{Name: %s}).Stage(stage)", lightelementtypeIdent, __gong__toRawStringLiteral(lightelementtype.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", lightelementtypeIdent, __gong__toRawStringLiteral(lightelementtype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", lightelementtypeIdent, __gong__toRawStringLiteral(lightelementtype.Id)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", lightelementtypeIdent, __gong__toRawStringLiteral(lightelementtype.Description)))
			if lightelementtype.Identifier != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := lightelementtype.Identifier.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", lightelementtypeIdent, targetIdent))
			}
			for _, elem := range lightelementtype.NameXSD {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.NameXSD = append(%s.NameXSD, %s)", lightelementtypeIdent, lightelementtypeIdent, targetIdent))
			}
			if lightelementtype.Colour != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := lightelementtype.Colour.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Colour = %s", lightelementtypeIdent, targetIdent))
			}
			if lightelementtype.IntensityLevel != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := lightelementtype.IntensityLevel.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.IntensityLevel = %s", lightelementtypeIdent, targetIdent))
			}
			if lightelementtype.Intensity != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := lightelementtype.Intensity.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Intensity = %s", lightelementtypeIdent, targetIdent))
			}
			if lightelementtype.Type_XSD != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := lightelementtype.Type_XSD.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Type_XSD = %s", lightelementtypeIdent, targetIdent))
			}
			if lightelementtype.Location != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := lightelementtype.Location.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Location = %s", lightelementtypeIdent, targetIdent))
			}
			for _, elem := range lightelementtype.Annotation {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Annotation = append(%s.Annotation, %s)", lightelementtypeIdent, lightelementtypeIdent, targetIdent))
			}
			for _, elem := range lightelementtype.Availability {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Availability = append(%s.Availability, %s)", lightelementtypeIdent, lightelementtypeIdent, targetIdent))
			}
			for _, elem := range lightelementtype.Extension {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Extension = append(%s.Extension, %s)", lightelementtypeIdent, lightelementtypeIdent, targetIdent))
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
		for _, markerbeaconpropertytype := range __gong__sortStageSetInstances(stage.MarkerBeaconPropertyTypes, stage.MarkerBeaconPropertyType_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			markerbeaconpropertytypeIdent := markerbeaconpropertytype.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.MarkerBeaconPropertyType{Name: %s}).Stage(stage)", markerbeaconpropertytypeIdent, __gong__toRawStringLiteral(markerbeaconpropertytype.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", markerbeaconpropertytypeIdent, __gong__toRawStringLiteral(markerbeaconpropertytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Owns = %t", markerbeaconpropertytypeIdent, markerbeaconpropertytype.Owns))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", markerbeaconpropertytypeIdent, __gong__toRawStringLiteral(markerbeaconpropertytype.NilReason)))
			values.WriteString(fmt.Sprintf("\n\t%s.Type_XSD = %s", markerbeaconpropertytypeIdent, __gong__toRawStringLiteral(markerbeaconpropertytype.Type_XSD)))
			values.WriteString(fmt.Sprintf("\n\t%s.Href = %s", markerbeaconpropertytypeIdent, __gong__toRawStringLiteral(markerbeaconpropertytype.Href)))
			values.WriteString(fmt.Sprintf("\n\t%s.Role = %s", markerbeaconpropertytypeIdent, __gong__toRawStringLiteral(markerbeaconpropertytype.Role)))
			values.WriteString(fmt.Sprintf("\n\t%s.Arcrole = %s", markerbeaconpropertytypeIdent, __gong__toRawStringLiteral(markerbeaconpropertytype.Arcrole)))
			values.WriteString(fmt.Sprintf("\n\t%s.Title = %s", markerbeaconpropertytypeIdent, __gong__toRawStringLiteral(markerbeaconpropertytype.Title)))
			values.WriteString(fmt.Sprintf("\n\t%s.Show = %s", markerbeaconpropertytypeIdent, __gong__toRawStringLiteral(markerbeaconpropertytype.Show)))
			values.WriteString(fmt.Sprintf("\n\t%s.Actuate = %s", markerbeaconpropertytypeIdent, __gong__toRawStringLiteral(markerbeaconpropertytype.Actuate)))
		}
	}
	if stage != nil {
		for _, navaidequipmentpropertytype := range __gong__sortStageSetInstances(stage.NavaidEquipmentPropertyTypes, stage.NavaidEquipmentPropertyType_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			navaidequipmentpropertytypeIdent := navaidequipmentpropertytype.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.NavaidEquipmentPropertyType{Name: %s}).Stage(stage)", navaidequipmentpropertytypeIdent, __gong__toRawStringLiteral(navaidequipmentpropertytype.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", navaidequipmentpropertytypeIdent, __gong__toRawStringLiteral(navaidequipmentpropertytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Owns = %t", navaidequipmentpropertytypeIdent, navaidequipmentpropertytype.Owns))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", navaidequipmentpropertytypeIdent, __gong__toRawStringLiteral(navaidequipmentpropertytype.NilReason)))
			values.WriteString(fmt.Sprintf("\n\t%s.Type_XSD = %s", navaidequipmentpropertytypeIdent, __gong__toRawStringLiteral(navaidequipmentpropertytype.Type_XSD)))
			values.WriteString(fmt.Sprintf("\n\t%s.Href = %s", navaidequipmentpropertytypeIdent, __gong__toRawStringLiteral(navaidequipmentpropertytype.Href)))
			values.WriteString(fmt.Sprintf("\n\t%s.Role = %s", navaidequipmentpropertytypeIdent, __gong__toRawStringLiteral(navaidequipmentpropertytype.Role)))
			values.WriteString(fmt.Sprintf("\n\t%s.Arcrole = %s", navaidequipmentpropertytypeIdent, __gong__toRawStringLiteral(navaidequipmentpropertytype.Arcrole)))
			values.WriteString(fmt.Sprintf("\n\t%s.Title = %s", navaidequipmentpropertytypeIdent, __gong__toRawStringLiteral(navaidequipmentpropertytype.Title)))
			values.WriteString(fmt.Sprintf("\n\t%s.Show = %s", navaidequipmentpropertytypeIdent, __gong__toRawStringLiteral(navaidequipmentpropertytype.Show)))
			values.WriteString(fmt.Sprintf("\n\t%s.Actuate = %s", navaidequipmentpropertytypeIdent, __gong__toRawStringLiteral(navaidequipmentpropertytype.Actuate)))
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
		for _, obstacleareatimeslicepropertytype := range __gong__sortStageSetInstances(stage.ObstacleAreaTimeSlicePropertyTypes, stage.ObstacleAreaTimeSlicePropertyType_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			obstacleareatimeslicepropertytypeIdent := obstacleareatimeslicepropertytype.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.ObstacleAreaTimeSlicePropertyType{Name: %s}).Stage(stage)", obstacleareatimeslicepropertytypeIdent, __gong__toRawStringLiteral(obstacleareatimeslicepropertytype.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", obstacleareatimeslicepropertytypeIdent, __gong__toRawStringLiteral(obstacleareatimeslicepropertytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Owns = %t", obstacleareatimeslicepropertytypeIdent, obstacleareatimeslicepropertytype.Owns))
			if obstacleareatimeslicepropertytype.ObstacleAreaTimeSlice != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := obstacleareatimeslicepropertytype.ObstacleAreaTimeSlice.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ObstacleAreaTimeSlice = %s", obstacleareatimeslicepropertytypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, obstacleareatimeslicetype := range __gong__sortStageSetInstances(stage.ObstacleAreaTimeSliceTypes, stage.ObstacleAreaTimeSliceType_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			obstacleareatimeslicetypeIdent := obstacleareatimeslicetype.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.ObstacleAreaTimeSliceType{Name: %s}).Stage(stage)", obstacleareatimeslicetypeIdent, __gong__toRawStringLiteral(obstacleareatimeslicetype.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", obstacleareatimeslicetypeIdent, __gong__toRawStringLiteral(obstacleareatimeslicetype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", obstacleareatimeslicetypeIdent, __gong__toRawStringLiteral(obstacleareatimeslicetype.Id)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", obstacleareatimeslicetypeIdent, __gong__toRawStringLiteral(obstacleareatimeslicetype.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.Interpretation = %s", obstacleareatimeslicetypeIdent, __gong__toRawStringLiteral(obstacleareatimeslicetype.Interpretation)))
			values.WriteString(fmt.Sprintf("\n\t%s.SequenceNumber = %d", obstacleareatimeslicetypeIdent, obstacleareatimeslicetype.SequenceNumber))
			values.WriteString(fmt.Sprintf("\n\t%s.CorrectionNumber = %d", obstacleareatimeslicetypeIdent, obstacleareatimeslicetype.CorrectionNumber))
			if obstacleareatimeslicetype.Identifier != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := obstacleareatimeslicetype.Identifier.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", obstacleareatimeslicetypeIdent, targetIdent))
			}
			for _, elem := range obstacleareatimeslicetype.NameXSD {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.NameXSD = append(%s.NameXSD, %s)", obstacleareatimeslicetypeIdent, obstacleareatimeslicetypeIdent, targetIdent))
			}
			if obstacleareatimeslicetype.ValidTime != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := obstacleareatimeslicetype.ValidTime.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ValidTime = %s", obstacleareatimeslicetypeIdent, targetIdent))
			}
			if obstacleareatimeslicetype.TimeSliceMetadata != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := obstacleareatimeslicetype.TimeSliceMetadata.GongGetIdentifier(stage.AixmabstractgmlobjecttypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.TimeSliceMetadata = %s", obstacleareatimeslicetypeIdent, targetIdent))
			}
			if obstacleareatimeslicetype.FeatureLifetime != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := obstacleareatimeslicetype.FeatureLifetime.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.FeatureLifetime = %s", obstacleareatimeslicetypeIdent, targetIdent))
			}
			if obstacleareatimeslicetype.Type_XSD != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := obstacleareatimeslicetype.Type_XSD.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Type_XSD = %s", obstacleareatimeslicetypeIdent, targetIdent))
			}
			if obstacleareatimeslicetype.ObstructionIdSurfaceCondition != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := obstacleareatimeslicetype.ObstructionIdSurfaceCondition.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ObstructionIdSurfaceCondition = %s", obstacleareatimeslicetypeIdent, targetIdent))
			}
			if obstacleareatimeslicetype.Reference_ownerOrganisation != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := obstacleareatimeslicetype.Reference_ownerOrganisation.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Reference_ownerOrganisation = %s", obstacleareatimeslicetypeIdent, targetIdent))
			}
			if obstacleareatimeslicetype.Reference_ownerRunway != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := obstacleareatimeslicetype.Reference_ownerRunway.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Reference_ownerRunway = %s", obstacleareatimeslicetypeIdent, targetIdent))
			}
			if obstacleareatimeslicetype.Reference_ownerAirport != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := obstacleareatimeslicetype.Reference_ownerAirport.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Reference_ownerAirport = %s", obstacleareatimeslicetypeIdent, targetIdent))
			}
			if obstacleareatimeslicetype.SurfaceExtent != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := obstacleareatimeslicetype.SurfaceExtent.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.SurfaceExtent = %s", obstacleareatimeslicetypeIdent, targetIdent))
			}
			for _, elem := range obstacleareatimeslicetype.Obstacle {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Obstacle = append(%s.Obstacle, %s)", obstacleareatimeslicetypeIdent, obstacleareatimeslicetypeIdent, targetIdent))
			}
			for _, elem := range obstacleareatimeslicetype.Annotation {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Annotation = append(%s.Annotation, %s)", obstacleareatimeslicetypeIdent, obstacleareatimeslicetypeIdent, targetIdent))
			}
			for _, elem := range obstacleareatimeslicetype.Extension {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Extension = append(%s.Extension, %s)", obstacleareatimeslicetypeIdent, obstacleareatimeslicetypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, obstacleareatype := range __gong__sortStageSetInstances(stage.ObstacleAreaTypes, stage.ObstacleAreaType_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			obstacleareatypeIdent := obstacleareatype.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.ObstacleAreaType{Name: %s}).Stage(stage)", obstacleareatypeIdent, __gong__toRawStringLiteral(obstacleareatype.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", obstacleareatypeIdent, __gong__toRawStringLiteral(obstacleareatype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", obstacleareatypeIdent, __gong__toRawStringLiteral(obstacleareatype.Id)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", obstacleareatypeIdent, __gong__toRawStringLiteral(obstacleareatype.Description)))
			if obstacleareatype.Identifier != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := obstacleareatype.Identifier.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", obstacleareatypeIdent, targetIdent))
			}
			for _, elem := range obstacleareatype.NameXSD {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.NameXSD = append(%s.NameXSD, %s)", obstacleareatypeIdent, obstacleareatypeIdent, targetIdent))
			}
			if obstacleareatype.BoundedBy != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := obstacleareatype.BoundedBy.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.BoundedBy = %s", obstacleareatypeIdent, targetIdent))
			}
			if obstacleareatype.FeatureMetadata != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := obstacleareatype.FeatureMetadata.GongGetIdentifier(stage.AixmabstractgmlobjecttypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.FeatureMetadata = %s", obstacleareatypeIdent, targetIdent))
			}
			for _, elem := range obstacleareatype.TimeSlice {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.TimeSlice = append(%s.TimeSlice, %s)", obstacleareatypeIdent, obstacleareatypeIdent, targetIdent))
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
		for _, passengerservicepropertytype := range __gong__sortStageSetInstances(stage.PassengerServicePropertyTypes, stage.PassengerServicePropertyType_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			passengerservicepropertytypeIdent := passengerservicepropertytype.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.PassengerServicePropertyType{Name: %s}).Stage(stage)", passengerservicepropertytypeIdent, __gong__toRawStringLiteral(passengerservicepropertytype.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", passengerservicepropertytypeIdent, __gong__toRawStringLiteral(passengerservicepropertytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Owns = %t", passengerservicepropertytypeIdent, passengerservicepropertytype.Owns))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", passengerservicepropertytypeIdent, __gong__toRawStringLiteral(passengerservicepropertytype.NilReason)))
			values.WriteString(fmt.Sprintf("\n\t%s.Type_XSD = %s", passengerservicepropertytypeIdent, __gong__toRawStringLiteral(passengerservicepropertytype.Type_XSD)))
			values.WriteString(fmt.Sprintf("\n\t%s.Href = %s", passengerservicepropertytypeIdent, __gong__toRawStringLiteral(passengerservicepropertytype.Href)))
			values.WriteString(fmt.Sprintf("\n\t%s.Role = %s", passengerservicepropertytypeIdent, __gong__toRawStringLiteral(passengerservicepropertytype.Role)))
			values.WriteString(fmt.Sprintf("\n\t%s.Arcrole = %s", passengerservicepropertytypeIdent, __gong__toRawStringLiteral(passengerservicepropertytype.Arcrole)))
			values.WriteString(fmt.Sprintf("\n\t%s.Title = %s", passengerservicepropertytypeIdent, __gong__toRawStringLiteral(passengerservicepropertytype.Title)))
			values.WriteString(fmt.Sprintf("\n\t%s.Show = %s", passengerservicepropertytypeIdent, __gong__toRawStringLiteral(passengerservicepropertytype.Show)))
			values.WriteString(fmt.Sprintf("\n\t%s.Actuate = %s", passengerservicepropertytypeIdent, __gong__toRawStringLiteral(passengerservicepropertytype.Actuate)))
		}
	}
	if stage != nil {
		for _, pointtype := range __gong__sortStageSetInstances(stage.PointTypes, stage.PointType_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			pointtypeIdent := pointtype.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.PointType{Name: %s}).Stage(stage)", pointtypeIdent, __gong__toRawStringLiteral(pointtype.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", pointtypeIdent, __gong__toRawStringLiteral(pointtype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", pointtypeIdent, __gong__toRawStringLiteral(pointtype.Id)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", pointtypeIdent, __gong__toRawStringLiteral(pointtype.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.SrsName = %s", pointtypeIdent, __gong__toRawStringLiteral(pointtype.SrsName)))
			if pointtype.Identifier != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := pointtype.Identifier.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", pointtypeIdent, targetIdent))
			}
			for _, elem := range pointtype.NameXSD {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.NameXSD = append(%s.NameXSD, %s)", pointtypeIdent, pointtypeIdent, targetIdent))
			}
			if pointtype.Pos != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := pointtype.Pos.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Pos = %s", pointtypeIdent, targetIdent))
			}
			if pointtype.HorizontalAccuracy != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := pointtype.HorizontalAccuracy.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.HorizontalAccuracy = %s", pointtypeIdent, targetIdent))
			}
			for _, elem := range pointtype.Annotation {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Annotation = append(%s.Annotation, %s)", pointtypeIdent, pointtypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, runwaydirectionpropertytype := range __gong__sortStageSetInstances(stage.RunwayDirectionPropertyTypes, stage.RunwayDirectionPropertyType_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			runwaydirectionpropertytypeIdent := runwaydirectionpropertytype.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.RunwayDirectionPropertyType{Name: %s}).Stage(stage)", runwaydirectionpropertytypeIdent, __gong__toRawStringLiteral(runwaydirectionpropertytype.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", runwaydirectionpropertytypeIdent, __gong__toRawStringLiteral(runwaydirectionpropertytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Owns = %t", runwaydirectionpropertytypeIdent, runwaydirectionpropertytype.Owns))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", runwaydirectionpropertytypeIdent, __gong__toRawStringLiteral(runwaydirectionpropertytype.NilReason)))
			values.WriteString(fmt.Sprintf("\n\t%s.Type_XSD = %s", runwaydirectionpropertytypeIdent, __gong__toRawStringLiteral(runwaydirectionpropertytype.Type_XSD)))
			values.WriteString(fmt.Sprintf("\n\t%s.Href = %s", runwaydirectionpropertytypeIdent, __gong__toRawStringLiteral(runwaydirectionpropertytype.Href)))
			values.WriteString(fmt.Sprintf("\n\t%s.Role = %s", runwaydirectionpropertytypeIdent, __gong__toRawStringLiteral(runwaydirectionpropertytype.Role)))
			values.WriteString(fmt.Sprintf("\n\t%s.Arcrole = %s", runwaydirectionpropertytypeIdent, __gong__toRawStringLiteral(runwaydirectionpropertytype.Arcrole)))
			values.WriteString(fmt.Sprintf("\n\t%s.Title = %s", runwaydirectionpropertytypeIdent, __gong__toRawStringLiteral(runwaydirectionpropertytype.Title)))
			values.WriteString(fmt.Sprintf("\n\t%s.Show = %s", runwaydirectionpropertytypeIdent, __gong__toRawStringLiteral(runwaydirectionpropertytype.Show)))
			values.WriteString(fmt.Sprintf("\n\t%s.Actuate = %s", runwaydirectionpropertytypeIdent, __gong__toRawStringLiteral(runwaydirectionpropertytype.Actuate)))
		}
	}
	if stage != nil {
		for _, servicepropertytype := range __gong__sortStageSetInstances(stage.ServicePropertyTypes, stage.ServicePropertyType_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			servicepropertytypeIdent := servicepropertytype.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.ServicePropertyType{Name: %s}).Stage(stage)", servicepropertytypeIdent, __gong__toRawStringLiteral(servicepropertytype.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", servicepropertytypeIdent, __gong__toRawStringLiteral(servicepropertytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Owns = %t", servicepropertytypeIdent, servicepropertytype.Owns))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", servicepropertytypeIdent, __gong__toRawStringLiteral(servicepropertytype.NilReason)))
			values.WriteString(fmt.Sprintf("\n\t%s.Type_XSD = %s", servicepropertytypeIdent, __gong__toRawStringLiteral(servicepropertytype.Type_XSD)))
			values.WriteString(fmt.Sprintf("\n\t%s.Href = %s", servicepropertytypeIdent, __gong__toRawStringLiteral(servicepropertytype.Href)))
			values.WriteString(fmt.Sprintf("\n\t%s.Role = %s", servicepropertytypeIdent, __gong__toRawStringLiteral(servicepropertytype.Role)))
			values.WriteString(fmt.Sprintf("\n\t%s.Arcrole = %s", servicepropertytypeIdent, __gong__toRawStringLiteral(servicepropertytype.Arcrole)))
			values.WriteString(fmt.Sprintf("\n\t%s.Title = %s", servicepropertytypeIdent, __gong__toRawStringLiteral(servicepropertytype.Title)))
			values.WriteString(fmt.Sprintf("\n\t%s.Show = %s", servicepropertytypeIdent, __gong__toRawStringLiteral(servicepropertytype.Show)))
			values.WriteString(fmt.Sprintf("\n\t%s.Actuate = %s", servicepropertytypeIdent, __gong__toRawStringLiteral(servicepropertytype.Actuate)))
		}
	}
	if stage != nil {
		for _, specialnavigationstationpropertytype := range __gong__sortStageSetInstances(stage.SpecialNavigationStationPropertyTypes, stage.SpecialNavigationStationPropertyType_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			specialnavigationstationpropertytypeIdent := specialnavigationstationpropertytype.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.SpecialNavigationStationPropertyType{Name: %s}).Stage(stage)", specialnavigationstationpropertytypeIdent, __gong__toRawStringLiteral(specialnavigationstationpropertytype.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", specialnavigationstationpropertytypeIdent, __gong__toRawStringLiteral(specialnavigationstationpropertytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Owns = %t", specialnavigationstationpropertytypeIdent, specialnavigationstationpropertytype.Owns))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", specialnavigationstationpropertytypeIdent, __gong__toRawStringLiteral(specialnavigationstationpropertytype.NilReason)))
			values.WriteString(fmt.Sprintf("\n\t%s.Type_XSD = %s", specialnavigationstationpropertytypeIdent, __gong__toRawStringLiteral(specialnavigationstationpropertytype.Type_XSD)))
			values.WriteString(fmt.Sprintf("\n\t%s.Href = %s", specialnavigationstationpropertytypeIdent, __gong__toRawStringLiteral(specialnavigationstationpropertytype.Href)))
			values.WriteString(fmt.Sprintf("\n\t%s.Role = %s", specialnavigationstationpropertytypeIdent, __gong__toRawStringLiteral(specialnavigationstationpropertytype.Role)))
			values.WriteString(fmt.Sprintf("\n\t%s.Arcrole = %s", specialnavigationstationpropertytypeIdent, __gong__toRawStringLiteral(specialnavigationstationpropertytype.Arcrole)))
			values.WriteString(fmt.Sprintf("\n\t%s.Title = %s", specialnavigationstationpropertytypeIdent, __gong__toRawStringLiteral(specialnavigationstationpropertytype.Title)))
			values.WriteString(fmt.Sprintf("\n\t%s.Show = %s", specialnavigationstationpropertytypeIdent, __gong__toRawStringLiteral(specialnavigationstationpropertytype.Show)))
			values.WriteString(fmt.Sprintf("\n\t%s.Actuate = %s", specialnavigationstationpropertytypeIdent, __gong__toRawStringLiteral(specialnavigationstationpropertytype.Actuate)))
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
	if stage != nil {
		for _, unitpropertytype := range __gong__sortStageSetInstances(stage.UnitPropertyTypes, stage.UnitPropertyType_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			unitpropertytypeIdent := unitpropertytype.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.UnitPropertyType{Name: %s}).Stage(stage)", unitpropertytypeIdent, __gong__toRawStringLiteral(unitpropertytype.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", unitpropertytypeIdent, __gong__toRawStringLiteral(unitpropertytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Owns = %t", unitpropertytypeIdent, unitpropertytype.Owns))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", unitpropertytypeIdent, __gong__toRawStringLiteral(unitpropertytype.NilReason)))
			values.WriteString(fmt.Sprintf("\n\t%s.Type_XSD = %s", unitpropertytypeIdent, __gong__toRawStringLiteral(unitpropertytype.Type_XSD)))
			values.WriteString(fmt.Sprintf("\n\t%s.Href = %s", unitpropertytypeIdent, __gong__toRawStringLiteral(unitpropertytype.Href)))
			values.WriteString(fmt.Sprintf("\n\t%s.Role = %s", unitpropertytypeIdent, __gong__toRawStringLiteral(unitpropertytype.Role)))
			values.WriteString(fmt.Sprintf("\n\t%s.Arcrole = %s", unitpropertytypeIdent, __gong__toRawStringLiteral(unitpropertytype.Arcrole)))
			values.WriteString(fmt.Sprintf("\n\t%s.Title = %s", unitpropertytypeIdent, __gong__toRawStringLiteral(unitpropertytype.Title)))
			values.WriteString(fmt.Sprintf("\n\t%s.Show = %s", unitpropertytypeIdent, __gong__toRawStringLiteral(unitpropertytype.Show)))
			values.WriteString(fmt.Sprintf("\n\t%s.Actuate = %s", unitpropertytypeIdent, __gong__toRawStringLiteral(unitpropertytype.Actuate)))
		}
	}
	if stage != nil {
		for _, verticalstructurelightingstatuspropertytype := range __gong__sortStageSetInstances(stage.VerticalStructureLightingStatusPropertyTypes, stage.VerticalStructureLightingStatusPropertyType_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			verticalstructurelightingstatuspropertytypeIdent := verticalstructurelightingstatuspropertytype.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.VerticalStructureLightingStatusPropertyType{Name: %s}).Stage(stage)", verticalstructurelightingstatuspropertytypeIdent, __gong__toRawStringLiteral(verticalstructurelightingstatuspropertytype.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", verticalstructurelightingstatuspropertytypeIdent, __gong__toRawStringLiteral(verticalstructurelightingstatuspropertytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", verticalstructurelightingstatuspropertytypeIdent, __gong__toRawStringLiteral(verticalstructurelightingstatuspropertytype.NilReason)))
			if verticalstructurelightingstatuspropertytype.VerticalStructureLightingStatus != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := verticalstructurelightingstatuspropertytype.VerticalStructureLightingStatus.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.VerticalStructureLightingStatus = %s", verticalstructurelightingstatuspropertytypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, verticalstructurelightingstatustype := range __gong__sortStageSetInstances(stage.VerticalStructureLightingStatusTypes, stage.VerticalStructureLightingStatusType_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			verticalstructurelightingstatustypeIdent := verticalstructurelightingstatustype.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.VerticalStructureLightingStatusType{Name: %s}).Stage(stage)", verticalstructurelightingstatustypeIdent, __gong__toRawStringLiteral(verticalstructurelightingstatustype.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", verticalstructurelightingstatustypeIdent, __gong__toRawStringLiteral(verticalstructurelightingstatustype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", verticalstructurelightingstatustypeIdent, __gong__toRawStringLiteral(verticalstructurelightingstatustype.Id)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", verticalstructurelightingstatustypeIdent, __gong__toRawStringLiteral(verticalstructurelightingstatustype.Description)))
			if verticalstructurelightingstatustype.Identifier != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := verticalstructurelightingstatustype.Identifier.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", verticalstructurelightingstatustypeIdent, targetIdent))
			}
			for _, elem := range verticalstructurelightingstatustype.NameXSD {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.NameXSD = append(%s.NameXSD, %s)", verticalstructurelightingstatustypeIdent, verticalstructurelightingstatustypeIdent, targetIdent))
			}
			for _, elem := range verticalstructurelightingstatustype.TimeInterval {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.TimeInterval = append(%s.TimeInterval, %s)", verticalstructurelightingstatustypeIdent, verticalstructurelightingstatustypeIdent, targetIdent))
			}
			for _, elem := range verticalstructurelightingstatustype.Annotation {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Annotation = append(%s.Annotation, %s)", verticalstructurelightingstatustypeIdent, verticalstructurelightingstatustypeIdent, targetIdent))
			}
			for _, elem := range verticalstructurelightingstatustype.SpecialDateAuthority {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.SpecialDateAuthority = append(%s.SpecialDateAuthority, %s)", verticalstructurelightingstatustypeIdent, verticalstructurelightingstatustypeIdent, targetIdent))
			}
			if verticalstructurelightingstatustype.Status != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := verticalstructurelightingstatustype.Status.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Status = %s", verticalstructurelightingstatustypeIdent, targetIdent))
			}
			for _, elem := range verticalstructurelightingstatustype.Extension {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Extension = append(%s.Extension, %s)", verticalstructurelightingstatustypeIdent, verticalstructurelightingstatustypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, verticalstructurepartpropertytype := range __gong__sortStageSetInstances(stage.VerticalStructurePartPropertyTypes, stage.VerticalStructurePartPropertyType_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			verticalstructurepartpropertytypeIdent := verticalstructurepartpropertytype.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.VerticalStructurePartPropertyType{Name: %s}).Stage(stage)", verticalstructurepartpropertytypeIdent, __gong__toRawStringLiteral(verticalstructurepartpropertytype.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", verticalstructurepartpropertytypeIdent, __gong__toRawStringLiteral(verticalstructurepartpropertytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", verticalstructurepartpropertytypeIdent, __gong__toRawStringLiteral(verticalstructurepartpropertytype.NilReason)))
			if verticalstructurepartpropertytype.VerticalStructurePart != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := verticalstructurepartpropertytype.VerticalStructurePart.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.VerticalStructurePart = %s", verticalstructurepartpropertytypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, verticalstructureparttype := range __gong__sortStageSetInstances(stage.VerticalStructurePartTypes, stage.VerticalStructurePartType_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			verticalstructureparttypeIdent := verticalstructureparttype.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.VerticalStructurePartType{Name: %s}).Stage(stage)", verticalstructureparttypeIdent, __gong__toRawStringLiteral(verticalstructureparttype.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", verticalstructureparttypeIdent, __gong__toRawStringLiteral(verticalstructureparttype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", verticalstructureparttypeIdent, __gong__toRawStringLiteral(verticalstructureparttype.Id)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", verticalstructureparttypeIdent, __gong__toRawStringLiteral(verticalstructureparttype.Description)))
			if verticalstructureparttype.Identifier != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := verticalstructureparttype.Identifier.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", verticalstructureparttypeIdent, targetIdent))
			}
			for _, elem := range verticalstructureparttype.NameXSD {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.NameXSD = append(%s.NameXSD, %s)", verticalstructureparttypeIdent, verticalstructureparttypeIdent, targetIdent))
			}
			for _, elem := range verticalstructureparttype.TimeInterval {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.TimeInterval = append(%s.TimeInterval, %s)", verticalstructureparttypeIdent, verticalstructureparttypeIdent, targetIdent))
			}
			for _, elem := range verticalstructureparttype.Annotation {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Annotation = append(%s.Annotation, %s)", verticalstructureparttypeIdent, verticalstructureparttypeIdent, targetIdent))
			}
			for _, elem := range verticalstructureparttype.SpecialDateAuthority {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.SpecialDateAuthority = append(%s.SpecialDateAuthority, %s)", verticalstructureparttypeIdent, verticalstructureparttypeIdent, targetIdent))
			}
			if verticalstructureparttype.VerticalExtent != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := verticalstructureparttype.VerticalExtent.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.VerticalExtent = %s", verticalstructureparttypeIdent, targetIdent))
			}
			if verticalstructureparttype.VerticalExtentAccuracy != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := verticalstructureparttype.VerticalExtentAccuracy.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.VerticalExtentAccuracy = %s", verticalstructureparttypeIdent, targetIdent))
			}
			if verticalstructureparttype.Type_XSD != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := verticalstructureparttype.Type_XSD.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Type_XSD = %s", verticalstructureparttypeIdent, targetIdent))
			}
			if verticalstructureparttype.ConstructionStatus != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := verticalstructureparttype.ConstructionStatus.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ConstructionStatus = %s", verticalstructureparttypeIdent, targetIdent))
			}
			if verticalstructureparttype.MarkingPattern != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := verticalstructureparttype.MarkingPattern.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.MarkingPattern = %s", verticalstructureparttypeIdent, targetIdent))
			}
			if verticalstructureparttype.MarkingFirstColour != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := verticalstructureparttype.MarkingFirstColour.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.MarkingFirstColour = %s", verticalstructureparttypeIdent, targetIdent))
			}
			if verticalstructureparttype.MarkingSecondColour != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := verticalstructureparttype.MarkingSecondColour.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.MarkingSecondColour = %s", verticalstructureparttypeIdent, targetIdent))
			}
			if verticalstructureparttype.Mobile != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := verticalstructureparttype.Mobile.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Mobile = %s", verticalstructureparttypeIdent, targetIdent))
			}
			if verticalstructureparttype.Frangible != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := verticalstructureparttype.Frangible.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Frangible = %s", verticalstructureparttypeIdent, targetIdent))
			}
			if verticalstructureparttype.VisibleMaterial != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := verticalstructureparttype.VisibleMaterial.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.VisibleMaterial = %s", verticalstructureparttypeIdent, targetIdent))
			}
			if verticalstructureparttype.Designator != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := verticalstructureparttype.Designator.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Designator = %s", verticalstructureparttypeIdent, targetIdent))
			}
			if verticalstructureparttype.HorizontalProjection_surfaceExtent != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := verticalstructureparttype.HorizontalProjection_surfaceExtent.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.HorizontalProjection_surfaceExtent = %s", verticalstructureparttypeIdent, targetIdent))
			}
			if verticalstructureparttype.HorizontalProjection_linearExtent != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := verticalstructureparttype.HorizontalProjection_linearExtent.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.HorizontalProjection_linearExtent = %s", verticalstructureparttypeIdent, targetIdent))
			}
			if verticalstructureparttype.HorizontalProjection_location != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := verticalstructureparttype.HorizontalProjection_location.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.HorizontalProjection_location = %s", verticalstructureparttypeIdent, targetIdent))
			}
			for _, elem := range verticalstructureparttype.Lighting {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Lighting = append(%s.Lighting, %s)", verticalstructureparttypeIdent, verticalstructureparttypeIdent, targetIdent))
			}
			for _, elem := range verticalstructureparttype.Extension {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Extension = append(%s.Extension, %s)", verticalstructureparttypeIdent, verticalstructureparttypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, verticalstructurepropertytype := range __gong__sortStageSetInstances(stage.VerticalStructurePropertyTypes, stage.VerticalStructurePropertyType_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			verticalstructurepropertytypeIdent := verticalstructurepropertytype.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.VerticalStructurePropertyType{Name: %s}).Stage(stage)", verticalstructurepropertytypeIdent, __gong__toRawStringLiteral(verticalstructurepropertytype.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", verticalstructurepropertytypeIdent, __gong__toRawStringLiteral(verticalstructurepropertytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Owns = %t", verticalstructurepropertytypeIdent, verticalstructurepropertytype.Owns))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", verticalstructurepropertytypeIdent, __gong__toRawStringLiteral(verticalstructurepropertytype.NilReason)))
			values.WriteString(fmt.Sprintf("\n\t%s.Type_XSD = %s", verticalstructurepropertytypeIdent, __gong__toRawStringLiteral(verticalstructurepropertytype.Type_XSD)))
			values.WriteString(fmt.Sprintf("\n\t%s.Href = %s", verticalstructurepropertytypeIdent, __gong__toRawStringLiteral(verticalstructurepropertytype.Href)))
			values.WriteString(fmt.Sprintf("\n\t%s.Role = %s", verticalstructurepropertytypeIdent, __gong__toRawStringLiteral(verticalstructurepropertytype.Role)))
			values.WriteString(fmt.Sprintf("\n\t%s.Arcrole = %s", verticalstructurepropertytypeIdent, __gong__toRawStringLiteral(verticalstructurepropertytype.Arcrole)))
			values.WriteString(fmt.Sprintf("\n\t%s.Title = %s", verticalstructurepropertytypeIdent, __gong__toRawStringLiteral(verticalstructurepropertytype.Title)))
			values.WriteString(fmt.Sprintf("\n\t%s.Show = %s", verticalstructurepropertytypeIdent, __gong__toRawStringLiteral(verticalstructurepropertytype.Show)))
			values.WriteString(fmt.Sprintf("\n\t%s.Actuate = %s", verticalstructurepropertytypeIdent, __gong__toRawStringLiteral(verticalstructurepropertytype.Actuate)))
		}
	}
	if stage != nil {
		for _, verticalstructuretimeslicepropertytype := range __gong__sortStageSetInstances(stage.VerticalStructureTimeSlicePropertyTypes, stage.VerticalStructureTimeSlicePropertyType_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			verticalstructuretimeslicepropertytypeIdent := verticalstructuretimeslicepropertytype.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.VerticalStructureTimeSlicePropertyType{Name: %s}).Stage(stage)", verticalstructuretimeslicepropertytypeIdent, __gong__toRawStringLiteral(verticalstructuretimeslicepropertytype.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", verticalstructuretimeslicepropertytypeIdent, __gong__toRawStringLiteral(verticalstructuretimeslicepropertytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Owns = %t", verticalstructuretimeslicepropertytypeIdent, verticalstructuretimeslicepropertytype.Owns))
			if verticalstructuretimeslicepropertytype.VerticalStructureTimeSlice != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := verticalstructuretimeslicepropertytype.VerticalStructureTimeSlice.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.VerticalStructureTimeSlice = %s", verticalstructuretimeslicepropertytypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, verticalstructuretimeslicetype := range __gong__sortStageSetInstances(stage.VerticalStructureTimeSliceTypes, stage.VerticalStructureTimeSliceType_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			verticalstructuretimeslicetypeIdent := verticalstructuretimeslicetype.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.VerticalStructureTimeSliceType{Name: %s}).Stage(stage)", verticalstructuretimeslicetypeIdent, __gong__toRawStringLiteral(verticalstructuretimeslicetype.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", verticalstructuretimeslicetypeIdent, __gong__toRawStringLiteral(verticalstructuretimeslicetype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", verticalstructuretimeslicetypeIdent, __gong__toRawStringLiteral(verticalstructuretimeslicetype.Id)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", verticalstructuretimeslicetypeIdent, __gong__toRawStringLiteral(verticalstructuretimeslicetype.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.Interpretation = %s", verticalstructuretimeslicetypeIdent, __gong__toRawStringLiteral(verticalstructuretimeslicetype.Interpretation)))
			values.WriteString(fmt.Sprintf("\n\t%s.SequenceNumber = %d", verticalstructuretimeslicetypeIdent, verticalstructuretimeslicetype.SequenceNumber))
			values.WriteString(fmt.Sprintf("\n\t%s.CorrectionNumber = %d", verticalstructuretimeslicetypeIdent, verticalstructuretimeslicetype.CorrectionNumber))
			if verticalstructuretimeslicetype.Identifier != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := verticalstructuretimeslicetype.Identifier.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", verticalstructuretimeslicetypeIdent, targetIdent))
			}
			for _, elem := range verticalstructuretimeslicetype.NameXSD {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.NameXSD = append(%s.NameXSD, %s)", verticalstructuretimeslicetypeIdent, verticalstructuretimeslicetypeIdent, targetIdent))
			}
			if verticalstructuretimeslicetype.ValidTime != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := verticalstructuretimeslicetype.ValidTime.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ValidTime = %s", verticalstructuretimeslicetypeIdent, targetIdent))
			}
			if verticalstructuretimeslicetype.TimeSliceMetadata != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := verticalstructuretimeslicetype.TimeSliceMetadata.GongGetIdentifier(stage.AixmabstractgmlobjecttypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.TimeSliceMetadata = %s", verticalstructuretimeslicetypeIdent, targetIdent))
			}
			if verticalstructuretimeslicetype.FeatureLifetime != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := verticalstructuretimeslicetype.FeatureLifetime.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.FeatureLifetime = %s", verticalstructuretimeslicetypeIdent, targetIdent))
			}
			if verticalstructuretimeslicetype.Type_XSD != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := verticalstructuretimeslicetype.Type_XSD.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Type_XSD = %s", verticalstructuretimeslicetypeIdent, targetIdent))
			}
			if verticalstructuretimeslicetype.Lighted != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := verticalstructuretimeslicetype.Lighted.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Lighted = %s", verticalstructuretimeslicetypeIdent, targetIdent))
			}
			if verticalstructuretimeslicetype.MarkingICAOStandard != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := verticalstructuretimeslicetype.MarkingICAOStandard.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.MarkingICAOStandard = %s", verticalstructuretimeslicetypeIdent, targetIdent))
			}
			if verticalstructuretimeslicetype.Group != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := verticalstructuretimeslicetype.Group.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Group = %s", verticalstructuretimeslicetypeIdent, targetIdent))
			}
			if verticalstructuretimeslicetype.Length != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := verticalstructuretimeslicetype.Length.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Length = %s", verticalstructuretimeslicetypeIdent, targetIdent))
			}
			if verticalstructuretimeslicetype.Width != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := verticalstructuretimeslicetype.Width.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Width = %s", verticalstructuretimeslicetypeIdent, targetIdent))
			}
			if verticalstructuretimeslicetype.Radius != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := verticalstructuretimeslicetype.Radius.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Radius = %s", verticalstructuretimeslicetypeIdent, targetIdent))
			}
			if verticalstructuretimeslicetype.LightingICAOStandard != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := verticalstructuretimeslicetype.LightingICAOStandard.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.LightingICAOStandard = %s", verticalstructuretimeslicetypeIdent, targetIdent))
			}
			if verticalstructuretimeslicetype.SynchronisedLighting != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := verticalstructuretimeslicetype.SynchronisedLighting.GongGetIdentifier(stage.AixmdatatypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.SynchronisedLighting = %s", verticalstructuretimeslicetypeIdent, targetIdent))
			}
			if verticalstructuretimeslicetype.Marker != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := verticalstructuretimeslicetype.Marker.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Marker = %s", verticalstructuretimeslicetypeIdent, targetIdent))
			}
			for _, elem := range verticalstructuretimeslicetype.Part {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Part = append(%s.Part, %s)", verticalstructuretimeslicetypeIdent, verticalstructuretimeslicetypeIdent, targetIdent))
			}
			for _, elem := range verticalstructuretimeslicetype.HostedPassengerService {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.HostedPassengerService = append(%s.HostedPassengerService, %s)", verticalstructuretimeslicetypeIdent, verticalstructuretimeslicetypeIdent, targetIdent))
			}
			for _, elem := range verticalstructuretimeslicetype.SupportedGroundLight {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.SupportedGroundLight = append(%s.SupportedGroundLight, %s)", verticalstructuretimeslicetypeIdent, verticalstructuretimeslicetypeIdent, targetIdent))
			}
			for _, elem := range verticalstructuretimeslicetype.HostedNavaidEquipment {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.HostedNavaidEquipment = append(%s.HostedNavaidEquipment, %s)", verticalstructuretimeslicetypeIdent, verticalstructuretimeslicetypeIdent, targetIdent))
			}
			for _, elem := range verticalstructuretimeslicetype.HostedSpecialNavStation {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.HostedSpecialNavStation = append(%s.HostedSpecialNavStation, %s)", verticalstructuretimeslicetypeIdent, verticalstructuretimeslicetypeIdent, targetIdent))
			}
			for _, elem := range verticalstructuretimeslicetype.HostedUnit {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.HostedUnit = append(%s.HostedUnit, %s)", verticalstructuretimeslicetypeIdent, verticalstructuretimeslicetypeIdent, targetIdent))
			}
			for _, elem := range verticalstructuretimeslicetype.HostedOrganisation {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.HostedOrganisation = append(%s.HostedOrganisation, %s)", verticalstructuretimeslicetypeIdent, verticalstructuretimeslicetypeIdent, targetIdent))
			}
			for _, elem := range verticalstructuretimeslicetype.SupportedService {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.SupportedService = append(%s.SupportedService, %s)", verticalstructuretimeslicetypeIdent, verticalstructuretimeslicetypeIdent, targetIdent))
			}
			for _, elem := range verticalstructuretimeslicetype.Annotation {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Annotation = append(%s.Annotation, %s)", verticalstructuretimeslicetypeIdent, verticalstructuretimeslicetypeIdent, targetIdent))
			}
			for _, elem := range verticalstructuretimeslicetype.LightingAvailability {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.LightingAvailability = append(%s.LightingAvailability, %s)", verticalstructuretimeslicetypeIdent, verticalstructuretimeslicetypeIdent, targetIdent))
			}
			for _, elem := range verticalstructuretimeslicetype.Extension {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Extension = append(%s.Extension, %s)", verticalstructuretimeslicetypeIdent, verticalstructuretimeslicetypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, verticalstructuretype := range __gong__sortStageSetInstances(stage.VerticalStructureTypes, stage.VerticalStructureType_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			verticalstructuretypeIdent := verticalstructuretype.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.VerticalStructureType{Name: %s}).Stage(stage)", verticalstructuretypeIdent, __gong__toRawStringLiteral(verticalstructuretype.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", verticalstructuretypeIdent, __gong__toRawStringLiteral(verticalstructuretype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", verticalstructuretypeIdent, __gong__toRawStringLiteral(verticalstructuretype.Id)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", verticalstructuretypeIdent, __gong__toRawStringLiteral(verticalstructuretype.Description)))
			if verticalstructuretype.Identifier != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := verticalstructuretype.Identifier.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", verticalstructuretypeIdent, targetIdent))
			}
			for _, elem := range verticalstructuretype.NameXSD {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.NameXSD = append(%s.NameXSD, %s)", verticalstructuretypeIdent, verticalstructuretypeIdent, targetIdent))
			}
			if verticalstructuretype.BoundedBy != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := verticalstructuretype.BoundedBy.GongGetIdentifier(stage.GmlStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.BoundedBy = %s", verticalstructuretypeIdent, targetIdent))
			}
			if verticalstructuretype.FeatureMetadata != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := verticalstructuretype.FeatureMetadata.GongGetIdentifier(stage.AixmabstractgmlobjecttypesStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.FeatureMetadata = %s", verticalstructuretypeIdent, targetIdent))
			}
			for _, elem := range verticalstructuretype.TimeSlice {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.TimeSlice = append(%s.TimeSlice, %s)", verticalstructuretypeIdent, verticalstructuretypeIdent, targetIdent))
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
go run github.com/fullstack-lang/gong/app/xsd/tests/aixm/obstacle/go/models/aixmfeatures/probe/cmd/probe@%s stage.go
*/
package %s

import (
	"slices"
	"time"

	"github.com/fullstack-lang/gong/app/xsd/tests/aixm/obstacle/go/models/aixmfeatures"
	"github.com/fullstack-lang/gong/app/xsd/tests/aixm/obstacle/go/models/aixmdatatypes"
	"github.com/fullstack-lang/gong/app/xsd/tests/aixm/obstacle/go/models/aixmabstractgmlobjecttypes"
	"github.com/fullstack-lang/gong/app/xsd/tests/aixm/obstacle/go/models/gml"
	"github.com/fullstack-lang/gong/app/xsd/tests/aixm/obstacle/go/models/xlink"%s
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

	if modelsPackageName != "" && modelsPackageName != "github.com/fullstack-lang/gong/app/xsd/tests/aixm/obstacle/go/models/aixmfeatures" {
		res = strings.ReplaceAll(res, "\"github.com/fullstack-lang/gong/app/xsd/tests/aixm/obstacle/go/models/aixmfeatures\"", fmt.Sprintf("%q", modelsPackageName))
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
			for _, elem := range inst.AbstractElevatedCurveExtension {
				if elem != nil && !stage.AixmabstractgmlobjecttypesStage.IsExternalInstance(elem) {
					forced_AixmabstractgmlobjecttypesStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmabstractgmlobjecttypesStage != nil {
		for inst := range stage.A_extension_1s {
			for _, elem := range inst.AbstractElevatedPointExtension {
				if elem != nil && !stage.AixmabstractgmlobjecttypesStage.IsExternalInstance(elem) {
					forced_AixmabstractgmlobjecttypesStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmabstractgmlobjecttypesStage != nil {
		for inst := range stage.A_extension_10s {
			for _, elem := range inst.AbstractLightElementExtension {
				if elem != nil && !stage.AixmabstractgmlobjecttypesStage.IsExternalInstance(elem) {
					forced_AixmabstractgmlobjecttypesStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmabstractgmlobjecttypesStage != nil {
		for inst := range stage.A_extension_11s {
			for _, elem := range inst.AbstractPropertiesWithScheduleExtension {
				if elem != nil && !stage.AixmabstractgmlobjecttypesStage.IsExternalInstance(elem) {
					forced_AixmabstractgmlobjecttypesStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmabstractgmlobjecttypesStage != nil {
		for inst := range stage.A_extension_11s {
			for _, elem := range inst.AbstractLightElementStatusExtension {
				if elem != nil && !stage.AixmabstractgmlobjecttypesStage.IsExternalInstance(elem) {
					forced_AixmabstractgmlobjecttypesStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmabstractgmlobjecttypesStage != nil {
		for inst := range stage.A_extension_12s {
			for _, elem := range inst.AbstractTimesheetExtension {
				if elem != nil && !stage.AixmabstractgmlobjecttypesStage.IsExternalInstance(elem) {
					forced_AixmabstractgmlobjecttypesStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmabstractgmlobjecttypesStage != nil {
		for inst := range stage.A_extension_2s {
			for _, elem := range inst.AbstractElevatedSurfaceExtension {
				if elem != nil && !stage.AixmabstractgmlobjecttypesStage.IsExternalInstance(elem) {
					forced_AixmabstractgmlobjecttypesStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmabstractgmlobjecttypesStage != nil {
		for inst := range stage.A_extension_3s {
			for _, elem := range inst.AbstractAeronauticalGroundLightExtension {
				if elem != nil && !stage.AixmabstractgmlobjecttypesStage.IsExternalInstance(elem) {
					forced_AixmabstractgmlobjecttypesStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmabstractgmlobjecttypesStage != nil {
		for inst := range stage.A_extension_4s {
			for _, elem := range inst.AbstractLinguisticNoteExtension {
				if elem != nil && !stage.AixmabstractgmlobjecttypesStage.IsExternalInstance(elem) {
					forced_AixmabstractgmlobjecttypesStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmabstractgmlobjecttypesStage != nil {
		for inst := range stage.A_extension_5s {
			for _, elem := range inst.AbstractNoteExtension {
				if elem != nil && !stage.AixmabstractgmlobjecttypesStage.IsExternalInstance(elem) {
					forced_AixmabstractgmlobjecttypesStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmabstractgmlobjecttypesStage != nil {
		for inst := range stage.A_extension_6s {
			for _, elem := range inst.AbstractObstacleAreaExtension {
				if elem != nil && !stage.AixmabstractgmlobjecttypesStage.IsExternalInstance(elem) {
					forced_AixmabstractgmlobjecttypesStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmabstractgmlobjecttypesStage != nil {
		for inst := range stage.A_extension_7s {
			for _, elem := range inst.AbstractVerticalStructureExtension {
				if elem != nil && !stage.AixmabstractgmlobjecttypesStage.IsExternalInstance(elem) {
					forced_AixmabstractgmlobjecttypesStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmabstractgmlobjecttypesStage != nil {
		for inst := range stage.A_extension_8s {
			for _, elem := range inst.AbstractPropertiesWithScheduleExtension {
				if elem != nil && !stage.AixmabstractgmlobjecttypesStage.IsExternalInstance(elem) {
					forced_AixmabstractgmlobjecttypesStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmabstractgmlobjecttypesStage != nil {
		for inst := range stage.A_extension_8s {
			for _, elem := range inst.AbstractVerticalStructureLightingStatusExtension {
				if elem != nil && !stage.AixmabstractgmlobjecttypesStage.IsExternalInstance(elem) {
					forced_AixmabstractgmlobjecttypesStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmabstractgmlobjecttypesStage != nil {
		for inst := range stage.A_extension_9s {
			for _, elem := range inst.AbstractPropertiesWithScheduleExtension {
				if elem != nil && !stage.AixmabstractgmlobjecttypesStage.IsExternalInstance(elem) {
					forced_AixmabstractgmlobjecttypesStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmabstractgmlobjecttypesStage != nil {
		for inst := range stage.A_extension_9s {
			for _, elem := range inst.AbstractVerticalStructurePartExtension {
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
		for inst := range stage.AeronauticalGroundLightTimeSliceTypes {
			if inst.Identifier != nil && !stage.GmlStage.IsExternalInstance(inst.Identifier) {
				forced_GmlStage[inst.Identifier] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.AeronauticalGroundLightTimeSliceTypes {
			for _, elem := range inst.NameXSD {
				if elem != nil && !stage.GmlStage.IsExternalInstance(elem) {
					forced_GmlStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.AeronauticalGroundLightTimeSliceTypes {
			if inst.ValidTime != nil && !stage.GmlStage.IsExternalInstance(inst.ValidTime) {
				forced_GmlStage[inst.ValidTime] = true
			}
		}
	}
	if stage != nil && stage.AixmabstractgmlobjecttypesStage != nil {
		for inst := range stage.AeronauticalGroundLightTimeSliceTypes {
			if inst.TimeSliceMetadata != nil && !stage.AixmabstractgmlobjecttypesStage.IsExternalInstance(inst.TimeSliceMetadata) {
				forced_AixmabstractgmlobjecttypesStage[inst.TimeSliceMetadata] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.AeronauticalGroundLightTimeSliceTypes {
			if inst.FeatureLifetime != nil && !stage.GmlStage.IsExternalInstance(inst.FeatureLifetime) {
				forced_GmlStage[inst.FeatureLifetime] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AeronauticalGroundLightTimeSliceTypes {
			if inst.Type_XSD != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.Type_XSD) {
				forced_AixmdatatypesStage[inst.Type_XSD] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AeronauticalGroundLightTimeSliceTypes {
			if inst.Colour != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.Colour) {
				forced_AixmdatatypesStage[inst.Colour] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AeronauticalGroundLightTimeSliceTypes {
			if inst.Flashing != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.Flashing) {
				forced_AixmdatatypesStage[inst.Flashing] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.AeronauticalGroundLightTypes {
			if inst.Identifier != nil && !stage.GmlStage.IsExternalInstance(inst.Identifier) {
				forced_GmlStage[inst.Identifier] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.AeronauticalGroundLightTypes {
			for _, elem := range inst.NameXSD {
				if elem != nil && !stage.GmlStage.IsExternalInstance(elem) {
					forced_GmlStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.AeronauticalGroundLightTypes {
			if inst.BoundedBy != nil && !stage.GmlStage.IsExternalInstance(inst.BoundedBy) {
				forced_GmlStage[inst.BoundedBy] = true
			}
		}
	}
	if stage != nil && stage.AixmabstractgmlobjecttypesStage != nil {
		for inst := range stage.AeronauticalGroundLightTypes {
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
		for inst := range stage.ElevatedPointTypes {
			if inst.Identifier != nil && !stage.GmlStage.IsExternalInstance(inst.Identifier) {
				forced_GmlStage[inst.Identifier] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.ElevatedPointTypes {
			for _, elem := range inst.NameXSD {
				if elem != nil && !stage.GmlStage.IsExternalInstance(elem) {
					forced_GmlStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.ElevatedPointTypes {
			if inst.Pos != nil && !stage.GmlStage.IsExternalInstance(inst.Pos) {
				forced_GmlStage[inst.Pos] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.ElevatedPointTypes {
			if inst.HorizontalAccuracy != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.HorizontalAccuracy) {
				forced_AixmdatatypesStage[inst.HorizontalAccuracy] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.ElevatedPointTypes {
			if inst.Elevation != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.Elevation) {
				forced_AixmdatatypesStage[inst.Elevation] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.ElevatedPointTypes {
			if inst.GeoidUndulation != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.GeoidUndulation) {
				forced_AixmdatatypesStage[inst.GeoidUndulation] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.ElevatedPointTypes {
			if inst.VerticalDatum != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.VerticalDatum) {
				forced_AixmdatatypesStage[inst.VerticalDatum] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.ElevatedPointTypes {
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
		for inst := range stage.LightElementStatusTypes {
			if inst.Identifier != nil && !stage.GmlStage.IsExternalInstance(inst.Identifier) {
				forced_GmlStage[inst.Identifier] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.LightElementStatusTypes {
			for _, elem := range inst.NameXSD {
				if elem != nil && !stage.GmlStage.IsExternalInstance(elem) {
					forced_GmlStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.LightElementStatusTypes {
			if inst.Status != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.Status) {
				forced_AixmdatatypesStage[inst.Status] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.LightElementTypes {
			if inst.Identifier != nil && !stage.GmlStage.IsExternalInstance(inst.Identifier) {
				forced_GmlStage[inst.Identifier] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.LightElementTypes {
			for _, elem := range inst.NameXSD {
				if elem != nil && !stage.GmlStage.IsExternalInstance(elem) {
					forced_GmlStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.LightElementTypes {
			if inst.Colour != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.Colour) {
				forced_AixmdatatypesStage[inst.Colour] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.LightElementTypes {
			if inst.IntensityLevel != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.IntensityLevel) {
				forced_AixmdatatypesStage[inst.IntensityLevel] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.LightElementTypes {
			if inst.Intensity != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.Intensity) {
				forced_AixmdatatypesStage[inst.Intensity] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.LightElementTypes {
			if inst.Type_XSD != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.Type_XSD) {
				forced_AixmdatatypesStage[inst.Type_XSD] = true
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
		for inst := range stage.ObstacleAreaTimeSliceTypes {
			if inst.Identifier != nil && !stage.GmlStage.IsExternalInstance(inst.Identifier) {
				forced_GmlStage[inst.Identifier] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.ObstacleAreaTimeSliceTypes {
			for _, elem := range inst.NameXSD {
				if elem != nil && !stage.GmlStage.IsExternalInstance(elem) {
					forced_GmlStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.ObstacleAreaTimeSliceTypes {
			if inst.ValidTime != nil && !stage.GmlStage.IsExternalInstance(inst.ValidTime) {
				forced_GmlStage[inst.ValidTime] = true
			}
		}
	}
	if stage != nil && stage.AixmabstractgmlobjecttypesStage != nil {
		for inst := range stage.ObstacleAreaTimeSliceTypes {
			if inst.TimeSliceMetadata != nil && !stage.AixmabstractgmlobjecttypesStage.IsExternalInstance(inst.TimeSliceMetadata) {
				forced_AixmabstractgmlobjecttypesStage[inst.TimeSliceMetadata] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.ObstacleAreaTimeSliceTypes {
			if inst.FeatureLifetime != nil && !stage.GmlStage.IsExternalInstance(inst.FeatureLifetime) {
				forced_GmlStage[inst.FeatureLifetime] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.ObstacleAreaTimeSliceTypes {
			if inst.Type_XSD != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.Type_XSD) {
				forced_AixmdatatypesStage[inst.Type_XSD] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.ObstacleAreaTimeSliceTypes {
			if inst.ObstructionIdSurfaceCondition != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.ObstructionIdSurfaceCondition) {
				forced_AixmdatatypesStage[inst.ObstructionIdSurfaceCondition] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.ObstacleAreaTypes {
			if inst.Identifier != nil && !stage.GmlStage.IsExternalInstance(inst.Identifier) {
				forced_GmlStage[inst.Identifier] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.ObstacleAreaTypes {
			for _, elem := range inst.NameXSD {
				if elem != nil && !stage.GmlStage.IsExternalInstance(elem) {
					forced_GmlStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.ObstacleAreaTypes {
			if inst.BoundedBy != nil && !stage.GmlStage.IsExternalInstance(inst.BoundedBy) {
				forced_GmlStage[inst.BoundedBy] = true
			}
		}
	}
	if stage != nil && stage.AixmabstractgmlobjecttypesStage != nil {
		for inst := range stage.ObstacleAreaTypes {
			if inst.FeatureMetadata != nil && !stage.AixmabstractgmlobjecttypesStage.IsExternalInstance(inst.FeatureMetadata) {
				forced_AixmabstractgmlobjecttypesStage[inst.FeatureMetadata] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.PointTypes {
			if inst.Identifier != nil && !stage.GmlStage.IsExternalInstance(inst.Identifier) {
				forced_GmlStage[inst.Identifier] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.PointTypes {
			for _, elem := range inst.NameXSD {
				if elem != nil && !stage.GmlStage.IsExternalInstance(elem) {
					forced_GmlStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.PointTypes {
			if inst.Pos != nil && !stage.GmlStage.IsExternalInstance(inst.Pos) {
				forced_GmlStage[inst.Pos] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.PointTypes {
			if inst.HorizontalAccuracy != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.HorizontalAccuracy) {
				forced_AixmdatatypesStage[inst.HorizontalAccuracy] = true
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
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.VerticalStructureLightingStatusTypes {
			if inst.Identifier != nil && !stage.GmlStage.IsExternalInstance(inst.Identifier) {
				forced_GmlStage[inst.Identifier] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.VerticalStructureLightingStatusTypes {
			for _, elem := range inst.NameXSD {
				if elem != nil && !stage.GmlStage.IsExternalInstance(elem) {
					forced_GmlStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.VerticalStructureLightingStatusTypes {
			if inst.Status != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.Status) {
				forced_AixmdatatypesStage[inst.Status] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.VerticalStructurePartTypes {
			if inst.Identifier != nil && !stage.GmlStage.IsExternalInstance(inst.Identifier) {
				forced_GmlStage[inst.Identifier] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.VerticalStructurePartTypes {
			for _, elem := range inst.NameXSD {
				if elem != nil && !stage.GmlStage.IsExternalInstance(elem) {
					forced_GmlStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.VerticalStructurePartTypes {
			if inst.VerticalExtent != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.VerticalExtent) {
				forced_AixmdatatypesStage[inst.VerticalExtent] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.VerticalStructurePartTypes {
			if inst.VerticalExtentAccuracy != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.VerticalExtentAccuracy) {
				forced_AixmdatatypesStage[inst.VerticalExtentAccuracy] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.VerticalStructurePartTypes {
			if inst.Type_XSD != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.Type_XSD) {
				forced_AixmdatatypesStage[inst.Type_XSD] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.VerticalStructurePartTypes {
			if inst.ConstructionStatus != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.ConstructionStatus) {
				forced_AixmdatatypesStage[inst.ConstructionStatus] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.VerticalStructurePartTypes {
			if inst.MarkingPattern != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.MarkingPattern) {
				forced_AixmdatatypesStage[inst.MarkingPattern] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.VerticalStructurePartTypes {
			if inst.MarkingFirstColour != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.MarkingFirstColour) {
				forced_AixmdatatypesStage[inst.MarkingFirstColour] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.VerticalStructurePartTypes {
			if inst.MarkingSecondColour != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.MarkingSecondColour) {
				forced_AixmdatatypesStage[inst.MarkingSecondColour] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.VerticalStructurePartTypes {
			if inst.Mobile != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.Mobile) {
				forced_AixmdatatypesStage[inst.Mobile] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.VerticalStructurePartTypes {
			if inst.Frangible != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.Frangible) {
				forced_AixmdatatypesStage[inst.Frangible] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.VerticalStructurePartTypes {
			if inst.VisibleMaterial != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.VisibleMaterial) {
				forced_AixmdatatypesStage[inst.VisibleMaterial] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.VerticalStructurePartTypes {
			if inst.Designator != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.Designator) {
				forced_AixmdatatypesStage[inst.Designator] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.VerticalStructureTimeSliceTypes {
			if inst.Identifier != nil && !stage.GmlStage.IsExternalInstance(inst.Identifier) {
				forced_GmlStage[inst.Identifier] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.VerticalStructureTimeSliceTypes {
			for _, elem := range inst.NameXSD {
				if elem != nil && !stage.GmlStage.IsExternalInstance(elem) {
					forced_GmlStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.VerticalStructureTimeSliceTypes {
			if inst.ValidTime != nil && !stage.GmlStage.IsExternalInstance(inst.ValidTime) {
				forced_GmlStage[inst.ValidTime] = true
			}
		}
	}
	if stage != nil && stage.AixmabstractgmlobjecttypesStage != nil {
		for inst := range stage.VerticalStructureTimeSliceTypes {
			if inst.TimeSliceMetadata != nil && !stage.AixmabstractgmlobjecttypesStage.IsExternalInstance(inst.TimeSliceMetadata) {
				forced_AixmabstractgmlobjecttypesStage[inst.TimeSliceMetadata] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.VerticalStructureTimeSliceTypes {
			if inst.FeatureLifetime != nil && !stage.GmlStage.IsExternalInstance(inst.FeatureLifetime) {
				forced_GmlStage[inst.FeatureLifetime] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.VerticalStructureTimeSliceTypes {
			if inst.Type_XSD != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.Type_XSD) {
				forced_AixmdatatypesStage[inst.Type_XSD] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.VerticalStructureTimeSliceTypes {
			if inst.Lighted != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.Lighted) {
				forced_AixmdatatypesStage[inst.Lighted] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.VerticalStructureTimeSliceTypes {
			if inst.MarkingICAOStandard != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.MarkingICAOStandard) {
				forced_AixmdatatypesStage[inst.MarkingICAOStandard] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.VerticalStructureTimeSliceTypes {
			if inst.Group != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.Group) {
				forced_AixmdatatypesStage[inst.Group] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.VerticalStructureTimeSliceTypes {
			if inst.Length != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.Length) {
				forced_AixmdatatypesStage[inst.Length] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.VerticalStructureTimeSliceTypes {
			if inst.Width != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.Width) {
				forced_AixmdatatypesStage[inst.Width] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.VerticalStructureTimeSliceTypes {
			if inst.Radius != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.Radius) {
				forced_AixmdatatypesStage[inst.Radius] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.VerticalStructureTimeSliceTypes {
			if inst.LightingICAOStandard != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.LightingICAOStandard) {
				forced_AixmdatatypesStage[inst.LightingICAOStandard] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.VerticalStructureTimeSliceTypes {
			if inst.SynchronisedLighting != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.SynchronisedLighting) {
				forced_AixmdatatypesStage[inst.SynchronisedLighting] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.VerticalStructureTypes {
			if inst.Identifier != nil && !stage.GmlStage.IsExternalInstance(inst.Identifier) {
				forced_GmlStage[inst.Identifier] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.VerticalStructureTypes {
			for _, elem := range inst.NameXSD {
				if elem != nil && !stage.GmlStage.IsExternalInstance(elem) {
					forced_GmlStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.VerticalStructureTypes {
			if inst.BoundedBy != nil && !stage.GmlStage.IsExternalInstance(inst.BoundedBy) {
				forced_GmlStage[inst.BoundedBy] = true
			}
		}
	}
	if stage != nil && stage.AixmabstractgmlobjecttypesStage != nil {
		for inst := range stage.VerticalStructureTypes {
			if inst.FeatureMetadata != nil && !stage.AixmabstractgmlobjecttypesStage.IsExternalInstance(inst.FeatureMetadata) {
				forced_AixmabstractgmlobjecttypesStage[inst.FeatureMetadata] = true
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
			for _, elem := range inst.AbstractElevatedCurveExtension {
				if elem != nil && !stage.AixmabstractgmlobjecttypesStage.IsExternalInstance(elem) {
					forced_AixmabstractgmlobjecttypesStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmabstractgmlobjecttypesStage != nil {
		for inst := range stage.A_extension_1s {
			for _, elem := range inst.AbstractElevatedPointExtension {
				if elem != nil && !stage.AixmabstractgmlobjecttypesStage.IsExternalInstance(elem) {
					forced_AixmabstractgmlobjecttypesStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmabstractgmlobjecttypesStage != nil {
		for inst := range stage.A_extension_10s {
			for _, elem := range inst.AbstractLightElementExtension {
				if elem != nil && !stage.AixmabstractgmlobjecttypesStage.IsExternalInstance(elem) {
					forced_AixmabstractgmlobjecttypesStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmabstractgmlobjecttypesStage != nil {
		for inst := range stage.A_extension_11s {
			for _, elem := range inst.AbstractPropertiesWithScheduleExtension {
				if elem != nil && !stage.AixmabstractgmlobjecttypesStage.IsExternalInstance(elem) {
					forced_AixmabstractgmlobjecttypesStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmabstractgmlobjecttypesStage != nil {
		for inst := range stage.A_extension_11s {
			for _, elem := range inst.AbstractLightElementStatusExtension {
				if elem != nil && !stage.AixmabstractgmlobjecttypesStage.IsExternalInstance(elem) {
					forced_AixmabstractgmlobjecttypesStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmabstractgmlobjecttypesStage != nil {
		for inst := range stage.A_extension_12s {
			for _, elem := range inst.AbstractTimesheetExtension {
				if elem != nil && !stage.AixmabstractgmlobjecttypesStage.IsExternalInstance(elem) {
					forced_AixmabstractgmlobjecttypesStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmabstractgmlobjecttypesStage != nil {
		for inst := range stage.A_extension_2s {
			for _, elem := range inst.AbstractElevatedSurfaceExtension {
				if elem != nil && !stage.AixmabstractgmlobjecttypesStage.IsExternalInstance(elem) {
					forced_AixmabstractgmlobjecttypesStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmabstractgmlobjecttypesStage != nil {
		for inst := range stage.A_extension_3s {
			for _, elem := range inst.AbstractAeronauticalGroundLightExtension {
				if elem != nil && !stage.AixmabstractgmlobjecttypesStage.IsExternalInstance(elem) {
					forced_AixmabstractgmlobjecttypesStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmabstractgmlobjecttypesStage != nil {
		for inst := range stage.A_extension_4s {
			for _, elem := range inst.AbstractLinguisticNoteExtension {
				if elem != nil && !stage.AixmabstractgmlobjecttypesStage.IsExternalInstance(elem) {
					forced_AixmabstractgmlobjecttypesStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmabstractgmlobjecttypesStage != nil {
		for inst := range stage.A_extension_5s {
			for _, elem := range inst.AbstractNoteExtension {
				if elem != nil && !stage.AixmabstractgmlobjecttypesStage.IsExternalInstance(elem) {
					forced_AixmabstractgmlobjecttypesStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmabstractgmlobjecttypesStage != nil {
		for inst := range stage.A_extension_6s {
			for _, elem := range inst.AbstractObstacleAreaExtension {
				if elem != nil && !stage.AixmabstractgmlobjecttypesStage.IsExternalInstance(elem) {
					forced_AixmabstractgmlobjecttypesStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmabstractgmlobjecttypesStage != nil {
		for inst := range stage.A_extension_7s {
			for _, elem := range inst.AbstractVerticalStructureExtension {
				if elem != nil && !stage.AixmabstractgmlobjecttypesStage.IsExternalInstance(elem) {
					forced_AixmabstractgmlobjecttypesStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmabstractgmlobjecttypesStage != nil {
		for inst := range stage.A_extension_8s {
			for _, elem := range inst.AbstractPropertiesWithScheduleExtension {
				if elem != nil && !stage.AixmabstractgmlobjecttypesStage.IsExternalInstance(elem) {
					forced_AixmabstractgmlobjecttypesStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmabstractgmlobjecttypesStage != nil {
		for inst := range stage.A_extension_8s {
			for _, elem := range inst.AbstractVerticalStructureLightingStatusExtension {
				if elem != nil && !stage.AixmabstractgmlobjecttypesStage.IsExternalInstance(elem) {
					forced_AixmabstractgmlobjecttypesStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmabstractgmlobjecttypesStage != nil {
		for inst := range stage.A_extension_9s {
			for _, elem := range inst.AbstractPropertiesWithScheduleExtension {
				if elem != nil && !stage.AixmabstractgmlobjecttypesStage.IsExternalInstance(elem) {
					forced_AixmabstractgmlobjecttypesStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmabstractgmlobjecttypesStage != nil {
		for inst := range stage.A_extension_9s {
			for _, elem := range inst.AbstractVerticalStructurePartExtension {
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
		for inst := range stage.AeronauticalGroundLightTimeSliceTypes {
			if inst.Identifier != nil && !stage.GmlStage.IsExternalInstance(inst.Identifier) {
				forced_GmlStage[inst.Identifier] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.AeronauticalGroundLightTimeSliceTypes {
			for _, elem := range inst.NameXSD {
				if elem != nil && !stage.GmlStage.IsExternalInstance(elem) {
					forced_GmlStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.AeronauticalGroundLightTimeSliceTypes {
			if inst.ValidTime != nil && !stage.GmlStage.IsExternalInstance(inst.ValidTime) {
				forced_GmlStage[inst.ValidTime] = true
			}
		}
	}
	if stage != nil && stage.AixmabstractgmlobjecttypesStage != nil {
		for inst := range stage.AeronauticalGroundLightTimeSliceTypes {
			if inst.TimeSliceMetadata != nil && !stage.AixmabstractgmlobjecttypesStage.IsExternalInstance(inst.TimeSliceMetadata) {
				forced_AixmabstractgmlobjecttypesStage[inst.TimeSliceMetadata] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.AeronauticalGroundLightTimeSliceTypes {
			if inst.FeatureLifetime != nil && !stage.GmlStage.IsExternalInstance(inst.FeatureLifetime) {
				forced_GmlStage[inst.FeatureLifetime] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AeronauticalGroundLightTimeSliceTypes {
			if inst.Type_XSD != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.Type_XSD) {
				forced_AixmdatatypesStage[inst.Type_XSD] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AeronauticalGroundLightTimeSliceTypes {
			if inst.Colour != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.Colour) {
				forced_AixmdatatypesStage[inst.Colour] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.AeronauticalGroundLightTimeSliceTypes {
			if inst.Flashing != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.Flashing) {
				forced_AixmdatatypesStage[inst.Flashing] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.AeronauticalGroundLightTypes {
			if inst.Identifier != nil && !stage.GmlStage.IsExternalInstance(inst.Identifier) {
				forced_GmlStage[inst.Identifier] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.AeronauticalGroundLightTypes {
			for _, elem := range inst.NameXSD {
				if elem != nil && !stage.GmlStage.IsExternalInstance(elem) {
					forced_GmlStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.AeronauticalGroundLightTypes {
			if inst.BoundedBy != nil && !stage.GmlStage.IsExternalInstance(inst.BoundedBy) {
				forced_GmlStage[inst.BoundedBy] = true
			}
		}
	}
	if stage != nil && stage.AixmabstractgmlobjecttypesStage != nil {
		for inst := range stage.AeronauticalGroundLightTypes {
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
		for inst := range stage.ElevatedPointTypes {
			if inst.Identifier != nil && !stage.GmlStage.IsExternalInstance(inst.Identifier) {
				forced_GmlStage[inst.Identifier] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.ElevatedPointTypes {
			for _, elem := range inst.NameXSD {
				if elem != nil && !stage.GmlStage.IsExternalInstance(elem) {
					forced_GmlStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.ElevatedPointTypes {
			if inst.Pos != nil && !stage.GmlStage.IsExternalInstance(inst.Pos) {
				forced_GmlStage[inst.Pos] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.ElevatedPointTypes {
			if inst.HorizontalAccuracy != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.HorizontalAccuracy) {
				forced_AixmdatatypesStage[inst.HorizontalAccuracy] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.ElevatedPointTypes {
			if inst.Elevation != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.Elevation) {
				forced_AixmdatatypesStage[inst.Elevation] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.ElevatedPointTypes {
			if inst.GeoidUndulation != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.GeoidUndulation) {
				forced_AixmdatatypesStage[inst.GeoidUndulation] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.ElevatedPointTypes {
			if inst.VerticalDatum != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.VerticalDatum) {
				forced_AixmdatatypesStage[inst.VerticalDatum] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.ElevatedPointTypes {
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
		for inst := range stage.LightElementStatusTypes {
			if inst.Identifier != nil && !stage.GmlStage.IsExternalInstance(inst.Identifier) {
				forced_GmlStage[inst.Identifier] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.LightElementStatusTypes {
			for _, elem := range inst.NameXSD {
				if elem != nil && !stage.GmlStage.IsExternalInstance(elem) {
					forced_GmlStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.LightElementStatusTypes {
			if inst.Status != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.Status) {
				forced_AixmdatatypesStage[inst.Status] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.LightElementTypes {
			if inst.Identifier != nil && !stage.GmlStage.IsExternalInstance(inst.Identifier) {
				forced_GmlStage[inst.Identifier] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.LightElementTypes {
			for _, elem := range inst.NameXSD {
				if elem != nil && !stage.GmlStage.IsExternalInstance(elem) {
					forced_GmlStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.LightElementTypes {
			if inst.Colour != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.Colour) {
				forced_AixmdatatypesStage[inst.Colour] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.LightElementTypes {
			if inst.IntensityLevel != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.IntensityLevel) {
				forced_AixmdatatypesStage[inst.IntensityLevel] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.LightElementTypes {
			if inst.Intensity != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.Intensity) {
				forced_AixmdatatypesStage[inst.Intensity] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.LightElementTypes {
			if inst.Type_XSD != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.Type_XSD) {
				forced_AixmdatatypesStage[inst.Type_XSD] = true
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
		for inst := range stage.ObstacleAreaTimeSliceTypes {
			if inst.Identifier != nil && !stage.GmlStage.IsExternalInstance(inst.Identifier) {
				forced_GmlStage[inst.Identifier] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.ObstacleAreaTimeSliceTypes {
			for _, elem := range inst.NameXSD {
				if elem != nil && !stage.GmlStage.IsExternalInstance(elem) {
					forced_GmlStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.ObstacleAreaTimeSliceTypes {
			if inst.ValidTime != nil && !stage.GmlStage.IsExternalInstance(inst.ValidTime) {
				forced_GmlStage[inst.ValidTime] = true
			}
		}
	}
	if stage != nil && stage.AixmabstractgmlobjecttypesStage != nil {
		for inst := range stage.ObstacleAreaTimeSliceTypes {
			if inst.TimeSliceMetadata != nil && !stage.AixmabstractgmlobjecttypesStage.IsExternalInstance(inst.TimeSliceMetadata) {
				forced_AixmabstractgmlobjecttypesStage[inst.TimeSliceMetadata] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.ObstacleAreaTimeSliceTypes {
			if inst.FeatureLifetime != nil && !stage.GmlStage.IsExternalInstance(inst.FeatureLifetime) {
				forced_GmlStage[inst.FeatureLifetime] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.ObstacleAreaTimeSliceTypes {
			if inst.Type_XSD != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.Type_XSD) {
				forced_AixmdatatypesStage[inst.Type_XSD] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.ObstacleAreaTimeSliceTypes {
			if inst.ObstructionIdSurfaceCondition != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.ObstructionIdSurfaceCondition) {
				forced_AixmdatatypesStage[inst.ObstructionIdSurfaceCondition] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.ObstacleAreaTypes {
			if inst.Identifier != nil && !stage.GmlStage.IsExternalInstance(inst.Identifier) {
				forced_GmlStage[inst.Identifier] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.ObstacleAreaTypes {
			for _, elem := range inst.NameXSD {
				if elem != nil && !stage.GmlStage.IsExternalInstance(elem) {
					forced_GmlStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.ObstacleAreaTypes {
			if inst.BoundedBy != nil && !stage.GmlStage.IsExternalInstance(inst.BoundedBy) {
				forced_GmlStage[inst.BoundedBy] = true
			}
		}
	}
	if stage != nil && stage.AixmabstractgmlobjecttypesStage != nil {
		for inst := range stage.ObstacleAreaTypes {
			if inst.FeatureMetadata != nil && !stage.AixmabstractgmlobjecttypesStage.IsExternalInstance(inst.FeatureMetadata) {
				forced_AixmabstractgmlobjecttypesStage[inst.FeatureMetadata] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.PointTypes {
			if inst.Identifier != nil && !stage.GmlStage.IsExternalInstance(inst.Identifier) {
				forced_GmlStage[inst.Identifier] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.PointTypes {
			for _, elem := range inst.NameXSD {
				if elem != nil && !stage.GmlStage.IsExternalInstance(elem) {
					forced_GmlStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.PointTypes {
			if inst.Pos != nil && !stage.GmlStage.IsExternalInstance(inst.Pos) {
				forced_GmlStage[inst.Pos] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.PointTypes {
			if inst.HorizontalAccuracy != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.HorizontalAccuracy) {
				forced_AixmdatatypesStage[inst.HorizontalAccuracy] = true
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
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.VerticalStructureLightingStatusTypes {
			if inst.Identifier != nil && !stage.GmlStage.IsExternalInstance(inst.Identifier) {
				forced_GmlStage[inst.Identifier] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.VerticalStructureLightingStatusTypes {
			for _, elem := range inst.NameXSD {
				if elem != nil && !stage.GmlStage.IsExternalInstance(elem) {
					forced_GmlStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.VerticalStructureLightingStatusTypes {
			if inst.Status != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.Status) {
				forced_AixmdatatypesStage[inst.Status] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.VerticalStructurePartTypes {
			if inst.Identifier != nil && !stage.GmlStage.IsExternalInstance(inst.Identifier) {
				forced_GmlStage[inst.Identifier] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.VerticalStructurePartTypes {
			for _, elem := range inst.NameXSD {
				if elem != nil && !stage.GmlStage.IsExternalInstance(elem) {
					forced_GmlStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.VerticalStructurePartTypes {
			if inst.VerticalExtent != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.VerticalExtent) {
				forced_AixmdatatypesStage[inst.VerticalExtent] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.VerticalStructurePartTypes {
			if inst.VerticalExtentAccuracy != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.VerticalExtentAccuracy) {
				forced_AixmdatatypesStage[inst.VerticalExtentAccuracy] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.VerticalStructurePartTypes {
			if inst.Type_XSD != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.Type_XSD) {
				forced_AixmdatatypesStage[inst.Type_XSD] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.VerticalStructurePartTypes {
			if inst.ConstructionStatus != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.ConstructionStatus) {
				forced_AixmdatatypesStage[inst.ConstructionStatus] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.VerticalStructurePartTypes {
			if inst.MarkingPattern != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.MarkingPattern) {
				forced_AixmdatatypesStage[inst.MarkingPattern] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.VerticalStructurePartTypes {
			if inst.MarkingFirstColour != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.MarkingFirstColour) {
				forced_AixmdatatypesStage[inst.MarkingFirstColour] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.VerticalStructurePartTypes {
			if inst.MarkingSecondColour != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.MarkingSecondColour) {
				forced_AixmdatatypesStage[inst.MarkingSecondColour] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.VerticalStructurePartTypes {
			if inst.Mobile != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.Mobile) {
				forced_AixmdatatypesStage[inst.Mobile] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.VerticalStructurePartTypes {
			if inst.Frangible != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.Frangible) {
				forced_AixmdatatypesStage[inst.Frangible] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.VerticalStructurePartTypes {
			if inst.VisibleMaterial != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.VisibleMaterial) {
				forced_AixmdatatypesStage[inst.VisibleMaterial] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.VerticalStructurePartTypes {
			if inst.Designator != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.Designator) {
				forced_AixmdatatypesStage[inst.Designator] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.VerticalStructureTimeSliceTypes {
			if inst.Identifier != nil && !stage.GmlStage.IsExternalInstance(inst.Identifier) {
				forced_GmlStage[inst.Identifier] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.VerticalStructureTimeSliceTypes {
			for _, elem := range inst.NameXSD {
				if elem != nil && !stage.GmlStage.IsExternalInstance(elem) {
					forced_GmlStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.VerticalStructureTimeSliceTypes {
			if inst.ValidTime != nil && !stage.GmlStage.IsExternalInstance(inst.ValidTime) {
				forced_GmlStage[inst.ValidTime] = true
			}
		}
	}
	if stage != nil && stage.AixmabstractgmlobjecttypesStage != nil {
		for inst := range stage.VerticalStructureTimeSliceTypes {
			if inst.TimeSliceMetadata != nil && !stage.AixmabstractgmlobjecttypesStage.IsExternalInstance(inst.TimeSliceMetadata) {
				forced_AixmabstractgmlobjecttypesStage[inst.TimeSliceMetadata] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.VerticalStructureTimeSliceTypes {
			if inst.FeatureLifetime != nil && !stage.GmlStage.IsExternalInstance(inst.FeatureLifetime) {
				forced_GmlStage[inst.FeatureLifetime] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.VerticalStructureTimeSliceTypes {
			if inst.Type_XSD != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.Type_XSD) {
				forced_AixmdatatypesStage[inst.Type_XSD] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.VerticalStructureTimeSliceTypes {
			if inst.Lighted != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.Lighted) {
				forced_AixmdatatypesStage[inst.Lighted] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.VerticalStructureTimeSliceTypes {
			if inst.MarkingICAOStandard != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.MarkingICAOStandard) {
				forced_AixmdatatypesStage[inst.MarkingICAOStandard] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.VerticalStructureTimeSliceTypes {
			if inst.Group != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.Group) {
				forced_AixmdatatypesStage[inst.Group] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.VerticalStructureTimeSliceTypes {
			if inst.Length != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.Length) {
				forced_AixmdatatypesStage[inst.Length] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.VerticalStructureTimeSliceTypes {
			if inst.Width != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.Width) {
				forced_AixmdatatypesStage[inst.Width] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.VerticalStructureTimeSliceTypes {
			if inst.Radius != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.Radius) {
				forced_AixmdatatypesStage[inst.Radius] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.VerticalStructureTimeSliceTypes {
			if inst.LightingICAOStandard != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.LightingICAOStandard) {
				forced_AixmdatatypesStage[inst.LightingICAOStandard] = true
			}
		}
	}
	if stage != nil && stage.AixmdatatypesStage != nil {
		for inst := range stage.VerticalStructureTimeSliceTypes {
			if inst.SynchronisedLighting != nil && !stage.AixmdatatypesStage.IsExternalInstance(inst.SynchronisedLighting) {
				forced_AixmdatatypesStage[inst.SynchronisedLighting] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.VerticalStructureTypes {
			if inst.Identifier != nil && !stage.GmlStage.IsExternalInstance(inst.Identifier) {
				forced_GmlStage[inst.Identifier] = true
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.VerticalStructureTypes {
			for _, elem := range inst.NameXSD {
				if elem != nil && !stage.GmlStage.IsExternalInstance(elem) {
					forced_GmlStage[elem] = true
				}
			}
		}
	}
	if stage != nil && stage.GmlStage != nil {
		for inst := range stage.VerticalStructureTypes {
			if inst.BoundedBy != nil && !stage.GmlStage.IsExternalInstance(inst.BoundedBy) {
				forced_GmlStage[inst.BoundedBy] = true
			}
		}
	}
	if stage != nil && stage.AixmabstractgmlobjecttypesStage != nil {
		for inst := range stage.VerticalStructureTypes {
			if inst.FeatureMetadata != nil && !stage.AixmabstractgmlobjecttypesStage.IsExternalInstance(inst.FeatureMetadata) {
				forced_AixmabstractgmlobjecttypesStage[inst.FeatureMetadata] = true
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
			for _, elem := range a_extension.AbstractElevatedCurveExtension {
				if elem == nil {
					continue
				}
				if stage.AixmabstractgmlobjecttypesStage != nil {
					if extRef, isExt := stage.AixmabstractgmlobjecttypesStage.GetExternalExport(elem); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmabstractgmlobjecttypesStage.GongGetExportIdentifier(elem)
					pointers.WriteString(fmt.Sprintf("\n\t%s.AbstractElevatedCurveExtension = append(%s.AbstractElevatedCurveExtension, %s)", a_extensionIdent, a_extensionIdent, targetIdent))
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
			for _, elem := range a_extension_1.AbstractElevatedPointExtension {
				if elem == nil {
					continue
				}
				if stage.AixmabstractgmlobjecttypesStage != nil {
					if extRef, isExt := stage.AixmabstractgmlobjecttypesStage.GetExternalExport(elem); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmabstractgmlobjecttypesStage.GongGetExportIdentifier(elem)
					pointers.WriteString(fmt.Sprintf("\n\t%s.AbstractElevatedPointExtension = append(%s.AbstractElevatedPointExtension, %s)", a_extension_1Ident, a_extension_1Ident, targetIdent))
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
			for _, elem := range a_extension_10.AbstractLightElementExtension {
				if elem == nil {
					continue
				}
				if stage.AixmabstractgmlobjecttypesStage != nil {
					if extRef, isExt := stage.AixmabstractgmlobjecttypesStage.GetExternalExport(elem); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmabstractgmlobjecttypesStage.GongGetExportIdentifier(elem)
					pointers.WriteString(fmt.Sprintf("\n\t%s.AbstractLightElementExtension = append(%s.AbstractLightElementExtension, %s)", a_extension_10Ident, a_extension_10Ident, targetIdent))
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
			for _, elem := range a_extension_11.AbstractPropertiesWithScheduleExtension {
				if elem == nil {
					continue
				}
				if stage.AixmabstractgmlobjecttypesStage != nil {
					if extRef, isExt := stage.AixmabstractgmlobjecttypesStage.GetExternalExport(elem); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmabstractgmlobjecttypesStage.GongGetExportIdentifier(elem)
					pointers.WriteString(fmt.Sprintf("\n\t%s.AbstractPropertiesWithScheduleExtension = append(%s.AbstractPropertiesWithScheduleExtension, %s)", a_extension_11Ident, a_extension_11Ident, targetIdent))
				}
			}
			for _, elem := range a_extension_11.AbstractLightElementStatusExtension {
				if elem == nil {
					continue
				}
				if stage.AixmabstractgmlobjecttypesStage != nil {
					if extRef, isExt := stage.AixmabstractgmlobjecttypesStage.GetExternalExport(elem); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmabstractgmlobjecttypesStage.GongGetExportIdentifier(elem)
					pointers.WriteString(fmt.Sprintf("\n\t%s.AbstractLightElementStatusExtension = append(%s.AbstractLightElementStatusExtension, %s)", a_extension_11Ident, a_extension_11Ident, targetIdent))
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
			for _, elem := range a_extension_12.AbstractTimesheetExtension {
				if elem == nil {
					continue
				}
				if stage.AixmabstractgmlobjecttypesStage != nil {
					if extRef, isExt := stage.AixmabstractgmlobjecttypesStage.GetExternalExport(elem); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmabstractgmlobjecttypesStage.GongGetExportIdentifier(elem)
					pointers.WriteString(fmt.Sprintf("\n\t%s.AbstractTimesheetExtension = append(%s.AbstractTimesheetExtension, %s)", a_extension_12Ident, a_extension_12Ident, targetIdent))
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
			for _, elem := range a_extension_2.AbstractElevatedSurfaceExtension {
				if elem == nil {
					continue
				}
				if stage.AixmabstractgmlobjecttypesStage != nil {
					if extRef, isExt := stage.AixmabstractgmlobjecttypesStage.GetExternalExport(elem); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmabstractgmlobjecttypesStage.GongGetExportIdentifier(elem)
					pointers.WriteString(fmt.Sprintf("\n\t%s.AbstractElevatedSurfaceExtension = append(%s.AbstractElevatedSurfaceExtension, %s)", a_extension_2Ident, a_extension_2Ident, targetIdent))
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
			for _, elem := range a_extension_3.AbstractAeronauticalGroundLightExtension {
				if elem == nil {
					continue
				}
				if stage.AixmabstractgmlobjecttypesStage != nil {
					if extRef, isExt := stage.AixmabstractgmlobjecttypesStage.GetExternalExport(elem); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmabstractgmlobjecttypesStage.GongGetExportIdentifier(elem)
					pointers.WriteString(fmt.Sprintf("\n\t%s.AbstractAeronauticalGroundLightExtension = append(%s.AbstractAeronauticalGroundLightExtension, %s)", a_extension_3Ident, a_extension_3Ident, targetIdent))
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
			for _, elem := range a_extension_4.AbstractLinguisticNoteExtension {
				if elem == nil {
					continue
				}
				if stage.AixmabstractgmlobjecttypesStage != nil {
					if extRef, isExt := stage.AixmabstractgmlobjecttypesStage.GetExternalExport(elem); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmabstractgmlobjecttypesStage.GongGetExportIdentifier(elem)
					pointers.WriteString(fmt.Sprintf("\n\t%s.AbstractLinguisticNoteExtension = append(%s.AbstractLinguisticNoteExtension, %s)", a_extension_4Ident, a_extension_4Ident, targetIdent))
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
			for _, elem := range a_extension_5.AbstractNoteExtension {
				if elem == nil {
					continue
				}
				if stage.AixmabstractgmlobjecttypesStage != nil {
					if extRef, isExt := stage.AixmabstractgmlobjecttypesStage.GetExternalExport(elem); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmabstractgmlobjecttypesStage.GongGetExportIdentifier(elem)
					pointers.WriteString(fmt.Sprintf("\n\t%s.AbstractNoteExtension = append(%s.AbstractNoteExtension, %s)", a_extension_5Ident, a_extension_5Ident, targetIdent))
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
			for _, elem := range a_extension_6.AbstractObstacleAreaExtension {
				if elem == nil {
					continue
				}
				if stage.AixmabstractgmlobjecttypesStage != nil {
					if extRef, isExt := stage.AixmabstractgmlobjecttypesStage.GetExternalExport(elem); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmabstractgmlobjecttypesStage.GongGetExportIdentifier(elem)
					pointers.WriteString(fmt.Sprintf("\n\t%s.AbstractObstacleAreaExtension = append(%s.AbstractObstacleAreaExtension, %s)", a_extension_6Ident, a_extension_6Ident, targetIdent))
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
			for _, elem := range a_extension_7.AbstractVerticalStructureExtension {
				if elem == nil {
					continue
				}
				if stage.AixmabstractgmlobjecttypesStage != nil {
					if extRef, isExt := stage.AixmabstractgmlobjecttypesStage.GetExternalExport(elem); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmabstractgmlobjecttypesStage.GongGetExportIdentifier(elem)
					pointers.WriteString(fmt.Sprintf("\n\t%s.AbstractVerticalStructureExtension = append(%s.AbstractVerticalStructureExtension, %s)", a_extension_7Ident, a_extension_7Ident, targetIdent))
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
			for _, elem := range a_extension_8.AbstractPropertiesWithScheduleExtension {
				if elem == nil {
					continue
				}
				if stage.AixmabstractgmlobjecttypesStage != nil {
					if extRef, isExt := stage.AixmabstractgmlobjecttypesStage.GetExternalExport(elem); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmabstractgmlobjecttypesStage.GongGetExportIdentifier(elem)
					pointers.WriteString(fmt.Sprintf("\n\t%s.AbstractPropertiesWithScheduleExtension = append(%s.AbstractPropertiesWithScheduleExtension, %s)", a_extension_8Ident, a_extension_8Ident, targetIdent))
				}
			}
			for _, elem := range a_extension_8.AbstractVerticalStructureLightingStatusExtension {
				if elem == nil {
					continue
				}
				if stage.AixmabstractgmlobjecttypesStage != nil {
					if extRef, isExt := stage.AixmabstractgmlobjecttypesStage.GetExternalExport(elem); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmabstractgmlobjecttypesStage.GongGetExportIdentifier(elem)
					pointers.WriteString(fmt.Sprintf("\n\t%s.AbstractVerticalStructureLightingStatusExtension = append(%s.AbstractVerticalStructureLightingStatusExtension, %s)", a_extension_8Ident, a_extension_8Ident, targetIdent))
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
			for _, elem := range a_extension_9.AbstractPropertiesWithScheduleExtension {
				if elem == nil {
					continue
				}
				if stage.AixmabstractgmlobjecttypesStage != nil {
					if extRef, isExt := stage.AixmabstractgmlobjecttypesStage.GetExternalExport(elem); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmabstractgmlobjecttypesStage.GongGetExportIdentifier(elem)
					pointers.WriteString(fmt.Sprintf("\n\t%s.AbstractPropertiesWithScheduleExtension = append(%s.AbstractPropertiesWithScheduleExtension, %s)", a_extension_9Ident, a_extension_9Ident, targetIdent))
				}
			}
			for _, elem := range a_extension_9.AbstractVerticalStructurePartExtension {
				if elem == nil {
					continue
				}
				if stage.AixmabstractgmlobjecttypesStage != nil {
					if extRef, isExt := stage.AixmabstractgmlobjecttypesStage.GetExternalExport(elem); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmabstractgmlobjecttypesStage.GongGetExportIdentifier(elem)
					pointers.WriteString(fmt.Sprintf("\n\t%s.AbstractVerticalStructurePartExtension = append(%s.AbstractVerticalStructurePartExtension, %s)", a_extension_9Ident, a_extension_9Ident, targetIdent))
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
		for _, aeronauticalgroundlighttimeslicepropertytype := range __gong__sortStageSetInstances(stage.AeronauticalGroundLightTimeSlicePropertyTypes, stage.AeronauticalGroundLightTimeSlicePropertyType_stagedOrder) {
			if stage.IsExternalInstance(aeronauticalgroundlighttimeslicepropertytype) {
				continue
			}
			aeronauticalgroundlighttimeslicepropertytypeIdent := aeronauticalgroundlighttimeslicepropertytype.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(aeronauticalgroundlighttimeslicepropertytype)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(aeronauticalgroundlighttimeslicepropertytype)
				stage.RecordKnownExport(expIdent, "AeronauticalGroundLightTimeSlicePropertyType", aeronauticalgroundlighttimeslicepropertytype.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &aixmfeatures.AeronauticalGroundLightTimeSlicePropertyType{Name: %s}", expIdent, __gong__toRawStringLiteral(aeronauticalgroundlighttimeslicepropertytype.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", aeronauticalgroundlighttimeslicepropertytypeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.AeronauticalGroundLightTimeSlicePropertyType{Name: %s}).Stage(stage)", aeronauticalgroundlighttimeslicepropertytypeIdent, __gong__toRawStringLiteral(aeronauticalgroundlighttimeslicepropertytype.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", aeronauticalgroundlighttimeslicepropertytypeIdent, __gong__toRawStringLiteral(aeronauticalgroundlighttimeslicepropertytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Owns = %t", aeronauticalgroundlighttimeslicepropertytypeIdent, aeronauticalgroundlighttimeslicepropertytype.Owns))
			if aeronauticalgroundlighttimeslicepropertytype.AeronauticalGroundLightTimeSlice != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(aeronauticalgroundlighttimeslicepropertytype.AeronauticalGroundLightTimeSlice); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(aeronauticalgroundlighttimeslicepropertytype.AeronauticalGroundLightTimeSlice)
				} else {
					targetIdent = aeronauticalgroundlighttimeslicepropertytype.AeronauticalGroundLightTimeSlice.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.AeronauticalGroundLightTimeSlice = %s", aeronauticalgroundlighttimeslicepropertytypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, aeronauticalgroundlighttimeslicetype := range __gong__sortStageSetInstances(stage.AeronauticalGroundLightTimeSliceTypes, stage.AeronauticalGroundLightTimeSliceType_stagedOrder) {
			if stage.IsExternalInstance(aeronauticalgroundlighttimeslicetype) {
				continue
			}
			aeronauticalgroundlighttimeslicetypeIdent := aeronauticalgroundlighttimeslicetype.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(aeronauticalgroundlighttimeslicetype)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(aeronauticalgroundlighttimeslicetype)
				stage.RecordKnownExport(expIdent, "AeronauticalGroundLightTimeSliceType", aeronauticalgroundlighttimeslicetype.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &aixmfeatures.AeronauticalGroundLightTimeSliceType{Name: %s}", expIdent, __gong__toRawStringLiteral(aeronauticalgroundlighttimeslicetype.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", aeronauticalgroundlighttimeslicetypeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.AeronauticalGroundLightTimeSliceType{Name: %s}).Stage(stage)", aeronauticalgroundlighttimeslicetypeIdent, __gong__toRawStringLiteral(aeronauticalgroundlighttimeslicetype.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", aeronauticalgroundlighttimeslicetypeIdent, __gong__toRawStringLiteral(aeronauticalgroundlighttimeslicetype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", aeronauticalgroundlighttimeslicetypeIdent, __gong__toRawStringLiteral(aeronauticalgroundlighttimeslicetype.Id)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", aeronauticalgroundlighttimeslicetypeIdent, __gong__toRawStringLiteral(aeronauticalgroundlighttimeslicetype.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.Interpretation = %s", aeronauticalgroundlighttimeslicetypeIdent, __gong__toRawStringLiteral(aeronauticalgroundlighttimeslicetype.Interpretation)))
			values.WriteString(fmt.Sprintf("\n\t%s.SequenceNumber = %d", aeronauticalgroundlighttimeslicetypeIdent, aeronauticalgroundlighttimeslicetype.SequenceNumber))
			values.WriteString(fmt.Sprintf("\n\t%s.CorrectionNumber = %d", aeronauticalgroundlighttimeslicetypeIdent, aeronauticalgroundlighttimeslicetype.CorrectionNumber))
			if aeronauticalgroundlighttimeslicetype.Identifier != nil {
				if stage.GmlStage != nil {
					if extRef, isExt := stage.GmlStage.GetExternalExport(aeronauticalgroundlighttimeslicetype.Identifier); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.GmlStage.GongGetExportIdentifier(aeronauticalgroundlighttimeslicetype.Identifier)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", aeronauticalgroundlighttimeslicetypeIdent, targetIdent))
				}
			}
			for _, elem := range aeronauticalgroundlighttimeslicetype.NameXSD {
				if elem == nil {
					continue
				}
				if stage.GmlStage != nil {
					if extRef, isExt := stage.GmlStage.GetExternalExport(elem); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.GmlStage.GongGetExportIdentifier(elem)
					pointers.WriteString(fmt.Sprintf("\n\t%s.NameXSD = append(%s.NameXSD, %s)", aeronauticalgroundlighttimeslicetypeIdent, aeronauticalgroundlighttimeslicetypeIdent, targetIdent))
				}
			}
			if aeronauticalgroundlighttimeslicetype.ValidTime != nil {
				if stage.GmlStage != nil {
					if extRef, isExt := stage.GmlStage.GetExternalExport(aeronauticalgroundlighttimeslicetype.ValidTime); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.GmlStage.GongGetExportIdentifier(aeronauticalgroundlighttimeslicetype.ValidTime)
					pointers.WriteString(fmt.Sprintf("\n\t%s.ValidTime = %s", aeronauticalgroundlighttimeslicetypeIdent, targetIdent))
				}
			}
			if aeronauticalgroundlighttimeslicetype.TimeSliceMetadata != nil {
				if stage.AixmabstractgmlobjecttypesStage != nil {
					if extRef, isExt := stage.AixmabstractgmlobjecttypesStage.GetExternalExport(aeronauticalgroundlighttimeslicetype.TimeSliceMetadata); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmabstractgmlobjecttypesStage.GongGetExportIdentifier(aeronauticalgroundlighttimeslicetype.TimeSliceMetadata)
					pointers.WriteString(fmt.Sprintf("\n\t%s.TimeSliceMetadata = %s", aeronauticalgroundlighttimeslicetypeIdent, targetIdent))
				}
			}
			if aeronauticalgroundlighttimeslicetype.FeatureLifetime != nil {
				if stage.GmlStage != nil {
					if extRef, isExt := stage.GmlStage.GetExternalExport(aeronauticalgroundlighttimeslicetype.FeatureLifetime); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.GmlStage.GongGetExportIdentifier(aeronauticalgroundlighttimeslicetype.FeatureLifetime)
					pointers.WriteString(fmt.Sprintf("\n\t%s.FeatureLifetime = %s", aeronauticalgroundlighttimeslicetypeIdent, targetIdent))
				}
			}
			if aeronauticalgroundlighttimeslicetype.Type_XSD != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(aeronauticalgroundlighttimeslicetype.Type_XSD); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(aeronauticalgroundlighttimeslicetype.Type_XSD)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Type_XSD = %s", aeronauticalgroundlighttimeslicetypeIdent, targetIdent))
				}
			}
			if aeronauticalgroundlighttimeslicetype.Colour != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(aeronauticalgroundlighttimeslicetype.Colour); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(aeronauticalgroundlighttimeslicetype.Colour)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Colour = %s", aeronauticalgroundlighttimeslicetypeIdent, targetIdent))
				}
			}
			if aeronauticalgroundlighttimeslicetype.Flashing != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(aeronauticalgroundlighttimeslicetype.Flashing); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(aeronauticalgroundlighttimeslicetype.Flashing)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Flashing = %s", aeronauticalgroundlighttimeslicetypeIdent, targetIdent))
				}
			}
			if aeronauticalgroundlighttimeslicetype.StructureBeacon != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(aeronauticalgroundlighttimeslicetype.StructureBeacon); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(aeronauticalgroundlighttimeslicetype.StructureBeacon)
				} else {
					targetIdent = aeronauticalgroundlighttimeslicetype.StructureBeacon.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.StructureBeacon = %s", aeronauticalgroundlighttimeslicetypeIdent, targetIdent))
			}
			if aeronauticalgroundlighttimeslicetype.AerodromeBeacon != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(aeronauticalgroundlighttimeslicetype.AerodromeBeacon); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(aeronauticalgroundlighttimeslicetype.AerodromeBeacon)
				} else {
					targetIdent = aeronauticalgroundlighttimeslicetype.AerodromeBeacon.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.AerodromeBeacon = %s", aeronauticalgroundlighttimeslicetypeIdent, targetIdent))
			}
			if aeronauticalgroundlighttimeslicetype.Location != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(aeronauticalgroundlighttimeslicetype.Location); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(aeronauticalgroundlighttimeslicetype.Location)
				} else {
					targetIdent = aeronauticalgroundlighttimeslicetype.Location.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Location = %s", aeronauticalgroundlighttimeslicetypeIdent, targetIdent))
			}
			for _, elem := range aeronauticalgroundlighttimeslicetype.Annotation {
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
				pointers.WriteString(fmt.Sprintf("\n\t%s.Annotation = append(%s.Annotation, %s)", aeronauticalgroundlighttimeslicetypeIdent, aeronauticalgroundlighttimeslicetypeIdent, targetIdent))
			}
			for _, elem := range aeronauticalgroundlighttimeslicetype.Extension {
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
				pointers.WriteString(fmt.Sprintf("\n\t%s.Extension = append(%s.Extension, %s)", aeronauticalgroundlighttimeslicetypeIdent, aeronauticalgroundlighttimeslicetypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, aeronauticalgroundlighttype := range __gong__sortStageSetInstances(stage.AeronauticalGroundLightTypes, stage.AeronauticalGroundLightType_stagedOrder) {
			if stage.IsExternalInstance(aeronauticalgroundlighttype) {
				continue
			}
			aeronauticalgroundlighttypeIdent := aeronauticalgroundlighttype.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(aeronauticalgroundlighttype)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(aeronauticalgroundlighttype)
				stage.RecordKnownExport(expIdent, "AeronauticalGroundLightType", aeronauticalgroundlighttype.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &aixmfeatures.AeronauticalGroundLightType{Name: %s}", expIdent, __gong__toRawStringLiteral(aeronauticalgroundlighttype.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", aeronauticalgroundlighttypeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.AeronauticalGroundLightType{Name: %s}).Stage(stage)", aeronauticalgroundlighttypeIdent, __gong__toRawStringLiteral(aeronauticalgroundlighttype.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", aeronauticalgroundlighttypeIdent, __gong__toRawStringLiteral(aeronauticalgroundlighttype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", aeronauticalgroundlighttypeIdent, __gong__toRawStringLiteral(aeronauticalgroundlighttype.Id)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", aeronauticalgroundlighttypeIdent, __gong__toRawStringLiteral(aeronauticalgroundlighttype.Description)))
			if aeronauticalgroundlighttype.Identifier != nil {
				if stage.GmlStage != nil {
					if extRef, isExt := stage.GmlStage.GetExternalExport(aeronauticalgroundlighttype.Identifier); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.GmlStage.GongGetExportIdentifier(aeronauticalgroundlighttype.Identifier)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", aeronauticalgroundlighttypeIdent, targetIdent))
				}
			}
			for _, elem := range aeronauticalgroundlighttype.NameXSD {
				if elem == nil {
					continue
				}
				if stage.GmlStage != nil {
					if extRef, isExt := stage.GmlStage.GetExternalExport(elem); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.GmlStage.GongGetExportIdentifier(elem)
					pointers.WriteString(fmt.Sprintf("\n\t%s.NameXSD = append(%s.NameXSD, %s)", aeronauticalgroundlighttypeIdent, aeronauticalgroundlighttypeIdent, targetIdent))
				}
			}
			if aeronauticalgroundlighttype.BoundedBy != nil {
				if stage.GmlStage != nil {
					if extRef, isExt := stage.GmlStage.GetExternalExport(aeronauticalgroundlighttype.BoundedBy); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.GmlStage.GongGetExportIdentifier(aeronauticalgroundlighttype.BoundedBy)
					pointers.WriteString(fmt.Sprintf("\n\t%s.BoundedBy = %s", aeronauticalgroundlighttypeIdent, targetIdent))
				}
			}
			if aeronauticalgroundlighttype.FeatureMetadata != nil {
				if stage.AixmabstractgmlobjecttypesStage != nil {
					if extRef, isExt := stage.AixmabstractgmlobjecttypesStage.GetExternalExport(aeronauticalgroundlighttype.FeatureMetadata); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmabstractgmlobjecttypesStage.GongGetExportIdentifier(aeronauticalgroundlighttype.FeatureMetadata)
					pointers.WriteString(fmt.Sprintf("\n\t%s.FeatureMetadata = %s", aeronauticalgroundlighttypeIdent, targetIdent))
				}
			}
			for _, elem := range aeronauticalgroundlighttype.TimeSlice {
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
				pointers.WriteString(fmt.Sprintf("\n\t%s.TimeSlice = append(%s.TimeSlice, %s)", aeronauticalgroundlighttypeIdent, aeronauticalgroundlighttypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, airportheliportpropertytype := range __gong__sortStageSetInstances(stage.AirportHeliportPropertyTypes, stage.AirportHeliportPropertyType_stagedOrder) {
			if stage.IsExternalInstance(airportheliportpropertytype) {
				continue
			}
			airportheliportpropertytypeIdent := airportheliportpropertytype.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(airportheliportpropertytype)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(airportheliportpropertytype)
				stage.RecordKnownExport(expIdent, "AirportHeliportPropertyType", airportheliportpropertytype.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &aixmfeatures.AirportHeliportPropertyType{Name: %s}", expIdent, __gong__toRawStringLiteral(airportheliportpropertytype.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", airportheliportpropertytypeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.AirportHeliportPropertyType{Name: %s}).Stage(stage)", airportheliportpropertytypeIdent, __gong__toRawStringLiteral(airportheliportpropertytype.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", airportheliportpropertytypeIdent, __gong__toRawStringLiteral(airportheliportpropertytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Owns = %t", airportheliportpropertytypeIdent, airportheliportpropertytype.Owns))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", airportheliportpropertytypeIdent, __gong__toRawStringLiteral(airportheliportpropertytype.NilReason)))
			values.WriteString(fmt.Sprintf("\n\t%s.Type_XSD = %s", airportheliportpropertytypeIdent, __gong__toRawStringLiteral(airportheliportpropertytype.Type_XSD)))
			values.WriteString(fmt.Sprintf("\n\t%s.Href = %s", airportheliportpropertytypeIdent, __gong__toRawStringLiteral(airportheliportpropertytype.Href)))
			values.WriteString(fmt.Sprintf("\n\t%s.Role = %s", airportheliportpropertytypeIdent, __gong__toRawStringLiteral(airportheliportpropertytype.Role)))
			values.WriteString(fmt.Sprintf("\n\t%s.Arcrole = %s", airportheliportpropertytypeIdent, __gong__toRawStringLiteral(airportheliportpropertytype.Arcrole)))
			values.WriteString(fmt.Sprintf("\n\t%s.Title = %s", airportheliportpropertytypeIdent, __gong__toRawStringLiteral(airportheliportpropertytype.Title)))
			values.WriteString(fmt.Sprintf("\n\t%s.Show = %s", airportheliportpropertytypeIdent, __gong__toRawStringLiteral(airportheliportpropertytype.Show)))
			values.WriteString(fmt.Sprintf("\n\t%s.Actuate = %s", airportheliportpropertytypeIdent, __gong__toRawStringLiteral(airportheliportpropertytype.Actuate)))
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
		for _, elevatedcurvepropertytype := range __gong__sortStageSetInstances(stage.ElevatedCurvePropertyTypes, stage.ElevatedCurvePropertyType_stagedOrder) {
			if stage.IsExternalInstance(elevatedcurvepropertytype) {
				continue
			}
			elevatedcurvepropertytypeIdent := elevatedcurvepropertytype.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(elevatedcurvepropertytype)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(elevatedcurvepropertytype)
				stage.RecordKnownExport(expIdent, "ElevatedCurvePropertyType", elevatedcurvepropertytype.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &aixmfeatures.ElevatedCurvePropertyType{Name: %s}", expIdent, __gong__toRawStringLiteral(elevatedcurvepropertytype.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", elevatedcurvepropertytypeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.ElevatedCurvePropertyType{Name: %s}).Stage(stage)", elevatedcurvepropertytypeIdent, __gong__toRawStringLiteral(elevatedcurvepropertytype.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", elevatedcurvepropertytypeIdent, __gong__toRawStringLiteral(elevatedcurvepropertytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", elevatedcurvepropertytypeIdent, __gong__toRawStringLiteral(elevatedcurvepropertytype.NilReason)))
			if elevatedcurvepropertytype.ElevatedCurve != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elevatedcurvepropertytype.ElevatedCurve); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elevatedcurvepropertytype.ElevatedCurve)
				} else {
					targetIdent = elevatedcurvepropertytype.ElevatedCurve.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.ElevatedCurve = %s", elevatedcurvepropertytypeIdent, targetIdent))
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
		for _, elevatedpointpropertytype := range __gong__sortStageSetInstances(stage.ElevatedPointPropertyTypes, stage.ElevatedPointPropertyType_stagedOrder) {
			if stage.IsExternalInstance(elevatedpointpropertytype) {
				continue
			}
			elevatedpointpropertytypeIdent := elevatedpointpropertytype.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(elevatedpointpropertytype)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(elevatedpointpropertytype)
				stage.RecordKnownExport(expIdent, "ElevatedPointPropertyType", elevatedpointpropertytype.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &aixmfeatures.ElevatedPointPropertyType{Name: %s}", expIdent, __gong__toRawStringLiteral(elevatedpointpropertytype.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", elevatedpointpropertytypeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.ElevatedPointPropertyType{Name: %s}).Stage(stage)", elevatedpointpropertytypeIdent, __gong__toRawStringLiteral(elevatedpointpropertytype.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", elevatedpointpropertytypeIdent, __gong__toRawStringLiteral(elevatedpointpropertytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", elevatedpointpropertytypeIdent, __gong__toRawStringLiteral(elevatedpointpropertytype.NilReason)))
			if elevatedpointpropertytype.ElevatedPoint != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elevatedpointpropertytype.ElevatedPoint); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elevatedpointpropertytype.ElevatedPoint)
				} else {
					targetIdent = elevatedpointpropertytype.ElevatedPoint.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.ElevatedPoint = %s", elevatedpointpropertytypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, elevatedpointtype := range __gong__sortStageSetInstances(stage.ElevatedPointTypes, stage.ElevatedPointType_stagedOrder) {
			if stage.IsExternalInstance(elevatedpointtype) {
				continue
			}
			elevatedpointtypeIdent := elevatedpointtype.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(elevatedpointtype)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(elevatedpointtype)
				stage.RecordKnownExport(expIdent, "ElevatedPointType", elevatedpointtype.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &aixmfeatures.ElevatedPointType{Name: %s}", expIdent, __gong__toRawStringLiteral(elevatedpointtype.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", elevatedpointtypeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.ElevatedPointType{Name: %s}).Stage(stage)", elevatedpointtypeIdent, __gong__toRawStringLiteral(elevatedpointtype.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", elevatedpointtypeIdent, __gong__toRawStringLiteral(elevatedpointtype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", elevatedpointtypeIdent, __gong__toRawStringLiteral(elevatedpointtype.Id)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", elevatedpointtypeIdent, __gong__toRawStringLiteral(elevatedpointtype.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.SrsName = %s", elevatedpointtypeIdent, __gong__toRawStringLiteral(elevatedpointtype.SrsName)))
			if elevatedpointtype.Identifier != nil {
				if stage.GmlStage != nil {
					if extRef, isExt := stage.GmlStage.GetExternalExport(elevatedpointtype.Identifier); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.GmlStage.GongGetExportIdentifier(elevatedpointtype.Identifier)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", elevatedpointtypeIdent, targetIdent))
				}
			}
			for _, elem := range elevatedpointtype.NameXSD {
				if elem == nil {
					continue
				}
				if stage.GmlStage != nil {
					if extRef, isExt := stage.GmlStage.GetExternalExport(elem); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.GmlStage.GongGetExportIdentifier(elem)
					pointers.WriteString(fmt.Sprintf("\n\t%s.NameXSD = append(%s.NameXSD, %s)", elevatedpointtypeIdent, elevatedpointtypeIdent, targetIdent))
				}
			}
			if elevatedpointtype.Pos != nil {
				if stage.GmlStage != nil {
					if extRef, isExt := stage.GmlStage.GetExternalExport(elevatedpointtype.Pos); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.GmlStage.GongGetExportIdentifier(elevatedpointtype.Pos)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Pos = %s", elevatedpointtypeIdent, targetIdent))
				}
			}
			if elevatedpointtype.HorizontalAccuracy != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(elevatedpointtype.HorizontalAccuracy); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(elevatedpointtype.HorizontalAccuracy)
					pointers.WriteString(fmt.Sprintf("\n\t%s.HorizontalAccuracy = %s", elevatedpointtypeIdent, targetIdent))
				}
			}
			for _, elem := range elevatedpointtype.Annotation {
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
				pointers.WriteString(fmt.Sprintf("\n\t%s.Annotation = append(%s.Annotation, %s)", elevatedpointtypeIdent, elevatedpointtypeIdent, targetIdent))
			}
			if elevatedpointtype.Elevation != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(elevatedpointtype.Elevation); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(elevatedpointtype.Elevation)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Elevation = %s", elevatedpointtypeIdent, targetIdent))
				}
			}
			if elevatedpointtype.GeoidUndulation != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(elevatedpointtype.GeoidUndulation); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(elevatedpointtype.GeoidUndulation)
					pointers.WriteString(fmt.Sprintf("\n\t%s.GeoidUndulation = %s", elevatedpointtypeIdent, targetIdent))
				}
			}
			if elevatedpointtype.VerticalDatum != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(elevatedpointtype.VerticalDatum); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(elevatedpointtype.VerticalDatum)
					pointers.WriteString(fmt.Sprintf("\n\t%s.VerticalDatum = %s", elevatedpointtypeIdent, targetIdent))
				}
			}
			if elevatedpointtype.VerticalAccuracy != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(elevatedpointtype.VerticalAccuracy); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(elevatedpointtype.VerticalAccuracy)
					pointers.WriteString(fmt.Sprintf("\n\t%s.VerticalAccuracy = %s", elevatedpointtypeIdent, targetIdent))
				}
			}
			for _, elem := range elevatedpointtype.Extension {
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
				pointers.WriteString(fmt.Sprintf("\n\t%s.Extension = append(%s.Extension, %s)", elevatedpointtypeIdent, elevatedpointtypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, elevatedsurfacepropertytype := range __gong__sortStageSetInstances(stage.ElevatedSurfacePropertyTypes, stage.ElevatedSurfacePropertyType_stagedOrder) {
			if stage.IsExternalInstance(elevatedsurfacepropertytype) {
				continue
			}
			elevatedsurfacepropertytypeIdent := elevatedsurfacepropertytype.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(elevatedsurfacepropertytype)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(elevatedsurfacepropertytype)
				stage.RecordKnownExport(expIdent, "ElevatedSurfacePropertyType", elevatedsurfacepropertytype.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &aixmfeatures.ElevatedSurfacePropertyType{Name: %s}", expIdent, __gong__toRawStringLiteral(elevatedsurfacepropertytype.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", elevatedsurfacepropertytypeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.ElevatedSurfacePropertyType{Name: %s}).Stage(stage)", elevatedsurfacepropertytypeIdent, __gong__toRawStringLiteral(elevatedsurfacepropertytype.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", elevatedsurfacepropertytypeIdent, __gong__toRawStringLiteral(elevatedsurfacepropertytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", elevatedsurfacepropertytypeIdent, __gong__toRawStringLiteral(elevatedsurfacepropertytype.NilReason)))
			if elevatedsurfacepropertytype.ElevatedSurface != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elevatedsurfacepropertytype.ElevatedSurface); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elevatedsurfacepropertytype.ElevatedSurface)
				} else {
					targetIdent = elevatedsurfacepropertytype.ElevatedSurface.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.ElevatedSurface = %s", elevatedsurfacepropertytypeIdent, targetIdent))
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
		for _, groundlightsystempropertytype := range __gong__sortStageSetInstances(stage.GroundLightSystemPropertyTypes, stage.GroundLightSystemPropertyType_stagedOrder) {
			if stage.IsExternalInstance(groundlightsystempropertytype) {
				continue
			}
			groundlightsystempropertytypeIdent := groundlightsystempropertytype.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(groundlightsystempropertytype)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(groundlightsystempropertytype)
				stage.RecordKnownExport(expIdent, "GroundLightSystemPropertyType", groundlightsystempropertytype.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &aixmfeatures.GroundLightSystemPropertyType{Name: %s}", expIdent, __gong__toRawStringLiteral(groundlightsystempropertytype.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", groundlightsystempropertytypeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.GroundLightSystemPropertyType{Name: %s}).Stage(stage)", groundlightsystempropertytypeIdent, __gong__toRawStringLiteral(groundlightsystempropertytype.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", groundlightsystempropertytypeIdent, __gong__toRawStringLiteral(groundlightsystempropertytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Owns = %t", groundlightsystempropertytypeIdent, groundlightsystempropertytype.Owns))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", groundlightsystempropertytypeIdent, __gong__toRawStringLiteral(groundlightsystempropertytype.NilReason)))
			values.WriteString(fmt.Sprintf("\n\t%s.Type_XSD = %s", groundlightsystempropertytypeIdent, __gong__toRawStringLiteral(groundlightsystempropertytype.Type_XSD)))
			values.WriteString(fmt.Sprintf("\n\t%s.Href = %s", groundlightsystempropertytypeIdent, __gong__toRawStringLiteral(groundlightsystempropertytype.Href)))
			values.WriteString(fmt.Sprintf("\n\t%s.Role = %s", groundlightsystempropertytypeIdent, __gong__toRawStringLiteral(groundlightsystempropertytype.Role)))
			values.WriteString(fmt.Sprintf("\n\t%s.Arcrole = %s", groundlightsystempropertytypeIdent, __gong__toRawStringLiteral(groundlightsystempropertytype.Arcrole)))
			values.WriteString(fmt.Sprintf("\n\t%s.Title = %s", groundlightsystempropertytypeIdent, __gong__toRawStringLiteral(groundlightsystempropertytype.Title)))
			values.WriteString(fmt.Sprintf("\n\t%s.Show = %s", groundlightsystempropertytypeIdent, __gong__toRawStringLiteral(groundlightsystempropertytype.Show)))
			values.WriteString(fmt.Sprintf("\n\t%s.Actuate = %s", groundlightsystempropertytypeIdent, __gong__toRawStringLiteral(groundlightsystempropertytype.Actuate)))
		}
	}
	if stage != nil {
		for _, lightelementpropertytype := range __gong__sortStageSetInstances(stage.LightElementPropertyTypes, stage.LightElementPropertyType_stagedOrder) {
			if stage.IsExternalInstance(lightelementpropertytype) {
				continue
			}
			lightelementpropertytypeIdent := lightelementpropertytype.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(lightelementpropertytype)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(lightelementpropertytype)
				stage.RecordKnownExport(expIdent, "LightElementPropertyType", lightelementpropertytype.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &aixmfeatures.LightElementPropertyType{Name: %s}", expIdent, __gong__toRawStringLiteral(lightelementpropertytype.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", lightelementpropertytypeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.LightElementPropertyType{Name: %s}).Stage(stage)", lightelementpropertytypeIdent, __gong__toRawStringLiteral(lightelementpropertytype.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", lightelementpropertytypeIdent, __gong__toRawStringLiteral(lightelementpropertytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", lightelementpropertytypeIdent, __gong__toRawStringLiteral(lightelementpropertytype.NilReason)))
			if lightelementpropertytype.LightElement != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(lightelementpropertytype.LightElement); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(lightelementpropertytype.LightElement)
				} else {
					targetIdent = lightelementpropertytype.LightElement.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.LightElement = %s", lightelementpropertytypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, lightelementstatuspropertytype := range __gong__sortStageSetInstances(stage.LightElementStatusPropertyTypes, stage.LightElementStatusPropertyType_stagedOrder) {
			if stage.IsExternalInstance(lightelementstatuspropertytype) {
				continue
			}
			lightelementstatuspropertytypeIdent := lightelementstatuspropertytype.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(lightelementstatuspropertytype)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(lightelementstatuspropertytype)
				stage.RecordKnownExport(expIdent, "LightElementStatusPropertyType", lightelementstatuspropertytype.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &aixmfeatures.LightElementStatusPropertyType{Name: %s}", expIdent, __gong__toRawStringLiteral(lightelementstatuspropertytype.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", lightelementstatuspropertytypeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.LightElementStatusPropertyType{Name: %s}).Stage(stage)", lightelementstatuspropertytypeIdent, __gong__toRawStringLiteral(lightelementstatuspropertytype.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", lightelementstatuspropertytypeIdent, __gong__toRawStringLiteral(lightelementstatuspropertytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", lightelementstatuspropertytypeIdent, __gong__toRawStringLiteral(lightelementstatuspropertytype.NilReason)))
			if lightelementstatuspropertytype.LightElementStatus != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(lightelementstatuspropertytype.LightElementStatus); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(lightelementstatuspropertytype.LightElementStatus)
				} else {
					targetIdent = lightelementstatuspropertytype.LightElementStatus.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.LightElementStatus = %s", lightelementstatuspropertytypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, lightelementstatustype := range __gong__sortStageSetInstances(stage.LightElementStatusTypes, stage.LightElementStatusType_stagedOrder) {
			if stage.IsExternalInstance(lightelementstatustype) {
				continue
			}
			lightelementstatustypeIdent := lightelementstatustype.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(lightelementstatustype)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(lightelementstatustype)
				stage.RecordKnownExport(expIdent, "LightElementStatusType", lightelementstatustype.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &aixmfeatures.LightElementStatusType{Name: %s}", expIdent, __gong__toRawStringLiteral(lightelementstatustype.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", lightelementstatustypeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.LightElementStatusType{Name: %s}).Stage(stage)", lightelementstatustypeIdent, __gong__toRawStringLiteral(lightelementstatustype.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", lightelementstatustypeIdent, __gong__toRawStringLiteral(lightelementstatustype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", lightelementstatustypeIdent, __gong__toRawStringLiteral(lightelementstatustype.Id)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", lightelementstatustypeIdent, __gong__toRawStringLiteral(lightelementstatustype.Description)))
			if lightelementstatustype.Identifier != nil {
				if stage.GmlStage != nil {
					if extRef, isExt := stage.GmlStage.GetExternalExport(lightelementstatustype.Identifier); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.GmlStage.GongGetExportIdentifier(lightelementstatustype.Identifier)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", lightelementstatustypeIdent, targetIdent))
				}
			}
			for _, elem := range lightelementstatustype.NameXSD {
				if elem == nil {
					continue
				}
				if stage.GmlStage != nil {
					if extRef, isExt := stage.GmlStage.GetExternalExport(elem); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.GmlStage.GongGetExportIdentifier(elem)
					pointers.WriteString(fmt.Sprintf("\n\t%s.NameXSD = append(%s.NameXSD, %s)", lightelementstatustypeIdent, lightelementstatustypeIdent, targetIdent))
				}
			}
			for _, elem := range lightelementstatustype.TimeInterval {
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
				pointers.WriteString(fmt.Sprintf("\n\t%s.TimeInterval = append(%s.TimeInterval, %s)", lightelementstatustypeIdent, lightelementstatustypeIdent, targetIdent))
			}
			for _, elem := range lightelementstatustype.Annotation {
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
				pointers.WriteString(fmt.Sprintf("\n\t%s.Annotation = append(%s.Annotation, %s)", lightelementstatustypeIdent, lightelementstatustypeIdent, targetIdent))
			}
			for _, elem := range lightelementstatustype.SpecialDateAuthority {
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
				pointers.WriteString(fmt.Sprintf("\n\t%s.SpecialDateAuthority = append(%s.SpecialDateAuthority, %s)", lightelementstatustypeIdent, lightelementstatustypeIdent, targetIdent))
			}
			if lightelementstatustype.Status != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(lightelementstatustype.Status); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(lightelementstatustype.Status)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Status = %s", lightelementstatustypeIdent, targetIdent))
				}
			}
			for _, elem := range lightelementstatustype.Extension {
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
				pointers.WriteString(fmt.Sprintf("\n\t%s.Extension = append(%s.Extension, %s)", lightelementstatustypeIdent, lightelementstatustypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, lightelementtype := range __gong__sortStageSetInstances(stage.LightElementTypes, stage.LightElementType_stagedOrder) {
			if stage.IsExternalInstance(lightelementtype) {
				continue
			}
			lightelementtypeIdent := lightelementtype.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(lightelementtype)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(lightelementtype)
				stage.RecordKnownExport(expIdent, "LightElementType", lightelementtype.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &aixmfeatures.LightElementType{Name: %s}", expIdent, __gong__toRawStringLiteral(lightelementtype.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", lightelementtypeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.LightElementType{Name: %s}).Stage(stage)", lightelementtypeIdent, __gong__toRawStringLiteral(lightelementtype.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", lightelementtypeIdent, __gong__toRawStringLiteral(lightelementtype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", lightelementtypeIdent, __gong__toRawStringLiteral(lightelementtype.Id)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", lightelementtypeIdent, __gong__toRawStringLiteral(lightelementtype.Description)))
			if lightelementtype.Identifier != nil {
				if stage.GmlStage != nil {
					if extRef, isExt := stage.GmlStage.GetExternalExport(lightelementtype.Identifier); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.GmlStage.GongGetExportIdentifier(lightelementtype.Identifier)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", lightelementtypeIdent, targetIdent))
				}
			}
			for _, elem := range lightelementtype.NameXSD {
				if elem == nil {
					continue
				}
				if stage.GmlStage != nil {
					if extRef, isExt := stage.GmlStage.GetExternalExport(elem); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.GmlStage.GongGetExportIdentifier(elem)
					pointers.WriteString(fmt.Sprintf("\n\t%s.NameXSD = append(%s.NameXSD, %s)", lightelementtypeIdent, lightelementtypeIdent, targetIdent))
				}
			}
			if lightelementtype.Colour != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(lightelementtype.Colour); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(lightelementtype.Colour)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Colour = %s", lightelementtypeIdent, targetIdent))
				}
			}
			if lightelementtype.IntensityLevel != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(lightelementtype.IntensityLevel); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(lightelementtype.IntensityLevel)
					pointers.WriteString(fmt.Sprintf("\n\t%s.IntensityLevel = %s", lightelementtypeIdent, targetIdent))
				}
			}
			if lightelementtype.Intensity != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(lightelementtype.Intensity); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(lightelementtype.Intensity)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Intensity = %s", lightelementtypeIdent, targetIdent))
				}
			}
			if lightelementtype.Type_XSD != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(lightelementtype.Type_XSD); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(lightelementtype.Type_XSD)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Type_XSD = %s", lightelementtypeIdent, targetIdent))
				}
			}
			if lightelementtype.Location != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(lightelementtype.Location); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(lightelementtype.Location)
				} else {
					targetIdent = lightelementtype.Location.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Location = %s", lightelementtypeIdent, targetIdent))
			}
			for _, elem := range lightelementtype.Annotation {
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
				pointers.WriteString(fmt.Sprintf("\n\t%s.Annotation = append(%s.Annotation, %s)", lightelementtypeIdent, lightelementtypeIdent, targetIdent))
			}
			for _, elem := range lightelementtype.Availability {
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
				pointers.WriteString(fmt.Sprintf("\n\t%s.Availability = append(%s.Availability, %s)", lightelementtypeIdent, lightelementtypeIdent, targetIdent))
			}
			for _, elem := range lightelementtype.Extension {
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
				pointers.WriteString(fmt.Sprintf("\n\t%s.Extension = append(%s.Extension, %s)", lightelementtypeIdent, lightelementtypeIdent, targetIdent))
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
		for _, markerbeaconpropertytype := range __gong__sortStageSetInstances(stage.MarkerBeaconPropertyTypes, stage.MarkerBeaconPropertyType_stagedOrder) {
			if stage.IsExternalInstance(markerbeaconpropertytype) {
				continue
			}
			markerbeaconpropertytypeIdent := markerbeaconpropertytype.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(markerbeaconpropertytype)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(markerbeaconpropertytype)
				stage.RecordKnownExport(expIdent, "MarkerBeaconPropertyType", markerbeaconpropertytype.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &aixmfeatures.MarkerBeaconPropertyType{Name: %s}", expIdent, __gong__toRawStringLiteral(markerbeaconpropertytype.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", markerbeaconpropertytypeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.MarkerBeaconPropertyType{Name: %s}).Stage(stage)", markerbeaconpropertytypeIdent, __gong__toRawStringLiteral(markerbeaconpropertytype.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", markerbeaconpropertytypeIdent, __gong__toRawStringLiteral(markerbeaconpropertytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Owns = %t", markerbeaconpropertytypeIdent, markerbeaconpropertytype.Owns))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", markerbeaconpropertytypeIdent, __gong__toRawStringLiteral(markerbeaconpropertytype.NilReason)))
			values.WriteString(fmt.Sprintf("\n\t%s.Type_XSD = %s", markerbeaconpropertytypeIdent, __gong__toRawStringLiteral(markerbeaconpropertytype.Type_XSD)))
			values.WriteString(fmt.Sprintf("\n\t%s.Href = %s", markerbeaconpropertytypeIdent, __gong__toRawStringLiteral(markerbeaconpropertytype.Href)))
			values.WriteString(fmt.Sprintf("\n\t%s.Role = %s", markerbeaconpropertytypeIdent, __gong__toRawStringLiteral(markerbeaconpropertytype.Role)))
			values.WriteString(fmt.Sprintf("\n\t%s.Arcrole = %s", markerbeaconpropertytypeIdent, __gong__toRawStringLiteral(markerbeaconpropertytype.Arcrole)))
			values.WriteString(fmt.Sprintf("\n\t%s.Title = %s", markerbeaconpropertytypeIdent, __gong__toRawStringLiteral(markerbeaconpropertytype.Title)))
			values.WriteString(fmt.Sprintf("\n\t%s.Show = %s", markerbeaconpropertytypeIdent, __gong__toRawStringLiteral(markerbeaconpropertytype.Show)))
			values.WriteString(fmt.Sprintf("\n\t%s.Actuate = %s", markerbeaconpropertytypeIdent, __gong__toRawStringLiteral(markerbeaconpropertytype.Actuate)))
		}
	}
	if stage != nil {
		for _, navaidequipmentpropertytype := range __gong__sortStageSetInstances(stage.NavaidEquipmentPropertyTypes, stage.NavaidEquipmentPropertyType_stagedOrder) {
			if stage.IsExternalInstance(navaidequipmentpropertytype) {
				continue
			}
			navaidequipmentpropertytypeIdent := navaidequipmentpropertytype.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(navaidequipmentpropertytype)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(navaidequipmentpropertytype)
				stage.RecordKnownExport(expIdent, "NavaidEquipmentPropertyType", navaidequipmentpropertytype.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &aixmfeatures.NavaidEquipmentPropertyType{Name: %s}", expIdent, __gong__toRawStringLiteral(navaidequipmentpropertytype.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", navaidequipmentpropertytypeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.NavaidEquipmentPropertyType{Name: %s}).Stage(stage)", navaidequipmentpropertytypeIdent, __gong__toRawStringLiteral(navaidequipmentpropertytype.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", navaidequipmentpropertytypeIdent, __gong__toRawStringLiteral(navaidequipmentpropertytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Owns = %t", navaidequipmentpropertytypeIdent, navaidequipmentpropertytype.Owns))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", navaidequipmentpropertytypeIdent, __gong__toRawStringLiteral(navaidequipmentpropertytype.NilReason)))
			values.WriteString(fmt.Sprintf("\n\t%s.Type_XSD = %s", navaidequipmentpropertytypeIdent, __gong__toRawStringLiteral(navaidequipmentpropertytype.Type_XSD)))
			values.WriteString(fmt.Sprintf("\n\t%s.Href = %s", navaidequipmentpropertytypeIdent, __gong__toRawStringLiteral(navaidequipmentpropertytype.Href)))
			values.WriteString(fmt.Sprintf("\n\t%s.Role = %s", navaidequipmentpropertytypeIdent, __gong__toRawStringLiteral(navaidequipmentpropertytype.Role)))
			values.WriteString(fmt.Sprintf("\n\t%s.Arcrole = %s", navaidequipmentpropertytypeIdent, __gong__toRawStringLiteral(navaidequipmentpropertytype.Arcrole)))
			values.WriteString(fmt.Sprintf("\n\t%s.Title = %s", navaidequipmentpropertytypeIdent, __gong__toRawStringLiteral(navaidequipmentpropertytype.Title)))
			values.WriteString(fmt.Sprintf("\n\t%s.Show = %s", navaidequipmentpropertytypeIdent, __gong__toRawStringLiteral(navaidequipmentpropertytype.Show)))
			values.WriteString(fmt.Sprintf("\n\t%s.Actuate = %s", navaidequipmentpropertytypeIdent, __gong__toRawStringLiteral(navaidequipmentpropertytype.Actuate)))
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
		for _, obstacleareatimeslicepropertytype := range __gong__sortStageSetInstances(stage.ObstacleAreaTimeSlicePropertyTypes, stage.ObstacleAreaTimeSlicePropertyType_stagedOrder) {
			if stage.IsExternalInstance(obstacleareatimeslicepropertytype) {
				continue
			}
			obstacleareatimeslicepropertytypeIdent := obstacleareatimeslicepropertytype.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(obstacleareatimeslicepropertytype)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(obstacleareatimeslicepropertytype)
				stage.RecordKnownExport(expIdent, "ObstacleAreaTimeSlicePropertyType", obstacleareatimeslicepropertytype.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &aixmfeatures.ObstacleAreaTimeSlicePropertyType{Name: %s}", expIdent, __gong__toRawStringLiteral(obstacleareatimeslicepropertytype.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", obstacleareatimeslicepropertytypeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.ObstacleAreaTimeSlicePropertyType{Name: %s}).Stage(stage)", obstacleareatimeslicepropertytypeIdent, __gong__toRawStringLiteral(obstacleareatimeslicepropertytype.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", obstacleareatimeslicepropertytypeIdent, __gong__toRawStringLiteral(obstacleareatimeslicepropertytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Owns = %t", obstacleareatimeslicepropertytypeIdent, obstacleareatimeslicepropertytype.Owns))
			if obstacleareatimeslicepropertytype.ObstacleAreaTimeSlice != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(obstacleareatimeslicepropertytype.ObstacleAreaTimeSlice); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(obstacleareatimeslicepropertytype.ObstacleAreaTimeSlice)
				} else {
					targetIdent = obstacleareatimeslicepropertytype.ObstacleAreaTimeSlice.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.ObstacleAreaTimeSlice = %s", obstacleareatimeslicepropertytypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, obstacleareatimeslicetype := range __gong__sortStageSetInstances(stage.ObstacleAreaTimeSliceTypes, stage.ObstacleAreaTimeSliceType_stagedOrder) {
			if stage.IsExternalInstance(obstacleareatimeslicetype) {
				continue
			}
			obstacleareatimeslicetypeIdent := obstacleareatimeslicetype.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(obstacleareatimeslicetype)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(obstacleareatimeslicetype)
				stage.RecordKnownExport(expIdent, "ObstacleAreaTimeSliceType", obstacleareatimeslicetype.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &aixmfeatures.ObstacleAreaTimeSliceType{Name: %s}", expIdent, __gong__toRawStringLiteral(obstacleareatimeslicetype.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", obstacleareatimeslicetypeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.ObstacleAreaTimeSliceType{Name: %s}).Stage(stage)", obstacleareatimeslicetypeIdent, __gong__toRawStringLiteral(obstacleareatimeslicetype.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", obstacleareatimeslicetypeIdent, __gong__toRawStringLiteral(obstacleareatimeslicetype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", obstacleareatimeslicetypeIdent, __gong__toRawStringLiteral(obstacleareatimeslicetype.Id)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", obstacleareatimeslicetypeIdent, __gong__toRawStringLiteral(obstacleareatimeslicetype.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.Interpretation = %s", obstacleareatimeslicetypeIdent, __gong__toRawStringLiteral(obstacleareatimeslicetype.Interpretation)))
			values.WriteString(fmt.Sprintf("\n\t%s.SequenceNumber = %d", obstacleareatimeslicetypeIdent, obstacleareatimeslicetype.SequenceNumber))
			values.WriteString(fmt.Sprintf("\n\t%s.CorrectionNumber = %d", obstacleareatimeslicetypeIdent, obstacleareatimeslicetype.CorrectionNumber))
			if obstacleareatimeslicetype.Identifier != nil {
				if stage.GmlStage != nil {
					if extRef, isExt := stage.GmlStage.GetExternalExport(obstacleareatimeslicetype.Identifier); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.GmlStage.GongGetExportIdentifier(obstacleareatimeslicetype.Identifier)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", obstacleareatimeslicetypeIdent, targetIdent))
				}
			}
			for _, elem := range obstacleareatimeslicetype.NameXSD {
				if elem == nil {
					continue
				}
				if stage.GmlStage != nil {
					if extRef, isExt := stage.GmlStage.GetExternalExport(elem); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.GmlStage.GongGetExportIdentifier(elem)
					pointers.WriteString(fmt.Sprintf("\n\t%s.NameXSD = append(%s.NameXSD, %s)", obstacleareatimeslicetypeIdent, obstacleareatimeslicetypeIdent, targetIdent))
				}
			}
			if obstacleareatimeslicetype.ValidTime != nil {
				if stage.GmlStage != nil {
					if extRef, isExt := stage.GmlStage.GetExternalExport(obstacleareatimeslicetype.ValidTime); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.GmlStage.GongGetExportIdentifier(obstacleareatimeslicetype.ValidTime)
					pointers.WriteString(fmt.Sprintf("\n\t%s.ValidTime = %s", obstacleareatimeslicetypeIdent, targetIdent))
				}
			}
			if obstacleareatimeslicetype.TimeSliceMetadata != nil {
				if stage.AixmabstractgmlobjecttypesStage != nil {
					if extRef, isExt := stage.AixmabstractgmlobjecttypesStage.GetExternalExport(obstacleareatimeslicetype.TimeSliceMetadata); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmabstractgmlobjecttypesStage.GongGetExportIdentifier(obstacleareatimeslicetype.TimeSliceMetadata)
					pointers.WriteString(fmt.Sprintf("\n\t%s.TimeSliceMetadata = %s", obstacleareatimeslicetypeIdent, targetIdent))
				}
			}
			if obstacleareatimeslicetype.FeatureLifetime != nil {
				if stage.GmlStage != nil {
					if extRef, isExt := stage.GmlStage.GetExternalExport(obstacleareatimeslicetype.FeatureLifetime); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.GmlStage.GongGetExportIdentifier(obstacleareatimeslicetype.FeatureLifetime)
					pointers.WriteString(fmt.Sprintf("\n\t%s.FeatureLifetime = %s", obstacleareatimeslicetypeIdent, targetIdent))
				}
			}
			if obstacleareatimeslicetype.Type_XSD != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(obstacleareatimeslicetype.Type_XSD); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(obstacleareatimeslicetype.Type_XSD)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Type_XSD = %s", obstacleareatimeslicetypeIdent, targetIdent))
				}
			}
			if obstacleareatimeslicetype.ObstructionIdSurfaceCondition != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(obstacleareatimeslicetype.ObstructionIdSurfaceCondition); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(obstacleareatimeslicetype.ObstructionIdSurfaceCondition)
					pointers.WriteString(fmt.Sprintf("\n\t%s.ObstructionIdSurfaceCondition = %s", obstacleareatimeslicetypeIdent, targetIdent))
				}
			}
			if obstacleareatimeslicetype.Reference_ownerOrganisation != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(obstacleareatimeslicetype.Reference_ownerOrganisation); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(obstacleareatimeslicetype.Reference_ownerOrganisation)
				} else {
					targetIdent = obstacleareatimeslicetype.Reference_ownerOrganisation.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Reference_ownerOrganisation = %s", obstacleareatimeslicetypeIdent, targetIdent))
			}
			if obstacleareatimeslicetype.Reference_ownerRunway != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(obstacleareatimeslicetype.Reference_ownerRunway); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(obstacleareatimeslicetype.Reference_ownerRunway)
				} else {
					targetIdent = obstacleareatimeslicetype.Reference_ownerRunway.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Reference_ownerRunway = %s", obstacleareatimeslicetypeIdent, targetIdent))
			}
			if obstacleareatimeslicetype.Reference_ownerAirport != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(obstacleareatimeslicetype.Reference_ownerAirport); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(obstacleareatimeslicetype.Reference_ownerAirport)
				} else {
					targetIdent = obstacleareatimeslicetype.Reference_ownerAirport.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Reference_ownerAirport = %s", obstacleareatimeslicetypeIdent, targetIdent))
			}
			if obstacleareatimeslicetype.SurfaceExtent != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(obstacleareatimeslicetype.SurfaceExtent); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(obstacleareatimeslicetype.SurfaceExtent)
				} else {
					targetIdent = obstacleareatimeslicetype.SurfaceExtent.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.SurfaceExtent = %s", obstacleareatimeslicetypeIdent, targetIdent))
			}
			for _, elem := range obstacleareatimeslicetype.Obstacle {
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
				pointers.WriteString(fmt.Sprintf("\n\t%s.Obstacle = append(%s.Obstacle, %s)", obstacleareatimeslicetypeIdent, obstacleareatimeslicetypeIdent, targetIdent))
			}
			for _, elem := range obstacleareatimeslicetype.Annotation {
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
				pointers.WriteString(fmt.Sprintf("\n\t%s.Annotation = append(%s.Annotation, %s)", obstacleareatimeslicetypeIdent, obstacleareatimeslicetypeIdent, targetIdent))
			}
			for _, elem := range obstacleareatimeslicetype.Extension {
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
				pointers.WriteString(fmt.Sprintf("\n\t%s.Extension = append(%s.Extension, %s)", obstacleareatimeslicetypeIdent, obstacleareatimeslicetypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, obstacleareatype := range __gong__sortStageSetInstances(stage.ObstacleAreaTypes, stage.ObstacleAreaType_stagedOrder) {
			if stage.IsExternalInstance(obstacleareatype) {
				continue
			}
			obstacleareatypeIdent := obstacleareatype.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(obstacleareatype)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(obstacleareatype)
				stage.RecordKnownExport(expIdent, "ObstacleAreaType", obstacleareatype.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &aixmfeatures.ObstacleAreaType{Name: %s}", expIdent, __gong__toRawStringLiteral(obstacleareatype.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", obstacleareatypeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.ObstacleAreaType{Name: %s}).Stage(stage)", obstacleareatypeIdent, __gong__toRawStringLiteral(obstacleareatype.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", obstacleareatypeIdent, __gong__toRawStringLiteral(obstacleareatype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", obstacleareatypeIdent, __gong__toRawStringLiteral(obstacleareatype.Id)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", obstacleareatypeIdent, __gong__toRawStringLiteral(obstacleareatype.Description)))
			if obstacleareatype.Identifier != nil {
				if stage.GmlStage != nil {
					if extRef, isExt := stage.GmlStage.GetExternalExport(obstacleareatype.Identifier); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.GmlStage.GongGetExportIdentifier(obstacleareatype.Identifier)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", obstacleareatypeIdent, targetIdent))
				}
			}
			for _, elem := range obstacleareatype.NameXSD {
				if elem == nil {
					continue
				}
				if stage.GmlStage != nil {
					if extRef, isExt := stage.GmlStage.GetExternalExport(elem); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.GmlStage.GongGetExportIdentifier(elem)
					pointers.WriteString(fmt.Sprintf("\n\t%s.NameXSD = append(%s.NameXSD, %s)", obstacleareatypeIdent, obstacleareatypeIdent, targetIdent))
				}
			}
			if obstacleareatype.BoundedBy != nil {
				if stage.GmlStage != nil {
					if extRef, isExt := stage.GmlStage.GetExternalExport(obstacleareatype.BoundedBy); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.GmlStage.GongGetExportIdentifier(obstacleareatype.BoundedBy)
					pointers.WriteString(fmt.Sprintf("\n\t%s.BoundedBy = %s", obstacleareatypeIdent, targetIdent))
				}
			}
			if obstacleareatype.FeatureMetadata != nil {
				if stage.AixmabstractgmlobjecttypesStage != nil {
					if extRef, isExt := stage.AixmabstractgmlobjecttypesStage.GetExternalExport(obstacleareatype.FeatureMetadata); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmabstractgmlobjecttypesStage.GongGetExportIdentifier(obstacleareatype.FeatureMetadata)
					pointers.WriteString(fmt.Sprintf("\n\t%s.FeatureMetadata = %s", obstacleareatypeIdent, targetIdent))
				}
			}
			for _, elem := range obstacleareatype.TimeSlice {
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
				pointers.WriteString(fmt.Sprintf("\n\t%s.TimeSlice = append(%s.TimeSlice, %s)", obstacleareatypeIdent, obstacleareatypeIdent, targetIdent))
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
		for _, passengerservicepropertytype := range __gong__sortStageSetInstances(stage.PassengerServicePropertyTypes, stage.PassengerServicePropertyType_stagedOrder) {
			if stage.IsExternalInstance(passengerservicepropertytype) {
				continue
			}
			passengerservicepropertytypeIdent := passengerservicepropertytype.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(passengerservicepropertytype)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(passengerservicepropertytype)
				stage.RecordKnownExport(expIdent, "PassengerServicePropertyType", passengerservicepropertytype.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &aixmfeatures.PassengerServicePropertyType{Name: %s}", expIdent, __gong__toRawStringLiteral(passengerservicepropertytype.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", passengerservicepropertytypeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.PassengerServicePropertyType{Name: %s}).Stage(stage)", passengerservicepropertytypeIdent, __gong__toRawStringLiteral(passengerservicepropertytype.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", passengerservicepropertytypeIdent, __gong__toRawStringLiteral(passengerservicepropertytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Owns = %t", passengerservicepropertytypeIdent, passengerservicepropertytype.Owns))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", passengerservicepropertytypeIdent, __gong__toRawStringLiteral(passengerservicepropertytype.NilReason)))
			values.WriteString(fmt.Sprintf("\n\t%s.Type_XSD = %s", passengerservicepropertytypeIdent, __gong__toRawStringLiteral(passengerservicepropertytype.Type_XSD)))
			values.WriteString(fmt.Sprintf("\n\t%s.Href = %s", passengerservicepropertytypeIdent, __gong__toRawStringLiteral(passengerservicepropertytype.Href)))
			values.WriteString(fmt.Sprintf("\n\t%s.Role = %s", passengerservicepropertytypeIdent, __gong__toRawStringLiteral(passengerservicepropertytype.Role)))
			values.WriteString(fmt.Sprintf("\n\t%s.Arcrole = %s", passengerservicepropertytypeIdent, __gong__toRawStringLiteral(passengerservicepropertytype.Arcrole)))
			values.WriteString(fmt.Sprintf("\n\t%s.Title = %s", passengerservicepropertytypeIdent, __gong__toRawStringLiteral(passengerservicepropertytype.Title)))
			values.WriteString(fmt.Sprintf("\n\t%s.Show = %s", passengerservicepropertytypeIdent, __gong__toRawStringLiteral(passengerservicepropertytype.Show)))
			values.WriteString(fmt.Sprintf("\n\t%s.Actuate = %s", passengerservicepropertytypeIdent, __gong__toRawStringLiteral(passengerservicepropertytype.Actuate)))
		}
	}
	if stage != nil {
		for _, pointtype := range __gong__sortStageSetInstances(stage.PointTypes, stage.PointType_stagedOrder) {
			if stage.IsExternalInstance(pointtype) {
				continue
			}
			pointtypeIdent := pointtype.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(pointtype)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(pointtype)
				stage.RecordKnownExport(expIdent, "PointType", pointtype.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &aixmfeatures.PointType{Name: %s}", expIdent, __gong__toRawStringLiteral(pointtype.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", pointtypeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.PointType{Name: %s}).Stage(stage)", pointtypeIdent, __gong__toRawStringLiteral(pointtype.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", pointtypeIdent, __gong__toRawStringLiteral(pointtype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", pointtypeIdent, __gong__toRawStringLiteral(pointtype.Id)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", pointtypeIdent, __gong__toRawStringLiteral(pointtype.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.SrsName = %s", pointtypeIdent, __gong__toRawStringLiteral(pointtype.SrsName)))
			if pointtype.Identifier != nil {
				if stage.GmlStage != nil {
					if extRef, isExt := stage.GmlStage.GetExternalExport(pointtype.Identifier); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.GmlStage.GongGetExportIdentifier(pointtype.Identifier)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", pointtypeIdent, targetIdent))
				}
			}
			for _, elem := range pointtype.NameXSD {
				if elem == nil {
					continue
				}
				if stage.GmlStage != nil {
					if extRef, isExt := stage.GmlStage.GetExternalExport(elem); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.GmlStage.GongGetExportIdentifier(elem)
					pointers.WriteString(fmt.Sprintf("\n\t%s.NameXSD = append(%s.NameXSD, %s)", pointtypeIdent, pointtypeIdent, targetIdent))
				}
			}
			if pointtype.Pos != nil {
				if stage.GmlStage != nil {
					if extRef, isExt := stage.GmlStage.GetExternalExport(pointtype.Pos); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.GmlStage.GongGetExportIdentifier(pointtype.Pos)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Pos = %s", pointtypeIdent, targetIdent))
				}
			}
			if pointtype.HorizontalAccuracy != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(pointtype.HorizontalAccuracy); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(pointtype.HorizontalAccuracy)
					pointers.WriteString(fmt.Sprintf("\n\t%s.HorizontalAccuracy = %s", pointtypeIdent, targetIdent))
				}
			}
			for _, elem := range pointtype.Annotation {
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
				pointers.WriteString(fmt.Sprintf("\n\t%s.Annotation = append(%s.Annotation, %s)", pointtypeIdent, pointtypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, runwaydirectionpropertytype := range __gong__sortStageSetInstances(stage.RunwayDirectionPropertyTypes, stage.RunwayDirectionPropertyType_stagedOrder) {
			if stage.IsExternalInstance(runwaydirectionpropertytype) {
				continue
			}
			runwaydirectionpropertytypeIdent := runwaydirectionpropertytype.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(runwaydirectionpropertytype)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(runwaydirectionpropertytype)
				stage.RecordKnownExport(expIdent, "RunwayDirectionPropertyType", runwaydirectionpropertytype.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &aixmfeatures.RunwayDirectionPropertyType{Name: %s}", expIdent, __gong__toRawStringLiteral(runwaydirectionpropertytype.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", runwaydirectionpropertytypeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.RunwayDirectionPropertyType{Name: %s}).Stage(stage)", runwaydirectionpropertytypeIdent, __gong__toRawStringLiteral(runwaydirectionpropertytype.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", runwaydirectionpropertytypeIdent, __gong__toRawStringLiteral(runwaydirectionpropertytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Owns = %t", runwaydirectionpropertytypeIdent, runwaydirectionpropertytype.Owns))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", runwaydirectionpropertytypeIdent, __gong__toRawStringLiteral(runwaydirectionpropertytype.NilReason)))
			values.WriteString(fmt.Sprintf("\n\t%s.Type_XSD = %s", runwaydirectionpropertytypeIdent, __gong__toRawStringLiteral(runwaydirectionpropertytype.Type_XSD)))
			values.WriteString(fmt.Sprintf("\n\t%s.Href = %s", runwaydirectionpropertytypeIdent, __gong__toRawStringLiteral(runwaydirectionpropertytype.Href)))
			values.WriteString(fmt.Sprintf("\n\t%s.Role = %s", runwaydirectionpropertytypeIdent, __gong__toRawStringLiteral(runwaydirectionpropertytype.Role)))
			values.WriteString(fmt.Sprintf("\n\t%s.Arcrole = %s", runwaydirectionpropertytypeIdent, __gong__toRawStringLiteral(runwaydirectionpropertytype.Arcrole)))
			values.WriteString(fmt.Sprintf("\n\t%s.Title = %s", runwaydirectionpropertytypeIdent, __gong__toRawStringLiteral(runwaydirectionpropertytype.Title)))
			values.WriteString(fmt.Sprintf("\n\t%s.Show = %s", runwaydirectionpropertytypeIdent, __gong__toRawStringLiteral(runwaydirectionpropertytype.Show)))
			values.WriteString(fmt.Sprintf("\n\t%s.Actuate = %s", runwaydirectionpropertytypeIdent, __gong__toRawStringLiteral(runwaydirectionpropertytype.Actuate)))
		}
	}
	if stage != nil {
		for _, servicepropertytype := range __gong__sortStageSetInstances(stage.ServicePropertyTypes, stage.ServicePropertyType_stagedOrder) {
			if stage.IsExternalInstance(servicepropertytype) {
				continue
			}
			servicepropertytypeIdent := servicepropertytype.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(servicepropertytype)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(servicepropertytype)
				stage.RecordKnownExport(expIdent, "ServicePropertyType", servicepropertytype.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &aixmfeatures.ServicePropertyType{Name: %s}", expIdent, __gong__toRawStringLiteral(servicepropertytype.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", servicepropertytypeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.ServicePropertyType{Name: %s}).Stage(stage)", servicepropertytypeIdent, __gong__toRawStringLiteral(servicepropertytype.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", servicepropertytypeIdent, __gong__toRawStringLiteral(servicepropertytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Owns = %t", servicepropertytypeIdent, servicepropertytype.Owns))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", servicepropertytypeIdent, __gong__toRawStringLiteral(servicepropertytype.NilReason)))
			values.WriteString(fmt.Sprintf("\n\t%s.Type_XSD = %s", servicepropertytypeIdent, __gong__toRawStringLiteral(servicepropertytype.Type_XSD)))
			values.WriteString(fmt.Sprintf("\n\t%s.Href = %s", servicepropertytypeIdent, __gong__toRawStringLiteral(servicepropertytype.Href)))
			values.WriteString(fmt.Sprintf("\n\t%s.Role = %s", servicepropertytypeIdent, __gong__toRawStringLiteral(servicepropertytype.Role)))
			values.WriteString(fmt.Sprintf("\n\t%s.Arcrole = %s", servicepropertytypeIdent, __gong__toRawStringLiteral(servicepropertytype.Arcrole)))
			values.WriteString(fmt.Sprintf("\n\t%s.Title = %s", servicepropertytypeIdent, __gong__toRawStringLiteral(servicepropertytype.Title)))
			values.WriteString(fmt.Sprintf("\n\t%s.Show = %s", servicepropertytypeIdent, __gong__toRawStringLiteral(servicepropertytype.Show)))
			values.WriteString(fmt.Sprintf("\n\t%s.Actuate = %s", servicepropertytypeIdent, __gong__toRawStringLiteral(servicepropertytype.Actuate)))
		}
	}
	if stage != nil {
		for _, specialnavigationstationpropertytype := range __gong__sortStageSetInstances(stage.SpecialNavigationStationPropertyTypes, stage.SpecialNavigationStationPropertyType_stagedOrder) {
			if stage.IsExternalInstance(specialnavigationstationpropertytype) {
				continue
			}
			specialnavigationstationpropertytypeIdent := specialnavigationstationpropertytype.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(specialnavigationstationpropertytype)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(specialnavigationstationpropertytype)
				stage.RecordKnownExport(expIdent, "SpecialNavigationStationPropertyType", specialnavigationstationpropertytype.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &aixmfeatures.SpecialNavigationStationPropertyType{Name: %s}", expIdent, __gong__toRawStringLiteral(specialnavigationstationpropertytype.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", specialnavigationstationpropertytypeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.SpecialNavigationStationPropertyType{Name: %s}).Stage(stage)", specialnavigationstationpropertytypeIdent, __gong__toRawStringLiteral(specialnavigationstationpropertytype.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", specialnavigationstationpropertytypeIdent, __gong__toRawStringLiteral(specialnavigationstationpropertytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Owns = %t", specialnavigationstationpropertytypeIdent, specialnavigationstationpropertytype.Owns))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", specialnavigationstationpropertytypeIdent, __gong__toRawStringLiteral(specialnavigationstationpropertytype.NilReason)))
			values.WriteString(fmt.Sprintf("\n\t%s.Type_XSD = %s", specialnavigationstationpropertytypeIdent, __gong__toRawStringLiteral(specialnavigationstationpropertytype.Type_XSD)))
			values.WriteString(fmt.Sprintf("\n\t%s.Href = %s", specialnavigationstationpropertytypeIdent, __gong__toRawStringLiteral(specialnavigationstationpropertytype.Href)))
			values.WriteString(fmt.Sprintf("\n\t%s.Role = %s", specialnavigationstationpropertytypeIdent, __gong__toRawStringLiteral(specialnavigationstationpropertytype.Role)))
			values.WriteString(fmt.Sprintf("\n\t%s.Arcrole = %s", specialnavigationstationpropertytypeIdent, __gong__toRawStringLiteral(specialnavigationstationpropertytype.Arcrole)))
			values.WriteString(fmt.Sprintf("\n\t%s.Title = %s", specialnavigationstationpropertytypeIdent, __gong__toRawStringLiteral(specialnavigationstationpropertytype.Title)))
			values.WriteString(fmt.Sprintf("\n\t%s.Show = %s", specialnavigationstationpropertytypeIdent, __gong__toRawStringLiteral(specialnavigationstationpropertytype.Show)))
			values.WriteString(fmt.Sprintf("\n\t%s.Actuate = %s", specialnavigationstationpropertytypeIdent, __gong__toRawStringLiteral(specialnavigationstationpropertytype.Actuate)))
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
	if stage != nil {
		for _, unitpropertytype := range __gong__sortStageSetInstances(stage.UnitPropertyTypes, stage.UnitPropertyType_stagedOrder) {
			if stage.IsExternalInstance(unitpropertytype) {
				continue
			}
			unitpropertytypeIdent := unitpropertytype.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(unitpropertytype)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(unitpropertytype)
				stage.RecordKnownExport(expIdent, "UnitPropertyType", unitpropertytype.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &aixmfeatures.UnitPropertyType{Name: %s}", expIdent, __gong__toRawStringLiteral(unitpropertytype.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", unitpropertytypeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.UnitPropertyType{Name: %s}).Stage(stage)", unitpropertytypeIdent, __gong__toRawStringLiteral(unitpropertytype.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", unitpropertytypeIdent, __gong__toRawStringLiteral(unitpropertytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Owns = %t", unitpropertytypeIdent, unitpropertytype.Owns))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", unitpropertytypeIdent, __gong__toRawStringLiteral(unitpropertytype.NilReason)))
			values.WriteString(fmt.Sprintf("\n\t%s.Type_XSD = %s", unitpropertytypeIdent, __gong__toRawStringLiteral(unitpropertytype.Type_XSD)))
			values.WriteString(fmt.Sprintf("\n\t%s.Href = %s", unitpropertytypeIdent, __gong__toRawStringLiteral(unitpropertytype.Href)))
			values.WriteString(fmt.Sprintf("\n\t%s.Role = %s", unitpropertytypeIdent, __gong__toRawStringLiteral(unitpropertytype.Role)))
			values.WriteString(fmt.Sprintf("\n\t%s.Arcrole = %s", unitpropertytypeIdent, __gong__toRawStringLiteral(unitpropertytype.Arcrole)))
			values.WriteString(fmt.Sprintf("\n\t%s.Title = %s", unitpropertytypeIdent, __gong__toRawStringLiteral(unitpropertytype.Title)))
			values.WriteString(fmt.Sprintf("\n\t%s.Show = %s", unitpropertytypeIdent, __gong__toRawStringLiteral(unitpropertytype.Show)))
			values.WriteString(fmt.Sprintf("\n\t%s.Actuate = %s", unitpropertytypeIdent, __gong__toRawStringLiteral(unitpropertytype.Actuate)))
		}
	}
	if stage != nil {
		for _, verticalstructurelightingstatuspropertytype := range __gong__sortStageSetInstances(stage.VerticalStructureLightingStatusPropertyTypes, stage.VerticalStructureLightingStatusPropertyType_stagedOrder) {
			if stage.IsExternalInstance(verticalstructurelightingstatuspropertytype) {
				continue
			}
			verticalstructurelightingstatuspropertytypeIdent := verticalstructurelightingstatuspropertytype.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(verticalstructurelightingstatuspropertytype)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(verticalstructurelightingstatuspropertytype)
				stage.RecordKnownExport(expIdent, "VerticalStructureLightingStatusPropertyType", verticalstructurelightingstatuspropertytype.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &aixmfeatures.VerticalStructureLightingStatusPropertyType{Name: %s}", expIdent, __gong__toRawStringLiteral(verticalstructurelightingstatuspropertytype.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", verticalstructurelightingstatuspropertytypeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.VerticalStructureLightingStatusPropertyType{Name: %s}).Stage(stage)", verticalstructurelightingstatuspropertytypeIdent, __gong__toRawStringLiteral(verticalstructurelightingstatuspropertytype.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", verticalstructurelightingstatuspropertytypeIdent, __gong__toRawStringLiteral(verticalstructurelightingstatuspropertytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", verticalstructurelightingstatuspropertytypeIdent, __gong__toRawStringLiteral(verticalstructurelightingstatuspropertytype.NilReason)))
			if verticalstructurelightingstatuspropertytype.VerticalStructureLightingStatus != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(verticalstructurelightingstatuspropertytype.VerticalStructureLightingStatus); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(verticalstructurelightingstatuspropertytype.VerticalStructureLightingStatus)
				} else {
					targetIdent = verticalstructurelightingstatuspropertytype.VerticalStructureLightingStatus.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.VerticalStructureLightingStatus = %s", verticalstructurelightingstatuspropertytypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, verticalstructurelightingstatustype := range __gong__sortStageSetInstances(stage.VerticalStructureLightingStatusTypes, stage.VerticalStructureLightingStatusType_stagedOrder) {
			if stage.IsExternalInstance(verticalstructurelightingstatustype) {
				continue
			}
			verticalstructurelightingstatustypeIdent := verticalstructurelightingstatustype.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(verticalstructurelightingstatustype)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(verticalstructurelightingstatustype)
				stage.RecordKnownExport(expIdent, "VerticalStructureLightingStatusType", verticalstructurelightingstatustype.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &aixmfeatures.VerticalStructureLightingStatusType{Name: %s}", expIdent, __gong__toRawStringLiteral(verticalstructurelightingstatustype.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", verticalstructurelightingstatustypeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.VerticalStructureLightingStatusType{Name: %s}).Stage(stage)", verticalstructurelightingstatustypeIdent, __gong__toRawStringLiteral(verticalstructurelightingstatustype.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", verticalstructurelightingstatustypeIdent, __gong__toRawStringLiteral(verticalstructurelightingstatustype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", verticalstructurelightingstatustypeIdent, __gong__toRawStringLiteral(verticalstructurelightingstatustype.Id)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", verticalstructurelightingstatustypeIdent, __gong__toRawStringLiteral(verticalstructurelightingstatustype.Description)))
			if verticalstructurelightingstatustype.Identifier != nil {
				if stage.GmlStage != nil {
					if extRef, isExt := stage.GmlStage.GetExternalExport(verticalstructurelightingstatustype.Identifier); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.GmlStage.GongGetExportIdentifier(verticalstructurelightingstatustype.Identifier)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", verticalstructurelightingstatustypeIdent, targetIdent))
				}
			}
			for _, elem := range verticalstructurelightingstatustype.NameXSD {
				if elem == nil {
					continue
				}
				if stage.GmlStage != nil {
					if extRef, isExt := stage.GmlStage.GetExternalExport(elem); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.GmlStage.GongGetExportIdentifier(elem)
					pointers.WriteString(fmt.Sprintf("\n\t%s.NameXSD = append(%s.NameXSD, %s)", verticalstructurelightingstatustypeIdent, verticalstructurelightingstatustypeIdent, targetIdent))
				}
			}
			for _, elem := range verticalstructurelightingstatustype.TimeInterval {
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
				pointers.WriteString(fmt.Sprintf("\n\t%s.TimeInterval = append(%s.TimeInterval, %s)", verticalstructurelightingstatustypeIdent, verticalstructurelightingstatustypeIdent, targetIdent))
			}
			for _, elem := range verticalstructurelightingstatustype.Annotation {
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
				pointers.WriteString(fmt.Sprintf("\n\t%s.Annotation = append(%s.Annotation, %s)", verticalstructurelightingstatustypeIdent, verticalstructurelightingstatustypeIdent, targetIdent))
			}
			for _, elem := range verticalstructurelightingstatustype.SpecialDateAuthority {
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
				pointers.WriteString(fmt.Sprintf("\n\t%s.SpecialDateAuthority = append(%s.SpecialDateAuthority, %s)", verticalstructurelightingstatustypeIdent, verticalstructurelightingstatustypeIdent, targetIdent))
			}
			if verticalstructurelightingstatustype.Status != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(verticalstructurelightingstatustype.Status); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(verticalstructurelightingstatustype.Status)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Status = %s", verticalstructurelightingstatustypeIdent, targetIdent))
				}
			}
			for _, elem := range verticalstructurelightingstatustype.Extension {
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
				pointers.WriteString(fmt.Sprintf("\n\t%s.Extension = append(%s.Extension, %s)", verticalstructurelightingstatustypeIdent, verticalstructurelightingstatustypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, verticalstructurepartpropertytype := range __gong__sortStageSetInstances(stage.VerticalStructurePartPropertyTypes, stage.VerticalStructurePartPropertyType_stagedOrder) {
			if stage.IsExternalInstance(verticalstructurepartpropertytype) {
				continue
			}
			verticalstructurepartpropertytypeIdent := verticalstructurepartpropertytype.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(verticalstructurepartpropertytype)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(verticalstructurepartpropertytype)
				stage.RecordKnownExport(expIdent, "VerticalStructurePartPropertyType", verticalstructurepartpropertytype.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &aixmfeatures.VerticalStructurePartPropertyType{Name: %s}", expIdent, __gong__toRawStringLiteral(verticalstructurepartpropertytype.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", verticalstructurepartpropertytypeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.VerticalStructurePartPropertyType{Name: %s}).Stage(stage)", verticalstructurepartpropertytypeIdent, __gong__toRawStringLiteral(verticalstructurepartpropertytype.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", verticalstructurepartpropertytypeIdent, __gong__toRawStringLiteral(verticalstructurepartpropertytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", verticalstructurepartpropertytypeIdent, __gong__toRawStringLiteral(verticalstructurepartpropertytype.NilReason)))
			if verticalstructurepartpropertytype.VerticalStructurePart != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(verticalstructurepartpropertytype.VerticalStructurePart); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(verticalstructurepartpropertytype.VerticalStructurePart)
				} else {
					targetIdent = verticalstructurepartpropertytype.VerticalStructurePart.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.VerticalStructurePart = %s", verticalstructurepartpropertytypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, verticalstructureparttype := range __gong__sortStageSetInstances(stage.VerticalStructurePartTypes, stage.VerticalStructurePartType_stagedOrder) {
			if stage.IsExternalInstance(verticalstructureparttype) {
				continue
			}
			verticalstructureparttypeIdent := verticalstructureparttype.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(verticalstructureparttype)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(verticalstructureparttype)
				stage.RecordKnownExport(expIdent, "VerticalStructurePartType", verticalstructureparttype.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &aixmfeatures.VerticalStructurePartType{Name: %s}", expIdent, __gong__toRawStringLiteral(verticalstructureparttype.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", verticalstructureparttypeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.VerticalStructurePartType{Name: %s}).Stage(stage)", verticalstructureparttypeIdent, __gong__toRawStringLiteral(verticalstructureparttype.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", verticalstructureparttypeIdent, __gong__toRawStringLiteral(verticalstructureparttype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", verticalstructureparttypeIdent, __gong__toRawStringLiteral(verticalstructureparttype.Id)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", verticalstructureparttypeIdent, __gong__toRawStringLiteral(verticalstructureparttype.Description)))
			if verticalstructureparttype.Identifier != nil {
				if stage.GmlStage != nil {
					if extRef, isExt := stage.GmlStage.GetExternalExport(verticalstructureparttype.Identifier); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.GmlStage.GongGetExportIdentifier(verticalstructureparttype.Identifier)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", verticalstructureparttypeIdent, targetIdent))
				}
			}
			for _, elem := range verticalstructureparttype.NameXSD {
				if elem == nil {
					continue
				}
				if stage.GmlStage != nil {
					if extRef, isExt := stage.GmlStage.GetExternalExport(elem); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.GmlStage.GongGetExportIdentifier(elem)
					pointers.WriteString(fmt.Sprintf("\n\t%s.NameXSD = append(%s.NameXSD, %s)", verticalstructureparttypeIdent, verticalstructureparttypeIdent, targetIdent))
				}
			}
			for _, elem := range verticalstructureparttype.TimeInterval {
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
				pointers.WriteString(fmt.Sprintf("\n\t%s.TimeInterval = append(%s.TimeInterval, %s)", verticalstructureparttypeIdent, verticalstructureparttypeIdent, targetIdent))
			}
			for _, elem := range verticalstructureparttype.Annotation {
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
				pointers.WriteString(fmt.Sprintf("\n\t%s.Annotation = append(%s.Annotation, %s)", verticalstructureparttypeIdent, verticalstructureparttypeIdent, targetIdent))
			}
			for _, elem := range verticalstructureparttype.SpecialDateAuthority {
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
				pointers.WriteString(fmt.Sprintf("\n\t%s.SpecialDateAuthority = append(%s.SpecialDateAuthority, %s)", verticalstructureparttypeIdent, verticalstructureparttypeIdent, targetIdent))
			}
			if verticalstructureparttype.VerticalExtent != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(verticalstructureparttype.VerticalExtent); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(verticalstructureparttype.VerticalExtent)
					pointers.WriteString(fmt.Sprintf("\n\t%s.VerticalExtent = %s", verticalstructureparttypeIdent, targetIdent))
				}
			}
			if verticalstructureparttype.VerticalExtentAccuracy != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(verticalstructureparttype.VerticalExtentAccuracy); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(verticalstructureparttype.VerticalExtentAccuracy)
					pointers.WriteString(fmt.Sprintf("\n\t%s.VerticalExtentAccuracy = %s", verticalstructureparttypeIdent, targetIdent))
				}
			}
			if verticalstructureparttype.Type_XSD != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(verticalstructureparttype.Type_XSD); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(verticalstructureparttype.Type_XSD)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Type_XSD = %s", verticalstructureparttypeIdent, targetIdent))
				}
			}
			if verticalstructureparttype.ConstructionStatus != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(verticalstructureparttype.ConstructionStatus); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(verticalstructureparttype.ConstructionStatus)
					pointers.WriteString(fmt.Sprintf("\n\t%s.ConstructionStatus = %s", verticalstructureparttypeIdent, targetIdent))
				}
			}
			if verticalstructureparttype.MarkingPattern != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(verticalstructureparttype.MarkingPattern); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(verticalstructureparttype.MarkingPattern)
					pointers.WriteString(fmt.Sprintf("\n\t%s.MarkingPattern = %s", verticalstructureparttypeIdent, targetIdent))
				}
			}
			if verticalstructureparttype.MarkingFirstColour != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(verticalstructureparttype.MarkingFirstColour); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(verticalstructureparttype.MarkingFirstColour)
					pointers.WriteString(fmt.Sprintf("\n\t%s.MarkingFirstColour = %s", verticalstructureparttypeIdent, targetIdent))
				}
			}
			if verticalstructureparttype.MarkingSecondColour != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(verticalstructureparttype.MarkingSecondColour); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(verticalstructureparttype.MarkingSecondColour)
					pointers.WriteString(fmt.Sprintf("\n\t%s.MarkingSecondColour = %s", verticalstructureparttypeIdent, targetIdent))
				}
			}
			if verticalstructureparttype.Mobile != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(verticalstructureparttype.Mobile); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(verticalstructureparttype.Mobile)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Mobile = %s", verticalstructureparttypeIdent, targetIdent))
				}
			}
			if verticalstructureparttype.Frangible != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(verticalstructureparttype.Frangible); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(verticalstructureparttype.Frangible)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Frangible = %s", verticalstructureparttypeIdent, targetIdent))
				}
			}
			if verticalstructureparttype.VisibleMaterial != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(verticalstructureparttype.VisibleMaterial); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(verticalstructureparttype.VisibleMaterial)
					pointers.WriteString(fmt.Sprintf("\n\t%s.VisibleMaterial = %s", verticalstructureparttypeIdent, targetIdent))
				}
			}
			if verticalstructureparttype.Designator != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(verticalstructureparttype.Designator); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(verticalstructureparttype.Designator)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Designator = %s", verticalstructureparttypeIdent, targetIdent))
				}
			}
			if verticalstructureparttype.HorizontalProjection_surfaceExtent != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(verticalstructureparttype.HorizontalProjection_surfaceExtent); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(verticalstructureparttype.HorizontalProjection_surfaceExtent)
				} else {
					targetIdent = verticalstructureparttype.HorizontalProjection_surfaceExtent.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.HorizontalProjection_surfaceExtent = %s", verticalstructureparttypeIdent, targetIdent))
			}
			if verticalstructureparttype.HorizontalProjection_linearExtent != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(verticalstructureparttype.HorizontalProjection_linearExtent); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(verticalstructureparttype.HorizontalProjection_linearExtent)
				} else {
					targetIdent = verticalstructureparttype.HorizontalProjection_linearExtent.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.HorizontalProjection_linearExtent = %s", verticalstructureparttypeIdent, targetIdent))
			}
			if verticalstructureparttype.HorizontalProjection_location != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(verticalstructureparttype.HorizontalProjection_location); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(verticalstructureparttype.HorizontalProjection_location)
				} else {
					targetIdent = verticalstructureparttype.HorizontalProjection_location.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.HorizontalProjection_location = %s", verticalstructureparttypeIdent, targetIdent))
			}
			for _, elem := range verticalstructureparttype.Lighting {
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
				pointers.WriteString(fmt.Sprintf("\n\t%s.Lighting = append(%s.Lighting, %s)", verticalstructureparttypeIdent, verticalstructureparttypeIdent, targetIdent))
			}
			for _, elem := range verticalstructureparttype.Extension {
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
				pointers.WriteString(fmt.Sprintf("\n\t%s.Extension = append(%s.Extension, %s)", verticalstructureparttypeIdent, verticalstructureparttypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, verticalstructurepropertytype := range __gong__sortStageSetInstances(stage.VerticalStructurePropertyTypes, stage.VerticalStructurePropertyType_stagedOrder) {
			if stage.IsExternalInstance(verticalstructurepropertytype) {
				continue
			}
			verticalstructurepropertytypeIdent := verticalstructurepropertytype.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(verticalstructurepropertytype)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(verticalstructurepropertytype)
				stage.RecordKnownExport(expIdent, "VerticalStructurePropertyType", verticalstructurepropertytype.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &aixmfeatures.VerticalStructurePropertyType{Name: %s}", expIdent, __gong__toRawStringLiteral(verticalstructurepropertytype.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", verticalstructurepropertytypeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.VerticalStructurePropertyType{Name: %s}).Stage(stage)", verticalstructurepropertytypeIdent, __gong__toRawStringLiteral(verticalstructurepropertytype.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", verticalstructurepropertytypeIdent, __gong__toRawStringLiteral(verticalstructurepropertytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Owns = %t", verticalstructurepropertytypeIdent, verticalstructurepropertytype.Owns))
			values.WriteString(fmt.Sprintf("\n\t%s.NilReason = %s", verticalstructurepropertytypeIdent, __gong__toRawStringLiteral(verticalstructurepropertytype.NilReason)))
			values.WriteString(fmt.Sprintf("\n\t%s.Type_XSD = %s", verticalstructurepropertytypeIdent, __gong__toRawStringLiteral(verticalstructurepropertytype.Type_XSD)))
			values.WriteString(fmt.Sprintf("\n\t%s.Href = %s", verticalstructurepropertytypeIdent, __gong__toRawStringLiteral(verticalstructurepropertytype.Href)))
			values.WriteString(fmt.Sprintf("\n\t%s.Role = %s", verticalstructurepropertytypeIdent, __gong__toRawStringLiteral(verticalstructurepropertytype.Role)))
			values.WriteString(fmt.Sprintf("\n\t%s.Arcrole = %s", verticalstructurepropertytypeIdent, __gong__toRawStringLiteral(verticalstructurepropertytype.Arcrole)))
			values.WriteString(fmt.Sprintf("\n\t%s.Title = %s", verticalstructurepropertytypeIdent, __gong__toRawStringLiteral(verticalstructurepropertytype.Title)))
			values.WriteString(fmt.Sprintf("\n\t%s.Show = %s", verticalstructurepropertytypeIdent, __gong__toRawStringLiteral(verticalstructurepropertytype.Show)))
			values.WriteString(fmt.Sprintf("\n\t%s.Actuate = %s", verticalstructurepropertytypeIdent, __gong__toRawStringLiteral(verticalstructurepropertytype.Actuate)))
		}
	}
	if stage != nil {
		for _, verticalstructuretimeslicepropertytype := range __gong__sortStageSetInstances(stage.VerticalStructureTimeSlicePropertyTypes, stage.VerticalStructureTimeSlicePropertyType_stagedOrder) {
			if stage.IsExternalInstance(verticalstructuretimeslicepropertytype) {
				continue
			}
			verticalstructuretimeslicepropertytypeIdent := verticalstructuretimeslicepropertytype.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(verticalstructuretimeslicepropertytype)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(verticalstructuretimeslicepropertytype)
				stage.RecordKnownExport(expIdent, "VerticalStructureTimeSlicePropertyType", verticalstructuretimeslicepropertytype.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &aixmfeatures.VerticalStructureTimeSlicePropertyType{Name: %s}", expIdent, __gong__toRawStringLiteral(verticalstructuretimeslicepropertytype.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", verticalstructuretimeslicepropertytypeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.VerticalStructureTimeSlicePropertyType{Name: %s}).Stage(stage)", verticalstructuretimeslicepropertytypeIdent, __gong__toRawStringLiteral(verticalstructuretimeslicepropertytype.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", verticalstructuretimeslicepropertytypeIdent, __gong__toRawStringLiteral(verticalstructuretimeslicepropertytype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Owns = %t", verticalstructuretimeslicepropertytypeIdent, verticalstructuretimeslicepropertytype.Owns))
			if verticalstructuretimeslicepropertytype.VerticalStructureTimeSlice != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(verticalstructuretimeslicepropertytype.VerticalStructureTimeSlice); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(verticalstructuretimeslicepropertytype.VerticalStructureTimeSlice)
				} else {
					targetIdent = verticalstructuretimeslicepropertytype.VerticalStructureTimeSlice.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.VerticalStructureTimeSlice = %s", verticalstructuretimeslicepropertytypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, verticalstructuretimeslicetype := range __gong__sortStageSetInstances(stage.VerticalStructureTimeSliceTypes, stage.VerticalStructureTimeSliceType_stagedOrder) {
			if stage.IsExternalInstance(verticalstructuretimeslicetype) {
				continue
			}
			verticalstructuretimeslicetypeIdent := verticalstructuretimeslicetype.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(verticalstructuretimeslicetype)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(verticalstructuretimeslicetype)
				stage.RecordKnownExport(expIdent, "VerticalStructureTimeSliceType", verticalstructuretimeslicetype.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &aixmfeatures.VerticalStructureTimeSliceType{Name: %s}", expIdent, __gong__toRawStringLiteral(verticalstructuretimeslicetype.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", verticalstructuretimeslicetypeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.VerticalStructureTimeSliceType{Name: %s}).Stage(stage)", verticalstructuretimeslicetypeIdent, __gong__toRawStringLiteral(verticalstructuretimeslicetype.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", verticalstructuretimeslicetypeIdent, __gong__toRawStringLiteral(verticalstructuretimeslicetype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", verticalstructuretimeslicetypeIdent, __gong__toRawStringLiteral(verticalstructuretimeslicetype.Id)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", verticalstructuretimeslicetypeIdent, __gong__toRawStringLiteral(verticalstructuretimeslicetype.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.Interpretation = %s", verticalstructuretimeslicetypeIdent, __gong__toRawStringLiteral(verticalstructuretimeslicetype.Interpretation)))
			values.WriteString(fmt.Sprintf("\n\t%s.SequenceNumber = %d", verticalstructuretimeslicetypeIdent, verticalstructuretimeslicetype.SequenceNumber))
			values.WriteString(fmt.Sprintf("\n\t%s.CorrectionNumber = %d", verticalstructuretimeslicetypeIdent, verticalstructuretimeslicetype.CorrectionNumber))
			if verticalstructuretimeslicetype.Identifier != nil {
				if stage.GmlStage != nil {
					if extRef, isExt := stage.GmlStage.GetExternalExport(verticalstructuretimeslicetype.Identifier); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.GmlStage.GongGetExportIdentifier(verticalstructuretimeslicetype.Identifier)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", verticalstructuretimeslicetypeIdent, targetIdent))
				}
			}
			for _, elem := range verticalstructuretimeslicetype.NameXSD {
				if elem == nil {
					continue
				}
				if stage.GmlStage != nil {
					if extRef, isExt := stage.GmlStage.GetExternalExport(elem); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.GmlStage.GongGetExportIdentifier(elem)
					pointers.WriteString(fmt.Sprintf("\n\t%s.NameXSD = append(%s.NameXSD, %s)", verticalstructuretimeslicetypeIdent, verticalstructuretimeslicetypeIdent, targetIdent))
				}
			}
			if verticalstructuretimeslicetype.ValidTime != nil {
				if stage.GmlStage != nil {
					if extRef, isExt := stage.GmlStage.GetExternalExport(verticalstructuretimeslicetype.ValidTime); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.GmlStage.GongGetExportIdentifier(verticalstructuretimeslicetype.ValidTime)
					pointers.WriteString(fmt.Sprintf("\n\t%s.ValidTime = %s", verticalstructuretimeslicetypeIdent, targetIdent))
				}
			}
			if verticalstructuretimeslicetype.TimeSliceMetadata != nil {
				if stage.AixmabstractgmlobjecttypesStage != nil {
					if extRef, isExt := stage.AixmabstractgmlobjecttypesStage.GetExternalExport(verticalstructuretimeslicetype.TimeSliceMetadata); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmabstractgmlobjecttypesStage.GongGetExportIdentifier(verticalstructuretimeslicetype.TimeSliceMetadata)
					pointers.WriteString(fmt.Sprintf("\n\t%s.TimeSliceMetadata = %s", verticalstructuretimeslicetypeIdent, targetIdent))
				}
			}
			if verticalstructuretimeslicetype.FeatureLifetime != nil {
				if stage.GmlStage != nil {
					if extRef, isExt := stage.GmlStage.GetExternalExport(verticalstructuretimeslicetype.FeatureLifetime); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.GmlStage.GongGetExportIdentifier(verticalstructuretimeslicetype.FeatureLifetime)
					pointers.WriteString(fmt.Sprintf("\n\t%s.FeatureLifetime = %s", verticalstructuretimeslicetypeIdent, targetIdent))
				}
			}
			if verticalstructuretimeslicetype.Type_XSD != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(verticalstructuretimeslicetype.Type_XSD); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(verticalstructuretimeslicetype.Type_XSD)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Type_XSD = %s", verticalstructuretimeslicetypeIdent, targetIdent))
				}
			}
			if verticalstructuretimeslicetype.Lighted != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(verticalstructuretimeslicetype.Lighted); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(verticalstructuretimeslicetype.Lighted)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Lighted = %s", verticalstructuretimeslicetypeIdent, targetIdent))
				}
			}
			if verticalstructuretimeslicetype.MarkingICAOStandard != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(verticalstructuretimeslicetype.MarkingICAOStandard); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(verticalstructuretimeslicetype.MarkingICAOStandard)
					pointers.WriteString(fmt.Sprintf("\n\t%s.MarkingICAOStandard = %s", verticalstructuretimeslicetypeIdent, targetIdent))
				}
			}
			if verticalstructuretimeslicetype.Group != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(verticalstructuretimeslicetype.Group); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(verticalstructuretimeslicetype.Group)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Group = %s", verticalstructuretimeslicetypeIdent, targetIdent))
				}
			}
			if verticalstructuretimeslicetype.Length != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(verticalstructuretimeslicetype.Length); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(verticalstructuretimeslicetype.Length)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Length = %s", verticalstructuretimeslicetypeIdent, targetIdent))
				}
			}
			if verticalstructuretimeslicetype.Width != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(verticalstructuretimeslicetype.Width); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(verticalstructuretimeslicetype.Width)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Width = %s", verticalstructuretimeslicetypeIdent, targetIdent))
				}
			}
			if verticalstructuretimeslicetype.Radius != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(verticalstructuretimeslicetype.Radius); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(verticalstructuretimeslicetype.Radius)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Radius = %s", verticalstructuretimeslicetypeIdent, targetIdent))
				}
			}
			if verticalstructuretimeslicetype.LightingICAOStandard != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(verticalstructuretimeslicetype.LightingICAOStandard); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(verticalstructuretimeslicetype.LightingICAOStandard)
					pointers.WriteString(fmt.Sprintf("\n\t%s.LightingICAOStandard = %s", verticalstructuretimeslicetypeIdent, targetIdent))
				}
			}
			if verticalstructuretimeslicetype.SynchronisedLighting != nil {
				if stage.AixmdatatypesStage != nil {
					if extRef, isExt := stage.AixmdatatypesStage.GetExternalExport(verticalstructuretimeslicetype.SynchronisedLighting); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmdatatypesStage.GongGetExportIdentifier(verticalstructuretimeslicetype.SynchronisedLighting)
					pointers.WriteString(fmt.Sprintf("\n\t%s.SynchronisedLighting = %s", verticalstructuretimeslicetypeIdent, targetIdent))
				}
			}
			if verticalstructuretimeslicetype.Marker != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(verticalstructuretimeslicetype.Marker); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(verticalstructuretimeslicetype.Marker)
				} else {
					targetIdent = verticalstructuretimeslicetype.Marker.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Marker = %s", verticalstructuretimeslicetypeIdent, targetIdent))
			}
			for _, elem := range verticalstructuretimeslicetype.Part {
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
				pointers.WriteString(fmt.Sprintf("\n\t%s.Part = append(%s.Part, %s)", verticalstructuretimeslicetypeIdent, verticalstructuretimeslicetypeIdent, targetIdent))
			}
			for _, elem := range verticalstructuretimeslicetype.HostedPassengerService {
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
				pointers.WriteString(fmt.Sprintf("\n\t%s.HostedPassengerService = append(%s.HostedPassengerService, %s)", verticalstructuretimeslicetypeIdent, verticalstructuretimeslicetypeIdent, targetIdent))
			}
			for _, elem := range verticalstructuretimeslicetype.SupportedGroundLight {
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
				pointers.WriteString(fmt.Sprintf("\n\t%s.SupportedGroundLight = append(%s.SupportedGroundLight, %s)", verticalstructuretimeslicetypeIdent, verticalstructuretimeslicetypeIdent, targetIdent))
			}
			for _, elem := range verticalstructuretimeslicetype.HostedNavaidEquipment {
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
				pointers.WriteString(fmt.Sprintf("\n\t%s.HostedNavaidEquipment = append(%s.HostedNavaidEquipment, %s)", verticalstructuretimeslicetypeIdent, verticalstructuretimeslicetypeIdent, targetIdent))
			}
			for _, elem := range verticalstructuretimeslicetype.HostedSpecialNavStation {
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
				pointers.WriteString(fmt.Sprintf("\n\t%s.HostedSpecialNavStation = append(%s.HostedSpecialNavStation, %s)", verticalstructuretimeslicetypeIdent, verticalstructuretimeslicetypeIdent, targetIdent))
			}
			for _, elem := range verticalstructuretimeslicetype.HostedUnit {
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
				pointers.WriteString(fmt.Sprintf("\n\t%s.HostedUnit = append(%s.HostedUnit, %s)", verticalstructuretimeslicetypeIdent, verticalstructuretimeslicetypeIdent, targetIdent))
			}
			for _, elem := range verticalstructuretimeslicetype.HostedOrganisation {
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
				pointers.WriteString(fmt.Sprintf("\n\t%s.HostedOrganisation = append(%s.HostedOrganisation, %s)", verticalstructuretimeslicetypeIdent, verticalstructuretimeslicetypeIdent, targetIdent))
			}
			for _, elem := range verticalstructuretimeslicetype.SupportedService {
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
				pointers.WriteString(fmt.Sprintf("\n\t%s.SupportedService = append(%s.SupportedService, %s)", verticalstructuretimeslicetypeIdent, verticalstructuretimeslicetypeIdent, targetIdent))
			}
			for _, elem := range verticalstructuretimeslicetype.Annotation {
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
				pointers.WriteString(fmt.Sprintf("\n\t%s.Annotation = append(%s.Annotation, %s)", verticalstructuretimeslicetypeIdent, verticalstructuretimeslicetypeIdent, targetIdent))
			}
			for _, elem := range verticalstructuretimeslicetype.LightingAvailability {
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
				pointers.WriteString(fmt.Sprintf("\n\t%s.LightingAvailability = append(%s.LightingAvailability, %s)", verticalstructuretimeslicetypeIdent, verticalstructuretimeslicetypeIdent, targetIdent))
			}
			for _, elem := range verticalstructuretimeslicetype.Extension {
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
				pointers.WriteString(fmt.Sprintf("\n\t%s.Extension = append(%s.Extension, %s)", verticalstructuretimeslicetypeIdent, verticalstructuretimeslicetypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, verticalstructuretype := range __gong__sortStageSetInstances(stage.VerticalStructureTypes, stage.VerticalStructureType_stagedOrder) {
			if stage.IsExternalInstance(verticalstructuretype) {
				continue
			}
			verticalstructuretypeIdent := verticalstructuretype.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(verticalstructuretype)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(verticalstructuretype)
				stage.RecordKnownExport(expIdent, "VerticalStructureType", verticalstructuretype.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &aixmfeatures.VerticalStructureType{Name: %s}", expIdent, __gong__toRawStringLiteral(verticalstructuretype.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", verticalstructuretypeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&aixmfeatures.VerticalStructureType{Name: %s}).Stage(stage)", verticalstructuretypeIdent, __gong__toRawStringLiteral(verticalstructuretype.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", verticalstructuretypeIdent, __gong__toRawStringLiteral(verticalstructuretype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", verticalstructuretypeIdent, __gong__toRawStringLiteral(verticalstructuretype.Id)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", verticalstructuretypeIdent, __gong__toRawStringLiteral(verticalstructuretype.Description)))
			if verticalstructuretype.Identifier != nil {
				if stage.GmlStage != nil {
					if extRef, isExt := stage.GmlStage.GetExternalExport(verticalstructuretype.Identifier); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.GmlStage.GongGetExportIdentifier(verticalstructuretype.Identifier)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", verticalstructuretypeIdent, targetIdent))
				}
			}
			for _, elem := range verticalstructuretype.NameXSD {
				if elem == nil {
					continue
				}
				if stage.GmlStage != nil {
					if extRef, isExt := stage.GmlStage.GetExternalExport(elem); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.GmlStage.GongGetExportIdentifier(elem)
					pointers.WriteString(fmt.Sprintf("\n\t%s.NameXSD = append(%s.NameXSD, %s)", verticalstructuretypeIdent, verticalstructuretypeIdent, targetIdent))
				}
			}
			if verticalstructuretype.BoundedBy != nil {
				if stage.GmlStage != nil {
					if extRef, isExt := stage.GmlStage.GetExternalExport(verticalstructuretype.BoundedBy); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.GmlStage.GongGetExportIdentifier(verticalstructuretype.BoundedBy)
					pointers.WriteString(fmt.Sprintf("\n\t%s.BoundedBy = %s", verticalstructuretypeIdent, targetIdent))
				}
			}
			if verticalstructuretype.FeatureMetadata != nil {
				if stage.AixmabstractgmlobjecttypesStage != nil {
					if extRef, isExt := stage.AixmabstractgmlobjecttypesStage.GetExternalExport(verticalstructuretype.FeatureMetadata); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.AixmabstractgmlobjecttypesStage.GongGetExportIdentifier(verticalstructuretype.FeatureMetadata)
					pointers.WriteString(fmt.Sprintf("\n\t%s.FeatureMetadata = %s", verticalstructuretypeIdent, targetIdent))
				}
			}
			for _, elem := range verticalstructuretype.TimeSlice {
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
				pointers.WriteString(fmt.Sprintf("\n\t%s.TimeSlice = append(%s.TimeSlice, %s)", verticalstructuretypeIdent, verticalstructuretypeIdent, targetIdent))
			}
		}
	}
	validLocalStructs := map[string]bool{"A_extension": true, "A_extension_1": true, "A_extension_10": true, "A_extension_11": true, "A_extension_12": true, "A_extension_2": true, "A_extension_3": true, "A_extension_4": true, "A_extension_5": true, "A_extension_6": true, "A_extension_7": true, "A_extension_8": true, "A_extension_9": true, "AbstractPropertiesWithScheduleType": true, "AeronauticalGroundLightTimeSlicePropertyType": true, "AeronauticalGroundLightTimeSliceType": true, "AeronauticalGroundLightType": true, "AirportHeliportPropertyType": true, "CurveType": true, "ElevatedCurvePropertyType": true, "ElevatedCurveType": true, "ElevatedPointPropertyType": true, "ElevatedPointType": true, "ElevatedSurfacePropertyType": true, "ElevatedSurfaceType": true, "GroundLightSystemPropertyType": true, "LightElementPropertyType": true, "LightElementStatusPropertyType": true, "LightElementStatusType": true, "LightElementType": true, "LinguisticNotePropertyType": true, "LinguisticNoteType": true, "MarkerBeaconPropertyType": true, "NavaidEquipmentPropertyType": true, "NotePropertyType": true, "NoteType": true, "ObstacleAreaTimeSlicePropertyType": true, "ObstacleAreaTimeSliceType": true, "ObstacleAreaType": true, "OrganisationAuthorityPropertyType": true, "PassengerServicePropertyType": true, "PointType": true, "RunwayDirectionPropertyType": true, "ServicePropertyType": true, "SpecialNavigationStationPropertyType": true, "SurfacePropertyType": true, "SurfaceType": true, "TimesheetPropertyType": true, "TimesheetType": true, "UnitPropertyType": true, "VerticalStructureLightingStatusPropertyType": true, "VerticalStructureLightingStatusType": true, "VerticalStructurePartPropertyType": true, "VerticalStructurePartType": true, "VerticalStructurePropertyType": true, "VerticalStructureTimeSlicePropertyType": true, "VerticalStructureTimeSliceType": true, "VerticalStructureType": true}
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

	"github.com/fullstack-lang/gong/app/xsd/tests/aixm/obstacle/go/models/aixmfeatures"
	"github.com/fullstack-lang/gong/app/xsd/tests/aixm/obstacle/go/models/aixmdatatypes"
	"github.com/fullstack-lang/gong/app/xsd/tests/aixm/obstacle/go/models/aixmabstractgmlobjecttypes"
	"github.com/fullstack-lang/gong/app/xsd/tests/aixm/obstacle/go/models/gml"
	"github.com/fullstack-lang/gong/app/xsd/tests/aixm/obstacle/go/models/xlink"%s%s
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

func (aeronauticalgroundlighttimeslicepropertytype *AeronauticalGroundLightTimeSlicePropertyType) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := aeronauticalgroundlighttimeslicepropertytype.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", aeronauticalgroundlighttimeslicepropertytype.Name)
	case "Owns":
		res = __gong__marshallBool(ident, "Owns", aeronauticalgroundlighttimeslicepropertytype.Owns)

	case "AeronauticalGroundLightTimeSlice":
		if aeronauticalgroundlighttimeslicepropertytype.AeronauticalGroundLightTimeSlice != nil {
			res = __gong__marshallPointer(ident, "AeronauticalGroundLightTimeSlice", aeronauticalgroundlighttimeslicepropertytype.AeronauticalGroundLightTimeSlice.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "AeronauticalGroundLightTimeSlice", "nil")
		}
	default:
		log.Panicf("Unknown field %s for Gongstruct AeronauticalGroundLightTimeSlicePropertyType", fieldName)
	}
	return
}

func (aeronauticalgroundlighttimeslicetype *AeronauticalGroundLightTimeSliceType) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := aeronauticalgroundlighttimeslicetype.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", aeronauticalgroundlighttimeslicetype.Name)
	case "Id":
		res = __gong__marshallString(ident, "Id", aeronauticalgroundlighttimeslicetype.Id)
	case "Description":
		res = __gong__marshallString(ident, "Description", aeronauticalgroundlighttimeslicetype.Description)
	case "Interpretation":
		res = __gong__marshallString(ident, "Interpretation", aeronauticalgroundlighttimeslicetype.Interpretation)
	case "SequenceNumber":
		res = __gong__marshallInt(ident, "SequenceNumber", aeronauticalgroundlighttimeslicetype.SequenceNumber)
	case "CorrectionNumber":
		res = __gong__marshallInt(ident, "CorrectionNumber", aeronauticalgroundlighttimeslicetype.CorrectionNumber)

	case "StructureBeacon":
		if aeronauticalgroundlighttimeslicetype.StructureBeacon != nil {
			res = __gong__marshallPointer(ident, "StructureBeacon", aeronauticalgroundlighttimeslicetype.StructureBeacon.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "StructureBeacon", "nil")
		}
	case "AerodromeBeacon":
		if aeronauticalgroundlighttimeslicetype.AerodromeBeacon != nil {
			res = __gong__marshallPointer(ident, "AerodromeBeacon", aeronauticalgroundlighttimeslicetype.AerodromeBeacon.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "AerodromeBeacon", "nil")
		}
	case "Location":
		if aeronauticalgroundlighttimeslicetype.Location != nil {
			res = __gong__marshallPointer(ident, "Location", aeronauticalgroundlighttimeslicetype.Location.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "Location", "nil")
		}
	case "Annotation":
		var sb strings.Builder
		for _, _notepropertytype := range aeronauticalgroundlighttimeslicetype.Annotation {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Annotation", _notepropertytype.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "Extension":
		var sb strings.Builder
		for _, _a_extension_3 := range aeronauticalgroundlighttimeslicetype.Extension {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Extension", _a_extension_3.GongGetIdentifier(stage)))
		}
		res = sb.String()
	default:
		log.Panicf("Unknown field %s for Gongstruct AeronauticalGroundLightTimeSliceType", fieldName)
	}
	return
}

func (aeronauticalgroundlighttype *AeronauticalGroundLightType) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := aeronauticalgroundlighttype.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", aeronauticalgroundlighttype.Name)
	case "Id":
		res = __gong__marshallString(ident, "Id", aeronauticalgroundlighttype.Id)
	case "Description":
		res = __gong__marshallString(ident, "Description", aeronauticalgroundlighttype.Description)

	case "TimeSlice":
		var sb strings.Builder
		for _, _aeronauticalgroundlighttimeslicepropertytype := range aeronauticalgroundlighttype.TimeSlice {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "TimeSlice", _aeronauticalgroundlighttimeslicepropertytype.GongGetIdentifier(stage)))
		}
		res = sb.String()
	default:
		log.Panicf("Unknown field %s for Gongstruct AeronauticalGroundLightType", fieldName)
	}
	return
}

func (airportheliportpropertytype *AirportHeliportPropertyType) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := airportheliportpropertytype.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", airportheliportpropertytype.Name)
	case "Owns":
		res = __gong__marshallBool(ident, "Owns", airportheliportpropertytype.Owns)
	case "NilReason":
		res = __gong__marshallString(ident, "NilReason", airportheliportpropertytype.NilReason)
	case "Type_XSD":
		res = __gong__marshallString(ident, "Type_XSD", airportheliportpropertytype.Type_XSD)
	case "Href":
		res = __gong__marshallString(ident, "Href", airportheliportpropertytype.Href)
	case "Role":
		res = __gong__marshallString(ident, "Role", airportheliportpropertytype.Role)
	case "Arcrole":
		res = __gong__marshallString(ident, "Arcrole", airportheliportpropertytype.Arcrole)
	case "Title":
		res = __gong__marshallString(ident, "Title", airportheliportpropertytype.Title)
	case "Show":
		res = __gong__marshallString(ident, "Show", airportheliportpropertytype.Show)
	case "Actuate":
		res = __gong__marshallString(ident, "Actuate", airportheliportpropertytype.Actuate)

	default:
		log.Panicf("Unknown field %s for Gongstruct AirportHeliportPropertyType", fieldName)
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

func (elevatedcurvepropertytype *ElevatedCurvePropertyType) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := elevatedcurvepropertytype.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", elevatedcurvepropertytype.Name)
	case "NilReason":
		res = __gong__marshallString(ident, "NilReason", elevatedcurvepropertytype.NilReason)

	case "ElevatedCurve":
		if elevatedcurvepropertytype.ElevatedCurve != nil {
			res = __gong__marshallPointer(ident, "ElevatedCurve", elevatedcurvepropertytype.ElevatedCurve.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "ElevatedCurve", "nil")
		}
	default:
		log.Panicf("Unknown field %s for Gongstruct ElevatedCurvePropertyType", fieldName)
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
		for _, _a_extension := range elevatedcurvetype.Extension {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Extension", _a_extension.GongGetIdentifier(stage)))
		}
		res = sb.String()
	default:
		log.Panicf("Unknown field %s for Gongstruct ElevatedCurveType", fieldName)
	}
	return
}

func (elevatedpointpropertytype *ElevatedPointPropertyType) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := elevatedpointpropertytype.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", elevatedpointpropertytype.Name)
	case "NilReason":
		res = __gong__marshallString(ident, "NilReason", elevatedpointpropertytype.NilReason)

	case "ElevatedPoint":
		if elevatedpointpropertytype.ElevatedPoint != nil {
			res = __gong__marshallPointer(ident, "ElevatedPoint", elevatedpointpropertytype.ElevatedPoint.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "ElevatedPoint", "nil")
		}
	default:
		log.Panicf("Unknown field %s for Gongstruct ElevatedPointPropertyType", fieldName)
	}
	return
}

func (elevatedpointtype *ElevatedPointType) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := elevatedpointtype.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", elevatedpointtype.Name)
	case "Id":
		res = __gong__marshallString(ident, "Id", elevatedpointtype.Id)
	case "Description":
		res = __gong__marshallString(ident, "Description", elevatedpointtype.Description)
	case "SrsName":
		res = __gong__marshallString(ident, "SrsName", elevatedpointtype.SrsName)

	case "Annotation":
		var sb strings.Builder
		for _, _notepropertytype := range elevatedpointtype.Annotation {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Annotation", _notepropertytype.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "Extension":
		var sb strings.Builder
		for _, _a_extension_1 := range elevatedpointtype.Extension {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Extension", _a_extension_1.GongGetIdentifier(stage)))
		}
		res = sb.String()
	default:
		log.Panicf("Unknown field %s for Gongstruct ElevatedPointType", fieldName)
	}
	return
}

func (elevatedsurfacepropertytype *ElevatedSurfacePropertyType) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := elevatedsurfacepropertytype.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", elevatedsurfacepropertytype.Name)
	case "NilReason":
		res = __gong__marshallString(ident, "NilReason", elevatedsurfacepropertytype.NilReason)

	case "ElevatedSurface":
		if elevatedsurfacepropertytype.ElevatedSurface != nil {
			res = __gong__marshallPointer(ident, "ElevatedSurface", elevatedsurfacepropertytype.ElevatedSurface.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "ElevatedSurface", "nil")
		}
	default:
		log.Panicf("Unknown field %s for Gongstruct ElevatedSurfacePropertyType", fieldName)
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
		for _, _a_extension_2 := range elevatedsurfacetype.Extension {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Extension", _a_extension_2.GongGetIdentifier(stage)))
		}
		res = sb.String()
	default:
		log.Panicf("Unknown field %s for Gongstruct ElevatedSurfaceType", fieldName)
	}
	return
}

func (groundlightsystempropertytype *GroundLightSystemPropertyType) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := groundlightsystempropertytype.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", groundlightsystempropertytype.Name)
	case "Owns":
		res = __gong__marshallBool(ident, "Owns", groundlightsystempropertytype.Owns)
	case "NilReason":
		res = __gong__marshallString(ident, "NilReason", groundlightsystempropertytype.NilReason)
	case "Type_XSD":
		res = __gong__marshallString(ident, "Type_XSD", groundlightsystempropertytype.Type_XSD)
	case "Href":
		res = __gong__marshallString(ident, "Href", groundlightsystempropertytype.Href)
	case "Role":
		res = __gong__marshallString(ident, "Role", groundlightsystempropertytype.Role)
	case "Arcrole":
		res = __gong__marshallString(ident, "Arcrole", groundlightsystempropertytype.Arcrole)
	case "Title":
		res = __gong__marshallString(ident, "Title", groundlightsystempropertytype.Title)
	case "Show":
		res = __gong__marshallString(ident, "Show", groundlightsystempropertytype.Show)
	case "Actuate":
		res = __gong__marshallString(ident, "Actuate", groundlightsystempropertytype.Actuate)

	default:
		log.Panicf("Unknown field %s for Gongstruct GroundLightSystemPropertyType", fieldName)
	}
	return
}

func (lightelementpropertytype *LightElementPropertyType) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := lightelementpropertytype.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", lightelementpropertytype.Name)
	case "NilReason":
		res = __gong__marshallString(ident, "NilReason", lightelementpropertytype.NilReason)

	case "LightElement":
		if lightelementpropertytype.LightElement != nil {
			res = __gong__marshallPointer(ident, "LightElement", lightelementpropertytype.LightElement.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "LightElement", "nil")
		}
	default:
		log.Panicf("Unknown field %s for Gongstruct LightElementPropertyType", fieldName)
	}
	return
}

func (lightelementstatuspropertytype *LightElementStatusPropertyType) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := lightelementstatuspropertytype.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", lightelementstatuspropertytype.Name)
	case "NilReason":
		res = __gong__marshallString(ident, "NilReason", lightelementstatuspropertytype.NilReason)

	case "LightElementStatus":
		if lightelementstatuspropertytype.LightElementStatus != nil {
			res = __gong__marshallPointer(ident, "LightElementStatus", lightelementstatuspropertytype.LightElementStatus.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "LightElementStatus", "nil")
		}
	default:
		log.Panicf("Unknown field %s for Gongstruct LightElementStatusPropertyType", fieldName)
	}
	return
}

func (lightelementstatustype *LightElementStatusType) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := lightelementstatustype.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", lightelementstatustype.Name)
	case "Id":
		res = __gong__marshallString(ident, "Id", lightelementstatustype.Id)
	case "Description":
		res = __gong__marshallString(ident, "Description", lightelementstatustype.Description)

	case "TimeInterval":
		var sb strings.Builder
		for _, _timesheetpropertytype := range lightelementstatustype.TimeInterval {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "TimeInterval", _timesheetpropertytype.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "Annotation":
		var sb strings.Builder
		for _, _notepropertytype := range lightelementstatustype.Annotation {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Annotation", _notepropertytype.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "SpecialDateAuthority":
		var sb strings.Builder
		for _, _organisationauthoritypropertytype := range lightelementstatustype.SpecialDateAuthority {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "SpecialDateAuthority", _organisationauthoritypropertytype.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "Extension":
		var sb strings.Builder
		for _, _a_extension_11 := range lightelementstatustype.Extension {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Extension", _a_extension_11.GongGetIdentifier(stage)))
		}
		res = sb.String()
	default:
		log.Panicf("Unknown field %s for Gongstruct LightElementStatusType", fieldName)
	}
	return
}

func (lightelementtype *LightElementType) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := lightelementtype.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", lightelementtype.Name)
	case "Id":
		res = __gong__marshallString(ident, "Id", lightelementtype.Id)
	case "Description":
		res = __gong__marshallString(ident, "Description", lightelementtype.Description)

	case "Location":
		if lightelementtype.Location != nil {
			res = __gong__marshallPointer(ident, "Location", lightelementtype.Location.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "Location", "nil")
		}
	case "Annotation":
		var sb strings.Builder
		for _, _notepropertytype := range lightelementtype.Annotation {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Annotation", _notepropertytype.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "Availability":
		var sb strings.Builder
		for _, _lightelementstatuspropertytype := range lightelementtype.Availability {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Availability", _lightelementstatuspropertytype.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "Extension":
		var sb strings.Builder
		for _, _a_extension_10 := range lightelementtype.Extension {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Extension", _a_extension_10.GongGetIdentifier(stage)))
		}
		res = sb.String()
	default:
		log.Panicf("Unknown field %s for Gongstruct LightElementType", fieldName)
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
		for _, _a_extension_4 := range linguisticnotetype.Extension {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Extension", _a_extension_4.GongGetIdentifier(stage)))
		}
		res = sb.String()
	default:
		log.Panicf("Unknown field %s for Gongstruct LinguisticNoteType", fieldName)
	}
	return
}

func (markerbeaconpropertytype *MarkerBeaconPropertyType) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := markerbeaconpropertytype.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", markerbeaconpropertytype.Name)
	case "Owns":
		res = __gong__marshallBool(ident, "Owns", markerbeaconpropertytype.Owns)
	case "NilReason":
		res = __gong__marshallString(ident, "NilReason", markerbeaconpropertytype.NilReason)
	case "Type_XSD":
		res = __gong__marshallString(ident, "Type_XSD", markerbeaconpropertytype.Type_XSD)
	case "Href":
		res = __gong__marshallString(ident, "Href", markerbeaconpropertytype.Href)
	case "Role":
		res = __gong__marshallString(ident, "Role", markerbeaconpropertytype.Role)
	case "Arcrole":
		res = __gong__marshallString(ident, "Arcrole", markerbeaconpropertytype.Arcrole)
	case "Title":
		res = __gong__marshallString(ident, "Title", markerbeaconpropertytype.Title)
	case "Show":
		res = __gong__marshallString(ident, "Show", markerbeaconpropertytype.Show)
	case "Actuate":
		res = __gong__marshallString(ident, "Actuate", markerbeaconpropertytype.Actuate)

	default:
		log.Panicf("Unknown field %s for Gongstruct MarkerBeaconPropertyType", fieldName)
	}
	return
}

func (navaidequipmentpropertytype *NavaidEquipmentPropertyType) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := navaidequipmentpropertytype.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", navaidequipmentpropertytype.Name)
	case "Owns":
		res = __gong__marshallBool(ident, "Owns", navaidequipmentpropertytype.Owns)
	case "NilReason":
		res = __gong__marshallString(ident, "NilReason", navaidequipmentpropertytype.NilReason)
	case "Type_XSD":
		res = __gong__marshallString(ident, "Type_XSD", navaidequipmentpropertytype.Type_XSD)
	case "Href":
		res = __gong__marshallString(ident, "Href", navaidequipmentpropertytype.Href)
	case "Role":
		res = __gong__marshallString(ident, "Role", navaidequipmentpropertytype.Role)
	case "Arcrole":
		res = __gong__marshallString(ident, "Arcrole", navaidequipmentpropertytype.Arcrole)
	case "Title":
		res = __gong__marshallString(ident, "Title", navaidequipmentpropertytype.Title)
	case "Show":
		res = __gong__marshallString(ident, "Show", navaidequipmentpropertytype.Show)
	case "Actuate":
		res = __gong__marshallString(ident, "Actuate", navaidequipmentpropertytype.Actuate)

	default:
		log.Panicf("Unknown field %s for Gongstruct NavaidEquipmentPropertyType", fieldName)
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
		for _, _a_extension_5 := range notetype.Extension {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Extension", _a_extension_5.GongGetIdentifier(stage)))
		}
		res = sb.String()
	default:
		log.Panicf("Unknown field %s for Gongstruct NoteType", fieldName)
	}
	return
}

func (obstacleareatimeslicepropertytype *ObstacleAreaTimeSlicePropertyType) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := obstacleareatimeslicepropertytype.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", obstacleareatimeslicepropertytype.Name)
	case "Owns":
		res = __gong__marshallBool(ident, "Owns", obstacleareatimeslicepropertytype.Owns)

	case "ObstacleAreaTimeSlice":
		if obstacleareatimeslicepropertytype.ObstacleAreaTimeSlice != nil {
			res = __gong__marshallPointer(ident, "ObstacleAreaTimeSlice", obstacleareatimeslicepropertytype.ObstacleAreaTimeSlice.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "ObstacleAreaTimeSlice", "nil")
		}
	default:
		log.Panicf("Unknown field %s for Gongstruct ObstacleAreaTimeSlicePropertyType", fieldName)
	}
	return
}

func (obstacleareatimeslicetype *ObstacleAreaTimeSliceType) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := obstacleareatimeslicetype.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", obstacleareatimeslicetype.Name)
	case "Id":
		res = __gong__marshallString(ident, "Id", obstacleareatimeslicetype.Id)
	case "Description":
		res = __gong__marshallString(ident, "Description", obstacleareatimeslicetype.Description)
	case "Interpretation":
		res = __gong__marshallString(ident, "Interpretation", obstacleareatimeslicetype.Interpretation)
	case "SequenceNumber":
		res = __gong__marshallInt(ident, "SequenceNumber", obstacleareatimeslicetype.SequenceNumber)
	case "CorrectionNumber":
		res = __gong__marshallInt(ident, "CorrectionNumber", obstacleareatimeslicetype.CorrectionNumber)

	case "Reference_ownerOrganisation":
		if obstacleareatimeslicetype.Reference_ownerOrganisation != nil {
			res = __gong__marshallPointer(ident, "Reference_ownerOrganisation", obstacleareatimeslicetype.Reference_ownerOrganisation.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "Reference_ownerOrganisation", "nil")
		}
	case "Reference_ownerRunway":
		if obstacleareatimeslicetype.Reference_ownerRunway != nil {
			res = __gong__marshallPointer(ident, "Reference_ownerRunway", obstacleareatimeslicetype.Reference_ownerRunway.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "Reference_ownerRunway", "nil")
		}
	case "Reference_ownerAirport":
		if obstacleareatimeslicetype.Reference_ownerAirport != nil {
			res = __gong__marshallPointer(ident, "Reference_ownerAirport", obstacleareatimeslicetype.Reference_ownerAirport.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "Reference_ownerAirport", "nil")
		}
	case "SurfaceExtent":
		if obstacleareatimeslicetype.SurfaceExtent != nil {
			res = __gong__marshallPointer(ident, "SurfaceExtent", obstacleareatimeslicetype.SurfaceExtent.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "SurfaceExtent", "nil")
		}
	case "Obstacle":
		var sb strings.Builder
		for _, _verticalstructurepropertytype := range obstacleareatimeslicetype.Obstacle {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Obstacle", _verticalstructurepropertytype.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "Annotation":
		var sb strings.Builder
		for _, _notepropertytype := range obstacleareatimeslicetype.Annotation {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Annotation", _notepropertytype.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "Extension":
		var sb strings.Builder
		for _, _a_extension_6 := range obstacleareatimeslicetype.Extension {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Extension", _a_extension_6.GongGetIdentifier(stage)))
		}
		res = sb.String()
	default:
		log.Panicf("Unknown field %s for Gongstruct ObstacleAreaTimeSliceType", fieldName)
	}
	return
}

func (obstacleareatype *ObstacleAreaType) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := obstacleareatype.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", obstacleareatype.Name)
	case "Id":
		res = __gong__marshallString(ident, "Id", obstacleareatype.Id)
	case "Description":
		res = __gong__marshallString(ident, "Description", obstacleareatype.Description)

	case "TimeSlice":
		var sb strings.Builder
		for _, _obstacleareatimeslicepropertytype := range obstacleareatype.TimeSlice {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "TimeSlice", _obstacleareatimeslicepropertytype.GongGetIdentifier(stage)))
		}
		res = sb.String()
	default:
		log.Panicf("Unknown field %s for Gongstruct ObstacleAreaType", fieldName)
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

func (passengerservicepropertytype *PassengerServicePropertyType) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := passengerservicepropertytype.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", passengerservicepropertytype.Name)
	case "Owns":
		res = __gong__marshallBool(ident, "Owns", passengerservicepropertytype.Owns)
	case "NilReason":
		res = __gong__marshallString(ident, "NilReason", passengerservicepropertytype.NilReason)
	case "Type_XSD":
		res = __gong__marshallString(ident, "Type_XSD", passengerservicepropertytype.Type_XSD)
	case "Href":
		res = __gong__marshallString(ident, "Href", passengerservicepropertytype.Href)
	case "Role":
		res = __gong__marshallString(ident, "Role", passengerservicepropertytype.Role)
	case "Arcrole":
		res = __gong__marshallString(ident, "Arcrole", passengerservicepropertytype.Arcrole)
	case "Title":
		res = __gong__marshallString(ident, "Title", passengerservicepropertytype.Title)
	case "Show":
		res = __gong__marshallString(ident, "Show", passengerservicepropertytype.Show)
	case "Actuate":
		res = __gong__marshallString(ident, "Actuate", passengerservicepropertytype.Actuate)

	default:
		log.Panicf("Unknown field %s for Gongstruct PassengerServicePropertyType", fieldName)
	}
	return
}

func (pointtype *PointType) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := pointtype.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", pointtype.Name)
	case "Id":
		res = __gong__marshallString(ident, "Id", pointtype.Id)
	case "Description":
		res = __gong__marshallString(ident, "Description", pointtype.Description)
	case "SrsName":
		res = __gong__marshallString(ident, "SrsName", pointtype.SrsName)

	case "Annotation":
		var sb strings.Builder
		for _, _notepropertytype := range pointtype.Annotation {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Annotation", _notepropertytype.GongGetIdentifier(stage)))
		}
		res = sb.String()
	default:
		log.Panicf("Unknown field %s for Gongstruct PointType", fieldName)
	}
	return
}

func (runwaydirectionpropertytype *RunwayDirectionPropertyType) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := runwaydirectionpropertytype.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", runwaydirectionpropertytype.Name)
	case "Owns":
		res = __gong__marshallBool(ident, "Owns", runwaydirectionpropertytype.Owns)
	case "NilReason":
		res = __gong__marshallString(ident, "NilReason", runwaydirectionpropertytype.NilReason)
	case "Type_XSD":
		res = __gong__marshallString(ident, "Type_XSD", runwaydirectionpropertytype.Type_XSD)
	case "Href":
		res = __gong__marshallString(ident, "Href", runwaydirectionpropertytype.Href)
	case "Role":
		res = __gong__marshallString(ident, "Role", runwaydirectionpropertytype.Role)
	case "Arcrole":
		res = __gong__marshallString(ident, "Arcrole", runwaydirectionpropertytype.Arcrole)
	case "Title":
		res = __gong__marshallString(ident, "Title", runwaydirectionpropertytype.Title)
	case "Show":
		res = __gong__marshallString(ident, "Show", runwaydirectionpropertytype.Show)
	case "Actuate":
		res = __gong__marshallString(ident, "Actuate", runwaydirectionpropertytype.Actuate)

	default:
		log.Panicf("Unknown field %s for Gongstruct RunwayDirectionPropertyType", fieldName)
	}
	return
}

func (servicepropertytype *ServicePropertyType) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := servicepropertytype.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", servicepropertytype.Name)
	case "Owns":
		res = __gong__marshallBool(ident, "Owns", servicepropertytype.Owns)
	case "NilReason":
		res = __gong__marshallString(ident, "NilReason", servicepropertytype.NilReason)
	case "Type_XSD":
		res = __gong__marshallString(ident, "Type_XSD", servicepropertytype.Type_XSD)
	case "Href":
		res = __gong__marshallString(ident, "Href", servicepropertytype.Href)
	case "Role":
		res = __gong__marshallString(ident, "Role", servicepropertytype.Role)
	case "Arcrole":
		res = __gong__marshallString(ident, "Arcrole", servicepropertytype.Arcrole)
	case "Title":
		res = __gong__marshallString(ident, "Title", servicepropertytype.Title)
	case "Show":
		res = __gong__marshallString(ident, "Show", servicepropertytype.Show)
	case "Actuate":
		res = __gong__marshallString(ident, "Actuate", servicepropertytype.Actuate)

	default:
		log.Panicf("Unknown field %s for Gongstruct ServicePropertyType", fieldName)
	}
	return
}

func (specialnavigationstationpropertytype *SpecialNavigationStationPropertyType) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := specialnavigationstationpropertytype.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", specialnavigationstationpropertytype.Name)
	case "Owns":
		res = __gong__marshallBool(ident, "Owns", specialnavigationstationpropertytype.Owns)
	case "NilReason":
		res = __gong__marshallString(ident, "NilReason", specialnavigationstationpropertytype.NilReason)
	case "Type_XSD":
		res = __gong__marshallString(ident, "Type_XSD", specialnavigationstationpropertytype.Type_XSD)
	case "Href":
		res = __gong__marshallString(ident, "Href", specialnavigationstationpropertytype.Href)
	case "Role":
		res = __gong__marshallString(ident, "Role", specialnavigationstationpropertytype.Role)
	case "Arcrole":
		res = __gong__marshallString(ident, "Arcrole", specialnavigationstationpropertytype.Arcrole)
	case "Title":
		res = __gong__marshallString(ident, "Title", specialnavigationstationpropertytype.Title)
	case "Show":
		res = __gong__marshallString(ident, "Show", specialnavigationstationpropertytype.Show)
	case "Actuate":
		res = __gong__marshallString(ident, "Actuate", specialnavigationstationpropertytype.Actuate)

	default:
		log.Panicf("Unknown field %s for Gongstruct SpecialNavigationStationPropertyType", fieldName)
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
		for _, _a_extension_12 := range timesheettype.Extension {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Extension", _a_extension_12.GongGetIdentifier(stage)))
		}
		res = sb.String()
	default:
		log.Panicf("Unknown field %s for Gongstruct TimesheetType", fieldName)
	}
	return
}

func (unitpropertytype *UnitPropertyType) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := unitpropertytype.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", unitpropertytype.Name)
	case "Owns":
		res = __gong__marshallBool(ident, "Owns", unitpropertytype.Owns)
	case "NilReason":
		res = __gong__marshallString(ident, "NilReason", unitpropertytype.NilReason)
	case "Type_XSD":
		res = __gong__marshallString(ident, "Type_XSD", unitpropertytype.Type_XSD)
	case "Href":
		res = __gong__marshallString(ident, "Href", unitpropertytype.Href)
	case "Role":
		res = __gong__marshallString(ident, "Role", unitpropertytype.Role)
	case "Arcrole":
		res = __gong__marshallString(ident, "Arcrole", unitpropertytype.Arcrole)
	case "Title":
		res = __gong__marshallString(ident, "Title", unitpropertytype.Title)
	case "Show":
		res = __gong__marshallString(ident, "Show", unitpropertytype.Show)
	case "Actuate":
		res = __gong__marshallString(ident, "Actuate", unitpropertytype.Actuate)

	default:
		log.Panicf("Unknown field %s for Gongstruct UnitPropertyType", fieldName)
	}
	return
}

func (verticalstructurelightingstatuspropertytype *VerticalStructureLightingStatusPropertyType) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := verticalstructurelightingstatuspropertytype.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", verticalstructurelightingstatuspropertytype.Name)
	case "NilReason":
		res = __gong__marshallString(ident, "NilReason", verticalstructurelightingstatuspropertytype.NilReason)

	case "VerticalStructureLightingStatus":
		if verticalstructurelightingstatuspropertytype.VerticalStructureLightingStatus != nil {
			res = __gong__marshallPointer(ident, "VerticalStructureLightingStatus", verticalstructurelightingstatuspropertytype.VerticalStructureLightingStatus.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "VerticalStructureLightingStatus", "nil")
		}
	default:
		log.Panicf("Unknown field %s for Gongstruct VerticalStructureLightingStatusPropertyType", fieldName)
	}
	return
}

func (verticalstructurelightingstatustype *VerticalStructureLightingStatusType) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := verticalstructurelightingstatustype.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", verticalstructurelightingstatustype.Name)
	case "Id":
		res = __gong__marshallString(ident, "Id", verticalstructurelightingstatustype.Id)
	case "Description":
		res = __gong__marshallString(ident, "Description", verticalstructurelightingstatustype.Description)

	case "TimeInterval":
		var sb strings.Builder
		for _, _timesheetpropertytype := range verticalstructurelightingstatustype.TimeInterval {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "TimeInterval", _timesheetpropertytype.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "Annotation":
		var sb strings.Builder
		for _, _notepropertytype := range verticalstructurelightingstatustype.Annotation {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Annotation", _notepropertytype.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "SpecialDateAuthority":
		var sb strings.Builder
		for _, _organisationauthoritypropertytype := range verticalstructurelightingstatustype.SpecialDateAuthority {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "SpecialDateAuthority", _organisationauthoritypropertytype.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "Extension":
		var sb strings.Builder
		for _, _a_extension_8 := range verticalstructurelightingstatustype.Extension {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Extension", _a_extension_8.GongGetIdentifier(stage)))
		}
		res = sb.String()
	default:
		log.Panicf("Unknown field %s for Gongstruct VerticalStructureLightingStatusType", fieldName)
	}
	return
}

func (verticalstructurepartpropertytype *VerticalStructurePartPropertyType) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := verticalstructurepartpropertytype.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", verticalstructurepartpropertytype.Name)
	case "NilReason":
		res = __gong__marshallString(ident, "NilReason", verticalstructurepartpropertytype.NilReason)

	case "VerticalStructurePart":
		if verticalstructurepartpropertytype.VerticalStructurePart != nil {
			res = __gong__marshallPointer(ident, "VerticalStructurePart", verticalstructurepartpropertytype.VerticalStructurePart.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "VerticalStructurePart", "nil")
		}
	default:
		log.Panicf("Unknown field %s for Gongstruct VerticalStructurePartPropertyType", fieldName)
	}
	return
}

func (verticalstructureparttype *VerticalStructurePartType) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := verticalstructureparttype.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", verticalstructureparttype.Name)
	case "Id":
		res = __gong__marshallString(ident, "Id", verticalstructureparttype.Id)
	case "Description":
		res = __gong__marshallString(ident, "Description", verticalstructureparttype.Description)

	case "TimeInterval":
		var sb strings.Builder
		for _, _timesheetpropertytype := range verticalstructureparttype.TimeInterval {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "TimeInterval", _timesheetpropertytype.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "Annotation":
		var sb strings.Builder
		for _, _notepropertytype := range verticalstructureparttype.Annotation {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Annotation", _notepropertytype.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "SpecialDateAuthority":
		var sb strings.Builder
		for _, _organisationauthoritypropertytype := range verticalstructureparttype.SpecialDateAuthority {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "SpecialDateAuthority", _organisationauthoritypropertytype.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "HorizontalProjection_surfaceExtent":
		if verticalstructureparttype.HorizontalProjection_surfaceExtent != nil {
			res = __gong__marshallPointer(ident, "HorizontalProjection_surfaceExtent", verticalstructureparttype.HorizontalProjection_surfaceExtent.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "HorizontalProjection_surfaceExtent", "nil")
		}
	case "HorizontalProjection_linearExtent":
		if verticalstructureparttype.HorizontalProjection_linearExtent != nil {
			res = __gong__marshallPointer(ident, "HorizontalProjection_linearExtent", verticalstructureparttype.HorizontalProjection_linearExtent.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "HorizontalProjection_linearExtent", "nil")
		}
	case "HorizontalProjection_location":
		if verticalstructureparttype.HorizontalProjection_location != nil {
			res = __gong__marshallPointer(ident, "HorizontalProjection_location", verticalstructureparttype.HorizontalProjection_location.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "HorizontalProjection_location", "nil")
		}
	case "Lighting":
		var sb strings.Builder
		for _, _lightelementpropertytype := range verticalstructureparttype.Lighting {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Lighting", _lightelementpropertytype.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "Extension":
		var sb strings.Builder
		for _, _a_extension_9 := range verticalstructureparttype.Extension {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Extension", _a_extension_9.GongGetIdentifier(stage)))
		}
		res = sb.String()
	default:
		log.Panicf("Unknown field %s for Gongstruct VerticalStructurePartType", fieldName)
	}
	return
}

func (verticalstructurepropertytype *VerticalStructurePropertyType) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := verticalstructurepropertytype.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", verticalstructurepropertytype.Name)
	case "Owns":
		res = __gong__marshallBool(ident, "Owns", verticalstructurepropertytype.Owns)
	case "NilReason":
		res = __gong__marshallString(ident, "NilReason", verticalstructurepropertytype.NilReason)
	case "Type_XSD":
		res = __gong__marshallString(ident, "Type_XSD", verticalstructurepropertytype.Type_XSD)
	case "Href":
		res = __gong__marshallString(ident, "Href", verticalstructurepropertytype.Href)
	case "Role":
		res = __gong__marshallString(ident, "Role", verticalstructurepropertytype.Role)
	case "Arcrole":
		res = __gong__marshallString(ident, "Arcrole", verticalstructurepropertytype.Arcrole)
	case "Title":
		res = __gong__marshallString(ident, "Title", verticalstructurepropertytype.Title)
	case "Show":
		res = __gong__marshallString(ident, "Show", verticalstructurepropertytype.Show)
	case "Actuate":
		res = __gong__marshallString(ident, "Actuate", verticalstructurepropertytype.Actuate)

	default:
		log.Panicf("Unknown field %s for Gongstruct VerticalStructurePropertyType", fieldName)
	}
	return
}

func (verticalstructuretimeslicepropertytype *VerticalStructureTimeSlicePropertyType) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := verticalstructuretimeslicepropertytype.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", verticalstructuretimeslicepropertytype.Name)
	case "Owns":
		res = __gong__marshallBool(ident, "Owns", verticalstructuretimeslicepropertytype.Owns)

	case "VerticalStructureTimeSlice":
		if verticalstructuretimeslicepropertytype.VerticalStructureTimeSlice != nil {
			res = __gong__marshallPointer(ident, "VerticalStructureTimeSlice", verticalstructuretimeslicepropertytype.VerticalStructureTimeSlice.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "VerticalStructureTimeSlice", "nil")
		}
	default:
		log.Panicf("Unknown field %s for Gongstruct VerticalStructureTimeSlicePropertyType", fieldName)
	}
	return
}

func (verticalstructuretimeslicetype *VerticalStructureTimeSliceType) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := verticalstructuretimeslicetype.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", verticalstructuretimeslicetype.Name)
	case "Id":
		res = __gong__marshallString(ident, "Id", verticalstructuretimeslicetype.Id)
	case "Description":
		res = __gong__marshallString(ident, "Description", verticalstructuretimeslicetype.Description)
	case "Interpretation":
		res = __gong__marshallString(ident, "Interpretation", verticalstructuretimeslicetype.Interpretation)
	case "SequenceNumber":
		res = __gong__marshallInt(ident, "SequenceNumber", verticalstructuretimeslicetype.SequenceNumber)
	case "CorrectionNumber":
		res = __gong__marshallInt(ident, "CorrectionNumber", verticalstructuretimeslicetype.CorrectionNumber)

	case "Marker":
		if verticalstructuretimeslicetype.Marker != nil {
			res = __gong__marshallPointer(ident, "Marker", verticalstructuretimeslicetype.Marker.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "Marker", "nil")
		}
	case "Part":
		var sb strings.Builder
		for _, _verticalstructurepartpropertytype := range verticalstructuretimeslicetype.Part {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Part", _verticalstructurepartpropertytype.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "HostedPassengerService":
		var sb strings.Builder
		for _, _passengerservicepropertytype := range verticalstructuretimeslicetype.HostedPassengerService {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "HostedPassengerService", _passengerservicepropertytype.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "SupportedGroundLight":
		var sb strings.Builder
		for _, _groundlightsystempropertytype := range verticalstructuretimeslicetype.SupportedGroundLight {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "SupportedGroundLight", _groundlightsystempropertytype.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "HostedNavaidEquipment":
		var sb strings.Builder
		for _, _navaidequipmentpropertytype := range verticalstructuretimeslicetype.HostedNavaidEquipment {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "HostedNavaidEquipment", _navaidequipmentpropertytype.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "HostedSpecialNavStation":
		var sb strings.Builder
		for _, _specialnavigationstationpropertytype := range verticalstructuretimeslicetype.HostedSpecialNavStation {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "HostedSpecialNavStation", _specialnavigationstationpropertytype.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "HostedUnit":
		var sb strings.Builder
		for _, _unitpropertytype := range verticalstructuretimeslicetype.HostedUnit {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "HostedUnit", _unitpropertytype.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "HostedOrganisation":
		var sb strings.Builder
		for _, _organisationauthoritypropertytype := range verticalstructuretimeslicetype.HostedOrganisation {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "HostedOrganisation", _organisationauthoritypropertytype.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "SupportedService":
		var sb strings.Builder
		for _, _servicepropertytype := range verticalstructuretimeslicetype.SupportedService {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "SupportedService", _servicepropertytype.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "Annotation":
		var sb strings.Builder
		for _, _notepropertytype := range verticalstructuretimeslicetype.Annotation {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Annotation", _notepropertytype.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "LightingAvailability":
		var sb strings.Builder
		for _, _verticalstructurelightingstatuspropertytype := range verticalstructuretimeslicetype.LightingAvailability {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "LightingAvailability", _verticalstructurelightingstatuspropertytype.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "Extension":
		var sb strings.Builder
		for _, _a_extension_7 := range verticalstructuretimeslicetype.Extension {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Extension", _a_extension_7.GongGetIdentifier(stage)))
		}
		res = sb.String()
	default:
		log.Panicf("Unknown field %s for Gongstruct VerticalStructureTimeSliceType", fieldName)
	}
	return
}

func (verticalstructuretype *VerticalStructureType) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := verticalstructuretype.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", verticalstructuretype.Name)
	case "Id":
		res = __gong__marshallString(ident, "Id", verticalstructuretype.Id)
	case "Description":
		res = __gong__marshallString(ident, "Description", verticalstructuretype.Description)

	case "TimeSlice":
		var sb strings.Builder
		for _, _verticalstructuretimeslicepropertytype := range verticalstructuretype.TimeSlice {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "TimeSlice", _verticalstructuretimeslicepropertytype.GongGetIdentifier(stage)))
		}
		res = sb.String()
	default:
		log.Panicf("Unknown field %s for Gongstruct VerticalStructureType", fieldName)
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
func (aeronauticalgroundlighttimeslicepropertytype *AeronauticalGroundLightTimeSlicePropertyType) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(aeronauticalgroundlighttimeslicepropertytype.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(aeronauticalgroundlighttimeslicepropertytype.GongMarshallField(stage, "Owns"))
		pointersInitializesStatements.WriteString(aeronauticalgroundlighttimeslicepropertytype.GongMarshallField(stage, "AeronauticalGroundLightTimeSlice"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (aeronauticalgroundlighttimeslicetype *AeronauticalGroundLightTimeSliceType) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(aeronauticalgroundlighttimeslicetype.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(aeronauticalgroundlighttimeslicetype.GongMarshallField(stage, "Id"))
		initializerStatements.WriteString(aeronauticalgroundlighttimeslicetype.GongMarshallField(stage, "Description"))
		initializerStatements.WriteString(aeronauticalgroundlighttimeslicetype.GongMarshallField(stage, "Interpretation"))
		initializerStatements.WriteString(aeronauticalgroundlighttimeslicetype.GongMarshallField(stage, "SequenceNumber"))
		initializerStatements.WriteString(aeronauticalgroundlighttimeslicetype.GongMarshallField(stage, "CorrectionNumber"))
		pointersInitializesStatements.WriteString(aeronauticalgroundlighttimeslicetype.GongMarshallField(stage, "StructureBeacon"))
		pointersInitializesStatements.WriteString(aeronauticalgroundlighttimeslicetype.GongMarshallField(stage, "AerodromeBeacon"))
		pointersInitializesStatements.WriteString(aeronauticalgroundlighttimeslicetype.GongMarshallField(stage, "Location"))
		pointersInitializesStatements.WriteString(aeronauticalgroundlighttimeslicetype.GongMarshallField(stage, "Annotation"))
		pointersInitializesStatements.WriteString(aeronauticalgroundlighttimeslicetype.GongMarshallField(stage, "Extension"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (aeronauticalgroundlighttype *AeronauticalGroundLightType) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(aeronauticalgroundlighttype.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(aeronauticalgroundlighttype.GongMarshallField(stage, "Id"))
		initializerStatements.WriteString(aeronauticalgroundlighttype.GongMarshallField(stage, "Description"))
		pointersInitializesStatements.WriteString(aeronauticalgroundlighttype.GongMarshallField(stage, "TimeSlice"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (airportheliportpropertytype *AirportHeliportPropertyType) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(airportheliportpropertytype.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(airportheliportpropertytype.GongMarshallField(stage, "Owns"))
		initializerStatements.WriteString(airportheliportpropertytype.GongMarshallField(stage, "NilReason"))
		initializerStatements.WriteString(airportheliportpropertytype.GongMarshallField(stage, "Type_XSD"))
		initializerStatements.WriteString(airportheliportpropertytype.GongMarshallField(stage, "Href"))
		initializerStatements.WriteString(airportheliportpropertytype.GongMarshallField(stage, "Role"))
		initializerStatements.WriteString(airportheliportpropertytype.GongMarshallField(stage, "Arcrole"))
		initializerStatements.WriteString(airportheliportpropertytype.GongMarshallField(stage, "Title"))
		initializerStatements.WriteString(airportheliportpropertytype.GongMarshallField(stage, "Show"))
		initializerStatements.WriteString(airportheliportpropertytype.GongMarshallField(stage, "Actuate"))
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
func (elevatedcurvepropertytype *ElevatedCurvePropertyType) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(elevatedcurvepropertytype.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(elevatedcurvepropertytype.GongMarshallField(stage, "NilReason"))
		pointersInitializesStatements.WriteString(elevatedcurvepropertytype.GongMarshallField(stage, "ElevatedCurve"))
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
func (elevatedpointpropertytype *ElevatedPointPropertyType) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(elevatedpointpropertytype.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(elevatedpointpropertytype.GongMarshallField(stage, "NilReason"))
		pointersInitializesStatements.WriteString(elevatedpointpropertytype.GongMarshallField(stage, "ElevatedPoint"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (elevatedpointtype *ElevatedPointType) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(elevatedpointtype.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(elevatedpointtype.GongMarshallField(stage, "Id"))
		initializerStatements.WriteString(elevatedpointtype.GongMarshallField(stage, "Description"))
		initializerStatements.WriteString(elevatedpointtype.GongMarshallField(stage, "SrsName"))
		pointersInitializesStatements.WriteString(elevatedpointtype.GongMarshallField(stage, "Annotation"))
		pointersInitializesStatements.WriteString(elevatedpointtype.GongMarshallField(stage, "Extension"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (elevatedsurfacepropertytype *ElevatedSurfacePropertyType) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(elevatedsurfacepropertytype.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(elevatedsurfacepropertytype.GongMarshallField(stage, "NilReason"))
		pointersInitializesStatements.WriteString(elevatedsurfacepropertytype.GongMarshallField(stage, "ElevatedSurface"))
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
func (groundlightsystempropertytype *GroundLightSystemPropertyType) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(groundlightsystempropertytype.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(groundlightsystempropertytype.GongMarshallField(stage, "Owns"))
		initializerStatements.WriteString(groundlightsystempropertytype.GongMarshallField(stage, "NilReason"))
		initializerStatements.WriteString(groundlightsystempropertytype.GongMarshallField(stage, "Type_XSD"))
		initializerStatements.WriteString(groundlightsystempropertytype.GongMarshallField(stage, "Href"))
		initializerStatements.WriteString(groundlightsystempropertytype.GongMarshallField(stage, "Role"))
		initializerStatements.WriteString(groundlightsystempropertytype.GongMarshallField(stage, "Arcrole"))
		initializerStatements.WriteString(groundlightsystempropertytype.GongMarshallField(stage, "Title"))
		initializerStatements.WriteString(groundlightsystempropertytype.GongMarshallField(stage, "Show"))
		initializerStatements.WriteString(groundlightsystempropertytype.GongMarshallField(stage, "Actuate"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (lightelementpropertytype *LightElementPropertyType) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(lightelementpropertytype.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(lightelementpropertytype.GongMarshallField(stage, "NilReason"))
		pointersInitializesStatements.WriteString(lightelementpropertytype.GongMarshallField(stage, "LightElement"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (lightelementstatuspropertytype *LightElementStatusPropertyType) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(lightelementstatuspropertytype.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(lightelementstatuspropertytype.GongMarshallField(stage, "NilReason"))
		pointersInitializesStatements.WriteString(lightelementstatuspropertytype.GongMarshallField(stage, "LightElementStatus"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (lightelementstatustype *LightElementStatusType) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(lightelementstatustype.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(lightelementstatustype.GongMarshallField(stage, "Id"))
		initializerStatements.WriteString(lightelementstatustype.GongMarshallField(stage, "Description"))
		pointersInitializesStatements.WriteString(lightelementstatustype.GongMarshallField(stage, "TimeInterval"))
		pointersInitializesStatements.WriteString(lightelementstatustype.GongMarshallField(stage, "Annotation"))
		pointersInitializesStatements.WriteString(lightelementstatustype.GongMarshallField(stage, "SpecialDateAuthority"))
		pointersInitializesStatements.WriteString(lightelementstatustype.GongMarshallField(stage, "Extension"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (lightelementtype *LightElementType) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(lightelementtype.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(lightelementtype.GongMarshallField(stage, "Id"))
		initializerStatements.WriteString(lightelementtype.GongMarshallField(stage, "Description"))
		pointersInitializesStatements.WriteString(lightelementtype.GongMarshallField(stage, "Location"))
		pointersInitializesStatements.WriteString(lightelementtype.GongMarshallField(stage, "Annotation"))
		pointersInitializesStatements.WriteString(lightelementtype.GongMarshallField(stage, "Availability"))
		pointersInitializesStatements.WriteString(lightelementtype.GongMarshallField(stage, "Extension"))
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
func (markerbeaconpropertytype *MarkerBeaconPropertyType) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(markerbeaconpropertytype.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(markerbeaconpropertytype.GongMarshallField(stage, "Owns"))
		initializerStatements.WriteString(markerbeaconpropertytype.GongMarshallField(stage, "NilReason"))
		initializerStatements.WriteString(markerbeaconpropertytype.GongMarshallField(stage, "Type_XSD"))
		initializerStatements.WriteString(markerbeaconpropertytype.GongMarshallField(stage, "Href"))
		initializerStatements.WriteString(markerbeaconpropertytype.GongMarshallField(stage, "Role"))
		initializerStatements.WriteString(markerbeaconpropertytype.GongMarshallField(stage, "Arcrole"))
		initializerStatements.WriteString(markerbeaconpropertytype.GongMarshallField(stage, "Title"))
		initializerStatements.WriteString(markerbeaconpropertytype.GongMarshallField(stage, "Show"))
		initializerStatements.WriteString(markerbeaconpropertytype.GongMarshallField(stage, "Actuate"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (navaidequipmentpropertytype *NavaidEquipmentPropertyType) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(navaidequipmentpropertytype.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(navaidequipmentpropertytype.GongMarshallField(stage, "Owns"))
		initializerStatements.WriteString(navaidequipmentpropertytype.GongMarshallField(stage, "NilReason"))
		initializerStatements.WriteString(navaidequipmentpropertytype.GongMarshallField(stage, "Type_XSD"))
		initializerStatements.WriteString(navaidequipmentpropertytype.GongMarshallField(stage, "Href"))
		initializerStatements.WriteString(navaidequipmentpropertytype.GongMarshallField(stage, "Role"))
		initializerStatements.WriteString(navaidequipmentpropertytype.GongMarshallField(stage, "Arcrole"))
		initializerStatements.WriteString(navaidequipmentpropertytype.GongMarshallField(stage, "Title"))
		initializerStatements.WriteString(navaidequipmentpropertytype.GongMarshallField(stage, "Show"))
		initializerStatements.WriteString(navaidequipmentpropertytype.GongMarshallField(stage, "Actuate"))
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
func (obstacleareatimeslicepropertytype *ObstacleAreaTimeSlicePropertyType) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(obstacleareatimeslicepropertytype.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(obstacleareatimeslicepropertytype.GongMarshallField(stage, "Owns"))
		pointersInitializesStatements.WriteString(obstacleareatimeslicepropertytype.GongMarshallField(stage, "ObstacleAreaTimeSlice"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (obstacleareatimeslicetype *ObstacleAreaTimeSliceType) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(obstacleareatimeslicetype.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(obstacleareatimeslicetype.GongMarshallField(stage, "Id"))
		initializerStatements.WriteString(obstacleareatimeslicetype.GongMarshallField(stage, "Description"))
		initializerStatements.WriteString(obstacleareatimeslicetype.GongMarshallField(stage, "Interpretation"))
		initializerStatements.WriteString(obstacleareatimeslicetype.GongMarshallField(stage, "SequenceNumber"))
		initializerStatements.WriteString(obstacleareatimeslicetype.GongMarshallField(stage, "CorrectionNumber"))
		pointersInitializesStatements.WriteString(obstacleareatimeslicetype.GongMarshallField(stage, "Reference_ownerOrganisation"))
		pointersInitializesStatements.WriteString(obstacleareatimeslicetype.GongMarshallField(stage, "Reference_ownerRunway"))
		pointersInitializesStatements.WriteString(obstacleareatimeslicetype.GongMarshallField(stage, "Reference_ownerAirport"))
		pointersInitializesStatements.WriteString(obstacleareatimeslicetype.GongMarshallField(stage, "SurfaceExtent"))
		pointersInitializesStatements.WriteString(obstacleareatimeslicetype.GongMarshallField(stage, "Obstacle"))
		pointersInitializesStatements.WriteString(obstacleareatimeslicetype.GongMarshallField(stage, "Annotation"))
		pointersInitializesStatements.WriteString(obstacleareatimeslicetype.GongMarshallField(stage, "Extension"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (obstacleareatype *ObstacleAreaType) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(obstacleareatype.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(obstacleareatype.GongMarshallField(stage, "Id"))
		initializerStatements.WriteString(obstacleareatype.GongMarshallField(stage, "Description"))
		pointersInitializesStatements.WriteString(obstacleareatype.GongMarshallField(stage, "TimeSlice"))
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
func (passengerservicepropertytype *PassengerServicePropertyType) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(passengerservicepropertytype.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(passengerservicepropertytype.GongMarshallField(stage, "Owns"))
		initializerStatements.WriteString(passengerservicepropertytype.GongMarshallField(stage, "NilReason"))
		initializerStatements.WriteString(passengerservicepropertytype.GongMarshallField(stage, "Type_XSD"))
		initializerStatements.WriteString(passengerservicepropertytype.GongMarshallField(stage, "Href"))
		initializerStatements.WriteString(passengerservicepropertytype.GongMarshallField(stage, "Role"))
		initializerStatements.WriteString(passengerservicepropertytype.GongMarshallField(stage, "Arcrole"))
		initializerStatements.WriteString(passengerservicepropertytype.GongMarshallField(stage, "Title"))
		initializerStatements.WriteString(passengerservicepropertytype.GongMarshallField(stage, "Show"))
		initializerStatements.WriteString(passengerservicepropertytype.GongMarshallField(stage, "Actuate"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (pointtype *PointType) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(pointtype.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(pointtype.GongMarshallField(stage, "Id"))
		initializerStatements.WriteString(pointtype.GongMarshallField(stage, "Description"))
		initializerStatements.WriteString(pointtype.GongMarshallField(stage, "SrsName"))
		pointersInitializesStatements.WriteString(pointtype.GongMarshallField(stage, "Annotation"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (runwaydirectionpropertytype *RunwayDirectionPropertyType) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(runwaydirectionpropertytype.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(runwaydirectionpropertytype.GongMarshallField(stage, "Owns"))
		initializerStatements.WriteString(runwaydirectionpropertytype.GongMarshallField(stage, "NilReason"))
		initializerStatements.WriteString(runwaydirectionpropertytype.GongMarshallField(stage, "Type_XSD"))
		initializerStatements.WriteString(runwaydirectionpropertytype.GongMarshallField(stage, "Href"))
		initializerStatements.WriteString(runwaydirectionpropertytype.GongMarshallField(stage, "Role"))
		initializerStatements.WriteString(runwaydirectionpropertytype.GongMarshallField(stage, "Arcrole"))
		initializerStatements.WriteString(runwaydirectionpropertytype.GongMarshallField(stage, "Title"))
		initializerStatements.WriteString(runwaydirectionpropertytype.GongMarshallField(stage, "Show"))
		initializerStatements.WriteString(runwaydirectionpropertytype.GongMarshallField(stage, "Actuate"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (servicepropertytype *ServicePropertyType) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(servicepropertytype.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(servicepropertytype.GongMarshallField(stage, "Owns"))
		initializerStatements.WriteString(servicepropertytype.GongMarshallField(stage, "NilReason"))
		initializerStatements.WriteString(servicepropertytype.GongMarshallField(stage, "Type_XSD"))
		initializerStatements.WriteString(servicepropertytype.GongMarshallField(stage, "Href"))
		initializerStatements.WriteString(servicepropertytype.GongMarshallField(stage, "Role"))
		initializerStatements.WriteString(servicepropertytype.GongMarshallField(stage, "Arcrole"))
		initializerStatements.WriteString(servicepropertytype.GongMarshallField(stage, "Title"))
		initializerStatements.WriteString(servicepropertytype.GongMarshallField(stage, "Show"))
		initializerStatements.WriteString(servicepropertytype.GongMarshallField(stage, "Actuate"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (specialnavigationstationpropertytype *SpecialNavigationStationPropertyType) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(specialnavigationstationpropertytype.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(specialnavigationstationpropertytype.GongMarshallField(stage, "Owns"))
		initializerStatements.WriteString(specialnavigationstationpropertytype.GongMarshallField(stage, "NilReason"))
		initializerStatements.WriteString(specialnavigationstationpropertytype.GongMarshallField(stage, "Type_XSD"))
		initializerStatements.WriteString(specialnavigationstationpropertytype.GongMarshallField(stage, "Href"))
		initializerStatements.WriteString(specialnavigationstationpropertytype.GongMarshallField(stage, "Role"))
		initializerStatements.WriteString(specialnavigationstationpropertytype.GongMarshallField(stage, "Arcrole"))
		initializerStatements.WriteString(specialnavigationstationpropertytype.GongMarshallField(stage, "Title"))
		initializerStatements.WriteString(specialnavigationstationpropertytype.GongMarshallField(stage, "Show"))
		initializerStatements.WriteString(specialnavigationstationpropertytype.GongMarshallField(stage, "Actuate"))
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
func (unitpropertytype *UnitPropertyType) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(unitpropertytype.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(unitpropertytype.GongMarshallField(stage, "Owns"))
		initializerStatements.WriteString(unitpropertytype.GongMarshallField(stage, "NilReason"))
		initializerStatements.WriteString(unitpropertytype.GongMarshallField(stage, "Type_XSD"))
		initializerStatements.WriteString(unitpropertytype.GongMarshallField(stage, "Href"))
		initializerStatements.WriteString(unitpropertytype.GongMarshallField(stage, "Role"))
		initializerStatements.WriteString(unitpropertytype.GongMarshallField(stage, "Arcrole"))
		initializerStatements.WriteString(unitpropertytype.GongMarshallField(stage, "Title"))
		initializerStatements.WriteString(unitpropertytype.GongMarshallField(stage, "Show"))
		initializerStatements.WriteString(unitpropertytype.GongMarshallField(stage, "Actuate"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (verticalstructurelightingstatuspropertytype *VerticalStructureLightingStatusPropertyType) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(verticalstructurelightingstatuspropertytype.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(verticalstructurelightingstatuspropertytype.GongMarshallField(stage, "NilReason"))
		pointersInitializesStatements.WriteString(verticalstructurelightingstatuspropertytype.GongMarshallField(stage, "VerticalStructureLightingStatus"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (verticalstructurelightingstatustype *VerticalStructureLightingStatusType) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(verticalstructurelightingstatustype.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(verticalstructurelightingstatustype.GongMarshallField(stage, "Id"))
		initializerStatements.WriteString(verticalstructurelightingstatustype.GongMarshallField(stage, "Description"))
		pointersInitializesStatements.WriteString(verticalstructurelightingstatustype.GongMarshallField(stage, "TimeInterval"))
		pointersInitializesStatements.WriteString(verticalstructurelightingstatustype.GongMarshallField(stage, "Annotation"))
		pointersInitializesStatements.WriteString(verticalstructurelightingstatustype.GongMarshallField(stage, "SpecialDateAuthority"))
		pointersInitializesStatements.WriteString(verticalstructurelightingstatustype.GongMarshallField(stage, "Extension"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (verticalstructurepartpropertytype *VerticalStructurePartPropertyType) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(verticalstructurepartpropertytype.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(verticalstructurepartpropertytype.GongMarshallField(stage, "NilReason"))
		pointersInitializesStatements.WriteString(verticalstructurepartpropertytype.GongMarshallField(stage, "VerticalStructurePart"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (verticalstructureparttype *VerticalStructurePartType) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(verticalstructureparttype.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(verticalstructureparttype.GongMarshallField(stage, "Id"))
		initializerStatements.WriteString(verticalstructureparttype.GongMarshallField(stage, "Description"))
		pointersInitializesStatements.WriteString(verticalstructureparttype.GongMarshallField(stage, "TimeInterval"))
		pointersInitializesStatements.WriteString(verticalstructureparttype.GongMarshallField(stage, "Annotation"))
		pointersInitializesStatements.WriteString(verticalstructureparttype.GongMarshallField(stage, "SpecialDateAuthority"))
		pointersInitializesStatements.WriteString(verticalstructureparttype.GongMarshallField(stage, "HorizontalProjection_surfaceExtent"))
		pointersInitializesStatements.WriteString(verticalstructureparttype.GongMarshallField(stage, "HorizontalProjection_linearExtent"))
		pointersInitializesStatements.WriteString(verticalstructureparttype.GongMarshallField(stage, "HorizontalProjection_location"))
		pointersInitializesStatements.WriteString(verticalstructureparttype.GongMarshallField(stage, "Lighting"))
		pointersInitializesStatements.WriteString(verticalstructureparttype.GongMarshallField(stage, "Extension"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (verticalstructurepropertytype *VerticalStructurePropertyType) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(verticalstructurepropertytype.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(verticalstructurepropertytype.GongMarshallField(stage, "Owns"))
		initializerStatements.WriteString(verticalstructurepropertytype.GongMarshallField(stage, "NilReason"))
		initializerStatements.WriteString(verticalstructurepropertytype.GongMarshallField(stage, "Type_XSD"))
		initializerStatements.WriteString(verticalstructurepropertytype.GongMarshallField(stage, "Href"))
		initializerStatements.WriteString(verticalstructurepropertytype.GongMarshallField(stage, "Role"))
		initializerStatements.WriteString(verticalstructurepropertytype.GongMarshallField(stage, "Arcrole"))
		initializerStatements.WriteString(verticalstructurepropertytype.GongMarshallField(stage, "Title"))
		initializerStatements.WriteString(verticalstructurepropertytype.GongMarshallField(stage, "Show"))
		initializerStatements.WriteString(verticalstructurepropertytype.GongMarshallField(stage, "Actuate"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (verticalstructuretimeslicepropertytype *VerticalStructureTimeSlicePropertyType) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(verticalstructuretimeslicepropertytype.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(verticalstructuretimeslicepropertytype.GongMarshallField(stage, "Owns"))
		pointersInitializesStatements.WriteString(verticalstructuretimeslicepropertytype.GongMarshallField(stage, "VerticalStructureTimeSlice"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (verticalstructuretimeslicetype *VerticalStructureTimeSliceType) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(verticalstructuretimeslicetype.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(verticalstructuretimeslicetype.GongMarshallField(stage, "Id"))
		initializerStatements.WriteString(verticalstructuretimeslicetype.GongMarshallField(stage, "Description"))
		initializerStatements.WriteString(verticalstructuretimeslicetype.GongMarshallField(stage, "Interpretation"))
		initializerStatements.WriteString(verticalstructuretimeslicetype.GongMarshallField(stage, "SequenceNumber"))
		initializerStatements.WriteString(verticalstructuretimeslicetype.GongMarshallField(stage, "CorrectionNumber"))
		pointersInitializesStatements.WriteString(verticalstructuretimeslicetype.GongMarshallField(stage, "Marker"))
		pointersInitializesStatements.WriteString(verticalstructuretimeslicetype.GongMarshallField(stage, "Part"))
		pointersInitializesStatements.WriteString(verticalstructuretimeslicetype.GongMarshallField(stage, "HostedPassengerService"))
		pointersInitializesStatements.WriteString(verticalstructuretimeslicetype.GongMarshallField(stage, "SupportedGroundLight"))
		pointersInitializesStatements.WriteString(verticalstructuretimeslicetype.GongMarshallField(stage, "HostedNavaidEquipment"))
		pointersInitializesStatements.WriteString(verticalstructuretimeslicetype.GongMarshallField(stage, "HostedSpecialNavStation"))
		pointersInitializesStatements.WriteString(verticalstructuretimeslicetype.GongMarshallField(stage, "HostedUnit"))
		pointersInitializesStatements.WriteString(verticalstructuretimeslicetype.GongMarshallField(stage, "HostedOrganisation"))
		pointersInitializesStatements.WriteString(verticalstructuretimeslicetype.GongMarshallField(stage, "SupportedService"))
		pointersInitializesStatements.WriteString(verticalstructuretimeslicetype.GongMarshallField(stage, "Annotation"))
		pointersInitializesStatements.WriteString(verticalstructuretimeslicetype.GongMarshallField(stage, "LightingAvailability"))
		pointersInitializesStatements.WriteString(verticalstructuretimeslicetype.GongMarshallField(stage, "Extension"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (verticalstructuretype *VerticalStructureType) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(verticalstructuretype.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(verticalstructuretype.GongMarshallField(stage, "Id"))
		initializerStatements.WriteString(verticalstructuretype.GongMarshallField(stage, "Description"))
		pointersInitializesStatements.WriteString(verticalstructuretype.GongMarshallField(stage, "TimeSlice"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
