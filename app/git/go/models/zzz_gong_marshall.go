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
	modelsPackageName := "github.com/fullstack-lang/gong/app/git/go/models"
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
		for _, commitentry := range __gong__sortStageSetInstances(stage.CommitEntrys, stage.CommitEntry_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			commitentryIdent := commitentry.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.CommitEntry{Name: %s}).Stage(stage)", commitentryIdent, __gong__toRawStringLiteral(commitentry.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", commitentryIdent, __gong__toRawStringLiteral(commitentry.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Hash = %s", commitentryIdent, __gong__toRawStringLiteral(commitentry.Hash)))
			values.WriteString(fmt.Sprintf("\n\t%s.ShortHash = %s", commitentryIdent, __gong__toRawStringLiteral(commitentry.ShortHash)))
			values.WriteString(fmt.Sprintf("\n\t%s.Subject = %s", commitentryIdent, __gong__toRawStringLiteral(commitentry.Subject)))
			values.WriteString(fmt.Sprintf("\n\t%s.AuthorName = %s", commitentryIdent, __gong__toRawStringLiteral(commitentry.AuthorName)))
			values.WriteString(fmt.Sprintf("\n\t%s.AuthorEmail = %s", commitentryIdent, __gong__toRawStringLiteral(commitentry.AuthorEmail)))
			values.WriteString(fmt.Sprintf("\n\t%s.CommittedAt, _ = time.Parse(\"2006-01-02 15:04:05.999999999 -0700 MST\", \"%s\")", commitentryIdent, commitentry.CommittedAt.String()))
			values.WriteString(fmt.Sprintf("\n\t%s.FilesChanged = %d", commitentryIdent, commitentry.FilesChanged))
			values.WriteString(fmt.Sprintf("\n\t%s.Additions = %d", commitentryIdent, commitentry.Additions))
			values.WriteString(fmt.Sprintf("\n\t%s.Deletions = %d", commitentryIdent, commitentry.Deletions))
			values.WriteString(fmt.Sprintf("\n\t%s.Message = %s", commitentryIdent, __gong__toRawStringLiteral(commitentry.Message)))
			values.WriteString(fmt.Sprintf("\n\t%s.UnifiedPatch = %s", commitentryIdent, __gong__toRawStringLiteral(commitentry.UnifiedPatch)))
		}
	}
	if stage != nil {
		for _, filestatus := range __gong__sortStageSetInstances(stage.FileStatuss, stage.FileStatus_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			filestatusIdent := filestatus.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.FileStatus{Name: %s}).Stage(stage)", filestatusIdent, __gong__toRawStringLiteral(filestatus.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", filestatusIdent, __gong__toRawStringLiteral(filestatus.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.FilePath = %s", filestatusIdent, __gong__toRawStringLiteral(filestatus.FilePath)))
			if filestatus.Area.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.Area = models.%s", filestatusIdent, filestatus.Area.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.Area = \"\"", filestatusIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.StatusCode = %s", filestatusIdent, __gong__toRawStringLiteral(filestatus.StatusCode)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsStaged = %t", filestatusIdent, filestatus.IsStaged))
			values.WriteString(fmt.Sprintf("\n\t%s.IsBinary = %t", filestatusIdent, filestatus.IsBinary))
			values.WriteString(fmt.Sprintf("\n\t%s.Additions = %d", filestatusIdent, filestatus.Additions))
			values.WriteString(fmt.Sprintf("\n\t%s.Deletions = %d", filestatusIdent, filestatus.Deletions))
			values.WriteString(fmt.Sprintf("\n\t%s.UnifiedDiff = %s", filestatusIdent, __gong__toRawStringLiteral(filestatus.UnifiedDiff)))
		}
	}
	if stage != nil {
		for _, repository := range __gong__sortStageSetInstances(stage.Repositorys, stage.Repository_stagedOrder) {
			if lastStageDecl != "Stage" {
				if declarations.Len() > 0 {
					declarations.WriteString("\n")
				}
				lastStageDecl = "Stage"
			}
			repositoryIdent := repository.GongGetIdentifier(stage)
			declarations.WriteString(fmt.Sprintf("\n\t%s := (&models.Repository{Name: %s}).Stage(stage)", repositoryIdent, __gong__toRawStringLiteral(repository.Name)))
			if lastStageVal != "Stage" {
				if values.Len() > 0 {
					values.WriteString("\n")
				}
				lastStageVal = "Stage"
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", repositoryIdent, __gong__toRawStringLiteral(repository.Name)))
			if repository.RepoState.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.RepoState = models.%s", repositoryIdent, repository.RepoState.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.RepoState = \"\"", repositoryIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.BranchName = %s", repositoryIdent, __gong__toRawStringLiteral(repository.BranchName)))
			values.WriteString(fmt.Sprintf("\n\t%s.HeadShortHash = %s", repositoryIdent, __gong__toRawStringLiteral(repository.HeadShortHash)))
			values.WriteString(fmt.Sprintf("\n\t%s.TotalFilesCount = %d", repositoryIdent, repository.TotalFilesCount))
			values.WriteString(fmt.Sprintf("\n\t%s.AuthorName = %s", repositoryIdent, __gong__toRawStringLiteral(repository.AuthorName)))
			values.WriteString(fmt.Sprintf("\n\t%s.AuthorEmail = %s", repositoryIdent, __gong__toRawStringLiteral(repository.AuthorEmail)))
			values.WriteString(fmt.Sprintf("\n\t%s.CommitMessage = %s", repositoryIdent, __gong__toRawStringLiteral(repository.CommitMessage)))
			values.WriteString(fmt.Sprintf("\n\t%s.AutoStageAll = %t", repositoryIdent, repository.AutoStageAll))
			values.WriteString(fmt.Sprintf("\n\t%s.StatusBanner = %s", repositoryIdent, __gong__toRawStringLiteral(repository.StatusBanner)))
			if repository.SelectionKind.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.SelectionKind = models.%s", repositoryIdent, repository.SelectionKind.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.SelectionKind = \"\"", repositoryIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.SelectedKey = %s", repositoryIdent, __gong__toRawStringLiteral(repository.SelectedKey)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsStagedNodeExpanded = %t", repositoryIdent, repository.IsStagedNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsUnstagedNodeExpanded = %t", repositoryIdent, repository.IsUnstagedNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsCommitsNodeExpanded = %t", repositoryIdent, repository.IsCommitsNodeExpanded))
			for _, elem := range repository.StagedFiles {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.StagedFiles = append(%s.StagedFiles, %s)", repositoryIdent, repositoryIdent, targetIdent))
			}
			for _, elem := range repository.UnstagedFiles {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.UnstagedFiles = append(%s.UnstagedFiles, %s)", repositoryIdent, repositoryIdent, targetIdent))
			}
			for _, elem := range repository.Commits {
				if lastStagePtr != "Stage" {
					if pointers.Len() > 0 {
						pointers.WriteString("\n")
					}
					lastStagePtr = "Stage"
				}
				targetIdent := elem.GongGetIdentifier(stage)
				pointers.WriteString(fmt.Sprintf("\n\t%s.Commits = append(%s.Commits, %s)", repositoryIdent, repositoryIdent, targetIdent))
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
go run github.com/fullstack-lang/gong/app/git/go/models/probe/cmd/probe@%s stage.go
*/
package %s

import (
	"slices"
	"time"

	"github.com/fullstack-lang/gong/app/git/go/models"%s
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

	if modelsPackageName != "" && modelsPackageName != "github.com/fullstack-lang/gong/app/git/go/models" {
		res = strings.ReplaceAll(res, "\"github.com/fullstack-lang/gong/app/git/go/models\"", fmt.Sprintf("%q", modelsPackageName))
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
	ident := gong_runtime.FormatExportIdentifier("git", inst.GongGetGongstructName(), inst.GongGetOrder(stage))
	stage.SetInstanceExportIdent(inst, ident)
	return ident
}

// MarshallOwnDirectory marshals only this stage's own file (stage_git.go) into dirPath
// and returns external persistence data import paths -> sourceDirs referenced by this stage.
func (stage *Stage) MarshallOwnDirectory(dirPath string) (map[string]string, error) {
	if err := os.MkdirAll(dirPath, 0755); err != nil {
		return nil, err
	}
	stageFilePath := filepath.Join(dirPath, "stage_git.go")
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

	modPaths := append([]string{}, []string{"github.com/fullstack-lang/gong/app/git"}...)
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
	managedFiles["stage_git.go"] = true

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
	managedFiles["stage_git.go"] = true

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
	return "stage_git.go"
}

// MarshallDirectoryFiles marshals the stage (and coordinated sub-stages) in memory as directory files
// (stage_git.go, sub-stage files, and optionally go.mod), suitable for both native and WASM bridges.
func (stage *Stage) MarshallDirectoryFiles(dirName string, existingGoMod []byte, skipGoMod ...bool) (map[string][]byte, error) {
	skip := stage.GetSkipGoMod()
	if len(skipGoMod) > 0 {
		skip = skipGoMod[0]
	}

	stage.SyncReverseInterfaces()

	files := make(map[string][]byte)
	modPaths := append([]string{}, []string{"github.com/fullstack-lang/gong/app/git"}...)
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
	files["stage_git.go"] = []byte(code)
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
// suitable for directory-based module persistence (exposing StageGit).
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
		for _, ev := range gong_runtime.ScanBytesExportedVars("stage_git.go", existingFileBytes) {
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
		for _, commitentry := range __gong__sortStageSetInstances(stage.CommitEntrys, stage.CommitEntry_stagedOrder) {
			if stage.IsExternalInstance(commitentry) {
				continue
			}
			commitentryIdent := strings.Replace(commitentry.GongGetIdentifier(stage), "__models__", "__git__", 1)
			isInstExported := stage.IsForcedExportInstance(commitentry)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(commitentry)
				stage.RecordKnownExport(expIdent, "CommitEntry", commitentry.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &git.CommitEntry{Name: %s}", expIdent, __gong__toRawStringLiteral(commitentry.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", commitentryIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&git.CommitEntry{Name: %s}).Stage(stage)", commitentryIdent, __gong__toRawStringLiteral(commitentry.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", commitentryIdent, __gong__toRawStringLiteral(commitentry.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.Hash = %s", commitentryIdent, __gong__toRawStringLiteral(commitentry.Hash)))
			values.WriteString(fmt.Sprintf("\n\t%s.ShortHash = %s", commitentryIdent, __gong__toRawStringLiteral(commitentry.ShortHash)))
			values.WriteString(fmt.Sprintf("\n\t%s.Subject = %s", commitentryIdent, __gong__toRawStringLiteral(commitentry.Subject)))
			values.WriteString(fmt.Sprintf("\n\t%s.AuthorName = %s", commitentryIdent, __gong__toRawStringLiteral(commitentry.AuthorName)))
			values.WriteString(fmt.Sprintf("\n\t%s.AuthorEmail = %s", commitentryIdent, __gong__toRawStringLiteral(commitentry.AuthorEmail)))
			values.WriteString(fmt.Sprintf("\n\t%s.CommittedAt, _ = time.Parse(\"2006-01-02 15:04:05.999999999 -0700 MST\", \"%s\")", commitentryIdent, commitentry.CommittedAt.String()))
			values.WriteString(fmt.Sprintf("\n\t%s.FilesChanged = %d", commitentryIdent, commitentry.FilesChanged))
			values.WriteString(fmt.Sprintf("\n\t%s.Additions = %d", commitentryIdent, commitentry.Additions))
			values.WriteString(fmt.Sprintf("\n\t%s.Deletions = %d", commitentryIdent, commitentry.Deletions))
			values.WriteString(fmt.Sprintf("\n\t%s.Message = %s", commitentryIdent, __gong__toRawStringLiteral(commitentry.Message)))
			values.WriteString(fmt.Sprintf("\n\t%s.UnifiedPatch = %s", commitentryIdent, __gong__toRawStringLiteral(commitentry.UnifiedPatch)))
		}
	}
	if stage != nil {
		for _, filestatus := range __gong__sortStageSetInstances(stage.FileStatuss, stage.FileStatus_stagedOrder) {
			if stage.IsExternalInstance(filestatus) {
				continue
			}
			filestatusIdent := strings.Replace(filestatus.GongGetIdentifier(stage), "__models__", "__git__", 1)
			isInstExported := stage.IsForcedExportInstance(filestatus)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(filestatus)
				stage.RecordKnownExport(expIdent, "FileStatus", filestatus.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &git.FileStatus{Name: %s}", expIdent, __gong__toRawStringLiteral(filestatus.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", filestatusIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&git.FileStatus{Name: %s}).Stage(stage)", filestatusIdent, __gong__toRawStringLiteral(filestatus.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", filestatusIdent, __gong__toRawStringLiteral(filestatus.Name)))
			values.WriteString(fmt.Sprintf("\n\t%s.FilePath = %s", filestatusIdent, __gong__toRawStringLiteral(filestatus.FilePath)))
			if filestatus.Area.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.Area = git.%s", filestatusIdent, filestatus.Area.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.Area = \"\"", filestatusIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.StatusCode = %s", filestatusIdent, __gong__toRawStringLiteral(filestatus.StatusCode)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsStaged = %t", filestatusIdent, filestatus.IsStaged))
			values.WriteString(fmt.Sprintf("\n\t%s.IsBinary = %t", filestatusIdent, filestatus.IsBinary))
			values.WriteString(fmt.Sprintf("\n\t%s.Additions = %d", filestatusIdent, filestatus.Additions))
			values.WriteString(fmt.Sprintf("\n\t%s.Deletions = %d", filestatusIdent, filestatus.Deletions))
			values.WriteString(fmt.Sprintf("\n\t%s.UnifiedDiff = %s", filestatusIdent, __gong__toRawStringLiteral(filestatus.UnifiedDiff)))
		}
	}
	if stage != nil {
		for _, repository := range __gong__sortStageSetInstances(stage.Repositorys, stage.Repository_stagedOrder) {
			if stage.IsExternalInstance(repository) {
				continue
			}
			repositoryIdent := strings.Replace(repository.GongGetIdentifier(stage), "__models__", "__git__", 1)
			isInstExported := stage.IsForcedExportInstance(repository)
			if isInstExported {
				expIdent := stage.GongGetExportIdentifier(repository)
				stage.RecordKnownExport(expIdent, "Repository", repository.GongGetOrder(stage))
				activeExportIdents[expIdent] = true
				hasExportedStaged = true
				exportedVars.WriteString(fmt.Sprintf("\nvar %s = &git.Repository{Name: %s}", expIdent, __gong__toRawStringLiteral(repository.Name)))
				declarations.WriteString(fmt.Sprintf("\n\t%s := %s.Stage(stage)", repositoryIdent, expIdent))
			} else {
				declarations.WriteString(fmt.Sprintf("\n\t%s := (&git.Repository{Name: %s}).Stage(stage)", repositoryIdent, __gong__toRawStringLiteral(repository.Name)))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.Name = %s", repositoryIdent, __gong__toRawStringLiteral(repository.Name)))
			if repository.RepoState.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.RepoState = git.%s", repositoryIdent, repository.RepoState.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.RepoState = \"\"", repositoryIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.BranchName = %s", repositoryIdent, __gong__toRawStringLiteral(repository.BranchName)))
			values.WriteString(fmt.Sprintf("\n\t%s.HeadShortHash = %s", repositoryIdent, __gong__toRawStringLiteral(repository.HeadShortHash)))
			values.WriteString(fmt.Sprintf("\n\t%s.TotalFilesCount = %d", repositoryIdent, repository.TotalFilesCount))
			values.WriteString(fmt.Sprintf("\n\t%s.AuthorName = %s", repositoryIdent, __gong__toRawStringLiteral(repository.AuthorName)))
			values.WriteString(fmt.Sprintf("\n\t%s.AuthorEmail = %s", repositoryIdent, __gong__toRawStringLiteral(repository.AuthorEmail)))
			values.WriteString(fmt.Sprintf("\n\t%s.CommitMessage = %s", repositoryIdent, __gong__toRawStringLiteral(repository.CommitMessage)))
			values.WriteString(fmt.Sprintf("\n\t%s.AutoStageAll = %t", repositoryIdent, repository.AutoStageAll))
			values.WriteString(fmt.Sprintf("\n\t%s.StatusBanner = %s", repositoryIdent, __gong__toRawStringLiteral(repository.StatusBanner)))
			if repository.SelectionKind.ToCodeString() != "" {
				values.WriteString(fmt.Sprintf("\n\t%s.SelectionKind = git.%s", repositoryIdent, repository.SelectionKind.ToCodeString()))
			} else {
				values.WriteString(fmt.Sprintf("\n\t%s.SelectionKind = \"\"", repositoryIdent))
			}
			values.WriteString(fmt.Sprintf("\n\t%s.SelectedKey = %s", repositoryIdent, __gong__toRawStringLiteral(repository.SelectedKey)))
			values.WriteString(fmt.Sprintf("\n\t%s.IsStagedNodeExpanded = %t", repositoryIdent, repository.IsStagedNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsUnstagedNodeExpanded = %t", repositoryIdent, repository.IsUnstagedNodeExpanded))
			values.WriteString(fmt.Sprintf("\n\t%s.IsCommitsNodeExpanded = %t", repositoryIdent, repository.IsCommitsNodeExpanded))
			for _, elem := range repository.StagedFiles {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__git__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.StagedFiles = append(%s.StagedFiles, %s)", repositoryIdent, repositoryIdent, targetIdent))
			}
			for _, elem := range repository.UnstagedFiles {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__git__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.UnstagedFiles = append(%s.UnstagedFiles, %s)", repositoryIdent, repositoryIdent, targetIdent))
			}
			for _, elem := range repository.Commits {
				if elem == nil {
					continue
				}
				var targetIdent string
				if extRef, isExt := stage.GetExternalExport(elem); isExt {
					extDataImports[extRef.ImportPath] = extRef.Alias
					extDataImportDirs[extRef.ImportPath] = extRef.SourceDir
					targetIdent = stage.GongGetExportIdentifier(elem)
				} else {
					targetIdent = strings.Replace(elem.GongGetIdentifier(stage), "__models__", "__git__", 1)
				}
				pointers.WriteString(fmt.Sprintf("\n\t%s.Commits = append(%s.Commits, %s)", repositoryIdent, repositoryIdent, targetIdent))
			}
		}
	}
	validLocalStructs := map[string]bool{"CommitEntry": true, "FileStatus": true, "Repository": true}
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
			exportedVars.WriteString(fmt.Sprintf("\n// Deprecated: unstaged\nvar %s *git.%s = nil", ke.ExportIdent, ke.StructName))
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

	git "github.com/fullstack-lang/gong/app/git/go/models"%s%s
)

var (
	_ time.Time
	_ = slices.Index[[]int, int]

	_ *git.Stage
)%s%s

// StageGit stages objects into stage
func StageGit(stage *git.Stage) {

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
func (commitentry *CommitEntry) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := commitentry.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", commitentry.Name)
	case "Hash":
		res = __gong__marshallString(ident, "Hash", commitentry.Hash)
	case "ShortHash":
		res = __gong__marshallString(ident, "ShortHash", commitentry.ShortHash)
	case "Subject":
		res = __gong__marshallString(ident, "Subject", commitentry.Subject)
	case "AuthorName":
		res = __gong__marshallString(ident, "AuthorName", commitentry.AuthorName)
	case "AuthorEmail":
		res = __gong__marshallString(ident, "AuthorEmail", commitentry.AuthorEmail)
	case "CommittedAt":
		res = __gong__marshallTime(ident, "CommittedAt", commitentry.CommittedAt.String())
	case "FilesChanged":
		res = __gong__marshallInt(ident, "FilesChanged", commitentry.FilesChanged)
	case "Additions":
		res = __gong__marshallInt(ident, "Additions", commitentry.Additions)
	case "Deletions":
		res = __gong__marshallInt(ident, "Deletions", commitentry.Deletions)
	case "Message":
		res = __gong__marshallString(ident, "Message", commitentry.Message)
	case "UnifiedPatch":
		res = __gong__marshallString(ident, "UnifiedPatch", commitentry.UnifiedPatch)

	default:
		log.Panicf("Unknown field %s for Gongstruct CommitEntry", fieldName)
	}
	return
}

func (filestatus *FileStatus) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := filestatus.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", filestatus.Name)
	case "FilePath":
		res = __gong__marshallString(ident, "FilePath", filestatus.FilePath)
	case "Area":
		res = __gong__marshallEnumString(ident, "Area", filestatus.Area.ToCodeString())
	case "StatusCode":
		res = __gong__marshallString(ident, "StatusCode", filestatus.StatusCode)
	case "IsStaged":
		res = __gong__marshallBool(ident, "IsStaged", filestatus.IsStaged)
	case "IsBinary":
		res = __gong__marshallBool(ident, "IsBinary", filestatus.IsBinary)
	case "Additions":
		res = __gong__marshallInt(ident, "Additions", filestatus.Additions)
	case "Deletions":
		res = __gong__marshallInt(ident, "Deletions", filestatus.Deletions)
	case "UnifiedDiff":
		res = __gong__marshallString(ident, "UnifiedDiff", filestatus.UnifiedDiff)

	default:
		log.Panicf("Unknown field %s for Gongstruct FileStatus", fieldName)
	}
	return
}

