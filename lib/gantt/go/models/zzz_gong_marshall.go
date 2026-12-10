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
	modelsPackageName := "github.com/fullstack-lang/gong/lib/gantt/go/models"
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
		for _, arrow := range __gong__sortStageSetInstances(stage.Arrows, stage.Arrow_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			arrowIdent := arrow.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.Arrow{Name: %s}).Stage(stage)", arrowIdent, __gong__toRawStringLiteral(arrow.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", arrowIdent, __gong__toRawStringLiteral(arrow.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.OptionnalColor = %s", arrowIdent, __gong__toRawStringLiteral(arrow.OptionnalColor)))
			values.WriteString(fmt.Sprintf("\n\t%s.OptionnalStroke = %s", arrowIdent, __gong__toRawStringLiteral(arrow.OptionnalStroke)))
			if arrow.From != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := arrow.From.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.From = %s", arrowIdent, targetIdent))
			}
			if arrow.To != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := arrow.To.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.To = %s", arrowIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, bar := range __gong__sortStageSetInstances(stage.Bars, stage.Bar_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			barIdent := bar.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.Bar{Name: %s}).Stage(stage)", barIdent, __gong__toRawStringLiteral(bar.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", barIdent, __gong__toRawStringLiteral(bar.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Start, _ = time.Parse(\"2006-01-02 15:04:05.999999999 -0700 MST\", \"%s\")", barIdent, bar.Start.String()))
			values.WriteString(fmt.Sprintf("\n\t%s.End, _ = time.Parse(\"2006-01-02 15:04:05.999999999 -0700 MST\", \"%s\")", barIdent, bar.End.String()))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedDuration = time.Duration(%d)", barIdent, int64(bar.ComputedDuration)))
			values.WriteString(fmt.Sprintf("\n\t%s.OptionnalColor = %s", barIdent, __gong__toRawStringLiteral(bar.OptionnalColor)))
			values.WriteString(fmt.Sprintf("\n\t%s.OptionnalStroke = %s", barIdent, __gong__toRawStringLiteral(bar.OptionnalStroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.FillOpacity = %f", barIdent, bar.FillOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", barIdent, bar.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", barIdent, __gong__toRawStringLiteral(bar.StrokeDashArray)))
		}
	}
	if stage != nil {
		for _, gantt := range __gong__sortStageSetInstances(stage.Gantts, stage.Gantt_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			ganttIdent := gantt.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.Gantt{Name: %s}).Stage(stage)", ganttIdent, __gong__toRawStringLiteral(gantt.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", ganttIdent, __gong__toRawStringLiteral(gantt.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedStart, _ = time.Parse(\"2006-01-02 15:04:05.999999999 -0700 MST\", \"%s\")", ganttIdent, gantt.ComputedStart.String()))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedEnd, _ = time.Parse(\"2006-01-02 15:04:05.999999999 -0700 MST\", \"%s\")", ganttIdent, gantt.ComputedEnd.String()))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedDuration = time.Duration(%d)", ganttIdent, int64(gantt.ComputedDuration)))
			values.WriteString(fmt.Sprintf("\n\t%s.UseManualStartAndEndDates = %t", ganttIdent, gantt.UseManualStartAndEndDates))
			values.WriteString(fmt.Sprintf("\n\t%s.ManualStart, _ = time.Parse(\"2006-01-02 15:04:05.999999999 -0700 MST\", \"%s\")", ganttIdent, gantt.ManualStart.String()))
			values.WriteString(fmt.Sprintf("\n\t%s.ManualEnd, _ = time.Parse(\"2006-01-02 15:04:05.999999999 -0700 MST\", \"%s\")", ganttIdent, gantt.ManualEnd.String()))
			values.WriteString(fmt.Sprintf("\n\t%s.LaneHeight = %f", ganttIdent, gantt.LaneHeight))
			values.WriteString(fmt.Sprintf("\n\t%s.RatioBarToLaneHeight = %f", ganttIdent, gantt.RatioBarToLaneHeight))
			values.WriteString(fmt.Sprintf("\n\t%s.YTopMargin = %f", ganttIdent, gantt.YTopMargin))
			values.WriteString(fmt.Sprintf("\n\t%s.XLeftText = %f", ganttIdent, gantt.XLeftText))
			values.WriteString(fmt.Sprintf("\n\t%s.TextHeight = %f", ganttIdent, gantt.TextHeight))
			values.WriteString(fmt.Sprintf("\n\t%s.XLeftLanes = %f", ganttIdent, gantt.XLeftLanes))
			values.WriteString(fmt.Sprintf("\n\t%s.XRightMargin = %f", ganttIdent, gantt.XRightMargin))
			values.WriteString(fmt.Sprintf("\n\t%s.ArrowLengthToTheRightOfStartBar = %f", ganttIdent, gantt.ArrowLengthToTheRightOfStartBar))
			values.WriteString(fmt.Sprintf("\n\t%s.ArrowTipLenght = %f", ganttIdent, gantt.ArrowTipLenght))
			values.WriteString(fmt.Sprintf("\n\t%s.TimeLine_Color = %s", ganttIdent, __gong__toRawStringLiteral(gantt.TimeLine_Color)))
			values.WriteString(fmt.Sprintf("\n\t%s.TimeLine_FillOpacity = %f", ganttIdent, gantt.TimeLine_FillOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.TimeLine_Stroke = %s", ganttIdent, __gong__toRawStringLiteral(gantt.TimeLine_Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.TimeLine_StrokeWidth = %f", ganttIdent, gantt.TimeLine_StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.Group_Stroke = %s", ganttIdent, __gong__toRawStringLiteral(gantt.Group_Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.Group_StrokeWidth = %f", ganttIdent, gantt.Group_StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.Group_StrokeDashArray = %s", ganttIdent, __gong__toRawStringLiteral(gantt.Group_StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.DateYOffset = %f", ganttIdent, gantt.DateYOffset))
			values.WriteString(fmt.Sprintf("\n\t%s.AlignOnStartEndOnYearStart = %t", ganttIdent, gantt.AlignOnStartEndOnYearStart))
			for _, elem := range gantt.Lanes {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Lanes = append(%s.Lanes, %s)", ganttIdent, ganttIdent, targetIdent))
			}
			for _, elem := range gantt.Milestones {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Milestones = append(%s.Milestones, %s)", ganttIdent, ganttIdent, targetIdent))
			}
			for _, elem := range gantt.Groups {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Groups = append(%s.Groups, %s)", ganttIdent, ganttIdent, targetIdent))
			}
			for _, elem := range gantt.Arrows {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Arrows = append(%s.Arrows, %s)", ganttIdent, ganttIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, group := range __gong__sortStageSetInstances(stage.Groups, stage.Group_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			groupIdent := group.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.Group{Name: %s}).Stage(stage)", groupIdent, __gong__toRawStringLiteral(group.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", groupIdent, __gong__toRawStringLiteral(group.Name)))
			for _, elem := range group.GroupLanes {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.GroupLanes = append(%s.GroupLanes, %s)", groupIdent, groupIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, lane := range __gong__sortStageSetInstances(stage.Lanes, stage.Lane_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			laneIdent := lane.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.Lane{Name: %s}).Stage(stage)", laneIdent, __gong__toRawStringLiteral(lane.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", laneIdent, __gong__toRawStringLiteral(lane.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Order = %d", laneIdent, lane.Order))
			for _, elem := range lane.Bars {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Bars = append(%s.Bars, %s)", laneIdent, laneIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, laneuse := range __gong__sortStageSetInstances(stage.LaneUses, stage.LaneUse_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			laneuseIdent := laneuse.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.LaneUse{Name: %s}).Stage(stage)", laneuseIdent, __gong__toRawStringLiteral(laneuse.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", laneuseIdent, __gong__toRawStringLiteral(laneuse.Name)))
			if laneuse.Lane != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := laneuse.Lane.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Lane = %s", laneuseIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, milestone := range __gong__sortStageSetInstances(stage.Milestones, stage.Milestone_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			milestoneIdent := milestone.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.Milestone{Name: %s}).Stage(stage)", milestoneIdent, __gong__toRawStringLiteral(milestone.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", milestoneIdent, __gong__toRawStringLiteral(milestone.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Date, _ = time.Parse(\"2006-01-02 15:04:05.999999999 -0700 MST\", \"%s\")", milestoneIdent, milestone.Date.String()))
			values.WriteString(fmt.Sprintf("\n\t%s.DisplayVerticalBar = %t", milestoneIdent, milestone.DisplayVerticalBar))
			for _, elem := range milestone.LanesToDisplay {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.LanesToDisplay = append(%s.LanesToDisplay, %s)", milestoneIdent, milestoneIdent, targetIdent))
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
go run github.com/fullstack-lang/gong/lib/gantt/go/models/probe/cmd/probe@%s stage.go
*/
package %s

import (
	"slices"
	"time"

	"github.com/fullstack-lang/gong/lib/gantt/go/models"%s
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

	if modelsPackageName != "" && modelsPackageName != "github.com/fullstack-lang/gong/lib/gantt/go/models" {
		res = strings.ReplaceAll(res, "\"github.com/fullstack-lang/gong/lib/gantt/go/models\"", fmt.Sprintf("%q", modelsPackageName))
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
	ident := gong_runtime.FormatExportIdentifier("gantt", inst.GongGetGongstructName(), inst.GongGetOrder(stage))
	stage.SetInstanceExportIdent(inst, ident)
	return ident
}

// MarshallOwnDirectory marshals only this stage's own file (stage_gantt.go) into dirPath
// and returns external persistence data import paths -> sourceDirs referenced by this stage.
func (stage *Stage) MarshallOwnDirectory(dirPath string) (map[string]string, error) {
	if err := os.MkdirAll(dirPath, 0755); err != nil {
		return nil, err
	}
	stageFilePath := filepath.Join(dirPath, "stage_gantt.go")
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
	managedFiles["stage_gantt.go"] = true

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
	managedFiles["stage_gantt.go"] = true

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
	return "stage_gantt.go"
}

// MarshallDirectoryFiles marshals the stage (and coordinated sub-stages) in memory as directory files
// (stage_gantt.go, sub-stage files, and optionally go.mod), suitable for both native and WASM bridges.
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
	files["stage_gantt.go"] = []byte(code)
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
// suitable for directory-based module persistence (exposing StageGantt).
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
		for _, ev := range gong_runtime.ScanBytesExportedVars("stage_gantt.go", existingFileBytes) {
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
		for _, arrow := range __gong__sortStageSetInstances(stage.Arrows, stage.Arrow_stagedOrder) {
			if stage.IsExternalInstance(arrow) {
				continue
			}
			arrowIdent := strings.Replace(arrow.GongGetIdentifier(stage), "__models__", "__gantt__", 1)
			isInstExported := stage.IsForcedExportInstance(arrow)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(arrow)
				stage.RecordKnownExport(expIdent, "Arrow", arrow.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &gantt.Arrow{Name: %s}", expIdent, __gong__toRawStringLiteral(arrow.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", arrowIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&gantt.Arrow{Name: %s}).Stage(stage)", arrowIdent, __gong__toRawStringLiteral(arrow.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", arrowIdent, __gong__toRawStringLiteral(arrow.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.OptionnalColor = %s", arrowIdent, __gong__toRawStringLiteral(arrow.OptionnalColor)))
			values.WriteString(fmt.Sprintf("\n\t%s.OptionnalStroke = %s", arrowIdent, __gong__toRawStringLiteral(arrow.OptionnalStroke)))
			if arrow.From != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(arrow.From); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(arrow.From)
				} else {
					targetIdent = strings.Replace(arrow.From.GongGetIdentifier(stage), "__models__", "__gantt__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.From = %s", arrowIdent, targetIdent))
			}
			if arrow.To != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(arrow.To); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(arrow.To)
				} else {
					targetIdent = strings.Replace(arrow.To.GongGetIdentifier(stage), "__models__", "__gantt__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.To = %s", arrowIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, bar := range __gong__sortStageSetInstances(stage.Bars, stage.Bar_stagedOrder) {
			if stage.IsExternalInstance(bar) {
				continue
			}
			barIdent := strings.Replace(bar.GongGetIdentifier(stage), "__models__", "__gantt__", 1)
			isInstExported := stage.IsForcedExportInstance(bar)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(bar)
				stage.RecordKnownExport(expIdent, "Bar", bar.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &gantt.Bar{Name: %s}", expIdent, __gong__toRawStringLiteral(bar.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", barIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&gantt.Bar{Name: %s}).Stage(stage)", barIdent, __gong__toRawStringLiteral(bar.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", barIdent, __gong__toRawStringLiteral(bar.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Start, _ = time.Parse(\"2006-01-02 15:04:05.999999999 -0700 MST\", \"%s\")", barIdent, bar.Start.String()))
			values.WriteString(fmt.Sprintf("\n\t%s.End, _ = time.Parse(\"2006-01-02 15:04:05.999999999 -0700 MST\", \"%s\")", barIdent, bar.End.String()))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedDuration = time.Duration(%d)", barIdent, int64(bar.ComputedDuration)))
			values.WriteString(fmt.Sprintf("\n\t%s.OptionnalColor = %s", barIdent, __gong__toRawStringLiteral(bar.OptionnalColor)))
			values.WriteString(fmt.Sprintf("\n\t%s.OptionnalStroke = %s", barIdent, __gong__toRawStringLiteral(bar.OptionnalStroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.FillOpacity = %f", barIdent, bar.FillOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", barIdent, bar.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", barIdent, __gong__toRawStringLiteral(bar.StrokeDashArray)))
		}
	}
	if stage != nil {
		for _, gantt := range __gong__sortStageSetInstances(stage.Gantts, stage.Gantt_stagedOrder) {
			if stage.IsExternalInstance(gantt) {
				continue
			}
			ganttIdent := strings.Replace(gantt.GongGetIdentifier(stage), "__models__", "__gantt__", 1)
			isInstExported := stage.IsForcedExportInstance(gantt)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(gantt)
				stage.RecordKnownExport(expIdent, "Gantt", gantt.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &gantt.Gantt{Name: %s}", expIdent, __gong__toRawStringLiteral(gantt.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", ganttIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&gantt.Gantt{Name: %s}).Stage(stage)", ganttIdent, __gong__toRawStringLiteral(gantt.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", ganttIdent, __gong__toRawStringLiteral(gantt.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedStart, _ = time.Parse(\"2006-01-02 15:04:05.999999999 -0700 MST\", \"%s\")", ganttIdent, gantt.ComputedStart.String()))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedEnd, _ = time.Parse(\"2006-01-02 15:04:05.999999999 -0700 MST\", \"%s\")", ganttIdent, gantt.ComputedEnd.String()))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedDuration = time.Duration(%d)", ganttIdent, int64(gantt.ComputedDuration)))
			values.WriteString(fmt.Sprintf("\n\t%s.UseManualStartAndEndDates = %t", ganttIdent, gantt.UseManualStartAndEndDates))
			values.WriteString(fmt.Sprintf("\n\t%s.ManualStart, _ = time.Parse(\"2006-01-02 15:04:05.999999999 -0700 MST\", \"%s\")", ganttIdent, gantt.ManualStart.String()))
			values.WriteString(fmt.Sprintf("\n\t%s.ManualEnd, _ = time.Parse(\"2006-01-02 15:04:05.999999999 -0700 MST\", \"%s\")", ganttIdent, gantt.ManualEnd.String()))
			values.WriteString(fmt.Sprintf("\n\t%s.LaneHeight = %f", ganttIdent, gantt.LaneHeight))
			values.WriteString(fmt.Sprintf("\n\t%s.RatioBarToLaneHeight = %f", ganttIdent, gantt.RatioBarToLaneHeight))
			values.WriteString(fmt.Sprintf("\n\t%s.YTopMargin = %f", ganttIdent, gantt.YTopMargin))
			values.WriteString(fmt.Sprintf("\n\t%s.XLeftText = %f", ganttIdent, gantt.XLeftText))
			values.WriteString(fmt.Sprintf("\n\t%s.TextHeight = %f", ganttIdent, gantt.TextHeight))
			values.WriteString(fmt.Sprintf("\n\t%s.XLeftLanes = %f", ganttIdent, gantt.XLeftLanes))
			values.WriteString(fmt.Sprintf("\n\t%s.XRightMargin = %f", ganttIdent, gantt.XRightMargin))
			values.WriteString(fmt.Sprintf("\n\t%s.ArrowLengthToTheRightOfStartBar = %f", ganttIdent, gantt.ArrowLengthToTheRightOfStartBar))
			values.WriteString(fmt.Sprintf("\n\t%s.ArrowTipLenght = %f", ganttIdent, gantt.ArrowTipLenght))
			values.WriteString(fmt.Sprintf("\n\t%s.TimeLine_Color = %s", ganttIdent, __gong__toRawStringLiteral(gantt.TimeLine_Color)))
			values.WriteString(fmt.Sprintf("\n\t%s.TimeLine_FillOpacity = %f", ganttIdent, gantt.TimeLine_FillOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.TimeLine_Stroke = %s", ganttIdent, __gong__toRawStringLiteral(gantt.TimeLine_Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.TimeLine_StrokeWidth = %f", ganttIdent, gantt.TimeLine_StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.Group_Stroke = %s", ganttIdent, __gong__toRawStringLiteral(gantt.Group_Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.Group_StrokeWidth = %f", ganttIdent, gantt.Group_StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.Group_StrokeDashArray = %s", ganttIdent, __gong__toRawStringLiteral(gantt.Group_StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.DateYOffset = %f", ganttIdent, gantt.DateYOffset))
			values.WriteString(fmt.Sprintf("\n\t%s.AlignOnStartEndOnYearStart = %t", ganttIdent, gantt.AlignOnStartEndOnYearStart))
			for _, elem := range gantt.Lanes {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__gantt__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Lanes = append(%s.Lanes, %s)", ganttIdent, ganttIdent, targetIdent))
			}
			for _, elem := range gantt.Milestones {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__gantt__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Milestones = append(%s.Milestones, %s)", ganttIdent, ganttIdent, targetIdent))
			}
			for _, elem := range gantt.Groups {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__gantt__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Groups = append(%s.Groups, %s)", ganttIdent, ganttIdent, targetIdent))
			}
			for _, elem := range gantt.Arrows {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__gantt__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Arrows = append(%s.Arrows, %s)", ganttIdent, ganttIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, group := range __gong__sortStageSetInstances(stage.Groups, stage.Group_stagedOrder) {
			if stage.IsExternalInstance(group) {
				continue
			}
			groupIdent := strings.Replace(group.GongGetIdentifier(stage), "__models__", "__gantt__", 1)
			isInstExported := stage.IsForcedExportInstance(group)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(group)
				stage.RecordKnownExport(expIdent, "Group", group.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &gantt.Group{Name: %s}", expIdent, __gong__toRawStringLiteral(group.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", groupIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&gantt.Group{Name: %s}).Stage(stage)", groupIdent, __gong__toRawStringLiteral(group.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", groupIdent, __gong__toRawStringLiteral(group.Name)))
			for _, elem := range group.GroupLanes {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__gantt__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.GroupLanes = append(%s.GroupLanes, %s)", groupIdent, groupIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, lane := range __gong__sortStageSetInstances(stage.Lanes, stage.Lane_stagedOrder) {
			if stage.IsExternalInstance(lane) {
				continue
			}
			laneIdent := strings.Replace(lane.GongGetIdentifier(stage), "__models__", "__gantt__", 1)
			isInstExported := stage.IsForcedExportInstance(lane)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(lane)
				stage.RecordKnownExport(expIdent, "Lane", lane.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &gantt.Lane{Name: %s}", expIdent, __gong__toRawStringLiteral(lane.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", laneIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&gantt.Lane{Name: %s}).Stage(stage)", laneIdent, __gong__toRawStringLiteral(lane.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", laneIdent, __gong__toRawStringLiteral(lane.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Order = %d", laneIdent, lane.Order))
			for _, elem := range lane.Bars {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__gantt__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Bars = append(%s.Bars, %s)", laneIdent, laneIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, laneuse := range __gong__sortStageSetInstances(stage.LaneUses, stage.LaneUse_stagedOrder) {
			if stage.IsExternalInstance(laneuse) {
				continue
			}
			laneuseIdent := strings.Replace(laneuse.GongGetIdentifier(stage), "__models__", "__gantt__", 1)
			isInstExported := stage.IsForcedExportInstance(laneuse)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(laneuse)
				stage.RecordKnownExport(expIdent, "LaneUse", laneuse.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &gantt.LaneUse{Name: %s}", expIdent, __gong__toRawStringLiteral(laneuse.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", laneuseIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&gantt.LaneUse{Name: %s}).Stage(stage)", laneuseIdent, __gong__toRawStringLiteral(laneuse.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", laneuseIdent, __gong__toRawStringLiteral(laneuse.Name)))
			if laneuse.Lane != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(laneuse.Lane); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(laneuse.Lane)
				} else {
					targetIdent = strings.Replace(laneuse.Lane.GongGetIdentifier(stage), "__models__", "__gantt__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Lane = %s", laneuseIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, milestone := range __gong__sortStageSetInstances(stage.Milestones, stage.Milestone_stagedOrder) {
			if stage.IsExternalInstance(milestone) {
				continue
			}
			milestoneIdent := strings.Replace(milestone.GongGetIdentifier(stage), "__models__", "__gantt__", 1)
			isInstExported := stage.IsForcedExportInstance(milestone)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(milestone)
				stage.RecordKnownExport(expIdent, "Milestone", milestone.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &gantt.Milestone{Name: %s}", expIdent, __gong__toRawStringLiteral(milestone.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", milestoneIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&gantt.Milestone{Name: %s}).Stage(stage)", milestoneIdent, __gong__toRawStringLiteral(milestone.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", milestoneIdent, __gong__toRawStringLiteral(milestone.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Date, _ = time.Parse(\"2006-01-02 15:04:05.999999999 -0700 MST\", \"%s\")", milestoneIdent, milestone.Date.String()))
			values.WriteString(fmt.Sprintf("\n\t%s.DisplayVerticalBar = %t", milestoneIdent, milestone.DisplayVerticalBar))
			for _, elem := range milestone.LanesToDisplay {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__gantt__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.LanesToDisplay = append(%s.LanesToDisplay, %s)", milestoneIdent, milestoneIdent, targetIdent))
			}
		}
	}
	validLocalStructs := map[string]bool{"Arrow": true, "Bar": true, "Gantt": true, "Group": true, "Lane": true, "LaneUse": true, "Milestone": true}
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
			exportedVars.WriteString(fmt.Sprintf("\n// Deprecated: unstaged\nvar %s *gantt.%s = nil", ke.ExportIdent, ke.StructName))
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

	gantt "github.com/fullstack-lang/gong/lib/gantt/go/models"%s%s
)

var (
	_ time.Time
	_ = slices.Index[[]int, int]

	_ *gantt.Stage
)%s%s

// StageGantt stages objects into stage
func StageGantt(stage *gantt.Stage) {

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
func (arrow *Arrow) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := arrow.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", arrow.Name)
	case "OptionnalColor":
		res = __gong__marshallString(ident, "OptionnalColor", arrow.OptionnalColor)
	case "OptionnalStroke":
		res = __gong__marshallString(ident, "OptionnalStroke", arrow.OptionnalStroke)

	case "From":
		if arrow.From != nil {
			res = __gong__marshallPointer(ident, "From", arrow.From.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "From", "nil")
		}
	case "To":
		if arrow.To != nil {
			res = __gong__marshallPointer(ident, "To", arrow.To.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "To", "nil")
		}
	default:
		log.Panicf("Unknown field %s for Gongstruct Arrow", fieldName)
	}
	return
}

func (bar *Bar) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := bar.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", bar.Name)
	case "Start":
		res = __gong__marshallTime(ident, "Start", bar.Start.String())
	case "End":
		res = __gong__marshallTime(ident, "End", bar.End.String())
	case "ComputedDuration":
		res = __gong__marshallInt(ident, "ComputedDuration", bar.ComputedDuration)
	case "OptionnalColor":
		res = __gong__marshallString(ident, "OptionnalColor", bar.OptionnalColor)
	case "OptionnalStroke":
		res = __gong__marshallString(ident, "OptionnalStroke", bar.OptionnalStroke)
	case "FillOpacity":
		res = __gong__marshallFloat(ident, "FillOpacity", bar.FillOpacity)
	case "StrokeWidth":
		res = __gong__marshallFloat(ident, "StrokeWidth", bar.StrokeWidth)
	case "StrokeDashArray":
		res = __gong__marshallString(ident, "StrokeDashArray", bar.StrokeDashArray)

	default:
		log.Panicf("Unknown field %s for Gongstruct Bar", fieldName)
	}
	return
}

func (gantt *Gantt) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := gantt.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", gantt.Name)
	case "ComputedStart":
		res = __gong__marshallTime(ident, "ComputedStart", gantt.ComputedStart.String())
	case "ComputedEnd":
		res = __gong__marshallTime(ident, "ComputedEnd", gantt.ComputedEnd.String())
	case "ComputedDuration":
		res = __gong__marshallInt(ident, "ComputedDuration", gantt.ComputedDuration)
	case "UseManualStartAndEndDates":
		res = __gong__marshallBool(ident, "UseManualStartAndEndDates", gantt.UseManualStartAndEndDates)
	case "ManualStart":
		res = __gong__marshallTime(ident, "ManualStart", gantt.ManualStart.String())
	case "ManualEnd":
		res = __gong__marshallTime(ident, "ManualEnd", gantt.ManualEnd.String())
	case "LaneHeight":
		res = __gong__marshallFloat(ident, "LaneHeight", gantt.LaneHeight)
	case "RatioBarToLaneHeight":
		res = __gong__marshallFloat(ident, "RatioBarToLaneHeight", gantt.RatioBarToLaneHeight)
	case "YTopMargin":
		res = __gong__marshallFloat(ident, "YTopMargin", gantt.YTopMargin)
	case "XLeftText":
		res = __gong__marshallFloat(ident, "XLeftText", gantt.XLeftText)
	case "TextHeight":
		res = __gong__marshallFloat(ident, "TextHeight", gantt.TextHeight)
	case "XLeftLanes":
		res = __gong__marshallFloat(ident, "XLeftLanes", gantt.XLeftLanes)
	case "XRightMargin":
		res = __gong__marshallFloat(ident, "XRightMargin", gantt.XRightMargin)
	case "ArrowLengthToTheRightOfStartBar":
		res = __gong__marshallFloat(ident, "ArrowLengthToTheRightOfStartBar", gantt.ArrowLengthToTheRightOfStartBar)
	case "ArrowTipLenght":
		res = __gong__marshallFloat(ident, "ArrowTipLenght", gantt.ArrowTipLenght)
	case "TimeLine_Color":
		res = __gong__marshallString(ident, "TimeLine_Color", gantt.TimeLine_Color)
	case "TimeLine_FillOpacity":
		res = __gong__marshallFloat(ident, "TimeLine_FillOpacity", gantt.TimeLine_FillOpacity)
	case "TimeLine_Stroke":
		res = __gong__marshallString(ident, "TimeLine_Stroke", gantt.TimeLine_Stroke)
	case "TimeLine_StrokeWidth":
		res = __gong__marshallFloat(ident, "TimeLine_StrokeWidth", gantt.TimeLine_StrokeWidth)
	case "Group_Stroke":
		res = __gong__marshallString(ident, "Group_Stroke", gantt.Group_Stroke)
	case "Group_StrokeWidth":
		res = __gong__marshallFloat(ident, "Group_StrokeWidth", gantt.Group_StrokeWidth)
	case "Group_StrokeDashArray":
		res = __gong__marshallString(ident, "Group_StrokeDashArray", gantt.Group_StrokeDashArray)
	case "DateYOffset":
		res = __gong__marshallFloat(ident, "DateYOffset", gantt.DateYOffset)
	case "AlignOnStartEndOnYearStart":
		res = __gong__marshallBool(ident, "AlignOnStartEndOnYearStart", gantt.AlignOnStartEndOnYearStart)

	case "Lanes":
		var sb strings.Builder
		for _, _lane := range gantt.Lanes {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Lanes", _lane.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "Milestones":
		var sb strings.Builder
		for _, _milestone := range gantt.Milestones {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Milestones", _milestone.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "Groups":
		var sb strings.Builder
		for _, _group := range gantt.Groups {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Groups", _group.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "Arrows":
		var sb strings.Builder
		for _, _arrow := range gantt.Arrows {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Arrows", _arrow.GongGetIdentifier(stage)))
		}
		res = sb.String()
	default:
		log.Panicf("Unknown field %s for Gongstruct Gantt", fieldName)
	}
	return
}

func (group *Group) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := group.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", group.Name)

	case "GroupLanes":
		var sb strings.Builder
		for _, _lane := range group.GroupLanes {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "GroupLanes", _lane.GongGetIdentifier(stage)))
		}
		res = sb.String()
	default:
		log.Panicf("Unknown field %s for Gongstruct Group", fieldName)
	}
	return
}

func (lane *Lane) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := lane.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", lane.Name)
	case "Order":
		res = __gong__marshallInt(ident, "Order", lane.Order)

	case "Bars":
		var sb strings.Builder
		for _, _bar := range lane.Bars {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Bars", _bar.GongGetIdentifier(stage)))
		}
		res = sb.String()
	default:
		log.Panicf("Unknown field %s for Gongstruct Lane", fieldName)
	}
	return
}

func (laneuse *LaneUse) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := laneuse.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", laneuse.Name)

	case "Lane":
		if laneuse.Lane != nil {
			res = __gong__marshallPointer(ident, "Lane", laneuse.Lane.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "Lane", "nil")
		}
	default:
		log.Panicf("Unknown field %s for Gongstruct LaneUse", fieldName)
	}
	return
}

