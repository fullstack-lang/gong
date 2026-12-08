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
	modelsPackageName := "github.com/fullstack-lang/gong/dsm/archi/go/models"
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

	if stage.ProcessStage != nil {
		for _, allocatedprocessshape := range __gong__sortStageSetInstances(stage.ProcessStage.AllocatedProcessShapes, stage.ProcessStage.AllocatedProcessShape_stagedOrder) {
			if lastStageDecl != "ProcessStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "ProcessStage"
			}
			allocatedprocessshapeIdent := strings.Replace(allocatedprocessshape.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&process.AllocatedProcessShape{Name: %s}).Stage(stage.ProcessStage)", allocatedprocessshapeIdent, __gong__toRawStringLiteral(allocatedprocessshape.Name)))
			if lastStageVal != "ProcessStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "ProcessStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", allocatedprocessshapeIdent, __gong__toRawStringLiteral(allocatedprocessshape.Name)))
			if allocatedprocessshape.ExternalParticipant != nil {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(allocatedprocessshape.ExternalParticipant.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ExternalParticipant = %s", allocatedprocessshapeIdent, targetIdent))
			}
			if allocatedprocessshape.Process != nil {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(allocatedprocessshape.Process.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Process = %s", allocatedprocessshapeIdent, targetIdent))
			}
		}
	}
	if stage.ProcessStage != nil {
		for _, allocatedresourceshape := range __gong__sortStageSetInstances(stage.ProcessStage.AllocatedResourceShapes, stage.ProcessStage.AllocatedResourceShape_stagedOrder) {
			if lastStageDecl != "ProcessStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "ProcessStage"
			}
			allocatedresourceshapeIdent := strings.Replace(allocatedresourceshape.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&process.AllocatedResourceShape{Name: %s}).Stage(stage.ProcessStage)", allocatedresourceshapeIdent, __gong__toRawStringLiteral(allocatedresourceshape.Name)))
			if lastStageVal != "ProcessStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "ProcessStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", allocatedresourceshapeIdent, __gong__toRawStringLiteral(allocatedresourceshape.Name)))
			if allocatedresourceshape.Participant != nil {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(allocatedresourceshape.Participant.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Participant = %s", allocatedresourceshapeIdent, targetIdent))
			}
			if allocatedresourceshape.ExternalParticipant != nil {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(allocatedresourceshape.ExternalParticipant.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ExternalParticipant = %s", allocatedresourceshapeIdent, targetIdent))
			}
			if allocatedresourceshape.Resource != nil {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(allocatedresourceshape.Resource.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Resource = %s", allocatedresourceshapeIdent, targetIdent))
			}
		}
	}
	if stage.ProcessStage != nil {
		for _, controlflow := range __gong__sortStageSetInstances(stage.ProcessStage.ControlFlows, stage.ProcessStage.ControlFlow_stagedOrder) {
			if lastStageDecl != "ProcessStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "ProcessStage"
			}
			controlflowIdent := strings.Replace(controlflow.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&process.ControlFlow{Name: %s}).Stage(stage.ProcessStage)", controlflowIdent, __gong__toRawStringLiteral(controlflow.Name)))
			if lastStageVal != "ProcessStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "ProcessStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", controlflowIdent, __gong__toRawStringLiteral(controlflow.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", controlflowIdent, __gong__toRawStringLiteral(controlflow.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.Guard = %s", controlflowIdent, __gong__toRawStringLiteral(controlflow.Guard)))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", controlflowIdent, __gong__toRawStringLiteral(controlflow.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", controlflowIdent, controlflow.IsExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsDatasNodeExpanded = %t", controlflowIdent, controlflow.IsDatasNodeExpanded))
			for _, elem := range controlflow.Datas {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Datas = append(%s.Datas, %s)", controlflowIdent, controlflowIdent, targetIdent))
			}
			if controlflow.Start != nil {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(controlflow.Start.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Start = %s", controlflowIdent, targetIdent))
			}
			if controlflow.End != nil {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(controlflow.End.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.End = %s", controlflowIdent, targetIdent))
			}
		}
	}
	if stage.ProcessStage != nil {
		for _, controlflowshape := range __gong__sortStageSetInstances(stage.ProcessStage.ControlFlowShapes, stage.ProcessStage.ControlFlowShape_stagedOrder) {
			if lastStageDecl != "ProcessStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "ProcessStage"
			}
			controlflowshapeIdent := strings.Replace(controlflowshape.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&process.ControlFlowShape{Name: %s}).Stage(stage.ProcessStage)", controlflowshapeIdent, __gong__toRawStringLiteral(controlflowshape.Name)))
			if lastStageVal != "ProcessStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "ProcessStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", controlflowshapeIdent, __gong__toRawStringLiteral(controlflowshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.StartRatio = %f", controlflowshapeIdent, controlflowshape.StartRatio))
			values.WriteString(fmt.Sprintf("\n\t%s.EndRatio = %f", controlflowshapeIdent, controlflowshape.EndRatio))
			if controlflowshape.StartOrientation.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.StartOrientation = process.%s", controlflowshapeIdent, controlflowshape.StartOrientation.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.StartOrientation = \"\"", controlflowshapeIdent))
			}
			if controlflowshape.EndOrientation.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.EndOrientation = process.%s", controlflowshapeIdent, controlflowshape.EndOrientation.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.EndOrientation = \"\"", controlflowshapeIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.CornerOffsetRatio = %f", controlflowshapeIdent, controlflowshape.CornerOffsetRatio))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", controlflowshapeIdent, controlflowshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", controlflowshapeIdent, controlflowshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", controlflowshapeIdent, __gong__toRawStringLiteral(controlflowshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", controlflowshapeIdent, controlflowshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", controlflowshapeIdent, controlflowshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", controlflowshapeIdent, __gong__toRawStringLiteral(controlflowshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", controlflowshapeIdent, __gong__toRawStringLiteral(controlflowshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", controlflowshapeIdent, __gong__toRawStringLiteral(controlflowshape.FontColor)))
			if controlflowshape.ControlFlow != nil {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(controlflowshape.ControlFlow.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ControlFlow = %s", controlflowshapeIdent, targetIdent))
			}
		}
	}
	if stage.ProcessStage != nil {
		for _, data := range __gong__sortStageSetInstances(stage.ProcessStage.Datas, stage.ProcessStage.Data_stagedOrder) {
			if lastStageDecl != "ProcessStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "ProcessStage"
			}
			dataIdent := strings.Replace(data.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&process.Data{Name: %s}).Stage(stage.ProcessStage)", dataIdent, __gong__toRawStringLiteral(data.Name)))
			if lastStageVal != "ProcessStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "ProcessStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", dataIdent, __gong__toRawStringLiteral(data.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Acronym = %s", dataIdent, __gong__toRawStringLiteral(data.Acronym)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", dataIdent, __gong__toRawStringLiteral(data.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsSubDatasNodeExpanded = %t", dataIdent, data.IsSubDatasNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", dataIdent, __gong__toRawStringLiteral(data.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", dataIdent, data.IsExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.SVG = %s", dataIdent, __gong__toRawStringLiteral(data.SVG)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsSVG48x48 = %t", dataIdent, data.IsSVG48x48))
			for _, elem := range data.SubDatas {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.SubDatas = append(%s.SubDatas, %s)", dataIdent, dataIdent, targetIdent))
			}
		}
	}
	if stage.ProcessStage != nil {
		for _, dataflow := range __gong__sortStageSetInstances(stage.ProcessStage.DataFlows, stage.ProcessStage.DataFlow_stagedOrder) {
			if lastStageDecl != "ProcessStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "ProcessStage"
			}
			dataflowIdent := strings.Replace(dataflow.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&process.DataFlow{Name: %s}).Stage(stage.ProcessStage)", dataflowIdent, __gong__toRawStringLiteral(dataflow.Name)))
			if lastStageVal != "ProcessStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "ProcessStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", dataflowIdent, __gong__toRawStringLiteral(dataflow.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", dataflowIdent, __gong__toRawStringLiteral(dataflow.Description)))
			if dataflow.Direction.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.Direction = process.%s", dataflowIdent, dataflow.Direction.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.Direction = \"\"", dataflowIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", dataflowIdent, __gong__toRawStringLiteral(dataflow.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", dataflowIdent, dataflow.IsExpanded))
			if dataflow.Type.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.Type = process.%s", dataflowIdent, dataflow.Type.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.Type = \"\"", dataflowIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.IsDatasNodeExpanded = %t", dataflowIdent, dataflow.IsDatasNodeExpanded))
			for _, elem := range dataflow.Datas {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Datas = append(%s.Datas, %s)", dataflowIdent, dataflowIdent, targetIdent))
			}
			if dataflow.StartTask != nil {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(dataflow.StartTask.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.StartTask = %s", dataflowIdent, targetIdent))
			}
			if dataflow.EndTask != nil {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(dataflow.EndTask.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.EndTask = %s", dataflowIdent, targetIdent))
			}
			if dataflow.StartParticipant != nil {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(dataflow.StartParticipant.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.StartParticipant = %s", dataflowIdent, targetIdent))
			}
			if dataflow.EndParticipant != nil {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(dataflow.EndParticipant.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.EndParticipant = %s", dataflowIdent, targetIdent))
			}
			if dataflow.StartDataStore != nil {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(dataflow.StartDataStore.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.StartDataStore = %s", dataflowIdent, targetIdent))
			}
			if dataflow.EndDataStore != nil {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(dataflow.EndDataStore.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.EndDataStore = %s", dataflowIdent, targetIdent))
			}
		}
	}
	if stage.ProcessStage != nil {
		for _, dataflowshape := range __gong__sortStageSetInstances(stage.ProcessStage.DataFlowShapes, stage.ProcessStage.DataFlowShape_stagedOrder) {
			if lastStageDecl != "ProcessStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "ProcessStage"
			}
			dataflowshapeIdent := strings.Replace(dataflowshape.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&process.DataFlowShape{Name: %s}).Stage(stage.ProcessStage)", dataflowshapeIdent, __gong__toRawStringLiteral(dataflowshape.Name)))
			if lastStageVal != "ProcessStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "ProcessStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", dataflowshapeIdent, __gong__toRawStringLiteral(dataflowshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.StartRatio = %f", dataflowshapeIdent, dataflowshape.StartRatio))
			values.WriteString(fmt.Sprintf("\n\t%s.EndRatio = %f", dataflowshapeIdent, dataflowshape.EndRatio))
			if dataflowshape.StartOrientation.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.StartOrientation = process.%s", dataflowshapeIdent, dataflowshape.StartOrientation.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.StartOrientation = \"\"", dataflowshapeIdent))
			}
			if dataflowshape.EndOrientation.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.EndOrientation = process.%s", dataflowshapeIdent, dataflowshape.EndOrientation.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.EndOrientation = \"\"", dataflowshapeIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.CornerOffsetRatio = %f", dataflowshapeIdent, dataflowshape.CornerOffsetRatio))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", dataflowshapeIdent, dataflowshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", dataflowshapeIdent, dataflowshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", dataflowshapeIdent, __gong__toRawStringLiteral(dataflowshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", dataflowshapeIdent, dataflowshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", dataflowshapeIdent, dataflowshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", dataflowshapeIdent, __gong__toRawStringLiteral(dataflowshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", dataflowshapeIdent, __gong__toRawStringLiteral(dataflowshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", dataflowshapeIdent, __gong__toRawStringLiteral(dataflowshape.FontColor)))
			if dataflowshape.DataFlow != nil {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(dataflowshape.DataFlow.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.DataFlow = %s", dataflowshapeIdent, targetIdent))
			}
		}
	}
	if stage.ProcessStage != nil {
		for _, datashape := range __gong__sortStageSetInstances(stage.ProcessStage.DataShapes, stage.ProcessStage.DataShape_stagedOrder) {
			if lastStageDecl != "ProcessStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "ProcessStage"
			}
			datashapeIdent := strings.Replace(datashape.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&process.DataShape{Name: %s}).Stage(stage.ProcessStage)", datashapeIdent, __gong__toRawStringLiteral(datashape.Name)))
			if lastStageVal != "ProcessStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "ProcessStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", datashapeIdent, __gong__toRawStringLiteral(datashape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", datashapeIdent, datashape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", datashapeIdent, datashape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", datashapeIdent, datashape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", datashapeIdent, datashape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", datashapeIdent, datashape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", datashapeIdent, datashape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Color = %s", datashapeIdent, __gong__toRawStringLiteral(datashape.Color)))
			values.WriteString(fmt.Sprintf("\n\t%s.FillOpacity = %f", datashapeIdent, datashape.FillOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", datashapeIdent, __gong__toRawStringLiteral(datashape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", datashapeIdent, datashape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", datashapeIdent, datashape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", datashapeIdent, __gong__toRawStringLiteral(datashape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.RX = %f", datashapeIdent, datashape.RX))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", datashapeIdent, __gong__toRawStringLiteral(datashape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontWeight = %s", datashapeIdent, __gong__toRawStringLiteral(datashape.FontWeight)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", datashapeIdent, __gong__toRawStringLiteral(datashape.FontColor)))
			if datashape.Data != nil {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(datashape.Data.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Data = %s", datashapeIdent, targetIdent))
			}
			if datashape.DataFlow != nil {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(datashape.DataFlow.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.DataFlow = %s", datashapeIdent, targetIdent))
			}
			if datashape.ControlFlow != nil {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(datashape.ControlFlow.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ControlFlow = %s", datashapeIdent, targetIdent))
			}
		}
	}
	if stage.ProcessStage != nil {
		for _, datastore := range __gong__sortStageSetInstances(stage.ProcessStage.DataStores, stage.ProcessStage.DataStore_stagedOrder) {
			if lastStageDecl != "ProcessStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "ProcessStage"
			}
			datastoreIdent := strings.Replace(datastore.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&process.DataStore{Name: %s}).Stage(stage.ProcessStage)", datastoreIdent, __gong__toRawStringLiteral(datastore.Name)))
			if lastStageVal != "ProcessStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "ProcessStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", datastoreIdent, __gong__toRawStringLiteral(datastore.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Acronym = %s", datastoreIdent, __gong__toRawStringLiteral(datastore.Acronym)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", datastoreIdent, __gong__toRawStringLiteral(datastore.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsSubDataStoresNodeExpanded = %t", datastoreIdent, datastore.IsSubDataStoresNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsDatasNodeExpanded = %t", datastoreIdent, datastore.IsDatasNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", datastoreIdent, __gong__toRawStringLiteral(datastore.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", datastoreIdent, datastore.IsExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.SVG = %s", datastoreIdent, __gong__toRawStringLiteral(datastore.SVG)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsSVG48x48 = %t", datastoreIdent, datastore.IsSVG48x48))
			for _, elem := range datastore.SubDataStores {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.SubDataStores = append(%s.SubDataStores, %s)", datastoreIdent, datastoreIdent, targetIdent))
			}
			for _, elem := range datastore.Datas {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Datas = append(%s.Datas, %s)", datastoreIdent, datastoreIdent, targetIdent))
			}
		}
	}
	if stage.ProcessStage != nil {
		for _, datastoreshape := range __gong__sortStageSetInstances(stage.ProcessStage.DataStoreShapes, stage.ProcessStage.DataStoreShape_stagedOrder) {
			if lastStageDecl != "ProcessStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "ProcessStage"
			}
			datastoreshapeIdent := strings.Replace(datastoreshape.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&process.DataStoreShape{Name: %s}).Stage(stage.ProcessStage)", datastoreshapeIdent, __gong__toRawStringLiteral(datastoreshape.Name)))
			if lastStageVal != "ProcessStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "ProcessStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", datastoreshapeIdent, __gong__toRawStringLiteral(datastoreshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", datastoreshapeIdent, datastoreshape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", datastoreshapeIdent, datastoreshape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", datastoreshapeIdent, datastoreshape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", datastoreshapeIdent, datastoreshape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", datastoreshapeIdent, datastoreshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", datastoreshapeIdent, datastoreshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Color = %s", datastoreshapeIdent, __gong__toRawStringLiteral(datastoreshape.Color)))
			values.WriteString(fmt.Sprintf("\n\t%s.FillOpacity = %f", datastoreshapeIdent, datastoreshape.FillOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", datastoreshapeIdent, __gong__toRawStringLiteral(datastoreshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", datastoreshapeIdent, datastoreshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", datastoreshapeIdent, datastoreshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", datastoreshapeIdent, __gong__toRawStringLiteral(datastoreshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.RX = %f", datastoreshapeIdent, datastoreshape.RX))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", datastoreshapeIdent, __gong__toRawStringLiteral(datastoreshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontWeight = %s", datastoreshapeIdent, __gong__toRawStringLiteral(datastoreshape.FontWeight)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", datastoreshapeIdent, __gong__toRawStringLiteral(datastoreshape.FontColor)))
			if datastoreshape.DataStore != nil {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(datastoreshape.DataStore.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.DataStore = %s", datastoreshapeIdent, targetIdent))
			}
		}
	}
	if stage.ProcessStage != nil {
		for _, diagramprocess := range __gong__sortStageSetInstances(stage.ProcessStage.DiagramProcesss, stage.ProcessStage.DiagramProcess_stagedOrder) {
			if lastStageDecl != "ProcessStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "ProcessStage"
			}
			diagramprocessIdent := strings.Replace(diagramprocess.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&process.DiagramProcess{Name: %s}).Stage(stage.ProcessStage)", diagramprocessIdent, __gong__toRawStringLiteral(diagramprocess.Name)))
			if lastStageVal != "ProcessStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "ProcessStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", diagramprocessIdent, __gong__toRawStringLiteral(diagramprocess.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", diagramprocessIdent, __gong__toRawStringLiteral(diagramprocess.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", diagramprocessIdent, __gong__toRawStringLiteral(diagramprocess.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", diagramprocessIdent, diagramprocess.IsExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsChecked = %t", diagramprocessIdent, diagramprocess.IsChecked))
			values.WriteString(fmt.Sprintf("\n\t%s.IsEditable_ = %t", diagramprocessIdent, diagramprocess.IsEditable_))
			values.WriteString(fmt.Sprintf("\n\t%s.IsShowPrefix = %t", diagramprocessIdent, diagramprocess.IsShowPrefix))
			values.WriteString(fmt.Sprintf("\n\t%s.IsShowPivotCorrespondences = %t", diagramprocessIdent, diagramprocess.IsShowPivotCorrespondences))
			values.WriteString(fmt.Sprintf("\n\t%s.DefaultBoxWidth = %f", diagramprocessIdent, diagramprocess.DefaultBoxWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.DefaultBoxHeigth = %f", diagramprocessIdent, diagramprocess.DefaultBoxHeigth))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", diagramprocessIdent, diagramprocess.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", diagramprocessIdent, diagramprocess.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsProcesssNodeExpanded = %t", diagramprocessIdent, diagramprocess.IsProcesssNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsParticipantsNodeExpanded = %t", diagramprocessIdent, diagramprocess.IsParticipantsNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExternalParticipantsNodeExpanded = %t", diagramprocessIdent, diagramprocess.IsExternalParticipantsNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsDataStoresNodeExpanded = %t", diagramprocessIdent, diagramprocess.IsDataStoresNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsNotesNodeExpanded = %t", diagramprocessIdent, diagramprocess.IsNotesNodeExpanded))
			for _, elem := range diagramprocess.Process_Shapes {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Process_Shapes = append(%s.Process_Shapes, %s)", diagramprocessIdent, diagramprocessIdent, targetIdent))
			}
			for _, elem := range diagramprocess.ProcesssWhoseNodeIsExpanded {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ProcesssWhoseNodeIsExpanded = append(%s.ProcesssWhoseNodeIsExpanded, %s)", diagramprocessIdent, diagramprocessIdent, targetIdent))
			}
			for _, elem := range diagramprocess.Participant_Shapes {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Participant_Shapes = append(%s.Participant_Shapes, %s)", diagramprocessIdent, diagramprocessIdent, targetIdent))
			}
			for _, elem := range diagramprocess.ParticipantWhoseNodeIsExpanded {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ParticipantWhoseNodeIsExpanded = append(%s.ParticipantWhoseNodeIsExpanded, %s)", diagramprocessIdent, diagramprocessIdent, targetIdent))
			}
			for _, elem := range diagramprocess.ExternalParticipant_Shapes {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ExternalParticipant_Shapes = append(%s.ExternalParticipant_Shapes, %s)", diagramprocessIdent, diagramprocessIdent, targetIdent))
			}
			for _, elem := range diagramprocess.ExternalParticipantWhoseNodeIsExpanded {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ExternalParticipantWhoseNodeIsExpanded = append(%s.ExternalParticipantWhoseNodeIsExpanded, %s)", diagramprocessIdent, diagramprocessIdent, targetIdent))
			}
			for _, elem := range diagramprocess.ExternalParticipantsWhoseOutDataFlowsNodeIsExpanded {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ExternalParticipantsWhoseOutDataFlowsNodeIsExpanded = append(%s.ExternalParticipantsWhoseOutDataFlowsNodeIsExpanded, %s)", diagramprocessIdent, diagramprocessIdent, targetIdent))
			}
			for _, elem := range diagramprocess.ExternalParticipantsWhoseInDataFlowsNodeIsExpanded {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ExternalParticipantsWhoseInDataFlowsNodeIsExpanded = append(%s.ExternalParticipantsWhoseInDataFlowsNodeIsExpanded, %s)", diagramprocessIdent, diagramprocessIdent, targetIdent))
			}
			for _, elem := range diagramprocess.TasksWhoseNodeIsExpanded {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.TasksWhoseNodeIsExpanded = append(%s.TasksWhoseNodeIsExpanded, %s)", diagramprocessIdent, diagramprocessIdent, targetIdent))
			}
			for _, elem := range diagramprocess.Task_Shapes {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Task_Shapes = append(%s.Task_Shapes, %s)", diagramprocessIdent, diagramprocessIdent, targetIdent))
			}
			for _, elem := range diagramprocess.ControlFlowsWhoseNodeIsExpanded {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ControlFlowsWhoseNodeIsExpanded = append(%s.ControlFlowsWhoseNodeIsExpanded, %s)", diagramprocessIdent, diagramprocessIdent, targetIdent))
			}
			for _, elem := range diagramprocess.ControlFlow_Shapes {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ControlFlow_Shapes = append(%s.ControlFlow_Shapes, %s)", diagramprocessIdent, diagramprocessIdent, targetIdent))
			}
			for _, elem := range diagramprocess.DataFlowsWhoseNodeIsExpanded {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.DataFlowsWhoseNodeIsExpanded = append(%s.DataFlowsWhoseNodeIsExpanded, %s)", diagramprocessIdent, diagramprocessIdent, targetIdent))
			}
			for _, elem := range diagramprocess.DataFlow_Shapes {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.DataFlow_Shapes = append(%s.DataFlow_Shapes, %s)", diagramprocessIdent, diagramprocessIdent, targetIdent))
			}
			for _, elem := range diagramprocess.DatasWhoseNodeIsExpanded {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.DatasWhoseNodeIsExpanded = append(%s.DatasWhoseNodeIsExpanded, %s)", diagramprocessIdent, diagramprocessIdent, targetIdent))
			}
			for _, elem := range diagramprocess.Data_Shapes {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Data_Shapes = append(%s.Data_Shapes, %s)", diagramprocessIdent, diagramprocessIdent, targetIdent))
			}
			for _, elem := range diagramprocess.DataFlowsWhoseDataNodeIsExpanded {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.DataFlowsWhoseDataNodeIsExpanded = append(%s.DataFlowsWhoseDataNodeIsExpanded, %s)", diagramprocessIdent, diagramprocessIdent, targetIdent))
			}
			for _, elem := range diagramprocess.ControlFlowsWhoseDataNodeIsExpanded {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ControlFlowsWhoseDataNodeIsExpanded = append(%s.ControlFlowsWhoseDataNodeIsExpanded, %s)", diagramprocessIdent, diagramprocessIdent, targetIdent))
			}
			for _, elem := range diagramprocess.DataStore_Shapes {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.DataStore_Shapes = append(%s.DataStore_Shapes, %s)", diagramprocessIdent, diagramprocessIdent, targetIdent))
			}
			for _, elem := range diagramprocess.DataStoresWhoseNodeIsExpanded {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.DataStoresWhoseNodeIsExpanded = append(%s.DataStoresWhoseNodeIsExpanded, %s)", diagramprocessIdent, diagramprocessIdent, targetIdent))
			}
			for _, elem := range diagramprocess.DataStoresWhoseOutDataFlowsNodeIsExpanded {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.DataStoresWhoseOutDataFlowsNodeIsExpanded = append(%s.DataStoresWhoseOutDataFlowsNodeIsExpanded, %s)", diagramprocessIdent, diagramprocessIdent, targetIdent))
			}
			for _, elem := range diagramprocess.DataStoresWhoseInDataFlowsNodeIsExpanded {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.DataStoresWhoseInDataFlowsNodeIsExpanded = append(%s.DataStoresWhoseInDataFlowsNodeIsExpanded, %s)", diagramprocessIdent, diagramprocessIdent, targetIdent))
			}
			for _, elem := range diagramprocess.AllocatedResourcesWhoseNodeIsExpanded {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.AllocatedResourcesWhoseNodeIsExpanded = append(%s.AllocatedResourcesWhoseNodeIsExpanded, %s)", diagramprocessIdent, diagramprocessIdent, targetIdent))
			}
			for _, elem := range diagramprocess.AllocatedResourceShapes {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.AllocatedResourceShapes = append(%s.AllocatedResourceShapes, %s)", diagramprocessIdent, diagramprocessIdent, targetIdent))
			}
			for _, elem := range diagramprocess.AllocatedProcessesWhoseNodeIsExpanded {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.AllocatedProcessesWhoseNodeIsExpanded = append(%s.AllocatedProcessesWhoseNodeIsExpanded, %s)", diagramprocessIdent, diagramprocessIdent, targetIdent))
			}
			for _, elem := range diagramprocess.AllocatedProcessShapes {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.AllocatedProcessShapes = append(%s.AllocatedProcessShapes, %s)", diagramprocessIdent, diagramprocessIdent, targetIdent))
			}
			for _, elem := range diagramprocess.Note_Shapes {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Note_Shapes = append(%s.Note_Shapes, %s)", diagramprocessIdent, diagramprocessIdent, targetIdent))
			}
			for _, elem := range diagramprocess.NotesWhoseNodeIsExpanded {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.NotesWhoseNodeIsExpanded = append(%s.NotesWhoseNodeIsExpanded, %s)", diagramprocessIdent, diagramprocessIdent, targetIdent))
			}
			for _, elem := range diagramprocess.NoteTaskShapes {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.NoteTaskShapes = append(%s.NoteTaskShapes, %s)", diagramprocessIdent, diagramprocessIdent, targetIdent))
			}
			for _, elem := range diagramprocess.NoteDataFlowShapes {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.NoteDataFlowShapes = append(%s.NoteDataFlowShapes, %s)", diagramprocessIdent, diagramprocessIdent, targetIdent))
			}
			for _, elem := range diagramprocess.NoteControlFlowShapes {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.NoteControlFlowShapes = append(%s.NoteControlFlowShapes, %s)", diagramprocessIdent, diagramprocessIdent, targetIdent))
			}
		}
	}
	if stage.ProcessStage != nil {
		for _, externalparticipant := range __gong__sortStageSetInstances(stage.ProcessStage.ExternalParticipants, stage.ProcessStage.ExternalParticipant_stagedOrder) {
			if lastStageDecl != "ProcessStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "ProcessStage"
			}
			externalparticipantIdent := strings.Replace(externalparticipant.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&process.ExternalParticipant{Name: %s}).Stage(stage.ProcessStage)", externalparticipantIdent, __gong__toRawStringLiteral(externalparticipant.Name)))
			if lastStageVal != "ProcessStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "ProcessStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", externalparticipantIdent, __gong__toRawStringLiteral(externalparticipant.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsProcessResource = %t", externalparticipantIdent, externalparticipant.IsProcessResource))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", externalparticipantIdent, __gong__toRawStringLiteral(externalparticipant.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.SVG = %s", externalparticipantIdent, __gong__toRawStringLiteral(externalparticipant.SVG)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsSVG48x48 = %t", externalparticipantIdent, externalparticipant.IsSVG48x48))
			values.WriteString(fmt.Sprintf("\n\t%s.IsResourcesNodeExpanded = %t", externalparticipantIdent, externalparticipant.IsResourcesNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", externalparticipantIdent, __gong__toRawStringLiteral(externalparticipant.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", externalparticipantIdent, externalparticipant.IsExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsProcessesNodeExpanded = %t", externalparticipantIdent, externalparticipant.IsProcessesNodeExpanded))
			for _, elem := range externalparticipant.Resources {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Resources = append(%s.Resources, %s)", externalparticipantIdent, externalparticipantIdent, targetIdent))
			}
			for _, elem := range externalparticipant.Processes {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Processes = append(%s.Processes, %s)", externalparticipantIdent, externalparticipantIdent, targetIdent))
			}
		}
	}
	if stage.ProcessStage != nil {
		for _, externalparticipantshape := range __gong__sortStageSetInstances(stage.ProcessStage.ExternalParticipantShapes, stage.ProcessStage.ExternalParticipantShape_stagedOrder) {
			if lastStageDecl != "ProcessStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "ProcessStage"
			}
			externalparticipantshapeIdent := strings.Replace(externalparticipantshape.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&process.ExternalParticipantShape{Name: %s}).Stage(stage.ProcessStage)", externalparticipantshapeIdent, __gong__toRawStringLiteral(externalparticipantshape.Name)))
			if lastStageVal != "ProcessStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "ProcessStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", externalparticipantshapeIdent, __gong__toRawStringLiteral(externalparticipantshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", externalparticipantshapeIdent, externalparticipantshape.IsExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", externalparticipantshapeIdent, externalparticipantshape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", externalparticipantshapeIdent, externalparticipantshape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", externalparticipantshapeIdent, externalparticipantshape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", externalparticipantshapeIdent, externalparticipantshape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", externalparticipantshapeIdent, externalparticipantshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", externalparticipantshapeIdent, externalparticipantshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Color = %s", externalparticipantshapeIdent, __gong__toRawStringLiteral(externalparticipantshape.Color)))
			values.WriteString(fmt.Sprintf("\n\t%s.FillOpacity = %f", externalparticipantshapeIdent, externalparticipantshape.FillOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", externalparticipantshapeIdent, __gong__toRawStringLiteral(externalparticipantshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", externalparticipantshapeIdent, externalparticipantshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", externalparticipantshapeIdent, externalparticipantshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", externalparticipantshapeIdent, __gong__toRawStringLiteral(externalparticipantshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.RX = %f", externalparticipantshapeIdent, externalparticipantshape.RX))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", externalparticipantshapeIdent, __gong__toRawStringLiteral(externalparticipantshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontWeight = %s", externalparticipantshapeIdent, __gong__toRawStringLiteral(externalparticipantshape.FontWeight)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", externalparticipantshapeIdent, __gong__toRawStringLiteral(externalparticipantshape.FontColor)))
			values.WriteString(fmt.Sprintf("\n\t%s.TailHeigth = %f", externalparticipantshapeIdent, externalparticipantshape.TailHeigth))
			if externalparticipantshape.ExternalParticipant != nil {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(externalparticipantshape.ExternalParticipant.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ExternalParticipant = %s", externalparticipantshapeIdent, targetIdent))
			}
		}
	}
	if stage.ProcessStage != nil {
		for _, library := range __gong__sortStageSetInstances(stage.ProcessStage.Librarys, stage.ProcessStage.Library_stagedOrder) {
			if lastStageDecl != "ProcessStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "ProcessStage"
			}
			libraryIdent := strings.Replace(library.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&process.Library{Name: %s}).Stage(stage.ProcessStage)", libraryIdent, __gong__toRawStringLiteral(library.Name)))
			if lastStageVal != "ProcessStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "ProcessStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", libraryIdent, __gong__toRawStringLiteral(library.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", libraryIdent, __gong__toRawStringLiteral(library.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", libraryIdent, __gong__toRawStringLiteral(library.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", libraryIdent, library.IsExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsRootLibrary = %t", libraryIdent, library.IsRootLibrary))
			values.WriteString(fmt.Sprintf("\n\t%s.IsSubLibrariesNodeExpanded = %t", libraryIdent, library.IsSubLibrariesNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.NbPixPerCharacter = %f", libraryIdent, library.NbPixPerCharacter))
			values.WriteString(fmt.Sprintf("\n\t%s.LogoSVGFile = %s", libraryIdent, __gong__toRawStringLiteral(library.LogoSVGFile)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsProcessesNodeExpanded = %t", libraryIdent, library.IsProcessesNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsDataFlowsNodeExpanded = %t", libraryIdent, library.IsDataFlowsNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsDatasNodeExpanded = %t", libraryIdent, library.IsDatasNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsDataStoresNodeExpanded = %t", libraryIdent, library.IsDataStoresNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsResourcesNodeExpanded = %t", libraryIdent, library.IsResourcesNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsNotesNodeExpanded = %t", libraryIdent, library.IsNotesNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpandedTmp = %t", libraryIdent, library.IsExpandedTmp))
			for _, elem := range library.SubLibraries {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.SubLibraries = append(%s.SubLibraries, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.SubLibrariesWhoseNodeIsExpanded {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.SubLibrariesWhoseNodeIsExpanded = append(%s.SubLibrariesWhoseNodeIsExpanded, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.RootProcesses {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.RootProcesses = append(%s.RootProcesses, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.ProcesssWhoseNodeIsExpanded {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ProcesssWhoseNodeIsExpanded = append(%s.ProcesssWhoseNodeIsExpanded, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.RootDataFlows {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.RootDataFlows = append(%s.RootDataFlows, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.DataFlowsWhoseNodeIsExpanded {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.DataFlowsWhoseNodeIsExpanded = append(%s.DataFlowsWhoseNodeIsExpanded, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.ControlFlowsWhoseNodeIsExpanded {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ControlFlowsWhoseNodeIsExpanded = append(%s.ControlFlowsWhoseNodeIsExpanded, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.RootDatas {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.RootDatas = append(%s.RootDatas, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.DatasWhoseNodeIsExpanded {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.DatasWhoseNodeIsExpanded = append(%s.DatasWhoseNodeIsExpanded, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.RootDataStores {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.RootDataStores = append(%s.RootDataStores, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.DataStoresWhoseNodeIsExpanded {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.DataStoresWhoseNodeIsExpanded = append(%s.DataStoresWhoseNodeIsExpanded, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.RootResources {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.RootResources = append(%s.RootResources, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.ResourcesWhoseNodeIsExpanded {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ResourcesWhoseNodeIsExpanded = append(%s.ResourcesWhoseNodeIsExpanded, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.ParticipantsWhoseNodeIsExpanded {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ParticipantsWhoseNodeIsExpanded = append(%s.ParticipantsWhoseNodeIsExpanded, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.ExternalParticipantsWhoseNodeIsExpanded {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ExternalParticipantsWhoseNodeIsExpanded = append(%s.ExternalParticipantsWhoseNodeIsExpanded, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.RootNotes {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.RootNotes = append(%s.RootNotes, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.NotesWhoseNodeIsExpanded {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.NotesWhoseNodeIsExpanded = append(%s.NotesWhoseNodeIsExpanded, %s)", libraryIdent, libraryIdent, targetIdent))
			}
		}
	}
	if stage.ProcessStage != nil {
		for _, note := range __gong__sortStageSetInstances(stage.ProcessStage.Notes, stage.ProcessStage.Note_stagedOrder) {
			if lastStageDecl != "ProcessStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "ProcessStage"
			}
			noteIdent := strings.Replace(note.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&process.Note{Name: %s}).Stage(stage.ProcessStage)", noteIdent, __gong__toRawStringLiteral(note.Name)))
			if lastStageVal != "ProcessStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "ProcessStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", noteIdent, __gong__toRawStringLiteral(note.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", noteIdent, __gong__toRawStringLiteral(note.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", noteIdent, __gong__toRawStringLiteral(note.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", noteIdent, note.IsExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsTasksNodeExpanded = %t", noteIdent, note.IsTasksNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsDataFlowsNodeExpanded = %t", noteIdent, note.IsDataFlowsNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsControlFlowsNodeExpanded = %t", noteIdent, note.IsControlFlowsNodeExpanded))
			for _, elem := range note.Tasks {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Tasks = append(%s.Tasks, %s)", noteIdent, noteIdent, targetIdent))
			}
			for _, elem := range note.DataFlows {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.DataFlows = append(%s.DataFlows, %s)", noteIdent, noteIdent, targetIdent))
			}
			for _, elem := range note.ControlFlows {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ControlFlows = append(%s.ControlFlows, %s)", noteIdent, noteIdent, targetIdent))
			}
		}
	}
	if stage.ProcessStage != nil {
		for _, notecontrolflowshape := range __gong__sortStageSetInstances(stage.ProcessStage.NoteControlFlowShapes, stage.ProcessStage.NoteControlFlowShape_stagedOrder) {
			if lastStageDecl != "ProcessStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "ProcessStage"
			}
			notecontrolflowshapeIdent := strings.Replace(notecontrolflowshape.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&process.NoteControlFlowShape{Name: %s}).Stage(stage.ProcessStage)", notecontrolflowshapeIdent, __gong__toRawStringLiteral(notecontrolflowshape.Name)))
			if lastStageVal != "ProcessStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "ProcessStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", notecontrolflowshapeIdent, __gong__toRawStringLiteral(notecontrolflowshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.StartRatio = %f", notecontrolflowshapeIdent, notecontrolflowshape.StartRatio))
			values.WriteString(fmt.Sprintf("\n\t%s.EndRatio = %f", notecontrolflowshapeIdent, notecontrolflowshape.EndRatio))
			if notecontrolflowshape.StartOrientation.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.StartOrientation = process.%s", notecontrolflowshapeIdent, notecontrolflowshape.StartOrientation.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.StartOrientation = \"\"", notecontrolflowshapeIdent))
			}
			if notecontrolflowshape.EndOrientation.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.EndOrientation = process.%s", notecontrolflowshapeIdent, notecontrolflowshape.EndOrientation.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.EndOrientation = \"\"", notecontrolflowshapeIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.CornerOffsetRatio = %f", notecontrolflowshapeIdent, notecontrolflowshape.CornerOffsetRatio))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", notecontrolflowshapeIdent, notecontrolflowshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", notecontrolflowshapeIdent, notecontrolflowshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", notecontrolflowshapeIdent, __gong__toRawStringLiteral(notecontrolflowshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", notecontrolflowshapeIdent, notecontrolflowshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", notecontrolflowshapeIdent, notecontrolflowshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", notecontrolflowshapeIdent, __gong__toRawStringLiteral(notecontrolflowshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", notecontrolflowshapeIdent, __gong__toRawStringLiteral(notecontrolflowshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", notecontrolflowshapeIdent, __gong__toRawStringLiteral(notecontrolflowshape.FontColor)))
			if notecontrolflowshape.Note != nil {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(notecontrolflowshape.Note.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Note = %s", notecontrolflowshapeIdent, targetIdent))
			}
			if notecontrolflowshape.ControlFlow != nil {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(notecontrolflowshape.ControlFlow.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ControlFlow = %s", notecontrolflowshapeIdent, targetIdent))
			}
		}
	}
	if stage.ProcessStage != nil {
		for _, notedataflowshape := range __gong__sortStageSetInstances(stage.ProcessStage.NoteDataFlowShapes, stage.ProcessStage.NoteDataFlowShape_stagedOrder) {
			if lastStageDecl != "ProcessStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "ProcessStage"
			}
			notedataflowshapeIdent := strings.Replace(notedataflowshape.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&process.NoteDataFlowShape{Name: %s}).Stage(stage.ProcessStage)", notedataflowshapeIdent, __gong__toRawStringLiteral(notedataflowshape.Name)))
			if lastStageVal != "ProcessStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "ProcessStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", notedataflowshapeIdent, __gong__toRawStringLiteral(notedataflowshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.StartRatio = %f", notedataflowshapeIdent, notedataflowshape.StartRatio))
			values.WriteString(fmt.Sprintf("\n\t%s.EndRatio = %f", notedataflowshapeIdent, notedataflowshape.EndRatio))
			if notedataflowshape.StartOrientation.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.StartOrientation = process.%s", notedataflowshapeIdent, notedataflowshape.StartOrientation.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.StartOrientation = \"\"", notedataflowshapeIdent))
			}
			if notedataflowshape.EndOrientation.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.EndOrientation = process.%s", notedataflowshapeIdent, notedataflowshape.EndOrientation.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.EndOrientation = \"\"", notedataflowshapeIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.CornerOffsetRatio = %f", notedataflowshapeIdent, notedataflowshape.CornerOffsetRatio))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", notedataflowshapeIdent, notedataflowshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", notedataflowshapeIdent, notedataflowshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", notedataflowshapeIdent, __gong__toRawStringLiteral(notedataflowshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", notedataflowshapeIdent, notedataflowshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", notedataflowshapeIdent, notedataflowshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", notedataflowshapeIdent, __gong__toRawStringLiteral(notedataflowshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", notedataflowshapeIdent, __gong__toRawStringLiteral(notedataflowshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", notedataflowshapeIdent, __gong__toRawStringLiteral(notedataflowshape.FontColor)))
			if notedataflowshape.Note != nil {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(notedataflowshape.Note.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Note = %s", notedataflowshapeIdent, targetIdent))
			}
			if notedataflowshape.DataFlow != nil {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(notedataflowshape.DataFlow.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.DataFlow = %s", notedataflowshapeIdent, targetIdent))
			}
		}
	}
	if stage.ProcessStage != nil {
		for _, noteshape := range __gong__sortStageSetInstances(stage.ProcessStage.NoteShapes, stage.ProcessStage.NoteShape_stagedOrder) {
			if lastStageDecl != "ProcessStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "ProcessStage"
			}
			noteshapeIdent := strings.Replace(noteshape.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&process.NoteShape{Name: %s}).Stage(stage.ProcessStage)", noteshapeIdent, __gong__toRawStringLiteral(noteshape.Name)))
			if lastStageVal != "ProcessStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "ProcessStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", noteshapeIdent, __gong__toRawStringLiteral(noteshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", noteshapeIdent, noteshape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", noteshapeIdent, noteshape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", noteshapeIdent, noteshape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", noteshapeIdent, noteshape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", noteshapeIdent, noteshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", noteshapeIdent, noteshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Color = %s", noteshapeIdent, __gong__toRawStringLiteral(noteshape.Color)))
			values.WriteString(fmt.Sprintf("\n\t%s.FillOpacity = %f", noteshapeIdent, noteshape.FillOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", noteshapeIdent, __gong__toRawStringLiteral(noteshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", noteshapeIdent, noteshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", noteshapeIdent, noteshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", noteshapeIdent, __gong__toRawStringLiteral(noteshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.RX = %f", noteshapeIdent, noteshape.RX))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", noteshapeIdent, __gong__toRawStringLiteral(noteshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontWeight = %s", noteshapeIdent, __gong__toRawStringLiteral(noteshape.FontWeight)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", noteshapeIdent, __gong__toRawStringLiteral(noteshape.FontColor)))
			if noteshape.Note != nil {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(noteshape.Note.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Note = %s", noteshapeIdent, targetIdent))
			}
		}
	}
	if stage.ProcessStage != nil {
		for _, notetaskshape := range __gong__sortStageSetInstances(stage.ProcessStage.NoteTaskShapes, stage.ProcessStage.NoteTaskShape_stagedOrder) {
			if lastStageDecl != "ProcessStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "ProcessStage"
			}
			notetaskshapeIdent := strings.Replace(notetaskshape.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&process.NoteTaskShape{Name: %s}).Stage(stage.ProcessStage)", notetaskshapeIdent, __gong__toRawStringLiteral(notetaskshape.Name)))
			if lastStageVal != "ProcessStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "ProcessStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", notetaskshapeIdent, __gong__toRawStringLiteral(notetaskshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.StartRatio = %f", notetaskshapeIdent, notetaskshape.StartRatio))
			values.WriteString(fmt.Sprintf("\n\t%s.EndRatio = %f", notetaskshapeIdent, notetaskshape.EndRatio))
			if notetaskshape.StartOrientation.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.StartOrientation = process.%s", notetaskshapeIdent, notetaskshape.StartOrientation.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.StartOrientation = \"\"", notetaskshapeIdent))
			}
			if notetaskshape.EndOrientation.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.EndOrientation = process.%s", notetaskshapeIdent, notetaskshape.EndOrientation.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.EndOrientation = \"\"", notetaskshapeIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.CornerOffsetRatio = %f", notetaskshapeIdent, notetaskshape.CornerOffsetRatio))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", notetaskshapeIdent, notetaskshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", notetaskshapeIdent, notetaskshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", notetaskshapeIdent, __gong__toRawStringLiteral(notetaskshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", notetaskshapeIdent, notetaskshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", notetaskshapeIdent, notetaskshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", notetaskshapeIdent, __gong__toRawStringLiteral(notetaskshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", notetaskshapeIdent, __gong__toRawStringLiteral(notetaskshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", notetaskshapeIdent, __gong__toRawStringLiteral(notetaskshape.FontColor)))
			if notetaskshape.Note != nil {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(notetaskshape.Note.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Note = %s", notetaskshapeIdent, targetIdent))
			}
			if notetaskshape.Task != nil {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(notetaskshape.Task.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Task = %s", notetaskshapeIdent, targetIdent))
			}
		}
	}
	if stage.ProcessStage != nil {
		for _, participant := range __gong__sortStageSetInstances(stage.ProcessStage.Participants, stage.ProcessStage.Participant_stagedOrder) {
			if lastStageDecl != "ProcessStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "ProcessStage"
			}
			participantIdent := strings.Replace(participant.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&process.Participant{Name: %s}).Stage(stage.ProcessStage)", participantIdent, __gong__toRawStringLiteral(participant.Name)))
			if lastStageVal != "ProcessStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "ProcessStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", participantIdent, __gong__toRawStringLiteral(participant.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsProcessResource = %t", participantIdent, participant.IsProcessResource))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", participantIdent, __gong__toRawStringLiteral(participant.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.SVG = %s", participantIdent, __gong__toRawStringLiteral(participant.SVG)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsSVG48x48 = %t", participantIdent, participant.IsSVG48x48))
			values.WriteString(fmt.Sprintf("\n\t%s.IsResourcesNodeExpanded = %t", participantIdent, participant.IsResourcesNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", participantIdent, __gong__toRawStringLiteral(participant.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", participantIdent, participant.IsExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsTasksNodeExpanded = %t", participantIdent, participant.IsTasksNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsControlFlowsNodeExpanded = %t", participantIdent, participant.IsControlFlowsNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsDataFlowsNodeExpanded = %t", participantIdent, participant.IsDataFlowsNodeExpanded))
			for _, elem := range participant.Resources {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Resources = append(%s.Resources, %s)", participantIdent, participantIdent, targetIdent))
			}
			for _, elem := range participant.Tasks {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Tasks = append(%s.Tasks, %s)", participantIdent, participantIdent, targetIdent))
			}
			for _, elem := range participant.ControlFlows {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ControlFlows = append(%s.ControlFlows, %s)", participantIdent, participantIdent, targetIdent))
			}
			for _, elem := range participant.TaskWhoseOutControlFlowsNodeIsExpanded {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.TaskWhoseOutControlFlowsNodeIsExpanded = append(%s.TaskWhoseOutControlFlowsNodeIsExpanded, %s)", participantIdent, participantIdent, targetIdent))
			}
			for _, elem := range participant.TaskWhoseInControlFlowsNodeIsExpanded {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.TaskWhoseInControlFlowsNodeIsExpanded = append(%s.TaskWhoseInControlFlowsNodeIsExpanded, %s)", participantIdent, participantIdent, targetIdent))
			}
			for _, elem := range participant.TaskWhoseOutDataFlowsNodeIsExpanded {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.TaskWhoseOutDataFlowsNodeIsExpanded = append(%s.TaskWhoseOutDataFlowsNodeIsExpanded, %s)", participantIdent, participantIdent, targetIdent))
			}
			for _, elem := range participant.TaskWhoseInDataFlowsNodeIsExpanded {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.TaskWhoseInDataFlowsNodeIsExpanded = append(%s.TaskWhoseInDataFlowsNodeIsExpanded, %s)", participantIdent, participantIdent, targetIdent))
			}
		}
	}
	if stage.ProcessStage != nil {
		for _, participantshape := range __gong__sortStageSetInstances(stage.ProcessStage.ParticipantShapes, stage.ProcessStage.ParticipantShape_stagedOrder) {
			if lastStageDecl != "ProcessStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "ProcessStage"
			}
			participantshapeIdent := strings.Replace(participantshape.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&process.ParticipantShape{Name: %s}).Stage(stage.ProcessStage)", participantshapeIdent, __gong__toRawStringLiteral(participantshape.Name)))
			if lastStageVal != "ProcessStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "ProcessStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", participantshapeIdent, __gong__toRawStringLiteral(participantshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", participantshapeIdent, participantshape.IsExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", participantshapeIdent, participantshape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", participantshapeIdent, participantshape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", participantshapeIdent, participantshape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", participantshapeIdent, participantshape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", participantshapeIdent, participantshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", participantshapeIdent, participantshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Color = %s", participantshapeIdent, __gong__toRawStringLiteral(participantshape.Color)))
			values.WriteString(fmt.Sprintf("\n\t%s.FillOpacity = %f", participantshapeIdent, participantshape.FillOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", participantshapeIdent, __gong__toRawStringLiteral(participantshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", participantshapeIdent, participantshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", participantshapeIdent, participantshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", participantshapeIdent, __gong__toRawStringLiteral(participantshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.RX = %f", participantshapeIdent, participantshape.RX))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", participantshapeIdent, __gong__toRawStringLiteral(participantshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontWeight = %s", participantshapeIdent, __gong__toRawStringLiteral(participantshape.FontWeight)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", participantshapeIdent, __gong__toRawStringLiteral(participantshape.FontColor)))
			values.WriteString(fmt.Sprintf("\n\t%s.WidthWeight = %f", participantshapeIdent, participantshape.WidthWeight))
			if participantshape.Participant != nil {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(participantshape.Participant.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Participant = %s", participantshapeIdent, targetIdent))
			}
		}
	}
	if stage.ProcessStage != nil {
		for _, process := range __gong__sortStageSetInstances(stage.ProcessStage.Processs, stage.ProcessStage.Process_stagedOrder) {
			if lastStageDecl != "ProcessStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "ProcessStage"
			}
			processIdent := strings.Replace(process.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&process.Process{Name: %s}).Stage(stage.ProcessStage)", processIdent, __gong__toRawStringLiteral(process.Name)))
			if lastStageVal != "ProcessStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "ProcessStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", processIdent, __gong__toRawStringLiteral(process.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", processIdent, __gong__toRawStringLiteral(process.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", processIdent, __gong__toRawStringLiteral(process.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", processIdent, process.IsExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.SVG = %s", processIdent, __gong__toRawStringLiteral(process.SVG)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsSVG48x48 = %t", processIdent, process.IsSVG48x48))
			values.WriteString(fmt.Sprintf("\n\t%s.IsSubProcessNodeExpanded = %t", processIdent, process.IsSubProcessNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsDataFlowsNodeExpanded = %t", processIdent, process.IsDataFlowsNodeExpanded))
			for _, elem := range process.DiagramProcesss {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.DiagramProcesss = append(%s.DiagramProcesss, %s)", processIdent, processIdent, targetIdent))
			}
			for _, elem := range process.DiagramProcessWhoseNodeIsExpanded {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.DiagramProcessWhoseNodeIsExpanded = append(%s.DiagramProcessWhoseNodeIsExpanded, %s)", processIdent, processIdent, targetIdent))
			}
			for _, elem := range process.SubProcesses {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.SubProcesses = append(%s.SubProcesses, %s)", processIdent, processIdent, targetIdent))
			}
			for _, elem := range process.Participants {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Participants = append(%s.Participants, %s)", processIdent, processIdent, targetIdent))
			}
			for _, elem := range process.ParticipantWhoseNodeIsExpanded {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ParticipantWhoseNodeIsExpanded = append(%s.ParticipantWhoseNodeIsExpanded, %s)", processIdent, processIdent, targetIdent))
			}
			for _, elem := range process.DataFlows {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.DataFlows = append(%s.DataFlows, %s)", processIdent, processIdent, targetIdent))
			}
			for _, elem := range process.ExternalParticipants {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ExternalParticipants = append(%s.ExternalParticipants, %s)", processIdent, processIdent, targetIdent))
			}
			for _, elem := range process.ExternalParticipantWhoseNodeIsExpanded {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ExternalParticipantWhoseNodeIsExpanded = append(%s.ExternalParticipantWhoseNodeIsExpanded, %s)", processIdent, processIdent, targetIdent))
			}
		}
	}
	if stage.ProcessStage != nil {
		for _, processshape := range __gong__sortStageSetInstances(stage.ProcessStage.ProcessShapes, stage.ProcessStage.ProcessShape_stagedOrder) {
			if lastStageDecl != "ProcessStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "ProcessStage"
			}
			processshapeIdent := strings.Replace(processshape.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&process.ProcessShape{Name: %s}).Stage(stage.ProcessStage)", processshapeIdent, __gong__toRawStringLiteral(processshape.Name)))
			if lastStageVal != "ProcessStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "ProcessStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", processshapeIdent, __gong__toRawStringLiteral(processshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", processshapeIdent, processshape.IsExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", processshapeIdent, processshape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", processshapeIdent, processshape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", processshapeIdent, processshape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", processshapeIdent, processshape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", processshapeIdent, processshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", processshapeIdent, processshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Color = %s", processshapeIdent, __gong__toRawStringLiteral(processshape.Color)))
			values.WriteString(fmt.Sprintf("\n\t%s.FillOpacity = %f", processshapeIdent, processshape.FillOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", processshapeIdent, __gong__toRawStringLiteral(processshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", processshapeIdent, processshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", processshapeIdent, processshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", processshapeIdent, __gong__toRawStringLiteral(processshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.RX = %f", processshapeIdent, processshape.RX))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", processshapeIdent, __gong__toRawStringLiteral(processshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontWeight = %s", processshapeIdent, __gong__toRawStringLiteral(processshape.FontWeight)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", processshapeIdent, __gong__toRawStringLiteral(processshape.FontColor)))
			if processshape.Process != nil {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(processshape.Process.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Process = %s", processshapeIdent, targetIdent))
			}
		}
	}
	if stage.ProcessStage != nil {
		for _, resource := range __gong__sortStageSetInstances(stage.ProcessStage.Resources, stage.ProcessStage.Resource_stagedOrder) {
			if lastStageDecl != "ProcessStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "ProcessStage"
			}
			resourceIdent := strings.Replace(resource.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&process.Resource{Name: %s}).Stage(stage.ProcessStage)", resourceIdent, __gong__toRawStringLiteral(resource.Name)))
			if lastStageVal != "ProcessStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "ProcessStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", resourceIdent, __gong__toRawStringLiteral(resource.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Acronym = %s", resourceIdent, __gong__toRawStringLiteral(resource.Acronym)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", resourceIdent, __gong__toRawStringLiteral(resource.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsSubResourcesNodeExpanded = %t", resourceIdent, resource.IsSubResourcesNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", resourceIdent, __gong__toRawStringLiteral(resource.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", resourceIdent, resource.IsExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.SVG = %s", resourceIdent, __gong__toRawStringLiteral(resource.SVG)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsSVG48x48 = %t", resourceIdent, resource.IsSVG48x48))
			for _, elem := range resource.SubResources {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.SubResources = append(%s.SubResources, %s)", resourceIdent, resourceIdent, targetIdent))
			}
		}
	}
	if stage.ProcessStage != nil {
		for _, task := range __gong__sortStageSetInstances(stage.ProcessStage.Tasks, stage.ProcessStage.Task_stagedOrder) {
			if lastStageDecl != "ProcessStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "ProcessStage"
			}
			taskIdent := strings.Replace(task.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&process.Task{Name: %s}).Stage(stage.ProcessStage)", taskIdent, __gong__toRawStringLiteral(task.Name)))
			if lastStageVal != "ProcessStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "ProcessStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", taskIdent, __gong__toRawStringLiteral(task.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", taskIdent, __gong__toRawStringLiteral(task.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", taskIdent, __gong__toRawStringLiteral(task.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", taskIdent, task.IsExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsStartTask = %t", taskIdent, task.IsStartTask))
			values.WriteString(fmt.Sprintf("\n\t%s.IsEndTask = %t", taskIdent, task.IsEndTask))
			values.WriteString(fmt.Sprintf("\n\t%s.IsForkJoin = %t", taskIdent, task.IsForkJoin))
			values.WriteString(fmt.Sprintf("\n\t%s.IsDecisionNode = %t", taskIdent, task.IsDecisionNode))
			values.WriteString(fmt.Sprintf("\n\t%s.IsTaskNameNotProcessName = %t", taskIdent, task.IsTaskNameNotProcessName))
			if task.Type != nil {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(task.Type.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Type = %s", taskIdent, targetIdent))
			}
		}
	}
	if stage.ProcessStage != nil {
		for _, taskshape := range __gong__sortStageSetInstances(stage.ProcessStage.TaskShapes, stage.ProcessStage.TaskShape_stagedOrder) {
			if lastStageDecl != "ProcessStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "ProcessStage"
			}
			taskshapeIdent := strings.Replace(taskshape.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&process.TaskShape{Name: %s}).Stage(stage.ProcessStage)", taskshapeIdent, __gong__toRawStringLiteral(taskshape.Name)))
			if lastStageVal != "ProcessStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "ProcessStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", taskshapeIdent, __gong__toRawStringLiteral(taskshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", taskshapeIdent, taskshape.IsExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsVertical = %t", taskshapeIdent, taskshape.IsVertical))
			values.WriteString(fmt.Sprintf("\n\t%s.IsNameDisplayed = %t", taskshapeIdent, taskshape.IsNameDisplayed))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", taskshapeIdent, taskshape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", taskshapeIdent, taskshape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", taskshapeIdent, taskshape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", taskshapeIdent, taskshape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", taskshapeIdent, taskshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", taskshapeIdent, taskshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Color = %s", taskshapeIdent, __gong__toRawStringLiteral(taskshape.Color)))
			values.WriteString(fmt.Sprintf("\n\t%s.FillOpacity = %f", taskshapeIdent, taskshape.FillOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", taskshapeIdent, __gong__toRawStringLiteral(taskshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", taskshapeIdent, taskshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", taskshapeIdent, taskshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", taskshapeIdent, __gong__toRawStringLiteral(taskshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.RX = %f", taskshapeIdent, taskshape.RX))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", taskshapeIdent, __gong__toRawStringLiteral(taskshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontWeight = %s", taskshapeIdent, __gong__toRawStringLiteral(taskshape.FontWeight)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", taskshapeIdent, __gong__toRawStringLiteral(taskshape.FontColor)))
			if taskshape.Task != nil {
				if lastStagePtr != "ProcessStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ProcessStage"
				}
				targetIdent := strings.Replace(taskshape.Task.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Task = %s", taskshapeIdent, targetIdent))
			}
		}
	}
	if stage.StructureStage != nil {
		for _, allocatedresourceshape := range __gong__sortStageSetInstances(stage.StructureStage.AllocatedResourceShapes, stage.StructureStage.AllocatedResourceShape_stagedOrder) {
			if lastStageDecl != "StructureStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "StructureStage"
			}
			allocatedresourceshapeIdent := strings.Replace(allocatedresourceshape.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&structure.AllocatedResourceShape{Name: %s}).Stage(stage.StructureStage)", allocatedresourceshapeIdent, __gong__toRawStringLiteral(allocatedresourceshape.Name)))
			if lastStageVal != "StructureStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "StructureStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", allocatedresourceshapeIdent, __gong__toRawStringLiteral(allocatedresourceshape.Name)))
			if allocatedresourceshape.Part != nil {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(allocatedresourceshape.Part.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Part = %s", allocatedresourceshapeIdent, targetIdent))
			}
			if allocatedresourceshape.Resource != nil {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(allocatedresourceshape.Resource.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Resource = %s", allocatedresourceshapeIdent, targetIdent))
			}
		}
	}
	if stage.StructureStage != nil {
		for _, allocatedsystemshape := range __gong__sortStageSetInstances(stage.StructureStage.AllocatedSystemShapes, stage.StructureStage.AllocatedSystemShape_stagedOrder) {
			if lastStageDecl != "StructureStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "StructureStage"
			}
			allocatedsystemshapeIdent := strings.Replace(allocatedsystemshape.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&structure.AllocatedSystemShape{Name: %s}).Stage(stage.StructureStage)", allocatedsystemshapeIdent, __gong__toRawStringLiteral(allocatedsystemshape.Name)))
			if lastStageVal != "StructureStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "StructureStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", allocatedsystemshapeIdent, __gong__toRawStringLiteral(allocatedsystemshape.Name)))
			if allocatedsystemshape.Part != nil {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(allocatedsystemshape.Part.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Part = %s", allocatedsystemshapeIdent, targetIdent))
			}
			if allocatedsystemshape.System != nil {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(allocatedsystemshape.System.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.System = %s", allocatedsystemshapeIdent, targetIdent))
			}
		}
	}
	if stage.StructureStage != nil {
		for _, controlflow := range __gong__sortStageSetInstances(stage.StructureStage.ControlFlows, stage.StructureStage.ControlFlow_stagedOrder) {
			if lastStageDecl != "StructureStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "StructureStage"
			}
			controlflowIdent := strings.Replace(controlflow.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&structure.ControlFlow{Name: %s}).Stage(stage.StructureStage)", controlflowIdent, __gong__toRawStringLiteral(controlflow.Name)))
			if lastStageVal != "StructureStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "StructureStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", controlflowIdent, __gong__toRawStringLiteral(controlflow.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", controlflowIdent, __gong__toRawStringLiteral(controlflow.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", controlflowIdent, __gong__toRawStringLiteral(controlflow.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", controlflowIdent, controlflow.IsExpanded))
			if controlflow.Start != nil {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(controlflow.Start.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Start = %s", controlflowIdent, targetIdent))
			}
			if controlflow.End != nil {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(controlflow.End.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.End = %s", controlflowIdent, targetIdent))
			}
		}
	}
	if stage.StructureStage != nil {
		for _, controlflowshape := range __gong__sortStageSetInstances(stage.StructureStage.ControlFlowShapes, stage.StructureStage.ControlFlowShape_stagedOrder) {
			if lastStageDecl != "StructureStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "StructureStage"
			}
			controlflowshapeIdent := strings.Replace(controlflowshape.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&structure.ControlFlowShape{Name: %s}).Stage(stage.StructureStage)", controlflowshapeIdent, __gong__toRawStringLiteral(controlflowshape.Name)))
			if lastStageVal != "StructureStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "StructureStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", controlflowshapeIdent, __gong__toRawStringLiteral(controlflowshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.StartRatio = %f", controlflowshapeIdent, controlflowshape.StartRatio))
			values.WriteString(fmt.Sprintf("\n\t%s.EndRatio = %f", controlflowshapeIdent, controlflowshape.EndRatio))
			if controlflowshape.StartOrientation.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.StartOrientation = structure.%s", controlflowshapeIdent, controlflowshape.StartOrientation.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.StartOrientation = \"\"", controlflowshapeIdent))
			}
			if controlflowshape.EndOrientation.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.EndOrientation = structure.%s", controlflowshapeIdent, controlflowshape.EndOrientation.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.EndOrientation = \"\"", controlflowshapeIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.CornerOffsetRatio = %f", controlflowshapeIdent, controlflowshape.CornerOffsetRatio))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", controlflowshapeIdent, controlflowshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", controlflowshapeIdent, controlflowshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", controlflowshapeIdent, __gong__toRawStringLiteral(controlflowshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", controlflowshapeIdent, controlflowshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", controlflowshapeIdent, controlflowshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", controlflowshapeIdent, __gong__toRawStringLiteral(controlflowshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", controlflowshapeIdent, __gong__toRawStringLiteral(controlflowshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", controlflowshapeIdent, __gong__toRawStringLiteral(controlflowshape.FontColor)))
			if controlflowshape.ControlFlow != nil {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(controlflowshape.ControlFlow.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ControlFlow = %s", controlflowshapeIdent, targetIdent))
			}
			if controlflowshape.ParentPartShape != nil {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(controlflowshape.ParentPartShape.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ParentPartShape = %s", controlflowshapeIdent, targetIdent))
			}
		}
	}
	if stage.StructureStage != nil {
		for _, controlpointshape := range __gong__sortStageSetInstances(stage.StructureStage.ControlPointShapes, stage.StructureStage.ControlPointShape_stagedOrder) {
			if lastStageDecl != "StructureStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "StructureStage"
			}
			controlpointshapeIdent := strings.Replace(controlpointshape.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&structure.ControlPointShape{Name: %s}).Stage(stage.StructureStage)", controlpointshapeIdent, __gong__toRawStringLiteral(controlpointshape.Name)))
			if lastStageVal != "StructureStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "StructureStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", controlpointshapeIdent, __gong__toRawStringLiteral(controlpointshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.X_Relative = %f", controlpointshapeIdent, controlpointshape.X_Relative))
			values.WriteString(fmt.Sprintf("\n\t%s.Y_Relative = %f", controlpointshapeIdent, controlpointshape.Y_Relative))
			values.WriteString(fmt.Sprintf("\n\t%s.IsStartShapeTheClosestShape = %t", controlpointshapeIdent, controlpointshape.IsStartShapeTheClosestShape))
		}
	}
	if stage.StructureStage != nil {
		for _, data := range __gong__sortStageSetInstances(stage.StructureStage.Datas, stage.StructureStage.Data_stagedOrder) {
			if lastStageDecl != "StructureStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "StructureStage"
			}
			dataIdent := strings.Replace(data.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&structure.Data{Name: %s}).Stage(stage.StructureStage)", dataIdent, __gong__toRawStringLiteral(data.Name)))
			if lastStageVal != "StructureStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "StructureStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", dataIdent, __gong__toRawStringLiteral(data.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Acronym = %s", dataIdent, __gong__toRawStringLiteral(data.Acronym)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", dataIdent, __gong__toRawStringLiteral(data.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsSubDatasNodeExpanded = %t", dataIdent, data.IsSubDatasNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", dataIdent, __gong__toRawStringLiteral(data.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", dataIdent, data.IsExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.SVG_Path = %s", dataIdent, __gong__toRawStringLiteral(data.SVG_Path)))
			values.WriteString(fmt.Sprintf("\n\t%s.InverseAppliedScaling = %f", dataIdent, data.InverseAppliedScaling))
			for _, elem := range data.SubDatas {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.SubDatas = append(%s.SubDatas, %s)", dataIdent, dataIdent, targetIdent))
			}
		}
	}
	if stage.StructureStage != nil {
		for _, dataflow := range __gong__sortStageSetInstances(stage.StructureStage.DataFlows, stage.StructureStage.DataFlow_stagedOrder) {
			if lastStageDecl != "StructureStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "StructureStage"
			}
			dataflowIdent := strings.Replace(dataflow.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&structure.DataFlow{Name: %s}).Stage(stage.StructureStage)", dataflowIdent, __gong__toRawStringLiteral(dataflow.Name)))
			if lastStageVal != "StructureStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "StructureStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", dataflowIdent, __gong__toRawStringLiteral(dataflow.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", dataflowIdent, __gong__toRawStringLiteral(dataflow.Description)))
			if dataflow.Direction.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.Direction = structure.%s", dataflowIdent, dataflow.Direction.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.Direction = \"\"", dataflowIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.IsDatasNodeExpanded = %t", dataflowIdent, dataflow.IsDatasNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsProtocolNodeExpanded = %t", dataflowIdent, dataflow.IsProtocolNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", dataflowIdent, __gong__toRawStringLiteral(dataflow.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", dataflowIdent, dataflow.IsExpanded))
			if dataflow.Type.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.Type = structure.%s", dataflowIdent, dataflow.Type.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.Type = \"\"", dataflowIdent))
			}
			if dataflow.StartPort != nil {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(dataflow.StartPort.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.StartPort = %s", dataflowIdent, targetIdent))
			}
			if dataflow.EndPort != nil {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(dataflow.EndPort.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.EndPort = %s", dataflowIdent, targetIdent))
			}
			if dataflow.StartExternalPart != nil {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(dataflow.StartExternalPart.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.StartExternalPart = %s", dataflowIdent, targetIdent))
			}
			if dataflow.EndExternalPart != nil {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(dataflow.EndExternalPart.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.EndExternalPart = %s", dataflowIdent, targetIdent))
			}
			for _, elem := range dataflow.Datas {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Datas = append(%s.Datas, %s)", dataflowIdent, dataflowIdent, targetIdent))
			}
			if dataflow.Protocol != nil {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(dataflow.Protocol.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Protocol = %s", dataflowIdent, targetIdent))
			}
		}
	}
	if stage.StructureStage != nil {
		for _, dataflowshape := range __gong__sortStageSetInstances(stage.StructureStage.DataFlowShapes, stage.StructureStage.DataFlowShape_stagedOrder) {
			if lastStageDecl != "StructureStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "StructureStage"
			}
			dataflowshapeIdent := strings.Replace(dataflowshape.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&structure.DataFlowShape{Name: %s}).Stage(stage.StructureStage)", dataflowshapeIdent, __gong__toRawStringLiteral(dataflowshape.Name)))
			if lastStageVal != "StructureStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "StructureStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", dataflowshapeIdent, __gong__toRawStringLiteral(dataflowshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsProtocolNodeExpanded = %t", dataflowshapeIdent, dataflowshape.IsProtocolNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsOrthogonal = %t", dataflowshapeIdent, dataflowshape.IsOrthogonal))
			values.WriteString(fmt.Sprintf("\n\t%s.StartRatio = %f", dataflowshapeIdent, dataflowshape.StartRatio))
			values.WriteString(fmt.Sprintf("\n\t%s.EndRatio = %f", dataflowshapeIdent, dataflowshape.EndRatio))
			if dataflowshape.StartOrientation.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.StartOrientation = structure.%s", dataflowshapeIdent, dataflowshape.StartOrientation.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.StartOrientation = \"\"", dataflowshapeIdent))
			}
			if dataflowshape.EndOrientation.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.EndOrientation = structure.%s", dataflowshapeIdent, dataflowshape.EndOrientation.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.EndOrientation = \"\"", dataflowshapeIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.CornerOffsetRatio = %f", dataflowshapeIdent, dataflowshape.CornerOffsetRatio))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", dataflowshapeIdent, dataflowshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", dataflowshapeIdent, dataflowshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", dataflowshapeIdent, __gong__toRawStringLiteral(dataflowshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", dataflowshapeIdent, dataflowshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", dataflowshapeIdent, dataflowshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", dataflowshapeIdent, __gong__toRawStringLiteral(dataflowshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", dataflowshapeIdent, __gong__toRawStringLiteral(dataflowshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", dataflowshapeIdent, __gong__toRawStringLiteral(dataflowshape.FontColor)))
			if dataflowshape.DataFlow != nil {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(dataflowshape.DataFlow.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.DataFlow = %s", dataflowshapeIdent, targetIdent))
			}
			if dataflowshape.ParentPartShape != nil {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(dataflowshape.ParentPartShape.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ParentPartShape = %s", dataflowshapeIdent, targetIdent))
			}
			if dataflowshape.StartPortShape != nil {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(dataflowshape.StartPortShape.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.StartPortShape = %s", dataflowshapeIdent, targetIdent))
			}
			if dataflowshape.EndPortShape != nil {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(dataflowshape.EndPortShape.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.EndPortShape = %s", dataflowshapeIdent, targetIdent))
			}
			for _, elem := range dataflowshape.ControlPointShapes {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ControlPointShapes = append(%s.ControlPointShapes, %s)", dataflowshapeIdent, dataflowshapeIdent, targetIdent))
			}
		}
	}
	if stage.StructureStage != nil {
		for _, datashape := range __gong__sortStageSetInstances(stage.StructureStage.DataShapes, stage.StructureStage.DataShape_stagedOrder) {
			if lastStageDecl != "StructureStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "StructureStage"
			}
			datashapeIdent := strings.Replace(datashape.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&structure.DataShape{Name: %s}).Stage(stage.StructureStage)", datashapeIdent, __gong__toRawStringLiteral(datashape.Name)))
			if lastStageVal != "StructureStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "StructureStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", datashapeIdent, __gong__toRawStringLiteral(datashape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", datashapeIdent, datashape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", datashapeIdent, datashape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", datashapeIdent, datashape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", datashapeIdent, datashape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", datashapeIdent, datashape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", datashapeIdent, datashape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Color = %s", datashapeIdent, __gong__toRawStringLiteral(datashape.Color)))
			values.WriteString(fmt.Sprintf("\n\t%s.FillOpacity = %f", datashapeIdent, datashape.FillOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", datashapeIdent, __gong__toRawStringLiteral(datashape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", datashapeIdent, datashape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", datashapeIdent, datashape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", datashapeIdent, __gong__toRawStringLiteral(datashape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.RX = %f", datashapeIdent, datashape.RX))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", datashapeIdent, __gong__toRawStringLiteral(datashape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontWeight = %s", datashapeIdent, __gong__toRawStringLiteral(datashape.FontWeight)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", datashapeIdent, __gong__toRawStringLiteral(datashape.FontColor)))
			if datashape.Data != nil {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(datashape.Data.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Data = %s", datashapeIdent, targetIdent))
			}
			if datashape.DataFlow != nil {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(datashape.DataFlow.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.DataFlow = %s", datashapeIdent, targetIdent))
			}
			if datashape.DataFlowShape != nil {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(datashape.DataFlowShape.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.DataFlowShape = %s", datashapeIdent, targetIdent))
			}
		}
	}
	if stage.StructureStage != nil {
		for _, diagramlayerstate := range __gong__sortStageSetInstances(stage.StructureStage.DiagramLayerStates, stage.StructureStage.DiagramLayerState_stagedOrder) {
			if lastStageDecl != "StructureStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "StructureStage"
			}
			diagramlayerstateIdent := strings.Replace(diagramlayerstate.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&structure.DiagramLayerState{Name: %s}).Stage(stage.StructureStage)", diagramlayerstateIdent, __gong__toRawStringLiteral(diagramlayerstate.Name)))
			if lastStageVal != "StructureStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "StructureStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", diagramlayerstateIdent, __gong__toRawStringLiteral(diagramlayerstate.Name)))
			if diagramlayerstate.DiagramStructure != nil {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(diagramlayerstate.DiagramStructure.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.DiagramStructure = %s", diagramlayerstateIdent, targetIdent))
			}
			if diagramlayerstate.LayerDefinition != nil {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(diagramlayerstate.LayerDefinition.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.LayerDefinition = %s", diagramlayerstateIdent, targetIdent))
			}
		}
	}
	if stage.StructureStage != nil {
		for _, diagramstructure := range __gong__sortStageSetInstances(stage.StructureStage.DiagramStructures, stage.StructureStage.DiagramStructure_stagedOrder) {
			if lastStageDecl != "StructureStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "StructureStage"
			}
			diagramstructureIdent := strings.Replace(diagramstructure.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&structure.DiagramStructure{Name: %s}).Stage(stage.StructureStage)", diagramstructureIdent, __gong__toRawStringLiteral(diagramstructure.Name)))
			if lastStageVal != "StructureStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "StructureStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", diagramstructureIdent, __gong__toRawStringLiteral(diagramstructure.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", diagramstructureIdent, __gong__toRawStringLiteral(diagramstructure.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", diagramstructureIdent, __gong__toRawStringLiteral(diagramstructure.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", diagramstructureIdent, diagramstructure.IsExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsChecked = %t", diagramstructureIdent, diagramstructure.IsChecked))
			values.WriteString(fmt.Sprintf("\n\t%s.IsEditable_ = %t", diagramstructureIdent, diagramstructure.IsEditable_))
			values.WriteString(fmt.Sprintf("\n\t%s.IsShowPrefix = %t", diagramstructureIdent, diagramstructure.IsShowPrefix))
			values.WriteString(fmt.Sprintf("\n\t%s.IsShowPivotCorrespondences = %t", diagramstructureIdent, diagramstructure.IsShowPivotCorrespondences))
			values.WriteString(fmt.Sprintf("\n\t%s.DefaultBoxWidth = %f", diagramstructureIdent, diagramstructure.DefaultBoxWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.DefaultBoxHeigth = %f", diagramstructureIdent, diagramstructure.DefaultBoxHeigth))
			values.WriteString(fmt.Sprintf("\n\t%s.IsWithDiscretePorts = %t", diagramstructureIdent, diagramstructure.IsWithDiscretePorts))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", diagramstructureIdent, diagramstructure.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", diagramstructureIdent, diagramstructure.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsSystemsNodeExpanded = %t", diagramstructureIdent, diagramstructure.IsSystemsNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPartsNodeExpanded = %t", diagramstructureIdent, diagramstructure.IsPartsNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExternalPartsNodeExpanded = %t", diagramstructureIdent, diagramstructure.IsExternalPartsNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsNotesNodeExpanded = %t", diagramstructureIdent, diagramstructure.IsNotesNodeExpanded))
			for _, elem := range diagramstructure.System_Shapes {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.System_Shapes = append(%s.System_Shapes, %s)", diagramstructureIdent, diagramstructureIdent, targetIdent))
			}
			for _, elem := range diagramstructure.SystemsWhoseNodeIsExpanded {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.SystemsWhoseNodeIsExpanded = append(%s.SystemsWhoseNodeIsExpanded, %s)", diagramstructureIdent, diagramstructureIdent, targetIdent))
			}
			for _, elem := range diagramstructure.Part_Shapes {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Part_Shapes = append(%s.Part_Shapes, %s)", diagramstructureIdent, diagramstructureIdent, targetIdent))
			}
			for _, elem := range diagramstructure.PartWhoseNodeIsExpanded {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.PartWhoseNodeIsExpanded = append(%s.PartWhoseNodeIsExpanded, %s)", diagramstructureIdent, diagramstructureIdent, targetIdent))
			}
			for _, elem := range diagramstructure.ExternalPart_Shapes {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ExternalPart_Shapes = append(%s.ExternalPart_Shapes, %s)", diagramstructureIdent, diagramstructureIdent, targetIdent))
			}
			for _, elem := range diagramstructure.ExternalPartWhoseNodeIsExpanded {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ExternalPartWhoseNodeIsExpanded = append(%s.ExternalPartWhoseNodeIsExpanded, %s)", diagramstructureIdent, diagramstructureIdent, targetIdent))
			}
			for _, elem := range diagramstructure.ExternalPartsWhoseOutDataFlowsNodeIsExpanded {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ExternalPartsWhoseOutDataFlowsNodeIsExpanded = append(%s.ExternalPartsWhoseOutDataFlowsNodeIsExpanded, %s)", diagramstructureIdent, diagramstructureIdent, targetIdent))
			}
			for _, elem := range diagramstructure.ExternalPartsWhoseInDataFlowsNodeIsExpanded {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ExternalPartsWhoseInDataFlowsNodeIsExpanded = append(%s.ExternalPartsWhoseInDataFlowsNodeIsExpanded, %s)", diagramstructureIdent, diagramstructureIdent, targetIdent))
			}
			for _, elem := range diagramstructure.PortsWhoseNodeIsExpanded {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.PortsWhoseNodeIsExpanded = append(%s.PortsWhoseNodeIsExpanded, %s)", diagramstructureIdent, diagramstructureIdent, targetIdent))
			}
			for _, elem := range diagramstructure.Port_Shapes {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Port_Shapes = append(%s.Port_Shapes, %s)", diagramstructureIdent, diagramstructureIdent, targetIdent))
			}
			for _, elem := range diagramstructure.ControlFlowsWhoseNodeIsExpanded {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ControlFlowsWhoseNodeIsExpanded = append(%s.ControlFlowsWhoseNodeIsExpanded, %s)", diagramstructureIdent, diagramstructureIdent, targetIdent))
			}
			for _, elem := range diagramstructure.ControlFlow_Shapes {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ControlFlow_Shapes = append(%s.ControlFlow_Shapes, %s)", diagramstructureIdent, diagramstructureIdent, targetIdent))
			}
			for _, elem := range diagramstructure.DataFlowsWhoseNodeIsExpanded {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.DataFlowsWhoseNodeIsExpanded = append(%s.DataFlowsWhoseNodeIsExpanded, %s)", diagramstructureIdent, diagramstructureIdent, targetIdent))
			}
			for _, elem := range diagramstructure.DataFlow_Shapes {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.DataFlow_Shapes = append(%s.DataFlow_Shapes, %s)", diagramstructureIdent, diagramstructureIdent, targetIdent))
			}
			for _, elem := range diagramstructure.DatasWhoseNodeIsExpanded {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.DatasWhoseNodeIsExpanded = append(%s.DatasWhoseNodeIsExpanded, %s)", diagramstructureIdent, diagramstructureIdent, targetIdent))
			}
			for _, elem := range diagramstructure.Data_Shapes {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Data_Shapes = append(%s.Data_Shapes, %s)", diagramstructureIdent, diagramstructureIdent, targetIdent))
			}
			for _, elem := range diagramstructure.DataFlowsWhoseDataNodeIsExpanded {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.DataFlowsWhoseDataNodeIsExpanded = append(%s.DataFlowsWhoseDataNodeIsExpanded, %s)", diagramstructureIdent, diagramstructureIdent, targetIdent))
			}
			for _, elem := range diagramstructure.Protocol_Shapes {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Protocol_Shapes = append(%s.Protocol_Shapes, %s)", diagramstructureIdent, diagramstructureIdent, targetIdent))
			}
			for _, elem := range diagramstructure.ProtocolLayer_Shapes {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ProtocolLayer_Shapes = append(%s.ProtocolLayer_Shapes, %s)", diagramstructureIdent, diagramstructureIdent, targetIdent))
			}
			for _, elem := range diagramstructure.DataFlowsWhoseProtocolNodeIsExpanded {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.DataFlowsWhoseProtocolNodeIsExpanded = append(%s.DataFlowsWhoseProtocolNodeIsExpanded, %s)", diagramstructureIdent, diagramstructureIdent, targetIdent))
			}
			for _, elem := range diagramstructure.AllocatedResourcesWhoseNodeIsExpanded {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.AllocatedResourcesWhoseNodeIsExpanded = append(%s.AllocatedResourcesWhoseNodeIsExpanded, %s)", diagramstructureIdent, diagramstructureIdent, targetIdent))
			}
			for _, elem := range diagramstructure.AllocatedResourceShapes {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.AllocatedResourceShapes = append(%s.AllocatedResourceShapes, %s)", diagramstructureIdent, diagramstructureIdent, targetIdent))
			}
			for _, elem := range diagramstructure.AllocatedSystemesWhoseNodeIsExpanded {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.AllocatedSystemesWhoseNodeIsExpanded = append(%s.AllocatedSystemesWhoseNodeIsExpanded, %s)", diagramstructureIdent, diagramstructureIdent, targetIdent))
			}
			for _, elem := range diagramstructure.AllocatedSystemShapes {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.AllocatedSystemShapes = append(%s.AllocatedSystemShapes, %s)", diagramstructureIdent, diagramstructureIdent, targetIdent))
			}
			for _, elem := range diagramstructure.Note_Shapes {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Note_Shapes = append(%s.Note_Shapes, %s)", diagramstructureIdent, diagramstructureIdent, targetIdent))
			}
			for _, elem := range diagramstructure.NotesWhoseNodeIsExpanded {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.NotesWhoseNodeIsExpanded = append(%s.NotesWhoseNodeIsExpanded, %s)", diagramstructureIdent, diagramstructureIdent, targetIdent))
			}
			for _, elem := range diagramstructure.NotePortShapes {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.NotePortShapes = append(%s.NotePortShapes, %s)", diagramstructureIdent, diagramstructureIdent, targetIdent))
			}
			for _, elem := range diagramstructure.NotePartShapes {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.NotePartShapes = append(%s.NotePartShapes, %s)", diagramstructureIdent, diagramstructureIdent, targetIdent))
			}
			for _, elem := range diagramstructure.NoteDataFlowShapes {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.NoteDataFlowShapes = append(%s.NoteDataFlowShapes, %s)", diagramstructureIdent, diagramstructureIdent, targetIdent))
			}
		}
	}
	if stage.StructureStage != nil {
		for _, externalpartshape := range __gong__sortStageSetInstances(stage.StructureStage.ExternalPartShapes, stage.StructureStage.ExternalPartShape_stagedOrder) {
			if lastStageDecl != "StructureStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "StructureStage"
			}
			externalpartshapeIdent := strings.Replace(externalpartshape.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&structure.ExternalPartShape{Name: %s}).Stage(stage.StructureStage)", externalpartshapeIdent, __gong__toRawStringLiteral(externalpartshape.Name)))
			if lastStageVal != "StructureStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "StructureStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", externalpartshapeIdent, __gong__toRawStringLiteral(externalpartshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", externalpartshapeIdent, externalpartshape.IsExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", externalpartshapeIdent, externalpartshape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", externalpartshapeIdent, externalpartshape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", externalpartshapeIdent, externalpartshape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", externalpartshapeIdent, externalpartshape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", externalpartshapeIdent, externalpartshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", externalpartshapeIdent, externalpartshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Color = %s", externalpartshapeIdent, __gong__toRawStringLiteral(externalpartshape.Color)))
			values.WriteString(fmt.Sprintf("\n\t%s.FillOpacity = %f", externalpartshapeIdent, externalpartshape.FillOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", externalpartshapeIdent, __gong__toRawStringLiteral(externalpartshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", externalpartshapeIdent, externalpartshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", externalpartshapeIdent, externalpartshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", externalpartshapeIdent, __gong__toRawStringLiteral(externalpartshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.RX = %f", externalpartshapeIdent, externalpartshape.RX))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", externalpartshapeIdent, __gong__toRawStringLiteral(externalpartshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontWeight = %s", externalpartshapeIdent, __gong__toRawStringLiteral(externalpartshape.FontWeight)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", externalpartshapeIdent, __gong__toRawStringLiteral(externalpartshape.FontColor)))
			values.WriteString(fmt.Sprintf("\n\t%s.TailHeigth = %f", externalpartshapeIdent, externalpartshape.TailHeigth))
			if externalpartshape.Part != nil {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(externalpartshape.Part.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Part = %s", externalpartshapeIdent, targetIdent))
			}
		}
	}
	if stage.StructureStage != nil {
		for _, layerdefinition := range __gong__sortStageSetInstances(stage.StructureStage.LayerDefinitions, stage.StructureStage.LayerDefinition_stagedOrder) {
			if lastStageDecl != "StructureStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "StructureStage"
			}
			layerdefinitionIdent := strings.Replace(layerdefinition.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&structure.LayerDefinition{Name: %s}).Stage(stage.StructureStage)", layerdefinitionIdent, __gong__toRawStringLiteral(layerdefinition.Name)))
			if lastStageVal != "StructureStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "StructureStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", layerdefinitionIdent, __gong__toRawStringLiteral(layerdefinition.Name)))
			for _, elem := range layerdefinition.Query {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Query = append(%s.Query, %s)", layerdefinitionIdent, layerdefinitionIdent, targetIdent))
			}
		}
	}
	if stage.StructureStage != nil {
		for _, library := range __gong__sortStageSetInstances(stage.StructureStage.Librarys, stage.StructureStage.Library_stagedOrder) {
			if lastStageDecl != "StructureStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "StructureStage"
			}
			libraryIdent := strings.Replace(library.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&structure.Library{Name: %s}).Stage(stage.StructureStage)", libraryIdent, __gong__toRawStringLiteral(library.Name)))
			if lastStageVal != "StructureStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "StructureStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", libraryIdent, __gong__toRawStringLiteral(library.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", libraryIdent, __gong__toRawStringLiteral(library.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", libraryIdent, __gong__toRawStringLiteral(library.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", libraryIdent, library.IsExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsRootLibrary = %t", libraryIdent, library.IsRootLibrary))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPortAndDataFlowNamesAutoGenerated = %t", libraryIdent, library.IsPortAndDataFlowNamesAutoGenerated))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPortAndDataFlowProtocolConsistencyRelaxed = %t", libraryIdent, library.IsPortAndDataFlowProtocolConsistencyRelaxed))
			values.WriteString(fmt.Sprintf("\n\t%s.IsSubLibrariesNodeExpanded = %t", libraryIdent, library.IsSubLibrariesNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.NbPixPerCharacter = %f", libraryIdent, library.NbPixPerCharacter))
			values.WriteString(fmt.Sprintf("\n\t%s.LogoSVGFile = %s", libraryIdent, __gong__toRawStringLiteral(library.LogoSVGFile)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsSystemesNodeExpanded = %t", libraryIdent, library.IsSystemesNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsDataFlowsNodeExpanded = %t", libraryIdent, library.IsDataFlowsNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsDatasNodeExpanded = %t", libraryIdent, library.IsDatasNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsProtocolsNodeExpanded = %t", libraryIdent, library.IsProtocolsNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsProtocolLayersNodeExpanded = %t", libraryIdent, library.IsProtocolLayersNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsResourcesNodeExpanded = %t", libraryIdent, library.IsResourcesNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsNotesNodeExpanded = %t", libraryIdent, library.IsNotesNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpandedTmp = %t", libraryIdent, library.IsExpandedTmp))
			for _, elem := range library.SubLibraries {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.SubLibraries = append(%s.SubLibraries, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.SubLibrariesWhoseNodeIsExpanded {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.SubLibrariesWhoseNodeIsExpanded = append(%s.SubLibrariesWhoseNodeIsExpanded, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.RootSystemes {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.RootSystemes = append(%s.RootSystemes, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.SystemsWhoseNodeIsExpanded {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.SystemsWhoseNodeIsExpanded = append(%s.SystemsWhoseNodeIsExpanded, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.RootDataFlows {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.RootDataFlows = append(%s.RootDataFlows, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.DataFlowsWhoseNodeIsExpanded {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.DataFlowsWhoseNodeIsExpanded = append(%s.DataFlowsWhoseNodeIsExpanded, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.RootDatas {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.RootDatas = append(%s.RootDatas, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.DatasWhoseNodeIsExpanded {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.DatasWhoseNodeIsExpanded = append(%s.DatasWhoseNodeIsExpanded, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.RootProtocols {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.RootProtocols = append(%s.RootProtocols, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.ProtocolsWhoseNodeIsExpanded {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ProtocolsWhoseNodeIsExpanded = append(%s.ProtocolsWhoseNodeIsExpanded, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.RootProtocolLayers {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.RootProtocolLayers = append(%s.RootProtocolLayers, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.ProtocolLayersWhoseNodeIsExpanded {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ProtocolLayersWhoseNodeIsExpanded = append(%s.ProtocolLayersWhoseNodeIsExpanded, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.RootResources {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.RootResources = append(%s.RootResources, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.ResourcesWhoseNodeIsExpanded {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ResourcesWhoseNodeIsExpanded = append(%s.ResourcesWhoseNodeIsExpanded, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.PartsWhoseNodeIsExpanded {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.PartsWhoseNodeIsExpanded = append(%s.PartsWhoseNodeIsExpanded, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.RootNotes {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.RootNotes = append(%s.RootNotes, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.NotesWhoseNodeIsExpanded {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.NotesWhoseNodeIsExpanded = append(%s.NotesWhoseNodeIsExpanded, %s)", libraryIdent, libraryIdent, targetIdent))
			}
		}
	}
	if stage.StructureStage != nil {
		for _, note := range __gong__sortStageSetInstances(stage.StructureStage.Notes, stage.StructureStage.Note_stagedOrder) {
			if lastStageDecl != "StructureStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "StructureStage"
			}
			noteIdent := strings.Replace(note.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&structure.Note{Name: %s}).Stage(stage.StructureStage)", noteIdent, __gong__toRawStringLiteral(note.Name)))
			if lastStageVal != "StructureStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "StructureStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", noteIdent, __gong__toRawStringLiteral(note.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", noteIdent, __gong__toRawStringLiteral(note.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", noteIdent, __gong__toRawStringLiteral(note.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", noteIdent, note.IsExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPartsNodeExpanded = %t", noteIdent, note.IsPartsNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPortsNodeExpanded = %t", noteIdent, note.IsPortsNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsDataFlowsNodeExpanded = %t", noteIdent, note.IsDataFlowsNodeExpanded))
			for _, elem := range note.Parts {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Parts = append(%s.Parts, %s)", noteIdent, noteIdent, targetIdent))
			}
			for _, elem := range note.Ports {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Ports = append(%s.Ports, %s)", noteIdent, noteIdent, targetIdent))
			}
			for _, elem := range note.DataFlows {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.DataFlows = append(%s.DataFlows, %s)", noteIdent, noteIdent, targetIdent))
			}
		}
	}
	if stage.StructureStage != nil {
		for _, notedataflowshape := range __gong__sortStageSetInstances(stage.StructureStage.NoteDataFlowShapes, stage.StructureStage.NoteDataFlowShape_stagedOrder) {
			if lastStageDecl != "StructureStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "StructureStage"
			}
			notedataflowshapeIdent := strings.Replace(notedataflowshape.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&structure.NoteDataFlowShape{Name: %s}).Stage(stage.StructureStage)", notedataflowshapeIdent, __gong__toRawStringLiteral(notedataflowshape.Name)))
			if lastStageVal != "StructureStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "StructureStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", notedataflowshapeIdent, __gong__toRawStringLiteral(notedataflowshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.StartRatio = %f", notedataflowshapeIdent, notedataflowshape.StartRatio))
			values.WriteString(fmt.Sprintf("\n\t%s.EndRatio = %f", notedataflowshapeIdent, notedataflowshape.EndRatio))
			if notedataflowshape.StartOrientation.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.StartOrientation = structure.%s", notedataflowshapeIdent, notedataflowshape.StartOrientation.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.StartOrientation = \"\"", notedataflowshapeIdent))
			}
			if notedataflowshape.EndOrientation.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.EndOrientation = structure.%s", notedataflowshapeIdent, notedataflowshape.EndOrientation.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.EndOrientation = \"\"", notedataflowshapeIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.CornerOffsetRatio = %f", notedataflowshapeIdent, notedataflowshape.CornerOffsetRatio))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", notedataflowshapeIdent, notedataflowshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", notedataflowshapeIdent, notedataflowshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", notedataflowshapeIdent, __gong__toRawStringLiteral(notedataflowshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", notedataflowshapeIdent, notedataflowshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", notedataflowshapeIdent, notedataflowshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", notedataflowshapeIdent, __gong__toRawStringLiteral(notedataflowshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", notedataflowshapeIdent, __gong__toRawStringLiteral(notedataflowshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", notedataflowshapeIdent, __gong__toRawStringLiteral(notedataflowshape.FontColor)))
			if notedataflowshape.Note != nil {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(notedataflowshape.Note.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Note = %s", notedataflowshapeIdent, targetIdent))
			}
			if notedataflowshape.DataFlow != nil {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(notedataflowshape.DataFlow.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.DataFlow = %s", notedataflowshapeIdent, targetIdent))
			}
		}
	}
	if stage.StructureStage != nil {
		for _, notepartshape := range __gong__sortStageSetInstances(stage.StructureStage.NotePartShapes, stage.StructureStage.NotePartShape_stagedOrder) {
			if lastStageDecl != "StructureStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "StructureStage"
			}
			notepartshapeIdent := strings.Replace(notepartshape.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&structure.NotePartShape{Name: %s}).Stage(stage.StructureStage)", notepartshapeIdent, __gong__toRawStringLiteral(notepartshape.Name)))
			if lastStageVal != "StructureStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "StructureStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", notepartshapeIdent, __gong__toRawStringLiteral(notepartshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.StartRatio = %f", notepartshapeIdent, notepartshape.StartRatio))
			values.WriteString(fmt.Sprintf("\n\t%s.EndRatio = %f", notepartshapeIdent, notepartshape.EndRatio))
			if notepartshape.StartOrientation.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.StartOrientation = structure.%s", notepartshapeIdent, notepartshape.StartOrientation.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.StartOrientation = \"\"", notepartshapeIdent))
			}
			if notepartshape.EndOrientation.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.EndOrientation = structure.%s", notepartshapeIdent, notepartshape.EndOrientation.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.EndOrientation = \"\"", notepartshapeIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.CornerOffsetRatio = %f", notepartshapeIdent, notepartshape.CornerOffsetRatio))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", notepartshapeIdent, notepartshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", notepartshapeIdent, notepartshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", notepartshapeIdent, __gong__toRawStringLiteral(notepartshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", notepartshapeIdent, notepartshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", notepartshapeIdent, notepartshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", notepartshapeIdent, __gong__toRawStringLiteral(notepartshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", notepartshapeIdent, __gong__toRawStringLiteral(notepartshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", notepartshapeIdent, __gong__toRawStringLiteral(notepartshape.FontColor)))
			if notepartshape.Note != nil {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(notepartshape.Note.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Note = %s", notepartshapeIdent, targetIdent))
			}
			if notepartshape.Part != nil {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(notepartshape.Part.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Part = %s", notepartshapeIdent, targetIdent))
			}
		}
	}
	if stage.StructureStage != nil {
		for _, noteportshape := range __gong__sortStageSetInstances(stage.StructureStage.NotePortShapes, stage.StructureStage.NotePortShape_stagedOrder) {
			if lastStageDecl != "StructureStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "StructureStage"
			}
			noteportshapeIdent := strings.Replace(noteportshape.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&structure.NotePortShape{Name: %s}).Stage(stage.StructureStage)", noteportshapeIdent, __gong__toRawStringLiteral(noteportshape.Name)))
			if lastStageVal != "StructureStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "StructureStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", noteportshapeIdent, __gong__toRawStringLiteral(noteportshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.StartRatio = %f", noteportshapeIdent, noteportshape.StartRatio))
			values.WriteString(fmt.Sprintf("\n\t%s.EndRatio = %f", noteportshapeIdent, noteportshape.EndRatio))
			if noteportshape.StartOrientation.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.StartOrientation = structure.%s", noteportshapeIdent, noteportshape.StartOrientation.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.StartOrientation = \"\"", noteportshapeIdent))
			}
			if noteportshape.EndOrientation.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.EndOrientation = structure.%s", noteportshapeIdent, noteportshape.EndOrientation.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.EndOrientation = \"\"", noteportshapeIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.CornerOffsetRatio = %f", noteportshapeIdent, noteportshape.CornerOffsetRatio))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", noteportshapeIdent, noteportshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", noteportshapeIdent, noteportshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", noteportshapeIdent, __gong__toRawStringLiteral(noteportshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", noteportshapeIdent, noteportshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", noteportshapeIdent, noteportshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", noteportshapeIdent, __gong__toRawStringLiteral(noteportshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", noteportshapeIdent, __gong__toRawStringLiteral(noteportshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", noteportshapeIdent, __gong__toRawStringLiteral(noteportshape.FontColor)))
			if noteportshape.Note != nil {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(noteportshape.Note.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Note = %s", noteportshapeIdent, targetIdent))
			}
			if noteportshape.Port != nil {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(noteportshape.Port.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Port = %s", noteportshapeIdent, targetIdent))
			}
		}
	}
	if stage.StructureStage != nil {
		for _, noteshape := range __gong__sortStageSetInstances(stage.StructureStage.NoteShapes, stage.StructureStage.NoteShape_stagedOrder) {
			if lastStageDecl != "StructureStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "StructureStage"
			}
			noteshapeIdent := strings.Replace(noteshape.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&structure.NoteShape{Name: %s}).Stage(stage.StructureStage)", noteshapeIdent, __gong__toRawStringLiteral(noteshape.Name)))
			if lastStageVal != "StructureStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "StructureStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", noteshapeIdent, __gong__toRawStringLiteral(noteshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", noteshapeIdent, noteshape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", noteshapeIdent, noteshape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", noteshapeIdent, noteshape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", noteshapeIdent, noteshape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", noteshapeIdent, noteshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", noteshapeIdent, noteshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Color = %s", noteshapeIdent, __gong__toRawStringLiteral(noteshape.Color)))
			values.WriteString(fmt.Sprintf("\n\t%s.FillOpacity = %f", noteshapeIdent, noteshape.FillOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", noteshapeIdent, __gong__toRawStringLiteral(noteshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", noteshapeIdent, noteshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", noteshapeIdent, noteshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", noteshapeIdent, __gong__toRawStringLiteral(noteshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.RX = %f", noteshapeIdent, noteshape.RX))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", noteshapeIdent, __gong__toRawStringLiteral(noteshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontWeight = %s", noteshapeIdent, __gong__toRawStringLiteral(noteshape.FontWeight)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", noteshapeIdent, __gong__toRawStringLiteral(noteshape.FontColor)))
			if noteshape.Note != nil {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(noteshape.Note.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Note = %s", noteshapeIdent, targetIdent))
			}
		}
	}
	if stage.StructureStage != nil {
		for _, part := range __gong__sortStageSetInstances(stage.StructureStage.Parts, stage.StructureStage.Part_stagedOrder) {
			if lastStageDecl != "StructureStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "StructureStage"
			}
			partIdent := strings.Replace(part.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&structure.Part{Name: %s}).Stage(stage.StructureStage)", partIdent, __gong__toRawStringLiteral(part.Name)))
			if lastStageVal != "StructureStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "StructureStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", partIdent, __gong__toRawStringLiteral(part.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", partIdent, __gong__toRawStringLiteral(part.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsControlFlowsNodeExpanded = %t", partIdent, part.IsControlFlowsNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsDataFlowsNodeExpanded = %t", partIdent, part.IsDataFlowsNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", partIdent, __gong__toRawStringLiteral(part.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", partIdent, part.IsExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPortsNodeExpanded = %t", partIdent, part.IsPortsNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsTypePartsNodeExpanded = %t", partIdent, part.IsTypePartsNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsTypeDataFlowsNodeExpanded = %t", partIdent, part.IsTypeDataFlowsNodeExpanded))
			for _, elem := range part.Ports {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Ports = append(%s.Ports, %s)", partIdent, partIdent, targetIdent))
			}
			if part.Type != nil {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(part.Type.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Type = %s", partIdent, targetIdent))
			}
			for _, elem := range part.ControlFlows {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ControlFlows = append(%s.ControlFlows, %s)", partIdent, partIdent, targetIdent))
			}
			for _, elem := range part.PortWhoseOutControlFlowsNodeIsExpanded {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.PortWhoseOutControlFlowsNodeIsExpanded = append(%s.PortWhoseOutControlFlowsNodeIsExpanded, %s)", partIdent, partIdent, targetIdent))
			}
			for _, elem := range part.PortWhoseInControlFlowsNodeIsExpanded {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.PortWhoseInControlFlowsNodeIsExpanded = append(%s.PortWhoseInControlFlowsNodeIsExpanded, %s)", partIdent, partIdent, targetIdent))
			}
			for _, elem := range part.PortWhoseOutDataFlowsNodeIsExpanded {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.PortWhoseOutDataFlowsNodeIsExpanded = append(%s.PortWhoseOutDataFlowsNodeIsExpanded, %s)", partIdent, partIdent, targetIdent))
			}
			for _, elem := range part.PortWhoseInDataFlowsNodeIsExpanded {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.PortWhoseInDataFlowsNodeIsExpanded = append(%s.PortWhoseInDataFlowsNodeIsExpanded, %s)", partIdent, partIdent, targetIdent))
			}
			for _, elem := range part.PartAnchoredPath {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.PartAnchoredPath = append(%s.PartAnchoredPath, %s)", partIdent, partIdent, targetIdent))
			}
		}
	}
	if stage.StructureStage != nil {
		for _, partanchoredpath := range __gong__sortStageSetInstances(stage.StructureStage.PartAnchoredPaths, stage.StructureStage.PartAnchoredPath_stagedOrder) {
			if lastStageDecl != "StructureStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "StructureStage"
			}
			partanchoredpathIdent := strings.Replace(partanchoredpath.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&structure.PartAnchoredPath{Name: %s}).Stage(stage.StructureStage)", partanchoredpathIdent, __gong__toRawStringLiteral(partanchoredpath.Name)))
			if lastStageVal != "StructureStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "StructureStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", partanchoredpathIdent, __gong__toRawStringLiteral(partanchoredpath.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Definition = %s", partanchoredpathIdent, __gong__toRawStringLiteral(partanchoredpath.Definition)))
			values.WriteString(fmt.Sprintf("\n\t%s.X_Offset = %f", partanchoredpathIdent, partanchoredpath.X_Offset))
			values.WriteString(fmt.Sprintf("\n\t%s.Y_Offset = %f", partanchoredpathIdent, partanchoredpath.Y_Offset))
			if partanchoredpath.RectAnchorType.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.RectAnchorType = structure.%s", partanchoredpathIdent, partanchoredpath.RectAnchorType.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.RectAnchorType = \"\"", partanchoredpathIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.ScalePropotionnally = %t", partanchoredpathIdent, partanchoredpath.ScalePropotionnally))
			values.WriteString(fmt.Sprintf("\n\t%s.AppliedScaling = %f", partanchoredpathIdent, partanchoredpath.AppliedScaling))
			values.WriteString(fmt.Sprintf("\n\t%s.Color = %s", partanchoredpathIdent, __gong__toRawStringLiteral(partanchoredpath.Color)))
			values.WriteString(fmt.Sprintf("\n\t%s.FillOpacity = %f", partanchoredpathIdent, partanchoredpath.FillOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", partanchoredpathIdent, __gong__toRawStringLiteral(partanchoredpath.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", partanchoredpathIdent, partanchoredpath.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", partanchoredpathIdent, partanchoredpath.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", partanchoredpathIdent, __gong__toRawStringLiteral(partanchoredpath.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArrayWhenSelected = %s", partanchoredpathIdent, __gong__toRawStringLiteral(partanchoredpath.StrokeDashArrayWhenSelected)))
			values.WriteString(fmt.Sprintf("\n\t%s.Transform = %s", partanchoredpathIdent, __gong__toRawStringLiteral(partanchoredpath.Transform)))
		}
	}
	if stage.StructureStage != nil {
		for _, partshape := range __gong__sortStageSetInstances(stage.StructureStage.PartShapes, stage.StructureStage.PartShape_stagedOrder) {
			if lastStageDecl != "StructureStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "StructureStage"
			}
			partshapeIdent := strings.Replace(partshape.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&structure.PartShape{Name: %s}).Stage(stage.StructureStage)", partshapeIdent, __gong__toRawStringLiteral(partshape.Name)))
			if lastStageVal != "StructureStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "StructureStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", partshapeIdent, __gong__toRawStringLiteral(partshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", partshapeIdent, partshape.IsExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPortsNodeExpanded = %t", partshapeIdent, partshape.IsPortsNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsControlFlowsNodeExpanded = %t", partshapeIdent, partshape.IsControlFlowsNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsTypePartsNodeExpanded = %t", partshapeIdent, partshape.IsTypePartsNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsTypeDataFlowsNodeExpanded = %t", partshapeIdent, partshape.IsTypeDataFlowsNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", partshapeIdent, partshape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", partshapeIdent, partshape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", partshapeIdent, partshape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", partshapeIdent, partshape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", partshapeIdent, partshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", partshapeIdent, partshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Color = %s", partshapeIdent, __gong__toRawStringLiteral(partshape.Color)))
			values.WriteString(fmt.Sprintf("\n\t%s.FillOpacity = %f", partshapeIdent, partshape.FillOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", partshapeIdent, __gong__toRawStringLiteral(partshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", partshapeIdent, partshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", partshapeIdent, partshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", partshapeIdent, __gong__toRawStringLiteral(partshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.RX = %f", partshapeIdent, partshape.RX))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", partshapeIdent, __gong__toRawStringLiteral(partshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontWeight = %s", partshapeIdent, __gong__toRawStringLiteral(partshape.FontWeight)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", partshapeIdent, __gong__toRawStringLiteral(partshape.FontColor)))
			if partshape.Part != nil {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(partshape.Part.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Part = %s", partshapeIdent, targetIdent))
			}
			if partshape.ParentPartShape != nil {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(partshape.ParentPartShape.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ParentPartShape = %s", partshapeIdent, targetIdent))
			}
			for _, elem := range partshape.SubPartsWhoseNodeIsExpanded {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.SubPartsWhoseNodeIsExpanded = append(%s.SubPartsWhoseNodeIsExpanded, %s)", partshapeIdent, partshapeIdent, targetIdent))
			}
			for _, elem := range partshape.PortsWhoseNodeIsExpanded {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.PortsWhoseNodeIsExpanded = append(%s.PortsWhoseNodeIsExpanded, %s)", partshapeIdent, partshapeIdent, targetIdent))
			}
			for _, elem := range partshape.ControlFlowsWhoseNodeIsExpanded {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ControlFlowsWhoseNodeIsExpanded = append(%s.ControlFlowsWhoseNodeIsExpanded, %s)", partshapeIdent, partshapeIdent, targetIdent))
			}
			for _, elem := range partshape.DataFlowsWhoseNodeIsExpanded {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.DataFlowsWhoseNodeIsExpanded = append(%s.DataFlowsWhoseNodeIsExpanded, %s)", partshapeIdent, partshapeIdent, targetIdent))
			}
		}
	}
	if stage.StructureStage != nil {
		for _, port := range __gong__sortStageSetInstances(stage.StructureStage.Ports, stage.StructureStage.Port_stagedOrder) {
			if lastStageDecl != "StructureStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "StructureStage"
			}
			portIdent := strings.Replace(port.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&structure.Port{Name: %s}).Stage(stage.StructureStage)", portIdent, __gong__toRawStringLiteral(port.Name)))
			if lastStageVal != "StructureStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "StructureStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", portIdent, __gong__toRawStringLiteral(port.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", portIdent, __gong__toRawStringLiteral(port.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", portIdent, __gong__toRawStringLiteral(port.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", portIdent, port.IsExpanded))
			if port.Protocol != nil {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(port.Protocol.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Protocol = %s", portIdent, targetIdent))
			}
		}
	}
	if stage.StructureStage != nil {
		for _, portshape := range __gong__sortStageSetInstances(stage.StructureStage.PortShapes, stage.StructureStage.PortShape_stagedOrder) {
			if lastStageDecl != "StructureStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "StructureStage"
			}
			portshapeIdent := strings.Replace(portshape.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&structure.PortShape{Name: %s}).Stage(stage.StructureStage)", portshapeIdent, __gong__toRawStringLiteral(portshape.Name)))
			if lastStageVal != "StructureStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "StructureStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", portshapeIdent, __gong__toRawStringLiteral(portshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", portshapeIdent, portshape.IsExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", portshapeIdent, portshape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", portshapeIdent, portshape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", portshapeIdent, portshape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", portshapeIdent, portshape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", portshapeIdent, portshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", portshapeIdent, portshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Color = %s", portshapeIdent, __gong__toRawStringLiteral(portshape.Color)))
			values.WriteString(fmt.Sprintf("\n\t%s.FillOpacity = %f", portshapeIdent, portshape.FillOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", portshapeIdent, __gong__toRawStringLiteral(portshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", portshapeIdent, portshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", portshapeIdent, portshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", portshapeIdent, __gong__toRawStringLiteral(portshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.RX = %f", portshapeIdent, portshape.RX))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", portshapeIdent, __gong__toRawStringLiteral(portshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontWeight = %s", portshapeIdent, __gong__toRawStringLiteral(portshape.FontWeight)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", portshapeIdent, __gong__toRawStringLiteral(portshape.FontColor)))
			if portshape.Port != nil {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(portshape.Port.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Port = %s", portshapeIdent, targetIdent))
			}
			if portshape.ParentPartShape != nil {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(portshape.ParentPartShape.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ParentPartShape = %s", portshapeIdent, targetIdent))
			}
		}
	}
	if stage.StructureStage != nil {
		for _, protocol := range __gong__sortStageSetInstances(stage.StructureStage.Protocols, stage.StructureStage.Protocol_stagedOrder) {
			if lastStageDecl != "StructureStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "StructureStage"
			}
			protocolIdent := strings.Replace(protocol.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&structure.Protocol{Name: %s}).Stage(stage.StructureStage)", protocolIdent, __gong__toRawStringLiteral(protocol.Name)))
			if lastStageVal != "StructureStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "StructureStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", protocolIdent, __gong__toRawStringLiteral(protocol.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Acronym = %s", protocolIdent, __gong__toRawStringLiteral(protocol.Acronym)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", protocolIdent, __gong__toRawStringLiteral(protocol.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsProtocolLayersNodeExpanded = %t", protocolIdent, protocol.IsProtocolLayersNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", protocolIdent, __gong__toRawStringLiteral(protocol.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", protocolIdent, protocol.IsExpanded))
			for _, elem := range protocol.ProtocolLayers {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ProtocolLayers = append(%s.ProtocolLayers, %s)", protocolIdent, protocolIdent, targetIdent))
			}
		}
	}
	if stage.StructureStage != nil {
		for _, protocollayer := range __gong__sortStageSetInstances(stage.StructureStage.ProtocolLayers, stage.StructureStage.ProtocolLayer_stagedOrder) {
			if lastStageDecl != "StructureStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "StructureStage"
			}
			protocollayerIdent := strings.Replace(protocollayer.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&structure.ProtocolLayer{Name: %s}).Stage(stage.StructureStage)", protocollayerIdent, __gong__toRawStringLiteral(protocollayer.Name)))
			if lastStageVal != "StructureStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "StructureStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", protocollayerIdent, __gong__toRawStringLiteral(protocollayer.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Acronym = %s", protocollayerIdent, __gong__toRawStringLiteral(protocollayer.Acronym)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", protocollayerIdent, __gong__toRawStringLiteral(protocollayer.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", protocollayerIdent, __gong__toRawStringLiteral(protocollayer.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", protocollayerIdent, protocollayer.IsExpanded))
		}
	}
	if stage.StructureStage != nil {
		for _, protocollayershape := range __gong__sortStageSetInstances(stage.StructureStage.ProtocolLayerShapes, stage.StructureStage.ProtocolLayerShape_stagedOrder) {
			if lastStageDecl != "StructureStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "StructureStage"
			}
			protocollayershapeIdent := strings.Replace(protocollayershape.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&structure.ProtocolLayerShape{Name: %s}).Stage(stage.StructureStage)", protocollayershapeIdent, __gong__toRawStringLiteral(protocollayershape.Name)))
			if lastStageVal != "StructureStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "StructureStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", protocollayershapeIdent, __gong__toRawStringLiteral(protocollayershape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", protocollayershapeIdent, protocollayershape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", protocollayershapeIdent, protocollayershape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", protocollayershapeIdent, protocollayershape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", protocollayershapeIdent, protocollayershape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", protocollayershapeIdent, protocollayershape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", protocollayershapeIdent, protocollayershape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Color = %s", protocollayershapeIdent, __gong__toRawStringLiteral(protocollayershape.Color)))
			values.WriteString(fmt.Sprintf("\n\t%s.FillOpacity = %f", protocollayershapeIdent, protocollayershape.FillOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", protocollayershapeIdent, __gong__toRawStringLiteral(protocollayershape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", protocollayershapeIdent, protocollayershape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", protocollayershapeIdent, protocollayershape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", protocollayershapeIdent, __gong__toRawStringLiteral(protocollayershape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.RX = %f", protocollayershapeIdent, protocollayershape.RX))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", protocollayershapeIdent, __gong__toRawStringLiteral(protocollayershape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontWeight = %s", protocollayershapeIdent, __gong__toRawStringLiteral(protocollayershape.FontWeight)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", protocollayershapeIdent, __gong__toRawStringLiteral(protocollayershape.FontColor)))
			if protocollayershape.ProtocolLayer != nil {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(protocollayershape.ProtocolLayer.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ProtocolLayer = %s", protocollayershapeIdent, targetIdent))
			}
			if protocollayershape.DataFlow != nil {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(protocollayershape.DataFlow.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.DataFlow = %s", protocollayershapeIdent, targetIdent))
			}
			if protocollayershape.DataFlowShape != nil {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(protocollayershape.DataFlowShape.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.DataFlowShape = %s", protocollayershapeIdent, targetIdent))
			}
		}
	}
	if stage.StructureStage != nil {
		for _, protocolshape := range __gong__sortStageSetInstances(stage.StructureStage.ProtocolShapes, stage.StructureStage.ProtocolShape_stagedOrder) {
			if lastStageDecl != "StructureStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "StructureStage"
			}
			protocolshapeIdent := strings.Replace(protocolshape.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&structure.ProtocolShape{Name: %s}).Stage(stage.StructureStage)", protocolshapeIdent, __gong__toRawStringLiteral(protocolshape.Name)))
			if lastStageVal != "StructureStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "StructureStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", protocolshapeIdent, __gong__toRawStringLiteral(protocolshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", protocolshapeIdent, protocolshape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", protocolshapeIdent, protocolshape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", protocolshapeIdent, protocolshape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", protocolshapeIdent, protocolshape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", protocolshapeIdent, protocolshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", protocolshapeIdent, protocolshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Color = %s", protocolshapeIdent, __gong__toRawStringLiteral(protocolshape.Color)))
			values.WriteString(fmt.Sprintf("\n\t%s.FillOpacity = %f", protocolshapeIdent, protocolshape.FillOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", protocolshapeIdent, __gong__toRawStringLiteral(protocolshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", protocolshapeIdent, protocolshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", protocolshapeIdent, protocolshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", protocolshapeIdent, __gong__toRawStringLiteral(protocolshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.RX = %f", protocolshapeIdent, protocolshape.RX))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", protocolshapeIdent, __gong__toRawStringLiteral(protocolshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontWeight = %s", protocolshapeIdent, __gong__toRawStringLiteral(protocolshape.FontWeight)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", protocolshapeIdent, __gong__toRawStringLiteral(protocolshape.FontColor)))
			if protocolshape.Protocol != nil {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(protocolshape.Protocol.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Protocol = %s", protocolshapeIdent, targetIdent))
			}
			if protocolshape.DataFlow != nil {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(protocolshape.DataFlow.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.DataFlow = %s", protocolshapeIdent, targetIdent))
			}
			if protocolshape.DataFlowShape != nil {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(protocolshape.DataFlowShape.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.DataFlowShape = %s", protocolshapeIdent, targetIdent))
			}
		}
	}
	if stage.StructureStage != nil {
		for _, resource := range __gong__sortStageSetInstances(stage.StructureStage.Resources, stage.StructureStage.Resource_stagedOrder) {
			if lastStageDecl != "StructureStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "StructureStage"
			}
			resourceIdent := strings.Replace(resource.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&structure.Resource{Name: %s}).Stage(stage.StructureStage)", resourceIdent, __gong__toRawStringLiteral(resource.Name)))
			if lastStageVal != "StructureStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "StructureStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", resourceIdent, __gong__toRawStringLiteral(resource.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Acronym = %s", resourceIdent, __gong__toRawStringLiteral(resource.Acronym)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", resourceIdent, __gong__toRawStringLiteral(resource.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", resourceIdent, __gong__toRawStringLiteral(resource.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", resourceIdent, resource.IsExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.SVG_Path = %s", resourceIdent, __gong__toRawStringLiteral(resource.SVG_Path)))
			values.WriteString(fmt.Sprintf("\n\t%s.InverseAppliedScaling = %f", resourceIdent, resource.InverseAppliedScaling))
		}
	}
	if stage.StructureStage != nil {
		for _, semantictag := range __gong__sortStageSetInstances(stage.StructureStage.SemanticTags, stage.StructureStage.SemanticTag_stagedOrder) {
			if lastStageDecl != "StructureStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "StructureStage"
			}
			semantictagIdent := strings.Replace(semantictag.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&structure.SemanticTag{Name: %s}).Stage(stage.StructureStage)", semantictagIdent, __gong__toRawStringLiteral(semantictag.Name)))
			if lastStageVal != "StructureStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "StructureStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", semantictagIdent, __gong__toRawStringLiteral(semantictag.Name)))
			for _, elem := range semantictag.Parts {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Parts = append(%s.Parts, %s)", semantictagIdent, semantictagIdent, targetIdent))
			}
		}
	}
	if stage.StructureStage != nil {
		for _, system := range __gong__sortStageSetInstances(stage.StructureStage.Systems, stage.StructureStage.System_stagedOrder) {
			if lastStageDecl != "StructureStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "StructureStage"
			}
			systemIdent := strings.Replace(system.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&structure.System{Name: %s}).Stage(stage.StructureStage)", systemIdent, __gong__toRawStringLiteral(system.Name)))
			if lastStageVal != "StructureStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "StructureStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", systemIdent, __gong__toRawStringLiteral(system.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", systemIdent, __gong__toRawStringLiteral(system.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", systemIdent, __gong__toRawStringLiteral(system.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", systemIdent, system.IsExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.SVG_Path = %s", systemIdent, __gong__toRawStringLiteral(system.SVG_Path)))
			values.WriteString(fmt.Sprintf("\n\t%s.InverseAppliedScaling = %f", systemIdent, system.InverseAppliedScaling))
			values.WriteString(fmt.Sprintf("\n\t%s.IsSubSystemNodeExpanded = %t", systemIdent, system.IsSubSystemNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsDataFlowsNodeExpanded = %t", systemIdent, system.IsDataFlowsNodeExpanded))
			for _, elem := range system.DiagramStructures {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.DiagramStructures = append(%s.DiagramStructures, %s)", systemIdent, systemIdent, targetIdent))
			}
			for _, elem := range system.DiagramStructureWhoseNodeIsExpanded {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.DiagramStructureWhoseNodeIsExpanded = append(%s.DiagramStructureWhoseNodeIsExpanded, %s)", systemIdent, systemIdent, targetIdent))
			}
			for _, elem := range system.SubSystemes {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.SubSystemes = append(%s.SubSystemes, %s)", systemIdent, systemIdent, targetIdent))
			}
			for _, elem := range system.Parts {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Parts = append(%s.Parts, %s)", systemIdent, systemIdent, targetIdent))
			}
			for _, elem := range system.PartWhoseNodeIsExpanded {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.PartWhoseNodeIsExpanded = append(%s.PartWhoseNodeIsExpanded, %s)", systemIdent, systemIdent, targetIdent))
			}
			for _, elem := range system.DataFlows {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.DataFlows = append(%s.DataFlows, %s)", systemIdent, systemIdent, targetIdent))
			}
			for _, elem := range system.ExternalParts {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ExternalParts = append(%s.ExternalParts, %s)", systemIdent, systemIdent, targetIdent))
			}
			for _, elem := range system.ExternalPartWhoseNodeIsExpanded {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ExternalPartWhoseNodeIsExpanded = append(%s.ExternalPartWhoseNodeIsExpanded, %s)", systemIdent, systemIdent, targetIdent))
			}
		}
	}
	if stage.StructureStage != nil {
		for _, systemshape := range __gong__sortStageSetInstances(stage.StructureStage.SystemShapes, stage.StructureStage.SystemShape_stagedOrder) {
			if lastStageDecl != "StructureStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "StructureStage"
			}
			systemshapeIdent := strings.Replace(systemshape.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&structure.SystemShape{Name: %s}).Stage(stage.StructureStage)", systemshapeIdent, __gong__toRawStringLiteral(systemshape.Name)))
			if lastStageVal != "StructureStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "StructureStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", systemshapeIdent, __gong__toRawStringLiteral(systemshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", systemshapeIdent, systemshape.IsExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", systemshapeIdent, systemshape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", systemshapeIdent, systemshape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", systemshapeIdent, systemshape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", systemshapeIdent, systemshape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", systemshapeIdent, systemshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", systemshapeIdent, systemshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Color = %s", systemshapeIdent, __gong__toRawStringLiteral(systemshape.Color)))
			values.WriteString(fmt.Sprintf("\n\t%s.FillOpacity = %f", systemshapeIdent, systemshape.FillOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", systemshapeIdent, __gong__toRawStringLiteral(systemshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", systemshapeIdent, systemshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", systemshapeIdent, systemshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", systemshapeIdent, __gong__toRawStringLiteral(systemshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.RX = %f", systemshapeIdent, systemshape.RX))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", systemshapeIdent, __gong__toRawStringLiteral(systemshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontWeight = %s", systemshapeIdent, __gong__toRawStringLiteral(systemshape.FontWeight)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", systemshapeIdent, __gong__toRawStringLiteral(systemshape.FontColor)))
			if systemshape.System != nil {
				if lastStagePtr != "StructureStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "StructureStage"
				}
				targetIdent := strings.Replace(systemshape.System.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.System = %s", systemshapeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, datacorrespondence := range __gong__sortStageSetInstances(stage.DataCorrespondences, stage.DataCorrespondence_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			datacorrespondenceIdent := datacorrespondence.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.DataCorrespondence{Name: %s}).Stage(stage)", datacorrespondenceIdent, __gong__toRawStringLiteral(datacorrespondence.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", datacorrespondenceIdent, __gong__toRawStringLiteral(datacorrespondence.Name)))
			if datacorrespondence.MappingKind.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.MappingKind = models.%s", datacorrespondenceIdent, datacorrespondence.MappingKind.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.MappingKind = \"\"", datacorrespondenceIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.TransformationRule = %s", datacorrespondenceIdent, __gong__toRawStringLiteral(datacorrespondence.TransformationRule)))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", datacorrespondenceIdent, __gong__toRawStringLiteral(datacorrespondence.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", datacorrespondenceIdent, datacorrespondence.IsExpanded))
			for _, elem := range datacorrespondence.ProcessDatas {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ProcessDatas = append(%s.ProcessDatas, %s)", datacorrespondenceIdent, datacorrespondenceIdent, targetIdent))
				pointers.WriteString(fmt.Sprintf("\n\t%s.IF_to_data_correspondences = append(%s.IF_to_data_correspondences, %s)", targetIdent, targetIdent, datacorrespondenceIdent))
			}
			for _, elem := range datacorrespondence.StructureDatas {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.StructureDatas = append(%s.StructureDatas, %s)", datacorrespondenceIdent, datacorrespondenceIdent, targetIdent))
				pointers.WriteString(fmt.Sprintf("\n\t%s.IF_to_data_correspondences = append(%s.IF_to_data_correspondences, %s)", targetIdent, targetIdent, datacorrespondenceIdent))
			}
		}
	}
	if stage != nil {
		for _, datacorrespondenceshape := range __gong__sortStageSetInstances(stage.DataCorrespondenceShapes, stage.DataCorrespondenceShape_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			datacorrespondenceshapeIdent := datacorrespondenceshape.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.DataCorrespondenceShape{Name: %s}).Stage(stage)", datacorrespondenceshapeIdent, __gong__toRawStringLiteral(datacorrespondenceshape.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", datacorrespondenceshapeIdent, __gong__toRawStringLiteral(datacorrespondenceshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", datacorrespondenceshapeIdent, datacorrespondenceshape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", datacorrespondenceshapeIdent, datacorrespondenceshape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", datacorrespondenceshapeIdent, datacorrespondenceshape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", datacorrespondenceshapeIdent, datacorrespondenceshape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", datacorrespondenceshapeIdent, datacorrespondenceshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", datacorrespondenceshapeIdent, datacorrespondenceshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Color = %s", datacorrespondenceshapeIdent, __gong__toRawStringLiteral(datacorrespondenceshape.Color)))
			values.WriteString(fmt.Sprintf("\n\t%s.FillOpacity = %f", datacorrespondenceshapeIdent, datacorrespondenceshape.FillOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", datacorrespondenceshapeIdent, __gong__toRawStringLiteral(datacorrespondenceshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", datacorrespondenceshapeIdent, datacorrespondenceshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", datacorrespondenceshapeIdent, datacorrespondenceshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", datacorrespondenceshapeIdent, __gong__toRawStringLiteral(datacorrespondenceshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.RX = %f", datacorrespondenceshapeIdent, datacorrespondenceshape.RX))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", datacorrespondenceshapeIdent, __gong__toRawStringLiteral(datacorrespondenceshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontWeight = %s", datacorrespondenceshapeIdent, __gong__toRawStringLiteral(datacorrespondenceshape.FontWeight)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", datacorrespondenceshapeIdent, __gong__toRawStringLiteral(datacorrespondenceshape.FontColor)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsLayoutDirectionDifferent = %t", datacorrespondenceshapeIdent, datacorrespondenceshape.IsLayoutDirectionDifferent))
			if datacorrespondenceshape.DataCorrespondence != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := datacorrespondenceshape.DataCorrespondence.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.DataCorrespondence = %s", datacorrespondenceshapeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, diagramarchi := range __gong__sortStageSetInstances(stage.DiagramArchis, stage.DiagramArchi_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			diagramarchiIdent := diagramarchi.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.DiagramArchi{Name: %s}).Stage(stage)", diagramarchiIdent, __gong__toRawStringLiteral(diagramarchi.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", diagramarchiIdent, __gong__toRawStringLiteral(diagramarchi.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", diagramarchiIdent, __gong__toRawStringLiteral(diagramarchi.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", diagramarchiIdent, __gong__toRawStringLiteral(diagramarchi.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", diagramarchiIdent, diagramarchi.IsExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsChecked = %t", diagramarchiIdent, diagramarchi.IsChecked))
			values.WriteString(fmt.Sprintf("\n\t%s.IsEditable_ = %t", diagramarchiIdent, diagramarchi.IsEditable_))
			values.WriteString(fmt.Sprintf("\n\t%s.IsShowPrefix = %t", diagramarchiIdent, diagramarchi.IsShowPrefix))
			values.WriteString(fmt.Sprintf("\n\t%s.IsInAutoLayoutMode = %t", diagramarchiIdent, diagramarchi.IsInAutoLayoutMode))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", diagramarchiIdent, diagramarchi.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", diagramarchiIdent, diagramarchi.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.DefaultBoxWidth = %f", diagramarchiIdent, diagramarchi.DefaultBoxWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.DefaultBoxHeigth = %f", diagramarchiIdent, diagramarchi.DefaultBoxHeigth))
			values.WriteString(fmt.Sprintf("\n\t%s.IsProcessElementsNodeExpanded = %t", diagramarchiIdent, diagramarchi.IsProcessElementsNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsResourceAllocationsNodeExpanded = %t", diagramarchiIdent, diagramarchi.IsResourceAllocationsNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsDataCorrespondencesNodeExpanded = %t", diagramarchiIdent, diagramarchi.IsDataCorrespondencesNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsStructureElementsNodeExpanded = %t", diagramarchiIdent, diagramarchi.IsStructureElementsNodeExpanded))
			for _, elem := range diagramarchi.ResourceAllocations {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ResourceAllocations = append(%s.ResourceAllocations, %s)", diagramarchiIdent, diagramarchiIdent, targetIdent))
			}
			for _, elem := range diagramarchi.ResourceAllocation_Shapes {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ResourceAllocation_Shapes = append(%s.ResourceAllocation_Shapes, %s)", diagramarchiIdent, diagramarchiIdent, targetIdent))
			}
			for _, elem := range diagramarchi.DataCorrespondences {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.DataCorrespondences = append(%s.DataCorrespondences, %s)", diagramarchiIdent, diagramarchiIdent, targetIdent))
			}
			for _, elem := range diagramarchi.DataCorrespondence_Shapes {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.DataCorrespondence_Shapes = append(%s.DataCorrespondence_Shapes, %s)", diagramarchiIdent, diagramarchiIdent, targetIdent))
			}
			for _, elem := range diagramarchi.ProcessParticipant_Shapes {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ProcessParticipant_Shapes = append(%s.ProcessParticipant_Shapes, %s)", diagramarchiIdent, diagramarchiIdent, targetIdent))
			}
			for _, elem := range diagramarchi.ProcessResource_Shapes {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ProcessResource_Shapes = append(%s.ProcessResource_Shapes, %s)", diagramarchiIdent, diagramarchiIdent, targetIdent))
			}
			for _, elem := range diagramarchi.ProcessData_Shapes {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ProcessData_Shapes = append(%s.ProcessData_Shapes, %s)", diagramarchiIdent, diagramarchiIdent, targetIdent))
			}
			for _, elem := range diagramarchi.StructureSystem_Shapes {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.StructureSystem_Shapes = append(%s.StructureSystem_Shapes, %s)", diagramarchiIdent, diagramarchiIdent, targetIdent))
			}
			for _, elem := range diagramarchi.StructurePart_Shapes {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.StructurePart_Shapes = append(%s.StructurePart_Shapes, %s)", diagramarchiIdent, diagramarchiIdent, targetIdent))
			}
			for _, elem := range diagramarchi.StructureData_Shapes {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.StructureData_Shapes = append(%s.StructureData_Shapes, %s)", diagramarchiIdent, diagramarchiIdent, targetIdent))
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
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", libraryIdent, __gong__toRawStringLiteral(library.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", libraryIdent, __gong__toRawStringLiteral(library.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", libraryIdent, library.IsExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsRootLibrary = %t", libraryIdent, library.IsRootLibrary))
			values.WriteString(fmt.Sprintf("\n\t%s.NbPixPerCharacter = %f", libraryIdent, library.NbPixPerCharacter))
			values.WriteString(fmt.Sprintf("\n\t%s.LogoSVGFile = %s", libraryIdent, __gong__toRawStringLiteral(library.LogoSVGFile)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsSubLibrariesNodeExpanded = %t", libraryIdent, library.IsSubLibrariesNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsResourceAllocationsNodeExpanded = %t", libraryIdent, library.IsResourceAllocationsNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsDataCorrespondencesNodeExpanded = %t", libraryIdent, library.IsDataCorrespondencesNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsDiagramsNodeExpanded = %t", libraryIdent, library.IsDiagramsNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsStructureToProcessNodeExpanded = %t", libraryIdent, library.IsStructureToProcessNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsProcessToStructureNodeExpanded = %t", libraryIdent, library.IsProcessToStructureNodeExpanded))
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
			for _, elem := range library.ResourceAllocations {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ResourceAllocations = append(%s.ResourceAllocations, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.DataCorrespondences {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.DataCorrespondences = append(%s.DataCorrespondences, %s)", libraryIdent, libraryIdent, targetIdent))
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
			for _, elem := range library.ResourceAllocationsWhoseNodeIsExpanded {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ResourceAllocationsWhoseNodeIsExpanded = append(%s.ResourceAllocationsWhoseNodeIsExpanded, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.DataCorrespondencesWhoseNodeIsExpanded {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.DataCorrespondencesWhoseNodeIsExpanded = append(%s.DataCorrespondencesWhoseNodeIsExpanded, %s)", libraryIdent, libraryIdent, targetIdent))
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
		for _, processdatashape := range __gong__sortStageSetInstances(stage.ProcessDataShapes, stage.ProcessDataShape_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			processdatashapeIdent := processdatashape.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.ProcessDataShape{Name: %s}).Stage(stage)", processdatashapeIdent, __gong__toRawStringLiteral(processdatashape.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", processdatashapeIdent, __gong__toRawStringLiteral(processdatashape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", processdatashapeIdent, processdatashape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", processdatashapeIdent, processdatashape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", processdatashapeIdent, processdatashape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", processdatashapeIdent, processdatashape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", processdatashapeIdent, processdatashape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", processdatashapeIdent, processdatashape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Color = %s", processdatashapeIdent, __gong__toRawStringLiteral(processdatashape.Color)))
			values.WriteString(fmt.Sprintf("\n\t%s.FillOpacity = %f", processdatashapeIdent, processdatashape.FillOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", processdatashapeIdent, __gong__toRawStringLiteral(processdatashape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", processdatashapeIdent, processdatashape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", processdatashapeIdent, processdatashape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", processdatashapeIdent, __gong__toRawStringLiteral(processdatashape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.RX = %f", processdatashapeIdent, processdatashape.RX))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", processdatashapeIdent, __gong__toRawStringLiteral(processdatashape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontWeight = %s", processdatashapeIdent, __gong__toRawStringLiteral(processdatashape.FontWeight)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", processdatashapeIdent, __gong__toRawStringLiteral(processdatashape.FontColor)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsLayoutDirectionDifferent = %t", processdatashapeIdent, processdatashape.IsLayoutDirectionDifferent))
			if processdatashape.Data != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := strings.Replace(processdatashape.Data.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Data = %s", processdatashapeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, processparticipantshape := range __gong__sortStageSetInstances(stage.ProcessParticipantShapes, stage.ProcessParticipantShape_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			processparticipantshapeIdent := processparticipantshape.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.ProcessParticipantShape{Name: %s}).Stage(stage)", processparticipantshapeIdent, __gong__toRawStringLiteral(processparticipantshape.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", processparticipantshapeIdent, __gong__toRawStringLiteral(processparticipantshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", processparticipantshapeIdent, processparticipantshape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", processparticipantshapeIdent, processparticipantshape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", processparticipantshapeIdent, processparticipantshape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", processparticipantshapeIdent, processparticipantshape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", processparticipantshapeIdent, processparticipantshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", processparticipantshapeIdent, processparticipantshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Color = %s", processparticipantshapeIdent, __gong__toRawStringLiteral(processparticipantshape.Color)))
			values.WriteString(fmt.Sprintf("\n\t%s.FillOpacity = %f", processparticipantshapeIdent, processparticipantshape.FillOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", processparticipantshapeIdent, __gong__toRawStringLiteral(processparticipantshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", processparticipantshapeIdent, processparticipantshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", processparticipantshapeIdent, processparticipantshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", processparticipantshapeIdent, __gong__toRawStringLiteral(processparticipantshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.RX = %f", processparticipantshapeIdent, processparticipantshape.RX))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", processparticipantshapeIdent, __gong__toRawStringLiteral(processparticipantshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontWeight = %s", processparticipantshapeIdent, __gong__toRawStringLiteral(processparticipantshape.FontWeight)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", processparticipantshapeIdent, __gong__toRawStringLiteral(processparticipantshape.FontColor)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsLayoutDirectionDifferent = %t", processparticipantshapeIdent, processparticipantshape.IsLayoutDirectionDifferent))
			if processparticipantshape.Participant != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := strings.Replace(processparticipantshape.Participant.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Participant = %s", processparticipantshapeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, processresourceshape := range __gong__sortStageSetInstances(stage.ProcessResourceShapes, stage.ProcessResourceShape_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			processresourceshapeIdent := processresourceshape.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.ProcessResourceShape{Name: %s}).Stage(stage)", processresourceshapeIdent, __gong__toRawStringLiteral(processresourceshape.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", processresourceshapeIdent, __gong__toRawStringLiteral(processresourceshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", processresourceshapeIdent, processresourceshape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", processresourceshapeIdent, processresourceshape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", processresourceshapeIdent, processresourceshape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", processresourceshapeIdent, processresourceshape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", processresourceshapeIdent, processresourceshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", processresourceshapeIdent, processresourceshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Color = %s", processresourceshapeIdent, __gong__toRawStringLiteral(processresourceshape.Color)))
			values.WriteString(fmt.Sprintf("\n\t%s.FillOpacity = %f", processresourceshapeIdent, processresourceshape.FillOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", processresourceshapeIdent, __gong__toRawStringLiteral(processresourceshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", processresourceshapeIdent, processresourceshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", processresourceshapeIdent, processresourceshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", processresourceshapeIdent, __gong__toRawStringLiteral(processresourceshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.RX = %f", processresourceshapeIdent, processresourceshape.RX))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", processresourceshapeIdent, __gong__toRawStringLiteral(processresourceshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontWeight = %s", processresourceshapeIdent, __gong__toRawStringLiteral(processresourceshape.FontWeight)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", processresourceshapeIdent, __gong__toRawStringLiteral(processresourceshape.FontColor)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsLayoutDirectionDifferent = %t", processresourceshapeIdent, processresourceshape.IsLayoutDirectionDifferent))
			if processresourceshape.Resource != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := strings.Replace(processresourceshape.Resource.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Resource = %s", processresourceshapeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, resourceallocation := range __gong__sortStageSetInstances(stage.ResourceAllocations, stage.ResourceAllocation_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			resourceallocationIdent := resourceallocation.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.ResourceAllocation{Name: %s}).Stage(stage)", resourceallocationIdent, __gong__toRawStringLiteral(resourceallocation.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", resourceallocationIdent, __gong__toRawStringLiteral(resourceallocation.Name)))
			if resourceallocation.Role.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.Role = models.%s", resourceallocationIdent, resourceallocation.Role.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.Role = \"\"", resourceallocationIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Rationale = %s", resourceallocationIdent, __gong__toRawStringLiteral(resourceallocation.Rationale)))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", resourceallocationIdent, __gong__toRawStringLiteral(resourceallocation.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", resourceallocationIdent, resourceallocation.IsExpanded))
			for _, elem := range resourceallocation.ProcessParticipants {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ProcessParticipants = append(%s.ProcessParticipants, %s)", resourceallocationIdent, resourceallocationIdent, targetIdent))
				pointers.WriteString(fmt.Sprintf("\n\t%s.IF_to_allocations = append(%s.IF_to_allocations, %s)", targetIdent, targetIdent, resourceallocationIdent))
			}
			for _, elem := range resourceallocation.ProcessResources {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ProcessStage), "__models__", "__process__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ProcessResources = append(%s.ProcessResources, %s)", resourceallocationIdent, resourceallocationIdent, targetIdent))
				pointers.WriteString(fmt.Sprintf("\n\t%s.IF_to_allocations = append(%s.IF_to_allocations, %s)", targetIdent, targetIdent, resourceallocationIdent))
			}
			for _, elem := range resourceallocation.StructureSystems {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.StructureSystems = append(%s.StructureSystems, %s)", resourceallocationIdent, resourceallocationIdent, targetIdent))
				pointers.WriteString(fmt.Sprintf("\n\t%s.IF_to_allocations = append(%s.IF_to_allocations, %s)", targetIdent, targetIdent, resourceallocationIdent))
			}
			for _, elem := range resourceallocation.StructureParts {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.StructureParts = append(%s.StructureParts, %s)", resourceallocationIdent, resourceallocationIdent, targetIdent))
				pointers.WriteString(fmt.Sprintf("\n\t%s.IF_to_allocations = append(%s.IF_to_allocations, %s)", targetIdent, targetIdent, resourceallocationIdent))
			}
		}
	}
	if stage != nil {
		for _, resourceallocationshape := range __gong__sortStageSetInstances(stage.ResourceAllocationShapes, stage.ResourceAllocationShape_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			resourceallocationshapeIdent := resourceallocationshape.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.ResourceAllocationShape{Name: %s}).Stage(stage)", resourceallocationshapeIdent, __gong__toRawStringLiteral(resourceallocationshape.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", resourceallocationshapeIdent, __gong__toRawStringLiteral(resourceallocationshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", resourceallocationshapeIdent, resourceallocationshape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", resourceallocationshapeIdent, resourceallocationshape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", resourceallocationshapeIdent, resourceallocationshape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", resourceallocationshapeIdent, resourceallocationshape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", resourceallocationshapeIdent, resourceallocationshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", resourceallocationshapeIdent, resourceallocationshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Color = %s", resourceallocationshapeIdent, __gong__toRawStringLiteral(resourceallocationshape.Color)))
			values.WriteString(fmt.Sprintf("\n\t%s.FillOpacity = %f", resourceallocationshapeIdent, resourceallocationshape.FillOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", resourceallocationshapeIdent, __gong__toRawStringLiteral(resourceallocationshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", resourceallocationshapeIdent, resourceallocationshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", resourceallocationshapeIdent, resourceallocationshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", resourceallocationshapeIdent, __gong__toRawStringLiteral(resourceallocationshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.RX = %f", resourceallocationshapeIdent, resourceallocationshape.RX))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", resourceallocationshapeIdent, __gong__toRawStringLiteral(resourceallocationshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontWeight = %s", resourceallocationshapeIdent, __gong__toRawStringLiteral(resourceallocationshape.FontWeight)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", resourceallocationshapeIdent, __gong__toRawStringLiteral(resourceallocationshape.FontColor)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsLayoutDirectionDifferent = %t", resourceallocationshapeIdent, resourceallocationshape.IsLayoutDirectionDifferent))
			if resourceallocationshape.ResourceAllocation != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := resourceallocationshape.ResourceAllocation.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ResourceAllocation = %s", resourceallocationshapeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, structuredatashape := range __gong__sortStageSetInstances(stage.StructureDataShapes, stage.StructureDataShape_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			structuredatashapeIdent := structuredatashape.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.StructureDataShape{Name: %s}).Stage(stage)", structuredatashapeIdent, __gong__toRawStringLiteral(structuredatashape.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", structuredatashapeIdent, __gong__toRawStringLiteral(structuredatashape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", structuredatashapeIdent, structuredatashape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", structuredatashapeIdent, structuredatashape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", structuredatashapeIdent, structuredatashape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", structuredatashapeIdent, structuredatashape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", structuredatashapeIdent, structuredatashape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", structuredatashapeIdent, structuredatashape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Color = %s", structuredatashapeIdent, __gong__toRawStringLiteral(structuredatashape.Color)))
			values.WriteString(fmt.Sprintf("\n\t%s.FillOpacity = %f", structuredatashapeIdent, structuredatashape.FillOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", structuredatashapeIdent, __gong__toRawStringLiteral(structuredatashape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", structuredatashapeIdent, structuredatashape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", structuredatashapeIdent, structuredatashape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", structuredatashapeIdent, __gong__toRawStringLiteral(structuredatashape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.RX = %f", structuredatashapeIdent, structuredatashape.RX))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", structuredatashapeIdent, __gong__toRawStringLiteral(structuredatashape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontWeight = %s", structuredatashapeIdent, __gong__toRawStringLiteral(structuredatashape.FontWeight)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", structuredatashapeIdent, __gong__toRawStringLiteral(structuredatashape.FontColor)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsLayoutDirectionDifferent = %t", structuredatashapeIdent, structuredatashape.IsLayoutDirectionDifferent))
			if structuredatashape.Data != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := strings.Replace(structuredatashape.Data.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Data = %s", structuredatashapeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, structurepartshape := range __gong__sortStageSetInstances(stage.StructurePartShapes, stage.StructurePartShape_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			structurepartshapeIdent := structurepartshape.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.StructurePartShape{Name: %s}).Stage(stage)", structurepartshapeIdent, __gong__toRawStringLiteral(structurepartshape.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", structurepartshapeIdent, __gong__toRawStringLiteral(structurepartshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", structurepartshapeIdent, structurepartshape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", structurepartshapeIdent, structurepartshape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", structurepartshapeIdent, structurepartshape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", structurepartshapeIdent, structurepartshape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", structurepartshapeIdent, structurepartshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", structurepartshapeIdent, structurepartshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Color = %s", structurepartshapeIdent, __gong__toRawStringLiteral(structurepartshape.Color)))
			values.WriteString(fmt.Sprintf("\n\t%s.FillOpacity = %f", structurepartshapeIdent, structurepartshape.FillOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", structurepartshapeIdent, __gong__toRawStringLiteral(structurepartshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", structurepartshapeIdent, structurepartshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", structurepartshapeIdent, structurepartshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", structurepartshapeIdent, __gong__toRawStringLiteral(structurepartshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.RX = %f", structurepartshapeIdent, structurepartshape.RX))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", structurepartshapeIdent, __gong__toRawStringLiteral(structurepartshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontWeight = %s", structurepartshapeIdent, __gong__toRawStringLiteral(structurepartshape.FontWeight)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", structurepartshapeIdent, __gong__toRawStringLiteral(structurepartshape.FontColor)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsLayoutDirectionDifferent = %t", structurepartshapeIdent, structurepartshape.IsLayoutDirectionDifferent))
			if structurepartshape.Part != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := strings.Replace(structurepartshape.Part.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Part = %s", structurepartshapeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, structuresystemshape := range __gong__sortStageSetInstances(stage.StructureSystemShapes, stage.StructureSystemShape_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			structuresystemshapeIdent := structuresystemshape.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.StructureSystemShape{Name: %s}).Stage(stage)", structuresystemshapeIdent, __gong__toRawStringLiteral(structuresystemshape.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", structuresystemshapeIdent, __gong__toRawStringLiteral(structuresystemshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", structuresystemshapeIdent, structuresystemshape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", structuresystemshapeIdent, structuresystemshape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", structuresystemshapeIdent, structuresystemshape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", structuresystemshapeIdent, structuresystemshape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", structuresystemshapeIdent, structuresystemshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", structuresystemshapeIdent, structuresystemshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Color = %s", structuresystemshapeIdent, __gong__toRawStringLiteral(structuresystemshape.Color)))
			values.WriteString(fmt.Sprintf("\n\t%s.FillOpacity = %f", structuresystemshapeIdent, structuresystemshape.FillOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", structuresystemshapeIdent, __gong__toRawStringLiteral(structuresystemshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", structuresystemshapeIdent, structuresystemshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", structuresystemshapeIdent, structuresystemshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", structuresystemshapeIdent, __gong__toRawStringLiteral(structuresystemshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.RX = %f", structuresystemshapeIdent, structuresystemshape.RX))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", structuresystemshapeIdent, __gong__toRawStringLiteral(structuresystemshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontWeight = %s", structuresystemshapeIdent, __gong__toRawStringLiteral(structuresystemshape.FontWeight)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", structuresystemshapeIdent, __gong__toRawStringLiteral(structuresystemshape.FontColor)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsLayoutDirectionDifferent = %t", structuresystemshapeIdent, structuresystemshape.IsLayoutDirectionDifferent))
			if structuresystemshape.System != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := strings.Replace(structuresystemshape.System.GongGetIdentifier(stage.StructureStage), "__models__", "__structure__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.System = %s", structuresystemshapeIdent, targetIdent))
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
go run github.com/fullstack-lang/gong/dsm/archi/go/models/probe/cmd/probe@%s stage.go
*/
package %s

import (
	"slices"
	"time"

	"github.com/fullstack-lang/gong/dsm/archi/go/models"
	structure "github.com/fullstack-lang/gong/dsm/structure/go/models"
	process "github.com/fullstack-lang/gong/dsm/process/go/models"%s
)

var (
	_ time.Time
	_ = slices.Index[[]int, int]

	_ *models.Stage
	_ *structure.Stage
	_ *process.Stage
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

	if modelsPackageName != "" && modelsPackageName != "github.com/fullstack-lang/gong/dsm/archi/go/models" {
		res = strings.ReplaceAll(res, "\"github.com/fullstack-lang/gong/dsm/archi/go/models\"", fmt.Sprintf("%q", modelsPackageName))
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
	ident := gong_runtime.FormatExportIdentifier("archi", inst.GongGetGongstructName(), inst.GongGetOrder(stage))
	stage.SetInstanceExportIdent(inst, ident)
	return ident
}

// MarshallOwnDirectory marshals only this stage's own file (stage_archi.go) into dirPath
// and returns external persistence data import paths -> sourceDirs referenced by this stage.
func (stage *Stage) MarshallOwnDirectory(dirPath string) (map[string]string, error) {
	if err := os.MkdirAll(dirPath, 0755); err != nil {
		return nil, err
	}
	stageFilePath := filepath.Join(dirPath, "stage_archi.go")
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

	forced_ProcessStage := make(map[any]bool)
	forced_StructureStage := make(map[any]bool)
	if stage.ProcessStage != nil {
		stage.ProcessStage.SetForcedExportInstances(forced_ProcessStage)
		defer stage.ProcessStage.SetForcedExportInstances(nil)
	}
	if stage.StructureStage != nil {
		stage.StructureStage.SetForcedExportInstances(forced_StructureStage)
		defer stage.StructureStage.SetForcedExportInstances(nil)
	}

	if stage.ProcessStage != nil {
		subFile := filepath.Join(dirPath, stage.ProcessStage.GetDirStageFileName())
		_, statErr := os.Stat(subFile)
		if stage.ProcessStage.HasLocalInstances() || len(stage.ProcessStage.GetKnownExportsMap()) > 0 || statErr == nil {
			subImports, errSub := stage.ProcessStage.MarshallOwnDirectory(dirPath)
			if errSub != nil {
				return errSub
			}
			for impP, srcD := range subImports {
				collectExtImportMod(impP, srcD)
			}
		}
	}
	if stage.StructureStage != nil {
		subFile := filepath.Join(dirPath, stage.StructureStage.GetDirStageFileName())
		_, statErr := os.Stat(subFile)
		if stage.StructureStage.HasLocalInstances() || len(stage.StructureStage.GetKnownExportsMap()) > 0 || statErr == nil {
			subImports, errSub := stage.StructureStage.MarshallOwnDirectory(dirPath)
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
	managedFiles["stage_archi.go"] = true
	if stage.ProcessStage != nil {
		managedFiles[stage.ProcessStage.GetDirStageFileName()] = true
	}
	if stage.StructureStage != nil {
		managedFiles[stage.StructureStage.GetDirStageFileName()] = true
	}

	keepRefs := gong_runtime.CollectReferencedExportIdentsInDir(dirPath, managedFiles)
	stage.GongCompactForSquash(make(map[any]bool), keepRefs)

	stage.SetSuppressTombstones(true, keepRefs)
	defer stage.SetSuppressTombstones(false, nil)
	if stage.ProcessStage != nil {
		stage.ProcessStage.SetSuppressTombstones(true, keepRefs)
		defer stage.ProcessStage.SetSuppressTombstones(false, nil)
	}
	if stage.StructureStage != nil {
		stage.StructureStage.SetSuppressTombstones(true, keepRefs)
		defer stage.StructureStage.SetSuppressTombstones(false, nil)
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
	managedFiles["stage_archi.go"] = true
	if stage.ProcessStage != nil {
		managedFiles[stage.ProcessStage.GetDirStageFileName()] = true
	}
	if stage.StructureStage != nil {
		managedFiles[stage.StructureStage.GetDirStageFileName()] = true
	}

	keepRefs := gong_runtime.CollectReferencedExportIdentsInFiles(existingFiles, managedFiles)
	stage.GongCompactForSquash(make(map[any]bool), keepRefs)

	stage.SetSuppressTombstones(true, keepRefs)
	defer stage.SetSuppressTombstones(false, nil)
	if stage.ProcessStage != nil {
		stage.ProcessStage.SetSuppressTombstones(true, keepRefs)
		defer stage.ProcessStage.SetSuppressTombstones(false, nil)
	}
	if stage.StructureStage != nil {
		stage.StructureStage.SetSuppressTombstones(true, keepRefs)
		defer stage.StructureStage.SetSuppressTombstones(false, nil)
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
	return "stage_archi.go"
}

// MarshallDirectoryFiles marshals the stage (and coordinated sub-stages) in memory as directory files
// (stage_archi.go, sub-stage files, and optionally go.mod), suitable for both native and WASM bridges.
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

	forced_ProcessStage := make(map[any]bool)
	forced_StructureStage := make(map[any]bool)
	if stage.ProcessStage != nil {
		stage.ProcessStage.SetForcedExportInstances(forced_ProcessStage)
		defer stage.ProcessStage.SetForcedExportInstances(nil)
	}
	if stage.StructureStage != nil {
		stage.StructureStage.SetForcedExportInstances(forced_StructureStage)
		defer stage.StructureStage.SetForcedExportInstances(nil)
	}

	if stage.ProcessStage != nil {
		if stage.ProcessStage.HasLocalInstances() || len(stage.ProcessStage.GetKnownExportsMap()) > 0 {
			subCode, subImports, errSub := stage.ProcessStage.MarshallOwnDirectoryCode("data", nil)
			if errSub != nil {
				return nil, errSub
			}
			files[stage.ProcessStage.GetDirStageFileName()] = []byte(subCode)
			for impP, srcD := range subImports {
				collectExtImportMod(impP, srcD)
			}
		}
	}
	if stage.StructureStage != nil {
		if stage.StructureStage.HasLocalInstances() || len(stage.StructureStage.GetKnownExportsMap()) > 0 {
			subCode, subImports, errSub := stage.StructureStage.MarshallOwnDirectoryCode("data", nil)
			if errSub != nil {
				return nil, errSub
			}
			files[stage.StructureStage.GetDirStageFileName()] = []byte(subCode)
			for impP, srcD := range subImports {
				collectExtImportMod(impP, srcD)
			}
		}
	}
	code, ownImports, err := stage.MarshallOwnDirectoryCode("data", nil)
	if err != nil {
		return nil, err
	}
	files["stage_archi.go"] = []byte(code)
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
// suitable for directory-based module persistence (exposing StageArchi).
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
		for _, ev := range gong_runtime.ScanBytesExportedVars("stage_archi.go", existingFileBytes) {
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
		for _, datacorrespondence := range __gong__sortStageSetInstances(stage.DataCorrespondences, stage.DataCorrespondence_stagedOrder) {
			if stage.IsExternalInstance(datacorrespondence) {
				continue
			}
			datacorrespondenceIdent := strings.Replace(datacorrespondence.GongGetIdentifier(stage), "__models__", "__archi__", 1)
			isInstExported := true
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(datacorrespondence)
				stage.RecordKnownExport(expIdent, "DataCorrespondence", datacorrespondence.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &archi.DataCorrespondence{Name: %s}", expIdent, __gong__toRawStringLiteral(datacorrespondence.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", datacorrespondenceIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&archi.DataCorrespondence{Name: %s}).Stage(stage)", datacorrespondenceIdent, __gong__toRawStringLiteral(datacorrespondence.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", datacorrespondenceIdent, __gong__toRawStringLiteral(datacorrespondence.Name)))
			if datacorrespondence.MappingKind.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.MappingKind = archi.%s", datacorrespondenceIdent, datacorrespondence.MappingKind.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.MappingKind = \"\"", datacorrespondenceIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.TransformationRule = %s", datacorrespondenceIdent, __gong__toRawStringLiteral(datacorrespondence.TransformationRule)))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", datacorrespondenceIdent, __gong__toRawStringLiteral(datacorrespondence.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", datacorrespondenceIdent, datacorrespondence.IsExpanded))
			for _, elem := range datacorrespondence.ProcessDatas {
				if elem == nil {
					continue
				}
				if stage.ProcessStage != nil {
					if extRef, isExt := stage.ProcessStage.GetExternalExport(elem); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.ProcessStage.GongGetExportIdentifier(elem)
					pointers.WriteString(fmt.Sprintf("\n\t%s.ProcessDatas = append(%s.ProcessDatas, %s)", datacorrespondenceIdent, datacorrespondenceIdent, targetIdent))
					pointers.WriteString(fmt.Sprintf("\n\tif %s != nil {\n\t\t%s.IF_to_data_correspondences = append(%s.IF_to_data_correspondences, %s)\n\t}", targetIdent, targetIdent, targetIdent, datacorrespondenceIdent))
				}
			}
			for _, elem := range datacorrespondence.StructureDatas {
				if elem == nil {
					continue
				}
				if stage.StructureStage != nil {
					if extRef, isExt := stage.StructureStage.GetExternalExport(elem); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.StructureStage.GongGetExportIdentifier(elem)
					pointers.WriteString(fmt.Sprintf("\n\t%s.StructureDatas = append(%s.StructureDatas, %s)", datacorrespondenceIdent, datacorrespondenceIdent, targetIdent))
					pointers.WriteString(fmt.Sprintf("\n\tif %s != nil {\n\t\t%s.IF_to_data_correspondences = append(%s.IF_to_data_correspondences, %s)\n\t}", targetIdent, targetIdent, targetIdent, datacorrespondenceIdent))
				}
			}
		}
	}
	if stage != nil {
		for _, datacorrespondenceshape := range __gong__sortStageSetInstances(stage.DataCorrespondenceShapes, stage.DataCorrespondenceShape_stagedOrder) {
			if stage.IsExternalInstance(datacorrespondenceshape) {
				continue
			}
			datacorrespondenceshapeIdent := strings.Replace(datacorrespondenceshape.GongGetIdentifier(stage), "__models__", "__archi__", 1)
			isInstExported := stage.IsForcedExportInstance(datacorrespondenceshape)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(datacorrespondenceshape)
				stage.RecordKnownExport(expIdent, "DataCorrespondenceShape", datacorrespondenceshape.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &archi.DataCorrespondenceShape{Name: %s}", expIdent, __gong__toRawStringLiteral(datacorrespondenceshape.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", datacorrespondenceshapeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&archi.DataCorrespondenceShape{Name: %s}).Stage(stage)", datacorrespondenceshapeIdent, __gong__toRawStringLiteral(datacorrespondenceshape.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", datacorrespondenceshapeIdent, __gong__toRawStringLiteral(datacorrespondenceshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", datacorrespondenceshapeIdent, datacorrespondenceshape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", datacorrespondenceshapeIdent, datacorrespondenceshape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", datacorrespondenceshapeIdent, datacorrespondenceshape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", datacorrespondenceshapeIdent, datacorrespondenceshape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", datacorrespondenceshapeIdent, datacorrespondenceshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", datacorrespondenceshapeIdent, datacorrespondenceshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Color = %s", datacorrespondenceshapeIdent, __gong__toRawStringLiteral(datacorrespondenceshape.Color)))
			values.WriteString(fmt.Sprintf("\n\t%s.FillOpacity = %f", datacorrespondenceshapeIdent, datacorrespondenceshape.FillOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", datacorrespondenceshapeIdent, __gong__toRawStringLiteral(datacorrespondenceshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", datacorrespondenceshapeIdent, datacorrespondenceshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", datacorrespondenceshapeIdent, datacorrespondenceshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", datacorrespondenceshapeIdent, __gong__toRawStringLiteral(datacorrespondenceshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.RX = %f", datacorrespondenceshapeIdent, datacorrespondenceshape.RX))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", datacorrespondenceshapeIdent, __gong__toRawStringLiteral(datacorrespondenceshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontWeight = %s", datacorrespondenceshapeIdent, __gong__toRawStringLiteral(datacorrespondenceshape.FontWeight)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", datacorrespondenceshapeIdent, __gong__toRawStringLiteral(datacorrespondenceshape.FontColor)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsLayoutDirectionDifferent = %t", datacorrespondenceshapeIdent, datacorrespondenceshape.IsLayoutDirectionDifferent))
			if datacorrespondenceshape.DataCorrespondence != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(datacorrespondenceshape.DataCorrespondence); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(datacorrespondenceshape.DataCorrespondence)
				} else {
					targetIdent = strings.Replace(datacorrespondenceshape.DataCorrespondence.GongGetIdentifier(stage), "__models__", "__archi__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.DataCorrespondence = %s", datacorrespondenceshapeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, diagramarchi := range __gong__sortStageSetInstances(stage.DiagramArchis, stage.DiagramArchi_stagedOrder) {
			if stage.IsExternalInstance(diagramarchi) {
				continue
			}
			diagramarchiIdent := strings.Replace(diagramarchi.GongGetIdentifier(stage), "__models__", "__archi__", 1)
			isInstExported := stage.IsForcedExportInstance(diagramarchi)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(diagramarchi)
				stage.RecordKnownExport(expIdent, "DiagramArchi", diagramarchi.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &archi.DiagramArchi{Name: %s}", expIdent, __gong__toRawStringLiteral(diagramarchi.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", diagramarchiIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&archi.DiagramArchi{Name: %s}).Stage(stage)", diagramarchiIdent, __gong__toRawStringLiteral(diagramarchi.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", diagramarchiIdent, __gong__toRawStringLiteral(diagramarchi.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", diagramarchiIdent, __gong__toRawStringLiteral(diagramarchi.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", diagramarchiIdent, __gong__toRawStringLiteral(diagramarchi.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", diagramarchiIdent, diagramarchi.IsExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsChecked = %t", diagramarchiIdent, diagramarchi.IsChecked))
			values.WriteString(fmt.Sprintf("\n\t%s.IsEditable_ = %t", diagramarchiIdent, diagramarchi.IsEditable_))
			values.WriteString(fmt.Sprintf("\n\t%s.IsShowPrefix = %t", diagramarchiIdent, diagramarchi.IsShowPrefix))
			values.WriteString(fmt.Sprintf("\n\t%s.IsInAutoLayoutMode = %t", diagramarchiIdent, diagramarchi.IsInAutoLayoutMode))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", diagramarchiIdent, diagramarchi.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", diagramarchiIdent, diagramarchi.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.DefaultBoxWidth = %f", diagramarchiIdent, diagramarchi.DefaultBoxWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.DefaultBoxHeigth = %f", diagramarchiIdent, diagramarchi.DefaultBoxHeigth))
			values.WriteString(fmt.Sprintf("\n\t%s.IsProcessElementsNodeExpanded = %t", diagramarchiIdent, diagramarchi.IsProcessElementsNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsResourceAllocationsNodeExpanded = %t", diagramarchiIdent, diagramarchi.IsResourceAllocationsNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsDataCorrespondencesNodeExpanded = %t", diagramarchiIdent, diagramarchi.IsDataCorrespondencesNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsStructureElementsNodeExpanded = %t", diagramarchiIdent, diagramarchi.IsStructureElementsNodeExpanded))
			for _, elem := range diagramarchi.ResourceAllocations {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__archi__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.ResourceAllocations = append(%s.ResourceAllocations, %s)", diagramarchiIdent, diagramarchiIdent, targetIdent))
			}
			for _, elem := range diagramarchi.ResourceAllocation_Shapes {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__archi__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.ResourceAllocation_Shapes = append(%s.ResourceAllocation_Shapes, %s)", diagramarchiIdent, diagramarchiIdent, targetIdent))
			}
			for _, elem := range diagramarchi.DataCorrespondences {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__archi__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.DataCorrespondences = append(%s.DataCorrespondences, %s)", diagramarchiIdent, diagramarchiIdent, targetIdent))
			}
			for _, elem := range diagramarchi.DataCorrespondence_Shapes {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__archi__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.DataCorrespondence_Shapes = append(%s.DataCorrespondence_Shapes, %s)", diagramarchiIdent, diagramarchiIdent, targetIdent))
			}
			for _, elem := range diagramarchi.ProcessParticipant_Shapes {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__archi__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.ProcessParticipant_Shapes = append(%s.ProcessParticipant_Shapes, %s)", diagramarchiIdent, diagramarchiIdent, targetIdent))
			}
			for _, elem := range diagramarchi.ProcessResource_Shapes {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__archi__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.ProcessResource_Shapes = append(%s.ProcessResource_Shapes, %s)", diagramarchiIdent, diagramarchiIdent, targetIdent))
			}
			for _, elem := range diagramarchi.ProcessData_Shapes {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__archi__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.ProcessData_Shapes = append(%s.ProcessData_Shapes, %s)", diagramarchiIdent, diagramarchiIdent, targetIdent))
			}
			for _, elem := range diagramarchi.StructureSystem_Shapes {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__archi__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.StructureSystem_Shapes = append(%s.StructureSystem_Shapes, %s)", diagramarchiIdent, diagramarchiIdent, targetIdent))
			}
			for _, elem := range diagramarchi.StructurePart_Shapes {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__archi__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.StructurePart_Shapes = append(%s.StructurePart_Shapes, %s)", diagramarchiIdent, diagramarchiIdent, targetIdent))
			}
			for _, elem := range diagramarchi.StructureData_Shapes {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__archi__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.StructureData_Shapes = append(%s.StructureData_Shapes, %s)", diagramarchiIdent, diagramarchiIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, library := range __gong__sortStageSetInstances(stage.Librarys, stage.Library_stagedOrder) {
			if stage.IsExternalInstance(library) {
				continue
			}
			libraryIdent := strings.Replace(library.GongGetIdentifier(stage), "__models__", "__archi__", 1)
			isInstExported := stage.IsForcedExportInstance(library)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(library)
				stage.RecordKnownExport(expIdent, "Library", library.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &archi.Library{Name: %s}", expIdent, __gong__toRawStringLiteral(library.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", libraryIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&archi.Library{Name: %s}).Stage(stage)", libraryIdent, __gong__toRawStringLiteral(library.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", libraryIdent, __gong__toRawStringLiteral(library.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", libraryIdent, __gong__toRawStringLiteral(library.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", libraryIdent, __gong__toRawStringLiteral(library.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", libraryIdent, library.IsExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsRootLibrary = %t", libraryIdent, library.IsRootLibrary))
			values.WriteString(fmt.Sprintf("\n\t%s.NbPixPerCharacter = %f", libraryIdent, library.NbPixPerCharacter))
			values.WriteString(fmt.Sprintf("\n\t%s.LogoSVGFile = %s", libraryIdent, __gong__toRawStringLiteral(library.LogoSVGFile)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsSubLibrariesNodeExpanded = %t", libraryIdent, library.IsSubLibrariesNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsResourceAllocationsNodeExpanded = %t", libraryIdent, library.IsResourceAllocationsNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsDataCorrespondencesNodeExpanded = %t", libraryIdent, library.IsDataCorrespondencesNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsDiagramsNodeExpanded = %t", libraryIdent, library.IsDiagramsNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsStructureToProcessNodeExpanded = %t", libraryIdent, library.IsStructureToProcessNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsProcessToStructureNodeExpanded = %t", libraryIdent, library.IsProcessToStructureNodeExpanded))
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
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__archi__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.SubLibraries = append(%s.SubLibraries, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.ResourceAllocations {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__archi__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.ResourceAllocations = append(%s.ResourceAllocations, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.DataCorrespondences {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__archi__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.DataCorrespondences = append(%s.DataCorrespondences, %s)", libraryIdent, libraryIdent, targetIdent))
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
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__archi__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Diagrams = append(%s.Diagrams, %s)", libraryIdent, libraryIdent, targetIdent))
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
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__archi__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.SubLibrariesWhoseNodeIsExpanded = append(%s.SubLibrariesWhoseNodeIsExpanded, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.ResourceAllocationsWhoseNodeIsExpanded {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__archi__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.ResourceAllocationsWhoseNodeIsExpanded = append(%s.ResourceAllocationsWhoseNodeIsExpanded, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.DataCorrespondencesWhoseNodeIsExpanded {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__archi__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.DataCorrespondencesWhoseNodeIsExpanded = append(%s.DataCorrespondencesWhoseNodeIsExpanded, %s)", libraryIdent, libraryIdent, targetIdent))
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
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__archi__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.DiagramsWhoseNodeIsExpanded = append(%s.DiagramsWhoseNodeIsExpanded, %s)", libraryIdent, libraryIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, processdatashape := range __gong__sortStageSetInstances(stage.ProcessDataShapes, stage.ProcessDataShape_stagedOrder) {
			if stage.IsExternalInstance(processdatashape) {
				continue
			}
			processdatashapeIdent := strings.Replace(processdatashape.GongGetIdentifier(stage), "__models__", "__archi__", 1)
			isInstExported := stage.IsForcedExportInstance(processdatashape)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(processdatashape)
				stage.RecordKnownExport(expIdent, "ProcessDataShape", processdatashape.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &archi.ProcessDataShape{Name: %s}", expIdent, __gong__toRawStringLiteral(processdatashape.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", processdatashapeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&archi.ProcessDataShape{Name: %s}).Stage(stage)", processdatashapeIdent, __gong__toRawStringLiteral(processdatashape.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", processdatashapeIdent, __gong__toRawStringLiteral(processdatashape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", processdatashapeIdent, processdatashape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", processdatashapeIdent, processdatashape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", processdatashapeIdent, processdatashape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", processdatashapeIdent, processdatashape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", processdatashapeIdent, processdatashape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", processdatashapeIdent, processdatashape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Color = %s", processdatashapeIdent, __gong__toRawStringLiteral(processdatashape.Color)))
			values.WriteString(fmt.Sprintf("\n\t%s.FillOpacity = %f", processdatashapeIdent, processdatashape.FillOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", processdatashapeIdent, __gong__toRawStringLiteral(processdatashape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", processdatashapeIdent, processdatashape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", processdatashapeIdent, processdatashape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", processdatashapeIdent, __gong__toRawStringLiteral(processdatashape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.RX = %f", processdatashapeIdent, processdatashape.RX))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", processdatashapeIdent, __gong__toRawStringLiteral(processdatashape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontWeight = %s", processdatashapeIdent, __gong__toRawStringLiteral(processdatashape.FontWeight)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", processdatashapeIdent, __gong__toRawStringLiteral(processdatashape.FontColor)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsLayoutDirectionDifferent = %t", processdatashapeIdent, processdatashape.IsLayoutDirectionDifferent))
			if processdatashape.Data != nil {
				if stage.ProcessStage != nil {
					if extRef, isExt := stage.ProcessStage.GetExternalExport(processdatashape.Data); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.ProcessStage.GongGetExportIdentifier(processdatashape.Data)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Data = %s", processdatashapeIdent, targetIdent))
				}
			}
		}
	}
	if stage != nil {
		for _, processparticipantshape := range __gong__sortStageSetInstances(stage.ProcessParticipantShapes, stage.ProcessParticipantShape_stagedOrder) {
			if stage.IsExternalInstance(processparticipantshape) {
				continue
			}
			processparticipantshapeIdent := strings.Replace(processparticipantshape.GongGetIdentifier(stage), "__models__", "__archi__", 1)
			isInstExported := stage.IsForcedExportInstance(processparticipantshape)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(processparticipantshape)
				stage.RecordKnownExport(expIdent, "ProcessParticipantShape", processparticipantshape.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &archi.ProcessParticipantShape{Name: %s}", expIdent, __gong__toRawStringLiteral(processparticipantshape.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", processparticipantshapeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&archi.ProcessParticipantShape{Name: %s}).Stage(stage)", processparticipantshapeIdent, __gong__toRawStringLiteral(processparticipantshape.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", processparticipantshapeIdent, __gong__toRawStringLiteral(processparticipantshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", processparticipantshapeIdent, processparticipantshape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", processparticipantshapeIdent, processparticipantshape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", processparticipantshapeIdent, processparticipantshape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", processparticipantshapeIdent, processparticipantshape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", processparticipantshapeIdent, processparticipantshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", processparticipantshapeIdent, processparticipantshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Color = %s", processparticipantshapeIdent, __gong__toRawStringLiteral(processparticipantshape.Color)))
			values.WriteString(fmt.Sprintf("\n\t%s.FillOpacity = %f", processparticipantshapeIdent, processparticipantshape.FillOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", processparticipantshapeIdent, __gong__toRawStringLiteral(processparticipantshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", processparticipantshapeIdent, processparticipantshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", processparticipantshapeIdent, processparticipantshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", processparticipantshapeIdent, __gong__toRawStringLiteral(processparticipantshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.RX = %f", processparticipantshapeIdent, processparticipantshape.RX))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", processparticipantshapeIdent, __gong__toRawStringLiteral(processparticipantshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontWeight = %s", processparticipantshapeIdent, __gong__toRawStringLiteral(processparticipantshape.FontWeight)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", processparticipantshapeIdent, __gong__toRawStringLiteral(processparticipantshape.FontColor)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsLayoutDirectionDifferent = %t", processparticipantshapeIdent, processparticipantshape.IsLayoutDirectionDifferent))
			if processparticipantshape.Participant != nil {
				if stage.ProcessStage != nil {
					if extRef, isExt := stage.ProcessStage.GetExternalExport(processparticipantshape.Participant); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.ProcessStage.GongGetExportIdentifier(processparticipantshape.Participant)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Participant = %s", processparticipantshapeIdent, targetIdent))
				}
			}
		}
	}
	if stage != nil {
		for _, processresourceshape := range __gong__sortStageSetInstances(stage.ProcessResourceShapes, stage.ProcessResourceShape_stagedOrder) {
			if stage.IsExternalInstance(processresourceshape) {
				continue
			}
			processresourceshapeIdent := strings.Replace(processresourceshape.GongGetIdentifier(stage), "__models__", "__archi__", 1)
			isInstExported := stage.IsForcedExportInstance(processresourceshape)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(processresourceshape)
				stage.RecordKnownExport(expIdent, "ProcessResourceShape", processresourceshape.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &archi.ProcessResourceShape{Name: %s}", expIdent, __gong__toRawStringLiteral(processresourceshape.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", processresourceshapeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&archi.ProcessResourceShape{Name: %s}).Stage(stage)", processresourceshapeIdent, __gong__toRawStringLiteral(processresourceshape.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", processresourceshapeIdent, __gong__toRawStringLiteral(processresourceshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", processresourceshapeIdent, processresourceshape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", processresourceshapeIdent, processresourceshape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", processresourceshapeIdent, processresourceshape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", processresourceshapeIdent, processresourceshape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", processresourceshapeIdent, processresourceshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", processresourceshapeIdent, processresourceshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Color = %s", processresourceshapeIdent, __gong__toRawStringLiteral(processresourceshape.Color)))
			values.WriteString(fmt.Sprintf("\n\t%s.FillOpacity = %f", processresourceshapeIdent, processresourceshape.FillOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", processresourceshapeIdent, __gong__toRawStringLiteral(processresourceshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", processresourceshapeIdent, processresourceshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", processresourceshapeIdent, processresourceshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", processresourceshapeIdent, __gong__toRawStringLiteral(processresourceshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.RX = %f", processresourceshapeIdent, processresourceshape.RX))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", processresourceshapeIdent, __gong__toRawStringLiteral(processresourceshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontWeight = %s", processresourceshapeIdent, __gong__toRawStringLiteral(processresourceshape.FontWeight)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", processresourceshapeIdent, __gong__toRawStringLiteral(processresourceshape.FontColor)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsLayoutDirectionDifferent = %t", processresourceshapeIdent, processresourceshape.IsLayoutDirectionDifferent))
			if processresourceshape.Resource != nil {
				if stage.ProcessStage != nil {
					if extRef, isExt := stage.ProcessStage.GetExternalExport(processresourceshape.Resource); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.ProcessStage.GongGetExportIdentifier(processresourceshape.Resource)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Resource = %s", processresourceshapeIdent, targetIdent))
				}
			}
		}
	}
	if stage != nil {
		for _, resourceallocation := range __gong__sortStageSetInstances(stage.ResourceAllocations, stage.ResourceAllocation_stagedOrder) {
			if stage.IsExternalInstance(resourceallocation) {
				continue
			}
			resourceallocationIdent := strings.Replace(resourceallocation.GongGetIdentifier(stage), "__models__", "__archi__", 1)
			isInstExported := true
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(resourceallocation)
				stage.RecordKnownExport(expIdent, "ResourceAllocation", resourceallocation.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &archi.ResourceAllocation{Name: %s}", expIdent, __gong__toRawStringLiteral(resourceallocation.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", resourceallocationIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&archi.ResourceAllocation{Name: %s}).Stage(stage)", resourceallocationIdent, __gong__toRawStringLiteral(resourceallocation.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", resourceallocationIdent, __gong__toRawStringLiteral(resourceallocation.Name)))
			if resourceallocation.Role.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.Role = archi.%s", resourceallocationIdent, resourceallocation.Role.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.Role = \"\"", resourceallocationIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Rationale = %s", resourceallocationIdent, __gong__toRawStringLiteral(resourceallocation.Rationale)))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", resourceallocationIdent, __gong__toRawStringLiteral(resourceallocation.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", resourceallocationIdent, resourceallocation.IsExpanded))
			for _, elem := range resourceallocation.ProcessParticipants {
				if elem == nil {
					continue
				}
				if stage.ProcessStage != nil {
					if extRef, isExt := stage.ProcessStage.GetExternalExport(elem); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.ProcessStage.GongGetExportIdentifier(elem)
					pointers.WriteString(fmt.Sprintf("\n\t%s.ProcessParticipants = append(%s.ProcessParticipants, %s)", resourceallocationIdent, resourceallocationIdent, targetIdent))
					pointers.WriteString(fmt.Sprintf("\n\tif %s != nil {\n\t\t%s.IF_to_allocations = append(%s.IF_to_allocations, %s)\n\t}", targetIdent, targetIdent, targetIdent, resourceallocationIdent))
				}
			}
			for _, elem := range resourceallocation.ProcessResources {
				if elem == nil {
					continue
				}
				if stage.ProcessStage != nil {
					if extRef, isExt := stage.ProcessStage.GetExternalExport(elem); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.ProcessStage.GongGetExportIdentifier(elem)
					pointers.WriteString(fmt.Sprintf("\n\t%s.ProcessResources = append(%s.ProcessResources, %s)", resourceallocationIdent, resourceallocationIdent, targetIdent))
					pointers.WriteString(fmt.Sprintf("\n\tif %s != nil {\n\t\t%s.IF_to_allocations = append(%s.IF_to_allocations, %s)\n\t}", targetIdent, targetIdent, targetIdent, resourceallocationIdent))
				}
			}
			for _, elem := range resourceallocation.StructureSystems {
				if elem == nil {
					continue
				}
				if stage.StructureStage != nil {
					if extRef, isExt := stage.StructureStage.GetExternalExport(elem); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.StructureStage.GongGetExportIdentifier(elem)
					pointers.WriteString(fmt.Sprintf("\n\t%s.StructureSystems = append(%s.StructureSystems, %s)", resourceallocationIdent, resourceallocationIdent, targetIdent))
					pointers.WriteString(fmt.Sprintf("\n\tif %s != nil {\n\t\t%s.IF_to_allocations = append(%s.IF_to_allocations, %s)\n\t}", targetIdent, targetIdent, targetIdent, resourceallocationIdent))
				}
			}
			for _, elem := range resourceallocation.StructureParts {
				if elem == nil {
					continue
				}
				if stage.StructureStage != nil {
					if extRef, isExt := stage.StructureStage.GetExternalExport(elem); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.StructureStage.GongGetExportIdentifier(elem)
					pointers.WriteString(fmt.Sprintf("\n\t%s.StructureParts = append(%s.StructureParts, %s)", resourceallocationIdent, resourceallocationIdent, targetIdent))
					pointers.WriteString(fmt.Sprintf("\n\tif %s != nil {\n\t\t%s.IF_to_allocations = append(%s.IF_to_allocations, %s)\n\t}", targetIdent, targetIdent, targetIdent, resourceallocationIdent))
				}
			}
		}
	}
	if stage != nil {
		for _, resourceallocationshape := range __gong__sortStageSetInstances(stage.ResourceAllocationShapes, stage.ResourceAllocationShape_stagedOrder) {
			if stage.IsExternalInstance(resourceallocationshape) {
				continue
			}
			resourceallocationshapeIdent := strings.Replace(resourceallocationshape.GongGetIdentifier(stage), "__models__", "__archi__", 1)
			isInstExported := stage.IsForcedExportInstance(resourceallocationshape)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(resourceallocationshape)
				stage.RecordKnownExport(expIdent, "ResourceAllocationShape", resourceallocationshape.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &archi.ResourceAllocationShape{Name: %s}", expIdent, __gong__toRawStringLiteral(resourceallocationshape.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", resourceallocationshapeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&archi.ResourceAllocationShape{Name: %s}).Stage(stage)", resourceallocationshapeIdent, __gong__toRawStringLiteral(resourceallocationshape.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", resourceallocationshapeIdent, __gong__toRawStringLiteral(resourceallocationshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", resourceallocationshapeIdent, resourceallocationshape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", resourceallocationshapeIdent, resourceallocationshape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", resourceallocationshapeIdent, resourceallocationshape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", resourceallocationshapeIdent, resourceallocationshape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", resourceallocationshapeIdent, resourceallocationshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", resourceallocationshapeIdent, resourceallocationshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Color = %s", resourceallocationshapeIdent, __gong__toRawStringLiteral(resourceallocationshape.Color)))
			values.WriteString(fmt.Sprintf("\n\t%s.FillOpacity = %f", resourceallocationshapeIdent, resourceallocationshape.FillOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", resourceallocationshapeIdent, __gong__toRawStringLiteral(resourceallocationshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", resourceallocationshapeIdent, resourceallocationshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", resourceallocationshapeIdent, resourceallocationshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", resourceallocationshapeIdent, __gong__toRawStringLiteral(resourceallocationshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.RX = %f", resourceallocationshapeIdent, resourceallocationshape.RX))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", resourceallocationshapeIdent, __gong__toRawStringLiteral(resourceallocationshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontWeight = %s", resourceallocationshapeIdent, __gong__toRawStringLiteral(resourceallocationshape.FontWeight)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", resourceallocationshapeIdent, __gong__toRawStringLiteral(resourceallocationshape.FontColor)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsLayoutDirectionDifferent = %t", resourceallocationshapeIdent, resourceallocationshape.IsLayoutDirectionDifferent))
			if resourceallocationshape.ResourceAllocation != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(resourceallocationshape.ResourceAllocation); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(resourceallocationshape.ResourceAllocation)
				} else {
					targetIdent = strings.Replace(resourceallocationshape.ResourceAllocation.GongGetIdentifier(stage), "__models__", "__archi__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.ResourceAllocation = %s", resourceallocationshapeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, structuredatashape := range __gong__sortStageSetInstances(stage.StructureDataShapes, stage.StructureDataShape_stagedOrder) {
			if stage.IsExternalInstance(structuredatashape) {
				continue
			}
			structuredatashapeIdent := strings.Replace(structuredatashape.GongGetIdentifier(stage), "__models__", "__archi__", 1)
			isInstExported := stage.IsForcedExportInstance(structuredatashape)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(structuredatashape)
				stage.RecordKnownExport(expIdent, "StructureDataShape", structuredatashape.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &archi.StructureDataShape{Name: %s}", expIdent, __gong__toRawStringLiteral(structuredatashape.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", structuredatashapeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&archi.StructureDataShape{Name: %s}).Stage(stage)", structuredatashapeIdent, __gong__toRawStringLiteral(structuredatashape.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", structuredatashapeIdent, __gong__toRawStringLiteral(structuredatashape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", structuredatashapeIdent, structuredatashape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", structuredatashapeIdent, structuredatashape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", structuredatashapeIdent, structuredatashape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", structuredatashapeIdent, structuredatashape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", structuredatashapeIdent, structuredatashape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", structuredatashapeIdent, structuredatashape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Color = %s", structuredatashapeIdent, __gong__toRawStringLiteral(structuredatashape.Color)))
			values.WriteString(fmt.Sprintf("\n\t%s.FillOpacity = %f", structuredatashapeIdent, structuredatashape.FillOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", structuredatashapeIdent, __gong__toRawStringLiteral(structuredatashape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", structuredatashapeIdent, structuredatashape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", structuredatashapeIdent, structuredatashape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", structuredatashapeIdent, __gong__toRawStringLiteral(structuredatashape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.RX = %f", structuredatashapeIdent, structuredatashape.RX))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", structuredatashapeIdent, __gong__toRawStringLiteral(structuredatashape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontWeight = %s", structuredatashapeIdent, __gong__toRawStringLiteral(structuredatashape.FontWeight)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", structuredatashapeIdent, __gong__toRawStringLiteral(structuredatashape.FontColor)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsLayoutDirectionDifferent = %t", structuredatashapeIdent, structuredatashape.IsLayoutDirectionDifferent))
			if structuredatashape.Data != nil {
				if stage.StructureStage != nil {
					if extRef, isExt := stage.StructureStage.GetExternalExport(structuredatashape.Data); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.StructureStage.GongGetExportIdentifier(structuredatashape.Data)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Data = %s", structuredatashapeIdent, targetIdent))
				}
			}
		}
	}
	if stage != nil {
		for _, structurepartshape := range __gong__sortStageSetInstances(stage.StructurePartShapes, stage.StructurePartShape_stagedOrder) {
			if stage.IsExternalInstance(structurepartshape) {
				continue
			}
			structurepartshapeIdent := strings.Replace(structurepartshape.GongGetIdentifier(stage), "__models__", "__archi__", 1)
			isInstExported := stage.IsForcedExportInstance(structurepartshape)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(structurepartshape)
				stage.RecordKnownExport(expIdent, "StructurePartShape", structurepartshape.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &archi.StructurePartShape{Name: %s}", expIdent, __gong__toRawStringLiteral(structurepartshape.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", structurepartshapeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&archi.StructurePartShape{Name: %s}).Stage(stage)", structurepartshapeIdent, __gong__toRawStringLiteral(structurepartshape.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", structurepartshapeIdent, __gong__toRawStringLiteral(structurepartshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", structurepartshapeIdent, structurepartshape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", structurepartshapeIdent, structurepartshape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", structurepartshapeIdent, structurepartshape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", structurepartshapeIdent, structurepartshape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", structurepartshapeIdent, structurepartshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", structurepartshapeIdent, structurepartshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Color = %s", structurepartshapeIdent, __gong__toRawStringLiteral(structurepartshape.Color)))
			values.WriteString(fmt.Sprintf("\n\t%s.FillOpacity = %f", structurepartshapeIdent, structurepartshape.FillOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", structurepartshapeIdent, __gong__toRawStringLiteral(structurepartshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", structurepartshapeIdent, structurepartshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", structurepartshapeIdent, structurepartshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", structurepartshapeIdent, __gong__toRawStringLiteral(structurepartshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.RX = %f", structurepartshapeIdent, structurepartshape.RX))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", structurepartshapeIdent, __gong__toRawStringLiteral(structurepartshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontWeight = %s", structurepartshapeIdent, __gong__toRawStringLiteral(structurepartshape.FontWeight)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", structurepartshapeIdent, __gong__toRawStringLiteral(structurepartshape.FontColor)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsLayoutDirectionDifferent = %t", structurepartshapeIdent, structurepartshape.IsLayoutDirectionDifferent))
			if structurepartshape.Part != nil {
				if stage.StructureStage != nil {
					if extRef, isExt := stage.StructureStage.GetExternalExport(structurepartshape.Part); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.StructureStage.GongGetExportIdentifier(structurepartshape.Part)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Part = %s", structurepartshapeIdent, targetIdent))
				}
			}
		}
	}
	if stage != nil {
		for _, structuresystemshape := range __gong__sortStageSetInstances(stage.StructureSystemShapes, stage.StructureSystemShape_stagedOrder) {
			if stage.IsExternalInstance(structuresystemshape) {
				continue
			}
			structuresystemshapeIdent := strings.Replace(structuresystemshape.GongGetIdentifier(stage), "__models__", "__archi__", 1)
			isInstExported := stage.IsForcedExportInstance(structuresystemshape)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(structuresystemshape)
				stage.RecordKnownExport(expIdent, "StructureSystemShape", structuresystemshape.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &archi.StructureSystemShape{Name: %s}", expIdent, __gong__toRawStringLiteral(structuresystemshape.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", structuresystemshapeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&archi.StructureSystemShape{Name: %s}).Stage(stage)", structuresystemshapeIdent, __gong__toRawStringLiteral(structuresystemshape.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", structuresystemshapeIdent, __gong__toRawStringLiteral(structuresystemshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", structuresystemshapeIdent, structuresystemshape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", structuresystemshapeIdent, structuresystemshape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", structuresystemshapeIdent, structuresystemshape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", structuresystemshapeIdent, structuresystemshape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", structuresystemshapeIdent, structuresystemshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", structuresystemshapeIdent, structuresystemshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Color = %s", structuresystemshapeIdent, __gong__toRawStringLiteral(structuresystemshape.Color)))
			values.WriteString(fmt.Sprintf("\n\t%s.FillOpacity = %f", structuresystemshapeIdent, structuresystemshape.FillOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", structuresystemshapeIdent, __gong__toRawStringLiteral(structuresystemshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", structuresystemshapeIdent, structuresystemshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", structuresystemshapeIdent, structuresystemshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", structuresystemshapeIdent, __gong__toRawStringLiteral(structuresystemshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.RX = %f", structuresystemshapeIdent, structuresystemshape.RX))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", structuresystemshapeIdent, __gong__toRawStringLiteral(structuresystemshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontWeight = %s", structuresystemshapeIdent, __gong__toRawStringLiteral(structuresystemshape.FontWeight)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", structuresystemshapeIdent, __gong__toRawStringLiteral(structuresystemshape.FontColor)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsLayoutDirectionDifferent = %t", structuresystemshapeIdent, structuresystemshape.IsLayoutDirectionDifferent))
			if structuresystemshape.System != nil {
				if stage.StructureStage != nil {
					if extRef, isExt := stage.StructureStage.GetExternalExport(structuresystemshape.System); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.StructureStage.GongGetExportIdentifier(structuresystemshape.System)
					pointers.WriteString(fmt.Sprintf("\n\t%s.System = %s", structuresystemshapeIdent, targetIdent))
				}
			}
		}
	}
	validLocalStructs := map[string]bool{"DataCorrespondence": true, "DataCorrespondenceShape": true, "DiagramArchi": true, "Library": true, "ProcessDataShape": true, "ProcessParticipantShape": true, "ProcessResourceShape": true, "ResourceAllocation": true, "ResourceAllocationShape": true, "StructureDataShape": true, "StructurePartShape": true, "StructureSystemShape": true}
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
			exportedVars.WriteString(fmt.Sprintf("\n// Deprecated: unstaged\nvar %s *archi.%s = nil", ke.ExportIdent, ke.StructName))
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

	archi "github.com/fullstack-lang/gong/dsm/archi/go/models"
	structure "github.com/fullstack-lang/gong/dsm/structure/go/models"
	process "github.com/fullstack-lang/gong/dsm/process/go/models"%s%s
)

var (
	_ time.Time
	_ = slices.Index[[]int, int]

	_ *archi.Stage
	_ *structure.Stage
	_ *process.Stage
)%s%s

// StageArchi stages objects into stage
func StageArchi(stage *archi.Stage) {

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
func (datacorrespondence *DataCorrespondence) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := datacorrespondence.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", datacorrespondence.Name)
	case "MappingKind":
		res = __gong__marshallEnumString(ident, "MappingKind", datacorrespondence.MappingKind.ToCodeString())
	case "TransformationRule":
		res = __gong__marshallString(ident, "TransformationRule", datacorrespondence.TransformationRule)
	case "ComputedPrefix":
		res = __gong__marshallString(ident, "ComputedPrefix", datacorrespondence.ComputedPrefix)
	case "IsExpanded":
		res = __gong__marshallBool(ident, "IsExpanded", datacorrespondence.IsExpanded)

	default:
		log.Panicf("Unknown field %s for Gongstruct DataCorrespondence", fieldName)
	}
	return
}

func (datacorrespondenceshape *DataCorrespondenceShape) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := datacorrespondenceshape.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", datacorrespondenceshape.Name)
	case "X":
		res = __gong__marshallFloat(ident, "X", datacorrespondenceshape.X)
	case "Y":
		res = __gong__marshallFloat(ident, "Y", datacorrespondenceshape.Y)
	case "Width":
		res = __gong__marshallFloat(ident, "Width", datacorrespondenceshape.Width)
	case "Height":
		res = __gong__marshallFloat(ident, "Height", datacorrespondenceshape.Height)
	case "IsHidden":
		res = __gong__marshallBool(ident, "IsHidden", datacorrespondenceshape.IsHidden)
	case "IsPresentationOverridden":
		res = __gong__marshallBool(ident, "IsPresentationOverridden", datacorrespondenceshape.IsPresentationOverridden)
	case "Color":
		res = __gong__marshallString(ident, "Color", datacorrespondenceshape.Color)
	case "FillOpacity":
		res = __gong__marshallFloat(ident, "FillOpacity", datacorrespondenceshape.FillOpacity)
	case "Stroke":
		res = __gong__marshallString(ident, "Stroke", datacorrespondenceshape.Stroke)
	case "StrokeWidth":
		res = __gong__marshallFloat(ident, "StrokeWidth", datacorrespondenceshape.StrokeWidth)
	case "StrokeOpacity":
		res = __gong__marshallFloat(ident, "StrokeOpacity", datacorrespondenceshape.StrokeOpacity)
	case "StrokeDashArray":
		res = __gong__marshallString(ident, "StrokeDashArray", datacorrespondenceshape.StrokeDashArray)
	case "RX":
		res = __gong__marshallFloat(ident, "RX", datacorrespondenceshape.RX)
	case "FontSize":
		res = __gong__marshallString(ident, "FontSize", datacorrespondenceshape.FontSize)
	case "FontWeight":
		res = __gong__marshallString(ident, "FontWeight", datacorrespondenceshape.FontWeight)
	case "FontColor":
		res = __gong__marshallString(ident, "FontColor", datacorrespondenceshape.FontColor)
	case "IsLayoutDirectionDifferent":
		res = __gong__marshallBool(ident, "IsLayoutDirectionDifferent", datacorrespondenceshape.IsLayoutDirectionDifferent)

	case "DataCorrespondence":
		if datacorrespondenceshape.DataCorrespondence != nil {
			res = __gong__marshallPointer(ident, "DataCorrespondence", datacorrespondenceshape.DataCorrespondence.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "DataCorrespondence", "nil")
		}
	default:
		log.Panicf("Unknown field %s for Gongstruct DataCorrespondenceShape", fieldName)
	}
	return
}

func (diagramarchi *DiagramArchi) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := diagramarchi.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", diagramarchi.Name)
	case "Description":
		res = __gong__marshallString(ident, "Description", diagramarchi.Description)
	case "ComputedPrefix":
		res = __gong__marshallString(ident, "ComputedPrefix", diagramarchi.ComputedPrefix)
	case "IsExpanded":
		res = __gong__marshallBool(ident, "IsExpanded", diagramarchi.IsExpanded)
	case "IsChecked":
		res = __gong__marshallBool(ident, "IsChecked", diagramarchi.IsChecked)
	case "IsEditable_":
		res = __gong__marshallBool(ident, "IsEditable_", diagramarchi.IsEditable_)
	case "IsShowPrefix":
		res = __gong__marshallBool(ident, "IsShowPrefix", diagramarchi.IsShowPrefix)
	case "IsInAutoLayoutMode":
		res = __gong__marshallBool(ident, "IsInAutoLayoutMode", diagramarchi.IsInAutoLayoutMode)
	case "Width":
		res = __gong__marshallFloat(ident, "Width", diagramarchi.Width)
	case "Height":
		res = __gong__marshallFloat(ident, "Height", diagramarchi.Height)
	case "DefaultBoxWidth":
		res = __gong__marshallFloat(ident, "DefaultBoxWidth", diagramarchi.DefaultBoxWidth)
	case "DefaultBoxHeigth":
		res = __gong__marshallFloat(ident, "DefaultBoxHeigth", diagramarchi.DefaultBoxHeigth)
	case "IsProcessElementsNodeExpanded":
		res = __gong__marshallBool(ident, "IsProcessElementsNodeExpanded", diagramarchi.IsProcessElementsNodeExpanded)
	case "IsResourceAllocationsNodeExpanded":
		res = __gong__marshallBool(ident, "IsResourceAllocationsNodeExpanded", diagramarchi.IsResourceAllocationsNodeExpanded)
	case "IsDataCorrespondencesNodeExpanded":
		res = __gong__marshallBool(ident, "IsDataCorrespondencesNodeExpanded", diagramarchi.IsDataCorrespondencesNodeExpanded)
	case "IsStructureElementsNodeExpanded":
		res = __gong__marshallBool(ident, "IsStructureElementsNodeExpanded", diagramarchi.IsStructureElementsNodeExpanded)

	case "ResourceAllocations":
		var sb strings.Builder
		for _, _resourceallocation := range diagramarchi.ResourceAllocations {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "ResourceAllocations", _resourceallocation.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "ResourceAllocation_Shapes":
		var sb strings.Builder
		for _, _resourceallocationshape := range diagramarchi.ResourceAllocation_Shapes {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "ResourceAllocation_Shapes", _resourceallocationshape.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "DataCorrespondences":
		var sb strings.Builder
		for _, _datacorrespondence := range diagramarchi.DataCorrespondences {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "DataCorrespondences", _datacorrespondence.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "DataCorrespondence_Shapes":
		var sb strings.Builder
		for _, _datacorrespondenceshape := range diagramarchi.DataCorrespondence_Shapes {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "DataCorrespondence_Shapes", _datacorrespondenceshape.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "ProcessParticipant_Shapes":
		var sb strings.Builder
		for _, _processparticipantshape := range diagramarchi.ProcessParticipant_Shapes {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "ProcessParticipant_Shapes", _processparticipantshape.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "ProcessResource_Shapes":
		var sb strings.Builder
		for _, _processresourceshape := range diagramarchi.ProcessResource_Shapes {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "ProcessResource_Shapes", _processresourceshape.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "ProcessData_Shapes":
		var sb strings.Builder
		for _, _processdatashape := range diagramarchi.ProcessData_Shapes {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "ProcessData_Shapes", _processdatashape.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "StructureSystem_Shapes":
		var sb strings.Builder
		for _, _structuresystemshape := range diagramarchi.StructureSystem_Shapes {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "StructureSystem_Shapes", _structuresystemshape.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "StructurePart_Shapes":
		var sb strings.Builder
		for _, _structurepartshape := range diagramarchi.StructurePart_Shapes {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "StructurePart_Shapes", _structurepartshape.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "StructureData_Shapes":
		var sb strings.Builder
		for _, _structuredatashape := range diagramarchi.StructureData_Shapes {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "StructureData_Shapes", _structuredatashape.GongGetIdentifier(stage)))
		}
		res = sb.String()
	default:
		log.Panicf("Unknown field %s for Gongstruct DiagramArchi", fieldName)
	}
	return
}

func (library *Library) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := library.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", library.Name)
	case "Description":
		res = __gong__marshallString(ident, "Description", library.Description)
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
	case "IsResourceAllocationsNodeExpanded":
		res = __gong__marshallBool(ident, "IsResourceAllocationsNodeExpanded", library.IsResourceAllocationsNodeExpanded)
	case "IsDataCorrespondencesNodeExpanded":
		res = __gong__marshallBool(ident, "IsDataCorrespondencesNodeExpanded", library.IsDataCorrespondencesNodeExpanded)
	case "IsDiagramsNodeExpanded":
		res = __gong__marshallBool(ident, "IsDiagramsNodeExpanded", library.IsDiagramsNodeExpanded)
	case "IsStructureToProcessNodeExpanded":
		res = __gong__marshallBool(ident, "IsStructureToProcessNodeExpanded", library.IsStructureToProcessNodeExpanded)
	case "IsProcessToStructureNodeExpanded":
		res = __gong__marshallBool(ident, "IsProcessToStructureNodeExpanded", library.IsProcessToStructureNodeExpanded)

	case "SubLibraries":
		var sb strings.Builder
		for _, _library := range library.SubLibraries {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "SubLibraries", _library.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "ResourceAllocations":
		var sb strings.Builder
		for _, _resourceallocation := range library.ResourceAllocations {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "ResourceAllocations", _resourceallocation.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "DataCorrespondences":
		var sb strings.Builder
		for _, _datacorrespondence := range library.DataCorrespondences {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "DataCorrespondences", _datacorrespondence.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "Diagrams":
		var sb strings.Builder
		for _, _diagramarchi := range library.Diagrams {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Diagrams", _diagramarchi.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "SubLibrariesWhoseNodeIsExpanded":
		var sb strings.Builder
		for _, _library := range library.SubLibrariesWhoseNodeIsExpanded {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "SubLibrariesWhoseNodeIsExpanded", _library.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "ResourceAllocationsWhoseNodeIsExpanded":
		var sb strings.Builder
		for _, _resourceallocation := range library.ResourceAllocationsWhoseNodeIsExpanded {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "ResourceAllocationsWhoseNodeIsExpanded", _resourceallocation.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "DataCorrespondencesWhoseNodeIsExpanded":
		var sb strings.Builder
		for _, _datacorrespondence := range library.DataCorrespondencesWhoseNodeIsExpanded {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "DataCorrespondencesWhoseNodeIsExpanded", _datacorrespondence.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "DiagramsWhoseNodeIsExpanded":
		var sb strings.Builder
		for _, _diagramarchi := range library.DiagramsWhoseNodeIsExpanded {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "DiagramsWhoseNodeIsExpanded", _diagramarchi.GongGetIdentifier(stage)))
		}
		res = sb.String()
	default:
		log.Panicf("Unknown field %s for Gongstruct Library", fieldName)
	}
	return
}

func (processdatashape *ProcessDataShape) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := processdatashape.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", processdatashape.Name)
	case "X":
		res = __gong__marshallFloat(ident, "X", processdatashape.X)
	case "Y":
		res = __gong__marshallFloat(ident, "Y", processdatashape.Y)
	case "Width":
		res = __gong__marshallFloat(ident, "Width", processdatashape.Width)
	case "Height":
		res = __gong__marshallFloat(ident, "Height", processdatashape.Height)
	case "IsHidden":
		res = __gong__marshallBool(ident, "IsHidden", processdatashape.IsHidden)
	case "IsPresentationOverridden":
		res = __gong__marshallBool(ident, "IsPresentationOverridden", processdatashape.IsPresentationOverridden)
	case "Color":
		res = __gong__marshallString(ident, "Color", processdatashape.Color)
	case "FillOpacity":
		res = __gong__marshallFloat(ident, "FillOpacity", processdatashape.FillOpacity)
	case "Stroke":
		res = __gong__marshallString(ident, "Stroke", processdatashape.Stroke)
	case "StrokeWidth":
		res = __gong__marshallFloat(ident, "StrokeWidth", processdatashape.StrokeWidth)
	case "StrokeOpacity":
		res = __gong__marshallFloat(ident, "StrokeOpacity", processdatashape.StrokeOpacity)
	case "StrokeDashArray":
		res = __gong__marshallString(ident, "StrokeDashArray", processdatashape.StrokeDashArray)
	case "RX":
		res = __gong__marshallFloat(ident, "RX", processdatashape.RX)
	case "FontSize":
		res = __gong__marshallString(ident, "FontSize", processdatashape.FontSize)
	case "FontWeight":
		res = __gong__marshallString(ident, "FontWeight", processdatashape.FontWeight)
	case "FontColor":
		res = __gong__marshallString(ident, "FontColor", processdatashape.FontColor)
	case "IsLayoutDirectionDifferent":
		res = __gong__marshallBool(ident, "IsLayoutDirectionDifferent", processdatashape.IsLayoutDirectionDifferent)

	default:
		log.Panicf("Unknown field %s for Gongstruct ProcessDataShape", fieldName)
	}
	return
}

func (processparticipantshape *ProcessParticipantShape) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := processparticipantshape.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", processparticipantshape.Name)
	case "X":
		res = __gong__marshallFloat(ident, "X", processparticipantshape.X)
	case "Y":
		res = __gong__marshallFloat(ident, "Y", processparticipantshape.Y)
	case "Width":
		res = __gong__marshallFloat(ident, "Width", processparticipantshape.Width)
	case "Height":
		res = __gong__marshallFloat(ident, "Height", processparticipantshape.Height)
	case "IsHidden":
		res = __gong__marshallBool(ident, "IsHidden", processparticipantshape.IsHidden)
	case "IsPresentationOverridden":
		res = __gong__marshallBool(ident, "IsPresentationOverridden", processparticipantshape.IsPresentationOverridden)
	case "Color":
		res = __gong__marshallString(ident, "Color", processparticipantshape.Color)
	case "FillOpacity":
		res = __gong__marshallFloat(ident, "FillOpacity", processparticipantshape.FillOpacity)
	case "Stroke":
		res = __gong__marshallString(ident, "Stroke", processparticipantshape.Stroke)
	case "StrokeWidth":
		res = __gong__marshallFloat(ident, "StrokeWidth", processparticipantshape.StrokeWidth)
	case "StrokeOpacity":
		res = __gong__marshallFloat(ident, "StrokeOpacity", processparticipantshape.StrokeOpacity)
	case "StrokeDashArray":
		res = __gong__marshallString(ident, "StrokeDashArray", processparticipantshape.StrokeDashArray)
	case "RX":
		res = __gong__marshallFloat(ident, "RX", processparticipantshape.RX)
	case "FontSize":
		res = __gong__marshallString(ident, "FontSize", processparticipantshape.FontSize)
	case "FontWeight":
		res = __gong__marshallString(ident, "FontWeight", processparticipantshape.FontWeight)
	case "FontColor":
		res = __gong__marshallString(ident, "FontColor", processparticipantshape.FontColor)
	case "IsLayoutDirectionDifferent":
		res = __gong__marshallBool(ident, "IsLayoutDirectionDifferent", processparticipantshape.IsLayoutDirectionDifferent)

	default:
		log.Panicf("Unknown field %s for Gongstruct ProcessParticipantShape", fieldName)
	}
	return
}

func (processresourceshape *ProcessResourceShape) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := processresourceshape.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", processresourceshape.Name)
	case "X":
		res = __gong__marshallFloat(ident, "X", processresourceshape.X)
	case "Y":
		res = __gong__marshallFloat(ident, "Y", processresourceshape.Y)
	case "Width":
		res = __gong__marshallFloat(ident, "Width", processresourceshape.Width)
	case "Height":
		res = __gong__marshallFloat(ident, "Height", processresourceshape.Height)
	case "IsHidden":
		res = __gong__marshallBool(ident, "IsHidden", processresourceshape.IsHidden)
	case "IsPresentationOverridden":
		res = __gong__marshallBool(ident, "IsPresentationOverridden", processresourceshape.IsPresentationOverridden)
	case "Color":
		res = __gong__marshallString(ident, "Color", processresourceshape.Color)
	case "FillOpacity":
		res = __gong__marshallFloat(ident, "FillOpacity", processresourceshape.FillOpacity)
	case "Stroke":
		res = __gong__marshallString(ident, "Stroke", processresourceshape.Stroke)
	case "StrokeWidth":
		res = __gong__marshallFloat(ident, "StrokeWidth", processresourceshape.StrokeWidth)
	case "StrokeOpacity":
		res = __gong__marshallFloat(ident, "StrokeOpacity", processresourceshape.StrokeOpacity)
	case "StrokeDashArray":
		res = __gong__marshallString(ident, "StrokeDashArray", processresourceshape.StrokeDashArray)
	case "RX":
		res = __gong__marshallFloat(ident, "RX", processresourceshape.RX)
	case "FontSize":
		res = __gong__marshallString(ident, "FontSize", processresourceshape.FontSize)
	case "FontWeight":
		res = __gong__marshallString(ident, "FontWeight", processresourceshape.FontWeight)
	case "FontColor":
		res = __gong__marshallString(ident, "FontColor", processresourceshape.FontColor)
	case "IsLayoutDirectionDifferent":
		res = __gong__marshallBool(ident, "IsLayoutDirectionDifferent", processresourceshape.IsLayoutDirectionDifferent)

	default:
		log.Panicf("Unknown field %s for Gongstruct ProcessResourceShape", fieldName)
	}
	return
}

func (resourceallocation *ResourceAllocation) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := resourceallocation.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", resourceallocation.Name)
	case "Role":
		res = __gong__marshallEnumString(ident, "Role", resourceallocation.Role.ToCodeString())
	case "Rationale":
		res = __gong__marshallString(ident, "Rationale", resourceallocation.Rationale)
	case "ComputedPrefix":
		res = __gong__marshallString(ident, "ComputedPrefix", resourceallocation.ComputedPrefix)
	case "IsExpanded":
		res = __gong__marshallBool(ident, "IsExpanded", resourceallocation.IsExpanded)

	default:
		log.Panicf("Unknown field %s for Gongstruct ResourceAllocation", fieldName)
	}
	return
}

func (resourceallocationshape *ResourceAllocationShape) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := resourceallocationshape.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", resourceallocationshape.Name)
	case "X":
		res = __gong__marshallFloat(ident, "X", resourceallocationshape.X)
	case "Y":
		res = __gong__marshallFloat(ident, "Y", resourceallocationshape.Y)
	case "Width":
		res = __gong__marshallFloat(ident, "Width", resourceallocationshape.Width)
	case "Height":
		res = __gong__marshallFloat(ident, "Height", resourceallocationshape.Height)
	case "IsHidden":
		res = __gong__marshallBool(ident, "IsHidden", resourceallocationshape.IsHidden)
	case "IsPresentationOverridden":
		res = __gong__marshallBool(ident, "IsPresentationOverridden", resourceallocationshape.IsPresentationOverridden)
	case "Color":
		res = __gong__marshallString(ident, "Color", resourceallocationshape.Color)
	case "FillOpacity":
		res = __gong__marshallFloat(ident, "FillOpacity", resourceallocationshape.FillOpacity)
	case "Stroke":
		res = __gong__marshallString(ident, "Stroke", resourceallocationshape.Stroke)
	case "StrokeWidth":
		res = __gong__marshallFloat(ident, "StrokeWidth", resourceallocationshape.StrokeWidth)
	case "StrokeOpacity":
		res = __gong__marshallFloat(ident, "StrokeOpacity", resourceallocationshape.StrokeOpacity)
	case "StrokeDashArray":
		res = __gong__marshallString(ident, "StrokeDashArray", resourceallocationshape.StrokeDashArray)
	case "RX":
		res = __gong__marshallFloat(ident, "RX", resourceallocationshape.RX)
	case "FontSize":
		res = __gong__marshallString(ident, "FontSize", resourceallocationshape.FontSize)
	case "FontWeight":
		res = __gong__marshallString(ident, "FontWeight", resourceallocationshape.FontWeight)
	case "FontColor":
		res = __gong__marshallString(ident, "FontColor", resourceallocationshape.FontColor)
	case "IsLayoutDirectionDifferent":
		res = __gong__marshallBool(ident, "IsLayoutDirectionDifferent", resourceallocationshape.IsLayoutDirectionDifferent)

	case "ResourceAllocation":
		if resourceallocationshape.ResourceAllocation != nil {
			res = __gong__marshallPointer(ident, "ResourceAllocation", resourceallocationshape.ResourceAllocation.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "ResourceAllocation", "nil")
		}
	default:
		log.Panicf("Unknown field %s for Gongstruct ResourceAllocationShape", fieldName)
	}
	return
}

func (structuredatashape *StructureDataShape) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := structuredatashape.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", structuredatashape.Name)
	case "X":
		res = __gong__marshallFloat(ident, "X", structuredatashape.X)
	case "Y":
		res = __gong__marshallFloat(ident, "Y", structuredatashape.Y)
	case "Width":
		res = __gong__marshallFloat(ident, "Width", structuredatashape.Width)
	case "Height":
		res = __gong__marshallFloat(ident, "Height", structuredatashape.Height)
	case "IsHidden":
		res = __gong__marshallBool(ident, "IsHidden", structuredatashape.IsHidden)
	case "IsPresentationOverridden":
		res = __gong__marshallBool(ident, "IsPresentationOverridden", structuredatashape.IsPresentationOverridden)
	case "Color":
		res = __gong__marshallString(ident, "Color", structuredatashape.Color)
	case "FillOpacity":
		res = __gong__marshallFloat(ident, "FillOpacity", structuredatashape.FillOpacity)
	case "Stroke":
		res = __gong__marshallString(ident, "Stroke", structuredatashape.Stroke)
	case "StrokeWidth":
		res = __gong__marshallFloat(ident, "StrokeWidth", structuredatashape.StrokeWidth)
	case "StrokeOpacity":
		res = __gong__marshallFloat(ident, "StrokeOpacity", structuredatashape.StrokeOpacity)
	case "StrokeDashArray":
		res = __gong__marshallString(ident, "StrokeDashArray", structuredatashape.StrokeDashArray)
	case "RX":
		res = __gong__marshallFloat(ident, "RX", structuredatashape.RX)
	case "FontSize":
		res = __gong__marshallString(ident, "FontSize", structuredatashape.FontSize)
	case "FontWeight":
		res = __gong__marshallString(ident, "FontWeight", structuredatashape.FontWeight)
	case "FontColor":
		res = __gong__marshallString(ident, "FontColor", structuredatashape.FontColor)
	case "IsLayoutDirectionDifferent":
		res = __gong__marshallBool(ident, "IsLayoutDirectionDifferent", structuredatashape.IsLayoutDirectionDifferent)

	default:
		log.Panicf("Unknown field %s for Gongstruct StructureDataShape", fieldName)
	}
	return
}

func (structurepartshape *StructurePartShape) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := structurepartshape.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", structurepartshape.Name)
	case "X":
		res = __gong__marshallFloat(ident, "X", structurepartshape.X)
	case "Y":
		res = __gong__marshallFloat(ident, "Y", structurepartshape.Y)
	case "Width":
		res = __gong__marshallFloat(ident, "Width", structurepartshape.Width)
	case "Height":
		res = __gong__marshallFloat(ident, "Height", structurepartshape.Height)
	case "IsHidden":
		res = __gong__marshallBool(ident, "IsHidden", structurepartshape.IsHidden)
	case "IsPresentationOverridden":
		res = __gong__marshallBool(ident, "IsPresentationOverridden", structurepartshape.IsPresentationOverridden)
	case "Color":
		res = __gong__marshallString(ident, "Color", structurepartshape.Color)
	case "FillOpacity":
		res = __gong__marshallFloat(ident, "FillOpacity", structurepartshape.FillOpacity)
	case "Stroke":
		res = __gong__marshallString(ident, "Stroke", structurepartshape.Stroke)
	case "StrokeWidth":
		res = __gong__marshallFloat(ident, "StrokeWidth", structurepartshape.StrokeWidth)
	case "StrokeOpacity":
		res = __gong__marshallFloat(ident, "StrokeOpacity", structurepartshape.StrokeOpacity)
	case "StrokeDashArray":
		res = __gong__marshallString(ident, "StrokeDashArray", structurepartshape.StrokeDashArray)
	case "RX":
		res = __gong__marshallFloat(ident, "RX", structurepartshape.RX)
	case "FontSize":
		res = __gong__marshallString(ident, "FontSize", structurepartshape.FontSize)
	case "FontWeight":
		res = __gong__marshallString(ident, "FontWeight", structurepartshape.FontWeight)
	case "FontColor":
		res = __gong__marshallString(ident, "FontColor", structurepartshape.FontColor)
	case "IsLayoutDirectionDifferent":
		res = __gong__marshallBool(ident, "IsLayoutDirectionDifferent", structurepartshape.IsLayoutDirectionDifferent)

	default:
		log.Panicf("Unknown field %s for Gongstruct StructurePartShape", fieldName)
	}
	return
}

func (structuresystemshape *StructureSystemShape) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := structuresystemshape.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", structuresystemshape.Name)
	case "X":
		res = __gong__marshallFloat(ident, "X", structuresystemshape.X)
	case "Y":
		res = __gong__marshallFloat(ident, "Y", structuresystemshape.Y)
	case "Width":
		res = __gong__marshallFloat(ident, "Width", structuresystemshape.Width)
	case "Height":
		res = __gong__marshallFloat(ident, "Height", structuresystemshape.Height)
	case "IsHidden":
		res = __gong__marshallBool(ident, "IsHidden", structuresystemshape.IsHidden)
	case "IsPresentationOverridden":
		res = __gong__marshallBool(ident, "IsPresentationOverridden", structuresystemshape.IsPresentationOverridden)
	case "Color":
		res = __gong__marshallString(ident, "Color", structuresystemshape.Color)
	case "FillOpacity":
		res = __gong__marshallFloat(ident, "FillOpacity", structuresystemshape.FillOpacity)
	case "Stroke":
		res = __gong__marshallString(ident, "Stroke", structuresystemshape.Stroke)
	case "StrokeWidth":
		res = __gong__marshallFloat(ident, "StrokeWidth", structuresystemshape.StrokeWidth)
	case "StrokeOpacity":
		res = __gong__marshallFloat(ident, "StrokeOpacity", structuresystemshape.StrokeOpacity)
	case "StrokeDashArray":
		res = __gong__marshallString(ident, "StrokeDashArray", structuresystemshape.StrokeDashArray)
	case "RX":
		res = __gong__marshallFloat(ident, "RX", structuresystemshape.RX)
	case "FontSize":
		res = __gong__marshallString(ident, "FontSize", structuresystemshape.FontSize)
	case "FontWeight":
		res = __gong__marshallString(ident, "FontWeight", structuresystemshape.FontWeight)
	case "FontColor":
		res = __gong__marshallString(ident, "FontColor", structuresystemshape.FontColor)
	case "IsLayoutDirectionDifferent":
		res = __gong__marshallBool(ident, "IsLayoutDirectionDifferent", structuresystemshape.IsLayoutDirectionDifferent)

	default:
		log.Panicf("Unknown field %s for Gongstruct StructureSystemShape", fieldName)
	}
	return
}

// insertion point for marshall all fields methods
func (datacorrespondence *DataCorrespondence) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(datacorrespondence.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(datacorrespondence.GongMarshallField(stage, "MappingKind"))
		initializerStatements.WriteString(datacorrespondence.GongMarshallField(stage, "TransformationRule"))
		initializerStatements.WriteString(datacorrespondence.GongMarshallField(stage, "ComputedPrefix"))
		initializerStatements.WriteString(datacorrespondence.GongMarshallField(stage, "IsExpanded"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (datacorrespondenceshape *DataCorrespondenceShape) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(datacorrespondenceshape.GongMarshallField(stage, "Name"))
		pointersInitializesStatements.WriteString(datacorrespondenceshape.GongMarshallField(stage, "DataCorrespondence"))
		initializerStatements.WriteString(datacorrespondenceshape.GongMarshallField(stage, "X"))
		initializerStatements.WriteString(datacorrespondenceshape.GongMarshallField(stage, "Y"))
		initializerStatements.WriteString(datacorrespondenceshape.GongMarshallField(stage, "Width"))
		initializerStatements.WriteString(datacorrespondenceshape.GongMarshallField(stage, "Height"))
		initializerStatements.WriteString(datacorrespondenceshape.GongMarshallField(stage, "IsHidden"))
		initializerStatements.WriteString(datacorrespondenceshape.GongMarshallField(stage, "IsPresentationOverridden"))
		initializerStatements.WriteString(datacorrespondenceshape.GongMarshallField(stage, "Color"))
		initializerStatements.WriteString(datacorrespondenceshape.GongMarshallField(stage, "FillOpacity"))
		initializerStatements.WriteString(datacorrespondenceshape.GongMarshallField(stage, "Stroke"))
		initializerStatements.WriteString(datacorrespondenceshape.GongMarshallField(stage, "StrokeWidth"))
		initializerStatements.WriteString(datacorrespondenceshape.GongMarshallField(stage, "StrokeOpacity"))
		initializerStatements.WriteString(datacorrespondenceshape.GongMarshallField(stage, "StrokeDashArray"))
		initializerStatements.WriteString(datacorrespondenceshape.GongMarshallField(stage, "RX"))
		initializerStatements.WriteString(datacorrespondenceshape.GongMarshallField(stage, "FontSize"))
		initializerStatements.WriteString(datacorrespondenceshape.GongMarshallField(stage, "FontWeight"))
		initializerStatements.WriteString(datacorrespondenceshape.GongMarshallField(stage, "FontColor"))
		initializerStatements.WriteString(datacorrespondenceshape.GongMarshallField(stage, "IsLayoutDirectionDifferent"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (diagramarchi *DiagramArchi) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(diagramarchi.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(diagramarchi.GongMarshallField(stage, "Description"))
		initializerStatements.WriteString(diagramarchi.GongMarshallField(stage, "ComputedPrefix"))
		initializerStatements.WriteString(diagramarchi.GongMarshallField(stage, "IsExpanded"))
		initializerStatements.WriteString(diagramarchi.GongMarshallField(stage, "IsChecked"))
		initializerStatements.WriteString(diagramarchi.GongMarshallField(stage, "IsEditable_"))
		initializerStatements.WriteString(diagramarchi.GongMarshallField(stage, "IsShowPrefix"))
		initializerStatements.WriteString(diagramarchi.GongMarshallField(stage, "IsInAutoLayoutMode"))
		initializerStatements.WriteString(diagramarchi.GongMarshallField(stage, "Width"))
		initializerStatements.WriteString(diagramarchi.GongMarshallField(stage, "Height"))
		initializerStatements.WriteString(diagramarchi.GongMarshallField(stage, "DefaultBoxWidth"))
		initializerStatements.WriteString(diagramarchi.GongMarshallField(stage, "DefaultBoxHeigth"))
		pointersInitializesStatements.WriteString(diagramarchi.GongMarshallField(stage, "ResourceAllocations"))
		pointersInitializesStatements.WriteString(diagramarchi.GongMarshallField(stage, "ResourceAllocation_Shapes"))
		pointersInitializesStatements.WriteString(diagramarchi.GongMarshallField(stage, "DataCorrespondences"))
		pointersInitializesStatements.WriteString(diagramarchi.GongMarshallField(stage, "DataCorrespondence_Shapes"))
		pointersInitializesStatements.WriteString(diagramarchi.GongMarshallField(stage, "ProcessParticipant_Shapes"))
		pointersInitializesStatements.WriteString(diagramarchi.GongMarshallField(stage, "ProcessResource_Shapes"))
		pointersInitializesStatements.WriteString(diagramarchi.GongMarshallField(stage, "ProcessData_Shapes"))
		pointersInitializesStatements.WriteString(diagramarchi.GongMarshallField(stage, "StructureSystem_Shapes"))
		pointersInitializesStatements.WriteString(diagramarchi.GongMarshallField(stage, "StructurePart_Shapes"))
		pointersInitializesStatements.WriteString(diagramarchi.GongMarshallField(stage, "StructureData_Shapes"))
		initializerStatements.WriteString(diagramarchi.GongMarshallField(stage, "IsProcessElementsNodeExpanded"))
		initializerStatements.WriteString(diagramarchi.GongMarshallField(stage, "IsResourceAllocationsNodeExpanded"))
		initializerStatements.WriteString(diagramarchi.GongMarshallField(stage, "IsDataCorrespondencesNodeExpanded"))
		initializerStatements.WriteString(diagramarchi.GongMarshallField(stage, "IsStructureElementsNodeExpanded"))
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
		initializerStatements.WriteString(library.GongMarshallField(stage, "Description"))
		initializerStatements.WriteString(library.GongMarshallField(stage, "ComputedPrefix"))
		initializerStatements.WriteString(library.GongMarshallField(stage, "IsExpanded"))
		pointersInitializesStatements.WriteString(library.GongMarshallField(stage, "SubLibraries"))
		pointersInitializesStatements.WriteString(library.GongMarshallField(stage, "ResourceAllocations"))
		pointersInitializesStatements.WriteString(library.GongMarshallField(stage, "DataCorrespondences"))
		pointersInitializesStatements.WriteString(library.GongMarshallField(stage, "Diagrams"))
		initializerStatements.WriteString(library.GongMarshallField(stage, "IsRootLibrary"))
		initializerStatements.WriteString(library.GongMarshallField(stage, "NbPixPerCharacter"))
		initializerStatements.WriteString(library.GongMarshallField(stage, "LogoSVGFile"))
		initializerStatements.WriteString(library.GongMarshallField(stage, "IsSubLibrariesNodeExpanded"))
		pointersInitializesStatements.WriteString(library.GongMarshallField(stage, "SubLibrariesWhoseNodeIsExpanded"))
		initializerStatements.WriteString(library.GongMarshallField(stage, "IsResourceAllocationsNodeExpanded"))
		pointersInitializesStatements.WriteString(library.GongMarshallField(stage, "ResourceAllocationsWhoseNodeIsExpanded"))
		initializerStatements.WriteString(library.GongMarshallField(stage, "IsDataCorrespondencesNodeExpanded"))
		pointersInitializesStatements.WriteString(library.GongMarshallField(stage, "DataCorrespondencesWhoseNodeIsExpanded"))
		initializerStatements.WriteString(library.GongMarshallField(stage, "IsDiagramsNodeExpanded"))
		pointersInitializesStatements.WriteString(library.GongMarshallField(stage, "DiagramsWhoseNodeIsExpanded"))
		initializerStatements.WriteString(library.GongMarshallField(stage, "IsStructureToProcessNodeExpanded"))
		initializerStatements.WriteString(library.GongMarshallField(stage, "IsProcessToStructureNodeExpanded"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (processdatashape *ProcessDataShape) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(processdatashape.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(processdatashape.GongMarshallField(stage, "X"))
		initializerStatements.WriteString(processdatashape.GongMarshallField(stage, "Y"))
		initializerStatements.WriteString(processdatashape.GongMarshallField(stage, "Width"))
		initializerStatements.WriteString(processdatashape.GongMarshallField(stage, "Height"))
		initializerStatements.WriteString(processdatashape.GongMarshallField(stage, "IsHidden"))
		initializerStatements.WriteString(processdatashape.GongMarshallField(stage, "IsPresentationOverridden"))
		initializerStatements.WriteString(processdatashape.GongMarshallField(stage, "Color"))
		initializerStatements.WriteString(processdatashape.GongMarshallField(stage, "FillOpacity"))
		initializerStatements.WriteString(processdatashape.GongMarshallField(stage, "Stroke"))
		initializerStatements.WriteString(processdatashape.GongMarshallField(stage, "StrokeWidth"))
		initializerStatements.WriteString(processdatashape.GongMarshallField(stage, "StrokeOpacity"))
		initializerStatements.WriteString(processdatashape.GongMarshallField(stage, "StrokeDashArray"))
		initializerStatements.WriteString(processdatashape.GongMarshallField(stage, "RX"))
		initializerStatements.WriteString(processdatashape.GongMarshallField(stage, "FontSize"))
		initializerStatements.WriteString(processdatashape.GongMarshallField(stage, "FontWeight"))
		initializerStatements.WriteString(processdatashape.GongMarshallField(stage, "FontColor"))
		initializerStatements.WriteString(processdatashape.GongMarshallField(stage, "IsLayoutDirectionDifferent"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (processparticipantshape *ProcessParticipantShape) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(processparticipantshape.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(processparticipantshape.GongMarshallField(stage, "X"))
		initializerStatements.WriteString(processparticipantshape.GongMarshallField(stage, "Y"))
		initializerStatements.WriteString(processparticipantshape.GongMarshallField(stage, "Width"))
		initializerStatements.WriteString(processparticipantshape.GongMarshallField(stage, "Height"))
		initializerStatements.WriteString(processparticipantshape.GongMarshallField(stage, "IsHidden"))
		initializerStatements.WriteString(processparticipantshape.GongMarshallField(stage, "IsPresentationOverridden"))
		initializerStatements.WriteString(processparticipantshape.GongMarshallField(stage, "Color"))
		initializerStatements.WriteString(processparticipantshape.GongMarshallField(stage, "FillOpacity"))
		initializerStatements.WriteString(processparticipantshape.GongMarshallField(stage, "Stroke"))
		initializerStatements.WriteString(processparticipantshape.GongMarshallField(stage, "StrokeWidth"))
		initializerStatements.WriteString(processparticipantshape.GongMarshallField(stage, "StrokeOpacity"))
		initializerStatements.WriteString(processparticipantshape.GongMarshallField(stage, "StrokeDashArray"))
		initializerStatements.WriteString(processparticipantshape.GongMarshallField(stage, "RX"))
		initializerStatements.WriteString(processparticipantshape.GongMarshallField(stage, "FontSize"))
		initializerStatements.WriteString(processparticipantshape.GongMarshallField(stage, "FontWeight"))
		initializerStatements.WriteString(processparticipantshape.GongMarshallField(stage, "FontColor"))
		initializerStatements.WriteString(processparticipantshape.GongMarshallField(stage, "IsLayoutDirectionDifferent"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (processresourceshape *ProcessResourceShape) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(processresourceshape.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(processresourceshape.GongMarshallField(stage, "X"))
		initializerStatements.WriteString(processresourceshape.GongMarshallField(stage, "Y"))
		initializerStatements.WriteString(processresourceshape.GongMarshallField(stage, "Width"))
		initializerStatements.WriteString(processresourceshape.GongMarshallField(stage, "Height"))
		initializerStatements.WriteString(processresourceshape.GongMarshallField(stage, "IsHidden"))
		initializerStatements.WriteString(processresourceshape.GongMarshallField(stage, "IsPresentationOverridden"))
		initializerStatements.WriteString(processresourceshape.GongMarshallField(stage, "Color"))
		initializerStatements.WriteString(processresourceshape.GongMarshallField(stage, "FillOpacity"))
		initializerStatements.WriteString(processresourceshape.GongMarshallField(stage, "Stroke"))
		initializerStatements.WriteString(processresourceshape.GongMarshallField(stage, "StrokeWidth"))
		initializerStatements.WriteString(processresourceshape.GongMarshallField(stage, "StrokeOpacity"))
		initializerStatements.WriteString(processresourceshape.GongMarshallField(stage, "StrokeDashArray"))
		initializerStatements.WriteString(processresourceshape.GongMarshallField(stage, "RX"))
		initializerStatements.WriteString(processresourceshape.GongMarshallField(stage, "FontSize"))
		initializerStatements.WriteString(processresourceshape.GongMarshallField(stage, "FontWeight"))
		initializerStatements.WriteString(processresourceshape.GongMarshallField(stage, "FontColor"))
		initializerStatements.WriteString(processresourceshape.GongMarshallField(stage, "IsLayoutDirectionDifferent"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (resourceallocation *ResourceAllocation) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(resourceallocation.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(resourceallocation.GongMarshallField(stage, "Role"))
		initializerStatements.WriteString(resourceallocation.GongMarshallField(stage, "Rationale"))
		initializerStatements.WriteString(resourceallocation.GongMarshallField(stage, "ComputedPrefix"))
		initializerStatements.WriteString(resourceallocation.GongMarshallField(stage, "IsExpanded"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (resourceallocationshape *ResourceAllocationShape) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(resourceallocationshape.GongMarshallField(stage, "Name"))
		pointersInitializesStatements.WriteString(resourceallocationshape.GongMarshallField(stage, "ResourceAllocation"))
		initializerStatements.WriteString(resourceallocationshape.GongMarshallField(stage, "X"))
		initializerStatements.WriteString(resourceallocationshape.GongMarshallField(stage, "Y"))
		initializerStatements.WriteString(resourceallocationshape.GongMarshallField(stage, "Width"))
		initializerStatements.WriteString(resourceallocationshape.GongMarshallField(stage, "Height"))
		initializerStatements.WriteString(resourceallocationshape.GongMarshallField(stage, "IsHidden"))
		initializerStatements.WriteString(resourceallocationshape.GongMarshallField(stage, "IsPresentationOverridden"))
		initializerStatements.WriteString(resourceallocationshape.GongMarshallField(stage, "Color"))
		initializerStatements.WriteString(resourceallocationshape.GongMarshallField(stage, "FillOpacity"))
		initializerStatements.WriteString(resourceallocationshape.GongMarshallField(stage, "Stroke"))
		initializerStatements.WriteString(resourceallocationshape.GongMarshallField(stage, "StrokeWidth"))
		initializerStatements.WriteString(resourceallocationshape.GongMarshallField(stage, "StrokeOpacity"))
		initializerStatements.WriteString(resourceallocationshape.GongMarshallField(stage, "StrokeDashArray"))
		initializerStatements.WriteString(resourceallocationshape.GongMarshallField(stage, "RX"))
		initializerStatements.WriteString(resourceallocationshape.GongMarshallField(stage, "FontSize"))
		initializerStatements.WriteString(resourceallocationshape.GongMarshallField(stage, "FontWeight"))
		initializerStatements.WriteString(resourceallocationshape.GongMarshallField(stage, "FontColor"))
		initializerStatements.WriteString(resourceallocationshape.GongMarshallField(stage, "IsLayoutDirectionDifferent"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (structuredatashape *StructureDataShape) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(structuredatashape.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(structuredatashape.GongMarshallField(stage, "X"))
		initializerStatements.WriteString(structuredatashape.GongMarshallField(stage, "Y"))
		initializerStatements.WriteString(structuredatashape.GongMarshallField(stage, "Width"))
		initializerStatements.WriteString(structuredatashape.GongMarshallField(stage, "Height"))
		initializerStatements.WriteString(structuredatashape.GongMarshallField(stage, "IsHidden"))
		initializerStatements.WriteString(structuredatashape.GongMarshallField(stage, "IsPresentationOverridden"))
		initializerStatements.WriteString(structuredatashape.GongMarshallField(stage, "Color"))
		initializerStatements.WriteString(structuredatashape.GongMarshallField(stage, "FillOpacity"))
		initializerStatements.WriteString(structuredatashape.GongMarshallField(stage, "Stroke"))
		initializerStatements.WriteString(structuredatashape.GongMarshallField(stage, "StrokeWidth"))
		initializerStatements.WriteString(structuredatashape.GongMarshallField(stage, "StrokeOpacity"))
		initializerStatements.WriteString(structuredatashape.GongMarshallField(stage, "StrokeDashArray"))
		initializerStatements.WriteString(structuredatashape.GongMarshallField(stage, "RX"))
		initializerStatements.WriteString(structuredatashape.GongMarshallField(stage, "FontSize"))
		initializerStatements.WriteString(structuredatashape.GongMarshallField(stage, "FontWeight"))
		initializerStatements.WriteString(structuredatashape.GongMarshallField(stage, "FontColor"))
		initializerStatements.WriteString(structuredatashape.GongMarshallField(stage, "IsLayoutDirectionDifferent"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (structurepartshape *StructurePartShape) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(structurepartshape.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(structurepartshape.GongMarshallField(stage, "X"))
		initializerStatements.WriteString(structurepartshape.GongMarshallField(stage, "Y"))
		initializerStatements.WriteString(structurepartshape.GongMarshallField(stage, "Width"))
		initializerStatements.WriteString(structurepartshape.GongMarshallField(stage, "Height"))
		initializerStatements.WriteString(structurepartshape.GongMarshallField(stage, "IsHidden"))
		initializerStatements.WriteString(structurepartshape.GongMarshallField(stage, "IsPresentationOverridden"))
		initializerStatements.WriteString(structurepartshape.GongMarshallField(stage, "Color"))
		initializerStatements.WriteString(structurepartshape.GongMarshallField(stage, "FillOpacity"))
		initializerStatements.WriteString(structurepartshape.GongMarshallField(stage, "Stroke"))
		initializerStatements.WriteString(structurepartshape.GongMarshallField(stage, "StrokeWidth"))
		initializerStatements.WriteString(structurepartshape.GongMarshallField(stage, "StrokeOpacity"))
		initializerStatements.WriteString(structurepartshape.GongMarshallField(stage, "StrokeDashArray"))
		initializerStatements.WriteString(structurepartshape.GongMarshallField(stage, "RX"))
		initializerStatements.WriteString(structurepartshape.GongMarshallField(stage, "FontSize"))
		initializerStatements.WriteString(structurepartshape.GongMarshallField(stage, "FontWeight"))
		initializerStatements.WriteString(structurepartshape.GongMarshallField(stage, "FontColor"))
		initializerStatements.WriteString(structurepartshape.GongMarshallField(stage, "IsLayoutDirectionDifferent"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (structuresystemshape *StructureSystemShape) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(structuresystemshape.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(structuresystemshape.GongMarshallField(stage, "X"))
		initializerStatements.WriteString(structuresystemshape.GongMarshallField(stage, "Y"))
		initializerStatements.WriteString(structuresystemshape.GongMarshallField(stage, "Width"))
		initializerStatements.WriteString(structuresystemshape.GongMarshallField(stage, "Height"))
		initializerStatements.WriteString(structuresystemshape.GongMarshallField(stage, "IsHidden"))
		initializerStatements.WriteString(structuresystemshape.GongMarshallField(stage, "IsPresentationOverridden"))
		initializerStatements.WriteString(structuresystemshape.GongMarshallField(stage, "Color"))
		initializerStatements.WriteString(structuresystemshape.GongMarshallField(stage, "FillOpacity"))
		initializerStatements.WriteString(structuresystemshape.GongMarshallField(stage, "Stroke"))
		initializerStatements.WriteString(structuresystemshape.GongMarshallField(stage, "StrokeWidth"))
		initializerStatements.WriteString(structuresystemshape.GongMarshallField(stage, "StrokeOpacity"))
		initializerStatements.WriteString(structuresystemshape.GongMarshallField(stage, "StrokeDashArray"))
		initializerStatements.WriteString(structuresystemshape.GongMarshallField(stage, "RX"))
		initializerStatements.WriteString(structuresystemshape.GongMarshallField(stage, "FontSize"))
		initializerStatements.WriteString(structuresystemshape.GongMarshallField(stage, "FontWeight"))
		initializerStatements.WriteString(structuresystemshape.GongMarshallField(stage, "FontColor"))
		initializerStatements.WriteString(structuresystemshape.GongMarshallField(stage, "IsLayoutDirectionDifferent"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
