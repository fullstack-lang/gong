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
	modelsPackageName := "github.com/fullstack-lang/gong/lib/load/go/models"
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
		for _, directorytosync := range __gong__sortStageSetInstances(stage.DirectoryToSyncs, stage.DirectoryToSync_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			directorytosyncIdent := directorytosync.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.DirectoryToSync{Name: %s}).Stage(stage)", directorytosyncIdent, __gong__toRawStringLiteral(directorytosync.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", directorytosyncIdent, __gong__toRawStringLiteral(directorytosync.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.SyncToken = %s", directorytosyncIdent, __gong__toRawStringLiteral(directorytosync.SyncToken)))
			values.WriteString(fmt.Sprintf("\n\t%s.EncodedFiles = %s", directorytosyncIdent, __gong__toRawStringLiteral(directorytosync.EncodedFiles)))
			values.WriteString(fmt.Sprintf("\n\t%s.DeletedFiles = %s", directorytosyncIdent, __gong__toRawStringLiteral(directorytosync.DeletedFiles)))
		}
	}
	if stage != nil {
		for _, directorytoupload := range __gong__sortStageSetInstances(stage.DirectoryToUploads, stage.DirectoryToUpload_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			directorytouploadIdent := directorytoupload.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.DirectoryToUpload{Name: %s}).Stage(stage)", directorytouploadIdent, __gong__toRawStringLiteral(directorytoupload.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", directorytouploadIdent, __gong__toRawStringLiteral(directorytoupload.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.EncodedFiles = %s", directorytouploadIdent, __gong__toRawStringLiteral(directorytoupload.EncodedFiles)))
		}
	}
	if stage != nil {
		for _, filetodownload := range __gong__sortStageSetInstances(stage.FileToDownloads, stage.FileToDownload_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			filetodownloadIdent := filetodownload.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.FileToDownload{Name: %s}).Stage(stage)", filetodownloadIdent, __gong__toRawStringLiteral(filetodownload.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", filetodownloadIdent, __gong__toRawStringLiteral(filetodownload.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Base64EncodedContent = %s", filetodownloadIdent, __gong__toRawStringLiteral(filetodownload.Base64EncodedContent)))
		}
	}
	if stage != nil {
		for _, filetoupload := range __gong__sortStageSetInstances(stage.FileToUploads, stage.FileToUpload_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			filetouploadIdent := filetoupload.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.FileToUpload{Name: %s}).Stage(stage)", filetouploadIdent, __gong__toRawStringLiteral(filetoupload.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", filetouploadIdent, __gong__toRawStringLiteral(filetoupload.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Base64EncodedContent = %s", filetouploadIdent, __gong__toRawStringLiteral(filetoupload.Base64EncodedContent)))
		}
	}
	if stage != nil {
		for _, message := range __gong__sortStageSetInstances(stage.Messages, stage.Message_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			messageIdent := message.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.Message{Name: %s}).Stage(stage)", messageIdent, __gong__toRawStringLiteral(message.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", messageIdent, __gong__toRawStringLiteral(message.Name)))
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
go run github.com/fullstack-lang/gong/lib/load/go/models/probe/cmd/probe@%s stage.go
*/
package %s

