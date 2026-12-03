// generated code - do not edit
package xlink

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
	{{Identifier}} := (&xlink.{{GeneratedStructName}}{Name: {{GeneratedFieldNameValue}}}).Stage(stage)`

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
			const fnSig = "func _(stage *xlink.Stage) {"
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
			strings.HasSuffix(trimmedContentBeforeBrace, "func _(stage *xlink.Stage) {") ||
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
	modelsPackageName := "github.com/fullstack-lang/gong/app/xsd/tests/musicxml/go/models/xlink"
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

	if stage.XmlxsdStage != nil {
		for _, xmlxsd_schemaelement := range __gong__sortStageSetInstances(stage.XmlxsdStage.Xmlxsd_SchemaElements, stage.XmlxsdStage.Xmlxsd_SchemaElement_stagedOrder) {
			if lastStageDecl != "XmlxsdStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "XmlxsdStage"
			}
			xmlxsd_schemaelementIdent := xmlxsd_schemaelement.GongGetIdentifier(stage.XmlxsdStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&xmlxsd.Xmlxsd_SchemaElement{Name: %s}).Stage(stage.XmlxsdStage)", xmlxsd_schemaelementIdent, __gong__toRawStringLiteral(xmlxsd_schemaelement.Name)))
			if lastStageVal != "XmlxsdStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "XmlxsdStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", xmlxsd_schemaelementIdent, __gong__toRawStringLiteral(xmlxsd_schemaelement.Name)))
		}
	}
	if stage != nil {
		for _, arctype := range __gong__sortStageSetInstances(stage.ArcTypes, stage.ArcType_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			arctypeIdent := arctype.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&xlink.ArcType{Name: %s}).Stage(stage)", arctypeIdent, __gong__toRawStringLiteral(arctype.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", arctypeIdent, __gong__toRawStringLiteral(arctype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Type_XSD = %s", arctypeIdent, __gong__toRawStringLiteral(arctype.Type_XSD)))
			values.WriteString(fmt.Sprintf("\n\t%s.Arcrole = %s", arctypeIdent, __gong__toRawStringLiteral(arctype.Arcrole)))
			values.WriteString(fmt.Sprintf("\n\t%s.Title = %s", arctypeIdent, __gong__toRawStringLiteral(arctype.Title)))
			values.WriteString(fmt.Sprintf("\n\t%s.Show = %s", arctypeIdent, __gong__toRawStringLiteral(arctype.Show)))
			values.WriteString(fmt.Sprintf("\n\t%s.Actuate = %s", arctypeIdent, __gong__toRawStringLiteral(arctype.Actuate)))
			values.WriteString(fmt.Sprintf("\n\t%s.From = %s", arctypeIdent, __gong__toRawStringLiteral(arctype.From)))
			values.WriteString(fmt.Sprintf("\n\t%s.To = %s", arctypeIdent, __gong__toRawStringLiteral(arctype.To)))
			for _, elem := range arctype.Title_1 {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Title_1 = append(%s.Title_1, %s)", arctypeIdent, arctypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, extended := range __gong__sortStageSetInstances(stage.Extendeds, stage.Extended_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			extendedIdent := extended.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&xlink.Extended{Name: %s}).Stage(stage)", extendedIdent, __gong__toRawStringLiteral(extended.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", extendedIdent, __gong__toRawStringLiteral(extended.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Type_XSD = %s", extendedIdent, __gong__toRawStringLiteral(extended.Type_XSD)))
			values.WriteString(fmt.Sprintf("\n\t%s.Role = %s", extendedIdent, __gong__toRawStringLiteral(extended.Role)))
			values.WriteString(fmt.Sprintf("\n\t%s.Title = %s", extendedIdent, __gong__toRawStringLiteral(extended.Title)))
			if extended.Title_1 != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := extended.Title_1.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Title_1 = %s", extendedIdent, targetIdent))
			}
			if extended.Resource != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := extended.Resource.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Resource = %s", extendedIdent, targetIdent))
			}
			if extended.Locator != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := extended.Locator.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Locator = %s", extendedIdent, targetIdent))
			}
			if extended.Arc != nil {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := extended.Arc.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Arc = %s", extendedIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, locatortype := range __gong__sortStageSetInstances(stage.LocatorTypes, stage.LocatorType_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			locatortypeIdent := locatortype.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&xlink.LocatorType{Name: %s}).Stage(stage)", locatortypeIdent, __gong__toRawStringLiteral(locatortype.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", locatortypeIdent, __gong__toRawStringLiteral(locatortype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Type_XSD = %s", locatortypeIdent, __gong__toRawStringLiteral(locatortype.Type_XSD)))
			values.WriteString(fmt.Sprintf("\n\t%s.Href = %s", locatortypeIdent, __gong__toRawStringLiteral(locatortype.Href)))
			values.WriteString(fmt.Sprintf("\n\t%s.Role = %s", locatortypeIdent, __gong__toRawStringLiteral(locatortype.Role)))
			values.WriteString(fmt.Sprintf("\n\t%s.Title = %s", locatortypeIdent, __gong__toRawStringLiteral(locatortype.Title)))
			values.WriteString(fmt.Sprintf("\n\t%s.Label = %s", locatortypeIdent, __gong__toRawStringLiteral(locatortype.Label)))
			for _, elem := range locatortype.Title_1 {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Title_1 = append(%s.Title_1, %s)", locatortypeIdent, locatortypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, resourcetype := range __gong__sortStageSetInstances(stage.ResourceTypes, stage.ResourceType_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			resourcetypeIdent := resourcetype.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&xlink.ResourceType{Name: %s}).Stage(stage)", resourcetypeIdent, __gong__toRawStringLiteral(resourcetype.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", resourcetypeIdent, __gong__toRawStringLiteral(resourcetype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Type_XSD = %s", resourcetypeIdent, __gong__toRawStringLiteral(resourcetype.Type_XSD)))
			values.WriteString(fmt.Sprintf("\n\t%s.Role = %s", resourcetypeIdent, __gong__toRawStringLiteral(resourcetype.Role)))
			values.WriteString(fmt.Sprintf("\n\t%s.Title = %s", resourcetypeIdent, __gong__toRawStringLiteral(resourcetype.Title)))
			values.WriteString(fmt.Sprintf("\n\t%s.Label = %s", resourcetypeIdent, __gong__toRawStringLiteral(resourcetype.Label)))
		}
	}
	if stage != nil {
		for _, simple := range __gong__sortStageSetInstances(stage.Simples, stage.Simple_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			simpleIdent := simple.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&xlink.Simple{Name: %s}).Stage(stage)", simpleIdent, __gong__toRawStringLiteral(simple.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", simpleIdent, __gong__toRawStringLiteral(simple.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Type_XSD = %s", simpleIdent, __gong__toRawStringLiteral(simple.Type_XSD)))
			values.WriteString(fmt.Sprintf("\n\t%s.Href = %s", simpleIdent, __gong__toRawStringLiteral(simple.Href)))
			values.WriteString(fmt.Sprintf("\n\t%s.Role = %s", simpleIdent, __gong__toRawStringLiteral(simple.Role)))
			values.WriteString(fmt.Sprintf("\n\t%s.Arcrole = %s", simpleIdent, __gong__toRawStringLiteral(simple.Arcrole)))
			values.WriteString(fmt.Sprintf("\n\t%s.Title = %s", simpleIdent, __gong__toRawStringLiteral(simple.Title)))
			values.WriteString(fmt.Sprintf("\n\t%s.Show = %s", simpleIdent, __gong__toRawStringLiteral(simple.Show)))
			values.WriteString(fmt.Sprintf("\n\t%s.Actuate = %s", simpleIdent, __gong__toRawStringLiteral(simple.Actuate)))
		}
	}
	if stage != nil {
		for _, titleelttype := range __gong__sortStageSetInstances(stage.TitleEltTypes, stage.TitleEltType_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			titleelttypeIdent := titleelttype.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&xlink.TitleEltType{Name: %s}).Stage(stage)", titleelttypeIdent, __gong__toRawStringLiteral(titleelttype.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", titleelttypeIdent, __gong__toRawStringLiteral(titleelttype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Type_XSD = %s", titleelttypeIdent, __gong__toRawStringLiteral(titleelttype.Type_XSD)))
			values.WriteString(fmt.Sprintf("\n\t%s.Lang = %s", titleelttypeIdent, __gong__toRawStringLiteral(titleelttype.Lang)))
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
go run github.com/fullstack-lang/gong/app/xsd/tests/musicxml/go/models/xlink/probe/cmd/probe@%s stage.go
*/
package %s

import (
	"slices"
	"time"

	"github.com/fullstack-lang/gong/app/xsd/tests/musicxml/go/models/xlink"
	"github.com/fullstack-lang/gong/app/xsd/tests/musicxml/go/models/xmlxsd"%s
)

var (
	_ time.Time
	_ = slices.Index[[]int, int]

	_ *xlink.Stage
	_ *xmlxsd.Stage
)%s

// function will stage objects across all coordinated stages
func _(stage *xlink.Stage) {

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

	if modelsPackageName != "" && modelsPackageName != "github.com/fullstack-lang/gong/app/xsd/tests/musicxml/go/models/xlink" {
		res = strings.ReplaceAll(res, "\"github.com/fullstack-lang/gong/app/xsd/tests/musicxml/go/models/xlink\"", fmt.Sprintf("%q", modelsPackageName))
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
	ident := gong_runtime.FormatExportIdentifier("xlink", inst.GongGetGongstructName(), inst.GongGetOrder(stage))
	stage.SetInstanceExportIdent(inst, ident)
	return ident
}

// MarshallOwnDirectory marshals only this stage's own file (stage_xlink.go) into dirPath
// and returns external persistence data import paths -> sourceDirs referenced by this stage.
func (stage *Stage) MarshallOwnDirectory(dirPath string) (map[string]string, error) {
	if err := os.MkdirAll(dirPath, 0755); err != nil {
		return nil, err
	}
	stageFilePath := filepath.Join(dirPath, "stage_xlink.go")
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

	forced_XmlxsdStage := make(map[any]bool)
	if stage.XmlxsdStage != nil {
		stage.XmlxsdStage.SetForcedExportInstances(forced_XmlxsdStage)
		defer stage.XmlxsdStage.SetForcedExportInstances(nil)
	}

	if stage.XmlxsdStage != nil {
		subFile := filepath.Join(dirPath, stage.XmlxsdStage.GetDirStageFileName())
		_, statErr := os.Stat(subFile)
		if stage.XmlxsdStage.HasLocalInstances() || len(stage.XmlxsdStage.GetKnownExportsMap()) > 0 || statErr == nil {
			subImports, errSub := stage.XmlxsdStage.MarshallOwnDirectory(dirPath)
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
	managedFiles["stage_xlink.go"] = true
	if stage.XmlxsdStage != nil {
		managedFiles[stage.XmlxsdStage.GetDirStageFileName()] = true
	}

	keepRefs := gong_runtime.CollectReferencedExportIdentsInDir(dirPath, managedFiles)
	stage.GongCompactForSquash(make(map[any]bool), keepRefs)

	stage.SetSuppressTombstones(true, keepRefs)
	defer stage.SetSuppressTombstones(false, nil)
	if stage.XmlxsdStage != nil {
		stage.XmlxsdStage.SetSuppressTombstones(true, keepRefs)
		defer stage.XmlxsdStage.SetSuppressTombstones(false, nil)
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
	managedFiles["stage_xlink.go"] = true
	if stage.XmlxsdStage != nil {
		managedFiles[stage.XmlxsdStage.GetDirStageFileName()] = true
	}

	keepRefs := gong_runtime.CollectReferencedExportIdentsInFiles(existingFiles, managedFiles)
	stage.GongCompactForSquash(make(map[any]bool), keepRefs)

	stage.SetSuppressTombstones(true, keepRefs)
	defer stage.SetSuppressTombstones(false, nil)
	if stage.XmlxsdStage != nil {
		stage.XmlxsdStage.SetSuppressTombstones(true, keepRefs)
		defer stage.XmlxsdStage.SetSuppressTombstones(false, nil)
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
	return "stage_xlink.go"
}

// MarshallDirectoryFiles marshals the stage (and coordinated sub-stages) in memory as directory files
// (stage_xlink.go, sub-stage files, and optionally go.mod), suitable for both native and WASM bridges.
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

	forced_XmlxsdStage := make(map[any]bool)
	if stage.XmlxsdStage != nil {
		stage.XmlxsdStage.SetForcedExportInstances(forced_XmlxsdStage)
		defer stage.XmlxsdStage.SetForcedExportInstances(nil)
	}

	if stage.XmlxsdStage != nil {
		if stage.XmlxsdStage.HasLocalInstances() || len(stage.XmlxsdStage.GetKnownExportsMap()) > 0 {
			subCode, subImports, errSub := stage.XmlxsdStage.MarshallOwnDirectoryCode("data", nil)
			if errSub != nil {
				return nil, errSub
			}
			files[stage.XmlxsdStage.GetDirStageFileName()] = []byte(subCode)
			for impP, srcD := range subImports {
				collectExtImportMod(impP, srcD)
			}
		}
	}
	code, ownImports, err := stage.MarshallOwnDirectoryCode("data", nil)
	if err != nil {
		return nil, err
	}
	files["stage_xlink.go"] = []byte(code)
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
// suitable for directory-based module persistence (exposing StageXlink).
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
		for _, ev := range gong_runtime.ScanBytesExportedVars("stage_xlink.go", existingFileBytes) {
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
		for _, arctype := range __gong__sortStageSetInstances(stage.ArcTypes, stage.ArcType_stagedOrder) {
			if stage.IsExternalInstance(arctype) {
				continue
			}
			arctypeIdent := arctype.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(arctype)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(arctype)
				stage.RecordKnownExport(expIdent, "ArcType", arctype.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &xlink.ArcType{Name: %s}", expIdent, __gong__toRawStringLiteral(arctype.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", arctypeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&xlink.ArcType{Name: %s}).Stage(stage)", arctypeIdent, __gong__toRawStringLiteral(arctype.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", arctypeIdent, __gong__toRawStringLiteral(arctype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Type_XSD = %s", arctypeIdent, __gong__toRawStringLiteral(arctype.Type_XSD)))
			values.WriteString(fmt.Sprintf("\n\t%s.Arcrole = %s", arctypeIdent, __gong__toRawStringLiteral(arctype.Arcrole)))
			values.WriteString(fmt.Sprintf("\n\t%s.Title = %s", arctypeIdent, __gong__toRawStringLiteral(arctype.Title)))
			values.WriteString(fmt.Sprintf("\n\t%s.Show = %s", arctypeIdent, __gong__toRawStringLiteral(arctype.Show)))
			values.WriteString(fmt.Sprintf("\n\t%s.Actuate = %s", arctypeIdent, __gong__toRawStringLiteral(arctype.Actuate)))
			values.WriteString(fmt.Sprintf("\n\t%s.From = %s", arctypeIdent, __gong__toRawStringLiteral(arctype.From)))
			values.WriteString(fmt.Sprintf("\n\t%s.To = %s", arctypeIdent, __gong__toRawStringLiteral(arctype.To)))
			for _, elem := range arctype.Title_1 {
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
				pointers.WriteString(fmt.Sprintf("\n\t%s.Title_1 = append(%s.Title_1, %s)", arctypeIdent, arctypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, extended := range __gong__sortStageSetInstances(stage.Extendeds, stage.Extended_stagedOrder) {
			if stage.IsExternalInstance(extended) {
				continue
			}
			extendedIdent := extended.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(extended)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(extended)
				stage.RecordKnownExport(expIdent, "Extended", extended.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &xlink.Extended{Name: %s}", expIdent, __gong__toRawStringLiteral(extended.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", extendedIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&xlink.Extended{Name: %s}).Stage(stage)", extendedIdent, __gong__toRawStringLiteral(extended.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", extendedIdent, __gong__toRawStringLiteral(extended.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Type_XSD = %s", extendedIdent, __gong__toRawStringLiteral(extended.Type_XSD)))
			values.WriteString(fmt.Sprintf("\n\t%s.Role = %s", extendedIdent, __gong__toRawStringLiteral(extended.Role)))
			values.WriteString(fmt.Sprintf("\n\t%s.Title = %s", extendedIdent, __gong__toRawStringLiteral(extended.Title)))
			if extended.Title_1 != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(extended.Title_1); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(extended.Title_1)
				} else {
					targetIdent = extended.Title_1.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Title_1 = %s", extendedIdent, targetIdent))
			}
			if extended.Resource != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(extended.Resource); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(extended.Resource)
				} else {
					targetIdent = extended.Resource.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Resource = %s", extendedIdent, targetIdent))
			}
			if extended.Locator != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(extended.Locator); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(extended.Locator)
				} else {
					targetIdent = extended.Locator.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Locator = %s", extendedIdent, targetIdent))
			}
			if extended.Arc != nil {
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(extended.Arc); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(extended.Arc)
				} else {
					targetIdent = extended.Arc.GongGetIdentifier(stage)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Arc = %s", extendedIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, locatortype := range __gong__sortStageSetInstances(stage.LocatorTypes, stage.LocatorType_stagedOrder) {
			if stage.IsExternalInstance(locatortype) {
				continue
			}
			locatortypeIdent := locatortype.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(locatortype)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(locatortype)
				stage.RecordKnownExport(expIdent, "LocatorType", locatortype.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &xlink.LocatorType{Name: %s}", expIdent, __gong__toRawStringLiteral(locatortype.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", locatortypeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&xlink.LocatorType{Name: %s}).Stage(stage)", locatortypeIdent, __gong__toRawStringLiteral(locatortype.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", locatortypeIdent, __gong__toRawStringLiteral(locatortype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Type_XSD = %s", locatortypeIdent, __gong__toRawStringLiteral(locatortype.Type_XSD)))
			values.WriteString(fmt.Sprintf("\n\t%s.Href = %s", locatortypeIdent, __gong__toRawStringLiteral(locatortype.Href)))
			values.WriteString(fmt.Sprintf("\n\t%s.Role = %s", locatortypeIdent, __gong__toRawStringLiteral(locatortype.Role)))
			values.WriteString(fmt.Sprintf("\n\t%s.Title = %s", locatortypeIdent, __gong__toRawStringLiteral(locatortype.Title)))
			values.WriteString(fmt.Sprintf("\n\t%s.Label = %s", locatortypeIdent, __gong__toRawStringLiteral(locatortype.Label)))
			for _, elem := range locatortype.Title_1 {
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
				pointers.WriteString(fmt.Sprintf("\n\t%s.Title_1 = append(%s.Title_1, %s)", locatortypeIdent, locatortypeIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, resourcetype := range __gong__sortStageSetInstances(stage.ResourceTypes, stage.ResourceType_stagedOrder) {
			if stage.IsExternalInstance(resourcetype) {
				continue
			}
			resourcetypeIdent := resourcetype.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(resourcetype)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(resourcetype)
				stage.RecordKnownExport(expIdent, "ResourceType", resourcetype.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &xlink.ResourceType{Name: %s}", expIdent, __gong__toRawStringLiteral(resourcetype.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", resourcetypeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&xlink.ResourceType{Name: %s}).Stage(stage)", resourcetypeIdent, __gong__toRawStringLiteral(resourcetype.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", resourcetypeIdent, __gong__toRawStringLiteral(resourcetype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Type_XSD = %s", resourcetypeIdent, __gong__toRawStringLiteral(resourcetype.Type_XSD)))
			values.WriteString(fmt.Sprintf("\n\t%s.Role = %s", resourcetypeIdent, __gong__toRawStringLiteral(resourcetype.Role)))
			values.WriteString(fmt.Sprintf("\n\t%s.Title = %s", resourcetypeIdent, __gong__toRawStringLiteral(resourcetype.Title)))
			values.WriteString(fmt.Sprintf("\n\t%s.Label = %s", resourcetypeIdent, __gong__toRawStringLiteral(resourcetype.Label)))
		}
	}
	if stage != nil {
		for _, simple := range __gong__sortStageSetInstances(stage.Simples, stage.Simple_stagedOrder) {
			if stage.IsExternalInstance(simple) {
				continue
			}
			simpleIdent := simple.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(simple)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(simple)
				stage.RecordKnownExport(expIdent, "Simple", simple.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &xlink.Simple{Name: %s}", expIdent, __gong__toRawStringLiteral(simple.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", simpleIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&xlink.Simple{Name: %s}).Stage(stage)", simpleIdent, __gong__toRawStringLiteral(simple.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", simpleIdent, __gong__toRawStringLiteral(simple.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Type_XSD = %s", simpleIdent, __gong__toRawStringLiteral(simple.Type_XSD)))
			values.WriteString(fmt.Sprintf("\n\t%s.Href = %s", simpleIdent, __gong__toRawStringLiteral(simple.Href)))
			values.WriteString(fmt.Sprintf("\n\t%s.Role = %s", simpleIdent, __gong__toRawStringLiteral(simple.Role)))
			values.WriteString(fmt.Sprintf("\n\t%s.Arcrole = %s", simpleIdent, __gong__toRawStringLiteral(simple.Arcrole)))
			values.WriteString(fmt.Sprintf("\n\t%s.Title = %s", simpleIdent, __gong__toRawStringLiteral(simple.Title)))
			values.WriteString(fmt.Sprintf("\n\t%s.Show = %s", simpleIdent, __gong__toRawStringLiteral(simple.Show)))
			values.WriteString(fmt.Sprintf("\n\t%s.Actuate = %s", simpleIdent, __gong__toRawStringLiteral(simple.Actuate)))
		}
	}
	if stage != nil {
		for _, titleelttype := range __gong__sortStageSetInstances(stage.TitleEltTypes, stage.TitleEltType_stagedOrder) {
			if stage.IsExternalInstance(titleelttype) {
				continue
			}
			titleelttypeIdent := titleelttype.GongGetIdentifier(stage)
			isInstExported := stage.IsForcedExportInstance(titleelttype)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(titleelttype)
				stage.RecordKnownExport(expIdent, "TitleEltType", titleelttype.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &xlink.TitleEltType{Name: %s}", expIdent, __gong__toRawStringLiteral(titleelttype.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", titleelttypeIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&xlink.TitleEltType{Name: %s}).Stage(stage)", titleelttypeIdent, __gong__toRawStringLiteral(titleelttype.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", titleelttypeIdent, __gong__toRawStringLiteral(titleelttype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Type_XSD = %s", titleelttypeIdent, __gong__toRawStringLiteral(titleelttype.Type_XSD)))
			values.WriteString(fmt.Sprintf("\n\t%s.Lang = %s", titleelttypeIdent, __gong__toRawStringLiteral(titleelttype.Lang)))
		}
	}
	validLocalStructs := map[string]bool{"ArcType": true, "Extended": true, "LocatorType": true, "ResourceType": true, "Simple": true, "TitleEltType": true}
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
			exportedVars.WriteString(fmt.Sprintf("\n// Deprecated: unstaged\nvar %s *xlink.%s = nil", ke.ExportIdent, ke.StructName))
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

	"github.com/fullstack-lang/gong/app/xsd/tests/musicxml/go/models/xlink"
	"github.com/fullstack-lang/gong/app/xsd/tests/musicxml/go/models/xmlxsd"%s%s
)

var (
	_ time.Time
	_ = slices.Index[[]int, int]

	_ *xlink.Stage
	_ *xmlxsd.Stage
)%s%s

// StageXlink stages objects into stage
func StageXlink(stage *xlink.Stage) {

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
func (arctype *ArcType) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := arctype.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", arctype.Name)
	case "Type_XSD":
		res = __gong__marshallString(ident, "Type_XSD", arctype.Type_XSD)
	case "Arcrole":
		res = __gong__marshallString(ident, "Arcrole", arctype.Arcrole)
	case "Title":
		res = __gong__marshallString(ident, "Title", arctype.Title)
	case "Show":
		res = __gong__marshallString(ident, "Show", arctype.Show)
	case "Actuate":
		res = __gong__marshallString(ident, "Actuate", arctype.Actuate)
	case "From":
		res = __gong__marshallString(ident, "From", arctype.From)
	case "To":
		res = __gong__marshallString(ident, "To", arctype.To)

	case "Title_1":
		var sb strings.Builder
		for _, _titleelttype := range arctype.Title_1 {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Title_1", _titleelttype.GongGetIdentifier(stage)))
		}
		res = sb.String()
	default:
		log.Panicf("Unknown field %s for Gongstruct ArcType", fieldName)
	}
	return
}

func (extended *Extended) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := extended.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", extended.Name)
	case "Type_XSD":
		res = __gong__marshallString(ident, "Type_XSD", extended.Type_XSD)
	case "Role":
		res = __gong__marshallString(ident, "Role", extended.Role)
	case "Title":
		res = __gong__marshallString(ident, "Title", extended.Title)

	case "Title_1":
		if extended.Title_1 != nil {
			res = __gong__marshallPointer(ident, "Title_1", extended.Title_1.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "Title_1", "nil")
		}
	case "Resource":
		if extended.Resource != nil {
			res = __gong__marshallPointer(ident, "Resource", extended.Resource.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "Resource", "nil")
		}
	case "Locator":
		if extended.Locator != nil {
			res = __gong__marshallPointer(ident, "Locator", extended.Locator.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "Locator", "nil")
		}
	case "Arc":
		if extended.Arc != nil {
			res = __gong__marshallPointer(ident, "Arc", extended.Arc.GongGetIdentifier(stage))
		} else {
			res = __gong__marshallPointer(ident, "Arc", "nil")
		}
	default:
		log.Panicf("Unknown field %s for Gongstruct Extended", fieldName)
	}
	return
}

func (locatortype *LocatorType) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := locatortype.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", locatortype.Name)
	case "Type_XSD":
		res = __gong__marshallString(ident, "Type_XSD", locatortype.Type_XSD)
	case "Href":
		res = __gong__marshallString(ident, "Href", locatortype.Href)
	case "Role":
		res = __gong__marshallString(ident, "Role", locatortype.Role)
	case "Title":
		res = __gong__marshallString(ident, "Title", locatortype.Title)
	case "Label":
		res = __gong__marshallString(ident, "Label", locatortype.Label)

	case "Title_1":
		var sb strings.Builder
		for _, _titleelttype := range locatortype.Title_1 {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Title_1", _titleelttype.GongGetIdentifier(stage)))
		}
		res = sb.String()
	default:
		log.Panicf("Unknown field %s for Gongstruct LocatorType", fieldName)
	}
	return
}

func (resourcetype *ResourceType) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := resourcetype.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", resourcetype.Name)
	case "Type_XSD":
		res = __gong__marshallString(ident, "Type_XSD", resourcetype.Type_XSD)
	case "Role":
		res = __gong__marshallString(ident, "Role", resourcetype.Role)
	case "Title":
		res = __gong__marshallString(ident, "Title", resourcetype.Title)
	case "Label":
		res = __gong__marshallString(ident, "Label", resourcetype.Label)

	default:
		log.Panicf("Unknown field %s for Gongstruct ResourceType", fieldName)
	}
	return
}

func (simple *Simple) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := simple.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", simple.Name)
	case "Type_XSD":
		res = __gong__marshallString(ident, "Type_XSD", simple.Type_XSD)
	case "Href":
		res = __gong__marshallString(ident, "Href", simple.Href)
	case "Role":
		res = __gong__marshallString(ident, "Role", simple.Role)
	case "Arcrole":
		res = __gong__marshallString(ident, "Arcrole", simple.Arcrole)
	case "Title":
		res = __gong__marshallString(ident, "Title", simple.Title)
	case "Show":
		res = __gong__marshallString(ident, "Show", simple.Show)
	case "Actuate":
		res = __gong__marshallString(ident, "Actuate", simple.Actuate)

	default:
		log.Panicf("Unknown field %s for Gongstruct Simple", fieldName)
	}
	return
}

func (titleelttype *TitleEltType) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := titleelttype.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", titleelttype.Name)
	case "Type_XSD":
		res = __gong__marshallString(ident, "Type_XSD", titleelttype.Type_XSD)
	case "Lang":
		res = __gong__marshallString(ident, "Lang", titleelttype.Lang)

	default:
		log.Panicf("Unknown field %s for Gongstruct TitleEltType", fieldName)
	}
	return
}

// insertion point for marshall all fields methods
func (arctype *ArcType) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(arctype.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(arctype.GongMarshallField(stage, "Type_XSD"))
		initializerStatements.WriteString(arctype.GongMarshallField(stage, "Arcrole"))
		initializerStatements.WriteString(arctype.GongMarshallField(stage, "Title"))
		initializerStatements.WriteString(arctype.GongMarshallField(stage, "Show"))
		initializerStatements.WriteString(arctype.GongMarshallField(stage, "Actuate"))
		initializerStatements.WriteString(arctype.GongMarshallField(stage, "From"))
		initializerStatements.WriteString(arctype.GongMarshallField(stage, "To"))
		pointersInitializesStatements.WriteString(arctype.GongMarshallField(stage, "Title_1"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (extended *Extended) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(extended.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(extended.GongMarshallField(stage, "Type_XSD"))
		initializerStatements.WriteString(extended.GongMarshallField(stage, "Role"))
		initializerStatements.WriteString(extended.GongMarshallField(stage, "Title"))
		pointersInitializesStatements.WriteString(extended.GongMarshallField(stage, "Title_1"))
		pointersInitializesStatements.WriteString(extended.GongMarshallField(stage, "Resource"))
		pointersInitializesStatements.WriteString(extended.GongMarshallField(stage, "Locator"))
		pointersInitializesStatements.WriteString(extended.GongMarshallField(stage, "Arc"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (locatortype *LocatorType) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(locatortype.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(locatortype.GongMarshallField(stage, "Type_XSD"))
		initializerStatements.WriteString(locatortype.GongMarshallField(stage, "Href"))
		initializerStatements.WriteString(locatortype.GongMarshallField(stage, "Role"))
		initializerStatements.WriteString(locatortype.GongMarshallField(stage, "Title"))
		initializerStatements.WriteString(locatortype.GongMarshallField(stage, "Label"))
		pointersInitializesStatements.WriteString(locatortype.GongMarshallField(stage, "Title_1"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (resourcetype *ResourceType) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(resourcetype.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(resourcetype.GongMarshallField(stage, "Type_XSD"))
		initializerStatements.WriteString(resourcetype.GongMarshallField(stage, "Role"))
		initializerStatements.WriteString(resourcetype.GongMarshallField(stage, "Title"))
		initializerStatements.WriteString(resourcetype.GongMarshallField(stage, "Label"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (simple *Simple) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(simple.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(simple.GongMarshallField(stage, "Type_XSD"))
		initializerStatements.WriteString(simple.GongMarshallField(stage, "Href"))
		initializerStatements.WriteString(simple.GongMarshallField(stage, "Role"))
		initializerStatements.WriteString(simple.GongMarshallField(stage, "Arcrole"))
		initializerStatements.WriteString(simple.GongMarshallField(stage, "Title"))
		initializerStatements.WriteString(simple.GongMarshallField(stage, "Show"))
		initializerStatements.WriteString(simple.GongMarshallField(stage, "Actuate"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (titleelttype *TitleEltType) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(titleelttype.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(titleelttype.GongMarshallField(stage, "Type_XSD"))
		initializerStatements.WriteString(titleelttype.GongMarshallField(stage, "Lang"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