func (repository *Repository) GongMarshallField(stage *Stage, fieldName string) (res string) {
	ident := repository.GongGetIdentifier(stage)
	_ = ident
	switch fieldName {
	case "Name":
		res = __gong__marshallString(ident, "Name", repository.Name)
	case "RepoState":
		res = __gong__marshallEnumString(ident, "RepoState", repository.RepoState.ToCodeString())
	case "BranchName":
		res = __gong__marshallString(ident, "BranchName", repository.BranchName)
	case "HeadShortHash":
		res = __gong__marshallString(ident, "HeadShortHash", repository.HeadShortHash)
	case "TotalFilesCount":
		res = __gong__marshallInt(ident, "TotalFilesCount", repository.TotalFilesCount)
	case "AuthorName":
		res = __gong__marshallString(ident, "AuthorName", repository.AuthorName)
	case "AuthorEmail":
		res = __gong__marshallString(ident, "AuthorEmail", repository.AuthorEmail)
	case "CommitMessage":
		res = __gong__marshallString(ident, "CommitMessage", repository.CommitMessage)
	case "AutoStageAll":
		res = __gong__marshallBool(ident, "AutoStageAll", repository.AutoStageAll)
	case "StatusBanner":
		res = __gong__marshallString(ident, "StatusBanner", repository.StatusBanner)
	case "SelectionKind":
		res = __gong__marshallEnumString(ident, "SelectionKind", repository.SelectionKind.ToCodeString())
	case "SelectedKey":
		res = __gong__marshallString(ident, "SelectedKey", repository.SelectedKey)
	case "IsStagedNodeExpanded":
		res = __gong__marshallBool(ident, "IsStagedNodeExpanded", repository.IsStagedNodeExpanded)
	case "IsUnstagedNodeExpanded":
		res = __gong__marshallBool(ident, "IsUnstagedNodeExpanded", repository.IsUnstagedNodeExpanded)
	case "IsCommitsNodeExpanded":
		res = __gong__marshallBool(ident, "IsCommitsNodeExpanded", repository.IsCommitsNodeExpanded)

	case "StagedFiles":
		var sb strings.Builder
		for _, _filestatus := range repository.StagedFiles {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "StagedFiles", _filestatus.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "UnstagedFiles":
		var sb strings.Builder
		for _, _filestatus := range repository.UnstagedFiles {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "UnstagedFiles", _filestatus.GongGetIdentifier(stage)))
		}
		res = sb.String()
	case "Commits":
		var sb strings.Builder
		for _, _commitentry := range repository.Commits {
			sb.WriteString(__gong__marshallSliceOfPointers(ident, "Commits", _commitentry.GongGetIdentifier(stage)))
		}
		res = sb.String()
	default:
		log.Panicf("Unknown field %s for Gongstruct Repository", fieldName)
	}
	return
}

