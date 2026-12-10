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
	modelsPackageName := "github.com/fullstack-lang/gong/lib/doc/go/models"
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
		for _, attributeshape := range __gong__sortStageSetInstances(stage.AttributeShapes, stage.AttributeShape_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			attributeshapeIdent := attributeshape.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.AttributeShape{Name: %s}).Stage(stage)", attributeshapeIdent, __gong__toRawStringLiteral(attributeshape.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", attributeshapeIdent, __gong__toRawStringLiteral(attributeshape.Name)))
			if str, ok := attributeshape.IdentifierMeta.(string); ok {
				values.WriteString(fmt.Sprintf("\n\t%s.IdentifierMeta = %s", attributeshapeIdent, str))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.FieldTypeAsString = %s", attributeshapeIdent, __gong__toRawStringLiteral(attributeshape.FieldTypeAsString)))
			values.WriteString(fmt.Sprintf("\n\t%s.Structname = %s", attributeshapeIdent, __gong__toRawStringLiteral(attributeshape.Structname)))
			values.WriteString(fmt.Sprintf("\n\t%s.Fieldtypename = %s", attributeshapeIdent, __gong__toRawStringLiteral(attributeshape.Fieldtypename)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", attributeshapeIdent, attributeshape.IsHidden))
		}
	}
	if stage != nil {
		for _, classdiagram := range __gong__sortStageSetInstances(stage.Classdiagrams, stage.Classdiagram_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			classdiagramIdent := classdiagram.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.Classdiagram{Name: %s}).Stage(stage)", classdiagramIdent, __gong__toRawStringLiteral(classdiagram.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", classdiagramIdent, __gong__toRawStringLiteral(classdiagram.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", classdiagramIdent, __gong__toRawStringLiteral(classdiagram.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsIncludedInStaticWebSite = %t", classdiagramIdent, classdiagram.IsIncludedInStaticWebSite))
			values.WriteString(fmt.Sprintf("\n\t%s.ShowNbInstances = %t", classdiagramIdent, classdiagram.ShowNbInstances))
			values.WriteString(fmt.Sprintf("\n\t%s.ShowMultiplicity = %t", classdiagramIdent, classdiagram.ShowMultiplicity))
			values.WriteString(fmt.Sprintf("\n\t%s.ShowLinkNames = %t", classdiagramIdent, classdiagram.ShowLinkNames))
			values.WriteString(fmt.Sprintf("\n\t%s.IsInRenameMode = %t", classdiagramIdent, classdiagram.IsInRenameMode))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", classdiagramIdent, classdiagram.IsExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.NodeGongStructsIsExpanded = %t", classdiagramIdent, classdiagram.NodeGongStructsIsExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.NodeGongStructNodeExpansion = %s", classdiagramIdent, __gong__toRawStringLiteral(classdiagram.NodeGongStructNodeExpansion)))
			values.WriteString(fmt.Sprintf("\n\t%s.NodeGongInterfacesIsExpanded = %t", classdiagramIdent, classdiagram.NodeGongInterfacesIsExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.NodeGongInterfaceNodeExpansion = %s", classdiagramIdent, __gong__toRawStringLiteral(classdiagram.NodeGongInterfaceNodeExpansion)))
			values.WriteString(fmt.Sprintf("\n\t%s.NodeGongEnumsIsExpanded = %t", classdiagramIdent, classdiagram.NodeGongEnumsIsExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.NodeGongEnumNodeExpansion = %s", classdiagramIdent, __gong__toRawStringLiteral(classdiagram.NodeGongEnumNodeExpansion)))
			values.WriteString(fmt.Sprintf("\n\t%s.NodeGongNotesIsExpanded = %t", classdiagramIdent, classdiagram.NodeGongNotesIsExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.NodeGongNoteNodeExpansion = %s", classdiagramIdent, __gong__toRawStringLiteral(classdiagram.NodeGongNoteNodeExpansion)))
			for _, elem := range classdiagram.GongStructShapes {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.GongStructShapes = append(%s.GongStructShapes, %s)", classdiagramIdent, classdiagramIdent, targetIdent))
			}
			for _, elem := range classdiagram.GongInterfaceShapes {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.GongInterfaceShapes = append(%s.GongInterfaceShapes, %s)", classdiagramIdent, classdiagramIdent, targetIdent))
			}
			for _, elem := range classdiagram.GongEnumShapes {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.GongEnumShapes = append(%s.GongEnumShapes, %s)", classdiagramIdent, classdiagramIdent, targetIdent))
			}
			for _, elem := range classdiagram.GongNoteShapes {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.GongNoteShapes = append(%s.GongNoteShapes, %s)", classdiagramIdent, classdiagramIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, diagrampackage := range __gong__sortStageSetInstances(stage.DiagramPackages, stage.DiagramPackage_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			diagrampackageIdent := diagrampackage.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.DiagramPackage{Name: %s}).Stage(stage)", diagrampackageIdent, __gong__toRawStringLiteral(diagrampackage.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", diagrampackageIdent, __gong__toRawStringLiteral(diagrampackage.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Path = %s", diagrampackageIdent, __gong__toRawStringLiteral(diagrampackage.Path)))
			values.WriteString(fmt.Sprintf("\n\t%s.GongModelPath = %s", diagrampackageIdent, __gong__toRawStringLiteral(diagrampackage.GongModelPath)))
			values.WriteString(fmt.Sprintf("\n\t%s.AbsolutePathToDiagramPackage = %s", diagrampackageIdent, __gong__toRawStringLiteral(diagrampackage.AbsolutePathToDiagramPackage)))
			for _, elem := range diagrampackage.Classdiagrams {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Classdiagrams = append(%s.Classdiagrams, %s)", diagrampackageIdent, diagrampackageIdent, targetIdent))
			}
			if diagrampackage.SelectedClassdiagram != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := diagrampackage.SelectedClassdiagram.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.SelectedClassdiagram = %s", diagrampackageIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, gongenumshape := range __gong__sortStageSetInstances(stage.GongEnumShapes, stage.GongEnumShape_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			gongenumshapeIdent := gongenumshape.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.GongEnumShape{Name: %s}).Stage(stage)", gongenumshapeIdent, __gong__toRawStringLiteral(gongenumshape.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", gongenumshapeIdent, __gong__toRawStringLiteral(gongenumshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", gongenumshapeIdent, gongenumshape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", gongenumshapeIdent, gongenumshape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", gongenumshapeIdent, gongenumshape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", gongenumshapeIdent, gongenumshape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", gongenumshapeIdent, gongenumshape.IsHidden))
			if str, ok := gongenumshape.IdentifierMeta.(string); ok {
				values.WriteString(fmt.Sprintf("\n\t%s.IdentifierMeta = %s", gongenumshapeIdent, str))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", gongenumshapeIdent, gongenumshape.IsExpanded))
			for _, elem := range gongenumshape.GongEnumValueShapes {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.GongEnumValueShapes = append(%s.GongEnumValueShapes, %s)", gongenumshapeIdent, gongenumshapeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, gongenumvalueshape := range __gong__sortStageSetInstances(stage.GongEnumValueShapes, stage.GongEnumValueShape_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			gongenumvalueshapeIdent := gongenumvalueshape.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.GongEnumValueShape{Name: %s}).Stage(stage)", gongenumvalueshapeIdent, __gong__toRawStringLiteral(gongenumvalueshape.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", gongenumvalueshapeIdent, __gong__toRawStringLiteral(gongenumvalueshape.Name)))
			if str, ok := gongenumvalueshape.IdentifierMeta.(string); ok {
				values.WriteString(fmt.Sprintf("\n\t%s.IdentifierMeta = %s", gongenumvalueshapeIdent, str))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", gongenumvalueshapeIdent, gongenumvalueshape.IsHidden))
		}
	}
	if stage != nil {
		for _, gonginterfacemethodshape := range __gong__sortStageSetInstances(stage.GongInterfaceMethodShapes, stage.GongInterfaceMethodShape_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			gonginterfacemethodshapeIdent := gonginterfacemethodshape.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.GongInterfaceMethodShape{Name: %s}).Stage(stage)", gonginterfacemethodshapeIdent, __gong__toRawStringLiteral(gonginterfacemethodshape.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", gonginterfacemethodshapeIdent, __gong__toRawStringLiteral(gonginterfacemethodshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Signature = %s", gonginterfacemethodshapeIdent, __gong__toRawStringLiteral(gonginterfacemethodshape.Signature)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", gonginterfacemethodshapeIdent, gonginterfacemethodshape.IsHidden))
		}
	}
	if stage != nil {
		for _, gonginterfaceshape := range __gong__sortStageSetInstances(stage.GongInterfaceShapes, stage.GongInterfaceShape_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			gonginterfaceshapeIdent := gonginterfaceshape.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.GongInterfaceShape{Name: %s}).Stage(stage)", gonginterfaceshapeIdent, __gong__toRawStringLiteral(gonginterfaceshape.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", gonginterfaceshapeIdent, __gong__toRawStringLiteral(gonginterfaceshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", gonginterfaceshapeIdent, gonginterfaceshape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", gonginterfaceshapeIdent, gonginterfaceshape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", gonginterfaceshapeIdent, gonginterfaceshape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", gonginterfaceshapeIdent, gonginterfaceshape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", gonginterfaceshapeIdent, gonginterfaceshape.IsHidden))
			if str, ok := gonginterfaceshape.IdentifierMeta.(string); ok {
				values.WriteString(fmt.Sprintf("\n\t%s.IdentifierMeta = %s", gonginterfaceshapeIdent, str))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", gonginterfaceshapeIdent, gonginterfaceshape.IsExpanded))
			for _, elem := range gonginterfaceshape.GongInterfaceMethodShapes {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.GongInterfaceMethodShapes = append(%s.GongInterfaceMethodShapes, %s)", gonginterfaceshapeIdent, gonginterfaceshapeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, gongnotelinkshape := range __gong__sortStageSetInstances(stage.GongNoteLinkShapes, stage.GongNoteLinkShape_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			gongnotelinkshapeIdent := gongnotelinkshape.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.GongNoteLinkShape{Name: %s}).Stage(stage)", gongnotelinkshapeIdent, __gong__toRawStringLiteral(gongnotelinkshape.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", gongnotelinkshapeIdent, __gong__toRawStringLiteral(gongnotelinkshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", gongnotelinkshapeIdent, __gong__toRawStringLiteral(gongnotelinkshape.Identifier)))
			if gongnotelinkshape.Type.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.Type = models.%s", gongnotelinkshapeIdent, gongnotelinkshape.Type.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.Type = \"\"", gongnotelinkshapeIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", gongnotelinkshapeIdent, gongnotelinkshape.IsHidden))
		}
	}
	if stage != nil {
		for _, gongnoteshape := range __gong__sortStageSetInstances(stage.GongNoteShapes, stage.GongNoteShape_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			gongnoteshapeIdent := gongnoteshape.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.GongNoteShape{Name: %s}).Stage(stage)", gongnoteshapeIdent, __gong__toRawStringLiteral(gongnoteshape.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", gongnoteshapeIdent, __gong__toRawStringLiteral(gongnoteshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", gongnoteshapeIdent, __gong__toRawStringLiteral(gongnoteshape.Identifier)))
			values.WriteString(fmt.Sprintf("\n\t%s.Body = %s", gongnoteshapeIdent, __gong__toRawStringLiteral(gongnoteshape.Body)))
			values.WriteString(fmt.Sprintf("\n\t%s.BodyHTML = %s", gongnoteshapeIdent, __gong__toRawStringLiteral(gongnoteshape.BodyHTML)))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", gongnoteshapeIdent, gongnoteshape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", gongnoteshapeIdent, gongnoteshape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", gongnoteshapeIdent, gongnoteshape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", gongnoteshapeIdent, gongnoteshape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", gongnoteshapeIdent, gongnoteshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.Matched = %t", gongnoteshapeIdent, gongnoteshape.Matched))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", gongnoteshapeIdent, gongnoteshape.IsExpanded))
			for _, elem := range gongnoteshape.GongNoteLinkShapes {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.GongNoteLinkShapes = append(%s.GongNoteLinkShapes, %s)", gongnoteshapeIdent, gongnoteshapeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, gongstructshape := range __gong__sortStageSetInstances(stage.GongStructShapes, stage.GongStructShape_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			gongstructshapeIdent := gongstructshape.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.GongStructShape{Name: %s}).Stage(stage)", gongstructshapeIdent, __gong__toRawStringLiteral(gongstructshape.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", gongstructshapeIdent, __gong__toRawStringLiteral(gongstructshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", gongstructshapeIdent, gongstructshape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", gongstructshapeIdent, gongstructshape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", gongstructshapeIdent, gongstructshape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", gongstructshapeIdent, gongstructshape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", gongstructshapeIdent, gongstructshape.IsHidden))
			if str, ok := gongstructshape.IdentifierMeta.(string); ok {
				values.WriteString(fmt.Sprintf("\n\t%s.IdentifierMeta = %s", gongstructshapeIdent, str))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.IsSelected = %t", gongstructshapeIdent, gongstructshape.IsSelected))
			for _, elem := range gongstructshape.AttributeShapes {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.AttributeShapes = append(%s.AttributeShapes, %s)", gongstructshapeIdent, gongstructshapeIdent, targetIdent))
			}
			for _, elem := range gongstructshape.LinkShapes {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.LinkShapes = append(%s.LinkShapes, %s)", gongstructshapeIdent, gongstructshapeIdent, targetIdent))
			}
			for _, elem := range gongstructshape.ImplementsLinkShapes {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.ImplementsLinkShapes = append(%s.ImplementsLinkShapes, %s)", gongstructshapeIdent, gongstructshapeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, implementslinkshape := range __gong__sortStageSetInstances(stage.ImplementsLinkShapes, stage.ImplementsLinkShape_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			implementslinkshapeIdent := implementslinkshape.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.ImplementsLinkShape{Name: %s}).Stage(stage)", implementslinkshapeIdent, __gong__toRawStringLiteral(implementslinkshape.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", implementslinkshapeIdent, __gong__toRawStringLiteral(implementslinkshape.Name)))
			if str, ok := implementslinkshape.IdentifierMeta.(string); ok {
				values.WriteString(fmt.Sprintf("\n\t%s.IdentifierMeta = %s", implementslinkshapeIdent, str))
			}
			if str, ok := implementslinkshape.InterfaceIdentifierMeta.(string); ok {
				values.WriteString(fmt.Sprintf("\n\t%s.InterfaceIdentifierMeta = %s", implementslinkshapeIdent, str))
			}
			if implementslinkshape.StartOrientation.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.StartOrientation = models.%s", implementslinkshapeIdent, implementslinkshape.StartOrientation.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.StartOrientation = \"\"", implementslinkshapeIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.StartRatio = %f", implementslinkshapeIdent, implementslinkshape.StartRatio))
			if implementslinkshape.EndOrientation.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.EndOrientation = models.%s", implementslinkshapeIdent, implementslinkshape.EndOrientation.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.EndOrientation = \"\"", implementslinkshapeIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.EndRatio = %f", implementslinkshapeIdent, implementslinkshape.EndRatio))
			values.WriteString(fmt.Sprintf("\n\t%s.CornerOffsetRatio = %f", implementslinkshapeIdent, implementslinkshape.CornerOffsetRatio))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", implementslinkshapeIdent, implementslinkshape.IsHidden))
		}
	}
	if stage != nil {
		for _, linkshape := range __gong__sortStageSetInstances(stage.LinkShapes, stage.LinkShape_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			linkshapeIdent := linkshape.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.LinkShape{Name: %s}).Stage(stage)", linkshapeIdent, __gong__toRawStringLiteral(linkshape.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", linkshapeIdent, __gong__toRawStringLiteral(linkshape.Name)))
			if str, ok := linkshape.IdentifierMeta.(string); ok {
				values.WriteString(fmt.Sprintf("\n\t%s.IdentifierMeta = %s", linkshapeIdent, str))
			}
			if str, ok := linkshape.FieldTypeIdentifierMeta.(string); ok {
				values.WriteString(fmt.Sprintf("\n\t%s.FieldTypeIdentifierMeta = %s", linkshapeIdent, str))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.FieldOffsetX = %f", linkshapeIdent, linkshape.FieldOffsetX))
			values.WriteString(fmt.Sprintf("\n\t%s.FieldOffsetY = %f", linkshapeIdent, linkshape.FieldOffsetY))
			if linkshape.TargetMultiplicity.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.TargetMultiplicity = models.%s", linkshapeIdent, linkshape.TargetMultiplicity.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.TargetMultiplicity = \"\"", linkshapeIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.TargetMultiplicityOffsetX = %f", linkshapeIdent, linkshape.TargetMultiplicityOffsetX))
			values.WriteString(fmt.Sprintf("\n\t%s.TargetMultiplicityOffsetY = %f", linkshapeIdent, linkshape.TargetMultiplicityOffsetY))
			if linkshape.SourceMultiplicity.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.SourceMultiplicity = models.%s", linkshapeIdent, linkshape.SourceMultiplicity.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.SourceMultiplicity = \"\"", linkshapeIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.SourceMultiplicityOffsetX = %f", linkshapeIdent, linkshape.SourceMultiplicityOffsetX))
			values.WriteString(fmt.Sprintf("\n\t%s.SourceMultiplicityOffsetY = %f", linkshapeIdent, linkshape.SourceMultiplicityOffsetY))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", linkshapeIdent, linkshape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", linkshapeIdent, linkshape.Y))
			if linkshape.StartOrientation.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.StartOrientation = models.%s", linkshapeIdent, linkshape.StartOrientation.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.StartOrientation = \"\"", linkshapeIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.StartRatio = %f", linkshapeIdent, linkshape.StartRatio))
			if linkshape.EndOrientation.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.EndOrientation = models.%s", linkshapeIdent, linkshape.EndOrientation.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.EndOrientation = \"\"", linkshapeIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.EndRatio = %f", linkshapeIdent, linkshape.EndRatio))
			values.WriteString(fmt.Sprintf("\n\t%s.CornerOffsetRatio = %f", linkshapeIdent, linkshape.CornerOffsetRatio))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", linkshapeIdent, linkshape.IsHidden))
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
go run github.com/fullstack-lang/gong/lib/doc/go/models/probe/cmd/probe@%s stage.go
*/
package %s

import (
	"slices"
	"time"

	"github.com/fullstack-lang/gong/lib/doc/go/models"%s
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

	if modelsPackageName != "" && modelsPackageName != "github.com/fullstack-lang/gong/lib/doc/go/models" {
		res = strings.ReplaceAll(res, "\"github.com/fullstack-lang/gong/lib/doc/go/models\"", fmt.Sprintf("%q", modelsPackageName))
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
	ident := gong_runtime.FormatExportIdentifier("doc", inst.GongGetGongstructName(), inst.GongGetOrder(stage))
	stage.SetInstanceExportIdent(inst, ident)
	return ident
}

// MarshallOwnDirectory marshals only this stage's own file (stage_doc.go) into dirPath
// and returns external persistence data import paths -> sourceDirs referenced by this stage.
func (stage *Stage) MarshallOwnDirectory(dirPath string) (map[string]string, error) {
	if err := os.MkdirAll(dirPath, 0755); err != nil {
		return nil, err
	}
	stageFilePath := filepath.Join(dirPath, "stage_doc.go")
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
	managedFiles["stage_doc.go"] = true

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
	managedFiles["stage_doc.go"] = true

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
	return "stage_doc.go"
}

// MarshallDirectoryFiles marshals the stage (and coordinated sub-stages) in memory as directory files
// (stage_doc.go, sub-stage files, and optionally go.mod), suitable for both native and WASM bridges.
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
	files["stage_doc.go"] = []byte(code)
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
// suitable for directory-based module persistence (exposing StageDoc).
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
		for _, ev := range gong_runtime.ScanBytesExportedVars("stage_doc.go", existingFileBytes) {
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
		for _, attributeshape := range __gong__sortStageSetInstances(stage.AttributeShapes, stage.AttributeShape_stagedOrder) {
			if stage.IsExternalInstance(attributeshape) {
				continue
			}
			attributeshapeIdent := strings.Replace(attributeshape.GongGetIdentifier(stage), "__models__", "__doc__", 1)
			isInstExported := stage.IsForcedExportInstance(attributeshape)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(attributeshape)
				stage.RecordKnownExport(expIdent, "AttributeShape", attributeshape.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &doc.AttributeShape{Name: %s}", expIdent, __gong__toRawStringLiteral(attributeshape.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", attributeshapeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&doc.AttributeShape{Name: %s}).Stage(stage)", attributeshapeIdent, __gong__toRawStringLiteral(attributeshape.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", attributeshapeIdent, __gong__toRawStringLiteral(attributeshape.Name)))
			if str, ok := attributeshape.IdentifierMeta.(string); ok {
				values.WriteString(fmt.Sprintf("\n\t%s.IdentifierMeta = %s", attributeshapeIdent, str))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.FieldTypeAsString = %s", attributeshapeIdent, __gong__toRawStringLiteral(attributeshape.FieldTypeAsString)))
			values.WriteString(fmt.Sprintf("\n\t%s.Structname = %s", attributeshapeIdent, __gong__toRawStringLiteral(attributeshape.Structname)))
			values.WriteString(fmt.Sprintf("\n\t%s.Fieldtypename = %s", attributeshapeIdent, __gong__toRawStringLiteral(attributeshape.Fieldtypename)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", attributeshapeIdent, attributeshape.IsHidden))
		}
	}
	if stage != nil {
		for _, classdiagram := range __gong__sortStageSetInstances(stage.Classdiagrams, stage.Classdiagram_stagedOrder) {
			if stage.IsExternalInstance(classdiagram) {
				continue
			}
			classdiagramIdent := strings.Replace(classdiagram.GongGetIdentifier(stage), "__models__", "__doc__", 1)
			isInstExported := stage.IsForcedExportInstance(classdiagram)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(classdiagram)
				stage.RecordKnownExport(expIdent, "Classdiagram", classdiagram.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &doc.Classdiagram{Name: %s}", expIdent, __gong__toRawStringLiteral(classdiagram.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", classdiagramIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&doc.Classdiagram{Name: %s}).Stage(stage)", classdiagramIdent, __gong__toRawStringLiteral(classdiagram.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", classdiagramIdent, __gong__toRawStringLiteral(classdiagram.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Description = %s", classdiagramIdent, __gong__toRawStringLiteral(classdiagram.Description)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsIncludedInStaticWebSite = %t", classdiagramIdent, classdiagram.IsIncludedInStaticWebSite))
			values.WriteString(fmt.Sprintf("\n\t%s.ShowNbInstances = %t", classdiagramIdent, classdiagram.ShowNbInstances))
			values.WriteString(fmt.Sprintf("\n\t%s.ShowMultiplicity = %t", classdiagramIdent, classdiagram.ShowMultiplicity))
			values.WriteString(fmt.Sprintf("\n\t%s.ShowLinkNames = %t", classdiagramIdent, classdiagram.ShowLinkNames))
			values.WriteString(fmt.Sprintf("\n\t%s.IsInRenameMode = %t", classdiagramIdent, classdiagram.IsInRenameMode))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", classdiagramIdent, classdiagram.IsExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.NodeGongStructsIsExpanded = %t", classdiagramIdent, classdiagram.NodeGongStructsIsExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.NodeGongStructNodeExpansion = %s", classdiagramIdent, __gong__toRawStringLiteral(classdiagram.NodeGongStructNodeExpansion)))
			values.WriteString(fmt.Sprintf("\n\t%s.NodeGongInterfacesIsExpanded = %t", classdiagramIdent, classdiagram.NodeGongInterfacesIsExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.NodeGongInterfaceNodeExpansion = %s", classdiagramIdent, __gong__toRawStringLiteral(classdiagram.NodeGongInterfaceNodeExpansion)))
			values.WriteString(fmt.Sprintf("\n\t%s.NodeGongEnumsIsExpanded = %t", classdiagramIdent, classdiagram.NodeGongEnumsIsExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.NodeGongEnumNodeExpansion = %s", classdiagramIdent, __gong__toRawStringLiteral(classdiagram.NodeGongEnumNodeExpansion)))
			values.WriteString(fmt.Sprintf("\n\t%s.NodeGongNotesIsExpanded = %t", classdiagramIdent, classdiagram.NodeGongNotesIsExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.NodeGongNoteNodeExpansion = %s", classdiagramIdent, __gong__toRawStringLiteral(classdiagram.NodeGongNoteNodeExpansion)))
			for _, elem := range classdiagram.GongStructShapes {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__doc__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.GongStructShapes = append(%s.GongStructShapes, %s)", classdiagramIdent, classdiagramIdent, targetIdent))
			}
			for _, elem := range classdiagram.GongInterfaceShapes {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__doc__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.GongInterfaceShapes = append(%s.GongInterfaceShapes, %s)", classdiagramIdent, classdiagramIdent, targetIdent))
			}
			for _, elem := range classdiagram.GongEnumShapes {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__doc__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.GongEnumShapes = append(%s.GongEnumShapes, %s)", classdiagramIdent, classdiagramIdent, targetIdent))
			}
			for _, elem := range classdiagram.GongNoteShapes {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__doc__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.GongNoteShapes = append(%s.GongNoteShapes, %s)", classdiagramIdent, classdiagramIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, diagrampackage := range __gong__sortStageSetInstances(stage.DiagramPackages, stage.DiagramPackage_stagedOrder) {
			if stage.IsExternalInstance(diagrampackage) {
				continue
			}
			diagrampackageIdent := strings.Replace(diagrampackage.GongGetIdentifier(stage), "__models__", "__doc__", 1)
			isInstExported := stage.IsForcedExportInstance(diagrampackage)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(diagrampackage)
				stage.RecordKnownExport(expIdent, "DiagramPackage", diagrampackage.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &doc.DiagramPackage{Name: %s}", expIdent, __gong__toRawStringLiteral(diagrampackage.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", diagrampackageIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&doc.DiagramPackage{Name: %s}).Stage(stage)", diagrampackageIdent, __gong__toRawStringLiteral(diagrampackage.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", diagrampackageIdent, __gong__toRawStringLiteral(diagrampackage.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Path = %s", diagrampackageIdent, __gong__toRawStringLiteral(diagrampackage.Path)))
			values.WriteString(fmt.Sprintf("\n\t%s.GongModelPath = %s", diagrampackageIdent, __gong__toRawStringLiteral(diagrampackage.GongModelPath)))
			values.WriteString(fmt.Sprintf("\n\t%s.AbsolutePathToDiagramPackage = %s", diagrampackageIdent, __gong__toRawStringLiteral(diagrampackage.AbsolutePathToDiagramPackage)))
			for _, elem := range diagrampackage.Classdiagrams {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__doc__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Classdiagrams = append(%s.Classdiagrams, %s)", diagrampackageIdent, diagrampackageIdent, targetIdent))
			}
			if diagrampackage.SelectedClassdiagram != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(diagrampackage.SelectedClassdiagram); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(diagrampackage.SelectedClassdiagram)
				} else {
					targetIdent = strings.Replace(diagrampackage.SelectedClassdiagram.GongGetIdentifier(stage), "__models__", "__doc__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.SelectedClassdiagram = %s", diagrampackageIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, gongenumshape := range __gong__sortStageSetInstances(stage.GongEnumShapes, stage.GongEnumShape_stagedOrder) {
			if stage.IsExternalInstance(gongenumshape) {
				continue
			}
			gongenumshapeIdent := strings.Replace(gongenumshape.GongGetIdentifier(stage), "__models__", "__doc__", 1)
			isInstExported := stage.IsForcedExportInstance(gongenumshape)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(gongenumshape)
				stage.RecordKnownExport(expIdent, "GongEnumShape", gongenumshape.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &doc.GongEnumShape{Name: %s}", expIdent, __gong__toRawStringLiteral(gongenumshape.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", gongenumshapeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&doc.GongEnumShape{Name: %s}).Stage(stage)", gongenumshapeIdent, __gong__toRawStringLiteral(gongenumshape.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", gongenumshapeIdent, __gong__toRawStringLiteral(gongenumshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", gongenumshapeIdent, gongenumshape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", gongenumshapeIdent, gongenumshape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", gongenumshapeIdent, gongenumshape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", gongenumshapeIdent, gongenumshape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", gongenumshapeIdent, gongenumshape.IsHidden))
			if str, ok := gongenumshape.IdentifierMeta.(string); ok {
				values.WriteString(fmt.Sprintf("\n\t%s.IdentifierMeta = %s", gongenumshapeIdent, str))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", gongenumshapeIdent, gongenumshape.IsExpanded))
			for _, elem := range gongenumshape.GongEnumValueShapes {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__doc__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.GongEnumValueShapes = append(%s.GongEnumValueShapes, %s)", gongenumshapeIdent, gongenumshapeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, gongenumvalueshape := range __gong__sortStageSetInstances(stage.GongEnumValueShapes, stage.GongEnumValueShape_stagedOrder) {
			if stage.IsExternalInstance(gongenumvalueshape) {
				continue
			}
			gongenumvalueshapeIdent := strings.Replace(gongenumvalueshape.GongGetIdentifier(stage), "__models__", "__doc__", 1)
			isInstExported := stage.IsForcedExportInstance(gongenumvalueshape)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(gongenumvalueshape)
				stage.RecordKnownExport(expIdent, "GongEnumValueShape", gongenumvalueshape.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &doc.GongEnumValueShape{Name: %s}", expIdent, __gong__toRawStringLiteral(gongenumvalueshape.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", gongenumvalueshapeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&doc.GongEnumValueShape{Name: %s}).Stage(stage)", gongenumvalueshapeIdent, __gong__toRawStringLiteral(gongenumvalueshape.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", gongenumvalueshapeIdent, __gong__toRawStringLiteral(gongenumvalueshape.Name)))
			if str, ok := gongenumvalueshape.IdentifierMeta.(string); ok {
				values.WriteString(fmt.Sprintf("\n\t%s.IdentifierMeta = %s", gongenumvalueshapeIdent, str))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", gongenumvalueshapeIdent, gongenumvalueshape.IsHidden))
		}
	}
	if stage != nil {
		for _, gonginterfacemethodshape := range __gong__sortStageSetInstances(stage.GongInterfaceMethodShapes, stage.GongInterfaceMethodShape_stagedOrder) {
			if stage.IsExternalInstance(gonginterfacemethodshape) {
				continue
			}
			gonginterfacemethodshapeIdent := strings.Replace(gonginterfacemethodshape.GongGetIdentifier(stage), "__models__", "__doc__", 1)
			isInstExported := stage.IsForcedExportInstance(gonginterfacemethodshape)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(gonginterfacemethodshape)
				stage.RecordKnownExport(expIdent, "GongInterfaceMethodShape", gonginterfacemethodshape.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &doc.GongInterfaceMethodShape{Name: %s}", expIdent, __gong__toRawStringLiteral(gonginterfacemethodshape.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", gonginterfacemethodshapeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&doc.GongInterfaceMethodShape{Name: %s}).Stage(stage)", gonginterfacemethodshapeIdent, __gong__toRawStringLiteral(gonginterfacemethodshape.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", gonginterfacemethodshapeIdent, __gong__toRawStringLiteral(gonginterfacemethodshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Signature = %s", gonginterfacemethodshapeIdent, __gong__toRawStringLiteral(gonginterfacemethodshape.Signature)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", gonginterfacemethodshapeIdent, gonginterfacemethodshape.IsHidden))
		}
	}
	if stage != nil {
		for _, gonginterfaceshape := range __gong__sortStageSetInstances(stage.GongInterfaceShapes, stage.GongInterfaceShape_stagedOrder) {
			if stage.IsExternalInstance(gonginterfaceshape) {
				continue
			}
			gonginterfaceshapeIdent := strings.Replace(gonginterfaceshape.GongGetIdentifier(stage), "__models__", "__doc__", 1)
			isInstExported := stage.IsForcedExportInstance(gonginterfaceshape)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(gonginterfaceshape)
				stage.RecordKnownExport(expIdent, "GongInterfaceShape", gonginterfaceshape.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &doc.GongInterfaceShape{Name: %s}", expIdent, __gong__toRawStringLiteral(gonginterfaceshape.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", gonginterfaceshapeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&doc.GongInterfaceShape{Name: %s}).Stage(stage)", gonginterfaceshapeIdent, __gong__toRawStringLiteral(gonginterfaceshape.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", gonginterfaceshapeIdent, __gong__toRawStringLiteral(gonginterfaceshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", gonginterfaceshapeIdent, gonginterfaceshape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", gonginterfaceshapeIdent, gonginterfaceshape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", gonginterfaceshapeIdent, gonginterfaceshape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", gonginterfaceshapeIdent, gonginterfaceshape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", gonginterfaceshapeIdent, gonginterfaceshape.IsHidden))
			if str, ok := gonginterfaceshape.IdentifierMeta.(string); ok {
				values.WriteString(fmt.Sprintf("\n\t%s.IdentifierMeta = %s", gonginterfaceshapeIdent, str))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", gonginterfaceshapeIdent, gonginterfaceshape.IsExpanded))
			for _, elem := range gonginterfaceshape.GongInterfaceMethodShapes {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__doc__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.GongInterfaceMethodShapes = append(%s.GongInterfaceMethodShapes, %s)", gonginterfaceshapeIdent, gonginterfaceshapeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, gongnotelinkshape := range __gong__sortStageSetInstances(stage.GongNoteLinkShapes, stage.GongNoteLinkShape_stagedOrder) {
			if stage.IsExternalInstance(gongnotelinkshape) {
				continue
			}
			gongnotelinkshapeIdent := strings.Replace(gongnotelinkshape.GongGetIdentifier(stage), "__models__", "__doc__", 1)
			isInstExported := stage.IsForcedExportInstance(gongnotelinkshape)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(gongnotelinkshape)
				stage.RecordKnownExport(expIdent, "GongNoteLinkShape", gongnotelinkshape.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &doc.GongNoteLinkShape{Name: %s}", expIdent, __gong__toRawStringLiteral(gongnotelinkshape.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", gongnotelinkshapeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&doc.GongNoteLinkShape{Name: %s}).Stage(stage)", gongnotelinkshapeIdent, __gong__toRawStringLiteral(gongnotelinkshape.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", gongnotelinkshapeIdent, __gong__toRawStringLiteral(gongnotelinkshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", gongnotelinkshapeIdent, __gong__toRawStringLiteral(gongnotelinkshape.Identifier)))
			if gongnotelinkshape.Type.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.Type = doc.%s", gongnotelinkshapeIdent, gongnotelinkshape.Type.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.Type = \"\"", gongnotelinkshapeIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", gongnotelinkshapeIdent, gongnotelinkshape.IsHidden))
		}
	}
	if stage != nil {
		for _, gongnoteshape := range __gong__sortStageSetInstances(stage.GongNoteShapes, stage.GongNoteShape_stagedOrder) {
			if stage.IsExternalInstance(gongnoteshape) {
				continue
			}
			gongnoteshapeIdent := strings.Replace(gongnoteshape.GongGetIdentifier(stage), "__models__", "__doc__", 1)
			isInstExported := stage.IsForcedExportInstance(gongnoteshape)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(gongnoteshape)
				stage.RecordKnownExport(expIdent, "GongNoteShape", gongnoteshape.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &doc.GongNoteShape{Name: %s}", expIdent, __gong__toRawStringLiteral(gongnoteshape.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", gongnoteshapeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&doc.GongNoteShape{Name: %s}).Stage(stage)", gongnoteshapeIdent, __gong__toRawStringLiteral(gongnoteshape.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", gongnoteshapeIdent, __gong__toRawStringLiteral(gongnoteshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Identifier = %s", gongnoteshapeIdent, __gong__toRawStringLiteral(gongnoteshape.Identifier)))
			values.WriteString(fmt.Sprintf("\n\t%s.Body = %s", gongnoteshapeIdent, __gong__toRawStringLiteral(gongnoteshape.Body)))
			values.WriteString(fmt.Sprintf("\n\t%s.BodyHTML = %s", gongnoteshapeIdent, __gong__toRawStringLiteral(gongnoteshape.BodyHTML)))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", gongnoteshapeIdent, gongnoteshape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", gongnoteshapeIdent, gongnoteshape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", gongnoteshapeIdent, gongnoteshape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", gongnoteshapeIdent, gongnoteshape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", gongnoteshapeIdent, gongnoteshape.IsHidden))
			values.WriteString(fmt.Sprintf("\n\t%s.Matched = %t", gongnoteshapeIdent, gongnoteshape.Matched))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", gongnoteshapeIdent, gongnoteshape.IsExpanded))
			for _, elem := range gongnoteshape.GongNoteLinkShapes {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__doc__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.GongNoteLinkShapes = append(%s.GongNoteLinkShapes, %s)", gongnoteshapeIdent, gongnoteshapeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, gongstructshape := range __gong__sortStageSetInstances(stage.GongStructShapes, stage.GongStructShape_stagedOrder) {
			if stage.IsExternalInstance(gongstructshape) {
				continue
			}
			gongstructshapeIdent := strings.Replace(gongstructshape.GongGetIdentifier(stage), "__models__", "__doc__", 1)
			isInstExported := stage.IsForcedExportInstance(gongstructshape)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(gongstructshape)
				stage.RecordKnownExport(expIdent, "GongStructShape", gongstructshape.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &doc.GongStructShape{Name: %s}", expIdent, __gong__toRawStringLiteral(gongstructshape.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", gongstructshapeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&doc.GongStructShape{Name: %s}).Stage(stage)", gongstructshapeIdent, __gong__toRawStringLiteral(gongstructshape.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", gongstructshapeIdent, __gong__toRawStringLiteral(gongstructshape.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", gongstructshapeIdent, gongstructshape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", gongstructshapeIdent, gongstructshape.Y))
			values.WriteString(fmt.Sprintf("\n\t%s.Width = %f", gongstructshapeIdent, gongstructshape.Width))
			values.WriteString(fmt.Sprintf("\n\t%s.Height = %f", gongstructshapeIdent, gongstructshape.Height))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", gongstructshapeIdent, gongstructshape.IsHidden))
			if str, ok := gongstructshape.IdentifierMeta.(string); ok {
				values.WriteString(fmt.Sprintf("\n\t%s.IdentifierMeta = %s", gongstructshapeIdent, str))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.IsSelected = %t", gongstructshapeIdent, gongstructshape.IsSelected))
			for _, elem := range gongstructshape.AttributeShapes {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__doc__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.AttributeShapes = append(%s.AttributeShapes, %s)", gongstructshapeIdent, gongstructshapeIdent, targetIdent))
			}
			for _, elem := range gongstructshape.LinkShapes {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__doc__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.LinkShapes = append(%s.LinkShapes, %s)", gongstructshapeIdent, gongstructshapeIdent, targetIdent))
			}
			for _, elem := range gongstructshape.ImplementsLinkShapes {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__doc__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.ImplementsLinkShapes = append(%s.ImplementsLinkShapes, %s)", gongstructshapeIdent, gongstructshapeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, implementslinkshape := range __gong__sortStageSetInstances(stage.ImplementsLinkShapes, stage.ImplementsLinkShape_stagedOrder) {
			if stage.IsExternalInstance(implementslinkshape) {
				continue
			}
			implementslinkshapeIdent := strings.Replace(implementslinkshape.GongGetIdentifier(stage), "__models__", "__doc__", 1)
			isInstExported := stage.IsForcedExportInstance(implementslinkshape)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(implementslinkshape)
				stage.RecordKnownExport(expIdent, "ImplementsLinkShape", implementslinkshape.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &doc.ImplementsLinkShape{Name: %s}", expIdent, __gong__toRawStringLiteral(implementslinkshape.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", implementslinkshapeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&doc.ImplementsLinkShape{Name: %s}).Stage(stage)", implementslinkshapeIdent, __gong__toRawStringLiteral(implementslinkshape.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", implementslinkshapeIdent, __gong__toRawStringLiteral(implementslinkshape.Name)))
			if str, ok := implementslinkshape.IdentifierMeta.(string); ok {
				values.WriteString(fmt.Sprintf("\n\t%s.IdentifierMeta = %s", implementslinkshapeIdent, str))
			}
			if str, ok := implementslinkshape.InterfaceIdentifierMeta.(string); ok {
				values.WriteString(fmt.Sprintf("\n\t%s.InterfaceIdentifierMeta = %s", implementslinkshapeIdent, str))
			}
			if implementslinkshape.StartOrientation.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.StartOrientation = doc.%s", implementslinkshapeIdent, implementslinkshape.StartOrientation.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.StartOrientation = \"\"", implementslinkshapeIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.StartRatio = %f", implementslinkshapeIdent, implementslinkshape.StartRatio))
			if implementslinkshape.EndOrientation.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.EndOrientation = doc.%s", implementslinkshapeIdent, implementslinkshape.EndOrientation.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.EndOrientation = \"\"", implementslinkshapeIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.EndRatio = %f", implementslinkshapeIdent, implementslinkshape.EndRatio))
			values.WriteString(fmt.Sprintf("\n\t%s.CornerOffsetRatio = %f", implementslinkshapeIdent, implementslinkshape.CornerOffsetRatio))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", implementslinkshapeIdent, implementslinkshape.IsHidden))
		}
	}
	if stage != nil {
		for _, linkshape := range __gong__sortStageSetInstances(stage.LinkShapes, stage.LinkShape_stagedOrder) {
			if stage.IsExternalInstance(linkshape) {
				continue
			}
			linkshapeIdent := strings.Replace(linkshape.GongGetIdentifier(stage), "__models__", "__doc__", 1)
			isInstExported := stage.IsForcedExportInstance(linkshape)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(linkshape)
				stage.RecordKnownExport(expIdent, "LinkShape", linkshape.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &doc.LinkShape{Name: %s}", expIdent, __gong__toRawStringLiteral(linkshape.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", linkshapeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&doc.LinkShape{Name: %s}).Stage(stage)", linkshapeIdent, __gong__toRawStringLiteral(linkshape.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", linkshapeIdent, __gong__toRawStringLiteral(linkshape.Name)))
			if str, ok := linkshape.IdentifierMeta.(string); ok {
				values.WriteString(fmt.Sprintf("\n\t%s.IdentifierMeta = %s", linkshapeIdent, str))
			}
			if str, ok := linkshape.FieldTypeIdentifierMeta.(string); ok {
				values.WriteString(fmt.Sprintf("\n\t%s.FieldTypeIdentifierMeta = %s", linkshapeIdent, str))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.FieldOffsetX = %f", linkshapeIdent, linkshape.FieldOffsetX))
			values.WriteString(fmt.Sprintf("\n\t%s.FieldOffsetY = %f", linkshapeIdent, linkshape.FieldOffsetY))
			if linkshape.TargetMultiplicity.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.TargetMultiplicity = doc.%s", linkshapeIdent, linkshape.TargetMultiplicity.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.TargetMultiplicity = \"\"", linkshapeIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.TargetMultiplicityOffsetX = %f", linkshapeIdent, linkshape.TargetMultiplicityOffsetX))
			values.WriteString(fmt.Sprintf("\n\t%s.TargetMultiplicityOffsetY = %f", linkshapeIdent, linkshape.TargetMultiplicityOffsetY))
			if linkshape.SourceMultiplicity.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.SourceMultiplicity = doc.%s", linkshapeIdent, linkshape.SourceMultiplicity.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.SourceMultiplicity = \"\"", linkshapeIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.SourceMultiplicityOffsetX = %f", linkshapeIdent, linkshape.SourceMultiplicityOffsetX))
			values.WriteString(fmt.Sprintf("\n\t%s.SourceMultiplicityOffsetY = %f", linkshapeIdent, linkshape.SourceMultiplicityOffsetY))
			values.WriteString(fmt.Sprintf("\n\t%s.X = %f", linkshapeIdent, linkshape.X))
			values.WriteString(fmt.Sprintf("\n\t%s.Y = %f", linkshapeIdent, linkshape.Y))
			if linkshape.StartOrientation.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.StartOrientation = doc.%s", linkshapeIdent, linkshape.StartOrientation.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.StartOrientation = \"\"", linkshapeIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.StartRatio = %f", linkshapeIdent, linkshape.StartRatio))
			if linkshape.EndOrientation.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.EndOrientation = doc.%s", linkshapeIdent, linkshape.EndOrientation.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.EndOrientation = \"\"", linkshapeIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.EndRatio = %f", linkshapeIdent, linkshape.EndRatio))
			values.WriteString(fmt.Sprintf("\n\t%s.CornerOffsetRatio = %f", linkshapeIdent, linkshape.CornerOffsetRatio))
			values.WriteString(fmt.Sprintf("\n\t%s.IsHidden = %t", linkshapeIdent, linkshape.IsHidden))
		}
	}
	validLocalStructs := map[string]bool{"AttributeShape": true, "Classdiagram": true, "DiagramPackage": true, "GongEnumShape": true, "GongEnumValueShape": true, "GongInterfaceMethodShape": true, "GongInterfaceShape": true, "GongNoteLinkShape": true, "GongNoteShape": true, "GongStructShape": true, "ImplementsLinkShape": true, "LinkShape": true}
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
			exportedVars.WriteString(fmt.Sprintf("\n// Deprecated: unstaged\nvar %s *doc.%s = nil", ke.ExportIdent, ke.StructName))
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

	doc "github.com/fullstack-lang/gong/lib/doc/go/models"%s%s
)

var (
	_ time.Time
	_ = slices.Index[[]int, int]

	_ *doc.Stage
)%s%s

// StageDoc stages objects into stage
func StageDoc(stage *doc.Stage) {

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
func (attributeshape *AttributeShape) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := attributeshape.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", attributeshape.Name)
	case "IdentifierMeta":
		if str, ok := attributeshape.IdentifierMeta.(string); ok {
			res = __gong__marshallMeta(ident, "IdentifierMeta", str)
		}
	case "FieldTypeAsString":
		res = __gong__marshallString(ident, "FieldTypeAsString", attributeshape.FieldTypeAsString)
	case "Structname":
		res = __gong__marshallString(ident, "Structname", attributeshape.Structname)
	case "Fieldtypename":
		res = __gong__marshallString(ident, "Fieldtypename", attributeshape.Fieldtypename)
	case "IsHidden":
		res = __gong__marshallBool(ident, "IsHidden", attributeshape.IsHidden)

	default:
		log.Panicf("Unknown field %s for Gongstruct AttributeShape", fieldName)
	}
	return
}

func (classdiagram *Classdiagram) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := classdiagram.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", classdiagram.Name)
	case "Description":
		res = __gong__marshallString(ident, "Description", classdiagram.Description)
	case "IsIncludedInStaticWebSite":
		res = __gong__marshallBool(ident, "IsIncludedInStaticWebSite", classdiagram.IsIncludedInStaticWebSite)
	case "ShowNbInstances":
		res = __gong__marshallBool(ident, "ShowNbInstances", classdiagram.ShowNbInstances)
	case "ShowMultiplicity":
		res = __gong__marshallBool(ident, "ShowMultiplicity", classdiagram.ShowMultiplicity)
	case "ShowLinkNames":
		res = __gong__marshallBool(ident, "ShowLinkNames", classdiagram.ShowLinkNames)
	case "IsInRenameMode":
		res = __gong__marshallBool(ident, "IsInRenameMode", classdiagram.IsInRenameMode)
	case "IsExpanded":
		res = __gong__marshallBool(ident, "IsExpanded", classdiagram.IsExpanded)
	case "NodeGongStructsIsExpanded":
		res = __gong__marshallBool(ident, "NodeGongStructsIsExpanded", classdiagram.NodeGongStructsIsExpanded)
	case "NodeGongStructNodeExpansion":
		res = __gong__marshallString(ident, "NodeGongStructNodeExpansion", classdiagram.NodeGongStructNodeExpansion)
	case "NodeGongInterfacesIsExpanded":
		res = __gong__marshallBool(ident, "NodeGongInterfacesIsExpanded", classdiagram.NodeGongInterfacesIsExpanded)
	case "NodeGongInterfaceNodeExpansion":
		res = __gong__marshallString(ident, "NodeGongInterfaceNodeExpansion", classdiagram.NodeGongInterfaceNodeExpansion)
	case "NodeGongEnumsIsExpanded":
		res = __gong__marshallBool(ident, "NodeGongEnumsIsExpanded", classdiagram.NodeGongEnumsIsExpanded)
	case "NodeGongEnumNodeExpansion":
		res = __gong__marshallString(ident, "NodeGongEnumNodeExpansion", classdiagram.NodeGongEnumNodeExpansion)
	case "NodeGongNotesIsExpanded":
		res = __gong__marshallBool(ident, "NodeGongNotesIsExpanded", classdiagram.NodeGongNotesIsExpanded)
	case "NodeGongNoteNodeExpansion":
		res = __gong__marshallString(ident, "NodeGongNoteNodeExpansion", classdiagram.NodeGongNoteNodeExpansion)

	case "GongStructShapes":
		var sb strings.Builder
		for _, _gongstructshape := range classdiagram.GongStructShapes {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "GongStructShapes", _gongstructshape.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "GongInterfaceShapes":
		var sb strings.Builder
		for _, _gonginterfaceshape := range classdiagram.GongInterfaceShapes {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "GongInterfaceShapes", _gonginterfaceshape.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "GongEnumShapes":
		var sb strings.Builder
		for _, _gongenumshape := range classdiagram.GongEnumShapes {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "GongEnumShapes", _gongenumshape.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "GongNoteShapes":
		var sb strings.Builder
		for _, _gongnoteshape := range classdiagram.GongNoteShapes {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "GongNoteShapes", _gongnoteshape.GongGetIdentifier(stage)))
		}
		res = sb.String()
	default:
		log.Panicf("Unknown field %s for Gongstruct Classdiagram", fieldName)
	}
	return
}

func (diagrampackage *DiagramPackage) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := diagrampackage.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", diagrampackage.Name)
	case "Path":
		res = __gong__marshallString(ident, "Path", diagrampackage.Path)
	case "GongModelPath":
		res = __gong__marshallString(ident, "GongModelPath", diagrampackage.GongModelPath)
	case "AbsolutePathToDiagramPackage":
		res = __gong__marshallString(ident, "AbsolutePathToDiagramPackage", diagrampackage.AbsolutePathToDiagramPackage)

	case "Classdiagrams":
		var sb strings.Builder
		for _, _classdiagram := range diagrampackage.Classdiagrams {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Classdiagrams", _classdiagram.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "SelectedClassdiagram":
		if diagrampackage.SelectedClassdiagram != nil {
			res = __gong__marshallPointer(ident, "SelectedClassdiagram", diagrampackage.SelectedClassdiagram.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "SelectedClassdiagram", "nil")
		}
	default:
		log.Panicf("Unknown field %s for Gongstruct DiagramPackage", fieldName)
	}
	return
}

func (gongenumshape *GongEnumShape) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := gongenumshape.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", gongenumshape.Name)
	case "X":
		res = __gong__marshallFloat(ident, "X", gongenumshape.X)
	case "Y":
		res = __gong__marshallFloat(ident, "Y", gongenumshape.Y)
	case "Width":
		res = __gong__marshallFloat(ident, "Width", gongenumshape.Width)
	case "Height":
		res = __gong__marshallFloat(ident, "Height", gongenumshape.Height)
	case "IsHidden":
		res = __gong__marshallBool(ident, "IsHidden", gongenumshape.IsHidden)
	case "IdentifierMeta":
		if str, ok := gongenumshape.IdentifierMeta.(string); ok {
			res = __gong__marshallMeta(ident, "IdentifierMeta", str)
		}
	case "IsExpanded":
		res = __gong__marshallBool(ident, "IsExpanded", gongenumshape.IsExpanded)

	case "GongEnumValueShapes":
		var sb strings.Builder
		for _, _gongenumvalueshape := range gongenumshape.GongEnumValueShapes {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "GongEnumValueShapes", _gongenumvalueshape.GongGetIdentifier(stage)))
		}
		res = sb.String()
	default:
		log.Panicf("Unknown field %s for Gongstruct GongEnumShape", fieldName)
	}
	return
}

func (gongenumvalueshape *GongEnumValueShape) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := gongenumvalueshape.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", gongenumvalueshape.Name)
	case "IdentifierMeta":
		if str, ok := gongenumvalueshape.IdentifierMeta.(string); ok {
			res = __gong__marshallMeta(ident, "IdentifierMeta", str)
		}
	case "IsHidden":
		res = __gong__marshallBool(ident, "IsHidden", gongenumvalueshape.IsHidden)

	default:
		log.Panicf("Unknown field %s for Gongstruct GongEnumValueShape", fieldName)
	}
	return
}

func (gonginterfacemethodshape *GongInterfaceMethodShape) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := gonginterfacemethodshape.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", gonginterfacemethodshape.Name)
	case "Signature":
		res = __gong__marshallString(ident, "Signature", gonginterfacemethodshape.Signature)
	case "IsHidden":
		res = __gong__marshallBool(ident, "IsHidden", gonginterfacemethodshape.IsHidden)

	default:
		log.Panicf("Unknown field %s for Gongstruct GongInterfaceMethodShape", fieldName)
	}
	return
}

func (gonginterfaceshape *GongInterfaceShape) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := gonginterfaceshape.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", gonginterfaceshape.Name)
	case "X":
		res = __gong__marshallFloat(ident, "X", gonginterfaceshape.X)
	case "Y":
		res = __gong__marshallFloat(ident, "Y", gonginterfaceshape.Y)
	case "Width":
		res = __gong__marshallFloat(ident, "Width", gonginterfaceshape.Width)
	case "Height":
		res = __gong__marshallFloat(ident, "Height", gonginterfaceshape.Height)
	case "IsHidden":
		res = __gong__marshallBool(ident, "IsHidden", gonginterfaceshape.IsHidden)
	case "IdentifierMeta":
		if str, ok := gonginterfaceshape.IdentifierMeta.(string); ok {
			res = __gong__marshallMeta(ident, "IdentifierMeta", str)
		}
	case "IsExpanded":
		res = __gong__marshallBool(ident, "IsExpanded", gonginterfaceshape.IsExpanded)

	case "GongInterfaceMethodShapes":
		var sb strings.Builder
		for _, _gonginterfacemethodshape := range gonginterfaceshape.GongInterfaceMethodShapes {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "GongInterfaceMethodShapes", _gonginterfacemethodshape.GongGetIdentifier(stage)))
		}
		res = sb.String()
	default:
		log.Panicf("Unknown field %s for Gongstruct GongInterfaceShape", fieldName)
	}
	return
}

func (gongnotelinkshape *GongNoteLinkShape) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := gongnotelinkshape.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", gongnotelinkshape.Name)
	case "Identifier":
		res = __gong__marshallString(ident, "Identifier", gongnotelinkshape.Identifier)
	case "Type":
		res = __gong__marshallEnumString(ident, "Type", gongnotelinkshape.Type.ToCodeString())
	case "IsHidden":
		res = __gong__marshallBool(ident, "IsHidden", gongnotelinkshape.IsHidden)

	default:
		log.Panicf("Unknown field %s for Gongstruct GongNoteLinkShape", fieldName)
	}
	return
}

func (gongnoteshape *GongNoteShape) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := gongnoteshape.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", gongnoteshape.Name)
	case "Identifier":
		res = __gong__marshallString(ident, "Identifier", gongnoteshape.Identifier)
	case "Body":
		res = __gong__marshallString(ident, "Body", gongnoteshape.Body)
	case "BodyHTML":
		res = __gong__marshallString(ident, "BodyHTML", gongnoteshape.BodyHTML)
	case "X":
		res = __gong__marshallFloat(ident, "X", gongnoteshape.X)
	case "Y":
		res = __gong__marshallFloat(ident, "Y", gongnoteshape.Y)
	case "Width":
		res = __gong__marshallFloat(ident, "Width", gongnoteshape.Width)
	case "Height":
		res = __gong__marshallFloat(ident, "Height", gongnoteshape.Height)
	case "IsHidden":
		res = __gong__marshallBool(ident, "IsHidden", gongnoteshape.IsHidden)
	case "Matched":
		res = __gong__marshallBool(ident, "Matched", gongnoteshape.Matched)
	case "IsExpanded":
		res = __gong__marshallBool(ident, "IsExpanded", gongnoteshape.IsExpanded)

	case "GongNoteLinkShapes":
		var sb strings.Builder
		for _, _gongnotelinkshape := range gongnoteshape.GongNoteLinkShapes {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "GongNoteLinkShapes", _gongnotelinkshape.GongGetIdentifier(stage)))
		}
		res = sb.String()
	default:
		log.Panicf("Unknown field %s for Gongstruct GongNoteShape", fieldName)
	}
	return
}

