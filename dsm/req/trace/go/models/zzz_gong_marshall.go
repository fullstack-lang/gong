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
	modelsPackageName := "github.com/fullstack-lang/gong/dsm/req/trace/go/models"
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

	if stage.ReqStage != nil {
		for _, attributedefinition := range __gong__sortStageSetInstances(stage.ReqStage.AttributeDefinitions, stage.ReqStage.AttributeDefinition_stagedOrder) {
			if lastStageDecl != "ReqStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "ReqStage"
			}
			attributedefinitionIdent := strings.Replace(attributedefinition.GongGetIdentifier(stage.ReqStage), "__models__", "__req__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&req.AttributeDefinition{Name: %s}).Stage(stage.ReqStage)", attributedefinitionIdent, __gong__toRawStringLiteral(attributedefinition.Name)))
			if lastStageVal != "ReqStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "ReqStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", attributedefinitionIdent, __gong__toRawStringLiteral(attributedefinition.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", attributedefinitionIdent, __gong__toRawStringLiteral(attributedefinition.Identifier)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", attributedefinitionIdent, __gong__toRawStringLiteral(attributedefinition.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.LastChange = %s", attributedefinitionIdent, __gong__toRawStringLiteral(attributedefinition.LastChange)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsEditable = %t", attributedefinitionIdent, attributedefinition.IsEditable))
			values.WriteString(fmt.Sprintf("\n\t%s.MultiValued = %t", attributedefinitionIdent, attributedefinition.MultiValued))
			values.WriteString(fmt.Sprintf("\n\t%s.DefaultValue = %s", attributedefinitionIdent, __gong__toRawStringLiteral(attributedefinition.DefaultValue)))
			values.WriteString(fmt.Sprintf("\n\t%s.ShowInTable = %t", attributedefinitionIdent, attributedefinition.ShowInTable))
			values.WriteString(fmt.Sprintf("\n\t%s.ShowInTitle = %t", attributedefinitionIdent, attributedefinition.ShowInTitle))
			values.WriteString(fmt.Sprintf("\n\t%s.ShowInSubject = %t", attributedefinitionIdent, attributedefinition.ShowInSubject))
			values.WriteString(fmt.Sprintf("\n\t%s.Rank = %d", attributedefinitionIdent, attributedefinition.Rank))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", attributedefinitionIdent, __gong__toRawStringLiteral(attributedefinition.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", attributedefinitionIdent, attributedefinition.IsExpanded))
			if attributedefinition.Datatype != nil {
				if lastStagePtr != "ReqStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ReqStage"
				}
				targetIdent := strings.Replace(attributedefinition.Datatype.GongGetIdentifier(stage.ReqStage), "__models__", "__req__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Datatype = %s", attributedefinitionIdent, targetIdent))
			}
		}
	}
	if stage.ReqStage != nil {
		for _, attributevalue := range __gong__sortStageSetInstances(stage.ReqStage.AttributeValues, stage.ReqStage.AttributeValue_stagedOrder) {
			if lastStageDecl != "ReqStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "ReqStage"
			}
			attributevalueIdent := strings.Replace(attributevalue.GongGetIdentifier(stage.ReqStage), "__models__", "__req__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&req.AttributeValue{Name: %s}).Stage(stage.ReqStage)", attributevalueIdent, __gong__toRawStringLiteral(attributevalue.Name)))
			if lastStageVal != "ReqStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "ReqStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", attributevalueIdent, __gong__toRawStringLiteral(attributevalue.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.StringValue = %s", attributevalueIdent, __gong__toRawStringLiteral(attributevalue.StringValue)))
			values.WriteString(fmt.Sprintf("\n\t%s.XHTMLValue = %s", attributevalueIdent, __gong__toRawStringLiteral(attributevalue.XHTMLValue)))
			values.WriteString(fmt.Sprintf("\n\t%s.IntValue = %d", attributevalueIdent, attributevalue.IntValue))
			values.WriteString(fmt.Sprintf("\n\t%s.RealValue = %f", attributevalueIdent, attributevalue.RealValue))
			values.WriteString(fmt.Sprintf("\n\t%s.BoolValue = %t", attributevalueIdent, attributevalue.BoolValue))
			values.WriteString(fmt.Sprintf("\n\t%s.DateValue = %s", attributevalueIdent, __gong__toRawStringLiteral(attributevalue.DateValue)))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", attributevalueIdent, __gong__toRawStringLiteral(attributevalue.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", attributevalueIdent, attributevalue.IsExpanded))
			if attributevalue.Definition != nil {
				if lastStagePtr != "ReqStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ReqStage"
				}
				targetIdent := strings.Replace(attributevalue.Definition.GongGetIdentifier(stage.ReqStage), "__models__", "__req__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Definition = %s", attributevalueIdent, targetIdent))
			}
			for _, elem := range attributevalue.EnumValues {
				if lastStagePtr != "ReqStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ReqStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ReqStage), "__models__", "__req__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.EnumValues = append(%s.EnumValues, %s)", attributevalueIdent, attributevalueIdent, targetIdent))
			}
		}
	}
	if stage.ReqStage != nil {
		for _, datatypedefinition := range __gong__sortStageSetInstances(stage.ReqStage.DatatypeDefinitions, stage.ReqStage.DatatypeDefinition_stagedOrder) {
			if lastStageDecl != "ReqStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "ReqStage"
			}
			datatypedefinitionIdent := strings.Replace(datatypedefinition.GongGetIdentifier(stage.ReqStage), "__models__", "__req__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&req.DatatypeDefinition{Name: %s}).Stage(stage.ReqStage)", datatypedefinitionIdent, __gong__toRawStringLiteral(datatypedefinition.Name)))
			if lastStageVal != "ReqStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "ReqStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", datatypedefinitionIdent, __gong__toRawStringLiteral(datatypedefinition.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", datatypedefinitionIdent, __gong__toRawStringLiteral(datatypedefinition.Identifier)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", datatypedefinitionIdent, __gong__toRawStringLiteral(datatypedefinition.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.LastChange = %s", datatypedefinitionIdent, __gong__toRawStringLiteral(datatypedefinition.LastChange)))
			if datatypedefinition.Kind.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.Kind = req.%s", datatypedefinitionIdent, datatypedefinition.Kind.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.Kind = \"\"", datatypedefinitionIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.MaxLength = %d", datatypedefinitionIdent, datatypedefinition.MaxLength))
			values.WriteString(fmt.Sprintf("\n\t%s.Min = %d", datatypedefinitionIdent, datatypedefinition.Min))
			values.WriteString(fmt.Sprintf("\n\t%s.Max = %d", datatypedefinitionIdent, datatypedefinition.Max))
			values.WriteString(fmt.Sprintf("\n\t%s.Accuracy = %d", datatypedefinitionIdent, datatypedefinition.Accuracy))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", datatypedefinitionIdent, __gong__toRawStringLiteral(datatypedefinition.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", datatypedefinitionIdent, datatypedefinition.IsExpanded))
			for _, elem := range datatypedefinition.SpecifiedValues {
				if lastStagePtr != "ReqStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ReqStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ReqStage), "__models__", "__req__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.SpecifiedValues = append(%s.SpecifiedValues, %s)", datatypedefinitionIdent, datatypedefinitionIdent, targetIdent))
			}
		}
	}
	if stage.ReqStage != nil {
		for _, diagramreq := range __gong__sortStageSetInstances(stage.ReqStage.DiagramReqs, stage.ReqStage.DiagramReq_stagedOrder) {
			if lastStageDecl != "ReqStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "ReqStage"
			}
			diagramreqIdent := strings.Replace(diagramreq.GongGetIdentifier(stage.ReqStage), "__models__", "__req__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&req.DiagramReq{Name: %s}).Stage(stage.ReqStage)", diagramreqIdent, __gong__toRawStringLiteral(diagramreq.Name)))
			if lastStageVal != "ReqStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "ReqStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", diagramreqIdent, __gong__toRawStringLiteral(diagramreq.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", diagramreqIdent, __gong__toRawStringLiteral(diagramreq.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", diagramreqIdent, __gong__toRawStringLiteral(diagramreq.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", diagramreqIdent, diagramreq.IsExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsChecked = %t", diagramreqIdent, diagramreq.IsChecked))
			values.WriteString(fmt.Sprintf("\n\t%s.IsEditable_ = %t", diagramreqIdent, diagramreq.IsEditable_))
			values.WriteString(fmt.Sprintf("\n\t%s.IsShowPrefix = %t", diagramreqIdent, diagramreq.IsShowPrefix))
			values.WriteString(fmt.Sprintf("\n\t%s.IsInAutoLayoutMode = %t", diagramreqIdent, diagramreq.IsInAutoLayoutMode))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", diagramreqIdent, diagramreq.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", diagramreqIdent, diagramreq.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.DefaultBoxWidth = %f", diagramreqIdent, diagramreq.DefaultBoxWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.DefaultBoxHeigth = %f", diagramreqIdent, diagramreq.DefaultBoxHeigth))
			values.WriteString(fmt.Sprintf("\n\t%s.IsSpecObjectsNodeExpanded = %t", diagramreqIdent, diagramreq.IsSpecObjectsNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsSpecRelationsNodeExpanded = %t", diagramreqIdent, diagramreq.IsSpecRelationsNodeExpanded))
			for _, elem := range diagramreq.SpecObjects {
				if lastStagePtr != "ReqStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ReqStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ReqStage), "__models__", "__req__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.SpecObjects = append(%s.SpecObjects, %s)", diagramreqIdent, diagramreqIdent, targetIdent))
			}
			for _, elem := range diagramreq.SpecObject_Shapes {
				if lastStagePtr != "ReqStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ReqStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ReqStage), "__models__", "__req__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.SpecObject_Shapes = append(%s.SpecObject_Shapes, %s)", diagramreqIdent, diagramreqIdent, targetIdent))
			}
			for _, elem := range diagramreq.SpecRelations {
				if lastStagePtr != "ReqStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ReqStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ReqStage), "__models__", "__req__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.SpecRelations = append(%s.SpecRelations, %s)", diagramreqIdent, diagramreqIdent, targetIdent))
			}
			for _, elem := range diagramreq.SpecRelation_Shapes {
				if lastStagePtr != "ReqStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ReqStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ReqStage), "__models__", "__req__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.SpecRelation_Shapes = append(%s.SpecRelation_Shapes, %s)", diagramreqIdent, diagramreqIdent, targetIdent))
			}
		}
	}
	if stage.ReqStage != nil {
		for _, enumvalue := range __gong__sortStageSetInstances(stage.ReqStage.EnumValues, stage.ReqStage.EnumValue_stagedOrder) {
			if lastStageDecl != "ReqStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "ReqStage"
			}
			enumvalueIdent := strings.Replace(enumvalue.GongGetIdentifier(stage.ReqStage), "__models__", "__req__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&req.EnumValue{Name: %s}).Stage(stage.ReqStage)", enumvalueIdent, __gong__toRawStringLiteral(enumvalue.Name)))
			if lastStageVal != "ReqStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "ReqStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", enumvalueIdent, __gong__toRawStringLiteral(enumvalue.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", enumvalueIdent, __gong__toRawStringLiteral(enumvalue.Identifier)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", enumvalueIdent, __gong__toRawStringLiteral(enumvalue.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.LastChange = %s", enumvalueIdent, __gong__toRawStringLiteral(enumvalue.LastChange)))
			values.WriteString(fmt.Sprintf("\n\t%s.Key = %d", enumvalueIdent, enumvalue.Key))
			values.WriteString(fmt.Sprintf("\n\t%s.OtherContent = %s", enumvalueIdent, __gong__toRawStringLiteral(enumvalue.OtherContent)))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", enumvalueIdent, __gong__toRawStringLiteral(enumvalue.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", enumvalueIdent, enumvalue.IsExpanded))
		}
	}
	if stage.ReqStage != nil {
		for _, library := range __gong__sortStageSetInstances(stage.ReqStage.Librarys, stage.ReqStage.Library_stagedOrder) {
			if lastStageDecl != "ReqStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "ReqStage"
			}
			libraryIdent := strings.Replace(library.GongGetIdentifier(stage.ReqStage), "__models__", "__req__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&req.Library{Name: %s}).Stage(stage.ReqStage)", libraryIdent, __gong__toRawStringLiteral(library.Name)))
			if lastStageVal != "ReqStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "ReqStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", libraryIdent, __gong__toRawStringLiteral(library.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", libraryIdent, __gong__toRawStringLiteral(library.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", libraryIdent, __gong__toRawStringLiteral(library.Identifier)))
			values.WriteString(fmt.Sprintf("\n\t%s.Title = %s", libraryIdent, __gong__toRawStringLiteral(library.Title)))
			values.WriteString(fmt.Sprintf("\n\t%s.Comment = %s", libraryIdent, __gong__toRawStringLiteral(library.Comment)))
			values.WriteString(fmt.Sprintf("\n\t%s.CreationTime = %s", libraryIdent, __gong__toRawStringLiteral(library.CreationTime)))
			values.WriteString(fmt.Sprintf("\n\t%s.RepositoryID = %s", libraryIdent, __gong__toRawStringLiteral(library.RepositoryID)))
			values.WriteString(fmt.Sprintf("\n\t%s.ReqIFToolID = %s", libraryIdent, __gong__toRawStringLiteral(library.ReqIFToolID)))
			values.WriteString(fmt.Sprintf("\n\t%s.ReqIFVersion = %s", libraryIdent, __gong__toRawStringLiteral(library.ReqIFVersion)))
			values.WriteString(fmt.Sprintf("\n\t%s.SourceToolID = %s", libraryIdent, __gong__toRawStringLiteral(library.SourceToolID)))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", libraryIdent, __gong__toRawStringLiteral(library.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", libraryIdent, library.IsExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsRootLibrary = %t", libraryIdent, library.IsRootLibrary))
			values.WriteString(fmt.Sprintf("\n\t%s.NbPixPerCharacter = %f", libraryIdent, library.NbPixPerCharacter))
			values.WriteString(fmt.Sprintf("\n\t%s.LogoSVGFile = %s", libraryIdent, __gong__toRawStringLiteral(library.LogoSVGFile)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsSubLibrariesNodeExpanded = %t", libraryIdent, library.IsSubLibrariesNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsSpecificationsNodeExpanded = %t", libraryIdent, library.IsSpecificationsNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsSpecObjectsNodeExpanded = %t", libraryIdent, library.IsSpecObjectsNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsSpecRelationsNodeExpanded = %t", libraryIdent, library.IsSpecRelationsNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsSpecTypesNodeExpanded = %t", libraryIdent, library.IsSpecTypesNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsDatatypesNodeExpanded = %t", libraryIdent, library.IsDatatypesNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsDiagramsNodeExpanded = %t", libraryIdent, library.IsDiagramsNodeExpanded))
			for _, elem := range library.SubLibraries {
				if lastStagePtr != "ReqStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ReqStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ReqStage), "__models__", "__req__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.SubLibraries = append(%s.SubLibraries, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.DatatypeDefinitions {
				if lastStagePtr != "ReqStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ReqStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ReqStage), "__models__", "__req__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.DatatypeDefinitions = append(%s.DatatypeDefinitions, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.SpecObjectTypes {
				if lastStagePtr != "ReqStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ReqStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ReqStage), "__models__", "__req__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.SpecObjectTypes = append(%s.SpecObjectTypes, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.SpecificationTypes {
				if lastStagePtr != "ReqStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ReqStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ReqStage), "__models__", "__req__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.SpecificationTypes = append(%s.SpecificationTypes, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.SpecRelationTypes {
				if lastStagePtr != "ReqStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ReqStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ReqStage), "__models__", "__req__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.SpecRelationTypes = append(%s.SpecRelationTypes, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.SpecObjects {
				if lastStagePtr != "ReqStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ReqStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ReqStage), "__models__", "__req__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.SpecObjects = append(%s.SpecObjects, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.SpecRelations {
				if lastStagePtr != "ReqStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ReqStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ReqStage), "__models__", "__req__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.SpecRelations = append(%s.SpecRelations, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.Specifications {
				if lastStagePtr != "ReqStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ReqStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ReqStage), "__models__", "__req__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Specifications = append(%s.Specifications, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.Diagrams {
				if lastStagePtr != "ReqStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ReqStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ReqStage), "__models__", "__req__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Diagrams = append(%s.Diagrams, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.SubLibrariesWhoseNodeIsExpanded {
				if lastStagePtr != "ReqStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ReqStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ReqStage), "__models__", "__req__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.SubLibrariesWhoseNodeIsExpanded = append(%s.SubLibrariesWhoseNodeIsExpanded, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.SpecificationsWhoseNodeIsExpanded {
				if lastStagePtr != "ReqStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ReqStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ReqStage), "__models__", "__req__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.SpecificationsWhoseNodeIsExpanded = append(%s.SpecificationsWhoseNodeIsExpanded, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.SpecObjectsWhoseNodeIsExpanded {
				if lastStagePtr != "ReqStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ReqStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ReqStage), "__models__", "__req__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.SpecObjectsWhoseNodeIsExpanded = append(%s.SpecObjectsWhoseNodeIsExpanded, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.SpecRelationsWhoseNodeIsExpanded {
				if lastStagePtr != "ReqStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ReqStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ReqStage), "__models__", "__req__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.SpecRelationsWhoseNodeIsExpanded = append(%s.SpecRelationsWhoseNodeIsExpanded, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.SpecObjectTypesNodeExpanded {
				if lastStagePtr != "ReqStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ReqStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ReqStage), "__models__", "__req__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.SpecObjectTypesNodeExpanded = append(%s.SpecObjectTypesNodeExpanded, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.SpecificationTypesExpanded {
				if lastStagePtr != "ReqStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ReqStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ReqStage), "__models__", "__req__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.SpecificationTypesExpanded = append(%s.SpecificationTypesExpanded, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.SpecRelationTypesNodeExpanded {
				if lastStagePtr != "ReqStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ReqStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ReqStage), "__models__", "__req__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.SpecRelationTypesNodeExpanded = append(%s.SpecRelationTypesNodeExpanded, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.DatatypesWhoseNodeIsExpanded {
				if lastStagePtr != "ReqStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ReqStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ReqStage), "__models__", "__req__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.DatatypesWhoseNodeIsExpanded = append(%s.DatatypesWhoseNodeIsExpanded, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.DiagramsWhoseNodeIsExpanded {
				if lastStagePtr != "ReqStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ReqStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ReqStage), "__models__", "__req__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.DiagramsWhoseNodeIsExpanded = append(%s.DiagramsWhoseNodeIsExpanded, %s)", libraryIdent, libraryIdent, targetIdent))
			}
		}
	}
	if stage.ReqStage != nil {
		for _, spechierarchy := range __gong__sortStageSetInstances(stage.ReqStage.SpecHierarchys, stage.ReqStage.SpecHierarchy_stagedOrder) {
			if lastStageDecl != "ReqStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "ReqStage"
			}
			spechierarchyIdent := strings.Replace(spechierarchy.GongGetIdentifier(stage.ReqStage), "__models__", "__req__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&req.SpecHierarchy{Name: %s}).Stage(stage.ReqStage)", spechierarchyIdent, __gong__toRawStringLiteral(spechierarchy.Name)))
			if lastStageVal != "ReqStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "ReqStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", spechierarchyIdent, __gong__toRawStringLiteral(spechierarchy.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", spechierarchyIdent, __gong__toRawStringLiteral(spechierarchy.Identifier)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", spechierarchyIdent, __gong__toRawStringLiteral(spechierarchy.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.LastChange = %s", spechierarchyIdent, __gong__toRawStringLiteral(spechierarchy.LastChange)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsEditable = %t", spechierarchyIdent, spechierarchy.IsEditable))
			values.WriteString(fmt.Sprintf("\n\t%s.IsTableInternal = %t", spechierarchyIdent, spechierarchy.IsTableInternal))
			values.WriteString(fmt.Sprintf("\n\t%s.IsChildrenNodeExpanded = %t", spechierarchyIdent, spechierarchy.IsChildrenNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", spechierarchyIdent, __gong__toRawStringLiteral(spechierarchy.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", spechierarchyIdent, spechierarchy.IsExpanded))
			if spechierarchy.Object != nil {
				if lastStagePtr != "ReqStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ReqStage"
				}
				targetIdent := strings.Replace(spechierarchy.Object.GongGetIdentifier(stage.ReqStage), "__models__", "__req__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Object = %s", spechierarchyIdent, targetIdent))
			}
			for _, elem := range spechierarchy.Children {
				if lastStagePtr != "ReqStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ReqStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ReqStage), "__models__", "__req__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Children = append(%s.Children, %s)", spechierarchyIdent, spechierarchyIdent, targetIdent))
			}
			for _, elem := range spechierarchy.ChildrenWhoseNodeIsExpanded {
				if lastStagePtr != "ReqStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ReqStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ReqStage), "__models__", "__req__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ChildrenWhoseNodeIsExpanded = append(%s.ChildrenWhoseNodeIsExpanded, %s)", spechierarchyIdent, spechierarchyIdent, targetIdent))
			}
		}
	}
	if stage.ReqStage != nil {
		for _, specobject := range __gong__sortStageSetInstances(stage.ReqStage.SpecObjects, stage.ReqStage.SpecObject_stagedOrder) {
			if lastStageDecl != "ReqStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "ReqStage"
			}
			specobjectIdent := strings.Replace(specobject.GongGetIdentifier(stage.ReqStage), "__models__", "__req__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&req.SpecObject{Name: %s}).Stage(stage.ReqStage)", specobjectIdent, __gong__toRawStringLiteral(specobject.Name)))
			if lastStageVal != "ReqStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "ReqStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", specobjectIdent, __gong__toRawStringLiteral(specobject.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", specobjectIdent, __gong__toRawStringLiteral(specobject.Identifier)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", specobjectIdent, __gong__toRawStringLiteral(specobject.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.LastChange = %s", specobjectIdent, __gong__toRawStringLiteral(specobject.LastChange)))
			values.WriteString(fmt.Sprintf("\n\t%s.PUID = %s", specobjectIdent, __gong__toRawStringLiteral(specobject.PUID)))
			values.WriteString(fmt.Sprintf("\n\t%s.ChapterName = %s", specobjectIdent, __gong__toRawStringLiteral(specobject.ChapterName)))
			values.WriteString(fmt.Sprintf("\n\t%s.Text = %s", specobjectIdent, __gong__toRawStringLiteral(specobject.Text)))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", specobjectIdent, __gong__toRawStringLiteral(specobject.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", specobjectIdent, specobject.IsExpanded))
			if specobject.LayoutDirection.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.LayoutDirection = req.%s", specobjectIdent, specobject.LayoutDirection.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.LayoutDirection = 0", specobjectIdent))
			}
			if specobject.Type != nil {
				if lastStagePtr != "ReqStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ReqStage"
				}
				targetIdent := strings.Replace(specobject.Type.GongGetIdentifier(stage.ReqStage), "__models__", "__req__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Type = %s", specobjectIdent, targetIdent))
			}
			for _, elem := range specobject.Values {
				if lastStagePtr != "ReqStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ReqStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ReqStage), "__models__", "__req__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Values = append(%s.Values, %s)", specobjectIdent, specobjectIdent, targetIdent))
			}
		}
	}
	if stage.ReqStage != nil {
		for _, specobjectshape := range __gong__sortStageSetInstances(stage.ReqStage.SpecObjectShapes, stage.ReqStage.SpecObjectShape_stagedOrder) {
			if lastStageDecl != "ReqStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "ReqStage"
			}
			specobjectshapeIdent := strings.Replace(specobjectshape.GongGetIdentifier(stage.ReqStage), "__models__", "__req__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&req.SpecObjectShape{Name: %s}).Stage(stage.ReqStage)", specobjectshapeIdent, __gong__toRawStringLiteral(specobjectshape.Name)))
			if lastStageVal != "ReqStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "ReqStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", specobjectshapeIdent, __gong__toRawStringLiteral(specobjectshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", specobjectshapeIdent, specobjectshape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", specobjectshapeIdent, specobjectshape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", specobjectshapeIdent, specobjectshape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", specobjectshapeIdent, specobjectshape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", specobjectshapeIdent, specobjectshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", specobjectshapeIdent, specobjectshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Color = %s", specobjectshapeIdent, __gong__toRawStringLiteral(specobjectshape.Color)))
			values.WriteString(fmt.Sprintf("\n\t%s.FillOpacity = %f", specobjectshapeIdent, specobjectshape.FillOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", specobjectshapeIdent, __gong__toRawStringLiteral(specobjectshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", specobjectshapeIdent, specobjectshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", specobjectshapeIdent, specobjectshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", specobjectshapeIdent, __gong__toRawStringLiteral(specobjectshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.RX = %f", specobjectshapeIdent, specobjectshape.RX))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", specobjectshapeIdent, __gong__toRawStringLiteral(specobjectshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontWeight = %s", specobjectshapeIdent, __gong__toRawStringLiteral(specobjectshape.FontWeight)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", specobjectshapeIdent, __gong__toRawStringLiteral(specobjectshape.FontColor)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsLayoutDirectionDifferent = %t", specobjectshapeIdent, specobjectshape.IsLayoutDirectionDifferent))
			if specobjectshape.SpecObject != nil {
				if lastStagePtr != "ReqStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ReqStage"
				}
				targetIdent := strings.Replace(specobjectshape.SpecObject.GongGetIdentifier(stage.ReqStage), "__models__", "__req__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.SpecObject = %s", specobjectshapeIdent, targetIdent))
			}
		}
	}
	if stage.ReqStage != nil {
		for _, specobjecttype := range __gong__sortStageSetInstances(stage.ReqStage.SpecObjectTypes, stage.ReqStage.SpecObjectType_stagedOrder) {
			if lastStageDecl != "ReqStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "ReqStage"
			}
			specobjecttypeIdent := strings.Replace(specobjecttype.GongGetIdentifier(stage.ReqStage), "__models__", "__req__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&req.SpecObjectType{Name: %s}).Stage(stage.ReqStage)", specobjecttypeIdent, __gong__toRawStringLiteral(specobjecttype.Name)))
			if lastStageVal != "ReqStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "ReqStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", specobjecttypeIdent, __gong__toRawStringLiteral(specobjecttype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", specobjecttypeIdent, __gong__toRawStringLiteral(specobjecttype.Identifier)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", specobjecttypeIdent, __gong__toRawStringLiteral(specobjecttype.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.LastChange = %s", specobjecttypeIdent, __gong__toRawStringLiteral(specobjecttype.LastChange)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsNodeExpanded = %t", specobjecttypeIdent, specobjecttype.IsNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.ShowIdentifier = %t", specobjecttypeIdent, specobjecttype.ShowIdentifier))
			values.WriteString(fmt.Sprintf("\n\t%s.ShowName = %t", specobjecttypeIdent, specobjecttype.ShowName))
			values.WriteString(fmt.Sprintf("\n\t%s.ShowRelations = %t", specobjecttypeIdent, specobjecttype.ShowRelations))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHeading = %t", specobjecttypeIdent, specobjecttype.IsHeading))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", specobjecttypeIdent, __gong__toRawStringLiteral(specobjecttype.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", specobjecttypeIdent, specobjecttype.IsExpanded))
			for _, elem := range specobjecttype.SpecAttributes {
				if lastStagePtr != "ReqStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ReqStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ReqStage), "__models__", "__req__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.SpecAttributes = append(%s.SpecAttributes, %s)", specobjecttypeIdent, specobjecttypeIdent, targetIdent))
			}
		}
	}
	if stage.ReqStage != nil {
		for _, specrelation := range __gong__sortStageSetInstances(stage.ReqStage.SpecRelations, stage.ReqStage.SpecRelation_stagedOrder) {
			if lastStageDecl != "ReqStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "ReqStage"
			}
			specrelationIdent := strings.Replace(specrelation.GongGetIdentifier(stage.ReqStage), "__models__", "__req__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&req.SpecRelation{Name: %s}).Stage(stage.ReqStage)", specrelationIdent, __gong__toRawStringLiteral(specrelation.Name)))
			if lastStageVal != "ReqStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "ReqStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", specrelationIdent, __gong__toRawStringLiteral(specrelation.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", specrelationIdent, __gong__toRawStringLiteral(specrelation.Identifier)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", specrelationIdent, __gong__toRawStringLiteral(specrelation.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.LastChange = %s", specrelationIdent, __gong__toRawStringLiteral(specrelation.LastChange)))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", specrelationIdent, __gong__toRawStringLiteral(specrelation.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", specrelationIdent, specrelation.IsExpanded))
			if specrelation.Type != nil {
				if lastStagePtr != "ReqStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ReqStage"
				}
				targetIdent := strings.Replace(specrelation.Type.GongGetIdentifier(stage.ReqStage), "__models__", "__req__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Type = %s", specrelationIdent, targetIdent))
			}
			if specrelation.Source != nil {
				if lastStagePtr != "ReqStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ReqStage"
				}
				targetIdent := strings.Replace(specrelation.Source.GongGetIdentifier(stage.ReqStage), "__models__", "__req__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Source = %s", specrelationIdent, targetIdent))
			}
			if specrelation.Target != nil {
				if lastStagePtr != "ReqStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ReqStage"
				}
				targetIdent := strings.Replace(specrelation.Target.GongGetIdentifier(stage.ReqStage), "__models__", "__req__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Target = %s", specrelationIdent, targetIdent))
			}
			for _, elem := range specrelation.Values {
				if lastStagePtr != "ReqStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ReqStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ReqStage), "__models__", "__req__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Values = append(%s.Values, %s)", specrelationIdent, specrelationIdent, targetIdent))
			}
		}
	}
	if stage.ReqStage != nil {
		for _, specrelationshape := range __gong__sortStageSetInstances(stage.ReqStage.SpecRelationShapes, stage.ReqStage.SpecRelationShape_stagedOrder) {
			if lastStageDecl != "ReqStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "ReqStage"
			}
			specrelationshapeIdent := strings.Replace(specrelationshape.GongGetIdentifier(stage.ReqStage), "__models__", "__req__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&req.SpecRelationShape{Name: %s}).Stage(stage.ReqStage)", specrelationshapeIdent, __gong__toRawStringLiteral(specrelationshape.Name)))
			if lastStageVal != "ReqStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "ReqStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", specrelationshapeIdent, __gong__toRawStringLiteral(specrelationshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.StartRatio = %f", specrelationshapeIdent, specrelationshape.StartRatio))
			values.WriteString(fmt.Sprintf("\n\t%s.EndRatio = %f", specrelationshapeIdent, specrelationshape.EndRatio))
			if specrelationshape.StartOrientation.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.StartOrientation = req.%s", specrelationshapeIdent, specrelationshape.StartOrientation.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.StartOrientation = \"\"", specrelationshapeIdent))
			}
			if specrelationshape.EndOrientation.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.EndOrientation = req.%s", specrelationshapeIdent, specrelationshape.EndOrientation.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.EndOrientation = \"\"", specrelationshapeIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.CornerOffsetRatio = %f", specrelationshapeIdent, specrelationshape.CornerOffsetRatio))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", specrelationshapeIdent, specrelationshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.IsPresentationOverridden = %t", specrelationshapeIdent, specrelationshape.IsPresentationOverridden))
			values.WriteString(fmt.Sprintf("\n\t%s.Stroke = %s", specrelationshapeIdent, __gong__toRawStringLiteral(specrelationshape.Stroke)))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeWidth = %f", specrelationshapeIdent, specrelationshape.StrokeWidth))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeOpacity = %f", specrelationshapeIdent, specrelationshape.StrokeOpacity))
			values.WriteString(fmt.Sprintf("\n\t%s.StrokeDashArray = %s", specrelationshapeIdent, __gong__toRawStringLiteral(specrelationshape.StrokeDashArray)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontSize = %s", specrelationshapeIdent, __gong__toRawStringLiteral(specrelationshape.FontSize)))
			values.WriteString(fmt.Sprintf("\n\t%s.FontColor = %s", specrelationshapeIdent, __gong__toRawStringLiteral(specrelationshape.FontColor)))
			if specrelationshape.SpecRelation != nil {
				if lastStagePtr != "ReqStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ReqStage"
				}
				targetIdent := strings.Replace(specrelationshape.SpecRelation.GongGetIdentifier(stage.ReqStage), "__models__", "__req__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.SpecRelation = %s", specrelationshapeIdent, targetIdent))
			}
			if specrelationshape.Start != nil {
				if lastStagePtr != "ReqStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ReqStage"
				}
				targetIdent := strings.Replace(specrelationshape.Start.GongGetIdentifier(stage.ReqStage), "__models__", "__req__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Start = %s", specrelationshapeIdent, targetIdent))
			}
			if specrelationshape.End != nil {
				if lastStagePtr != "ReqStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ReqStage"
				}
				targetIdent := strings.Replace(specrelationshape.End.GongGetIdentifier(stage.ReqStage), "__models__", "__req__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.End = %s", specrelationshapeIdent, targetIdent))
			}
		}
	}
	if stage.ReqStage != nil {
		for _, specrelationtype := range __gong__sortStageSetInstances(stage.ReqStage.SpecRelationTypes, stage.ReqStage.SpecRelationType_stagedOrder) {
			if lastStageDecl != "ReqStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "ReqStage"
			}
			specrelationtypeIdent := strings.Replace(specrelationtype.GongGetIdentifier(stage.ReqStage), "__models__", "__req__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&req.SpecRelationType{Name: %s}).Stage(stage.ReqStage)", specrelationtypeIdent, __gong__toRawStringLiteral(specrelationtype.Name)))
			if lastStageVal != "ReqStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "ReqStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", specrelationtypeIdent, __gong__toRawStringLiteral(specrelationtype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", specrelationtypeIdent, __gong__toRawStringLiteral(specrelationtype.Identifier)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", specrelationtypeIdent, __gong__toRawStringLiteral(specrelationtype.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.LastChange = %s", specrelationtypeIdent, __gong__toRawStringLiteral(specrelationtype.LastChange)))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", specrelationtypeIdent, __gong__toRawStringLiteral(specrelationtype.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", specrelationtypeIdent, specrelationtype.IsExpanded))
			for _, elem := range specrelationtype.SpecAttributes {
				if lastStagePtr != "ReqStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ReqStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ReqStage), "__models__", "__req__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.SpecAttributes = append(%s.SpecAttributes, %s)", specrelationtypeIdent, specrelationtypeIdent, targetIdent))
			}
		}
	}
	if stage.ReqStage != nil {
		for _, specification := range __gong__sortStageSetInstances(stage.ReqStage.Specifications, stage.ReqStage.Specification_stagedOrder) {
			if lastStageDecl != "ReqStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "ReqStage"
			}
			specificationIdent := strings.Replace(specification.GongGetIdentifier(stage.ReqStage), "__models__", "__req__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&req.Specification{Name: %s}).Stage(stage.ReqStage)", specificationIdent, __gong__toRawStringLiteral(specification.Name)))
			if lastStageVal != "ReqStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "ReqStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", specificationIdent, __gong__toRawStringLiteral(specification.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", specificationIdent, __gong__toRawStringLiteral(specification.Identifier)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", specificationIdent, __gong__toRawStringLiteral(specification.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.LastChange = %s", specificationIdent, __gong__toRawStringLiteral(specification.LastChange)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsChildrenNodeExpanded = %t", specificationIdent, specification.IsChildrenNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsNodeExpanded = %t", specificationIdent, specification.IsNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsSelected = %t", specificationIdent, specification.IsSelected))
			values.WriteString(fmt.Sprintf("\n\t%s.IsWithHeadingNumbering = %t", specificationIdent, specification.IsWithHeadingNumbering))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", specificationIdent, __gong__toRawStringLiteral(specification.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", specificationIdent, specification.IsExpanded))
			if specification.Type != nil {
				if lastStagePtr != "ReqStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ReqStage"
				}
				targetIdent := strings.Replace(specification.Type.GongGetIdentifier(stage.ReqStage), "__models__", "__req__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Type = %s", specificationIdent, targetIdent))
			}
			for _, elem := range specification.Children {
				if lastStagePtr != "ReqStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ReqStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ReqStage), "__models__", "__req__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Children = append(%s.Children, %s)", specificationIdent, specificationIdent, targetIdent))
			}
			for _, elem := range specification.Values {
				if lastStagePtr != "ReqStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ReqStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ReqStage), "__models__", "__req__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Values = append(%s.Values, %s)", specificationIdent, specificationIdent, targetIdent))
			}
			for _, elem := range specification.ChildrenWhoseNodeIsExpanded {
				if lastStagePtr != "ReqStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ReqStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ReqStage), "__models__", "__req__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ChildrenWhoseNodeIsExpanded = append(%s.ChildrenWhoseNodeIsExpanded, %s)", specificationIdent, specificationIdent, targetIdent))
			}
		}
	}
	if stage.ReqStage != nil {
		for _, specificationtype := range __gong__sortStageSetInstances(stage.ReqStage.SpecificationTypes, stage.ReqStage.SpecificationType_stagedOrder) {
			if lastStageDecl != "ReqStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "ReqStage"
			}
			specificationtypeIdent := strings.Replace(specificationtype.GongGetIdentifier(stage.ReqStage), "__models__", "__req__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&req.SpecificationType{Name: %s}).Stage(stage.ReqStage)", specificationtypeIdent, __gong__toRawStringLiteral(specificationtype.Name)))
			if lastStageVal != "ReqStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "ReqStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", specificationtypeIdent, __gong__toRawStringLiteral(specificationtype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", specificationtypeIdent, __gong__toRawStringLiteral(specificationtype.Identifier)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", specificationtypeIdent, __gong__toRawStringLiteral(specificationtype.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.LastChange = %s", specificationtypeIdent, __gong__toRawStringLiteral(specificationtype.LastChange)))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", specificationtypeIdent, __gong__toRawStringLiteral(specificationtype.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", specificationtypeIdent, specificationtype.IsExpanded))
			for _, elem := range specificationtype.SpecAttributes {
				if lastStagePtr != "ReqStage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "ReqStage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ReqStage), "__models__", "__req__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.SpecAttributes = append(%s.SpecAttributes, %s)", specificationtypeIdent, specificationtypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, architecturalallocation := range __gong__sortStageSetInstances(stage.ArchitecturalAllocations, stage.ArchitecturalAllocation_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			architecturalallocationIdent := architecturalallocation.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.ArchitecturalAllocation{Name: %s}).Stage(stage)", architecturalallocationIdent, __gong__toRawStringLiteral(architecturalallocation.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", architecturalallocationIdent, __gong__toRawStringLiteral(architecturalallocation.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Subsystem = %s", architecturalallocationIdent, __gong__toRawStringLiteral(architecturalallocation.Subsystem)))
			values.WriteString(fmt.Sprintf("\n\t%s.Rationale = %s", architecturalallocationIdent, __gong__toRawStringLiteral(architecturalallocation.Rationale)))
			if architecturalallocation.Requirement != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := strings.Replace(architecturalallocation.Requirement.GongGetIdentifier(stage.ReqStage), "__models__", "__req__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Requirement = %s", architecturalallocationIdent, targetIdent))
				pointers.WriteString(fmt.Sprintf("\n\t%s.IF_to_allocations = append(%s.IF_to_allocations, %s)", targetIdent, targetIdent, architecturalallocationIdent))
			}
		}
	}
	if stage != nil {
		for _, verificationcase := range __gong__sortStageSetInstances(stage.VerificationCases, stage.VerificationCase_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			verificationcaseIdent := verificationcase.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.VerificationCase{Name: %s}).Stage(stage)", verificationcaseIdent, __gong__toRawStringLiteral(verificationcase.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", verificationcaseIdent, __gong__toRawStringLiteral(verificationcase.Name)))
			if verificationcase.Method.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.Method = models.%s", verificationcaseIdent, verificationcase.Method.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.Method = \"\"", verificationcaseIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Procedure = %s", verificationcaseIdent, __gong__toRawStringLiteral(verificationcase.Procedure)))
			for _, elem := range verificationcase.VerifiedRequirements {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage.ReqStage), "__models__", "__req__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.VerifiedRequirements = append(%s.VerifiedRequirements, %s)", verificationcaseIdent, verificationcaseIdent, targetIdent))
				pointers.WriteString(fmt.Sprintf("\n\t%s.IF_to_verifications = append(%s.IF_to_verifications, %s)", targetIdent, targetIdent, verificationcaseIdent))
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
go run github.com/fullstack-lang/gong/dsm/req/trace/go/models/probe/cmd/probe@%s stage.go
*/
package %s