// insertion point for marshall all fields methods
func (commitentry *CommitEntry) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(commitentry.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(commitentry.GongMarshallField(stage, "Hash"))
		initializerStatements.WriteString(commitentry.GongMarshallField(stage, "ShortHash"))
		initializerStatements.WriteString(commitentry.GongMarshallField(stage, "Subject"))
		initializerStatements.WriteString(commitentry.GongMarshallField(stage, "AuthorName"))
		initializerStatements.WriteString(commitentry.GongMarshallField(stage, "AuthorEmail"))
		initializerStatements.WriteString(commitentry.GongMarshallField(stage, "CommittedAt"))
		initializerStatements.WriteString(commitentry.GongMarshallField(stage, "FilesChanged"))
		initializerStatements.WriteString(commitentry.GongMarshallField(stage, "Additions"))
		initializerStatements.WriteString(commitentry.GongMarshallField(stage, "Deletions"))
		initializerStatements.WriteString(commitentry.GongMarshallField(stage, "Message"))
		initializerStatements.WriteString(commitentry.GongMarshallField(stage, "UnifiedPatch"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (filestatus *FileStatus) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(filestatus.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(filestatus.GongMarshallField(stage, "FilePath"))
		initializerStatements.WriteString(filestatus.GongMarshallField(stage, "Area"))
		initializerStatements.WriteString(filestatus.GongMarshallField(stage, "StatusCode"))
		initializerStatements.WriteString(filestatus.GongMarshallField(stage, "IsStaged"))
		initializerStatements.WriteString(filestatus.GongMarshallField(stage, "IsBinary"))
		initializerStatements.WriteString(filestatus.GongMarshallField(stage, "Additions"))
		initializerStatements.WriteString(filestatus.GongMarshallField(stage, "Deletions"))
		initializerStatements.WriteString(filestatus.GongMarshallField(stage, "UnifiedDiff"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
func (repository *Repository) GongMarshallAllFields(stage *Stage) (initRes string, ptrRes string) {

	var initializerStatements strings.Builder
	var pointersInitializesStatements strings.Builder
	{ // Insertion point for basic fields value assignment
		initializerStatements.WriteString(repository.GongMarshallField(stage, "Name"))
		initializerStatements.WriteString(repository.GongMarshallField(stage, "RepoState"))
		initializerStatements.WriteString(repository.GongMarshallField(stage, "BranchName"))
		initializerStatements.WriteString(repository.GongMarshallField(stage, "HeadShortHash"))
		initializerStatements.WriteString(repository.GongMarshallField(stage, "TotalFilesCount"))
		initializerStatements.WriteString(repository.GongMarshallField(stage, "AuthorName"))
		initializerStatements.WriteString(repository.GongMarshallField(stage, "AuthorEmail"))
		initializerStatements.WriteString(repository.GongMarshallField(stage, "CommitMessage"))
		initializerStatements.WriteString(repository.GongMarshallField(stage, "AutoStageAll"))
		initializerStatements.WriteString(repository.GongMarshallField(stage, "StatusBanner"))
		initializerStatements.WriteString(repository.GongMarshallField(stage, "SelectionKind"))
		initializerStatements.WriteString(repository.GongMarshallField(stage, "SelectedKey"))
		initializerStatements.WriteString(repository.GongMarshallField(stage, "IsStagedNodeExpanded"))
		initializerStatements.WriteString(repository.GongMarshallField(stage, "IsUnstagedNodeExpanded"))
		initializerStatements.WriteString(repository.GongMarshallField(stage, "IsCommitsNodeExpanded"))
		pointersInitializesStatements.WriteString(repository.GongMarshallField(stage, "StagedFiles"))
		pointersInitializesStatements.WriteString(repository.GongMarshallField(stage, "UnstagedFiles"))
		pointersInitializesStatements.WriteString(repository.GongMarshallField(stage, "Commits"))
	}
	initRes = initializerStatements.String()
	ptrRes = pointersInitializesStatements.String()
	return
}