func (gongstructshape *GongStructShape) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := gongstructshape.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", gongstructshape.Name)
	case "X":
		res = __gong__marshallFloat(ident, "X", gongstructshape.X)
	case "Y":
		res = __gong__marshallFloat(ident, "Y", gongstructshape.Y)
	case "Width":
		res = __gong__marshallFloat(ident, "Width", gongstructshape.Width)
	case "Height":
		res = __gong__marshallFloat(ident, "Height", gongstructshape.Height)
	case "IsHidden":
		res = __gong__marshallBool(ident, "IsHidden", gongstructshape.IsHidden)
	case "IdentifierMeta":
		if str, ok := gongstructshape.IdentifierMeta.(string); ok {
			res = __gong__marshallMeta(ident, "IdentifierMeta", str)
		}
	case "IsSelected":
		res = __gong__marshallBool(ident, "IsSelected", gongstructshape.IsSelected)

	case "AttributeShapes":
		var sb strings.Builder
		for _, _attributeshape := range gongstructshape.AttributeShapes {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "AttributeShapes", _attributeshape.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "LinkShapes":
		var sb strings.Builder
		for _, _linkshape := range gongstructshape.LinkShapes {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "LinkShapes", _linkshape.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "ImplementsLinkShapes":
		var sb strings.Builder
		for _, _implementslinkshape := range gongstructshape.ImplementsLinkShapes {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "ImplementsLinkShapes", _implementslinkshape.GongGetIdentifier(stage)))
		}
		res = sb.String()
	default:
		log.Panicf("Unknown field %s for Gongstruct GongStructShape", fieldName)
	}
	return
}

