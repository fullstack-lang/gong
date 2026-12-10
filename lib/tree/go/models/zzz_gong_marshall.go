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
	modelsPackageName := "github.com/fullstack-lang/gong/lib/tree/go/models"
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
		for _, button := range __gong__sortStageSetInstances(stage.Buttons, stage.Button_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			buttonIdent := button.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.Button{Name: %s}).Stage(stage)", buttonIdent, __gong__toRawStringLiteral(button.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", buttonIdent, __gong__toRawStringLiteral(button.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Icon = %s", buttonIdent, __gong__toRawStringLiteral(button.Icon)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsDisabled = %t", buttonIdent, button.IsDisabled))
			values.WriteString(fmt.Sprintf("\n\t%s.HasToolTip = %t", buttonIdent, button.HasToolTip))
			values.WriteString(fmt.Sprintf("\n\t%s.ToolTipText = %s", buttonIdent, __gong__toRawStringLiteral(button.ToolTipText)))
			if button.ToolTipPosition.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.ToolTipPosition = models.%s", buttonIdent, button.ToolTipPosition.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.ToolTipPosition = \"\"", buttonIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.ClientOnX = %f", buttonIdent, button.ClientOnX))
			values.WriteString(fmt.Sprintf("\n\t%s.ClientOnY = %f", buttonIdent, button.ClientOnY))
			if button.SVGIcon != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := button.SVGIcon.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.SVGIcon = %s", buttonIdent, targetIdent))
			}
			for _, elem := range button.SubButtons {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.SubButtons = append(%s.SubButtons, %s)", buttonIdent, buttonIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, menu := range __gong__sortStageSetInstances(stage.Menus, stage.Menu_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			menuIdent := menu.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.Menu{Name: %s}).Stage(stage)", menuIdent, __gong__toRawStringLiteral(menu.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", menuIdent, __gong__toRawStringLiteral(menu.Name)))
			for _, elem := range menu.Buttons {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Buttons = append(%s.Buttons, %s)", menuIdent, menuIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, node := range __gong__sortStageSetInstances(stage.Nodes, stage.Node_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			nodeIdent := node.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.Node{Name: %s}).Stage(stage)", nodeIdent, __gong__toRawStringLiteral(node.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", nodeIdent, __gong__toRawStringLiteral(node.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsWithPrefix = %t", nodeIdent, node.IsWithPrefix))
			values.WriteString(fmt.Sprintf("\n\t%s.Prefix = %s", nodeIdent, __gong__toRawStringLiteral(node.Prefix)))
			if node.FontStyle.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.FontStyle = models.%s", nodeIdent, node.FontStyle.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.FontStyle = \"\"", nodeIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.BackgroundColor = %s", nodeIdent, __gong__toRawStringLiteral(node.BackgroundColor)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsFocused = %t", nodeIdent, node.IsFocused))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", nodeIdent, node.IsExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.HasCheckboxButton = %t", nodeIdent, node.HasCheckboxButton))
			values.WriteString(fmt.Sprintf("\n\t%s.IsChecked = %t", nodeIdent, node.IsChecked))
			values.WriteString(fmt.Sprintf("\n\t%s.IsCheckboxDisabled = %t", nodeIdent, node.IsCheckboxDisabled))
			values.WriteString(fmt.Sprintf("\n\t%s.CheckboxHasToolTip = %t", nodeIdent, node.CheckboxHasToolTip))
			values.WriteString(fmt.Sprintf("\n\t%s.CheckboxToolTipText = %s", nodeIdent, __gong__toRawStringLiteral(node.CheckboxToolTipText)))
			if node.CheckboxToolTipPosition.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.CheckboxToolTipPosition = models.%s", nodeIdent, node.CheckboxToolTipPosition.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.CheckboxToolTipPosition = \"\"", nodeIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.HasSecondCheckboxButton = %t", nodeIdent, node.HasSecondCheckboxButton))
			values.WriteString(fmt.Sprintf("\n\t%s.IsSecondCheckboxChecked = %t", nodeIdent, node.IsSecondCheckboxChecked))
			values.WriteString(fmt.Sprintf("\n\t%s.IsSecondCheckboxDisabled = %t", nodeIdent, node.IsSecondCheckboxDisabled))
			values.WriteString(fmt.Sprintf("\n\t%s.SecondCheckboxHasToolTip = %t", nodeIdent, node.SecondCheckboxHasToolTip))
			values.WriteString(fmt.Sprintf("\n\t%s.SecondCheckboxToolTipText = %s", nodeIdent, __gong__toRawStringLiteral(node.SecondCheckboxToolTipText)))
			if node.SecondCheckboxToolTipPosition.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.SecondCheckboxToolTipPosition = models.%s", nodeIdent, node.SecondCheckboxToolTipPosition.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.SecondCheckboxToolTipPosition = \"\"", nodeIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.TextAfterSecondCheckbox = %s", nodeIdent, __gong__toRawStringLiteral(node.TextAfterSecondCheckbox)))
			values.WriteString(fmt.Sprintf("\n\t%s.HasToolTip = %t", nodeIdent, node.HasToolTip))
			values.WriteString(fmt.Sprintf("\n\t%s.ToolTipText = %s", nodeIdent, __gong__toRawStringLiteral(node.ToolTipText)))
			if node.ToolTipPosition.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.ToolTipPosition = models.%s", nodeIdent, node.ToolTipPosition.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.ToolTipPosition = \"\"", nodeIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.ClientOnY = %f", nodeIdent, node.ClientOnY))
			values.WriteString(fmt.Sprintf("\n\t%s.IsInEditMode = %t", nodeIdent, node.IsInEditMode))
			values.WriteString(fmt.Sprintf("\n\t%s.IsNodeClickable = %t", nodeIdent, node.IsNodeClickable))
			values.WriteString(fmt.Sprintf("\n\t%s.IsWithPreceedingIcon = %t", nodeIdent, node.IsWithPreceedingIcon))
			values.WriteString(fmt.Sprintf("\n\t%s.PreceedingIcon = %s", nodeIdent, __gong__toRawStringLiteral(node.PreceedingIcon)))
			if targetInst, ok := GongUnwrapInterface(node.Impl); ok {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := targetInst.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Impl = %s", nodeIdent, targetIdent))
			}
			if node.PreceedingSVGIcon != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := node.PreceedingSVGIcon.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.PreceedingSVGIcon = %s", nodeIdent, targetIdent))
			}
			for _, elem := range node.Children {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Children = append(%s.Children, %s)", nodeIdent, nodeIdent, targetIdent))
			}
			for _, elem := range node.Buttons {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Buttons = append(%s.Buttons, %s)", nodeIdent, nodeIdent, targetIdent))
			}
			if node.Menu != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := node.Menu.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Menu = %s", nodeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, svgicon := range __gong__sortStageSetInstances(stage.SVGIcons, stage.SVGIcon_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			svgiconIdent := svgicon.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.SVGIcon{Name: %s}).Stage(stage)", svgiconIdent, __gong__toRawStringLiteral(svgicon.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", svgiconIdent, __gong__toRawStringLiteral(svgicon.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.SVG = %s", svgiconIdent, __gong__toRawStringLiteral(svgicon.SVG)))
		}
	}
	if stage != nil {
		for _, tree := range __gong__sortStageSetInstances(stage.Trees, stage.Tree_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			treeIdent := tree.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.Tree{Name: %s}).Stage(stage)", treeIdent, __gong__toRawStringLiteral(tree.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", treeIdent, __gong__toRawStringLiteral(tree.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.HaveSearch = %t", treeIdent, tree.HaveSearch))
			for _, elem := range tree.RootNodes {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.RootNodes = append(%s.RootNodes, %s)", treeIdent, treeIdent, targetIdent))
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
go run github.com/fullstack-lang/gong/lib/tree/go/models/probe/cmd/probe@%s stage.go
*/
package %s

import (
	"slices"
	"time"

	"github.com/fullstack-lang/gong/lib/tree/go/models"%s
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

	if modelsPackageName != "" && modelsPackageName != "github.com/fullstack-lang/gong/lib/tree/go/models" {
		res = strings.ReplaceAll(res, "\"github.com/fullstack-lang/gong/lib/tree/go/models\"", fmt.Sprintf("%q", modelsPackageName))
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
	ident := gong_runtime.FormatExportIdentifier("tree", inst.GongGetGongstructName(), inst.GongGetOrder(stage))
	stage.SetInstanceExportIdent(inst, ident)
	return ident
}

// MarshallOwnDirectory marshals only this stage's own file (stage_tree.go) into dirPath
// and returns external persistence data import paths -> sourceDirs referenced by this stage.
func (stage *Stage) MarshallOwnDirectory(dirPath string) (map[string]string, error) {
	if err := os.MkdirAll(dirPath, 0755); err != nil {
		return nil, err
	}
	stageFilePath := filepath.Join(dirPath, "stage_tree.go")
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
	managedFiles["stage_tree.go"] = true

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
	managedFiles["stage_tree.go"] = true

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
	return "stage_tree.go"
}

// MarshallDirectoryFiles marshals the stage (and coordinated sub-stages) in memory as directory files
// (stage_tree.go, sub-stage files, and optionally go.mod), suitable for both native and WASM bridges.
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
	files["stage_tree.go"] = []byte(code)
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
// suitable for directory-based module persistence (exposing StageTree).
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
		for _, ev := range gong_runtime.ScanBytesExportedVars("stage_tree.go", existingFileBytes) {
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
		for _, button := range __gong__sortStageSetInstances(stage.Buttons, stage.Button_stagedOrder) {
			if stage.IsExternalInstance(button) {
				continue
			}
			buttonIdent := strings.Replace(button.GongGetIdentifier(stage), "__models__", "__tree__", 1)
			isInstExported := stage.IsForcedExportInstance(button)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(button)
				stage.RecordKnownExport(expIdent, "Button", button.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &tree.Button{Name: %s}", expIdent, __gong__toRawStringLiteral(button.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", buttonIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&tree.Button{Name: %s}).Stage(stage)", buttonIdent, __gong__toRawStringLiteral(button.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", buttonIdent, __gong__toRawStringLiteral(button.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Icon = %s", buttonIdent, __gong__toRawStringLiteral(button.Icon)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsDisabled = %t", buttonIdent, button.IsDisabled))
			values.WriteString(fmt.Sprintf("\n\t%s.HasToolTip = %t", buttonIdent, button.HasToolTip))
			values.WriteString(fmt.Sprintf("\n\t%s.ToolTipText = %s", buttonIdent, __gong__toRawStringLiteral(button.ToolTipText)))
			if button.ToolTipPosition.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.ToolTipPosition = tree.%s", buttonIdent, button.ToolTipPosition.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.ToolTipPosition = \"\"", buttonIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.ClientOnX = %f", buttonIdent, button.ClientOnX))
			values.WriteString(fmt.Sprintf("\n\t%s.ClientOnY = %f", buttonIdent, button.ClientOnY))
			if button.SVGIcon != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(button.SVGIcon); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(button.SVGIcon)
				} else {
					targetIdent = strings.Replace(button.SVGIcon.GongGetIdentifier(stage), "__models__", "__tree__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.SVGIcon = %s", buttonIdent, targetIdent))
			}
			for _, elem := range button.SubButtons {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__tree__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.SubButtons = append(%s.SubButtons, %s)", buttonIdent, buttonIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, menu := range __gong__sortStageSetInstances(stage.Menus, stage.Menu_stagedOrder) {
			if stage.IsExternalInstance(menu) {
				continue
			}
			menuIdent := strings.Replace(menu.GongGetIdentifier(stage), "__models__", "__tree__", 1)
			isInstExported := stage.IsForcedExportInstance(menu)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(menu)
				stage.RecordKnownExport(expIdent, "Menu", menu.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &tree.Menu{Name: %s}", expIdent, __gong__toRawStringLiteral(menu.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", menuIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&tree.Menu{Name: %s}).Stage(stage)", menuIdent, __gong__toRawStringLiteral(menu.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", menuIdent, __gong__toRawStringLiteral(menu.Name)))
			for _, elem := range menu.Buttons {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__tree__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Buttons = append(%s.Buttons, %s)", menuIdent, menuIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, node := range __gong__sortStageSetInstances(stage.Nodes, stage.Node_stagedOrder) {
			if stage.IsExternalInstance(node) {
				continue
			}
			nodeIdent := strings.Replace(node.GongGetIdentifier(stage), "__models__", "__tree__", 1)
			isInstExported := stage.IsForcedExportInstance(node)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(node)
				stage.RecordKnownExport(expIdent, "Node", node.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &tree.Node{Name: %s}", expIdent, __gong__toRawStringLiteral(node.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", nodeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&tree.Node{Name: %s}).Stage(stage)", nodeIdent, __gong__toRawStringLiteral(node.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", nodeIdent, __gong__toRawStringLiteral(node.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsWithPrefix = %t", nodeIdent, node.IsWithPrefix))
			values.WriteString(fmt.Sprintf("\n\t%s.Prefix = %s", nodeIdent, __gong__toRawStringLiteral(node.Prefix)))
			if node.FontStyle.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.FontStyle = tree.%s", nodeIdent, node.FontStyle.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.FontStyle = \"\"", nodeIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.BackgroundColor = %s", nodeIdent, __gong__toRawStringLiteral(node.BackgroundColor)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsFocused = %t", nodeIdent, node.IsFocused))
			values.WriteString(fmt.Sprintf("\n\t%s.IsExpanded = %t", nodeIdent, node.IsExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.HasCheckboxButton = %t", nodeIdent, node.HasCheckboxButton))
			values.WriteString(fmt.Sprintf("\n\t%s.IsChecked = %t", nodeIdent, node.IsChecked))
			values.WriteString(fmt.Sprintf("\n\t%s.IsCheckboxDisabled = %t", nodeIdent, node.IsCheckboxDisabled))
			values.WriteString(fmt.Sprintf("\n\t%s.CheckboxHasToolTip = %t", nodeIdent, node.CheckboxHasToolTip))
			values.WriteString(fmt.Sprintf("\n\t%s.CheckboxToolTipText = %s", nodeIdent, __gong__toRawStringLiteral(node.CheckboxToolTipText)))
			if node.CheckboxToolTipPosition.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.CheckboxToolTipPosition = tree.%s", nodeIdent, node.CheckboxToolTipPosition.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.CheckboxToolTipPosition = \"\"", nodeIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.HasSecondCheckboxButton = %t", nodeIdent, node.HasSecondCheckboxButton))
			values.WriteString(fmt.Sprintf("\n\t%s.IsSecondCheckboxChecked = %t", nodeIdent, node.IsSecondCheckboxChecked))
			values.WriteString(fmt.Sprintf("\n\t%s.IsSecondCheckboxDisabled = %t", nodeIdent, node.IsSecondCheckboxDisabled))
			values.WriteString(fmt.Sprintf("\n\t%s.SecondCheckboxHasToolTip = %t", nodeIdent, node.SecondCheckboxHasToolTip))
			values.WriteString(fmt.Sprintf("\n\t%s.SecondCheckboxToolTipText = %s", nodeIdent, __gong__toRawStringLiteral(node.SecondCheckboxToolTipText)))
			if node.SecondCheckboxToolTipPosition.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.SecondCheckboxToolTipPosition = tree.%s", nodeIdent, node.SecondCheckboxToolTipPosition.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.SecondCheckboxToolTipPosition = \"\"", nodeIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.TextAfterSecondCheckbox = %s", nodeIdent, __gong__toRawStringLiteral(node.TextAfterSecondCheckbox)))
			values.WriteString(fmt.Sprintf("\n\t%s.HasToolTip = %t", nodeIdent, node.HasToolTip))
			values.WriteString(fmt.Sprintf("\n\t%s.ToolTipText = %s", nodeIdent, __gong__toRawStringLiteral(node.ToolTipText)))
			if node.ToolTipPosition.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.ToolTipPosition = tree.%s", nodeIdent, node.ToolTipPosition.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.ToolTipPosition = \"\"", nodeIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.ClientOnY = %f", nodeIdent, node.ClientOnY))
			values.WriteString(fmt.Sprintf("\n\t%s.IsInEditMode = %t", nodeIdent, node.IsInEditMode))
			values.WriteString(fmt.Sprintf("\n\t%s.IsNodeClickable = %t", nodeIdent, node.IsNodeClickable))
			values.WriteString(fmt.Sprintf("\n\t%s.IsWithPreceedingIcon = %t", nodeIdent, node.IsWithPreceedingIcon))
			values.WriteString(fmt.Sprintf("\n\t%s.PreceedingIcon = %s", nodeIdent, __gong__toRawStringLiteral(node.PreceedingIcon)))
			if targetInst, ok := GongUnwrapInterface(node.Impl); ok {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(targetInst); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(targetInst)
				} else {
					targetIdent = strings.Replace(targetInst.GongGetIdentifier(stage), "__models__", "__tree__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Impl = %s", nodeIdent, targetIdent))
			}
			if node.PreceedingSVGIcon != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(node.PreceedingSVGIcon); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(node.PreceedingSVGIcon)
				} else {
					targetIdent = strings.Replace(node.PreceedingSVGIcon.GongGetIdentifier(stage), "__models__", "__tree__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.PreceedingSVGIcon = %s", nodeIdent, targetIdent))
			}
			for _, elem := range node.Children {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__tree__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Children = append(%s.Children, %s)", nodeIdent, nodeIdent, targetIdent))
			}
			for _, elem := range node.Buttons {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__tree__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Buttons = append(%s.Buttons, %s)", nodeIdent, nodeIdent, targetIdent))
			}
			if node.Menu != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(node.Menu); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(node.Menu)
				} else {
					targetIdent = strings.Replace(node.Menu.GongGetIdentifier(stage), "__models__", "__tree__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Menu = %s", nodeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, svgicon := range __gong__sortStageSetInstances(stage.SVGIcons, stage.SVGIcon_stagedOrder) {
			if stage.IsExternalInstance(svgicon) {
				continue
			}
			svgiconIdent := strings.Replace(svgicon.GongGetIdentifier(stage), "__models__", "__tree__", 1)
			isInstExported := stage.IsForcedExportInstance(svgicon)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(svgicon)
				stage.RecordKnownExport(expIdent, "SVGIcon", svgicon.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &tree.SVGIcon{Name: %s}", expIdent, __gong__toRawStringLiteral(svgicon.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", svgiconIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&tree.SVGIcon{Name: %s}).Stage(stage)", svgiconIdent, __gong__toRawStringLiteral(svgicon.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", svgiconIdent, __gong__toRawStringLiteral(svgicon.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.SVG = %s", svgiconIdent, __gong__toRawStringLiteral(svgicon.SVG)))
		}
	}
	if stage != nil {
		for _, tree := range __gong__sortStageSetInstances(stage.Trees, stage.Tree_stagedOrder) {
			if stage.IsExternalInstance(tree) {
				continue
			}
			treeIdent := strings.Replace(tree.GongGetIdentifier(stage), "__models__", "__tree__", 1)
			isInstExported := stage.IsForcedExportInstance(tree)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(tree)
				stage.RecordKnownExport(expIdent, "Tree", tree.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &tree.Tree{Name: %s}", expIdent, __gong__toRawStringLiteral(tree.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", treeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&tree.Tree{Name: %s}).Stage(stage)", treeIdent, __gong__toRawStringLiteral(tree.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", treeIdent, __gong__toRawStringLiteral(tree.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.HaveSearch = %t", treeIdent, tree.HaveSearch))
			for _, elem := range tree.RootNodes {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__tree__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.RootNodes = append(%s.RootNodes, %s)", treeIdent, treeIdent, targetIdent))
			}
		}
	}
	validLocalStructs := map[string]bool{"Button": true, "Menu": true, "Node": true, "SVGIcon": true, "Tree": true}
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
			exportedVars.WriteString(fmt.Sprintf("\n// Deprecated: unstaged\nvar %s *tree.%s = nil", ke.ExportIdent, ke.StructName))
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

	tree "github.com/fullstack-lang/gong/lib/tree/go/models"%s%s
)

var (
	_ time.Time
	_ = slices.Index[[]int, int]

	_ *tree.Stage
)%s%s

// StageTree stages objects into stage
func StageTree(stage *tree.Stage) {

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
func (button *Button) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := button.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", button.Name)
	case "Icon":
		res = __gong__marshallString(ident, "Icon", button.Icon)
	case "IsDisabled":
		res = __gong__marshallBool(ident, "IsDisabled", button.IsDisabled)
	case "HasToolTip":
		res = __gong__marshallBool(ident, "HasToolTip", button.HasToolTip)
	case "ToolTipText":
		res = __gong__marshallString(ident, "ToolTipText", button.ToolTipText)
	case "ToolTipPosition":
		res = __gong__marshallEnumString(ident, "ToolTipPosition", button.ToolTipPosition.ToCodeString())
	case "ClientOnX":
		res = __gong__marshallFloat(ident, "ClientOnX", button.ClientOnX)
	case "ClientOnY":
		res = __gong__marshallFloat(ident, "ClientOnY", button.ClientOnY)

	case "SVGIcon":
		if button.SVGIcon != nil {
			res = __gong__marshallPointer(ident, "SVGIcon", button.SVGIcon.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "SVGIcon", "nil")
		}
	case "SubButtons":
		var sb strings.Builder
		for _, _button := range button.SubButtons {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "SubButtons", _button.GongGetIdentifier(stage)))
		}
		res = sb.String()
	default:
		log.Panicf("Unknown field %s for Gongstruct Button", fieldName)
	}
	return
}

