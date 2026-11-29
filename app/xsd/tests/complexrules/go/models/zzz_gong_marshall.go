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
	modelsPackageName := "github.com/fullstack-lang/gong/app/xsd/tests/complexrules/go/models"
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

	if stage.CommonStage != nil {
		for _, baseitemtype := range __gong__sortStageSetInstances(stage.CommonStage.BaseItemTypes, stage.CommonStage.BaseItemType_stagedOrder) {
			if lastStageDecl != "CommonStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "CommonStage"
			}
			baseitemtypeIdent := baseitemtype.GongGetIdentifier(stage.CommonStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&common.BaseItemType{Name: %s}).Stage(stage.CommonStage)", baseitemtypeIdent, __gong__toRawStringLiteral(baseitemtype.Name)))
			if lastStageVal != "CommonStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "CommonStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", baseitemtypeIdent, __gong__toRawStringLiteral(baseitemtype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Code = %s", baseitemtypeIdent, __gong__toRawStringLiteral(baseitemtype.Code)))
			values.WriteString(fmt.Sprintf("\n\t%s.Score = %s", baseitemtypeIdent, __gong__toRawStringLiteral(baseitemtype.Score)))
		}
	}
	if stage.RefsStage != nil {
		for _, reftargettype := range __gong__sortStageSetInstances(stage.RefsStage.RefTargetTypes, stage.RefsStage.RefTargetType_stagedOrder) {
			if lastStageDecl != "RefsStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "RefsStage"
			}
			reftargettypeIdent := reftargettype.GongGetIdentifier(stage.RefsStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&refs.RefTargetType{Name: %s}).Stage(stage.RefsStage)", reftargettypeIdent, __gong__toRawStringLiteral(reftargettype.Name)))
			if lastStageVal != "RefsStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "RefsStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", reftargettypeIdent, __gong__toRawStringLiteral(reftargettype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", reftargettypeIdent, __gong__toRawStringLiteral(reftargettype.Id)))
			if reftargettype.Status.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.Status = refs.%s", reftargettypeIdent, reftargettype.Status.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.Status = \"\"", reftargettypeIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.CreatedBy = %s", reftargettypeIdent, __gong__toRawStringLiteral(reftargettype.CreatedBy)))
			values.WriteString(fmt.Sprintf("\n\t%s.Label = %s", reftargettypeIdent, __gong__toRawStringLiteral(reftargettype.Label)))
		}
	}
	if stage != nil {
		for _, catalog := range __gong__sortStageSetInstances(stage.Catalogs, stage.Catalog_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			catalogIdent := catalog.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.Catalog{Name: %s}).Stage(stage)", catalogIdent, __gong__toRawStringLiteral(catalog.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", catalogIdent, __gong__toRawStringLiteral(catalog.Name)))
			for _, elem := range catalog.Target {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage.RefsStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Target = append(%s.Target, %s)", catalogIdent, catalogIdent, targetIdent))
			}
			for _, elem := range catalog.Item {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Item = append(%s.Item, %s)", catalogIdent, catalogIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, deriveditemtype := range __gong__sortStageSetInstances(stage.DerivedItemTypes, stage.DerivedItemType_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			deriveditemtypeIdent := deriveditemtype.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.DerivedItemType{Name: %s}).Stage(stage)", deriveditemtypeIdent, __gong__toRawStringLiteral(deriveditemtype.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", deriveditemtypeIdent, __gong__toRawStringLiteral(deriveditemtype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Code = %s", deriveditemtypeIdent, __gong__toRawStringLiteral(deriveditemtype.Code)))
			values.WriteString(fmt.Sprintf("\n\t%s.Score = %s", deriveditemtypeIdent, __gong__toRawStringLiteral(deriveditemtype.Score)))
			values.WriteString(fmt.Sprintf("\n\t%s.TargetRef = %s", deriveditemtypeIdent, __gong__toRawStringLiteral(deriveditemtype.TargetRef)))
			values.WriteString(fmt.Sprintf("\n\t%s.OptionA = %s", deriveditemtypeIdent, __gong__toRawStringLiteral(deriveditemtype.OptionA)))
			values.WriteString(fmt.Sprintf("\n\t%s.OptionB = %d", deriveditemtypeIdent, deriveditemtype.OptionB))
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
go run github.com/fullstack-lang/gong/app/xsd/tests/complexrules/go/models/probe/cmd/probe@%s stage.go
*/
package %s

import (
	"slices"
	"time"

	"github.com/fullstack-lang/gong/app/xsd/tests/complexrules/go/models"
	"github.com/fullstack-lang/gong/app/xsd/tests/complexrules/go/models/refs"
	"github.com/fullstack-lang/gong/app/xsd/tests/complexrules/go/models/common"%s
)