func (implementslinkshape *ImplementsLinkShape) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := implementslinkshape.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", implementslinkshape.Name)
	case "IdentifierMeta":
		if str, ok := implementslinkshape.IdentifierMeta.(string); ok {
			res = __gong__marshallMeta(ident, "IdentifierMeta", str)
		}
	case "InterfaceIdentifierMeta":
		if str, ok := implementslinkshape.InterfaceIdentifierMeta.(string); ok {
			res = __gong__marshallMeta(ident, "InterfaceIdentifierMeta", str)
		}
	case "StartOrientation":
		res = __gong__marshallEnumString(ident, "StartOrientation", implementslinkshape.StartOrientation.ToCodeString())
	case "StartRatio":
		res = __gong__marshallFloat(ident, "StartRatio", implementslinkshape.StartRatio)
	case "EndOrientation":
		res = __gong__marshallEnumString(ident, "EndOrientation", implementslinkshape.EndOrientation.ToCodeString())
	case "EndRatio":
		res = __gong__marshallFloat(ident, "EndRatio", implementslinkshape.EndRatio)
	case "CornerOffsetRatio":
		res = __gong__marshallFloat(ident, "CornerOffsetRatio", implementslinkshape.CornerOffsetRatio)
	case "IsHidden":
		res = __gong__marshallBool(ident, "IsHidden", implementslinkshape.IsHidden)

	default:
		log.Panicf("Unknown field %s for Gongstruct ImplementsLinkShape", fieldName)
	}
	return
}