func (menu *Menu) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := menu.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", menu.Name)

	case "Buttons":
		var sb strings.Builder
		for _, _button := range menu.Buttons {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Buttons", _button.GongGetIdentifier(stage)))
		}
		res = sb.String()
	default:
		log.Panicf("Unknown field %s for Gongstruct Menu", fieldName)
	}
	return
}

func (node *Node) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := node.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", node.Name)
	case "IsWithPrefix":
		res = __gong__marshallBool(ident, "IsWithPrefix", node.IsWithPrefix)
	case "Prefix":
		res = __gong__marshallString(ident, "Prefix", node.Prefix)
	case "FontStyle":
		res = __gong__marshallEnumString(ident, "FontStyle", node.FontStyle.ToCodeString())
	case "BackgroundColor":
		res = __gong__marshallString(ident, "BackgroundColor", node.BackgroundColor)
	case "IsFocused":
		res = __gong__marshallBool(ident, "IsFocused", node.IsFocused)
	case "IsExpanded":
		res = __gong__marshallBool(ident, "IsExpanded", node.IsExpanded)
	case "HasCheckboxButton":
		res = __gong__marshallBool(ident, "HasCheckboxButton", node.HasCheckboxButton)
	case "IsChecked":
		res = __gong__marshallBool(ident, "IsChecked", node.IsChecked)
	case "IsCheckboxDisabled":
		res = __gong__marshallBool(ident, "IsCheckboxDisabled", node.IsCheckboxDisabled)
	case "CheckboxHasToolTip":
		res = __gong__marshallBool(ident, "CheckboxHasToolTip", node.CheckboxHasToolTip)
	case "CheckboxToolTipText":
		res = __gong__marshallString(ident, "CheckboxToolTipText", node.CheckboxToolTipText)
	case "CheckboxToolTipPosition":
		res = __gong__marshallEnumString(ident, "CheckboxToolTipPosition", node.CheckboxToolTipPosition.ToCodeString())
	case "HasSecondCheckboxButton":
		res = __gong__marshallBool(ident, "HasSecondCheckboxButton", node.HasSecondCheckboxButton)
	case "IsSecondCheckboxChecked":
		res = __gong__marshallBool(ident, "IsSecondCheckboxChecked", node.IsSecondCheckboxChecked)
	case "IsSecondCheckboxDisabled":
		res = __gong__marshallBool(ident, "IsSecondCheckboxDisabled", node.IsSecondCheckboxDisabled)
	case "SecondCheckboxHasToolTip":
		res = __gong__marshallBool(ident, "SecondCheckboxHasToolTip", node.SecondCheckboxHasToolTip)
	case "SecondCheckboxToolTipText":
		res = __gong__marshallString(ident, "SecondCheckboxToolTipText", node.SecondCheckboxToolTipText)
	case "SecondCheckboxToolTipPosition":
		res = __gong__marshallEnumString(ident, "SecondCheckboxToolTipPosition", node.SecondCheckboxToolTipPosition.ToCodeString())
	case "TextAfterSecondCheckbox":
		res = __gong__marshallString(ident, "TextAfterSecondCheckbox", node.TextAfterSecondCheckbox)
	case "HasToolTip":
		res = __gong__marshallBool(ident, "HasToolTip", node.HasToolTip)
	case "ToolTipText":
		res = __gong__marshallString(ident, "ToolTipText", node.ToolTipText)
	case "ToolTipPosition":
		res = __gong__marshallEnumString(ident, "ToolTipPosition", node.ToolTipPosition.ToCodeString())
	case "ClientOnY":
		res = __gong__marshallFloat(ident, "ClientOnY", node.ClientOnY)
	case "IsInEditMode":
		res = __gong__marshallBool(ident, "IsInEditMode", node.IsInEditMode)
	case "IsNodeClickable":
		res = __gong__marshallBool(ident, "IsNodeClickable", node.IsNodeClickable)
	case "IsWithPreceedingIcon":
		res = __gong__marshallBool(ident, "IsWithPreceedingIcon", node.IsWithPreceedingIcon)
	case "PreceedingIcon":
		res = __gong__marshallString(ident, "PreceedingIcon", node.PreceedingIcon)

	case "Impl":
		if __inst__, ok := GongUnwrapInterface(node.Impl); ok {
			res = __gong__marshallPointer(ident, "Impl", __inst__.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "Impl", "nil")
		}
	case "PreceedingSVGIcon":
		if node.PreceedingSVGIcon != nil {
			res = __gong__marshallPointer(ident, "PreceedingSVGIcon", node.PreceedingSVGIcon.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "PreceedingSVGIcon", "nil")
		}
	case "Children":
		var sb strings.Builder
		for _, _node := range node.Children {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Children", _node.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "Buttons":
		var sb strings.Builder
		for _, _button := range node.Buttons {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Buttons", _button.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "Menu":
		if node.Menu != nil {
			res = __gong__marshallPointer(ident, "Menu", node.Menu.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "Menu", "nil")
		}
	default:
		log.Panicf("Unknown field %s for Gongstruct Node", fieldName)
	}
	return
}