var (
	_ time.Time
	_ = slices.Index[[]int, int]

	_ *models.Stage
	_ *refs.Stage
	_ *common.Stage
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

	if modelsPackageName != "" && modelsPackageName != "github.com/fullstack-lang/gong/app/xsd/tests/complexrules/go/models" {
		res = strings.ReplaceAll(res, "\"github.com/fullstack-lang/gong/app/xsd/tests/complexrules/go/models\"", fmt.Sprintf("%q", modelsPackageName))
	}

	return res, nil
}

// MarshallDirectory marshals the stage content into dirPath as a directory
// containing stage_complexrules.go exposing StageComplexrules
// (and go.mod unless skipped via skipGoMod or stage.SetSkipGoMod(true)).
func (stage *Stage) MarshallDirectory(dirPath string, skipGoMod ...bool) error {
	skip := stage.GetSkipGoMod()
	if len(skipGoMod) > 0 {
		skip = skipGoMod[0]
	}

	var goModChanged bool
	if skip {
		if err := os.MkdirAll(dirPath, 0755); err != nil {
			return err
		}
	} else {
		var err error
		goModChanged, err = gong_runtime.EnsureDataGoMod(dirPath, "github.com/fullstack-lang/gong")
		if err != nil {
			return err
		}
	}

	code, err := stage.MarshallToDirectoryString("data")
	if err != nil {
		return err
	}

	stageFilePath := filepath.Join(dirPath, "stage_complexrules.go")
	if err := os.WriteFile(stageFilePath, []byte(code), 0644); err != nil {
		return err
	}

	if !skip {
		gong_runtime.FinalizeDataGoMod(dirPath, goModChanged)
	}
	return nil
}

// GetDirStageFileName returns the canonical stage file name for directory persistence.
func (stage *Stage) GetDirStageFileName() string {
	return "stage_complexrules.go"
}

// MarshallDirectoryFiles marshals the stage content in memory as directory files
// (stage_complexrules.go and optionally go.mod), suitable for both native and WASM bridges.
func (stage *Stage) MarshallDirectoryFiles(dirName string, existingGoMod []byte, skipGoMod ...bool) (map[string][]byte, error) {
	skip := stage.GetSkipGoMod()
	if len(skipGoMod) > 0 {
		skip = skipGoMod[0]
	}

	files := make(map[string][]byte)
	if !skip {
		if dirName == "" {
			dirName = "gong_data"
		}
		formattedGoMod, _, err := gong_runtime.BuildDataGoMod(dirName, "github.com/fullstack-lang/gong", existingGoMod)
		if err != nil {
			return nil, err
		}
		if len(formattedGoMod) > 0 {
			files["go.mod"] = formattedGoMod
		}
	}

	code, err := stage.MarshallToDirectoryString("data")
	if err != nil {
		return nil, err
	}
	files["stage_complexrules.go"] = []byte(code)

	return files, nil
}