import (
	"slices"
	"time"

	"github.com/fullstack-lang/gong/lib/load/go/models"%s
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

	if modelsPackageName != "" && modelsPackageName != "github.com/fullstack-lang/gong/lib/load/go/models" {
		res = strings.ReplaceAll(res, "\"github.com/fullstack-lang/gong/lib/load/go/models\"", fmt.Sprintf("%q", modelsPackageName))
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
	ident := gong_runtime.FormatExportIdentifier("load", inst.GongGetGongstructName(), inst.GongGetOrder(stage))
	stage.SetInstanceExportIdent(inst, ident)
	return ident
}

// MarshallOwnDirectory marshals only this stage's own file (stage_load.go) into dirPath
// and returns external persistence data import paths -> sourceDirs referenced by this stage.
func (stage *Stage) MarshallOwnDirectory(dirPath string) (map[string]string, error) {
	if err := os.MkdirAll(dirPath, 0755); err != nil {
		return nil, err
	}
	stageFilePath := filepath.Join(dirPath, "stage_load.go")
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
	managedFiles["stage_load.go"] = true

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
	managedFiles["stage_load.go"] = true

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
	return "stage_load.go"
}

// MarshallDirectoryFiles marshals the stage (and coordinated sub-stages) in memory as directory files
// (stage_load.go, sub-stage files, and optionally go.mod), suitable for both native and WASM bridges.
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
	files["stage_load.go"] = []byte(code)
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
// suitable for directory-based module persistence (exposing StageLoad).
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
		for _, ev := range gong_runtime.ScanBytesExportedVars("stage_load.go", existingFileBytes) {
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
		for _, directorytosync := range __gong__sortStageSetInstances(stage.DirectoryToSyncs, stage.DirectoryToSync_stagedOrder) {
			if stage.IsExternalInstance(directorytosync) {
				continue
			}
			directorytosyncIdent := strings.Replace(directorytosync.GongGetIdentifier(stage), "__models__", "__load__", 1)
			isInstExported := stage.IsForcedExportInstance(directorytosync)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(directorytosync)
				stage.RecordKnownExport(expIdent, "DirectoryToSync", directorytosync.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &load.DirectoryToSync{Name: %s}", expIdent, __gong__toRawStringLiteral(directorytosync.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", directorytosyncIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&load.DirectoryToSync{Name: %s}).Stage(stage)", directorytosyncIdent, __gong__toRawStringLiteral(directorytosync.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", directorytosyncIdent, __gong__toRawStringLiteral(directorytosync.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.SyncToken = %s", directorytosyncIdent, __gong__toRawStringLiteral(directorytosync.SyncToken)))
			values.WriteString(fmt.Sprintf("\n\t%s.EncodedFiles = %s", directorytosyncIdent, __gong__toRawStringLiteral(directorytosync.EncodedFiles)))
			values.WriteString(fmt.Sprintf("\n\t%s.DeletedFiles = %s", directorytosyncIdent, __gong__toRawStringLiteral(directorytosync.DeletedFiles)))
		}
	}
	if stage != nil {
		for _, directorytoupload := range __gong__sortStageSetInstances(stage.DirectoryToUploads, stage.DirectoryToUpload_stagedOrder) {
			if stage.IsExternalInstance(directorytoupload) {
				continue
			}
			directorytouploadIdent := strings.Replace(directorytoupload.GongGetIdentifier(stage), "__models__", "__load__", 1)
			isInstExported := stage.IsForcedExportInstance(directorytoupload)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(directorytoupload)
				stage.RecordKnownExport(expIdent, "DirectoryToUpload", directorytoupload.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &load.DirectoryToUpload{Name: %s}", expIdent, __gong__toRawStringLiteral(directorytoupload.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", directorytouploadIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&load.DirectoryToUpload{Name: %s}).Stage(stage)", directorytouploadIdent, __gong__toRawStringLiteral(directorytoupload.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", directorytouploadIdent, __gong__toRawStringLiteral(directorytoupload.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.EncodedFiles = %s", directorytouploadIdent, __gong__toRawStringLiteral(directorytoupload.EncodedFiles)))
		}
	}
	if stage != nil {
		for _, filetodownload := range __gong__sortStageSetInstances(stage.FileToDownloads, stage.FileToDownload_stagedOrder) {
			if stage.IsExternalInstance(filetodownload) {
				continue
			}
			filetodownloadIdent := strings.Replace(filetodownload.GongGetIdentifier(stage), "__models__", "__load__", 1)
			isInstExported := stage.IsForcedExportInstance(filetodownload)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(filetodownload)
				stage.RecordKnownExport(expIdent, "FileToDownload", filetodownload.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &load.FileToDownload{Name: %s}", expIdent, __gong__toRawStringLiteral(filetodownload.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", filetodownloadIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&load.FileToDownload{Name: %s}).Stage(stage)", filetodownloadIdent, __gong__toRawStringLiteral(filetodownload.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", filetodownloadIdent, __gong__toRawStringLiteral(filetodownload.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Base64EncodedContent = %s", filetodownloadIdent, __gong__toRawStringLiteral(filetodownload.Base64EncodedContent)))
		}
	}
	if stage != nil {
		for _, filetoupload := range __gong__sortStageSetInstances(stage.FileToUploads, stage.FileToUpload_stagedOrder) {
			if stage.IsExternalInstance(filetoupload) {
				continue
			}
			filetouploadIdent := strings.Replace(filetoupload.GongGetIdentifier(stage), "__models__", "__load__", 1)
			isInstExported := stage.IsForcedExportInstance(filetoupload)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(filetoupload)
				stage.RecordKnownExport(expIdent, "FileToUpload", filetoupload.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &load.FileToUpload{Name: %s}", expIdent, __gong__toRawStringLiteral(filetoupload.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", filetouploadIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&load.FileToUpload{Name: %s}).Stage(stage)", filetouploadIdent, __gong__toRawStringLiteral(filetoupload.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", filetouploadIdent, __gong__toRawStringLiteral(filetoupload.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Base64EncodedContent = %s", filetouploadIdent, __gong__toRawStringLiteral(filetoupload.Base64EncodedContent)))
		}
	}
	if stage != nil {
		for _, message := range __gong__sortStageSetInstances(stage.Messages, stage.Message_stagedOrder) {
			if stage.IsExternalInstance(message) {
				continue
			}
			messageIdent := strings.Replace(message.GongGetIdentifier(stage), "__models__", "__load__", 1)
			isInstExported := stage.IsForcedExportInstance(message)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(message)
				stage.RecordKnownExport(expIdent, "Message", message.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &load.Message{Name: %s}", expIdent, __gong__toRawStringLiteral(message.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", messageIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&load.Message{Name: %s}).Stage(stage)", messageIdent, __gong__toRawStringLiteral(message.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", messageIdent, __gong__toRawStringLiteral(message.Name)))
		}
	}
	validLocalStructs := map[string]bool{"DirectoryToSync": true, "DirectoryToUpload": true, "FileToDownload": true, "FileToUpload": true, "Message": true}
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
			exportedVars.WriteString(fmt.Sprintf("\n// Deprecated: unstaged\nvar %s *load.%s = nil", ke.ExportIdent, ke.StructName))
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

	load "github.com/fullstack-lang/gong/lib/load/go/models"%s%s
)

var (
	_ time.Time
	_ = slices.Index[[]int, int]

	_ *load.Stage
)%s%s

// StageLoad stages objects into stage
func StageLoad(stage *load.Stage) {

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
func (directorytosync *DirectoryToSync) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := directorytosync.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", directorytosync.Name)
	case "SyncToken":
		res = __gong__marshallString(ident, "SyncToken", directorytosync.SyncToken)
	case "EncodedFiles":
		res = __gong__marshallString(ident, "EncodedFiles", directorytosync.EncodedFiles)
	case "DeletedFiles":
		res = __gong__marshallString(ident, "DeletedFiles", directorytosync.DeletedFiles)

	default:
		log.Panicf("Unknown field %s for Gongstruct DirectoryToSync", fieldName)
	}
	return
}

func (directorytoupload *DirectoryToUpload) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := directorytoupload.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", directorytoupload.Name)
	case "EncodedFiles":
		res = __gong__marshallString(ident, "EncodedFiles", directorytoupload.EncodedFiles)

	default:
		log.Panicf("Unknown field %s for Gongstruct DirectoryToUpload", fieldName)
	}
	return
}