func (linkshape *LinkShape) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := linkshape.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", linkshape.Name)
	case "IdentifierMeta":
		if str, ok := linkshape.IdentifierMeta.(string); ok {
			res = __gong__marshallMeta(ident, "IdentifierMeta", str)
		}
	case "FieldTypeIdentifierMeta":
		if str, ok := linkshape.FieldTypeIdentifierMeta.(string); ok {
			res = __gong__marshallMeta(ident, "FieldTypeIdentifierMeta", str)
		}
	case "FieldOffsetX":
		res = __gong__marshallFloat(ident, "FieldOffsetX", linkshape.FieldOffsetX)
	case "FieldOffsetY":
		res = __gong__marshallFloat(ident, "FieldOffsetY", linkshape.FieldOffsetY)
	case "TargetMultiplicity":
		res = __gong__marshallEnumString(ident, "TargetMultiplicity", linkshape.TargetMultiplicity.ToCodeString())
	case "TargetMultiplicityOffsetX":
		res = __gong__marshallFloat(ident, "TargetMultiplicityOffsetX", linkshape.TargetMultiplicityOffsetX)
	case "TargetMultiplicityOffsetY":
		res = __gong__marshallFloat(ident, "TargetMultiplicityOffsetY", linkshape.TargetMultiplicityOffsetY)
	case "SourceMultiplicity":
		res = __gong__marshallEnumString(ident, "SourceMultiplicity", linkshape.SourceMultiplicity.ToCodeString())
	case "SourceMultiplicityOffsetX":
		res = __gong__marshallFloat(ident, "SourceMultiplicityOffsetX", linkshape.SourceMultiplicityOffsetX)
	case "SourceMultiplicityOffsetY":
		res = __gong__marshallFloat(ident, "SourceMultiplicityOffsetY", linkshape.SourceMultiplicityOffsetY)
	case "X":
		res = __gong__marshallFloat(ident, "X", linkshape.X)
	case "Y":
		res = __gong__marshallFloat(ident, "Y", linkshape.Y)
	case "StartOrientation":
		res = __gong__marshallEnumString(ident, "StartOrientation", linkshape.StartOrientation.ToCodeString())
	case "StartRatio":
		res = __gong__marshallFloat(ident, "StartRatio", linkshape.StartRatio)
	case "EndOrientation":
		res = __gong__marshallEnumString(ident, "EndOrientation", linkshape.EndOrientation.ToCodeString())
	case "EndRatio":
		res = __gong__marshallFloat(ident, "EndRatio", linkshape.EndRatio)
	case "CornerOffsetRatio":
		res = __gong__marshallFloat(ident, "CornerOffsetRatio", linkshape.CornerOffsetRatio)
	case "IsHidden":
		res = __gong__marshallBool(ident, "IsHidden", linkshape.IsHidden)

	default:
		log.Panicf("Unknown field %s for Gongstruct LinkShape", fieldName)
	}
	return
}

