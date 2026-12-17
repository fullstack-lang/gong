// generated code - do not edit
package models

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
	{{Identifier}} := (&models.{{GeneratedStructName}}{Name: {{GeneratedFieldNameValue}}}).Stage(stage)`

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
			const fnSig = "func _(stage *models.Stage) {"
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
			strings.HasSuffix(trimmedContentBeforeBrace, "func _(stage *models.Stage) {") ||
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
	modelsPackageName := "github.com/fullstack-lang/gong/dsm/archimate/go/models"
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

	if stage != nil {
		for _, archimateelement := range __gong__sortStageSetInstances(stage.ArchimateElements, stage.ArchimateElement_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			archimateelementIdent := archimateelement.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.ArchimateElement{Name: %s}).Stage(stage)", archimateelementIdent, __gong__toRawStringLiteral(archimateelement.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", archimateelementIdent, __gong__toRawStringLiteral(archimateelement.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.ArchimateID = %s", archimateelementIdent, __gong__toRawStringLiteral(archimateelement.ArchimateID)))
			if archimateelement.Layer.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.Layer = models.%s", archimateelementIdent, archimateelement.Layer.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.Layer = \"\"", archimateelementIdent))
			}
			if archimateelement.ElementType.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.ElementType = models.%s", archimateelementIdent, archimateelement.ElementType.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.ElementType = \"\"", archimateelementIdent))
			}
			if archimateelement.JunctionType.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.JunctionType = models.%s", archimateelementIdent, archimateelement.JunctionType.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.JunctionType = \"\"", archimateelementIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Specialization = %s", archimateelementIdent, __gong__toRawStringLiteral(archimateelement.Specialization)))
			values.WriteString(fmt.Sprintf("\n\t%s.Documentation = %s", archimateelementIdent, __gong__toRawStringLiteral(archimateelement.Documentation)))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", archimateelementIdent, __gong__toRawStringLiteral(archimateelement.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", archimateelementIdent, archimateelement.IsExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPropertiesNodeExpanded = %t", archimateelementIdent, archimateelement.IsPropertiesNodeExpanded))
			for _, elem := range archimateelement.Properties {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Properties = append(%s.Properties, %s)", archimateelementIdent, archimateelementIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, connectionshape := range __gong__sortStageSetInstances(stage.ConnectionShapes, stage.ConnectionShape_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			connectionshapeIdent := connectionshape.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.ConnectionShape{Name: %s}).Stage(stage)", connectionshapeIdent, __gong__toRawStringLiteral(connectionshape.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", connectionshapeIdent, __gong__toRawStringLiteral(connectionshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.ArchimateID = %s", connectionshapeIdent, __gong__toRawStringLiteral(connectionshape.ArchimateID)))
			values.WriteString(fmt.Sprintf("\n\t%s.Label = %s", connectionshapeIdent, __gong__toRawStringLiteral(connectionshape.Label)))
			values.WriteString(fmt.Sprintf("\n\t%s.Documentation = %s", connectionshapeIdent, __gong__toRawStringLiteral(connectionshape.Documentation)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsOrthogonal = %t", connectionshapeIdent, connectionshape.IsOrthogonal))
			values.WriteString(fmt.Sprintf("\n\t%s.LineStyle = %d", connectionshapeIdent, connectionshape.LineStyle))
			values.WriteString(fmt.Sprintf("\n\t%s.TextPosition = %d", connectionshapeIdent, connectionshape.TextPosition))
			values.WriteString(fmt.Sprintf("\n\t%s.StartRatio = %f", connectionshapeIdent, connectionshape.StartRatio))
			values.WriteString(fmt.Sprintf("\n\t%s.EndRatio = %f", connectionshapeIdent, connectionshape.EndRatio))
			if connectionshape.StartOrientation.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.StartOrientation = models.%s", connectionshapeIdent, connectionshape.StartOrientation.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.StartOrientation = \"\"", connectionshapeIdent))
			}
			if connectionshape.EndOrientation.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.EndOrientation = models.%s", connectionshapeIdent, connectionshape.EndOrientation.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.EndOrientation = \"\"", connectionshapeIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.CornerOffsetRatio = %f", connectionshapeIdent, connectionshape.CornerOffsetRatio))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", connectionshapeIdent, connectionshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", connectionshapeIdent, connectionshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", connectionshapeIdent, __gong__toRawStringLiteral(connectionshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", connectionshapeIdent, connectionshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", connectionshapeIdent, connectionshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", connectionshapeIdent, __gong__toRawStringLiteral(connectionshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", connectionshapeIdent, __gong__toRawStringLiteral(connectionshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", connectionshapeIdent, __gong__toRawStringLiteral(connectionshape.FontColor)))
			if connectionshape.Relationship != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := connectionshape.Relationship.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Relationship = %s", connectionshapeIdent, targetIdent))
			}
			if connectionshape.SourceElementShape != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := connectionshape.SourceElementShape.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.SourceElementShape = %s", connectionshapeIdent, targetIdent))
			}
			if connectionshape.TargetElementShape != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := connectionshape.TargetElementShape.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.TargetElementShape = %s", connectionshapeIdent, targetIdent))
			}
			if connectionshape.SourceGroupShape != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := connectionshape.SourceGroupShape.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.SourceGroupShape = %s", connectionshapeIdent, targetIdent))
			}
			if connectionshape.TargetGroupShape != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := connectionshape.TargetGroupShape.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.TargetGroupShape = %s", connectionshapeIdent, targetIdent))
			}
			if connectionshape.SourceNoteShape != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := connectionshape.SourceNoteShape.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.SourceNoteShape = %s", connectionshapeIdent, targetIdent))
			}
			if connectionshape.TargetNoteShape != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := connectionshape.TargetNoteShape.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.TargetNoteShape = %s", connectionshapeIdent, targetIdent))
			}
			if connectionshape.SourceConnectionShape != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := connectionshape.SourceConnectionShape.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.SourceConnectionShape = %s", connectionshapeIdent, targetIdent))
			}
			if connectionshape.TargetConnectionShape != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := connectionshape.TargetConnectionShape.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.TargetConnectionShape = %s", connectionshapeIdent, targetIdent))
			}
			for _, elem := range connectionshape.ControlPointShapes {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ControlPointShapes = append(%s.ControlPointShapes, %s)", connectionshapeIdent, connectionshapeIdent, targetIdent))
			}
			for _, elem := range connectionshape.Properties {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Properties = append(%s.Properties, %s)", connectionshapeIdent, connectionshapeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, controlpointshape := range __gong__sortStageSetInstances(stage.ControlPointShapes, stage.ControlPointShape_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			controlpointshapeIdent := controlpointshape.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.ControlPointShape{Name: %s}).Stage(stage)", controlpointshapeIdent, __gong__toRawStringLiteral(controlpointshape.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", controlpointshapeIdent, __gong__toRawStringLiteral(controlpointshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.AbsX = %f", controlpointshapeIdent, controlpointshape.AbsX))
			values.WriteString(fmt.Sprintf("\n\t%s.AbsY = %f", controlpointshapeIdent, controlpointshape.AbsY))
			values.WriteString(fmt.Sprintf("\n\t%s.HasAbsCoords = %t", controlpointshapeIdent, controlpointshape.HasAbsCoords))
			values.WriteString(fmt.Sprintf("\n\t%s.X_Relative = %f", controlpointshapeIdent, controlpointshape.X_Relative))
			values.WriteString(fmt.Sprintf("\n\t%s.Y_Relative = %f", controlpointshapeIdent, controlpointshape.Y_Relative))
			values.WriteString(fmt.Sprintf("\n\t%s.IsStartShapeTheClosestShape = %t", controlpointshapeIdent, controlpointshape.IsStartShapeTheClosestShape))
		}
	}
	if stage != nil {
		for _, diagram := range __gong__sortStageSetInstances(stage.Diagrams, stage.Diagram_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			diagramIdent := diagram.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.Diagram{Name: %s}).Stage(stage)", diagramIdent, __gong__toRawStringLiteral(diagram.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", diagramIdent, __gong__toRawStringLiteral(diagram.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.ArchimateID = %s", diagramIdent, __gong__toRawStringLiteral(diagram.ArchimateID)))
			if diagram.DiagramKind.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.DiagramKind = models.%s", diagramIdent, diagram.DiagramKind.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.DiagramKind = \"\"", diagramIdent))
			}
			if diagram.Viewpoint.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.Viewpoint = models.%s", diagramIdent, diagram.Viewpoint.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.Viewpoint = \"\"", diagramIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.ConnectionRouterType = %s", diagramIdent, __gong__toRawStringLiteral(diagram.ConnectionRouterType)))
			values.WriteString(fmt.Sprintf("\n\t%s.Background = %d", diagramIdent, diagram.Background))
			values.WriteString(fmt.Sprintf("\n\t%s.Documentation = %s", diagramIdent, __gong__toRawStringLiteral(diagram.Documentation)))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", diagramIdent, __gong__toRawStringLiteral(diagram.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", diagramIdent, diagram.IsExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsChecked = %t", diagramIdent, diagram.IsChecked))
			values.WriteString(fmt.Sprintf("\n\t%s.IsEditable_ = %t", diagramIdent, diagram.IsEditable_))
			values.WriteString(fmt.Sprintf("\n\t%s.IsShowPrefix = %t", diagramIdent, diagram.IsShowPrefix))
			values.WriteString(fmt.Sprintf("\n\t%s.IsInAutoLayoutMode = %t", diagramIdent, diagram.IsInAutoLayoutMode))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", diagramIdent, diagram.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", diagramIdent, diagram.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.DefaultBoxWidth = %f", diagramIdent, diagram.DefaultBoxWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.DefaultBoxHeigth = %f", diagramIdent, diagram.DefaultBoxHeigth))
			values.WriteString(fmt.Sprintf("\n\t%s.IsStrategyNodeExpanded = %t", diagramIdent, diagram.IsStrategyNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsBusinessNodeExpanded = %t", diagramIdent, diagram.IsBusinessNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsApplicationNodeExpanded = %t", diagramIdent, diagram.IsApplicationNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsTechnologyNodeExpanded = %t", diagramIdent, diagram.IsTechnologyNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPhysicalNodeExpanded = %t", diagramIdent, diagram.IsPhysicalNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsMotivationNodeExpanded = %t", diagramIdent, diagram.IsMotivationNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsImplementationNodeExpanded = %t", diagramIdent, diagram.IsImplementationNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsOtherNodeExpanded = %t", diagramIdent, diagram.IsOtherNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsRelationshipsNodeExpanded = %t", diagramIdent, diagram.IsRelationshipsNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsAnnotationsNodeExpanded = %t", diagramIdent, diagram.IsAnnotationsNodeExpanded))
			for _, elem := range diagram.Properties {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Properties = append(%s.Properties, %s)", diagramIdent, diagramIdent, targetIdent))
			}
			for _, elem := range diagram.Elements {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Elements = append(%s.Elements, %s)", diagramIdent, diagramIdent, targetIdent))
			}
			for _, elem := range diagram.Element_Shapes {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Element_Shapes = append(%s.Element_Shapes, %s)", diagramIdent, diagramIdent, targetIdent))
			}
			for _, elem := range diagram.Group_Shapes {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Group_Shapes = append(%s.Group_Shapes, %s)", diagramIdent, diagramIdent, targetIdent))
			}
			for _, elem := range diagram.Note_Shapes {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Note_Shapes = append(%s.Note_Shapes, %s)", diagramIdent, diagramIdent, targetIdent))
			}
			for _, elem := range diagram.Relationships {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Relationships = append(%s.Relationships, %s)", diagramIdent, diagramIdent, targetIdent))
			}
			for _, elem := range diagram.Connection_Shapes {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Connection_Shapes = append(%s.Connection_Shapes, %s)", diagramIdent, diagramIdent, targetIdent))
			}
			for _, elem := range diagram.ElementsWhoseNodeIsExpanded {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ElementsWhoseNodeIsExpanded = append(%s.ElementsWhoseNodeIsExpanded, %s)", diagramIdent, diagramIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, diagramgroupshape := range __gong__sortStageSetInstances(stage.DiagramGroupShapes, stage.DiagramGroupShape_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			diagramgroupshapeIdent := diagramgroupshape.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.DiagramGroupShape{Name: %s}).Stage(stage)", diagramgroupshapeIdent, __gong__toRawStringLiteral(diagramgroupshape.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", diagramgroupshapeIdent, __gong__toRawStringLiteral(diagramgroupshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.ArchimateID = %s", diagramgroupshapeIdent, __gong__toRawStringLiteral(diagramgroupshape.ArchimateID)))
			values.WriteString(fmt.Sprintf("\n\t%s.Label = %s", diagramgroupshapeIdent, __gong__toRawStringLiteral(diagramgroupshape.Label)))
			values.WriteString(fmt.Sprintf("\n\t%s.Documentation = %s", diagramgroupshapeIdent, __gong__toRawStringLiteral(diagramgroupshape.Documentation)))
			values.WriteString(fmt.Sprintf("\n\t%s.BorderType = %d", diagramgroupshapeIdent, diagramgroupshape.BorderType))
			values.WriteString(fmt.Sprintf("\n\t%s.TextAlignment = %d", diagramgroupshapeIdent, diagramgroupshape.TextAlignment))
			values.WriteString(fmt.Sprintf("\n\t%s.TextPosition = %d", diagramgroupshapeIdent, diagramgroupshape.TextPosition))
			values.WriteString(fmt.Sprintf("\n\t%s.IsLocked = %t", diagramgroupshapeIdent, diagramgroupshape.IsLocked))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", diagramgroupshapeIdent, diagramgroupshape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", diagramgroupshapeIdent, diagramgroupshape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", diagramgroupshapeIdent, diagramgroupshape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", diagramgroupshapeIdent, diagramgroupshape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", diagramgroupshapeIdent, diagramgroupshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", diagramgroupshapeIdent, diagramgroupshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Color = %s", diagramgroupshapeIdent, __gong__toRawStringLiteral(diagramgroupshape.Color)))
			values.WriteString(fmt.Sprintf("\n\t%s.FillOpacity = %f", diagramgroupshapeIdent, diagramgroupshape.FillOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", diagramgroupshapeIdent, __gong__toRawStringLiteral(diagramgroupshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", diagramgroupshapeIdent, diagramgroupshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", diagramgroupshapeIdent, diagramgroupshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", diagramgroupshapeIdent, __gong__toRawStringLiteral(diagramgroupshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.RX = %f", diagramgroupshapeIdent, diagramgroupshape.RX))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", diagramgroupshapeIdent, __gong__toRawStringLiteral(diagramgroupshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontWeight = %s", diagramgroupshapeIdent, __gong__toRawStringLiteral(diagramgroupshape.FontWeight)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", diagramgroupshapeIdent, __gong__toRawStringLiteral(diagramgroupshape.FontColor)))
			if diagramgroupshape.ParentGroupShape != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := diagramgroupshape.ParentGroupShape.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ParentGroupShape = %s", diagramgroupshapeIdent, targetIdent))
			}
			if diagramgroupshape.ParentElementShape != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := diagramgroupshape.ParentElementShape.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ParentElementShape = %s", diagramgroupshapeIdent, targetIdent))
			}
			for _, elem := range diagramgroupshape.Properties {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Properties = append(%s.Properties, %s)", diagramgroupshapeIdent, diagramgroupshapeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, diagramnoteshape := range __gong__sortStageSetInstances(stage.DiagramNoteShapes, stage.DiagramNoteShape_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			diagramnoteshapeIdent := diagramnoteshape.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.DiagramNoteShape{Name: %s}).Stage(stage)", diagramnoteshapeIdent, __gong__toRawStringLiteral(diagramnoteshape.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", diagramnoteshapeIdent, __gong__toRawStringLiteral(diagramnoteshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.ArchimateID = %s", diagramnoteshapeIdent, __gong__toRawStringLiteral(diagramnoteshape.ArchimateID)))
			if diagramnoteshape.VisualKind.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.VisualKind = models.%s", diagramnoteshapeIdent, diagramnoteshape.VisualKind.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.VisualKind = \"\"", diagramnoteshapeIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Content = %s", diagramnoteshapeIdent, __gong__toRawStringLiteral(diagramnoteshape.Content)))
			values.WriteString(fmt.Sprintf("\n\t%s.Notes = %s", diagramnoteshapeIdent, __gong__toRawStringLiteral(diagramnoteshape.Notes)))
			values.WriteString(fmt.Sprintf("\n\t%s.BorderType = %d", diagramnoteshapeIdent, diagramnoteshape.BorderType))
			values.WriteString(fmt.Sprintf("\n\t%s.TextAlignment = %d", diagramnoteshapeIdent, diagramnoteshape.TextAlignment))
			values.WriteString(fmt.Sprintf("\n\t%s.TextPosition = %d", diagramnoteshapeIdent, diagramnoteshape.TextPosition))
			values.WriteString(fmt.Sprintf("\n\t%s.IsLocked = %t", diagramnoteshapeIdent, diagramnoteshape.IsLocked))
			values.WriteString(fmt.Sprintf("\n\t%s.ImagePath = %s", diagramnoteshapeIdent, __gong__toRawStringLiteral(diagramnoteshape.ImagePath)))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", diagramnoteshapeIdent, diagramnoteshape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", diagramnoteshapeIdent, diagramnoteshape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", diagramnoteshapeIdent, diagramnoteshape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", diagramnoteshapeIdent, diagramnoteshape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", diagramnoteshapeIdent, diagramnoteshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", diagramnoteshapeIdent, diagramnoteshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Color = %s", diagramnoteshapeIdent, __gong__toRawStringLiteral(diagramnoteshape.Color)))
			values.WriteString(fmt.Sprintf("\n\t%s.FillOpacity = %f", diagramnoteshapeIdent, diagramnoteshape.FillOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", diagramnoteshapeIdent, __gong__toRawStringLiteral(diagramnoteshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", diagramnoteshapeIdent, diagramnoteshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", diagramnoteshapeIdent, diagramnoteshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", diagramnoteshapeIdent, __gong__toRawStringLiteral(diagramnoteshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.RX = %f", diagramnoteshapeIdent, diagramnoteshape.RX))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", diagramnoteshapeIdent, __gong__toRawStringLiteral(diagramnoteshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontWeight = %s", diagramnoteshapeIdent, __gong__toRawStringLiteral(diagramnoteshape.FontWeight)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", diagramnoteshapeIdent, __gong__toRawStringLiteral(diagramnoteshape.FontColor)))
			if diagramnoteshape.ReferencedDiagram != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := diagramnoteshape.ReferencedDiagram.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ReferencedDiagram = %s", diagramnoteshapeIdent, targetIdent))
			}
			if diagramnoteshape.ParentGroupShape != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := diagramnoteshape.ParentGroupShape.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ParentGroupShape = %s", diagramnoteshapeIdent, targetIdent))
			}
			if diagramnoteshape.ParentElementShape != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := diagramnoteshape.ParentElementShape.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ParentElementShape = %s", diagramnoteshapeIdent, targetIdent))
			}
			for _, elem := range diagramnoteshape.Properties {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Properties = append(%s.Properties, %s)", diagramnoteshapeIdent, diagramnoteshapeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, elementshape := range __gong__sortStageSetInstances(stage.ElementShapes, stage.ElementShape_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			elementshapeIdent := elementshape.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.ElementShape{Name: %s}).Stage(stage)", elementshapeIdent, __gong__toRawStringLiteral(elementshape.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", elementshapeIdent, __gong__toRawStringLiteral(elementshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.ArchimateID = %s", elementshapeIdent, __gong__toRawStringLiteral(elementshape.ArchimateID)))
			values.WriteString(fmt.Sprintf("\n\t%s.TextAlignment = %d", elementshapeIdent, elementshape.TextAlignment))
			values.WriteString(fmt.Sprintf("\n\t%s.TextPosition = %d", elementshapeIdent, elementshape.TextPosition))
			values.WriteString(fmt.Sprintf("\n\t%s.FigureType = %d", elementshapeIdent, elementshape.FigureType))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", elementshapeIdent, elementshape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", elementshapeIdent, elementshape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", elementshapeIdent, elementshape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", elementshapeIdent, elementshape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", elementshapeIdent, elementshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", elementshapeIdent, elementshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Color = %s", elementshapeIdent, __gong__toRawStringLiteral(elementshape.Color)))
			values.WriteString(fmt.Sprintf("\n\t%s.FillOpacity = %f", elementshapeIdent, elementshape.FillOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", elementshapeIdent, __gong__toRawStringLiteral(elementshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", elementshapeIdent, elementshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", elementshapeIdent, elementshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", elementshapeIdent, __gong__toRawStringLiteral(elementshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.RX = %f", elementshapeIdent, elementshape.RX))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", elementshapeIdent, __gong__toRawStringLiteral(elementshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontWeight = %s", elementshapeIdent, __gong__toRawStringLiteral(elementshape.FontWeight)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", elementshapeIdent, __gong__toRawStringLiteral(elementshape.FontColor)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsLayoutDirectionDifferent = %t", elementshapeIdent, elementshape.IsLayoutDirectionDifferent))
			if elementshape.Element != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elementshape.Element.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Element = %s", elementshapeIdent, targetIdent))
			}
			if elementshape.ParentElementShape != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elementshape.ParentElementShape.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ParentElementShape = %s", elementshapeIdent, targetIdent))
			}
			if elementshape.ParentGroupShape != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elementshape.ParentGroupShape.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ParentGroupShape = %s", elementshapeIdent, targetIdent))
			}
			for _, elem := range elementshape.Properties {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Properties = append(%s.Properties, %s)", elementshapeIdent, elementshapeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, folder := range __gong__sortStageSetInstances(stage.Folders, stage.Folder_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			folderIdent := folder.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.Folder{Name: %s}).Stage(stage)", folderIdent, __gong__toRawStringLiteral(folder.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", folderIdent, __gong__toRawStringLiteral(folder.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.ArchimateID = %s", folderIdent, __gong__toRawStringLiteral(folder.ArchimateID)))
			if folder.FolderType.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.FolderType = models.%s", folderIdent, folder.FolderType.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.FolderType = \"\"", folderIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Documentation = %s", folderIdent, __gong__toRawStringLiteral(folder.Documentation)))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", folderIdent, __gong__toRawStringLiteral(folder.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", folderIdent, folder.IsExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPropertiesNodeExpanded = %t", folderIdent, folder.IsPropertiesNodeExpanded))
			for _, elem := range folder.SubFolders {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.SubFolders = append(%s.SubFolders, %s)", folderIdent, folderIdent, targetIdent))
			}
			for _, elem := range folder.Elements {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Elements = append(%s.Elements, %s)", folderIdent, folderIdent, targetIdent))
			}
			for _, elem := range folder.Relationships {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Relationships = append(%s.Relationships, %s)", folderIdent, folderIdent, targetIdent))
			}
			for _, elem := range folder.Diagrams {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Diagrams = append(%s.Diagrams, %s)", folderIdent, folderIdent, targetIdent))
			}
			for _, elem := range folder.Properties {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Properties = append(%s.Properties, %s)", folderIdent, folderIdent, targetIdent))
			}
			for _, elem := range folder.SubFoldersWhoseNodeIsExpanded {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.SubFoldersWhoseNodeIsExpanded = append(%s.SubFoldersWhoseNodeIsExpanded, %s)", folderIdent, folderIdent, targetIdent))
			}
			for _, elem := range folder.ElementsWhoseNodeIsExpanded {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ElementsWhoseNodeIsExpanded = append(%s.ElementsWhoseNodeIsExpanded, %s)", folderIdent, folderIdent, targetIdent))
			}
			for _, elem := range folder.RelationshipsWhoseNodeIsExpanded {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.RelationshipsWhoseNodeIsExpanded = append(%s.RelationshipsWhoseNodeIsExpanded, %s)", folderIdent, folderIdent, targetIdent))
			}
			for _, elem := range folder.DiagramsWhoseNodeIsExpanded {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.DiagramsWhoseNodeIsExpanded = append(%s.DiagramsWhoseNodeIsExpanded, %s)", folderIdent, folderIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, library := range __gong__sortStageSetInstances(stage.Librarys, stage.Library_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			libraryIdent := library.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.Library{Name: %s}).Stage(stage)", libraryIdent, __gong__toRawStringLiteral(library.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", libraryIdent, __gong__toRawStringLiteral(library.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.ArchimateID = %s", libraryIdent, __gong__toRawStringLiteral(library.ArchimateID)))
			values.WriteString(fmt.Sprintf("\n\t%s.Version = %s", libraryIdent, __gong__toRawStringLiteral(library.Version)))
			values.WriteString(fmt.Sprintf("\n\t%s.Purpose = %s", libraryIdent, __gong__toRawStringLiteral(library.Purpose)))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", libraryIdent, __gong__toRawStringLiteral(library.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", libraryIdent, library.IsExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsRootLibrary = %t", libraryIdent, library.IsRootLibrary))
			values.WriteString(fmt.Sprintf("\n\t%s.NbPixPerCharacter = %f", libraryIdent, library.NbPixPerCharacter))
			values.WriteString(fmt.Sprintf("\n\t%s.LogoSVGFile = %s", libraryIdent, __gong__toRawStringLiteral(library.LogoSVGFile)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsSubLibrariesNodeExpanded = %t", libraryIdent, library.IsSubLibrariesNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsFoldersNodeExpanded = %t", libraryIdent, library.IsFoldersNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsElementsNodeExpanded = %t", libraryIdent, library.IsElementsNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsRelationshipsNodeExpanded = %t", libraryIdent, library.IsRelationshipsNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsDiagramsNodeExpanded = %t", libraryIdent, library.IsDiagramsNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPropertiesNodeExpanded = %t", libraryIdent, library.IsPropertiesNodeExpanded))
			for _, elem := range library.SubLibraries {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.SubLibraries = append(%s.SubLibraries, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.Folders {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Folders = append(%s.Folders, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.Elements {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Elements = append(%s.Elements, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.Relationships {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Relationships = append(%s.Relationships, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.Diagrams {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Diagrams = append(%s.Diagrams, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.Properties {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Properties = append(%s.Properties, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.SubLibrariesWhoseNodeIsExpanded {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.SubLibrariesWhoseNodeIsExpanded = append(%s.SubLibrariesWhoseNodeIsExpanded, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.FoldersWhoseNodeIsExpanded {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.FoldersWhoseNodeIsExpanded = append(%s.FoldersWhoseNodeIsExpanded, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.ElementsWhoseNodeIsExpanded {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ElementsWhoseNodeIsExpanded = append(%s.ElementsWhoseNodeIsExpanded, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.RelationshipsWhoseNodeIsExpanded {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.RelationshipsWhoseNodeIsExpanded = append(%s.RelationshipsWhoseNodeIsExpanded, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.DiagramsWhoseNodeIsExpanded {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.DiagramsWhoseNodeIsExpanded = append(%s.DiagramsWhoseNodeIsExpanded, %s)", libraryIdent, libraryIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, property := range __gong__sortStageSetInstances(stage.Propertys, stage.Property_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			propertyIdent := property.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.Property{Name: %s}).Stage(stage)", propertyIdent, __gong__toRawStringLiteral(property.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", propertyIdent, __gong__toRawStringLiteral(property.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Value = %s", propertyIdent, __gong__toRawStringLiteral(property.Value)))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", propertyIdent, __gong__toRawStringLiteral(property.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", propertyIdent, property.IsExpanded))
		}
	}
	if stage != nil {
		for _, relationship := range __gong__sortStageSetInstances(stage.Relationships, stage.Relationship_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			relationshipIdent := relationship.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.Relationship{Name: %s}).Stage(stage)", relationshipIdent, __gong__toRawStringLiteral(relationship.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", relationshipIdent, __gong__toRawStringLiteral(relationship.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.ArchimateID = %s", relationshipIdent, __gong__toRawStringLiteral(relationship.ArchimateID)))
			if relationship.RelationshipType.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.RelationshipType = models.%s", relationshipIdent, relationship.RelationshipType.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.RelationshipType = \"\"", relationshipIdent))
			}
			if relationship.AccessType.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.AccessType = models.%s", relationshipIdent, relationship.AccessType.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.AccessType = \"\"", relationshipIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.InfluenceStrength = %s", relationshipIdent, __gong__toRawStringLiteral(relationship.InfluenceStrength)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsDirected = %t", relationshipIdent, relationship.IsDirected))
			values.WriteString(fmt.Sprintf("\n\t%s.Specialization = %s", relationshipIdent, __gong__toRawStringLiteral(relationship.Specialization)))
			values.WriteString(fmt.Sprintf("\n\t%s.Documentation = %s", relationshipIdent, __gong__toRawStringLiteral(relationship.Documentation)))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", relationshipIdent, __gong__toRawStringLiteral(relationship.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", relationshipIdent, relationship.IsExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPropertiesNodeExpanded = %t", relationshipIdent, relationship.IsPropertiesNodeExpanded))
			if relationship.Source != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := relationship.Source.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Source = %s", relationshipIdent, targetIdent))
			}
			if relationship.Target != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := relationship.Target.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Target = %s", relationshipIdent, targetIdent))
			}
			if relationship.SourceRelationship != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := relationship.SourceRelationship.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.SourceRelationship = %s", relationshipIdent, targetIdent))
			}
			if relationship.TargetRelationship != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := relationship.TargetRelationship.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.TargetRelationship = %s", relationshipIdent, targetIdent))
			}
			for _, elem := range relationship.Properties {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Properties = append(%s.Properties, %s)", relationshipIdent, relationshipIdent, targetIdent))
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
go run github.com/fullstack-lang/gong/dsm/archimate/go/models/probe/cmd/probe@%s stage.go
*/
package %s

import (
	"slices"
	"time"

	"github.com/fullstack-lang/gong/dsm/archimate/go/models"%s
)

var (
	_ time.Time
	_ = slices.Index[[]int, int]

	_ *models.Stage
)%s

// function will stage objects across all coordinated stages
func _(stage *models.Stage) {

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

	if modelsPackageName != "" && modelsPackageName != "github.com/fullstack-lang/gong/dsm/archimate/go/models" {
		res = strings.ReplaceAll(res, "\"github.com/fullstack-lang/gong/dsm/archimate/go/models\"", fmt.Sprintf("%q", modelsPackageName))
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
	ident := gong_runtime.FormatExportIdentifier("archimate", inst.GongGetGongstructName(), inst.GongGetOrder(stage))
	stage.SetInstanceExportIdent(inst, ident)
	return ident
}

// MarshallOwnDirectory marshals only this stage's own file (stage_archimate.go) into dirPath
// and returns external persistence data import paths -> sourceDirs referenced by this stage.
func (stage *Stage) MarshallOwnDirectory(dirPath string) (map[string]string, error) {
	if err := os.MkdirAll(dirPath, 0755); err != nil {
		return nil, err
	}
	stageFilePath := filepath.Join(dirPath, "stage_archimate.go")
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
	managedFiles["stage_archimate.go"] = true

	keepRefs := gong_runtime.CollectReferencedExportIdentsInDir(dirPath, managedFiles)
	stage.GongCompactForSquash(make(map[any]bool), keepRefs)

	stage.SetSuppressTombstones(true, keepRefs)
	defer stage.SetSuppressTombstones(false, nil)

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
	managedFiles["stage_archimate.go"] = true

	keepRefs := gong_runtime.CollectReferencedExportIdentsInFiles(existingFiles, managedFiles)
	stage.GongCompactForSquash(make(map[any]bool), keepRefs)

	stage.SetSuppressTombstones(true, keepRefs)
	defer stage.SetSuppressTombstones(false, nil)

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
	return "stage_archimate.go"
}

// MarshallDirectoryFiles marshals the stage (and coordinated sub-stages) in memory as directory files
// (stage_archimate.go, sub-stage files, and optionally go.mod), suitable for both native and WASM bridges.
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


	code, ownImports, err := stage.MarshallOwnDirectoryCode("data", nil)
	if err != nil {
		return nil, err
	}
	files["stage_archimate.go"] = []byte(code)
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
// suitable for directory-based module persistence (exposing StageArchimate).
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
		for _, ev := range gong_runtime.ScanBytesExportedVars("stage_archimate.go", existingFileBytes) {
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
		for _, archimateelement := range __gong__sortStageSetInstances(stage.ArchimateElements, stage.ArchimateElement_stagedOrder) {
			if stage.IsExternalInstance(archimateelement) {
				continue
			}
			archimateelementIdent := strings.Replace(archimateelement.GongGetIdentifier(stage), "__models__", "__archimate__", 1)
			isInstExported := true
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(archimateelement)
				stage.RecordKnownExport(expIdent, "ArchimateElement", archimateelement.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &archimate.ArchimateElement{Name: %s}", expIdent, __gong__toRawStringLiteral(archimateelement.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", archimateelementIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&archimate.ArchimateElement{Name: %s}).Stage(stage)", archimateelementIdent, __gong__toRawStringLiteral(archimateelement.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", archimateelementIdent, __gong__toRawStringLiteral(archimateelement.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.ArchimateID = %s", archimateelementIdent, __gong__toRawStringLiteral(archimateelement.ArchimateID)))
			if archimateelement.Layer.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.Layer = archimate.%s", archimateelementIdent, archimateelement.Layer.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.Layer = \"\"", archimateelementIdent))
			}
			if archimateelement.ElementType.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.ElementType = archimate.%s", archimateelementIdent, archimateelement.ElementType.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.ElementType = \"\"", archimateelementIdent))
			}
			if archimateelement.JunctionType.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.JunctionType = archimate.%s", archimateelementIdent, archimateelement.JunctionType.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.JunctionType = \"\"", archimateelementIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Specialization = %s", archimateelementIdent, __gong__toRawStringLiteral(archimateelement.Specialization)))
			values.WriteString(fmt.Sprintf("\n\t%s.Documentation = %s", archimateelementIdent, __gong__toRawStringLiteral(archimateelement.Documentation)))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", archimateelementIdent, __gong__toRawStringLiteral(archimateelement.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", archimateelementIdent, archimateelement.IsExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPropertiesNodeExpanded = %t", archimateelementIdent, archimateelement.IsPropertiesNodeExpanded))
			for _, elem := range archimateelement.Properties {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__archimate__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Properties = append(%s.Properties, %s)", archimateelementIdent, archimateelementIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, connectionshape := range __gong__sortStageSetInstances(stage.ConnectionShapes, stage.ConnectionShape_stagedOrder) {
			if stage.IsExternalInstance(connectionshape) {
				continue
			}
			connectionshapeIdent := strings.Replace(connectionshape.GongGetIdentifier(stage), "__models__", "__archimate__", 1)
			isInstExported := stage.IsForcedExportInstance(connectionshape)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(connectionshape)
				stage.RecordKnownExport(expIdent, "ConnectionShape", connectionshape.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &archimate.ConnectionShape{Name: %s}", expIdent, __gong__toRawStringLiteral(connectionshape.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", connectionshapeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&archimate.ConnectionShape{Name: %s}).Stage(stage)", connectionshapeIdent, __gong__toRawStringLiteral(connectionshape.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", connectionshapeIdent, __gong__toRawStringLiteral(connectionshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.ArchimateID = %s", connectionshapeIdent, __gong__toRawStringLiteral(connectionshape.ArchimateID)))
			values.WriteString(fmt.Sprintf("\n\t%s.Label = %s", connectionshapeIdent, __gong__toRawStringLiteral(connectionshape.Label)))
			values.WriteString(fmt.Sprintf("\n\t%s.Documentation = %s", connectionshapeIdent, __gong__toRawStringLiteral(connectionshape.Documentation)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsOrthogonal = %t", connectionshapeIdent, connectionshape.IsOrthogonal))
			values.WriteString(fmt.Sprintf("\n\t%s.LineStyle = %d", connectionshapeIdent, connectionshape.LineStyle))
			values.WriteString(fmt.Sprintf("\n\t%s.TextPosition = %d", connectionshapeIdent, connectionshape.TextPosition))
			values.WriteString(fmt.Sprintf("\n\t%s.StartRatio = %f", connectionshapeIdent, connectionshape.StartRatio))
			values.WriteString(fmt.Sprintf("\n\t%s.EndRatio = %f", connectionshapeIdent, connectionshape.EndRatio))
			if connectionshape.StartOrientation.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.StartOrientation = archimate.%s", connectionshapeIdent, connectionshape.StartOrientation.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.StartOrientation = \"\"", connectionshapeIdent))
			}
			if connectionshape.EndOrientation.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.EndOrientation = archimate.%s", connectionshapeIdent, connectionshape.EndOrientation.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.EndOrientation = \"\"", connectionshapeIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.CornerOffsetRatio = %f", connectionshapeIdent, connectionshape.CornerOffsetRatio))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", connectionshapeIdent, connectionshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", connectionshapeIdent, connectionshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", connectionshapeIdent, __gong__toRawStringLiteral(connectionshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", connectionshapeIdent, connectionshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", connectionshapeIdent, connectionshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", connectionshapeIdent, __gong__toRawStringLiteral(connectionshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", connectionshapeIdent, __gong__toRawStringLiteral(connectionshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", connectionshapeIdent, __gong__toRawStringLiteral(connectionshape.FontColor)))
			if connectionshape.Relationship != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(connectionshape.Relationship); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(connectionshape.Relationship)
				} else {
					targetIdent = strings.Replace(connectionshape.Relationship.GongGetIdentifier(stage), "__models__", "__archimate__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Relationship = %s", connectionshapeIdent, targetIdent))
			}
			if connectionshape.SourceElementShape != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(connectionshape.SourceElementShape); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(connectionshape.SourceElementShape)
				} else {
					targetIdent = strings.Replace(connectionshape.SourceElementShape.GongGetIdentifier(stage), "__models__", "__archimate__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.SourceElementShape = %s", connectionshapeIdent, targetIdent))
			}
			if connectionshape.TargetElementShape != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(connectionshape.TargetElementShape); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(connectionshape.TargetElementShape)
				} else {
					targetIdent = strings.Replace(connectionshape.TargetElementShape.GongGetIdentifier(stage), "__models__", "__archimate__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.TargetElementShape = %s", connectionshapeIdent, targetIdent))
			}
			if connectionshape.SourceGroupShape != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(connectionshape.SourceGroupShape); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(connectionshape.SourceGroupShape)
				} else {
					targetIdent = strings.Replace(connectionshape.SourceGroupShape.GongGetIdentifier(stage), "__models__", "__archimate__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.SourceGroupShape = %s", connectionshapeIdent, targetIdent))
			}
			if connectionshape.TargetGroupShape != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(connectionshape.TargetGroupShape); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(connectionshape.TargetGroupShape)
				} else {
					targetIdent = strings.Replace(connectionshape.TargetGroupShape.GongGetIdentifier(stage), "__models__", "__archimate__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.TargetGroupShape = %s", connectionshapeIdent, targetIdent))
			}
			if connectionshape.SourceNoteShape != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(connectionshape.SourceNoteShape); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(connectionshape.SourceNoteShape)
				} else {
					targetIdent = strings.Replace(connectionshape.SourceNoteShape.GongGetIdentifier(stage), "__models__", "__archimate__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.SourceNoteShape = %s", connectionshapeIdent, targetIdent))
			}
			if connectionshape.TargetNoteShape != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(connectionshape.TargetNoteShape); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(connectionshape.TargetNoteShape)
				} else {
					targetIdent = strings.Replace(connectionshape.TargetNoteShape.GongGetIdentifier(stage), "__models__", "__archimate__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.TargetNoteShape = %s", connectionshapeIdent, targetIdent))
			}
			if connectionshape.SourceConnectionShape != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(connectionshape.SourceConnectionShape); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(connectionshape.SourceConnectionShape)
				} else {
					targetIdent = strings.Replace(connectionshape.SourceConnectionShape.GongGetIdentifier(stage), "__models__", "__archimate__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.SourceConnectionShape = %s", connectionshapeIdent, targetIdent))
			}
			if connectionshape.TargetConnectionShape != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(connectionshape.TargetConnectionShape); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(connectionshape.TargetConnectionShape)
				} else {
					targetIdent = strings.Replace(connectionshape.TargetConnectionShape.GongGetIdentifier(stage), "__models__", "__archimate__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.TargetConnectionShape = %s", connectionshapeIdent, targetIdent))
			}
			for _, elem := range connectionshape.ControlPointShapes {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__archimate__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.ControlPointShapes = append(%s.ControlPointShapes, %s)", connectionshapeIdent, connectionshapeIdent, targetIdent))
			}
			for _, elem := range connectionshape.Properties {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__archimate__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Properties = append(%s.Properties, %s)", connectionshapeIdent, connectionshapeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, controlpointshape := range __gong__sortStageSetInstances(stage.ControlPointShapes, stage.ControlPointShape_stagedOrder) {
			if stage.IsExternalInstance(controlpointshape) {
				continue
			}
			controlpointshapeIdent := strings.Replace(controlpointshape.GongGetIdentifier(stage), "__models__", "__archimate__", 1)
			isInstExported := stage.IsForcedExportInstance(controlpointshape)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(controlpointshape)
				stage.RecordKnownExport(expIdent, "ControlPointShape", controlpointshape.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &archimate.ControlPointShape{Name: %s}", expIdent, __gong__toRawStringLiteral(controlpointshape.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", controlpointshapeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&archimate.ControlPointShape{Name: %s}).Stage(stage)", controlpointshapeIdent, __gong__toRawStringLiteral(controlpointshape.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", controlpointshapeIdent, __gong__toRawStringLiteral(controlpointshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.AbsX = %f", controlpointshapeIdent, controlpointshape.AbsX))
			values.WriteString(fmt.Sprintf("\n\t%s.AbsY = %f", controlpointshapeIdent, controlpointshape.AbsY))
			values.WriteString(fmt.Sprintf("\n\t%s.HasAbsCoords = %t", controlpointshapeIdent, controlpointshape.HasAbsCoords))
			values.WriteString(fmt.Sprintf("\n\t%s.X_Relative = %f", controlpointshapeIdent, controlpointshape.X_Relative))
			values.WriteString(fmt.Sprintf("\n\t%s.Y_Relative = %f", controlpointshapeIdent, controlpointshape.Y_Relative))
			values.WriteString(fmt.Sprintf("\n\t%s.IsStartShapeTheClosestShape = %t", controlpointshapeIdent, controlpointshape.IsStartShapeTheClosestShape))
		}
	}
	if stage != nil {
		for _, diagram := range __gong__sortStageSetInstances(stage.Diagrams, stage.Diagram_stagedOrder) {
			if stage.IsExternalInstance(diagram) {
				continue
			}
			diagramIdent := strings.Replace(diagram.GongGetIdentifier(stage), "__models__", "__archimate__", 1)
			isInstExported := stage.IsForcedExportInstance(diagram)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(diagram)
				stage.RecordKnownExport(expIdent, "Diagram", diagram.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &archimate.Diagram{Name: %s}", expIdent, __gong__toRawStringLiteral(diagram.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", diagramIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&archimate.Diagram{Name: %s}).Stage(stage)", diagramIdent, __gong__toRawStringLiteral(diagram.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", diagramIdent, __gong__toRawStringLiteral(diagram.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.ArchimateID = %s", diagramIdent, __gong__toRawStringLiteral(diagram.ArchimateID)))
			if diagram.DiagramKind.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.DiagramKind = archimate.%s", diagramIdent, diagram.DiagramKind.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.DiagramKind = \"\"", diagramIdent))
			}
			if diagram.Viewpoint.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.Viewpoint = archimate.%s", diagramIdent, diagram.Viewpoint.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.Viewpoint = \"\"", diagramIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.ConnectionRouterType = %s", diagramIdent, __gong__toRawStringLiteral(diagram.ConnectionRouterType)))
			values.WriteString(fmt.Sprintf("\n\t%s.Background = %d", diagramIdent, diagram.Background))
			values.WriteString(fmt.Sprintf("\n\t%s.Documentation = %s", diagramIdent, __gong__toRawStringLiteral(diagram.Documentation)))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", diagramIdent, __gong__toRawStringLiteral(diagram.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", diagramIdent, diagram.IsExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsChecked = %t", diagramIdent, diagram.IsChecked))
			values.WriteString(fmt.Sprintf("\n\t%s.IsEditable_ = %t", diagramIdent, diagram.IsEditable_))
			values.WriteString(fmt.Sprintf("\n\t%s.IsShowPrefix = %t", diagramIdent, diagram.IsShowPrefix))
			values.WriteString(fmt.Sprintf("\n\t%s.IsInAutoLayoutMode = %t", diagramIdent, diagram.IsInAutoLayoutMode))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", diagramIdent, diagram.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", diagramIdent, diagram.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.DefaultBoxWidth = %f", diagramIdent, diagram.DefaultBoxWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.DefaultBoxHeigth = %f", diagramIdent, diagram.DefaultBoxHeigth))
			values.WriteString(fmt.Sprintf("\n\t%s.IsStrategyNodeExpanded = %t", diagramIdent, diagram.IsStrategyNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsBusinessNodeExpanded = %t", diagramIdent, diagram.IsBusinessNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsApplicationNodeExpanded = %t", diagramIdent, diagram.IsApplicationNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsTechnologyNodeExpanded = %t", diagramIdent, diagram.IsTechnologyNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPhysicalNodeExpanded = %t", diagramIdent, diagram.IsPhysicalNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsMotivationNodeExpanded = %t", diagramIdent, diagram.IsMotivationNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsImplementationNodeExpanded = %t", diagramIdent, diagram.IsImplementationNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsOtherNodeExpanded = %t", diagramIdent, diagram.IsOtherNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsRelationshipsNodeExpanded = %t", diagramIdent, diagram.IsRelationshipsNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsAnnotationsNodeExpanded = %t", diagramIdent, diagram.IsAnnotationsNodeExpanded))
			for _, elem := range diagram.Properties {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__archimate__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Properties = append(%s.Properties, %s)", diagramIdent, diagramIdent, targetIdent))
			}
			for _, elem := range diagram.Elements {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__archimate__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Elements = append(%s.Elements, %s)", diagramIdent, diagramIdent, targetIdent))
			}
			for _, elem := range diagram.Element_Shapes {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__archimate__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Element_Shapes = append(%s.Element_Shapes, %s)", diagramIdent, diagramIdent, targetIdent))
			}
			for _, elem := range diagram.Group_Shapes {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__archimate__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Group_Shapes = append(%s.Group_Shapes, %s)", diagramIdent, diagramIdent, targetIdent))
			}
			for _, elem := range diagram.Note_Shapes {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__archimate__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Note_Shapes = append(%s.Note_Shapes, %s)", diagramIdent, diagramIdent, targetIdent))
			}
			for _, elem := range diagram.Relationships {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__archimate__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Relationships = append(%s.Relationships, %s)", diagramIdent, diagramIdent, targetIdent))
			}
			for _, elem := range diagram.Connection_Shapes {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__archimate__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Connection_Shapes = append(%s.Connection_Shapes, %s)", diagramIdent, diagramIdent, targetIdent))
			}
			for _, elem := range diagram.ElementsWhoseNodeIsExpanded {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__archimate__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.ElementsWhoseNodeIsExpanded = append(%s.ElementsWhoseNodeIsExpanded, %s)", diagramIdent, diagramIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, diagramgroupshape := range __gong__sortStageSetInstances(stage.DiagramGroupShapes, stage.DiagramGroupShape_stagedOrder) {
			if stage.IsExternalInstance(diagramgroupshape) {
				continue
			}
			diagramgroupshapeIdent := strings.Replace(diagramgroupshape.GongGetIdentifier(stage), "__models__", "__archimate__", 1)
			isInstExported := stage.IsForcedExportInstance(diagramgroupshape)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(diagramgroupshape)
				stage.RecordKnownExport(expIdent, "DiagramGroupShape", diagramgroupshape.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &archimate.DiagramGroupShape{Name: %s}", expIdent, __gong__toRawStringLiteral(diagramgroupshape.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", diagramgroupshapeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&archimate.DiagramGroupShape{Name: %s}).Stage(stage)", diagramgroupshapeIdent, __gong__toRawStringLiteral(diagramgroupshape.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", diagramgroupshapeIdent, __gong__toRawStringLiteral(diagramgroupshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.ArchimateID = %s", diagramgroupshapeIdent, __gong__toRawStringLiteral(diagramgroupshape.ArchimateID)))
			values.WriteString(fmt.Sprintf("\n\t%s.Label = %s", diagramgroupshapeIdent, __gong__toRawStringLiteral(diagramgroupshape.Label)))
			values.WriteString(fmt.Sprintf("\n\t%s.Documentation = %s", diagramgroupshapeIdent, __gong__toRawStringLiteral(diagramgroupshape.Documentation)))
			values.WriteString(fmt.Sprintf("\n\t%s.BorderType = %d", diagramgroupshapeIdent, diagramgroupshape.BorderType))
			values.WriteString(fmt.Sprintf("\n\t%s.TextAlignment = %d", diagramgroupshapeIdent, diagramgroupshape.TextAlignment))
			values.WriteString(fmt.Sprintf("\n\t%s.TextPosition = %d", diagramgroupshapeIdent, diagramgroupshape.TextPosition))
			values.WriteString(fmt.Sprintf("\n\t%s.IsLocked = %t", diagramgroupshapeIdent, diagramgroupshape.IsLocked))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", diagramgroupshapeIdent, diagramgroupshape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", diagramgroupshapeIdent, diagramgroupshape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", diagramgroupshapeIdent, diagramgroupshape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", diagramgroupshapeIdent, diagramgroupshape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", diagramgroupshapeIdent, diagramgroupshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", diagramgroupshapeIdent, diagramgroupshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Color = %s", diagramgroupshapeIdent, __gong__toRawStringLiteral(diagramgroupshape.Color)))
			values.WriteString(fmt.Sprintf("\n\t%s.FillOpacity = %f", diagramgroupshapeIdent, diagramgroupshape.FillOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", diagramgroupshapeIdent, __gong__toRawStringLiteral(diagramgroupshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", diagramgroupshapeIdent, diagramgroupshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", diagramgroupshapeIdent, diagramgroupshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", diagramgroupshapeIdent, __gong__toRawStringLiteral(diagramgroupshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.RX = %f", diagramgroupshapeIdent, diagramgroupshape.RX))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", diagramgroupshapeIdent, __gong__toRawStringLiteral(diagramgroupshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontWeight = %s", diagramgroupshapeIdent, __gong__toRawStringLiteral(diagramgroupshape.FontWeight)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", diagramgroupshapeIdent, __gong__toRawStringLiteral(diagramgroupshape.FontColor)))
			if diagramgroupshape.ParentGroupShape != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(diagramgroupshape.ParentGroupShape); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(diagramgroupshape.ParentGroupShape)
				} else {
					targetIdent = strings.Replace(diagramgroupshape.ParentGroupShape.GongGetIdentifier(stage), "__models__", "__archimate__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.ParentGroupShape = %s", diagramgroupshapeIdent, targetIdent))
			}
			if diagramgroupshape.ParentElementShape != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(diagramgroupshape.ParentElementShape); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(diagramgroupshape.ParentElementShape)
				} else {
					targetIdent = strings.Replace(diagramgroupshape.ParentElementShape.GongGetIdentifier(stage), "__models__", "__archimate__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.ParentElementShape = %s", diagramgroupshapeIdent, targetIdent))
			}
			for _, elem := range diagramgroupshape.Properties {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__archimate__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Properties = append(%s.Properties, %s)", diagramgroupshapeIdent, diagramgroupshapeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, diagramnoteshape := range __gong__sortStageSetInstances(stage.DiagramNoteShapes, stage.DiagramNoteShape_stagedOrder) {
			if stage.IsExternalInstance(diagramnoteshape) {
				continue
			}
			diagramnoteshapeIdent := strings.Replace(diagramnoteshape.GongGetIdentifier(stage), "__models__", "__archimate__", 1)
			isInstExported := stage.IsForcedExportInstance(diagramnoteshape)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(diagramnoteshape)
				stage.RecordKnownExport(expIdent, "DiagramNoteShape", diagramnoteshape.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &archimate.DiagramNoteShape{Name: %s}", expIdent, __gong__toRawStringLiteral(diagramnoteshape.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", diagramnoteshapeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&archimate.DiagramNoteShape{Name: %s}).Stage(stage)", diagramnoteshapeIdent, __gong__toRawStringLiteral(diagramnoteshape.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", diagramnoteshapeIdent, __gong__toRawStringLiteral(diagramnoteshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.ArchimateID = %s", diagramnoteshapeIdent, __gong__toRawStringLiteral(diagramnoteshape.ArchimateID)))
			if diagramnoteshape.VisualKind.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.VisualKind = archimate.%s", diagramnoteshapeIdent, diagramnoteshape.VisualKind.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.VisualKind = \"\"", diagramnoteshapeIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Content = %s", diagramnoteshapeIdent, __gong__toRawStringLiteral(diagramnoteshape.Content)))
			values.WriteString(fmt.Sprintf("\n\t%s.Notes = %s", diagramnoteshapeIdent, __gong__toRawStringLiteral(diagramnoteshape.Notes)))
			values.WriteString(fmt.Sprintf("\n\t%s.BorderType = %d", diagramnoteshapeIdent, diagramnoteshape.BorderType))
			values.WriteString(fmt.Sprintf("\n\t%s.TextAlignment = %d", diagramnoteshapeIdent, diagramnoteshape.TextAlignment))
			values.WriteString(fmt.Sprintf("\n\t%s.TextPosition = %d", diagramnoteshapeIdent, diagramnoteshape.TextPosition))
			values.WriteString(fmt.Sprintf("\n\t%s.IsLocked = %t", diagramnoteshapeIdent, diagramnoteshape.IsLocked))
			values.WriteString(fmt.Sprintf("\n\t%s.ImagePath = %s", diagramnoteshapeIdent, __gong__toRawStringLiteral(diagramnoteshape.ImagePath)))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", diagramnoteshapeIdent, diagramnoteshape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", diagramnoteshapeIdent, diagramnoteshape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", diagramnoteshapeIdent, diagramnoteshape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", diagramnoteshapeIdent, diagramnoteshape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", diagramnoteshapeIdent, diagramnoteshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", diagramnoteshapeIdent, diagramnoteshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Color = %s", diagramnoteshapeIdent, __gong__toRawStringLiteral(diagramnoteshape.Color)))
			values.WriteString(fmt.Sprintf("\n\t%s.FillOpacity = %f", diagramnoteshapeIdent, diagramnoteshape.FillOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", diagramnoteshapeIdent, __gong__toRawStringLiteral(diagramnoteshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", diagramnoteshapeIdent, diagramnoteshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", diagramnoteshapeIdent, diagramnoteshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", diagramnoteshapeIdent, __gong__toRawStringLiteral(diagramnoteshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.RX = %f", diagramnoteshapeIdent, diagramnoteshape.RX))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", diagramnoteshapeIdent, __gong__toRawStringLiteral(diagramnoteshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontWeight = %s", diagramnoteshapeIdent, __gong__toRawStringLiteral(diagramnoteshape.FontWeight)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", diagramnoteshapeIdent, __gong__toRawStringLiteral(diagramnoteshape.FontColor)))
			if diagramnoteshape.ReferencedDiagram != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(diagramnoteshape.ReferencedDiagram); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(diagramnoteshape.ReferencedDiagram)
				} else {
					targetIdent = strings.Replace(diagramnoteshape.ReferencedDiagram.GongGetIdentifier(stage), "__models__", "__archimate__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.ReferencedDiagram = %s", diagramnoteshapeIdent, targetIdent))
			}
			if diagramnoteshape.ParentGroupShape != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(diagramnoteshape.ParentGroupShape); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(diagramnoteshape.ParentGroupShape)
				} else {
					targetIdent = strings.Replace(diagramnoteshape.ParentGroupShape.GongGetIdentifier(stage), "__models__", "__archimate__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.ParentGroupShape = %s", diagramnoteshapeIdent, targetIdent))
			}
			if diagramnoteshape.ParentElementShape != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(diagramnoteshape.ParentElementShape); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(diagramnoteshape.ParentElementShape)
				} else {
					targetIdent = strings.Replace(diagramnoteshape.ParentElementShape.GongGetIdentifier(stage), "__models__", "__archimate__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.ParentElementShape = %s", diagramnoteshapeIdent, targetIdent))
			}
			for _, elem := range diagramnoteshape.Properties {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__archimate__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Properties = append(%s.Properties, %s)", diagramnoteshapeIdent, diagramnoteshapeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, elementshape := range __gong__sortStageSetInstances(stage.ElementShapes, stage.ElementShape_stagedOrder) {
			if stage.IsExternalInstance(elementshape) {
				continue
			}
			elementshapeIdent := strings.Replace(elementshape.GongGetIdentifier(stage), "__models__", "__archimate__", 1)
			isInstExported := stage.IsForcedExportInstance(elementshape)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(elementshape)
				stage.RecordKnownExport(expIdent, "ElementShape", elementshape.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &archimate.ElementShape{Name: %s}", expIdent, __gong__toRawStringLiteral(elementshape.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", elementshapeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&archimate.ElementShape{Name: %s}).Stage(stage)", elementshapeIdent, __gong__toRawStringLiteral(elementshape.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", elementshapeIdent, __gong__toRawStringLiteral(elementshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.ArchimateID = %s", elementshapeIdent, __gong__toRawStringLiteral(elementshape.ArchimateID)))
			values.WriteString(fmt.Sprintf("\n\t%s.TextAlignment = %d", elementshapeIdent, elementshape.TextAlignment))
			values.WriteString(fmt.Sprintf("\n\t%s.TextPosition = %d", elementshapeIdent, elementshape.TextPosition))
			values.WriteString(fmt.Sprintf("\n\t%s.FigureType = %d", elementshapeIdent, elementshape.FigureType))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", elementshapeIdent, elementshape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", elementshapeIdent, elementshape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", elementshapeIdent, elementshape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", elementshapeIdent, elementshape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", elementshapeIdent, elementshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", elementshapeIdent, elementshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Color = %s", elementshapeIdent, __gong__toRawStringLiteral(elementshape.Color)))
			values.WriteString(fmt.Sprintf("\n\t%s.FillOpacity = %f", elementshapeIdent, elementshape.FillOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", elementshapeIdent, __gong__toRawStringLiteral(elementshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", elementshapeIdent, elementshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", elementshapeIdent, elementshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", elementshapeIdent, __gong__toRawStringLiteral(elementshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.RX = %f", elementshapeIdent, elementshape.RX))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", elementshapeIdent, __gong__toRawStringLiteral(elementshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontWeight = %s", elementshapeIdent, __gong__toRawStringLiteral(elementshape.FontWeight)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", elementshapeIdent, __gong__toRawStringLiteral(elementshape.FontColor)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsLayoutDirectionDifferent = %t", elementshapeIdent, elementshape.IsLayoutDirectionDifferent))
			if elementshape.Element != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elementshape.Element); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elementshape.Element)
				} else {
					targetIdent = strings.Replace(elementshape.Element.GongGetIdentifier(stage), "__models__", "__archimate__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Element = %s", elementshapeIdent, targetIdent))
			}
			if elementshape.ParentElementShape != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elementshape.ParentElementShape); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elementshape.ParentElementShape)
				} else {
					targetIdent = strings.Replace(elementshape.ParentElementShape.GongGetIdentifier(stage), "__models__", "__archimate__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.ParentElementShape = %s", elementshapeIdent, targetIdent))
			}
			if elementshape.ParentGroupShape != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elementshape.ParentGroupShape); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elementshape.ParentGroupShape)
				} else {
					targetIdent = strings.Replace(elementshape.ParentGroupShape.GongGetIdentifier(stage), "__models__", "__archimate__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.ParentGroupShape = %s", elementshapeIdent, targetIdent))
			}
			for _, elem := range elementshape.Properties {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__archimate__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Properties = append(%s.Properties, %s)", elementshapeIdent, elementshapeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, folder := range __gong__sortStageSetInstances(stage.Folders, stage.Folder_stagedOrder) {
			if stage.IsExternalInstance(folder) {
				continue
			}
			folderIdent := strings.Replace(folder.GongGetIdentifier(stage), "__models__", "__archimate__", 1)
			isInstExported := true
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(folder)
				stage.RecordKnownExport(expIdent, "Folder", folder.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &archimate.Folder{Name: %s}", expIdent, __gong__toRawStringLiteral(folder.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", folderIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&archimate.Folder{Name: %s}).Stage(stage)", folderIdent, __gong__toRawStringLiteral(folder.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", folderIdent, __gong__toRawStringLiteral(folder.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.ArchimateID = %s", folderIdent, __gong__toRawStringLiteral(folder.ArchimateID)))
			if folder.FolderType.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.FolderType = archimate.%s", folderIdent, folder.FolderType.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.FolderType = \"\"", folderIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Documentation = %s", folderIdent, __gong__toRawStringLiteral(folder.Documentation)))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", folderIdent, __gong__toRawStringLiteral(folder.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", folderIdent, folder.IsExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPropertiesNodeExpanded = %t", folderIdent, folder.IsPropertiesNodeExpanded))
			for _, elem := range folder.SubFolders {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__archimate__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.SubFolders = append(%s.SubFolders, %s)", folderIdent, folderIdent, targetIdent))
			}
			for _, elem := range folder.Elements {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__archimate__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Elements = append(%s.Elements, %s)", folderIdent, folderIdent, targetIdent))
			}
			for _, elem := range folder.Relationships {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__archimate__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Relationships = append(%s.Relationships, %s)", folderIdent, folderIdent, targetIdent))
			}
			for _, elem := range folder.Diagrams {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__archimate__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Diagrams = append(%s.Diagrams, %s)", folderIdent, folderIdent, targetIdent))
			}
			for _, elem := range folder.Properties {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__archimate__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Properties = append(%s.Properties, %s)", folderIdent, folderIdent, targetIdent))
			}
			for _, elem := range folder.SubFoldersWhoseNodeIsExpanded {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__archimate__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.SubFoldersWhoseNodeIsExpanded = append(%s.SubFoldersWhoseNodeIsExpanded, %s)", folderIdent, folderIdent, targetIdent))
			}
			for _, elem := range folder.ElementsWhoseNodeIsExpanded {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__archimate__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.ElementsWhoseNodeIsExpanded = append(%s.ElementsWhoseNodeIsExpanded, %s)", folderIdent, folderIdent, targetIdent))
			}
			for _, elem := range folder.RelationshipsWhoseNodeIsExpanded {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__archimate__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.RelationshipsWhoseNodeIsExpanded = append(%s.RelationshipsWhoseNodeIsExpanded, %s)", folderIdent, folderIdent, targetIdent))
			}
			for _, elem := range folder.DiagramsWhoseNodeIsExpanded {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__archimate__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.DiagramsWhoseNodeIsExpanded = append(%s.DiagramsWhoseNodeIsExpanded, %s)", folderIdent, folderIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, library := range __gong__sortStageSetInstances(stage.Librarys, stage.Library_stagedOrder) {
			if stage.IsExternalInstance(library) {
				continue
			}
			libraryIdent := strings.Replace(library.GongGetIdentifier(stage), "__models__", "__archimate__", 1)
			isInstExported := stage.IsForcedExportInstance(library)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(library)
				stage.RecordKnownExport(expIdent, "Library", library.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &archimate.Library{Name: %s}", expIdent, __gong__toRawStringLiteral(library.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", libraryIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&archimate.Library{Name: %s}).Stage(stage)", libraryIdent, __gong__toRawStringLiteral(library.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", libraryIdent, __gong__toRawStringLiteral(library.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.ArchimateID = %s", libraryIdent, __gong__toRawStringLiteral(library.ArchimateID)))
			values.WriteString(fmt.Sprintf("\n\t%s.Version = %s", libraryIdent, __gong__toRawStringLiteral(library.Version)))
			values.WriteString(fmt.Sprintf("\n\t%s.Purpose = %s", libraryIdent, __gong__toRawStringLiteral(library.Purpose)))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", libraryIdent, __gong__toRawStringLiteral(library.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", libraryIdent, library.IsExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsRootLibrary = %t", libraryIdent, library.IsRootLibrary))
			values.WriteString(fmt.Sprintf("\n\t%s.NbPixPerCharacter = %f", libraryIdent, library.NbPixPerCharacter))
			values.WriteString(fmt.Sprintf("\n\t%s.LogoSVGFile = %s", libraryIdent, __gong__toRawStringLiteral(library.LogoSVGFile)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsSubLibrariesNodeExpanded = %t", libraryIdent, library.IsSubLibrariesNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsFoldersNodeExpanded = %t", libraryIdent, library.IsFoldersNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsElementsNodeExpanded = %t", libraryIdent, library.IsElementsNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsRelationshipsNodeExpanded = %t", libraryIdent, library.IsRelationshipsNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsDiagramsNodeExpanded = %t", libraryIdent, library.IsDiagramsNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPropertiesNodeExpanded = %t", libraryIdent, library.IsPropertiesNodeExpanded))
			for _, elem := range library.SubLibraries {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__archimate__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.SubLibraries = append(%s.SubLibraries, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.Folders {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__archimate__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Folders = append(%s.Folders, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.Elements {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__archimate__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Elements = append(%s.Elements, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.Relationships {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__archimate__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Relationships = append(%s.Relationships, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.Diagrams {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__archimate__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Diagrams = append(%s.Diagrams, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.Properties {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__archimate__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Properties = append(%s.Properties, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.SubLibrariesWhoseNodeIsExpanded {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__archimate__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.SubLibrariesWhoseNodeIsExpanded = append(%s.SubLibrariesWhoseNodeIsExpanded, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.FoldersWhoseNodeIsExpanded {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__archimate__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.FoldersWhoseNodeIsExpanded = append(%s.FoldersWhoseNodeIsExpanded, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.ElementsWhoseNodeIsExpanded {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__archimate__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.ElementsWhoseNodeIsExpanded = append(%s.ElementsWhoseNodeIsExpanded, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.RelationshipsWhoseNodeIsExpanded {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__archimate__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.RelationshipsWhoseNodeIsExpanded = append(%s.RelationshipsWhoseNodeIsExpanded, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.DiagramsWhoseNodeIsExpanded {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__archimate__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.DiagramsWhoseNodeIsExpanded = append(%s.DiagramsWhoseNodeIsExpanded, %s)", libraryIdent, libraryIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, property := range __gong__sortStageSetInstances(stage.Propertys, stage.Property_stagedOrder) {
			if stage.IsExternalInstance(property) {
				continue
			}
			propertyIdent := strings.Replace(property.GongGetIdentifier(stage), "__models__", "__archimate__", 1)
			isInstExported := true
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(property)
				stage.RecordKnownExport(expIdent, "Property", property.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &archimate.Property{Name: %s}", expIdent, __gong__toRawStringLiteral(property.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", propertyIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&archimate.Property{Name: %s}).Stage(stage)", propertyIdent, __gong__toRawStringLiteral(property.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", propertyIdent, __gong__toRawStringLiteral(property.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Value = %s", propertyIdent, __gong__toRawStringLiteral(property.Value)))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", propertyIdent, __gong__toRawStringLiteral(property.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", propertyIdent, property.IsExpanded))
		}
	}
	if stage != nil {
		for _, relationship := range __gong__sortStageSetInstances(stage.Relationships, stage.Relationship_stagedOrder) {
			if stage.IsExternalInstance(relationship) {
				continue
			}
			relationshipIdent := strings.Replace(relationship.GongGetIdentifier(stage), "__models__", "__archimate__", 1)
			isInstExported := true
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(relationship)
				stage.RecordKnownExport(expIdent, "Relationship", relationship.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &archimate.Relationship{Name: %s}", expIdent, __gong__toRawStringLiteral(relationship.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", relationshipIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&archimate.Relationship{Name: %s}).Stage(stage)", relationshipIdent, __gong__toRawStringLiteral(relationship.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", relationshipIdent, __gong__toRawStringLiteral(relationship.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.ArchimateID = %s", relationshipIdent, __gong__toRawStringLiteral(relationship.ArchimateID)))
			if relationship.RelationshipType.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.RelationshipType = archimate.%s", relationshipIdent, relationship.RelationshipType.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.RelationshipType = \"\"", relationshipIdent))
			}
			if relationship.AccessType.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.AccessType = archimate.%s", relationshipIdent, relationship.AccessType.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.AccessType = \"\"", relationshipIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.InfluenceStrength = %s", relationshipIdent, __gong__toRawStringLiteral(relationship.InfluenceStrength)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsDirected = %t", relationshipIdent, relationship.IsDirected))
			values.WriteString(fmt.Sprintf("\n\t%s.Specialization = %s", relationshipIdent, __gong__toRawStringLiteral(relationship.Specialization)))
			values.WriteString(fmt.Sprintf("\n\t%s.Documentation = %s", relationshipIdent, __gong__toRawStringLiteral(relationship.Documentation)))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", relationshipIdent, __gong__toRawStringLiteral(relationship.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", relationshipIdent, relationship.IsExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPropertiesNodeExpanded = %t", relationshipIdent, relationship.IsPropertiesNodeExpanded))
			if relationship.Source != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(relationship.Source); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(relationship.Source)
				} else {
					targetIdent = strings.Replace(relationship.Source.GongGetIdentifier(stage), "__models__", "__archimate__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Source = %s", relationshipIdent, targetIdent))
			}
			if relationship.Target != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(relationship.Target); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(relationship.Target)
				} else {
					targetIdent = strings.Replace(relationship.Target.GongGetIdentifier(stage), "__models__", "__archimate__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Target = %s", relationshipIdent, targetIdent))
			}
			if relationship.SourceRelationship != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(relationship.SourceRelationship); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(relationship.SourceRelationship)
				} else {
					targetIdent = strings.Replace(relationship.SourceRelationship.GongGetIdentifier(stage), "__models__", "__archimate__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.SourceRelationship = %s", relationshipIdent, targetIdent))
			}
			if relationship.TargetRelationship != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(relationship.TargetRelationship); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(relationship.TargetRelationship)
				} else {
					targetIdent = strings.Replace(relationship.TargetRelationship.GongGetIdentifier(stage), "__models__", "__archimate__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.TargetRelationship = %s", relationshipIdent, targetIdent))
			}
			for _, elem := range relationship.Properties {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__archimate__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Properties = append(%s.Properties, %s)", relationshipIdent, relationshipIdent, targetIdent))
			}
		}
	}
	validLocalStructs := map[string]bool{"ArchimateElement": true, "ConnectionShape": true, "ControlPointShape": true, "Diagram": true, "DiagramGroupShape": true, "DiagramNoteShape": true, "ElementShape": true, "Folder": true, "Library": true, "Property": true, "Relationship": true}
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
			exportedVars.WriteString(fmt.Sprintf("\n// Deprecated: unstaged\nvar %s *archimate.%s = nil", ke.ExportIdent, ke.StructName))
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

	archimate "github.com/fullstack-lang/gong/dsm/archimate/go/models"%s%s
)

var (
	_ time.Time
	_ = slices.Index[[]int, int]

	_ *archimate.Stage
)%s%s

// StageArchimate stages objects into stage
func StageArchimate(stage *archimate.Stage) {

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
func (archimateelement *ArchimateElement) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := archimateelement.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", archimateelement.Name)
	case "ArchimateID":
		res = __gong__marshallString(ident, "ArchimateID", archimateelement.ArchimateID)
	case "Layer":
		res = __gong__marshallEnumString(ident, "Layer", archimateelement.Layer.ToCodeString())
	case "ElementType":
		res = __gong__marshallEnumString(ident, "ElementType", archimateelement.ElementType.ToCodeString())
	case "JunctionType":
		res = __gong__marshallEnumString(ident, "JunctionType", archimateelement.JunctionType.ToCodeString())
	case "Specialization":
		res = __gong__marshallString(ident, "Specialization", archimateelement.Specialization)
	case "Documentation":
		res = __gong__marshallString(ident, "Documentation", archimateelement.Documentation)
	case "ComputedPrefix":
		res = __gong__marshallString(ident, "ComputedPrefix", archimateelement.ComputedPrefix)
	case "IsExpanded":
		res = __gong__marshallBool(ident, "IsExpanded", archimateelement.IsExpanded)
	case "IsPropertiesNodeExpanded":
		res = __gong__marshallBool(ident, "IsPropertiesNodeExpanded", archimateelement.IsPropertiesNodeExpanded)

	case "Properties":
		var sb strings.Builder
		for _, _property := range archimateelement.Properties {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Properties", _property.GongGetIdentifier(stage)))
		}
		res = sb.String()
	default:
		log.Panicf("Unknown field %s for Gongstruct ArchimateElement", fieldName)
	}
	return
}

func (connectionshape *ConnectionShape) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := connectionshape.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", connectionshape.Name)
	case "ArchimateID":
		res = __gong__marshallString(ident, "ArchimateID", connectionshape.ArchimateID)
	case "Label":
		res = __gong__marshallString(ident, "Label", connectionshape.Label)
	case "Documentation":
		res = __gong__marshallString(ident, "Documentation", connectionshape.Documentation)
	case "IsOrthogonal":
		res = __gong__marshallBool(ident, "IsOrthogonal", connectionshape.IsOrthogonal)
	case "LineStyle":
		res = __gong__marshallInt(ident, "LineStyle", connectionshape.LineStyle)
	case "TextPosition":
		res = __gong__marshallInt(ident, "TextPosition", connectionshape.TextPosition)
	case "StartRatio":
		res = __gong__marshallFloat(ident, "StartRatio", connectionshape.StartRatio)
	case "EndRatio":
		res = __gong__marshallFloat(ident, "EndRatio", connectionshape.EndRatio)
	case "StartOrientation":
		res = __gong__marshallEnumString(ident, "StartOrientation", connectionshape.StartOrientation.ToCodeString())
	case "EndOrientation":
		res = __gong__marshallEnumString(ident, "EndOrientation", connectionshape.EndOrientation.ToCodeString())
	case "CornerOffsetRatio":
		res = __gong__marshallFloat(ident, "CornerOffsetRatio", connectionshape.CornerOffsetRatio)
	case "IsHidden":
		res = __gong__marshallBool(ident, "IsHidden", connectionshape.IsHidden)
	case "IsPresentationOverridden":
		res = __gong__marshallBool(ident, "IsPresentationOverridden", connectionshape.IsPresentationOverridden)
	case "Stroke":
		res = __gong__marshallString(ident, "Stroke", connectionshape.Stroke)
	case "StrokeWidth":
		res = __gong__marshallFloat(ident, "StrokeWidth", connectionshape.StrokeWidth)
	case "StrokeOpacity":
		res = __gong__marshallFloat(ident, "StrokeOpacity", connectionshape.StrokeOpacity)
	case "StrokeDashArray":
		res = __gong__marshallString(ident, "StrokeDashArray", connectionshape.StrokeDashArray)
	case "FontSize":
		res = __gong__marshallString(ident, "FontSize", connectionshape.FontSize)
	case "FontColor":
		res = __gong__marshallString(ident, "FontColor", connectionshape.FontColor)

	case "Relationship":
		if connectionshape.Relationship != nil {
			res = __gong__marshallPointer(ident, "Relationship", connectionshape.Relationship.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "Relationship", "nil")
		}
	case "SourceElementShape":
		if connectionshape.SourceElementShape != nil {
			res = __gong__marshallPointer(ident, "SourceElementShape", connectionshape.SourceElementShape.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "SourceElementShape", "nil")
		}
	case "TargetElementShape":
		if connectionshape.TargetElementShape != nil {
			res = __gong__marshallPointer(ident, "TargetElementShape", connectionshape.TargetElementShape.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "TargetElementShape", "nil")
		}
	case "SourceGroupShape":
		if connectionshape.SourceGroupShape != nil {
			res = __gong__marshallPointer(ident, "SourceGroupShape", connectionshape.SourceGroupShape.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "SourceGroupShape", "nil")
		}
	case "TargetGroupShape":
		if connectionshape.TargetGroupShape != nil {
			res = __gong__marshallPointer(ident, "TargetGroupShape", connectionshape.TargetGroupShape.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "TargetGroupShape", "nil")
		}
	case "SourceNoteShape":
		if connectionshape.SourceNoteShape != nil {
			res = __gong__marshallPointer(ident, "SourceNoteShape", connectionshape.SourceNoteShape.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "SourceNoteShape", "nil")
		}
	case "TargetNoteShape":
		if connectionshape.TargetNoteShape != nil {
			res = __gong__marshallPointer(ident, "TargetNoteShape", connectionshape.TargetNoteShape.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "TargetNoteShape", "nil")
		}
	case "SourceConnectionShape":
		if connectionshape.SourceConnectionShape != nil {
			res = __gong__marshallPointer(ident, "SourceConnectionShape", connectionshape.SourceConnectionShape.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "SourceConnectionShape", "nil")
		}
	case "TargetConnectionShape":
		if connectionshape.TargetConnectionShape != nil {
			res = __gong__marshallPointer(ident, "TargetConnectionShape", connectionshape.TargetConnectionShape.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "TargetConnectionShape", "nil")
		}
	case "ControlPointShapes":
		var sb strings.Builder
		for _, _controlpointshape := range connectionshape.ControlPointShapes {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "ControlPointShapes", _controlpointshape.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "Properties":
		var sb strings.Builder
		for _, _property := range connectionshape.Properties {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Properties", _property.GongGetIdentifier(stage)))
		}
		res = sb.String()
	default:
		log.Panicf("Unknown field %s for Gongstruct ConnectionShape", fieldName)
	}
	return
}

func (controlpointshape *ControlPointShape) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := controlpointshape.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", controlpointshape.Name)
	case "AbsX":
		res = __gong__marshallFloat(ident, "AbsX", controlpointshape.AbsX)
	case "AbsY":
		res = __gong__marshallFloat(ident, "AbsY", controlpointshape.AbsY)
	case "HasAbsCoords":
		res = __gong__marshallBool(ident, "HasAbsCoords", controlpointshape.HasAbsCoords)
	case "X_Relative":
		res = __gong__marshallFloat(ident, "X_Relative", controlpointshape.X_Relative)
	case "Y_Relative":
		res = __gong__marshallFloat(ident, "Y_Relative", controlpointshape.Y_Relative)
	case "IsStartShapeTheClosestShape":
		res = __gong__marshallBool(ident, "IsStartShapeTheClosestShape", controlpointshape.IsStartShapeTheClosestShape)

	default:
		log.Panicf("Unknown field %s for Gongstruct ControlPointShape", fieldName)
	}
	return
}

func (diagram *Diagram) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := diagram.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", diagram.Name)
	case "ArchimateID":
		res = __gong__marshallString(ident, "ArchimateID", diagram.ArchimateID)
	case "DiagramKind":
		res = __gong__marshallEnumString(ident, "DiagramKind", diagram.DiagramKind.ToCodeString())
	case "Viewpoint":
		res = __gong__marshallEnumString(ident, "Viewpoint", diagram.Viewpoint.ToCodeString())
	case "ConnectionRouterType":
		res = __gong__marshallString(ident, "ConnectionRouterType", diagram.ConnectionRouterType)
	case "Background":
		res = __gong__marshallInt(ident, "Background", diagram.Background)
	case "Documentation":
		res = __gong__marshallString(ident, "Documentation", diagram.Documentation)
	case "ComputedPrefix":
		res = __gong__marshallString(ident, "ComputedPrefix", diagram.ComputedPrefix)
	case "IsExpanded":
		res = __gong__marshallBool(ident, "IsExpanded", diagram.IsExpanded)
	case "IsChecked":
		res = __gong__marshallBool(ident, "IsChecked", diagram.IsChecked)
	case "IsEditable_":
		res = __gong__marshallBool(ident, "IsEditable_", diagram.IsEditable_)
	case "IsShowPrefix":
		res = __gong__marshallBool(ident, "IsShowPrefix", diagram.IsShowPrefix)
	case "IsInAutoLayoutMode":
		res = __gong__marshallBool(ident, "IsInAutoLayoutMode", diagram.IsInAutoLayoutMode)
	case "Width":
		res = __gong__marshallFloat(ident, "Width", diagram.Width)
	case "Height":
		res = __gong__marshallFloat(ident, "Height", diagram.Height)
	case "DefaultBoxWidth":
		res = __gong__marshallFloat(ident, "DefaultBoxWidth", diagram.DefaultBoxWidth)
	case "DefaultBoxHeigth":
		res = __gong__marshallFloat(ident, "DefaultBoxHeigth", diagram.DefaultBoxHeigth)
	case "IsStrategyNodeExpanded":
		res = __gong__marshallBool(ident, "IsStrategyNodeExpanded", diagram.IsStrategyNodeExpanded)
	case "IsBusinessNodeExpanded":
		res = __gong__marshallBool(ident, "IsBusinessNodeExpanded", diagram.IsBusinessNodeExpanded)
	case "IsApplicationNodeExpanded":
		res = __gong__marshallBool(ident, "IsApplicationNodeExpanded", diagram.IsApplicationNodeExpanded)
	case "IsTechnologyNodeExpanded":
		res = __gong__marshallBool(ident, "IsTechnologyNodeExpanded", diagram.IsTechnologyNodeExpanded)
	case "IsPhysicalNodeExpanded":
		res = __gong__marshallBool(ident, "IsPhysicalNodeExpanded", diagram.IsPhysicalNodeExpanded)
	case "IsMotivationNodeExpanded":
		res = __gong__marshallBool(ident, "IsMotivationNodeExpanded", diagram.IsMotivationNodeExpanded)
	case "IsImplementationNodeExpanded":
		res = __gong__marshallBool(ident, "IsImplementationNodeExpanded", diagram.IsImplementationNodeExpanded)
	case "IsOtherNodeExpanded":
		res = __gong__marshallBool(ident, "IsOtherNodeExpanded", diagram.IsOtherNodeExpanded)
	case "IsRelationshipsNodeExpanded":
		res = __gong__marshallBool(ident, "IsRelationshipsNodeExpanded", diagram.IsRelationshipsNodeExpanded)
	case "IsAnnotationsNodeExpanded":
		res = __gong__marshallBool(ident, "IsAnnotationsNodeExpanded", diagram.IsAnnotationsNodeExpanded)

	case "Properties":
		var sb strings.Builder
		for _, _property := range diagram.Properties {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Properties", _property.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "Elements":
		var sb strings.Builder
		for _, _archimateelement := range diagram.Elements {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Elements", _archimateelement.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "Element_Shapes":
		var sb strings.Builder
		for _, _elementshape := range diagram.Element_Shapes {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Element_Shapes", _elementshape.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "Group_Shapes":
		var sb strings.Builder
		for _, _diagramgroupshape := range diagram.Group_Shapes {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Group_Shapes", _diagramgroupshape.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "Note_Shapes":
		var sb strings.Builder
		for _, _diagramnoteshape := range diagram.Note_Shapes {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Note_Shapes", _diagramnoteshape.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "Relationships":
		var sb strings.Builder
		for _, _relationship := range diagram.Relationships {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Relationships", _relationship.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "Connection_Shapes":
		var sb strings.Builder
		for _, _connectionshape := range diagram.Connection_Shapes {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Connection_Shapes", _connectionshape.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "ElementsWhoseNodeIsExpanded":
		var sb strings.Builder
		for _, _archimateelement := range diagram.ElementsWhoseNodeIsExpanded {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "ElementsWhoseNodeIsExpanded", _archimateelement.GongGetIdentifier(stage)))
		}
		res = sb.String()
	default:
		log.Panicf("Unknown field %s for Gongstruct Diagram", fieldName)
	}
	return
}

func (diagramgroupshape *DiagramGroupShape) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := diagramgroupshape.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", diagramgroupshape.Name)
	case "ArchimateID":
		res = __gong__marshallString(ident, "ArchimateID", diagramgroupshape.ArchimateID)
	case "Label":
		res = __gong__marshallString(ident, "Label", diagramgroupshape.Label)
	case "Documentation":
		res = __gong__marshallString(ident, "Documentation", diagramgroupshape.Documentation)
	case "BorderType":
		res = __gong__marshallInt(ident, "BorderType", diagramgroupshape.BorderType)
	case "TextAlignment":
		res = __gong__marshallInt(ident, "TextAlignment", diagramgroupshape.TextAlignment)
	case "TextPosition":
		res = __gong__marshallInt(ident, "TextPosition", diagramgroupshape.TextPosition)
	case "IsLocked":
		res = __gong__marshallBool(ident, "IsLocked", diagramgroupshape.IsLocked)
	case "X":
		res = __gong__marshallFloat(ident, "X", diagramgroupshape.X)
	case "Y":
		res = __gong__marshallFloat(ident, "Y", diagramgroupshape.Y)
	case "Width":
		res = __gong__marshallFloat(ident, "Width", diagramgroupshape.Width)
	case "Height":
		res = __gong__marshallFloat(ident, "Height", diagramgroupshape.Height)
	case "IsHidden":
		res = __gong__marshallBool(ident, "IsHidden", diagramgroupshape.IsHidden)
	case "IsPresentationOverridden":
		res = __gong__marshallBool(ident, "IsPresentationOverridden", diagramgroupshape.IsPresentationOverridden)
	case "Color":
		res = __gong__marshallString(ident, "Color", diagramgroupshape.Color)
	case "FillOpacity":
		res = __gong__marshallFloat(ident, "FillOpacity", diagramgroupshape.FillOpacity)
	case "Stroke":
		res = __gong__marshallString(ident, "Stroke", diagramgroupshape.Stroke)
	case "StrokeWidth":
		res = __gong__marshallFloat(ident, "StrokeWidth", diagramgroupshape.StrokeWidth)
	case "StrokeOpacity":
		res = __gong__marshallFloat(ident, "StrokeOpacity", diagramgroupshape.StrokeOpacity)
	case "StrokeDashArray":
		res = __gong__marshallString(ident, "StrokeDashArray", diagramgroupshape.StrokeDashArray)
	case "RX":
		res = __gong__marshallFloat(ident, "RX", diagramgroupshape.RX)
	case "FontSize":
		res = __gong__marshallString(ident, "FontSize", diagramgroupshape.FontSize)
	case "FontWeight":
		res = __gong__marshallString(ident, "FontWeight", diagramgroupshape.FontWeight)
	case "FontColor":
		res = __gong__marshallString(ident, "FontColor", diagramgroupshape.FontColor)

	case "ParentGroupShape":
		if diagramgroupshape.ParentGroupShape != nil {
			res = __gong__marshallPointer(ident, "ParentGroupShape", diagramgroupshape.ParentGroupShape.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "ParentGroupShape", "nil")
		}
	case "ParentElementShape":
		if diagramgroupshape.ParentElementShape != nil {
			res = __gong__marshallPointer(ident, "ParentElementShape", diagramgroupshape.ParentElementShape.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "ParentElementShape", "nil")
		}
	case "Properties":
		var sb strings.Builder
		for _, _property := range diagramgroupshape.Properties {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Properties", _property.GongGetIdentifier(stage)))
		}
		res = sb.String()
	default:
		log.Panicf("Unknown field %s for Gongstruct DiagramGroupShape", fieldName)
	}
	return
}

func (diagramnoteshape *DiagramNoteShape) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := diagramnoteshape.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", diagramnoteshape.Name)
	case "ArchimateID":
		res = __gong__marshallString(ident, "ArchimateID", diagramnoteshape.ArchimateID)
	case "VisualKind":
		res = __gong__marshallEnumString(ident, "VisualKind", diagramnoteshape.VisualKind.ToCodeString())
	case "Content":
		res = __gong__marshallString(ident, "Content", diagramnoteshape.Content)
	case "Notes":
		res = __gong__marshallString(ident, "Notes", diagramnoteshape.Notes)
	case "BorderType":
		res = __gong__marshallInt(ident, "BorderType", diagramnoteshape.BorderType)
	case "TextAlignment":
		res = __gong__marshallInt(ident, "TextAlignment", diagramnoteshape.TextAlignment)
	case "TextPosition":
		res = __gong__marshallInt(ident, "TextPosition", diagramnoteshape.TextPosition)
	case "IsLocked":
		res = __gong__marshallBool(ident, "IsLocked", diagramnoteshape.IsLocked)
	case "ImagePath":
		res = __gong__marshallString(ident, "ImagePath", diagramnoteshape.ImagePath)
	case "X":
		res = __gong__marshallFloat(ident, "X", diagramnoteshape.X)
	case "Y":
		res = __gong__marshallFloat(ident, "Y", diagramnoteshape.Y)
	case "Width":
		res = __gong__marshallFloat(ident, "Width", diagramnoteshape.Width)
	case "Height":
		res = __gong__marshallFloat(ident, "Height", diagramnoteshape.Height)
	case "IsHidden":
		res = __gong__marshallBool(ident, "IsHidden", diagramnoteshape.IsHidden)
	case "IsPresentationOverridden":
		res = __gong__marshallBool(ident, "IsPresentationOverridden", diagramnoteshape.IsPresentationOverridden)
	case "Color":
		res = __gong__marshallString(ident, "Color", diagramnoteshape.Color)
	case "FillOpacity":
		res = __gong__marshallFloat(ident, "FillOpacity", diagramnoteshape.FillOpacity)
	case "Stroke":
		res = __gong__marshallString(ident, "Stroke", diagramnoteshape.Stroke)
	case "StrokeWidth":
		res = __gong__marshallFloat(ident, "StrokeWidth", diagramnoteshape.StrokeWidth)
	case "StrokeOpacity":
		res = __gong__marshallFloat(ident, "StrokeOpacity", diagramnoteshape.StrokeOpacity)
	case "StrokeDashArray":
		res = __gong__marshallString(ident, "StrokeDashArray", diagramnoteshape.StrokeDashArray)
	case "RX":
		res = __gong__marshallFloat(ident, "RX", diagramnoteshape.RX)
	case "FontSize":
		res = __gong__marshallString(ident, "FontSize", diagramnoteshape.FontSize)
	case "FontWeight":
		res = __gong__marshallString(ident, "FontWeight", diagramnoteshape.FontWeight)
	case "FontColor":
		res = __gong__marshallString(ident, "FontColor", diagramnoteshape.FontColor)

	case "ReferencedDiagram":
		if diagramnoteshape.ReferencedDiagram != nil {
			res = __gong__marshallPointer(ident, "ReferencedDiagram", diagramnoteshape.ReferencedDiagram.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "ReferencedDiagram", "nil")
		}
	case "ParentGroupShape":
		if diagramnoteshape.ParentGroupShape != nil {
			res = __gong__marshallPointer(ident, "ParentGroupShape", diagramnoteshape.ParentGroupShape.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "ParentGroupShape", "nil")
		}
	case "ParentElementShape":
		if diagramnoteshape.ParentElementShape != nil {
			res = __gong__marshallPointer(ident, "ParentElementShape", diagramnoteshape.ParentElementShape.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "ParentElementShape", "nil")
		}
	case "Properties":
		var sb strings.Builder
		for _, _property := range diagramnoteshape.Properties {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Properties", _property.GongGetIdentifier(stage)))
		}
		res = sb.String()
	default:
		log.Panicf("Unknown field %s for Gongstruct DiagramNoteShape", fieldName)
	}
	return
}

func (elementshape *ElementShape) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := elementshape.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", elementshape.Name)
	case "ArchimateID":
		res = __gong__marshallString(ident, "ArchimateID", elementshape.ArchimateID)
	case "TextAlignment":
		res = __gong__marshallInt(ident, "TextAlignment", elementshape.TextAlignment)
	case "TextPosition":
		res = __gong__marshallInt(ident, "TextPosition", elementshape.TextPosition)
	case "FigureType":
		res = __gong__marshallInt(ident, "FigureType", elementshape.FigureType)
	case "X":
		res = __gong__marshallFloat(ident, "X", elementshape.X)
	case "Y":
		res = __gong__marshallFloat(ident, "Y", elementshape.Y)
	case "Width":
		res = __gong__marshallFloat(ident, "Width", elementshape.Width)
	case "Height":
		res = __gong__marshallFloat(ident, "Height", elementshape.Height)
	case "IsHidden":
		res = __gong__marshallBool(ident, "IsHidden", elementshape.IsHidden)
	case "IsPresentationOverridden":
		res = __gong__marshallBool(ident, "IsPresentationOverridden", elementshape.IsPresentationOverridden)
	case "Color":
		res = __gong__marshallString(ident, "Color", elementshape.Color)
	case "FillOpacity":
		res = __gong__marshallFloat(ident, "FillOpacity", elementshape.FillOpacity)
	case "Stroke":
		res = __gong__marshallString(ident, "Stroke", elementshape.Stroke)
	case "StrokeWidth":
		res = __gong__marshallFloat(ident, "StrokeWidth", elementshape.StrokeWidth)
	case "StrokeOpacity":
		res = __gong__marshallFloat(ident, "StrokeOpacity", elementshape.StrokeOpacity)
	case "StrokeDashArray":
		res = __gong__marshallString(ident, "StrokeDashArray", elementshape.StrokeDashArray)
	case "RX":
		res = __gong__marshallFloat(ident, "RX", elementshape.RX)
	case "FontSize":
		res = __gong__marshallString(ident, "FontSize", elementshape.FontSize)
	case "FontWeight":
		res = __gong__marshallString(ident, "FontWeight", elementshape.FontWeight)
	case "FontColor":
		res = __gong__marshallString(ident, "FontColor", elementshape.FontColor)
	case "IsLayoutDirectionDifferent":
		res = __gong__marshallBool(ident, "IsLayoutDirectionDifferent", elementshape.IsLayoutDirectionDifferent)

	case "Element":
		if elementshape.Element != nil {
			res = __gong__marshallPointer(ident, "Element", elementshape.Element.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "Element", "nil")
		}
	case "ParentElementShape":
		if elementshape.ParentElementShape != nil {
			res = __gong__marshallPointer(ident, "ParentElementShape", elementshape.ParentElementShape.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "ParentElementShape", "nil")
		}
	case "ParentGroupShape":
		if elementshape.ParentGroupShape != nil {
			res = __gong__marshallPointer(ident, "ParentGroupShape", elementshape.ParentGroupShape.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "ParentGroupShape", "nil")
		}
	case "Properties":
		var sb strings.Builder
		for _, _property := range elementshape.Properties {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Properties", _property.GongGetIdentifier(stage)))
		}
		res = sb.String()
	default:
		log.Panicf("Unknown field %s for Gongstruct ElementShape", fieldName)
	}
	return
}

func (folder *Folder) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := folder.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", folder.Name)
	case "ArchimateID":
		res = __gong__marshallString(ident, "ArchimateID", folder.ArchimateID)
	case "FolderType":
		res = __gong__marshallEnumString(ident, "FolderType", folder.FolderType.ToCodeString())
	case "Documentation":
		res = __gong__marshallString(ident, "Documentation", folder.Documentation)
	case "ComputedPrefix":
		res = __gong__marshallString(ident, "ComputedPrefix", folder.ComputedPrefix)
	case "IsExpanded":
		res = __gong__marshallBool(ident, "IsExpanded", folder.IsExpanded)
	case "IsPropertiesNodeExpanded":
		res = __gong__marshallBool(ident, "IsPropertiesNodeExpanded", folder.IsPropertiesNodeExpanded)

	case "SubFolders":
		var sb strings.Builder
		for _, _folder := range folder.SubFolders {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "SubFolders", _folder.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "Elements":
		var sb strings.Builder
		for _, _archimateelement := range folder.Elements {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Elements", _archimateelement.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "Relationships":
		var sb strings.Builder
		for _, _relationship := range folder.Relationships {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Relationships", _relationship.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "Diagrams":
		var sb strings.Builder
		for _, _diagram := range folder.Diagrams {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Diagrams", _diagram.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "Properties":
		var sb strings.Builder
		for _, _property := range folder.Properties {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Properties", _property.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "SubFoldersWhoseNodeIsExpanded":
		var sb strings.Builder
		for _, _folder := range folder.SubFoldersWhoseNodeIsExpanded {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "SubFoldersWhoseNodeIsExpanded", _folder.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "ElementsWhoseNodeIsExpanded":
		var sb strings.Builder
		for _, _archimateelement := range folder.ElementsWhoseNodeIsExpanded {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "ElementsWhoseNodeIsExpanded", _archimateelement.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "RelationshipsWhoseNodeIsExpanded":
		var sb strings.Builder
		for _, _relationship := range folder.RelationshipsWhoseNodeIsExpanded {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "RelationshipsWhoseNodeIsExpanded", _relationship.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "DiagramsWhoseNodeIsExpanded":
		var sb strings.Builder
		for _, _diagram := range folder.DiagramsWhoseNodeIsExpanded {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "DiagramsWhoseNodeIsExpanded", _diagram.GongGetIdentifier(stage)))
		}
		res = sb.String()
	default:
		log.Panicf("Unknown field %s for Gongstruct Folder", fieldName)
	}
	return
}

func (library *Library) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := library.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", library.Name)
	case "ArchimateID":
		res = __gong__marshallString(ident, "ArchimateID", library.ArchimateID)
	case "Version":
		res = __gong__marshallString(ident, "Version", library.Version)
	case "Purpose":
		res = __gong__marshallString(ident, "Purpose", library.Purpose)
	case "ComputedPrefix":
		res = __gong__marshallString(ident, "ComputedPrefix", library.ComputedPrefix)
	case "IsExpanded":
		res = __gong__marshallBool(ident, "IsExpanded", library.IsExpanded)
	case "IsRootLibrary":
		res = __gong__marshallBool(ident, "IsRootLibrary", library.IsRootLibrary)
	case "NbPixPerCharacter":
		res = __gong__marshallFloat(ident, "NbPixPerCharacter", library.NbPixPerCharacter)
	case "LogoSVGFile":
		res = __gong__marshallString(ident, "LogoSVGFile", library.LogoSVGFile)
	case "IsSubLibrariesNodeExpanded":
		res = __gong__marshallBool(ident, "IsSubLibrariesNodeExpanded", library.IsSubLibrariesNodeExpanded)
	case "IsFoldersNodeExpanded":
		res = __gong__marshallBool(ident, "IsFoldersNodeExpanded", library.IsFoldersNodeExpanded)
	case "IsElementsNodeExpanded":
		res = __gong__marshallBool(ident, "IsElementsNodeExpanded", library.IsElementsNodeExpanded)
	case "IsRelationshipsNodeExpanded":
		res = __gong__marshallBool(ident, "IsRelationshipsNodeExpanded", library.IsRelationshipsNodeExpanded)
	case "IsDiagramsNodeExpanded":
		res = __gong__marshallBool(ident, "IsDiagramsNodeExpanded", library.IsDiagramsNodeExpanded)
	case "IsPropertiesNodeExpanded":
		res = __gong__marshallBool(ident, "IsPropertiesNodeExpanded", library.IsPropertiesNodeExpanded)

	case "SubLibraries":
		var sb strings.Builder
		for _, _library := range library.SubLibraries {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "SubLibraries", _library.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "Folders":
		var sb strings.Builder
		for _, _folder := range library.Folders {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Folders", _folder.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "Elements":
		var sb strings.Builder
		for _, _archimateelement := range library.Elements {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Elements", _archimateelement.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "Relationships":
		var sb strings.Builder
		for _, _relationship := range library.Relationships {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Relationships", _relationship.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "Diagrams":
		var sb strings.Builder
		for _, _diagram := range library.Diagrams {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Diagrams", _diagram.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "Properties":
		var sb strings.Builder
		for _, _property := range library.Properties {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Properties", _property.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "SubLibrariesWhoseNodeIsExpanded":
		var sb strings.Builder
		for _, _library := range library.SubLibrariesWhoseNodeIsExpanded {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "SubLibrariesWhoseNodeIsExpanded", _library.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "FoldersWhoseNodeIsExpanded":
		var sb strings.Builder
		for _, _folder := range library.FoldersWhoseNodeIsExpanded {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "FoldersWhoseNodeIsExpanded", _folder.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "ElementsWhoseNodeIsExpanded":
		var sb strings.Builder
		for _, _archimateelement := range library.ElementsWhoseNodeIsExpanded {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "ElementsWhoseNodeIsExpanded", _archimateelement.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "RelationshipsWhoseNodeIsExpanded":
		var sb strings.Builder
		for _, _relationship := range library.RelationshipsWhoseNodeIsExpanded {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "RelationshipsWhoseNodeIsExpanded", _relationship.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "DiagramsWhoseNodeIsExpanded":
		var sb strings.Builder
		for _, _diagram := range library.DiagramsWhoseNodeIsExpanded {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "DiagramsWhoseNodeIsExpanded", _diagram.GongGetIdentifier(stage)))
		}
		res = sb.String()
	default:
		log.Panicf("Unknown field %s for Gongstruct Library", fieldName)
	}
	return
}

func (property *Property) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := property.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", property.Name)
	case "Value":
		res = __gong__marshallString(ident, "Value", property.Value)
	case "ComputedPrefix":
		res = __gong__marshallString(ident, "ComputedPrefix", property.ComputedPrefix)
	case "IsExpanded":
		res = __gong__marshallBool(ident, "IsExpanded", property.IsExpanded)

	default:
		log.Panicf("Unknown field %s for Gongstruct Property", fieldName)
	}
	return
}

func (relationship *Relationship) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := relationship.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", relationship.Name)
	case "ArchimateID":
		res = __gong__marshallString(ident, "ArchimateID", relationship.ArchimateID)
	case "RelationshipType":
		res = __gong__marshallEnumString(ident, "RelationshipType", relationship.RelationshipType.ToCodeString())
	case "AccessType":
		res = __gong__marshallEnumString(ident, "AccessType", relationship.AccessType.ToCodeString())
	case "InfluenceStrength":
		res = __gong__marshallString(ident, "InfluenceStrength", relationship.InfluenceStrength)
	case "IsDirected":
		res = __gong__marshallBool(ident, "IsDirected", relationship.IsDirected)
	case "Specialization":
		res = __gong__marshallString(ident, "Specialization", relationship.Specialization)
	case "Documentation":
		res = __gong__marshallString(ident, "Documentation", relationship.Documentation)
	case "ComputedPrefix":
		res = __gong__marshallString(ident, "ComputedPrefix", relationship.ComputedPrefix)
	case "IsExpanded":
		res = __gong__marshallBool(ident, "IsExpanded", relationship.IsExpanded)
	case "IsPropertiesNodeExpanded":
		res = __gong__marshallBool(ident, "IsPropertiesNodeExpanded", relationship.IsPropertiesNodeExpanded)

	case "Source":
		if relationship.Source != nil {
			res = __gong__marshallPointer(ident, "Source", relationship.Source.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "Source", "nil")
		}
	case "Target":
		if relationship.Target != nil {
			res = __gong__marshallPointer(ident, "Target", relationship.Target.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "Target", "nil")
		}
	case "SourceRelationship":
		if relationship.SourceRelationship != nil {
			res = __gong__marshallPointer(ident, "SourceRelationship", relationship.SourceRelationship.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "SourceRelationship", "nil")
		}
	case "TargetRelationship":
		if relationship.TargetRelationship != nil {
			res = __gong__marshallPointer(ident, "TargetRelationship", relationship.TargetRelationship.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "TargetRelationship", "nil")
		}
	case "Properties":
		var sb strings.Builder
		for _, _property := range relationship.Properties {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Properties", _property.GongGetIdentifier(stage)))
		}
		res = sb.String()
	default:
		log.Panicf("Unknown field %s for Gongstruct Relationship", fieldName)
	}
	return
}

// insertion point for marshall all fields methods
func (archimateelement *ArchimateElement) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(archimateelement.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(archimateelement.GongMarshallField(stage, "ArchimateID"))
		initializerStatements.WriteString(archimateelement.GongMarshallField(stage, "Layer"))
		initializerStatements.WriteString(archimateelement.GongMarshallField(stage, "ElementType"))
		initializerStatements.WriteString(archimateelement.GongMarshallField(stage, "JunctionType"))
		initializerStatements.WriteString(archimateelement.GongMarshallField(stage, "Specialization"))
		initializerStatements.WriteString(archimateelement.GongMarshallField(stage, "Documentation"))
		pointersInitializesStatements.WriteString(archimateelement.GongMarshallField(stage, "Properties"))
		initializerStatements.WriteString(archimateelement.GongMarshallField(stage, "ComputedPrefix"))
		initializerStatements.WriteString(archimateelement.GongMarshallField(stage, "IsExpanded"))
		initializerStatements.WriteString(archimateelement.GongMarshallField(stage, "IsPropertiesNodeExpanded"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (connectionshape *ConnectionShape) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(connectionshape.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(connectionshape.GongMarshallField(stage, "ArchimateID"))
		initializerStatements.WriteString(connectionshape.GongMarshallField(stage, "Label"))
		initializerStatements.WriteString(connectionshape.GongMarshallField(stage, "Documentation"))
		pointersInitializesStatements.WriteString(connectionshape.GongMarshallField(stage, "Relationship"))
		pointersInitializesStatements.WriteString(connectionshape.GongMarshallField(stage, "SourceElementShape"))
		pointersInitializesStatements.WriteString(connectionshape.GongMarshallField(stage, "TargetElementShape"))
		pointersInitializesStatements.WriteString(connectionshape.GongMarshallField(stage, "SourceGroupShape"))
		pointersInitializesStatements.WriteString(connectionshape.GongMarshallField(stage, "TargetGroupShape"))
		pointersInitializesStatements.WriteString(connectionshape.GongMarshallField(stage, "SourceNoteShape"))
		pointersInitializesStatements.WriteString(connectionshape.GongMarshallField(stage, "TargetNoteShape"))
		pointersInitializesStatements.WriteString(connectionshape.GongMarshallField(stage, "SourceConnectionShape"))
		pointersInitializesStatements.WriteString(connectionshape.GongMarshallField(stage, "TargetConnectionShape"))
		initializerStatements.WriteString(connectionshape.GongMarshallField(stage, "IsOrthogonal"))
		initializerStatements.WriteString(connectionshape.GongMarshallField(stage, "LineStyle"))
		initializerStatements.WriteString(connectionshape.GongMarshallField(stage, "TextPosition"))
		pointersInitializesStatements.WriteString(connectionshape.GongMarshallField(stage, "ControlPointShapes"))
		pointersInitializesStatements.WriteString(connectionshape.GongMarshallField(stage, "Properties"))
		initializerStatements.WriteString(connectionshape.GongMarshallField(stage, "StartRatio"))
		initializerStatements.WriteString(connectionshape.GongMarshallField(stage, "EndRatio"))
		initializerStatements.WriteString(connectionshape.GongMarshallField(stage, "StartOrientation"))
		initializerStatements.WriteString(connectionshape.GongMarshallField(stage, "EndOrientation"))
		initializerStatements.WriteString(connectionshape.GongMarshallField(stage, "CornerOffsetRatio"))
		initializerStatements.WriteString(connectionshape.GongMarshallField(stage, "IsHidden"))
		initializerStatements.WriteString(connectionshape.GongMarshallField(stage, "IsPresentationOverridden"))
		initializerStatements.WriteString(connectionshape.GongMarshallField(stage, "Stroke"))
		initializerStatements.WriteString(connectionshape.GongMarshallField(stage, "StrokeWidth"))
		initializerStatements.WriteString(connectionshape.GongMarshallField(stage, "StrokeOpacity"))
		initializerStatements.WriteString(connectionshape.GongMarshallField(stage, "StrokeDashArray"))
		initializerStatements.WriteString(connectionshape.GongMarshallField(stage, "FontSize"))
		initializerStatements.WriteString(connectionshape.GongMarshallField(stage, "FontColor"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (controlpointshape *ControlPointShape) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(controlpointshape.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(controlpointshape.GongMarshallField(stage, "AbsX"))
		initializerStatements.WriteString(controlpointshape.GongMarshallField(stage, "AbsY"))
		initializerStatements.WriteString(controlpointshape.GongMarshallField(stage, "HasAbsCoords"))
		initializerStatements.WriteString(controlpointshape.GongMarshallField(stage, "X_Relative"))
		initializerStatements.WriteString(controlpointshape.GongMarshallField(stage, "Y_Relative"))
		initializerStatements.WriteString(controlpointshape.GongMarshallField(stage, "IsStartShapeTheClosestShape"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (diagram *Diagram) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(diagram.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(diagram.GongMarshallField(stage, "ArchimateID"))
		initializerStatements.WriteString(diagram.GongMarshallField(stage, "DiagramKind"))
		initializerStatements.WriteString(diagram.GongMarshallField(stage, "Viewpoint"))
		initializerStatements.WriteString(diagram.GongMarshallField(stage, "ConnectionRouterType"))
		initializerStatements.WriteString(diagram.GongMarshallField(stage, "Background"))
		initializerStatements.WriteString(diagram.GongMarshallField(stage, "Documentation"))
		pointersInitializesStatements.WriteString(diagram.GongMarshallField(stage, "Properties"))
		initializerStatements.WriteString(diagram.GongMarshallField(stage, "ComputedPrefix"))
		initializerStatements.WriteString(diagram.GongMarshallField(stage, "IsExpanded"))
		initializerStatements.WriteString(diagram.GongMarshallField(stage, "IsChecked"))
		initializerStatements.WriteString(diagram.GongMarshallField(stage, "IsEditable_"))
		initializerStatements.WriteString(diagram.GongMarshallField(stage, "IsShowPrefix"))
		initializerStatements.WriteString(diagram.GongMarshallField(stage, "IsInAutoLayoutMode"))
		initializerStatements.WriteString(diagram.GongMarshallField(stage, "Width"))
		initializerStatements.WriteString(diagram.GongMarshallField(stage, "Height"))
		initializerStatements.WriteString(diagram.GongMarshallField(stage, "DefaultBoxWidth"))
		initializerStatements.WriteString(diagram.GongMarshallField(stage, "DefaultBoxHeigth"))
		pointersInitializesStatements.WriteString(diagram.GongMarshallField(stage, "Elements"))
		pointersInitializesStatements.WriteString(diagram.GongMarshallField(stage, "Element_Shapes"))
		pointersInitializesStatements.WriteString(diagram.GongMarshallField(stage, "Group_Shapes"))
		pointersInitializesStatements.WriteString(diagram.GongMarshallField(stage, "Note_Shapes"))
		pointersInitializesStatements.WriteString(diagram.GongMarshallField(stage, "Relationships"))
		pointersInitializesStatements.WriteString(diagram.GongMarshallField(stage, "Connection_Shapes"))
		initializerStatements.WriteString(diagram.GongMarshallField(stage, "IsStrategyNodeExpanded"))
		initializerStatements.WriteString(diagram.GongMarshallField(stage, "IsBusinessNodeExpanded"))
		initializerStatements.WriteString(diagram.GongMarshallField(stage, "IsApplicationNodeExpanded"))
		initializerStatements.WriteString(diagram.GongMarshallField(stage, "IsTechnologyNodeExpanded"))
		initializerStatements.WriteString(diagram.GongMarshallField(stage, "IsPhysicalNodeExpanded"))
		initializerStatements.WriteString(diagram.GongMarshallField(stage, "IsMotivationNodeExpanded"))
		initializerStatements.WriteString(diagram.GongMarshallField(stage, "IsImplementationNodeExpanded"))
		initializerStatements.WriteString(diagram.GongMarshallField(stage, "IsOtherNodeExpanded"))
		initializerStatements.WriteString(diagram.GongMarshallField(stage, "IsRelationshipsNodeExpanded"))
		initializerStatements.WriteString(diagram.GongMarshallField(stage, "IsAnnotationsNodeExpanded"))
		pointersInitializesStatements.WriteString(diagram.GongMarshallField(stage, "ElementsWhoseNodeIsExpanded"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (diagramgroupshape *DiagramGroupShape) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(diagramgroupshape.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(diagramgroupshape.GongMarshallField(stage, "ArchimateID"))
		initializerStatements.WriteString(diagramgroupshape.GongMarshallField(stage, "Label"))
		initializerStatements.WriteString(diagramgroupshape.GongMarshallField(stage, "Documentation"))
		pointersInitializesStatements.WriteString(diagramgroupshape.GongMarshallField(stage, "ParentGroupShape"))
		pointersInitializesStatements.WriteString(diagramgroupshape.GongMarshallField(stage, "ParentElementShape"))
		initializerStatements.WriteString(diagramgroupshape.GongMarshallField(stage, "BorderType"))
		initializerStatements.WriteString(diagramgroupshape.GongMarshallField(stage, "TextAlignment"))
		initializerStatements.WriteString(diagramgroupshape.GongMarshallField(stage, "TextPosition"))
		initializerStatements.WriteString(diagramgroupshape.GongMarshallField(stage, "IsLocked"))
		pointersInitializesStatements.WriteString(diagramgroupshape.GongMarshallField(stage, "Properties"))
		initializerStatements.WriteString(diagramgroupshape.GongMarshallField(stage, "X"))
		initializerStatements.WriteString(diagramgroupshape.GongMarshallField(stage, "Y"))
		initializerStatements.WriteString(diagramgroupshape.GongMarshallField(stage, "Width"))
		initializerStatements.WriteString(diagramgroupshape.GongMarshallField(stage, "Height"))
		initializerStatements.WriteString(diagramgroupshape.GongMarshallField(stage, "IsHidden"))
		initializerStatements.WriteString(diagramgroupshape.GongMarshallField(stage, "IsPresentationOverridden"))
		initializerStatements.WriteString(diagramgroupshape.GongMarshallField(stage, "Color"))
		initializerStatements.WriteString(diagramgroupshape.GongMarshallField(stage, "FillOpacity"))
		initializerStatements.WriteString(diagramgroupshape.GongMarshallField(stage, "Stroke"))
		initializerStatements.WriteString(diagramgroupshape.GongMarshallField(stage, "StrokeWidth"))
		initializerStatements.WriteString(diagramgroupshape.GongMarshallField(stage, "StrokeOpacity"))
		initializerStatements.WriteString(diagramgroupshape.GongMarshallField(stage, "StrokeDashArray"))
		initializerStatements.WriteString(diagramgroupshape.GongMarshallField(stage, "RX"))
		initializerStatements.WriteString(diagramgroupshape.GongMarshallField(stage, "FontSize"))
		initializerStatements.WriteString(diagramgroupshape.GongMarshallField(stage, "FontWeight"))
		initializerStatements.WriteString(diagramgroupshape.GongMarshallField(stage, "FontColor"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (diagramnoteshape *DiagramNoteShape) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(diagramnoteshape.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(diagramnoteshape.GongMarshallField(stage, "ArchimateID"))
		initializerStatements.WriteString(diagramnoteshape.GongMarshallField(stage, "VisualKind"))
		initializerStatements.WriteString(diagramnoteshape.GongMarshallField(stage, "Content"))
		initializerStatements.WriteString(diagramnoteshape.GongMarshallField(stage, "Notes"))
		pointersInitializesStatements.WriteString(diagramnoteshape.GongMarshallField(stage, "ReferencedDiagram"))
		pointersInitializesStatements.WriteString(diagramnoteshape.GongMarshallField(stage, "ParentGroupShape"))
		pointersInitializesStatements.WriteString(diagramnoteshape.GongMarshallField(stage, "ParentElementShape"))
		initializerStatements.WriteString(diagramnoteshape.GongMarshallField(stage, "BorderType"))
		initializerStatements.WriteString(diagramnoteshape.GongMarshallField(stage, "TextAlignment"))
		initializerStatements.WriteString(diagramnoteshape.GongMarshallField(stage, "TextPosition"))
		initializerStatements.WriteString(diagramnoteshape.GongMarshallField(stage, "IsLocked"))
		initializerStatements.WriteString(diagramnoteshape.GongMarshallField(stage, "ImagePath"))
		pointersInitializesStatements.WriteString(diagramnoteshape.GongMarshallField(stage, "Properties"))
		initializerStatements.WriteString(diagramnoteshape.GongMarshallField(stage, "X"))
		initializerStatements.WriteString(diagramnoteshape.GongMarshallField(stage, "Y"))
		initializerStatements.WriteString(diagramnoteshape.GongMarshallField(stage, "Width"))
		initializerStatements.WriteString(diagramnoteshape.GongMarshallField(stage, "Height"))
		initializerStatements.WriteString(diagramnoteshape.GongMarshallField(stage, "IsHidden"))
		initializerStatements.WriteString(diagramnoteshape.GongMarshallField(stage, "IsPresentationOverridden"))
		initializerStatements.WriteString(diagramnoteshape.GongMarshallField(stage, "Color"))
		initializerStatements.WriteString(diagramnoteshape.GongMarshallField(stage, "FillOpacity"))
		initializerStatements.WriteString(diagramnoteshape.GongMarshallField(stage, "Stroke"))
		initializerStatements.WriteString(diagramnoteshape.GongMarshallField(stage, "StrokeWidth"))
		initializerStatements.WriteString(diagramnoteshape.GongMarshallField(stage, "StrokeOpacity"))
		initializerStatements.WriteString(diagramnoteshape.GongMarshallField(stage, "StrokeDashArray"))
		initializerStatements.WriteString(diagramnoteshape.GongMarshallField(stage, "RX"))
		initializerStatements.WriteString(diagramnoteshape.GongMarshallField(stage, "FontSize"))
		initializerStatements.WriteString(diagramnoteshape.GongMarshallField(stage, "FontWeight"))
		initializerStatements.WriteString(diagramnoteshape.GongMarshallField(stage, "FontColor"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (elementshape *ElementShape) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(elementshape.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(elementshape.GongMarshallField(stage, "ArchimateID"))
		pointersInitializesStatements.WriteString(elementshape.GongMarshallField(stage, "Element"))
		pointersInitializesStatements.WriteString(elementshape.GongMarshallField(stage, "ParentElementShape"))
		pointersInitializesStatements.WriteString(elementshape.GongMarshallField(stage, "ParentGroupShape"))
		initializerStatements.WriteString(elementshape.GongMarshallField(stage, "TextAlignment"))
		initializerStatements.WriteString(elementshape.GongMarshallField(stage, "TextPosition"))
		initializerStatements.WriteString(elementshape.GongMarshallField(stage, "FigureType"))
		pointersInitializesStatements.WriteString(elementshape.GongMarshallField(stage, "Properties"))
		initializerStatements.WriteString(elementshape.GongMarshallField(stage, "X"))
		initializerStatements.WriteString(elementshape.GongMarshallField(stage, "Y"))
		initializerStatements.WriteString(elementshape.GongMarshallField(stage, "Width"))
		initializerStatements.WriteString(elementshape.GongMarshallField(stage, "Height"))
		initializerStatements.WriteString(elementshape.GongMarshallField(stage, "IsHidden"))
		initializerStatements.WriteString(elementshape.GongMarshallField(stage, "IsPresentationOverridden"))
		initializerStatements.WriteString(elementshape.GongMarshallField(stage, "Color"))
		initializerStatements.WriteString(elementshape.GongMarshallField(stage, "FillOpacity"))
		initializerStatements.WriteString(elementshape.GongMarshallField(stage, "Stroke"))
		initializerStatements.WriteString(elementshape.GongMarshallField(stage, "StrokeWidth"))
		initializerStatements.WriteString(elementshape.GongMarshallField(stage, "StrokeOpacity"))
		initializerStatements.WriteString(elementshape.GongMarshallField(stage, "StrokeDashArray"))
		initializerStatements.WriteString(elementshape.GongMarshallField(stage, "RX"))
		initializerStatements.WriteString(elementshape.GongMarshallField(stage, "FontSize"))
		initializerStatements.WriteString(elementshape.GongMarshallField(stage, "FontWeight"))
		initializerStatements.WriteString(elementshape.GongMarshallField(stage, "FontColor"))
		initializerStatements.WriteString(elementshape.GongMarshallField(stage, "IsLayoutDirectionDifferent"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (folder *Folder) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(folder.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(folder.GongMarshallField(stage, "ArchimateID"))
		initializerStatements.WriteString(folder.GongMarshallField(stage, "FolderType"))
		initializerStatements.WriteString(folder.GongMarshallField(stage, "Documentation"))
		pointersInitializesStatements.WriteString(folder.GongMarshallField(stage, "SubFolders"))
		pointersInitializesStatements.WriteString(folder.GongMarshallField(stage, "Elements"))
		pointersInitializesStatements.WriteString(folder.GongMarshallField(stage, "Relationships"))
		pointersInitializesStatements.WriteString(folder.GongMarshallField(stage, "Diagrams"))
		pointersInitializesStatements.WriteString(folder.GongMarshallField(stage, "Properties"))
		initializerStatements.WriteString(folder.GongMarshallField(stage, "ComputedPrefix"))
		initializerStatements.WriteString(folder.GongMarshallField(stage, "IsExpanded"))
		pointersInitializesStatements.WriteString(folder.GongMarshallField(stage, "SubFoldersWhoseNodeIsExpanded"))
		pointersInitializesStatements.WriteString(folder.GongMarshallField(stage, "ElementsWhoseNodeIsExpanded"))
		pointersInitializesStatements.WriteString(folder.GongMarshallField(stage, "RelationshipsWhoseNodeIsExpanded"))
		pointersInitializesStatements.WriteString(folder.GongMarshallField(stage, "DiagramsWhoseNodeIsExpanded"))
		initializerStatements.WriteString(folder.GongMarshallField(stage, "IsPropertiesNodeExpanded"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (library *Library) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(library.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(library.GongMarshallField(stage, "ArchimateID"))
		initializerStatements.WriteString(library.GongMarshallField(stage, "Version"))
		initializerStatements.WriteString(library.GongMarshallField(stage, "Purpose"))
		initializerStatements.WriteString(library.GongMarshallField(stage, "ComputedPrefix"))
		initializerStatements.WriteString(library.GongMarshallField(stage, "IsExpanded"))
		pointersInitializesStatements.WriteString(library.GongMarshallField(stage, "SubLibraries"))
		pointersInitializesStatements.WriteString(library.GongMarshallField(stage, "Folders"))
		pointersInitializesStatements.WriteString(library.GongMarshallField(stage, "Elements"))
		pointersInitializesStatements.WriteString(library.GongMarshallField(stage, "Relationships"))
		pointersInitializesStatements.WriteString(library.GongMarshallField(stage, "Diagrams"))
		pointersInitializesStatements.WriteString(library.GongMarshallField(stage, "Properties"))
		initializerStatements.WriteString(library.GongMarshallField(stage, "IsRootLibrary"))
		initializerStatements.WriteString(library.GongMarshallField(stage, "NbPixPerCharacter"))
		initializerStatements.WriteString(library.GongMarshallField(stage, "LogoSVGFile"))
		initializerStatements.WriteString(library.GongMarshallField(stage, "IsSubLibrariesNodeExpanded"))
		pointersInitializesStatements.WriteString(library.GongMarshallField(stage, "SubLibrariesWhoseNodeIsExpanded"))
		initializerStatements.WriteString(library.GongMarshallField(stage, "IsFoldersNodeExpanded"))
		pointersInitializesStatements.WriteString(library.GongMarshallField(stage, "FoldersWhoseNodeIsExpanded"))
		initializerStatements.WriteString(library.GongMarshallField(stage, "IsElementsNodeExpanded"))
		pointersInitializesStatements.WriteString(library.GongMarshallField(stage, "ElementsWhoseNodeIsExpanded"))
		initializerStatements.WriteString(library.GongMarshallField(stage, "IsRelationshipsNodeExpanded"))
		pointersInitializesStatements.WriteString(library.GongMarshallField(stage, "RelationshipsWhoseNodeIsExpanded"))
		initializerStatements.WriteString(library.GongMarshallField(stage, "IsDiagramsNodeExpanded"))
		pointersInitializesStatements.WriteString(library.GongMarshallField(stage, "DiagramsWhoseNodeIsExpanded"))
		initializerStatements.WriteString(library.GongMarshallField(stage, "IsPropertiesNodeExpanded"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (property *Property) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(property.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(property.GongMarshallField(stage, "Value"))
		initializerStatements.WriteString(property.GongMarshallField(stage, "ComputedPrefix"))
		initializerStatements.WriteString(property.GongMarshallField(stage, "IsExpanded"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (relationship *Relationship) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(relationship.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(relationship.GongMarshallField(stage, "ArchimateID"))
		initializerStatements.WriteString(relationship.GongMarshallField(stage, "RelationshipType"))
		pointersInitializesStatements.WriteString(relationship.GongMarshallField(stage, "Source"))
		pointersInitializesStatements.WriteString(relationship.GongMarshallField(stage, "Target"))
		pointersInitializesStatements.WriteString(relationship.GongMarshallField(stage, "SourceRelationship"))
		pointersInitializesStatements.WriteString(relationship.GongMarshallField(stage, "TargetRelationship"))
		initializerStatements.WriteString(relationship.GongMarshallField(stage, "AccessType"))
		initializerStatements.WriteString(relationship.GongMarshallField(stage, "InfluenceStrength"))
		initializerStatements.WriteString(relationship.GongMarshallField(stage, "IsDirected"))
		initializerStatements.WriteString(relationship.GongMarshallField(stage, "Specialization"))
		initializerStatements.WriteString(relationship.GongMarshallField(stage, "Documentation"))
		pointersInitializesStatements.WriteString(relationship.GongMarshallField(stage, "Properties"))
		initializerStatements.WriteString(relationship.GongMarshallField(stage, "ComputedPrefix"))
		initializerStatements.WriteString(relationship.GongMarshallField(stage, "IsExpanded"))
		initializerStatements.WriteString(relationship.GongMarshallField(stage, "IsPropertiesNodeExpanded"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