// MarshallToDirectoryString marshals the stage content into a Go source file string
// suitable for directory-based module persistence (exposing StageComplexrules).
func (stage *Stage) MarshallToDirectoryString(packageName string) (res string, err error) {
	if packageName == "" {
		packageName = "data"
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

	if stage.CommonStage != nil {
		for _, baseitemtype := range __gong__sortStageSetInstances(stage.CommonStage.BaseItemTypes, stage.CommonStage.BaseItemType_stagedOrder) {
			if lastStageDecl != "CommonStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "CommonStage"
			}
			baseitemtypeIdent := baseitemtype.GongGetIdentifier(stage.CommonStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&common.BaseItemType{Name: %s}).Stage(stage.CommonStage)", baseitemtypeIdent, __gong__toRawStringLiteral(baseitemtype.Name)))
			if lastStageVal != "CommonStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "CommonStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", baseitemtypeIdent, __gong__toRawStringLiteral(baseitemtype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Code = %s", baseitemtypeIdent, __gong__toRawStringLiteral(baseitemtype.Code)))
			values.WriteString(fmt.Sprintf("\n\t%s.Score = %s", baseitemtypeIdent, __gong__toRawStringLiteral(baseitemtype.Score)))
		}
	}
	if stage.RefsStage != nil {
		for _, reftargettype := range __gong__sortStageSetInstances(stage.RefsStage.RefTargetTypes, stage.RefsStage.RefTargetType_stagedOrder) {
			if lastStageDecl != "RefsStage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "RefsStage"
			}
			reftargettypeIdent := reftargettype.GongGetIdentifier(stage.RefsStage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&refs.RefTargetType{Name: %s}).Stage(stage.RefsStage)", reftargettypeIdent, __gong__toRawStringLiteral(reftargettype.Name)))
			if lastStageVal != "RefsStage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "RefsStage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", reftargettypeIdent, __gong__toRawStringLiteral(reftargettype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Id = %s", reftargettypeIdent, __gong__toRawStringLiteral(reftargettype.Id)))
			if reftargettype.Status.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.Status = refs.%s", reftargettypeIdent, reftargettype.Status.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.Status = \"\"", reftargettypeIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.CreatedBy = %s", reftargettypeIdent, __gong__toRawStringLiteral(reftargettype.CreatedBy)))
			values.WriteString(fmt.Sprintf("\n\t%s.Label = %s", reftargettypeIdent, __gong__toRawStringLiteral(reftargettype.Label)))
		}
	}
	if stage != nil {
		for _, catalog := range __gong__sortStageSetInstances(stage.Catalogs, stage.Catalog_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			catalogIdent := strings.Replace(catalog.GongGetIdentifier(stage), "__models__", "__complexrules__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&complexrules.Catalog{Name: %s}).Stage(stage)", catalogIdent, __gong__toRawStringLiteral(catalog.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", catalogIdent, __gong__toRawStringLiteral(catalog.Name)))
			for _, elem := range catalog.Target {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage.RefsStage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Target = append(%s.Target, %s)", catalogIdent, catalogIdent, targetIdent))
			}
			for _, elem := range catalog.Item {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__complexrules__", 1)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Item = append(%s.Item, %s)", catalogIdent, catalogIdent, targetIdent))
			}
		}
	}
	if stage != nil {
		for _, deriveditemtype := range __gong__sortStageSetInstances(stage.DerivedItemTypes, stage.DerivedItemType_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			deriveditemtypeIdent := strings.Replace(deriveditemtype.GongGetIdentifier(stage), "__models__", "__complexrules__", 1)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&complexrules.DerivedItemType{Name: %s}).Stage(stage)", deriveditemtypeIdent, __gong__toRawStringLiteral(deriveditemtype.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", deriveditemtypeIdent, __gong__toRawStringLiteral(deriveditemtype.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Code = %s", deriveditemtypeIdent, __gong__toRawStringLiteral(deriveditemtype.Code)))
			values.WriteString(fmt.Sprintf("\n\t%s.Score = %s", deriveditemtypeIdent, __gong__toRawStringLiteral(deriveditemtype.Score)))
			values.WriteString(fmt.Sprintf("\n\t%s.TargetRef = %s", deriveditemtypeIdent, __gong__toRawStringLiteral(deriveditemtype.TargetRef)))
			values.WriteString(fmt.Sprintf("\n\t%s.OptionA = %s", deriveditemtypeIdent, __gong__toRawStringLiteral(deriveditemtype.OptionA)))
			values.WriteString(fmt.Sprintf("\n\t%s.OptionB = %d", deriveditemtypeIdent, deriveditemtype.OptionB))
		}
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

	complexrules "github.com/fullstack-lang/gong/app/xsd/tests/complexrules/go/models"
	"github.com/fullstack-lang/gong/app/xsd/tests/complexrules/go/models/refs"
	"github.com/fullstack-lang/gong/app/xsd/tests/complexrules/go/models/common"%s
)

var (
	_ time.Time
	_ = slices.Index[[]int, int]

	_ *complexrules.Stage
	_ *refs.Stage
	_ *common.Stage
)%s

// StageComplexrules stages objects into stage
func StageComplexrules(stage *complexrules.Stage) {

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
`, goModuleVersion, packageName, metaImports.String(), metaDummies.String(), declarations.String(), values.String(), pointers.String())

	return res, nil
}

// insertion point for marshall field methods
func (catalog *Catalog) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := catalog.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", catalog.Name)

	case "Item":
		var sb strings.Builder
		for _, _deriveditemtype := range catalog.Item {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Item", _deriveditemtype.GongGetIdentifier(stage)))
		}
		res = sb.String()
	default:
		log.Panicf("Unknown field %s for Gongstruct Catalog", fieldName)
	}
	return
}

func (deriveditemtype *DerivedItemType) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := deriveditemtype.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", deriveditemtype.Name)
	case "Code":
		res = __gong__marshallString(ident, "Code", deriveditemtype.Code)
	case "Score":
		res = __gong__marshallString(ident, "Score", deriveditemtype.Score)
	case "TargetRef":
		res = __gong__marshallString(ident, "TargetRef", deriveditemtype.TargetRef)
	case "OptionA":
		res = __gong__marshallString(ident, "OptionA", deriveditemtype.OptionA)
	case "OptionB":
		res = __gong__marshallInt(ident, "OptionB", deriveditemtype.OptionB)

	default:
		log.Panicf("Unknown field %s for Gongstruct DerivedItemType", fieldName)
	}
	return
}

// insertion point for marshall all fields methods
func (catalog *Catalog) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(catalog.GongMarshallField(stage, "Name"))
		pointersInitializesStatements.WriteString(catalog.GongMarshallField(stage, "Item"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (deriveditemtype *DerivedItemType) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(deriveditemtype.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(deriveditemtype.GongMarshallField(stage, "Code"))
		initializerStatements.WriteString(deriveditemtype.GongMarshallField(stage, "Score"))
		initializerStatements.WriteString(deriveditemtype.GongMarshallField(stage, "TargetRef"))
		initializerStatements.WriteString(deriveditemtype.GongMarshallField(stage, "OptionA"))
		initializerStatements.WriteString(deriveditemtype.GongMarshallField(stage, "OptionB"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