func (milestone *Milestone) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := milestone.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", milestone.Name)
	case "Date":
		res = __gong__marshallTime(ident, "Date", milestone.Date.String())
	case "DisplayVerticalBar":
		res = __gong__marshallBool(ident, "DisplayVerticalBar", milestone.DisplayVerticalBar)

	case "LanesToDisplay":
		var sb strings.Builder
		for _, _lane := range milestone.LanesToDisplay {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "LanesToDisplay", _lane.GongGetIdentifier(stage)))
		}
		res = sb.String()
	default:
		log.Panicf("Unknown field %s for Gongstruct Milestone", fieldName)
	}
	return
}

// insertion point for marshall all fields methods
func (arrow *Arrow) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(arrow.GongMarshallField(stage, "Name"))
		pointersInitializesStatements.WriteString(arrow.GongMarshallField(stage, "From"))
		pointersInitializesStatements.WriteString(arrow.GongMarshallField(stage, "To"))
		initializerStatements.WriteString(arrow.GongMarshallField(stage, "OptionnalColor"))
		initializerStatements.WriteString(arrow.GongMarshallField(stage, "OptionnalStroke"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (bar *Bar) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(bar.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(bar.GongMarshallField(stage, "Start"))
		initializerStatements.WriteString(bar.GongMarshallField(stage, "End"))
		initializerStatements.WriteString(bar.GongMarshallField(stage, "ComputedDuration"))
		initializerStatements.WriteString(bar.GongMarshallField(stage, "OptionnalColor"))
		initializerStatements.WriteString(bar.GongMarshallField(stage, "OptionnalStroke"))
		initializerStatements.WriteString(bar.GongMarshallField(stage, "FillOpacity"))
		initializerStatements.WriteString(bar.GongMarshallField(stage, "StrokeWidth"))
		initializerStatements.WriteString(bar.GongMarshallField(stage, "StrokeDashArray"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (gantt *Gantt) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(gantt.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(gantt.GongMarshallField(stage, "ComputedStart"))
		initializerStatements.WriteString(gantt.GongMarshallField(stage, "ComputedEnd"))
		initializerStatements.WriteString(gantt.GongMarshallField(stage, "ComputedDuration"))
		initializerStatements.WriteString(gantt.GongMarshallField(stage, "UseManualStartAndEndDates"))
		initializerStatements.WriteString(gantt.GongMarshallField(stage, "ManualStart"))
		initializerStatements.WriteString(gantt.GongMarshallField(stage, "ManualEnd"))
		initializerStatements.WriteString(gantt.GongMarshallField(stage, "LaneHeight"))
		initializerStatements.WriteString(gantt.GongMarshallField(stage, "RatioBarToLaneHeight"))
		initializerStatements.WriteString(gantt.GongMarshallField(stage, "YTopMargin"))
		initializerStatements.WriteString(gantt.GongMarshallField(stage, "XLeftText"))
		initializerStatements.WriteString(gantt.GongMarshallField(stage, "TextHeight"))
		initializerStatements.WriteString(gantt.GongMarshallField(stage, "XLeftLanes"))
		initializerStatements.WriteString(gantt.GongMarshallField(stage, "XRightMargin"))
		initializerStatements.WriteString(gantt.GongMarshallField(stage, "ArrowLengthToTheRightOfStartBar"))
		initializerStatements.WriteString(gantt.GongMarshallField(stage, "ArrowTipLenght"))
		initializerStatements.WriteString(gantt.GongMarshallField(stage, "TimeLine_Color"))
		initializerStatements.WriteString(gantt.GongMarshallField(stage, "TimeLine_FillOpacity"))
		initializerStatements.WriteString(gantt.GongMarshallField(stage, "TimeLine_Stroke"))
		initializerStatements.WriteString(gantt.GongMarshallField(stage, "TimeLine_StrokeWidth"))
		initializerStatements.WriteString(gantt.GongMarshallField(stage, "Group_Stroke"))
		initializerStatements.WriteString(gantt.GongMarshallField(stage, "Group_StrokeWidth"))
		initializerStatements.WriteString(gantt.GongMarshallField(stage, "Group_StrokeDashArray"))
		initializerStatements.WriteString(gantt.GongMarshallField(stage, "DateYOffset"))
		initializerStatements.WriteString(gantt.GongMarshallField(stage, "AlignOnStartEndOnYearStart"))
		pointersInitializesStatements.WriteString(gantt.GongMarshallField(stage, "Lanes"))
		pointersInitializesStatements.WriteString(gantt.GongMarshallField(stage, "Milestones"))
		pointersInitializesStatements.WriteString(gantt.GongMarshallField(stage, "Groups"))
		pointersInitializesStatements.WriteString(gantt.GongMarshallField(stage, "Arrows"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (group *Group) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(group.GongMarshallField(stage, "Name"))
		pointersInitializesStatements.WriteString(group.GongMarshallField(stage, "GroupLanes"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (lane *Lane) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(lane.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(lane.GongMarshallField(stage, "Order"))
		pointersInitializesStatements.WriteString(lane.GongMarshallField(stage, "Bars"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (laneuse *LaneUse) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(laneuse.GongMarshallField(stage, "Name"))
		pointersInitializesStatements.WriteString(laneuse.GongMarshallField(stage, "Lane"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (milestone *Milestone) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(milestone.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(milestone.GongMarshallField(stage, "Date"))
		initializerStatements.WriteString(milestone.GongMarshallField(stage, "DisplayVerticalBar"))
		pointersInitializesStatements.WriteString(milestone.GongMarshallField(stage, "LanesToDisplay"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