// insertion point for marshall all fields methods
func (attributeshape *AttributeShape) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(attributeshape.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(attributeshape.GongMarshallField(stage, "IdentifierMeta"))
		initializerStatements.WriteString(attributeshape.GongMarshallField(stage, "FieldTypeAsString"))
		initializerStatements.WriteString(attributeshape.GongMarshallField(stage, "Structname"))
		initializerStatements.WriteString(attributeshape.GongMarshallField(stage, "Fieldtypename"))
		initializerStatements.WriteString(attributeshape.GongMarshallField(stage, "IsHidden"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (classdiagram *Classdiagram) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(classdiagram.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(classdiagram.GongMarshallField(stage, "Description"))
		initializerStatements.WriteString(classdiagram.GongMarshallField(stage, "IsIncludedInStaticWebSite"))
		pointersInitializesStatements.WriteString(classdiagram.GongMarshallField(stage, "GongStructShapes"))
		pointersInitializesStatements.WriteString(classdiagram.GongMarshallField(stage, "GongInterfaceShapes"))
		pointersInitializesStatements.WriteString(classdiagram.GongMarshallField(stage, "GongEnumShapes"))
		pointersInitializesStatements.WriteString(classdiagram.GongMarshallField(stage, "GongNoteShapes"))
		initializerStatements.WriteString(classdiagram.GongMarshallField(stage, "ShowNbInstances"))
		initializerStatements.WriteString(classdiagram.GongMarshallField(stage, "ShowMultiplicity"))
		initializerStatements.WriteString(classdiagram.GongMarshallField(stage, "ShowLinkNames"))
		initializerStatements.WriteString(classdiagram.GongMarshallField(stage, "IsInRenameMode"))
		initializerStatements.WriteString(classdiagram.GongMarshallField(stage, "IsExpanded"))
		initializerStatements.WriteString(classdiagram.GongMarshallField(stage, "NodeGongStructsIsExpanded"))
		initializerStatements.WriteString(classdiagram.GongMarshallField(stage, "NodeGongStructNodeExpansion"))
		initializerStatements.WriteString(classdiagram.GongMarshallField(stage, "NodeGongInterfacesIsExpanded"))
		initializerStatements.WriteString(classdiagram.GongMarshallField(stage, "NodeGongInterfaceNodeExpansion"))
		initializerStatements.WriteString(classdiagram.GongMarshallField(stage, "NodeGongEnumsIsExpanded"))
		initializerStatements.WriteString(classdiagram.GongMarshallField(stage, "NodeGongEnumNodeExpansion"))
		initializerStatements.WriteString(classdiagram.GongMarshallField(stage, "NodeGongNotesIsExpanded"))
		initializerStatements.WriteString(classdiagram.GongMarshallField(stage, "NodeGongNoteNodeExpansion"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (diagrampackage *DiagramPackage) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(diagrampackage.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(diagrampackage.GongMarshallField(stage, "Path"))
		initializerStatements.WriteString(diagrampackage.GongMarshallField(stage, "GongModelPath"))
		pointersInitializesStatements.WriteString(diagrampackage.GongMarshallField(stage, "Classdiagrams"))
		pointersInitializesStatements.WriteString(diagrampackage.GongMarshallField(stage, "SelectedClassdiagram"))
		initializerStatements.WriteString(diagrampackage.GongMarshallField(stage, "AbsolutePathToDiagramPackage"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (gongenumshape *GongEnumShape) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(gongenumshape.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(gongenumshape.GongMarshallField(stage, "X"))
		initializerStatements.WriteString(gongenumshape.GongMarshallField(stage, "Y"))
		initializerStatements.WriteString(gongenumshape.GongMarshallField(stage, "Width"))
		initializerStatements.WriteString(gongenumshape.GongMarshallField(stage, "Height"))
		initializerStatements.WriteString(gongenumshape.GongMarshallField(stage, "IsHidden"))
		initializerStatements.WriteString(gongenumshape.GongMarshallField(stage, "IdentifierMeta"))
		pointersInitializesStatements.WriteString(gongenumshape.GongMarshallField(stage, "GongEnumValueShapes"))
		initializerStatements.WriteString(gongenumshape.GongMarshallField(stage, "IsExpanded"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (gongenumvalueshape *GongEnumValueShape) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(gongenumvalueshape.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(gongenumvalueshape.GongMarshallField(stage, "IdentifierMeta"))
		initializerStatements.WriteString(gongenumvalueshape.GongMarshallField(stage, "IsHidden"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (gonginterfacemethodshape *GongInterfaceMethodShape) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(gonginterfacemethodshape.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(gonginterfacemethodshape.GongMarshallField(stage, "Signature"))
		initializerStatements.WriteString(gonginterfacemethodshape.GongMarshallField(stage, "IsHidden"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (gonginterfaceshape *GongInterfaceShape) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(gonginterfaceshape.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(gonginterfaceshape.GongMarshallField(stage, "X"))
		initializerStatements.WriteString(gonginterfaceshape.GongMarshallField(stage, "Y"))
		initializerStatements.WriteString(gonginterfaceshape.GongMarshallField(stage, "Width"))
		initializerStatements.WriteString(gonginterfaceshape.GongMarshallField(stage, "Height"))
		initializerStatements.WriteString(gonginterfaceshape.GongMarshallField(stage, "IsHidden"))
		initializerStatements.WriteString(gonginterfaceshape.GongMarshallField(stage, "IdentifierMeta"))
		pointersInitializesStatements.WriteString(gonginterfaceshape.GongMarshallField(stage, "GongInterfaceMethodShapes"))
		initializerStatements.WriteString(gonginterfaceshape.GongMarshallField(stage, "IsExpanded"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (gongnotelinkshape *GongNoteLinkShape) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(gongnotelinkshape.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(gongnotelinkshape.GongMarshallField(stage, "Identifier"))
		initializerStatements.WriteString(gongnotelinkshape.GongMarshallField(stage, "Type"))
		initializerStatements.WriteString(gongnotelinkshape.GongMarshallField(stage, "IsHidden"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (gongnoteshape *GongNoteShape) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(gongnoteshape.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(gongnoteshape.GongMarshallField(stage, "Identifier"))
		initializerStatements.WriteString(gongnoteshape.GongMarshallField(stage, "Body"))
		initializerStatements.WriteString(gongnoteshape.GongMarshallField(stage, "BodyHTML"))
		initializerStatements.WriteString(gongnoteshape.GongMarshallField(stage, "X"))
		initializerStatements.WriteString(gongnoteshape.GongMarshallField(stage, "Y"))
		initializerStatements.WriteString(gongnoteshape.GongMarshallField(stage, "Width"))
		initializerStatements.WriteString(gongnoteshape.GongMarshallField(stage, "Height"))
		initializerStatements.WriteString(gongnoteshape.GongMarshallField(stage, "IsHidden"))
		initializerStatements.WriteString(gongnoteshape.GongMarshallField(stage, "Matched"))
		pointersInitializesStatements.WriteString(gongnoteshape.GongMarshallField(stage, "GongNoteLinkShapes"))
		initializerStatements.WriteString(gongnoteshape.GongMarshallField(stage, "IsExpanded"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (gongstructshape *GongStructShape) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(gongstructshape.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(gongstructshape.GongMarshallField(stage, "X"))
		initializerStatements.WriteString(gongstructshape.GongMarshallField(stage, "Y"))
		initializerStatements.WriteString(gongstructshape.GongMarshallField(stage, "Width"))
		initializerStatements.WriteString(gongstructshape.GongMarshallField(stage, "Height"))
		initializerStatements.WriteString(gongstructshape.GongMarshallField(stage, "IsHidden"))
		initializerStatements.WriteString(gongstructshape.GongMarshallField(stage, "IdentifierMeta"))
		pointersInitializesStatements.WriteString(gongstructshape.GongMarshallField(stage, "AttributeShapes"))
		pointersInitializesStatements.WriteString(gongstructshape.GongMarshallField(stage, "LinkShapes"))
		pointersInitializesStatements.WriteString(gongstructshape.GongMarshallField(stage, "ImplementsLinkShapes"))
		initializerStatements.WriteString(gongstructshape.GongMarshallField(stage, "IsSelected"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (implementslinkshape *ImplementsLinkShape) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(implementslinkshape.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(implementslinkshape.GongMarshallField(stage, "IdentifierMeta"))
		initializerStatements.WriteString(implementslinkshape.GongMarshallField(stage, "InterfaceIdentifierMeta"))
		initializerStatements.WriteString(implementslinkshape.GongMarshallField(stage, "StartOrientation"))
		initializerStatements.WriteString(implementslinkshape.GongMarshallField(stage, "StartRatio"))
		initializerStatements.WriteString(implementslinkshape.GongMarshallField(stage, "EndOrientation"))
		initializerStatements.WriteString(implementslinkshape.GongMarshallField(stage, "EndRatio"))
		initializerStatements.WriteString(implementslinkshape.GongMarshallField(stage, "CornerOffsetRatio"))
		initializerStatements.WriteString(implementslinkshape.GongMarshallField(stage, "IsHidden"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (linkshape *LinkShape) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(linkshape.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(linkshape.GongMarshallField(stage, "IdentifierMeta"))
		initializerStatements.WriteString(linkshape.GongMarshallField(stage, "FieldTypeIdentifierMeta"))
		initializerStatements.WriteString(linkshape.GongMarshallField(stage, "FieldOffsetX"))
		initializerStatements.WriteString(linkshape.GongMarshallField(stage, "FieldOffsetY"))
		initializerStatements.WriteString(linkshape.GongMarshallField(stage, "TargetMultiplicity"))
		initializerStatements.WriteString(linkshape.GongMarshallField(stage, "TargetMultiplicityOffsetX"))
		initializerStatements.WriteString(linkshape.GongMarshallField(stage, "TargetMultiplicityOffsetY"))
		initializerStatements.WriteString(linkshape.GongMarshallField(stage, "SourceMultiplicity"))
		initializerStatements.WriteString(linkshape.GongMarshallField(stage, "SourceMultiplicityOffsetX"))
		initializerStatements.WriteString(linkshape.GongMarshallField(stage, "SourceMultiplicityOffsetY"))
		initializerStatements.WriteString(linkshape.GongMarshallField(stage, "X"))
		initializerStatements.WriteString(linkshape.GongMarshallField(stage, "Y"))
		initializerStatements.WriteString(linkshape.GongMarshallField(stage, "StartOrientation"))
		initializerStatements.WriteString(linkshape.GongMarshallField(stage, "StartRatio"))
		initializerStatements.WriteString(linkshape.GongMarshallField(stage, "EndOrientation"))
		initializerStatements.WriteString(linkshape.GongMarshallField(stage, "EndRatio"))
		initializerStatements.WriteString(linkshape.GongMarshallField(stage, "CornerOffsetRatio"))
		initializerStatements.WriteString(linkshape.GongMarshallField(stage, "IsHidden"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