func (svgicon *SVGIcon) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := svgicon.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", svgicon.Name)
	case "SVG":
		res = __gong__marshallString(ident, "SVG", svgicon.SVG)

	default:
		log.Panicf("Unknown field %s for Gongstruct SVGIcon", fieldName)
	}
	return
}

func (tree *Tree) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := tree.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", tree.Name)
	case "HaveSearch":
		res = __gong__marshallBool(ident, "HaveSearch", tree.HaveSearch)

	case "RootNodes":
		var sb strings.Builder
		for _, _node := range tree.RootNodes {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "RootNodes", _node.GongGetIdentifier(stage)))
		}
		res = sb.String()
	default:
		log.Panicf("Unknown field %s for Gongstruct Tree", fieldName)
	}
	return
}

// insertion point for marshall all fields methods
func (button *Button) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(button.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(button.GongMarshallField(stage, "Icon"))
		pointersInitializesStatements.WriteString(button.GongMarshallField(stage, "SVGIcon"))
		initializerStatements.WriteString(button.GongMarshallField(stage, "IsDisabled"))
		initializerStatements.WriteString(button.GongMarshallField(stage, "HasToolTip"))
		initializerStatements.WriteString(button.GongMarshallField(stage, "ToolTipText"))
		initializerStatements.WriteString(button.GongMarshallField(stage, "ToolTipPosition"))
		initializerStatements.WriteString(button.GongMarshallField(stage, "ClientOnX"))
		initializerStatements.WriteString(button.GongMarshallField(stage, "ClientOnY"))
		pointersInitializesStatements.WriteString(button.GongMarshallField(stage, "SubButtons"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (menu *Menu) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(menu.GongMarshallField(stage, "Name"))
		pointersInitializesStatements.WriteString(menu.GongMarshallField(stage, "Buttons"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (node *Node) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(node.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(node.GongMarshallField(stage, "IsWithPrefix"))
		initializerStatements.WriteString(node.GongMarshallField(stage, "Prefix"))
		initializerStatements.WriteString(node.GongMarshallField(stage, "FontStyle"))
		pointersInitializesStatements.WriteString(node.GongMarshallField(stage, "Impl"))
		initializerStatements.WriteString(node.GongMarshallField(stage, "BackgroundColor"))
		initializerStatements.WriteString(node.GongMarshallField(stage, "IsFocused"))
		initializerStatements.WriteString(node.GongMarshallField(stage, "IsExpanded"))
		initializerStatements.WriteString(node.GongMarshallField(stage, "HasCheckboxButton"))
		initializerStatements.WriteString(node.GongMarshallField(stage, "IsChecked"))
		initializerStatements.WriteString(node.GongMarshallField(stage, "IsCheckboxDisabled"))
		initializerStatements.WriteString(node.GongMarshallField(stage, "CheckboxHasToolTip"))
		initializerStatements.WriteString(node.GongMarshallField(stage, "CheckboxToolTipText"))
		initializerStatements.WriteString(node.GongMarshallField(stage, "CheckboxToolTipPosition"))
		initializerStatements.WriteString(node.GongMarshallField(stage, "HasSecondCheckboxButton"))
		initializerStatements.WriteString(node.GongMarshallField(stage, "IsSecondCheckboxChecked"))
		initializerStatements.WriteString(node.GongMarshallField(stage, "IsSecondCheckboxDisabled"))
		initializerStatements.WriteString(node.GongMarshallField(stage, "SecondCheckboxHasToolTip"))
		initializerStatements.WriteString(node.GongMarshallField(stage, "SecondCheckboxToolTipText"))
		initializerStatements.WriteString(node.GongMarshallField(stage, "SecondCheckboxToolTipPosition"))
		initializerStatements.WriteString(node.GongMarshallField(stage, "TextAfterSecondCheckbox"))
		initializerStatements.WriteString(node.GongMarshallField(stage, "HasToolTip"))
		initializerStatements.WriteString(node.GongMarshallField(stage, "ToolTipText"))
		initializerStatements.WriteString(node.GongMarshallField(stage, "ToolTipPosition"))
		initializerStatements.WriteString(node.GongMarshallField(stage, "ClientOnY"))
		initializerStatements.WriteString(node.GongMarshallField(stage, "IsInEditMode"))
		initializerStatements.WriteString(node.GongMarshallField(stage, "IsNodeClickable"))
		initializerStatements.WriteString(node.GongMarshallField(stage, "IsWithPreceedingIcon"))
		initializerStatements.WriteString(node.GongMarshallField(stage, "PreceedingIcon"))
		pointersInitializesStatements.WriteString(node.GongMarshallField(stage, "PreceedingSVGIcon"))
		pointersInitializesStatements.WriteString(node.GongMarshallField(stage, "Children"))
		pointersInitializesStatements.WriteString(node.GongMarshallField(stage, "Buttons"))
		pointersInitializesStatements.WriteString(node.GongMarshallField(stage, "Menu"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (svgicon *SVGIcon) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(svgicon.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(svgicon.GongMarshallField(stage, "SVG"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (tree *Tree) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(tree.GongMarshallField(stage, "Name"))
		pointersInitializesStatements.WriteString(tree.GongMarshallField(stage, "RootNodes"))
		initializerStatements.WriteString(tree.GongMarshallField(stage, "HaveSearch"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