func (filetodownload *FileToDownload) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := filetodownload.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", filetodownload.Name)
	case "Base64EncodedContent":
		res = __gong__marshallString(ident, "Base64EncodedContent", filetodownload.Base64EncodedContent)

	default:
		log.Panicf("Unknown field %s for Gongstruct FileToDownload", fieldName)
	}
	return
}

func (filetoupload *FileToUpload) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := filetoupload.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", filetoupload.Name)
	case "Base64EncodedContent":
		res = __gong__marshallString(ident, "Base64EncodedContent", filetoupload.Base64EncodedContent)

	default:
		log.Panicf("Unknown field %s for Gongstruct FileToUpload", fieldName)
	}
	return
}

func (message *Message) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := message.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", message.Name)

	default:
		log.Panicf("Unknown field %s for Gongstruct Message", fieldName)
	}
	return
}

// insertion point for marshall all fields methods
func (directorytosync *DirectoryToSync) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(directorytosync.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(directorytosync.GongMarshallField(stage, "SyncToken"))
		initializerStatements.WriteString(directorytosync.GongMarshallField(stage, "EncodedFiles"))
		initializerStatements.WriteString(directorytosync.GongMarshallField(stage, "DeletedFiles"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (directorytoupload *DirectoryToUpload) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(directorytoupload.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(directorytoupload.GongMarshallField(stage, "EncodedFiles"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (filetodownload *FileToDownload) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(filetodownload.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(filetodownload.GongMarshallField(stage, "Base64EncodedContent"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (filetoupload *FileToUpload) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(filetoupload.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(filetoupload.GongMarshallField(stage, "Base64EncodedContent"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (message *Message) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(message.GongMarshallField(stage, "Name"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
