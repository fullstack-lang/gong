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
	modelsPackageName := "github.com/fullstack-lang/gong/dsm/req/go/models"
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
		for _, attributedefinition := range __gong__sortStageSetInstances(stage.AttributeDefinitions, stage.AttributeDefinition_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			attributedefinitionIdent := attributedefinition.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.AttributeDefinition{Name: %s}).Stage(stage)", attributedefinitionIdent, __gong__toRawStringLiteral(attributedefinition.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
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
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := attributedefinition.Datatype.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Datatype = %s", attributedefinitionIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, attributevalue := range __gong__sortStageSetInstances(stage.AttributeValues, stage.AttributeValue_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			attributevalueIdent := attributevalue.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.AttributeValue{Name: %s}).Stage(stage)", attributevalueIdent, __gong__toRawStringLiteral(attributevalue.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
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
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := attributevalue.Definition.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Definition = %s", attributevalueIdent, targetIdent))
			}
			for _, elem := range attributevalue.EnumValues {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.EnumValues = append(%s.EnumValues, %s)", attributevalueIdent, attributevalueIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, datatypedefinition := range __gong__sortStageSetInstances(stage.DatatypeDefinitions, stage.DatatypeDefinition_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			datatypedefinitionIdent := datatypedefinition.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.DatatypeDefinition{Name: %s}).Stage(stage)", datatypedefinitionIdent, __gong__toRawStringLiteral(datatypedefinition.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", datatypedefinitionIdent, __gong__toRawStringLiteral(datatypedefinition.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", datatypedefinitionIdent, __gong__toRawStringLiteral(datatypedefinition.Identifier)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", datatypedefinitionIdent, __gong__toRawStringLiteral(datatypedefinition.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.LastChange = %s", datatypedefinitionIdent, __gong__toRawStringLiteral(datatypedefinition.LastChange)))
			if datatypedefinition.Kind.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.Kind = models.%s", datatypedefinitionIdent, datatypedefinition.Kind.ToCodeString()))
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
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.SpecifiedValues = append(%s.SpecifiedValues, %s)", datatypedefinitionIdent, datatypedefinitionIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, diagramreq := range __gong__sortStageSetInstances(stage.DiagramReqs, stage.DiagramReq_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			diagramreqIdent := diagramreq.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.DiagramReq{Name: %s}).Stage(stage)", diagramreqIdent, __gong__toRawStringLiteral(diagramreq.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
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
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.SpecObjects = append(%s.SpecObjects, %s)", diagramreqIdent, diagramreqIdent, targetIdent))
			}
			for _, elem := range diagramreq.SpecObject_Shapes {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.SpecObject_Shapes = append(%s.SpecObject_Shapes, %s)", diagramreqIdent, diagramreqIdent, targetIdent))
			}
			for _, elem := range diagramreq.SpecRelations {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.SpecRelations = append(%s.SpecRelations, %s)", diagramreqIdent, diagramreqIdent, targetIdent))
			}
			for _, elem := range diagramreq.SpecRelation_Shapes {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.SpecRelation_Shapes = append(%s.SpecRelation_Shapes, %s)", diagramreqIdent, diagramreqIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, enumvalue := range __gong__sortStageSetInstances(stage.EnumValues, stage.EnumValue_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			enumvalueIdent := enumvalue.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.EnumValue{Name: %s}).Stage(stage)", enumvalueIdent, __gong__toRawStringLiteral(enumvalue.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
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
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.SubLibraries = append(%s.SubLibraries, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.DatatypeDefinitions {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.DatatypeDefinitions = append(%s.DatatypeDefinitions, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.SpecObjectTypes {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.SpecObjectTypes = append(%s.SpecObjectTypes, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.SpecificationTypes {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.SpecificationTypes = append(%s.SpecificationTypes, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.SpecRelationTypes {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.SpecRelationTypes = append(%s.SpecRelationTypes, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.SpecObjects {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.SpecObjects = append(%s.SpecObjects, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.SpecRelations {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.SpecRelations = append(%s.SpecRelations, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.Specifications {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Specifications = append(%s.Specifications, %s)", libraryIdent, libraryIdent, targetIdent))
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
			for _, elem := range library.SpecificationsWhoseNodeIsExpanded {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.SpecificationsWhoseNodeIsExpanded = append(%s.SpecificationsWhoseNodeIsExpanded, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.SpecObjectsWhoseNodeIsExpanded {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.SpecObjectsWhoseNodeIsExpanded = append(%s.SpecObjectsWhoseNodeIsExpanded, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.SpecRelationsWhoseNodeIsExpanded {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.SpecRelationsWhoseNodeIsExpanded = append(%s.SpecRelationsWhoseNodeIsExpanded, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.SpecObjectTypesNodeExpanded {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.SpecObjectTypesNodeExpanded = append(%s.SpecObjectTypesNodeExpanded, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.SpecificationTypesExpanded {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.SpecificationTypesExpanded = append(%s.SpecificationTypesExpanded, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.SpecRelationTypesNodeExpanded {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.SpecRelationTypesNodeExpanded = append(%s.SpecRelationTypesNodeExpanded, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.DatatypesWhoseNodeIsExpanded {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.DatatypesWhoseNodeIsExpanded = append(%s.DatatypesWhoseNodeIsExpanded, %s)", libraryIdent, libraryIdent, targetIdent))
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
		for _, spechierarchy := range __gong__sortStageSetInstances(stage.SpecHierarchys, stage.SpecHierarchy_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			spechierarchyIdent := spechierarchy.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.SpecHierarchy{Name: %s}).Stage(stage)", spechierarchyIdent, __gong__toRawStringLiteral(spechierarchy.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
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
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := spechierarchy.Object.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Object = %s", spechierarchyIdent, targetIdent))
			}
			for _, elem := range spechierarchy.Children {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Children = append(%s.Children, %s)", spechierarchyIdent, spechierarchyIdent, targetIdent))
			}
			for _, elem := range spechierarchy.ChildrenWhoseNodeIsExpanded {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ChildrenWhoseNodeIsExpanded = append(%s.ChildrenWhoseNodeIsExpanded, %s)", spechierarchyIdent, spechierarchyIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, specobject := range __gong__sortStageSetInstances(stage.SpecObjects, stage.SpecObject_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			specobjectIdent := specobject.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.SpecObject{Name: %s}).Stage(stage)", specobjectIdent, __gong__toRawStringLiteral(specobject.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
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
				values.WriteString(fmt.Sprintf("\n\t%s.LayoutDirection = models.%s", specobjectIdent, specobject.LayoutDirection.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.LayoutDirection = 0", specobjectIdent))
			}
			if specobject.Type != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := specobject.Type.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Type = %s", specobjectIdent, targetIdent))
			}
			for _, elem := range specobject.Values {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Values = append(%s.Values, %s)", specobjectIdent, specobjectIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, specobjectshape := range __gong__sortStageSetInstances(stage.SpecObjectShapes, stage.SpecObjectShape_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			specobjectshapeIdent := specobjectshape.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.SpecObjectShape{Name: %s}).Stage(stage)", specobjectshapeIdent, __gong__toRawStringLiteral(specobjectshape.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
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
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := specobjectshape.SpecObject.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.SpecObject = %s", specobjectshapeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, specobjecttype := range __gong__sortStageSetInstances(stage.SpecObjectTypes, stage.SpecObjectType_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			specobjecttypeIdent := specobjecttype.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.SpecObjectType{Name: %s}).Stage(stage)", specobjecttypeIdent, __gong__toRawStringLiteral(specobjecttype.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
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
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.SpecAttributes = append(%s.SpecAttributes, %s)", specobjecttypeIdent, specobjecttypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, specrelation := range __gong__sortStageSetInstances(stage.SpecRelations, stage.SpecRelation_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			specrelationIdent := specrelation.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.SpecRelation{Name: %s}).Stage(stage)", specrelationIdent, __gong__toRawStringLiteral(specrelation.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", specrelationIdent, __gong__toRawStringLiteral(specrelation.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", specrelationIdent, __gong__toRawStringLiteral(specrelation.Identifier)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", specrelationIdent, __gong__toRawStringLiteral(specrelation.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.LastChange = %s", specrelationIdent, __gong__toRawStringLiteral(specrelation.LastChange)))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", specrelationIdent, __gong__toRawStringLiteral(specrelation.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", specrelationIdent, specrelation.IsExpanded))
			if specrelation.Type != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := specrelation.Type.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Type = %s", specrelationIdent, targetIdent))
			}
			if specrelation.Source != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := specrelation.Source.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Source = %s", specrelationIdent, targetIdent))
			}
			if specrelation.Target != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := specrelation.Target.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Target = %s", specrelationIdent, targetIdent))
			}
			for _, elem := range specrelation.Values {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Values = append(%s.Values, %s)", specrelationIdent, specrelationIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, specrelationshape := range __gong__sortStageSetInstances(stage.SpecRelationShapes, stage.SpecRelationShape_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			specrelationshapeIdent := specrelationshape.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.SpecRelationShape{Name: %s}).Stage(stage)", specrelationshapeIdent, __gong__toRawStringLiteral(specrelationshape.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", specrelationshapeIdent, __gong__toRawStringLiteral(specrelationshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.StartRatio = %f", specrelationshapeIdent, specrelationshape.StartRatio))
			values.WriteString(fmt.Sprintf("\n\t%s.EndRatio = %f", specrelationshapeIdent, specrelationshape.EndRatio))
			if specrelationshape.StartOrientation.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.StartOrientation = models.%s", specrelationshapeIdent, specrelationshape.StartOrientation.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.StartOrientation = \"\"", specrelationshapeIdent))
			}
			if specrelationshape.EndOrientation.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.EndOrientation = models.%s", specrelationshapeIdent, specrelationshape.EndOrientation.ToCodeString()))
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
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := specrelationshape.SpecRelation.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.SpecRelation = %s", specrelationshapeIdent, targetIdent))
			}
			if specrelationshape.Start != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := specrelationshape.Start.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Start = %s", specrelationshapeIdent, targetIdent))
			}
			if specrelationshape.End != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := specrelationshape.End.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.End = %s", specrelationshapeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, specrelationtype := range __gong__sortStageSetInstances(stage.SpecRelationTypes, stage.SpecRelationType_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			specrelationtypeIdent := specrelationtype.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.SpecRelationType{Name: %s}).Stage(stage)", specrelationtypeIdent, __gong__toRawStringLiteral(specrelationtype.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", specrelationtypeIdent, __gong__toRawStringLiteral(specrelationtype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", specrelationtypeIdent, __gong__toRawStringLiteral(specrelationtype.Identifier)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", specrelationtypeIdent, __gong__toRawStringLiteral(specrelationtype.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.LastChange = %s", specrelationtypeIdent, __gong__toRawStringLiteral(specrelationtype.LastChange)))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", specrelationtypeIdent, __gong__toRawStringLiteral(specrelationtype.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", specrelationtypeIdent, specrelationtype.IsExpanded))
			for _, elem := range specrelationtype.SpecAttributes {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.SpecAttributes = append(%s.SpecAttributes, %s)", specrelationtypeIdent, specrelationtypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, specification := range __gong__sortStageSetInstances(stage.Specifications, stage.Specification_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			specificationIdent := specification.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.Specification{Name: %s}).Stage(stage)", specificationIdent, __gong__toRawStringLiteral(specification.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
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
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := specification.Type.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Type = %s", specificationIdent, targetIdent))
			}
			for _, elem := range specification.Children {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Children = append(%s.Children, %s)", specificationIdent, specificationIdent, targetIdent))
			}
			for _, elem := range specification.Values {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Values = append(%s.Values, %s)", specificationIdent, specificationIdent, targetIdent))
			}
			for _, elem := range specification.ChildrenWhoseNodeIsExpanded {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ChildrenWhoseNodeIsExpanded = append(%s.ChildrenWhoseNodeIsExpanded, %s)", specificationIdent, specificationIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, specificationtype := range __gong__sortStageSetInstances(stage.SpecificationTypes, stage.SpecificationType_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			specificationtypeIdent := specificationtype.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.SpecificationType{Name: %s}).Stage(stage)", specificationtypeIdent, __gong__toRawStringLiteral(specificationtype.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", specificationtypeIdent, __gong__toRawStringLiteral(specificationtype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", specificationtypeIdent, __gong__toRawStringLiteral(specificationtype.Identifier)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", specificationtypeIdent, __gong__toRawStringLiteral(specificationtype.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.LastChange = %s", specificationtypeIdent, __gong__toRawStringLiteral(specificationtype.LastChange)))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", specificationtypeIdent, __gong__toRawStringLiteral(specificationtype.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", specificationtypeIdent, specificationtype.IsExpanded))
			for _, elem := range specificationtype.SpecAttributes {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.SpecAttributes = append(%s.SpecAttributes, %s)", specificationtypeIdent, specificationtypeIdent, targetIdent))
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
go run github.com/fullstack-lang/gong/dsm/req/go/models/probe/cmd/probe@%s stage.go
*/
package %s

import (
	"slices"
	"time"

	"github.com/fullstack-lang/gong/dsm/req/go/models"%s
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

	if modelsPackageName != "" && modelsPackageName != "github.com/fullstack-lang/gong/dsm/req/go/models" {
		res = strings.ReplaceAll(res, "\"github.com/fullstack-lang/gong/dsm/req/go/models\"", fmt.Sprintf("%q", modelsPackageName))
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
	ident := gong_runtime.FormatExportIdentifier("req", inst.GongGetGongstructName(), inst.GongGetOrder(stage))
	stage.SetInstanceExportIdent(inst, ident)
	return ident
}

// MarshallOwnDirectory marshals only this stage's own file (stage_req.go) into dirPath
// and returns external persistence data import paths -> sourceDirs referenced by this stage.
func (stage *Stage) MarshallOwnDirectory(dirPath string) (map[string]string, error) {
	if err := os.MkdirAll(dirPath, 0755); err != nil {
		return nil, err
	}
	stageFilePath := filepath.Join(dirPath, "stage_req.go")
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
	managedFiles["stage_req.go"] = true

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
	managedFiles["stage_req.go"] = true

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
	return "stage_req.go"
}

// MarshallDirectoryFiles marshals the stage (and coordinated sub-stages) in memory as directory files
// (stage_req.go, sub-stage files, and optionally go.mod), suitable for both native and WASM bridges.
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
	files["stage_req.go"] = []byte(code)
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
// suitable for directory-based module persistence (exposing StageReq).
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
		for _, ev := range gong_runtime.ScanBytesExportedVars("stage_req.go", existingFileBytes) {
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
		for _, attributedefinition := range __gong__sortStageSetInstances(stage.AttributeDefinitions, stage.AttributeDefinition_stagedOrder) {
			if stage.IsExternalInstance(attributedefinition) {
				continue
			}
			attributedefinitionIdent := strings.Replace(attributedefinition.GongGetIdentifier(stage), "__models__", "__req__", 1)
			isInstExported := true
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(attributedefinition)
				stage.RecordKnownExport(expIdent, "AttributeDefinition", attributedefinition.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &req.AttributeDefinition{Name: %s}", expIdent, __gong__toRawStringLiteral(attributedefinition.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", attributedefinitionIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&req.AttributeDefinition{Name: %s}).Stage(stage)", attributedefinitionIdent, __gong__toRawStringLiteral(attributedefinition.Name)))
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
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(attributedefinition.Datatype); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(attributedefinition.Datatype)
				} else {
					targetIdent = strings.Replace(attributedefinition.Datatype.GongGetIdentifier(stage), "__models__", "__req__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Datatype = %s", attributedefinitionIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, attributevalue := range __gong__sortStageSetInstances(stage.AttributeValues, stage.AttributeValue_stagedOrder) {
			if stage.IsExternalInstance(attributevalue) {
				continue
			}
			attributevalueIdent := strings.Replace(attributevalue.GongGetIdentifier(stage), "__models__", "__req__", 1)
			isInstExported := stage.IsForcedExportInstance(attributevalue)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(attributevalue)
				stage.RecordKnownExport(expIdent, "AttributeValue", attributevalue.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &req.AttributeValue{Name: %s}", expIdent, __gong__toRawStringLiteral(attributevalue.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", attributevalueIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&req.AttributeValue{Name: %s}).Stage(stage)", attributevalueIdent, __gong__toRawStringLiteral(attributevalue.Name)))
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
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(attributevalue.Definition); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(attributevalue.Definition)
				} else {
					targetIdent = strings.Replace(attributevalue.Definition.GongGetIdentifier(stage), "__models__", "__req__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Definition = %s", attributevalueIdent, targetIdent))
			}
			for _, elem := range attributevalue.EnumValues {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__req__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.EnumValues = append(%s.EnumValues, %s)", attributevalueIdent, attributevalueIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, datatypedefinition := range __gong__sortStageSetInstances(stage.DatatypeDefinitions, stage.DatatypeDefinition_stagedOrder) {
			if stage.IsExternalInstance(datatypedefinition) {
				continue
			}
			datatypedefinitionIdent := strings.Replace(datatypedefinition.GongGetIdentifier(stage), "__models__", "__req__", 1)
			isInstExported := true
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(datatypedefinition)
				stage.RecordKnownExport(expIdent, "DatatypeDefinition", datatypedefinition.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &req.DatatypeDefinition{Name: %s}", expIdent, __gong__toRawStringLiteral(datatypedefinition.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", datatypedefinitionIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&req.DatatypeDefinition{Name: %s}).Stage(stage)", datatypedefinitionIdent, __gong__toRawStringLiteral(datatypedefinition.Name)))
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
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__req__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.SpecifiedValues = append(%s.SpecifiedValues, %s)", datatypedefinitionIdent, datatypedefinitionIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, diagramreq := range __gong__sortStageSetInstances(stage.DiagramReqs, stage.DiagramReq_stagedOrder) {
			if stage.IsExternalInstance(diagramreq) {
				continue
			}
			diagramreqIdent := strings.Replace(diagramreq.GongGetIdentifier(stage), "__models__", "__req__", 1)
			isInstExported := stage.IsForcedExportInstance(diagramreq)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(diagramreq)
				stage.RecordKnownExport(expIdent, "DiagramReq", diagramreq.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &req.DiagramReq{Name: %s}", expIdent, __gong__toRawStringLiteral(diagramreq.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", diagramreqIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&req.DiagramReq{Name: %s}).Stage(stage)", diagramreqIdent, __gong__toRawStringLiteral(diagramreq.Name)))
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
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__req__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.SpecObjects = append(%s.SpecObjects, %s)", diagramreqIdent, diagramreqIdent, targetIdent))
			}
			for _, elem := range diagramreq.SpecObject_Shapes {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__req__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.SpecObject_Shapes = append(%s.SpecObject_Shapes, %s)", diagramreqIdent, diagramreqIdent, targetIdent))
			}
			for _, elem := range diagramreq.SpecRelations {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__req__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.SpecRelations = append(%s.SpecRelations, %s)", diagramreqIdent, diagramreqIdent, targetIdent))
			}
			for _, elem := range diagramreq.SpecRelation_Shapes {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__req__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.SpecRelation_Shapes = append(%s.SpecRelation_Shapes, %s)", diagramreqIdent, diagramreqIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, enumvalue := range __gong__sortStageSetInstances(stage.EnumValues, stage.EnumValue_stagedOrder) {
			if stage.IsExternalInstance(enumvalue) {
				continue
			}
			enumvalueIdent := strings.Replace(enumvalue.GongGetIdentifier(stage), "__models__", "__req__", 1)
			isInstExported := true
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(enumvalue)
				stage.RecordKnownExport(expIdent, "EnumValue", enumvalue.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &req.EnumValue{Name: %s}", expIdent, __gong__toRawStringLiteral(enumvalue.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", enumvalueIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&req.EnumValue{Name: %s}).Stage(stage)", enumvalueIdent, __gong__toRawStringLiteral(enumvalue.Name)))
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
	if stage != nil {
		for _, library := range __gong__sortStageSetInstances(stage.Librarys, stage.Library_stagedOrder) {
			if stage.IsExternalInstance(library) {
				continue
			}
			libraryIdent := strings.Replace(library.GongGetIdentifier(stage), "__models__", "__req__", 1)
			isInstExported := stage.IsForcedExportInstance(library)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(library)
				stage.RecordKnownExport(expIdent, "Library", library.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &req.Library{Name: %s}", expIdent, __gong__toRawStringLiteral(library.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", libraryIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&req.Library{Name: %s}).Stage(stage)", libraryIdent, __gong__toRawStringLiteral(library.Name)))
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
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__req__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.SubLibraries = append(%s.SubLibraries, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.DatatypeDefinitions {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__req__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.DatatypeDefinitions = append(%s.DatatypeDefinitions, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.SpecObjectTypes {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__req__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.SpecObjectTypes = append(%s.SpecObjectTypes, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.SpecificationTypes {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__req__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.SpecificationTypes = append(%s.SpecificationTypes, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.SpecRelationTypes {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__req__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.SpecRelationTypes = append(%s.SpecRelationTypes, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.SpecObjects {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__req__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.SpecObjects = append(%s.SpecObjects, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.SpecRelations {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__req__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.SpecRelations = append(%s.SpecRelations, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.Specifications {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__req__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Specifications = append(%s.Specifications, %s)", libraryIdent, libraryIdent, targetIdent))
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
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__req__", 1)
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
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__req__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.SubLibrariesWhoseNodeIsExpanded = append(%s.SubLibrariesWhoseNodeIsExpanded, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.SpecificationsWhoseNodeIsExpanded {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__req__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.SpecificationsWhoseNodeIsExpanded = append(%s.SpecificationsWhoseNodeIsExpanded, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.SpecObjectsWhoseNodeIsExpanded {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__req__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.SpecObjectsWhoseNodeIsExpanded = append(%s.SpecObjectsWhoseNodeIsExpanded, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.SpecRelationsWhoseNodeIsExpanded {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__req__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.SpecRelationsWhoseNodeIsExpanded = append(%s.SpecRelationsWhoseNodeIsExpanded, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.SpecObjectTypesNodeExpanded {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__req__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.SpecObjectTypesNodeExpanded = append(%s.SpecObjectTypesNodeExpanded, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.SpecificationTypesExpanded {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__req__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.SpecificationTypesExpanded = append(%s.SpecificationTypesExpanded, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.SpecRelationTypesNodeExpanded {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__req__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.SpecRelationTypesNodeExpanded = append(%s.SpecRelationTypesNodeExpanded, %s)", libraryIdent, libraryIdent, targetIdent))
			}
			for _, elem := range library.DatatypesWhoseNodeIsExpanded {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__req__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.DatatypesWhoseNodeIsExpanded = append(%s.DatatypesWhoseNodeIsExpanded, %s)", libraryIdent, libraryIdent, targetIdent))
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
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__req__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.DiagramsWhoseNodeIsExpanded = append(%s.DiagramsWhoseNodeIsExpanded, %s)", libraryIdent, libraryIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, spechierarchy := range __gong__sortStageSetInstances(stage.SpecHierarchys, stage.SpecHierarchy_stagedOrder) {
			if stage.IsExternalInstance(spechierarchy) {
				continue
			}
			spechierarchyIdent := strings.Replace(spechierarchy.GongGetIdentifier(stage), "__models__", "__req__", 1)
			isInstExported := true
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(spechierarchy)
				stage.RecordKnownExport(expIdent, "SpecHierarchy", spechierarchy.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &req.SpecHierarchy{Name: %s}", expIdent, __gong__toRawStringLiteral(spechierarchy.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", spechierarchyIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&req.SpecHierarchy{Name: %s}).Stage(stage)", spechierarchyIdent, __gong__toRawStringLiteral(spechierarchy.Name)))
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
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(spechierarchy.Object); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(spechierarchy.Object)
				} else {
					targetIdent = strings.Replace(spechierarchy.Object.GongGetIdentifier(stage), "__models__", "__req__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Object = %s", spechierarchyIdent, targetIdent))
			}
			for _, elem := range spechierarchy.Children {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__req__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Children = append(%s.Children, %s)", spechierarchyIdent, spechierarchyIdent, targetIdent))
			}
			for _, elem := range spechierarchy.ChildrenWhoseNodeIsExpanded {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__req__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.ChildrenWhoseNodeIsExpanded = append(%s.ChildrenWhoseNodeIsExpanded, %s)", spechierarchyIdent, spechierarchyIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, specobject := range __gong__sortStageSetInstances(stage.SpecObjects, stage.SpecObject_stagedOrder) {
			if stage.IsExternalInstance(specobject) {
				continue
			}
			specobjectIdent := strings.Replace(specobject.GongGetIdentifier(stage), "__models__", "__req__", 1)
			isInstExported := true
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(specobject)
				stage.RecordKnownExport(expIdent, "SpecObject", specobject.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &req.SpecObject{Name: %s}", expIdent, __gong__toRawStringLiteral(specobject.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", specobjectIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&req.SpecObject{Name: %s}).Stage(stage)", specobjectIdent, __gong__toRawStringLiteral(specobject.Name)))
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
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(specobject.Type); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(specobject.Type)
				} else {
					targetIdent = strings.Replace(specobject.Type.GongGetIdentifier(stage), "__models__", "__req__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Type = %s", specobjectIdent, targetIdent))
			}
			for _, elem := range specobject.Values {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__req__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Values = append(%s.Values, %s)", specobjectIdent, specobjectIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, specobjectshape := range __gong__sortStageSetInstances(stage.SpecObjectShapes, stage.SpecObjectShape_stagedOrder) {
			if stage.IsExternalInstance(specobjectshape) {
				continue
			}
			specobjectshapeIdent := strings.Replace(specobjectshape.GongGetIdentifier(stage), "__models__", "__req__", 1)
			isInstExported := stage.IsForcedExportInstance(specobjectshape)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(specobjectshape)
				stage.RecordKnownExport(expIdent, "SpecObjectShape", specobjectshape.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &req.SpecObjectShape{Name: %s}", expIdent, __gong__toRawStringLiteral(specobjectshape.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", specobjectshapeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&req.SpecObjectShape{Name: %s}).Stage(stage)", specobjectshapeIdent, __gong__toRawStringLiteral(specobjectshape.Name)))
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
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(specobjectshape.SpecObject); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(specobjectshape.SpecObject)
				} else {
					targetIdent = strings.Replace(specobjectshape.SpecObject.GongGetIdentifier(stage), "__models__", "__req__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.SpecObject = %s", specobjectshapeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, specobjecttype := range __gong__sortStageSetInstances(stage.SpecObjectTypes, stage.SpecObjectType_stagedOrder) {
			if stage.IsExternalInstance(specobjecttype) {
				continue
			}
			specobjecttypeIdent := strings.Replace(specobjecttype.GongGetIdentifier(stage), "__models__", "__req__", 1)
			isInstExported := true
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(specobjecttype)
				stage.RecordKnownExport(expIdent, "SpecObjectType", specobjecttype.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &req.SpecObjectType{Name: %s}", expIdent, __gong__toRawStringLiteral(specobjecttype.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", specobjecttypeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&req.SpecObjectType{Name: %s}).Stage(stage)", specobjecttypeIdent, __gong__toRawStringLiteral(specobjecttype.Name)))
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
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__req__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.SpecAttributes = append(%s.SpecAttributes, %s)", specobjecttypeIdent, specobjecttypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, specrelation := range __gong__sortStageSetInstances(stage.SpecRelations, stage.SpecRelation_stagedOrder) {
			if stage.IsExternalInstance(specrelation) {
				continue
			}
			specrelationIdent := strings.Replace(specrelation.GongGetIdentifier(stage), "__models__", "__req__", 1)
			isInstExported := true
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(specrelation)
				stage.RecordKnownExport(expIdent, "SpecRelation", specrelation.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &req.SpecRelation{Name: %s}", expIdent, __gong__toRawStringLiteral(specrelation.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", specrelationIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&req.SpecRelation{Name: %s}).Stage(stage)", specrelationIdent, __gong__toRawStringLiteral(specrelation.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", specrelationIdent, __gong__toRawStringLiteral(specrelation.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", specrelationIdent, __gong__toRawStringLiteral(specrelation.Identifier)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", specrelationIdent, __gong__toRawStringLiteral(specrelation.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.LastChange = %s", specrelationIdent, __gong__toRawStringLiteral(specrelation.LastChange)))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", specrelationIdent, __gong__toRawStringLiteral(specrelation.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", specrelationIdent, specrelation.IsExpanded))
			if specrelation.Type != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(specrelation.Type); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(specrelation.Type)
				} else {
					targetIdent = strings.Replace(specrelation.Type.GongGetIdentifier(stage), "__models__", "__req__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Type = %s", specrelationIdent, targetIdent))
			}
			if specrelation.Source != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(specrelation.Source); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(specrelation.Source)
				} else {
					targetIdent = strings.Replace(specrelation.Source.GongGetIdentifier(stage), "__models__", "__req__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Source = %s", specrelationIdent, targetIdent))
			}
			if specrelation.Target != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(specrelation.Target); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(specrelation.Target)
				} else {
					targetIdent = strings.Replace(specrelation.Target.GongGetIdentifier(stage), "__models__", "__req__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Target = %s", specrelationIdent, targetIdent))
			}
			for _, elem := range specrelation.Values {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__req__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Values = append(%s.Values, %s)", specrelationIdent, specrelationIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, specrelationshape := range __gong__sortStageSetInstances(stage.SpecRelationShapes, stage.SpecRelationShape_stagedOrder) {
			if stage.IsExternalInstance(specrelationshape) {
				continue
			}
			specrelationshapeIdent := strings.Replace(specrelationshape.GongGetIdentifier(stage), "__models__", "__req__", 1)
			isInstExported := stage.IsForcedExportInstance(specrelationshape)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(specrelationshape)
				stage.RecordKnownExport(expIdent, "SpecRelationShape", specrelationshape.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &req.SpecRelationShape{Name: %s}", expIdent, __gong__toRawStringLiteral(specrelationshape.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", specrelationshapeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&req.SpecRelationShape{Name: %s}).Stage(stage)", specrelationshapeIdent, __gong__toRawStringLiteral(specrelationshape.Name)))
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
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(specrelationshape.SpecRelation); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(specrelationshape.SpecRelation)
				} else {
					targetIdent = strings.Replace(specrelationshape.SpecRelation.GongGetIdentifier(stage), "__models__", "__req__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.SpecRelation = %s", specrelationshapeIdent, targetIdent))
			}
			if specrelationshape.Start != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(specrelationshape.Start); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(specrelationshape.Start)
				} else {
					targetIdent = strings.Replace(specrelationshape.Start.GongGetIdentifier(stage), "__models__", "__req__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Start = %s", specrelationshapeIdent, targetIdent))
			}
			if specrelationshape.End != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(specrelationshape.End); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(specrelationshape.End)
				} else {
					targetIdent = strings.Replace(specrelationshape.End.GongGetIdentifier(stage), "__models__", "__req__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.End = %s", specrelationshapeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, specrelationtype := range __gong__sortStageSetInstances(stage.SpecRelationTypes, stage.SpecRelationType_stagedOrder) {
			if stage.IsExternalInstance(specrelationtype) {
				continue
			}
			specrelationtypeIdent := strings.Replace(specrelationtype.GongGetIdentifier(stage), "__models__", "__req__", 1)
			isInstExported := true
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(specrelationtype)
				stage.RecordKnownExport(expIdent, "SpecRelationType", specrelationtype.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &req.SpecRelationType{Name: %s}", expIdent, __gong__toRawStringLiteral(specrelationtype.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", specrelationtypeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&req.SpecRelationType{Name: %s}).Stage(stage)", specrelationtypeIdent, __gong__toRawStringLiteral(specrelationtype.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", specrelationtypeIdent, __gong__toRawStringLiteral(specrelationtype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", specrelationtypeIdent, __gong__toRawStringLiteral(specrelationtype.Identifier)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", specrelationtypeIdent, __gong__toRawStringLiteral(specrelationtype.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.LastChange = %s", specrelationtypeIdent, __gong__toRawStringLiteral(specrelationtype.LastChange)))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", specrelationtypeIdent, __gong__toRawStringLiteral(specrelationtype.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", specrelationtypeIdent, specrelationtype.IsExpanded))
			for _, elem := range specrelationtype.SpecAttributes {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__req__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.SpecAttributes = append(%s.SpecAttributes, %s)", specrelationtypeIdent, specrelationtypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, specification := range __gong__sortStageSetInstances(stage.Specifications, stage.Specification_stagedOrder) {
			if stage.IsExternalInstance(specification) {
				continue
			}
			specificationIdent := strings.Replace(specification.GongGetIdentifier(stage), "__models__", "__req__", 1)
			isInstExported := true
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(specification)
				stage.RecordKnownExport(expIdent, "Specification", specification.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &req.Specification{Name: %s}", expIdent, __gong__toRawStringLiteral(specification.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", specificationIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&req.Specification{Name: %s}).Stage(stage)", specificationIdent, __gong__toRawStringLiteral(specification.Name)))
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
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(specification.Type); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(specification.Type)
				} else {
					targetIdent = strings.Replace(specification.Type.GongGetIdentifier(stage), "__models__", "__req__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Type = %s", specificationIdent, targetIdent))
			}
			for _, elem := range specification.Children {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__req__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Children = append(%s.Children, %s)", specificationIdent, specificationIdent, targetIdent))
			}
			for _, elem := range specification.Values {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__req__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Values = append(%s.Values, %s)", specificationIdent, specificationIdent, targetIdent))
			}
			for _, elem := range specification.ChildrenWhoseNodeIsExpanded {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__req__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.ChildrenWhoseNodeIsExpanded = append(%s.ChildrenWhoseNodeIsExpanded, %s)", specificationIdent, specificationIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, specificationtype := range __gong__sortStageSetInstances(stage.SpecificationTypes, stage.SpecificationType_stagedOrder) {
			if stage.IsExternalInstance(specificationtype) {
				continue
			}
			specificationtypeIdent := strings.Replace(specificationtype.GongGetIdentifier(stage), "__models__", "__req__", 1)
			isInstExported := true
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(specificationtype)
				stage.RecordKnownExport(expIdent, "SpecificationType", specificationtype.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &req.SpecificationType{Name: %s}", expIdent, __gong__toRawStringLiteral(specificationtype.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", specificationtypeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&req.SpecificationType{Name: %s}).Stage(stage)", specificationtypeIdent, __gong__toRawStringLiteral(specificationtype.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", specificationtypeIdent, __gong__toRawStringLiteral(specificationtype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", specificationtypeIdent, __gong__toRawStringLiteral(specificationtype.Identifier)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", specificationtypeIdent, __gong__toRawStringLiteral(specificationtype.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.LastChange = %s", specificationtypeIdent, __gong__toRawStringLiteral(specificationtype.LastChange)))
			values.WriteString(fmt.Sprintf("\n\t%s.ComputedPrefix = %s", specificationtypeIdent, __gong__toRawStringLiteral(specificationtype.ComputedPrefix)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", specificationtypeIdent, specificationtype.IsExpanded))
			for _, elem := range specificationtype.SpecAttributes {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__req__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.SpecAttributes = append(%s.SpecAttributes, %s)", specificationtypeIdent, specificationtypeIdent, targetIdent))
			}
		}
	}
	validLocalStructs := map[string]bool{"AttributeDefinition": true, "AttributeValue": true, "DatatypeDefinition": true, "DiagramReq": true, "EnumValue": true, "Library": true, "SpecHierarchy": true, "SpecObject": true, "SpecObjectShape": true, "SpecObjectType": true, "SpecRelation": true, "SpecRelationShape": true, "SpecRelationType": true, "Specification": true, "SpecificationType": true}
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
			exportedVars.WriteString(fmt.Sprintf("\n// Deprecated: unstaged\nvar %s *req.%s = nil", ke.ExportIdent, ke.StructName))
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

	req "github.com/fullstack-lang/gong/dsm/req/go/models"%s%s
)

var (
	_ time.Time
	_ = slices.Index[[]int, int]

	_ *req.Stage
)%s%s

// StageReq stages objects into stage
func StageReq(stage *req.Stage) {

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
func (attributedefinition *AttributeDefinition) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := attributedefinition.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", attributedefinition.Name)
	case "Identifier":
		res = __gong__marshallString(ident, "Identifier", attributedefinition.Identifier)
	case "Description":
		res = __gong__marshallString(ident, "Description", attributedefinition.Description)
	case "LastChange":
		res = __gong__marshallString(ident, "LastChange", attributedefinition.LastChange)
	case "IsEditable":
		res = __gong__marshallBool(ident, "IsEditable", attributedefinition.IsEditable)
	case "MultiValued":
		res = __gong__marshallBool(ident, "MultiValued", attributedefinition.MultiValued)
	case "DefaultValue":
		res = __gong__marshallString(ident, "DefaultValue", attributedefinition.DefaultValue)
	case "ShowInTable":
		res = __gong__marshallBool(ident, "ShowInTable", attributedefinition.ShowInTable)
	case "ShowInTitle":
		res = __gong__marshallBool(ident, "ShowInTitle", attributedefinition.ShowInTitle)
	case "ShowInSubject":
		res = __gong__marshallBool(ident, "ShowInSubject", attributedefinition.ShowInSubject)
	case "Rank":
		res = __gong__marshallInt(ident, "Rank", attributedefinition.Rank)
	case "ComputedPrefix":
		res = __gong__marshallString(ident, "ComputedPrefix", attributedefinition.ComputedPrefix)
	case "IsExpanded":
		res = __gong__marshallBool(ident, "IsExpanded", attributedefinition.IsExpanded)

	case "Datatype":
		if attributedefinition.Datatype != nil {
			res = __gong__marshallPointer(ident, "Datatype", attributedefinition.Datatype.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "Datatype", "nil")
		}
	default:
		log.Panicf("Unknown field %s for Gongstruct AttributeDefinition", fieldName)
	}
	return
}

func (attributevalue *AttributeValue) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := attributevalue.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", attributevalue.Name)
	case "StringValue":
		res = __gong__marshallString(ident, "StringValue", attributevalue.StringValue)
	case "XHTMLValue":
		res = __gong__marshallString(ident, "XHTMLValue", attributevalue.XHTMLValue)
	case "IntValue":
		res = __gong__marshallInt(ident, "IntValue", attributevalue.IntValue)
	case "RealValue":
		res = __gong__marshallFloat(ident, "RealValue", attributevalue.RealValue)
	case "BoolValue":
		res = __gong__marshallBool(ident, "BoolValue", attributevalue.BoolValue)
	case "DateValue":
		res = __gong__marshallString(ident, "DateValue", attributevalue.DateValue)
	case "ComputedPrefix":
		res = __gong__marshallString(ident, "ComputedPrefix", attributevalue.ComputedPrefix)
	case "IsExpanded":
		res = __gong__marshallBool(ident, "IsExpanded", attributevalue.IsExpanded)

	case "Definition":
		if attributevalue.Definition != nil {
			res = __gong__marshallPointer(ident, "Definition", attributevalue.Definition.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "Definition", "nil")
		}
	case "EnumValues":
		var sb strings.Builder
		for _, _enumvalue := range attributevalue.EnumValues {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "EnumValues", _enumvalue.GongGetIdentifier(stage)))
		}
		res = sb.String()
	default:
		log.Panicf("Unknown field %s for Gongstruct AttributeValue", fieldName)
	}
	return
}

func (datatypedefinition *DatatypeDefinition) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := datatypedefinition.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", datatypedefinition.Name)
	case "Identifier":
		res = __gong__marshallString(ident, "Identifier", datatypedefinition.Identifier)
	case "Description":
		res = __gong__marshallString(ident, "Description", datatypedefinition.Description)
	case "LastChange":
		res = __gong__marshallString(ident, "LastChange", datatypedefinition.LastChange)
	case "Kind":
		res = __gong__marshallEnumString(ident, "Kind", datatypedefinition.Kind.ToCodeString())
	case "MaxLength":
		res = __gong__marshallInt(ident, "MaxLength", datatypedefinition.MaxLength)
	case "Min":
		res = __gong__marshallInt(ident, "Min", datatypedefinition.Min)
	case "Max":
		res = __gong__marshallInt(ident, "Max", datatypedefinition.Max)
	case "Accuracy":
		res = __gong__marshallInt(ident, "Accuracy", datatypedefinition.Accuracy)
	case "ComputedPrefix":
		res = __gong__marshallString(ident, "ComputedPrefix", datatypedefinition.ComputedPrefix)
	case "IsExpanded":
		res = __gong__marshallBool(ident, "IsExpanded", datatypedefinition.IsExpanded)

	case "SpecifiedValues":
		var sb strings.Builder
		for _, _enumvalue := range datatypedefinition.SpecifiedValues {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "SpecifiedValues", _enumvalue.GongGetIdentifier(stage)))
		}
		res = sb.String()
	default:
		log.Panicf("Unknown field %s for Gongstruct DatatypeDefinition", fieldName)
	}
	return
}

func (diagramreq *DiagramReq) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := diagramreq.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", diagramreq.Name)
	case "Description":
		res = __gong__marshallString(ident, "Description", diagramreq.Description)
	case "ComputedPrefix":
		res = __gong__marshallString(ident, "ComputedPrefix", diagramreq.ComputedPrefix)
	case "IsExpanded":
		res = __gong__marshallBool(ident, "IsExpanded", diagramreq.IsExpanded)
	case "IsChecked":
		res = __gong__marshallBool(ident, "IsChecked", diagramreq.IsChecked)
	case "IsEditable_":
		res = __gong__marshallBool(ident, "IsEditable_", diagramreq.IsEditable_)
	case "IsShowPrefix":
		res = __gong__marshallBool(ident, "IsShowPrefix", diagramreq.IsShowPrefix)
	case "IsInAutoLayoutMode":
		res = __gong__marshallBool(ident, "IsInAutoLayoutMode", diagramreq.IsInAutoLayoutMode)
	case "Width":
		res = __gong__marshallFloat(ident, "Width", diagramreq.Width)
	case "Height":
		res = __gong__marshallFloat(ident, "Height", diagramreq.Height)
	case "DefaultBoxWidth":
		res = __gong__marshallFloat(ident, "DefaultBoxWidth", diagramreq.DefaultBoxWidth)
	case "DefaultBoxHeigth":
		res = __gong__marshallFloat(ident, "DefaultBoxHeigth", diagramreq.DefaultBoxHeigth)
	case "IsSpecObjectsNodeExpanded":
		res = __gong__marshallBool(ident, "IsSpecObjectsNodeExpanded", diagramreq.IsSpecObjectsNodeExpanded)
	case "IsSpecRelationsNodeExpanded":
		res = __gong__marshallBool(ident, "IsSpecRelationsNodeExpanded", diagramreq.IsSpecRelationsNodeExpanded)

	case "SpecObjects":
		var sb strings.Builder
		for _, _specobject := range diagramreq.SpecObjects {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "SpecObjects", _specobject.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "SpecObject_Shapes":
		var sb strings.Builder
		for _, _specobjectshape := range diagramreq.SpecObject_Shapes {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "SpecObject_Shapes", _specobjectshape.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "SpecRelations":
		var sb strings.Builder
		for _, _specrelation := range diagramreq.SpecRelations {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "SpecRelations", _specrelation.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "SpecRelation_Shapes":
		var sb strings.Builder
		for _, _specrelationshape := range diagramreq.SpecRelation_Shapes {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "SpecRelation_Shapes", _specrelationshape.GongGetIdentifier(stage)))
		}
		res = sb.String()
	default:
		log.Panicf("Unknown field %s for Gongstruct DiagramReq", fieldName)
	}
	return
}

func (enumvalue *EnumValue) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := enumvalue.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", enumvalue.Name)
	case "Identifier":
		res = __gong__marshallString(ident, "Identifier", enumvalue.Identifier)
	case "Description":
		res = __gong__marshallString(ident, "Description", enumvalue.Description)
	case "LastChange":
		res = __gong__marshallString(ident, "LastChange", enumvalue.LastChange)
	case "Key":
		res = __gong__marshallInt(ident, "Key", enumvalue.Key)
	case "OtherContent":
		res = __gong__marshallString(ident, "OtherContent", enumvalue.OtherContent)
	case "ComputedPrefix":
		res = __gong__marshallString(ident, "ComputedPrefix", enumvalue.ComputedPrefix)
	case "IsExpanded":
		res = __gong__marshallBool(ident, "IsExpanded", enumvalue.IsExpanded)

	default:
		log.Panicf("Unknown field %s for Gongstruct EnumValue", fieldName)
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
	case "Identifier":
		res = __gong__marshallString(ident, "Identifier", library.Identifier)
	case "Title":
		res = __gong__marshallString(ident, "Title", library.Title)
	case "Comment":
		res = __gong__marshallString(ident, "Comment", library.Comment)
	case "CreationTime":
		res = __gong__marshallString(ident, "CreationTime", library.CreationTime)
	case "RepositoryID":
		res = __gong__marshallString(ident, "RepositoryID", library.RepositoryID)
	case "ReqIFToolID":
		res = __gong__marshallString(ident, "ReqIFToolID", library.ReqIFToolID)
	case "ReqIFVersion":
		res = __gong__marshallString(ident, "ReqIFVersion", library.ReqIFVersion)
	case "SourceToolID":
		res = __gong__marshallString(ident, "SourceToolID", library.SourceToolID)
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
	case "IsSpecificationsNodeExpanded":
		res = __gong__marshallBool(ident, "IsSpecificationsNodeExpanded", library.IsSpecificationsNodeExpanded)
	case "IsSpecObjectsNodeExpanded":
		res = __gong__marshallBool(ident, "IsSpecObjectsNodeExpanded", library.IsSpecObjectsNodeExpanded)
	case "IsSpecRelationsNodeExpanded":
		res = __gong__marshallBool(ident, "IsSpecRelationsNodeExpanded", library.IsSpecRelationsNodeExpanded)
	case "IsSpecTypesNodeExpanded":
		res = __gong__marshallBool(ident, "IsSpecTypesNodeExpanded", library.IsSpecTypesNodeExpanded)
	case "IsDatatypesNodeExpanded":
		res = __gong__marshallBool(ident, "IsDatatypesNodeExpanded", library.IsDatatypesNodeExpanded)
	case "IsDiagramsNodeExpanded":
		res = __gong__marshallBool(ident, "IsDiagramsNodeExpanded", library.IsDiagramsNodeExpanded)

	case "SubLibraries":
		var sb strings.Builder
		for _, _library := range library.SubLibraries {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "SubLibraries", _library.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "DatatypeDefinitions":
		var sb strings.Builder
		for _, _datatypedefinition := range library.DatatypeDefinitions {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "DatatypeDefinitions", _datatypedefinition.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "SpecObjectTypes":
		var sb strings.Builder
		for _, _specobjecttype := range library.SpecObjectTypes {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "SpecObjectTypes", _specobjecttype.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "SpecificationTypes":
		var sb strings.Builder
		for _, _specificationtype := range library.SpecificationTypes {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "SpecificationTypes", _specificationtype.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "SpecRelationTypes":
		var sb strings.Builder
		for _, _specrelationtype := range library.SpecRelationTypes {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "SpecRelationTypes", _specrelationtype.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "SpecObjects":
		var sb strings.Builder
		for _, _specobject := range library.SpecObjects {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "SpecObjects", _specobject.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "SpecRelations":
		var sb strings.Builder
		for _, _specrelation := range library.SpecRelations {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "SpecRelations", _specrelation.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "Specifications":
		var sb strings.Builder
		for _, _specification := range library.Specifications {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Specifications", _specification.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "Diagrams":
		var sb strings.Builder
		for _, _diagramreq := range library.Diagrams {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Diagrams", _diagramreq.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "SubLibrariesWhoseNodeIsExpanded":
		var sb strings.Builder
		for _, _library := range library.SubLibrariesWhoseNodeIsExpanded {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "SubLibrariesWhoseNodeIsExpanded", _library.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "SpecificationsWhoseNodeIsExpanded":
		var sb strings.Builder
		for _, _specification := range library.SpecificationsWhoseNodeIsExpanded {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "SpecificationsWhoseNodeIsExpanded", _specification.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "SpecObjectsWhoseNodeIsExpanded":
		var sb strings.Builder
		for _, _specobject := range library.SpecObjectsWhoseNodeIsExpanded {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "SpecObjectsWhoseNodeIsExpanded", _specobject.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "SpecRelationsWhoseNodeIsExpanded":
		var sb strings.Builder
		for _, _specrelation := range library.SpecRelationsWhoseNodeIsExpanded {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "SpecRelationsWhoseNodeIsExpanded", _specrelation.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "SpecObjectTypesNodeExpanded":
		var sb strings.Builder
		for _, _specobjecttype := range library.SpecObjectTypesNodeExpanded {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "SpecObjectTypesNodeExpanded", _specobjecttype.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "SpecificationTypesExpanded":
		var sb strings.Builder
		for _, _specificationtype := range library.SpecificationTypesExpanded {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "SpecificationTypesExpanded", _specificationtype.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "SpecRelationTypesNodeExpanded":
		var sb strings.Builder
		for _, _specrelationtype := range library.SpecRelationTypesNodeExpanded {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "SpecRelationTypesNodeExpanded", _specrelationtype.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "DatatypesWhoseNodeIsExpanded":
		var sb strings.Builder
		for _, _datatypedefinition := range library.DatatypesWhoseNodeIsExpanded {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "DatatypesWhoseNodeIsExpanded", _datatypedefinition.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "DiagramsWhoseNodeIsExpanded":
		var sb strings.Builder
		for _, _diagramreq := range library.DiagramsWhoseNodeIsExpanded {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "DiagramsWhoseNodeIsExpanded", _diagramreq.GongGetIdentifier(stage)))
		}
		res = sb.String()
	default:
		log.Panicf("Unknown field %s for Gongstruct Library", fieldName)
	}
	return
}

func (spechierarchy *SpecHierarchy) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := spechierarchy.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", spechierarchy.Name)
	case "Identifier":
		res = __gong__marshallString(ident, "Identifier", spechierarchy.Identifier)
	case "Description":
		res = __gong__marshallString(ident, "Description", spechierarchy.Description)
	case "LastChange":
		res = __gong__marshallString(ident, "LastChange", spechierarchy.LastChange)
	case "IsEditable":
		res = __gong__marshallBool(ident, "IsEditable", spechierarchy.IsEditable)
	case "IsTableInternal":
		res = __gong__marshallBool(ident, "IsTableInternal", spechierarchy.IsTableInternal)
	case "IsChildrenNodeExpanded":
		res = __gong__marshallBool(ident, "IsChildrenNodeExpanded", spechierarchy.IsChildrenNodeExpanded)
	case "ComputedPrefix":
		res = __gong__marshallString(ident, "ComputedPrefix", spechierarchy.ComputedPrefix)
	case "IsExpanded":
		res = __gong__marshallBool(ident, "IsExpanded", spechierarchy.IsExpanded)

	case "Object":
		if spechierarchy.Object != nil {
			res = __gong__marshallPointer(ident, "Object", spechierarchy.Object.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "Object", "nil")
		}
	case "Children":
		var sb strings.Builder
		for _, _spechierarchy := range spechierarchy.Children {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Children", _spechierarchy.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "ChildrenWhoseNodeIsExpanded":
		var sb strings.Builder
		for _, _spechierarchy := range spechierarchy.ChildrenWhoseNodeIsExpanded {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "ChildrenWhoseNodeIsExpanded", _spechierarchy.GongGetIdentifier(stage)))
		}
		res = sb.String()
	default:
		log.Panicf("Unknown field %s for Gongstruct SpecHierarchy", fieldName)
	}
	return
}

func (specobject *SpecObject) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := specobject.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", specobject.Name)
	case "Identifier":
		res = __gong__marshallString(ident, "Identifier", specobject.Identifier)
	case "Description":
		res = __gong__marshallString(ident, "Description", specobject.Description)
	case "LastChange":
		res = __gong__marshallString(ident, "LastChange", specobject.LastChange)
	case "PUID":
		res = __gong__marshallString(ident, "PUID", specobject.PUID)
	case "ChapterName":
		res = __gong__marshallString(ident, "ChapterName", specobject.ChapterName)
	case "Text":
		res = __gong__marshallString(ident, "Text", specobject.Text)
	case "ComputedPrefix":
		res = __gong__marshallString(ident, "ComputedPrefix", specobject.ComputedPrefix)
	case "IsExpanded":
		res = __gong__marshallBool(ident, "IsExpanded", specobject.IsExpanded)
	case "LayoutDirection":
		res = __gong__marshallEnumInt(ident, "LayoutDirection", specobject.LayoutDirection.ToCodeString())

	case "Type":
		if specobject.Type != nil {
			res = __gong__marshallPointer(ident, "Type", specobject.Type.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "Type", "nil")
		}
	case "Values":
		var sb strings.Builder
		for _, _attributevalue := range specobject.Values {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Values", _attributevalue.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "IF_to_allocations":
		res = ""
	case "IF_to_verifications":
		res = ""
	default:
		log.Panicf("Unknown field %s for Gongstruct SpecObject", fieldName)
	}
	return
}

func (specobjectshape *SpecObjectShape) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := specobjectshape.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", specobjectshape.Name)
	case "X":
		res = __gong__marshallFloat(ident, "X", specobjectshape.X)
	case "Y":
		res = __gong__marshallFloat(ident, "Y", specobjectshape.Y)
	case "Width":
		res = __gong__marshallFloat(ident, "Width", specobjectshape.Width)
	case "Height":
		res = __gong__marshallFloat(ident, "Height", specobjectshape.Height)
	case "IsHidden":
		res = __gong__marshallBool(ident, "IsHidden", specobjectshape.IsHidden)
	case "IsPresentationOverridden":
		res = __gong__marshallBool(ident, "IsPresentationOverridden", specobjectshape.IsPresentationOverridden)
	case "Color":
		res = __gong__marshallString(ident, "Color", specobjectshape.Color)
	case "FillOpacity":
		res = __gong__marshallFloat(ident, "FillOpacity", specobjectshape.FillOpacity)
	case "Stroke":
		res = __gong__marshallString(ident, "Stroke", specobjectshape.Stroke)
	case "StrokeWidth":
		res = __gong__marshallFloat(ident, "StrokeWidth", specobjectshape.StrokeWidth)
	case "StrokeOpacity":
		res = __gong__marshallFloat(ident, "StrokeOpacity", specobjectshape.StrokeOpacity)
	case "StrokeDashArray":
		res = __gong__marshallString(ident, "StrokeDashArray", specobjectshape.StrokeDashArray)
	case "RX":
		res = __gong__marshallFloat(ident, "RX", specobjectshape.RX)
	case "FontSize":
		res = __gong__marshallString(ident, "FontSize", specobjectshape.FontSize)
	case "FontWeight":
		res = __gong__marshallString(ident, "FontWeight", specobjectshape.FontWeight)
	case "FontColor":
		res = __gong__marshallString(ident, "FontColor", specobjectshape.FontColor)
	case "IsLayoutDirectionDifferent":
		res = __gong__marshallBool(ident, "IsLayoutDirectionDifferent", specobjectshape.IsLayoutDirectionDifferent)

	case "SpecObject":
		if specobjectshape.SpecObject != nil {
			res = __gong__marshallPointer(ident, "SpecObject", specobjectshape.SpecObject.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "SpecObject", "nil")
		}
	default:
		log.Panicf("Unknown field %s for Gongstruct SpecObjectShape", fieldName)
	}
	return
}

func (specobjecttype *SpecObjectType) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := specobjecttype.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", specobjecttype.Name)
	case "Identifier":
		res = __gong__marshallString(ident, "Identifier", specobjecttype.Identifier)
	case "Description":
		res = __gong__marshallString(ident, "Description", specobjecttype.Description)
	case "LastChange":
		res = __gong__marshallString(ident, "LastChange", specobjecttype.LastChange)
	case "IsNodeExpanded":
		res = __gong__marshallBool(ident, "IsNodeExpanded", specobjecttype.IsNodeExpanded)
	case "ShowIdentifier":
		res = __gong__marshallBool(ident, "ShowIdentifier", specobjecttype.ShowIdentifier)
	case "ShowName":
		res = __gong__marshallBool(ident, "ShowName", specobjecttype.ShowName)
	case "ShowRelations":
		res = __gong__marshallBool(ident, "ShowRelations", specobjecttype.ShowRelations)
	case "IsHeading":
		res = __gong__marshallBool(ident, "IsHeading", specobjecttype.IsHeading)
	case "ComputedPrefix":
		res = __gong__marshallString(ident, "ComputedPrefix", specobjecttype.ComputedPrefix)
	case "IsExpanded":
		res = __gong__marshallBool(ident, "IsExpanded", specobjecttype.IsExpanded)

	case "SpecAttributes":
		var sb strings.Builder
		for _, _attributedefinition := range specobjecttype.SpecAttributes {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "SpecAttributes", _attributedefinition.GongGetIdentifier(stage)))
		}
		res = sb.String()
	default:
		log.Panicf("Unknown field %s for Gongstruct SpecObjectType", fieldName)
	}
	return
}

func (specrelation *SpecRelation) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := specrelation.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", specrelation.Name)
	case "Identifier":
		res = __gong__marshallString(ident, "Identifier", specrelation.Identifier)
	case "Description":
		res = __gong__marshallString(ident, "Description", specrelation.Description)
	case "LastChange":
		res = __gong__marshallString(ident, "LastChange", specrelation.LastChange)
	case "ComputedPrefix":
		res = __gong__marshallString(ident, "ComputedPrefix", specrelation.ComputedPrefix)
	case "IsExpanded":
		res = __gong__marshallBool(ident, "IsExpanded", specrelation.IsExpanded)

	case "Type":
		if specrelation.Type != nil {
			res = __gong__marshallPointer(ident, "Type", specrelation.Type.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "Type", "nil")
		}
	case "Source":
		if specrelation.Source != nil {
			res = __gong__marshallPointer(ident, "Source", specrelation.Source.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "Source", "nil")
		}
	case "Target":
		if specrelation.Target != nil {
			res = __gong__marshallPointer(ident, "Target", specrelation.Target.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "Target", "nil")
		}
	case "Values":
		var sb strings.Builder
		for _, _attributevalue := range specrelation.Values {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Values", _attributevalue.GongGetIdentifier(stage)))
		}
		res = sb.String()
	default:
		log.Panicf("Unknown field %s for Gongstruct SpecRelation", fieldName)
	}
	return
}

func (specrelationshape *SpecRelationShape) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := specrelationshape.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", specrelationshape.Name)
	case "StartRatio":
		res = __gong__marshallFloat(ident, "StartRatio", specrelationshape.StartRatio)
	case "EndRatio":
		res = __gong__marshallFloat(ident, "EndRatio", specrelationshape.EndRatio)
	case "StartOrientation":
		res = __gong__marshallEnumString(ident, "StartOrientation", specrelationshape.StartOrientation.ToCodeString())
	case "EndOrientation":
		res = __gong__marshallEnumString(ident, "EndOrientation", specrelationshape.EndOrientation.ToCodeString())
	case "CornerOffsetRatio":
		res = __gong__marshallFloat(ident, "CornerOffsetRatio", specrelationshape.CornerOffsetRatio)
	case "IsHidden":
		res = __gong__marshallBool(ident, "IsHidden", specrelationshape.IsHidden)
	case "IsPresentationOverridden":
		res = __gong__marshallBool(ident, "IsPresentationOverridden", specrelationshape.IsPresentationOverridden)
	case "Stroke":
		res = __gong__marshallString(ident, "Stroke", specrelationshape.Stroke)
	case "StrokeWidth":
		res = __gong__marshallFloat(ident, "StrokeWidth", specrelationshape.StrokeWidth)
	case "StrokeOpacity":
		res = __gong__marshallFloat(ident, "StrokeOpacity", specrelationshape.StrokeOpacity)
	case "StrokeDashArray":
		res = __gong__marshallString(ident, "StrokeDashArray", specrelationshape.StrokeDashArray)
	case "FontSize":
		res = __gong__marshallString(ident, "FontSize", specrelationshape.FontSize)
	case "FontColor":
		res = __gong__marshallString(ident, "FontColor", specrelationshape.FontColor)

	case "SpecRelation":
		if specrelationshape.SpecRelation != nil {
			res = __gong__marshallPointer(ident, "SpecRelation", specrelationshape.SpecRelation.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "SpecRelation", "nil")
		}
	case "Start":
		if specrelationshape.Start != nil {
			res = __gong__marshallPointer(ident, "Start", specrelationshape.Start.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "Start", "nil")
		}
	case "End":
		if specrelationshape.End != nil {
			res = __gong__marshallPointer(ident, "End", specrelationshape.End.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "End", "nil")
		}
	default:
		log.Panicf("Unknown field %s for Gongstruct SpecRelationShape", fieldName)
	}
	return
}

func (specrelationtype *SpecRelationType) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := specrelationtype.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", specrelationtype.Name)
	case "Identifier":
		res = __gong__marshallString(ident, "Identifier", specrelationtype.Identifier)
	case "Description":
		res = __gong__marshallString(ident, "Description", specrelationtype.Description)
	case "LastChange":
		res = __gong__marshallString(ident, "LastChange", specrelationtype.LastChange)
	case "ComputedPrefix":
		res = __gong__marshallString(ident, "ComputedPrefix", specrelationtype.ComputedPrefix)
	case "IsExpanded":
		res = __gong__marshallBool(ident, "IsExpanded", specrelationtype.IsExpanded)

	case "SpecAttributes":
		var sb strings.Builder
		for _, _attributedefinition := range specrelationtype.SpecAttributes {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "SpecAttributes", _attributedefinition.GongGetIdentifier(stage)))
		}
		res = sb.String()
	default:
		log.Panicf("Unknown field %s for Gongstruct SpecRelationType", fieldName)
	}
	return
}

func (specification *Specification) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := specification.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", specification.Name)
	case "Identifier":
		res = __gong__marshallString(ident, "Identifier", specification.Identifier)
	case "Description":
		res = __gong__marshallString(ident, "Description", specification.Description)
	case "LastChange":
		res = __gong__marshallString(ident, "LastChange", specification.LastChange)
	case "IsChildrenNodeExpanded":
		res = __gong__marshallBool(ident, "IsChildrenNodeExpanded", specification.IsChildrenNodeExpanded)
	case "IsNodeExpanded":
		res = __gong__marshallBool(ident, "IsNodeExpanded", specification.IsNodeExpanded)
	case "IsSelected":
		res = __gong__marshallBool(ident, "IsSelected", specification.IsSelected)
	case "IsWithHeadingNumbering":
		res = __gong__marshallBool(ident, "IsWithHeadingNumbering", specification.IsWithHeadingNumbering)
	case "ComputedPrefix":
		res = __gong__marshallString(ident, "ComputedPrefix", specification.ComputedPrefix)
	case "IsExpanded":
		res = __gong__marshallBool(ident, "IsExpanded", specification.IsExpanded)

	case "Type":
		if specification.Type != nil {
			res = __gong__marshallPointer(ident, "Type", specification.Type.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "Type", "nil")
		}
	case "Children":
		var sb strings.Builder
		for _, _spechierarchy := range specification.Children {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Children", _spechierarchy.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "Values":
		var sb strings.Builder
		for _, _attributevalue := range specification.Values {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Values", _attributevalue.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "ChildrenWhoseNodeIsExpanded":
		var sb strings.Builder
		for _, _spechierarchy := range specification.ChildrenWhoseNodeIsExpanded {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "ChildrenWhoseNodeIsExpanded", _spechierarchy.GongGetIdentifier(stage)))
		}
		res = sb.String()
	default:
		log.Panicf("Unknown field %s for Gongstruct Specification", fieldName)
	}
	return
}

func (specificationtype *SpecificationType) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := specificationtype.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", specificationtype.Name)
	case "Identifier":
		res = __gong__marshallString(ident, "Identifier", specificationtype.Identifier)
	case "Description":
		res = __gong__marshallString(ident, "Description", specificationtype.Description)
	case "LastChange":
		res = __gong__marshallString(ident, "LastChange", specificationtype.LastChange)
	case "ComputedPrefix":
		res = __gong__marshallString(ident, "ComputedPrefix", specificationtype.ComputedPrefix)
	case "IsExpanded":
		res = __gong__marshallBool(ident, "IsExpanded", specificationtype.IsExpanded)

	case "SpecAttributes":
		var sb strings.Builder
		for _, _attributedefinition := range specificationtype.SpecAttributes {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "SpecAttributes", _attributedefinition.GongGetIdentifier(stage)))
		}
		res = sb.String()
	default:
		log.Panicf("Unknown field %s for Gongstruct SpecificationType", fieldName)
	}
	return
}

// insertion point for marshall all fields methods
func (attributedefinition *AttributeDefinition) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(attributedefinition.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(attributedefinition.GongMarshallField(stage, "Identifier"))
		initializerStatements.WriteString(attributedefinition.GongMarshallField(stage, "Description"))
		initializerStatements.WriteString(attributedefinition.GongMarshallField(stage, "LastChange"))
		pointersInitializesStatements.WriteString(attributedefinition.GongMarshallField(stage, "Datatype"))
		initializerStatements.WriteString(attributedefinition.GongMarshallField(stage, "IsEditable"))
		initializerStatements.WriteString(attributedefinition.GongMarshallField(stage, "MultiValued"))
		initializerStatements.WriteString(attributedefinition.GongMarshallField(stage, "DefaultValue"))
		initializerStatements.WriteString(attributedefinition.GongMarshallField(stage, "ShowInTable"))
		initializerStatements.WriteString(attributedefinition.GongMarshallField(stage, "ShowInTitle"))
		initializerStatements.WriteString(attributedefinition.GongMarshallField(stage, "ShowInSubject"))
		initializerStatements.WriteString(attributedefinition.GongMarshallField(stage, "Rank"))
		initializerStatements.WriteString(attributedefinition.GongMarshallField(stage, "ComputedPrefix"))
		initializerStatements.WriteString(attributedefinition.GongMarshallField(stage, "IsExpanded"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (attributevalue *AttributeValue) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(attributevalue.GongMarshallField(stage, "Name"))
		pointersInitializesStatements.WriteString(attributevalue.GongMarshallField(stage, "Definition"))
		initializerStatements.WriteString(attributevalue.GongMarshallField(stage, "StringValue"))
		initializerStatements.WriteString(attributevalue.GongMarshallField(stage, "XHTMLValue"))
		initializerStatements.WriteString(attributevalue.GongMarshallField(stage, "IntValue"))
		initializerStatements.WriteString(attributevalue.GongMarshallField(stage, "RealValue"))
		initializerStatements.WriteString(attributevalue.GongMarshallField(stage, "BoolValue"))
		initializerStatements.WriteString(attributevalue.GongMarshallField(stage, "DateValue"))
		pointersInitializesStatements.WriteString(attributevalue.GongMarshallField(stage, "EnumValues"))
		initializerStatements.WriteString(attributevalue.GongMarshallField(stage, "ComputedPrefix"))
		initializerStatements.WriteString(attributevalue.GongMarshallField(stage, "IsExpanded"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (datatypedefinition *DatatypeDefinition) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(datatypedefinition.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(datatypedefinition.GongMarshallField(stage, "Identifier"))
		initializerStatements.WriteString(datatypedefinition.GongMarshallField(stage, "Description"))
		initializerStatements.WriteString(datatypedefinition.GongMarshallField(stage, "LastChange"))
		initializerStatements.WriteString(datatypedefinition.GongMarshallField(stage, "Kind"))
		initializerStatements.WriteString(datatypedefinition.GongMarshallField(stage, "MaxLength"))
		initializerStatements.WriteString(datatypedefinition.GongMarshallField(stage, "Min"))
		initializerStatements.WriteString(datatypedefinition.GongMarshallField(stage, "Max"))
		initializerStatements.WriteString(datatypedefinition.GongMarshallField(stage, "Accuracy"))
		pointersInitializesStatements.WriteString(datatypedefinition.GongMarshallField(stage, "SpecifiedValues"))
		initializerStatements.WriteString(datatypedefinition.GongMarshallField(stage, "ComputedPrefix"))
		initializerStatements.WriteString(datatypedefinition.GongMarshallField(stage, "IsExpanded"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (diagramreq *DiagramReq) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(diagramreq.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(diagramreq.GongMarshallField(stage, "Description"))
		initializerStatements.WriteString(diagramreq.GongMarshallField(stage, "ComputedPrefix"))
		initializerStatements.WriteString(diagramreq.GongMarshallField(stage, "IsExpanded"))
		initializerStatements.WriteString(diagramreq.GongMarshallField(stage, "IsChecked"))
		initializerStatements.WriteString(diagramreq.GongMarshallField(stage, "IsEditable_"))
		initializerStatements.WriteString(diagramreq.GongMarshallField(stage, "IsShowPrefix"))
		initializerStatements.WriteString(diagramreq.GongMarshallField(stage, "IsInAutoLayoutMode"))
		initializerStatements.WriteString(diagramreq.GongMarshallField(stage, "Width"))
		initializerStatements.WriteString(diagramreq.GongMarshallField(stage, "Height"))
		initializerStatements.WriteString(diagramreq.GongMarshallField(stage, "DefaultBoxWidth"))
		initializerStatements.WriteString(diagramreq.GongMarshallField(stage, "DefaultBoxHeigth"))
		pointersInitializesStatements.WriteString(diagramreq.GongMarshallField(stage, "SpecObjects"))
		pointersInitializesStatements.WriteString(diagramreq.GongMarshallField(stage, "SpecObject_Shapes"))
		pointersInitializesStatements.WriteString(diagramreq.GongMarshallField(stage, "SpecRelations"))
		pointersInitializesStatements.WriteString(diagramreq.GongMarshallField(stage, "SpecRelation_Shapes"))
		initializerStatements.WriteString(diagramreq.GongMarshallField(stage, "IsSpecObjectsNodeExpanded"))
		initializerStatements.WriteString(diagramreq.GongMarshallField(stage, "IsSpecRelationsNodeExpanded"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (enumvalue *EnumValue) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(enumvalue.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(enumvalue.GongMarshallField(stage, "Identifier"))
		initializerStatements.WriteString(enumvalue.GongMarshallField(stage, "Description"))
		initializerStatements.WriteString(enumvalue.GongMarshallField(stage, "LastChange"))
		initializerStatements.WriteString(enumvalue.GongMarshallField(stage, "Key"))
		initializerStatements.WriteString(enumvalue.GongMarshallField(stage, "OtherContent"))
		initializerStatements.WriteString(enumvalue.GongMarshallField(stage, "ComputedPrefix"))
		initializerStatements.WriteString(enumvalue.GongMarshallField(stage, "IsExpanded"))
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
		initializerStatements.WriteString(library.GongMarshallField(stage, "Identifier"))
		initializerStatements.WriteString(library.GongMarshallField(stage, "Title"))
		initializerStatements.WriteString(library.GongMarshallField(stage, "Comment"))
		initializerStatements.WriteString(library.GongMarshallField(stage, "CreationTime"))
		initializerStatements.WriteString(library.GongMarshallField(stage, "RepositoryID"))
		initializerStatements.WriteString(library.GongMarshallField(stage, "ReqIFToolID"))
		initializerStatements.WriteString(library.GongMarshallField(stage, "ReqIFVersion"))
		initializerStatements.WriteString(library.GongMarshallField(stage, "SourceToolID"))
		initializerStatements.WriteString(library.GongMarshallField(stage, "ComputedPrefix"))
		initializerStatements.WriteString(library.GongMarshallField(stage, "IsExpanded"))
		pointersInitializesStatements.WriteString(library.GongMarshallField(stage, "SubLibraries"))
		pointersInitializesStatements.WriteString(library.GongMarshallField(stage, "DatatypeDefinitions"))
		pointersInitializesStatements.WriteString(library.GongMarshallField(stage, "SpecObjectTypes"))
		pointersInitializesStatements.WriteString(library.GongMarshallField(stage, "SpecificationTypes"))
		pointersInitializesStatements.WriteString(library.GongMarshallField(stage, "SpecRelationTypes"))
		pointersInitializesStatements.WriteString(library.GongMarshallField(stage, "SpecObjects"))
		pointersInitializesStatements.WriteString(library.GongMarshallField(stage, "SpecRelations"))
		pointersInitializesStatements.WriteString(library.GongMarshallField(stage, "Specifications"))
		pointersInitializesStatements.WriteString(library.GongMarshallField(stage, "Diagrams"))
		initializerStatements.WriteString(library.GongMarshallField(stage, "IsRootLibrary"))
		initializerStatements.WriteString(library.GongMarshallField(stage, "NbPixPerCharacter"))
		initializerStatements.WriteString(library.GongMarshallField(stage, "LogoSVGFile"))
		initializerStatements.WriteString(library.GongMarshallField(stage, "IsSubLibrariesNodeExpanded"))
		pointersInitializesStatements.WriteString(library.GongMarshallField(stage, "SubLibrariesWhoseNodeIsExpanded"))
		initializerStatements.WriteString(library.GongMarshallField(stage, "IsSpecificationsNodeExpanded"))
		pointersInitializesStatements.WriteString(library.GongMarshallField(stage, "SpecificationsWhoseNodeIsExpanded"))
		initializerStatements.WriteString(library.GongMarshallField(stage, "IsSpecObjectsNodeExpanded"))
		pointersInitializesStatements.WriteString(library.GongMarshallField(stage, "SpecObjectsWhoseNodeIsExpanded"))
		initializerStatements.WriteString(library.GongMarshallField(stage, "IsSpecRelationsNodeExpanded"))
		pointersInitializesStatements.WriteString(library.GongMarshallField(stage, "SpecRelationsWhoseNodeIsExpanded"))
		initializerStatements.WriteString(library.GongMarshallField(stage, "IsSpecTypesNodeExpanded"))
		pointersInitializesStatements.WriteString(library.GongMarshallField(stage, "SpecObjectTypesNodeExpanded"))
		pointersInitializesStatements.WriteString(library.GongMarshallField(stage, "SpecificationTypesExpanded"))
		pointersInitializesStatements.WriteString(library.GongMarshallField(stage, "SpecRelationTypesNodeExpanded"))
		initializerStatements.WriteString(library.GongMarshallField(stage, "IsDatatypesNodeExpanded"))
		pointersInitializesStatements.WriteString(library.GongMarshallField(stage, "DatatypesWhoseNodeIsExpanded"))
		initializerStatements.WriteString(library.GongMarshallField(stage, "IsDiagramsNodeExpanded"))
		pointersInitializesStatements.WriteString(library.GongMarshallField(stage, "DiagramsWhoseNodeIsExpanded"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (spechierarchy *SpecHierarchy) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(spechierarchy.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(spechierarchy.GongMarshallField(stage, "Identifier"))
		initializerStatements.WriteString(spechierarchy.GongMarshallField(stage, "Description"))
		initializerStatements.WriteString(spechierarchy.GongMarshallField(stage, "LastChange"))
		initializerStatements.WriteString(spechierarchy.GongMarshallField(stage, "IsEditable"))
		initializerStatements.WriteString(spechierarchy.GongMarshallField(stage, "IsTableInternal"))
		pointersInitializesStatements.WriteString(spechierarchy.GongMarshallField(stage, "Object"))
		pointersInitializesStatements.WriteString(spechierarchy.GongMarshallField(stage, "Children"))
		initializerStatements.WriteString(spechierarchy.GongMarshallField(stage, "IsChildrenNodeExpanded"))
		pointersInitializesStatements.WriteString(spechierarchy.GongMarshallField(stage, "ChildrenWhoseNodeIsExpanded"))
		initializerStatements.WriteString(spechierarchy.GongMarshallField(stage, "ComputedPrefix"))
		initializerStatements.WriteString(spechierarchy.GongMarshallField(stage, "IsExpanded"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (specobject *SpecObject) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(specobject.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(specobject.GongMarshallField(stage, "Identifier"))
		initializerStatements.WriteString(specobject.GongMarshallField(stage, "Description"))
		initializerStatements.WriteString(specobject.GongMarshallField(stage, "LastChange"))
		pointersInitializesStatements.WriteString(specobject.GongMarshallField(stage, "Type"))
		initializerStatements.WriteString(specobject.GongMarshallField(stage, "PUID"))
		initializerStatements.WriteString(specobject.GongMarshallField(stage, "ChapterName"))
		initializerStatements.WriteString(specobject.GongMarshallField(stage, "Text"))
		pointersInitializesStatements.WriteString(specobject.GongMarshallField(stage, "Values"))
		initializerStatements.WriteString(specobject.GongMarshallField(stage, "ComputedPrefix"))
		initializerStatements.WriteString(specobject.GongMarshallField(stage, "IsExpanded"))
		initializerStatements.WriteString(specobject.GongMarshallField(stage, "LayoutDirection"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (specobjectshape *SpecObjectShape) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(specobjectshape.GongMarshallField(stage, "Name"))
		pointersInitializesStatements.WriteString(specobjectshape.GongMarshallField(stage, "SpecObject"))
		initializerStatements.WriteString(specobjectshape.GongMarshallField(stage, "X"))
		initializerStatements.WriteString(specobjectshape.GongMarshallField(stage, "Y"))
		initializerStatements.WriteString(specobjectshape.GongMarshallField(stage, "Width"))
		initializerStatements.WriteString(specobjectshape.GongMarshallField(stage, "Height"))
		initializerStatements.WriteString(specobjectshape.GongMarshallField(stage, "IsHidden"))
		initializerStatements.WriteString(specobjectshape.GongMarshallField(stage, "IsPresentationOverridden"))
		initializerStatements.WriteString(specobjectshape.GongMarshallField(stage, "Color"))
		initializerStatements.WriteString(specobjectshape.GongMarshallField(stage, "FillOpacity"))
		initializerStatements.WriteString(specobjectshape.GongMarshallField(stage, "Stroke"))
		initializerStatements.WriteString(specobjectshape.GongMarshallField(stage, "StrokeWidth"))
		initializerStatements.WriteString(specobjectshape.GongMarshallField(stage, "StrokeOpacity"))
		initializerStatements.WriteString(specobjectshape.GongMarshallField(stage, "StrokeDashArray"))
		initializerStatements.WriteString(specobjectshape.GongMarshallField(stage, "RX"))
		initializerStatements.WriteString(specobjectshape.GongMarshallField(stage, "FontSize"))
		initializerStatements.WriteString(specobjectshape.GongMarshallField(stage, "FontWeight"))
		initializerStatements.WriteString(specobjectshape.GongMarshallField(stage, "FontColor"))
		initializerStatements.WriteString(specobjectshape.GongMarshallField(stage, "IsLayoutDirectionDifferent"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (specobjecttype *SpecObjectType) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(specobjecttype.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(specobjecttype.GongMarshallField(stage, "Identifier"))
		initializerStatements.WriteString(specobjecttype.GongMarshallField(stage, "Description"))
		initializerStatements.WriteString(specobjecttype.GongMarshallField(stage, "LastChange"))
		pointersInitializesStatements.WriteString(specobjecttype.GongMarshallField(stage, "SpecAttributes"))
		initializerStatements.WriteString(specobjecttype.GongMarshallField(stage, "IsNodeExpanded"))
		initializerStatements.WriteString(specobjecttype.GongMarshallField(stage, "ShowIdentifier"))
		initializerStatements.WriteString(specobjecttype.GongMarshallField(stage, "ShowName"))
		initializerStatements.WriteString(specobjecttype.GongMarshallField(stage, "ShowRelations"))
		initializerStatements.WriteString(specobjecttype.GongMarshallField(stage, "IsHeading"))
		initializerStatements.WriteString(specobjecttype.GongMarshallField(stage, "ComputedPrefix"))
		initializerStatements.WriteString(specobjecttype.GongMarshallField(stage, "IsExpanded"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (specrelation *SpecRelation) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(specrelation.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(specrelation.GongMarshallField(stage, "Identifier"))
		initializerStatements.WriteString(specrelation.GongMarshallField(stage, "Description"))
		initializerStatements.WriteString(specrelation.GongMarshallField(stage, "LastChange"))
		pointersInitializesStatements.WriteString(specrelation.GongMarshallField(stage, "Type"))
		pointersInitializesStatements.WriteString(specrelation.GongMarshallField(stage, "Source"))
		pointersInitializesStatements.WriteString(specrelation.GongMarshallField(stage, "Target"))
		pointersInitializesStatements.WriteString(specrelation.GongMarshallField(stage, "Values"))
		initializerStatements.WriteString(specrelation.GongMarshallField(stage, "ComputedPrefix"))
		initializerStatements.WriteString(specrelation.GongMarshallField(stage, "IsExpanded"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (specrelationshape *SpecRelationShape) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(specrelationshape.GongMarshallField(stage, "Name"))
		pointersInitializesStatements.WriteString(specrelationshape.GongMarshallField(stage, "SpecRelation"))
		pointersInitializesStatements.WriteString(specrelationshape.GongMarshallField(stage, "Start"))
		pointersInitializesStatements.WriteString(specrelationshape.GongMarshallField(stage, "End"))
		initializerStatements.WriteString(specrelationshape.GongMarshallField(stage, "StartRatio"))
		initializerStatements.WriteString(specrelationshape.GongMarshallField(stage, "EndRatio"))
		initializerStatements.WriteString(specrelationshape.GongMarshallField(stage, "StartOrientation"))
		initializerStatements.WriteString(specrelationshape.GongMarshallField(stage, "EndOrientation"))
		initializerStatements.WriteString(specrelationshape.GongMarshallField(stage, "CornerOffsetRatio"))
		initializerStatements.WriteString(specrelationshape.GongMarshallField(stage, "IsHidden"))
		initializerStatements.WriteString(specrelationshape.GongMarshallField(stage, "IsPresentationOverridden"))
		initializerStatements.WriteString(specrelationshape.GongMarshallField(stage, "Stroke"))
		initializerStatements.WriteString(specrelationshape.GongMarshallField(stage, "StrokeWidth"))
		initializerStatements.WriteString(specrelationshape.GongMarshallField(stage, "StrokeOpacity"))
		initializerStatements.WriteString(specrelationshape.GongMarshallField(stage, "StrokeDashArray"))
		initializerStatements.WriteString(specrelationshape.GongMarshallField(stage, "FontSize"))
		initializerStatements.WriteString(specrelationshape.GongMarshallField(stage, "FontColor"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (specrelationtype *SpecRelationType) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(specrelationtype.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(specrelationtype.GongMarshallField(stage, "Identifier"))
		initializerStatements.WriteString(specrelationtype.GongMarshallField(stage, "Description"))
		initializerStatements.WriteString(specrelationtype.GongMarshallField(stage, "LastChange"))
		pointersInitializesStatements.WriteString(specrelationtype.GongMarshallField(stage, "SpecAttributes"))
		initializerStatements.WriteString(specrelationtype.GongMarshallField(stage, "ComputedPrefix"))
		initializerStatements.WriteString(specrelationtype.GongMarshallField(stage, "IsExpanded"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (specification *Specification) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(specification.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(specification.GongMarshallField(stage, "Identifier"))
		initializerStatements.WriteString(specification.GongMarshallField(stage, "Description"))
		initializerStatements.WriteString(specification.GongMarshallField(stage, "LastChange"))
		pointersInitializesStatements.WriteString(specification.GongMarshallField(stage, "Type"))
		pointersInitializesStatements.WriteString(specification.GongMarshallField(stage, "Children"))
		pointersInitializesStatements.WriteString(specification.GongMarshallField(stage, "Values"))
		initializerStatements.WriteString(specification.GongMarshallField(stage, "IsChildrenNodeExpanded"))
		pointersInitializesStatements.WriteString(specification.GongMarshallField(stage, "ChildrenWhoseNodeIsExpanded"))
		initializerStatements.WriteString(specification.GongMarshallField(stage, "IsNodeExpanded"))
		initializerStatements.WriteString(specification.GongMarshallField(stage, "IsSelected"))
		initializerStatements.WriteString(specification.GongMarshallField(stage, "IsWithHeadingNumbering"))
		initializerStatements.WriteString(specification.GongMarshallField(stage, "ComputedPrefix"))
		initializerStatements.WriteString(specification.GongMarshallField(stage, "IsExpanded"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (specificationtype *SpecificationType) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(specificationtype.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(specificationtype.GongMarshallField(stage, "Identifier"))
		initializerStatements.WriteString(specificationtype.GongMarshallField(stage, "Description"))
		initializerStatements.WriteString(specificationtype.GongMarshallField(stage, "LastChange"))
		pointersInitializesStatements.WriteString(specificationtype.GongMarshallField(stage, "SpecAttributes"))
		initializerStatements.WriteString(specificationtype.GongMarshallField(stage, "ComputedPrefix"))
		initializerStatements.WriteString(specificationtype.GongMarshallField(stage, "IsExpanded"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