import (
	"slices"
	"time"

	"github.com/fullstack-lang/gong/dsm/req/trace/go/models"
	req "github.com/fullstack-lang/gong/dsm/req/go/models"%s
)

var (
	_ time.Time
	_ = slices.Index[[]int, int]

	_ *models.Stage
	_ *req.Stage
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

	if modelsPackageName != "" && modelsPackageName != "github.com/fullstack-lang/gong/dsm/req/trace/go/models" {
		res = strings.ReplaceAll(res, "\"github.com/fullstack-lang/gong/dsm/req/trace/go/models\"", fmt.Sprintf("%q", modelsPackageName))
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
	ident := gong_runtime.FormatExportIdentifier("trace", inst.GongGetGongstructName(), inst.GongGetOrder(stage))
	stage.SetInstanceExportIdent(inst, ident)
	return ident
}

// MarshallOwnDirectory marshals only this stage's own file (stage_trace.go) into dirPath
// and returns external persistence data import paths -> sourceDirs referenced by this stage.
func (stage *Stage) MarshallOwnDirectory(dirPath string) (map[string]string, error) {
	if err := os.MkdirAll(dirPath, 0755); err != nil {
		return nil, err
	}
	stageFilePath := filepath.Join(dirPath, "stage_trace.go")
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

	forced_ReqStage := make(map[any]bool)
	if stage.ReqStage != nil {
		stage.ReqStage.SetForcedExportInstances(forced_ReqStage)
		defer stage.ReqStage.SetForcedExportInstances(nil)
	}

	if stage.ReqStage != nil {
		subFile := filepath.Join(dirPath, stage.ReqStage.GetDirStageFileName())
		_, statErr := os.Stat(subFile)
		if stage.ReqStage.HasLocalInstances() || len(stage.ReqStage.GetKnownExportsMap()) > 0 || statErr == nil {
			subImports, errSub := stage.ReqStage.MarshallOwnDirectory(dirPath)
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
	managedFiles["stage_trace.go"] = true
	if stage.ReqStage != nil {
		managedFiles[stage.ReqStage.GetDirStageFileName()] = true
	}

	keepRefs := gong_runtime.CollectReferencedExportIdentsInDir(dirPath, managedFiles)
	stage.GongCompactForSquash(make(map[any]bool), keepRefs)

	stage.SetSuppressTombstones(true, keepRefs)
	defer stage.SetSuppressTombstones(false, nil)
	if stage.ReqStage != nil {
		stage.ReqStage.SetSuppressTombstones(true, keepRefs)
		defer stage.ReqStage.SetSuppressTombstones(false, nil)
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
	managedFiles["stage_trace.go"] = true
	if stage.ReqStage != nil {
		managedFiles[stage.ReqStage.GetDirStageFileName()] = true
	}

	keepRefs := gong_runtime.CollectReferencedExportIdentsInFiles(existingFiles, managedFiles)
	stage.GongCompactForSquash(make(map[any]bool), keepRefs)

	stage.SetSuppressTombstones(true, keepRefs)
	defer stage.SetSuppressTombstones(false, nil)
	if stage.ReqStage != nil {
		stage.ReqStage.SetSuppressTombstones(true, keepRefs)
		defer stage.ReqStage.SetSuppressTombstones(false, nil)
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
	return "stage_trace.go"
}

// MarshallDirectoryFiles marshals the stage (and coordinated sub-stages) in memory as directory files
// (stage_trace.go, sub-stage files, and optionally go.mod), suitable for both native and WASM bridges.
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

	forced_ReqStage := make(map[any]bool)
	if stage.ReqStage != nil {
		stage.ReqStage.SetForcedExportInstances(forced_ReqStage)
		defer stage.ReqStage.SetForcedExportInstances(nil)
	}

	if stage.ReqStage != nil {
		if stage.ReqStage.HasLocalInstances() || len(stage.ReqStage.GetKnownExportsMap()) > 0 {
			subCode, subImports, errSub := stage.ReqStage.MarshallOwnDirectoryCode("data", nil)
			if errSub != nil {
				return nil, errSub
			}
			files[stage.ReqStage.GetDirStageFileName()] = []byte(subCode)
			for impP, srcD := range subImports {
				collectExtImportMod(impP, srcD)
			}
		}
	}
	code, ownImports, err := stage.MarshallOwnDirectoryCode("data", nil)
	if err != nil {
		return nil, err
	}
	files["stage_trace.go"] = []byte(code)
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
// suitable for directory-based module persistence (exposing StageTrace).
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
		for _, ev := range gong_runtime.ScanBytesExportedVars("stage_trace.go", existingFileBytes) {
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
		for _, architecturalallocation := range __gong__sortStageSetInstances(stage.ArchitecturalAllocations, stage.ArchitecturalAllocation_stagedOrder) {
			if stage.IsExternalInstance(architecturalallocation) {
				continue
			}
			architecturalallocationIdent := strings.Replace(architecturalallocation.GongGetIdentifier(stage), "__models__", "__trace__", 1)
			isInstExported := true
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(architecturalallocation)
				stage.RecordKnownExport(expIdent, "ArchitecturalAllocation", architecturalallocation.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &trace.ArchitecturalAllocation{Name: %s}", expIdent, __gong__toRawStringLiteral(architecturalallocation.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", architecturalallocationIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&trace.ArchitecturalAllocation{Name: %s}).Stage(stage)", architecturalallocationIdent, __gong__toRawStringLiteral(architecturalallocation.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", architecturalallocationIdent, __gong__toRawStringLiteral(architecturalallocation.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Subsystem = %s", architecturalallocationIdent, __gong__toRawStringLiteral(architecturalallocation.Subsystem)))
			values.WriteString(fmt.Sprintf("\n\t%s.Rationale = %s", architecturalallocationIdent, __gong__toRawStringLiteral(architecturalallocation.Rationale)))
			if architecturalallocation.Requirement != nil {
				if stage.ReqStage != nil {
					if extRef, isExt := stage.ReqStage.GetExternalExport(architecturalallocation.Requirement); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.ReqStage.GongGetExportIdentifier(architecturalallocation.Requirement)
					pointers.WriteString(fmt.Sprintf("\n\t%s.Requirement = %s", architecturalallocationIdent, targetIdent))
					pointers.WriteString(fmt.Sprintf("\n\tif %s != nil {\n\t\t%s.IF_to_allocations = append(%s.IF_to_allocations, %s)\n\t}", targetIdent, targetIdent, targetIdent, architecturalallocationIdent))
				}
			}
		}
	}
	if stage != nil {
		for _, verificationcase := range __gong__sortStageSetInstances(stage.VerificationCases, stage.VerificationCase_stagedOrder) {
			if stage.IsExternalInstance(verificationcase) {
				continue
			}
			verificationcaseIdent := strings.Replace(verificationcase.GongGetIdentifier(stage), "__models__", "__trace__", 1)
			isInstExported := true
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(verificationcase)
				stage.RecordKnownExport(expIdent, "VerificationCase", verificationcase.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &trace.VerificationCase{Name: %s}", expIdent, __gong__toRawStringLiteral(verificationcase.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", verificationcaseIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&trace.VerificationCase{Name: %s}).Stage(stage)", verificationcaseIdent, __gong__toRawStringLiteral(verificationcase.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", verificationcaseIdent, __gong__toRawStringLiteral(verificationcase.Name)))
			if verificationcase.Method.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.Method = trace.%s", verificationcaseIdent, verificationcase.Method.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.Method = \"\"", verificationcaseIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Procedure = %s", verificationcaseIdent, __gong__toRawStringLiteral(verificationcase.Procedure)))
			for _, elem := range verificationcase.VerifiedRequirements {
				if elem == nil {
					continue
				}
				if stage.ReqStage != nil {
					if extRef, isExt := stage.ReqStage.GetExternalExport(elem); isExt {
						extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					}
					targetIdent := stage.ReqStage.GongGetExportIdentifier(elem)
					pointers.WriteString(fmt.Sprintf("\n\t%s.VerifiedRequirements = append(%s.VerifiedRequirements, %s)", verificationcaseIdent, verificationcaseIdent, targetIdent))
					pointers.WriteString(fmt.Sprintf("\n\tif %s != nil {\n\t\t%s.IF_to_verifications = append(%s.IF_to_verifications, %s)\n\t}", targetIdent, targetIdent, targetIdent, verificationcaseIdent))
				}
			}
		}
	}
	validLocalStructs := map[string]bool{"ArchitecturalAllocation": true, "VerificationCase": true}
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
			exportedVars.WriteString(fmt.Sprintf("\n// Deprecated: unstaged\nvar %s *trace.%s = nil", ke.ExportIdent, ke.StructName))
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

	trace "github.com/fullstack-lang/gong/dsm/req/trace/go/models"
	req "github.com/fullstack-lang/gong/dsm/req/go/models"%s%s
)

var (
	_ time.Time
	_ = slices.Index[[]int, int]

	_ *trace.Stage
	_ *req.Stage
)%s%s

// StageTrace stages objects into stage
func StageTrace(stage *trace.Stage) {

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
func (architecturalallocation *ArchitecturalAllocation) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := architecturalallocation.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", architecturalallocation.Name)
	case "Subsystem":
		res = __gong__marshallString(ident, "Subsystem", architecturalallocation.Subsystem)
	case "Rationale":
		res = __gong__marshallString(ident, "Rationale", architecturalallocation.Rationale)

	default:
		log.Panicf("Unknown field %s for Gongstruct ArchitecturalAllocation", fieldName)
	}
	return
}

func (verificationcase *VerificationCase) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := verificationcase.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", verificationcase.Name)
	case "Method":
		res = __gong__marshallEnumString(ident, "Method", verificationcase.Method.ToCodeString())
	case "Procedure":
		res = __gong__marshallString(ident, "Procedure", verificationcase.Procedure)

	default:
		log.Panicf("Unknown field %s for Gongstruct VerificationCase", fieldName)
	}
	return
}

// insertion point for marshall all fields methods
func (architecturalallocation *ArchitecturalAllocation) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(architecturalallocation.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(architecturalallocation.GongMarshallField(stage, "Subsystem"))
		initializerStatements.WriteString(architecturalallocation.GongMarshallField(stage, "Rationale"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (verificationcase *VerificationCase) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(verificationcase.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(verificationcase.GongMarshallField(stage, "Method"))
		initializerStatements.WriteString(verificationcase.GongMarshallField(stage, "Procedure"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
